package handlers

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"

	"maagi/internal/modules/tax/application/services"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// ConsolidatedTaxHandler provides HTTP handlers for the consolidated tax system
// with proper tenant isolation and property manager access control
type ConsolidatedTaxHandler struct {
	taxService *services.ConsolidatedTaxService
	validator  *validator.Validate
}

func NewConsolidatedTaxHandler(taxService *services.ConsolidatedTaxService) *ConsolidatedTaxHandler {
	return &ConsolidatedTaxHandler{
		taxService: taxService,
		validator:  validator.New(),
	}
}

// Tax Account Handlers

// @Summary Create Tax Account
// @Description Create a new tax account for a property with tenant isolation
// @Tags Tax Management
// @Accept json
// @Produce json
// @Param request body services.CreateTaxAccountRequest true "Tax Account Request"
// @Success 201 {object} services.TaxAccountResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /api/v1/tax/accounts [post]
func (h *ConsolidatedTaxHandler) CreateTaxAccount(c *gin.Context) {
	var req services.CreateTaxAccountRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.HandleValidationError(c, err)
		return
	}

	if err := h.validator.Struct(&req); err != nil {
		presentation.HandleValidationError(c, err)
		return
	}

	userID, tenantID, err := h.extractUserAndTenant(c)
	if err != nil {
		presentation.HandleError(c, http.StatusUnauthorized, err.Error(), err)
		return
	}

	account, err := h.taxService.CreateTaxAccount(c.Request.Context(), req, userID, tenantID)
	if err != nil {
		presentation.HandleError(c, http.StatusInternalServerError, "Failed to create tax account", err)
		return
	}

	presentation.HandleSuccess(c, http.StatusCreated, "Tax account created successfully", account)
}

// @Summary Get Tax Account
// @Description Get a tax account by ID with tenant validation
// @Tags Tax Management
// @Accept json
// @Produce json
// @Param id path string true "Tax Account ID"
// @Success 200 {object} services.TaxAccountResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Router /api/v1/tax/accounts/{id} [get]
func (h *ConsolidatedTaxHandler) GetTaxAccount(c *gin.Context) {
	id, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.HandleError(c, http.StatusBadRequest, "Invalid tax account ID", err)
		return
	}

	_, tenantID, err := h.extractUserAndTenant(c)
	if err != nil {
		presentation.HandleError(c, http.StatusUnauthorized, err.Error(), err)
		return
	}

	account, err := h.taxService.GetTaxAccount(c.Request.Context(), id, tenantID)
	if err != nil {
		presentation.HandleError(c, http.StatusNotFound, "Tax account not found", err)
		return
	}

	presentation.HandleSuccess(c, http.StatusOK, "Tax account retrieved successfully", account)
}

// @Summary List Tax Accounts by Owner
// @Description Get tax accounts for a specific owner with optional property manager filtering
// @Tags Tax Management
// @Accept json
// @Produce json
// @Param owner_id path string true "Owner ID"
// @Param property_manager_id query string false "Property Manager ID for access control"
// @Param limit query int false "Limit" default(10)
// @Param offset query int false "Offset" default(0)
// @Success 200 {object} presentation.PaginatedResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Router /api/v1/tax/accounts/owner/{owner_id} [get]
func (h *ConsolidatedTaxHandler) ListTaxAccountsByOwner(c *gin.Context) {
	ownerID, err := sharedDomain.ParseID(c.Param("owner_id"))
	if err != nil {
		presentation.HandleError(c, http.StatusBadRequest, "Invalid owner ID", err)
		return
	}

	_, tenantID, err := h.extractUserAndTenant(c)
	if err != nil {
		presentation.HandleError(c, http.StatusUnauthorized, err.Error(), err)
		return
	}

	// Parse optional property manager ID
	var propertyManagerID *sharedDomain.ID
	if pmID := c.Query("property_manager_id"); pmID != "" {
		parsed, err := sharedDomain.ParseID(pmID)
		if err != nil {
			presentation.HandleError(c, http.StatusBadRequest, "Invalid property manager ID", err)
			return
		}
		propertyManagerID = &parsed
	}

	// Parse pagination parameters
	var pp presentation.PaginationParams
	if err := c.ShouldBindQuery(&pp); err != nil {
		presentation.HandleError(c, http.StatusBadRequest, "Invalid pagination parameters", err)
		return
	}
	pp.Defaults()

	accounts, total, err := h.taxService.ListTaxAccountsByOwner(
		c.Request.Context(), ownerID, tenantID, propertyManagerID, pp.PageSize, pp.Offset())
	if err != nil {
		presentation.HandleError(c, http.StatusInternalServerError, "Failed to list tax accounts", err)
		return
	}

	presentation.SendPaginatedResponse(c, "Tax accounts retrieved successfully",
		accounts, total, pp.Page, pp.PageSize)
}

