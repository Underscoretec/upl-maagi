package handlers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	
	"maagi/internal/modules/user/application/interfaces"
	"maagi/internal/modules/user/application/services"
	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// UserActivityHandler handles HTTP requests for user activity
type UserActivityHandler struct {
	activityService interfaces.UserActivityServiceInterface
}

// NewUserActivityHandler creates a new user activity handler
func NewUserActivityHandler(activityService interfaces.UserActivityServiceInterface) *UserActivityHandler {
	return &UserActivityHandler{
		activityService: activityService,
	}
}

// TrackActivity handles POST /api/v1/users/:id/activities
func (h *UserActivityHandler) TrackActivity(c *gin.Context) {
	userID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err)
		return
	}
	
	tenantID, _ := c.Get("tenant_id")
	
	var req TrackActivityRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}
	
	// Extract context information from request
	contextInfo := services.ActivityContext{
		IPAddress: c.ClientIP(),
		UserAgent: c.Request.UserAgent(),
		SessionID: getSessionID(c),
		RequestID: getRequestID(c),
		Tags:      req.Tags,
		Metadata:  req.Metadata,
	}
	
	var resourceID *domain.ID
	if req.ResourceID != "" {
		id, err := domain.ParseID(req.ResourceID)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid resource ID", err)
			return
		}
		resourceID = &id
	}
	
	activity, err := h.activityService.TrackActivityWithDetails(
		c.Request.Context(),
		userID, tenantID.(domain.ID),
		req.Action, req.Resource,
		req.Category, req.Severity,
		req.Description,
		resourceID,
		req.Changes,
		contextInfo,
	)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to track activity", err)
		return
	}
	
	presentation.SendSuccessResponse(c, http.StatusCreated, "Activity tracked successfully", activity)
}

// GetUserActivities handles GET /api/v1/users/:id/activities
func (h *UserActivityHandler) GetUserActivities(c *gin.Context) {
	userID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err)
		return
	}
	
	tenantID, _ := c.Get("tenant_id")
	
	// Parse pagination parameters
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	
	activities, err := h.activityService.GetUserActivities(
		c.Request.Context(),
		userID, tenantID.(domain.ID),
		limit, offset,
	)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get user activities", err)
		return
	}
	
	presentation.SendSuccessResponse(c, http.StatusOK, "Activities retrieved successfully", activities)
}

// GetActivitiesByFilters handles GET /api/v1/activities
func (h *UserActivityHandler) GetActivitiesByFilters(c *gin.Context) {
	tenantID, _ := c.Get("tenant_id")
	
	// Parse filters from query parameters
	filters := userDomain.ActivityFilters{}
	
	if userIDs := c.QueryArray("user_ids"); len(userIDs) > 0 {
		for _, userIDStr := range userIDs {
			if userID, err := domain.ParseID(userIDStr); err == nil {
				filters.UserIDs = append(filters.UserIDs, userID)
			}
		}
	}
	
	if actions := c.QueryArray("actions"); len(actions) > 0 {
		filters.Actions = actions
	}
	
	if resources := c.QueryArray("resources"); len(resources) > 0 {
		filters.Resources = resources
	}
	
	if categories := c.QueryArray("categories"); len(categories) > 0 {
		for _, cat := range categories {
			filters.Categories = append(filters.Categories, userDomain.ActivityCategory(cat))
		}
	}
	
	if severities := c.QueryArray("severities"); len(severities) > 0 {
		for _, sev := range severities {
			filters.Severities = append(filters.Severities, userDomain.ActivitySeverity(sev))
		}
	}
	
	if minRiskStr := c.Query("min_risk_score"); minRiskStr != "" {
		if minRisk, err := strconv.ParseFloat(minRiskStr, 64); err == nil {
			filters.MinRiskScore = &minRisk
		}
	}
	
	if maxRiskStr := c.Query("max_risk_score"); maxRiskStr != "" {
		if maxRisk, err := strconv.ParseFloat(maxRiskStr, 64); err == nil {
			filters.MaxRiskScore = &maxRisk
		}
	}
	
	if hasSecurityFlags := c.Query("has_security_flags"); hasSecurityFlags == "true" {
		filters.HasSecurityFlags = true
	}
	
	if hasComplianceFlags := c.Query("has_compliance_flags"); hasComplianceFlags == "true" {
		filters.HasComplianceFlags = true
	}
	
	if startDateStr := c.Query("start_date"); startDateStr != "" {
		if startDate, err := time.Parse(time.RFC3339, startDateStr); err == nil {
			filters.StartDate = &startDate
		}
	}
	
	if endDateStr := c.Query("end_date"); endDateStr != "" {
		if endDate, err := time.Parse(time.RFC3339, endDateStr); err == nil {
			filters.EndDate = &endDate
		}
	}
	
	if tags := c.QueryArray("tags"); len(tags) > 0 {
		filters.Tags = tags
	}
	
	// Parse pagination parameters
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	
	activities, err := h.activityService.GetActivitiesByFilters(
		c.Request.Context(),
		filters, tenantID.(domain.ID),
		limit, offset,
	)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get activities", err)
		return
	}
	
	presentation.SendSuccessResponse(c, http.StatusOK, "Activities retrieved successfully", activities)
}

