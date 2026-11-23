package services

import (
	"context"
	"fmt"
	"time"

	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/domain"
)

// UserCommunicationService handles user communication business logic
type UserCommunicationService struct {
	communicationRepo userDomain.UserCommunicationRepository
	preferencesRepo   userDomain.UserPreferencesRepository
}

// NewUserCommunicationService creates a new user communication service
func NewUserCommunicationService(
	communicationRepo userDomain.UserCommunicationRepository,
	preferencesRepo userDomain.UserPreferencesRepository,
) *UserCommunicationService {
	return &UserCommunicationService{
		communicationRepo: communicationRepo,
		preferencesRepo:   preferencesRepo,
	}
}

// SendCommunication creates and sends a communication
func (s *UserCommunicationService) SendCommunication(
	ctx context.Context,
	userID, tenantID domain.ID,
	communicationType userDomain.CommunicationType,
	channel userDomain.Channel,
	toAddress string,
	subject, content string,
) (*userDomain.UserCommunication, error) {
	// Check user preferences to see if this type of communication is enabled
	if shouldSkip, err := s.shouldSkipCommunication(ctx, userID, tenantID, communicationType, channel); err != nil {
		return nil, fmt.Errorf("failed to check communication preferences: %w", err)
	} else if shouldSkip {
		return nil, fmt.Errorf("communication skipped due to user preferences")
	}
	
	// Create communication record
	communication := userDomain.NewUserCommunication(
		userID, tenantID,
		communicationType,
		channel,
		userDomain.DirectionOutbound,
		toAddress,
		subject, content,
	)
	
	// Set priority based on type
	communication.SetPriority(s.getPriorityForType(communicationType))
	
	// Save to database
	if err := s.communicationRepo.Create(ctx, communication); err != nil {
		return nil, fmt.Errorf("failed to create communication: %w", err)
	}
	
	// Mark as pending for processing
	if err := communication.MarkAsPending(); err != nil {
		return nil, fmt.Errorf("failed to mark communication as pending: %w", err)
	}
	
	if err := s.communicationRepo.Update(ctx, communication); err != nil {
		return nil, fmt.Errorf("failed to update communication status: %w", err)
	}
	
	return communication, nil
}

// SendTemplatedCommunication sends a communication using a template
func (s *UserCommunicationService) SendTemplatedCommunication(
	ctx context.Context,
	userID, tenantID domain.ID,
	communicationType userDomain.CommunicationType,
	channel userDomain.Channel,
	toAddress string,
	templateName string,
	variables map[string]interface{},
) (*userDomain.UserCommunication, error) {
	// Check user preferences
	if shouldSkip, err := s.shouldSkipCommunication(ctx, userID, tenantID, communicationType, channel); err != nil {
		return nil, fmt.Errorf("failed to check communication preferences: %w", err)
	} else if shouldSkip {
		return nil, fmt.Errorf("communication skipped due to user preferences")
	}
	
	// Create communication record
	communication := userDomain.NewUserCommunication(
		userID, tenantID,
		communicationType,
		channel,
		userDomain.DirectionOutbound,
		toAddress,
		"", "", // Subject and content will be filled from template
	)
	
	// Set template and variables
	communication.SetTemplate(templateName, variables)
	communication.SetPriority(s.getPriorityForType(communicationType))
	
	// Save to database
	if err := s.communicationRepo.Create(ctx, communication); err != nil {
		return nil, fmt.Errorf("failed to create communication: %w", err)
	}
	
	return communication, nil
}

// GetCommunicationHistory retrieves communication history for a user
func (s *UserCommunicationService) GetCommunicationHistory(
	ctx context.Context,
	userID, tenantID domain.ID,
	limit, offset int,
) ([]*userDomain.UserCommunication, error) {
	return s.communicationRepo.GetByUserID(ctx, userID, tenantID, limit, offset)
}

// GetCommunicationThread retrieves a communication thread
func (s *UserCommunicationService) GetCommunicationThread(
	ctx context.Context,
	threadID string,
	tenantID domain.ID,
) ([]*userDomain.UserCommunication, error) {
	return s.communicationRepo.GetByThreadID(ctx, threadID, tenantID)
}

// MarkAsRead marks communications as read
func (s *UserCommunicationService) MarkAsRead(
	ctx context.Context,
	communicationIDs []domain.ID,
	tenantID domain.ID,
) error {
	return s.communicationRepo.MarkAsRead(ctx, communicationIDs, tenantID)
}

// MarkAsDelivered marks communications as delivered
func (s *UserCommunicationService) MarkAsDelivered(
	ctx context.Context,
	communicationIDs []domain.ID,
	tenantID domain.ID,
) error {
	return s.communicationRepo.MarkAsDelivered(ctx, communicationIDs, tenantID)
}

