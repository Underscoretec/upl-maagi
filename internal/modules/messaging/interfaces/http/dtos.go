package http

import (
	"time"

	"maagi/internal/modules/messaging/domain"
)

// ============================================================================
// Common DTOs
// ============================================================================

// PaginationRequest represents pagination parameters
type PaginationRequest struct {
	Page     int `form:"page" json:"page"`
	PageSize int `form:"page_size" json:"page_size"`
}

// PaginationResponse represents pagination metadata in responses
type PaginationResponse struct {
	Page       int   `json:"page"`
	PageSize   int   `json:"page_size"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"total_pages"`
}

// ============================================================================
// Conversation DTOs
// ============================================================================

// CreateConversationRequest represents the request to create a conversation
type CreateConversationRequest struct {
	Subject        string                     `json:"subject" binding:"required"`
	Type           string                     `json:"type" binding:"required"`
	PropertyID     *string                    `json:"property_id,omitempty"`
	ContextType    string                     `json:"context_type,omitempty"`
	ContextID      *string                    `json:"context_id,omitempty"`
	CreatorType    string                     `json:"creator_type,omitempty"` // Optional: renter, owner, staff (defaults to staff)
	Participants   []CreateParticipantRequest `json:"participants,omitempty"` // Optional for support conversations
	InitialMessage string                     `json:"initial_message,omitempty"` // Optional first message content
}

// CreateParticipantRequest represents a participant in a create request
type CreateParticipantRequest struct {
	UserID          string `json:"user_id" binding:"required"`
	ParticipantType string `json:"participant_type" binding:"required"`
	Role            string `json:"role,omitempty"`
}

// ConversationResponse represents a conversation in responses
type ConversationResponse struct {
	ID             string                     `json:"id"`
	TenantID       string                     `json:"tenant_id"`
	Subject        string                     `json:"subject"`
	Type           string                     `json:"type"`
	Status         string                     `json:"status"`
	PropertyID     *string                    `json:"property_id,omitempty"`
	ContextType    string                     `json:"context_type,omitempty"`
	ContextID      *string                    `json:"context_id,omitempty"`
	LastMessageAt  *time.Time                 `json:"last_message_at,omitempty"`
	LastMessage    *LastMessageResponse       `json:"last_message,omitempty"`
	MessageCount   int                        `json:"message_count"`
	Participants   []ParticipantResponse      `json:"participants,omitempty"`
	CreatedBy      string                     `json:"created_by"`
	CreatedAt      time.Time                  `json:"created_at"`
	UpdatedAt      time.Time                  `json:"updated_at"`
}

// LastMessageResponse represents the last message preview in a conversation
type LastMessageResponse struct {
	ID         string    `json:"id"`
	SenderID   string    `json:"sender_id"`
	SenderName string    `json:"sender_name"`
	Content    string    `json:"content"`
	CreatedAt  time.Time `json:"created_at"`
}

// ParticipantResponse represents a participant in responses
type ParticipantResponse struct {
	ID              string     `json:"id"`
	UserID          string     `json:"user_id"`
	ParticipantType string     `json:"participant_type"`
	Role            string     `json:"role"`
	JoinedAt        time.Time  `json:"joined_at"`
	LeftAt          *time.Time `json:"left_at,omitempty"`
	IsMuted         bool       `json:"is_muted"`
	UnreadCount     int        `json:"unread_count"`
	LastReadAt      *time.Time `json:"last_read_at,omitempty"`
}

// ListConversationsRequest represents filters for listing conversations
type ListConversationsRequest struct {
	PaginationRequest
	Status      string `form:"status"`
	Type        string `form:"type"`
	PropertyID  string `form:"property_id"`
	ContextType string `form:"context_type"`
	ContextID   string `form:"context_id"`
}

// ListConversationsResponse represents the response for listing conversations
type ListConversationsResponse struct {
	Conversations []ConversationResponse `json:"conversations"`
	Pagination    PaginationResponse     `json:"pagination"`
}

// AddParticipantRequest represents the request to add a participant
type AddParticipantRequest struct {
	UserID          string `json:"user_id" binding:"required"`
	ParticipantType string `json:"participant_type" binding:"required"`
}

// ============================================================================
// Message DTOs
// ============================================================================

