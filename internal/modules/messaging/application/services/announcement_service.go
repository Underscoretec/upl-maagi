package services

import (
	"context"
	"fmt"
	"time"

	"maagi/internal/modules/messaging/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// AnnouncementService provides business logic for announcement operations
type AnnouncementService struct {
	announcementRepo domain.AnnouncementRepository
	eventBus         sharedDomain.EventBus
}

// NewAnnouncementService creates a new announcement service
func NewAnnouncementService(
	announcementRepo domain.AnnouncementRepository,
	eventBus sharedDomain.EventBus,
) *AnnouncementService {
	return &AnnouncementService{
		announcementRepo: announcementRepo,
		eventBus:         eventBus,
	}
}

// CreateAnnouncementInput contains the input for creating an announcement
type CreateAnnouncementInput struct {
	TenantID              sharedDomain.ID
	CreatedBy             sharedDomain.ID
	Title                 string
	Content               string
	Priority              domain.AnnouncementPriority
	TargetAudience        *domain.TargetAudience
	DeliveryChannels      []domain.DeliveryChannel
	RequiresAcknowledgment bool
	ScheduledAt           *time.Time
	ExpiresAt             *time.Time
}

// CreateAnnouncement creates a new announcement
func (s *AnnouncementService) CreateAnnouncement(ctx context.Context, input CreateAnnouncementInput) (*domain.Announcement, error) {
	// Create the announcement
	ann, err := domain.NewAnnouncement(input.TenantID, input.CreatedBy, input.Title, input.Content, input.Priority)
	if err != nil {
		return nil, fmt.Errorf("failed to create announcement: %w", err)
	}

	// Set target audience
	if input.TargetAudience != nil {
		ann.SetTargetAudience(*input.TargetAudience)
	}

	// Set delivery channels
	if len(input.DeliveryChannels) > 0 {
		if err := ann.SetDeliveryChannels(input.DeliveryChannels); err != nil {
			return nil, fmt.Errorf("failed to set delivery channels: %w", err)
		}
	}

	// Set requires acknowledgment
	ann.RequiresAcknowledgment = input.RequiresAcknowledgment

	// Set expiration
	if input.ExpiresAt != nil {
		if err := ann.SetExpiresAt(*input.ExpiresAt); err != nil {
			return nil, fmt.Errorf("failed to set expiration: %w", err)
		}
	}

	// Save the announcement
	if err := s.announcementRepo.Create(ctx, ann); err != nil {
		return nil, fmt.Errorf("failed to save announcement: %w", err)
	}

	// Schedule if requested
	if input.ScheduledAt != nil {
		if err := ann.Schedule(*input.ScheduledAt, input.CreatedBy); err != nil {
			return nil, fmt.Errorf("failed to schedule announcement: %w", err)
		}
		if err := s.announcementRepo.Update(ctx, ann); err != nil {
			return nil, fmt.Errorf("failed to save scheduled announcement: %w", err)
		}
	}

	// Publish domain events
	if s.eventBus != nil {
		for _, event := range ann.GetEvents() {
			if err := s.eventBus.Publish(ctx, event); err != nil {
				// Log error but don't fail
			}
		}
	}
	ann.ClearEvents()

	return ann, nil
}

// GetAnnouncement retrieves an announcement by ID
func (s *AnnouncementService) GetAnnouncement(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.Announcement, error) {
	ann, err := s.announcementRepo.GetByID(ctx, id, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get announcement: %w", err)
	}
	return ann, nil
}

// ListAnnouncements retrieves announcements with filters
func (s *AnnouncementService) ListAnnouncements(ctx context.Context, tenantID sharedDomain.ID, filters domain.AnnouncementFilters) ([]domain.Announcement, int64, error) {
	announcements, total, err := s.announcementRepo.List(ctx, tenantID, filters)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list announcements: %w", err)
	}
	return announcements, total, nil
}

// UpdateAnnouncementInput contains the input for updating an announcement
type UpdateAnnouncementInput struct {
	ID                    sharedDomain.ID
	TenantID              sharedDomain.ID
	UpdatedBy             sharedDomain.ID
	Title                 *string
	Content               *string
	Priority              *domain.AnnouncementPriority
	TargetAudience        *domain.TargetAudience
	DeliveryChannels      []domain.DeliveryChannel
	RequiresAcknowledgment *bool
	ExpiresAt             *time.Time
}

