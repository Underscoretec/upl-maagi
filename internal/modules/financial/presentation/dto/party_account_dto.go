package dto

import (
	"time"

	"maagi/internal/modules/financial/domain"
)

// ─── Request DTOs ─────────────────────────────────────────────────────────────

// CreatePartyAccountRequest is the request body for
// POST /payment-destinations.
type CreatePartyAccountRequest struct {
	PayeeType       string                 `json:"payee_type" binding:"required"`
	PayeeID         string                 `json:"payee_id" binding:"required,uuid"`
	PayeeName       string                 `json:"payee_name" binding:"required"`
	DestinationKind string                 `json:"destination_kind" binding:"required"`
	DisplayLabel    string                 `json:"display_label" binding:"required"`
	IsPrimary       bool                   `json:"is_primary"`
	Currency        string                 `json:"currency,omitempty"`
	Details         map[string]interface{} `json:"details" binding:"required"`
	// Optional; purposes default to collection for the agency, payout otherwise.
	Purposes        []string `json:"purposes,omitempty"`
	BankID          *string  `json:"bank_id,omitempty"`
	ShowOnDocuments bool     `json:"show_on_documents,omitempty"`
	SortOrder       int      `json:"sort_order,omitempty"`
	Notes           string   `json:"notes,omitempty"`
}

// UpdatePartyAccountRequest is the request body for
// PATCH /payment-destinations/:id.
type UpdatePartyAccountRequest struct {
	DisplayLabel    *string                `json:"display_label,omitempty"`
	IsPrimary       *bool                  `json:"is_primary,omitempty"`
	Details         map[string]interface{} `json:"details,omitempty"`
	Purposes        []string               `json:"purposes,omitempty"`
	BankID          *string                `json:"bank_id,omitempty"`
	ShowOnDocuments *bool                  `json:"show_on_documents,omitempty"`
	SortOrder       *int                   `json:"sort_order,omitempty"`
	Notes           *string                `json:"notes,omitempty"`
	Currency        *string                `json:"currency,omitempty"`
}

// VerifyPartyAccountRequest is the request body for
// POST /payment-destinations/:id/verify.
type VerifyPartyAccountRequest struct {
	Method string `json:"method" binding:"required"`
}

// ─── Response DTO ─────────────────────────────────────────────────────────────

