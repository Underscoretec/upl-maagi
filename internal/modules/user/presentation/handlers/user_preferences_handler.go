package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	
	"maagi/internal/modules/user/application/interfaces"
	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// UserPreferencesHandler handles HTTP requests for user preferences
type UserPreferencesHandler struct {
	preferencesService interfaces.UserPreferencesServiceInterface
}

// NewUserPreferencesHandler creates a new user preferences handler
func NewUserPreferencesHandler(preferencesService interfaces.UserPreferencesServiceInterface) *UserPreferencesHandler {
	return &UserPreferencesHandler{
		preferencesService: preferencesService,
	}
}

// GetPreferences handles GET /api/v1/users/:id/preferences
func (h *UserPreferencesHandler) GetPreferences(c *gin.Context) {
	userID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err)
		return
	}
	
	tenantID, _ := c.Get("tenant_id")
	
	preferences, err := h.preferencesService.GetPreferences(c.Request.Context(), userID, tenantID.(domain.ID))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get preferences", err)
		return
	}
	
	presentation.SendSuccessResponse(c, http.StatusOK, "Preferences retrieved successfully", preferences)
}

// UpdateUIPreferences handles PUT /api/v1/users/:id/preferences/ui
func (h *UserPreferencesHandler) UpdateUIPreferences(c *gin.Context) {
	userID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err)
		return
	}
	
	tenantID, _ := c.Get("tenant_id")
	
	var req UpdateUIPreferencesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}
	
	err = h.preferencesService.UpdateUIPreferences(
		c.Request.Context(),
		userID, tenantID.(domain.ID),
		req.Theme, req.Language,
		req.Timezone, req.DateFormat, req.TimeFormat, req.Currency,
	)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to update UI preferences", err)
		return
	}
	
	presentation.SendSuccessResponse(c, http.StatusOK, "UI preferences updated successfully", nil)
}

// UpdateNotificationPreferences handles PUT /api/v1/users/:id/preferences/notifications
func (h *UserPreferencesHandler) UpdateNotificationPreferences(c *gin.Context) {
	userID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err)
		return
	}
	
	tenantID, _ := c.Get("tenant_id")
	
	var req UpdateNotificationPreferencesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}
	
	err = h.preferencesService.UpdateNotificationPreferences(
		c.Request.Context(),
		userID, tenantID.(domain.ID),
		req.EmailEnabled, req.SMSEnabled, req.PushEnabled,
		req.PropertyAlerts, req.MaintenanceAlerts, req.FinancialAlerts,
		req.RentalAlerts, req.MarketingEmails, req.SystemNotifications,
	)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to update notification preferences", err)
		return
	}
	
	presentation.SendSuccessResponse(c, http.StatusOK, "Notification preferences updated successfully", nil)
}

// UpdateWorkingHours handles PUT /api/v1/users/:id/preferences/working-hours
func (h *UserPreferencesHandler) UpdateWorkingHours(c *gin.Context) {
	userID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err)
		return
	}
	
	tenantID, _ := c.Get("tenant_id")
	
	var req UpdateWorkingHoursRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}
	
	err = h.preferencesService.UpdateWorkingHours(
		c.Request.Context(),
		userID, tenantID.(domain.ID),
		req.WorkingHours,
	)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to update working hours", err)
		return
	}
	
	presentation.SendSuccessResponse(c, http.StatusOK, "Working hours updated successfully", nil)
}

// AddSavedSearch handles POST /api/v1/users/:id/preferences/saved-searches
func (h *UserPreferencesHandler) AddSavedSearch(c *gin.Context) {
	userID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err)
		return
	}
	
	tenantID, _ := c.Get("tenant_id")
	
	var req AddSavedSearchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}
	
	err = h.preferencesService.AddSavedSearch(
		c.Request.Context(),
		userID, tenantID.(domain.ID),
		req.Name, req.Query, req.Filters,
	)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, err.Error(), err)
		return
	}
	
	presentation.SendSuccessResponse(c, http.StatusCreated, "Saved search added successfully", nil)
}

