package interfaces

import (
	"context"
	"time"

	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/domain"
)

// UserCommunicationServiceInterface defines the interface for user communication service
type UserCommunicationServiceInterface interface {
	// Core communication methods
	SendCommunication(ctx context.Context, userID, tenantID domain.ID, communicationType userDomain.CommunicationType, channel userDomain.Channel, toAddress string, subject, content string) (*userDomain.UserCommunication, error)
	TrackCommunication(ctx context.Context, userID, tenantID domain.ID, communicationType userDomain.CommunicationType, channel userDomain.Channel, direction userDomain.Direction, toAddress, fromAddress, subject, content string) (*userDomain.UserCommunication, error)
	GetUserCommunications(ctx context.Context, userID, tenantID domain.ID, filters userDomain.CommunicationFilters, limit, offset int) ([]*userDomain.UserCommunication, error)
	
	// Status update methods
	MarkAsSent(ctx context.Context, communicationID, tenantID domain.ID, deliveryID string) error
	MarkAsDelivered(ctx context.Context, communicationIDs []domain.ID, tenantID domain.ID) error
	MarkAsRead(ctx context.Context, communicationIDs []domain.ID, tenantID domain.ID) error
	MarkAsClicked(ctx context.Context, communicationID, tenantID domain.ID, clickedURL string) error
	MarkAsFailed(ctx context.Context, communicationID, tenantID domain.ID, reason string) error
	MarkAsBounced(ctx context.Context, communicationID, tenantID domain.ID, bounceReason string) error
	
	// Retry functionality
	ScheduleRetry(ctx context.Context, communicationID, tenantID domain.ID, retryAfter time.Duration) error
	
	// Attachment methods
	AddAttachment(ctx context.Context, communicationID, tenantID domain.ID, attachment userDomain.Attachment) error
	RemoveAttachment(ctx context.Context, communicationID, tenantID domain.ID, filename string) error
	
	// Tag methods
	AddTag(ctx context.Context, communicationID, tenantID domain.ID, tag string) error
	RemoveTag(ctx context.Context, communicationID, tenantID domain.ID, tag string) error
	
	// Analytics methods
	GetDeliveryMetrics(ctx context.Context, userID, tenantID domain.ID, timeRange time.Duration) (map[string]interface{}, error)
	GetCommunicationStatistics(ctx context.Context, userID, tenantID domain.ID, timeRange time.Duration) (map[string]interface{}, error)
}