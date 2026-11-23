package middleware

import (
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"
	"maagi/internal/shared/presentation"
)

// PropertyCodeFormat represents different property code formats
type PropertyCodeFormat int

const (
	PropertyCodeFormatUnknown PropertyCodeFormat = 0
	PropertyCodeFormatAgency  PropertyCodeFormat = 1 // Legacy agency codes
	PropertyCodeFormatV1      PropertyCodeFormat = 2 // ABC-1X2Z
	PropertyCodeFormatV2      PropertyCodeFormat = 3 // ABC12-XY345-K
)

// PropertyCodeInfo contains detected format information
type PropertyCodeInfo struct {
	OriginalCode   string             `json:"original_code"`
	CleanedCode    string             `json:"cleaned_code"`
	Format         PropertyCodeFormat `json:"format"`
	FormatName     string             `json:"format_name"`
	IsValid        bool               `json:"is_valid"`
	ValidationInfo map[string]interface{} `json:"validation_info,omitempty"`
}

// PropertyCodeDetectionMiddleware detects and validates property code formats
// This middleware should be applied to routes that accept property codes as parameters
func PropertyCodeDetectionMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Check if this route has property code parameters
		propertyCodeParams := []string{"code", "property_code", "propertyCode"}
		
		var codeToProcess string
		var paramName string
		
		// Find property code in path parameters
		for _, param := range propertyCodeParams {
			if value := c.Param(param); value != "" {
				codeToProcess = value
				paramName = param
				break
			}
		}
		
		// If no property code found in params, check query parameters
		if codeToProcess == "" {
			for _, param := range propertyCodeParams {
				if value := c.Query(param); value != "" {
					codeToProcess = value
					paramName = param
					break
				}
			}
		}
		
		// If property code found, detect format and validate
		if codeToProcess != "" {
			codeInfo := detectPropertyCodeFormat(codeToProcess)
			
			// Add code info to context for use by handlers
			c.Set("property_code_info", codeInfo)
			c.Set("property_code_param_name", paramName)
			
			// Optionally validate format before proceeding
			if shouldValidateFormat(c.Request.URL.Path) && !codeInfo.IsValid {
				presentation.SendErrorResponse(c, http.StatusBadRequest, 
					"Invalid property code format", 
					fmt.Errorf("code %s has invalid format %s", codeInfo.OriginalCode, codeInfo.FormatName))
				c.Abort()
				return
			}
		}
		
		c.Next()
	}
}

// detectPropertyCodeFormat analyzes a code string and determines its format
func detectPropertyCodeFormat(code string) PropertyCodeInfo {
	// Clean the input
	originalCode := code
	cleanedCode := strings.ToUpper(strings.TrimSpace(code))
	
	info := PropertyCodeInfo{
		OriginalCode: originalCode,
		CleanedCode:  cleanedCode,
		Format:       PropertyCodeFormatUnknown,
		FormatName:   "unknown",
		IsValid:      false,
		ValidationInfo: make(map[string]interface{}),
	}
	
	// Detect V2 format first (more specific): ABC12-XY345-K
	if v2Info := detectV2Format(cleanedCode); v2Info != nil {
		info.Format = PropertyCodeFormatV2
		info.FormatName = "property_code_v2"
		info.IsValid = v2Info.IsValid
		info.ValidationInfo = map[string]interface{}{
			"pattern":         "ABC12-XY345-K",
			"tenant_prefix":   v2Info.TenantPrefix,
			"property_suffix": v2Info.PropertySuffix,
			"checksum":        v2Info.Checksum,
			"checksum_valid":  v2Info.ChecksumValid,
			"length":          13,
		}
		return info
	}
	
	// Detect V1 format: ABC-1X2Z
	if v1Info := detectV1Format(cleanedCode); v1Info != nil {
		info.Format = PropertyCodeFormatV1
		info.FormatName = "property_code_v1"
		info.IsValid = true // V1 codes don't have checksums, so valid if format matches
		info.ValidationInfo = map[string]interface{}{
			"pattern":         "ABC-1X2Z",
			"tenant_prefix":   v1Info.TenantPrefix,
			"property_suffix": v1Info.PropertySuffix,
			"length":          8,
		}
		return info
	}
	
	// Detect legacy agency code: 3-6 alphanumeric characters
	if isAgencyCode(cleanedCode) {
		info.Format = PropertyCodeFormatAgency
		info.FormatName = "agency_code_legacy"
		info.IsValid = false // Agency codes are valid format but not property codes
		info.ValidationInfo = map[string]interface{}{
			"pattern":     "3-6 alphanumeric",
			"length":      len(cleanedCode),
			"is_legacy":   true,
			"deprecated":  true,
		}
		return info
	}
	
	// Unknown format
	info.ValidationInfo = map[string]interface{}{
		"length": len(cleanedCode),
		"errors": []string{"Unknown format", "Expected formats: ABC-1X2Z or ABC12-XY345-K"},
	}
	
	return info
}

// V2FormatInfo contains parsed V2 format information
type V2FormatInfo struct {
	TenantPrefix   string
	PropertySuffix string
	Checksum       string
	ChecksumValid  bool
	IsValid        bool
}

