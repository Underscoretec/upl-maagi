package handlers

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"maagi/internal/modules/rental/application/services"
	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// SettlementHandler handles settlement calculation endpoints for terminated leases
type SettlementHandler struct {
	settlementService *services.SettlementService
}

// NewSettlementHandler creates a new settlement handler
func NewSettlementHandler(settlementService *services.SettlementService) *SettlementHandler {
	return &SettlementHandler{
		settlementService: settlementService,
	}
}

// CalculateSettlementRequest is the request body for calculating a settlement
type CalculateSettlementRequest struct {
	ExitInventoryDate *string `json:"exit_inventory_date,omitempty"`
}

// AddDeductionRequest is the request body for adding a deduction
type AddDeductionRequest struct {
	Type        string `json:"type" binding:"required"`
	Description string `json:"description" binding:"required"`
	Amount      int64  `json:"amount" binding:"required,gt=0"`
	Currency    string `json:"currency"`
	Reference   string `json:"reference,omitempty"`
	DocumentURL string `json:"document_url,omitempty"`
}

// CalculateSettlement calculates the settlement for a terminated lease
// @Summary Calculate lease settlement
// @Description Calculate the settlement (solde de tout compte) for a terminated lease
// @Tags Settlement
// @Accept json
// @Produce json
// @Param id path string true "Lease ID"
// @Param request body CalculateSettlementRequest false "Settlement parameters"
// @Success 200 {object} rentalDomain.SettlementCalculation
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /leases/{id}/settlement/calculate [post]
func (h *SettlementHandler) CalculateSettlement(c *gin.Context) {
	leaseID, tenantID, userID, err := h.extractContext(c)
	if err != nil {
		return // Error already sent
	}

	var req CalculateSettlementRequest
	// Body is optional for this endpoint
	_ = c.ShouldBindJSON(&req)

	var exitDate *time.Time
	if req.ExitInventoryDate != nil && *req.ExitInventoryDate != "" {
		parsed, err := time.Parse("2006-01-02", *req.ExitInventoryDate)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid exit_inventory_date format, expected YYYY-MM-DD", err)
			return
		}
		exitDate = &parsed
	}

	calc, err := h.settlementService.CalculateSettlement(c.Request.Context(), leaseID, tenantID, userID, exitDate)
	if err != nil {
		status := http.StatusInternalServerError
		if contains(err.Error(), "lease_not_found") {
			status = http.StatusNotFound
		} else if contains(err.Error(), "lease_not_terminated") || contains(err.Error(), "lease_has_no_renter") {
			status = http.StatusBadRequest
		}
		presentation.SendErrorResponse(c, status, err.Error(), err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Settlement calculated", calc)
}

// AddDeduction adds a manual deduction to an existing settlement calculation
// @Summary Add settlement deduction
// @Description Add a manual deduction to the settlement calculation
// @Tags Settlement
// @Accept json
// @Produce json
// @Param id path string true "Lease ID"
// @Param request body AddDeductionRequest true "Deduction data"
// @Success 200 {object} rentalDomain.SettlementCalculation
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /leases/{id}/settlement/deductions [post]
func (h *SettlementHandler) AddDeduction(c *gin.Context) {
	leaseID, tenantID, userID, err := h.extractContext(c)
	if err != nil {
		return
	}

	var req AddDeductionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	currency := req.Currency
	if currency == "" {
		currency = "XOF"
	}

	// First recalculate to get the current state
	calc, err := h.settlementService.CalculateSettlement(c.Request.Context(), leaseID, tenantID, userID, nil)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, err.Error(), err)
		return
	}

	// Add the manual deduction
	deduction := rentalDomain.SettlementDeduction{
		Type:        rentalDomain.DeductionType(req.Type),
		Description: req.Description,
		Amount:      domain.NewMoneyFromMinorUnits(req.Amount, currency),
		Reference:   req.Reference,
		DocumentURL: req.DocumentURL,
	}

	if err := h.settlementService.AddDeduction(calc, deduction); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, err.Error(), err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Deduction added", calc)
}

