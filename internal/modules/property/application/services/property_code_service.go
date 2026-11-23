package services

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"maagi/internal/modules/property/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// PropertyCodeFormat represents the version of property code format
type PropertyCodeFormat int

const (
	PropertyCodeFormatV1 PropertyCodeFormat = 1 // ABC-1X2Z (legacy)
	PropertyCodeFormatV2 PropertyCodeFormat = 2 // ABC12-XY345-K (enhanced)
)

// PropertyCodeService handles property code generation, validation, and format detection
type PropertyCodeService struct {
	propertyRepo domain.PropertyRepository
	logger       sharedDomain.Logger
	version      PropertyCodeFormat
	charset      string
}

// NewPropertyCodeService creates a new property code service
func NewPropertyCodeService(propertyRepo domain.PropertyRepository, logger sharedDomain.Logger) *PropertyCodeService {
	return &PropertyCodeService{
		propertyRepo: propertyRepo,
		logger:       logger,
		version:      PropertyCodeFormatV2, // Default to latest version
		charset:      "ABCDEFGHJKLMNPQRSTUVWXYZ23456789", // Exclude confusing chars (0,O,1,I,L)
	}
}

// PropertyCodeInfo contains information about a generated or validated property code
type PropertyCodeInfo struct {
	Code           string             `json:"code"`
	Version        PropertyCodeFormat `json:"version"`
	TenantPrefix   string             `json:"tenant_prefix"`
	PropertySuffix string             `json:"property_suffix"`
	Checksum       string             `json:"checksum,omitempty"`
	IsValid        bool               `json:"is_valid"`
	FormatDetected bool               `json:"format_detected"`
}

// GeneratePropertyCode generates a property code using the current version format.
// ctx must be the caller's request/background context — passing context.Background()
// here drops the SET ROLE / RLS state established upstream (see prod incident from
// 2026-05-15: PropertyCodeExists ran without app_user grants and 5x retried into
// generateUUIDFallback's slice-bounds panic, killing the import worker).
func (s *PropertyCodeService) GeneratePropertyCode(ctx context.Context, tenantID, propertyID sharedDomain.ID) (*PropertyCodeInfo, error) {
	switch s.version {
	case PropertyCodeFormatV1:
		return s.generateV1Code(tenantID, propertyID)
	case PropertyCodeFormatV2:
		return s.generateV2Code(ctx, tenantID, propertyID)
	default:
		return nil, fmt.Errorf("unsupported property code version: %d", s.version)
	}
}

// GeneratePropertyCodeV2 generates a v2 format property code with collision detection.
// See GeneratePropertyCode for the ctx-propagation rationale.
func (s *PropertyCodeService) GeneratePropertyCodeV2(ctx context.Context, tenantID, propertyID sharedDomain.ID) (*PropertyCodeInfo, error) {
	return s.generateV2Code(ctx, tenantID, propertyID)
}

// generateV2Code generates ABC12-XY345-K format with checksum
func (s *PropertyCodeService) generateV2Code(ctx context.Context, tenantID, propertyID sharedDomain.ID) (*PropertyCodeInfo, error) {
	const maxRetries = 5

	for attempt := 0; attempt < maxRetries; attempt++ {
		// Generate 5-char tenant prefix
		tenantPrefix := s.generateSegment(tenantID, 5, attempt)

		// Generate 5-char property suffix
		propertySuffix := s.generateSegment(propertyID, 5, attempt)

		// Calculate checksum
		baseCode := fmt.Sprintf("%s%s", tenantPrefix, propertySuffix)
		checksum := s.calculateChecksum(baseCode)

		// Format with hyphens: ABC12-XY345-K
		code := fmt.Sprintf("%s-%s-%s", tenantPrefix, propertySuffix, checksum)

		// Check for collisions
		exists, err := s.propertyRepo.PropertyCodeExists(ctx, code)
		if err != nil {
			s.logger.Error("Error checking property code existence", 
				sharedDomain.Field{Key: "error", Value: err.Error()}, 
				sharedDomain.Field{Key: "attempt", Value: attempt + 1})
			continue
		}
		
		if !exists {
			return &PropertyCodeInfo{
				Code:           code,
				Version:        PropertyCodeFormatV2,
				TenantPrefix:   tenantPrefix,
				PropertySuffix: propertySuffix,
				Checksum:       checksum,
				IsValid:        true,
				FormatDetected: true,
			}, nil
		}
		
		// Log collision for monitoring
		s.logger.Warn("Property code collision detected", 
			sharedDomain.Field{Key: "code", Value: code}, 
			sharedDomain.Field{Key: "attempt", Value: attempt + 1}, 
			sharedDomain.Field{Key: "tenant_id", Value: tenantID.String()}, 
			sharedDomain.Field{Key: "property_id", Value: propertyID.String()})
	}
	
	// Ultimate fallback: UUID-based code
	return s.generateUUIDFallback(tenantID, propertyID)
}

