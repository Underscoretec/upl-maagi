package services

import (
	"context"
	"fmt"
	"time"

	"maagi/internal/modules/messaging/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// ConversationService provides business logic for conversation and message operations
type ConversationService struct {
	conversationRepo domain.ConversationRepository
	messageRepo      domain.MessageRepository
	eventBus         sharedDomain.EventBus
}

// NewConversationService creates a new conversation service
func NewConversationService(
	conversationRepo domain.ConversationRepository,
	messageRepo domain.MessageRepository,
	eventBus sharedDomain.EventBus,
) *ConversationService {
	return &ConversationService{
		conversationRepo: conversationRepo,
		messageRepo:      messageRepo,
		eventBus:         eventBus,
	}
}

// StartConversationInput contains the input for starting a new conversation
type StartConversationInput struct {
	TenantID       sharedDomain.ID
	CreatedBy      sharedDomain.ID
	CreatorType    domain.ParticipantType // Type of the creator (renter, owner, staff)
	Subject        string
	Type           domain.ConversationType
	PropertyID     *sharedDomain.ID
	ContextType    string
	ContextID      *sharedDomain.ID
	Participants   []ParticipantInput
	InitialMessage string // Optional initial message content
}

// ParticipantInput contains the input for adding a participant
type ParticipantInput struct {
	UserID          sharedDomain.ID
	ParticipantType domain.ParticipantType
	Role            domain.ParticipantRole
}

// StartConversation creates a new conversation with participants
func (s *ConversationService) StartConversation(ctx context.Context, input StartConversationInput) (*domain.Conversation, error) {
	// Create the conversation
	conv, err := domain.NewConversation(input.TenantID, input.CreatedBy, input.Subject, input.Type)
	if err != nil {
		return nil, fmt.Errorf("failed to create conversation: %w", err)
	}

	// Set optional context
	if input.PropertyID != nil {
		conv.PropertyID = input.PropertyID
	}
	if input.ContextType != "" && input.ContextID != nil {
		conv.SetContext(input.ContextType, *input.ContextID)
	}

	// Create the conversation in repository
	if err := s.conversationRepo.Create(ctx, conv); err != nil {
		return nil, fmt.Errorf("failed to save conversation: %w", err)
	}

	// Determine creator type - default to staff if not specified
	creatorType := input.CreatorType
	if creatorType == "" {
		creatorType = domain.ParticipantTypeStaff
	}

	// Add the creator as the first participant (admin)
	creatorParticipant, err := domain.NewParticipant(conv.ID, input.CreatedBy, creatorType, domain.ParticipantRoleAdmin)
	if err != nil {
		return nil, fmt.Errorf("failed to create creator participant: %w", err)
	}
	if err := s.conversationRepo.AddParticipant(ctx, creatorParticipant); err != nil {
		return nil, fmt.Errorf("failed to add creator as participant: %w", err)
	}

	// Add other participants
	for _, p := range input.Participants {
		if p.UserID == input.CreatedBy {
			continue // Skip if already added as creator
		}
		participant, err := domain.NewParticipant(conv.ID, p.UserID, p.ParticipantType, p.Role)
		if err != nil {
			return nil, fmt.Errorf("failed to create participant: %w", err)
		}
		if err := s.conversationRepo.AddParticipant(ctx, participant); err != nil {
			return nil, fmt.Errorf("failed to add participant: %w", err)
		}
	}

	// If an initial message was provided, create it
	if input.InitialMessage != "" {
		msg, err := domain.NewMessage(conv.ID, input.CreatedBy, input.InitialMessage, domain.ContentTypeText)
		if err != nil {
			return nil, fmt.Errorf("failed to create initial message: %w", err)
		}
		if err := s.messageRepo.Create(ctx, msg); err != nil {
			return nil, fmt.Errorf("failed to save initial message: %w", err)
		}
	}

	// Publish domain events with timeout to prevent blocking
	if s.eventBus != nil {
		// Create a short timeout for event publishing to avoid blocking the request
		eventCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		for _, event := range conv.GetEvents() {
			if err := s.eventBus.Publish(eventCtx, event); err != nil {
				// Log error but don't fail the operation - events can be retried later
			}
		}
	}
	conv.ClearEvents()

	return conv, nil
}

// GetConversation retrieves a conversation by ID
func (s *ConversationService) GetConversation(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.Conversation, error) {
	conv, err := s.conversationRepo.GetByID(ctx, id, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get conversation: %w", err)
	}
	return conv, nil
}

// GetConversationWithParticipants retrieves a conversation with its participants
func (s *ConversationService) GetConversationWithParticipants(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.Conversation, []domain.Participant, error) {
	conv, err := s.conversationRepo.GetByID(ctx, id, tenantID)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get conversation: %w", err)
	}

	participants, err := s.conversationRepo.GetParticipants(ctx, id)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get participants: %w", err)
	}

	return conv, participants, nil
}

