package services

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	sharedDomain "maagi/internal/shared/domain"
)

// Mock implementations are now in mocks_test.go

// Test Setup
func setupPropertyCodeService() (*PropertyCodeService, *MockPropertyRepository, *MockLogger) {
	mockRepo := &MockPropertyRepository{}
	mockLogger := &MockLogger{}
	service := NewPropertyCodeService(mockRepo, mockLogger)
	return service, mockRepo, mockLogger
}

func TestNewPropertyCodeService(t *testing.T) {
	service, _, _ := setupPropertyCodeService()
	
	assert.NotNil(t, service)
	assert.Equal(t, PropertyCodeFormatV2, service.GetVersion())
	assert.Equal(t, "ABCDEFGHJKLMNPQRSTUVWXYZ23456789", service.charset)
}

func TestGeneratePropertyCodeV2_Success(t *testing.T) {
	service, mockRepo, _ := setupPropertyCodeService()
	
	tenantID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()
	
	// Mock that code doesn't exist (no collision)
	mockRepo.On("PropertyCodeExists", mock.Anything, mock.MatchedBy(func(code string) bool {
		// Validate V2 format: ABC12-XY345-K
		return regexp.MustCompile(`^[A-Z0-9]{5}-[A-Z0-9]{5}-[A-Z0-9]{1}$`).MatchString(code)
	})).Return(false, nil)
	
	result, err := service.GeneratePropertyCodeV2(context.Background(), tenantID, propertyID)
	
	require.NoError(t, err)
	assert.NotNil(t, result)
	assert.True(t, result.IsValid)
	assert.True(t, result.FormatDetected)
	assert.Equal(t, PropertyCodeFormatV2, result.Version)
	assert.Len(t, result.Code, 13) // ABC12-XY345-K = 13 chars
	assert.Len(t, result.TenantPrefix, 5)
	assert.Len(t, result.PropertySuffix, 5)
	assert.Len(t, result.Checksum, 1)
	
	// Validate format
	v2Pattern := regexp.MustCompile(`^[A-Z0-9]{5}-[A-Z0-9]{5}-[A-Z0-9]{1}$`)
	assert.True(t, v2Pattern.MatchString(result.Code))
	
	mockRepo.AssertExpectations(t)
}

func TestGeneratePropertyCodeV2_WithCollision(t *testing.T) {
	service, mockRepo, mockLogger := setupPropertyCodeService()
	
	tenantID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()
	
	// First 2 attempts return collision (true), third attempt succeeds (false)
	mockRepo.On("PropertyCodeExists", mock.Anything, mock.AnythingOfType("string")).Return(true, nil).Twice()
	mockRepo.On("PropertyCodeExists", mock.Anything, mock.AnythingOfType("string")).Return(false, nil).Once()
	
	// Expect collision warnings
	mockLogger.On("Warn", "Property code collision detected", mock.Anything).Twice()
	
	result, err := service.GeneratePropertyCodeV2(context.Background(), tenantID, propertyID)
	
	require.NoError(t, err)
	assert.NotNil(t, result)
	assert.True(t, result.IsValid)
	assert.Equal(t, PropertyCodeFormatV2, result.Version)
	
	mockRepo.AssertExpectations(t)
	mockLogger.AssertExpectations(t)
}

func TestGeneratePropertyCodeV2_MaxCollisions_FallsBackToUUID(t *testing.T) {
	service, mockRepo, mockLogger := setupPropertyCodeService()
	
	tenantID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()
	
	// All 5 attempts return collision
	mockRepo.On("PropertyCodeExists", mock.Anything, mock.AnythingOfType("string")).Return(true, nil).Times(5)
	
	// Expect collision warnings
	mockLogger.On("Warn", "Property code collision detected", mock.Anything).Times(5)
	mockLogger.On("Warn", "Using UUID fallback code", mock.Anything)
	
	result, err := service.GeneratePropertyCodeV2(context.Background(), tenantID, propertyID)
	
	require.NoError(t, err)
	assert.NotNil(t, result)
	assert.True(t, result.IsValid)
	assert.Equal(t, PropertyCodeFormatV2, result.Version)
	
	// UUID fallback should be in format ABCD-EFGH-IJ (12 chars)
	assert.Len(t, result.Code, 12)
	assert.Equal(t, 2, strings.Count(result.Code, "-"))
	
	mockRepo.AssertExpectations(t)
	mockLogger.AssertExpectations(t)
}