// UpdateAnnouncement updates an existing announcement (only drafts can be updated)
func (s *AnnouncementService) UpdateAnnouncement(ctx context.Context, input UpdateAnnouncementInput) (*domain.Announcement, error) {
	ann, err := s.announcementRepo.GetByID(ctx, input.ID, input.TenantID)
	if err != nil {
		return nil, fmt.Errorf("announcement not found: %w", err)
	}

	// Update content if provided
	if input.Title != nil || input.Content != nil {
		title := ann.Title
		content := ann.Content
		if input.Title != nil {
			title = *input.Title
		}
		if input.Content != nil {
			content = *input.Content
		}
		if err := ann.UpdateContent(title, content, input.UpdatedBy); err != nil {
			return nil, fmt.Errorf("failed to update content: %w", err)
		}
	}

	// Update priority if provided
	if input.Priority != nil {
		ann.Priority = *input.Priority
	}

	// Update target audience if provided
	if input.TargetAudience != nil {
		ann.SetTargetAudience(*input.TargetAudience)
	}

	// Update delivery channels if provided
	if len(input.DeliveryChannels) > 0 {
		if err := ann.SetDeliveryChannels(input.DeliveryChannels); err != nil {
			return nil, fmt.Errorf("failed to set delivery channels: %w", err)
		}
	}

	// Update requires acknowledgment if provided
	if input.RequiresAcknowledgment != nil {
		ann.RequiresAcknowledgment = *input.RequiresAcknowledgment
	}

	// Update expiration if provided
	if input.ExpiresAt != nil {
		if err := ann.SetExpiresAt(*input.ExpiresAt); err != nil {
			return nil, fmt.Errorf("failed to set expiration: %w", err)
		}
	}

	ann.UpdatedBy = input.UpdatedBy
	if err := s.announcementRepo.Update(ctx, ann); err != nil {
		return nil, fmt.Errorf("failed to save announcement: %w", err)
	}

	return ann, nil
}

// PublishAnnouncement publishes an announcement immediately
func (s *AnnouncementService) PublishAnnouncement(ctx context.Context, id, tenantID, publishedBy sharedDomain.ID) (*domain.Announcement, error) {
	ann, err := s.announcementRepo.GetByID(ctx, id, tenantID)
	if err != nil {
		return nil, fmt.Errorf("announcement not found: %w", err)
	}

	if err := ann.Publish(publishedBy); err != nil {
		return nil, fmt.Errorf("failed to publish: %w", err)
	}

	if err := s.announcementRepo.Update(ctx, ann); err != nil {
		return nil, fmt.Errorf("failed to save announcement: %w", err)
	}

	// Publish domain events
	if s.eventBus != nil {
		for _, event := range ann.GetEvents() {
			if err := s.eventBus.Publish(ctx, event); err != nil {
				// Log error but don't fail
			}
		}
	}
	ann.ClearEvents()

	return ann, nil
}

// ScheduleAnnouncement schedules an announcement for future publishing
func (s *AnnouncementService) ScheduleAnnouncement(ctx context.Context, id, tenantID sharedDomain.ID, scheduledAt time.Time, scheduledBy sharedDomain.ID) (*domain.Announcement, error) {
	ann, err := s.announcementRepo.GetByID(ctx, id, tenantID)
	if err != nil {
		return nil, fmt.Errorf("announcement not found: %w", err)
	}

	if err := ann.Schedule(scheduledAt, scheduledBy); err != nil {
		return nil, fmt.Errorf("failed to schedule: %w", err)
	}

	if err := s.announcementRepo.Update(ctx, ann); err != nil {
		return nil, fmt.Errorf("failed to save announcement: %w", err)
	}

	return ann, nil
}

// CancelAnnouncement cancels an announcement
func (s *AnnouncementService) CancelAnnouncement(ctx context.Context, id, tenantID, cancelledBy sharedDomain.ID) error {
	ann, err := s.announcementRepo.GetByID(ctx, id, tenantID)
	if err != nil {
		return fmt.Errorf("announcement not found: %w", err)
	}

	if err := ann.Cancel(cancelledBy); err != nil {
		return fmt.Errorf("failed to cancel: %w", err)
	}

	if err := s.announcementRepo.Update(ctx, ann); err != nil {
		return fmt.Errorf("failed to save announcement: %w", err)
	}

	return nil
}

// DeleteAnnouncement soft-deletes an announcement
func (s *AnnouncementService) DeleteAnnouncement(ctx context.Context, id, tenantID sharedDomain.ID) error {
	if err := s.announcementRepo.Delete(ctx, id, tenantID); err != nil {
		return fmt.Errorf("failed to delete announcement: %w", err)
	}
	return nil
}

// AcknowledgeAnnouncement records a user's acknowledgment of an announcement
func (s *AnnouncementService) AcknowledgeAnnouncement(ctx context.Context, announcementID, userID, tenantID sharedDomain.ID, channel domain.DeliveryChannel) error {
	ann, err := s.announcementRepo.GetByID(ctx, announcementID, tenantID)
	if err != nil {
		return fmt.Errorf("announcement not found: %w", err)
	}

	if !ann.RequiresAcknowledgment {
		return sharedDomain.NewDomainError("acknowledgment_not_required", "This announcement does not require acknowledgment")
	}

	// Check if already acknowledged
	alreadyAcked, err := s.announcementRepo.HasUserAcknowledged(ctx, announcementID, userID)
	if err != nil {
		return fmt.Errorf("failed to check acknowledgment: %w", err)
	}
	if alreadyAcked {
		return sharedDomain.NewDomainError("already_acknowledged", "User has already acknowledged this announcement")
	}

	// Create acknowledgment
	ack, err := domain.NewAcknowledgment(announcementID, userID, channel)
	if err != nil {
		return fmt.Errorf("failed to create acknowledgment: %w", err)
	}
	if err := s.announcementRepo.AddAcknowledgment(ctx, ack); err != nil {
		return fmt.Errorf("failed to save acknowledgment: %w", err)
	}

	// Publish domain events from acknowledgment
	if s.eventBus != nil {
		for _, event := range ack.GetEvents() {
			if err := s.eventBus.Publish(ctx, event); err != nil {
				// Log error but don't fail
			}
		}
	}

	return nil
}

