package services

import (
	"context"
	"fmt"
	"maagi/internal/shared/application/persistence"
	"maagi/internal/shared/infrastructure/messaging/outbox"
	"time"

	salesDomain "maagi/internal/modules/sales/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// ScheduleViewingRequest is the request DTO for scheduling a viewing.
type ScheduleViewingRequest struct {
	ListingID       sharedDomain.ID `json:"listing_id" binding:"required"`
	EngagementID    sharedDomain.ID `json:"engagement_id" binding:"required"`
	ViewerName      string          `json:"viewer_name" binding:"required"`
	ViewerPhone     string          `json:"viewer_phone,omitempty"`
	ViewerEmail     string          `json:"viewer_email,omitempty"`
	ScheduledAt     time.Time       `json:"scheduled_at" binding:"required"`
	DurationMinutes *int            `json:"duration_minutes,omitempty"`
	ViewingType     string          `json:"viewing_type,omitempty"`
	AgentNotes      string          `json:"agent_notes,omitempty"`
}

// ViewingResponse is the response DTO for a single viewing.
type ViewingResponse struct {
	ID              sharedDomain.ID  `json:"id"`
	TenantID        sharedDomain.ID  `json:"tenant_id"`
	ListingID       sharedDomain.ID  `json:"listing_id"`
	EngagementID    sharedDomain.ID  `json:"engagement_id"`
	ViewerName      string           `json:"viewer_name"`
	ViewerPhone     string           `json:"viewer_phone,omitempty"`
	ViewerEmail     string           `json:"viewer_email,omitempty"`
	ViewerID        *sharedDomain.ID `json:"viewer_id,omitempty"`
	ScheduledAt     time.Time        `json:"scheduled_at"`
	DurationMinutes int              `json:"duration_minutes"`
	ViewingType     string           `json:"viewing_type"`
	Status          string           `json:"status"`
	Feedback        string           `json:"feedback,omitempty"`
	Rating          *int             `json:"rating,omitempty"`
	AgentNotes      string           `json:"agent_notes,omitempty"`
	Version         int              `json:"version"`
	CreatedAt       time.Time        `json:"created_at"`
	UpdatedAt       time.Time        `json:"updated_at"`
	CreatedBy       sharedDomain.ID  `json:"created_by"`
	UpdatedBy       sharedDomain.ID  `json:"updated_by"`
}

// CompleteViewingRequest is the request DTO for completing a viewing.
type CompleteViewingRequest struct {
	Feedback string `json:"feedback,omitempty"`
	Rating   *int   `json:"rating,omitempty"`
}

// SalesViewingService provides application-level operations for sales viewings.
type SalesViewingService struct {
	viewingRepo salesDomain.SalesViewingRepository
	listingRepo salesDomain.SalesListingRepository
	events      salesEvents // the aggregates' events go to the outbox with each save
}

// WithEvents wires the outbox the viewings' domain events are written to, in
// the same transaction as each save. Returns the receiver.
func (s *SalesViewingService) WithEvents(tx persistence.TxManager, w outbox.Writer) *SalesViewingService {
	s.events = salesEvents{tx: tx, outbox: w}
	return s
}

// NewSalesViewingService creates a new SalesViewingService.
func NewSalesViewingService(viewingRepo salesDomain.SalesViewingRepository, listingRepo salesDomain.SalesListingRepository) *SalesViewingService {
	return &SalesViewingService{
		viewingRepo: viewingRepo,
		listingRepo: listingRepo,
	}
}

// ScheduleViewing schedules a new viewing for a listing.
func (s *SalesViewingService) ScheduleViewing(ctx context.Context, tenantID, userID, engagementID sharedDomain.ID, req ScheduleViewingRequest) (*ViewingResponse, error) {
	// Validate listing exists
	listing, err := s.listingRepo.FindByID(ctx, req.ListingID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to find listing: %w", err)
	}

	// Validate listing is active
	if !listing.IsActive() {
		return nil, fmt.Errorf("listing is not active")
	}

	// Create viewing
	viewing, err := salesDomain.NewSalesViewing(req.ListingID, engagementID, tenantID, userID, req.ViewerName, req.ScheduledAt)
	if err != nil {
		return nil, err
	}

	// Set optional fields
	if req.ViewerPhone != "" {
		viewing.ViewerPhone = req.ViewerPhone
	}
	if req.ViewerEmail != "" {
		viewing.ViewerEmail = req.ViewerEmail
	}
	if req.DurationMinutes != nil {
		viewing.DurationMinutes = *req.DurationMinutes
	}
	if req.ViewingType != "" {
		vtype, err := salesDomain.ParseViewingType(req.ViewingType)
		if err != nil {
			return nil, fmt.Errorf("invalid viewing type: %w", err)
		}
		viewing.ViewingType = vtype
	}
	if req.AgentNotes != "" {
		viewing.AgentNotes = req.AgentNotes
	}

	// Save viewing
	if err := s.events.save(ctx, viewing, func(ctx context.Context) error { return s.viewingRepo.Create(ctx, viewing) }); err != nil {
		return nil, fmt.Errorf("failed to create viewing: %w", err)
	}

	// Increment listing viewing count
	listing.IncrementViewingCount()
	if err := s.events.save(ctx, listing, func(ctx context.Context) error { return s.listingRepo.Update(ctx, listing) }); err != nil {
		return nil, fmt.Errorf("failed to update listing: %w", err)
	}

	return toViewingResponse(viewing), nil
}

// GetViewing returns a single viewing by ID.
func (s *SalesViewingService) GetViewing(ctx context.Context, tenantID, viewingID sharedDomain.ID) (*ViewingResponse, error) {
	viewing, err := s.viewingRepo.FindByID(ctx, viewingID, tenantID)
	if err != nil {
		return nil, err
	}
	return toViewingResponse(viewing), nil
}

// ConfirmViewing transitions a viewing to confirmed status.
func (s *SalesViewingService) ConfirmViewing(ctx context.Context, tenantID, viewingID, userID sharedDomain.ID) (*ViewingResponse, error) {
	viewing, err := s.viewingRepo.FindByID(ctx, viewingID, tenantID)
	if err != nil {
		return nil, err
	}

	if err := viewing.Confirm(userID); err != nil {
		return nil, err
	}

	if err := s.events.save(ctx, viewing, func(ctx context.Context) error { return s.viewingRepo.Update(ctx, viewing) }); err != nil {
		return nil, fmt.Errorf("failed to update viewing: %w", err)
	}
	return toViewingResponse(viewing), nil
}

// CompleteViewing transitions a viewing to completed status with optional feedback and rating.
func (s *SalesViewingService) CompleteViewing(ctx context.Context, tenantID, viewingID, userID sharedDomain.ID, req CompleteViewingRequest) (*ViewingResponse, error) {
	viewing, err := s.viewingRepo.FindByID(ctx, viewingID, tenantID)
	if err != nil {
		return nil, err
	}

	if err := viewing.Complete(userID, req.Feedback, req.Rating); err != nil {
		return nil, err
	}

	if err := s.events.save(ctx, viewing, func(ctx context.Context) error { return s.viewingRepo.Update(ctx, viewing) }); err != nil {
		return nil, fmt.Errorf("failed to update viewing: %w", err)
	}
	return toViewingResponse(viewing), nil
}

// CancelViewing transitions a viewing to cancelled status.
func (s *SalesViewingService) CancelViewing(ctx context.Context, tenantID, viewingID, userID sharedDomain.ID) (*ViewingResponse, error) {
	viewing, err := s.viewingRepo.FindByID(ctx, viewingID, tenantID)
	if err != nil {
		return nil, err
	}

	if err := viewing.Cancel(userID); err != nil {
		return nil, err
	}

	if err := s.events.save(ctx, viewing, func(ctx context.Context) error { return s.viewingRepo.Update(ctx, viewing) }); err != nil {
		return nil, fmt.Errorf("failed to update viewing: %w", err)
	}
	return toViewingResponse(viewing), nil
}

// MarkNoShow transitions a viewing to no-show status.
func (s *SalesViewingService) MarkNoShow(ctx context.Context, tenantID, viewingID, userID sharedDomain.ID) (*ViewingResponse, error) {
	viewing, err := s.viewingRepo.FindByID(ctx, viewingID, tenantID)
	if err != nil {
		return nil, err
	}

	if err := viewing.MarkNoShow(userID); err != nil {
		return nil, err
	}

	if err := s.events.save(ctx, viewing, func(ctx context.Context) error { return s.viewingRepo.Update(ctx, viewing) }); err != nil {
		return nil, fmt.Errorf("failed to update viewing: %w", err)
	}
	return toViewingResponse(viewing), nil
}

// ListByEngagement returns all viewings for a given engagement.
func (s *SalesViewingService) ListByEngagement(ctx context.Context, tenantID, engagementID sharedDomain.ID) ([]ViewingResponse, error) {
	viewings, err := s.viewingRepo.FindByEngagementID(ctx, engagementID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to list viewings by engagement: %w", err)
	}

	items := make([]ViewingResponse, len(viewings))
	for i, v := range viewings {
		items[i] = *toViewingResponse(v)
	}
	return items, nil
}

// ListByListing returns all viewings for a given listing.
func (s *SalesViewingService) ListByListing(ctx context.Context, tenantID, listingID sharedDomain.ID) ([]ViewingResponse, error) {
	viewings, err := s.viewingRepo.FindByListingID(ctx, listingID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to list viewings by listing: %w", err)
	}

	items := make([]ViewingResponse, len(viewings))
	for i, v := range viewings {
		items[i] = *toViewingResponse(v)
	}
	return items, nil
}

func toViewingResponse(v *salesDomain.SalesViewing) *ViewingResponse {
	return &ViewingResponse{
		ID:              v.ID,
		TenantID:        v.TenantID,
		ListingID:       v.ListingID,
		EngagementID:    v.EngagementID,
		ViewerName:      v.ViewerName,
		ViewerPhone:     v.ViewerPhone,
		ViewerEmail:     v.ViewerEmail,
		ViewerID:        v.ViewerID,
		ScheduledAt:     v.ScheduledAt,
		DurationMinutes: v.DurationMinutes,
		ViewingType:     v.ViewingType.String(),
		Status:          v.Status.String(),
		Feedback:        v.Feedback,
		Rating:          v.Rating,
		AgentNotes:      v.AgentNotes,
		Version:         v.Version,
		CreatedAt:       v.CreatedAt,
		UpdatedAt:       v.UpdatedAt,
		CreatedBy:       v.CreatedBy,
		UpdatedBy:       v.UpdatedBy,
	}
}
