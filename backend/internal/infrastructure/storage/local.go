package storage

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

type local struct {
	directory string
}

// NewLocal stores files in directory, which is created on the first upload so
// that an instance without uploads also starts on a read-only filesystem.
func NewLocal(directory string) Storage {
	return &local{directory: directory}
}

func (l *local) Put(_ context.Context, key, _ string, data []byte) error {
	if err := validKey(key); err != nil {
		return err
	}
	if err := os.MkdirAll(l.directory, 0o755); err != nil {
		return fmt.Errorf("create upload directory: %w", err)
	}

	// Written next to the target and renamed, so a reader never sees half a file.
	temp, err := os.CreateTemp(l.directory, ".upload-*")
	if err != nil {
		return fmt.Errorf("create upload file: %w", err)
	}
	defer func() { _ = os.Remove(temp.Name()) }()

	_, err = temp.Write(data)
	if closeErr := temp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return fmt.Errorf("write upload file: %w", err)
	}
	if err := os.Chmod(temp.Name(), 0o644); err != nil {
		return err
	}
	return os.Rename(temp.Name(), filepath.Join(l.directory, key))
}

func (l *local) Get(_ context.Context, key string) ([]byte, error) {
	if err := validKey(key); err != nil {
		return nil, err
	}
	data, err := os.ReadFile(filepath.Join(l.directory, key))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, ErrNotExist
	}
	return data, err
}

func (l *local) Delete(_ context.Context, key string) error {
	if err := validKey(key); err != nil {
		return err
	}
	err := os.Remove(filepath.Join(l.directory, key))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}
