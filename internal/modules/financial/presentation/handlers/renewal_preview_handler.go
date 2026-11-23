package handlers

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	services "maagi/internal/modules/financial/application/services"
	"maagi/internal/shared/presentation"
)

// RenewalPreviewHandler exposes the read-only renewal simulator: resolve the tenant's effective renewal
// config (billing.renewal.* + fee catalog) and compose a sample renewal invoice (billing_role=renewal)
// for a given rent + lease type. Parallel to FirstInvoicePreviewHandler.
type RenewalPreviewHandler struct {
	// provider resolves the previewer lazily (at request time): it's registered in
	// RegisterEventHandlers, which runs AFTER RegisterRoutes.
	provider func() services.RenewalPreviewer
}

// NewRenewalPreviewHandler builds the handler over a lazy previewer provider (may return nil → 501).
func NewRenewalPreviewHandler(provider func() services.RenewalPreviewer) *RenewalPreviewHandler {
	return &RenewalPreviewHandler{provider: provider}
}

// Preview handles GET /config/renewal?rent=&currency=&lease_type=&composition_choice=
// rent is OPTIONAL: omit it for the rules-only view; supply a positive rent for the computed composition.
// @Router /config/renewal [get]
func (h *RenewalPreviewHandler) Preview(c *gin.Context) {
	var previewer services.RenewalPreviewer
	if h.provider != nil {
		previewer = h.provider()
	}
	if previewer == nil {
		presentation.SendErrorResponse(c, http.StatusNotImplemented, "Renewal preview is not available", nil)
		return
	}
	tenantID, ok := extractCtxID(c, "tenant_id")
	if !ok {
		return
	}

	leaseID, ok := parseOptionalCtxID(c, "lease_id")
	if !ok {
		return
	}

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

	// Optional UNSAVED-editor overrides for a live sample preview (ignored in lease mode).
	ctx := c.Request.Context()
	if leaseID.IsZero() {
		if ov := parseRenewalOverride(c); ov != nil {
			ctx = services.WithRenewalOverride(ctx, ov)
		}
	}

	preview, err := previewer.PreviewRenewal(ctx, tenantID, leaseID, rent, currency, leaseType, compositionChoice)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to compose renewal preview", err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Renewal preview", preview)
}

// parseRenewalOverride reads the optional live-preview override query params (recollect_deposit,
// advance_rent_months, fee_codes) and returns an override when at least one is present, else nil.
func parseRenewalOverride(c *gin.Context) *services.RenewalPreviewOverride {
	ov := &services.RenewalPreviewOverride{}
	present := false
	if raw, ok := c.GetQuery("recollect_deposit"); ok {
		if b, err := strconv.ParseBool(raw); err == nil {
			ov.RecollectDeposit = &b
			present = true
		}
	}
	if raw, ok := c.GetQuery("advance_rent_months"); ok {
		if n, err := strconv.Atoi(raw); err == nil && n >= 0 {
			ov.AdvanceMonths = &n
			present = true
		}
	}
	if raw, ok := c.GetQuery("fee_codes"); ok {
		codes := []string{}
		for _, part := range strings.Split(raw, ",") {
			if s := strings.TrimSpace(part); s != "" {
				codes = append(codes, s)
			}
		}
		ov.FeeCodes = &codes
		present = true
	}
	if !present {
		return nil
	}
	return ov
}