// SendMessageRequest represents the request to send a message
type SendMessageRequest struct {
	Content     string              `json:"content" binding:"required"`
	ContentType string              `json:"content_type,omitempty"`
	Attachments []AttachmentRequest `json:"attachments,omitempty"`
}

// AttachmentRequest represents an attachment in a request
type AttachmentRequest struct {
	ID          string `json:"id" binding:"required"`
	Filename    string `json:"filename" binding:"required"`
	ContentType string `json:"content_type" binding:"required"`
	Size        int64  `json:"size" binding:"required"`
	URL         string `json:"url" binding:"required"`
}

// MessageResponse represents a message in responses
type MessageResponse struct {
	ID             string               `json:"id"`
	ConversationID string               `json:"conversation_id"`
	SenderID       *string              `json:"sender_id,omitempty"`
	Content        string               `json:"content"`
	ContentType    string               `json:"content_type"`
	Attachments    []AttachmentResponse `json:"attachments,omitempty"`
	IsSystemMessage bool               `json:"is_system_message"`
	IsDeleted      bool                 `json:"is_deleted"`
	CreatedAt      time.Time            `json:"created_at"`
	UpdatedAt      time.Time            `json:"updated_at"`
}

// AttachmentResponse represents an attachment in responses
type AttachmentResponse struct {
	ID          string `json:"id"`
	Filename    string `json:"filename"`
	ContentType string `json:"content_type"`
	Size        int64  `json:"size"`
	URL         string `json:"url"`
}

// ListMessagesRequest represents filters for listing messages
type ListMessagesRequest struct {
	PaginationRequest
}

// ListMessagesResponse represents the response for listing messages
type ListMessagesResponse struct {
	Messages   []MessageResponse  `json:"messages"`
	Pagination PaginationResponse `json:"pagination"`
}

// UnreadCountsResponse represents unread message counts
type UnreadCountsResponse struct {
	Counts map[string]int `json:"counts"`
}

// ============================================================================
// Announcement DTOs
// ============================================================================

// CreateAnnouncementRequest represents the request to create an announcement
type CreateAnnouncementRequest struct {
	Title                  string                 `json:"title" binding:"required"`
	Content                string                 `json:"content" binding:"required"`
	Priority               string                 `json:"priority" binding:"required"`
	TargetAudience         *TargetAudienceRequest `json:"target_audience,omitempty"`
	DeliveryChannels       []string               `json:"delivery_channels,omitempty"`
	RequiresAcknowledgment bool                   `json:"requires_acknowledgment"`
	ScheduledAt            *time.Time             `json:"scheduled_at,omitempty"`
	ExpiresAt              *time.Time             `json:"expires_at,omitempty"`
}

// TargetAudienceRequest represents target audience in a request
type TargetAudienceRequest struct {
	Type        string                 `json:"type" binding:"required"`
	PropertyIDs []string               `json:"property_ids,omitempty"`
	UserIDs     []string               `json:"user_ids,omitempty"`
	Filters     map[string]interface{} `json:"filters,omitempty"`
}

// UpdateAnnouncementRequest represents the request to update an announcement
type UpdateAnnouncementRequest struct {
	Title                  *string                `json:"title,omitempty"`
	Content                *string                `json:"content,omitempty"`
	Priority               *string                `json:"priority,omitempty"`
	TargetAudience         *TargetAudienceRequest `json:"target_audience,omitempty"`
	DeliveryChannels       []string               `json:"delivery_channels,omitempty"`
	RequiresAcknowledgment *bool                  `json:"requires_acknowledgment,omitempty"`
	ExpiresAt              *time.Time             `json:"expires_at,omitempty"`
}

// PublishAnnouncementRequest represents the request to publish an announcement
type PublishAnnouncementRequest struct {
	ScheduledAt *time.Time `json:"scheduled_at,omitempty"`
}

// AcknowledgeAnnouncementRequest represents the request to acknowledge an announcement
type AcknowledgeAnnouncementRequest struct {
	Channel string `json:"channel,omitempty"`
}

