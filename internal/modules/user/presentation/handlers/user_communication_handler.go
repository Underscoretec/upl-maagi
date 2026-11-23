package handlers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	
	"maagi/internal/modules/user/application/interfaces"
	"maagi/internal/modules/user/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// UserCommunicationHandler handles HTTP requests for user communications
type UserCommunicationHandler struct {
	communicationService interfaces.UserCommunicationServiceInterface
}

// NewUserCommunicationHandler creates a new user communication handler
func NewUserCommunicationHandler(communicationService interfaces.UserCommunicationServiceInterface) *UserCommunicationHandler {
	return &UserCommunicationHandler{
		communicationService: communicationService,
	}
}

// TrackCommunication handles POST /api/v1/users/:id/communications
func (h *UserCommunicationHandler) TrackCommunication(c *gin.Context) {
	userID, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err)
		return
	}
	
	tenantID, _ := c.Get("tenant_id")
	
	var req TrackCommunicationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}
	
	communication, err := h.communicationService.TrackCommunication(
		c.Request.Context(),
		userID, tenantID.(sharedDomain.ID),
		req.Type, req.Channel, req.Direction,
		req.ToAddress, "", req.Subject, req.Content,
	)
	if err != nil {
			presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to track communication", err)
		return
	}
	
	presentation.SendSuccessResponse(c, http.StatusCreated, "Communication tracked successfully", communication)
}

// GetUserCommunications handles GET /api/v1/users/:id/communications
func (h *UserCommunicationHandler) GetUserCommunications(c *gin.Context) {
	userID, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err)
		return
	}
	
	tenantID, _ := c.Get("tenant_id")
	
	// Parse pagination and filter parameters
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	
	filters := domain.CommunicationFilters{}
	
	if channel := c.Query("channel"); channel != "" {
		channelEnum := domain.Channel(channel)
		filters.Channel = &channelEnum
	}
	
	if status := c.Query("status"); status != "" {
		statusEnum := domain.MessageStatus(status)
		filters.Status = &statusEnum
	}
	
	if commType := c.Query("type"); commType != "" {
		typeEnum := domain.CommunicationType(commType)
		filters.Type = &typeEnum
	}
	
	communications, err := h.communicationService.GetUserCommunications(
		c.Request.Context(),
		userID, tenantID.(sharedDomain.ID),
		filters, limit, offset,
	)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get user communications", err)
		return
	}
	
	presentation.SendSuccessResponse(c, http.StatusOK, "Communications retrieved successfully", communications)
}

// MarkAsSent handles PUT /api/v1/communications/:id/sent
func (h *UserCommunicationHandler) MarkAsSent(c *gin.Context) {
	communicationID, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid communication ID", err)
		return
	}
	
	tenantID, _ := c.Get("tenant_id")
	
	var req MarkAsSentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}
	
	err = h.communicationService.MarkAsSent(
		c.Request.Context(),
		communicationID, tenantID.(sharedDomain.ID),
		req.ExternalID,
	)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to mark communication as sent", err)
		return
	}
	
	presentation.SendSuccessResponse(c, http.StatusOK, "Communication marked as sent", nil)
}

// MarkAsDelivered handles PUT /api/v1/communications/:id/delivered
func (h *UserCommunicationHandler) MarkAsDelivered(c *gin.Context) {
	communicationID, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid communication ID", err)
		return
	}
	
	tenantID, _ := c.Get("tenant_id")
	
	err = h.communicationService.MarkAsDelivered(
		c.Request.Context(),
		[]sharedDomain.ID{communicationID}, tenantID.(sharedDomain.ID),
	)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to mark communication as delivered", err)
		return
	}
	
	presentation.SendSuccessResponse(c, http.StatusOK, "Communication marked as delivered", nil)
}

// MarkAsRead handles PUT /api/v1/communications/:id/read
func (h *UserCommunicationHandler) MarkAsRead(c *gin.Context) {
	communicationID, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid communication ID", err)
		return
	}
	
	tenantID, _ := c.Get("tenant_id")
	
	err = h.communicationService.MarkAsRead(
		c.Request.Context(),
		[]sharedDomain.ID{communicationID}, tenantID.(sharedDomain.ID),
	)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to mark communication as read", err)
		return
	}
	
	presentation.SendSuccessResponse(c, http.StatusOK, "Communication marked as read", nil)
}

