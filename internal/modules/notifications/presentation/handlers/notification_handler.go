package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"maagi/internal/modules/notifications/application/services"
	"maagi/internal/modules/notifications/presentation/dto"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// NotificationHandler handles HTTP requests for notifications
type NotificationHandler struct {
	notificationService *services.NotificationService
	logger              sharedDomain.Logger
}

// NewNotificationHandler creates a new notification handler
func NewNotificationHandler(
	notificationService *services.NotificationService,
	logger sharedDomain.Logger,
) *NotificationHandler {
	return &NotificationHandler{
		notificationService: notificationService,
		logger:              logger,
	}
}

// SendNotification handles sending a single notification
// POST /api/v1/notifications
func (h *NotificationHandler) SendNotification(c *gin.Context) {
	var req dto.SendNotificationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest,
			"Invalid request format", err)
		return
	}

	// Get user and tenant from context (set by auth middleware)
	userID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized,
			"User not authenticated", nil)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized,
			"Tenant not specified", nil)
		return
	}

	// Convert to service request
	serviceReq := services.SendNotificationRequest{
		Type:           req.Type,
		Channel:        req.Channel,
		Priority:       req.Priority,
		Title:          req.Title,
		Message:        req.Message,
		RecipientID:    req.RecipientID,
		RecipientEmail: req.RecipientEmail,
		RecipientPhone: req.RecipientPhone,
		TenantID:       tenantID.(sharedDomain.ID),
		SenderID:       userID.(sharedDomain.ID),
		ContextType:    req.ContextType,
		ContextID:      req.ContextID,
		Data:           req.Data,
		TemplateID:     req.TemplateID,
		ExpiresAt:      req.ExpiresAt,
	}

	response, err := h.notificationService.SendNotification(c.Request.Context(), serviceReq)
	if err != nil {
		if h.logger != nil {
			h.logger.Error("Failed to send notification",
				sharedDomain.Field{Key: "error", Value: err.Error()},
				sharedDomain.Field{Key: "user_id", Value: userID},
				sharedDomain.Field{Key: "tenant_id", Value: tenantID})
		}

		presentation.SendErrorResponse(c, http.StatusInternalServerError,
			"Failed to send notification", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK,
		"Notification sent successfully",
		dto.FromSendNotificationResponse(response))
}

// SendBulkNotifications handles sending multiple notifications
// POST /api/v1/notifications/bulk
func (h *NotificationHandler) SendBulkNotifications(c *gin.Context) {
	var req dto.SendBulkNotificationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest,
			"Invalid request format", err)
		return
	}

	// Get user and tenant from context
	userID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized,
			"User not authenticated", nil)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized,
			"Tenant not specified", nil)
		return
	}

	// Convert to service request
	serviceReq := services.SendBulkNotificationRequest{
		Notifications: make([]services.SendNotificationRequest, 0, len(req.Notifications)),
		BatchSize:     req.BatchSize,
	}

	for _, notifReq := range req.Notifications {
		serviceNotif := services.SendNotificationRequest{
			Type:           notifReq.Type,
			Channel:        notifReq.Channel,
			Priority:       notifReq.Priority,
			Title:          notifReq.Title,
			Message:        notifReq.Message,
			RecipientID:    notifReq.RecipientID,
			RecipientEmail: notifReq.RecipientEmail,
			RecipientPhone: notifReq.RecipientPhone,
			TenantID:       tenantID.(sharedDomain.ID),
			SenderID:       userID.(sharedDomain.ID),
			ContextType:    notifReq.ContextType,
			ContextID:      notifReq.ContextID,
			Data:           notifReq.Data,
			TemplateID:     notifReq.TemplateID,
			ExpiresAt:      notifReq.ExpiresAt,
		}
		serviceReq.Notifications = append(serviceReq.Notifications, serviceNotif)
	}

	response, err := h.notificationService.SendBulkNotifications(c.Request.Context(), serviceReq)
	if err != nil {
		if h.logger != nil {
			h.logger.Error("Failed to send bulk notifications",
				sharedDomain.Field{Key: "error", Value: err.Error()},
				sharedDomain.Field{Key: "count", Value: len(req.Notifications)})
		}

		presentation.SendErrorResponse(c, http.StatusInternalServerError,
			"Failed to send bulk notifications", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK,
		"Bulk notifications processed",
		dto.FromSendBulkNotificationResponse(response))
}

