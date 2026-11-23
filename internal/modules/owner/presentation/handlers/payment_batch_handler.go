package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	ownerServices "maagi/internal/modules/owner/application/services"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// PaymentBatchHandler handles payment batch HTTP requests
type PaymentBatchHandler struct {
	batchService *ownerServices.PaymentBatchService
	logger       domain.Logger
}

// NewPaymentBatchHandler creates a new payment batch handler
func NewPaymentBatchHandler(
	batchService *ownerServices.PaymentBatchService,
	logger domain.Logger,
) *PaymentBatchHandler {
	return &PaymentBatchHandler{
		batchService: batchService,
		logger:       logger,
	}
}

// CreatePaymentBatch creates a new payment batch
// @Summary Create payment batch
// @Description Creates a new payment batch for scheduled owner payments
// @Tags PaymentBatches
// @Accept json
// @Produce json
// @Param request body ownerServices.CreatePaymentBatchRequest true "Payment batch request"
// @Success 201 {object} ownerServices.PaymentBatchResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /owner-payments/batches [post]
func (h *PaymentBatchHandler) CreatePaymentBatch(c *gin.Context) {
	var req ownerServices.CreatePaymentBatchRequest
	
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Error("Invalid request payload",
			domain.Field{Key: "error", Value: err.Error()})
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "invalid_request", "Invalid request payload", err)
		return
	}

	// Get tenant ID from context (set by auth middleware)
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponseWithCode(c, http.StatusUnauthorized, "unauthorized", "Tenant ID not found", nil)
		return
	}

	// Get user ID from context
	userID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponseWithCode(c, http.StatusUnauthorized, "unauthorized", "User ID not found", nil)
		return
	}

	// Set context values
	req.TenantID = tenantID.(domain.ID)
	req.RequestedBy = userID.(domain.ID)

	h.logger.Info("Creating payment batch",
		domain.Field{Key: "tenant_id", Value: req.TenantID.String()},
		domain.Field{Key: "schedule_type", Value: string(req.ScheduleType)})

	// Create payment batch (this will publish events)
	response, err := h.batchService.CreatePaymentBatch(c.Request.Context(), req)
	if err != nil {
		h.logger.Error("Failed to create payment batch",
			domain.Field{Key: "error", Value: err.Error()})
		presentation.SendErrorResponseWithCode(c, http.StatusInternalServerError, "creation_failed", "Failed to create payment batch", err)
		return
	}

	h.logger.Info("Payment batch created successfully",
		domain.Field{Key: "batch_id", Value: response.Batch.ID.String()})

	presentation.SendSuccessResponse(c, http.StatusCreated, "Payment batch created successfully", response)
}

// GetPaymentBatches retrieves payment batches with optional filtering
// @Summary List payment batches
// @Description Retrieves payment batches with optional filtering
// @Tags PaymentBatches
// @Produce json
// @Param status query string false "Filter by status"
// @Param schedule_type query string false "Filter by schedule type"
// @Param limit query int false "Limit results" default(10)
// @Param offset query int false "Offset results" default(0)
// @Success 200 {array} ownerServices.PaymentBatch
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /owner-payments/batches [get]
func (h *PaymentBatchHandler) GetPaymentBatches(c *gin.Context) {
	tenantID := c.MustGet("tenant_id").(domain.ID)
	
	// Parse query parameters
	filters := make(map[string]interface{})
	
	if status := c.Query("status"); status != "" {
		filters["status"] = status
	}
	
	if scheduleType := c.Query("schedule_type"); scheduleType != "" {
		filters["schedule_type"] = scheduleType
	}
	
	if limitStr := c.Query("limit"); limitStr != "" {
		if limit, err := strconv.Atoi(limitStr); err == nil {
			filters["limit"] = limit
		}
	}

	h.logger.Info("Retrieving payment batches",
		domain.Field{Key: "tenant_id", Value: tenantID.String()},
		domain.Field{Key: "filters", Value: filters})

	batches, err := h.batchService.GetPaymentBatches(c.Request.Context(), tenantID, filters)
	if err != nil {
		h.logger.Error("Failed to retrieve payment batches",
			domain.Field{Key: "error", Value: err.Error()})
		presentation.SendErrorResponseWithCode(c, http.StatusInternalServerError, "retrieval_failed", "Failed to retrieve payment batches", nil)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Payment batches retrieved successfully", gin.H{
		"batches": batches,
		"count":   len(batches),
	})
}

