package model

import "github.com/danielgtaylor/huma/v2"

// ImageUploadForm is the multipart body of a logo or favicon upload.
type ImageUploadForm struct {
	File huma.FormFile `form:"file" contentType:"image/png,image/jpeg,image/gif,image/webp,image/x-icon,image/vnd.microsoft.icon,application/octet-stream" required:"true"`
}

type ImageUploadRequest struct {
	ShelfRequestFilter
	RawBody huma.MultipartFormFiles[ImageUploadForm]
}