// ProcessPendingRetries processes communications that need to be retried
func (s *UserCommunicationService) ProcessPendingRetries(ctx context.Context, tenantID domain.ID) error {
	pendingRetries, err := s.communicationRepo.GetPendingRetries(ctx, tenantID)
	if err != nil {
		return fmt.Errorf("failed to get pending retries: %w", err)
	}
	
	for _, communication := range pendingRetries {
		// Mark as sending for processing
		if err := communication.MarkAsSending(); err != nil {
			continue // Skip this one
		}
		
		if err := s.communicationRepo.Update(ctx, communication); err != nil {
			continue // Skip this one
		}
		
		// Here you would integrate with actual messaging services
		// For now, we'll just mark as sent
		if err := communication.MarkAsSent(domain.NewID().String()); err != nil {
			continue
		}
		
		if err := s.communicationRepo.Update(ctx, communication); err != nil {
			continue
		}
	}
	
	return nil
}

// GetEngagementAnalytics retrieves engagement analytics for a user
func (s *UserCommunicationService) GetEngagementAnalytics(
	ctx context.Context,
	userID, tenantID domain.ID,
	period time.Time,
) (map[string]interface{}, error) {
	return s.communicationRepo.GetEngagementStats(ctx, userID, tenantID, period)
}

// GetDeliveryAnalytics retrieves delivery analytics
func (s *UserCommunicationService) GetDeliveryAnalytics(
	ctx context.Context,
	tenantID domain.ID,
	period time.Time,
) (map[string]interface{}, error) {
	return s.communicationRepo.GetDeliveryStats(ctx, tenantID, period)
}

// GetChannelPerformance retrieves channel performance analytics
func (s *UserCommunicationService) GetChannelPerformance(
	ctx context.Context,
	tenantID domain.ID,
	period time.Time,
) (map[string]interface{}, error) {
	return s.communicationRepo.GetChannelPerformance(ctx, tenantID, period)
}

// SendBulkCommunication sends communication to multiple users
func (s *UserCommunicationService) SendBulkCommunication(
	ctx context.Context,
	userIDs []domain.ID,
	tenantID domain.ID,
	communicationType userDomain.CommunicationType,
	channel userDomain.Channel,
	subject, content string,
	templateName string,
	variables map[string]interface{},
) ([]domain.ID, error) {
	var sentCommunications []domain.ID
	
	for _, userID := range userIDs {
		// Check user preferences
		if shouldSkip, err := s.shouldSkipCommunication(ctx, userID, tenantID, communicationType, channel); err != nil {
			continue // Skip this user
		} else if shouldSkip {
			continue // Skip this user
		}
		
		// Get user preferences to determine email address
		preferences, err := s.preferencesRepo.GetByUserID(ctx, userID, tenantID)
		if err != nil {
			continue // Skip this user
		}
		
		// For now, assume email is stored in preferences or we need to get it from user service
		toAddress := s.getContactAddress(channel, preferences)
		if toAddress == "" {
			continue // Skip if no contact address
		}
		
		var communication *userDomain.UserCommunication
		
		if templateName != "" {
			communication, err = s.SendTemplatedCommunication(
				ctx, userID, tenantID,
				communicationType, channel,
				toAddress, templateName, variables,
			)
		} else {
			communication, err = s.SendCommunication(
				ctx, userID, tenantID,
				communicationType, channel,
				toAddress, subject, content,
			)
		}
		
		if err != nil {
			continue // Skip this user
		}
		
		sentCommunications = append(sentCommunications, communication.ID)
	}
	
	return sentCommunications, nil
}

// CleanupOldCommunications removes old communication records
func (s *UserCommunicationService) CleanupOldCommunications(
	ctx context.Context,
	tenantID domain.ID,
	retentionPeriod time.Duration,
) (int64, error) {
	cutoffDate := time.Now().UTC().Add(-retentionPeriod)
	return s.communicationRepo.DeleteOldCommunications(ctx, tenantID, cutoffDate)
}

