package http

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"maagi/internal/modules/messaging/application/services"
	"maagi/internal/modules/messaging/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// ConversationHandler handles HTTP requests for conversations
type ConversationHandler struct {
	conversationService *services.ConversationService
	logger              sharedDomain.Logger
}

// NewConversationHandler creates a new conversation handler
func NewConversationHandler(
	conversationService *services.ConversationService,
	logger sharedDomain.Logger,
) *ConversationHandler {
	return &ConversationHandler{
		conversationService: conversationService,
		logger:              logger,
	}
}

// ListConversations lists conversations for the current user
// @Summary List conversations
// @Description Retrieves a paginated list of conversations for the current user
// @Tags Conversations
// @Accept json
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(20)
// @Param status query string false "Filter by status"
// @Param type query string false "Filter by type"
// @Param property_id query string false "Filter by property ID"
// @Success 200 {object} presentation.SuccessResponse{data=ListConversationsResponse}
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /api/v1/conversations [get]
func (h *ConversationHandler) ListConversations(c *gin.Context) {
	tenantID, err := extractTenantID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	userID, err := extractUserID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	var pp presentation.PaginationParams
	if err := c.ShouldBindQuery(&pp); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid pagination parameters", err)
		return
	}
	pp.Defaults()

	// Build filters
	filters := domain.ConversationFilters{
		Page:  pp.Page,
		Limit: pp.PageSize,
	}

	if status := c.Query("status"); status != "" {
		s := domain.ConversationStatus(status)
		filters.Status = &s
	}

	if convType := c.Query("type"); convType != "" {
		t := domain.ConversationType(convType)
		filters.Type = &t
	}

	if propertyID := c.Query("property_id"); propertyID != "" {
		id, err := sharedDomain.ParseID(propertyID)
		if err == nil {
			filters.PropertyID = &id
		}
	}

	// Include unclaimed support conversations for staff users
	if c.Query("include_unclaimed_support") == "true" {
		filters.IncludeUnclaimedSupport = true
	}

	conversations, total, err := h.conversationService.ListConversations(c.Request.Context(), userID, tenantID, filters)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to list conversations", err)
		return
	}

	// Convert to response DTOs
	convResponses := make([]ConversationResponse, len(conversations))
	for i, conv := range conversations {
		convResponses[i] = ToConversationResponse(&conv, nil)
	}

	presentation.SendPaginatedResponse(c, "Conversations retrieved successfully",
		convResponses, total, pp.Page, pp.PageSize)
}

// CreateConversation creates a new conversation
// @Summary Create a conversation
// @Description Creates a new conversation with the specified participants
// @Tags Conversations
// @Accept json
// @Produce json
// @Param request body CreateConversationRequest true "Conversation creation request"
// @Success 201 {object} presentation.SuccessResponse{data=ConversationResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /api/v1/conversations [post]
func (h *ConversationHandler) CreateConversation(c *gin.Context) {
	tenantID, err := extractTenantID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	userID, err := extractUserID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	var req CreateConversationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	// Validate conversation type
	convType := domain.ConversationType(req.Type)
	if !convType.IsValid() {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid conversation type", nil)
		return
	}

	// Parse optional property ID
	var propertyID *sharedDomain.ID
	if req.PropertyID != nil {
		id, err := sharedDomain.ParseID(*req.PropertyID)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid property_id", err)
			return
		}
		propertyID = &id
	}

	// Parse optional context ID
	var contextID *sharedDomain.ID
	if req.ContextID != nil {
		id, err := sharedDomain.ParseID(*req.ContextID)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid context_id", err)
			return
		}
		contextID = &id
	}

	// Parse participants (optional for support conversations)
	participants := make([]services.ParticipantInput, 0, len(req.Participants))
	for _, p := range req.Participants {
		participantUserID, err := sharedDomain.ParseID(p.UserID)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid participant user_id", err)
			return
		}

		participantType := domain.ParticipantType(p.ParticipantType)
		if !participantType.IsValid() {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid participant type", nil)
			return
		}

		role := domain.ParticipantRoleMember
		if p.Role != "" {
			role = domain.ParticipantRole(p.Role)
		}

		participants = append(participants, services.ParticipantInput{
			UserID:          participantUserID,
			ParticipantType: participantType,
			Role:            role,
		})
	}

	// Parse creator type (defaults to staff if not specified)
	var creatorType domain.ParticipantType
	if req.CreatorType != "" {
		creatorType = domain.ParticipantType(req.CreatorType)
		if !creatorType.IsValid() {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid creator type", nil)
			return
		}
	}

	input := services.StartConversationInput{
		TenantID:       tenantID,
		CreatedBy:      userID,
		CreatorType:    creatorType,
		Subject:        req.Subject,
		Type:           convType,
		PropertyID:     propertyID,
		ContextType:    req.ContextType,
		ContextID:      contextID,
		Participants:   participants,
		InitialMessage: req.InitialMessage,
	}

	conv, err := h.conversationService.StartConversation(c.Request.Context(), input)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to create conversation", err)
		return
	}

	// Get participants for response
	_, participants2, _ := h.conversationService.GetConversationWithParticipants(c.Request.Context(), conv.ID, tenantID)
	response := ToConversationResponse(conv, participants2)

	presentation.SendSuccessResponse(c, http.StatusCreated, "Conversation created successfully", response)
}

