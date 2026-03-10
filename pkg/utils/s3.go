package utils

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"mime/multipart"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/s3/manager"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/smithy-go"
)

type S3FileStream struct {
	Body          io.ReadCloser
	ContentType   string
	ContentLength *int64
	ETag          string
}

type S3UploadResult struct {
	ETag      string
	VersionID string
}

// Note: S3ManagerUtil represents a utility for interacting with Amazon S3
type S3ManagerUtil struct {
	s3Client *s3.Client
}

func NewS3ManagerUtil(
	c *s3.Client,
) *S3ManagerUtil {
	return &S3ManagerUtil{s3Client: c}
}

func (s *S3ManagerUtil) UploadFileToS3(
	ctx context.Context,
	bucketName string,
	filePath string,
	fileType string,
	file multipart.File,
	header *multipart.FileHeader,
	fileContent *bytes.Reader,
) error {
	params := &s3.PutObjectInput{
		Bucket: aws.String(bucketName),
		Key:    aws.String(filePath),
		Body:   file,
		// ACL:         aws.String("public-read"),
		ContentType: aws.String(fileType),
	}

	if fileContent != nil {
		params.Body = fileContent
	}

	_, err := s.s3Client.PutObject(ctx, params)
	if err != nil {
		LogError(ctx, fmt.Errorf("Error uploading to S3: %w", err))
		return err
	}

	LogInfo(
		ctx,
		fmt.Sprintf(
			"file uploaded to %s",
			aws.ToString(params.Bucket)+aws.ToString(params.Key),
		),
	)

	return nil
}

// List the objects in the bucket with the specified prefix
func (s *S3ManagerUtil) ListFilesByPrefix(
	ctx context.Context,
	bucketName string,
	prefix string,
) ([]string, error) {
	result, err := s.s3Client.ListObjectsV2(ctx, &s3.ListObjectsV2Input{
		Bucket: aws.String(bucketName),
		Prefix: aws.String(prefix),
	})
	if err != nil {
		LogError(ctx, fmt.Errorf("err in listing s3 objects: %w", err))
		return nil, err
	}

	existingFilePaths := make([]string, 0)
	for _, item := range result.Contents {
		existingFilePaths = append(existingFilePaths, *item.Key)
	}

	return existingFilePaths, nil
}

// Delete file from bucker by file name
func (s *S3ManagerUtil) DeleteFile(
	ctx context.Context,
	bucketName string,
	filePath string,
) error {
	_, err := s.s3Client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(bucketName), // s3 bucket name
		Key:    aws.String(filePath),   // file name
	})
	if err != nil {
		LogError(ctx, fmt.Errorf(`err in deleting file from bucket: %w`, err))

		return err
	}

	return nil
}

// FileExists checks if a file exists in the specified bucket and path
func (s *S3ManagerUtil) FileExists(
	ctx context.Context,
	bucketName string,
	filePath string,
) (bool, error) {
	_, err := s.s3Client.HeadObject(ctx, &s3.HeadObjectInput{
		Bucket: aws.String(bucketName),
		Key:    aws.String(filePath),
	})
	if err != nil {
		var apiErr smithy.APIError
		if errors.As(err, &apiErr) && apiErr.ErrorCode() == "NotFound" {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

// GetFileStream returns a stream reader and object metadata for the requested S3 object.
func (s *S3ManagerUtil) GetFileStream(
	ctx context.Context,
	bucketName string,
	filePath string,
) (*S3FileStream, error) {
	result, err := s.s3Client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(bucketName),
		Key:    aws.String(filePath),
	})
	if err != nil {
		LogError(ctx, fmt.Errorf("err in getting s3 object stream: %w", err))
		return nil, err
	}

	return &S3FileStream{
		Body:          result.Body,
		ContentType:   aws.ToString(result.ContentType),
		ContentLength: result.ContentLength,
		ETag:          aws.ToString(result.ETag),
	}, nil
}

// UploadStreamToS3 uploads a raw stream directly to S3 without buffering in memory.
func (s *S3ManagerUtil) UploadStreamToS3(
	ctx context.Context,
	bucketName string,
	filePath string,
	contentType string,
	body io.Reader,
	contentLength int64,
) (*S3UploadResult, error) {
	if body == nil {
		return nil, errors.New("upload body is nil")
	}

	params := &s3.PutObjectInput{
		Bucket: aws.String(bucketName),
		Key:    aws.String(filePath),
		Body:   body,
	}

	if contentType != "" {
		params.ContentType = aws.String(contentType)
	}

	if contentLength >= 0 {
		params.ContentLength = aws.Int64(contentLength)
	}

	// new upload does not support stream on http because of checksum
	uploader := manager.NewUploader(s.s3Client)
	result, err := uploader.Upload(ctx, params)
	if err != nil {
		LogError(ctx, fmt.Errorf("err in uploading stream to s3: %w", err))
		return nil, err
	}

	LogInfo(ctx, fmt.Sprintf("stream uploaded to %s", bucketName+"/"+filePath))

	versionID := ""
	if result.VersionID != nil {
		versionID = *result.VersionID
	}
	eTag := ""
	if result.ETag != nil {
		eTag = *result.ETag
	}

	return &S3UploadResult{
		ETag:      eTag,
		VersionID: versionID,
	}, nil
}