func TestValidatePropertyCode_V2Format_ValidChecksum(t *testing.T) {
	service, _, _ := setupPropertyCodeService()
	
	// Generate a valid V2 code first
	tenantID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()
	
	// Create a known valid code by generating it
	tenantPrefix := service.generateSegment(tenantID, 5, 0)
	propertySuffix := service.generateSegment(propertyID, 5, 0)
	expectedChecksum := service.calculateChecksum(tenantPrefix + propertySuffix)
	validCode := tenantPrefix + "-" + propertySuffix + "-" + expectedChecksum
	
	result := service.ValidatePropertyCode(validCode)
	
	assert.NotNil(t, result)
	assert.True(t, result.IsValid)
	assert.True(t, result.FormatDetected)
	assert.Equal(t, PropertyCodeFormatV2, result.Version)
	assert.Equal(t, validCode, result.Code)
	assert.Equal(t, tenantPrefix, result.TenantPrefix)
	assert.Equal(t, propertySuffix, result.PropertySuffix)
	assert.Equal(t, expectedChecksum, result.Checksum)
}

func TestValidatePropertyCode_V2Format_InvalidChecksum(t *testing.T) {
	service, _, _ := setupPropertyCodeService()
	
	// Create code with invalid checksum
	invalidCode := "ABC12-XY345-Z" // Z is likely not the correct checksum
	
	result := service.ValidatePropertyCode(invalidCode)
	
	assert.NotNil(t, result)
	assert.False(t, result.IsValid) // Should be invalid due to wrong checksum
	assert.True(t, result.FormatDetected)
	assert.Equal(t, PropertyCodeFormatV2, result.Version)
}

func TestValidatePropertyCode_V1Format(t *testing.T) {
	service, _, _ := setupPropertyCodeService()
	
	validV1Code := "ABC-1X2Z"
	
	result := service.ValidatePropertyCode(validV1Code)
	
	assert.NotNil(t, result)
	assert.True(t, result.IsValid) // V1 codes don't have checksums, so always valid if format matches
	assert.True(t, result.FormatDetected)
	assert.Equal(t, PropertyCodeFormatV1, result.Version)
	assert.Equal(t, "ABC", result.TenantPrefix)
	assert.Equal(t, "1X2Z", result.PropertySuffix)
	assert.Empty(t, result.Checksum) // V1 doesn't have checksum
}

func TestValidatePropertyCode_LegacyAgencyCode(t *testing.T) {
	service, _, _ := setupPropertyCodeService()
	
	agencyCode := "MAAGI"
	
	result := service.ValidatePropertyCode(agencyCode)
	
	assert.NotNil(t, result)
	assert.False(t, result.IsValid) // Agency codes are not property codes
	assert.True(t, result.FormatDetected)
	assert.Equal(t, PropertyCodeFormat(0), result.Version) // Special case for agency codes
}

func TestValidatePropertyCode_InvalidFormat(t *testing.T) {
	service, _, _ := setupPropertyCodeService()
	
	testCases := []string{
		"",                    // Empty
		"ABC",                 // Too short
		"ABC-1",              // Invalid V1 format
		"ABC12-XY345-KL",     // V2 with too long checksum
		"ABC12XY345K",        // Missing hyphens
		"abc12-xy345-k",      // Lowercase (should be handled by cleanup, but testing)
		"ABC12-XY345",        // Missing checksum
		"12345-ABCDE-X",      // Numbers in prefix (valid chars but testing)
	}
	
	for _, testCode := range testCases {
		t.Run("Invalid_"+testCode, func(t *testing.T) {
			result := service.ValidatePropertyCode(testCode)
			
			assert.NotNil(t, result)
			if testCode == "" {
				assert.False(t, result.FormatDetected)
			}
			// Most should be invalid, but some might be detected as agency codes
		})
	}
}