// @Summary Assign Property Manager
// @Description Assign a property manager to a tax account
// @Tags Tax Management
// @Accept json
// @Produce json
// @Param tax_account_id path string true "Tax Account ID"
// @Param property_manager_id path string true "Property Manager ID"
// @Success 200 {object} presentation.SuccessResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /api/v1/tax/accounts/{tax_account_id}/assign-manager/{property_manager_id} [post]
func (h *ConsolidatedTaxHandler) AssignPropertyManager(c *gin.Context) {
	taxAccountID, err := sharedDomain.ParseID(c.Param("tax_account_id"))
	if err != nil {
		presentation.HandleError(c, http.StatusBadRequest, "Invalid tax account ID", err)
		return
	}

	propertyManagerID, err := sharedDomain.ParseID(c.Param("property_manager_id"))
	if err != nil {
		presentation.HandleError(c, http.StatusBadRequest, "Invalid property manager ID", err)
		return
	}

	userID, tenantID, err := h.extractUserAndTenant(c)
	if err != nil {
		presentation.HandleError(c, http.StatusUnauthorized, err.Error(), err)
		return
	}

	if err := h.taxService.AssignPropertyManager(c.Request.Context(), taxAccountID, propertyManagerID, tenantID, userID); err != nil {
		presentation.HandleError(c, http.StatusInternalServerError, "Failed to assign property manager", err)
		return
	}

	presentation.HandleSuccess(c, http.StatusOK, "Property manager assigned successfully", nil)
}

// Property Tax Assessment Handlers

// @Summary Create Property Tax Assessment
// @Description Create a new property tax assessment with tenant validation
// @Tags Tax Management
// @Accept json
// @Produce json
// @Param request body services.CreatePropertyTaxAssessmentRequest true "Assessment Request"
// @Success 201 {object} services.PropertyTaxAssessmentResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /api/v1/tax/assessments [post]
func (h *ConsolidatedTaxHandler) CreatePropertyTaxAssessment(c *gin.Context) {
	var req services.CreatePropertyTaxAssessmentRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.HandleValidationError(c, err)
		return
	}

	if err := h.validator.Struct(&req); err != nil {
		presentation.HandleValidationError(c, err)
		return
	}

	userID, tenantID, err := h.extractUserAndTenant(c)
	if err != nil {
		presentation.HandleError(c, http.StatusUnauthorized, err.Error(), err)
		return
	}

	assessment, err := h.taxService.CreatePropertyTaxAssessment(c.Request.Context(), req, userID, tenantID)
	if err != nil {
		presentation.HandleError(c, http.StatusInternalServerError, "Failed to create tax assessment", err)
		return
	}

	presentation.HandleSuccess(c, http.StatusCreated, "Tax assessment created successfully", assessment)
}

// @Summary Get Property Tax Assessment
// @Description Get a property tax assessment by ID with tenant validation
// @Tags Tax Management
// @Accept json
// @Produce json
// @Param id path string true "Assessment ID"
// @Success 200 {object} services.PropertyTaxAssessmentResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Router /api/v1/tax/assessments/{id} [get]
func (h *ConsolidatedTaxHandler) GetPropertyTaxAssessment(c *gin.Context) {
	id, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.HandleError(c, http.StatusBadRequest, "Invalid assessment ID", err)
		return
	}

	_, tenantID, err := h.extractUserAndTenant(c)
	if err != nil {
		presentation.HandleError(c, http.StatusUnauthorized, err.Error(), err)
		return
	}

	assessment, err := h.taxService.GetPropertyTaxAssessment(c.Request.Context(), id, tenantID)
	if err != nil {
		presentation.HandleError(c, http.StatusNotFound, "Tax assessment not found", err)
		return
	}

	presentation.HandleSuccess(c, http.StatusOK, "Tax assessment retrieved successfully", assessment)
}

// @Summary List Tax Assessments by Owner
// @Description Get tax assessments for a specific owner with optional property manager filtering
// @Tags Tax Management
// @Accept json
// @Produce json
// @Param owner_id path string true "Owner ID"
// @Param property_manager_id query string false "Property Manager ID for access control"
// @Param limit query int false "Limit" default(10)
// @Param offset query int false "Offset" default(0)
// @Success 200 {object} presentation.PaginatedResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Router /api/v1/tax/assessments/owner/{owner_id} [get]
func (h *ConsolidatedTaxHandler) ListPropertyTaxAssessmentsByOwner(c *gin.Context) {
	ownerID, err := sharedDomain.ParseID(c.Param("owner_id"))
	if err != nil {
		presentation.HandleError(c, http.StatusBadRequest, "Invalid owner ID", err)
		return
	}

	_, tenantID, err := h.extractUserAndTenant(c)
	if err != nil {
		presentation.HandleError(c, http.StatusUnauthorized, err.Error(), err)
		return
	}

	// Parse optional property manager ID
	var propertyManagerID *sharedDomain.ID
	if pmID := c.Query("property_manager_id"); pmID != "" {
		parsed, err := sharedDomain.ParseID(pmID)
		if err != nil {
			presentation.HandleError(c, http.StatusBadRequest, "Invalid property manager ID", err)
			return
		}
		propertyManagerID = &parsed
	}

	// Parse pagination parameters
	var pp presentation.PaginationParams
	if err := c.ShouldBindQuery(&pp); err != nil {
		presentation.HandleError(c, http.StatusBadRequest, "Invalid pagination parameters", err)
		return
	}
	pp.Defaults()

	assessments, total, err := h.taxService.ListPropertyTaxAssessmentsByOwner(
		c.Request.Context(), ownerID, tenantID, propertyManagerID, pp.PageSize, pp.Offset())
	if err != nil {
		presentation.HandleError(c, http.StatusInternalServerError, "Failed to list tax assessments", err)
		return
	}

	presentation.SendPaginatedResponse(c, "Tax assessments retrieved successfully",
		assessments, total, pp.Page, pp.PageSize)
}

