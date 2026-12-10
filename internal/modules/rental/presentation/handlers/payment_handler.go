package handlers

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"

	"maagi/internal/modules/rental/application/services"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// parsePaymentIDFromInterface converts interface{} to domain.ID, handling both string and domain.ID types
func parsePaymentIDFromInterface(val interface{}) (domain.ID, error) {
	if val == nil {
		return domain.ID{}, fmt.Errorf("nil id value")
	}
	switch v := val.(type) {
	case string:
		return domain.ParseID(v)
	case domain.ID:
		return v, nil
	case *domain.ID:
		if v == nil {
			return domain.ID{}, fmt.Errorf("nil id pointer")
		}
		return *v, nil
	default:
		return domain.ID{}, fmt.Errorf("unsupported id type: %T", val)
	}
}

// PaymentHandler serves a lease's payment rows: its invoices, mapped to
// payment rows. Payments are recorded through the financial module
// (/api/v1/payments/invoice-settlement).
type PaymentHandler struct {
	paymentService *services.PaymentService
}

func NewPaymentHandler(paymentService *services.PaymentService) *PaymentHandler {
	return &PaymentHandler{paymentService: paymentService}
}

// GetPaymentsByLease returns a lease's payment rows (its invoices).
// @Summary Get payments by lease
// @Description A lease's invoices as payment rows, each with its settlement (allocations).
// @Tags Payments
// @Produce json
// @Param lease_id path string true "Lease ID"
// @Success 200 {object} services.PaymentsResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /leases/{lease_id}/payments [get]
func (h *PaymentHandler) GetPaymentsByLease(c *gin.Context) {
	leaseID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid lease ID", err)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	tenantIDParsed, err := parsePaymentIDFromInterface(tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}

	// Plumb Accept-Language into the enrichment so period labels render in the
	// requested locale.
	ctx := services.WithLocale(c.Request.Context(), c.GetHeader("Accept-Language"))
	response, err := h.paymentService.GetPaymentsByLease(ctx, leaseID, tenantIDParsed)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get payments", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
}