// GetConversation retrieves a conversation by ID
// @Summary Get a conversation
// @Description Retrieves a conversation by its ID including participants
// @Tags Conversations
// @Accept json
// @Produce json
// @Param id path string true "Conversation ID"
// @Success 200 {object} presentation.SuccessResponse{data=ConversationResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Router /api/v1/conversations/{id} [get]
func (h *ConversationHandler) GetConversation(c *gin.Context) {
	tenantID, err := extractTenantID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	conversationID, err := parseIDParam(c, "id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid conversation ID", err)
		return
	}

	conv, participants, err := h.conversationService.GetConversationWithParticipants(c.Request.Context(), conversationID, tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusNotFound, "Conversation not found", err)
		return
	}

	response := ToConversationResponse(conv, participants)
	presentation.SendSuccessResponse(c, http.StatusOK, "Conversation retrieved successfully", response)
}

// ArchiveConversation archives a conversation
// @Summary Archive a conversation
// @Description Archives a conversation (only admins can archive)
// @Tags Conversations
// @Accept json
// @Produce json
// @Param id path string true "Conversation ID"
// @Success 200 {object} presentation.SuccessResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 403 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Router /api/v1/conversations/{id} [delete]
func (h *ConversationHandler) ArchiveConversation(c *gin.Context) {
	tenantID, err := extractTenantID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	userID, err := extractUserID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	conversationID, err := parseIDParam(c, "id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid conversation ID", err)
		return
	}

	if err := h.conversationService.ArchiveConversation(c.Request.Context(), conversationID, tenantID, userID); err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			if domainErr.Type == "permission_denied" {
				presentation.SendErrorResponse(c, http.StatusForbidden, domainErr.Message, err)
				return
			}
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to archive conversation", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Conversation archived successfully", nil)
}

// ListMessages lists messages in a conversation
// @Summary List messages
// @Description Retrieves a paginated list of messages in a conversation
// @Tags Messages
// @Accept json
// @Produce json
// @Param id path string true "Conversation ID"
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(20)
// @Success 200 {object} presentation.SuccessResponse{data=ListMessagesResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Router /api/v1/conversations/{id}/messages [get]
func (h *ConversationHandler) ListMessages(c *gin.Context) {
	tenantID, err := extractTenantID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	conversationID, err := parseIDParam(c, "id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid conversation ID", err)
		return
	}

	var pp presentation.PaginationParams
	if err := c.ShouldBindQuery(&pp); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid pagination parameters", err)
		return
	}
	pp.Defaults()

	pagination := domain.Pagination{
		Page:  pp.Page,
		Limit: pp.PageSize,
	}

	messages, total, err := h.conversationService.GetMessages(c.Request.Context(), conversationID, tenantID, pagination)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusNotFound, "Conversation not found", err)
		return
	}

	// Convert to response DTOs
	msgResponses := make([]MessageResponse, len(messages))
	for i, msg := range messages {
		msgResponses[i] = ToMessageResponse(&msg)
	}

	presentation.SendPaginatedResponse(c, "Messages retrieved successfully",
		msgResponses, total, pp.Page, pp.PageSize)
}

