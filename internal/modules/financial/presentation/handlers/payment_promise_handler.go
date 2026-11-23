package handlers

// PaymentPromiseHandler exposes the arrears payment-promise endpoints (first
// slice of arrears case management):
//
//	GET    /api/v1/arrears/promises            — List (by renter)
//	POST   /api/v1/arrears/promises            — Create
//	GET    /api/v1/arrears/promises/:id        — Get
//	PATCH  /api/v1/arrears/promises/:id        — Update (edit | mark_kept | cancel)

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"maagi/internal/modules/financial/application/services"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// PaymentPromiseHandler handles the payment-promise endpoints.
type PaymentPromiseHandler struct {
	svc    *services.PaymentPromiseService
	logger sharedDomain.Logger
}

// NewPaymentPromiseHandler creates a new PaymentPromiseHandler.
func NewPaymentPromiseHandler(svc *services.PaymentPromiseService, logger sharedDomain.Logger) *PaymentPromiseHandler {
	return &PaymentPromiseHandler{svc: svc, logger: logger}
}

func (h *PaymentPromiseHandler) tenantID(c *gin.Context) (sharedDomain.ID, bool) {
	v, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponseWithCode(c, http.StatusUnauthorized, "unauthorized", "Tenant ID not found in context", nil)
		return sharedDomain.ID{}, false
	}
	id, ok := v.(sharedDomain.ID)
	if !ok {
		presentation.SendErrorResponseWithCode(c, http.StatusUnauthorized, "unauthorized", "Invalid tenant context", nil)
		return sharedDomain.ID{}, false
	}
	return id, true
}

// actorID pulls the authenticated user id from context (set by auth middleware).
func (h *PaymentPromiseHandler) actorID(c *gin.Context) sharedDomain.ID {
	if v, ok := c.Get("user_id"); ok {
		if s, ok := v.(string); ok {
			if id, err := sharedDomain.ParseID(s); err == nil {
				return id
			}
		}
		if id, ok := v.(sharedDomain.ID); ok {
			return id
		}
	}
	return sharedDomain.ID{}
}

// mapError translates a service error to an HTTP response.
func (h *PaymentPromiseHandler) mapError(c *gin.Context, op string, err error, tenantID sharedDomain.ID) {
	if errors.Is(err, services.ErrPromiseNotFound) {
		presentation.SendErrorResponseWithCode(c, http.StatusNotFound, "promise_not_found", "Payment promise not found", nil)
		return
	}
	h.logger.Error(op+" failed",
		sharedDomain.Field{Key: "error", Value: err.Error()},
		sharedDomain.Field{Key: "tenant_id", Value: tenantID},
	)
	presentation.SendErrorResponseWithCode(c, http.StatusInternalServerError, "promise_operation_failed", "Payment promise operation failed", err)
}

// ListPromises returns a renter's payment promises.
//
// @Summary      List payment promises
// @Tags         Arrears
// @Produce      json
// @Param        renter_id query string true  "Renter id"
// @Param        status    query string false "Filter by status"
// @Param        page      query int    false "Page (default 1)"
// @Param        page_size query int    false "Page size (default 20, max 100)"
// @Success      200 {object} presentation.SuccessResponse{data=services.ListPromisesResponse}
// @Security     BearerAuth
// @Router       /arrears/promises [get]
func (h *PaymentPromiseHandler) ListPromises(c *gin.Context) {
	tenantID, ok := h.tenantID(c)
	if !ok {
		return
	}
	renterID := c.Query("renter_id")
	if renterID == "" {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "validation_error", "renter_id is required", nil)
		return
	}
	var pp presentation.PaginationParams
	_ = c.ShouldBindQuery(&pp)
	pp.Defaults()

	result, err := h.svc.List(c.Request.Context(), tenantID, renterID, c.Query("status"), pp.Page, pp.PageSize)
	if err != nil {
		h.mapError(c, "ListPromises", err, tenantID)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Payment promises retrieved successfully", result)
}

// CreatePromise records a new payment promise.
//
// @Summary      Create a payment promise
// @Tags         Arrears
// @Accept       json
// @Produce      json
// @Param        body body services.CreatePromiseRequest true "Promise"
// @Success      201 {object} presentation.SuccessResponse{data=services.PromiseResponse}
// @Security     BearerAuth
// @Router       /arrears/promises [post]
func (h *PaymentPromiseHandler) CreatePromise(c *gin.Context) {
	tenantID, ok := h.tenantID(c)
	if !ok {
		return
	}
	var req services.CreatePromiseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "validation_error", "Invalid request body", err)
		return
	}
	result, err := h.svc.Create(c.Request.Context(), tenantID, h.actorID(c), req)
	if err != nil {
		if isPromiseValidationError(err) {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "validation_error", err.Error(), nil)
			return
		}
		h.mapError(c, "CreatePromise", err, tenantID)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusCreated, "Payment promise recorded", result)
}

// GetPromise returns one payment promise.
//
// @Summary      Get a payment promise
// @Tags         Arrears
// @Produce      json
// @Param        id path string true "Promise id"
// @Success      200 {object} presentation.SuccessResponse{data=services.PromiseResponse}
// @Security     BearerAuth
// @Router       /arrears/promises/{id} [get]
func (h *PaymentPromiseHandler) GetPromise(c *gin.Context) {
	tenantID, ok := h.tenantID(c)
	if !ok {
		return
	}
	result, err := h.svc.Get(c.Request.Context(), tenantID, c.Param("id"))
	if err != nil {
		if isPromiseValidationError(err) {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "validation_error", err.Error(), nil)
			return
		}
		h.mapError(c, "GetPromise", err, tenantID)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Payment promise retrieved", result)
}

// UpdatePromise edits a promise or forces a terminal state (mark_kept/cancel).
//
// @Summary      Update a payment promise
// @Tags         Arrears
// @Accept       json
// @Produce      json
// @Param        id   path string                        true "Promise id"
// @Param        body body services.UpdatePromiseRequest true "Update (action or fields)"
// @Success      200 {object} presentation.SuccessResponse{data=services.PromiseResponse}
// @Security     BearerAuth
// @Router       /arrears/promises/{id} [patch]
func (h *PaymentPromiseHandler) UpdatePromise(c *gin.Context) {
	tenantID, ok := h.tenantID(c)
	if !ok {
		return
	}
	var req services.UpdatePromiseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "validation_error", "Invalid request body", err)
		return
	}
	result, err := h.svc.Update(c.Request.Context(), tenantID, h.actorID(c), c.Param("id"), req)
	if err != nil {
		if isPromiseValidationError(err) {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "validation_error", err.Error(), nil)
			return
		}
		h.mapError(c, "UpdatePromise", err, tenantID)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Payment promise updated", result)
}

// isPromiseValidationError reports whether err is a client-side (400) error —
// the service wraps bad input and business-rule violations with
// ErrPromiseValidation. ErrPromiseNotFound is handled separately (404); anything
// else (infra/repo failures) falls through to a 500.
func isPromiseValidationError(err error) bool {
	return errors.Is(err, services.ErrPromiseValidation)
}