// detectV2Format detects and validates V2 format: ABC12-XY345-K
func detectV2Format(code string) *V2FormatInfo {
	// Pattern: 5 chars - 5 chars - 1 char
	v2Pattern := regexp.MustCompile(`^([A-Z0-9]{5})-([A-Z0-9]{5})-([A-Z0-9]{1})$`)
	matches := v2Pattern.FindStringSubmatch(code)
	
	if len(matches) != 4 {
		return nil
	}
	
	tenantPrefix := matches[1]
	propertySuffix := matches[2]
	providedChecksum := matches[3]
	
	// Validate checksum (simplified - in real implementation, use the service)
	expectedChecksum := calculateSimpleChecksum(tenantPrefix + propertySuffix)
	checksumValid := expectedChecksum == providedChecksum
	
	return &V2FormatInfo{
		TenantPrefix:   tenantPrefix,
		PropertySuffix: propertySuffix,
		Checksum:       providedChecksum,
		ChecksumValid:  checksumValid,
		IsValid:        checksumValid, // V2 requires valid checksum
	}
}

// V1FormatInfo contains parsed V1 format information
type V1FormatInfo struct {
	TenantPrefix   string
	PropertySuffix string
}

// detectV1Format detects V1 format: ABC-1X2Z
func detectV1Format(code string) *V1FormatInfo {
	// Pattern: 3 chars - 4 chars
	v1Pattern := regexp.MustCompile(`^([A-Z0-9]{3})-([A-Z0-9]{4})$`)
	matches := v1Pattern.FindStringSubmatch(code)
	
	if len(matches) != 3 {
		return nil
	}
	
	return &V1FormatInfo{
		TenantPrefix:   matches[1],
		PropertySuffix: matches[2],
	}
}

// isAgencyCode checks if the code matches legacy agency code pattern
func isAgencyCode(code string) bool {
	// Agency codes are typically 3-6 characters without hyphens
	agencyPattern := regexp.MustCompile(`^[A-Z0-9]{3,6}$`)
	return agencyPattern.MatchString(code)
}

// calculateSimpleChecksum calculates a simple checksum for middleware validation
// Note: This is a simplified version. Production should use the service's checksum
func calculateSimpleChecksum(code string) string {
	charset := "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	sum := 0
	
	for i, ch := range code {
		if value := strings.IndexByte(charset, byte(ch)); value >= 0 {
			sum += value * (i + 1)
		}
	}
	
	return string(charset[sum%len(charset)])
}

// shouldValidateFormat determines if format validation should be enforced for a route
func shouldValidateFormat(path string) bool {
	// Define routes that require strict format validation
	strictValidationRoutes := []string{
		"/properties/codes/",     // Property code lookup routes
		"/auth/renter/signup",    // Renter signup with property code
		"/properties/verify-code", // Property code verification
	}
	
	for _, route := range strictValidationRoutes {
		if strings.Contains(path, route) {
			return true
		}
	}
	
	return false
}

// PropertyCodeValidationMiddleware provides additional validation for specific routes
// This middleware should be applied after PropertyCodeDetectionMiddleware
func PropertyCodeValidationMiddleware(requireValidFormat bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		codeInfoInterface, exists := c.Get("property_code_info")
		if !exists {
			// No property code detected, continue
			c.Next()
			return
		}
		
		codeInfo, ok := codeInfoInterface.(PropertyCodeInfo)
		if !ok {
			presentation.SendErrorResponse(c, http.StatusInternalServerError, 
				"Failed to process property code information", nil)
			c.Abort()
			return
		}
		
		// Check if valid format is required
		if requireValidFormat && !codeInfo.IsValid {
			var errorMsg string
			// Add specific error messages based on format
			switch codeInfo.Format {
			case PropertyCodeFormatV2:
				if validationInfo := codeInfo.ValidationInfo; validationInfo != nil {
					if checksumValid, exists := validationInfo["checksum_valid"].(bool); exists && !checksumValid {
						errorMsg = "Invalid checksum - please check for typos"
					}
				}
			case PropertyCodeFormatAgency:
				errorMsg = "Agency codes are no longer supported - please use property codes"
			default:
				errorMsg = "Invalid property code format - expected ABC-1X2Z or ABC12-XY345-K"
			}
			
			if errorMsg == "" {
				errorMsg = "Invalid property code"
			}
			
			presentation.SendErrorResponse(c, http.StatusBadRequest, 
				"Invalid property code", fmt.Errorf("%s: %s", errorMsg, codeInfo.OriginalCode))
			c.Abort()
			return
		}
		
		c.Next()
	}
}

// GetPropertyCodeInfo retrieves property code information from the context
// Helper function for handlers to access detected property code information
func GetPropertyCodeInfo(c *gin.Context) (*PropertyCodeInfo, bool) {
	codeInfoInterface, exists := c.Get("property_code_info")
	if !exists {
		return nil, false
	}
	
	codeInfo, ok := codeInfoInterface.(PropertyCodeInfo)
	if !ok {
		return nil, false
	}
	
	return &codeInfo, true
}