// Property Manager Dashboard Handlers

// @Summary Get Property Manager Tax Dashboard
// @Description Get comprehensive tax management dashboard for property manager
// @Tags Tax Management
// @Accept json
// @Produce json
// @Param property_manager_id path string true "Property Manager ID"
// @Success 200 {object} services.PropertyManagerDashboardResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /api/v1/tax/property-manager/{property_manager_id}/dashboard [get]
func (h *ConsolidatedTaxHandler) GetPropertyManagerTaxDashboard(c *gin.Context) {
	propertyManagerID, err := sharedDomain.ParseID(c.Param("property_manager_id"))
	if err != nil {
		presentation.HandleError(c, http.StatusBadRequest, "Invalid property manager ID", err)
		return
	}

	_, tenantID, err := h.extractUserAndTenant(c)
	if err != nil {
		presentation.HandleError(c, http.StatusUnauthorized, err.Error(), err)
		return
	}

	dashboard, err := h.taxService.GetPropertyManagerDashboard(c.Request.Context(), propertyManagerID, tenantID)
	if err != nil {
		presentation.HandleError(c, http.StatusInternalServerError, "Failed to get property manager dashboard", err)
		return
	}

	presentation.HandleSuccess(c, http.StatusOK, "Property manager dashboard retrieved successfully", dashboard)
}

// @Summary Get Owner Tax Summary for Property Manager
// @Description Get detailed tax summary for a specific owner (property manager access)
// @Tags Tax Management
// @Accept json
// @Produce json
// @Param property_manager_id path string true "Property Manager ID"
// @Param owner_id path string true "Owner ID"
// @Param year query int false "Tax Year" default(2024)
// @Success 200 {object} presentation.SuccessResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Router /api/v1/tax/property-manager/{property_manager_id}/owner/{owner_id}/summary [get]
func (h *ConsolidatedTaxHandler) GetOwnerTaxSummaryForPropertyManager(c *gin.Context) {
	propertyManagerID, err := sharedDomain.ParseID(c.Param("property_manager_id"))
	if err != nil {
		presentation.HandleError(c, http.StatusBadRequest, "Invalid property manager ID", err)
		return
	}

	ownerID, err := sharedDomain.ParseID(c.Param("owner_id"))
	if err != nil {
		presentation.HandleError(c, http.StatusBadRequest, "Invalid owner ID", err)
		return
	}

	_, tenantID, err := h.extractUserAndTenant(c)
	if err != nil {
		presentation.HandleError(c, http.StatusUnauthorized, err.Error(), err)
		return
	}

	// Parse year parameter
	year := c.Query("year")
	if year == "" {
		year = "2024"
	}
	yearInt, err := strconv.Atoi(year)
	if err != nil {
		presentation.HandleError(c, http.StatusBadRequest, "Invalid year parameter", err)
		return
	}

	// Get tax accounts to verify property manager access
	accounts, _, err := h.taxService.ListTaxAccountsByOwner(
		c.Request.Context(), ownerID, tenantID, &propertyManagerID, 100, 0)
	if err != nil {
		presentation.HandleError(c, http.StatusInternalServerError, "Failed to verify access", err)
		return
	}

	if len(accounts) == 0 {
		presentation.HandleError(c, http.StatusForbidden, "Property manager does not have access to this owner's tax accounts", nil)
		return
	}

	// Get assessments for this owner (with property manager filter)
	assessments, _, err := h.taxService.ListPropertyTaxAssessmentsByOwner(
		c.Request.Context(), ownerID, tenantID, &propertyManagerID, 100, 0)
	if err != nil {
		presentation.HandleError(c, http.StatusInternalServerError, "Failed to get tax assessments", err)
		return
	}

	// Calculate summary
	var totalAssessed, totalPaid, totalOwed int64
	var overdueCount int
	propertyCount := len(accounts)

	for _, assessment := range assessments {
		if assessment.TaxYear == yearInt {
			totalAssessed += assessment.FinalTaxAmount.Amount
			totalPaid += assessment.TotalPaid.Amount
			totalOwed += assessment.BalanceDue.Amount
			if assessment.PaymentStatus == "overdue" || assessment.PaymentStatus == "delinquent" {
				overdueCount++
			}
		}
	}

	summary := map[string]interface{}{
		"owner_id":       ownerID,
		"property_count": propertyCount,
		"total_assessed": totalAssessed,
		"total_paid":     totalPaid,
		"total_owed":     totalOwed,
		"overdue_count":  overdueCount,
		"year":           yearInt,
		"assessments":    assessments,
	}

	presentation.HandleSuccess(c, http.StatusOK, "Owner tax summary retrieved successfully", summary)
}

