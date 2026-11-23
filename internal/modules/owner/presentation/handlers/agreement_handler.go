package handlers

import (
	"context"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"

	"maagi/internal/modules/owner/application/services"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// AgreementServiceInterface defines the interface that agreement services must implement
type AgreementServiceInterface interface {
	CreateAgreement(ctx context.Context, req services.CreateAgreementRequest, userID, tenantID domain.ID) (*services.AgreementResponse, error)
	GetAgreement(ctx context.Context, agreementID, userID, tenantID domain.ID) (*services.AgreementResponse, error)
	UpdateAgreement(ctx context.Context, agreementID domain.ID, req services.UpdateAgreementRequest, userID, tenantID domain.ID) (*services.AgreementResponse, error)
	DeleteAgreement(ctx context.Context, agreementID, userID, tenantID domain.ID) error
	ListAgreements(ctx context.Context, tenantID domain.ID, req services.ListAgreementsRequest) (*services.AgreementsResponse, error)
	GetAgreementsByOwner(ctx context.Context, ownerID, tenantID domain.ID, page, limit int) (*services.AgreementsResponse, error)
	SubmitAgreementForSignature(ctx context.Context, agreementID, userID, tenantID domain.ID) (*services.AgreementResponse, error)
	SignAgreementByOwner(ctx context.Context, agreementID, userID, tenantID domain.ID, req services.SignAgreementRequest) (*services.AgreementResponse, error)
	SignAgreementByAgency(ctx context.Context, agreementID, userID, tenantID domain.ID, req services.SignAgreementRequest) (*services.AgreementResponse, error)
	TerminateAgreement(ctx context.Context, agreementID, userID, tenantID domain.ID, req services.TerminateAgreementRequest) (*services.AgreementResponse, error)
	GetExpiringAgreements(ctx context.Context, tenantID domain.ID, days int) ([]services.AgreementResponse, error)
	AddPropertyToAgreement(ctx context.Context, agreementID, propertyID, userID, tenantID domain.ID) (*services.AgreementResponse, error)
	RemovePropertyFromAgreement(ctx context.Context, agreementID, propertyID, userID, tenantID domain.ID) (*services.AgreementResponse, error)
	CalculateManagementFee(ctx context.Context, agreementID, tenantID domain.ID, rentalAmount float64) (float64, error)
}

type AgreementHandler struct {
	agreementService AgreementServiceInterface
}

func NewAgreementHandler(agreementService AgreementServiceInterface) *AgreementHandler {
	return &AgreementHandler{
		agreementService: agreementService,
	}
}

// CreateAgreement creates a new management agreement
func (h *AgreementHandler) CreateAgreement(c *gin.Context) {
	var req services.CreateAgreementRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	// Get user context
	userID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	userIDParsed, err := presentation.ParseIDFromContext(userID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID format", err)
		return
	}

	tenantIDParsed, err := presentation.ParseIDFromContext(tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", err)
		return
	}

	response, err := h.agreementService.CreateAgreement(c.Request.Context(), req, userIDParsed, tenantIDParsed)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to create agreement", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusCreated, "Agreement created successfully", response)
}

// GetAgreement retrieves an agreement by ID
func (h *AgreementHandler) GetAgreement(c *gin.Context) {
	agreementID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid agreement ID", err)
		return
	}

	// Get user context
	userID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	userIDParsed, err := presentation.ParseIDFromContext(userID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID format", err)
		return
	}

	tenantIDParsed, err := presentation.ParseIDFromContext(tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", err)
		return
	}

	response, err := h.agreementService.GetAgreement(c.Request.Context(), agreementID, userIDParsed, tenantIDParsed)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusNotFound, "Agreement not found", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Agreement retrieved successfully", response)
}

