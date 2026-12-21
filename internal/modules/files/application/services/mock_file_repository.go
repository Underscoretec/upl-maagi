package services

import (
	"context"
	"time"

	"maagi/internal/modules/files/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// MockFileRepository is a mock implementation of the FileRepository interface for testing
type MockFileRepository struct {
	files map[sharedDomain.ID]*domain.File
}

// NewMockFileRepository creates a new mock file repository
func NewMockFileRepository() *MockFileRepository {
	return &MockFileRepository{
		files: make(map[sharedDomain.ID]*domain.File),
	}
}

// Create creates a new file record
func (r *MockFileRepository) Create(ctx context.Context, file *domain.File) error {
	r.files[file.ID] = file
	return nil
}

// GetByID retrieves a file by its ID
func (r *MockFileRepository) GetByID(ctx context.Context, id sharedDomain.ID) (*domain.File, error) {
	file, exists := r.files[id]
	if !exists || file.FileStatus == domain.FileStatusDeleted {
		return nil, sharedDomain.NewNotFoundError("file", id.String())
	}
	return file, nil
}

// GetByFileName retrieves a file by its file name
func (r *MockFileRepository) GetByFileName(ctx context.Context, fileName string) (*domain.File, error) {
	for _, file := range r.files {
		if file.FileName == fileName && file.FileStatus != domain.FileStatusDeleted {
			return file, nil
		}
	}
	return nil, sharedDomain.NewNotFoundError("file", fileName)
}

// GetByEntity retrieves files associated with a specific entity
func (r *MockFileRepository) GetByEntity(ctx context.Context, entityType string, entityID sharedDomain.ID, tenantID sharedDomain.ID) ([]*domain.File, error) {
	var result []*domain.File

	for _, file := range r.files {
		if file.TenantID == tenantID &&
			file.EntityType != nil && *file.EntityType == entityType &&
			file.EntityID != nil && *file.EntityID == entityID &&
			file.FileStatus == domain.FileStatusActive {
			result = append(result, file)
		}
	}

	return result, nil
}

// GetByCategory retrieves files by category for a tenant
func (r *MockFileRepository) GetByCategory(ctx context.Context, category domain.FileCategory, tenantID sharedDomain.ID, limit, offset int) ([]*domain.File, error) {
	var result []*domain.File
	count := 0

	for _, file := range r.files {
		if file.TenantID == tenantID &&
			file.FileCategory == category &&
			file.FileStatus == domain.FileStatusActive {

			if count >= offset && len(result) < limit {
				result = append(result, file)
			}
			count++
		}
	}

	return result, nil
}

// GetByUploader retrieves files uploaded by a specific user
func (r *MockFileRepository) GetByUploader(ctx context.Context, uploaderID, tenantID sharedDomain.ID, limit, offset int) ([]*domain.File, error) {
	var result []*domain.File
	count := 0

	for _, file := range r.files {
		if file.TenantID == tenantID &&
			file.UploadedBy == uploaderID &&
			file.FileStatus == domain.FileStatusActive {

			if count >= offset && len(result) < limit {
				result = append(result, file)
			}
			count++
		}
	}

	return result, nil
}

// Update updates a file record
func (r *MockFileRepository) Update(ctx context.Context, file *domain.File) error {
	if _, exists := r.files[file.ID]; !exists {
		return sharedDomain.NewNotFoundError("file", file.ID.String())
	}
	r.files[file.ID] = file
	return nil
}

// Delete soft deletes a file record
func (r *MockFileRepository) Delete(ctx context.Context, id sharedDomain.ID) error {
	file, exists := r.files[id]
	if !exists {
		return sharedDomain.NewNotFoundError("file", id.String())
	}

	file.FileStatus = domain.FileStatusDeleted
	r.files[id] = file
	return nil
}

// HardDelete permanently deletes a file record
func (r *MockFileRepository) HardDelete(ctx context.Context, id sharedDomain.ID) error {
	if _, exists := r.files[id]; !exists {
		return sharedDomain.NewNotFoundError("file", id.String())
	}

	delete(r.files, id)
	return nil
}

// SearchByTenant pages a tenant's active files (filters and order are the
// SQL's; the mock only pages).
func (r *MockFileRepository) SearchByTenant(ctx context.Context, tenantID sharedDomain.ID, search domain.FileSearch) ([]*domain.File, int64, error) {
	var result []*domain.File
	var count int64

	for _, file := range r.files {
		if file.TenantID == tenantID && file.FileStatus == domain.FileStatusActive {
			if count >= int64(search.Offset) && len(result) < search.Limit {
				result = append(result, file)
			}
			count++
		}
	}

	return result, count, nil
}

// GetExpiredFiles retrieves files that have expired
func (r *MockFileRepository) GetExpiredFiles(ctx context.Context) ([]*domain.File, error) {
	var result []*domain.File
	now := time.Now()

	for _, file := range r.files {
		if file.ExpiresAt != nil &&
			file.ExpiresAt.Before(now) &&
			file.FileStatus == domain.FileStatusActive {
			result = append(result, file)
		}
	}

	return result, nil
}

// GetQuarantinedFiles retrieves files that have been deleted due to threats
// Note: "Quarantined" files are now marked as deleted when threats are detected
func (r *MockFileRepository) GetQuarantinedFiles(ctx context.Context, tenantID sharedDomain.ID) ([]*domain.File, error) {
	var result []*domain.File

	for _, file := range r.files {
		if file.TenantID == tenantID && file.FileStatus == domain.FileStatusDeleted {
			result = append(result, file)
		}
	}

	return result, nil
}

// GetUsageStatsByTenant gets file usage statistics for a tenant
func (r *MockFileRepository) GetUsageStatsByTenant(ctx context.Context, tenantID sharedDomain.ID) (*domain.FileUsageStats, error) {
	stats := &domain.FileUsageStats{
		TenantID: tenantID,
	}

	for _, file := range r.files {
		if file.TenantID == tenantID && file.FileStatus == domain.FileStatusActive {
			stats.TotalFiles++
			stats.TotalSize += file.FileSize

			switch file.FileType {
			case domain.FileTypeImage:
				stats.ImageCount++
				stats.ImageSize += file.FileSize
			case domain.FileTypeDocument:
				stats.DocumentCount++
				stats.DocumentSize += file.FileSize
			case domain.FileTypeVideo:
				stats.VideoCount++
				stats.VideoSize += file.FileSize
			default:
				stats.OtherCount++
				stats.OtherSize += file.FileSize
			}
		}
	}

	return stats, nil
}

// Helper methods for testing

// Clear removes all files from the mock repository
func (r *MockFileRepository) Clear() {
	r.files = make(map[sharedDomain.ID]*domain.File)
}

// Count returns the total number of files in the repository
func (r *MockFileRepository) Count() int {
	return len(r.files)
}

// SetShouldFail can be used to simulate repository failures in tests
func (r *MockFileRepository) SetShouldFail(operation string, shouldFail bool) {
	// This is a placeholder - in a more sophisticated mock, you could implement
	// failure simulation for different operations
}