// PartyAccountResponse is the API representation of a
// domain.PartyAccount.
type PartyAccountResponse struct {
	ID        string `json:"id"`
	TenantID  string `json:"tenant_id"`
	CreatedBy string `json:"created_by"`
	UpdatedBy string `json:"updated_by"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
	Version   int    `json:"version"`

	PayeeType string `json:"payee_type"`
	PayeeID   string `json:"payee_id"`
	PayeeName string `json:"payee_name"`

	Kind    string                 `json:"kind"`
	Details map[string]interface{} `json:"details"`

	IsPrimary bool   `json:"is_primary"`
	Label     string `json:"label"`
	Currency  string `json:"currency"`
	Active    bool   `json:"active"`

	Purposes        []string `json:"purposes"`
	BankID          *string  `json:"bank_id,omitempty"`
	ShowOnDocuments bool     `json:"show_on_documents"`
	SortOrder       int      `json:"sort_order"`
	Notes           string   `json:"notes,omitempty"`

	Verified           bool    `json:"verified"`
	VerifiedAt         *string `json:"verified_at,omitempty"`
	VerifiedBy         *string `json:"verified_by,omitempty"`
	VerificationMethod string  `json:"verification_method,omitempty"`

	DeletedBy *string `json:"deleted_by,omitempty"`
	DeletedAt *string `json:"deleted_at,omitempty"`

	// NumberChangedAt is when the account's number (account number, IBAN,
	// SWIFT, routing number, RIB key or phone) last changed after the account
	// was created; omitted when it never did.
	NumberChangedAt *string `json:"number_changed_at,omitempty"`
}

// PartyAccountDetailsResponse is an account's full, unmasked details
// (GET /payment-destinations/:id/details).
type PartyAccountDetailsResponse struct {
	ID      string                 `json:"id"`
	Details map[string]interface{} `json:"details"`
}

// PartyAccountListResponse wraps a slice of PartyAccountResponse
// for the list endpoint.
type PartyAccountListResponse struct {
	Items []PartyAccountResponse `json:"items"`
	Total int                    `json:"total"`
}

// ─── Converter ────────────────────────────────────────────────────────────────

// PartyAccountToResponse converts a domain.PartyAccount to its
// API representation.
func PartyAccountToResponse(pd *domain.PartyAccount) PartyAccountResponse {
	r := PartyAccountResponse{
		ID:        pd.ID.String(),
		TenantID:  pd.TenantID.String(),
		CreatedBy: pd.CreatedBy.String(),
		UpdatedBy: pd.UpdatedBy.String(),
		CreatedAt: pd.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt: pd.UpdatedAt.UTC().Format(time.RFC3339),
		Version:   pd.Version,

		PayeeType: string(pd.HolderType),
		PayeeID:   pd.HolderID.String(),
		PayeeName: pd.HolderName,

		Kind:    string(pd.Kind),
		Details: convertJSONToMap(pd.Details),

		IsPrimary: pd.IsPrimary,
		Label:     pd.Label,
		Currency:  pd.Currency,
		Active:    pd.Active,

		Verified:           pd.Verified,
		VerificationMethod: pd.VerificationMethod,
	}

	r.Purposes = make([]string, 0, len(pd.Purposes))
	for _, p := range pd.Purposes {
		r.Purposes = append(r.Purposes, string(p))
	}
	r.BankID = fmtIDPtr(pd.BankID)
	r.ShowOnDocuments = pd.ShowOnDocuments
	r.SortOrder = pd.SortOrder
	r.Notes = pd.Notes

	r.VerifiedAt = fmtTimePtr(pd.VerifiedAt)
	r.VerifiedBy = fmtIDPtr(pd.VerifiedBy)
	r.DeletedBy = fmtIDPtr(pd.DeletedBy)
	r.DeletedAt = fmtTimePtr(pd.DeletedAt)

	return r
}

// PartyAccountChangeResponse is one entry of an account's change history.
// Changes maps a field to {"from": x, "to": y} (empty for a view); account
// numbers, IBANs and the like are masked to their last 4 characters.
type PartyAccountChangeResponse struct {
	ID            string                        `json:"id"`
	Action        string                        `json:"action"`
	ChangedBy     *string                       `json:"changed_by,omitempty"`
	ChangedByName string                        `json:"changed_by_name,omitempty"` // display name of changed_by; omitted when unknown
	ChangedAt     string                        `json:"changed_at"`
	Changes       map[string]domain.FieldChange `json:"changes"`
}

// PartyAccountChangesToResponse maps a history to its API shape; an empty
// history is an empty list, never null.
func PartyAccountChangesToResponse(items []*domain.PartyAccountChange) []PartyAccountChangeResponse {
	out := make([]PartyAccountChangeResponse, 0, len(items))
	for _, c := range items {
		r := PartyAccountChangeResponse{
			ID:            c.ID.String(),
			Action:        string(c.Action),
			ChangedAt:     c.ChangedAt.UTC().Format(time.RFC3339),
			Changes:       c.Changes,
			ChangedByName: c.ChangedByName,
		}
		if r.Changes == nil {
			r.Changes = map[string]domain.FieldChange{}
		}
		if c.ChangedBy != nil {
			s := c.ChangedBy.String()
			r.ChangedBy = &s
		}
		out = append(out, r)
	}
	return out
}

// PartyAccountDetailsToResponse is the account's full details, unmasked.
func PartyAccountDetailsToResponse(pd *domain.PartyAccount) PartyAccountDetailsResponse {
	return PartyAccountDetailsResponse{ID: pd.ID.String(), Details: convertJSONToMap(pd.Details)}
}