// GetNotifications retrieves notifications for the current user
// GET /api/v1/notifications
func (h *NotificationHandler) GetNotifications(c *gin.Context) {
	// Get user and tenant from context
	userID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized,
			"User not authenticated", nil)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized,
			"Tenant not specified", nil)
		return
	}

	// Parse pagination and filter parameters
	var pp presentation.PaginationParams
	if err := c.ShouldBindQuery(&pp); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest,
			"Invalid pagination parameters", err)
		return
	}
	pp.Defaults()

	unreadOnly := c.DefaultQuery("unread_only", "false") == "true"

	response, err := h.notificationService.GetUserNotifications(
		c.Request.Context(),
		userID.(sharedDomain.ID),
		tenantID.(sharedDomain.ID),
		unreadOnly,
		pp.PageSize,
		pp.Offset(),
	)
	if err != nil {
		if h.logger != nil {
			h.logger.Error("Failed to get notifications",
				sharedDomain.Field{Key: "error", Value: err.Error()},
				sharedDomain.Field{Key: "user_id", Value: userID})
		}

		presentation.SendErrorResponse(c, http.StatusInternalServerError,
			"Failed to retrieve notifications", err)
		return
	}

	notifications := dto.FromGetNotificationsResponse(response)
	presentation.SendPaginatedResponse(c, "Notifications retrieved successfully",
		notifications.Notifications, response.Total, pp.Page, pp.PageSize)
}

// GetNotification retrieves a specific notification
// GET /api/v1/notifications/:id
func (h *NotificationHandler) GetNotification(c *gin.Context) {
	notificationIDStr := c.Param("id")
	notificationID, err := sharedDomain.ParseID(notificationIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest,
			"Invalid notification ID", err)
		return
	}

	// Get user and tenant from context
	userID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized,
			"User not authenticated", nil)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized,
			"Tenant not specified", nil)
		return
	}

	notification, err := h.notificationService.GetNotification(
		c.Request.Context(),
		notificationID,
		userID.(sharedDomain.ID),
		tenantID.(sharedDomain.ID),
	)
	if err != nil {
		if h.logger != nil {
			h.logger.Error("Failed to get notification",
				sharedDomain.Field{Key: "error", Value: err.Error()},
				sharedDomain.Field{Key: "notification_id", Value: notificationID})
		}

		presentation.SendErrorResponse(c, http.StatusNotFound,
			"Notification not found", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK,
		"Notification retrieved successfully",
		dto.FromNotification(notification))
}

// MarkAsRead marks a notification as read
// PUT /api/v1/notifications/:id/read
func (h *NotificationHandler) MarkAsRead(c *gin.Context) {
	notificationIDStr := c.Param("id")
	notificationID, err := sharedDomain.ParseID(notificationIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest,
			"Invalid notification ID", err)
		return
	}

	// Get user and tenant from context
	userID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized,
			"User not authenticated", nil)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized,
			"Tenant not specified", nil)
		return
	}

	err = h.notificationService.MarkAsRead(
		c.Request.Context(),
		notificationID,
		userID.(sharedDomain.ID),
		tenantID.(sharedDomain.ID),
	)
	if err != nil {
		if h.logger != nil {
			h.logger.Error("Failed to mark notification as read",
				sharedDomain.Field{Key: "error", Value: err.Error()},
				sharedDomain.Field{Key: "notification_id", Value: notificationID})
		}

		presentation.SendErrorResponse(c, http.StatusInternalServerError,
			"Failed to mark notification as read", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK,
		"Notification marked as read", nil)
}

