package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"

	"maagi/internal/modules/maintenance/application/services"
	maintenanceDomain "maagi/internal/modules/maintenance/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

type ContractorHandler struct {
	contractorService           *services.ContractorService
	contractorSelectionService  *services.ContractorSelectionService
	contractorPerformanceService *services.ContractorPerformanceService
	contractorOnboardingService *services.ContractorOnboardingService
}

func NewContractorHandler(
	contractorService *services.ContractorService,
	contractorSelectionService *services.ContractorSelectionService,
	contractorPerformanceService *services.ContractorPerformanceService,
	contractorOnboardingService *services.ContractorOnboardingService,
) *ContractorHandler {
	return &ContractorHandler{
		contractorService:           contractorService,
		contractorSelectionService:  contractorSelectionService,
		contractorPerformanceService: contractorPerformanceService,
		contractorOnboardingService: contractorOnboardingService,
	}
}

// CreateContractor creates a new contractor
// @Summary Create a new contractor
// @Description Create a new contractor in the system
// @Tags Contractors
// @Accept json
// @Produce json
// @Param contractor body services.CreateContractorRequest true "Contractor data"
// @Success 201 {object} services.ContractorResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /maintenance/contractors [post]
func (h *ContractorHandler) CreateContractor(c *gin.Context) {
	var req services.CreateContractorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not identified", nil)
		return
	}

	tenantIDParsed, ok := tenantID.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", nil)
		return
	}

	response, err := h.contractorService.CreateContractor(c.Request.Context(), &req, tenantIDParsed)
	if err != nil {
		sendMaintenanceServiceError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusCreated, "Contractor created successfully", response)
}

// GetContractor retrieves a contractor by ID
// @Summary Get a contractor
// @Description Get a contractor by its ID
// @Tags Contractors
// @Produce json
// @Param id path string true "Contractor ID"
// @Success 200 {object} services.ContractorResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /maintenance/contractors/{id} [get]
func (h *ContractorHandler) GetContractor(c *gin.Context) {
	contractorID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid contractor ID", err)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not identified", nil)
		return
	}

	tenantIDParsed, ok := tenantID.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", nil)
		return
	}

	response, err := h.contractorService.GetContractor(c.Request.Context(), contractorID, tenantIDParsed)
	if err != nil {
		sendMaintenanceServiceError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
}

// UpdateContractor updates a contractor
// @Summary Update a contractor
// @Description Update an existing contractor
// @Tags Contractors
// @Accept json
// @Produce json
// @Param id path string true "Contractor ID"
// @Param contractor body services.UpdateContractorRequest true "Updated contractor data"
// @Success 200 {object} services.ContractorResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /maintenance/contractors/{id} [put]
func (h *ContractorHandler) UpdateContractor(c *gin.Context) {
	contractorID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid contractor ID", err)
		return
	}

	var req services.UpdateContractorRequest
	// ShouldBindBodyWith (not ShouldBindJSON) so the body can also be peeked by
	// PatchContractor's action dispatcher before this handler runs.
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not identified", nil)
		return
	}

	tenantIDParsed, ok := tenantID.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", nil)
		return
	}

	response, err := h.contractorService.UpdateContractor(c.Request.Context(), contractorID, &req, tenantIDParsed)
	if err != nil {
		sendMaintenanceServiceError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
}

