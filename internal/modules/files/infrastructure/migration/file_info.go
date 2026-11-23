package migration

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// FileInfo represents a file to be migrated
type FileInfo struct {
	SourcePath      string    `json:"source_path"`
	DestPath        string    `json:"dest_path"`
	Size            int64     `json:"size"`
	MD5Checksum     string    `json:"md5_checksum"`
	LastModified    time.Time `json:"last_modified"`
	TenantID        string    `json:"tenant_id,omitempty"`
	Category        string    `json:"category,omitempty"`
	MigrationStatus string    `json:"migration_status"` // pending, in_progress, completed, failed
	ErrorMessage    string    `json:"error_message,omitempty"`
	AttemptCount    int       `json:"attempt_count"`
	MigratedAt      time.Time `json:"migrated_at,omitempty"`
}

// MigrationStatus represents possible migration states
const (
	StatusPending    = "pending"
	StatusInProgress = "in_progress"
	StatusCompleted  = "completed"
	StatusFailed     = "failed"
	StatusSkipped    = "skipped"
)

// FileDiscoverer discovers files that need to be migrated
type FileDiscoverer struct {
	config Config
}

// NewFileDiscoverer creates a new file discoverer
func NewFileDiscoverer(config Config) *FileDiscoverer {
	return &FileDiscoverer{config: config}
}

// DiscoverFiles discovers all files that match the migration criteria
func (d *FileDiscoverer) DiscoverFiles() ([]*FileInfo, error) {
	switch d.config.SourceType {
	case "local":
		return d.discoverLocalFiles()
	case "s3", "minio":
		return nil, fmt.Errorf("S3/MinIO source discovery not yet implemented")
	default:
		return nil, fmt.Errorf("unsupported source type: %s", d.config.SourceType)
	}
}

// discoverLocalFiles discovers files from local filesystem
func (d *FileDiscoverer) discoverLocalFiles() ([]*FileInfo, error) {
	var files []*FileInfo

	err := filepath.Walk(d.config.SourcePath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Skip directories
		if info.IsDir() {
			return nil
		}

		// Apply filters
		if !d.matchesFilters(path, info) {
			return nil
		}

		// Extract tenant ID and category from path
		tenantID, category := d.extractPathMetadata(path)

		// Create file info
		fileInfo := &FileInfo{
			SourcePath:      path,
			Size:            info.Size(),
			LastModified:    info.ModTime(),
			TenantID:        tenantID,
			Category:        category,
			MigrationStatus: StatusPending,
		}

		// Calculate checksum if verification enabled
		if d.config.VerifyChecksums {
			checksum, err := calculateMD5(path)
			if err != nil {
				return fmt.Errorf("failed to calculate checksum for %s: %w", path, err)
			}
			fileInfo.MD5Checksum = checksum
		}

		// Generate destination path
		fileInfo.DestPath = d.generateDestPath(path, tenantID, category)

		files = append(files, fileInfo)
		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to discover files: %w", err)
	}

	return files, nil
}

// matchesFilters checks if a file matches the configured filters
func (d *FileDiscoverer) matchesFilters(path string, info os.FileInfo) bool {
	// Check date filters
	if d.config.AfterDate != nil && info.ModTime().Before(*d.config.AfterDate) {
		return false
	}

	if d.config.BeforeDate != nil && info.ModTime().After(*d.config.BeforeDate) {
		return false
	}

	// Check file patterns
	if len(d.config.FilePatterns) > 0 {
		matched := false
		for _, pattern := range d.config.FilePatterns {
			if match, _ := filepath.Match(pattern, filepath.Base(path)); match {
				matched = true
				break
			}
		}
		if !matched {
			return false
		}
	}

	// Check exclude patterns
	for _, pattern := range d.config.ExcludePatterns {
		if match, _ := filepath.Match(pattern, filepath.Base(path)); match {
			return false
		}
	}

	// Check tenant filter
	if d.config.TenantID != "" {
		tenantID, _ := d.extractPathMetadata(path)
		if tenantID != d.config.TenantID {
			return false
		}
	}

	// Check category filter
	if d.config.Category != "" {
		_, category := d.extractPathMetadata(path)
		if category != d.config.Category {
			return false
		}
	}

	return true
}

// extractPathMetadata extracts tenant ID and category from file path
// Expected path formats:
//   - .../tenants/{tenant_id}/{category}/...
//   - .../maagi-files/{category}/...
//   - .../{category}/{year}/{month}/...
func (d *FileDiscoverer) extractPathMetadata(path string) (tenantID, category string) {
	// Split path using proper separator (works cross-platform)
	cleanPath := filepath.ToSlash(path)
	parts := strings.Split(cleanPath, "/")

	// Try to find "tenants" in path
	for i, part := range parts {
		if part == "tenants" && i+2 < len(parts) {
			tenantID = parts[i+1]
			category = parts[i+2]
			return tenantID, category
		}
	}

	// Alternative: Look for common category names
	commonCategories := map[string]bool{
		"documents":          true,
		"property-images":    true,
		"property-documents": true,
		"maagi-files":        true,
		"general":            true,
	}

	for i, part := range parts {
		if commonCategories[part] {
			category = part
			// Look for potential tenant ID in nearby parts (UUID format)
			if i > 0 && isUUID(parts[i-1]) {
				tenantID = parts[i-1]
			}
			break
		}
	}

	// If still no category, use the first directory after source path
	if category == "" && len(parts) > 1 {
		category = parts[len(parts)-4] // Try to get from path structure
	}

	return tenantID, category
}

// isUUID checks if a string looks like a UUID
func isUUID(s string) bool {
	// Simple UUID format check: 8-4-4-4-12 characters
	if len(s) != 36 {
		return false
	}
	return strings.Count(s, "-") == 4
}

// generateDestPath generates the destination path for S3
// Format: tenants/{tenant_id}/{category}/{year}/{month}/{day}/{filename}
func (d *FileDiscoverer) generateDestPath(sourcePath, tenantID, category string) string {
	fileName := filepath.Base(sourcePath)
	now := time.Now().UTC()

	if tenantID == "" {
		tenantID = "unknown"
	}
	if category == "" {
		category = "general"
	}

	return fmt.Sprintf("tenants/%s/%s/%04d/%02d/%02d/%s",
		tenantID, category, now.Year(), now.Month(), now.Day(), fileName)
}

// calculateMD5 calculates MD5 checksum of a file
func calculateMD5(filePath string) (string, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return "", err
	}
	defer file.Close()

	hash := md5.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", err
	}

	return hex.EncodeToString(hash.Sum(nil)), nil
}

// Summary returns a summary of discovered files
func Summary(files []*FileInfo) string {
	if len(files) == 0 {
		return "No files discovered"
	}

	var totalSize int64
	statusCount := make(map[string]int)

	for _, f := range files {
		totalSize += f.Size
		statusCount[f.MigrationStatus]++
	}

	summary := fmt.Sprintf(`Discovered Files Summary:
  Total Files: %d
  Total Size: %.2f MB
  Status Breakdown:
`, len(files), float64(totalSize)/1024/1024)

	for status, count := range statusCount {
		summary += fmt.Sprintf("    %s: %d\n", status, count)
	}

	return summary
}
