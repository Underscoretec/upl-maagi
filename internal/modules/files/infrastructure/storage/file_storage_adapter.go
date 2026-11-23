package storage

import (
	"bytes"
	"context"
	"fmt"
	"io/ioutil"
	"time"

	filesInterfaces "maagi/internal/modules/files/application/interfaces"
)

// FileStorageAdapter adapts the internal StorageService to the shared domain FileStorageService
type FileStorageAdapter struct {
	storage filesInterfaces.StorageService
	bucket  string
}

// errStorageNotConfigured is returned when adapter methods are called but the
// inner storage backend was nil at construction. Prevents nil-pointer panics
// in background services (e.g., ResultCleanupService) when storage isn't ready.
var errStorageNotConfigured = fmt.Errorf("file storage backend is not configured")

// NewFileStorageAdapter creates a new adapter
func NewFileStorageAdapter(s filesInterfaces.StorageService, bucket string) *FileStorageAdapter {
	return &FileStorageAdapter{storage: s, bucket: bucket}
}

// Upload uploads bytes and returns the storage path
func (a *FileStorageAdapter) Upload(ctx context.Context, filename string, content []byte) (string, error) {
	if a.storage == nil {
		return "", errStorageNotConfigured
	}
	req := filesInterfaces.UploadRequest{
		FileName:    filename,
		ContentType: "application/octet-stream",
		FileSize:    int64(len(content)),
		Content:     bytes.NewReader(content),
		BucketName:  a.bucket,
		ACL:         "private",
		Metadata:    map[string]string{},
	}

	res, err := a.storage.UploadFile(ctx, req)
	if err != nil {
		return "", fmt.Errorf("adapter upload failed: %w", err)
	}

	// Compose storage path: if UploadResult.StoragePath already includes bucket or s3://, return as-is
	sp := res.StoragePath
	if sp == "" {
		// fallback: use bucket + filename
		sp = fmt.Sprintf("%s/%s", a.bucket, filename)
	}

	return sp, nil
}

// Download downloads file content as []byte
func (a *FileStorageAdapter) Download(ctx context.Context, filename string) ([]byte, error) {
	if a.storage == nil {
		return nil, errStorageNotConfigured
	}
	reader, err := a.storage.DownloadFile(ctx, filename)
	if err != nil {
		return nil, fmt.Errorf("adapter download failed: %w", err)
	}
	defer reader.Close()

	data, err := ioutil.ReadAll(reader)
	if err != nil {
		return nil, fmt.Errorf("failed to read downloaded data: %w", err)
	}

	return data, nil
}

// Delete removes a file
func (a *FileStorageAdapter) Delete(ctx context.Context, filename string) error {
	if a.storage == nil {
		return errStorageNotConfigured
	}
	return a.storage.DeleteFile(ctx, filename)
}

// GeneratePresignedURL generates a presigned URL for the file
func (a *FileStorageAdapter) GeneratePresignedURL(ctx context.Context, filename string, expiration int) (string, error) {
	if a.storage == nil {
		return "", errStorageNotConfigured
	}
	expiry := time.Duration(expiration) * time.Second
	return a.storage.GetFileURL(ctx, filename, expiry)
}