// PatchContractor handles PATCH /api/v1/maintenance/contractors/:id.
//
// PATCH-with-action dispatcher: when the body carries an `action`
// (activate | deactivate | suspend | blacklist) it performs that state
// transition; otherwise it falls through to a partial field update. Supersedes
// the POST /maintenance/contractors/:id/{activate,deactivate,suspend,blacklist}
// routes (API simplification item 6).
//
// @Summary Update a contractor or perform a status transition
// @Description PATCH-with-action dispatcher. With no "action" field, performs a partial field update (same as PUT). With action=activate|deactivate|suspend|blacklist, performs that transition.
// @Tags Contractors
// @Accept json
// @Produce json
// @Param id path string true "Contractor ID"
// @Success 200 {object} services.ContractorResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /maintenance/contractors/{id} [patch]
func (h *ContractorHandler) PatchContractor(c *gin.Context) {
	var peek struct {
		Action string `json:"action"`
	}
	// ShouldBindBodyWith caches the body so the delegated handler can re-read it.
	if err := c.ShouldBindBodyWith(&peek, binding.JSON); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}
	switch peek.Action {
	case "":
		h.UpdateContractor(c) // no action → partial field update
	case "activate":
		h.ActivateContractor(c)
	case "deactivate":
		h.DeactivateContractor(c)
	case "suspend":
		h.SuspendContractor(c)
	case "blacklist":
		h.BlacklistContractor(c)
	default:
		presentation.SendErrorResponse(c, http.StatusBadRequest,
			"Invalid action; expected activate, deactivate, suspend, or blacklist", nil)
	}
}

// ActivateContractor activates a contractor
// @Summary Activate a contractor
// @Description Activate a contractor to make them available for work
// @Tags Contractors
// @Produce json
// @Param id path string true "Contractor ID"
// @Success 200 {object} services.ContractorResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /maintenance/contractors/{id}/activate [post]
func (h *ContractorHandler) ActivateContractor(c *gin.Context) {
	contractorID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid contractor ID", err)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not identified", nil)
		return
	}

	tenantIDParsed, ok := tenantID.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", nil)
		return
	}

	response, err := h.contractorService.ActivateContractor(c.Request.Context(), contractorID, tenantIDParsed)
	if err != nil {
		sendMaintenanceServiceError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
}

// DeactivateContractor deactivates a contractor
// @Summary Deactivate a contractor
// @Description Deactivate a contractor with a reason
// @Tags Contractors
// @Accept json
// @Produce json
// @Param id path string true "Contractor ID"
// @Param reason body string true "Deactivation reason"
// @Success 200 {object} services.ContractorResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /maintenance/contractors/{id}/deactivate [post]
func (h *ContractorHandler) DeactivateContractor(c *gin.Context) {
	contractorID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid contractor ID", err)
		return
	}

	var req struct {
		Reason string `json:"reason" binding:"required"`
	}
	// ShouldBindBodyWith (not ShouldBindJSON) so the body can also be peeked by
	// PatchContractor's action dispatcher before this handler runs.
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not identified", nil)
		return
	}

	tenantIDParsed, ok := tenantID.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", nil)
		return
	}

	response, err := h.contractorService.DeactivateContractor(c.Request.Context(), contractorID, tenantIDParsed, req.Reason)
	if err != nil {
		sendMaintenanceServiceError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
}

// SuspendContractor suspends a contractor
// @Summary Suspend a contractor
// @Description Suspend a contractor with a reason
// @Tags Contractors
// @Accept json
// @Produce json
// @Param id path string true "Contractor ID"
// @Param reason body string true "Suspension reason"
// @Success 200 {object} services.ContractorResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /maintenance/contractors/{id}/suspend [post]
func (h *ContractorHandler) SuspendContractor(c *gin.Context) {
	contractorID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid contractor ID", err)
		return
	}

	var req struct {
		Reason string `json:"reason" binding:"required"`
	}
	// ShouldBindBodyWith (not ShouldBindJSON) so the body can also be peeked by
	// PatchContractor's action dispatcher before this handler runs.
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not identified", nil)
		return
	}

	tenantIDParsed, ok := tenantID.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", nil)
		return
	}

	response, err := h.contractorService.SuspendContractor(c.Request.Context(), contractorID, tenantIDParsed, req.Reason)
	if err != nil {
		sendMaintenanceServiceError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
}

