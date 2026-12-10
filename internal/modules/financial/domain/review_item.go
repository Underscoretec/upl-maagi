package domain

import (
	"context"
	"strings"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

// ReviewItem is a line that was paid but can't be placed with confidence: no
// rule matched, rules for different purposes conflicted, it falls outside the
// import period, its statement doesn't add up, or its party doesn't match. It
// is recorded as money out of trust (a review hold in the under_review bucket)
// and charged to no one until a reviewer decides it. Table: financial.review_items.
type ReviewItem struct {
	ID           sharedDomain.ID      `json:"id"`
	TenantID     sharedDomain.ID      `json:"tenant_id"`
	Reason       ReviewReason         `json:"reason"`
	ReasonDetail string               `json:"reason_detail,omitempty"`
	Status       ReviewStatus         `json:"status"`
	SourceType   string               `json:"source_type"` // import | manual
	SourceRef    string               `json:"source_ref,omitempty"`
	OwnerID      *sharedDomain.ID     `json:"owner_id,omitempty"` // suspected owner
	PropertyID   *sharedDomain.ID     `json:"property_id,omitempty"`
	Amount       sharedDomain.Money   `json:"amount"`
	OccurredOn   time.Time            `json:"occurred_on"`
	Description  string               `json:"description"`
	Proposed     sharedDomain.JSONMap `json:"proposed"`
	Decision     sharedDomain.JSONMap `json:"decision"`
	DecidedBy    *sharedDomain.ID     `json:"decided_by,omitempty"`
	DecidedAt    *time.Time           `json:"decided_at,omitempty"`

	HoldTransactionID    *sharedDomain.ID `json:"hold_transaction_id,omitempty"`
	ReleaseTransactionID *sharedDomain.ID `json:"release_transaction_id,omitempty"`

	CreatedAt time.Time       `json:"created_at"`
	CreatedBy sharedDomain.ID `json:"created_by"`
	UpdatedAt time.Time       `json:"updated_at"`
}

// ReviewReason says why a line is in review.
type ReviewReason string

const (
	ReviewNoRule                 ReviewReason = "no_rule"
	ReviewPurposeConflict        ReviewReason = "purpose_conflict"
	ReviewOutsidePeriod          ReviewReason = "outside_period"
	ReviewStatementTotalMismatch ReviewReason = "statement_total_mismatch"
	ReviewPartyMismatch          ReviewReason = "party_mismatch"
	ReviewManual                 ReviewReason = "manual"
)

// IsValid reports whether r is a known reason.
func (r ReviewReason) IsValid() bool {
	switch r {
	case ReviewNoRule, ReviewPurposeConflict, ReviewOutsidePeriod,
		ReviewStatementTotalMismatch, ReviewPartyMismatch, ReviewManual:
		return true
	}
	return false
}

// ReviewStatus is where a review item stands.
type ReviewStatus string

const (
	ReviewPending ReviewStatus = "pending"
	ReviewAsked   ReviewStatus = "asked" // waiting on the agency or the owner
	ReviewDecided ReviewStatus = "decided"
	// ReviewOpen is a list filter only: every item not decided yet (pending and asked).
	ReviewOpen ReviewStatus = "open"
)

// ReviewOutcome is what a reviewer decided a line is.
type ReviewOutcome string

const (
	// OutcomeOwnerCost: an owner cost (or a payment made for the owner), charged
	// to the owner as an expense dated as the line.
	OutcomeOwnerCost ReviewOutcome = "owner_cost"
	// OutcomeAgencyCost: borne by the agency.
	OutcomeAgencyCost ReviewOutcome = "agency_cost"
	// OutcomeOwnerAdvance: the agency advanced it for the owner (trust-funded);
	// recorded as an advance recovered from later rent.
	OutcomeOwnerAdvance ReviewOutcome = "owner_advance"
)

// IsValid reports whether o is a known outcome.
func (o ReviewOutcome) IsValid() bool {
	return o == OutcomeOwnerCost || o == OutcomeAgencyCost || o == OutcomeOwnerAdvance
}

// NewReviewItem validates and builds a pending review item.
func NewReviewItem(
	tenantID, createdBy sharedDomain.ID,
	reason ReviewReason,
	sourceType, sourceRef string,
	amount sharedDomain.Money,
	occurredOn time.Time,
	description string,
) (*ReviewItem, error) {
	if !reason.IsValid() {
		return nil, sharedDomain.NewDomainError("invalid_review_reason", "review reason is not valid")
	}
	if sourceType != "import" && sourceType != "manual" {
		return nil, sharedDomain.NewDomainError("invalid_review_source", "review source must be import or manual")
	}
	if amount.Amount <= 0 {
		return nil, sharedDomain.NewDomainError("invalid_amount", "amount must be greater than zero")
	}
	if strings.TrimSpace(description) == "" {
		return nil, sharedDomain.NewDomainError("invalid_description", "description is required")
	}
	if occurredOn.IsZero() {
		return nil, sharedDomain.NewDomainError("invalid_occurred_on", "the line's date is required")
	}
	now := time.Now().UTC()
	d := occurredOn.UTC()
	return &ReviewItem{
		ID:          sharedDomain.NewID(),
		TenantID:    tenantID,
		Reason:      reason,
		Status:      ReviewPending,
		SourceType:  sourceType,
		SourceRef:   strings.TrimSpace(sourceRef),
		Amount:      amount,
		OccurredOn:  time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, time.UTC),
		Description: strings.TrimSpace(description),
		Proposed:    sharedDomain.JSONMap{},
		Decision:    sharedDomain.JSONMap{},
		CreatedAt:   now,
		CreatedBy:   createdBy,
		UpdatedAt:   now,
	}, nil
}