// GetHighRiskActivities handles GET /api/v1/activities/high-risk
func (h *UserActivityHandler) GetHighRiskActivities(c *gin.Context) {
	tenantID, _ := c.Get("tenant_id")
	
	minRiskScore := 50.0
	if minRiskStr := c.Query("min_risk_score"); minRiskStr != "" {
		if risk, err := strconv.ParseFloat(minRiskStr, 64); err == nil {
			minRiskScore = risk
		}
	}
	
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	
	activities, err := h.activityService.GetHighRiskActivities(
		c.Request.Context(),
		tenantID.(domain.ID),
		minRiskScore,
		limit, offset,
	)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get high-risk activities", err)
		return
	}
	
	presentation.SendSuccessResponse(c, http.StatusOK, "Activities retrieved successfully", activities)
}

// GetSuspiciousActivities handles GET /api/v1/activities/suspicious
func (h *UserActivityHandler) GetSuspiciousActivities(c *gin.Context) {
	tenantID, _ := c.Get("tenant_id")
	
	since := time.Now().Add(-24 * time.Hour) // Default: last 24 hours
	if sinceStr := c.Query("since"); sinceStr != "" {
		if sinceTime, err := time.Parse(time.RFC3339, sinceStr); err == nil {
			since = sinceTime
		}
	}
	
	activities, err := h.activityService.GetSuspiciousActivities(
		c.Request.Context(),
		tenantID.(domain.ID),
		since,
	)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get suspicious activities", err)
		return
	}
	
	presentation.SendSuccessResponse(c, http.StatusOK, "Activities retrieved successfully", activities)
}

// GetAuditTrail handles GET /api/v1/activities/audit/:resourceType/:resourceId
func (h *UserActivityHandler) GetAuditTrail(c *gin.Context) {
	resourceType := c.Param("resourceType")
	resourceIDStr := c.Param("resourceId")
	tenantID, _ := c.Get("tenant_id")
	
	resourceID, err := domain.ParseID(resourceIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid resource ID", err)
		return
	}
	
	activities, err := h.activityService.GetAuditTrail(
		c.Request.Context(),
		resourceType, resourceID,
		tenantID.(domain.ID),
	)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get audit trail", err)
		return
	}
	
	presentation.SendSuccessResponse(c, http.StatusOK, "Activities retrieved successfully", activities)
}