// shouldSkipCommunication checks if communication should be skipped based on user preferences
func (s *UserCommunicationService) shouldSkipCommunication(
	ctx context.Context,
	userID, tenantID domain.ID,
	communicationType userDomain.CommunicationType,
	channel userDomain.Channel,
) (bool, error) {
	preferences, err := s.preferencesRepo.GetByUserID(ctx, userID, tenantID)
	if err != nil {
		// If we can't get preferences, don't skip
		return false, nil
	}
	
	// Check channel preferences
	switch channel {
	case userDomain.ChannelEmail:
		if !preferences.EmailEnabled {
			return true, nil
		}
	case userDomain.ChannelSMS:
		if !preferences.SMSEnabled {
			return true, nil
		}
	case userDomain.ChannelPush:
		if !preferences.PushEnabled {
			return true, nil
		}
	}
	
	// Check type-specific preferences
	switch communicationType {
	case userDomain.CommunicationTypePropertyUpdate:
		return !preferences.PropertyAlerts, nil
	case userDomain.CommunicationTypeMaintenanceUpdate:
		return !preferences.MaintenanceAlerts, nil
	case userDomain.CommunicationTypeInvoiceGenerated, userDomain.CommunicationTypePaymentReceived, userDomain.CommunicationTypePaymentOverdue:
		return !preferences.FinancialAlerts, nil
	case userDomain.CommunicationTypeLeaseExpiring:
		return !preferences.RentalAlerts, nil
	case userDomain.CommunicationTypeMarketing:
		return !preferences.MarketingEmails, nil
	case userDomain.CommunicationTypeSystemAlert:
		return !preferences.SystemNotifications, nil
	}
	
	return false, nil
}

// getPriorityForType returns priority based on communication type
func (s *UserCommunicationService) getPriorityForType(communicationType userDomain.CommunicationType) userDomain.Priority {
	switch communicationType {
	case userDomain.CommunicationTypeSystemAlert:
		return userDomain.PriorityCritical
	case userDomain.CommunicationTypePaymentOverdue, userDomain.CommunicationTypeMaintenanceUpdate:
		return userDomain.PriorityHigh
	case userDomain.CommunicationTypeInvoiceGenerated, userDomain.CommunicationTypePropertyUpdate, userDomain.CommunicationTypeLeaseExpiring:
		return userDomain.PriorityNormal
	case userDomain.CommunicationTypeMarketing:
		return userDomain.PriorityLow
	default:
		return userDomain.PriorityNormal
	}
}

// getContactAddress gets contact address for the specified channel
func (s *UserCommunicationService) getContactAddress(channel userDomain.Channel, preferences *userDomain.UserPreferences) string {
	// This is a placeholder - in reality, you'd get this from user profile or preferences
	// For now, return empty string
	return ""
}

// TrackCommunication creates and tracks a communication record
func (s *UserCommunicationService) TrackCommunication(
	ctx context.Context,
	userID, tenantID domain.ID,
	communicationType userDomain.CommunicationType,
	channel userDomain.Channel,
	direction userDomain.Direction,
	toAddress, fromAddress, subject, content string,
) (*userDomain.UserCommunication, error) {
	communication := userDomain.NewUserCommunication(
		userID, tenantID,
		communicationType,
		channel,
		direction,
		toAddress,
		subject,
		content,
	)
	
	// Set the from address separately since NewUserCommunication doesn't take it
	communication.FromAddress = fromAddress
	
	if err := s.communicationRepo.Create(ctx, communication); err != nil {
		return nil, fmt.Errorf("failed to create communication record: %w", err)
	}
	
	return communication, nil
}

// GetUserCommunications retrieves communications for a user with filters
func (s *UserCommunicationService) GetUserCommunications(
	ctx context.Context,
	userID, tenantID domain.ID,
	filters userDomain.CommunicationFilters,
	limit, offset int,
) ([]*userDomain.UserCommunication, error) {
	// For now, just get by user ID - in a real implementation, apply filters
	return s.communicationRepo.GetByUserID(ctx, userID, tenantID, limit, offset)
}

// MarkAsSent marks a communication as sent
func (s *UserCommunicationService) MarkAsSent(
	ctx context.Context,
	communicationID, tenantID domain.ID,
	deliveryID string,
) error {
	communication, err := s.communicationRepo.GetByID(ctx, communicationID, tenantID)
	if err != nil {
		return fmt.Errorf("failed to get communication: %w", err)
	}
	
	if err := communication.MarkAsSent(deliveryID); err != nil {
		return fmt.Errorf("failed to mark as sent: %w", err)
	}
	
	return s.communicationRepo.Update(ctx, communication)
}

// MarkAsClicked marks a communication as clicked
func (s *UserCommunicationService) MarkAsClicked(
	ctx context.Context,
	communicationID, tenantID domain.ID,
	clickedURL string,
) error {
	communication, err := s.communicationRepo.GetByID(ctx, communicationID, tenantID)
	if err != nil {
		return fmt.Errorf("failed to get communication: %w", err)
	}
	
	// Add click tracking logic here - for now just update status
	if err := communication.MarkAsRead(); err != nil {
		return fmt.Errorf("failed to mark as clicked: %w", err)
	}
	
	return s.communicationRepo.Update(ctx, communication)
}

