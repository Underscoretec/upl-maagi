package http

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"maagi/internal/modules/messaging/application/services"
	"maagi/internal/modules/messaging/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// AnnouncementHandler handles HTTP requests for announcements
type AnnouncementHandler struct {
	announcementService *services.AnnouncementService
	logger              sharedDomain.Logger
}

// NewAnnouncementHandler creates a new announcement handler
func NewAnnouncementHandler(
	announcementService *services.AnnouncementService,
	logger sharedDomain.Logger,
) *AnnouncementHandler {
	return &AnnouncementHandler{
		announcementService: announcementService,
		logger:              logger,
	}
}

// ListAnnouncements lists announcements
// @Summary List announcements
// @Description Retrieves a paginated list of announcements. For external users (renters, owners), filters by target audience.
// @Tags Announcements
// @Accept json
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(20)
// @Param status query string false "Filter by status (draft, scheduled, published, expired, cancelled)"
// @Param priority query string false "Filter by priority (low, normal, high, urgent)"
// @Success 200 {object} presentation.SuccessResponse{data=ListAnnouncementsResponse}
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /api/v1/announcements [get]
func (h *AnnouncementHandler) ListAnnouncements(c *gin.Context) {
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

	// Extract user role from context (set by auth middleware)
	var userRole string
	if role, exists := c.Get("role"); exists {
		if roleStr, ok := role.(string); ok {
			userRole = roleStr
		}
	}
	// Fallback: check roles array
	if userRole == "" {
		if roles, exists := c.Get("roles"); exists {
			if rolesSlice, ok := roles.([]string); ok && len(rolesSlice) > 0 {
				userRole = rolesSlice[0]
			}
		}
	}

	var pp presentation.PaginationParams
	if err := c.ShouldBindQuery(&pp); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid pagination parameters", err)
		return
	}
	pp.Defaults()

	// Build filters
	filters := domain.AnnouncementFilters{
		Page:  pp.Page,
		Limit: pp.PageSize,
	}

	if status := c.Query("status"); status != "" {
		s := domain.AnnouncementStatus(status)
		filters.Status = &s
	}

	if priority := c.Query("priority"); priority != "" {
		p := domain.AnnouncementPriority(priority)
		filters.Priority = &p
	}

	// Determine if user is external (renter/owner/vendor) and should have filtered view
	isExternalUser := isExternalRole(userRole)

	var announcements []domain.Announcement
	var total int64

	if isExternalUser {
		// External users get filtered announcements based on target audience
		filters.UserID = &userID
		filters.UserRole = &userRole
		announcements, total, err = h.announcementService.GetAnnouncementsForUser(c.Request.Context(), userID, tenantID, filters)
	} else {
		// Internal users (agency staff) see all announcements
		announcements, total, err = h.announcementService.ListAnnouncements(c.Request.Context(), tenantID, filters)
	}

	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to list announcements", err)
		return
	}

	// Convert to response DTOs
	annResponses := make([]AnnouncementResponse, len(announcements))
	for i, ann := range announcements {
		annResponses[i] = ToAnnouncementResponse(&ann)
		// For external users, include acknowledgment status
		if isExternalUser && ann.RequiresAcknowledgment {
			acknowledged, _ := h.announcementService.HasUserAcknowledged(c.Request.Context(), ann.ID, userID)
			annResponses[i].Acknowledged = acknowledged
		}
	}

	presentation.SendPaginatedResponse(c, "Announcements retrieved successfully",
		annResponses, total, pp.Page, pp.PageSize)
}

// isExternalRole checks if a role is an external user (renter, owner, vendor) vs internal staff
// External users should only see announcements targeted to them
func isExternalRole(role string) bool {
	// Normalize: lowercase and replace spaces with underscores
	roleNormalized := strings.ToLower(strings.ReplaceAll(role, " ", "_"))
	externalRoles := map[string]bool{
		// Renter/Tenant roles
		"renter": true,
		"tenant": true,
		// Owner roles
		"owner":          true,
		"property_owner": true,
		// Vendor/Service provider roles
		"vendor":           true,
		"service_provider": true,
	}
	return externalRoles[roleNormalized]
}