// Security and Access Control Handlers

// @Summary Validate Property Manager Access
// @Description Validate that a property manager has access to a specific tax account
// @Tags Tax Management
// @Accept json
// @Produce json
// @Param tax_account_id path string true "Tax Account ID"
// @Param property_manager_id path string true "Property Manager ID"
// @Success 200 {object} presentation.SuccessResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 403 {object} presentation.APIErrorResponse
// @Router /api/v1/tax/accounts/{tax_account_id}/validate-access/{property_manager_id} [get]
func (h *ConsolidatedTaxHandler) ValidatePropertyManagerAccess(c *gin.Context) {
	taxAccountID, err := sharedDomain.ParseID(c.Param("tax_account_id"))
	if err != nil {
		presentation.HandleError(c, http.StatusBadRequest, "Invalid tax account ID", err)
		return
	}

	propertyManagerID, err := sharedDomain.ParseID(c.Param("property_manager_id"))
	if err != nil {
		presentation.HandleError(c, http.StatusBadRequest, "Invalid property manager ID", err)
		return
	}

	_, tenantID, err := h.extractUserAndTenant(c)
	if err != nil {
		presentation.HandleError(c, http.StatusUnauthorized, err.Error(), err)
		return
	}

	if err := h.taxService.ValidatePropertyManagerAccess(c.Request.Context(), taxAccountID, propertyManagerID, tenantID); err != nil {
		presentation.HandleError(c, http.StatusForbidden, "Access denied", err)
		return
	}

	presentation.HandleSuccess(c, http.StatusOK, "Access validated successfully", map[string]interface{}{
		"tax_account_id":      taxAccountID,
		"property_manager_id": propertyManagerID,
		"has_access":          true,
	})
}

// Helper methods

func (h *ConsolidatedTaxHandler) extractUserAndTenant(c *gin.Context) (sharedDomain.ID, sharedDomain.ID, error) {
	userID, exists := c.Get("user_id")
	if !exists {
		return sharedDomain.ID{}, sharedDomain.ID{}, fmt.Errorf("user not authenticated")
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		return sharedDomain.ID{}, sharedDomain.ID{}, fmt.Errorf("tenant ID required for multi-tenant operation")
	}

	userIDParsed, err := presentation.ParseIDFromContext(userID)
	if err != nil {
		return sharedDomain.ID{}, sharedDomain.ID{}, fmt.Errorf("invalid user ID")
	}

	tenantIDParsed, err := presentation.ParseIDFromContext(tenantID)
	if err != nil {
		return sharedDomain.ID{}, sharedDomain.ID{}, fmt.Errorf("invalid tenant ID")
	}

	return userIDParsed, tenantIDParsed, nil
}

// Additional helper for audit logging
func (h *ConsolidatedTaxHandler) logSecurityEvent(c *gin.Context, eventType, message string, details map[string]interface{}) {
	// In a production system, you would log security events to a dedicated security audit log
	// This could integrate with the event bus to publish security events
	log.Printf("SECURITY_EVENT: %s - %s - Details: %v - IP: %s - UserAgent: %s",
		eventType, message, details, c.ClientIP(), c.GetHeader("User-Agent"))
}

// Tax Dashboard and Declarations Handlers

// @Summary Get Tax Dashboard Summary
// @Description Get agency-wide tax dashboard summary with quarterly collection status
// @Tags Tax Management
// @Accept json
// @Produce json
// @Param year query int false "Tax Year" default(2025)
// @Success 200 {object} services.TaxDashboardSummary
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /api/v1/property-tax/dashboard [get]
func (h *ConsolidatedTaxHandler) GetTaxDashboard(c *gin.Context) {
	_, tenantID, err := h.extractUserAndTenant(c)
	if err != nil {
		presentation.HandleError(c, http.StatusUnauthorized, err.Error(), err)
		return
	}

	// Parse year parameter (default to current year)
	yearStr := c.Query("year")
	year := 2025
	if yearStr != "" {
		if parsed, err := strconv.Atoi(yearStr); err == nil && parsed >= 2020 && parsed <= 2050 {
			year = parsed
		}
	}

	dashboard, err := h.taxService.GetTaxDashboardSummary(c.Request.Context(), year, tenantID)
	if err != nil {
		presentation.HandleError(c, http.StatusInternalServerError, "Failed to get tax dashboard", err)
		return
	}

	presentation.HandleSuccess(c, http.StatusOK, "Tax dashboard retrieved successfully", dashboard)
}

