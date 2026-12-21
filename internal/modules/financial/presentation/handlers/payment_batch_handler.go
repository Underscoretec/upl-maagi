package handlers

// PaymentBatchHandler exposes the batch endpoints:
//
//   GET   /api/v1/payment-batches/{id}  GetBatchDetail
//   PATCH /api/v1/payment-batches/{id}  PatchBatch: {"action":"retry_failed"} or {"action":"complete"}
//   (deprecated: POST /{id}/retry-failed, POST /{id}/complete)

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"maagi/internal/modules/financial/application/services"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// PaymentBatchHandler handles batch-payout status and retry endpoints.
type PaymentBatchHandler struct {
	svc        *services.PaymentBatchService
	plans      DisbursementBatchServiceInterface
	exceptions PaymentExceptionServiceInterface
	recovery   RecoveryPlanServiceInterface
	// hasPermission checks a grant for the caller (approving a recovery plan is the agency owner's).
	hasPermission func(c *gin.Context, resource, action string) (bool, error)
	logger        sharedDomain.Logger
}

// NewPaymentBatchHandler creates a new PaymentBatchHandler.
func NewPaymentBatchHandler(svc *services.PaymentBatchService, logger sharedDomain.Logger) *PaymentBatchHandler {
	return &PaymentBatchHandler{svc: svc, logger: logger}
}

