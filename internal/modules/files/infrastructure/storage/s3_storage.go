package storage

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/s3"
	"github.com/aws/aws-sdk-go/service/s3/s3manager"

	"maagi/internal/modules/files/application/interfaces"
	"maagi/internal/shared/domain"
)

// S3Storage implements StorageService using AWS S3 or S3-compatible storage
type S3Storage struct {
	s3Client   *s3.S3
	uploader   *s3manager.Uploader
	downloader *s3manager.Downloader
	session    *session.Session
	region     string
	endpoint   string
	disableACL bool
	logger     domain.Logger
}

// S3Config represents S3 configuration
type S3Config struct {
	Region          string `json:"region"`
	Endpoint        string `json:"endpoint,omitempty"` // For S3-compatible services
	AccessKeyID     string `json:"access_key_id"`
	SecretAccessKey string `json:"secret_access_key"`
	UseSSL          bool   `json:"use_ssl"`
	ForcePathStyle  bool   `json:"force_path_style"`        // Required for MinIO and some S3-compatible services
	DisableACL      bool   `json:"disable_acl"`             // Disable object-level ACLs (required for Hetzner Object Storage)
	SessionToken    string `json:"session_token,omitempty"` // For temporary credentials
}

// NewS3Storage creates a new S3 storage service
func NewS3Storage(config S3Config, logger domain.Logger) (*S3Storage, error) {
	// Create AWS config
	awsConfig := &aws.Config{
		Region: aws.String(config.Region),
	}

	// Set up credentials
	if config.AccessKeyID != "" && config.SecretAccessKey != "" {
		awsConfig.Credentials = credentials.NewStaticCredentials(
			config.AccessKeyID,
			config.SecretAccessKey,
			config.SessionToken,
		)
	}

	// Configure for S3-compatible services (like MinIO)
	if config.Endpoint != "" {
		awsConfig.Endpoint = aws.String(config.Endpoint)
		awsConfig.S3ForcePathStyle = aws.Bool(config.ForcePathStyle)

		// Disable SSL if specified
		if !config.UseSSL {
			awsConfig.DisableSSL = aws.Bool(true)
		}
	}

	// Create session
	sess, err := session.NewSession(awsConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create S3 session: %w", err)
	}

	// Create S3 client
	s3Client := s3.New(sess)

	return &S3Storage{
		s3Client:   s3Client,
		uploader:   s3manager.NewUploader(sess),
		downloader: s3manager.NewDownloader(sess),
		session:    sess,
		region:     config.Region,
		endpoint:   config.Endpoint,
		disableACL: config.DisableACL,
		logger:     logger,
	}, nil
}

// UploadFile uploads a file to S3 storage with tenant-aware path structure
func (s *S3Storage) UploadFile(ctx context.Context, req interfaces.UploadRequest) (*interfaces.UploadResult, error) {
	// Generate secure, tenant-aware storage path
	storagePath := s.generateSecureStoragePath(req)

	// Prepare metadata
	metadata := make(map[string]*string)
	for key, value := range req.Metadata {
		metadata[key] = aws.String(value)
	}

	// Add security metadata
	metadata["tenant-id"] = aws.String(req.Metadata["tenant_id"])
	metadata["uploaded-by"] = aws.String(req.Metadata["uploaded_by"])
	metadata["upload-timestamp"] = aws.String(time.Now().UTC().Format(time.RFC3339))

	// Set up upload input
	uploadInput := &s3manager.UploadInput{
		Bucket:      aws.String(req.BucketName),
		Key:         aws.String(storagePath),
		Body:        req.Content,
		ContentType: aws.String(req.ContentType),
		Metadata:    metadata,
	}

	// Set ACL based on request (skip for providers that don't support object-level ACLs, e.g. Hetzner)
	if !s.disableACL {
		if req.ACL != "" {
			uploadInput.ACL = aws.String(req.ACL)
		} else {
			uploadInput.ACL = aws.String("private") // Default to private
		}
	}

	// Upload the file
	result, err := s.uploader.UploadWithContext(ctx, uploadInput)
	if err != nil {
		if s.logger != nil {
			s.logger.Error("Failed to upload file to S3",
				domain.Field{Key: "bucket", Value: req.BucketName},
				domain.Field{Key: "storage_path", Value: storagePath},
				domain.Field{Key: "tenant_id", Value: req.Metadata["tenant_id"]},
				domain.Field{Key: "error", Value: err.Error()})
		}
		return nil, fmt.Errorf("failed to upload file to S3: %w", err)
	}

	if s.logger != nil {
		s.logger.Info("File uploaded successfully to S3",
			domain.Field{Key: "bucket", Value: req.BucketName},
			domain.Field{Key: "storage_path", Value: storagePath},
			domain.Field{Key: "tenant_id", Value: req.Metadata["tenant_id"]},
			domain.Field{Key: "url", Value: result.Location})
	}

	// Return full S3 URI path so download/delete can extract bucket
	fullStoragePath := fmt.Sprintf("s3://%s/%s", req.BucketName, storagePath)

	return &interfaces.UploadResult{
		StoragePath: fullStoragePath,
		URL:         result.Location,
		ETag:        aws.StringValue(result.ETag),
		Size:        req.FileSize,
	}, nil
}

