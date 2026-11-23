package cdn

import (
	"testing"

	"strings"

	"github.com/stretchr/testify/assert"

	"maagi/internal/shared/domain"
)

// Mock logger for testing
type mockLogger struct{}

func (l *mockLogger) Debug(message string, fields ...domain.Field) {}
func (l *mockLogger) Info(message string, fields ...domain.Field)  {}
func (l *mockLogger) Warn(message string, fields ...domain.Field)  {}
func (l *mockLogger) Error(message string, fields ...domain.Field) {}
func (l *mockLogger) Fatal(message string, fields ...domain.Field) {}
func (l *mockLogger) With(fields ...domain.Field) domain.Logger    { return l }

func TestCDNManager_BuildURL(t *testing.T) {
	tests := []struct {
		name     string
		config   CDNConfig
		filePath string
		expected string
	}{
		{
			name: "CDN enabled with single domain",
			config: CDNConfig{
				Enabled:    true,
				BaseURL:    "https://cdn.maagi.com",
				PublicPath: "/files",
			},
			filePath: "/files/2024/01/15/test.jpg",
			expected: "https://cdn.maagi.com/files/2024/01/15/test.jpg",
		},
		{
			name: "CDN disabled",
			config: CDNConfig{
				Enabled: false,
				BaseURL: "https://cdn.maagi.com",
			},
			filePath: "/files/2024/01/15/test.jpg",
			expected: "/files/2024/01/15/test.jpg",
		},
		{
			name: "CDN enabled with multiple domains",
			config: CDNConfig{
				Enabled: true,
				BaseURL: "https://cdn1.maagi.com",
				Domains: []string{"https://cdn1.maagi.com", "https://cdn2.maagi.com"},
			},
			filePath: "/files/test.jpg",
			// Should use one of the domains (we can't predict which due to time-based selection)
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			manager := NewManager(tt.config, &mockLogger{})
			result := manager.BuildURL(tt.filePath)

			if tt.name == "CDN enabled with multiple domains" {
				// Domain selection is time-based round-robin, so assert the result
				// used ONE of the configured domains — not a specific one (asserting
				// only cdn1 made this test flake ~50% of the time when cdn2 was
				// picked).
				usedConfiguredDomain := strings.Contains(result, "cdn1.maagi.com") ||
					strings.Contains(result, "cdn2.maagi.com")
				assert.Truef(t, usedConfiguredDomain, "expected one of the configured domains, got %q", result)
			} else {
				assert.Equal(t, tt.expected, result)
			}
		})
	}
}

func TestCDNManager_BuildImageURL(t *testing.T) {
	config := CDNConfig{
		Enabled:    true,
		BaseURL:    "https://cdn.maagi.com",
		PublicPath: "/files",
		ImageOptimization: ImageOptimizationConfig{
			Enabled:       true,
			MaxDimensions: 2000,
			AllowedSizes:  []string{"300x300", "800x600"},
			Progressive:   true,
			Sharpen:       true,
		},
	}

	manager := NewManager(config, &mockLogger{})

	tests := []struct {
		name     string
		filePath string
		width    int
		height   int
		quality  int
		format   string
		contains []string // Strings that should be in the result
	}{
		{
			name:     "Basic image optimization",
			filePath: "/files/test.jpg",
			width:    300,
			height:   300,
			quality:  85,
			format:   "webp",
			contains: []string{"w=300", "h=300", "q=85", "f=webp", "progressive=true", "sharpen=auto"},
		},
		{
			name:     "Width only",
			filePath: "/files/test.jpg",
			width:    800,
			height:   0,
			quality:  0,
			format:   "",
			contains: []string{"w=800"},
		},
		{
			name:     "No optimization parameters",
			filePath: "/files/test.jpg",
			width:    0,
			height:   0,
			quality:  0,
			format:   "",
			contains: []string{"progressive=true", "sharpen=auto"}, // These are always added when enabled
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := manager.BuildImageURL(tt.filePath, tt.width, tt.height, tt.quality, tt.format)

			assert.Contains(t, result, "cdn.maagi.com")
			for _, contain := range tt.contains {
				assert.Contains(t, result, contain, "Expected %s to contain %s", result, contain)
			}
		})
	}
}

func TestCDNManager_BuildThumbnailURL(t *testing.T) {
	config := CDNConfig{
		Enabled:    true,
		BaseURL:    "https://cdn.maagi.com",
		PublicPath: "/files",
		ImageOptimization: ImageOptimizationConfig{
			Enabled:       true,
			MaxDimensions: 1000,
		},
	}

	manager := NewManager(config, &mockLogger{})

	tests := []struct {
		name     string
		size     string
		contains []string
	}{
		{
			name:     "Small thumbnail",
			size:     "small",
			contains: []string{"w=150", "h=150"},
		},
		{
			name:     "Medium thumbnail",
			size:     "medium",
			contains: []string{"w=300", "h=300"},
		},
		{
			name:     "Large thumbnail",
			size:     "large",
			contains: []string{"w=600", "h=600"},
		},
		{
			name:     "Default size",
			size:     "unknown",
			contains: []string{"w=300", "h=300"}, // Should default to medium
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := manager.BuildThumbnailURL("/files/test.jpg", tt.size)

			for _, contain := range tt.contains {
				assert.Contains(t, result, contain)
			}
		})
	}
}

func TestCDNManager_IsEnabled(t *testing.T) {
	tests := []struct {
		name     string
		config   CDNConfig
		expected bool
	}{
		{
			name: "Enabled with base URL",
			config: CDNConfig{
				Enabled: true,
				BaseURL: "https://cdn.maagi.com",
			},
			expected: true,
		},
		{
			name: "Disabled",
			config: CDNConfig{
				Enabled: false,
				BaseURL: "https://cdn.maagi.com",
			},
			expected: false,
		},
		{
			name: "Enabled but no base URL",
			config: CDNConfig{
				Enabled: true,
				BaseURL: "",
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			manager := NewManager(tt.config, &mockLogger{})
			assert.Equal(t, tt.expected, manager.IsEnabled())
		})
	}
}

func TestCDNManager_PurgeCache(t *testing.T) {
	config := CDNConfig{
		Enabled:      true,
		PurgeEnabled: true,
		Provider:     "cloudflare",
		PurgeAPIKey:  "test-api-key",
		PurgeZoneID:  "test-zone-id",
	}

	manager := NewManager(config, &mockLogger{})

	// Test cache purging (this is a placeholder test since we don't have real API implementations)
	urls := []string{
		"https://cdn.maagi.com/files/test1.jpg",
		"https://cdn.maagi.com/files/test2.jpg",
	}

	err := manager.PurgeCache(urls)
	assert.NoError(t, err) // Should not error with placeholder implementation

	// Test single file purge
	err = manager.PurgeFile("/files/test.jpg")
	assert.NoError(t, err)
}