// ListConversations retrieves conversations for a user
func (s *ConversationService) ListConversations(ctx context.Context, userID, tenantID sharedDomain.ID, filters domain.ConversationFilters) ([]domain.Conversation, int64, error) {
	conversations, total, err := s.conversationRepo.GetByUser(ctx, userID, tenantID, filters)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list conversations: %w", err)
	}
	return conversations, total, nil
}

// ArchiveConversation archives a conversation
func (s *ConversationService) ArchiveConversation(ctx context.Context, id, tenantID, userID sharedDomain.ID) error {
	conv, err := s.conversationRepo.GetByID(ctx, id, tenantID)
	if err != nil {
		return fmt.Errorf("conversation not found: %w", err)
	}

	// Check if user is a participant with admin role
	participant, err := s.conversationRepo.GetParticipant(ctx, id, userID)
	if err != nil {
		return fmt.Errorf("user is not a participant: %w", err)
	}
	if participant.Role != domain.ParticipantRoleAdmin {
		return sharedDomain.NewDomainError("permission_denied", "Only admins can archive conversations")
	}

	if err := conv.Archive(userID); err != nil {
		return fmt.Errorf("failed to archive: %w", err)
	}

	if err := s.conversationRepo.Update(ctx, conv); err != nil {
		return fmt.Errorf("failed to save: %w", err)
	}

	// Publish domain events
	if s.eventBus != nil {
		for _, event := range conv.GetEvents() {
			if err := s.eventBus.Publish(ctx, event); err != nil {
				// Log error but don't fail
			}
		}
	}
	conv.ClearEvents()

	return nil
}

// SendMessageInput contains the input for sending a message
type SendMessageInput struct {
	ConversationID sharedDomain.ID
	SenderID       sharedDomain.ID
	TenantID       sharedDomain.ID
	Content        string
	ContentType    domain.ContentType
	Attachments    []domain.Attachment
}

// SendMessage sends a message in a conversation
func (s *ConversationService) SendMessage(ctx context.Context, input SendMessageInput) (*domain.Message, error) {
	// Verify conversation exists and user is a participant
	conv, err := s.conversationRepo.GetByID(ctx, input.ConversationID, input.TenantID)
	if err != nil {
		return nil, fmt.Errorf("conversation not found: %w", err)
	}

	// Check if conversation is active
	if conv.Status != domain.ConversationStatusActive {
		return nil, sharedDomain.NewDomainError("conversation_not_active", "Cannot send messages to inactive conversation")
	}

	// Check if user is a participant
	participant, err := s.conversationRepo.GetParticipant(ctx, input.ConversationID, input.SenderID)
	if err != nil {
		return nil, fmt.Errorf("sender is not a participant: %w", err)
	}
	if participant.LeftAt != nil {
		return nil, sharedDomain.NewDomainError("participant_left", "Sender has left the conversation")
	}

	// Create the message
	msg, err := domain.NewMessage(input.ConversationID, input.SenderID, input.Content, input.ContentType)
	if err != nil {
		return nil, fmt.Errorf("failed to create message: %w", err)
	}

	// Add attachments
	for _, att := range input.Attachments {
		if err := msg.AddAttachment(att); err != nil {
			return nil, fmt.Errorf("failed to add attachment: %w", err)
		}
	}

	// Save the message (this also updates conversation metadata)
	if err := s.messageRepo.Create(ctx, msg); err != nil {
		return nil, fmt.Errorf("failed to save message: %w", err)
	}

	// Publish domain events with timeout to prevent blocking
	if s.eventBus != nil {
		eventCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		for _, event := range msg.GetEvents() {
			if err := s.eventBus.Publish(eventCtx, event); err != nil {
				// Log error but don't fail - events can be retried later
			}
		}
	}
	msg.ClearEvents()

	return msg, nil
}