// GetUserAnalytics handles GET /api/v1/users/:id/activities/analytics
func (h *UserActivityHandler) GetUserAnalytics(c *gin.Context) {
	userID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err)
		return
	}
	
	tenantID, _ := c.Get("tenant_id")
	
	period := time.Now().Add(-30 * 24 * time.Hour) // Default: last 30 days
	if periodStr := c.Query("period"); periodStr != "" {
		if periodTime, err := time.Parse(time.RFC3339, periodStr); err == nil {
			period = periodTime
		}
	}
	
	analytics, err := h.activityService.GetUserAnalytics(
		c.Request.Context(),
		userID, tenantID.(domain.ID),
		period,
	)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get user analytics", err)
		return
	}
	
	presentation.SendSuccessResponse(c, http.StatusOK, "User analytics retrieved successfully", analytics)
}

// GetSecurityAnalytics handles GET /api/v1/activities/analytics/security
func (h *UserActivityHandler) GetSecurityAnalytics(c *gin.Context) {
	tenantID, _ := c.Get("tenant_id")
	
	period := time.Now().Add(-30 * 24 * time.Hour) // Default: last 30 days
	if periodStr := c.Query("period"); periodStr != "" {
		if periodTime, err := time.Parse(time.RFC3339, periodStr); err == nil {
			period = periodTime
		}
	}
	
	analytics, err := h.activityService.GetSecurityAnalytics(
		c.Request.Context(),
		tenantID.(domain.ID),
		period,
	)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get security analytics", err)
		return
	}
	
	presentation.SendSuccessResponse(c, http.StatusOK, "Security analytics retrieved successfully", analytics)
}

// GetPerformanceMetrics handles GET /api/v1/activities/analytics/performance
func (h *UserActivityHandler) GetPerformanceMetrics(c *gin.Context) {
	tenantID, _ := c.Get("tenant_id")
	
	period := time.Now().Add(-30 * 24 * time.Hour) // Default: last 30 days
	if periodStr := c.Query("period"); periodStr != "" {
		if periodTime, err := time.Parse(time.RFC3339, periodStr); err == nil {
			period = periodTime
		}
	}
	
	metrics, err := h.activityService.GetPerformanceMetrics(
		c.Request.Context(),
		tenantID.(domain.ID),
		period,
	)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get performance metrics", err)
		return
	}
	
	presentation.SendSuccessResponse(c, http.StatusOK, "Performance metrics retrieved successfully", metrics)
}

// SearchActivities handles GET /api/v1/activities/search
func (h *UserActivityHandler) SearchActivities(c *gin.Context) {
	tenantID, _ := c.Get("tenant_id")
	query := c.Query("q")
	
	filters := make(map[string]interface{})
	if userID := c.Query("user_id"); userID != "" {
		if id, err := domain.ParseID(userID); err == nil {
			filters["user_id"] = id
		}
	}
	if category := c.Query("category"); category != "" {
		filters["category"] = userDomain.ActivityCategory(category)
	}
	if severity := c.Query("severity"); severity != "" {
		filters["severity"] = userDomain.ActivitySeverity(severity)
	}
	
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	
	activities, err := h.activityService.SearchActivities(
		c.Request.Context(),
		query, tenantID.(domain.ID),
		filters, limit, offset,
	)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to search activities", err)
		return
	}
	
	presentation.SendSuccessResponse(c, http.StatusOK, "Activities retrieved successfully", activities)
}

// CompleteActivity handles PUT /api/v1/activities/:id/complete
func (h *UserActivityHandler) CompleteActivity(c *gin.Context) {
	activityID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid activity ID", err)
		return
	}
	
	tenantID, _ := c.Get("tenant_id")
	
	err = h.activityService.CompleteActivity(c.Request.Context(), activityID, tenantID.(domain.ID))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to complete activity", err)
		return
	}
	
	presentation.SendSuccessResponse(c, http.StatusOK, "Activity completed successfully", nil)
}

// FailActivity handles PUT /api/v1/activities/:id/fail
func (h *UserActivityHandler) FailActivity(c *gin.Context) {
	activityID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid activity ID", err)
		return
	}
	
	tenantID, _ := c.Get("tenant_id")
	
	var req FailActivityRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}
	
	err = h.activityService.FailActivity(
		c.Request.Context(),
		activityID, tenantID.(domain.ID),
		req.ErrorMessage, req.ErrorCode,
	)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to mark activity as failed", err)
		return
	}
	
	presentation.SendSuccessResponse(c, http.StatusOK, "Activity marked as failed", nil)
}

