package handlers

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"

	"maagi/internal/modules/financial/application/services"
	"maagi/internal/modules/financial/domain"
	"maagi/internal/modules/financial/presentation/dto"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// ─── Service interface (allows mocking in tests) ──────────────────────────────

// PaymentDestinationServiceInterface defines the subset of
// PaymentDestinationService used by PaymentDestinationHandler.
type PaymentDestinationServiceInterface interface {
	Create(ctx context.Context, req services.CreatePaymentDestinationRequest, tenantID, userID sharedDomain.ID) (*domain.PaymentDestination, error)
	GetByID(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.PaymentDestination, error)
	ListByPayee(ctx context.Context, payeeType domain.PayeeType, payeeID, tenantID sharedDomain.ID) ([]*domain.PaymentDestination, error)
	Update(ctx context.Context, id sharedDomain.ID, edits services.UpdatePaymentDestinationRequest, tenantID, userID sharedDomain.ID) (*domain.PaymentDestination, error)
	Verify(ctx context.Context, id sharedDomain.ID, method string, tenantID, userID sharedDomain.ID) (*domain.PaymentDestination, error)
	SoftDelete(ctx context.Context, id, tenantID, userID sharedDomain.ID) error
}

// ─── Handler ──────────────────────────────────────────────────────────────────

// PaymentDestinationHandler handles HTTP requests for the PaymentDestination resource.
type PaymentDestinationHandler struct {
	service PaymentDestinationServiceInterface
}

// NewPaymentDestinationHandler creates a new PaymentDestinationHandler.
func NewPaymentDestinationHandler(service PaymentDestinationServiceInterface) *PaymentDestinationHandler {
	return &PaymentDestinationHandler{service: service}
}

// ─── Error mapping ────────────────────────────────────────────────────────────

// mapDestinationError converts a service/domain error to the appropriate HTTP
// response code and error code string.
func mapDestinationError(c *gin.Context, err error) {
	if domainErr, ok := err.(*sharedDomain.DomainError); ok {
		switch domainErr.Type {
		case "payment_destination_not_found", "payment_destination_no_primary":
			presentation.SendErrorResponseWithCode(c, http.StatusNotFound, toUpperSnake(string(domainErr.Type)), domainErr.Message, nil)
		case "invalid_payee_type", "invalid_destination_kind",
			"missing_bank_name", "missing_account_number", "missing_account_name",
			"missing_provider", "missing_phone",
			"missing_pickup_location", "missing_contact_name",
			"missing_payable_to", "missing_mailing_address",
			"missing_swift_code", "missing_description",
			"details_marshal_error", "invalid_payee_id":
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, toUpperSnake(string(domainErr.Type)), domainErr.Message, nil)
		default:
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, toUpperSnake(string(domainErr.Type)), domainErr.Message, nil)
		}
		return
	}
	presentation.SendErrorResponse(c, http.StatusInternalServerError, "An unexpected error occurred", err)
}

// ─── POST /api/v1/payment-destinations ───────────────────────────────────────

// Create creates a new payment destination.
// @Summary Create a payment destination
// @Description Register a new payment destination (bank account, mobile money, etc.) for a payee
// @Tags PaymentDestinations
// @Accept json
// @Produce json
// @Param request body dto.CreatePaymentDestinationRequest true "Payment destination creation request"
// @Success 201 {object} presentation.SuccessResponse{data=dto.PaymentDestinationResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /api/v1/payment-destinations [post]
func (h *PaymentDestinationHandler) Create(c *gin.Context) {
	tenantID, userID, ok := contextIDs(c)
	if !ok {
		return
	}

	var req dto.CreatePaymentDestinationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	payeeID, parseErr := sharedDomain.ParseID(req.PayeeID)
	if parseErr != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_PAYEE_ID", "payee_id must be a valid UUID", nil)
		return
	}

	svcReq := services.CreatePaymentDestinationRequest{
		PayeeType:       req.PayeeType,
		PayeeID:         payeeID,
		PayeeName:       req.PayeeName,
		DestinationKind: req.DestinationKind,
		DisplayLabel:    req.DisplayLabel,
		IsPrimary:       req.IsPrimary,
		Currency:        req.Currency,
		Details:         req.Details,
	}

	pd, svcErr := h.service.Create(c.Request.Context(), svcReq, tenantID, userID)
	if svcErr != nil {
		mapDestinationError(c, svcErr)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusCreated, "Payment destination created successfully", dto.PaymentDestinationToResponse(pd))
}

// ─── GET /api/v1/payment-destinations ────────────────────────────────────────

// List lists all active payment destinations for a payee.
// Both payee_type and payee_id query parameters are required.
// @Summary List payment destinations for a payee
// @Description List all active payment destinations registered for a specific payee
// @Tags PaymentDestinations
// @Produce json
// @Param payee_type query string true  "Payee type (owner, vendor, renter, tax_authority, other)"
// @Param payee_id   query string true  "Payee UUID"
// @Success 200 {object} presentation.SuccessResponse{data=dto.PaymentDestinationListResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /api/v1/payment-destinations [get]
func (h *PaymentDestinationHandler) List(c *gin.Context) {
	tenantID, _, ok := contextIDs(c)
	if !ok {
		return
	}

	payeeTypeStr := c.Query("payee_type")
	payeeIDStr := c.Query("payee_id")

	if payeeTypeStr == "" || payeeIDStr == "" {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
			"MISSING_QUERY_PARAMS",
			"both payee_type and payee_id query parameters are required", nil)
		return
	}

	if !domain.IsValidPayeeType(payeeTypeStr) {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
			"INVALID_PAYEE_TYPE",
			"payee_type must be one of: owner, vendor, renter, tax_authority, other", nil)
		return
	}
	payeeType := domain.PayeeType(payeeTypeStr)

	payeeID, parseErr := sharedDomain.ParseID(payeeIDStr)
	if parseErr != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_PAYEE_ID", "payee_id must be a valid UUID", nil)
		return
	}

	items, svcErr := h.service.ListByPayee(c.Request.Context(), payeeType, payeeID, tenantID)
	if svcErr != nil {
		mapDestinationError(c, svcErr)
		return
	}

	responses := make([]dto.PaymentDestinationResponse, 0, len(items))
	for _, pd := range items {
		responses = append(responses, dto.PaymentDestinationToResponse(pd))
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Payment destinations retrieved successfully", dto.PaymentDestinationListResponse{
		Items: responses,
		Total: len(responses),
	})
}