// MarkAsClicked handles PUT /api/v1/communications/:id/clicked
func (h *UserCommunicationHandler) MarkAsClicked(c *gin.Context) {
	communicationID, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid communication ID", err)
		return
	}
	
	tenantID, _ := c.Get("tenant_id")
	
	err = h.communicationService.MarkAsClicked(
		c.Request.Context(),
		communicationID, tenantID.(sharedDomain.ID),
		"", // clickedURL - would come from request body in real implementation
	)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to mark communication as clicked", err)
		return
	}
	
	presentation.SendSuccessResponse(c, http.StatusOK, "Communication marked as clicked", nil)
}

// MarkAsFailed handles PUT /api/v1/communications/:id/failed
func (h *UserCommunicationHandler) MarkAsFailed(c *gin.Context) {
	communicationID, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid communication ID", err)
		return
	}
	
	tenantID, _ := c.Get("tenant_id")
	
	var req MarkAsFailedRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}
	
	err = h.communicationService.MarkAsFailed(
		c.Request.Context(),
		communicationID, tenantID.(sharedDomain.ID),
		req.FailureReason,
	)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to mark communication as failed", err)
		return
	}
	
	presentation.SendSuccessResponse(c, http.StatusOK, "Communication marked as failed", nil)
}

// MarkAsBounced handles PUT /api/v1/communications/:id/bounced
func (h *UserCommunicationHandler) MarkAsBounced(c *gin.Context) {
	communicationID, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid communication ID", err)
		return
	}
	
	tenantID, _ := c.Get("tenant_id")
	
	var req MarkAsBoucedRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}
	
	err = h.communicationService.MarkAsBounced(
		c.Request.Context(),
		communicationID, tenantID.(sharedDomain.ID),
		req.FailureReason,
	)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to mark communication as bounced", err)
		return
	}
	
	presentation.SendSuccessResponse(c, http.StatusOK, "Communication marked as bounced", nil)
}

// ScheduleRetry handles POST /api/v1/communications/:id/retry
func (h *UserCommunicationHandler) ScheduleRetry(c *gin.Context) {
	communicationID, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid communication ID", err)
		return
	}
	
	tenantID, _ := c.Get("tenant_id")
	
	var req ScheduleRetryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}
	
	retryAfter := time.Duration(req.RetryAfterMinutes) * time.Minute
	
	err = h.communicationService.ScheduleRetry(
		c.Request.Context(),
		communicationID, tenantID.(sharedDomain.ID),
		retryAfter,
	)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to schedule retry", err)
		return
	}
	
	presentation.SendSuccessResponse(c, http.StatusOK, "Retry scheduled successfully", nil)
}

// AddAttachment handles POST /api/v1/communications/:id/attachments
func (h *UserCommunicationHandler) AddAttachment(c *gin.Context) {
	communicationID, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid communication ID", err)
		return
	}
	
	tenantID, _ := c.Get("tenant_id")
	
	var req AddAttachmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}
	
	attachment := domain.Attachment{
		FileName:    req.FileName,
		ContentType: req.ContentType,
		URL:         req.URL,
		StoragePath: req.StoragePath,
		Size:        req.Size,
	}
	
	err = h.communicationService.AddAttachment(
		c.Request.Context(),
		communicationID, tenantID.(sharedDomain.ID),
		attachment,
	)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to add attachment", err)
		return
	}
	
	presentation.SendSuccessResponse(c, http.StatusOK, "Attachment added successfully", nil)
}

// RemoveAttachment handles DELETE /api/v1/communications/:id/attachments/:attachmentId
func (h *UserCommunicationHandler) RemoveAttachment(c *gin.Context) {
	communicationID, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid communication ID", err)
		return
	}
	
	attachmentID := c.Param("attachmentId")
	tenantID, _ := c.Get("tenant_id")
	
	err = h.communicationService.RemoveAttachment(
		c.Request.Context(),
		communicationID, tenantID.(sharedDomain.ID),
		attachmentID,
	)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to remove attachment", err)
		return
	}
	
	presentation.SendSuccessResponse(c, http.StatusOK, "Attachment removed successfully", nil)
}

