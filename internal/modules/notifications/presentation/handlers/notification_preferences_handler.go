package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"maagi/internal/modules/notifications/domain"
	"maagi/internal/modules/notifications/presentation/dto"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// NotificationPreferencesHandler handles HTTP requests for notification preferences
type NotificationPreferencesHandler struct {
	preferencesRepo domain.NotificationPreferencesRepository
	logger          sharedDomain.Logger
}

// NewNotificationPreferencesHandler creates a new notification preferences handler
func NewNotificationPreferencesHandler(
	preferencesRepo domain.NotificationPreferencesRepository,
	logger sharedDomain.Logger,
) *NotificationPreferencesHandler {
	return &NotificationPreferencesHandler{
		preferencesRepo: preferencesRepo,
		logger:          logger,
	}
}

// GetPreferences retrieves notification preferences for the current user
// GET /api/v1/notifications/preferences
func (h *NotificationPreferencesHandler) GetPreferences(c *gin.Context) {
	// Get user and tenant from context
	userID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not specified", nil)
		return
	}

	// Get or create default preferences
	prefs, err := h.preferencesRepo.GetOrCreateDefault(
		c.Request.Context(),
		userID.(sharedDomain.ID),
		tenantID.(sharedDomain.ID),
	)
	if err != nil {
		if h.logger != nil {
			h.logger.Error("Failed to get notification preferences",
				sharedDomain.Field{Key: "error", Value: err.Error()},
				sharedDomain.Field{Key: "user_id", Value: userID},
				sharedDomain.Field{Key: "tenant_id", Value: tenantID})
		}

		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
				string(domainErr.Type), domainErr.Message, nil)
			return
		}
		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, string(domainErr.Type), domainErr.Message, nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve notification preferences", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Notification preferences retrieved successfully", dto.FromNotificationPreferences(prefs))
}

// UpdatePreferences updates notification preferences for the current user
// PUT /api/v1/notifications/preferences
func (h *NotificationPreferencesHandler) UpdatePreferences(c *gin.Context) {
	var req dto.UpdateNotificationPreferencesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request format", err)
		return
	}

	// Get user and tenant from context
	userID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not specified", nil)
		return
	}

	// Get existing preferences or create defaults
	prefs, err := h.preferencesRepo.GetOrCreateDefault(
		c.Request.Context(),
		userID.(sharedDomain.ID),
		tenantID.(sharedDomain.ID),
	)
	if err != nil {
		if h.logger != nil {
			h.logger.Error("Failed to get existing preferences",
				sharedDomain.Field{Key: "error", Value: err.Error()},
				sharedDomain.Field{Key: "user_id", Value: userID})
		}

		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, string(domainErr.Type), domainErr.Message, nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve existing preferences", err)
		return
	}

	// Update preferences from request
	if req.EmailEnabled != nil {
		prefs.EmailEnabled = *req.EmailEnabled
	}
	if req.SMSEnabled != nil {
		prefs.SMSEnabled = *req.SMSEnabled
	}
	if req.InAppEnabled != nil {
		prefs.InAppEnabled = *req.InAppEnabled
	}
	if req.PushEnabled != nil {
		prefs.PushEnabled = *req.PushEnabled
	}
	if req.PropertyAlerts != nil {
		prefs.PropertyAlerts = *req.PropertyAlerts
	}
	if req.ListingUpdates != nil {
		prefs.ListingUpdates = *req.ListingUpdates
	}
	if req.ViewingReminders != nil {
		prefs.ViewingReminders = *req.ViewingReminders
	}
	if req.PaymentReminders != nil {
		prefs.PaymentReminders = *req.PaymentReminders
	}
	if req.MaintenanceRequests != nil {
		prefs.MaintenanceRequests = *req.MaintenanceRequests
	}
	if req.SystemAlerts != nil {
		prefs.SystemAlerts = *req.SystemAlerts
	}
	if req.ImmediateDelivery != nil {
		prefs.ImmediateDelivery = *req.ImmediateDelivery
	}
	if req.DailyDigest != nil {
		prefs.DailyDigest = *req.DailyDigest
	}
	if req.WeeklyDigest != nil {
		prefs.WeeklyDigest = *req.WeeklyDigest
	}
	if req.QuietHoursEnabled != nil {
		prefs.QuietHoursEnabled = *req.QuietHoursEnabled
	}
	if req.QuietHoursStart != nil {
		prefs.QuietHoursStart = req.QuietHoursStart
	}
	if req.QuietHoursEnd != nil {
		prefs.QuietHoursEnd = req.QuietHoursEnd
	}
	if req.Timezone != nil {
		prefs.Timezone = *req.Timezone
	}

	// Update in database
	if err := h.preferencesRepo.Update(c.Request.Context(), prefs); err != nil {
		if h.logger != nil {
			h.logger.Error("Failed to update notification preferences",
				sharedDomain.Field{Key: "error", Value: err.Error()},
				sharedDomain.Field{Key: "user_id", Value: userID})
		}

		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, string(domainErr.Type), domainErr.Message, nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to update notification preferences", err)
		return
	}

	if h.logger != nil {
		h.logger.Info("Notification preferences updated",
			sharedDomain.Field{Key: "user_id", Value: userID},
			sharedDomain.Field{Key: "tenant_id", Value: tenantID})
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Notification preferences updated successfully", dto.FromNotificationPreferences(prefs))
}

