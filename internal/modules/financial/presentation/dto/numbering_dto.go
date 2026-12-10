package dto

// NumberingSchemeResponse is the wire representation of a tenant's numbering
// scheme for a given document_type.
type NumberingSchemeResponse struct {
	ID            string   `json:"id"`
	DocumentType  string   `json:"document_type"`
	Template      string   `json:"template"`
	Prefix        string   `json:"prefix"`
	SeqResetMode  string   `json:"seq_reset_mode"`
	SeqPadding    int      `json:"seq_padding"`
	EffectiveFrom string   `json:"effective_from"`
	ReplacedAt    *string  `json:"replaced_at,omitempty"`
	Confirmed     bool     `json:"confirmed"`
	Samples       []string `json:"samples,omitempty"`
	// AvailableTokens lists the template tokens usable for this document type.
	AvailableTokens []NumberingTokenResponse `json:"available_tokens"`
	// AgencyCode is the agency's effective code, the value of {TENANT_CODE}
	// (company_info.short_code, or the derived default). Present on GET only.
	AgencyCode string `json:"agency_code,omitempty"`
}

// NumberingTokenResponse describes one template token for the settings UI.
type NumberingTokenResponse struct {
	Token     string   `json:"token"`
	Context   bool     `json:"context"`
	AppliesTo []string `json:"applies_to"`
}

// UpdateNumberingRequest replaces the active numbering scheme for a document_type.
type UpdateNumberingRequest struct {
	Template       string `json:"template" binding:"required"`
	Prefix         string `json:"prefix"`
	SeqResetMode   string `json:"seq_reset_mode" binding:"required"`
	SeqPadding     int    `json:"seq_padding" binding:"required,min=1,max=10"`
	StartingNumber int64  `json:"starting_number"`
}

// PreviewNumberingRequest previews a candidate scheme without persisting.
type PreviewNumberingRequest struct {
	Template     string `json:"template" binding:"required"`
	Prefix       string `json:"prefix"`
	SeqResetMode string `json:"seq_reset_mode" binding:"required"`
	SeqPadding   int    `json:"seq_padding" binding:"required,min=1,max=10"`
}

// PreviewNumberingResponse returns sample numbers for a candidate scheme.
type PreviewNumberingResponse struct {
	Samples []string `json:"samples"`
}
