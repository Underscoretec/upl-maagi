package handlers

import (
	"context"
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"

	"maagi/internal/modules/financial/application/services"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// DisbursementBatchServiceInterface prepares and reads Payment Center batches with a funding plan.
type DisbursementBatchServiceInterface interface {
	Create(ctx context.Context, tenantID, actorID sharedDomain.ID, req services.CreateDisbursementBatchRequest) (*services.DisbursementBatch, error)
	List(ctx context.Context, tenantID sharedDomain.ID, limit int) ([]services.DisbursementBatch, error)
	Get(ctx context.Context, tenantID, batchID sharedDomain.ID) (*services.DisbursementBatch, error)
	AgencyFunds(ctx context.Context, tenantID sharedDomain.ID) (*services.AgencyAdvanceFunds, error)
	RequestSignatures(ctx context.Context, tenantID, actorID, batchID sharedDomain.ID, rowIDs []sharedDomain.ID) (*services.DisbursementBatchActionResult, error)
	MarkSent(ctx context.Context, tenantID, actorID, batchID sharedDomain.ID, req services.MarkDisbursementBatchSentRequest) (*services.DisbursementBatchActionResult, error)
}

// WithDisbursementBatches wires the funding-plan batches (nil-safe: the routes answer 503 while
// unwired). Returns the receiver for chaining.
func (h *PaymentBatchHandler) WithDisbursementBatches(s DisbursementBatchServiceInterface) *PaymentBatchHandler {
	h.plans = s
	return h
}

type createDisbursementBatchRowDTO struct {
	OwnerID string `json:"owner_id" binding:"required"`
	Amount  int64  `json:"amount" binding:"required"`
	Advance int64  `json:"advance"`
	Method  string `json:"method" binding:"required"`
}

type createDisbursementBatchDTO struct {
	Rows  []createDisbursementBatchRowDTO `json:"rows" binding:"required"`
	Notes string                          `json:"notes"`
}

func (h *PaymentBatchHandler) planContext(c *gin.Context) (tenantID, actorID sharedDomain.ID, ok bool) {
	if h.plans == nil {
		presentation.SendErrorResponse(c, http.StatusServiceUnavailable, "disbursement_batches_unavailable", nil)
		return tenantID, actorID, false
	}
	userVal, hasUser := c.Get("user_id")
	tenantVal, hasTenant := c.Get("tenant_id")
	if !hasUser || !hasTenant {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "unauthorized", nil)
		return tenantID, actorID, false
	}
	var err error
	if actorID, err = parseContextID(userVal, "user_id"); err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "unauthorized", err)
		return tenantID, actorID, false
	}
	if tenantID, err = parseContextID(tenantVal, "tenant_id"); err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "unauthorized", err)
		return tenantID, actorID, false
	}
	return tenantID, actorID, true
}

// ListDisbursementBatches godoc
// @Summary List disbursement batches
// @Description Payment Center batches, newest first, with their funding totals (owners' funds and agency advances) and status worked out from their disbursements and advances.
// @Tags PaymentBatch
// @Produce json
// @Param limit query int false "At most this many batches (default 50, max 200)"
// @Success 200 {object} presentation.SuccessResponse{data=[]services.DisbursementBatch}
// @Security BearerAuth
// @Router /payment-batches [get]
func (h *PaymentBatchHandler) ListDisbursementBatches(c *gin.Context) {
	tenantID, _, ok := h.planContext(c)
	if !ok {
		return
	}
	limit, _ := strconv.Atoi(c.Query("limit"))
	batches, err := h.plans.List(c.Request.Context(), tenantID, limit)
	if err != nil {
		h.logger.Error("list disbursement batches failed", sharedDomain.Field{Key: "error", Value: err.Error()})
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "disbursement_batches_failed", nil)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "", batches)
}