// AnnouncementResponse represents an announcement in responses
type AnnouncementResponse struct {
	ID                     string                  `json:"id"`
	TenantID               string                  `json:"tenant_id"`
	Title                  string                  `json:"title"`
	Content                string                  `json:"content"`
	Priority               string                  `json:"priority"`
	Status                 string                  `json:"status"`
	TargetAudience         TargetAudienceResponse  `json:"target_audience"`
	DeliveryChannels       []string                `json:"delivery_channels"`
	RequiresAcknowledgment bool                    `json:"requires_acknowledgment"`
	Acknowledged           bool                    `json:"acknowledged"`
	ScheduledAt            *time.Time              `json:"scheduled_at,omitempty"`
	PublishedAt            *time.Time              `json:"published_at,omitempty"`
	ExpiresAt              *time.Time              `json:"expires_at,omitempty"`
	ViewCount              int                     `json:"view_count"`
	AcknowledgmentCount    int                     `json:"acknowledgment_count"`
	CreatedBy              string                  `json:"created_by"`
	CreatedAt              time.Time               `json:"created_at"`
	UpdatedAt              time.Time               `json:"updated_at"`
}

// TargetAudienceResponse represents target audience in responses
type TargetAudienceResponse struct {
	Type        string                 `json:"type"`
	PropertyIDs []string               `json:"property_ids,omitempty"`
	UserIDs     []string               `json:"user_ids,omitempty"`
	Filters     map[string]interface{} `json:"filters,omitempty"`
}

// ListAnnouncementsRequest represents filters for listing announcements
type ListAnnouncementsRequest struct {
	PaginationRequest
	Status   string `form:"status"`
	Priority string `form:"priority"`
}

// ListAnnouncementsResponse represents the response for listing announcements
type ListAnnouncementsResponse struct {
	Announcements []AnnouncementResponse `json:"announcements"`
	Pagination    PaginationResponse     `json:"pagination"`
}

// AnnouncementAnalyticsResponse represents analytics data for an announcement
type AnnouncementAnalyticsResponse struct {
	TotalViews           int     `json:"total_views"`
	TotalAcknowledgments int     `json:"total_acknowledgments"`
	AcknowledgmentRate   float64 `json:"acknowledgment_rate"`
}

// AcknowledgmentResponse represents an acknowledgment in responses
type AcknowledgmentResponse struct {
	ID             string    `json:"id"`
	AnnouncementID string    `json:"announcement_id"`
	UserID         string    `json:"user_id"`
	Channel        string    `json:"channel"`
	AcknowledgedAt time.Time `json:"acknowledged_at"`
}

// ============================================================================
// Template DTOs
// ============================================================================

// CreateTemplateRequest represents the request to create a template
type CreateTemplateRequest struct {
	Name        string                    `json:"name" binding:"required"`
	Category    string                    `json:"category" binding:"required"`
	Content     string                    `json:"content" binding:"required"`
	Subject     string                    `json:"subject,omitempty"`
	Description string                    `json:"description,omitempty"`
	ContentType string                    `json:"content_type,omitempty"`
	Tags        []string                  `json:"tags,omitempty"`
	Variables   []TemplateVariableRequest `json:"variables,omitempty"`
}

// TemplateVariableRequest represents a template variable in a request
type TemplateVariableRequest struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description,omitempty"`
	Default     string `json:"default,omitempty"`
	Required    bool   `json:"required"`
}

// UpdateTemplateRequest represents the request to update a template
type UpdateTemplateRequest struct {
	Name        *string                   `json:"name,omitempty"`
	Content     *string                   `json:"content,omitempty"`
	Subject     *string                   `json:"subject,omitempty"`
	Description *string                   `json:"description,omitempty"`
	ContentType *string                   `json:"content_type,omitempty"`
	Tags        []string                  `json:"tags,omitempty"`
	Variables   []TemplateVariableRequest `json:"variables,omitempty"`
}

// RenderTemplateRequest represents the request to render a template
type RenderTemplateRequest struct {
	Variables map[string]string `json:"variables" binding:"required"`
}

// DuplicateTemplateRequest represents the request to duplicate a template
type DuplicateTemplateRequest struct {
	NewName string `json:"new_name" binding:"required"`
}

