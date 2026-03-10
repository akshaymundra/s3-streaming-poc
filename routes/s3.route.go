package routes

import (
	"github.com/akshaymundra/test-s3-streaming/pkg/handlers"
	"github.com/go-chi/chi/v5"
)

func RegisterS3Routes(router chi.Router, s3Handler *handlers.S3Handler) {
	router.Get("/s3/file-stream", s3Handler.GetS3Item)
	router.Post("/s3/file-stream", s3Handler.UploadS3Item)
}
