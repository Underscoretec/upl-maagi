package handlers

import (
	"fmt"
	"net/http"

	"maagi/internal/modules/tenant/application/resolvers"
	tenantDomain "maagi/internal/modules/tenant/domain"
	"maagi/internal/shared/customizations"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"

	"github.com/gin-gonic/gin"
)

// SetPaymentMethodCatalog wires the Stage C payment-method-catalog port.
// Called once at bootstrap (cmd/api/bootstrap/modules/tenant.go) after the
// financial module's PaymentMethodCatalog is available. Mirrors
// financialServices.PaymentMethodCatalog.SetResolverPorts — a nil-safe setter
// called post-construction because of the cross-module dependency ordering
// (the financial module must exist before it can be wired into tenant).
func (h *TenantSettingsHandler) SetPaymentMethodCatalog(port PaymentMethodCatalogPort) {
	h.paymentMethodCatalog = port
}

// SetRenterDocumentCultureResolver wires the Gap B renter document-culture
// resolver. Called once at bootstrap (cmd/api/bootstrap/modules/tenant.go) —
// both ports the resolver needs (tenant repo, country-pack reader) are
// constructed earlier in the SAME module's Startup, so unlike
// SetPaymentMethodCatalog this has no cross-module ordering concern; the
// setter exists purely so the handler can be constructed (NewTenantSettingsHandler)
// before the resolver, matching the other customizations wiring in this file.
func (h *TenantSettingsHandler) SetRenterDocumentCultureResolver(resolver *resolvers.RenterDocumentCultureResolver) {
	h.renterDocumentCulture = resolver
}

// GetRenterDocumentCulture handles GET /api/v1/tenants/current/renter-document-culture.
//
// Gap B (docs/proposals/agency/renter-statements-and-document-culture.md §2):
// returns the tenant's EFFECTIVE renter document-culture (notice_first |
// invoice_first), resolved L2 (tenant override) → L1 (country pack) → L0
// (platform default notice_first), plus which layer won. Read-only for this
// increment — no PUT/PATCH setter ships here; see the resolver's package doc
// for why (no generic PATCH-whole-settings endpoint to piggyback on without
// minting a new write path, which is out of scope for Gap B).
//
// @Summary      Get effective renter document-culture
// @Description  Returns the tenant's resolved renter document-culture (notice_first|invoice_first) and the layer it resolved from (tenant|country|default). Config + resolver + read only — no document rendering/sending behavior is gated on this value yet.
// @Tags         Tenant Settings
// @Produce      json
// @Success      200   {object}  presentation.SuccessResponse{data=GetRenterDocumentCultureResponse}
// @Failure      401   {object}  presentation.APIErrorResponse
// @Failure      500   {object}  presentation.APIErrorResponse
// @Failure      503   {object}  presentation.APIErrorResponse  "renter document-culture resolver not wired"
// @Security     BearerAuth
// @Router       /tenants/current/renter-document-culture [get]
func (h *TenantSettingsHandler) GetRenterDocumentCulture(c *gin.Context) {
	tenantID, ok := extractTenantID(c)
	if !ok {
		return
	}

	if h.renterDocumentCulture == nil {
		presentation.SendErrorResponseWithCode(c, http.StatusServiceUnavailable,
			"TENANT_RENTER_DOCUMENT_CULTURE_UNAVAILABLE",
			"renter document-culture resolver is not available",
			nil)
		return
	}

	value, source, err := h.renterDocumentCulture.ResolveWithSource(c.Request.Context(), tenantID)
	if err != nil {
		h.logger.Error("failed to resolve renter document culture",
			domain.Field{Key: "tenant_id", Value: tenantID.String()},
			domain.Field{Key: "error", Value: err.Error()},
		)
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to resolve renter document culture", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK,
		"Renter document culture retrieved successfully",
		GetRenterDocumentCultureResponse{RenterDocumentCulture: value, Source: source},
	)
}

// GetRenterDocumentCultureResponse is the success payload for
// GET /tenants/current/renter-document-culture.
type GetRenterDocumentCultureResponse struct {
	RenterDocumentCulture customizations.RenterDocumentCulture `json:"renter_document_culture"`
	// Source is one of "tenant" | "country" | "default" — the layer the
	// value resolved from.
	Source string `json:"source"`
}