// BlacklistContractor blacklists a contractor
// @Summary Blacklist a contractor
// @Description Blacklist a contractor with a reason
// @Tags Contractors
// @Accept json
// @Produce json
// @Param id path string true "Contractor ID"
// @Param reason body string true "Blacklist reason"
// @Success 200 {object} services.ContractorResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /maintenance/contractors/{id}/blacklist [post]
func (h *ContractorHandler) BlacklistContractor(c *gin.Context) {
	contractorID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid contractor ID", err)
		return
	}

	var req struct {
		Reason string `json:"reason" binding:"required"`
	}
	// ShouldBindBodyWith (not ShouldBindJSON) so the body can also be peeked by
	// PatchContractor's action dispatcher before this handler runs.
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not identified", nil)
		return
	}

	tenantIDParsed, ok := tenantID.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", nil)
		return
	}

	response, err := h.contractorService.BlacklistContractor(c.Request.Context(), contractorID, tenantIDParsed, req.Reason)
	if err != nil {
		sendMaintenanceServiceError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
}

// UpdateContractorRating updates a contractor's rating
// @Summary Update contractor rating
// @Description Update a contractor's performance rating
// @Tags Contractors
// @Accept json
// @Produce json
// @Param id path string true "Contractor ID"
// @Param rating body services.UpdateContractorRatingRequest true "Rating data"
// @Success 200 {object} services.ContractorResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /maintenance/contractors/{id}/rating [post]
func (h *ContractorHandler) UpdateContractorRating(c *gin.Context) {
	contractorID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid contractor ID", err)
		return
	}

	var req services.UpdateContractorRatingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not identified", nil)
		return
	}

	tenantIDParsed, ok := tenantID.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", nil)
		return
	}

	response, err := h.contractorService.UpdateContractorRating(c.Request.Context(), contractorID, tenantIDParsed, &req)
	if err != nil {
		sendMaintenanceServiceError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
}

// UpdateAvailability updates a contractor's availability
// @Summary Update contractor availability
// @Description Update a contractor's availability and working hours
// @Tags Contractors
// @Accept json
// @Produce json
// @Param id path string true "Contractor ID"
// @Param availability body services.UpdateAvailabilityRequest true "Availability data"
// @Success 200 {object} services.ContractorResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /maintenance/contractors/{id}/availability [put]
func (h *ContractorHandler) UpdateAvailability(c *gin.Context) {
	contractorID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid contractor ID", err)
		return
	}

	var req services.UpdateAvailabilityRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not identified", nil)
		return
	}

	tenantIDParsed, ok := tenantID.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", nil)
		return
	}

	response, err := h.contractorService.UpdateAvailability(c.Request.Context(), contractorID, tenantIDParsed, &req)
	if err != nil {
		sendMaintenanceServiceError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
}

// ListContractors retrieves contractors with pagination
// @Summary List contractors
// @Description Get a paginated list of contractors
// @Tags Contractors
// @Produce json
// @Param offset query int false "Offset for pagination" default(0)
// @Param limit query int false "Limit for pagination" default(20)
// @Success 200 {array} services.ContractorResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /maintenance/contractors [get]
func (h *ContractorHandler) ListContractors(c *gin.Context) {
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))

	if limit > 100 {
		limit = 100 // Cap the limit to prevent excessive queries
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not identified", nil)
		return
	}

	tenantIDParsed, ok := tenantID.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", nil)
		return
	}

	responses, err := h.contractorService.ListContractors(c.Request.Context(), tenantIDParsed, offset, limit)
	if err != nil {
		sendMaintenanceServiceError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", responses)
}

// SearchContractors searches for contractors
// @Summary Search contractors
// @Description Search contractors based on various criteria
// @Tags Contractors
// @Accept json
// @Produce json
// @Param search body maintenanceDomain.ContractorSearchCriteria true "Search criteria"
// @Success 200 {array} services.ContractorResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /maintenance/contractors/search [post]
func (h *ContractorHandler) SearchContractors(c *gin.Context) {
	var criteria maintenanceDomain.ContractorSearchCriteria
	if err := c.ShouldBindJSON(&criteria); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid search criteria", err)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not identified", nil)
		return
	}

	tenantIDParsed, ok := tenantID.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", nil)
		return
	}

	criteria.TenantID = tenantIDParsed

	// Set default pagination if not provided
	if criteria.Limit <= 0 {
		criteria.Limit = 20
	}
	if criteria.Limit > 100 {
		criteria.Limit = 100
	}

	responses, err := h.contractorService.SearchContractors(c.Request.Context(), criteria)
	if err != nil {
		sendMaintenanceServiceError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", responses)
}

