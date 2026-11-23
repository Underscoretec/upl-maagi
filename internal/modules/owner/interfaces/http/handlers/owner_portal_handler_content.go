package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	ownerServices "maagi/internal/modules/owner/application/services"
	ownerDomain "maagi/internal/modules/owner/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// GetMyDocuments retrieves legal documents for the authenticated owner
// GET /api/v1/owners/me/documents
func (h *OwnerPortalHandler) GetMyDocuments(c *gin.Context) {
	ownerID, tenantID, err := h.getOwnerIDFromUserContext(c)
	if err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			presentation.SendErrorResponseWithCode(c, http.StatusNotFound, string(domainErr.Type), domainErr.Message, nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Owner not found in context", nil)
		return
	}

	// Parse pagination and filter parameters (accept both page_size and limit)
	pageSize := parseIntQuery(c, "page_size", 0)
	if pageSize == 0 {
		pageSize = parseIntQuery(c, "limit", 20)
	}
	if pageSize > 100 {
		pageSize = 100
	}
	filters := ownerDomain.LegalDocumentFilters{
		Page:      parseIntQuery(c, "page", 1),
		Limit:     pageSize,
		SortBy:    c.DefaultQuery("sort_by", "uploaded_at"),
		SortOrder: c.DefaultQuery("sort_order", "desc"),
	}

	// Optional filters
	if propertyIDStr := c.Query("property_id"); propertyIDStr != "" {
		propertyID, err := sharedDomain.ParseID(propertyIDStr)
		if err == nil {
			filters.PropertyID = &propertyID
		}
	}

	if documentType := c.Query("document_type"); documentType != "" {
		filters.DocumentType = ownerDomain.LegalDocumentType(documentType)
	}

	// Get documents
	request := ownerServices.GetDocumentsRequest{
		OwnerID:  ownerID,
		TenantID: tenantID,
		Filters:  filters,
	}

	result, err := h.portalService.GetDocuments(c.Request.Context(), request)
	if err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, string(domainErr.Type), domainErr.Message, nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get documents", err)
		return
	}

	presentation.SendPaginatedResponse(c, "Documents retrieved successfully", result.Documents, result.Total, result.Page, result.Limit)
}

// SearchMyDocuments searches legal documents for the authenticated owner
// GET /api/v1/owners/me/documents/search
func (h *OwnerPortalHandler) SearchMyDocuments(c *gin.Context) {
	ownerID, tenantID, err := h.getOwnerIDFromUserContext(c)
	if err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			presentation.SendErrorResponseWithCode(c, http.StatusNotFound, string(domainErr.Type), domainErr.Message, nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Owner not found in context", nil)
		return
	}

	searchQuery := c.Query("q")
	if searchQuery == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Search query parameter 'q' is required", nil)
		return
	}

	documents, err := h.portalService.SearchDocuments(c.Request.Context(), ownerID, tenantID, searchQuery)
	if err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, string(domainErr.Type), domainErr.Message, nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to search documents", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Document search completed successfully", gin.H{
		"documents": documents,
		"query":     searchQuery,
		"count":     len(documents),
	})
}

// GetMyMessages retrieves messages for the authenticated owner
// GET /api/v1/owners/me/messages
func (h *OwnerPortalHandler) GetMyMessages(c *gin.Context) {
	ownerID, tenantID, err := h.getOwnerIDFromUserContext(c)
	if err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			presentation.SendErrorResponseWithCode(c, http.StatusNotFound, string(domainErr.Type), domainErr.Message, nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Owner not found in context", nil)
		return
	}

	// Parse pagination and filter parameters (accept both page_size and limit)
	msgPageSize := parseIntQuery(c, "page_size", 0)
	if msgPageSize == 0 {
		msgPageSize = parseIntQuery(c, "limit", 20)
	}
	if msgPageSize > 100 {
		msgPageSize = 100
	}
	filters := ownerDomain.MessageFilters{
		Page:      parseIntQuery(c, "page", 1),
		Limit:     msgPageSize,
		SortBy:    c.DefaultQuery("sort_by", "created_at"),
		SortOrder: c.DefaultQuery("sort_order", "desc"),
	}

	// Optional filters
	if senderType := c.Query("sender_type"); senderType != "" {
		filters.SenderType = ownerDomain.MessageParticipantType(senderType)
	}

	if unreadStr := c.Query("unread"); unreadStr != "" {
		unread := unreadStr == "true"
		filters.Unread = &unread
	}

	if propertyIDStr := c.Query("property_id"); propertyIDStr != "" {
		propertyID, err := sharedDomain.ParseID(propertyIDStr)
		if err == nil {
			filters.PropertyID = &propertyID
		}
	}

	// Get messages
	request := ownerServices.GetMessagesRequest{
		OwnerID:  ownerID,
		TenantID: tenantID,
		Filters:  filters,
	}

	result, err := h.portalService.GetMessages(c.Request.Context(), request)
	if err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, string(domainErr.Type), domainErr.Message, nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get messages", err)
		return
	}

	presentation.SendPaginatedResponse(c, "Messages retrieved successfully", result.Messages, result.Total, result.Page, result.Limit)
}

