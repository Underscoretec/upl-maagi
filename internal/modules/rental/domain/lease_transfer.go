package domain

import (
	"fmt"
	"time"

	"maagi/internal/shared/domain"
)

// TransferType represents the type of lease transfer
type TransferType string

const (
	TransferTypeFull       TransferType = "full_transfer" // Complete handover of lease
	TransferTypeSublease   TransferType = "sublease"      // Temporary sub-let
	TransferTypeAssignment TransferType = "assignment"    // Legal assignment of lease
)

// IsValid checks if the transfer type is valid
func (t TransferType) IsValid() bool {
	switch t {
	case TransferTypeFull, TransferTypeSublease, TransferTypeAssignment:
		return true
	default:
		return false
	}
}

// TransferStatus represents the status of a lease transfer
type TransferStatus string

const (
	TransferStatusDraft           TransferStatus = "draft"
	TransferStatusPendingApproval TransferStatus = "pending_approval"
	TransferStatusApproved        TransferStatus = "approved"
	TransferStatusRejected        TransferStatus = "rejected"
	TransferStatusCompleted       TransferStatus = "completed"
	TransferStatusCancelled       TransferStatus = "cancelled"
)

// CanTransitionTo checks if a transfer status transition is valid
func (s TransferStatus) CanTransitionTo(target TransferStatus) bool {
	switch s {
	case TransferStatusDraft:
		return target == TransferStatusPendingApproval || target == TransferStatusCancelled
	case TransferStatusPendingApproval:
		return target == TransferStatusApproved || target == TransferStatusRejected || target == TransferStatusCancelled
	case TransferStatusApproved:
		return target == TransferStatusCompleted || target == TransferStatusCancelled
	default:
		return false // rejected, completed, cancelled are terminal
	}
}

// DepositAction represents how the security deposit is handled during transfer
type DepositAction string

const (
	DepositActionTransfer         DepositAction = "transfer"           // Deposit transfers to new renter
	DepositActionRefundAndCollect DepositAction = "refund_and_collect" // Refund old renter, collect from new
	DepositActionRetain           DepositAction = "retain"             // Keep deposit as-is (for subleases)
)

// IsValid checks if the deposit action is valid
func (d DepositAction) IsValid() bool {
	switch d {
	case DepositActionTransfer, DepositActionRefundAndCollect, DepositActionRetain:
		return true
	default:
		return false
	}
}