// TemplateResponse represents a template in responses
type TemplateResponse struct {
	ID           string                     `json:"id"`
	TenantID     string                     `json:"tenant_id"`
	Name         string                     `json:"name"`
	Slug         string                     `json:"slug"`
	Category     string                     `json:"category"`
	Content      string                     `json:"content"`
	Subject      string                     `json:"subject,omitempty"`
	Description  string                     `json:"description,omitempty"`
	ContentType  string                     `json:"content_type"`
	Variables    []TemplateVariableResponse `json:"variables,omitempty"`
	Tags         []string                   `json:"tags,omitempty"`
	IsActive     bool                       `json:"is_active"`
	IsSystem     bool                       `json:"is_system"`
	UsageCount   int                        `json:"usage_count"`
	CreatedBy    string                     `json:"created_by"`
	CreatedAt    time.Time                  `json:"created_at"`
	UpdatedAt    time.Time                  `json:"updated_at"`
}

// TemplateVariableResponse represents a template variable in responses
type TemplateVariableResponse struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Default     string `json:"default,omitempty"`
	Required    bool   `json:"required"`
}

// ListTemplatesRequest represents filters for listing templates
type ListTemplatesRequest struct {
	PaginationRequest
	Category   string `form:"category"`
	ActiveOnly bool   `form:"active_only"`
	Tag        string `form:"tag"`
}

// ListTemplatesResponse represents the response for listing templates
type ListTemplatesResponse struct {
	Templates  []TemplateResponse `json:"templates"`
	Pagination PaginationResponse `json:"pagination"`
}

// RenderTemplateResponse represents the response for rendering a template
type RenderTemplateResponse struct {
	Subject string `json:"subject,omitempty"`
	Content string `json:"content"`
}

// ValidateTemplateResponse represents the response for validating template variables
type ValidateTemplateResponse struct {
	Valid            bool     `json:"valid"`
	MissingVariables []string `json:"missing_variables,omitempty"`
}

// ============================================================================
// Conversion Functions
// ============================================================================

// ToConversationResponse converts a domain Conversation to a response DTO
func ToConversationResponse(c *domain.Conversation, participants []domain.Participant) ConversationResponse {
	return ToConversationResponseWithLastMessage(c, participants, nil)
}

// ToConversationResponseWithLastMessage converts a domain Conversation to a response DTO with last message
func ToConversationResponseWithLastMessage(c *domain.Conversation, participants []domain.Participant, lastMessage *domain.Message) ConversationResponse {
	resp := ConversationResponse{
		ID:            c.ID.String(),
		TenantID:      c.TenantID.String(),
		Subject:       c.Subject,
		Type:          string(c.Type),
		Status:        string(c.Status),
		LastMessageAt: c.LastMessageAt,
		MessageCount:  c.MessageCount,
		CreatedBy:     c.CreatedBy.String(),
		CreatedAt:     c.CreatedAt,
		UpdatedAt:     c.UpdatedAt,
	}

	if c.ContextType != nil {
		resp.ContextType = *c.ContextType
	}

	if c.PropertyID != nil {
		propID := c.PropertyID.String()
		resp.PropertyID = &propID
	}

	if c.ContextID != nil {
		ctxID := c.ContextID.String()
		resp.ContextID = &ctxID
	}

	if participants != nil {
		resp.Participants = make([]ParticipantResponse, len(participants))
		for i, p := range participants {
			resp.Participants[i] = ToParticipantResponse(&p)
		}
	}

	if lastMessage != nil {
		senderID := ""
		if lastMessage.SenderID != nil {
			senderID = lastMessage.SenderID.String()
		}
		resp.LastMessage = &LastMessageResponse{
			ID:         lastMessage.ID.String(),
			SenderID:   senderID,
			SenderName: "", // SenderName is populated separately from user lookup
			Content:    lastMessage.Content,
			CreatedAt:  lastMessage.CreatedAt,
		}
	}

	return resp
}

// ToParticipantResponse converts a domain Participant to a response DTO
func ToParticipantResponse(p *domain.Participant) ParticipantResponse {
	return ParticipantResponse{
		ID:              p.ID.String(),
		UserID:          p.UserID.String(),
		ParticipantType: string(p.ParticipantType),
		Role:            string(p.Role),
		JoinedAt:        p.JoinedAt,
		LeftAt:          p.LeftAt,
		IsMuted:         p.IsMuted,
		UnreadCount:     p.UnreadCount,
		LastReadAt:      p.LastReadAt,
	}
}