// CreateAnnouncement creates a new announcement
// @Summary Create an announcement
// @Description Creates a new announcement (draft status by default)
// @Tags Announcements
// @Accept json
// @Produce json
// @Param request body CreateAnnouncementRequest true "Announcement creation request"
// @Success 201 {object} presentation.SuccessResponse{data=AnnouncementResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /api/v1/announcements [post]
func (h *AnnouncementHandler) CreateAnnouncement(c *gin.Context) {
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

	var req CreateAnnouncementRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	// Validate priority
	priority := domain.AnnouncementPriority(req.Priority)
	if !priority.IsValid() {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid priority", nil)
		return
	}

	// Convert target audience
	var targetAudience *domain.TargetAudience
	if req.TargetAudience != nil {
		ta, err := convertTargetAudience(req.TargetAudience)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid target audience", err)
			return
		}
		targetAudience = ta
	}

	// Convert delivery channels
	channels := make([]domain.DeliveryChannel, len(req.DeliveryChannels))
	for i, ch := range req.DeliveryChannels {
		channels[i] = domain.DeliveryChannel(ch)
	}

	input := services.CreateAnnouncementInput{
		TenantID:               tenantID,
		CreatedBy:              userID,
		Title:                  req.Title,
		Content:                req.Content,
		Priority:               priority,
		TargetAudience:         targetAudience,
		DeliveryChannels:       channels,
		RequiresAcknowledgment: req.RequiresAcknowledgment,
		ScheduledAt:            req.ScheduledAt,
		ExpiresAt:              req.ExpiresAt,
	}

	ann, err := h.announcementService.CreateAnnouncement(c.Request.Context(), input)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to create announcement", err)
		return
	}

	response := ToAnnouncementResponse(ann)
	presentation.SendSuccessResponse(c, http.StatusCreated, "Announcement created successfully", response)
}

// GetAnnouncement retrieves an announcement by ID
// @Summary Get an announcement
// @Description Retrieves an announcement by its ID
// @Tags Announcements
// @Accept json
// @Produce json
// @Param id path string true "Announcement ID"
// @Success 200 {object} presentation.SuccessResponse{data=AnnouncementResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Router /api/v1/announcements/{id} [get]
func (h *AnnouncementHandler) GetAnnouncement(c *gin.Context) {
	tenantID, err := extractTenantID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	announcementID, err := parseIDParam(c, "id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid announcement ID", err)
		return
	}

	ann, err := h.announcementService.GetAnnouncement(c.Request.Context(), announcementID, tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusNotFound, "Announcement not found", err)
		return
	}

	// Increment view count
	_ = h.announcementService.IncrementViewCount(c.Request.Context(), announcementID, tenantID)

	response := ToAnnouncementResponse(ann)
	presentation.SendSuccessResponse(c, http.StatusOK, "Announcement retrieved successfully", response)
}

// UpdateAnnouncement updates an announcement
// @Summary Update an announcement
// @Description Updates an existing announcement (only drafts can be updated)
// @Tags Announcements
// @Accept json
// @Produce json
// @Param id path string true "Announcement ID"
// @Param request body UpdateAnnouncementRequest true "Announcement update request"
// @Success 200 {object} presentation.SuccessResponse{data=AnnouncementResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Router /api/v1/announcements/{id} [put]
func (h *AnnouncementHandler) UpdateAnnouncement(c *gin.Context) {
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

	announcementID, err := parseIDParam(c, "id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid announcement ID", err)
		return
	}

	var req UpdateAnnouncementRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	// Convert priority if provided
	var priority *domain.AnnouncementPriority
	if req.Priority != nil {
		p := domain.AnnouncementPriority(*req.Priority)
		if !p.IsValid() {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid priority", nil)
			return
		}
		priority = &p
	}

	// Convert target audience if provided
	var targetAudience *domain.TargetAudience
	if req.TargetAudience != nil {
		ta, err := convertTargetAudience(req.TargetAudience)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid target audience", err)
			return
		}
		targetAudience = ta
	}

	// Convert delivery channels
	channels := make([]domain.DeliveryChannel, len(req.DeliveryChannels))
	for i, ch := range req.DeliveryChannels {
		channels[i] = domain.DeliveryChannel(ch)
	}

	input := services.UpdateAnnouncementInput{
		ID:                     announcementID,
		TenantID:               tenantID,
		UpdatedBy:              userID,
		Title:                  req.Title,
		Content:                req.Content,
		Priority:               priority,
		TargetAudience:         targetAudience,
		DeliveryChannels:       channels,
		RequiresAcknowledgment: req.RequiresAcknowledgment,
		ExpiresAt:              req.ExpiresAt,
	}

	ann, err := h.announcementService.UpdateAnnouncement(c.Request.Context(), input)
	if err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			presentation.SendErrorResponse(c, http.StatusBadRequest, domainErr.Message, err)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to update announcement", err)
		return
	}

	response := ToAnnouncementResponse(ann)
	presentation.SendSuccessResponse(c, http.StatusOK, "Announcement updated successfully", response)
}

