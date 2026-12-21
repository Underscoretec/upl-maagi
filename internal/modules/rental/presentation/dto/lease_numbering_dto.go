package dto

// LeaseNumberingSchemeResponse is the JSON representation of a LeaseNumberingScheme
// returned by the API. The Samples field is populated only on the active scheme
// endpoint (it contains three preview numbers generated from the active config).
type LeaseNumberingSchemeResponse struct {
	ID            string   `json:"id"`
	Template      string   `json:"template"`
	Prefix        string   `json:"prefix"`
	SeqResetMode  string   `json:"seq_reset_mode"`
	SeqPadding    int      `json:"seq_padding"`
	EffectiveFrom string   `json:"effective_from"`
	ReplacedAt    *string  `json:"replaced_at,omitempty"`
	Confirmed     bool     `json:"confirmed"`
	Samples       []string `json:"samples,omitempty"`
	// AvailableTokens lists the template tokens usable in a lease number.
	AvailableTokens []NumberingTokenResponse `json:"available_tokens"`
}

// NumberingTokenResponse describes one template token for the settings UI.
type NumberingTokenResponse struct {
	Token     string   `json:"token"`
	Context   bool     `json:"context"`
	AppliesTo []string `json:"applies_to"`
}

// UpdateLeaseNumberingRequest is the request body for PUT /tenants/current/lease-numbering.
type UpdateLeaseNumberingRequest struct {
	Template       string `json:"template"        binding:"required"`
	Prefix         string `json:"prefix"`
	SeqResetMode   string `json:"seq_reset_mode"  binding:"required"`
	SeqPadding     int    `json:"seq_padding"     binding:"required,min=1,max=10"`
	StartingNumber int64  `json:"starting_number"`
}

// PreviewLeaseNumberingRequest is the request body for POST /tenants/current/lease-numbering/preview.
type PreviewLeaseNumberingRequest struct {
	Template       string `json:"template"        binding:"required"`
	Prefix         string `json:"prefix"`
	SeqResetMode   string `json:"seq_reset_mode"  binding:"required"`
	SeqPadding     int    `json:"seq_padding"     binding:"required,min=1,max=10"`
	StartingNumber int64  `json:"starting_number"`
}

// PreviewLeaseNumberingResponse contains the generated samples and any conflicting
// lease numbers already present in the database.
type PreviewLeaseNumberingResponse struct {
	Samples   []string `json:"samples"`
	Conflicts []string `json:"conflicts"`
}