// ToMessageResponse converts a domain Message to a response DTO
func ToMessageResponse(m *domain.Message) MessageResponse {
	resp := MessageResponse{
		ID:              m.ID.String(),
		ConversationID:  m.ConversationID.String(),
		Content:         m.Content,
		ContentType:     string(m.ContentType),
		IsSystemMessage: m.IsSystemMessage(),
		IsDeleted:       m.IsDeleted,
		CreatedAt:       m.CreatedAt,
		UpdatedAt:       m.UpdatedAt,
	}

	if m.SenderID != nil {
		senderID := m.SenderID.String()
		resp.SenderID = &senderID
	}

	if len(m.Attachments) > 0 {
		resp.Attachments = make([]AttachmentResponse, len(m.Attachments))
		for i, a := range m.Attachments {
			resp.Attachments[i] = AttachmentResponse{
				ID:          a.ID,
				Filename:    a.Filename,
				ContentType: a.ContentType,
				Size:        a.Size,
				URL:         a.URL,
			}
		}
	}

	return resp
}

// ToAnnouncementResponse converts a domain Announcement to a response DTO
func ToAnnouncementResponse(a *domain.Announcement) AnnouncementResponse {
	resp := AnnouncementResponse{
		ID:                     a.ID.String(),
		TenantID:               a.TenantID.String(),
		Title:                  a.Title,
		Content:                a.Content,
		Priority:               string(a.Priority),
		Status:                 string(a.Status),
		RequiresAcknowledgment: a.RequiresAcknowledgment,
		ScheduledAt:            a.ScheduledAt,
		PublishedAt:            a.PublishedAt,
		ExpiresAt:              a.ExpiresAt,
		ViewCount:              a.ViewCount,
		AcknowledgmentCount:    a.AcknowledgmentCount,
		CreatedBy:              a.CreatedBy.String(),
		CreatedAt:              a.CreatedAt,
		UpdatedAt:              a.UpdatedAt,
	}

	// Convert target audience
	resp.TargetAudience = TargetAudienceResponse{
		Type:        string(a.TargetAudience.Type),
		PropertyIDs: a.TargetAudience.PropertyIDs,
		UserIDs:     a.TargetAudience.UserIDs,
		Filters:     a.TargetAudience.Filters,
	}

	// Convert delivery channels
	resp.DeliveryChannels = make([]string, len(a.DeliveryChannels))
	for i, ch := range a.DeliveryChannels {
		resp.DeliveryChannels[i] = string(ch)
	}

	return resp
}

// ToTemplateResponse converts a domain Template to a response DTO
func ToTemplateResponse(t *domain.Template) TemplateResponse {
	resp := TemplateResponse{
		ID:          t.ID.String(),
		TenantID:    t.TenantID.String(),
		Name:        t.Name,
		Slug:        t.Slug,
		Category:    string(t.Category),
		Content:     t.Content,
		Subject:     t.Subject,
		Description: t.Description,
		ContentType: string(t.ContentType),
		Tags:        t.Tags,
		IsActive:    t.IsActive,
		IsSystem:    t.IsSystem,
		UsageCount:  t.UsageCount,
		CreatedBy:   t.CreatedBy.String(),
		CreatedAt:   t.CreatedAt,
		UpdatedAt:   t.UpdatedAt,
	}

	if len(t.Variables) > 0 {
		resp.Variables = make([]TemplateVariableResponse, len(t.Variables))
		for i, v := range t.Variables {
			resp.Variables[i] = TemplateVariableResponse{
				Name:        v.Name,
				Description: v.Description,
				Default:     v.Default,
				Required:    v.Required,
			}
		}
	}

	return resp
}

// ToAcknowledgmentResponse converts a domain Acknowledgment to a response DTO
func ToAcknowledgmentResponse(a *domain.Acknowledgment) AcknowledgmentResponse {
	return AcknowledgmentResponse{
		ID:             a.ID.String(),
		AnnouncementID: a.AnnouncementID.String(),
		UserID:         a.UserID.String(),
		Channel:        string(a.Channel),
		AcknowledgedAt: a.AcknowledgedAt,
	}
}
