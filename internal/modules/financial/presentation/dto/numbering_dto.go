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
