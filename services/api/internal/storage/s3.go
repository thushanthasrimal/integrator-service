package storage

import (
	"context"
	"fmt"
	"path"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/google/uuid"
	"github.com/noventra/gearhound/services/api/internal/config"
)

// S3Storage issues presigned PUT URLs for direct uploads.
type S3Storage struct {
	client    *s3.Client
	presigner *s3.PresignClient
	bucket    string
	expiry    time.Duration
}

// NewS3Storage creates S3 storage; returns nil client when bucket is unset (dev mock URLs).
func NewS3Storage(ctx context.Context, cfg *config.Config) (*S3Storage, error) {
	if cfg.S3Bucket == "" {
		return &S3Storage{bucket: "", expiry: time.Duration(cfg.S3PresignExpirySec) * time.Second}, nil
	}
	awsCfg, err := awsconfig.LoadDefaultConfig(ctx, awsconfig.WithRegion(cfg.S3Region))
	if err != nil {
		return nil, fmt.Errorf("load aws config: %w", err)
	}
	client := s3.NewFromConfig(awsCfg)
	return &S3Storage{
		client:    client,
		presigner: s3.NewPresignClient(client),
		bucket:    cfg.S3Bucket,
		expiry:    time.Duration(cfg.S3PresignExpirySec) * time.Second,
	}, nil
}

// BuildKey generates an object key under a prefix.
func (s *S3Storage) BuildKey(prefix, filename string) string {
	ext := path.Ext(filename)
	if ext == "" {
		ext = ".bin"
	}
	return fmt.Sprintf("%s/%s%s", strings.Trim(prefix, "/"), uuid.New().String(), ext)
}

// PresignPut returns a presigned PUT URL and key.
func (s *S3Storage) PresignPut(ctx context.Context, key, contentType string) (uploadURL string, expiresIn int, err error) {
	expiresIn = int(s.expiry.Seconds())
	if s.bucket == "" {
		return fmt.Sprintf("https://mock-s3.local/upload/%s", key), expiresIn, nil
	}
	out, err := s.presigner.PresignPutObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(s.bucket),
		Key:         aws.String(key),
		ContentType: aws.String(contentType),
	}, s3.WithPresignExpires(s.expiry))
	if err != nil {
		return "", 0, fmt.Errorf("presign put: %w", err)
	}
	return out.URL, expiresIn, nil
}

// PresignGet returns a time-limited HTTPS URL for reading an object.
func (s *S3Storage) PresignGet(ctx context.Context, key string) (string, error) {
	if s.bucket == "" {
		return fmt.Sprintf("https://mock-s3.local/get/%s", key), nil
	}
	if s.presigner == nil {
		return "", fmt.Errorf("s3 presigner not configured")
	}
	out, err := s.presigner.PresignGetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	}, s3.WithPresignExpires(s.expiry))
	if err != nil {
		return "", fmt.Errorf("presign get: %w", err)
	}
	return out.URL, nil
}
