package storage

import (
	"context"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"

	"maagi/internal/modules/files/application/interfaces"
	"maagi/internal/shared/domain"
)

// MinIOStorage implements StorageService using MinIO/S3
type MinIOStorage struct {
	client   *minio.Client
	endpoint string
	useSSL   bool
	logger   domain.Logger
}

// MinIOConfig represents MinIO configuration
type MinIOConfig struct {
	Endpoint        string `json:"endpoint"`
	AccessKeyID     string `json:"access_key_id"`
	SecretAccessKey string `json:"secret_access_key"`
	UseSSL          bool   `json:"use_ssl"`
	Region          string `json:"region"`
}

// NewMinIOStorage creates a new MinIO storage service
func NewMinIOStorage(config MinIOConfig, logger domain.Logger) (*MinIOStorage, error) {
	client, err := minio.New(config.Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(config.AccessKeyID, config.SecretAccessKey, ""),
		Secure: config.UseSSL,
		Region: config.Region,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create MinIO client: %w", err)
	}

	return &MinIOStorage{
		client:   client,
		endpoint: config.Endpoint,
		useSSL:   config.UseSSL,
		logger:   logger,
	}, nil
}

// UploadFile uploads a file to MinIO storage
func (s *MinIOStorage) UploadFile(ctx context.Context, req interfaces.UploadRequest) (*interfaces.UploadResult, error) {
	// Ensure bucket exists
	if err := s.ensureBucketExists(ctx, req.BucketName); err != nil {
		return nil, fmt.Errorf("failed to ensure bucket exists: %w", err)
	}

	// Generate tenant-aware storage path
	storagePath := generateStoragePath(req)

	// Set upload options
	opts := minio.PutObjectOptions{
		ContentType:  req.ContentType,
		UserMetadata: req.Metadata,
	}

	// Set ACL if specified
	if req.ACL != "" {
		// MinIO uses canned ACLs differently than AWS S3
		switch req.ACL {
		case "public-read":
			// For public read, we'll need to set bucket policy separately
			// This is a simplified implementation
		case "private":
			// Private is the default
		}
	}

	// Upload the file
	info, err := s.client.PutObject(ctx, req.BucketName, storagePath, req.Content, req.FileSize, opts)
	if err != nil {
		if s.logger != nil {
			s.logger.Error("Failed to upload file to MinIO",
				domain.Field{Key: "bucket", Value: req.BucketName},
				domain.Field{Key: "storage_path", Value: storagePath},
				domain.Field{Key: "error", Value: err.Error()})
		}
		return nil, fmt.Errorf("failed to upload file: %w", err)
	}

	// Generate URL for the uploaded file
	url := s.generateFileURL(req.BucketName, storagePath)

	if s.logger != nil {
		s.logger.Info("File uploaded successfully to MinIO",
			domain.Field{Key: "bucket", Value: req.BucketName},
			domain.Field{Key: "storage_path", Value: storagePath},
			domain.Field{Key: "size", Value: info.Size})
	}

	// Return storage path prefixed with bucket so callers can parse bucket/object
	fullStoragePath := fmt.Sprintf("%s/%s", req.BucketName, storagePath)

	return &interfaces.UploadResult{
		StoragePath: fullStoragePath,
		URL:         url,
		ETag:        info.ETag,
		Size:        info.Size,
	}, nil
}

// DownloadFile downloads a file from MinIO storage
func (s *MinIOStorage) DownloadFile(ctx context.Context, storagePath string) (io.ReadCloser, error) {
	parts := strings.SplitN(storagePath, "/", 2)
	if len(parts) != 2 {
		return nil, fmt.Errorf("invalid storage path format: %s", storagePath)
	}

	bucketName := parts[0]
	objectName := parts[1]

	object, err := s.client.GetObject(ctx, bucketName, objectName, minio.GetObjectOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to download file: %w", err)
	}

	return object, nil
}

// DeleteFile deletes a file from MinIO storage
func (s *MinIOStorage) DeleteFile(ctx context.Context, storagePath string) error {
	parts := strings.SplitN(storagePath, "/", 2)
	if len(parts) != 2 {
		return fmt.Errorf("invalid storage path format: %s", storagePath)
	}

	bucketName := parts[0]
	objectName := parts[1]

	err := s.client.RemoveObject(ctx, bucketName, objectName, minio.RemoveObjectOptions{})
	if err != nil {
		return fmt.Errorf("failed to delete file: %w", err)
	}

	if s.logger != nil {
		s.logger.Info("File deleted from MinIO",
			domain.Field{Key: "storage_path", Value: storagePath})
	}

	return nil
}

// GetFileURL gets a presigned URL for accessing a file
func (s *MinIOStorage) GetFileURL(ctx context.Context, storagePath string, expiry time.Duration) (string, error) {
	parts := strings.SplitN(storagePath, "/", 2)
	if len(parts) != 2 {
		return "", fmt.Errorf("invalid storage path format: %s", storagePath)
	}

	bucketName := parts[0]
	objectName := parts[1]

	presignedURL, err := s.client.PresignedGetObject(ctx, bucketName, objectName, expiry, nil)
	if err != nil {
		return "", fmt.Errorf("failed to generate presigned URL: %w", err)
	}

	return presignedURL.String(), nil
}