// GetMessages retrieves messages for a conversation with pagination
func (s *ConversationService) GetMessages(ctx context.Context, conversationID, tenantID sharedDomain.ID, pagination domain.Pagination) ([]domain.Message, int64, error) {
	// Verify conversation exists
	_, err := s.conversationRepo.GetByID(ctx, conversationID, tenantID)
	if err != nil {
		return nil, 0, fmt.Errorf("conversation not found: %w", err)
	}

	messages, total, err := s.messageRepo.GetByConversation(ctx, conversationID, pagination)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get messages: %w", err)
	}

	return messages, total, nil
}

// MarkMessagesAsRead marks messages as read for a user
func (s *ConversationService) MarkMessagesAsRead(ctx context.Context, conversationID, userID, tenantID sharedDomain.ID) error {
	// Verify conversation exists
	_, err := s.conversationRepo.GetByID(ctx, conversationID, tenantID)
	if err != nil {
		return fmt.Errorf("conversation not found: %w", err)
	}

	// Get the latest message to mark up to
	latestMsg, err := s.messageRepo.GetLatestMessage(ctx, conversationID)
	if err != nil {
		return fmt.Errorf("failed to get latest message: %w", err)
	}
	if latestMsg == nil {
		return nil // No messages to mark as read
	}

	// Mark messages as read
	if err := s.messageRepo.MarkAsRead(ctx, conversationID, userID, latestMsg.ID); err != nil {
		return fmt.Errorf("failed to mark as read: %w", err)
	}

	// Update participant's last read time
	participant, err := s.conversationRepo.GetParticipant(ctx, conversationID, userID)
	if err != nil {
		return fmt.Errorf("user is not a participant: %w", err)
	}

	now := time.Now()
	participant.LastReadAt = &now
	participant.UnreadCount = 0
	if err := s.conversationRepo.UpdateParticipant(ctx, participant); err != nil {
		return fmt.Errorf("failed to update participant: %w", err)
	}

	// Publish read event
	if s.eventBus != nil {
		msgCount, _ := s.messageRepo.CountByConversation(ctx, conversationID)
		event := domain.NewMessageReadEvent(conversationID, tenantID, userID, int(msgCount))
		if err := s.eventBus.Publish(ctx, event); err != nil {
			// Log error but don't fail
		}
	}

	return nil
}

// GetUnreadCounts returns unread message counts per conversation for a user
func (s *ConversationService) GetUnreadCounts(ctx context.Context, userID, tenantID sharedDomain.ID) (map[sharedDomain.ID]int, error) {
	counts, err := s.messageRepo.GetUnreadCounts(ctx, userID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get unread counts: %w", err)
	}
	return counts, nil
}

// AddParticipant adds a participant to a conversation
func (s *ConversationService) AddParticipant(ctx context.Context, conversationID, tenantID, userID sharedDomain.ID, participantType domain.ParticipantType, addedBy sharedDomain.ID) error {
	// Verify conversation exists
	_, err := s.conversationRepo.GetByID(ctx, conversationID, tenantID)
	if err != nil {
		return fmt.Errorf("conversation not found: %w", err)
	}

	// Check if adder has permission
	adder, err := s.conversationRepo.GetParticipant(ctx, conversationID, addedBy)
	if err != nil {
		return fmt.Errorf("adder is not a participant: %w", err)
	}
	if adder.Role != domain.ParticipantRoleAdmin {
		return sharedDomain.NewDomainError("permission_denied", "Only admins can add participants")
	}

	// Check if user is already a participant
	existing, err := s.conversationRepo.GetParticipant(ctx, conversationID, userID)
	if err == nil && existing != nil && existing.LeftAt == nil {
		return sharedDomain.NewDomainError("already_participant", "User is already a participant")
	}

	// Create new participant
	participant, err := domain.NewParticipant(conversationID, userID, participantType, domain.ParticipantRoleMember)
	if err != nil {
		return fmt.Errorf("failed to create participant: %w", err)
	}
	if err := s.conversationRepo.AddParticipant(ctx, participant); err != nil {
		return fmt.Errorf("failed to add participant: %w", err)
	}

	return nil
}

