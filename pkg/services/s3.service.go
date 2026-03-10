package services

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/akshaymundra/test-s3-streaming/config"
	"github.com/akshaymundra/test-s3-streaming/pkg/utils"
	awsS3Types "github.com/aws/aws-sdk-go-v2/service/s3/types"
	"go.uber.org/zap"
)

type S3ItemStream struct {
	Body          io.ReadCloser
	ContentType   string
	ContentLength *int64
	ETag          string
}

type UploadS3ItemResult struct {
	Key       string
	ETag      string
	VersionID string
}

// S3Service defines S3-related business operations.
type S3Service struct {
	s3Util *utils.S3ManagerUtil
	logger *zap.Logger
}

func NewS3Service(s3Util *utils.S3ManagerUtil, logger *zap.Logger) *S3Service {
	return &S3Service{
		s3Util: s3Util,
		logger: logger,
	}
}

func (s *S3Service) GetS3Item(
	ctx context.Context,
	fileKey string,
) (*S3ItemStream, *utils.CustomError) {
	bucketName := config.GetS3Bucket()
	if bucketName == "" {
		return nil, utils.LogAndReturnError(
			ctx,
			errors.New("S3_BUCKET is not configured"),
			"INTERNAL_SERVER_ERROR",
			nil,
		)
	}

	stream, err := s.s3Util.GetFileStream(ctx, bucketName, fileKey)
	if err != nil {
		var noSuchKeyErr *awsS3Types.NoSuchKey
		if errors.As(err, &noSuchKeyErr) {
			return nil, utils.LogAndReturnError(
				ctx,
				errors.New("file not found"),
				"NOT_FOUND",
				map[string]interface{}{"key": fileKey},
			)
		}

		return nil, utils.LogAndReturnError(
			ctx,
			errors.New("failed to fetch file from S3"),
			"INTERNAL_SERVER_ERROR",
			map[string]interface{}{"key": fileKey},
		)
	}

	return &S3ItemStream{
		Body:          stream.Body,
		ContentType:   stream.ContentType,
		ContentLength: stream.ContentLength,
		ETag:          stream.ETag,
	}, nil

}

func (s *S3Service) UploadS3ItemStream(
	ctx context.Context,
	fileKey string,
	contentType string,
	body io.Reader,
	contentLength int64,
) (*UploadS3ItemResult, *utils.CustomError) {
	if fileKey == "" {
		return nil, utils.LogAndReturnError(
			ctx,
			errors.New("fileKey is required"),
			"BAD_REQUEST",
			nil,
		)
	}

	if body == nil {
		return nil, utils.LogAndReturnError(
			ctx,
			errors.New("request body is required"),
			"BAD_REQUEST",
			nil,
		)
	}

	bucketName := config.GetS3Bucket()
	if bucketName == "" {
		return nil, utils.LogAndReturnError(
			ctx,
			errors.New("S3_BUCKET is not configured"),
			"INTERNAL_SERVER_ERROR",
			nil,
		)
	}

	uploadResult, err := s.s3Util.UploadStreamToS3(
		ctx,
		bucketName,
		fileKey,
		contentType,
		body,
		contentLength,
	)
	if err != nil {
		fmt.Println("Failed to upload file to S3, error: ", err)
		return nil, utils.LogAndReturnError(
			ctx,
			errors.New("failed to upload file to S3"),
			"INTERNAL_SERVER_ERROR",
			map[string]interface{}{"key": fileKey},
		)
	}

	return &UploadS3ItemResult{
		Key:       fileKey,
		ETag:      uploadResult.ETag,
		VersionID: uploadResult.VersionID,
	}, nil
}
