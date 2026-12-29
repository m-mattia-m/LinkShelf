//go:generate mockgen -source=image.go -destination=mocks/image_service.go -package=mocks

package domain

import (
	"backend/internal/config"
	"backend/internal/infrastructure/api/model"
	"backend/internal/infrastructure/repository"
	"backend/internal/infrastructure/storage"
	"context"
	"errors"
	"fmt"
	"net/http"
	"path"
	"strings"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

// ImageService manages a shelf's uploaded logo and favicon.
type ImageService interface {
	Set(ctx context.Context, shelfId, callerUserId string, isAdmin bool, kind repository.ImageKind, data []byte) (*model.Shelf, error)
	Remove(ctx context.Context, shelfId, callerUserId string, isAdmin bool, kind repository.ImageKind) (*model.Shelf, error)
	// Open returns an uploaded file and its content type.
	Open(ctx context.Context, key string) ([]byte, string, error)
}

// imageTypes are the accepted content types with their extension. SVG is left out
// on purpose: it can carry scripts.
var imageTypes = map[string]string{
	"image/png":    ".png",
	"image/jpeg":   ".jpg",
	"image/gif":    ".gif",
	"image/webp":   ".webp",
	"image/x-icon": ".ico",
}

const defaultMaxUploadBytes = 1 << 20

// MaxUploadBytes is storage.maxUploadBytes, 1 MiB when unset.
func MaxUploadBytes() int {
	if limit := config.Int("storage.maxUploadBytes"); limit > 0 {
		return limit
	}
	return defaultMaxUploadBytes
}

type imageServiceImpl struct {
	Repository *repository.Repository
	Domain     *Service
}

func NewImageService(repository *repository.Repository, domain *Service) ImageService {
	return &imageServiceImpl{
		Repository: repository,
		Domain:     domain,
	}
}

func (s *imageServiceImpl) Set(ctx context.Context, shelfId, callerUserId string, isAdmin bool, kind repository.ImageKind, data []byte) (*model.Shelf, error) {
	shelf, err := s.writableShelf(shelfId, callerUserId, isAdmin)
	if err != nil {
		return nil, err
	}

	if len(data) == 0 {
		return nil, fmt.Errorf("%w: the file is empty", ErrInvalidInput)
	}
	if len(data) > MaxUploadBytes() {
		return nil, fmt.Errorf("%w: the file is larger than %d bytes", ErrInvalidInput, MaxUploadBytes())
	}
	// The content decides the type, never the name or header the client sent.
	contentType := http.DetectContentType(data)
	extension, allowed := imageTypes[contentType]
	if !allowed {
		return nil, fmt.Errorf("%w: only PNG, JPEG, GIF, WebP and ICO images are allowed", ErrInvalidInput)
	}

	id, err := uuid.NewRandom()
	if err != nil {
		return nil, err
	}
	// A new name on every upload, so files can be cached forever.
	key := id.String() + extension

	if err := s.Domain.Storage.Put(ctx, key, contentType, data); err != nil {
		return nil, fmt.Errorf("store image: %w", err)
	}
	if err := s.Repository.ShelfRepository.SetImage(shelfId, kind, key); err != nil {
		s.Domain.deleteFiles(key)
		return nil, err
	}
	s.Domain.deleteFiles(imageKey(shelf, kind))

	return s.Domain.ShelfService.Get(shelfId, callerUserId, isAdmin)
}

func (s *imageServiceImpl) Remove(_ context.Context, shelfId, callerUserId string, isAdmin bool, kind repository.ImageKind) (*model.Shelf, error) {
	shelf, err := s.writableShelf(shelfId, callerUserId, isAdmin)
	if err != nil {
		return nil, err
	}
	if err := s.Repository.ShelfRepository.SetImage(shelfId, kind, ""); err != nil {
		return nil, err
	}
	s.Domain.deleteFiles(imageKey(shelf, kind))

	return s.Domain.ShelfService.Get(shelfId, callerUserId, isAdmin)
}

func (s *imageServiceImpl) Open(ctx context.Context, key string) ([]byte, string, error) {
	contentType := ""
	for candidate, extension := range imageTypes {
		if strings.EqualFold(path.Ext(key), extension) {
			contentType = candidate
		}
	}
	// Only names this service hands out are read from the storage.
	if _, err := uuid.Parse(strings.TrimSuffix(key, path.Ext(key))); err != nil || contentType == "" || s.Domain.Storage == nil {
		return nil, "", ErrNotFound
	}

	data, err := s.Domain.Storage.Get(ctx, key)
	if errors.Is(err, storage.ErrNotExist) {
		return nil, "", ErrNotFound
	}
	if err != nil {
		return nil, "", err
	}
	return data, contentType, nil
}

// writableShelf returns the shelf if the caller may change it.
func (s *imageServiceImpl) writableShelf(shelfId, callerUserId string, isAdmin bool) (*model.Shelf, error) {
	if s.Domain.Storage == nil {
		return nil, errors.New("no file storage is configured")
	}
	shelf, err := s.Repository.ShelfRepository.Get(shelfId)
	if err != nil {
		return nil, err
	}
	if shelf == nil {
		return nil, ErrNotFound
	}
	if !isAdmin && shelf.UserId != callerUserId {
		return nil, ErrForbidden
	}
	return shelf, nil
}

func imageKey(shelf *model.Shelf, kind repository.ImageKind) string {
	if kind == repository.ImageLogo {
		return shelf.LogoFile
	}
	return shelf.FaviconFile
}

// deleteFiles removes uploads nothing points to anymore. A failure only leaves
// a file behind, so it is logged and not returned.
func (s *Service) deleteFiles(keys ...string) {
	if s.Storage == nil {
		return
	}
	for _, key := range keys {
		if key == "" {
			continue
		}
		if err := s.Storage.Delete(context.Background(), key); err != nil {
			zap.L().Warn("failed to delete an uploaded file", zap.String("key", key), zap.Error(err))
		}
	}
}