// DownloadFile downloads a file from S3 storage with security validation
func (s *S3Storage) DownloadFile(ctx context.Context, storagePath string) (io.ReadCloser, error) {
	// Extract bucket from storage path or use metadata
	bucketName, objectKey := s.parseStoragePath(storagePath)

	// Get object
	result, err := s.s3Client.GetObjectWithContext(ctx, &s3.GetObjectInput{
		Bucket: aws.String(bucketName),
		Key:    aws.String(objectKey),
	})
	if err != nil {
		if s.logger != nil {
			s.logger.Error("Failed to download file from S3",
				domain.Field{Key: "storage_path", Value: storagePath},
				domain.Field{Key: "error", Value: err.Error()})
		}
		return nil, fmt.Errorf("failed to download file from S3: %w", err)
	}

	if s.logger != nil {
		s.logger.Info("File downloaded successfully from S3",
			domain.Field{Key: "storage_path", Value: storagePath})
	}

	return result.Body, nil
}

// DeleteFile deletes a file from S3 storage
func (s *S3Storage) DeleteFile(ctx context.Context, storagePath string) error {
	bucketName, objectKey := s.parseStoragePath(storagePath)

	_, err := s.s3Client.DeleteObjectWithContext(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(bucketName),
		Key:    aws.String(objectKey),
	})
	if err != nil {
		if s.logger != nil {
			s.logger.Error("Failed to delete file from S3",
				domain.Field{Key: "storage_path", Value: storagePath},
				domain.Field{Key: "error", Value: err.Error()})
		}
		return fmt.Errorf("failed to delete file from S3: %w", err)
	}

	if s.logger != nil {
		s.logger.Info("File deleted successfully from S3",
			domain.Field{Key: "storage_path", Value: storagePath})
	}

	return nil
}

// GetFileURL generates a pre-signed URL for accessing a file
func (s *S3Storage) GetFileURL(ctx context.Context, storagePath string, expiry time.Duration) (string, error) {
	bucketName, objectKey := s.parseStoragePath(storagePath)

	req, _ := s.s3Client.GetObjectRequest(&s3.GetObjectInput{
		Bucket: aws.String(bucketName),
		Key:    aws.String(objectKey),
	})

	url, err := req.Presign(expiry)
	if err != nil {
		if s.logger != nil {
			s.logger.Error("Failed to generate pre-signed URL",
				domain.Field{Key: "storage_path", Value: storagePath},
				domain.Field{Key: "error", Value: err.Error()})
		}
		return "", fmt.Errorf("failed to generate pre-signed URL: %w", err)
	}

	return url, nil
}

// CopyFile copies a file within S3 storage
func (s *S3Storage) CopyFile(ctx context.Context, sourcePath, destPath string) error {
	sourceBucket, sourceKey := s.parseStoragePath(sourcePath)
	destBucket, destKey := s.parseStoragePath(destPath)

	copySource := fmt.Sprintf("%s/%s", sourceBucket, sourceKey)

	_, err := s.s3Client.CopyObjectWithContext(ctx, &s3.CopyObjectInput{
		Bucket:     aws.String(destBucket),
		Key:        aws.String(destKey),
		CopySource: aws.String(copySource),
	})
	if err != nil {
		if s.logger != nil {
			s.logger.Error("Failed to copy file in S3",
				domain.Field{Key: "source_path", Value: sourcePath},
				domain.Field{Key: "dest_path", Value: destPath},
				domain.Field{Key: "error", Value: err.Error()})
		}
		return fmt.Errorf("failed to copy file in S3: %w", err)
	}

	return nil
}

// FileExists checks if a file exists in S3 storage
func (s *S3Storage) FileExists(ctx context.Context, storagePath string) (bool, error) {
	bucketName, objectKey := s.parseStoragePath(storagePath)

	_, err := s.s3Client.HeadObjectWithContext(ctx, &s3.HeadObjectInput{
		Bucket: aws.String(bucketName),
		Key:    aws.String(objectKey),
	})
	if err != nil {
		// Check if it's a "not found" error
		if strings.Contains(err.Error(), "NotFound") || strings.Contains(err.Error(), "404") {
			return false, nil
		}
		return false, fmt.Errorf("failed to check file existence in S3: %w", err)
	}

	return true, nil
}