// ReplaceFeeCatalog handles PUT /api/v1/tenants/current/lease-defaults/fee-catalog.
//
// Replaces the entire fee_catalog array atomically. An empty array is allowed
// (and clears the catalog — leases then fall through to the platform default).
//
// @Summary      Replace tenant fee catalog
// @Description  Atomically replaces the tenant's fee_catalog with the supplied list. Each entry is validated (code matches ^[a-z][a-z0-9_]{2,40}$, at least one of en/fr translation is non-empty, default_amount is a non-negative decimal, currency is a 3-char uppercase ISO 4217 code, default_kind is fixed|percent_of_monthly_rent). Duplicate codes are rejected. An empty array clears the catalog and falls through to the platform default at lease-creation time.
// @Tags         Tenant Settings
// @Accept       json
// @Produce      json
// @Param        body  body      ReplaceFeeCatalogRequest  true  "Full fee catalog (replaces existing)"
// @Success      200   {object}  presentation.SuccessResponse{data=UpdateLeaseDefaultsResponse}
// @Failure      400   {object}  presentation.APIErrorResponse  "TENANT_LEASE_DEFAULTS_INVALID_FEE_CATALOG — includes the offending index in the message"
// @Failure      401   {object}  presentation.APIErrorResponse
// @Failure      500   {object}  presentation.APIErrorResponse
// @Security     BearerAuth
// @Router       /tenants/current/lease-defaults/fee-catalog [put]
func (h *TenantSettingsHandler) ReplaceFeeCatalog(c *gin.Context) {
	tenantID, ok := extractTenantID(c)
	if !ok {
		return
	}

	var req ReplaceFeeCatalogRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	// Resolve each entry into a domain CatalogFee. Existing entries
	// round-trip as-is; new "label-only" entries get an auto-generated
	// code + a translations map keyed by the tenant's primary locale.
	// The tenant lookup is only needed if any entry is label-only —
	// avoid it otherwise so system-caller round-trips stay cheap.
	primaryLocale, err := h.resolvePrimaryLocale(c, tenantID, req.Fees)
	if err != nil {
		h.logger.Error("failed to resolve tenant primary locale for fee-catalog replace",
			domain.Field{Key: "tenant_id", Value: tenantID.String()},
			domain.Field{Key: "error", Value: err.Error()},
		)
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to load tenant locale", err)
		return
	}

	resolved := make([]tenantDomain.CatalogFee, 0, len(req.Fees))
	seenCodes := make(map[string]bool, len(req.Fees))
	for i, entry := range req.Fees {
		fee, vErr := resolveFeeEntry(entry, primaryLocale, seenCodes)
		if vErr != nil {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
				vErr.Code,
				fmt.Sprintf("fees[%d]: %s", i, vErr.Message),
				nil)
			return
		}
		seenCodes[fee.Code] = true
		resolved = append(resolved, fee)
	}

	candidate := tenantDomain.LeaseDefaults{FeeCatalog: resolved}
	if err := candidate.ValidateFeeCatalog(); err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
			"TENANT_LEASE_DEFAULTS_INVALID_FEE_CATALOG",
			err.Error(),
			nil)
		return
	}

	current, err := h.repo.GetLeaseDefaults(c.Request.Context(), tenantID)
	if err != nil {
		h.logger.Error("failed to load lease_defaults for fee-catalog replace",
			domain.Field{Key: "tenant_id", Value: tenantID.String()},
			domain.Field{Key: "error", Value: err.Error()},
		)
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to load lease defaults", err)
		return
	}
	current.FeeCatalog = resolved

	if err := h.repo.UpdateLeaseDefaults(c.Request.Context(), tenantID, current); err != nil {
		h.logger.Error("failed to persist fee_catalog",
			domain.Field{Key: "tenant_id", Value: tenantID.String()},
			domain.Field{Key: "error", Value: err.Error()},
		)
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to update fee catalog", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK,
		"Fee catalog updated successfully",
		UpdateLeaseDefaultsResponse{LeaseDefaults: current},
	)
}