// declarationListData is the standard pagination envelope plus the screen's summary numbers.
type declarationListData struct {
	presentation.PaginatedData
	StatusCounts services.DeclarationStatusCounts `json:"status_counts"`
	TaxCenters   []string                         `json:"tax_centers"`
}

// @Summary List Tax Declarations
// @Description One page of a tax year's declarations with their quarterly installments, filtered, counted and paged on the server. status_counts count every filter except status.
// @Tags Tax Management
// @Accept json
// @Produce json
// @Param year query int false "Tax year (default: current year)"
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size (max 100)" default(20)
// @Param limit query int false "Deprecated: page size, used when page_size is absent"
// @Param offset query int false "Deprecated: row offset, used when page is absent"
// @Param search query string false "Owner name or code, property title or code, declaration number, filing reference or tax centre (accent-insensitive)"
// @Param status query string false "Payment status" Enums(paid, partial, due, overdue)
// @Param quarter query int false "Quarter whose installment is no longer in the future" Enums(1, 2, 3, 4)
// @Param tax_center query string false "Tax centre (exact)"
// @Param legal_status query string false "none, or the case type of an active legal proceeding"
// @Param owner_code query string false "Owner code (exact)"
// @Success 200 {object} presentation.SuccessResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /api/v1/tax/declarations [get]
func (h *ConsolidatedTaxHandler) ListTaxDeclarations(c *gin.Context) {
	_, tenantID, err := h.extractUserAndTenant(c)
	if err != nil {
		presentation.HandleError(c, http.StatusUnauthorized, err.Error(), err)
		return
	}

	q, code := parseDeclarationListQuery(c, time.Now())
	if code != "" {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, code, code, nil)
		return
	}

	result, err := h.taxService.ListTaxDeclarations(c.Request.Context(), q.Filters, tenantID)
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusInternalServerError,
			"tax.declarations.list_failed", "tax.declarations.list_failed", nil)
		log.Printf("list tax declarations: %v", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Tax declarations retrieved successfully", declarationListData{
		PaginatedData: presentation.NewPaginatedData(result.Items, result.Total, q.Page, q.PageSize),
		StatusCounts:  result.StatusCounts,
		TaxCenters:    result.TaxCenters,
	})
}

// @Summary Create Tax Declaration
// @Description Create a new tax declaration for a tax account with annual tax assessment details
// @Tags Tax Management
// @Accept json
// @Produce json
// @Param request body services.CreateTaxDeclarationRequest true "Tax Declaration Request"
// @Success 201 {object} services.TaxDeclarationResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /api/v1/property-tax/declarations [post]
func (h *ConsolidatedTaxHandler) CreateTaxDeclaration(c *gin.Context) {
	var req services.CreateTaxDeclarationRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.HandleValidationError(c, err)
		return
	}

	if err := h.validator.Struct(&req); err != nil {
		presentation.HandleValidationError(c, err)
		return
	}

	userID, tenantID, err := h.extractUserAndTenant(c)
	if err != nil {
		presentation.HandleError(c, http.StatusUnauthorized, err.Error(), err)
		return
	}

	declaration, err := h.taxService.CreateTaxDeclaration(c.Request.Context(), req, userID, tenantID)
	if err != nil {
		presentation.HandleError(c, http.StatusInternalServerError, "Failed to create tax declaration", err)
		return
	}

	presentation.HandleSuccess(c, http.StatusCreated, "Tax declaration created successfully", declaration)
}

// @Summary Get Tax Declaration
// @Description Get a tax declaration by ID with full details including installments
// @Tags Tax Management
// @Accept json
// @Produce json
// @Param id path string true "Tax Declaration ID"
// @Success 200 {object} services.TaxDeclarationResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Router /api/v1/property-tax/declarations/{id} [get]
func (h *ConsolidatedTaxHandler) GetTaxDeclaration(c *gin.Context) {
	id, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.HandleError(c, http.StatusBadRequest, "Invalid declaration ID", err)
		return
	}

	_, tenantID, err := h.extractUserAndTenant(c)
	if err != nil {
		presentation.HandleError(c, http.StatusUnauthorized, err.Error(), err)
		return
	}

	declaration, err := h.taxService.GetTaxDeclaration(c.Request.Context(), id, tenantID)
	if err != nil {
		presentation.HandleError(c, http.StatusNotFound, "Tax declaration not found", err)
		return
	}

	presentation.HandleSuccess(c, http.StatusOK, "Tax declaration retrieved successfully", declaration)
}

