package services

// PropertyCodeValidationResponse represents the response for property code validation
type PropertyCodeValidationResponse struct {
	Code           string `json:"code"`
	IsValid        bool   `json:"is_valid"`
	FormatDetected bool   `json:"format_detected"`
	Version        int    `json:"version"`
	Details        *PropertyCodeDetails `json:"details,omitempty"`
	Errors         []string `json:"errors,omitempty"`
	Warnings       []string `json:"warnings,omitempty"`
}

// PropertyCodeDetails provides detailed information about a property code
type PropertyCodeDetails struct {
	TenantPrefix     string `json:"tenant_prefix"`
	PropertySuffix   string `json:"property_suffix"`
	Checksum         string `json:"checksum,omitempty"`
	ChecksumValid    *bool  `json:"checksum_valid,omitempty"`
	FormatName       string `json:"format_name"`
	FormatPattern    string `json:"format_pattern"`
	Length           int    `json:"length"`
	SupportsChecksum bool   `json:"supports_checksum"`
}

// PropertyCodeResponse represents the response for property code generation
type PropertyCodeResponse struct {
	PropertyID       string               `json:"property_id"`
	PropertyCode     string               `json:"property_code"`
	Version          int                  `json:"version"`
	GeneratedAt      string               `json:"generated_at"`
	Details          *PropertyCodeDetails `json:"details"`
	CollisionCount   int                  `json:"collision_count,omitempty"`
	GenerationMethod string               `json:"generation_method"` // "standard", "retry", "fallback"
}