// FinalizeSettlement finalizes the settlement and publishes the domain event
// @Summary Finalize lease settlement
// @Description Finalize the settlement calculation and publish the event for financial processing
// @Tags Settlement
// @Accept json
// @Produce json
// @Param id path string true "Lease ID"
// @Success 200 {object} rentalDomain.SettlementCalculation
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /leases/{id}/settlement/finalize [post]
func (h *SettlementHandler) FinalizeSettlement(c *gin.Context) {
	leaseID, tenantID, userID, err := h.extractContext(c)
	if err != nil {
		return
	}

	// Recalculate the settlement
	calc, err := h.settlementService.CalculateSettlement(c.Request.Context(), leaseID, tenantID, userID, nil)
	if err != nil {
		status := http.StatusInternalServerError
		if contains(err.Error(), "lease_not_found") {
			status = http.StatusNotFound
		} else if contains(err.Error(), "lease_not_terminated") {
			status = http.StatusBadRequest
		}
		presentation.SendErrorResponse(c, status, err.Error(), err)
		return
	}

	// Finalize
	if err := h.settlementService.FinalizeSettlement(c.Request.Context(), calc, tenantID); err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to finalize settlement", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Settlement finalized", calc)
}

// GetSettlement returns the current settlement calculation for a lease
// @Summary Get lease settlement
// @Description Get the current settlement calculation for a terminated lease
// @Tags Settlement
// @Produce json
// @Param id path string true "Lease ID"
// @Success 200 {object} rentalDomain.SettlementCalculation
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /leases/{id}/settlement [get]
func (h *SettlementHandler) GetSettlement(c *gin.Context) {
	leaseID, tenantID, userID, err := h.extractContext(c)
	if err != nil {
		return
	}

	calc, err := h.settlementService.CalculateSettlement(c.Request.Context(), leaseID, tenantID, userID, nil)
	if err != nil {
		status := http.StatusInternalServerError
		if contains(err.Error(), "lease_not_found") {
			status = http.StatusNotFound
		} else if contains(err.Error(), "lease_not_terminated") {
			status = http.StatusBadRequest
		}
		presentation.SendErrorResponse(c, status, err.Error(), err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Settlement retrieved", calc)
}

// extractContext extracts leaseID, tenantID, and userID from the gin context
func (h *SettlementHandler) extractContext(c *gin.Context) (domain.ID, domain.ID, domain.ID, error) {
	leaseIDStr := c.Param("id")
	leaseID, err := domain.ParseID(leaseIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid lease ID", err)
		return domain.ID{}, domain.ID{}, domain.ID{}, err
	}

	tenantIDVal, exists := c.Get("tenant_id")
	if !exists {
		err := fmt.Errorf("unauthorized")
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return domain.ID{}, domain.ID{}, domain.ID{}, err
	}

	var tenantID domain.ID
	switch v := tenantIDVal.(type) {
	case domain.ID:
		tenantID = v
	case string:
		tenantID, err = domain.ParseID(v)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
			return domain.ID{}, domain.ID{}, domain.ID{}, err
		}
	default:
		err := fmt.Errorf("bad_request")
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", nil)
		return domain.ID{}, domain.ID{}, domain.ID{}, err
	}

	userIDVal, exists := c.Get("user_id")
	if !exists {
		err := fmt.Errorf("unauthorized")
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not found", nil)
		return domain.ID{}, domain.ID{}, domain.ID{}, err
	}

	var userID domain.ID
	switch v := userIDVal.(type) {
	case domain.ID:
		userID = v
	case string:
		userID, err = domain.ParseID(v)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err)
			return domain.ID{}, domain.ID{}, domain.ID{}, err
		}
	default:
		err := fmt.Errorf("bad_request")
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID format", nil)
		return domain.ID{}, domain.ID{}, domain.ID{}, err
	}

	return leaseID, tenantID, userID, nil
}

// contains checks if a string contains a substring (simple helper to avoid importing strings)
func contains(s, substr string) bool {
	return len(s) >= len(substr) && searchString(s, substr)
}

func searchString(s, substr string) bool {
	for i := 0; i+len(substr) <= len(s); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