// GetBatchDetail returns the header + per-row status for a payment batch.
//
// @Summary      Get payment batch detail
// @Description  Returns batch-level status and per-owner row states for a payment batch. Used by BatchPayoutStatus.vue to poll progress every 3 s.
// @Tags         PaymentBatch
// @Produce      json
// @Param        id path string true "Batch UUID"
// @Success      200 {object} presentation.SuccessResponse{data=services.PaymentBatchDetailResponse}
// @Failure      400 {object} presentation.APIErrorResponse
// @Failure      401 {object} presentation.APIErrorResponse
// @Failure      404 {object} presentation.APIErrorResponse
// @Failure      500 {object} presentation.APIErrorResponse
// @Security     BearerAuth
// @Router       /payment-batches/{id} [get]
func (h *PaymentBatchHandler) GetBatchDetail(c *gin.Context) {
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponseWithCode(c, http.StatusUnauthorized, "unauthorized", "Tenant ID not found in context", nil)
		return
	}
	tid, ok := tenantID.(sharedDomain.ID)
	if !ok {
		presentation.SendErrorResponseWithCode(c, http.StatusUnauthorized, "unauthorized", "Invalid tenant context", nil)
		return
	}

	batchID := c.Param("id")
	if batchID == "" {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "invalid_request", "Batch ID is required", nil)
		return
	}
	// A Payment Center batch with a funding plan answers here; other ids are statement runs.
	if h.planDetail(c, tid, batchID) {
		return
	}

	result, err := h.svc.GetBatchDetail(c.Request.Context(), tid, batchID)
	if err != nil {
		var domErr *sharedDomain.DomainError
		if errors.As(err, &domErr) {
			statusCode := http.StatusBadRequest
			if domErr.Type == "batch_not_found" {
				statusCode = http.StatusNotFound
			}
			presentation.SendErrorResponseWithCode(c, statusCode, domErr.Type, domErr.Message, nil)
			return
		}
		h.logger.Error("GetBatchDetail failed",
			sharedDomain.Field{Key: "error", Value: err.Error()},
			sharedDomain.Field{Key: "batch_id", Value: batchID},
		)
		presentation.SendErrorResponseWithCode(c, http.StatusInternalServerError, "batch_query_failed", "Failed to retrieve batch detail", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Batch detail retrieved successfully", result)
}

// RetryFailedBatchRows re-queues only the failed rows in a batch.
//
// @Summary      Retry failed batch rows
// @Description  Re-queues rows in 'failed' state for the given batch. Succeeded rows are untouched. Calling twice is safe (idempotent).
// @Tags         PaymentBatch
// @Produce      json
// @Param        id path string true "Batch UUID"
// @Success      200 {object} presentation.SuccessResponse{data=services.RetryFailedRowsResponse}
// @Failure      400 {object} presentation.APIErrorResponse
// @Failure      401 {object} presentation.APIErrorResponse
// @Failure      404 {object} presentation.APIErrorResponse
// @Failure      500 {object} presentation.APIErrorResponse
// @Security     BearerAuth
// @Router       /payment-batches/{id}/retry-failed [post]
func (h *PaymentBatchHandler) RetryFailedBatchRows(c *gin.Context) {
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponseWithCode(c, http.StatusUnauthorized, "unauthorized", "Tenant ID not found in context", nil)
		return
	}
	tid, ok := tenantID.(sharedDomain.ID)
	if !ok {
		presentation.SendErrorResponseWithCode(c, http.StatusUnauthorized, "unauthorized", "Invalid tenant context", nil)
		return
	}

	batchID := c.Param("id")
	if batchID == "" {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "invalid_request", "Batch ID is required", nil)
		return
	}

	result, err := h.svc.RetryFailedRows(c.Request.Context(), tid, batchID)
	if err != nil {
		var domErr *sharedDomain.DomainError
		if errors.As(err, &domErr) {
			statusCode := http.StatusBadRequest
			if domErr.Type == "batch_not_found" {
				statusCode = http.StatusNotFound
			}
			presentation.SendErrorResponseWithCode(c, statusCode, domErr.Type, domErr.Message, nil)
			return
		}
		h.logger.Error("RetryFailedBatchRows failed",
			sharedDomain.Field{Key: "error", Value: err.Error()},
			sharedDomain.Field{Key: "batch_id", Value: batchID},
		)
		presentation.SendErrorResponseWithCode(c, http.StatusInternalServerError, "retry_failed", "Failed to retry batch rows", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Failed rows queued for retry", result)
}

// markBatchCompletedBody is the request body for POST /api/v1/payment-batches/{id}/complete.
type markBatchCompletedBody struct {
	PaymentMethod     *string `json:"payment_method,omitempty"`
	ExternalReference *string `json:"external_reference,omitempty"`
}

// MarkBatchCompleted transitions a batch to completed and triggers auto-statement generation.
//
// @Summary      Complete a payment batch
// @Description  Marks a batch as completed, records payment metadata, and auto-generates owner statements for each succeeded row. Idempotent: calling twice for the same batch returns the stored counts.
// @Tags         PaymentBatch
// @Accept       json
// @Produce      json
// @Param        id   path string true "Batch UUID"
// @Param        body body markBatchCompletedBody false "Payment metadata for remittance block"
// @Success      200 {object} presentation.SuccessResponse{data=services.MarkBatchCompletedResponse}
// @Failure      400 {object} presentation.APIErrorResponse
// @Failure      401 {object} presentation.APIErrorResponse
// @Failure      404 {object} presentation.APIErrorResponse
// @Failure      500 {object} presentation.APIErrorResponse
// @Security     BearerAuth
// @Router       /payment-batches/{id}/complete [post]
func (h *PaymentBatchHandler) MarkBatchCompleted(c *gin.Context) {
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponseWithCode(c, http.StatusUnauthorized, "unauthorized", "Tenant ID not found in context", nil)
		return
	}
	tid, ok := tenantID.(sharedDomain.ID)
	if !ok {
		presentation.SendErrorResponseWithCode(c, http.StatusUnauthorized, "unauthorized", "Invalid tenant context", nil)
		return
	}

	batchID := c.Param("id")
	if batchID == "" {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "invalid_request", "Batch ID is required", nil)
		return
	}

	var body markBatchCompletedBody
	// Body is optional — silently ignore parse errors and use zero values.
	// Body-cached bind: PATCH /payment-batches/{id} peeks the action from the same body first.
	_ = c.ShouldBindBodyWith(&body, binding.JSON)

	req := services.MarkBatchCompletedRequest{
		PaymentMethod:     body.PaymentMethod,
		ExternalReference: body.ExternalReference,
	}

	result, err := h.svc.MarkBatchCompleted(c.Request.Context(), tid, batchID, req)
	if err != nil {
		var domErr *sharedDomain.DomainError
		if errors.As(err, &domErr) {
			statusCode := http.StatusBadRequest
			if domErr.Type == "batch_not_found" {
				statusCode = http.StatusNotFound
			}
			presentation.SendErrorResponseWithCode(c, statusCode, domErr.Type, domErr.Message, nil)
			return
		}
		h.logger.Error("MarkBatchCompleted failed",
			sharedDomain.Field{Key: "error", Value: err.Error()},
			sharedDomain.Field{Key: "batch_id", Value: batchID},
		)
		presentation.SendErrorResponseWithCode(c, http.StatusInternalServerError, "batch_complete_failed", "Failed to complete batch", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Batch completed and statements generated", result)
}

// PatchBatch changes a batch's state with an action (API convention: no action verbs in URLs).
//
// @Summary      Change a payment batch's state
// @Description  {"action":"retry_failed"} re-queues the failed rows; {"action":"complete"} marks the batch completed (optional payment_method, external_reference) and generates the owner statements when the batch asks for it.
// @Tags         PaymentBatch
// @Accept       json
// @Produce      json
// @Param        id path string true "Batch UUID"
// @Success      200 {object} presentation.SuccessResponse
// @Failure      400 {object} presentation.APIErrorResponse
// @Failure      404 {object} presentation.APIErrorResponse
// @Security     BearerAuth
// @Router       /payment-batches/{id} [patch]
func (h *PaymentBatchHandler) PatchBatch(c *gin.Context) {
	var peek struct {
		Action string `json:"action"`
	}
	if err := c.ShouldBindBodyWith(&peek, binding.JSON); err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "invalid_request", "a JSON body with an action is required", nil)
		return
	}
	switch peek.Action {
	case "retry_failed":
		h.RetryFailedBatchRows(c)
	case "complete":
		h.MarkBatchCompleted(c)
	case "request_signature", "mark_sent":
		h.planAction(c)
	default:
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "invalid_action", "action must be retry_failed, complete, request_signature or mark_sent", nil)
	}
}