// AddTag handles POST /api/v1/communications/:id/tags
func (h *UserCommunicationHandler) AddTag(c *gin.Context) {
	communicationID, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid communication ID", err)
		return
	}
	
	tenantID, _ := c.Get("tenant_id")
	
	var req AddTagRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}
	
	err = h.communicationService.AddTag(
		c.Request.Context(),
		communicationID, tenantID.(sharedDomain.ID),
		req.Tag,
	)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to add tag", err)
		return
	}
	
	presentation.SendSuccessResponse(c, http.StatusOK, "Tag added successfully", nil)
}

// RemoveTag handles DELETE /api/v1/communications/:id/tags/:tag
func (h *UserCommunicationHandler) RemoveTag(c *gin.Context) {
	communicationID, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid communication ID", err)
		return
	}
	
	tag := c.Param("tag")
	tenantID, _ := c.Get("tenant_id")
	
	err = h.communicationService.RemoveTag(
		c.Request.Context(),
		communicationID, tenantID.(sharedDomain.ID),
		tag,
	)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to remove tag", err)
		return
	}
	
	presentation.SendSuccessResponse(c, http.StatusOK, "Tag removed successfully", nil)
}

// GetDeliveryMetrics handles GET /api/v1/communications/:id/metrics
func (h *UserCommunicationHandler) GetDeliveryMetrics(c *gin.Context) {
	communicationID, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid communication ID", err)
		return
	}
	
	tenantID, _ := c.Get("tenant_id")
	
	metrics, err := h.communicationService.GetDeliveryMetrics(
		c.Request.Context(),
		communicationID, tenantID.(sharedDomain.ID),
		24*time.Hour, // default time range
	)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get delivery metrics", err)
		return
	}
	
	presentation.SendSuccessResponse(c, http.StatusOK, "Metrics retrieved successfully", metrics)
}

// GetCommunicationStatistics handles GET /api/v1/users/:id/communications/stats
func (h *UserCommunicationHandler) GetCommunicationStatistics(c *gin.Context) {
	userID, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err)
		return
	}
	
	tenantID, _ := c.Get("tenant_id")
	
	period := c.DefaultQuery("period", "30d")
	
	var since time.Time
	switch period {
	case "7d":
		since = time.Now().Add(-7 * 24 * time.Hour)
	case "30d":
		since = time.Now().Add(-30 * 24 * time.Hour)
	case "90d":
		since = time.Now().Add(-90 * 24 * time.Hour)
	default:
		since = time.Now().Add(-30 * 24 * time.Hour)
	}
	
	stats, err := h.communicationService.GetCommunicationStatistics(
		c.Request.Context(),
		userID, tenantID.(sharedDomain.ID),
		time.Since(since), // duration since the given time
	)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get communication statistics", err)
		return
	}
	
	presentation.SendSuccessResponse(c, http.StatusOK, "Statistics retrieved successfully", stats)
}

// Request DTOs
type TrackCommunicationRequest struct {
	Type      domain.CommunicationType   `json:"type" binding:"required"`
	Channel   domain.Channel             `json:"channel" binding:"required"`
	Direction domain.Direction           `json:"direction" binding:"required"`
	ToAddress string                     `json:"to_address" binding:"required"`
	Subject   string                     `json:"subject"`
	Content   string                     `json:"content" binding:"required"`
	Template  string                     `json:"template"`
	Variables map[string]interface{}     `json:"variables"`
	Priority  domain.Priority            `json:"priority"`
	Tags      []string                   `json:"tags"`
	Metadata  map[string]interface{}     `json:"metadata"`
}

type MarkAsSentRequest struct {
	ExternalID string `json:"external_id"`
}

type MarkAsFailedRequest struct {
	FailureReason string `json:"failure_reason" binding:"required"`
}

type MarkAsBoucedRequest struct {
	FailureReason string `json:"failure_reason" binding:"required"`
}

type ScheduleRetryRequest struct {
	RetryAfterMinutes int `json:"retry_after_minutes" binding:"required"`
}

type AddAttachmentRequest struct {
	FileName    string `json:"file_name" binding:"required"`
	ContentType string `json:"content_type" binding:"required"`
	URL         string `json:"url" binding:"required"`
	StoragePath string `json:"storage_path"`
	Size        int64  `json:"size" binding:"required"`
}

type AddTagRequest struct {
	Tag string `json:"tag" binding:"required"`
}