// RemoveParticipant removes a participant from a conversation
func (s *ConversationService) RemoveParticipant(ctx context.Context, conversationID, tenantID, userID, removedBy sharedDomain.ID) error {
	// Verify conversation exists
	_, err := s.conversationRepo.GetByID(ctx, conversationID, tenantID)
	if err != nil {
		return fmt.Errorf("conversation not found: %w", err)
	}

	// Check if remover has permission (admin or self)
	if userID != removedBy {
		remover, err := s.conversationRepo.GetParticipant(ctx, conversationID, removedBy)
		if err != nil {
			return fmt.Errorf("remover is not a participant: %w", err)
		}
		if remover.Role != domain.ParticipantRoleAdmin {
			return sharedDomain.NewDomainError("permission_denied", "Only admins can remove other participants")
		}
	}

	// Remove participant
	if err := s.conversationRepo.RemoveParticipant(ctx, conversationID, userID); err != nil {
		return fmt.Errorf("failed to remove participant: %w", err)
	}

	return nil
}

// MuteConversation mutes notifications for a conversation
func (s *ConversationService) MuteConversation(ctx context.Context, conversationID, userID sharedDomain.ID) error {
	participant, err := s.conversationRepo.GetParticipant(ctx, conversationID, userID)
	if err != nil {
		return fmt.Errorf("user is not a participant: %w", err)
	}

	participant.Mute()
	if err := s.conversationRepo.UpdateParticipant(ctx, participant); err != nil {
		return fmt.Errorf("failed to update participant: %w", err)
	}

	return nil
}

// UnmuteConversation unmutes notifications for a conversation
func (s *ConversationService) UnmuteConversation(ctx context.Context, conversationID, userID sharedDomain.ID) error {
	participant, err := s.conversationRepo.GetParticipant(ctx, conversationID, userID)
	if err != nil {
		return fmt.Errorf("user is not a participant: %w", err)
	}

	participant.Unmute()
	if err := s.conversationRepo.UpdateParticipant(ctx, participant); err != nil {
		return fmt.Errorf("failed to update participant: %w", err)
	}

	return nil
}

// DeleteMessage soft-deletes a message
func (s *ConversationService) DeleteMessage(ctx context.Context, messageID, userID, tenantID sharedDomain.ID) error {
	msg, err := s.messageRepo.GetByID(ctx, messageID)
	if err != nil {
		return fmt.Errorf("message not found: %w", err)
	}

	// Verify conversation exists and user has access
	_, err = s.conversationRepo.GetByID(ctx, msg.ConversationID, tenantID)
	if err != nil {
		return fmt.Errorf("conversation not found: %w", err)
	}

	// Check if user can delete (sender or admin)
	if msg.SenderID != nil && *msg.SenderID != userID {
		participant, err := s.conversationRepo.GetParticipant(ctx, msg.ConversationID, userID)
		if err != nil || participant.Role != domain.ParticipantRoleAdmin {
			return sharedDomain.NewDomainError("permission_denied", "Only message sender or admin can delete")
		}
	}

	msg.Delete()
	if err := s.messageRepo.Update(ctx, msg); err != nil {
		return fmt.Errorf("failed to delete message: %w", err)
	}

	// Publish delete event
	if s.eventBus != nil {
		for _, event := range msg.GetEvents() {
			if err := s.eventBus.Publish(ctx, event); err != nil {
				// Log error but don't fail
			}
		}
	}
	msg.ClearEvents()

	return nil
}

// GetConversationsByContext retrieves conversations related to a specific context
func (s *ConversationService) GetConversationsByContext(ctx context.Context, tenantID sharedDomain.ID, contextType string, contextID sharedDomain.ID) ([]domain.Conversation, error) {
	conversations, err := s.conversationRepo.GetByContext(ctx, tenantID, contextType, contextID)
	if err != nil {
		return nil, fmt.Errorf("failed to get conversations by context: %w", err)
	}
	return conversations, nil
}