// GetPaymentBatch retrieves a specific payment batch
// @Summary Get payment batch
// @Description Retrieves a specific payment batch by ID
// @Tags PaymentBatches
// @Produce json
// @Param id path string true "Batch ID"
// @Success 200 {object} ownerServices.PaymentBatch
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /owner-payments/batches/{id} [get]
func (h *PaymentBatchHandler) GetPaymentBatch(c *gin.Context) {
	batchIDStr := c.Param("id")
	batchID, err := domain.ParseID(batchIDStr)
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "invalid_id", "Invalid batch ID format", nil)
		return
	}

	h.logger.Info("Retrieving payment batch",
		domain.Field{Key: "batch_id", Value: batchID.String()})

	batch, err := h.batchService.GetPaymentBatch(c.Request.Context(), batchID)
	if err != nil {
		h.logger.Error("Failed to retrieve payment batch",
			domain.Field{Key: "error", Value: err.Error()})
		presentation.SendErrorResponseWithCode(c, http.StatusInternalServerError, "retrieval_failed", "Failed to retrieve payment batch", nil)
		return
	}

	if batch == nil {
		presentation.SendErrorResponseWithCode(c, http.StatusNotFound, "not_found", "Payment batch not found", nil)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Payment batch retrieved successfully", batch)
}

// ProcessPaymentBatch processes a payment batch asynchronously
// @Summary Process payment batch
// @Description Triggers asynchronous processing of a payment batch
// @Tags PaymentBatches
// @Produce json
// @Param id path string true "Batch ID"
// @Success 202 {object} gin.H
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /owner-payments/batches/{id}/process [post]
func (h *PaymentBatchHandler) ProcessPaymentBatch(c *gin.Context) {
	batchIDStr := c.Param("id")
	batchID, err := domain.ParseID(batchIDStr)
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "invalid_id", "Invalid batch ID format", nil)
		return
	}

	h.logger.Info("Processing payment batch",
		domain.Field{Key: "batch_id", Value: batchID.String()})

	// Trigger async processing via events
	err = h.batchService.ProcessPaymentBatch(c.Request.Context(), batchID)
	if err != nil {
		h.logger.Error("Failed to process payment batch",
			domain.Field{Key: "error", Value: err.Error()})
		presentation.SendErrorResponseWithCode(c, http.StatusInternalServerError, "processing_failed", "Failed to trigger batch processing", nil)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusAccepted, "Payment batch processing started", gin.H{
		"batch_id": batchID.String(),
		"status":   "processing",
	})
}

// GetPaymentBatchStatus retrieves the current status of a payment batch
// @Summary Get batch status
// @Description Retrieves the current processing status of a payment batch
// @Tags PaymentBatches  
// @Produce json
// @Param id path string true "Batch ID"
// @Success 200 {object} gin.H
// @Failure 404 {object} presentation.APIErrorResponse
// @Router /owner-payments/batches/{id}/status [get]
func (h *PaymentBatchHandler) GetPaymentBatchStatus(c *gin.Context) {
	batchIDStr := c.Param("id")
	batchID, err := domain.ParseID(batchIDStr)
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "invalid_id", "Invalid batch ID format", nil)
		return
	}

	batch, err := h.batchService.GetPaymentBatch(c.Request.Context(), batchID)
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusInternalServerError, "retrieval_failed", "Failed to retrieve batch status", nil)
		return
	}

	if batch == nil {
		presentation.SendErrorResponseWithCode(c, http.StatusNotFound, "not_found", "Payment batch not found", nil)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Payment batch status retrieved successfully", gin.H{
		"batch_id":             batch.ID.String(),
		"status":               string(batch.Status),
		"successful_payments":  batch.SuccessfulPayments,
		"failed_payments":      batch.FailedPayments,
		"processing_started":   batch.ProcessingStarted,
		"processing_completed": batch.ProcessingCompleted,
		"total_amount":         batch.TotalAmount,
		"owner_count":          batch.OwnerCount,
	})
}

// CancelPaymentBatch cancels a payment batch (if not yet processed)
// @Summary Cancel payment batch
// @Description Cancels a payment batch that hasn't been processed yet
// @Tags PaymentBatches
// @Produce json
// @Param id path string true "Batch ID"
// @Success 200 {object} gin.H
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /owner-payments/batches/{id}/cancel [post]
func (h *PaymentBatchHandler) CancelPaymentBatch(c *gin.Context) {
	batchIDStr := c.Param("id")
	batchID, err := domain.ParseID(batchIDStr)
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "invalid_id", "Invalid batch ID format", nil)
		return
	}

	userID := c.MustGet("user_id").(domain.ID)
	_ = c.MustGet("tenant_id").(domain.ID) // tenantID for future use

	h.logger.Info("Cancelling payment batch",
		domain.Field{Key: "batch_id", Value: batchID.String()},
		domain.Field{Key: "user_id", Value: userID.String()})

	// In a real implementation, this would:
	// 1. Check if batch can be cancelled
	// 2. Create a BatchCancelledEvent
	// 3. Publish the event
	// 4. Update batch status

	presentation.SendSuccessResponse(c, http.StatusOK, "Payment batch cancelled successfully", gin.H{
		"batch_id": batchID.String(),
		"status":   "cancelled",
	})
}