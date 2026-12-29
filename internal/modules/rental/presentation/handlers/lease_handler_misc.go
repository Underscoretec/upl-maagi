package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"maagi/internal/modules/rental/application/services"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// GetInvoicePreview returns a precomputed month preview (rent + monthly fees) for a lease.
// @Summary Get lease invoice preview
// @Description Compute invoice data for a given lease/month without creating an invoice
// @Tags Leases
// @Produce json
// @Param id path string true "Lease ID"
// @Param month query string true "Month in YYYY-MM format"
// @Success 200 {object} services.LeaseMonthlyInvoicePreview
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /leases/{id}/invoice-preview [get]
func (h *LeaseHandler) GetInvoicePreview(c *gin.Context) {
	leaseIDStr := c.Param("id")
	leaseID, err := domain.ParseID(leaseIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid lease ID", err)
		return
	}

	monthStr := c.Query("month")
	if monthStr == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "month query parameter is required", nil)
		return
	}

	month, err := time.Parse("2006-01", monthStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid month format, expected YYYY-MM", err)
		return
	}

	tenantIDVal, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	var tenantID domain.ID
	switch v := tenantIDVal.(type) {
	case domain.ID:
		tenantID = v
	case string:
		tenantID, err = domain.ParseID(v)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
			return
		}
	default:
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", nil)
		return
	}

	preview, err := h.leaseService.GetLeaseMonthlyInvoicePreview(c.Request.Context(), leaseID, month, tenantID)
	if err != nil {
		switch err {
		case services.ErrLeaseNotFound:
			presentation.SendErrorResponse(c, http.StatusNotFound, "Lease not found", err)
			return
		case services.ErrUnauthorizedLeaseAccess:
			presentation.SendErrorResponse(c, http.StatusNotFound, "Lease not found", err)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to compute invoice preview", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Invoice preview generated successfully", preview)
}

// GetPaymentSummary returns an aggregated payment balance card for a lease.
// @Summary Get lease payment summary
// @Description Returns total due, paid, arrears, penalties, outstanding, collection rate and a monthly breakdown for the specified date range.
// @Tags Leases
// @Produce json
// @Param id    path  string true  "Lease ID"
// @Param from  query string false "Start date (YYYY-MM-DD). Defaults to lease start date."
// @Param to    query string false "End date (YYYY-MM-DD). Defaults to today."
// @Success 200 {object} rentalDomain.LeasePaymentSummary
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /leases/{id}/payment-summary [get]
func (h *LeaseHandler) GetPaymentSummary(c *gin.Context) {
	leaseIDStr := c.Param("id")
	leaseID, err := domain.ParseID(leaseIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid lease ID", err)
		return
	}

	tenantIDVal, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	var tenantID domain.ID
	switch v := tenantIDVal.(type) {
	case domain.ID:
		tenantID = v
	case string:
		tenantID, err = domain.ParseID(v)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
			return
		}
	default:
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", nil)
		return
	}

	fromStr := c.Query("from")
	toStr := c.Query("to")

	summary, err := h.leaseService.GetLeasePaymentSummary(c.Request.Context(), leaseID, tenantID, fromStr, toStr)
	if err != nil {
		switch err {
		case services.ErrLeaseNotFound:
			presentation.SendErrorResponse(c, http.StatusNotFound, "Lease not found", err)
			return
		case services.ErrUnauthorizedLeaseAccess:
			presentation.SendErrorResponse(c, http.StatusNotFound, "Lease not found", err)
			return
		case services.ErrInvalidSummaryRange:
			presentation.SendErrorResponse(c, http.StatusBadRequest, "'from' date must not be after 'to' date", err)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve payment summary", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Payment summary retrieved successfully", summary)
}
