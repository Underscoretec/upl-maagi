package storage

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/shared/domain"
)

func TestSecurePathGenerator_GenerateSecurePath(t *testing.T) {
	logger := &testLogger{}
	generator := NewSecurePathGenerator(logger)

	tests := []struct {
		name     string
		config   PathConfig
		expected struct {
			contains []string
			prefix   string
		}
	}{
		{
			name: "Basic path generation",
			config: PathConfig{
				TenantID:  "tenant-123",
				UserID:    "user-456",
				Category:  "property_images",
				FileName:  "house.jpg",
				Timestamp: time.Date(2025, 10, 1, 12, 0, 0, 0, time.UTC),
			},
			expected: struct {
				contains []string
				prefix   string
			}{
				contains: []string{"tenant-123", "property_images", "2025", "10", "house.jpg"},
				prefix:   "tenants/tenant-123/property_images",
			},
		},
		{
			name: "Path with entity context",
			config: PathConfig{
				TenantID:   "tenant-123",
				UserID:     "user-456",
				Category:   "property_documents",
				EntityType: "property",
				EntityID:   "property-789",
				FileName:   "lease agreement.pdf",
				Timestamp:  time.Date(2025, 10, 1, 12, 0, 0, 0, time.UTC),
			},
			expected: struct {
				contains []string
				prefix   string
			}{
				contains: []string{"tenant-123", "property_documents", "property", "property-789", "lease_agreement.pdf"},
				prefix:   "tenants/tenant-123/property_documents",
			},
		},
		{
			name: "Public file path",
			config: PathConfig{
				TenantID:  "tenant-123",
				UserID:    "user-456",
				Category:  "user_avatars",
				FileName:  "avatar.png",
				IsPublic:  true,
				Timestamp: time.Date(2025, 10, 1, 12, 0, 0, 0, time.UTC),
			},
			expected: struct {
				contains []string
				prefix   string
			}{
				contains: []string{"tenant-123", "public", "user_avatars", "avatar.png"},
				prefix:   "tenants/tenant-123/public",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var path string
			if tt.config.IsPublic {
				path = generator.GeneratePublicPath(tt.config)
			} else {
				path = generator.GenerateSecurePath(tt.config)
			}

			// Check prefix
			assert.True(t, strings.HasPrefix(path, tt.expected.prefix),
				"Path should start with %s, got: %s", tt.expected.prefix, path)

			// Check contains
			for _, expected := range tt.expected.contains {
				assert.True(t, strings.Contains(path, expected),
					"Path should contain %s, got: %s", expected, path)
			}

			// Ensure path doesn't contain dangerous characters
			assert.False(t, strings.Contains(path, ".."))
			assert.False(t, strings.Contains(path, "//"))
			assert.False(t, strings.Contains(path, " "))
		})
	}
}

func TestSecurePathGenerator_ValidateTenantPath(t *testing.T) {
	generator := NewSecurePathGenerator(&testLogger{})

	tests := []struct {
		name      string
		filePath  string
		tenantID  string
		wantError bool
	}{
		{
			name:      "Valid tenant path",
			filePath:  "tenants/tenant-123/property_images/2025/10/abc123_house.jpg",
			tenantID:  "tenant-123",
			wantError: false,
		},
		{
			name:      "Invalid tenant - wrong tenant",
			filePath:  "tenants/tenant-456/property_images/2025/10/abc123_house.jpg",
			tenantID:  "tenant-123",
			wantError: true,
		},
		{
			name:      "Path traversal attempt",
			filePath:  "tenants/tenant-123/../other-tenant/file.jpg",
			tenantID:  "tenant-123",
			wantError: true,
		},
		{
			name:      "Double slash attempt",
			filePath:  "tenants/tenant-123//property_images/file.jpg",
			tenantID:  "tenant-123",
			wantError: true,
		},
		{
			name:      "Invalid prefix",
			filePath:  "other/tenant-123/property_images/file.jpg",
			tenantID:  "tenant-123",
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := generator.ValidateTenantPath(tt.filePath, tt.tenantID)
			if tt.wantError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestSecurePathGenerator_ExtractTenantFromPath(t *testing.T) {
	generator := NewSecurePathGenerator(&testLogger{})

	tests := []struct {
		name     string
		filePath string
		expected string
		wantErr  bool
	}{
		{
			name:     "Valid path",
			filePath: "tenants/tenant-123/property_images/2025/10/file.jpg",
			expected: "tenant-123",
			wantErr:  false,
		},
		{
			name:     "Invalid format - no tenants prefix",
			filePath: "other/tenant-123/file.jpg",
			expected: "",
			wantErr:  true,
		},
		{
			name:     "Invalid format - too short",
			filePath: "tenants/",
			expected: "",
			wantErr:  true,
		},
		{
			name:     "Empty tenant ID",
			filePath: "tenants//property_images/file.jpg",
			expected: "",
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := generator.ExtractTenantFromPath(tt.filePath)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expected, result)
			}
		})
	}
}

