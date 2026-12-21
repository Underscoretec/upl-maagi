package storage

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"maagi/internal/modules/files/application/interfaces"
	"maagi/internal/shared/domain"
)

// LocalStorage implements StorageService using local filesystem
type LocalStorage struct {
	basePath string
	baseURL  string
	logger   domain.Logger
}

// ProviderName names the storage backend recorded on each file.
func (s *LocalStorage) ProviderName() string { return "local" }

// LocalStorageConfig represents local storage configuration
type LocalStorageConfig struct {
	BasePath string `json:"base_path"`
	BaseURL  string `json:"base_url"`
}

// NewLocalStorage creates a new local storage service
func NewLocalStorage(config LocalStorageConfig, logger domain.Logger) (*LocalStorage, error) {
	// Ensure base path exists
	if err := os.MkdirAll(config.BasePath, 0755); err != nil {
		return nil, fmt.Errorf("failed to create base path: %w", err)
	}

	return &LocalStorage{
		basePath: config.BasePath,
		baseURL:  config.BaseURL,
		logger:   logger,
	}, nil
}

// UploadFile uploads a file to local storage
func (s *LocalStorage) UploadFile(ctx context.Context, req interfaces.UploadRequest) (*interfaces.UploadResult, error) {
	// Generate tenant-aware storage path
	storagePath := generateStoragePath(req)
	fullPath := filepath.Join(s.basePath, req.BucketName, storagePath)

	// Ensure directory exists
	dir := filepath.Dir(fullPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create directory: %w", err)
	}

	// Create the file
	file, err := os.Create(fullPath)
	if err != nil {
		return nil, fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()

	// Copy content to file
	size, err := io.Copy(file, req.Content)
	if err != nil {
		// Clean up on error
		os.Remove(fullPath)
		return nil, fmt.Errorf("failed to write file content: %w", err)
	}

	// Generate URL for the uploaded file
	url := s.generateFileURL(req.BucketName, storagePath)

	if s.logger != nil {
		s.logger.Info("File uploaded successfully to local storage",
			domain.Field{Key: "bucket", Value: req.BucketName},
			domain.Field{Key: "storage_path", Value: storagePath},
			domain.Field{Key: "size", Value: size})
	}

	// Return storage path prefixed with bucket so callers can parse bucket/object
	fullStoragePath := fmt.Sprintf("%s/%s", req.BucketName, storagePath)

	return &interfaces.UploadResult{
		StoragePath: fullStoragePath,
		URL:         url,
		ETag:        fmt.Sprintf("%d-%d", size, time.Now().Unix()),
		Size:        size,
	}, nil
}

// DownloadFile downloads a file from local storage
func (s *LocalStorage) DownloadFile(ctx context.Context, storagePath string) (io.ReadCloser, error) {
	fullPath := filepath.Join(s.basePath, storagePath)

	file, err := os.Open(fullPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("file not found: %s", storagePath)
		}
		return nil, fmt.Errorf("failed to open file: %w", err)
	}

	return file, nil
}

// DeleteFile deletes a file from local storage
func (s *LocalStorage) DeleteFile(ctx context.Context, storagePath string) error {
	fullPath := filepath.Join(s.basePath, storagePath)

	err := os.Remove(fullPath)
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to delete file: %w", err)
	}

	if s.logger != nil {
		s.logger.Info("File deleted from local storage",
			domain.Field{Key: "storage_path", Value: storagePath})
	}

	return nil
}

// GetFileURL gets a URL for accessing a file
func (s *LocalStorage) GetFileURL(ctx context.Context, storagePath string, expiry time.Duration) (string, error) {
	// For local storage, we don't support expiring URLs
	// In a production system, you might want to generate signed URLs
	return s.generateFileURLFromPath(storagePath), nil
}

// CopyFile copies a file within local storage
func (s *LocalStorage) CopyFile(ctx context.Context, sourcePath, destPath string) error {
	sourceFullPath := filepath.Join(s.basePath, sourcePath)
	destFullPath := filepath.Join(s.basePath, destPath)

	// Ensure destination directory exists
	dir := filepath.Dir(destFullPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create destination directory: %w", err)
	}

	// Open source file
	sourceFile, err := os.Open(sourceFullPath)
	if err != nil {
		return fmt.Errorf("failed to open source file: %w", err)
	}
	defer sourceFile.Close()

	// Create destination file
	destFile, err := os.Create(destFullPath)
	if err != nil {
		return fmt.Errorf("failed to create destination file: %w", err)
	}
	defer destFile.Close()

	// Copy content
	_, err = io.Copy(destFile, sourceFile)
	if err != nil {
		// Clean up on error
		os.Remove(destFullPath)
		return fmt.Errorf("failed to copy file content: %w", err)
	}

	return nil
}

// FileExists checks if a file exists in local storage
func (s *LocalStorage) FileExists(ctx context.Context, storagePath string) (bool, error) {
	fullPath := filepath.Join(s.basePath, storagePath)

	_, err := os.Stat(fullPath)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, fmt.Errorf("failed to check file existence: %w", err)
	}

	return true, nil
}

// GetFileInfo gets information about a file in local storage
func (s *LocalStorage) GetFileInfo(ctx context.Context, storagePath string) (*interfaces.FileInfo, error) {
	fullPath := filepath.Join(s.basePath, storagePath)

	stat, err := os.Stat(fullPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("file not found: %s", storagePath)
		}
		return nil, fmt.Errorf("failed to get file info: %w", err)
	}

	return &interfaces.FileInfo{
		Name:         stat.Name(),
		Size:         stat.Size(),
		LastModified: stat.ModTime(),
		ContentType:  "application/octet-stream", // We don't store content type in local storage
		ETag:         fmt.Sprintf("%d-%d", stat.Size(), stat.ModTime().Unix()),
		Metadata:     make(map[string]string),
	}, nil
}

// ValidateTenantAccess validates that a tenant has access to a file
func (s *LocalStorage) ValidateTenantAccess(ctx context.Context, storagePath string, tenantID string) error {
	// For local storage, we validate based on path structure
	// Expected path format: bucket/tenants/{tenant-id}/...
	// or just: {bucket}/{tenant-id}/...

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

// generateFileURL generates a public URL for a file
func (s *LocalStorage) generateFileURL(bucketName, objectName string) string {
	return fmt.Sprintf("%s/%s/%s", strings.TrimRight(s.baseURL, "/"), bucketName, objectName)
}

// generateFileURLFromPath generates a URL from full storage path
func (s *LocalStorage) generateFileURLFromPath(storagePath string) string {
	return fmt.Sprintf("%s/%s", strings.TrimRight(s.baseURL, "/"), storagePath)
}
