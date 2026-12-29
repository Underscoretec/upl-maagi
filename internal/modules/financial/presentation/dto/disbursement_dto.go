package dto

import (
	"time"

	"maagi/internal/modules/financial/application/services"
	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// ─── Request DTOs ─────────────────────────────────────────────────────────────

// CreateDisbursementRequest is the request body for POST /disbursements.
type CreateDisbursementRequest struct {
	PayeeType            string   `json:"payee_type" binding:"required"`
	PayeeID              string   `json:"payee_id" binding:"required,uuid"`
	Amount               MoneyDTO `json:"amount" binding:"required"`
	Method               string   `json:"method" binding:"required"`
	DestinationID        *string  `json:"destination_id,omitempty" binding:"omitempty,uuid"`
	ReferencePeriodStart *string  `json:"reference_period_start,omitempty"` // YYYY-MM-DD
	ReferencePeriodEnd   *string  `json:"reference_period_end,omitempty"`
	LinkedArtefactType   string   `json:"linked_artefact_type,omitempty"`
	LinkedArtefactID     *string  `json:"linked_artefact_id,omitempty" binding:"omitempty,uuid"`
	// BillIDs are the approved bills a vendor payment pays (required for a vendor); the amount
	// must be their total.
	BillIDs []string `json:"bill_ids,omitempty" binding:"omitempty,dive,uuid"`
	// TaxAllocations are the instalments a payment to the tax authority pays, on the owners' behalf (required
	// for payee_type tax_authority, refused otherwise); the amount must be their total.
	TaxAllocations []TaxAllocationDTO `json:"tax_allocations,omitempty" binding:"omitempty,max=500,dive"`
	Notes          string             `json:"notes,omitempty"`
	// PayeeNameHint — optional free-text display name. Used for synthetic
	// payees (tax_authority / other) where the resolver can't look up an
	// entity. Resolver-supplied names take precedence.
	PayeeNameHint string `json:"payee_name_hint,omitempty"`
	// AccountingPost — for payee_type tax_authority only: the authority's accounting post paid (a code from
	// GET /tax/authority). The server derives the payee id from it, one payee per post.
	AccountingPost string `json:"accounting_post,omitempty" binding:"omitempty,max=64"`
}

// TaxAllocationDTO is one instalment a payment to the tax authority pays, in minor units.
type TaxAllocationDTO struct {
	ObligationID string `json:"obligation_id" binding:"required,uuid"`
	FromReserve  int64  `json:"from_reserve" binding:"gte=0"`
	// Advance is the agency advance for a shortfall; only 0 is accepted until the advance is available.
	Advance int64 `json:"advance" binding:"gte=0"`
}

// PatchDisbursementRequest is the request body for PATCH /disbursements/:id.
// Exactly one of the two modes must be used:
//   - Transition mode: Action is non-nil (and edit fields must be absent)
//   - Edit mode:       Action is nil, and at least one edit field is non-nil
//
// Mixing both modes is rejected with BODY_MIXES_TRANSITION_AND_EDIT.
type PatchDisbursementRequest struct {
	// ── Transition mode ───────────────────────────────────────────────────
	Action *string `json:"action,omitempty"`
	// Transition payloads (action-specific). The deposit and confirm steps
	// each accept EITHER a document UUID (when a scan is uploaded) OR a
	// free-text reference (bank slip number, wire transfer ref, etc.). At
	// least one must be provided per agency workflow.
	DepositDocumentID      *string `json:"deposit_document_id,omitempty" binding:"omitempty,uuid"`
	DepositReference       string  `json:"deposit_reference,omitempty"`
	ConfirmationDocumentID *string `json:"confirmation_document_id,omitempty" binding:"omitempty,uuid"`
	ConfirmationReference  string  `json:"confirmation_reference,omitempty"`
	Reason                 string  `json:"reason,omitempty"`

	// ── Draft-edit mode (mutually exclusive with action) ──────────────────
	Amount        *MoneyDTO `json:"amount,omitempty"`
	Notes         *string   `json:"notes,omitempty"`
	DestinationID *string   `json:"destination_id,omitempty" binding:"omitempty,uuid"`
}

// HasEditFields reports whether the request carries any draft-edit field.
func (r *PatchDisbursementRequest) HasEditFields() bool {
	return r.Amount != nil || r.Notes != nil || r.DestinationID != nil
}

// ─── Response DTOs ────────────────────────────────────────────────────────────

// DisbursementResponse is the API representation of a domain.Disbursement.
// All fields use explicit snake_case json tags.
type DisbursementResponse struct {
	// Funding is filled on list reads: where the money comes from, and any advance paid with it.
	Funding *services.DisbursementFunding `json:"funding,omitempty"`
	// Bills a vendor payment pays (released ones included, flagged).
	Bills []services.DisbursementBill `json:"bills,omitempty"`
	// TaxAllocations are the instalments a payment to the tax authority pays (released ones included).
	TaxAllocations []services.TaxAllocationView `json:"tax_allocations,omitempty"`
	// LedgerEntries and OwnerStatement are filled on single reads (the History detail).
	LedgerEntries  []services.DisbursementLedgerEntry   `json:"ledger_entries,omitempty"`
	OwnerStatement *services.DisbursementOwnerStatement `json:"owner_statement,omitempty"`

	ID        string `json:"id"`
	TenantID  string `json:"tenant_id"`
	CreatedBy string `json:"created_by"`
	UpdatedBy string `json:"updated_by"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
	Version   int    `json:"version"`

	PayeeType     string                 `json:"payee_type"`
	PayeeID       string                 `json:"payee_id"`
	PayeeSnapshot map[string]interface{} `json:"payee_snapshot"`
	// PayeeSalutation is the payee's title code (mr, mrs, ...); none for a company.
	PayeeSalutation string `json:"payee_salutation,omitempty"`

	Amount MoneyResponseDTO `json:"amount"`

	Method              string                 `json:"method"`
	DestinationID       *string                `json:"destination_id,omitempty"`
	DestinationSnapshot map[string]interface{} `json:"destination_snapshot,omitempty"`

	Status string `json:"status"`

	// Lifecycle audit timestamps
	SignatureRequestedAt *string `json:"signature_requested_at,omitempty"`
	SignatureRequestedBy *string `json:"signature_requested_by,omitempty"`

	DepositedAt       *string `json:"deposited_at,omitempty"`
	DepositedBy       *string `json:"deposited_by,omitempty"`
	DepositDocumentID *string `json:"deposit_document_id,omitempty"`
	DepositReference  string  `json:"deposit_reference,omitempty"`

	ConfirmedAt            *string `json:"confirmed_at,omitempty"`
	ConfirmedBy            *string `json:"confirmed_by,omitempty"`
	ConfirmationDocumentID *string `json:"confirmation_document_id,omitempty"`
	ConfirmationReference  string  `json:"confirmation_reference,omitempty"`

	ValidatedAt *string `json:"validated_at,omitempty"`
	ValidatedBy *string `json:"validated_by,omitempty"`

	CancelledAt        *string `json:"cancelled_at,omitempty"`
	CancelledBy        *string `json:"cancelled_by,omitempty"`
	CancellationReason string  `json:"cancellation_reason,omitempty"`

	FailedAt      *string `json:"failed_at,omitempty"`
	FailedBy      *string `json:"failed_by,omitempty"`
	FailureReason string  `json:"failure_reason,omitempty"`

	// Linkage
	SourceType          string  `json:"source_type,omitempty"`
	SourceID            *string `json:"source_id,omitempty"`
	LedgerTransactionID *string `json:"ledger_transaction_id,omitempty"`

	Notes     string                 `json:"notes"`
	Reference string                 `json:"reference"`
	Metadata  map[string]interface{} `json:"metadata"`
}

// DisbursementListResponse wraps a paginated slice of DisbursementResponse.
type DisbursementListResponse struct {
	Items       []DisbursementResponse `json:"items"`
	Total       int64                  `json:"total"`
	Page        int                    `json:"page"`
	PageSize    int                    `json:"page_size"`
	TotalPages  int                    `json:"total_pages"`
	HasNext     bool                   `json:"has_next"`
	HasPrevious bool                   `json:"has_previous"`
	// AmountTotal is the total of every disbursement matching the filters (minor units).
	AmountTotal *int64 `json:"amount_total,omitempty"`
	Currency    string `json:"currency,omitempty"`
}

// DisbursementKPIResponse aggregates KPI counts and totals for the disbursement
// center dashboard. Totals are in minor units (same as Amount.Amount).
//
// Phase 1 note: these are computed by the handler from individual List calls per
// status. A Phase-2 optimisation should push this into a single aggregate SQL
// query when the endpoint becomes a hot path.
type DisbursementKPIResponse struct {
	PendingSignatureCount    int    `json:"pending_signature_count"`
	PendingSignatureTotal    int64  `json:"pending_signature_total"`
	PendingDepositCount      int    `json:"pending_deposit_count"`
	PendingDepositTotal      int64  `json:"pending_deposit_total"`
	PendingConfirmationCount int    `json:"pending_confirmation_count"`
	PendingConfirmationTotal int64  `json:"pending_confirmation_total"`
	DueWithin7dCount         int    `json:"due_within_7d_count"`
	DueWithin7dTotal         int64  `json:"due_within_7d_total"`
	Currency                 string `json:"currency"` // dominant currency in the dataset
}

// ─── Cleared funds (F2b-B scaffold) ────────────────────────────────────────────

// OwnerClearedFundsResponse is the response body for
// GET /disbursements/cleared-funds: the derived per-owner balance (rent
// collected minus prior payouts, computed from financial.ledger_entries).
type OwnerClearedFundsResponse struct {
	OwnerID   string           `json:"owner_id"`
	Available MoneyResponseDTO `json:"available"`
	Collected MoneyResponseDTO `json:"collected"`
	PaidOut   MoneyResponseDTO `json:"paid_out"`
}

// ─── Converters ───────────────────────────────────────────────────────────────

// DisbursementToResponse converts a domain.Disbursement to DisbursementResponse.
func DisbursementToResponse(d *domain.Disbursement) DisbursementResponse {
	r := DisbursementResponse{
		ID:              d.ID.String(),
		TenantID:        d.TenantID.String(),
		CreatedBy:       d.CreatedBy.String(),
		UpdatedBy:       d.UpdatedBy.String(),
		CreatedAt:       d.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:       d.UpdatedAt.UTC().Format(time.RFC3339),
		Version:         d.Version,
		PayeeType:       string(d.PayeeType),
		PayeeID:         d.PayeeID.String(),
		PayeeSnapshot:   convertJSONToMap(d.PayeeSnapshot),
		PayeeSalutation: d.PayeeSalutation,
		Amount:          moneyToResponseDTO(d.Amount),
		Method:          string(d.Method),
		Status:          string(d.Status),
		Notes:           d.Notes,
		Reference:       d.Reference,
		Metadata:        convertJSONToMap(d.Metadata),
	}

	if d.DestinationID != nil {
		s := d.DestinationID.String()
		r.DestinationID = &s
	}
	// destination_snapshot — captured at create time so the consumer can
	// render the bank/mobile-money/etc. details without re-fetching the
	// destination record. Omitted when the disbursement has no destination.
	if len(d.DestinationSnapshot) > 0 {
		r.DestinationSnapshot = convertJSONToMap(d.DestinationSnapshot)
	}

	r.SignatureRequestedAt = fmtTimePtr(d.SignatureRequestedAt)
	r.SignatureRequestedBy = fmtIDPtr(d.SignatureRequestedBy)

	r.DepositedAt = fmtTimePtr(d.DepositedAt)
	r.DepositedBy = fmtIDPtr(d.DepositedBy)
	r.DepositDocumentID = fmtIDPtr(d.DepositDocumentID)
	r.DepositReference = d.DepositReference

	r.ConfirmedAt = fmtTimePtr(d.ConfirmedAt)
	r.ConfirmedBy = fmtIDPtr(d.ConfirmedBy)
	r.ConfirmationDocumentID = fmtIDPtr(d.ConfirmationDocumentID)
	r.ConfirmationReference = d.ConfirmationReference

	r.ValidatedAt = fmtTimePtr(d.ValidatedAt)
	r.ValidatedBy = fmtIDPtr(d.ValidatedBy)

	r.CancelledAt = fmtTimePtr(d.CancelledAt)
	r.CancelledBy = fmtIDPtr(d.CancelledBy)
	r.CancellationReason = d.CancellationReason

	r.FailedAt = fmtTimePtr(d.FailedAt)
	r.FailedBy = fmtIDPtr(d.FailedBy)
	r.FailureReason = d.FailureReason

	if d.SourceType != "" {
		r.SourceType = d.SourceType
	}
	r.SourceID = fmtIDPtr(d.SourceID)
	r.LedgerTransactionID = fmtIDPtr(d.LedgerTransactionID)

	return r
}

// ─── Internal helpers (unexported) ───────────────────────────────────────────

func fmtTimePtr(t *time.Time) *string {
	if t == nil {
		return nil
	}
	s := t.UTC().Format(time.RFC3339)
	return &s
}

func fmtIDPtr(id *sharedDomain.ID) *string {
	if id == nil {
		return nil
	}
	s := id.String()
	return &s
}