// @Summary Delete Tax Declaration
// @Description Delete a tax declaration and its associated installments
// @Tags Tax Management
// @Accept json
// @Produce json
// @Param id path string true "Tax Declaration ID"
// @Success 204 "No Content"
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Router /api/v1/property-tax/declarations/{id} [delete]
func (h *ConsolidatedTaxHandler) DeleteTaxDeclaration(c *gin.Context) {
	id, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.HandleError(c, http.StatusBadRequest, "Invalid declaration ID", err)
		return
	}

	_, tenantID, err := h.extractUserAndTenant(c)
	if err != nil {
		presentation.HandleError(c, http.StatusUnauthorized, err.Error(), err)
		return
	}

	if err := h.taxService.DeleteTaxDeclaration(c.Request.Context(), id, tenantID); err != nil {
		presentation.HandleError(c, http.StatusNotFound, "Failed to delete tax declaration", err)
		return
	}

	c.Status(http.StatusNoContent)
}

// @Summary Bulk Delete Tax Declarations
// @Description Delete multiple tax declarations at once
// @Tags Tax Management
// @Accept json
// @Produce json
// @Param request body BulkDeleteRequest true "IDs to delete"
// @Success 200 {object} BulkDeleteResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Router /api/v1/property-tax/declarations/bulk-delete [post]
func (h *ConsolidatedTaxHandler) BulkDeleteTaxDeclarations(c *gin.Context) {
	var req BulkDeleteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.HandleValidationError(c, err)
		return
	}

	if len(req.IDs) == 0 {
		presentation.HandleError(c, http.StatusBadRequest, "No IDs provided", nil)
		return
	}

	// Parse string IDs to domain.ID
	ids := make([]sharedDomain.ID, 0, len(req.IDs))
	for _, idStr := range req.IDs {
		id, err := sharedDomain.ParseID(idStr)
		if err != nil {
			presentation.HandleError(c, http.StatusBadRequest, fmt.Sprintf("Invalid ID: %s", idStr), err)
			return
		}
		ids = append(ids, id)
	}

	_, tenantID, err := h.extractUserAndTenant(c)
	if err != nil {
		presentation.HandleError(c, http.StatusUnauthorized, err.Error(), err)
		return
	}

	deleted, errors := h.taxService.BulkDeleteTaxDeclarations(c.Request.Context(), ids, tenantID)

	var errorMessages []string
	for _, e := range errors {
		errorMessages = append(errorMessages, e.Error())
	}

	presentation.HandleSuccess(c, http.StatusOK, "Bulk delete completed", BulkDeleteResponse{
		Deleted: deleted,
		Failed:  len(errors),
		Errors:  errorMessages,
	})
}

// BulkDeleteRequest represents a request to delete multiple records
type BulkDeleteRequest struct {
	IDs []string `json:"ids" binding:"required"`
}

// BulkDeleteResponse represents the response from a bulk delete operation
type BulkDeleteResponse struct {
	Deleted int      `json:"deleted"`
	Failed  int      `json:"failed"`
	Errors  []string `json:"errors,omitempty"`
}

// @Summary Record Tax Payment
// @Description Record a new tax payment
// @Tags Tax Management
// @Accept json
// @Produce json
// @Param request body services.CreateTaxPaymentRequest true "Tax Payment Request"
// @Success 201 {object} services.TaxPaymentResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /api/v1/property-tax/payments [post]
func (h *ConsolidatedTaxHandler) RecordTaxPayment(c *gin.Context) {
	var req services.CreateTaxPaymentRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.HandleValidationError(c, err)
		return
	}

	if err := h.validator.Struct(&req); err != nil {
		presentation.HandleValidationError(c, err)
		return
	}

	userID, tenantID, err := h.extractUserAndTenant(c)
	if err != nil {
		presentation.HandleError(c, http.StatusUnauthorized, err.Error(), err)
		return
	}

	payment, err := h.taxService.RecordTaxPayment(c.Request.Context(), req, userID, tenantID)
	if err != nil {
		presentation.HandleError(c, http.StatusInternalServerError, "Failed to record tax payment", err)
		return
	}

	presentation.HandleSuccess(c, http.StatusCreated, "Tax payment recorded successfully", payment)
}

// @Summary List Tax Payments
// @Description Get paginated list of tax payments for the tenant
// @Tags Tax Management
// @Accept json
// @Produce json
// @Param tax_year query int false "Tax year filter"
// @Param start_date query string false "Start date (YYYY-MM-DD)"
// @Param end_date query string false "End date (YYYY-MM-DD)"
// @Param payment_method query string false "Payment method filter"
// @Param limit query int false "Limit" default(50)
// @Param offset query int false "Offset" default(0)
// @Success 200 {object} services.ListTaxPaymentsResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /api/v1/tax/payments [get]
func (h *ConsolidatedTaxHandler) ListTaxPayments(c *gin.Context) {
	_, tenantID, err := h.extractUserAndTenant(c)
	if err != nil {
		presentation.HandleError(c, http.StatusUnauthorized, err.Error(), err)
		return
	}

	filters := services.ListTaxPaymentsFilters{
		Limit:  50,
		Offset: 0,
	}

	// Parse query parameters
	if taxYearStr := c.Query("tax_year"); taxYearStr != "" {
		taxYear, err := strconv.Atoi(taxYearStr)
		if err == nil {
			filters.TaxYear = &taxYear
		}
	}

	if startDate := c.Query("start_date"); startDate != "" {
		filters.StartDate = &startDate
	}

	if endDate := c.Query("end_date"); endDate != "" {
		filters.EndDate = &endDate
	}

	if paymentMethod := c.Query("payment_method"); paymentMethod != "" {
		filters.PaymentMethod = &paymentMethod
	}

	var pp presentation.PaginationParams
	if err := c.ShouldBindQuery(&pp); err != nil {
		presentation.HandleError(c, http.StatusBadRequest, "Invalid pagination parameters", err)
		return
	}
	pp.Defaults()
	filters.Limit = pp.PageSize
	filters.Offset = pp.Offset()

	result, err := h.taxService.ListTaxPayments(c.Request.Context(), filters, tenantID)
	if err != nil {
		presentation.HandleError(c, http.StatusInternalServerError, "Failed to list tax payments", err)
		return
	}

	presentation.SendPaginatedResponse(c, "Tax payments retrieved successfully",
		result.Payments, result.Total, pp.Page, pp.PageSize)
}