// BulkMarkAsRead marks multiple notifications as read
// PUT /api/v1/notifications/bulk-read
func (h *NotificationHandler) BulkMarkAsRead(c *gin.Context) {
	var req dto.BulkMarkAsReadRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest,
			"Invalid request format", err)
		return
	}

	// Get user and tenant from context
	userID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized,
			"User not authenticated", nil)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized,
			"Tenant not specified", nil)
		return
	}

	// Convert string IDs to domain IDs
	notificationIDs := make([]sharedDomain.ID, 0, len(req.NotificationIDs))
	for _, idStr := range req.NotificationIDs {
		id, err := sharedDomain.ParseID(idStr)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest,
				"Invalid notification ID format", err)
			return
		}
		notificationIDs = append(notificationIDs, id)
	}

	// This would need to be implemented in the service
	// For now, mark each one individually
	successCount := 0
	for _, notificationID := range notificationIDs {
		err := h.notificationService.MarkAsRead(
			c.Request.Context(),
			notificationID,
			userID.(sharedDomain.ID),
			tenantID.(sharedDomain.ID),
		)
		if err == nil {
			successCount++
		}
	}

	presentation.SendSuccessResponse(c, http.StatusOK,
		"Bulk mark as read completed", gin.H{
			"total":      len(notificationIDs),
			"successful": successCount,
			"failed":     len(notificationIDs) - successCount,
		})
}

// GetStats retrieves notification statistics
// GET /api/v1/notifications/stats
func (h *NotificationHandler) GetStats(c *gin.Context) {
	// Get tenant from context
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized,
			"Tenant not specified", nil)
		return
	}

	// Parse date range parameters
	fromStr := c.DefaultQuery("from", time.Now().AddDate(0, 0, -30).Format("2006-01-02"))
	toStr := c.DefaultQuery("to", time.Now().Format("2006-01-02"))

	from, err := time.Parse("2006-01-02", fromStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest,
			"Invalid 'from' date format (expected YYYY-MM-DD)", err)
		return
	}

	to, err := time.Parse("2006-01-02", toStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest,
			"Invalid 'to' date format (expected YYYY-MM-DD)", err)
		return
	}

	// Adjust 'to' to end of day
	to = to.Add(23*time.Hour + 59*time.Minute + 59*time.Second)

	stats, err := h.notificationService.GetNotificationStats(
		c.Request.Context(),
		tenantID.(sharedDomain.ID),
		from,
		to,
	)
	if err != nil {
		if h.logger != nil {
			h.logger.Error("Failed to get notification stats",
				sharedDomain.Field{Key: "error", Value: err.Error()},
				sharedDomain.Field{Key: "tenant_id", Value: tenantID})
		}

		presentation.SendErrorResponse(c, http.StatusInternalServerError,
			"Failed to retrieve notification statistics", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK,
		"Notification statistics retrieved successfully",
		dto.FromNotificationStats(stats))
}

// GetUnreadCount retrieves the count of unread notifications for the current user
// GET /api/v1/notifications/unread-count
func (h *NotificationHandler) GetUnreadCount(c *gin.Context) {
	// Get user and tenant from context
	userID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized,
			"User not authenticated", nil)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized,
			"Tenant not specified", nil)
		return
	}

	// Get basic unread notifications (limit 1 to check if any exist)
	response, err := h.notificationService.GetUserNotifications(
		c.Request.Context(),
		userID.(sharedDomain.ID),
		tenantID.(sharedDomain.ID),
		true, // unread only
		1,    // limit
		0,    // offset
	)
	if err != nil {
		if h.logger != nil {
			h.logger.Error("Failed to get unread count",
				sharedDomain.Field{Key: "error", Value: err.Error()},
				sharedDomain.Field{Key: "user_id", Value: userID})
		}

		presentation.SendErrorResponse(c, http.StatusInternalServerError,
			"Failed to retrieve unread count", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK,
		"Unread count retrieved successfully", gin.H{
			"unread_count": response.UnreadCount,
		})
}

// Health check endpoint
// GET /api/v1/notifications/health
func (h *NotificationHandler) Health(c *gin.Context) {
	presentation.SendSuccessResponse(c, http.StatusOK,
		"Notification service is healthy", gin.H{
			"status":  "healthy",
			"module":  "notifications",
			"version": "1.0.0",
			"features": []string{
				"Email notifications",
				"SMS notifications",
				"In-app notifications",
				"Push notifications",
				"Bulk notifications",
				"Notification templates",
				"User preferences",
				"Delivery statistics",
			},
		})
}