// UpdateAgreement updates an existing agreement
// PatchAgreement is the PATCH /agreements/:id dispatcher (no action verbs in
// URLs — API item 6). It peeks `action` and routes to the matching lifecycle
// handler, or a partial update when absent. Supersedes the
// POST /agreements/:id/{submit,sign/owner,sign/agency,terminate} routes.
//
// @Summary Update agreement or perform a lifecycle action
// @Description PATCH with `{"action":"submit|sign_owner|sign_agency|terminate"}` to transition; omit `action` for a partial update.
// @Tags Owner Agreements
// @Accept json
// @Produce json
// @Param id path string true "Agreement ID"
// @Success 200 {object} presentation.APIResponse
// @Router /agreements/{id} [patch]
func (h *AgreementHandler) PatchAgreement(c *gin.Context) {
	var peek struct {
		Action string `json:"action"`
	}
	if err := c.ShouldBindBodyWith(&peek, binding.JSON); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}
	switch peek.Action {
	case "":
		h.UpdateAgreement(c)
	case "submit":
		h.SubmitAgreementForSignature(c)
	case "sign_owner":
		h.SignAgreementByOwner(c)
	case "sign_agency":
		h.SignAgreementByAgency(c)
	case "terminate":
		h.TerminateAgreement(c)
	default:
		presentation.SendErrorResponse(c, http.StatusBadRequest,
			"Invalid action; expected submit, sign_owner, sign_agency, or terminate", nil)
	}
}

func (h *AgreementHandler) UpdateAgreement(c *gin.Context) {
	agreementID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid agreement ID", err)
		return
	}

	var req services.UpdateAgreementRequest
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	// Get user context
	userID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	userIDParsed, err := presentation.ParseIDFromContext(userID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID format", err)
		return
	}

	tenantIDParsed, err := presentation.ParseIDFromContext(tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", err)
		return
	}

	response, err := h.agreementService.UpdateAgreement(c.Request.Context(), agreementID, req, userIDParsed, tenantIDParsed)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to update agreement", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Agreement updated successfully", response)
}

// DeleteAgreement deletes an agreement (soft delete)
func (h *AgreementHandler) DeleteAgreement(c *gin.Context) {
	agreementID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid agreement ID", err)
		return
	}

	// Get user context
	userID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	userIDParsed, err := presentation.ParseIDFromContext(userID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID format", err)
		return
	}

	tenantIDParsed, err := presentation.ParseIDFromContext(tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", err)
		return
	}

	err = h.agreementService.DeleteAgreement(c.Request.Context(), agreementID, userIDParsed, tenantIDParsed)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to delete agreement", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Agreement deleted successfully", nil)
}

// ListAgreements lists agreements with pagination and filtering
func (h *AgreementHandler) ListAgreements(c *gin.Context) {
	// Parse query parameters
	var req services.ListAgreementsRequest
	
	req.AgreementType = c.Query("agreement_type")
	req.Status = c.Query("status")
	req.Search = c.Query("search")
	req.SortBy = c.Query("sort_by")
	req.SortOrder = c.Query("sort_order")

	if ownerID := c.Query("owner_id"); ownerID != "" {
		if id, err := domain.ParseID(ownerID); err == nil {
			req.OwnerID = &id
		}
	}

	if propertyID := c.Query("property_id"); propertyID != "" {
		if id, err := domain.ParseID(propertyID); err == nil {
			req.PropertyID = &id
		}
	}

	if signedOnlyStr := c.Query("signed_only"); signedOnlyStr != "" {
		if signedOnly, err := strconv.ParseBool(signedOnlyStr); err == nil {
			req.SignedOnly = &signedOnly
		}
	}

	if expiringInDaysStr := c.Query("expiring_in_days"); expiringInDaysStr != "" {
		if days, err := strconv.Atoi(expiringInDaysStr); err == nil {
			req.ExpiringInDays = &days
		}
	}

	// Parse pagination
	req.Page = 1
	req.Limit = 20

	if pageStr := c.Query("page"); pageStr != "" {
		if page, err := strconv.Atoi(pageStr); err == nil && page > 0 {
			req.Page = page
		}
	}

	if limitStr := c.Query("limit"); limitStr != "" {
		if limit, err := strconv.Atoi(limitStr); err == nil && limit > 0 && limit <= 100 {
			req.Limit = limit
		}
	}

	// Get tenant context
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	tenantIDParsed, err := presentation.ParseIDFromContext(tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", err)
		return
	}

	response, err := h.agreementService.ListAgreements(c.Request.Context(), tenantIDParsed, req)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to list agreements", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Agreements retrieved successfully", response)
}

// GetAgreementsByOwner gets agreements for a specific owner
func (h *AgreementHandler) GetAgreementsByOwner(c *gin.Context) {
	ownerID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid owner ID", err)
		return
	}

	// Parse pagination
	page := 1
	limit := 20

	if pageStr := c.Query("page"); pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}

	if limitStr := c.Query("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 100 {
			limit = l
		}
	}

	// Get tenant context
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	tenantIDParsed, err := presentation.ParseIDFromContext(tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", err)
		return
	}

	response, err := h.agreementService.GetAgreementsByOwner(c.Request.Context(), ownerID, tenantIDParsed, page, limit)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get agreements by owner", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Owner agreements retrieved successfully", response)
}