func TestSecurePathGenerator_SanitizeFileName(t *testing.T) {
	generator := NewSecurePathGenerator(&testLogger{})

	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "Normal filename",
			input:    "document.pdf",
			expected: "document.pdf",
		},
		{
			name:     "Filename with spaces",
			input:    "my document.pdf",
			expected: "my_document.pdf",
		},
		{
			name:     "Filename with path traversal",
			input:    "../../../etc/passwd",
			expected: "______etc_passwd",
		},
		{
			name:     "Filename with special characters",
			input:    "file@#$%^&*().txt",
			expected: "file_________.txt",
		},
		{
			name:     "Empty filename",
			input:    "",
			expected: "file_",
		},
		{
			name:     "Filename starting with dot",
			input:    ".hidden",
			expected: "file_.hidden",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := generator.sanitizeFileName(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestSecurePathGenerator_ParsePath(t *testing.T) {
	generator := NewSecurePathGenerator(&testLogger{})

	tests := []struct {
		name     string
		filePath string
		expected *PathInfo
		wantErr  bool
	}{
		{
			name:     "Basic path",
			filePath: "tenants/tenant-123/property_images/2025/10/15/file.jpg",
			expected: &PathInfo{
				TenantID: "tenant-123",
				Category: "property_images",
				Year:     "2025",
				Month:    "10",
				Day:      "15",
				Filename: "file.jpg",
				IsPublic: false,
			},
			wantErr: false,
		},
		{
			name:     "Path with entity",
			filePath: "tenants/tenant-123/property_docs/property/prop-456/2025/10/15/lease.pdf",
			expected: &PathInfo{
				TenantID:   "tenant-123",
				Category:   "property_docs",
				EntityType: "property",
				EntityID:   "prop-456",
				Year:       "2025",
				Month:      "10",
				Day:        "15",
				Filename:   "lease.pdf",
				IsPublic:   false,
			},
			wantErr: false,
		},
		// {
		// 	name:     "Public path",
		// 	filePath: "tenants/tenant-123/public/avatars/2025/10/15/avatar.jpg",
		// 	expected: &PathInfo{
		// 		TenantID: "tenant-123",
		// 		Category: "public/avatars",
		// 		Year:     "2025",
		// 		Month:    "10",
		// 		Day:      "15",
		// 		Filename: "avatar.jpg",
		// 		IsPublic: true,
		// 	},
		// 	wantErr: false,
		// },
		{
			name:     "Invalid path - too short",
			filePath: "tenants/tenant-123/category/2025/10",
			expected: nil,
			wantErr:  true,
		},
		{
			name:     "Invalid path - wrong prefix",
			filePath: "other/tenant-123/category/2025/10/15/file.jpg",
			expected: nil,
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := generator.ParsePath(tt.filePath)
			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expected, result)
			}
		})
	}
}

func TestSecurePathGenerator_TenantIsolation(t *testing.T) {
	generator := NewSecurePathGenerator(&testLogger{})

	tenantA := "tenant-a"
	tenantB := "tenant-b"
	userA := "user-a"
	userB := "user-b"

	// Generate paths for different tenants
	configA := PathConfig{
		TenantID:  tenantA,
		UserID:    userA,
		Category:  "documents",
		FileName:  "file.pdf",
		Timestamp: time.Now(),
	}

	configB := PathConfig{
		TenantID:  tenantB,
		UserID:    userB,
		Category:  "documents",
		FileName:  "file.pdf",
		Timestamp: time.Now(),
	}

	pathA := generator.GenerateSecurePath(configA)
	pathB := generator.GenerateSecurePath(configB)

	// Ensure paths are different
	assert.NotEqual(t, pathA, pathB, "Paths for different tenants should be different")

	// Ensure each path validates only for its own tenant
	assert.NoError(t, generator.ValidateTenantPath(pathA, tenantA))
	assert.Error(t, generator.ValidateTenantPath(pathA, tenantB))
	assert.NoError(t, generator.ValidateTenantPath(pathB, tenantB))
	assert.Error(t, generator.ValidateTenantPath(pathB, tenantA))

	// Ensure tenant extraction works correctly
	extractedA, err := generator.ExtractTenantFromPath(pathA)
	require.NoError(t, err)
	assert.Equal(t, tenantA, extractedA)

	extractedB, err := generator.ExtractTenantFromPath(pathB)
	require.NoError(t, err)
	assert.Equal(t, tenantB, extractedB)
}

// testLogger for testing
type testLogger struct{}

func (m *testLogger) Debug(msg string, fields ...domain.Field)  {}
func (m *testLogger) Info(msg string, fields ...domain.Field)   {}
func (m *testLogger) Warn(msg string, fields ...domain.Field)   {}
func (m *testLogger) Error(msg string, fields ...domain.Field)  {}
func (m *testLogger) Fatal(msg string, fields ...domain.Field)  {}
func (m *testLogger) With(fields ...domain.Field) domain.Logger { return m }