// AddSecurityFlag handles POST /api/v1/activities/:id/security-flags
func (h *UserActivityHandler) AddSecurityFlag(c *gin.Context) {
	activityID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid activity ID", err)
		return
	}
	
	tenantID, _ := c.Get("tenant_id")
	
	var req AddSecurityFlagRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}
	
	err = h.activityService.AddSecurityFlag(
		c.Request.Context(),
		activityID, tenantID.(domain.ID),
		req.Type, req.Severity, req.Description,
	)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to add security flag", err)
		return
	}
	
	presentation.SendSuccessResponse(c, http.StatusOK, "Security flag added successfully", nil)
}

// DetectSuspiciousActivity handles POST /api/v1/users/:id/activities/detect-suspicious
func (h *UserActivityHandler) DetectSuspiciousActivity(c *gin.Context) {
	userID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err)
		return
	}
	
	tenantID, _ := c.Get("tenant_id")
	
	timeWindow := 24 * time.Hour // Default: last 24 hours
	if windowStr := c.Query("time_window"); windowStr != "" {
		if duration, err := time.ParseDuration(windowStr); err == nil {
			timeWindow = duration
		}
	}
	
	patterns, err := h.activityService.DetectSuspiciousActivity(
		c.Request.Context(),
		userID, tenantID.(domain.ID),
		timeWindow,
	)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to detect suspicious activity", err)
		return
	}
	
	result := map[string]interface{}{"patterns": patterns}
	presentation.SendSuccessResponse(c, http.StatusOK, "Suspicious activity patterns detected", result)
}

// GenerateComplianceReport handles GET /api/v1/activities/compliance-report
func (h *UserActivityHandler) GenerateComplianceReport(c *gin.Context) {
	tenantID, _ := c.Get("tenant_id")
	
	startDate := time.Now().Add(-30 * 24 * time.Hour) // Default: last 30 days
	if startStr := c.Query("start_date"); startStr != "" {
		if start, err := time.Parse(time.RFC3339, startStr); err == nil {
			startDate = start
		}
	}
	
	endDate := time.Now()
	if endStr := c.Query("end_date"); endStr != "" {
		if end, err := time.Parse(time.RFC3339, endStr); err == nil {
			endDate = end
		}
	}
	
	report, err := h.activityService.GenerateComplianceReport(
		c.Request.Context(),
		tenantID.(domain.ID),
		startDate, endDate,
	)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to generate compliance report", err)
		return
	}
	
	presentation.SendSuccessResponse(c, http.StatusOK, "Compliance report generated successfully", report)
}

// Helper functions
func getSessionID(c *gin.Context) string {
	if sessionID, exists := c.Get("session_id"); exists {
		return sessionID.(string)
	}
	return ""
}

func getRequestID(c *gin.Context) string {
	return c.GetHeader("X-Request-ID")
}

// Request DTOs
type TrackActivityRequest struct {
	Action      string                     `json:"action" binding:"required"`
	Resource    string                     `json:"resource" binding:"required"`
	ResourceID  string                     `json:"resource_id"`
	Category    userDomain.ActivityCategory    `json:"category" binding:"required"`
	Severity    userDomain.ActivitySeverity    `json:"severity" binding:"required"`
	Description string                     `json:"description"`
	Changes     []userDomain.FieldChange       `json:"changes"`
	Tags        []string                   `json:"tags"`
	Metadata    map[string]interface{}     `json:"metadata"`
}

type FailActivityRequest struct {
	ErrorMessage string `json:"error_message" binding:"required"`
	ErrorCode    string `json:"error_code" binding:"required"`
}

type AddSecurityFlagRequest struct {
	Type        string `json:"type" binding:"required"`
	Severity    string `json:"severity" binding:"required"`
	Description string `json:"description" binding:"required"`
}