// CopyFile copies a file within MinIO storage
func (s *MinIOStorage) CopyFile(ctx context.Context, sourcePath, destPath string) error {
	sourceParts := strings.SplitN(sourcePath, "/", 2)
	destParts := strings.SplitN(destPath, "/", 2)

	if len(sourceParts) != 2 || len(destParts) != 2 {
		return fmt.Errorf("invalid storage path format")
	}

	sourceBucket := sourceParts[0]
	sourceObject := sourceParts[1]
	destBucket := destParts[0]
	destObject := destParts[1]

	// Ensure destination bucket exists
	if err := s.ensureBucketExists(ctx, destBucket); err != nil {
		return fmt.Errorf("failed to ensure destination bucket exists: %w", err)
	}

	src := minio.CopySrcOptions{
		Bucket: sourceBucket,
		Object: sourceObject,
	}

	dst := minio.CopyDestOptions{
		Bucket: destBucket,
		Object: destObject,
	}

	_, err := s.client.CopyObject(ctx, dst, src)
	if err != nil {
		return fmt.Errorf("failed to copy file: %w", err)
	}

	return nil
}

// FileExists checks if a file exists in MinIO storage
func (s *MinIOStorage) FileExists(ctx context.Context, storagePath string) (bool, error) {
	parts := strings.SplitN(storagePath, "/", 2)
	if len(parts) != 2 {
		return false, fmt.Errorf("invalid storage path format: %s", storagePath)
	}

	bucketName := parts[0]
	objectName := parts[1]

	_, err := s.client.StatObject(ctx, bucketName, objectName, minio.StatObjectOptions{})
	if err != nil {
		// Check if the error is "object not found"
		if minio.ToErrorResponse(err).Code == "NoSuchKey" {
			return false, nil
		}
		return false, fmt.Errorf("failed to check if file exists: %w", err)
	}

	return true, nil
}

// GetFileInfo gets information about a file in MinIO storage
func (s *MinIOStorage) GetFileInfo(ctx context.Context, storagePath string) (*interfaces.FileInfo, error) {
	parts := strings.SplitN(storagePath, "/", 2)
	if len(parts) != 2 {
		return nil, fmt.Errorf("invalid storage path format: %s", storagePath)
	}

	bucketName := parts[0]
	objectName := parts[1]

	stat, err := s.client.StatObject(ctx, bucketName, objectName, minio.StatObjectOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to get file info: %w", err)
	}

	return &interfaces.FileInfo{
		Name:         objectName,
		Size:         stat.Size,
		LastModified: stat.LastModified,
		ContentType:  stat.ContentType,
		ETag:         stat.ETag,
		Metadata:     stat.UserMetadata,
	}, nil
}

// ValidateTenantAccess validates that a tenant has access to a file
func (s *MinIOStorage) ValidateTenantAccess(ctx context.Context, storagePath string, tenantID string) error {
	if tenantID == "" {
		return fmt.Errorf("tenant ID is required")
	}

	// Check if the path contains the tenant ID
	if !strings.Contains(storagePath, tenantID) {
		return fmt.Errorf("access denied: file does not belong to tenant %s", tenantID)
	}

	// Additional validation: ensure file exists
	exists, err := s.FileExists(ctx, storagePath)
	if err != nil {
		return fmt.Errorf("failed to check file existence: %w", err)
	}
	if !exists {
		return fmt.Errorf("file not found: %s", storagePath)
	}

	return nil
}

// ensureBucketExists creates a bucket if it doesn't exist
func (s *MinIOStorage) ensureBucketExists(ctx context.Context, bucketName string) error {
	exists, err := s.client.BucketExists(ctx, bucketName)
	if err != nil {
		return fmt.Errorf("failed to check if bucket exists: %w", err)
	}

	if !exists {
		err = s.client.MakeBucket(ctx, bucketName, minio.MakeBucketOptions{})
		if err != nil {
			return fmt.Errorf("failed to create bucket: %w", err)
		}

		if s.logger != nil {
			s.logger.Info("Created new bucket in MinIO",
				domain.Field{Key: "bucket", Value: bucketName})
		}
	}

	return nil
}

// generateFileURL generates a public URL for a file
func (s *MinIOStorage) generateFileURL(bucketName, objectName string) string {
	scheme := "http"
	if s.useSSL {
		scheme = "https"
	}
	return fmt.Sprintf("%s://%s/%s/%s", scheme, s.endpoint, bucketName, objectName)
}

// generateStoragePath generates a tenant-aware unique storage path for a file
func generateStoragePath(req interfaces.UploadRequest) string {
	now := time.Now()
	year := now.Format("2006")
	month := now.Format("01")
	day := now.Format("02")

	// Generate a unique filename
	id := domain.NewID()
	ext := filepath.Ext(req.FileName)
	fileName := fmt.Sprintf("%s%s", id.String(), ext)

	category := req.Metadata["category"]
	if category == "" {
		category = "general"
	}

	tenant := req.Metadata["tenant_id"]
	if tenant != "" {
		// Structure: tenants/{tenant}/{category}/{year}/{month}/{day}/{file}
		return fmt.Sprintf("tenants/%s/%s/%s/%s/%s/%s", tenant, category, year, month, day, fileName)
	}

	// Fallback to date-based path when tenant not provided
	return fmt.Sprintf("%s/%s/%s/%s", year, month, day, fileName)
}