// MarkAsFailed marks a communication as failed
func (s *UserCommunicationService) MarkAsFailed(
	ctx context.Context,
	communicationID, tenantID domain.ID,
	reason string,
) error {
	communication, err := s.communicationRepo.GetByID(ctx, communicationID, tenantID)
	if err != nil {
		return fmt.Errorf("failed to get communication: %w", err)
	}
	
	if err := communication.MarkAsFailed(reason); err != nil {
		return fmt.Errorf("failed to mark as failed: %w", err)
	}
	
	return s.communicationRepo.Update(ctx, communication)
}

// MarkAsBounced marks a communication as bounced
func (s *UserCommunicationService) MarkAsBounced(
	ctx context.Context,
	communicationID, tenantID domain.ID,
	bounceReason string,
) error {
	communication, err := s.communicationRepo.GetByID(ctx, communicationID, tenantID)
	if err != nil {
		return fmt.Errorf("failed to get communication: %w", err)
	}
	
	if err := communication.MarkAsBounced(bounceReason); err != nil {
		return fmt.Errorf("failed to mark as bounced: %w", err)
	}
	
	return s.communicationRepo.Update(ctx, communication)
}

// ScheduleRetry schedules a retry for a failed communication
func (s *UserCommunicationService) ScheduleRetry(
	ctx context.Context,
	communicationID, tenantID domain.ID,
	retryAfter time.Duration,
) error {
	communication, err := s.communicationRepo.GetByID(ctx, communicationID, tenantID)
	if err != nil {
		return fmt.Errorf("failed to get communication: %w", err)
	}
	
	if err := communication.ScheduleRetry(retryAfter); err != nil {
		return fmt.Errorf("failed to schedule retry: %w", err)
	}
	
	return s.communicationRepo.Update(ctx, communication)
}

// AddAttachment adds an attachment to a communication
func (s *UserCommunicationService) AddAttachment(
	ctx context.Context,
	communicationID, tenantID domain.ID,
	attachment userDomain.Attachment,
) error {
	communication, err := s.communicationRepo.GetByID(ctx, communicationID, tenantID)
	if err != nil {
		return fmt.Errorf("failed to get communication: %w", err)
	}
	
	communication.AddAttachment(
		attachment.FileName,
		attachment.ContentType,
		attachment.URL,
		attachment.StoragePath,
		attachment.Size,
	)
	
	return s.communicationRepo.Update(ctx, communication)
}

// RemoveAttachment removes an attachment from a communication
func (s *UserCommunicationService) RemoveAttachment(
	ctx context.Context,
	communicationID, tenantID domain.ID,
	filename string,
) error {
	communication, err := s.communicationRepo.GetByID(ctx, communicationID, tenantID)
	if err != nil {
		return fmt.Errorf("failed to get communication: %w", err)
	}
	
	communication.RemoveAttachment(filename)
	
	return s.communicationRepo.Update(ctx, communication)
}

// AddTag adds a tag to a communication
func (s *UserCommunicationService) AddTag(
	ctx context.Context,
	communicationID, tenantID domain.ID,
	tag string,
) error {
	communication, err := s.communicationRepo.GetByID(ctx, communicationID, tenantID)
	if err != nil {
		return fmt.Errorf("failed to get communication: %w", err)
	}
	
	communication.AddTag(tag)
	
	return s.communicationRepo.Update(ctx, communication)
}

// RemoveTag removes a tag from a communication
func (s *UserCommunicationService) RemoveTag(
	ctx context.Context,
	communicationID, tenantID domain.ID,
	tag string,
) error {
	communication, err := s.communicationRepo.GetByID(ctx, communicationID, tenantID)
	if err != nil {
		return fmt.Errorf("failed to get communication: %w", err)
	}
	
	communication.RemoveTag(tag)
	
	return s.communicationRepo.Update(ctx, communication)
}

// GetDeliveryMetrics gets delivery metrics for communications
func (s *UserCommunicationService) GetDeliveryMetrics(
	ctx context.Context,
	userID, tenantID domain.ID,
	timeRange time.Duration,
) (map[string]interface{}, error) {
	// This would normally query delivery statistics
	// For now, return placeholder metrics
	return map[string]interface{}{
		"total_sent":     0,
		"total_delivered": 0,
		"total_bounced":   0,
		"total_failed":    0,
		"delivery_rate":   0.0,
	}, nil
}

// GetCommunicationStatistics gets communication statistics
func (s *UserCommunicationService) GetCommunicationStatistics(
	ctx context.Context,
	userID, tenantID domain.ID,
	timeRange time.Duration,
) (map[string]interface{}, error) {
	// This would normally query communication statistics
	// For now, return placeholder statistics
	return map[string]interface{}{
		"total_communications": 0,
		"by_channel": map[string]int{
			"email": 0,
			"sms":   0,
			"push":  0,
		},
		"by_type": map[string]int{
			"notification": 0,
			"alert":       0,
			"marketing":   0,
		},
	}, nil
}