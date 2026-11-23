package cdn

import (
	"fmt"
	"strings"
	"time"

	"maagi/internal/shared/domain"
)

// Manager handles CDN operations and URL generation
type Manager struct {
	config CDNConfig
	logger domain.Logger
}

// CDNConfig represents CDN configuration
type CDNConfig struct {
	Enabled           bool                    `json:"enabled" yaml:"enabled"`
	Provider          string                  `json:"provider" yaml:"provider"`           // cloudflare, cloudfront, fastly, etc.
	BaseURL           string                  `json:"base_url" yaml:"base_url"`           // https://cdn.maagi.com
	PublicPath        string                  `json:"public_path" yaml:"public_path"`     // /files
	CacheMaxAge       int                     `json:"cache_max_age" yaml:"cache_max_age"` // Cache max age in seconds
	Domains           []string                `json:"domains" yaml:"domains"`             // Multiple CDN domains for load balancing
	PurgeEnabled      bool                    `json:"purge_enabled" yaml:"purge_enabled"` // Enable cache purging
	PurgeAPIKey       string                  `json:"purge_api_key" yaml:"purge_api_key"`
	PurgeZoneID       string                  `json:"purge_zone_id" yaml:"purge_zone_id"`
	ImageOptimization ImageOptimizationConfig `json:"image_optimization" yaml:"image_optimization"`
}

// ImageOptimizationConfig represents CDN image optimization settings
type ImageOptimizationConfig struct {
	Enabled       bool     `json:"enabled" yaml:"enabled"`
	AutoFormat    bool     `json:"auto_format" yaml:"auto_format"`       // Auto WebP/AVIF
	AutoQuality   bool     `json:"auto_quality" yaml:"auto_quality"`     // Auto quality optimization
	AllowedSizes  []string `json:"allowed_sizes" yaml:"allowed_sizes"`   // ["100x100", "300x300", "800x600"]
	MaxDimensions int      `json:"max_dimensions" yaml:"max_dimensions"` // Maximum width/height
	Progressive   bool     `json:"progressive" yaml:"progressive"`       // Progressive JPEG
	Sharpen       bool     `json:"sharpen" yaml:"sharpen"`               // Auto sharpen
}

// NewManager creates a new CDN manager
func NewManager(config CDNConfig, logger domain.Logger) *Manager {
	return &Manager{
		config: config,
		logger: logger,
	}
}

// GetConfig returns the CDN configuration
func (m *Manager) GetConfig() CDNConfig {
	return m.config
}

// IsEnabled returns whether CDN is enabled
func (m *Manager) IsEnabled() bool {
	return m.config.Enabled && m.config.BaseURL != ""
}

// BuildURL builds a CDN URL for a given file path
func (m *Manager) BuildURL(filePath string) string {
	if !m.IsEnabled() {
		return filePath
	}

	// Remove leading slash from file path
	cleanPath := strings.TrimPrefix(filePath, "/")

	// Use round-robin domain selection for load balancing
	domain := m.selectDomain()

	return fmt.Sprintf("%s/%s", domain, cleanPath)
}

// BuildImageURL builds a CDN URL with image optimization parameters
func (m *Manager) BuildImageURL(filePath string, width, height int, quality int, format string) string {
	baseURL := m.BuildURL(filePath)

	if !m.config.ImageOptimization.Enabled {
		return baseURL
	}

	params := make([]string, 0)

	// Add dimensions if specified
	if width > 0 && height > 0 {
		if m.isAllowedSize(width, height) {
			params = append(params, fmt.Sprintf("w=%d,h=%d", width, height))
		}
	} else if width > 0 {
		if width <= m.config.ImageOptimization.MaxDimensions {
			params = append(params, fmt.Sprintf("w=%d", width))
		}
	} else if height > 0 {
		if height <= m.config.ImageOptimization.MaxDimensions {
			params = append(params, fmt.Sprintf("h=%d", height))
		}
	}

	// Add quality if specified and valid
	if quality > 0 && quality <= 100 {
		params = append(params, fmt.Sprintf("q=%d", quality))
	}

	// Add format if specified
	if format != "" && m.isAllowedFormat(format) {
		params = append(params, fmt.Sprintf("f=%s", format))
	}

	// Add progressive JPEG if enabled
	if m.config.ImageOptimization.Progressive {
		params = append(params, "progressive=true")
	}

	// Add auto sharpen if enabled
	if m.config.ImageOptimization.Sharpen {
		params = append(params, "sharpen=auto")
	}

	if len(params) > 0 {
		separator := "?"
		if strings.Contains(baseURL, "?") {
			separator = "&"
		}
		return fmt.Sprintf("%s%s%s", baseURL, separator, strings.Join(params, "&"))
	}

	return baseURL
}