// Legal Proceeding Handlers

// @Summary List Legal Proceedings
// @Description Get paginated list of tax-related legal proceedings
// @Tags Tax Management
// @Accept json
// @Produce json
// @Param status query string false "Status filter (open, in_progress, settled, closed, appealed)"
// @Param case_type query string false "Case type filter (audit, appeal, dispute, collection, criminal, lien, foreclosure)"
// @Param tax_account_id query string false "Filter by tax account ID"
// @Param limit query int false "Limit" default(20)
// @Param offset query int false "Offset" default(0)
// @Success 200 {object} presentation.PaginatedResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /api/v1/tax/legal-proceedings [get]
func (h *ConsolidatedTaxHandler) ListLegalProceedings(c *gin.Context) {
	_, tenantID, err := h.extractUserAndTenant(c)
	if err != nil {
		presentation.HandleError(c, http.StatusUnauthorized, err.Error(), err)
		return
	}

	// Parse filters
	filters := services.ListLegalProceedingsFilters{
		Status:   c.Query("status"),
		CaseType: c.Query("case_type"),
	}

	// Parse tax account ID if provided
	if taxAccountIDStr := c.Query("tax_account_id"); taxAccountIDStr != "" {
		taxAccountID, err := sharedDomain.ParseID(taxAccountIDStr)
		if err == nil {
			filters.TaxAccountID = &taxAccountID
		}
	}

	// Parse pagination
	var pp presentation.PaginationParams
	if err := c.ShouldBindQuery(&pp); err != nil {
		presentation.HandleError(c, http.StatusBadRequest, "Invalid pagination parameters", err)
		return
	}
	pp.Defaults()
	filters.Limit = pp.PageSize
	filters.Offset = pp.Offset()

	proceedings, total, err := h.taxService.ListLegalProceedings(c.Request.Context(), filters, tenantID)
	if err != nil {
		presentation.HandleError(c, http.StatusInternalServerError, "Failed to list legal proceedings", err)
		return
	}

	presentation.SendPaginatedResponse(c, "Legal proceedings retrieved successfully",
		proceedings, total, pp.Page, pp.PageSize)
}

// @Summary Create Legal Proceeding
// @Description Create a new tax-related legal proceeding
// @Tags Tax Management
// @Accept json
// @Produce json
// @Param request body services.CreateLegalProceedingRequest true "Legal Proceeding Request"
// @Success 201 {object} services.LegalProceedingResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /api/v1/tax/legal-proceedings [post]
func (h *ConsolidatedTaxHandler) CreateLegalProceeding(c *gin.Context) {
	var req services.CreateLegalProceedingRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.HandleValidationError(c, err)
		return
	}

	if err := h.validator.Struct(&req); err != nil {
		presentation.HandleValidationError(c, err)
		return
	}

	userID, tenantID, err := h.extractUserAndTenant(c)
	if err != nil {
		presentation.HandleError(c, http.StatusUnauthorized, err.Error(), err)
		return
	}

	proceeding, err := h.taxService.CreateLegalProceeding(c.Request.Context(), req, userID, tenantID)
	if err != nil {
		presentation.HandleError(c, http.StatusInternalServerError, "Failed to create legal proceeding", err)
		return
	}

	presentation.HandleSuccess(c, http.StatusCreated, "Legal proceeding created successfully", proceeding)
}

// @Summary Get Legal Proceeding
// @Description Get a legal proceeding by ID
// @Tags Tax Management
// @Accept json
// @Produce json
// @Param id path string true "Legal Proceeding ID"
// @Success 200 {object} services.LegalProceedingResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Router /api/v1/tax/legal-proceedings/{id} [get]
func (h *ConsolidatedTaxHandler) GetLegalProceeding(c *gin.Context) {
	id, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.HandleError(c, http.StatusBadRequest, "Invalid legal proceeding ID", err)
		return
	}

	_, tenantID, err := h.extractUserAndTenant(c)
	if err != nil {
		presentation.HandleError(c, http.StatusUnauthorized, err.Error(), err)
		return
	}

	proceeding, err := h.taxService.GetLegalProceeding(c.Request.Context(), id, tenantID)
	if err != nil {
		presentation.HandleError(c, http.StatusNotFound, "Legal proceeding not found", err)
		return
	}

	presentation.HandleSuccess(c, http.StatusOK, "Legal proceeding retrieved successfully", proceeding)
}

