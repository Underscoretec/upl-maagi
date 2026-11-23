package storage

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"maagi/internal/shared/domain"
)

// SecurePathGenerator handles secure, tenant-aware file path generation
type SecurePathGenerator struct {
	logger domain.Logger
}

// NewSecurePathGenerator creates a new secure path generator
func NewSecurePathGenerator(logger domain.Logger) *SecurePathGenerator {
	return &SecurePathGenerator{
		logger: logger,
	}
}

// PathConfig represents configuration for path generation
type PathConfig struct {
	TenantID   string
	UserID     string
	Category   string
	EntityType string
	EntityID   string
	FileName   string
	IsPublic   bool
	Timestamp  time.Time
}

// GenerateSecurePath generates a secure, tenant-aware file path
func (g *SecurePathGenerator) GenerateSecurePath(config PathConfig) string {
	// Validate required fields
	if config.TenantID == "" {
		panic("tenant ID is required for secure path generation")
	}
	if config.FileName == "" {
		panic("file name is required for secure path generation")
	}

	// Set defaults
	if config.Category == "" {
		config.Category = "general"
	}
	if config.Timestamp.IsZero() {
		config.Timestamp = time.Now().UTC()
	}

	// Generate unique hash to prevent collisions and add security
	hash := g.generateFileHash(config)

	// Clean and prepare filename
	cleanFileName := g.sanitizeFileName(config.FileName)
	ext := filepath.Ext(cleanFileName)
	baseName := strings.TrimSuffix(cleanFileName, ext)

	// Build path components
	pathComponents := []string{"tenants", config.TenantID}

	// Handle public files
	if config.IsPublic {
		pathComponents = append(pathComponents, "public")
	}

	// Add category
	pathComponents = append(pathComponents, config.Category)

	// Add entity context if provided
	if config.EntityType != "" {
		pathComponents = append(pathComponents, config.EntityType)
		if config.EntityID != "" {
			pathComponents = append(pathComponents, config.EntityID)
		}
	}

	// Add date-based organization for better file management
	pathComponents = append(pathComponents,
		fmt.Sprintf("%04d", config.Timestamp.Year()),
		fmt.Sprintf("%02d", config.Timestamp.Month()),
		fmt.Sprintf("%02d", config.Timestamp.Day()))

	// Add the unique filename with hash
	finalFileName := fmt.Sprintf("%s_%s%s", hash, baseName, ext)
	pathComponents = append(pathComponents, finalFileName)

	// Join all components
	fullPath := strings.Join(pathComponents, "/")

	if g.logger != nil {
		g.logger.Debug("Generated secure file path",
			domain.Field{Key: "tenant_id", Value: config.TenantID},
			domain.Field{Key: "category", Value: config.Category},
			domain.Field{Key: "original_filename", Value: config.FileName},
			domain.Field{Key: "generated_path", Value: fullPath})
	}

	return fullPath
}

// ValidateTenantPath validates that a file path belongs to the specified tenant
func (g *SecurePathGenerator) ValidateTenantPath(filePath, tenantID string) error {
	expectedPrefix := fmt.Sprintf("tenants/%s/", tenantID)

	if !strings.HasPrefix(filePath, expectedPrefix) {
		return fmt.Errorf("invalid tenant path: file path '%s' does not belong to tenant '%s'", filePath, tenantID)
	}

	// Additional validation: ensure no path traversal attempts
	if strings.Contains(filePath, "..") || strings.Contains(filePath, "//") {
		return fmt.Errorf("invalid path: path traversal detected in '%s'", filePath)
	}

	return nil
}

// ExtractTenantFromPath extracts tenant ID from a file path
func (g *SecurePathGenerator) ExtractTenantFromPath(filePath string) (string, error) {
	if !strings.HasPrefix(filePath, "tenants/") {
		return "", fmt.Errorf("invalid path format: expected 'tenants/{tenant_id}/...' format")
	}

	pathParts := strings.Split(filePath, "/")
	if len(pathParts) < 2 {
		return "", fmt.Errorf("invalid path format: cannot extract tenant ID from '%s'", filePath)
	}

	tenantID := pathParts[1]
	if tenantID == "" {
		return "", fmt.Errorf("invalid path format: empty tenant ID in path '%s'", filePath)
	}

	return tenantID, nil
}

// GeneratePublicPath generates a path for public files (still tenant-aware)
func (g *SecurePathGenerator) GeneratePublicPath(config PathConfig) string {
	config.IsPublic = true

	// Public files still maintain tenant isolation
	// But use a "public" prefix for easier CDN configuration
	publicConfig := config
	publicConfig.Category = "public/" + config.Category

	return g.GenerateSecurePath(publicConfig)
}

// GenerateThumbnailPath generates a path for thumbnail files
func (g *SecurePathGenerator) GenerateThumbnailPath(originalPath string, size string) string {
	// Extract directory and filename
	dir := filepath.Dir(originalPath)
	filename := filepath.Base(originalPath)
	ext := filepath.Ext(filename)
	baseName := strings.TrimSuffix(filename, ext)

	// Generate thumbnail filename
	thumbnailName := fmt.Sprintf("%s_thumb_%s%s", baseName, size, ext)

	return filepath.Join(dir, "thumbnails", thumbnailName)
}