// BuildThumbnailURL builds a CDN URL for thumbnails with standard dimensions
func (m *Manager) BuildThumbnailURL(filePath string, size string) string {
	dimensions := m.getThumbnailDimensions(size)
	if dimensions.Width > 0 && dimensions.Height > 0 {
		return m.BuildImageURL(filePath, dimensions.Width, dimensions.Height, 85, "auto")
	}
	return m.BuildURL(filePath)
}

// PurgeCache purges CDN cache for specified URLs
func (m *Manager) PurgeCache(urls []string) error {
	if !m.config.PurgeEnabled || m.config.PurgeAPIKey == "" {
		m.logInfo("CDN cache purge skipped - not configured")
		return nil
	}

	switch m.config.Provider {
	case "cloudflare":
		return m.purgeCloudflareCache(urls)
	case "cloudfront":
		return m.purgeCloudFrontCache(urls)
	case "fastly":
		return m.purgeFastlyCache(urls)
	default:
		m.logWarn("CDN cache purge not supported for provider: " + m.config.Provider)
		return nil
	}
}

// PurgeFile purges CDN cache for a specific file
func (m *Manager) PurgeFile(filePath string) error {
	if !m.IsEnabled() {
		return nil
	}

	url := m.BuildURL(filePath)
	return m.PurgeCache([]string{url})
}

// selectDomain selects a CDN domain for load balancing
func (m *Manager) selectDomain() string {
	if len(m.config.Domains) == 0 {
		return m.config.BaseURL
	}

	// Simple round-robin selection based on current time
	// In a production system, you might want to use a more sophisticated algorithm
	index := int(time.Now().UnixNano()) % len(m.config.Domains)
	return m.config.Domains[index]
}

// isAllowedSize checks if the requested size is allowed
func (m *Manager) isAllowedSize(width, height int) bool {
	if len(m.config.ImageOptimization.AllowedSizes) == 0 {
		return width <= m.config.ImageOptimization.MaxDimensions &&
			height <= m.config.ImageOptimization.MaxDimensions
	}

	sizeStr := fmt.Sprintf("%dx%d", width, height)
	for _, allowedSize := range m.config.ImageOptimization.AllowedSizes {
		if allowedSize == sizeStr {
			return true
		}
	}
	return false
}

// isAllowedFormat checks if the requested format is allowed
func (m *Manager) isAllowedFormat(format string) bool {
	allowedFormats := []string{"webp", "avif", "jpeg", "png", "auto"}
	for _, allowed := range allowedFormats {
		if allowed == format {
			return true
		}
	}
	return false
}

// ThumbnailDimensions represents thumbnail dimensions
type ThumbnailDimensions struct {
	Width  int
	Height int
}

// getThumbnailDimensions gets standard thumbnail dimensions by size name
func (m *Manager) getThumbnailDimensions(size string) ThumbnailDimensions {
	switch size {
	case "small", "sm":
		return ThumbnailDimensions{Width: 150, Height: 150}
	case "medium", "md":
		return ThumbnailDimensions{Width: 300, Height: 300}
	case "large", "lg":
		return ThumbnailDimensions{Width: 600, Height: 600}
	case "square":
		return ThumbnailDimensions{Width: 400, Height: 400}
	default:
		return ThumbnailDimensions{Width: 300, Height: 300} // Default medium
	}
}

// Placeholder implementations for CDN-specific cache purging
// These would need to be implemented with actual CDN APIs

func (m *Manager) purgeCloudflareCache(urls []string) error {
	m.logInfo(fmt.Sprintf("Purging Cloudflare cache for %d URLs", len(urls)))
	// TODO: Implement Cloudflare API cache purging
	return nil
}

func (m *Manager) purgeCloudFrontCache(urls []string) error {
	m.logInfo(fmt.Sprintf("Purging CloudFront cache for %d URLs", len(urls)))
	// TODO: Implement CloudFront API cache invalidation
	return nil
}

func (m *Manager) purgeFastlyCache(urls []string) error {
	m.logInfo(fmt.Sprintf("Purging Fastly cache for %d URLs", len(urls)))
	// TODO: Implement Fastly API cache purging
	return nil
}

// Helper methods for logging
func (m *Manager) logInfo(message string) {
	if m.logger != nil {
		m.logger.Info(message)
	}
}

func (m *Manager) logWarn(message string) {
	if m.logger != nil {
		m.logger.Warn(message)
	}
}

func (m *Manager) logError(message string, err error) {
	if m.logger != nil {
		m.logger.Error(message, domain.Field{Key: "error", Value: err.Error()})
	}
}
