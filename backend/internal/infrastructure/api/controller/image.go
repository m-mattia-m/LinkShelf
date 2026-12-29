package controller

import (
	"backend/internal/domain"
	"backend/internal/infrastructure/api/mapper"
	"backend/internal/infrastructure/api/model"
	"backend/internal/infrastructure/repository"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// UploadShelfImage stores the logo or favicon of a shelf.
func UploadShelfImage(svc *domain.Service, kind repository.ImageKind) func(c context.Context, input *model.ImageUploadRequest) (*model.ShelfResponse, error) {
	return func(c context.Context, input *model.ImageUploadRequest) (*model.ShelfResponse, error) {
		file := input.RawBody.Data().File
		defer func() { _ = file.Close() }()

		// One byte more than allowed is enough for the service to refuse it.
		data, err := io.ReadAll(io.LimitReader(file, int64(domain.MaxUploadBytes())+1))
		if err != nil {
			return nil, mapper.MapOwnershipError("failed to read the file", err)
		}

		shelf, err := svc.ImageService.Set(c, input.ShelfId, UserIdFromContext(c), IsAdminFromContext(c), kind, data)
		if err != nil {
			return nil, mapper.MapOwnershipError("failed to upload the image", err)
		}
		return mapper.MapShelfToShelfResponse(*shelf), nil
	}
}

// DeleteShelfImage removes the logo or favicon of a shelf.
func DeleteShelfImage(svc *domain.Service, kind repository.ImageKind) func(c context.Context, input *model.ShelfRequestFilter) (*model.ShelfResponse, error) {
	return func(c context.Context, input *model.ShelfRequestFilter) (*model.ShelfResponse, error) {
		shelf, err := svc.ImageService.Remove(c, input.ShelfId, UserIdFromContext(c), IsAdminFromContext(c), kind)
		if err != nil {
			return nil, mapper.MapOwnershipError("failed to remove the image", err)
		}
		return mapper.MapShelfToShelfResponse(*shelf), nil
	}
}

// serveFile answers the public URL of an uploaded image.
func serveFile(svc *domain.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		data, contentType, err := svc.ImageService.Open(c.Request.Context(), c.Param("name"))
		if errors.Is(err, domain.ErrNotFound) {
			c.Status(http.StatusNotFound)
			return
		}
		if err != nil {
			zap.L().Error("failed to read an uploaded file", zap.Error(err))
			c.Status(http.StatusInternalServerError)
			return
		}

		// Names are never reused, see ImageService.Set.
		c.Header("Cache-Control", "public, max-age=31536000, immutable")
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("Content-Security-Policy", "default-src 'none'")
		c.Data(http.StatusOK, contentType, data)
	}
}

// maxDrainBytes is how much of a refused upload is read, so the client gets the answer
// instead of a reset connection.
const maxDrainBytes = 32 << 20

// uploadBodyLimit stops an oversized upload before it is read into memory or onto disk.
func uploadBodyLimit() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Method == http.MethodPut && strings.HasPrefix(c.Request.URL.Path, "/v1/shelves/") &&
			(strings.HasSuffix(c.Request.URL.Path, "/logo") || strings.HasSuffix(c.Request.URL.Path, "/favicon")) {
			// The multipart envelope needs a little room on top of the file.
			limit := int64(domain.MaxUploadBytes()) + 64<<10
			if c.Request.ContentLength > limit {
				_, _ = io.Copy(io.Discard, io.LimitReader(c.Request.Body, maxDrainBytes))
				c.AbortWithStatusJSON(http.StatusRequestEntityTooLarge, gin.H{
					"title":  http.StatusText(http.StatusRequestEntityTooLarge),
					"status": http.StatusRequestEntityTooLarge,
					"detail": fmt.Sprintf("the file is larger than %d bytes", domain.MaxUploadBytes()),
				})
				return
			}
			c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, limit)
		}
		c.Next()
	}
}
