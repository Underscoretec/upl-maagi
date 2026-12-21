package domain

import (
	"fmt"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

// Engagement is the aggregate root representing the formal relationship between
// an agency, a property, and a specific service type (rental, sales, tax).
type Engagement struct {
	sharedDomain.AggregateRoot

	// Reference is the agency's number for the engagement (ENG-0248), set when
	// it is created.
	Reference      string           `json:"reference"`
	PropertyID     sharedDomain.ID  `json:"property_id"`
	OwnerID        sharedDomain.ID  `json:"owner_id"`
	EngagementType EngagementType   `json:"engagement_type"`
	Status         EngagementStatus `json:"status"`
	StartDate      *time.Time       `json:"start_date,omitempty"`
	EndDate        *time.Time       `json:"end_date,omitempty"`
	CommissionRate *float64         `json:"commission_rate,omitempty"`
	// CommissionType is the commission basis: "percent" (of rent, uses
	// CommissionRate), "fixed" (a per-period amount in CommissionAmount) or
	// "tiered" (CommissionTiers).
	// Defaults to "percent" for back-compat with rows that predate this field.
	CommissionType   string   `json:"commission_type,omitempty"`
	CommissionAmount *float64 `json:"commission_amount,omitempty"` // fixed per-period amount (tenant currency)
	// CommissionTiers and CommissionTierMode describe a tiered commission
	// (CommissionType "tiered"): the band of the lease's monthly rent sets the rate.
	CommissionTiers    []CommissionBand     `json:"commission_tiers,omitempty"`
	CommissionTierMode string               `json:"commission_tier_mode,omitempty"`
	Metadata           sharedDomain.JSONMap `json:"metadata,omitempty"`
	Notes              string               `json:"notes,omitempty"`

	// Transient fields populated by JOINs (not persisted)
	PropertyTitle        string `json:"-"`
	PropertyNeighborhood string `json:"-"`
	PropertyDistrict     string `json:"-"`
	PropertyCity         string `json:"-"`
	OwnerName            string `json:"-"`
	OwnerSalutation      string `json:"-"` // the owner's title code; empty for a company
}

// TableName returns the GORM table name.
func (Engagement) TableName() string {
	return "engagement.engagements"
}

// NewEngagement creates a new engagement in draft status.
func NewEngagement(
	propertyID, ownerID sharedDomain.ID,
	engType EngagementType,
	tenantID, createdBy sharedDomain.ID,
) (*Engagement, error) {
	if propertyID.IsEmpty() {
		return nil, sharedDomain.NewDomainError("ENGAGEMENT_PROPERTY_REQUIRED", "property ID is required")
	}
	if ownerID.IsEmpty() {
		return nil, sharedDomain.NewDomainError("ENGAGEMENT_OWNER_REQUIRED", "owner ID is required")
	}
	if !engType.IsValid() {
		return nil, sharedDomain.NewDomainError("ENGAGEMENT_TYPE_INVALID", fmt.Sprintf("invalid engagement type: %s", engType))
	}
	if tenantID.IsEmpty() {
		return nil, fmt.Errorf("tenant ID is required")
	}
	if createdBy.IsEmpty() {
		return nil, fmt.Errorf("created by user ID is required")
	}

	e := &Engagement{
		AggregateRoot:  sharedDomain.NewAggregateRoot(sharedDomain.NewID(), tenantID, createdBy),
		PropertyID:     propertyID,
		OwnerID:        ownerID,
		EngagementType: engType,
		Status:         EngagementStatusDraft,
	}

	e.AddEvent(NewEngagementCreatedEvent(e, createdBy))
	return e, nil
}

// Activate transitions the engagement from draft/paused to active.
func (e *Engagement) Activate(userID sharedDomain.ID) error {
	if !e.Status.CanTransitionTo(EngagementStatusActive) {
		return sharedDomain.NewDomainError("ENGAGEMENT_CANNOT_ACTIVATE", fmt.Sprintf("cannot activate engagement with status %s", e.Status))
	}
	e.Status = EngagementStatusActive
	e.UpdatedBy = userID
	e.UpdatedAt = time.Now().UTC()
	e.IncrementVersion()

	e.AddEvent(NewEngagementActivatedEvent(e, userID))
	return nil
}

// Schedule sets a draft engagement to start on its start date: it stays
// scheduled until the daily handover activates it.
func (e *Engagement) Schedule(userID sharedDomain.ID) error {
	if e.StartDate == nil {
		return sharedDomain.NewDomainError("ENGAGEMENT_START_DATE_REQUIRED", "a scheduled engagement needs a start date")
	}
	if !e.Status.CanTransitionTo(EngagementStatusScheduled) {
		return sharedDomain.NewDomainError("ENGAGEMENT_CANNOT_SCHEDULE", fmt.Sprintf("cannot schedule engagement with status %s", e.Status))
	}
	e.Status = EngagementStatusScheduled
	e.UpdatedBy = userID
	e.UpdatedAt = time.Now().UTC()
	e.IncrementVersion()
	return nil
}

// Unschedule cancels a schedule: the engagement goes back to draft.
func (e *Engagement) Unschedule(userID sharedDomain.ID) error {
	if e.Status != EngagementStatusScheduled {
		return sharedDomain.NewDomainError("ENGAGEMENT_NOT_SCHEDULED", fmt.Sprintf("engagement is %s, not scheduled", e.Status))
	}
	e.Status = EngagementStatusDraft
	e.UpdatedBy = userID
	e.UpdatedAt = time.Now().UTC()
	e.IncrementVersion()
	return nil
}

// StartsAfter reports whether the engagement's start date is after day (dates
// compared in UTC).
func (e *Engagement) StartsAfter(day time.Time) bool {
	if e.StartDate == nil {
		return false
	}
	y1, m1, d1 := e.StartDate.UTC().Date()
	y2, m2, d2 := day.UTC().Date()
	return time.Date(y1, m1, d1, 0, 0, 0, 0, time.UTC).After(time.Date(y2, m2, d2, 0, 0, 0, 0, time.UTC))
}

// Pause transitions the engagement from active to paused.
func (e *Engagement) Pause(userID sharedDomain.ID) error {
	if !e.Status.CanTransitionTo(EngagementStatusPaused) {
		return sharedDomain.NewDomainError("ENGAGEMENT_CANNOT_PAUSE", fmt.Sprintf("cannot pause engagement with status %s", e.Status))
	}
	e.Status = EngagementStatusPaused
	e.UpdatedBy = userID
	e.UpdatedAt = time.Now().UTC()
	e.IncrementVersion()

	e.AddEvent(NewEngagementPausedEvent(e, userID))
	return nil
}

// Close transitions the engagement to closed (terminal state).
func (e *Engagement) Close(userID sharedDomain.ID) error {
	if !e.Status.CanTransitionTo(EngagementStatusClosed) {
		return sharedDomain.NewDomainError("ENGAGEMENT_CANNOT_CLOSE", fmt.Sprintf("cannot close engagement with status %s", e.Status))
	}
	e.Status = EngagementStatusClosed
	e.UpdatedBy = userID
	e.UpdatedAt = time.Now().UTC()
	e.IncrementVersion()

	e.AddEvent(NewEngagementClosedEvent(e, userID))
	return nil
}

// CloseOn closes the engagement and sets its end date (calendar dates, UTC).
// endDate nil means "ended today": an end date already in the past is kept
// (the engagement ended then), otherwise today is used; when the engagement has
// not started yet the end date is its start date. An explicit endDate must not
// be before the start date (ENGAGEMENT_END_BEFORE_START) nor after today, with
// one day of time-zone slack (ENGAGEMENT_CLOSE_DATE_IN_FUTURE).
func (e *Engagement) CloseOn(userID sharedDomain.ID, endDate *time.Time, today time.Time) error {
	if !e.Status.CanTransitionTo(EngagementStatusClosed) {
		return sharedDomain.NewDomainError("ENGAGEMENT_CANNOT_CLOSE", fmt.Sprintf("cannot close engagement with status %s", e.Status))
	}
	todayDay := calendarDay(today)
	var end time.Time
	switch {
	case endDate != nil:
		end = calendarDay(*endDate)
		// One day of slack: the dialog offers the user's local "today", which in
		// a time zone ahead of UTC is already tomorrow's UTC date.
		if end.After(todayDay.AddDate(0, 0, 1)) {
			return sharedDomain.NewDomainError("ENGAGEMENT_CLOSE_DATE_IN_FUTURE", "an engagement cannot be closed with an end date in the future")
		}
		if e.StartDate != nil && end.Before(calendarDay(*e.StartDate)) {
			return sharedDomain.NewDomainError("ENGAGEMENT_END_BEFORE_START", "the end date cannot be before the start date")
		}
	case e.EndDate != nil && !calendarDay(*e.EndDate).After(todayDay):
		end = calendarDay(*e.EndDate)
	default:
		end = todayDay
		if e.StartDate != nil && calendarDay(*e.StartDate).After(end) {
			end = calendarDay(*e.StartDate)
		}
	}
	e.EndDate = &end
	return e.Close(userID)
}

func calendarDay(t time.Time) time.Time {
	y, m, d := t.UTC().Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// IsActive returns true if the engagement is currently active.
func (e *Engagement) IsActive() bool {
	return e.Status == EngagementStatusActive
}