// ─── GET /api/v1/payment-destinations/:id ────────────────────────────────────

// GetByID retrieves a single payment destination.
// @Summary Get payment destination by ID
// @Description Retrieve a single payment destination by its UUID
// @Tags PaymentDestinations
// @Produce json
// @Param id path string true "PaymentDestination UUID"
// @Success 200 {object} presentation.SuccessResponse{data=dto.PaymentDestinationResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /api/v1/payment-destinations/{id} [get]
func (h *PaymentDestinationHandler) GetByID(c *gin.Context) {
	tenantID, _, ok := contextIDs(c)
	if !ok {
		return
	}

	id, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_ID", "id must be a valid UUID", nil)
		return
	}

	pd, svcErr := h.service.GetByID(c.Request.Context(), id, tenantID)
	if svcErr != nil {
		mapDestinationError(c, svcErr)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Payment destination retrieved successfully", dto.PaymentDestinationToResponse(pd))
}

// ─── PATCH /api/v1/payment-destinations/:id ──────────────────────────────────

// Update updates mutable fields of a payment destination.
// @Summary Update a payment destination
// @Description Update display label, primary flag, or details of a payment destination
// @Tags PaymentDestinations
// @Accept json
// @Produce json
// @Param id      path string                              true "PaymentDestination UUID"
// @Param request body dto.UpdatePaymentDestinationRequest true "Update request"
// @Success 200 {object} presentation.SuccessResponse{data=dto.PaymentDestinationResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /api/v1/payment-destinations/{id} [patch]
// Patch is the canonical PATCH /payment-destinations/:id entrypoint (API item 6).
// The body's optional "action" selects a transition (verify); absent/empty falls
// through to a partial update. Sub-handlers re-read the cached body via
// ShouldBindBodyWith.
func (h *PaymentDestinationHandler) Patch(c *gin.Context) {
	var peek struct {
		Action string `json:"action"`
	}
	if err := c.ShouldBindBodyWith(&peek, binding.JSON); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}
	switch peek.Action {
	case "":
		h.Update(c)
	case "verify":
		h.Verify(c)
	default:
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid action; expected verify", nil)
	}
}

func (h *PaymentDestinationHandler) Update(c *gin.Context) {
	tenantID, userID, ok := contextIDs(c)
	if !ok {
		return
	}

	id, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_ID", "id must be a valid UUID", nil)
		return
	}

	var req dto.UpdatePaymentDestinationRequest
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	edits := services.UpdatePaymentDestinationRequest{
		DisplayLabel: req.DisplayLabel,
		IsPrimary:    req.IsPrimary,
		Details:      req.Details,
	}

	pd, svcErr := h.service.Update(c.Request.Context(), id, edits, tenantID, userID)
	if svcErr != nil {
		mapDestinationError(c, svcErr)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Payment destination updated successfully", dto.PaymentDestinationToResponse(pd))
}

// ─── POST /api/v1/payment-destinations/:id/verify ────────────────────────────

// Verify marks a payment destination as verified.
// Idempotent: calling it on an already-verified destination updates the
// timestamp and verifier but does not return an error.
// @Summary Verify a payment destination
// @Description Mark a payment destination as verified (idempotent)
// @Tags PaymentDestinations
// @Accept json
// @Produce json
// @Param id      path string                              true "PaymentDestination UUID"
// @Param request body dto.VerifyPaymentDestinationRequest true "Verification request"
// @Success 200 {object} presentation.SuccessResponse{data=dto.PaymentDestinationResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /api/v1/payment-destinations/{id}/verify [post]
func (h *PaymentDestinationHandler) Verify(c *gin.Context) {
	tenantID, userID, ok := contextIDs(c)
	if !ok {
		return
	}

	id, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_ID", "id must be a valid UUID", nil)
		return
	}

	var req dto.VerifyPaymentDestinationRequest
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	pd, svcErr := h.service.Verify(c.Request.Context(), id, req.Method, tenantID, userID)
	if svcErr != nil {
		mapDestinationError(c, svcErr)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Payment destination verified successfully", dto.PaymentDestinationToResponse(pd))
}

// ─── DELETE /api/v1/payment-destinations/:id ─────────────────────────────────

// SoftDelete deactivates a payment destination (soft delete — row retained for audit).
// @Summary Soft-delete a payment destination
// @Description Deactivate a payment destination; the row is retained for audit and snapshot purposes
// @Tags PaymentDestinations
// @Produce json
// @Param id path string true "PaymentDestination UUID"
// @Success 204
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /api/v1/payment-destinations/{id} [delete]
func (h *PaymentDestinationHandler) SoftDelete(c *gin.Context) {
	tenantID, userID, ok := contextIDs(c)
	if !ok {
		return
	}

	id, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_ID", "id must be a valid UUID", nil)
		return
	}

	if svcErr := h.service.SoftDelete(c.Request.Context(), id, tenantID, userID); svcErr != nil {
		mapDestinationError(c, svcErr)
		return
	}

	c.Status(http.StatusNoContent)
}