// DeleteAnnouncement deletes an announcement
// @Summary Delete an announcement
// @Description Soft-deletes an announcement
// @Tags Announcements
// @Accept json
// @Produce json
// @Param id path string true "Announcement ID"
// @Success 200 {object} presentation.SuccessResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Router /api/v1/announcements/{id} [delete]
func (h *AnnouncementHandler) DeleteAnnouncement(c *gin.Context) {
	tenantID, err := extractTenantID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	announcementID, err := parseIDParam(c, "id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid announcement ID", err)
		return
	}

	if err := h.announcementService.DeleteAnnouncement(c.Request.Context(), announcementID, tenantID); err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to delete announcement", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Announcement deleted successfully", nil)
}

// PublishAnnouncement publishes an announcement
// @Summary Publish an announcement
// @Description Publishes an announcement immediately or schedules it for later
// @Tags Announcements
// @Accept json
// @Produce json
// @Param id path string true "Announcement ID"
// @Param request body PublishAnnouncementRequest false "Publish request (optional scheduling)"
// @Success 200 {object} presentation.SuccessResponse{data=AnnouncementResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Router /api/v1/announcements/{id}/publish [post]
func (h *AnnouncementHandler) PublishAnnouncement(c *gin.Context) {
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

	announcementID, err := parseIDParam(c, "id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid announcement ID", err)
		return
	}

	var req PublishAnnouncementRequest
	_ = c.ShouldBindJSON(&req) // Optional body

	var ann *domain.Announcement
	if req.ScheduledAt != nil {
		// Schedule for later
		ann, err = h.announcementService.ScheduleAnnouncement(c.Request.Context(), announcementID, tenantID, *req.ScheduledAt, userID)
	} else {
		// Publish immediately
		ann, err = h.announcementService.PublishAnnouncement(c.Request.Context(), announcementID, tenantID, userID)
	}

	if err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			presentation.SendErrorResponse(c, http.StatusBadRequest, domainErr.Message, err)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to publish announcement", err)
		return
	}

	response := ToAnnouncementResponse(ann)
	message := "Announcement published successfully"
	if req.ScheduledAt != nil {
		message = "Announcement scheduled successfully"
	}
	presentation.SendSuccessResponse(c, http.StatusOK, message, response)
}

// CancelAnnouncement cancels an announcement
// @Summary Cancel an announcement
// @Description Cancels a draft or scheduled announcement
// @Tags Announcements
// @Accept json
// @Produce json
// @Param id path string true "Announcement ID"
// @Success 200 {object} presentation.SuccessResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Router /api/v1/announcements/{id}/cancel [post]
func (h *AnnouncementHandler) CancelAnnouncement(c *gin.Context) {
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

	announcementID, err := parseIDParam(c, "id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid announcement ID", err)
		return
	}

	if err := h.announcementService.CancelAnnouncement(c.Request.Context(), announcementID, tenantID, userID); err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			presentation.SendErrorResponse(c, http.StatusBadRequest, domainErr.Message, err)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to cancel announcement", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Announcement cancelled successfully", nil)
}