// SubmitAgreementForSignature submits an agreement for signature
func (h *AgreementHandler) SubmitAgreementForSignature(c *gin.Context) {
	agreementID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid agreement ID", err)
		return
	}

	// Get user context
	userID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	userIDParsed, err := presentation.ParseIDFromContext(userID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID format", err)
		return
	}

	tenantIDParsed, err := presentation.ParseIDFromContext(tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", err)
		return
	}

	response, err := h.agreementService.SubmitAgreementForSignature(c.Request.Context(), agreementID, userIDParsed, tenantIDParsed)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to submit agreement for signature", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Agreement submitted for signature successfully", response)
}

// SignAgreementByOwner records owner's signature
func (h *AgreementHandler) SignAgreementByOwner(c *gin.Context) {
	agreementID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid agreement ID", err)
		return
	}

	var req services.SignAgreementRequest
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	// Get user context
	userID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	userIDParsed, err := presentation.ParseIDFromContext(userID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID format", err)
		return
	}

	tenantIDParsed, err := presentation.ParseIDFromContext(tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", err)
		return
	}

	response, err := h.agreementService.SignAgreementByOwner(c.Request.Context(), agreementID, userIDParsed, tenantIDParsed, req)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to sign agreement", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Agreement signed by owner successfully", response)
}

// SignAgreementByAgency records agency's signature
func (h *AgreementHandler) SignAgreementByAgency(c *gin.Context) {
	agreementID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid agreement ID", err)
		return
	}

	var req services.SignAgreementRequest
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	// Get user context
	userID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	userIDParsed, err := presentation.ParseIDFromContext(userID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID format", err)
		return
	}

	tenantIDParsed, err := presentation.ParseIDFromContext(tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", err)
		return
	}

	response, err := h.agreementService.SignAgreementByAgency(c.Request.Context(), agreementID, userIDParsed, tenantIDParsed, req)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to sign agreement", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Agreement signed by agency successfully", response)
}

// TerminateAgreement terminates an active agreement
func (h *AgreementHandler) TerminateAgreement(c *gin.Context) {
	agreementID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid agreement ID", err)
		return
	}

	var req services.TerminateAgreementRequest
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	// Get user context
	userID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	userIDParsed, err := presentation.ParseIDFromContext(userID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID format", err)
		return
	}

	tenantIDParsed, err := presentation.ParseIDFromContext(tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", err)
		return
	}

	response, err := h.agreementService.TerminateAgreement(c.Request.Context(), agreementID, userIDParsed, tenantIDParsed, req)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to terminate agreement", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Agreement terminated successfully", response)
}

// GetExpiringAgreements gets agreements expiring within specified days
func (h *AgreementHandler) GetExpiringAgreements(c *gin.Context) {
	days := 30 // default to 30 days

	if daysStr := c.Query("days"); daysStr != "" {
		if d, err := strconv.Atoi(daysStr); err == nil && d > 0 {
			days = d
		}
	}

	// Get tenant context
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	tenantIDParsed, err := presentation.ParseIDFromContext(tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", err)
		return
	}

	response, err := h.agreementService.GetExpiringAgreements(c.Request.Context(), tenantIDParsed, days)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get expiring agreements", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Expiring agreements retrieved successfully", response)
}

// CalculateManagementFee calculates management fee for rental amount
func (h *AgreementHandler) CalculateManagementFee(c *gin.Context) {
	agreementID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid agreement ID", err)
		return
	}

	rentalAmountStr := c.Query("rental_amount")
	if rentalAmountStr == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Rental amount is required", nil)
		return
	}

	rentalAmount, err := strconv.ParseFloat(rentalAmountStr, 64)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid rental amount", err)
		return
	}

	// Get tenant context
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	tenantIDParsed, err := presentation.ParseIDFromContext(tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", err)
		return
	}

	fee, err := h.agreementService.CalculateManagementFee(c.Request.Context(), agreementID, tenantIDParsed, rentalAmount)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to calculate management fee", err)
		return
	}

	response := map[string]interface{}{
		"rental_amount":    rentalAmount,
		"management_fee":   fee,
		"net_amount":       rentalAmount - fee,
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Management fee calculated successfully", response)
}