// UpdateChannelPreferences updates only channel preferences
// PUT /api/v1/notifications/preferences/channels
func (h *NotificationPreferencesHandler) UpdateChannelPreferences(c *gin.Context) {
	var req dto.UpdateChannelPreferencesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request format", err)
		return
	}

	// Get user and tenant from context
	userID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not specified", nil)
		return
	}

	// Ensure preferences exist first
	_, err := h.preferencesRepo.GetOrCreateDefault(
		c.Request.Context(),
		userID.(sharedDomain.ID),
		tenantID.(sharedDomain.ID),
	)
	if err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, string(domainErr.Type), domainErr.Message, nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to ensure preferences exist", err)
		return
	}

	// Convert request to map
	channelPrefs := make(map[string]bool)
	if req.EmailEnabled != nil {
		channelPrefs["email"] = *req.EmailEnabled
	}
	if req.SMSEnabled != nil {
		channelPrefs["sms"] = *req.SMSEnabled
	}
	if req.InAppEnabled != nil {
		channelPrefs["in_app"] = *req.InAppEnabled
	}
	if req.PushEnabled != nil {
		channelPrefs["push"] = *req.PushEnabled
	}

	// Update channel preferences
	if err := h.preferencesRepo.UpdateChannelPreferences(
		c.Request.Context(),
		userID.(sharedDomain.ID),
		tenantID.(sharedDomain.ID),
		channelPrefs,
	); err != nil {
		if h.logger != nil {
			h.logger.Error("Failed to update channel preferences",
				sharedDomain.Field{Key: "error", Value: err.Error()},
				sharedDomain.Field{Key: "user_id", Value: userID})
		}

		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, string(domainErr.Type), domainErr.Message, nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to update channel preferences", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Channel preferences updated successfully", nil)
}

// UpdateTypePreferences updates only notification type preferences
// PUT /api/v1/notifications/preferences/types
func (h *NotificationPreferencesHandler) UpdateTypePreferences(c *gin.Context) {
	var req dto.UpdateTypePreferencesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request format", err)
		return
	}

	// Get user and tenant from context
	userID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not specified", nil)
		return
	}

	// Ensure preferences exist first
	_, err := h.preferencesRepo.GetOrCreateDefault(
		c.Request.Context(),
		userID.(sharedDomain.ID),
		tenantID.(sharedDomain.ID),
	)
	if err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, string(domainErr.Type), domainErr.Message, nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to ensure preferences exist", err)
		return
	}

	// Convert request to map
	typePrefs := make(map[string]bool)
	if req.PropertyAlerts != nil {
		typePrefs["property_alerts"] = *req.PropertyAlerts
	}
	if req.ListingUpdates != nil {
		typePrefs["listing_updates"] = *req.ListingUpdates
	}
	if req.ViewingReminders != nil {
		typePrefs["viewing_reminders"] = *req.ViewingReminders
	}
	if req.PaymentReminders != nil {
		typePrefs["payment_reminders"] = *req.PaymentReminders
	}
	if req.MaintenanceRequests != nil {
		typePrefs["maintenance_requests"] = *req.MaintenanceRequests
	}
	if req.SystemAlerts != nil {
		typePrefs["system_alerts"] = *req.SystemAlerts
	}

	// Update type preferences
	if err := h.preferencesRepo.UpdateTypePreferences(
		c.Request.Context(),
		userID.(sharedDomain.ID),
		tenantID.(sharedDomain.ID),
		typePrefs,
	); err != nil {
		if h.logger != nil {
			h.logger.Error("Failed to update type preferences",
				sharedDomain.Field{Key: "error", Value: err.Error()},
				sharedDomain.Field{Key: "user_id", Value: userID})
		}

		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, string(domainErr.Type), domainErr.Message, nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to update type preferences", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Type preferences updated successfully", nil)
}

// ResetToDefaults resets notification preferences to default values
// POST /api/v1/notifications/preferences/reset
func (h *NotificationPreferencesHandler) ResetToDefaults(c *gin.Context) {
	// Get user and tenant from context
	userID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not specified", nil)
		return
	}

	// Delete existing preferences
	if err := h.preferencesRepo.Delete(
		c.Request.Context(),
		userID.(sharedDomain.ID),
		tenantID.(sharedDomain.ID),
	); err != nil {
		if h.logger != nil {
			h.logger.Error("Failed to delete existing preferences",
				sharedDomain.Field{Key: "error", Value: err.Error()},
				sharedDomain.Field{Key: "user_id", Value: userID})
		}
	}

	// Create new default preferences
	prefs, err := h.preferencesRepo.GetOrCreateDefault(
		c.Request.Context(),
		userID.(sharedDomain.ID),
		tenantID.(sharedDomain.ID),
	)
	if err != nil {
		if h.logger != nil {
			h.logger.Error("Failed to create default preferences",
				sharedDomain.Field{Key: "error", Value: err.Error()},
				sharedDomain.Field{Key: "user_id", Value: userID})
		}

		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, string(domainErr.Type), domainErr.Message, nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to reset preferences to defaults", err)
		return
	}

	if h.logger != nil {
		h.logger.Info("Notification preferences reset to defaults",
			sharedDomain.Field{Key: "user_id", Value: userID},
			sharedDomain.Field{Key: "tenant_id", Value: tenantID})
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Notification preferences reset to defaults successfully", dto.FromNotificationPreferences(prefs))
}