// GetAnnouncementAnalytics retrieves analytics for an announcement
// @Summary Get announcement analytics
// @Description Retrieves view and acknowledgment analytics for an announcement
// @Tags Announcements
// @Accept json
// @Produce json
// @Param id path string true "Announcement ID"
// @Success 200 {object} presentation.SuccessResponse{data=AnnouncementAnalyticsResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Router /api/v1/announcements/{id}/analytics [get]
func (h *AnnouncementHandler) GetAnnouncementAnalytics(c *gin.Context) {
	tenantID, err := extractTenantID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	announcementID, err := parseIDParam(c, "id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid announcement ID", err)
		return
	}

	analytics, err := h.announcementService.GetAnnouncementAnalytics(c.Request.Context(), announcementID, tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusNotFound, "Announcement not found", err)
		return
	}

	response := AnnouncementAnalyticsResponse{
		TotalViews:           analytics.TotalViews,
		TotalAcknowledgments: analytics.TotalAcknowledgments,
		AcknowledgmentRate:   analytics.AcknowledgmentRate,
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Analytics retrieved successfully", response)
}

// AcknowledgeAnnouncement acknowledges an announcement
// @Summary Acknowledge an announcement
// @Description Records the current user's acknowledgment of an announcement
// @Tags Announcements
// @Accept json
// @Produce json
// @Param id path string true "Announcement ID"
// @Param request body AcknowledgeAnnouncementRequest false "Acknowledgment request"
// @Success 200 {object} presentation.SuccessResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 409 {object} presentation.APIErrorResponse
// @Router /api/v1/announcements/{id}/acknowledge [post]
func (h *AnnouncementHandler) AcknowledgeAnnouncement(c *gin.Context) {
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

	announcementID, err := parseIDParam(c, "id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid announcement ID", err)
		return
	}

	var req AcknowledgeAnnouncementRequest
	_ = c.ShouldBindJSON(&req) // Optional body

	channel := domain.DeliveryChannelInApp
	if req.Channel != "" {
		channel = domain.DeliveryChannel(req.Channel)
	}

	if err := h.announcementService.AcknowledgeAnnouncement(c.Request.Context(), announcementID, userID, tenantID, channel); err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			switch domainErr.Type {
			case "already_acknowledged":
				presentation.SendErrorResponse(c, http.StatusConflict, domainErr.Message, err)
				return
			case "acknowledgment_not_required":
				presentation.SendErrorResponse(c, http.StatusBadRequest, domainErr.Message, err)
				return
			}
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to acknowledge announcement", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Announcement acknowledged successfully", nil)
}

// GetAnnouncementAcknowledgments retrieves acknowledgments for an announcement
// @Summary Get announcement acknowledgments
// @Description Retrieves all acknowledgments for an announcement
// @Tags Announcements
// @Accept json
// @Produce json
// @Param id path string true "Announcement ID"
// @Success 200 {object} presentation.SuccessResponse{data=[]AcknowledgmentResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Router /api/v1/announcements/{id}/acknowledgments [get]
func (h *AnnouncementHandler) GetAnnouncementAcknowledgments(c *gin.Context) {
	tenantID, err := extractTenantID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	announcementID, err := parseIDParam(c, "id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid announcement ID", err)
		return
	}

	acks, err := h.announcementService.GetAnnouncementAcknowledgments(c.Request.Context(), announcementID, tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusNotFound, "Announcement not found", err)
		return
	}

	// Convert to response DTOs
	ackResponses := make([]AcknowledgmentResponse, len(acks))
	for i, ack := range acks {
		ackResponses[i] = ToAcknowledgmentResponse(&ack)
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Acknowledgments retrieved successfully", ackResponses)
}

// convertTargetAudience converts a TargetAudienceRequest to a domain TargetAudience
func convertTargetAudience(req *TargetAudienceRequest) (*domain.TargetAudience, error) {
	ta := &domain.TargetAudience{
		Type:        domain.TargetAudienceType(req.Type),
		PropertyIDs: req.PropertyIDs,
		UserIDs:     req.UserIDs,
		Filters:     req.Filters,
	}

	return ta, nil
}