// GetAnnouncementAcknowledgments retrieves all acknowledgments for an announcement
func (s *AnnouncementService) GetAnnouncementAcknowledgments(ctx context.Context, announcementID, tenantID sharedDomain.ID) ([]domain.Acknowledgment, error) {
	// Verify announcement exists
	_, err := s.announcementRepo.GetByID(ctx, announcementID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("announcement not found: %w", err)
	}

	acks, err := s.announcementRepo.GetAcknowledgments(ctx, announcementID)
	if err != nil {
		return nil, fmt.Errorf("failed to get acknowledgments: %w", err)
	}

	return acks, nil
}

// GetAnnouncementsForUser retrieves published announcements visible to a user
func (s *AnnouncementService) GetAnnouncementsForUser(ctx context.Context, userID, tenantID sharedDomain.ID, filters domain.AnnouncementFilters) ([]domain.Announcement, int64, error) {
	announcements, total, err := s.announcementRepo.GetForUser(ctx, userID, tenantID, filters)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get user announcements: %w", err)
	}
	return announcements, total, nil
}

// HasUserAcknowledged checks if a user has acknowledged an announcement
func (s *AnnouncementService) HasUserAcknowledged(ctx context.Context, announcementID, userID sharedDomain.ID) (bool, error) {
	return s.announcementRepo.HasUserAcknowledged(ctx, announcementID, userID)
}

// IncrementViewCount increments the view count for an announcement
func (s *AnnouncementService) IncrementViewCount(ctx context.Context, id, tenantID sharedDomain.ID) error {
	ann, err := s.announcementRepo.GetByID(ctx, id, tenantID)
	if err != nil {
		return fmt.Errorf("announcement not found: %w", err)
	}

	ann.IncrementViewCount()
	if err := s.announcementRepo.Update(ctx, ann); err != nil {
		return fmt.Errorf("failed to update view count: %w", err)
	}

	return nil
}

// ProcessScheduledAnnouncements publishes announcements that are ready
// This should be called by a background job/scheduler
func (s *AnnouncementService) ProcessScheduledAnnouncements(ctx context.Context) (int, error) {
	announcements, err := s.announcementRepo.GetScheduledForPublishing(ctx)
	if err != nil {
		return 0, fmt.Errorf("failed to get scheduled announcements: %w", err)
	}

	published := 0
	for _, ann := range announcements {
		// Use system user for scheduled publishing
		if err := ann.Publish(sharedDomain.ID{}); err != nil {
			continue // Skip this one but continue with others
		}

		if err := s.announcementRepo.Update(ctx, &ann); err != nil {
			continue
		}

		// Publish domain events
		if s.eventBus != nil {
			for _, event := range ann.GetEvents() {
				s.eventBus.Publish(ctx, event)
			}
		}
		ann.ClearEvents()

		published++
	}

	return published, nil
}

// ProcessExpiredAnnouncements marks expired announcements
// This should be called by a background job/scheduler
func (s *AnnouncementService) ProcessExpiredAnnouncements(ctx context.Context) (int, error) {
	announcements, err := s.announcementRepo.GetExpiredPublished(ctx)
	if err != nil {
		return 0, fmt.Errorf("failed to get expired announcements: %w", err)
	}

	expired := 0
	for _, ann := range announcements {
		ann.Expire()

		if err := s.announcementRepo.Update(ctx, &ann); err != nil {
			continue
		}

		expired++
	}

	return expired, nil
}

// AnnouncementAnalytics contains analytics data for an announcement
type AnnouncementAnalytics struct {
	TotalViews          int
	TotalAcknowledgments int
	AcknowledgmentRate   float64 // percentage of target audience that acknowledged
}

// GetAnnouncementAnalytics retrieves analytics for an announcement
func (s *AnnouncementService) GetAnnouncementAnalytics(ctx context.Context, id, tenantID sharedDomain.ID) (*AnnouncementAnalytics, error) {
	ann, err := s.announcementRepo.GetByID(ctx, id, tenantID)
	if err != nil {
		return nil, fmt.Errorf("announcement not found: %w", err)
	}

	analytics := &AnnouncementAnalytics{
		TotalViews:          ann.ViewCount,
		TotalAcknowledgments: ann.AcknowledgmentCount,
	}

	// Calculate acknowledgment rate if views > 0
	if ann.ViewCount > 0 {
		analytics.AcknowledgmentRate = float64(ann.AcknowledgmentCount) / float64(ann.ViewCount) * 100
	}

	return analytics, nil
}
