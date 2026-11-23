package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	services "maagi/internal/modules/financial/application/services"
	"maagi/internal/shared/presentation"
)

// FirstInvoicePreviewHandler exposes the read-only first-invoice simulator: resolve the tenant's
// effective first-invoice config (L0→L2 payment profile + fee catalog) and compose a sample first
// invoice for a given rent + lease type, returning the RULES (with provenance) + the computed result.
type FirstInvoicePreviewHandler struct {
	// provider resolves the previewer lazily (at request time): it's registered in
	// RegisterEventHandlers, which runs AFTER RegisterRoutes, so the route must not capture it eagerly.
	provider func() services.FirstInvoicePreviewer
}

// NewFirstInvoicePreviewHandler builds the handler over a lazy previewer provider (may return nil →
// the endpoint returns 501).
func NewFirstInvoicePreviewHandler(provider func() services.FirstInvoicePreviewer) *FirstInvoicePreviewHandler {
	return &FirstInvoicePreviewHandler{provider: provider}
}

// Preview handles GET /config/first-invoice?rent=&currency=&lease_type=&composition_choice=
// rent is OPTIONAL: omit it for the rules-only view (profile + fee rules + provenance, no computed
// amounts); supply a positive rent for the computed composition (lines + totals).
// @Router /config/first-invoice [get]
func (h *FirstInvoicePreviewHandler) Preview(c *gin.Context) {
	var previewer services.FirstInvoicePreviewer
	if h.provider != nil {
		previewer = h.provider()
	}
	if previewer == nil {
		presentation.SendErrorResponse(c, http.StatusNotImplemented, "First-invoice preview is not available", nil)
		return
	}
	tenantID, ok := extractCtxID(c, "tenant_id")
	if !ok {
		return
	}

	// lease_id is optional: present → lease mode (resolve through L3, use the lease's real rent/type).
	leaseID, ok := parseOptionalCtxID(c, "lease_id")
	if !ok {
		return
	}

	// rent is optional: absent/empty → rules-only (rent=0); present → must be > 0. Ignored in lease mode.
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

	// Optional UNSAVED-editor overrides for a live sample preview (ignored in lease mode). Each is applied
	// only when present, so the preview reflects what the admin is editing before they Save.
	ctx := c.Request.Context()
	if leaseID.IsZero() {
		if ov := parseFirstInvoiceOverride(c); ov != nil {
			ctx = services.WithFirstInvoiceOverride(ctx, ov)
		}
	}

	preview, err := previewer.PreviewFirstInvoice(ctx, tenantID, leaseID, rent, currency, leaseType, compositionChoice)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to compose first-invoice preview", err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "First-invoice preview", preview)
}

// parseFirstInvoiceOverride reads the optional live-preview override query params
// (deposit_months, prepaid_rent_months, fee_codes) and returns an override when at least one is present,
// else nil. deposit_months/prepaid_rent_months must be non-negative integers; fee_codes is a comma-
// separated list (an explicit empty value means "no fees selected", distinct from the param being absent).
func parseFirstInvoiceOverride(c *gin.Context) *services.FirstInvoicePreviewOverride {
	ov := &services.FirstInvoicePreviewOverride{}
	present := false
	if raw, ok := c.GetQuery("deposit_months"); ok {
		if n, err := strconv.Atoi(raw); err == nil && n >= 0 {
			ov.DepositMonths = &n
			present = true
		}
	}
	if raw, ok := c.GetQuery("prepaid_rent_months"); ok {
		if n, err := strconv.Atoi(raw); err == nil && n >= 0 {
			ov.PrepaidMonths = &n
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
	if raw, ok := c.GetQuery("term_months"); ok {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 {
			ov.LeaseMonths = &n
			present = true
		}
	}
	// fee_qty / fee_amount: "code:value,code2:value2" — per-fee page count / monthly amount for the sim.
	if m := parseCodeFloatMap(c.Query("fee_qty")); len(m) > 0 {
		ov.QuantityByCode = m
		present = true
	}
	if raw := c.Query("fee_amount"); raw != "" {
		amts := map[string]int64{}
		for code, v := range parseCodeFloatMap(raw) {
			if v >= 0 {
				amts[code] = int64(v)
			}
		}
		if len(amts) > 0 {
			ov.AmountByCode = amts
			present = true
		}
	}
	// custom_lines: JSON array of {label, amount, discount} — the editor's one-time custom fees and
	// discounts. Invalid JSON or invalid lines are ignored (the save path validates them strictly).
	if lines := parseCustomLines(c.Query("custom_lines")); len(lines) > 0 {
		ov.CustomLines = lines
		present = true
	}
	if !present {
		return nil
	}
	return ov
}

// parseCustomLines decodes the custom_lines query param, keeping only lines with a label and a
// positive amount.
func parseCustomLines(raw string) []services.CustomFirstPaymentLine {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	var wire []struct {
		Label    string `json:"label"`
		Amount   int64  `json:"amount"`
		Discount bool   `json:"discount"`
	}
	if err := json.Unmarshal([]byte(raw), &wire); err != nil {
		return nil
	}
	out := make([]services.CustomFirstPaymentLine, 0, len(wire))
	for _, w := range wire {
		if strings.TrimSpace(w.Label) == "" || w.Amount <= 0 {
			continue
		}
		out = append(out, services.CustomFirstPaymentLine{Label: w.Label, Amount: w.Amount, Discount: w.Discount})
	}
	return out
}

// parseCodeFloatMap parses a "code:value,code2:value2" list into a map, skipping malformed entries.
func parseCodeFloatMap(raw string) map[string]float64 {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	out := map[string]float64{}
	for _, part := range strings.Split(raw, ",") {
		kv := strings.SplitN(part, ":", 2)
		if len(kv) != 2 {
			continue
		}
		code := strings.TrimSpace(kv[0])
		v, err := strconv.ParseFloat(strings.TrimSpace(kv[1]), 64)
		if code == "" || err != nil {
			continue
		}
		out[code] = v
	}
	return out
}
