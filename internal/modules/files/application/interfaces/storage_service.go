package interfaces

import (
	"context"
	"io"
	"time"
)

// StorageService defines the interface for file storage operations
type StorageService interface {
	// UploadFile uploads a file to storage and returns the storage path and URL
	UploadFile(ctx context.Context, req UploadRequest) (*UploadResult, error)

	// DownloadFile downloads a file from storage
	DownloadFile(ctx context.Context, storagePath string) (io.ReadCloser, error)

	// DeleteFile deletes a file from storage
	DeleteFile(ctx context.Context, storagePath string) error

	// GetFileURL gets a URL for accessing a file (may be temporary)
	GetFileURL(ctx context.Context, storagePath string, expiry time.Duration) (string, error)

	// CopyFile copies a file within storage
	CopyFile(ctx context.Context, sourcePath, destPath string) error

	// FileExists checks if a file exists in storage
	FileExists(ctx context.Context, storagePath string) (bool, error)

	// GetFileInfo gets information about a file in storage
	GetFileInfo(ctx context.Context, storagePath string) (*FileInfo, error)

	// ValidateTenantAccess validates that a tenant has access to a file
	ValidateTenantAccess(ctx context.Context, storagePath string, tenantID string) error
}

// UploadRequest represents a file upload request
type UploadRequest struct {
	FileName    string
	ContentType string
	FileSize    int64
	Content     io.Reader
	BucketName  string
	ACL         string // public-read, private, etc.
	Metadata    map[string]string
}

// UploadResult represents the result of a file upload
type UploadResult struct {
	StoragePath string
	URL         string
	ETag        string
	Size        int64
}

// FileInfo represents information about a file in storage
type FileInfo struct {
	Name         string
	Size         int64
	LastModified time.Time
	ContentType  string
	ETag         string
	Metadata     map[string]string
}

// ImageProcessingService defines the interface for image processing operations
type ImageProcessingService interface {
	// ProcessImage processes an uploaded image (resize, thumbnails, etc.)
	ProcessImage(ctx context.Context, req ImageProcessingRequest) (*ImageProcessingResult, error)

	// CreateThumbnail creates a thumbnail for an image
	CreateThumbnail(ctx context.Context, imageData io.Reader, width, height int, format string) (io.Reader, error)

	// GetImageDimensions gets the dimensions of an image
	GetImageDimensions(ctx context.Context, imageData io.Reader) (width int, height int, err error)

	// OptimizeImage optimizes an image for web usage
	OptimizeImage(ctx context.Context, imageData io.Reader, quality int) (io.Reader, error)
}

// ImageProcessingRequest represents an image processing request
type ImageProcessingRequest struct {
	OriginalData    io.Reader
	CreateThumbnail bool
	ThumbnailWidth  int
	ThumbnailHeight int
	OptimizeQuality int
	OutputFormat    string // jpeg, png, webp
}

// ImageProcessingResult represents the result of image processing
type ImageProcessingResult struct {
	Width         int
	Height        int
	ProcessedData io.Reader
	ThumbnailData io.Reader
	ThumbnailPath string
}

// FileValidationService defines the interface for file validation
type FileValidationService interface {
	// ValidateFile validates a file before upload
	ValidateFile(ctx context.Context, req FileValidationRequest) (*FileValidationResult, error)

	// ScanForVirus scans a file for viruses (if virus scanning is enabled)
	ScanForVirus(ctx context.Context, fileData io.Reader) (*VirusScanResult, error)

	// CalculateChecksum calculates a checksum for a file
	CalculateChecksum(ctx context.Context, fileData io.Reader) (string, error)
}

// FileValidationRequest represents a file validation request
type FileValidationRequest struct {
	FileName     string
	ContentType  string
	FileSize     int64
	Category     string
	MaxSize      int64
	AllowedTypes []string
}

// FileValidationResult represents the result of file validation
type FileValidationResult struct {
	IsValid      bool
	ErrorMessage string
	Checksum     string
	ActualType   string
}

// VirusScanResult represents the result of a virus scan
type VirusScanResult struct {
	IsClean     bool
	ThreatFound string
	ScanDetails string
}
