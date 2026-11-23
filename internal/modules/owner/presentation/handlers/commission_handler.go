package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	
	ownerServices "maagi/internal/modules/owner/application/services"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// CommissionHandler handles commission HTTP requests
type CommissionHandler struct {
	commissionService *ownerServices.CommissionService
	logger            domain.Logger
}

// NewCommissionHandler creates a new commission handler
func NewCommissionHandler(
	commissionService *ownerServices.CommissionService,
	logger domain.Logger,
) *CommissionHandler {
	return &CommissionHandler{
		commissionService: commissionService,
		logger:            logger,
	}
}

// CalculateCommission calculates commission for a property rental
// @Summary Calculate commission
// @Description Calculates commission for a property rental and publishes events
// @Tags Commissions
// @Accept json
// @Produce json
// @Param request body ownerServices.CalculateCommissionRequest true "Commission calculation request"
// @Success 200 {object} ownerServices.CommissionCalculationResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /owner-payments/commission/calculate [post]
func (h *CommissionHandler) CalculateCommission(c *gin.Context) {
	var req ownerServices.CalculateCommissionRequest
	
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Error("Invalid commission calculation request",
			domain.Field{Key: "error", Value: err.Error()})
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "invalid_request", "Invalid commission calculation request payload", err)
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

	h.logger.Info("Calculating commission",
		domain.Field{Key: "property_id", Value: req.PropertyID.String()},
		domain.Field{Key: "owner_id", Value: req.OwnerID.String()},
		domain.Field{Key: "rent_amount", Value: req.RentAmount})

	// Calculate commission (this will publish events)
	response, err := h.commissionService.CalculateCommission(c.Request.Context(), req)
	if err != nil {
		h.logger.Error("Failed to calculate commission",
			domain.Field{Key: "error", Value: err.Error()})
		presentation.SendErrorResponseWithCode(c, http.StatusInternalServerError, "calculation_failed", "Failed to calculate commission", err)
		return
	}

	h.logger.Info("Commission calculated successfully",
		domain.Field{Key: "commission_amount", Value: response.CommissionAmount},
		domain.Field{Key: "commission_rate", Value: response.CommissionRate})

	presentation.SendSuccessResponse(c, http.StatusOK, "Commission calculated successfully", response)
}

// GetCommissionConfig retrieves commission configuration
// @Summary Get commission configuration
// @Description Retrieves the current commission configuration settings
// @Tags Commissions
// @Produce json
// @Success 200 {object} ownerServices.CommissionConfigResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /owner-payments/commission/config [get]
func (h *CommissionHandler) GetCommissionConfig(c *gin.Context) {
	tenantID := c.MustGet("tenant_id").(domain.ID)

	h.logger.Info("Retrieving commission config",
		domain.Field{Key: "tenant_id", Value: tenantID.String()})

	config, err := h.commissionService.GetCommissionConfig(c.Request.Context(), tenantID)
	if err != nil {
		h.logger.Error("Failed to retrieve commission config",
			domain.Field{Key: "error", Value: err.Error()})
		presentation.SendErrorResponseWithCode(c, http.StatusInternalServerError, "config_retrieval_failed", "Failed to retrieve commission configuration", nil)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Commission configuration retrieved successfully", config)
}

// GetCommissionHistory retrieves commission history for an owner
// @Summary Get commission history
// @Description Retrieves commission history for a specific owner
// @Tags Commissions
// @Produce json
// @Param owner_id path string true "Owner ID"
// @Param period_start query string false "Period start date (YYYY-MM-DD)"
// @Param period_end query string false "Period end date (YYYY-MM-DD)"
// @Success 200 {object} ownerServices.CommissionHistoryResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /owner-payments/commission/history/{owner_id} [get]
func (h *CommissionHandler) GetCommissionHistory(c *gin.Context) {
	ownerIDStr := c.Param("owner_id")
	ownerID, err := domain.ParseID(ownerIDStr)
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "invalid_id", "Invalid owner ID format", nil)
		return
	}

	// Get optional query parameters
	periodStart := c.DefaultQuery("period_start", "2024-01-01")
	periodEnd := c.DefaultQuery("period_end", "2025-12-31")

	h.logger.Info("Retrieving commission history",
		domain.Field{Key: "owner_id", Value: ownerID.String()},
		domain.Field{Key: "period_start", Value: periodStart},
		domain.Field{Key: "period_end", Value: periodEnd})

	history, err := h.commissionService.GetCommissionHistory(c.Request.Context(), ownerID, periodStart, periodEnd)
	if err != nil {
		h.logger.Error("Failed to retrieve commission history",
			domain.Field{Key: "error", Value: err.Error()})
		presentation.SendErrorResponseWithCode(c, http.StatusInternalServerError, "history_retrieval_failed", "Failed to retrieve commission history", nil)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Commission history retrieved successfully", history)
}