// generateFileHash creates a unique hash for the file based on multiple factors
func (g *SecurePathGenerator) generateFileHash(config PathConfig) string {
	// Create hash input with multiple factors for uniqueness and security
	hashInput := fmt.Sprintf("%s-%s-%s-%s-%d",
		config.TenantID,
		config.UserID,
		config.FileName,
		config.Category,
		config.Timestamp.UnixNano())

	hasher := md5.New()
	hasher.Write([]byte(hashInput))
	hash := hex.EncodeToString(hasher.Sum(nil))

	// Return first 12 characters for reasonable length
	return hash[:12]
}

// sanitizeFileName removes potentially dangerous characters from filename
func (g *SecurePathGenerator) sanitizeFileName(filename string) string {
	// Replace spaces and special characters
	filename = strings.ReplaceAll(filename, " ", "_")
	filename = strings.ReplaceAll(filename, "..", "_")
	filename = strings.ReplaceAll(filename, "/", "_")
	filename = strings.ReplaceAll(filename, "\\", "_")

	// Define allowed characters
	allowedChars := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-_."
	var result strings.Builder

	for _, char := range filename {
		if strings.ContainsRune(allowedChars, char) {
			result.WriteRune(char)
		} else {
			result.WriteRune('_')
		}
	}

	finalName := result.String()

	// Ensure filename isn't empty and doesn't start with dot
	if finalName == "" || strings.HasPrefix(finalName, ".") {
		finalName = "file_" + finalName
	}

	// Limit filename length
	if len(finalName) > 100 {
		ext := filepath.Ext(finalName)
		baseName := strings.TrimSuffix(finalName, ext)
		finalName = baseName[:100-len(ext)] + ext
	}

	return finalName
}

// GetCategoryFromPath extracts the category from a file path
func (g *SecurePathGenerator) GetCategoryFromPath(filePath string) (string, error) {
	pathParts := strings.Split(filePath, "/")
	if len(pathParts) < 3 {
		return "", fmt.Errorf("invalid path format: cannot extract category from '%s'", filePath)
	}

	// Handle public files: tenants/{tenant_id}/public/{category}/...
	if len(pathParts) >= 4 && pathParts[2] == "public" {
		return pathParts[3], nil
	}

	// Handle regular files: tenants/{tenant_id}/{category}/...
	return pathParts[2], nil
}

// IsPublicPath checks if a path represents a public file
func (g *SecurePathGenerator) IsPublicPath(filePath string) bool {
	pathParts := strings.Split(filePath, "/")
	if len(pathParts) < 3 {
		return false
	}

	// Check if the third component (after tenants/{tenant_id}) is "public"
	return pathParts[2] == "public"
}

// PathInfo represents extracted information from a file path
type PathInfo struct {
	TenantID   string
	Category   string
	EntityType string
	EntityID   string
	Year       string
	Month      string
	Day        string
	Filename   string
	IsPublic   bool
}

// ParsePath extracts structured information from a file path
func (g *SecurePathGenerator) ParsePath(filePath string) (*PathInfo, error) {
	pathParts := strings.Split(filePath, "/")

	// Minimum path: tenants/{tenant_id}/{category}/{year}/{month}/{day}/{filename}
	if len(pathParts) < 7 {
		return nil, fmt.Errorf("invalid path format: insufficient components in '%s'", filePath)
	}

	if pathParts[0] != "tenants" {
		return nil, fmt.Errorf("invalid path format: expected 'tenants' prefix in '%s'", filePath)
	}

	info := &PathInfo{
		TenantID: pathParts[1],
		IsPublic: g.IsPublicPath(filePath),
		Filename: pathParts[len(pathParts)-1],
	}

	// Handle public paths specially: tenants/{tenant_id}/public/{category}/...
	var categoryIndex int
	if pathParts[2] == "public" {
		info.IsPublic = true
		categoryIndex = 3
		if len(pathParts) > 3 {
			info.Category = pathParts[3]
		}
	} else {
		categoryIndex = 2
		info.Category = pathParts[2]
	}

	// Extract year, month, and day (they're the last components before filename)
	if len(pathParts) >= 7 {
		info.Year = pathParts[len(pathParts)-4]
		info.Month = pathParts[len(pathParts)-3]
		info.Day = pathParts[len(pathParts)-2]
	}

	// Extract entity type and ID if present
	if len(pathParts) > 7 {
		// Check if there are entity components between category and year
		entityStart := categoryIndex + 1
		entityEnd := len(pathParts) - 4

		if entityEnd > entityStart {
			info.EntityType = pathParts[entityStart]
			if entityEnd > entityStart+1 {
				info.EntityID = pathParts[entityStart+1]
			}
		}
	}

	return info, nil
}