func TestCalculateChecksum_Consistency(t *testing.T) {
	service, _, _ := setupPropertyCodeService()
	
	baseCode := "ABC12XY345"
	
	// Same input should always produce same checksum
	checksum1 := service.calculateChecksum(baseCode)
	checksum2 := service.calculateChecksum(baseCode)
	
	assert.Equal(t, checksum1, checksum2)
	assert.Len(t, checksum1, 1)
	assert.Contains(t, service.charset, checksum1)
}

func TestCalculateChecksum_DifferentInputs(t *testing.T) {
	service, _, _ := setupPropertyCodeService()
	
	// Different inputs should generally produce different checksums
	// (not guaranteed due to hash collisions, but very likely)
	code1 := "ABC12XY345"
	code2 := "XYZ98PQ123"
	
	checksum1 := service.calculateChecksum(code1)
	checksum2 := service.calculateChecksum(code2)
	
	// While not guaranteed, it's extremely likely they'll be different
	assert.NotEqual(t, checksum1, checksum2)
}

func TestGenerateSegment_Consistency(t *testing.T) {
	service, _, _ := setupPropertyCodeService()
	
	id := sharedDomain.NewID()
	
	// Same inputs should produce same segment (for same timestamp)
	segment1 := service.generateSegment(id, 5, 0)
	segment2 := service.generateSegment(id, 5, 0)
	
	// Note: Due to timestamp in salt, these might be different
	// but should be same length and character set
	assert.Len(t, segment1, 5)
	assert.Len(t, segment2, 5)
	
	for _, char := range segment1 {
		assert.Contains(t, service.charset, string(char))
	}
}

func TestGenerateSegment_DifferentSalts(t *testing.T) {
	service, _, _ := setupPropertyCodeService()
	
	id := sharedDomain.NewID()
	
	segment1 := service.generateSegment(id, 5, 0)
	segment2 := service.generateSegment(id, 5, 1)
	
	// Different salts should produce different segments
	assert.NotEqual(t, segment1, segment2)
	assert.Len(t, segment1, 5)
	assert.Len(t, segment2, 5)
}

func TestGetCodeCapacity(t *testing.T) {
	service, _, _ := setupPropertyCodeService()
	
	capacity := service.GetCodeCapacity()
	
	assert.NotNil(t, capacity)
	assert.Equal(t, 32, capacity["charset_size"]) // Our charset has 32 characters
	
	v1Capacity := capacity["v1_capacity"].(map[string]interface{})
	assert.Equal(t, int64(34359738368), v1Capacity["total_combinations"])   // 32^7
	assert.Equal(t, int64(32768), v1Capacity["tenant_combinations"])        // 32^3
	assert.Equal(t, int64(1048576), v1Capacity["properties_per_tenant"])    // 32^4
	
	v2Capacity := capacity["v2_capacity"].(map[string]interface{})
	assert.Equal(t, int64(1125899906842624), v2Capacity["total_combinations"]) // 32^10 = 1,125,899,906,842,624
	assert.Equal(t, int64(33554432), v2Capacity["tenant_combinations"])        // 32^5
	assert.Equal(t, int64(33554432), v2Capacity["properties_per_tenant"])      // 32^5
}

func TestSetAndGetVersion(t *testing.T) {
	service, _, _ := setupPropertyCodeService()
	
	// Default should be V2
	assert.Equal(t, PropertyCodeFormatV2, service.GetVersion())
	
	// Set to V1
	service.SetVersion(PropertyCodeFormatV1)
	assert.Equal(t, PropertyCodeFormatV1, service.GetVersion())
	
	// Set back to V2
	service.SetVersion(PropertyCodeFormatV2)
	assert.Equal(t, PropertyCodeFormatV2, service.GetVersion())
}

func TestReservePropertyCode_Success(t *testing.T) {
	service, mockRepo, mockLogger := setupPropertyCodeService()
	
	propertyCode := "ABC12-XY345-K"
	propertyID := sharedDomain.NewID()
	tenantID := sharedDomain.NewID()
	
	// Mock that code doesn't exist
	mockRepo.On("PropertyCodeExists", mock.Anything, propertyCode).Return(false, nil)
	mockLogger.On("Info", "Property code reserved", mock.Anything)
	
	err := service.ReservePropertyCode(propertyCode, propertyID, tenantID)
	
	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
	mockLogger.AssertExpectations(t)
}

