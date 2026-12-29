package domain

import (
	"fmt"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

// OwnerAdvanceStatus represents the lifecycle status of an owner advance.
type OwnerAdvanceStatus string

const (
	// AdvanceRequested is the initial state — owner or agency has submitted a request.
	AdvanceRequested OwnerAdvanceStatus = "requested"
	// AdvanceApproved means the admin has approved but not yet disbursed.
	AdvanceApproved OwnerAdvanceStatus = "approved"
	// AdvanceRejected means the admin declined the request.
	AdvanceRejected OwnerAdvanceStatus = "rejected"
	// AdvanceDisbursed means cash has been paid to the owner and the advance is recoupable.
	AdvanceDisbursed OwnerAdvanceStatus = "disbursed"
	// AdvancePartiallyRecouped means one or more rent receipts have partially recovered the advance.
	AdvancePartiallyRecouped OwnerAdvanceStatus = "partially_recouped"
	// AdvanceFullyRecouped means the full principal has been recovered from rent receipts.
	AdvanceFullyRecouped OwnerAdvanceStatus = "fully_recouped"
	// AdvanceWrittenOff means the agency has written off the outstanding balance.
	AdvanceWrittenOff OwnerAdvanceStatus = "written_off"
)

// RecoupmentMode defines the policy for recovering an advance from future rent receipts.
type RecoupmentMode string

const (
	// RecoupmentFull holds back 100 % of the owner's net rent until the advance is cleared.
	RecoupmentFull RecoupmentMode = "full"
	// RecoupmentPercentage holds back N % of each net rent receipt (RecoupmentRate 1–100).
	RecoupmentPercentage RecoupmentMode = "percentage"
	// RecoupmentFixedMode holds back a flat monetary amount per rent receipt (RecoupmentFixed).
	RecoupmentFixedMode RecoupmentMode = "fixed_amount"
)

// OwnerAdvance is the root aggregate for cash paid to an owner ahead of rent collection.
// It is NOT an Expense — it is a receivable the agency expects to recover from future rents.
// Table: financial.owner_advances.
type OwnerAdvance struct {
	sharedDomain.AggregateRoot

	// Parties
	OwnerID    sharedDomain.ID  `json:"owner_id"`
	PropertyID *sharedDomain.ID `json:"property_id,omitempty"` // nil = owner-wide

	// Amounts — all stored as JSONB via sharedDomain.Money
	PrincipalAmount   sharedDomain.Money  `json:"principal_amount"`
	FeeAmount         *sharedDomain.Money `json:"fee_amount,omitempty"`
	OutstandingAmount sharedDomain.Money  `json:"outstanding_amount"`
	Currency          string              `json:"currency"`

	// Lifecycle
	Status          OwnerAdvanceStatus `json:"status"`
	RequestedAt     time.Time          `json:"requested_at"`
	ApprovedAt      *time.Time         `json:"approved_at,omitempty"`
	ApprovedBy      *sharedDomain.ID   `json:"approved_by,omitempty"`
	DisbursedAt     *time.Time         `json:"disbursed_at,omitempty"`
	FullyRecoupedAt *time.Time         `json:"fully_recouped_at,omitempty"`

	// Recoupment policy
	RecoupmentMode  RecoupmentMode      `json:"recoupment_mode"`
	RecoupmentRate  *int                `json:"recoupment_rate,omitempty"` // 1..100 when mode=percentage
	RecoupmentFixed *sharedDomain.Money `json:"recoupment_fixed,omitempty"`

	// Ledger linkage
	DisbursementTransactionID *sharedDomain.ID `json:"disbursement_transaction_id,omitempty"`

	// Register terms (see owner_advance_terms.go)
	Kind          AdvanceKind          `json:"kind"`
	FundingSource AdvanceFundingSource `json:"funding_source"`
	// RecoveryStart is the first month rent may recover the advance; nil means
	// the next settlement. Often agreed verbally — AgreementNote records it.
	RecoveryStart *time.Time `json:"recovery_start,omitempty"`
	AgreementNote string     `json:"agreement_note,omitempty"`

	// Context
	Reason            string            `json:"reason"`
	Notes             string            `json:"notes,omitempty"`
	AttachmentFileIDs []sharedDomain.ID `json:"attachment_file_ids,omitempty"`

	// Extensibility
	Metadata sharedDomain.JSONMap `json:"metadata,omitempty"`
}

// TableName returns the GORM table name.
func (OwnerAdvance) TableName() string {
	return "financial.owner_advances"
}

// NewOwnerAdvance constructs an OwnerAdvance in "requested" state and validates invariants.
// Returns an error if principal <= 0, reason is too short, or recoupment mode is invalid.
func NewOwnerAdvance(
	ownerID sharedDomain.ID,
	propertyID *sharedDomain.ID,
	principalAmount sharedDomain.Money,
	feeAmount *sharedDomain.Money,
	recoupmentMode RecoupmentMode,
	recoupmentRate *int,
	recoupmentFixed *sharedDomain.Money,
	reason string,
	notes string,
	attachmentFileIDs []sharedDomain.ID,
	tenantID, actorID sharedDomain.ID,
) (*OwnerAdvance, error) {
	// Validate principal
	if principalAmount.Amount <= 0 {
		return nil, sharedDomain.NewDomainError("invalid_principal", "principal amount must be greater than zero")
	}
	// Validate reason length
	if len(reason) < 20 {
		return nil, sharedDomain.NewDomainError("reason_too_short", "reason must be at least 20 characters")
	}
	// Validate recoupment mode
	if err := validateRecoupmentPolicy(recoupmentMode, recoupmentRate, recoupmentFixed); err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	advance := &OwnerAdvance{
		AggregateRoot:     sharedDomain.NewAggregateRoot(sharedDomain.NewID(), tenantID, actorID),
		OwnerID:           ownerID,
		PropertyID:        propertyID,
		PrincipalAmount:   principalAmount,
		FeeAmount:         feeAmount,
		OutstandingAmount: principalAmount, // outstanding starts equal to principal
		Currency:          principalAmount.Currency,
		Status:            AdvanceRequested,
		RequestedAt:       now,
		Kind:              AdvanceKindAdvance,
		FundingSource:     FundingAgencyFunds,
		RecoupmentMode:    recoupmentMode,
		RecoupmentRate:    recoupmentRate,
		RecoupmentFixed:   recoupmentFixed,
		Reason:            reason,
		Notes:             notes,
		AttachmentFileIDs: func() []sharedDomain.ID {
			if attachmentFileIDs == nil {
				return []sharedDomain.ID{}
			}
			return attachmentFileIDs
		}(),
		Metadata: sharedDomain.JSONMap{},
	}

	advance.AddEvent(NewOwnerAdvanceRequestedEvent(advance, actorID))
	return advance, nil
}

// Approve transitions the advance from requested → approved.
func (a *OwnerAdvance) Approve(approverID sharedDomain.ID) error {
	if a.Status != AdvanceRequested {
		return sharedDomain.NewDomainError("invalid_transition",
			fmt.Sprintf("cannot approve advance in status %q — must be requested", a.Status))
	}
	now := time.Now().UTC()
	a.Status = AdvanceApproved
	a.ApprovedAt = &now
	a.ApprovedBy = &approverID
	a.IncrementVersion()
	a.AddEvent(NewOwnerAdvanceApprovedEvent(a, approverID))
	return nil
}

// Reject transitions the advance from requested → rejected.
func (a *OwnerAdvance) Reject(rejecterID sharedDomain.ID, reason string) error {
	if a.Status != AdvanceRequested {
		return sharedDomain.NewDomainError("invalid_transition",
			fmt.Sprintf("cannot reject advance in status %q — must be requested", a.Status))
	}
	a.Status = AdvanceRejected
	// Nothing was disbursed, so nothing is left to recover.
	a.OutstandingAmount = sharedDomain.NewMoneyFromMinorUnits(0, a.Currency)
	a.IncrementVersion()
	a.AddEvent(NewOwnerAdvanceRejectedEvent(a, rejecterID, reason))
	return nil
}

// Disburse transitions the advance from approved → disbursed.
// txID is the ledger transaction ID posted by OwnerAdvanceService.ApproveAndDisburse.
func (a *OwnerAdvance) Disburse(txID sharedDomain.ID, disbursedAt time.Time) error {
	if a.Status != AdvanceApproved {
		return sharedDomain.NewDomainError("invalid_transition",
			fmt.Sprintf("cannot disburse advance in status %q — must be approved", a.Status))
	}
	a.Status = AdvanceDisbursed
	a.DisbursedAt = &disbursedAt
	a.DisbursementTransactionID = &txID
	// Reset outstanding to principal at disbursement time (idempotency-safe).
	a.OutstandingAmount = a.PrincipalAmount
	a.IncrementVersion()
	a.AddEvent(NewOwnerAdvanceDisbursedEvent(a, txID))
	return nil
}

// ApplyRecoupment subtracts amount from the outstanding balance.
// It returns the actual amount applied (may be less than requested if outstanding < amount).
// Transitions: disbursed/partially_recouped → partially_recouped (outstanding > 0)
//
//	disbursed/partially_recouped → fully_recouped (outstanding hits 0)
//
// Once fully_recouped or written_off, returns an error.
func (a *OwnerAdvance) ApplyRecoupment(amount sharedDomain.Money) (applied sharedDomain.Money, err error) {
	if !a.IsOpen() {
		return sharedDomain.Money{}, sharedDomain.NewDomainError("already_fully_recouped",
			fmt.Sprintf("advance is in status %q — no further recoupment possible", a.Status))
	}
	if amount.Currency != a.OutstandingAmount.Currency {
		return sharedDomain.Money{}, sharedDomain.NewDomainError("currency_mismatch",
			fmt.Sprintf("recoupment currency %s does not match advance currency %s",
				amount.Currency, a.OutstandingAmount.Currency))
	}
	if amount.Amount <= 0 {
		return sharedDomain.NewMoneyFromMinorUnits(0, a.Currency), nil
	}

	// Clamp to outstanding balance
	if amount.GreaterThan(a.OutstandingAmount) {
		amount = a.OutstandingAmount
	}

	newOutstanding, err := a.OutstandingAmount.Subtract(amount)
	if err != nil {
		return sharedDomain.Money{}, fmt.Errorf("failed to subtract recoupment: %w", err)
	}
	a.OutstandingAmount = newOutstanding

	if newOutstanding.IsZero() {
		now := time.Now().UTC()
		a.Status = AdvanceFullyRecouped
		a.FullyRecoupedAt = &now
		a.AddEvent(NewOwnerAdvanceFullyRecoupedEvent(a))
	} else {
		a.Status = AdvancePartiallyRecouped
		a.AddEvent(NewOwnerAdvanceRecoupedEvent(a, amount, newOutstanding))
	}
	a.IncrementVersion()
	return amount, nil
}

// WriteOff clears the outstanding balance and marks the advance as written off.
// Valid from any disbursed state (disbursed, partially_recouped).
func (a *OwnerAdvance) WriteOff(reason string, writerID sharedDomain.ID) error {
	if !a.IsOpen() {
		return sharedDomain.NewDomainError("invalid_transition",
			fmt.Sprintf("cannot write off advance in status %q — must be disbursed or partially_recouped", a.Status))
	}
	a.OutstandingAmount = sharedDomain.NewMoneyFromMinorUnits(0, a.Currency)
	a.Status = AdvanceWrittenOff
	a.IncrementVersion()
	a.AddEvent(NewOwnerAdvanceWrittenOffEvent(a, writerID, reason))
	return nil
}

// IsOpen returns true when the advance is in a recoupable state
// (disbursed or partially_recouped).
func (a *OwnerAdvance) IsOpen() bool {
	return a.Status == AdvanceDisbursed || a.Status == AdvancePartiallyRecouped
}

// ComputeRecoupmentForRent returns the recoupment amount to apply given a net rent receipt.
// It respects the advance's recoupment mode and never exceeds the outstanding balance.
// netRentAmount must be in the same currency as the advance; mismatches return zero.
func (a *OwnerAdvance) ComputeRecoupmentForRent(netRentAmount sharedDomain.Money) sharedDomain.Money {
	zero := sharedDomain.NewMoneyFromMinorUnits(0, a.Currency)

	if !a.IsOpen() {
		return zero
	}
	if netRentAmount.Currency != a.Currency {
		return zero
	}
	if netRentAmount.Amount <= 0 {
		return zero
	}
	if a.OutstandingAmount.IsZero() {
		return zero
	}

	var candidate sharedDomain.Money

	switch a.RecoupmentMode {
	case RecoupmentFull:
		// Hold back 100 % of net rent up to outstanding
		candidate = netRentAmount

	case RecoupmentPercentage:
		rate := 100 // default to 100 if no rate configured
		if a.RecoupmentRate != nil && *a.RecoupmentRate > 0 && *a.RecoupmentRate <= 100 {
			rate = *a.RecoupmentRate
		}
		candidate = netRentAmount.Multiply(float64(rate) / 100.0)

	case RecoupmentFixedMode:
		if a.RecoupmentFixed != nil && a.RecoupmentFixed.Currency == a.Currency {
			candidate = *a.RecoupmentFixed
		} else {
			// Fallback: full mode
			candidate = netRentAmount
		}

	default:
		candidate = netRentAmount
	}

	// Never recoup more than the outstanding balance
	if candidate.GreaterThan(a.OutstandingAmount) {
		return a.OutstandingAmount
	}
	// Never recoup more than the rent received
	if candidate.GreaterThan(netRentAmount) {
		return netRentAmount
	}
	return candidate
}

// validateRecoupmentPolicy checks that the recoupment configuration is internally consistent.
func validateRecoupmentPolicy(mode RecoupmentMode, rate *int, fixed *sharedDomain.Money) error {
	switch mode {
	case RecoupmentFull:
		return nil
	case RecoupmentPercentage:
		if rate == nil {
			return sharedDomain.NewDomainError("missing_recoupment_rate",
				"recoupment_rate is required when recoupment_mode is percentage")
		}
		if *rate < 1 || *rate > 100 {
			return sharedDomain.NewDomainError("invalid_recoupment_rate",
				"recoupment_rate must be between 1 and 100")
		}
		return nil
	case RecoupmentFixedMode:
		if fixed == nil {
			return sharedDomain.NewDomainError("missing_recoupment_fixed",
				"recoupment_fixed is required when recoupment_mode is fixed_amount")
		}
		if fixed.Amount <= 0 {
			return sharedDomain.NewDomainError("invalid_recoupment_fixed",
				"recoupment_fixed must be greater than zero")
		}
		return nil
	default:
		return sharedDomain.NewDomainError("invalid_recoupment_mode",
			fmt.Sprintf("recoupment_mode %q is not valid (must be full, percentage, or fixed_amount)", mode))
	}
}