// generateV1Code generates ABC-1X2Z format (legacy support)
func (s *PropertyCodeService) generateV1Code(tenantID, propertyID sharedDomain.ID) (*PropertyCodeInfo, error) {
	// Generate 3-char tenant prefix
	tenantPrefix := s.generateSegment(tenantID, 3, 0)
	
	// Generate 4-char property suffix
	propertySuffix := s.generateSegment(propertyID, 4, 0)
	
	// Format with hyphen: ABC-1X2Z
	code := fmt.Sprintf("%s-%s", tenantPrefix, propertySuffix)
	
	return &PropertyCodeInfo{
		Code:           code,
		Version:        PropertyCodeFormatV1,
		TenantPrefix:   tenantPrefix,
		PropertySuffix: propertySuffix,
		IsValid:        true,
		FormatDetected: true,
	}, nil
}

// generateUUIDFallback generates a UUID-based code as ultimate fallback.
// Format target is ABCD-EFGH-IJ — that's 10 chars in the body. The original
// implementation generated only 8 bytes and then sliced code[8:10], which
// panicked with "slice bounds out of range [:10] with length 8" the moment
// the fallback was actually exercised (prod incident 2026-05-15). Latent
// bug since the file's introduction; surfaced when an upstream RLS error
// pushed flow into the fallback path. See generateV2Code's ctx-propagation
// fix for the upstream cause.
func (s *PropertyCodeService) generateUUIDFallback(tenantID, propertyID sharedDomain.ID) (*PropertyCodeInfo, error) {
	bytes := make([]byte, 10)
	if _, err := rand.Read(bytes); err != nil {
		return nil, fmt.Errorf("failed to generate random fallback code: %w", err)
	}

	code := ""
	for _, b := range bytes {
		code += string(s.charset[int(b)%len(s.charset)])
	}

	// Format as UUID-style code: ABCD-EFGH-IJ
	formattedCode := fmt.Sprintf("%s-%s-%s", code[:4], code[4:8], code[8:10])
	
	s.logger.Warn("Using UUID fallback code", 
		sharedDomain.Field{Key: "code", Value: formattedCode}, 
		sharedDomain.Field{Key: "tenant_id", Value: tenantID.String()}, 
		sharedDomain.Field{Key: "property_id", Value: propertyID.String()})
	
	return &PropertyCodeInfo{
		Code:           formattedCode,
		Version:        PropertyCodeFormatV2, // Treat as v2 for compatibility
		IsValid:        true,
		FormatDetected: true,
	}, nil
}

// ValidatePropertyCode validates any format of property code
func (s *PropertyCodeService) ValidatePropertyCode(code string) *PropertyCodeInfo {
	// Clean the input
	cleanCode := strings.ToUpper(strings.TrimSpace(code))
	
	// Detect format and validate
	if info := s.detectAndValidateV2(cleanCode); info != nil {
		return info
	}
	
	if info := s.detectAndValidateV1(cleanCode); info != nil {
		return info
	}
	
	// Check if it might be an agency code (legacy)
	if s.isLegacyAgencyCode(cleanCode) {
		return &PropertyCodeInfo{
			Code:           cleanCode,
			Version:        0, // Special case for agency codes
			IsValid:        false, // Agency codes are not property codes
			FormatDetected: true,
		}
	}
	
	return &PropertyCodeInfo{
		Code:           cleanCode,
		IsValid:        false,
		FormatDetected: false,
	}
}

// detectAndValidateV2 detects and validates v2 format: ABC12-XY345-K
func (s *PropertyCodeService) detectAndValidateV2(code string) *PropertyCodeInfo {
	// Pattern: 5 chars - 5 chars - 1 char
	v2Pattern := regexp.MustCompile(`^([A-Z0-9]{5})-([A-Z0-9]{5})-([A-Z0-9]{1})$`)
	matches := v2Pattern.FindStringSubmatch(code)
	
	if len(matches) != 4 {
		return nil
	}
	
	tenantPrefix := matches[1]
	propertySuffix := matches[2]
	providedChecksum := matches[3]
	
	// Validate checksum
	expectedChecksum := s.calculateChecksum(tenantPrefix + propertySuffix)
	isValid := expectedChecksum == providedChecksum
	
	return &PropertyCodeInfo{
		Code:           code,
		Version:        PropertyCodeFormatV2,
		TenantPrefix:   tenantPrefix,
		PropertySuffix: propertySuffix,
		Checksum:       providedChecksum,
		IsValid:        isValid,
		FormatDetected: true,
	}
}

