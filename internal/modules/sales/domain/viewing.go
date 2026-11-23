package domain

import (
	"fmt"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

// SalesViewing represents a scheduled viewing of a sales listing.
type SalesViewing struct {
	sharedDomain.AggregateRoot

	ListingID    sharedDomain.ID  `json:"listing_id"`
	EngagementID sharedDomain.ID  `json:"engagement_id"`
	ViewerID     *sharedDomain.ID `json:"viewer_id,omitempty"`

	// Viewer information
	ViewerName  string `json:"viewer_name"`
	ViewerPhone string `json:"viewer_phone"`
	ViewerEmail string `json:"viewer_email"`

	// Viewing details
	ScheduledAt     time.Time     `json:"scheduled_at"`
	DurationMinutes int           `json:"duration_minutes"`
	ViewingType     ViewingType   `json:"viewing_type"`
	Status          ViewingStatus `json:"status"`

	// Feedback
	Feedback string `json:"feedback,omitempty"`
	Rating   *int   `json:"rating,omitempty"`

	// Notes
	AgentNotes string `json:"agent_notes,omitempty"`

	// Optimistic locking
	Version int `json:"version"`
}

// TableName returns the GORM table name.
func (SalesViewing) TableName() string {
	return "sales.viewings"
}

// NewSalesViewing creates a new sales viewing in scheduled status.
func NewSalesViewing(
	listingID, engagementID, tenantID, createdBy sharedDomain.ID,
	viewerName string,
	scheduledAt time.Time,
) (*SalesViewing, error) {
	if listingID.IsEmpty() {
		return nil, fmt.Errorf("listing ID is required")
	}
	if engagementID.IsEmpty() {
		return nil, fmt.Errorf("engagement ID is required")
	}
	if tenantID.IsEmpty() {
		return nil, fmt.Errorf("tenant ID is required")
	}
	if createdBy.IsEmpty() {
		return nil, fmt.Errorf("created by user ID is required")
	}
	if viewerName == "" {
		return nil, fmt.Errorf("viewer name is required")
	}
	if scheduledAt.IsZero() {
		return nil, fmt.Errorf("scheduled time is required")
	}

	viewing := &SalesViewing{
		AggregateRoot:   sharedDomain.NewAggregateRoot(sharedDomain.NewID(), tenantID, createdBy),
		ListingID:       listingID,
		EngagementID:    engagementID,
		ViewerName:      viewerName,
		ScheduledAt:     scheduledAt,
		DurationMinutes: 30,
		ViewingType:     ViewingTypeInPerson,
		Status:          ViewingStatusScheduled,
		Version:         0,
	}

	viewing.AddEvent(NewViewingScheduledEvent(viewing, createdBy))
	return viewing, nil
}

// Confirm transitions the viewing to confirmed status.
func (v *SalesViewing) Confirm(userID sharedDomain.ID) error {
	if !v.Status.CanTransitionTo(ViewingStatusConfirmed) {
		return fmt.Errorf("cannot confirm viewing with status %s", v.Status)
	}

	v.Status = ViewingStatusConfirmed
	v.UpdatedBy = userID
	v.UpdatedAt = time.Now().UTC()
	v.Version++

	return nil
}

// Complete transitions the viewing to completed status.
func (v *SalesViewing) Complete(userID sharedDomain.ID, feedback string, rating *int) error {
	if !v.Status.CanTransitionTo(ViewingStatusCompleted) {
		return fmt.Errorf("cannot complete viewing with status %s", v.Status)
	}

	v.Status = ViewingStatusCompleted
	v.Feedback = feedback
	v.Rating = rating
	v.UpdatedBy = userID
	v.UpdatedAt = time.Now().UTC()
	v.Version++

	v.AddEvent(NewViewingCompletedEvent(v, userID))
	return nil
}

// Cancel transitions the viewing to cancelled status.
func (v *SalesViewing) Cancel(userID sharedDomain.ID) error {
	if !v.Status.CanTransitionTo(ViewingStatusCancelled) {
		return fmt.Errorf("cannot cancel viewing with status %s", v.Status)
	}

	v.Status = ViewingStatusCancelled
	v.UpdatedBy = userID
	v.UpdatedAt = time.Now().UTC()
	v.Version++

	v.AddEvent(NewViewingCancelledEvent(v, userID))
	return nil
}

// MarkNoShow transitions the viewing to no-show status.
func (v *SalesViewing) MarkNoShow(userID sharedDomain.ID) error {
	if !v.Status.CanTransitionTo(ViewingStatusNoShow) {
		return fmt.Errorf("cannot mark viewing as no-show with status %s", v.Status)
	}

	v.Status = ViewingStatusNoShow
	v.UpdatedBy = userID
	v.UpdatedAt = time.Now().UTC()
	v.Version++

	return nil
}

// IsScheduled returns true if the viewing is scheduled or confirmed.
func (v *SalesViewing) IsScheduled() bool {
	return v.Status == ViewingStatusScheduled || v.Status == ViewingStatusConfirmed
}

// IsCompleted returns true if the viewing has been completed.
func (v *SalesViewing) IsCompleted() bool {
	return v.Status == ViewingStatusCompleted
}

// IsCancelled returns true if the viewing has been cancelled or was a no-show.
func (v *SalesViewing) IsCancelled() bool {
	return v.Status == ViewingStatusCancelled || v.Status == ViewingStatusNoShow
}
