// Package storage keeps uploaded files, on the local disk or in an S3 bucket.
package storage

import (
	"backend/internal/config"
	"context"
	"errors"
	"fmt"
	"strings"
)

// ErrNotExist: there is no file with this key.
var ErrNotExist = errors.New("file does not exist")

// Storage holds small files under flat keys (no directories).
type Storage interface {
	Put(ctx context.Context, key, contentType string, data []byte) error
	Get(ctx context.Context, key string) ([]byte, error)
	// Delete succeeds when the file is already gone.
	Delete(ctx context.Context, key string) error
}

const (
	TypeLocal = "local"
	TypeS3    = "s3"

	defaultDirectory = "data/uploads"
)

// New builds the storage selected by storage.type.
func New() (Storage, error) {
	switch kind := strings.ToLower(strings.TrimSpace(config.String("storage.type"))); kind {
	case "", TypeLocal:
		directory := strings.TrimSpace(config.String("storage.local.directory"))
		if directory == "" {
			directory = defaultDirectory
		}
		return NewLocal(directory), nil
	case TypeS3:
		return NewS3(S3Options{
			Endpoint:        config.String("storage.s3.endpoint"),
			Region:          config.String("storage.s3.region"),
			Bucket:          config.String("storage.s3.bucket"),
			Prefix:          config.String("storage.s3.prefix"),
			AccessKeyId:     config.String("storage.s3.accessKeyId"),
			SecretAccessKey: config.String("storage.s3.secretAccessKey"),
			UsePathStyle:    config.Bool("storage.s3.usePathStyle"),
		})
	default:
		return nil, fmt.Errorf("unsupported storage.type %q, must be local or s3", kind)
	}
}

// validKey rejects anything that could leave the storage's own directory or prefix.
func validKey(key string) error {
	if key == "" || strings.ContainsAny(key, `/\`) || strings.HasPrefix(key, ".") {
		return ErrNotExist
	}
	return nil
}