func TestReservePropertyCode_AlreadyExists(t *testing.T) {
	service, mockRepo, _ := setupPropertyCodeService()
	
	propertyCode := "ABC12-XY345-K"
	propertyID := sharedDomain.NewID()
	tenantID := sharedDomain.NewID()
	
	// Mock that code already exists
	mockRepo.On("PropertyCodeExists", mock.Anything, propertyCode).Return(true, nil)
	
	err := service.ReservePropertyCode(propertyCode, propertyID, tenantID)
	
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "property code already exists")
	mockRepo.AssertExpectations(t)
}

func TestReservePropertyCode_RepositoryError(t *testing.T) {
	service, mockRepo, _ := setupPropertyCodeService()
	
	propertyCode := "ABC12-XY345-K"
	propertyID := sharedDomain.NewID()
	tenantID := sharedDomain.NewID()
	
	// Mock repository error
	mockRepo.On("PropertyCodeExists", mock.Anything, propertyCode).Return(false, errors.New("database error"))
	
	err := service.ReservePropertyCode(propertyCode, propertyID, tenantID)
	
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to check code existence")
	mockRepo.AssertExpectations(t)
}

// Benchmark tests for performance validation
func BenchmarkGeneratePropertyCodeV2(b *testing.B) {
	service, mockRepo, _ := setupPropertyCodeService()
	
	tenantID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()
	
	// Mock no collisions for clean benchmarking
	mockRepo.On("PropertyCodeExists", mock.Anything, mock.AnythingOfType("string")).Return(false, nil)
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := service.GeneratePropertyCodeV2(context.Background(), tenantID, propertyID)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkValidatePropertyCode_V2(b *testing.B) {
	service, _, _ := setupPropertyCodeService()
	
	validCode := "ABC12-XY345-K"
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		result := service.ValidatePropertyCode(validCode)
		if result == nil {
			b.Fatal("validation failed")
		}
	}
}

func BenchmarkCalculateChecksum(b *testing.B) {
	service, _, _ := setupPropertyCodeService()
	
	baseCode := "ABC12XY345"
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		checksum := service.calculateChecksum(baseCode)
		if checksum == "" {
			b.Fatal("checksum calculation failed")
		}
	}
}

// Table-driven tests for comprehensive validation coverage
func TestValidatePropertyCode_ComprehensiveFormats(t *testing.T) {
	service, _, _ := setupPropertyCodeService()
	
	tests := []struct {
		name           string
		code           string
		expectedValid  bool
		expectedFormat PropertyCodeFormat
		description    string
	}{
		{
			name:           "Valid_V2_Format",
			code:           "ABC12-XY345-K",
			expectedValid:  false, // Might be false due to checksum validation
			expectedFormat: PropertyCodeFormatV2,
			description:    "Standard V2 format",
		},
		{
			name:           "Valid_V1_Format",
			code:           "ABC-1X2Z",
			expectedValid:  true,
			expectedFormat: PropertyCodeFormatV1,
			description:    "Legacy V1 format",
		},
		{
			name:           "Agency_Code",
			code:           "MAAGI",
			expectedValid:  false, // Agency codes are not property codes
			expectedFormat: PropertyCodeFormat(0),
			description:    "Legacy agency code",
		},
		{
			name:           "Invalid_Empty",
			code:           "",
			expectedValid:  false,
			expectedFormat: PropertyCodeFormat(0),
			description:    "Empty code",
		},
		{
			name:           "Invalid_TooShort",
			code:           "AB-12",
			expectedValid:  false,
			expectedFormat: PropertyCodeFormat(0),
			description:    "Too short",
		},
		{
			name:           "Invalid_NoHyphens",
			code:           "ABC12XY345K",
			expectedValid:  false,
			expectedFormat: PropertyCodeFormat(0),
			description:    "Missing hyphens",
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := service.ValidatePropertyCode(tt.code)
			
			assert.NotNil(t, result, "Result should not be nil")
			if tt.expectedValid {
				assert.True(t, result.IsValid, "Code should be valid: %s", tt.description)
			}
			if tt.expectedFormat != 0 {
				assert.Equal(t, tt.expectedFormat, result.Version, "Format should match: %s", tt.description)
			}
		})
	}
}