// CreateDisbursementBatch godoc
// @Summary Prepare a disbursement batch
// @Description One row per owner: the part covered by the owner's available funds becomes a draft disbursement (checked and reserved under a per-owner lock); the part above it is an owner advance request for the agency owner to approve, and must be sent as advance (the row is refused with batch_funds_changed when the owner's funds changed since the plan was made). Owners who owe the agency cannot be included. Rows that cannot be prepared are kept with an error_code.
// @Tags PaymentBatch
// @Accept json
// @Produce json
// @Param body body createDisbursementBatchDTO true "Rows: owner_id, amount (minor units), method"
// @Success 201 {object} presentation.SuccessResponse{data=services.DisbursementBatch}
// @Failure 400 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /payment-batches [post]
func (h *PaymentBatchHandler) CreateDisbursementBatch(c *gin.Context) {
	tenantID, actorID, ok := h.planContext(c)
	if !ok {
		return
	}
	var body createDisbursementBatchDTO
	if err := c.ShouldBindJSON(&body); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "invalid_request", err)
		return
	}
	req := services.CreateDisbursementBatchRequest{Notes: body.Notes}
	for _, row := range body.Rows {
		ownerID, err := sharedDomain.ParseID(row.OwnerID)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "invalid_owner_id", err)
			return
		}
		req.Rows = append(req.Rows, services.DisbursementBatchRowInput{OwnerID: ownerID, Amount: row.Amount, Advance: row.Advance, Method: row.Method})
	}
	batch, err := h.plans.Create(c.Request.Context(), tenantID, actorID, req)
	if err != nil {
		var de *sharedDomain.DomainError
		if errors.As(err, &de) {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, de.Type, de.Message, nil)
			return
		}
		h.logger.Error("create disbursement batch failed", sharedDomain.Field{Key: "error", Value: err.Error()})
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "disbursement_batch_failed", nil)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusCreated, "", batch)
}

// GetAgencyAdvanceFunds godoc
// @Summary Agency funds available for advances
// @Description The agency's own money (commission earned) less what agency-funded advances still owe and advances approved but not yet paid. Advances waiting for approval are listed separately.
// @Tags PaymentBatch
// @Produce json
// @Success 200 {object} presentation.SuccessResponse{data=services.AgencyAdvanceFunds}
// @Security BearerAuth
// @Router /accounts/agency/funds [get]
func (h *PaymentBatchHandler) GetAgencyAdvanceFunds(c *gin.Context) {
	tenantID, _, ok := h.planContext(c)
	if !ok {
		return
	}
	funds, err := h.plans.AgencyFunds(c.Request.Context(), tenantID)
	if err != nil {
		h.logger.Error("agency advance funds failed", sharedDomain.Field{Key: "error", Value: err.Error()})
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "agency_funds_failed", nil)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "", funds)
}

// planDetail answers GET /payment-batches/{id} for a funding-plan batch. It returns false when the
// id is not one, so the statement-run detail can answer instead.
func (h *PaymentBatchHandler) planDetail(c *gin.Context, tenantID sharedDomain.ID, rawID string) bool {
	if h.plans == nil {
		return false
	}
	batchID, err := sharedDomain.ParseID(rawID)
	if err != nil {
		return false
	}
	batch, err := h.plans.Get(c.Request.Context(), tenantID, batchID)
	if errors.Is(err, services.ErrDisbursementBatchNotFound) {
		return false
	}
	if err != nil {
		h.logger.Error("get disbursement batch failed", sharedDomain.Field{Key: "error", Value: err.Error()})
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "disbursement_batch_failed", nil)
		return true
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "", batch)
	return true
}

type disbursementBatchActionDTO struct {
	Action    string   `json:"action"`
	RowIDs    []string `json:"row_ids"`
	Reference string   `json:"reference"`
}

// planAction answers PATCH /payment-batches/{id} with action request_signature or mark_sent on a
// funding-plan batch. Each row is moved on its own; the answer lists the rows that could not be.
func (h *PaymentBatchHandler) planAction(c *gin.Context) {
	tenantID, actorID, ok := h.planContext(c)
	if !ok {
		return
	}
	batchID, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "invalid_batch_id", err)
		return
	}
	var body disbursementBatchActionDTO
	if err := c.ShouldBindBodyWith(&body, binding.JSON); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "invalid_request", err)
		return
	}
	rowIDs := make([]sharedDomain.ID, 0, len(body.RowIDs))
	for _, raw := range body.RowIDs {
		id, err := sharedDomain.ParseID(raw)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "invalid_row_id", err)
			return
		}
		rowIDs = append(rowIDs, id)
	}
	var result *services.DisbursementBatchActionResult
	if body.Action == "request_signature" {
		result, err = h.plans.RequestSignatures(c.Request.Context(), tenantID, actorID, batchID, rowIDs)
	} else {
		result, err = h.plans.MarkSent(c.Request.Context(), tenantID, actorID, batchID,
			services.MarkDisbursementBatchSentRequest{RowIDs: rowIDs, Reference: body.Reference})
	}
	if err != nil {
		var de *sharedDomain.DomainError
		switch {
		case errors.Is(err, services.ErrDisbursementBatchNotFound):
			presentation.SendErrorResponse(c, http.StatusNotFound, "disbursement_batch_not_found", nil)
		case errors.As(err, &de):
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, de.Type, de.Message, nil)
		default:
			h.logger.Error("disbursement batch action failed", sharedDomain.Field{Key: "error", Value: err.Error()})
			presentation.SendErrorResponse(c, http.StatusInternalServerError, "disbursement_batch_failed", nil)
		}
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "", result)
}
