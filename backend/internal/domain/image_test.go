package domain

import (
	"backend/internal/infrastructure/api/model"
	"backend/internal/infrastructure/repository"
	"backend/internal/infrastructure/storage"
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

// pngHeader is enough for content sniffing to see a PNG.
var pngHeader = []byte("\x89PNG\r\n\x1a\n0000")

func imageShelf(favicon string) *model.Shelf {
	return &model.Shelf{PublicShelf: model.PublicShelf{Id: "shelf-1"}, UserId: "owner", FaviconFile: favicon}
}

func Test_Unit_Image_Set_ReplacesTheOldFile(t *testing.T) {
	svc := NewMockService(t)
	defer svc.Ctrl.Finish()
	files := storage.NewLocal(t.TempDir())
	svc.Service.Storage = files

	old := "0190a1b2-0000-7000-8000-000000000000.png"
	require.NoError(t, files.Put(context.Background(), old, "image/png", pngHeader))

	var stored string
	svc.ShelfRepository.EXPECT().Get("shelf-1").Return(imageShelf(old), nil).Times(2)
	svc.ShelfRepository.EXPECT().SetImage("shelf-1", repository.ImageFavicon, gomock.Any()).
		DoAndReturn(func(_ string, _ repository.ImageKind, key string) error { stored = key; return nil })

	_, err := svc.Service.ImageService.Set(context.Background(), "shelf-1", "owner", false, repository.ImageFavicon, pngHeader)
	require.NoError(t, err)

	data, contentType, err := svc.Service.ImageService.Open(context.Background(), stored)
	require.NoError(t, err)
	require.Equal(t, pngHeader, data)
	require.Equal(t, "image/png", contentType)

	_, _, err = svc.Service.ImageService.Open(context.Background(), old)
	require.ErrorIs(t, err, ErrNotFound)
}

func Test_Unit_Image_Set_Rejects(t *testing.T) {
	for name, data := range map[string][]byte{
		"empty":     {},
		"svg":       []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`),
		"html":      []byte("<!DOCTYPE html><html></html>"),
		"too large": append(pngHeader, make([]byte, defaultMaxUploadBytes)...),
	} {
		t.Run(name, func(t *testing.T) {
			svc := NewMockService(t)
			defer svc.Ctrl.Finish()
			svc.Service.Storage = storage.NewLocal(t.TempDir())
			svc.ShelfRepository.EXPECT().Get("shelf-1").Return(imageShelf(""), nil)

			_, err := svc.Service.ImageService.Set(context.Background(), "shelf-1", "owner", false, repository.ImageLogo, data)
			require.ErrorIs(t, err, ErrInvalidInput)
		})
	}
}

func Test_Unit_Image_Set_Forbidden(t *testing.T) {
	svc := NewMockService(t)
	defer svc.Ctrl.Finish()
	svc.Service.Storage = storage.NewLocal(t.TempDir())
	svc.ShelfRepository.EXPECT().Get("shelf-1").Return(imageShelf(""), nil)

	_, err := svc.Service.ImageService.Set(context.Background(), "shelf-1", "someone-else", false, repository.ImageLogo, pngHeader)
	require.ErrorIs(t, err, ErrForbidden)
}

func Test_Unit_Image_Open_RejectsForeignNames(t *testing.T) {
	svc := NewMockService(t)
	defer svc.Ctrl.Finish()
	svc.Service.Storage = storage.NewLocal(t.TempDir())

	for _, key := range []string{"../config.default.yaml", "passwd", "..png", "notes.png"} {
		_, _, err := svc.Service.ImageService.Open(context.Background(), key)
		require.ErrorIs(t, err, ErrNotFound, key)
	}
}