func (r *ReviewItem) open() error {
	if r.Status == ReviewDecided {
		return sharedDomain.NewDomainError("review_item_decided", "this line has already been decided")
	}
	return nil
}

// MoveTo records that the line belongs to another owner. It stays in review.
func (r *ReviewItem) MoveTo(ownerID sharedDomain.ID, by sharedDomain.ID, note string) error {
	if err := r.open(); err != nil {
		return err
	}
	r.OwnerID = &ownerID
	r.Decision["moved_by"] = by.String()
	if note = strings.TrimSpace(note); note != "" {
		r.Decision["move_note"] = note
	}
	r.UpdatedAt = time.Now().UTC()
	return nil
}

// Ask marks the line as waiting on the agency or the owner, with the question.
func (r *ReviewItem) Ask(question string, by sharedDomain.ID) error {
	if err := r.open(); err != nil {
		return err
	}
	if strings.TrimSpace(question) == "" {
		return sharedDomain.NewDomainError("question_required", "say what needs to be answered")
	}
	r.Status = ReviewAsked
	r.Decision["question"] = strings.TrimSpace(question)
	r.Decision["asked_by"] = by.String()
	r.UpdatedAt = time.Now().UTC()
	return nil
}

// Decide records the outcome. The caller has already created the decided
// record and reversed the hold; recordID and releaseTxID link them.
func (r *ReviewItem) Decide(outcome ReviewOutcome, recordID sharedDomain.ID, releaseTxID *sharedDomain.ID, note string, by sharedDomain.ID) error {
	if err := r.open(); err != nil {
		return err
	}
	if !outcome.IsValid() {
		return sharedDomain.NewDomainError("invalid_review_outcome", "outcome must be owner_cost, agency_cost or owner_advance")
	}
	now := time.Now().UTC()
	r.Status = ReviewDecided
	r.Decision["outcome"] = string(outcome)
	r.Decision["record_id"] = recordID.String()
	if note = strings.TrimSpace(note); note != "" {
		r.Decision["note"] = note
	}
	r.DecidedBy = &by
	r.DecidedAt = &now
	r.ReleaseTransactionID = releaseTxID
	r.UpdatedAt = now
	return nil
}

// ReviewItemFilter narrows a review list.
type ReviewItemFilter struct {
	Status  *ReviewStatus
	Reason  *ReviewReason
	OwnerID *sharedDomain.ID
	Page    int
	Limit   int
}

// ReviewItemSummary counts open items and their total per reason.
type ReviewItemSummary struct {
	Reason ReviewReason       `json:"reason"`
	Count  int64              `json:"count"`
	Total  sharedDomain.Money `json:"total"`
}

// ReviewItemRepository persists review items. Writes enlist in the ambient
// unit of work when the ctx carries one.
type ReviewItemRepository interface {
	Create(ctx context.Context, r *ReviewItem) error
	Update(ctx context.Context, r *ReviewItem) error
	GetByID(ctx context.Context, id, tenantID sharedDomain.ID) (*ReviewItem, error)
	List(ctx context.Context, tenantID sharedDomain.ID, f ReviewItemFilter) ([]*ReviewItem, int64, error)
	SummaryOpen(ctx context.Context, tenantID sharedDomain.ID, currency string) ([]ReviewItemSummary, error)
	// OpenTotalForOwner sums the open items for an owner (for statement notes).
	OpenTotalForOwner(ctx context.Context, tenantID, ownerID sharedDomain.ID) (count int64, totalMinor int64, err error)
}