// RemoveSavedSearch handles DELETE /api/v1/users/:id/preferences/saved-searches/:searchId
func (h *UserPreferencesHandler) RemoveSavedSearch(c *gin.Context) {
	userID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err)
		return
	}
	
	searchID := c.Param("searchId")
	tenantID, _ := c.Get("tenant_id")
	
	err = h.preferencesService.RemoveSavedSearch(
		c.Request.Context(),
		userID, tenantID.(domain.ID),
		searchID,
	)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, err.Error(), err)
		return
	}
	
	presentation.SendSuccessResponse(c, http.StatusOK, "Saved search removed successfully", nil)
}

// UseSavedSearch handles POST /api/v1/users/:id/preferences/saved-searches/:searchId/use
func (h *UserPreferencesHandler) UseSavedSearch(c *gin.Context) {
	userID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err)
		return
	}
	
	searchID := c.Param("searchId")
	tenantID, _ := c.Get("tenant_id")
	
	err = h.preferencesService.UseSavedSearch(
		c.Request.Context(),
		userID, tenantID.(domain.ID),
		searchID,
	)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, err.Error(), err)
		return
	}
	
	presentation.SendSuccessResponse(c, http.StatusOK, "Saved search usage updated", nil)
}

// AddRecentSearch handles POST /api/v1/users/:id/preferences/recent-searches
func (h *UserPreferencesHandler) AddRecentSearch(c *gin.Context) {
	userID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err)
		return
	}
	
	tenantID, _ := c.Get("tenant_id")
	
	var req AddRecentSearchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}
	
	err = h.preferencesService.AddRecentSearch(
		c.Request.Context(),
		userID, tenantID.(domain.ID),
		req.SearchTerm,
	)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to add recent search", err)
		return
	}
	
	presentation.SendSuccessResponse(c, http.StatusOK, "Recent search added successfully", nil)
}

// UpdateDashboardLayout handles PUT /api/v1/users/:id/preferences/dashboard-layout
func (h *UserPreferencesHandler) UpdateDashboardLayout(c *gin.Context) {
	userID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err)
		return
	}
	
	tenantID, _ := c.Get("tenant_id")
	
	var req UpdateDashboardLayoutRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}
	
	err = h.preferencesService.UpdateDashboardLayout(
		c.Request.Context(),
		userID, tenantID.(domain.ID),
		req.Layout,
	)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to update dashboard layout", err)
		return
	}
	
	presentation.SendSuccessResponse(c, http.StatusOK, "Dashboard layout updated successfully", nil)
}

// AddFavoriteReport handles POST /api/v1/users/:id/preferences/favorite-reports
func (h *UserPreferencesHandler) AddFavoriteReport(c *gin.Context) {
	userID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err)
		return
	}
	
	tenantID, _ := c.Get("tenant_id")
	
	var req AddFavoriteReportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}
	
	err = h.preferencesService.AddFavoriteReport(
		c.Request.Context(),
		userID, tenantID.(domain.ID),
		req.ReportID,
	)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, err.Error(), err)
		return
	}
	
	presentation.SendSuccessResponse(c, http.StatusOK, "Favorite report added successfully", nil)
}

// RemoveFavoriteReport handles DELETE /api/v1/users/:id/preferences/favorite-reports/:reportId
func (h *UserPreferencesHandler) RemoveFavoriteReport(c *gin.Context) {
	userID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err)
		return
	}
	
	reportID := c.Param("reportId")
	tenantID, _ := c.Get("tenant_id")
	
	err = h.preferencesService.RemoveFavoriteReport(
		c.Request.Context(),
		userID, tenantID.(domain.ID),
		reportID,
	)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to remove favorite report", err)
		return
	}
	
	presentation.SendSuccessResponse(c, http.StatusOK, "Favorite report removed successfully", nil)
}

// GetUsersByTheme handles GET /api/v1/users/preferences/theme/:theme
func (h *UserPreferencesHandler) GetUsersByTheme(c *gin.Context) {
	theme := userDomain.Theme(c.Param("theme"))
	tenantID, _ := c.Get("tenant_id")
	
	users, err := h.preferencesService.GetUsersByTheme(c.Request.Context(), theme, tenantID.(domain.ID))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get users by theme", err)
		return
	}
	
	presentation.SendSuccessResponse(c, http.StatusOK, "Users retrieved successfully", users)
}