// detectAndValidateV1 detects and validates v1 format: ABC-1X2Z
func (s *PropertyCodeService) detectAndValidateV1(code string) *PropertyCodeInfo {
	// Pattern: 3 chars - 4 chars
	v1Pattern := regexp.MustCompile(`^([A-Z0-9]{3})-([A-Z0-9]{4})$`)
	matches := v1Pattern.FindStringSubmatch(code)
	
	if len(matches) != 3 {
		return nil
	}
	
	return &PropertyCodeInfo{
		Code:           code,
		Version:        PropertyCodeFormatV1,
		TenantPrefix:   matches[1],
		PropertySuffix: matches[2],
		IsValid:        true, // v1 codes don't have checksums
		FormatDetected: true,
	}
}

// isLegacyAgencyCode checks if the code might be a legacy agency code
func (s *PropertyCodeService) isLegacyAgencyCode(code string) bool {
	// Agency codes are typically 3-6 characters without hyphens
	agencyPattern := regexp.MustCompile(`^[A-Z0-9]{3,6}$`)
	return agencyPattern.MatchString(code)
}

// generateSegment generates a code segment of specified length
func (s *PropertyCodeService) generateSegment(id sharedDomain.ID, length int, salt int) string {
	// Add salt to prevent collisions in retry attempts
	input := fmt.Sprintf("%s-%d-%d", id.String(), salt, time.Now().UnixNano()%1000)
	hash := sha256.Sum256([]byte(input))
	
	segment := ""
	hashLen := len(hash)
	
	for i := 0; i < length; i++ {
		// Use different hash bytes for each character
		byteIndex := (i * 7) % hashLen // Prime number to ensure good distribution
		segment += string(s.charset[hash[byteIndex]%byte(len(s.charset))])
	}
	
	return segment
}

// calculateChecksum calculates a checksum for the given code
func (s *PropertyCodeService) calculateChecksum(code string) string {
	if len(code) == 0 {
		return ""
	}
	
	sum := 0
	charsetLen := len(s.charset)
	
	// Weighted sum algorithm for better error detection
	for i, ch := range code {
		if value := strings.IndexByte(s.charset, byte(ch)); value >= 0 {
			weight := (i + 1) // Position-based weighting
			sum += value * weight
		}
	}
	
	// Add length factor to prevent anagrams from having same checksum
	sum += len(code) * 31 // Prime number multiplier
	
	return string(s.charset[sum%charsetLen])
}

// ReservePropertyCode atomically reserves a property code
func (s *PropertyCodeService) ReservePropertyCode(code string, propertyID sharedDomain.ID, tenantID sharedDomain.ID) error {
	// This would typically be implemented with database-level constraints
	// or distributed locking mechanisms in production
	exists, err := s.propertyRepo.PropertyCodeExists(context.Background(), code)
	if err != nil {
		return fmt.Errorf("failed to check code existence: %w", err)
	}
	
	if exists {
		return errors.New("property code already exists")
	}
	
	// In a real implementation, this would be an atomic operation
	// For now, we rely on database constraints
	s.logger.Info("Property code reserved", 
		sharedDomain.Field{Key: "code", Value: code}, 
		sharedDomain.Field{Key: "property_id", Value: propertyID.String()}, 
		sharedDomain.Field{Key: "tenant_id", Value: tenantID.String()})
	
	return nil
}

// GetCodeCapacity returns the theoretical capacity for different code formats
func (s *PropertyCodeService) GetCodeCapacity() map[string]interface{} {
	charsetSize := len(s.charset)
	
	return map[string]interface{}{
		"charset_size": charsetSize,
		"v1_capacity": map[string]interface{}{
			"total_combinations":    pow(charsetSize, 7), // 3 + 4 chars
			"tenant_combinations":   pow(charsetSize, 3),
			"properties_per_tenant": pow(charsetSize, 4),
		},
		"v2_capacity": map[string]interface{}{
			"total_combinations":    pow(charsetSize, 10), // 5 + 5 chars (excluding checksum)
			"tenant_combinations":   pow(charsetSize, 5),
			"properties_per_tenant": pow(charsetSize, 5),
		},
	}
}

// SetVersion sets the default property code format version
func (s *PropertyCodeService) SetVersion(version PropertyCodeFormat) {
	s.version = version
}

// GetVersion returns the current property code format version
func (s *PropertyCodeService) GetVersion() PropertyCodeFormat {
	return s.version
}

// Helper function for integer power calculation
func pow(base, exp int) int64 {
	result := int64(1)
	for i := 0; i < exp; i++ {
		result *= int64(base)
	}
	return result
}