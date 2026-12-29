package domain

import (
	"context"
	"strings"
	"time"

	"maagi/internal/shared/domain"
)

// succession_case.go — the succession of a deceased owner (owner and renter onboarding redesign §3.5).
// A case is opened when a death is reported, which changes nothing else about the owner (ownership,
// payee, engagements), or when an owner becomes a succession (category `succession`, an estate named by
// its label and acting through its representative). One case per owner. Payouts to a succession owner are
// held until the case is verified and its primary legal representative is verified.

// Succession case statuses.
const (
	SuccessionPending  = "pending"
	SuccessionVerified = "verified"
	SuccessionDisputed = "disputed"
)

// Error codes of succession cases (the frontend localizes them).
const (
	ErrCodeSuccessionInvalid  = "owner.succession.invalid"
	ErrCodeSuccessionNotFound = "owner.succession.not_found"
)

// Payout restriction reasons for a succession owner (the frontend localizes them).
const (
	PayoutHeldSuccessionNotVerified     = "succession_not_verified"
	PayoutHeldRepresentativeNotVerified = "representative_not_verified"
)

// SuccessionCase is the succession of one owner.
type SuccessionCase struct {
	ID                 domain.ID  `json:"id"`
	TenantID           domain.ID  `json:"tenant_id"`
	OwnerID            domain.ID  `json:"owner_id"`
	DeceasedSalutation string     `json:"deceased_salutation,omitempty"`
	DeceasedName       string     `json:"deceased_name,omitempty"`
	DeathDate          *time.Time `json:"death_date,omitempty"`
	ReportedOn         time.Time  `json:"reported_on"`
	Status             string     `json:"status"`
	HeirCount          *int       `json:"heir_count,omitempty"`
	Notes              string     `json:"notes,omitempty"`
	StatusChangedAt    *time.Time `json:"status_changed_at,omitempty"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
}

// Normalize trims the free text fields and defaults the status and the reporting day (today, UTC).
func (c *SuccessionCase) Normalize(now time.Time) {
	c.DeceasedSalutation = strings.TrimSpace(c.DeceasedSalutation)
	c.DeceasedName = strings.Join(strings.Fields(c.DeceasedName), " ")
	c.Notes = strings.TrimSpace(c.Notes)
	if c.Status == "" {
		c.Status = SuccessionPending
	}
	if c.ReportedOn.IsZero() {
		c.ReportedOn = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	}
}

// Validate checks a case: a known status and title, a death no later than its report, a positive
// number of heirs.
func (c *SuccessionCase) Validate() error {
	invalid := func(msg string) error { return domain.NewDomainError(ErrCodeSuccessionInvalid, msg) }
	switch c.Status {
	case SuccessionPending, SuccessionVerified, SuccessionDisputed:
	default:
		return invalid("status must be pending, verified or disputed")
	}
	if !domain.IsValidSalutationCode(c.DeceasedSalutation) {
		return domain.NewDomainError(domain.ErrCodeInvalidSalutation, "unknown title")
	}
	if c.DeathDate != nil && c.DeathDate.After(c.ReportedOn) {
		return invalid("the date of death cannot be after the report")
	}
	if c.HeirCount != nil && *c.HeirCount <= 0 {
		return invalid("the number of heirs must be positive")
	}
	return nil
}

// PayoutHoldReason says why a payout to an owner is held, or "" when it may be paid: a succession owner is
// paid once its case is verified and its primary legal representative is verified. Other owners are never
// held here. c is the owner's case (nil when none); repVerified whether the primary legal representative
// is verified.
func PayoutHoldReason(ownerType string, c *SuccessionCase, repVerified bool) string {
	if ownerType != string(OwnerTypeSuccession) {
		return ""
	}
	if c == nil || c.Status != SuccessionVerified {
		return PayoutHeldSuccessionNotVerified
	}
	if !repVerified {
		return PayoutHeldRepresentativeNotVerified
	}
	return ""
}

// SuccessionEvent is a succession domain event: owner.succession_opened when a case is opened (a death is
// reported, or an owner becomes a succession), owner.succession_status_changed when its status changes.
type SuccessionEvent struct {
	domain.BaseDomainEvent
}

// Succession event types (bound to the owner event stream).
const (
	EventSuccessionOpened        = "owner.succession_opened"
	EventSuccessionStatusChanged = "owner.succession_status_changed"
)

// NewSuccessionEvent builds a succession event for a case.
func NewSuccessionEvent(eventType string, c *SuccessionCase, userID domain.ID, previousStatus string) *SuccessionEvent {
	e := &SuccessionEvent{BaseDomainEvent: domain.NewBaseDomainEvent(eventType, c.ID, "SuccessionCase", userID, c.TenantID)}
	e.Payload["succession_case_id"] = c.ID
	e.Payload["owner_id"] = c.OwnerID
	e.Payload["status"] = c.Status
	if previousStatus != "" {
		e.Payload["previous_status"] = previousStatus
	}
	return e
}

// SuccessionCaseRepository stores succession cases. Save inserts or updates the owner's case and writes
// the given events in the same transaction.
type SuccessionCaseRepository interface {
	Get(ctx context.Context, tenantID, ownerID domain.ID) (*SuccessionCase, error)
	Save(ctx context.Context, c *SuccessionCase, userID domain.ID, events ...domain.DomainEvent) error
	// ListOpen returns the tenant's cases that are not verified (for the payout restriction lists).
	ListOpen(ctx context.Context, tenantID domain.ID) ([]SuccessionCase, error)
	// ListSuccessionOwners returns the tenant's succession owners.
	ListSuccessionOwners(ctx context.Context, tenantID domain.ID) ([]SuccessionOwner, error)
}

// SuccessionOwner is a succession owner (an estate) of the tenant.
type SuccessionOwner struct {
	OwnerID domain.ID
	Label   string
}