// SendMessage sends a message in a conversation
// @Summary Send a message
// @Description Sends a new message in a conversation
// @Tags Messages
// @Accept json
// @Produce json
// @Param id path string true "Conversation ID"
// @Param request body SendMessageRequest true "Message request"
// @Success 201 {object} presentation.SuccessResponse{data=MessageResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 403 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Router /api/v1/conversations/{id}/messages [post]
func (h *ConversationHandler) SendMessage(c *gin.Context) {
	tenantID, err := extractTenantID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	userID, err := extractUserID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	conversationID, err := parseIDParam(c, "id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid conversation ID", err)
		return
	}

	var req SendMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	// Set default content type
	contentType := domain.ContentTypeText
	if req.ContentType != "" {
		contentType = domain.ContentType(req.ContentType)
	}

	// Convert attachments
	attachments := make([]domain.Attachment, len(req.Attachments))
	for i, att := range req.Attachments {
		attachments[i] = domain.Attachment{
			ID:          att.ID,
			Filename:    att.Filename,
			ContentType: att.ContentType,
			Size:        att.Size,
			URL:         att.URL,
		}
	}

	input := services.SendMessageInput{
		ConversationID: conversationID,
		SenderID:       userID,
		TenantID:       tenantID,
		Content:        req.Content,
		ContentType:    contentType,
		Attachments:    attachments,
	}

	msg, err := h.conversationService.SendMessage(c.Request.Context(), input)
	if err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			switch domainErr.Type {
			case "conversation_not_active", "participant_left":
				presentation.SendErrorResponse(c, http.StatusForbidden, domainErr.Message, err)
				return
			}
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to send message", err)
		return
	}

	response := ToMessageResponse(msg)
	presentation.SendSuccessResponse(c, http.StatusCreated, "Message sent successfully", response)
}

// MarkMessagesAsRead marks messages as read
// @Summary Mark messages as read
// @Description Marks all messages in a conversation as read for the current user
// @Tags Messages
// @Accept json
// @Produce json
// @Param id path string true "Conversation ID"
// @Success 200 {object} presentation.SuccessResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Router /api/v1/conversations/{id}/read [put]
func (h *ConversationHandler) MarkMessagesAsRead(c *gin.Context) {
	tenantID, err := extractTenantID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	userID, err := extractUserID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	conversationID, err := parseIDParam(c, "id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid conversation ID", err)
		return
	}

	if err := h.conversationService.MarkMessagesAsRead(c.Request.Context(), conversationID, userID, tenantID); err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to mark messages as read", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Messages marked as read", nil)
}

// GetUnreadCounts gets unread message counts
// @Summary Get unread counts
// @Description Gets unread message counts per conversation for the current user
// @Tags Messages
// @Accept json
// @Produce json
// @Success 200 {object} presentation.SuccessResponse{data=UnreadCountsResponse}
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /api/v1/conversations/unread-counts [get]
func (h *ConversationHandler) GetUnreadCounts(c *gin.Context) {
	tenantID, err := extractTenantID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	userID, err := extractUserID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	counts, err := h.conversationService.GetUnreadCounts(c.Request.Context(), userID, tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get unread counts", err)
		return
	}

	// Convert to string keys
	countResponse := make(map[string]int)
	for id, count := range counts {
		countResponse[id.String()] = count
	}

	response := UnreadCountsResponse{Counts: countResponse}
	presentation.SendSuccessResponse(c, http.StatusOK, "Unread counts retrieved successfully", response)
}

