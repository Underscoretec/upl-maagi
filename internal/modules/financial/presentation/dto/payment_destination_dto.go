package dto

import (
	"time"

	"maagi/internal/modules/financial/domain"
)

// ─── Request DTOs ─────────────────────────────────────────────────────────────

// CreatePaymentDestinationRequest is the request body for
// POST /payment-destinations.
type CreatePaymentDestinationRequest struct {
	PayeeType       string                 `json:"payee_type" binding:"required"`
	PayeeID         string                 `json:"payee_id" binding:"required,uuid"`
	PayeeName       string                 `json:"payee_name" binding:"required"`
	DestinationKind string                 `json:"destination_kind" binding:"required"`
	DisplayLabel    string                 `json:"display_label" binding:"required"`
	IsPrimary       bool                   `json:"is_primary"`
	Currency        string                 `json:"currency,omitempty"`
	Details         map[string]interface{} `json:"details" binding:"required"`
}

// UpdatePaymentDestinationRequest is the request body for
// PATCH /payment-destinations/:id.
type UpdatePaymentDestinationRequest struct {
	DisplayLabel *string                `json:"display_label,omitempty"`
	IsPrimary    *bool                  `json:"is_primary,omitempty"`
	Details      map[string]interface{} `json:"details,omitempty"`
}

// VerifyPaymentDestinationRequest is the request body for
// POST /payment-destinations/:id/verify.
type VerifyPaymentDestinationRequest struct {
	Method string `json:"method" binding:"required"`
}

// ─── Response DTO ─────────────────────────────────────────────────────────────

// PaymentDestinationResponse is the API representation of a
// domain.PaymentDestination.
type PaymentDestinationResponse struct {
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

	Verified           bool    `json:"verified"`
	VerifiedAt         *string `json:"verified_at,omitempty"`
	VerifiedBy         *string `json:"verified_by,omitempty"`
	VerificationMethod string  `json:"verification_method,omitempty"`

	DeletedBy *string `json:"deleted_by,omitempty"`
	DeletedAt *string `json:"deleted_at,omitempty"`
}

// PaymentDestinationListResponse wraps a slice of PaymentDestinationResponse
// for the list endpoint.
type PaymentDestinationListResponse struct {
	Items []PaymentDestinationResponse `json:"items"`
	Total int                          `json:"total"`
}

// ─── Converter ────────────────────────────────────────────────────────────────

// PaymentDestinationToResponse converts a domain.PaymentDestination to its
// API representation.
func PaymentDestinationToResponse(pd *domain.PaymentDestination) PaymentDestinationResponse {
	r := PaymentDestinationResponse{
		ID:        pd.ID.String(),
		TenantID:  pd.TenantID.String(),
		CreatedBy: pd.CreatedBy.String(),
		UpdatedBy: pd.UpdatedBy.String(),
		CreatedAt: pd.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt: pd.UpdatedAt.UTC().Format(time.RFC3339),
		Version:   pd.Version,

		PayeeType: string(pd.PayeeType),
		PayeeID:   pd.PayeeID.String(),
		PayeeName: pd.PayeeName,

		Kind:    string(pd.Kind),
		Details: convertJSONToMap(pd.Details),

		IsPrimary: pd.IsPrimary,
		Label:     pd.Label,
		Currency:  pd.Currency,
		Active:    pd.Active,

		Verified:           pd.Verified,
		VerificationMethod: pd.VerificationMethod,
	}

	r.VerifiedAt = fmtTimePtr(pd.VerifiedAt)
	r.VerifiedBy = fmtIDPtr(pd.VerifiedBy)
	r.DeletedBy = fmtIDPtr(pd.DeletedBy)
	r.DeletedAt = fmtTimePtr(pd.DeletedAt)

	return r
}