// GetUsersByLanguage handles GET /api/v1/users/preferences/language/:language
func (h *UserPreferencesHandler) GetUsersByLanguage(c *gin.Context) {
	language := userDomain.Language(c.Param("language"))
	tenantID, _ := c.Get("tenant_id")
	
	users, err := h.preferencesService.GetUsersByLanguage(c.Request.Context(), language, tenantID.(domain.ID))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get users by language", err)
		return
	}
	
	presentation.SendSuccessResponse(c, http.StatusOK, "Users retrieved successfully", users)
}

// BulkUpdateNotifications handles PUT /api/v1/users/preferences/notifications/bulk
func (h *UserPreferencesHandler) BulkUpdateNotifications(c *gin.Context) {
	tenantID, _ := c.Get("tenant_id")
	
	var req BulkUpdateNotificationPreferencesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}
	
	err := h.preferencesService.BulkUpdateNotificationPreferences(
		c.Request.Context(),
		req.UserIDs, tenantID.(domain.ID),
		req.Preferences,
	)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to bulk update notification preferences", err)
		return
	}
	
	presentation.SendSuccessResponse(c, http.StatusOK, "Notification preferences updated successfully", nil)
}

// ResetToDefaults handles POST /api/v1/users/:id/preferences/reset
func (h *UserPreferencesHandler) ResetToDefaults(c *gin.Context) {
	userID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err)
		return
	}
	
	tenantID, _ := c.Get("tenant_id")
	
	err = h.preferencesService.ResetToDefaults(c.Request.Context(), userID, tenantID.(domain.ID))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to reset preferences", err)
		return
	}
	
	presentation.SendSuccessResponse(c, http.StatusOK, "Preferences reset to defaults successfully", nil)
}

// IsUserWorkingNow handles GET /api/v1/users/:id/working-status
func (h *UserPreferencesHandler) IsUserWorkingNow(c *gin.Context) {
	userID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err)
		return
	}
	
	tenantID, _ := c.Get("tenant_id")
	
	isWorking, err := h.preferencesService.IsUserWorkingNow(c.Request.Context(), userID, tenantID.(domain.ID))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to check working status", err)
		return
	}
	
	result := map[string]interface{}{
		"is_working": isWorking,
		"user_id":    userID.String(),
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Working status retrieved successfully", result)
}

// Request DTOs
type UpdateUIPreferencesRequest struct {
	Theme      userDomain.Theme    `json:"theme" binding:"required"`
	Language   userDomain.Language `json:"language" binding:"required"`
	Timezone   string          `json:"timezone" binding:"required"`
	DateFormat string          `json:"date_format" binding:"required"`
	TimeFormat string          `json:"time_format" binding:"required"`
	Currency   string          `json:"currency" binding:"required"`
}

type UpdateNotificationPreferencesRequest struct {
	EmailEnabled         bool `json:"email_enabled"`
	SMSEnabled           bool `json:"sms_enabled"`
	PushEnabled          bool `json:"push_enabled"`
	PropertyAlerts       bool `json:"property_alerts"`
	MaintenanceAlerts    bool `json:"maintenance_alerts"`
	FinancialAlerts      bool `json:"financial_alerts"`
	RentalAlerts         bool `json:"rental_alerts"`
	MarketingEmails      bool `json:"marketing_emails"`
	SystemNotifications  bool `json:"system_notifications"`
}

type UpdateWorkingHoursRequest struct {
	WorkingHours userDomain.WorkingHours `json:"working_hours" binding:"required"`
}

type AddSavedSearchRequest struct {
	Name    string                 `json:"name" binding:"required"`
	Query   string                 `json:"query" binding:"required"`
	Filters map[string]interface{} `json:"filters"`
}

type AddRecentSearchRequest struct {
	SearchTerm string `json:"search_term" binding:"required"`
}

type UpdateDashboardLayoutRequest struct {
	Layout map[string]interface{} `json:"layout" binding:"required"`
}

type AddFavoriteReportRequest struct {
	ReportID string `json:"report_id" binding:"required"`
}

type BulkUpdateNotificationPreferencesRequest struct {
	UserIDs     []domain.ID        `json:"user_ids" binding:"required"`
	Preferences map[string]bool    `json:"preferences" binding:"required"`
}