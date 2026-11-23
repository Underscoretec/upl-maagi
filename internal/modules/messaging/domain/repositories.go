package domain

import (
	"context"

	"maagi/internal/shared/domain"
)

// ConversationRepository defines the interface for conversation persistence
type ConversationRepository interface {
	// Create creates a new conversation
	Create(ctx context.Context, conv *Conversation) error

	// GetByID retrieves a conversation by ID
	GetByID(ctx context.Context, id, tenantID domain.ID) (*Conversation, error)

	// GetByUser retrieves conversations for a user
	GetByUser(ctx context.Context, userID, tenantID domain.ID, filters ConversationFilters) ([]Conversation, int64, error)

	// Update updates an existing conversation
	Update(ctx context.Context, conv *Conversation) error

	// Delete soft-deletes a conversation
	Delete(ctx context.Context, id, tenantID domain.ID) error

	// AddParticipant adds a participant to a conversation
	AddParticipant(ctx context.Context, participant *Participant) error

	// RemoveParticipant removes a participant from a conversation
	RemoveParticipant(ctx context.Context, conversationID, userID domain.ID) error

	// GetParticipants retrieves all participants of a conversation
	GetParticipants(ctx context.Context, conversationID domain.ID) ([]Participant, error)

	// GetParticipant retrieves a specific participant
	GetParticipant(ctx context.Context, conversationID, userID domain.ID) (*Participant, error)

	// UpdateParticipant updates a participant
	UpdateParticipant(ctx context.Context, participant *Participant) error

	// GetByContext retrieves conversations by context (e.g., maintenance request, lease)
	GetByContext(ctx context.Context, tenantID domain.ID, contextType string, contextID domain.ID) ([]Conversation, error)

	// GetByProperty retrieves conversations for a property
	GetByProperty(ctx context.Context, tenantID, propertyID domain.ID, filters ConversationFilters) ([]Conversation, int64, error)
}

// MessageRepository defines the interface for message persistence
type MessageRepository interface {
	// Create creates a new message
	Create(ctx context.Context, msg *Message) error

	// GetByID retrieves a message by ID
	GetByID(ctx context.Context, id domain.ID) (*Message, error)

	// GetByConversation retrieves messages for a conversation with pagination
	GetByConversation(ctx context.Context, conversationID domain.ID, pagination Pagination) ([]Message, int64, error)

	// Update updates a message
	Update(ctx context.Context, msg *Message) error

	// Delete soft-deletes a message
	Delete(ctx context.Context, id domain.ID) error

	// MarkAsRead marks messages as read up to a specific message
	MarkAsRead(ctx context.Context, conversationID, userID, upToMessageID domain.ID) error

	// GetUnreadCounts returns unread message counts per conversation for a user
	GetUnreadCounts(ctx context.Context, userID, tenantID domain.ID) (map[domain.ID]int, error)

	// GetLatestMessage retrieves the latest message in a conversation
	GetLatestMessage(ctx context.Context, conversationID domain.ID) (*Message, error)

	// CountByConversation counts messages in a conversation
	CountByConversation(ctx context.Context, conversationID domain.ID) (int64, error)
}

// AnnouncementRepository defines the interface for announcement persistence
type AnnouncementRepository interface {
	// Create creates a new announcement
	Create(ctx context.Context, ann *Announcement) error

	// GetByID retrieves an announcement by ID
	GetByID(ctx context.Context, id, tenantID domain.ID) (*Announcement, error)

	// List retrieves announcements with filters
	List(ctx context.Context, tenantID domain.ID, filters AnnouncementFilters) ([]Announcement, int64, error)

	// Update updates an announcement
	Update(ctx context.Context, ann *Announcement) error

	// Delete soft-deletes an announcement
	Delete(ctx context.Context, id, tenantID domain.ID) error

	// GetScheduledForPublishing retrieves announcements ready to be published
	GetScheduledForPublishing(ctx context.Context) ([]Announcement, error)

	// GetExpiredPublished retrieves published announcements that have expired
	GetExpiredPublished(ctx context.Context) ([]Announcement, error)

	// AddAcknowledgment adds an acknowledgment to an announcement
	AddAcknowledgment(ctx context.Context, ack *Acknowledgment) error

	// GetAcknowledgment retrieves a specific acknowledgment
	GetAcknowledgment(ctx context.Context, announcementID, userID domain.ID) (*Acknowledgment, error)

	// GetAcknowledgments retrieves all acknowledgments for an announcement
	GetAcknowledgments(ctx context.Context, announcementID domain.ID) ([]Acknowledgment, error)

	// HasUserAcknowledged checks if a user has acknowledged an announcement
	HasUserAcknowledged(ctx context.Context, announcementID, userID domain.ID) (bool, error)

	// GetForUser retrieves published announcements for a user
	GetForUser(ctx context.Context, userID, tenantID domain.ID, filters AnnouncementFilters) ([]Announcement, int64, error)
}

// TemplateRepository defines the interface for template persistence
type TemplateRepository interface {
	// Create creates a new template
	Create(ctx context.Context, tpl *Template) error

	// GetByID retrieves a template by ID
	GetByID(ctx context.Context, id, tenantID domain.ID) (*Template, error)

	// GetBySlug retrieves a template by slug
	GetBySlug(ctx context.Context, slug string, tenantID domain.ID) (*Template, error)

	// List retrieves templates with filters
	List(ctx context.Context, tenantID domain.ID, filters TemplateFilters) ([]Template, int64, error)

	// Update updates a template
	Update(ctx context.Context, tpl *Template) error

	// Delete soft-deletes a template
	Delete(ctx context.Context, id, tenantID domain.ID) error

	// IncrementUsage increments the usage count for a template
	IncrementUsage(ctx context.Context, id domain.ID) error

	// GetByCategory retrieves templates by category
	GetByCategory(ctx context.Context, tenantID domain.ID, category TemplateCategory) ([]Template, error)

	// GetActive retrieves all active templates
	GetActive(ctx context.Context, tenantID domain.ID) ([]Template, error)

	// SlugExists checks if a slug already exists for the tenant
	SlugExists(ctx context.Context, slug string, tenantID domain.ID, excludeID *domain.ID) (bool, error)
}
