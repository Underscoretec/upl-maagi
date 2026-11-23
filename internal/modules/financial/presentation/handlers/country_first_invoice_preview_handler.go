package handlers

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	services "maagi/internal/modules/financial/application/services"
	"maagi/internal/shared/presentation"
)

// CountryFirstInvoicePreviewHandler exposes the platform-admin COUNTRY first-invoice simulator: compose a
// sample first invoice from a country's L0→L1 effective config (platform defaults + the country pack), with
// NO tenant. It powers the country-config editor's embedded simulator. Reads only — composes nothing
// persistent, consults no tenant.
type CountryFirstInvoicePreviewHandler struct {
	// provider resolves the previewer lazily (at request time): it's registered in RegisterEventHandlers,
	// which runs AFTER RegisterRoutes, so the route must not capture it eagerly.
	provider func() services.CountryFirstInvoicePreviewer
}

// NewCountryFirstInvoicePreviewHandler builds the handler over a lazy previewer provider (may return nil →
// the endpoint returns 501).
func NewCountryFirstInvoicePreviewHandler(provider func() services.CountryFirstInvoicePreviewer) *CountryFirstInvoicePreviewHandler {
	return &CountryFirstInvoicePreviewHandler{provider: provider}
}

// Preview handles GET /admin/config/countries/:code/first-invoice?rent=&currency=&lease_type=&composition_choice=
// rent is OPTIONAL: omit it for the rules-only view (profile + fee rules + provenance, no computed amounts);
// supply a positive rent for the computed composition (lines + totals). No tenant, no lease_id.
// @Router /admin/config/countries/{code}/first-invoice [get]
func (h *CountryFirstInvoicePreviewHandler) Preview(c *gin.Context) {
	var previewer services.CountryFirstInvoicePreviewer
	if h.provider != nil {
		previewer = h.provider()
	}
	if previewer == nil {
		presentation.SendErrorResponse(c, http.StatusNotImplemented, "Country first-invoice preview is not available", nil)
		return
	}

	code := strings.TrimSpace(c.Param("code"))
	if code == "" {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "CONFIG_COUNTRY_REQUIRED", "country code is required", nil)
		return
	}

	// rent is optional: absent/empty → rules-only (rent=0); present → must be > 0.
	var rent int64
	if raw := c.Query("rent"); raw != "" {
		parsed, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || parsed <= 0 {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "rent, when provided, must be a positive integer (monthly rent, minor units)", nil)
			return
		}
		rent = parsed
	}
	currency := c.DefaultQuery("currency", "XOF")
	leaseType := c.DefaultQuery("lease_type", "residential")
	compositionChoice := c.Query("composition_choice")

	preview, err := previewer.PreviewCountryFirstInvoice(c.Request.Context(), code, rent, currency, leaseType, compositionChoice)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to compose country first-invoice preview", err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Country first-invoice preview", preview)
}