// FindAvailableContractors finds available contractors for a category
// @Summary Find available contractors
// @Description Find contractors available for a specific maintenance category
// @Tags Contractors
// @Produce json
// @Param category query string true "Maintenance category"
// @Success 200 {array} services.ContractorAvailabilityResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /maintenance/contractors/available [get]
func (h *ContractorHandler) FindAvailableContractors(c *gin.Context) {
	categoryStr := c.Query("category")
	if categoryStr == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Category parameter is required", nil)
		return
	}

	category := maintenanceDomain.MaintenanceCategory(categoryStr)
	if !maintenanceDomain.IsValidMaintenanceCategory(category) {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid category", nil)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not identified", nil)
		return
	}

	tenantIDParsed, ok := tenantID.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", nil)
		return
	}

	responses, err := h.contractorService.FindAvailableContractors(c.Request.Context(), category, tenantIDParsed)
	if err != nil {
		sendMaintenanceServiceError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", responses)
}

// FindContractorsForEmergency finds contractors for emergency work
// @Summary Find emergency contractors
// @Description Find contractors available for emergency work in a specific category
// @Tags Contractors
// @Produce json
// @Param category query string true "Maintenance category"
// @Success 200 {array} services.ContractorAvailabilityResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /maintenance/contractors/emergency [get]
func (h *ContractorHandler) FindContractorsForEmergency(c *gin.Context) {
	categoryStr := c.Query("category")
	if categoryStr == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Category parameter is required", nil)
		return
	}

	category := maintenanceDomain.MaintenanceCategory(categoryStr)
	if !maintenanceDomain.IsValidMaintenanceCategory(category) {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid category", nil)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not identified", nil)
		return
	}

	tenantIDParsed, ok := tenantID.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", nil)
		return
	}

	responses, err := h.contractorService.FindContractorsForEmergency(c.Request.Context(), category, tenantIDParsed)
	if err != nil {
		sendMaintenanceServiceError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", responses)
}

// GetContractorsWithExpiringInsurance gets contractors with expiring insurance
// @Summary Get contractors with expiring insurance
// @Description Get contractors whose insurance expires within specified days
// @Tags Contractors
// @Produce json
// @Param days query int false "Days within which insurance expires" default(30)
// @Success 200 {array} services.ContractorResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /maintenance/contractors/expiring-insurance [get]
func (h *ContractorHandler) GetContractorsWithExpiringInsurance(c *gin.Context) {
	days, err := strconv.Atoi(c.DefaultQuery("days", "30"))
	if err != nil || days < 0 {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid days parameter", err)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not identified", nil)
		return
	}

	tenantIDParsed, ok := tenantID.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", nil)
		return
	}

	responses, err := h.contractorService.GetContractorsWithExpiringInsurance(c.Request.Context(), days, tenantIDParsed)
	if err != nil {
		sendMaintenanceServiceError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", responses)
}

// GetContractorsWithExpiringCertifications gets contractors with expiring certifications
// @Summary Get contractors with expiring certifications
// @Description Get contractors whose certifications expire within specified days
// @Tags Contractors
// @Produce json
// @Param days query int false "Days within which certifications expire" default(60)
// @Success 200 {array} services.ContractorResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /maintenance/contractors/expiring-certifications [get]
func (h *ContractorHandler) GetContractorsWithExpiringCertifications(c *gin.Context) {
	days, err := strconv.Atoi(c.DefaultQuery("days", "60"))
	if err != nil || days < 0 {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid days parameter", err)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not identified", nil)
		return
	}

	tenantIDParsed, ok := tenantID.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", nil)
		return
	}

	responses, err := h.contractorService.GetContractorsWithExpiringCertifications(c.Request.Context(), days, tenantIDParsed)
	if err != nil {
		sendMaintenanceServiceError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", responses)
}

