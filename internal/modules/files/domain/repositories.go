package domain

import (
	"context"

	"maagi/internal/shared/domain"
)

// FileRepository defines the interface for file data access
type FileRepository interface {
	// Create creates a new file record
	Create(ctx context.Context, file *File) error

	// GetByID retrieves a file by its ID
	GetByID(ctx context.Context, id domain.ID) (*File, error)

	// GetByFileName retrieves a file by its file name
	GetByFileName(ctx context.Context, fileName string) (*File, error)

	// GetByEntity retrieves files associated with a specific entity
	GetByEntity(ctx context.Context, entityType string, entityID domain.ID, tenantID domain.ID) ([]*File, error)

	// GetByCategory retrieves files by category for a tenant
	GetByCategory(ctx context.Context, category FileCategory, tenantID domain.ID, limit, offset int) ([]*File, error)

	// GetByUploader retrieves files uploaded by a specific user
	GetByUploader(ctx context.Context, uploaderID, tenantID domain.ID, limit, offset int) ([]*File, error)

	// Update updates a file record
	Update(ctx context.Context, file *File) error

	// Delete soft deletes a file record
	Delete(ctx context.Context, id domain.ID) error

	// HardDelete permanently deletes a file record
	HardDelete(ctx context.Context, id domain.ID) error

	// ListByTenant lists all files for a tenant with pagination
	ListByTenant(ctx context.Context, tenantID domain.ID, limit, offset int) ([]*File, error)

	// GetExpiredFiles retrieves files that have expired
	GetExpiredFiles(ctx context.Context) ([]*File, error)

	// GetQuarantinedFiles retrieves files in quarantine
	GetQuarantinedFiles(ctx context.Context, tenantID domain.ID) ([]*File, error)

	// GetUsageStatsByTenant gets file usage statistics for a tenant
	GetUsageStatsByTenant(ctx context.Context, tenantID domain.ID) (*FileUsageStats, error)
}

// FileUsageStats represents file usage statistics
type FileUsageStats struct {
	TenantID      domain.ID `json:"tenant_id"`
	TotalFiles    int64     `json:"total_files"`
	TotalSize     int64     `json:"total_size"`
	ImageCount    int64     `json:"image_count"`
	ImageSize     int64     `json:"image_size"`
	DocumentCount int64     `json:"document_count"`
	DocumentSize  int64     `json:"document_size"`
	VideoCount    int64     `json:"video_count"`
	VideoSize     int64     `json:"video_size"`
	OtherCount    int64     `json:"other_count"`
	OtherSize     int64     `json:"other_size"`
}