// SendMessage sends a message from the authenticated owner to the agency
// POST /api/v1/owners/me/messages
func (h *OwnerPortalHandler) SendMessage(c *gin.Context) {
	ownerID, tenantID, err := h.getOwnerIDFromUserContext(c)
	if err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			presentation.SendErrorResponseWithCode(c, http.StatusNotFound, string(domainErr.Type), domainErr.Message, nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Owner not found in context", nil)
		return
	}

	var req SendMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	// For owner portal, messages are always sent TO the agency
	// Get the agency admin user for this tenant to use as the recipient
	agencyManagerID, err := h.portalService.GetAgencyAdminForTenant(c.Request.Context(), tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to find agency recipient", err)
		return
	}

	serviceRequest := ownerServices.SendMessageRequest{
		OwnerID:        ownerID,
		SenderID:       ownerID,
		RecipientID:    agencyManagerID,
		SenderType:     ownerDomain.ParticipantTypeOwner,
		RecipientType:  ownerDomain.ParticipantTypeAgency,
		Topic:          req.Topic,
		MessageText:    req.MessageText,
		DeliveryMethod: ownerDomain.DeliveryMethodInternal,
		ParentID:       req.ParentID,
		PropertyID:     req.PropertyID,
		TenantID:       tenantID,
	}

	message, err := h.portalService.SendMessage(c.Request.Context(), serviceRequest)
	if err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, string(domainErr.Type), domainErr.Message, nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to send message", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusCreated, "Message sent successfully", message)
}

// MarkMessageAsRead marks a message as read by the authenticated owner
// PUT /api/v1/owners/me/messages/:id/read
func (h *OwnerPortalHandler) MarkMessageAsRead(c *gin.Context) {
	ownerID, tenantID, err := h.getOwnerIDFromUserContext(c)
	if err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			presentation.SendErrorResponseWithCode(c, http.StatusNotFound, string(domainErr.Type), domainErr.Message, nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Owner not found in context", nil)
		return
	}

	messageIDStr := c.Param("id")
	messageID, err := sharedDomain.ParseID(messageIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid message ID", nil)
		return
	}

	err = h.portalService.MarkMessageAsRead(c.Request.Context(), messageID, ownerID, tenantID, ownerID)
	if err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, string(domainErr.Type), domainErr.Message, nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to mark message as read", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Message marked as read successfully", nil)
}

// GetUnreadMessageCount gets the count of unread messages for the authenticated owner
// GET /api/v1/owners/me/messages/unread-count
func (h *OwnerPortalHandler) GetUnreadMessageCount(c *gin.Context) {
	ownerID, tenantID, err := h.getOwnerIDFromUserContext(c)
	if err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			presentation.SendErrorResponseWithCode(c, http.StatusNotFound, string(domainErr.Type), domainErr.Message, nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Owner not found in context", nil)
		return
	}

	count, err := h.portalService.GetUnreadMessageCount(c.Request.Context(), ownerID, tenantID)
	if err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, string(domainErr.Type), domainErr.Message, nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get unread message count", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Unread message count retrieved successfully", gin.H{
		"unread_count": count,
	})
}