// FindBestContractors finds the best matching contractors for given criteria
// @Summary Find best matching contractors
// @Description Find contractors that best match the given selection criteria
// @Tags Contractors
// @Accept json
// @Produce json
// @Param criteria body services.SelectionCriteria true "Selection criteria"
// @Param limit query int false "Maximum number of contractors to return" default(5)
// @Success 200 {array} services.ContractorMatch
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /maintenance/contractors/find-best [post]
func (h *ContractorHandler) FindBestContractors(c *gin.Context) {
	var criteria services.SelectionCriteria
	if err := c.ShouldBindJSON(&criteria); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid selection criteria", err)
		return
	}

	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "5"))
	if limit > 20 {
		limit = 20 // Cap the limit
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not identified", nil)
		return
	}

	tenantIDParsed, ok := tenantID.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", nil)
		return
	}

	matches, err := h.contractorSelectionService.FindBestContractors(c.Request.Context(), criteria, tenantIDParsed, limit)
	if err != nil {
		sendMaintenanceServiceError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", matches)
}

// GetContractorPerformanceMetrics gets performance metrics for a contractor
// @Summary Get contractor performance metrics
// @Description Get detailed performance metrics for a specific contractor
// @Tags Contractors
// @Produce json
// @Param id path string true "Contractor ID"
// @Success 200 {object} services.ContractorPerformanceMetrics
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /maintenance/contractors/{id}/performance [get]
func (h *ContractorHandler) GetContractorPerformanceMetrics(c *gin.Context) {
	contractorID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid contractor ID", err)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not identified", nil)
		return
	}

	tenantIDParsed, ok := tenantID.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", nil)
		return
	}

	metrics, err := h.contractorSelectionService.GetContractorPerformanceMetrics(c.Request.Context(), contractorID, tenantIDParsed)
	if err != nil {
		sendMaintenanceServiceError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", metrics)
}

// GeneratePerformanceReport generates a comprehensive contractor performance report
// @Summary Generate contractor performance report
// @Description Generate a detailed performance report for all contractors
// @Tags Contractors
// @Accept json
// @Produce json
// @Param request body services.PerformanceReportRequest true "Report criteria"
// @Success 200 {object} services.ContractorPerformanceReport
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /maintenance/contractors/performance-report [post]
func (h *ContractorHandler) GeneratePerformanceReport(c *gin.Context) {
	var request services.PerformanceReportRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid report request", err)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not identified", nil)
		return
	}

	tenantIDParsed, ok := tenantID.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", nil)
		return
	}

	report, err := h.contractorPerformanceService.GeneratePerformanceReport(c.Request.Context(), request, tenantIDParsed)
	if err != nil {
		sendMaintenanceServiceError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", report)
}

// GenerateContractorAlerts generates alerts for contractors that need attention
// @Summary Generate contractor alerts
// @Description Generate alerts for contractors with performance or compliance issues
// @Tags Contractors
// @Produce json
// @Success 200 {array} services.ContractorAlert
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /maintenance/contractors/alerts [get]
func (h *ContractorHandler) GenerateContractorAlerts(c *gin.Context) {
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not identified", nil)
		return
	}

	tenantIDParsed, ok := tenantID.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", nil)
		return
	}

	alerts, err := h.contractorPerformanceService.GenerateContractorAlerts(c.Request.Context(), tenantIDParsed)
	if err != nil {
		sendMaintenanceServiceError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", alerts)
}

// StartContractorOnboarding initiates contractor onboarding process
// @Summary Start contractor onboarding
// @Description Begin the contractor onboarding and verification process
// @Tags Contractors
// @Accept json
// @Produce json
// @Param request body services.ContractorOnboardingRequest true "Onboarding request"
// @Success 201 {object} services.ContractorOnboarding
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /maintenance/contractors/onboarding [post]
func (h *ContractorHandler) StartContractorOnboarding(c *gin.Context) {
	var request services.ContractorOnboardingRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid onboarding request", err)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not identified", nil)
		return
	}

	tenantIDParsed, ok := tenantID.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", nil)
		return
	}

	onboarding, err := h.contractorOnboardingService.StartOnboarding(c.Request.Context(), &request, tenantIDParsed)
	if err != nil {
		sendMaintenanceServiceError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusCreated, "Contractor onboarding started successfully", onboarding)
}