// @Summary Update Legal Proceeding
// @Description Update an existing legal proceeding
// @Tags Tax Management
// @Accept json
// @Produce json
// @Param id path string true "Legal Proceeding ID"
// @Param request body services.UpdateLegalProceedingRequest true "Update Request"
// @Success 200 {object} services.LegalProceedingResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /api/v1/tax/legal-proceedings/{id} [patch]
func (h *ConsolidatedTaxHandler) UpdateLegalProceeding(c *gin.Context) {
	id, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.HandleError(c, http.StatusBadRequest, "Invalid legal proceeding ID", err)
		return
	}

	var req services.UpdateLegalProceedingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.HandleValidationError(c, err)
		return
	}

	userID, tenantID, err := h.extractUserAndTenant(c)
	if err != nil {
		presentation.HandleError(c, http.StatusUnauthorized, err.Error(), err)
		return
	}

	proceeding, err := h.taxService.UpdateLegalProceeding(c.Request.Context(), id, req, userID, tenantID)
	if err != nil {
		presentation.HandleError(c, http.StatusInternalServerError, "Failed to update legal proceeding", err)
		return
	}

	presentation.HandleSuccess(c, http.StatusOK, "Legal proceeding updated successfully", proceeding)
}

// @Summary Delete Legal Proceeding
// @Description Delete a legal proceeding
// @Tags Tax Management
// @Accept json
// @Produce json
// @Param id path string true "Legal Proceeding ID"
// @Success 200 {object} presentation.SuccessResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Router /api/v1/tax/legal-proceedings/{id} [delete]
func (h *ConsolidatedTaxHandler) DeleteLegalProceeding(c *gin.Context) {
	id, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.HandleError(c, http.StatusBadRequest, "Invalid legal proceeding ID", err)
		return
	}

	_, tenantID, err := h.extractUserAndTenant(c)
	if err != nil {
		presentation.HandleError(c, http.StatusUnauthorized, err.Error(), err)
		return
	}

	if err := h.taxService.DeleteLegalProceeding(c.Request.Context(), id, tenantID); err != nil {
		presentation.HandleError(c, http.StatusInternalServerError, "Failed to delete legal proceeding", err)
		return
	}

	presentation.HandleSuccess(c, http.StatusOK, "Legal proceeding deleted successfully", nil)
}

// @Summary Get Legal Proceedings by Tax Account
// @Description Get all legal proceedings for a specific tax account
// @Tags Tax Management
// @Accept json
// @Produce json
// @Param tax_account_id path string true "Tax Account ID"
// @Success 200 {object} presentation.SuccessResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /api/v1/tax/accounts/{tax_account_id}/legal-proceedings [get]
func (h *ConsolidatedTaxHandler) GetLegalProceedingsByTaxAccount(c *gin.Context) {
	taxAccountID, err := sharedDomain.ParseID(c.Param("tax_account_id"))
	if err != nil {
		presentation.HandleError(c, http.StatusBadRequest, "Invalid tax account ID", err)
		return
	}

	_, tenantID, err := h.extractUserAndTenant(c)
	if err != nil {
		presentation.HandleError(c, http.StatusUnauthorized, err.Error(), err)
		return
	}

	proceedings, err := h.taxService.GetLegalProceedingsByTaxAccount(c.Request.Context(), taxAccountID, tenantID)
	if err != nil {
		presentation.HandleError(c, http.StatusInternalServerError, "Failed to get legal proceedings", err)
		return
	}

	presentation.HandleSuccess(c, http.StatusOK, "Legal proceedings retrieved successfully", proceedings)
}

// @Summary Get Legal Proceeding Statistics
// @Description Get statistics about tax-related legal proceedings
// @Tags Tax Management
// @Accept json
// @Produce json
// @Success 200 {object} presentation.SuccessResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /api/v1/tax/legal-proceedings/stats [get]
func (h *ConsolidatedTaxHandler) GetLegalProceedingStats(c *gin.Context) {
	_, tenantID, err := h.extractUserAndTenant(c)
	if err != nil {
		presentation.HandleError(c, http.StatusUnauthorized, err.Error(), err)
		return
	}

	stats, err := h.taxService.GetLegalProceedingStats(c.Request.Context(), tenantID)
	if err != nil {
		presentation.HandleError(c, http.StatusInternalServerError, "Failed to get legal proceeding stats", err)
		return
	}

	presentation.HandleSuccess(c, http.StatusOK, "Legal proceeding statistics retrieved successfully", stats)
}