// AddParticipant adds a participant to a conversation
// @Summary Add participant
// @Description Adds a new participant to a conversation (admin only)
// @Tags Conversations
// @Accept json
// @Produce json
// @Param id path string true "Conversation ID"
// @Param request body AddParticipantRequest true "Participant request"
// @Success 200 {object} presentation.SuccessResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 403 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Router /api/v1/conversations/{id}/participants [post]
func (h *ConversationHandler) AddParticipant(c *gin.Context) {
	tenantID, err := extractTenantID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	addedBy, err := extractUserID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	conversationID, err := parseIDParam(c, "id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid conversation ID", err)
		return
	}

	var req AddParticipantRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	userID, err := sharedDomain.ParseID(req.UserID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user_id", err)
		return
	}

	participantType := domain.ParticipantType(req.ParticipantType)
	if !participantType.IsValid() {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid participant type", nil)
		return
	}

	if err := h.conversationService.AddParticipant(c.Request.Context(), conversationID, tenantID, userID, participantType, addedBy); err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			switch domainErr.Type {
			case "permission_denied":
				presentation.SendErrorResponse(c, http.StatusForbidden, domainErr.Message, err)
				return
			case "already_participant":
				presentation.SendErrorResponse(c, http.StatusConflict, domainErr.Message, err)
				return
			}
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to add participant", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Participant added successfully", nil)
}

// RemoveParticipant removes a participant from a conversation
// @Summary Remove participant
// @Description Removes a participant from a conversation (admin or self)
// @Tags Conversations
// @Accept json
// @Produce json
// @Param id path string true "Conversation ID"
// @Param user_id path string true "User ID to remove"
// @Success 200 {object} presentation.SuccessResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 403 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Router /api/v1/conversations/{id}/participants/{user_id} [delete]
func (h *ConversationHandler) RemoveParticipant(c *gin.Context) {
	tenantID, err := extractTenantID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	removedBy, err := extractUserID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	conversationID, err := parseIDParam(c, "id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid conversation ID", err)
		return
	}

	userID, err := parseIDParam(c, "user_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err)
		return
	}

	if err := h.conversationService.RemoveParticipant(c.Request.Context(), conversationID, tenantID, userID, removedBy); err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok && domainErr.Type == "permission_denied" {
			presentation.SendErrorResponse(c, http.StatusForbidden, domainErr.Message, err)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to remove participant", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Participant removed successfully", nil)
}

// MuteConversation mutes a conversation for the current user
// @Summary Mute conversation
// @Description Mutes notifications for a conversation
// @Tags Conversations
// @Accept json
// @Produce json
// @Param id path string true "Conversation ID"
// @Success 200 {object} presentation.SuccessResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Router /api/v1/conversations/{id}/mute [put]
func (h *ConversationHandler) MuteConversation(c *gin.Context) {
	userID, err := extractUserID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	conversationID, err := parseIDParam(c, "id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid conversation ID", err)
		return
	}

	if err := h.conversationService.MuteConversation(c.Request.Context(), conversationID, userID); err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to mute conversation", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Conversation muted", nil)
}

// UnmuteConversation unmutes a conversation for the current user
// @Summary Unmute conversation
// @Description Unmutes notifications for a conversation
// @Tags Conversations
// @Accept json
// @Produce json
// @Param id path string true "Conversation ID"
// @Success 200 {object} presentation.SuccessResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Router /api/v1/conversations/{id}/unmute [put]
func (h *ConversationHandler) UnmuteConversation(c *gin.Context) {
	userID, err := extractUserID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	conversationID, err := parseIDParam(c, "id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid conversation ID", err)
		return
	}

	if err := h.conversationService.UnmuteConversation(c.Request.Context(), conversationID, userID); err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to unmute conversation", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Conversation unmuted", nil)
}
