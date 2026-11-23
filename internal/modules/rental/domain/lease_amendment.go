package domain

import (
	"crypto/rand"
	"fmt"
	"time"

	"maagi/internal/shared/domain"
)

// AmendmentStatus represents the lifecycle status of a lease amendment
type AmendmentStatus string

const (
	AmendmentStatusDraft           AmendmentStatus = "draft"
	AmendmentStatusPendingApproval AmendmentStatus = "pending_approval"
	AmendmentStatusApproved        AmendmentStatus = "approved"
	AmendmentStatusRejected        AmendmentStatus = "rejected"
	AmendmentStatusSuperseded      AmendmentStatus = "superseded"
)

func (s AmendmentStatus) IsValid() bool {
	switch s {
	case AmendmentStatusDraft, AmendmentStatusPendingApproval,
		AmendmentStatusApproved, AmendmentStatusRejected, AmendmentStatusSuperseded:
		return true
	}
	return false
}

func (s AmendmentStatus) IsTerminal() bool {
	return s == AmendmentStatusApproved || s == AmendmentStatusRejected || s == AmendmentStatusSuperseded
}

// AmendmentType categorizes the kind of change being made
type AmendmentType string

const (
	AmendmentTypeRentChange       AmendmentType = "rent_change"
	AmendmentTypeTermExtension    AmendmentType = "term_extension"
	AmendmentTypeTermModification AmendmentType = "term_modification"
	AmendmentTypePartyChange      AmendmentType = "party_change"
	AmendmentTypeOther            AmendmentType = "other"
)

func (t AmendmentType) IsValid() bool {
	switch t {
	case AmendmentTypeRentChange, AmendmentTypeTermExtension,
		AmendmentTypeTermModification, AmendmentTypePartyChange, AmendmentTypeOther:
		return true
	}
	return false
}

// LeaseAmendment records a change to an active lease while preserving the original terms for audit
type LeaseAmendment struct {
	domain.AggregateRoot

	LeaseID         domain.ID     `json:"lease_id"`
	AmendmentNumber string        `json:"amendment_number"`
	EffectiveDate   time.Time     `json:"effective_date"`
	Description     string        `json:"description"`
	AmendmentType   AmendmentType `json:"amendment_type"`

	// Structured change record (nullable — only set what changed)
	PreviousRent    *domain.Money  `json:"previous_rent,omitempty"`
	NewRent         *domain.Money  `json:"new_rent,omitempty"`
	PreviousEndDate *time.Time     `json:"previous_end_date,omitempty"`
	NewEndDate      *time.Time     `json:"new_end_date,omitempty"`
	TermChanges     domain.JSONMap `json:"term_changes,omitempty"`

	// Approval / Signing
	Status            AmendmentStatus `json:"status"`
	ApprovedBy        *domain.ID      `json:"approved_by,omitempty"`
	ApprovedAt        *time.Time      `json:"approved_at,omitempty"`
	RejectedBy        *domain.ID      `json:"rejected_by,omitempty"`
	RejectedAt        *time.Time      `json:"rejected_at,omitempty"`
	RejectionReason   string          `json:"rejection_reason,omitempty"`
	SignedContractURL *string         `json:"signed_contract_url,omitempty"`

	// Audit
	CreatedBy domain.ID `json:"created_by"`
	UpdatedBy domain.ID `json:"updated_by"`
}

// TableName tells GORM the correct table name
func (LeaseAmendment) TableName() string {
	return "rental.lease_amendments"
}

// NewLeaseAmendment creates a new lease amendment in draft status
func NewLeaseAmendment(
	leaseID, tenantID, createdBy domain.ID,
	amendmentType AmendmentType,
	effectiveDate time.Time,
	description string,
) (*LeaseAmendment, error) {
	if !amendmentType.IsValid() {
		return nil, fmt.Errorf("invalid amendment type: %s", amendmentType)
	}
	if effectiveDate.IsZero() {
		return nil, fmt.Errorf("effective date is required")
	}
	if description == "" {
		return nil, fmt.Errorf("description is required")
	}

	// Generate amendment number with random suffix
	randomBytes := make([]byte, 2)
	rand.Read(randomBytes)
	amendmentNumber := fmt.Sprintf("AMD-%04x", randomBytes)

	return &LeaseAmendment{
		AggregateRoot:   domain.NewAggregateRoot(domain.ID{}, tenantID, createdBy),
		LeaseID:         leaseID,
		AmendmentNumber: amendmentNumber,
		EffectiveDate:   effectiveDate,
		Description:     description,
		AmendmentType:   amendmentType,
		Status:          AmendmentStatusDraft,
		CreatedBy:       createdBy,
		UpdatedBy:       createdBy,
	}, nil
}