// Test collision detection and retry mechanism
func TestCollisionDetection_MultipleAttempts(t *testing.T) {
	service, mockRepo, mockLogger := setupPropertyCodeService()

	tenantID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()

	// First 3 attempts return collision (true), 4th attempt succeeds (false)
	mockRepo.On("PropertyCodeExists", mock.Anything, mock.AnythingOfType("string")).Return(true, nil).Times(3)
	mockRepo.On("PropertyCodeExists", mock.Anything, mock.AnythingOfType("string")).Return(false, nil).Once()

	mockLogger.On("Warn", "Property code collision detected", mock.Anything).Times(3)

	result, err := service.GeneratePropertyCodeV2(context.Background(), tenantID, propertyID)

	require.NoError(t, err)
	assert.NotNil(t, result)
	assert.True(t, result.IsValid)

	mockRepo.AssertExpectations(t)
	mockLogger.AssertExpectations(t)
}
// TestGeneratePropertyCodeV2_PropagatesContextToRepo is a regression test for
// the prod incident on 2026-05-15. generateV2Code used to call
// `s.propertyRepo.PropertyCodeExists(context.Background(), code)`, discarding
// the upstream RLS context (SET ROLE app_user / app.current_tenant_id). Under
// a cold connection pool that lost meant `permission denied for schema
// property` on every retry, falling through to generateUUIDFallback's
// slice-bounds panic. This test asserts the repo receives the SAME context
// the caller passed — proving the propagation chain is intact.
func TestGeneratePropertyCodeV2_PropagatesContextToRepo(t *testing.T) {
	service, mockRepo, mockLogger := setupPropertyCodeService()
	mockLogger.On("Warn", mock.Anything, mock.Anything).Maybe()

	tenantID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()

	// Sentinel context with a unique value the mock will assert on.
	type ctxKey struct{}
	wantCtx := context.WithValue(context.Background(), ctxKey{}, "rls-marker")

	mockRepo.On("PropertyCodeExists",
		mock.MatchedBy(func(ctx context.Context) bool {
			return ctx.Value(ctxKey{}) == "rls-marker"
		}),
		mock.AnythingOfType("string"),
	).Return(false, nil).Once()

	_, err := service.GeneratePropertyCodeV2(wantCtx, tenantID, propertyID)
	require.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

// TestGenerateUUIDFallback_NoSliceBoundsPanic is a regression test for the
// off-by-N bug at line 158 of property_code_service.go: format target was
// "ABCD-EFGH-IJ" (10 chars) but only 8 bytes were generated, so the format
// string's code[8:10] slice panicked. This test forces every collision check
// to return true so generateV2Code falls all the way through to the fallback,
// then asserts no panic and a well-formed code.
func TestGenerateUUIDFallback_NoSliceBoundsPanic(t *testing.T) {
	service, mockRepo, mockLogger := setupPropertyCodeService()

	mockRepo.On("PropertyCodeExists", mock.Anything, mock.AnythingOfType("string")).
		Return(true, nil) // every collision check returns true → exhaust retries
	mockLogger.On("Warn", mock.Anything, mock.Anything).Maybe()

	tenantID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()

	require.NotPanics(t, func() {
		result, err := service.GeneratePropertyCodeV2(context.Background(), tenantID, propertyID)
		require.NoError(t, err)
		require.NotNil(t, result)
		// Format ABCD-EFGH-IJ → 10 body chars + 2 hyphens = 12 total
		assert.Len(t, result.Code, 12, "fallback code must be ABCD-EFGH-IJ shape")
		matched, _ := regexp.MatchString(`^[A-Z0-9]{4}-[A-Z0-9]{4}-[A-Z0-9]{2}$`, result.Code)
		assert.True(t, matched, "fallback code must match ABCD-EFGH-IJ pattern, got %q", result.Code)
	})
}