// ReplacePaymentMethodCatalog handles PUT /api/v1/tenants/current/payment-method-catalog.
//
// Replaces the tenant's entire L2 payment-method-catalog override atomically.
// An empty array clears the override (the tenant falls back to L0+L1). Codes
// must be non-empty and unique within the request; unknown codes ARE allowed
// — Stage C decision #2 lets a tenant introduce a brand-new method code not
// present in the platform default or country pack (see C7 for how write-time
// validators downstream were updated to accept these). Guard is identical to
// ReplaceFeeCatalog: authenticated + tenant-context middleware only, no
// dedicated permission (STAGE_C_SCOPING.md decision #5 — reuse the fee-
// catalog / accounting-settings guard, do not mint a new permission).
//
// @Summary      Replace tenant payment-method catalog
// @Description  Atomically replaces the tenant's L2 payment-method-catalog override with the supplied list. Each entry must have a non-empty, unique code within the request. Unknown (tenant-custom) codes are allowed. An empty array clears the override and falls through to the platform default (L0) / country pack (L1). Invalidates the per-tenant payment-method cache on success.
// @Tags         Tenant Settings
// @Accept       json
// @Produce      json
// @Param        body  body      ReplacePaymentMethodCatalogRequest  true  "Full payment-method catalog override (replaces existing)"
// @Success      200   {object}  presentation.SuccessResponse{data=ReplacePaymentMethodCatalogResponse}
// @Failure      400   {object}  presentation.APIErrorResponse  "TENANT_PAYMENT_METHOD_CATALOG_EMPTY_CODE | TENANT_PAYMENT_METHOD_CATALOG_DUPLICATE_CODE"
// @Failure      401   {object}  presentation.APIErrorResponse
// @Failure      500   {object}  presentation.APIErrorResponse
// @Security     BearerAuth
// @Router       /tenants/current/payment-method-catalog [put]
func (h *TenantSettingsHandler) ReplacePaymentMethodCatalog(c *gin.Context) {
	tenantID, ok := extractTenantID(c)
	if !ok {
		return
	}

	var req ReplacePaymentMethodCatalogRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	if vErr := validatePaymentMethodCatalog(req.PaymentMethodCatalog); vErr != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, vErr.Code, vErr.Message, nil)
		return
	}

	if err := h.repo.UpdatePaymentMethodCatalog(c.Request.Context(), tenantID, req.PaymentMethodCatalog); err != nil {
		h.logger.Error("failed to persist payment_method_catalog",
			domain.Field{Key: "tenant_id", Value: tenantID.String()},
			domain.Field{Key: "error", Value: err.Error()},
		)
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to update payment method catalog", err)
		return
	}

	// C2 — invalidate the per-tenant resolver cache so the next
	// GET /payments/methods reflects this write instead of waiting out the
	// cache TTL. Nil-safe: a deployment where the financial module's catalog
	// hasn't been wired yet just skips this (the write itself already
	// succeeded above).
	if h.paymentMethodCatalog != nil {
		h.paymentMethodCatalog.InvalidateCacheForTenant(tenantID)
	}

	presentation.SendSuccessResponse(c, http.StatusOK,
		"Payment method catalog updated successfully",
		ReplacePaymentMethodCatalogResponse{PaymentMethodCatalog: req.PaymentMethodCatalog},
	)
}

// GetPaymentMethodCatalog handles GET /api/v1/tenants/current/payment-method-catalog.
//
// Returns the tenant's FULL inherited baseline (L0 platform default + L1
// country pack), INCLUDING methods the tenant has disabled, each tagged with
// its Source (default | override | custom) — the read model the Stage C
// admin editor needs to render toggles for every method, not just the
// enabled ones. This is deliberately different from
// GET /api/v1/payments/methods (financial module), which returns only
// enabled methods with no provenance and is unchanged by Stage C.
//
// @Summary      Get tenant payment-method catalog with provenance
// @Description  Returns the tenant's resolved L0+L1 baseline overlaid with its L2 override, INCLUDING disabled methods, each tagged with source (default|override|custom). Powers the payment-method-catalog admin editor.
// @Tags         Tenant Settings
// @Produce      json
// @Success      200   {object}  presentation.SuccessResponse{data=GetPaymentMethodCatalogResponse}
// @Failure      401   {object}  presentation.APIErrorResponse
// @Failure      500   {object}  presentation.APIErrorResponse
// @Failure      503   {object}  presentation.APIErrorResponse  "payment method catalog not wired"
// @Security     BearerAuth
// @Router       /tenants/current/payment-method-catalog [get]
func (h *TenantSettingsHandler) GetPaymentMethodCatalog(c *gin.Context) {
	tenantID, ok := extractTenantID(c)
	if !ok {
		return
	}

	if h.paymentMethodCatalog == nil {
		presentation.SendErrorResponseWithCode(c, http.StatusServiceUnavailable,
			"TENANT_PAYMENT_METHOD_CATALOG_UNAVAILABLE",
			"payment method catalog is not available",
			nil)
		return
	}

	regulatoryProfile, err := h.resolveRegulatoryProfile(c, tenantID)
	if err != nil {
		h.logger.Error("failed to resolve tenant regulatory profile for payment-method-catalog read",
			domain.Field{Key: "tenant_id", Value: tenantID.String()},
			domain.Field{Key: "error", Value: err.Error()},
		)
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to load tenant", err)
		return
	}

	methods, err := h.paymentMethodCatalog.ResolveWithProvenance(c.Request.Context(), tenantID, regulatoryProfile)
	if err != nil {
		h.logger.Error("failed to resolve payment method catalog with provenance",
			domain.Field{Key: "tenant_id", Value: tenantID.String()},
			domain.Field{Key: "error", Value: err.Error()},
		)
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to resolve payment method catalog", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK,
		"Payment method catalog retrieved successfully",
		GetPaymentMethodCatalogResponse{Methods: methods},
	)
}