// LeaseTransfer represents a transfer of a lease from one renter to another
type LeaseTransfer struct {
	ID       domain.ID `json:"id"`
	TenantID domain.ID `json:"tenant_id"`

	// Relationships
	LeaseID      domain.ID `json:"lease_id"`
	FromRenterID domain.ID `json:"from_renter_id"`
	ToRenterID   domain.ID `json:"to_renter_id"`

	// Transfer details
	TransferNumber int            `json:"transfer_number"`
	TransferType   TransferType   `json:"transfer_type"`
	Status         TransferStatus `json:"status"`
	EffectiveDate  time.Time      `json:"effective_date"`
	Description    string         `json:"description"`

	// Financial terms
	DepositAction  DepositAction `json:"deposit_action"`
	NewMonthlyRent *domain.Money `json:"new_monthly_rent,omitempty"`
	TransferFee    *domain.Money `json:"transfer_fee,omitempty"`

	// Approval workflow
	ApprovedBy      *domain.ID `json:"approved_by,omitempty"`
	ApprovedAt      *time.Time `json:"approved_at,omitempty"`
	RejectedBy      *domain.ID `json:"rejected_by,omitempty"`
	RejectedAt      *time.Time `json:"rejected_at,omitempty"`
	RejectionReason string     `json:"rejection_reason,omitempty"`

	// Completion
	CompletedAt *time.Time `json:"completed_at,omitempty"`

	// Documents
	SignedContractURL *string `json:"signed_contract_url,omitempty"`

	// Audit
	CreatedBy domain.ID `json:"created_by"`
	UpdatedBy domain.ID `json:"updated_by"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Version   int       `json:"version"`
}

// TableName returns the GORM table name
func (LeaseTransfer) TableName() string {
	return "rental.lease_transfers"
}

// NewLeaseTransfer creates a new lease transfer in draft status
func NewLeaseTransfer(
	leaseID, tenantID, fromRenterID, toRenterID, createdBy domain.ID,
	transferType TransferType,
	effectiveDate time.Time,
	description string,
) (*LeaseTransfer, error) {
	if leaseID.IsEmpty() {
		return nil, fmt.Errorf("lease_id is required")
	}
	if fromRenterID.IsEmpty() {
		return nil, fmt.Errorf("from_renter_id is required")
	}
	if toRenterID.IsEmpty() {
		return nil, fmt.Errorf("to_renter_id is required")
	}
	if fromRenterID == toRenterID {
		return nil, fmt.Errorf("from_renter_id and to_renter_id must be different")
	}
	if !transferType.IsValid() {
		return nil, fmt.Errorf("invalid transfer type: %s", transferType)
	}
	if effectiveDate.IsZero() {
		return nil, fmt.Errorf("effective_date is required")
	}
	if description == "" {
		return nil, fmt.Errorf("description is required")
	}

	now := time.Now()
	return &LeaseTransfer{
		ID:             domain.NewID(),
		TenantID:       tenantID,
		LeaseID:        leaseID,
		FromRenterID:   fromRenterID,
		ToRenterID:     toRenterID,
		TransferNumber: 1,
		TransferType:   transferType,
		Status:         TransferStatusDraft,
		EffectiveDate:  effectiveDate,
		Description:    description,
		DepositAction:  DepositActionTransfer,
		CreatedBy:      createdBy,
		UpdatedBy:      createdBy,
		CreatedAt:      now,
		UpdatedAt:      now,
		Version:        1,
	}, nil
}

// Validate validates the lease transfer
func (t *LeaseTransfer) Validate() error {
	if t.LeaseID.IsEmpty() {
		return fmt.Errorf("lease_id is required")
	}
	if t.FromRenterID.IsEmpty() {
		return fmt.Errorf("from_renter_id is required")
	}
	if t.ToRenterID.IsEmpty() {
		return fmt.Errorf("to_renter_id is required")
	}
	if t.FromRenterID == t.ToRenterID {
		return fmt.Errorf("from_renter_id and to_renter_id must be different")
	}
	if !t.TransferType.IsValid() {
		return fmt.Errorf("invalid transfer type: %s", t.TransferType)
	}
	if !t.DepositAction.IsValid() {
		return fmt.Errorf("invalid deposit action: %s", t.DepositAction)
	}
	if t.EffectiveDate.IsZero() {
		return fmt.Errorf("effective_date is required")
	}
	if t.Description == "" {
		return fmt.Errorf("description is required")
	}
	return nil
}

// Submit transitions the transfer from draft to pending_approval
func (t *LeaseTransfer) Submit() error {
	if !t.Status.CanTransitionTo(TransferStatusPendingApproval) {
		return fmt.Errorf("cannot submit transfer with status %s", t.Status)
	}
	t.Status = TransferStatusPendingApproval
	t.UpdatedAt = time.Now()
	return nil
}

// Approve transitions the transfer to approved
func (t *LeaseTransfer) Approve(approvedBy domain.ID) error {
	if !t.Status.CanTransitionTo(TransferStatusApproved) {
		return fmt.Errorf("cannot approve transfer with status %s", t.Status)
	}
	now := time.Now()
	t.Status = TransferStatusApproved
	t.ApprovedBy = &approvedBy
	t.ApprovedAt = &now
	t.UpdatedBy = approvedBy
	t.UpdatedAt = now
	return nil
}

// Reject transitions the transfer to rejected
func (t *LeaseTransfer) Reject(rejectedBy domain.ID, reason string) error {
	if !t.Status.CanTransitionTo(TransferStatusRejected) {
		return fmt.Errorf("cannot reject transfer with status %s", t.Status)
	}
	if reason == "" {
		return fmt.Errorf("rejection reason is required")
	}
	now := time.Now()
	t.Status = TransferStatusRejected
	t.RejectedBy = &rejectedBy
	t.RejectedAt = &now
	t.RejectionReason = reason
	t.UpdatedBy = rejectedBy
	t.UpdatedAt = now
	return nil
}

// Complete transitions the transfer to completed
func (t *LeaseTransfer) Complete(completedBy domain.ID) error {
	if !t.Status.CanTransitionTo(TransferStatusCompleted) {
		return fmt.Errorf("cannot complete transfer with status %s", t.Status)
	}
	now := time.Now()
	t.Status = TransferStatusCompleted
	t.CompletedAt = &now
	t.UpdatedBy = completedBy
	t.UpdatedAt = now
	return nil
}

// Cancel transitions the transfer to cancelled
func (t *LeaseTransfer) Cancel(cancelledBy domain.ID) error {
	if !t.Status.CanTransitionTo(TransferStatusCancelled) {
		return fmt.Errorf("cannot cancel transfer with status %s", t.Status)
	}
	t.Status = TransferStatusCancelled
	t.UpdatedBy = cancelledBy
	t.UpdatedAt = time.Now()
	return nil
}

// SetDepositAction sets how the deposit is handled
func (t *LeaseTransfer) SetDepositAction(action DepositAction) error {
	if !action.IsValid() {
		return fmt.Errorf("invalid deposit action: %s", action)
	}
	t.DepositAction = action
	return nil
}