// Submit transitions a draft amendment to pending approval
func (a *LeaseAmendment) Submit(userID domain.ID) error {
	if a.Status != AmendmentStatusDraft {
		return fmt.Errorf("can only submit amendments in draft status, current: %s", a.Status)
	}
	a.Status = AmendmentStatusPendingApproval
	a.UpdatedBy = userID
	return nil
}

// Approve transitions the amendment to approved status
func (a *LeaseAmendment) Approve(approvedBy domain.ID) error {
	if a.Status != AmendmentStatusDraft && a.Status != AmendmentStatusPendingApproval {
		return fmt.Errorf("can only approve amendments in draft or pending_approval status, current: %s", a.Status)
	}
	now := time.Now()
	a.Status = AmendmentStatusApproved
	a.ApprovedBy = &approvedBy
	a.ApprovedAt = &now
	a.UpdatedBy = approvedBy
	return nil
}

// Reject transitions the amendment to rejected status
func (a *LeaseAmendment) Reject(rejectedBy domain.ID, reason string) error {
	if a.Status != AmendmentStatusDraft && a.Status != AmendmentStatusPendingApproval {
		return fmt.Errorf("can only reject amendments in draft or pending_approval status, current: %s", a.Status)
	}
	if reason == "" {
		return fmt.Errorf("rejection reason is required")
	}
	now := time.Now()
	a.Status = AmendmentStatusRejected
	a.RejectedBy = &rejectedBy
	a.RejectedAt = &now
	a.RejectionReason = reason
	a.UpdatedBy = rejectedBy
	return nil
}

// Supersede marks this amendment as superseded by a newer one
func (a *LeaseAmendment) Supersede(userID domain.ID) error {
	if a.Status.IsTerminal() {
		return fmt.Errorf("cannot supersede an amendment in terminal status: %s", a.Status)
	}
	a.Status = AmendmentStatusSuperseded
	a.UpdatedBy = userID
	return nil
}

// SetRentChange sets the rent change fields on the amendment
func (a *LeaseAmendment) SetRentChange(previousRent, newRent domain.Money) error {
	if newRent.Amount <= 0 {
		return fmt.Errorf("new rent must be positive")
	}
	a.PreviousRent = &previousRent
	a.NewRent = &newRent
	return nil
}

// SetEndDateChange sets the end date change fields on the amendment
func (a *LeaseAmendment) SetEndDateChange(previousEndDate, newEndDate time.Time) error {
	if newEndDate.IsZero() {
		return fmt.Errorf("new end date is required")
	}
	a.PreviousEndDate = &previousEndDate
	a.NewEndDate = &newEndDate
	return nil
}

// SetTermChanges sets the JSONB term changes
func (a *LeaseAmendment) SetTermChanges(changes domain.JSONMap) {
	a.TermChanges = changes
}

// Validate checks that the amendment is in a valid state
func (a *LeaseAmendment) Validate() error {
	if a.LeaseID.IsZero() {
		return fmt.Errorf("lease ID is required")
	}
	if !a.AmendmentType.IsValid() {
		return fmt.Errorf("invalid amendment type: %s", a.AmendmentType)
	}
	if a.EffectiveDate.IsZero() {
		return fmt.Errorf("effective date is required")
	}
	if a.Description == "" {
		return fmt.Errorf("description is required")
	}

	// If rent change, both previous and new must be set
	if a.AmendmentType == AmendmentTypeRentChange {
		if a.NewRent == nil {
			return fmt.Errorf("new rent is required for rent_change amendments")
		}
	}

	// If term extension, new end date must be set
	if a.AmendmentType == AmendmentTypeTermExtension {
		if a.NewEndDate == nil {
			return fmt.Errorf("new end date is required for term_extension amendments")
		}
	}

	return nil
}