// GetMessageThread retrieves all messages in a thread
// GET /api/v1/owners/me/messages/threads/:parent_id
func (h *OwnerPortalHandler) GetMessageThread(c *gin.Context) {
	ownerID, tenantID, err := h.getOwnerIDFromUserContext(c)
	if err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			presentation.SendErrorResponseWithCode(c, http.StatusNotFound, string(domainErr.Type), domainErr.Message, nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Owner not found in context", nil)
		return
	}

	parentMessageIDStr := c.Param("parent_id")
	parentMessageID, err := sharedDomain.ParseID(parentMessageIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid parent message ID", nil)
		return
	}

	messages, err := h.portalService.GetMessageThread(c.Request.Context(), parentMessageID, tenantID)
	if err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, string(domainErr.Type), domainErr.Message, nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get message thread", err)
		return
	}

	// Verify that the owner has access to this thread (at least one message should belong to them)
	hasAccess := false
	for _, msg := range messages {
		if msg.OwnerID == ownerID {
			hasAccess = true
			break
		}
	}

	if !hasAccess {
		presentation.SendErrorResponse(c, http.StatusForbidden, "You do not have access to this message thread", nil)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Message thread retrieved successfully", gin.H{
		"messages": messages,
		"count":    len(messages),
	})
}

// GetMyActivities retrieves activities for the authenticated owner
// GET /api/v1/owners/me/activities
func (h *OwnerPortalHandler) GetMyActivities(c *gin.Context) {
	ownerID, tenantID, err := h.getOwnerIDFromUserContext(c)
	if err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			presentation.SendErrorResponseWithCode(c, http.StatusNotFound, string(domainErr.Type), domainErr.Message, nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Owner not found in context", nil)
		return
	}

	// Parse pagination and filter parameters (accept both page_size and limit)
	actPageSize := parseIntQuery(c, "page_size", 0)
	if actPageSize == 0 {
		actPageSize = parseIntQuery(c, "limit", 20)
	}
	if actPageSize > 100 {
		actPageSize = 100
	}
	filters := ownerDomain.ActivityFilters{
		Page:      parseIntQuery(c, "page", 1),
		Limit:     actPageSize,
		SortBy:    c.DefaultQuery("sort_by", "created_at"),
		SortOrder: c.DefaultQuery("sort_order", "desc"),
	}

	// Optional filters
	if activityType := c.Query("activity_type"); activityType != "" {
		filters.ActivityType = ownerDomain.ActivityType(activityType)
	}

	if severity := c.Query("severity"); severity != "" {
		filters.Severity = ownerDomain.ActivitySeverity(severity)
	}

	if propertyIDStr := c.Query("property_id"); propertyIDStr != "" {
		propertyID, err := sharedDomain.ParseID(propertyIDStr)
		if err == nil {
			filters.PropertyID = &propertyID
		}
	}

	// Get activities
	request := ownerServices.GetActivitiesRequest{
		OwnerID:  ownerID,
		TenantID: tenantID,
		Filters:  filters,
	}

	result, err := h.portalService.GetActivities(c.Request.Context(), request)
	if err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, string(domainErr.Type), domainErr.Message, nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get activities", err)
		return
	}

	presentation.SendPaginatedResponse(c, "Activities retrieved successfully", result.Activities, result.Total, result.Page, result.Limit)
}

// GetMyRecentActivities retrieves recent activities for the authenticated owner
// GET /api/v1/owners/me/activities/recent
func (h *OwnerPortalHandler) GetMyRecentActivities(c *gin.Context) {
	ownerID, tenantID, err := h.getOwnerIDFromUserContext(c)
	if err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			presentation.SendErrorResponseWithCode(c, http.StatusNotFound, string(domainErr.Type), domainErr.Message, nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Owner not found in context", nil)
		return
	}

	limit := parseIntQuery(c, "limit", 10)

	activities, err := h.portalService.GetRecentActivities(c.Request.Context(), ownerID, tenantID, limit)
	if err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, string(domainErr.Type), domainErr.Message, nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get recent activities", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Recent activities retrieved successfully", gin.H{
		"activities": activities,
		"count":      len(activities),
	})
}

// GetMyUrgentActivities retrieves urgent activities for the authenticated owner
// GET /api/v1/owners/me/activities/urgent
func (h *OwnerPortalHandler) GetMyUrgentActivities(c *gin.Context) {
	ownerID, tenantID, err := h.getOwnerIDFromUserContext(c)
	if err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			presentation.SendErrorResponseWithCode(c, http.StatusNotFound, string(domainErr.Type), domainErr.Message, nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Owner not found in context", nil)
		return
	}

	activities, err := h.portalService.GetUrgentActivities(c.Request.Context(), ownerID, tenantID)
	if err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, string(domainErr.Type), domainErr.Message, nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get urgent activities", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Urgent activities retrieved successfully", gin.H{
		"activities": activities,
		"count":      len(activities),
	})
}
