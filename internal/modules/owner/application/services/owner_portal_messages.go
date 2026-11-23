package services

import (
	"context"
	"fmt"

	ownerDomain "maagi/internal/modules/owner/domain"
	"maagi/internal/shared/domain"
)

// GetAgencyAdminForTenant returns the agency admin user ID for a tenant
// This is used when owners send messages to the agency
func (s *OwnerPortalService) GetAgencyAdminForTenant(ctx context.Context, tenantID domain.ID) (domain.ID, error) {
	// The cross-schema resolution (tenant.organizations.admin_user_id → admin-role
	// fallback) lives in the pgx reader so the service stays driver-free.
	return s.adminReader.AgencyAdminUserID(ctx, tenantID)
}

// SendMessage sends a message to/from an owner
func (s *OwnerPortalService) SendMessage(
	ctx context.Context,
	request SendMessageRequest,
) (*ownerDomain.OwnerMessage, error) {
	s.logger.Info("Sending message",
		domain.Field{Key: "tenant_id", Value: request.TenantID},
		domain.Field{Key: "owner_id", Value: request.OwnerID},
		domain.Field{Key: "sender_type", Value: request.SenderType},
	)

	// Validate request
	if err := s.validateMessageRequest(request); err != nil {
		return nil, err
	}

	// Create message
	message := ownerDomain.NewOwnerMessage(
		request.OwnerID,
		request.TenantID,
		request.SenderID,
		request.RecipientID,
		request.SenderType,
		request.RecipientType,
		request.Topic,
		request.MessageText,
		request.DeliveryMethod,
	)

	// Set optional fields
	if request.ParentID != nil {
		message.ParentMessageID = request.ParentID
	}
	if request.PropertyID != nil {
		message.RelatedPropertyID = request.PropertyID
	}

	// Save message
	if err := s.portalRepo.CreateMessage(ctx, message); err != nil {
		return nil, fmt.Errorf("failed to create message: %w", err)
	}

	// Publish event via outbox
	event := ownerDomain.NewOwnerMessageSentEvent(
		message.ID,
		request.OwnerID,
		request.SenderID,
		request.TenantID,
		request.SenderType,
		request.RecipientType,
		request.Topic,
	)

	// Save event to outbox within transaction
	err := s.tx.WithinTenantTx(ctx, request.TenantID.String(), func(ctx context.Context) error {
		return s.outboxStore.SaveEventCtx(ctx, event)
	})

	if err != nil {
		s.logger.Warn("Failed to save message sent event to outbox",
			domain.Field{Key: "error", Value: err.Error()},
		)
	}

	s.logger.Info("Message sent successfully",
		domain.Field{Key: "message_id", Value: message.ID},
	)

	return message, nil
}

// GetMessages retrieves messages for an owner
func (s *OwnerPortalService) GetMessages(
	ctx context.Context,
	request GetMessagesRequest,
) (*ownerDomain.PaginatedMessages, error) {
	s.logger.Info("Getting messages",
		domain.Field{Key: "tenant_id", Value: request.TenantID},
		domain.Field{Key: "owner_id", Value: request.OwnerID},
	)

	if err := s.validateOwnerAccess(request.OwnerID, request.TenantID); err != nil {
		return nil, err
	}

	result, err := s.portalRepo.GetMessagesByOwner(ctx, request.TenantID, request.OwnerID, request.Filters)
	if err != nil {
		return nil, fmt.Errorf("failed to get messages: %w", err)
	}

	s.logger.Info("Retrieved messages successfully",
		domain.Field{Key: "total", Value: result.Total},
	)

	return result, nil
}

// MarkMessageAsRead marks a message as read
func (s *OwnerPortalService) MarkMessageAsRead(
	ctx context.Context,
	messageID, ownerID, tenantID, readerID domain.ID,
) error {
	s.logger.Info("Marking message as read",
		domain.Field{Key: "message_id", Value: messageID},
		domain.Field{Key: "reader_id", Value: readerID},
	)

	if err := s.portalRepo.MarkMessageAsRead(ctx, tenantID, messageID); err != nil {
		return fmt.Errorf("failed to mark message as read: %w", err)
	}

	// Publish event via outbox
	event := ownerDomain.NewOwnerMessageReadEvent(messageID, ownerID, readerID, tenantID)

	// Save event to outbox within transaction
	err := s.tx.WithinTenantTx(ctx, tenantID.String(), func(ctx context.Context) error {
		return s.outboxStore.SaveEventCtx(ctx, event)
	})

	if err != nil {
		s.logger.Warn("Failed to save message read event to outbox",
			domain.Field{Key: "error", Value: err.Error()},
		)
	}

	s.logger.Info("Message marked as read",
		domain.Field{Key: "message_id", Value: messageID},
	)

	return nil
}

// GetUnreadMessageCount gets the count of unread messages for an owner
func (s *OwnerPortalService) GetUnreadMessageCount(
	ctx context.Context,
	ownerID, tenantID domain.ID,
) (int64, error) {
	if err := s.validateOwnerAccess(ownerID, tenantID); err != nil {
		return 0, err
	}

	return s.portalRepo.GetUnreadMessageCount(ctx, tenantID, ownerID)
}

// GetMessageThread retrieves all replies in a message thread
func (s *OwnerPortalService) GetMessageThread(
	ctx context.Context,
	parentMessageID, tenantID domain.ID,
) ([]ownerDomain.OwnerMessage, error) {
	return s.portalRepo.GetMessageThread(ctx, tenantID, parentMessageID)
}