// GetFileInfo gets information about a file in S3 storage
func (s *S3Storage) GetFileInfo(ctx context.Context, storagePath string) (*interfaces.FileInfo, error) {
	bucketName, objectKey := s.parseStoragePath(storagePath)

	result, err := s.s3Client.HeadObjectWithContext(ctx, &s3.HeadObjectInput{
		Bucket: aws.String(bucketName),
		Key:    aws.String(objectKey),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get file info from S3: %w", err)
	}

	// Convert metadata from *string to string
	metadata := make(map[string]string)
	for key, value := range result.Metadata {
		if value != nil {
			metadata[key] = *value
		}
	}

	return &interfaces.FileInfo{
		Name:         filepath.Base(objectKey),
		Size:         aws.Int64Value(result.ContentLength),
		LastModified: aws.TimeValue(result.LastModified),
		ContentType:  aws.StringValue(result.ContentType),
		ETag:         aws.StringValue(result.ETag),
		Metadata:     metadata,
	}, nil
}

// generateSecureStoragePath creates a tenant-aware, secure storage path
func (s *S3Storage) generateSecureStoragePath(req interfaces.UploadRequest) string {
	tenantID := req.Metadata["tenant_id"]
	category := req.Metadata["category"]
	if category == "" {
		category = "general"
	}

	// Create unique filename to prevent collisions
	hasher := md5.New()
	hasher.Write([]byte(fmt.Sprintf("%s-%s-%d", req.FileName, tenantID, time.Now().UnixNano())))
	hash := hex.EncodeToString(hasher.Sum(nil))[:8]

	// Get file extension
	ext := filepath.Ext(req.FileName)
	baseFileName := strings.TrimSuffix(req.FileName, ext)

	// Clean filename for security
	cleanFileName := s.sanitizeFileName(baseFileName)

	// Structure: tenants/{tenant_id}/{category}/{year}/{month}/{day}/{hash}_{filename}{ext}
	now := time.Now().UTC()
	return fmt.Sprintf("tenants/%s/%s/%04d/%02d/%02d/%s_%s%s",
		tenantID,
		category,
		now.Year(),
		now.Month(),
		now.Day(),
		hash,
		cleanFileName,
		ext)
}

// parseStoragePath extracts bucket and object key from storage path
func (s *S3Storage) parseStoragePath(storagePath string) (bucket, key string) {
	// If the path contains bucket information, parse it
	if strings.Contains(storagePath, "://") {
		// Format: s3://bucket-name/path/to/object
		parts := strings.SplitN(storagePath, "://", 2)
		if len(parts) == 2 {
			pathParts := strings.SplitN(parts[1], "/", 2)
			if len(pathParts) == 2 {
				return pathParts[0], pathParts[1]
			}
		}
	}

	// Default: assume it's just the object key and use a default bucket
	// This will need to be configured based on your setup
	return "default-bucket", storagePath
}

// sanitizeFileName removes potentially dangerous characters from filename
func (s *S3Storage) sanitizeFileName(filename string) string {
	// Replace spaces and special characters
	filename = strings.ReplaceAll(filename, " ", "_")
	filename = strings.ReplaceAll(filename, "..", "_")

	// Remove or replace other potentially problematic characters
	allowedChars := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-_."
	var result strings.Builder

	for _, char := range filename {
		if strings.ContainsRune(allowedChars, char) {
			result.WriteRune(char)
		} else {
			result.WriteRune('_')
		}
	}

	return result.String()
}

// ValidateTenantAccess validates that the file belongs to the requesting tenant
func (s *S3Storage) ValidateTenantAccess(ctx context.Context, storagePath string, tenantID string) error {
	// Check if the storage path contains the tenant ID
	if !strings.Contains(storagePath, fmt.Sprintf("tenants/%s/", tenantID)) {
		return fmt.Errorf("cross-tenant access denied: file does not belong to tenant %s", tenantID)
	}

	// Additional validation: check metadata
	info, err := s.GetFileInfo(ctx, storagePath)
	if err != nil {
		return fmt.Errorf("failed to validate tenant access: %w", err)
	}

	if fileTenantID, exists := info.Metadata["tenant-id"]; exists && fileTenantID != tenantID {
		return fmt.Errorf("cross-tenant access denied: metadata tenant %s does not match %s", fileTenantID, tenantID)
	}

	return nil
}

// GetS3Client returns the underlying S3 client for advanced operations
func (s *S3Storage) GetS3Client() *s3.S3 {
	return s.s3Client
}
