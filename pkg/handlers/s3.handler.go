package handlers

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/akshaymundra/test-s3-streaming/pkg/services"
	"github.com/akshaymundra/test-s3-streaming/pkg/utils"
)

// S3Handler handles S3-related HTTP endpoints.
type S3Handler struct {
	s3Service *services.S3Service
}

func NewS3Handler(s3Service *services.S3Service) *S3Handler {
	return &S3Handler{s3Service: s3Service}
}

func (h *S3Handler) GetS3Item(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	fileKey := r.URL.Query().Get("key")
	if fileKey == "" {
		utils.SendHandlerCustomErrResponse(
			w,
			utils.NewCustomError(fmt.Errorf("fileKey is required"), "BAD_REQUEST", nil),
			http.StatusBadRequest,
		)
		return
	}

	stream, customErr := h.s3Service.GetS3Item(ctx, fileKey)
	if customErr != nil {
		status := http.StatusInternalServerError
		if customErr.ErrCode == "NOT_FOUND" {
			status = http.StatusNotFound
		}

		utils.SendHandlerCustomErrResponse(w, customErr, status)
		return
	}
	defer stream.Body.Close()

	contentType := stream.ContentType
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", fileKey))
	if stream.ContentLength != nil && *stream.ContentLength > 0 {
		w.Header().Set("Content-Length", fmt.Sprintf("%d", *stream.ContentLength))
	}
	if stream.ETag != "" {
		w.Header().Set("ETag", stream.ETag)
	}

	w.WriteHeader(http.StatusOK)
	if _, err := io.Copy(w, stream.Body); err != nil {
		utils.LogError(ctx, fmt.Errorf("error streaming file to response: %w", err))
	}

}

func (h *S3Handler) UploadS3Item(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	fileKey := r.URL.Query().Get("key")
	if fileKey == "" {
		utils.SendHandlerCustomErrResponse(
			w,
			utils.NewCustomError(fmt.Errorf("fileKey is required"), "BAD_REQUEST", nil),
			http.StatusBadRequest,
		)
		return
	}

	if r.Body == nil {
		utils.SendHandlerCustomErrResponse(
			w,
			utils.NewCustomError(fmt.Errorf("request body is required"), "BAD_REQUEST", nil),
			http.StatusBadRequest,
		)
		return
	}
	defer r.Body.Close()

	contentType := r.Header.Get("Content-Type")
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	uploadResult, customErr := h.s3Service.UploadS3ItemStream(
		ctx,
		fileKey,
		contentType,
		r.Body,
		r.ContentLength,
	)
	if customErr != nil {
		status := http.StatusInternalServerError
		if customErr.ErrCode == "BAD_REQUEST" {
			status = http.StatusBadRequest
		}

		utils.SendHandlerCustomErrResponse(w, customErr, status)
		return
	}

	responseJSON, err := json.Marshal(map[string]interface{}{
		"message":   "file uploaded",
		"key":       uploadResult.Key,
		"etag":      uploadResult.ETag,
		"versionId": uploadResult.VersionID,
	})
	if err != nil {
		utils.SendHandlerCustomErrResponse(
			w,
			utils.NewCustomError(
				fmt.Errorf("failed to prepare upload response"),
				"INTERNAL_SERVER_ERROR",
				nil,
			),
			http.StatusInternalServerError,
		)
		return
	}

	w.Header().Set("Content-Type", utils.ApplicationJSON)
	w.WriteHeader(http.StatusCreated)
	_, _ = w.Write(responseJSON)
}