// GetOnboardingStatus gets the status of contractor onboarding
// @Summary Get onboarding status
// @Description Get the current status of a contractor onboarding process
// @Tags Contractors
// @Produce json
// @Param id path string true "Onboarding ID"
// @Success 200 {object} services.ContractorOnboarding
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /maintenance/contractors/onboarding/{id} [get]
func (h *ContractorHandler) GetOnboardingStatus(c *gin.Context) {
	onboardingID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid onboarding ID", err)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not identified", nil)
		return
	}

	tenantIDParsed, ok := tenantID.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", nil)
		return
	}

	onboarding, err := h.contractorOnboardingService.GetOnboardingStatus(c.Request.Context(), onboardingID, tenantIDParsed)
	if err != nil {
		sendMaintenanceServiceError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", onboarding)
}

// AdvanceOnboardingStage advances contractor onboarding to next stage
// @Summary Advance onboarding stage
// @Description Move contractor onboarding to the next stage in the process
// @Tags Contractors
// @Accept json
// @Produce json
// @Param id path string true "Onboarding ID"
// @Param request body object true "Advancement request" SchemaExample({"comments": "Documents verified successfully"})
// @Success 200 {object} services.ContractorOnboarding
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /maintenance/contractors/onboarding/{id}/advance [post]
func (h *ContractorHandler) AdvanceOnboardingStage(c *gin.Context) {
	onboardingID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid onboarding ID", err)
		return
	}

	var request struct {
		Comments string `json:"comments"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	userID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	userIDParsed, ok := userID.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID format", nil)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not identified", nil)
		return
	}

	tenantIDParsed, ok := tenantID.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", nil)
		return
	}

	onboarding, err := h.contractorOnboardingService.AdvanceOnboardingStage(c.Request.Context(), onboardingID, userIDParsed, request.Comments, tenantIDParsed)
	if err != nil {
		sendMaintenanceServiceError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", onboarding)
}

// RejectOnboarding rejects a contractor onboarding application
// @Summary Reject onboarding
// @Description Reject a contractor onboarding application with reason
// @Tags Contractors
// @Accept json
// @Produce json
// @Param id path string true "Onboarding ID"
// @Param request body object true "Rejection request" SchemaExample({"reason": "Insufficient insurance coverage"})
// @Success 200 {object} services.ContractorOnboarding
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /maintenance/contractors/onboarding/{id}/reject [post]
func (h *ContractorHandler) RejectOnboarding(c *gin.Context) {
	onboardingID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid onboarding ID", err)
		return
	}

	var request struct {
		Reason string `json:"reason" binding:"required"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	userID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	userIDParsed, ok := userID.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID format", nil)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not identified", nil)
		return
	}

	tenantIDParsed, ok := tenantID.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", nil)
		return
	}

	onboarding, err := h.contractorOnboardingService.RejectOnboarding(c.Request.Context(), onboardingID, userIDParsed, request.Reason, tenantIDParsed)
	if err != nil {
		sendMaintenanceServiceError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", onboarding)
}

// ListPendingOnboardings lists all pending contractor onboarding applications
// @Summary List pending onboardings
// @Description Get all contractor onboarding applications awaiting review
// @Tags Contractors
// @Produce json
// @Success 200 {array} services.ContractorOnboarding
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /maintenance/contractors/onboarding/pending [get]
func (h *ContractorHandler) ListPendingOnboardings(c *gin.Context) {
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not identified", nil)
		return
	}

	tenantIDParsed, ok := tenantID.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", nil)
		return
	}

	onboardings, err := h.contractorOnboardingService.ListPendingOnboardings(c.Request.Context(), tenantIDParsed)
	if err != nil {
		sendMaintenanceServiceError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", onboardings)
}