package handlers

import (
	"fmt"
	"net/http"

	tenantDomain "maagi/internal/modules/tenant/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"

	"github.com/gin-gonic/gin"
)

// UpdateAccountingSettings handles PATCH /api/v1/tenants/current/accounting-settings.
//
// Validates and persists the per-tenant owner-statement attribution mode. Only
// "clearance" and "deposit" are accepted; anything else returns HTTP 400 with
// error code TENANT_INVALID_ATTRIBUTION_MODE.
func (h *TenantSettingsHandler) UpdateAccountingSettings(c *gin.Context) {
	tenantIDValue, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant ID not found in context", nil)
		return
	}
	tenantID, ok := tenantIDValue.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Invalid tenant ID type", nil)
		return
	}

	var req UpdateAccountingSettingsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	if !validAttributionModes[req.AttributionMode] {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
			"TENANT_INVALID_ATTRIBUTION_MODE",
			"attribution_mode must be 'clearance' or 'deposit'",
			nil,
		)
		return
	}

	if err := h.repo.UpdateOwnerStatementAttributionMode(c.Request.Context(), tenantID, req.AttributionMode); err != nil {
		h.logger.Error("failed to update owner_statement_attribution_mode",
			domain.Field{Key: "tenant_id", Value: tenantID.String()},
			domain.Field{Key: "error", Value: err.Error()},
		)
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to update accounting settings", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK,
		"Accounting settings updated successfully",
		UpdateAccountingSettingsResponse{
			Accounting: accountingSettingsView{AttributionMode: req.AttributionMode},
		},
	)
}

// UpdateLeaseDefaults handles PATCH /api/v1/tenants/current/lease-defaults.
//
// Sparse-merges the supplied payment_profile fields into the existing tenant
// LeaseDefaults. Missing fields keep their current values. After merging,
// validates the whole payment_profile and persists it. Fee codes referenced
// inside first_payment must already exist in the current fee_catalog (use
// PUT /current/lease-defaults/fee-catalog first to seed them).
//
// @Summary      Update tenant lease defaults
// @Description  Sparse-merges the supplied payment_profile fields into the tenant's lease defaults. Missing fields keep their current values. Validates basis (advance|arrears), frequency (monthly|bimonthly|quarterly|quadrimonthly|semi_annually|annually), due_day (1..31), due_day_overflow (clamp|next_month), grace_days (0..31), lead_time_days (0..90), first_payment.deposit_months (0..12), first_payment.prepaid_rent_months (0..12), and that every first_payment.fee_codes entry references a code currently in the fee_catalog.
// @Tags         Tenant Settings
// @Accept       json
// @Produce      json
// @Param        body  body      UpdateLeaseDefaultsRequest  true  "Sparse payment_profile patch"
// @Success      200   {object}  presentation.SuccessResponse{data=UpdateLeaseDefaultsResponse}
// @Failure      400   {object}  presentation.APIErrorResponse  "TENANT_LEASE_DEFAULTS_INVALID_BASIS | INVALID_FREQUENCY | INVALID_DUE_DAY | INVALID_OVERFLOW | INVALID_DEPOSIT_MONTHS | INVALID_PREPAID_MONTHS | UNKNOWN_FEE_CODE"
// @Failure      401   {object}  presentation.APIErrorResponse
// @Failure      500   {object}  presentation.APIErrorResponse
// @Security     BearerAuth
// @Router       /tenants/current/lease-defaults [patch]
func (h *TenantSettingsHandler) UpdateLeaseDefaults(c *gin.Context) {
	tenantID, ok := extractTenantID(c)
	if !ok {
		return
	}

	var req UpdateLeaseDefaultsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	current, err := h.repo.GetLeaseDefaults(c.Request.Context(), tenantID)
	if err != nil {
		h.logger.Error("failed to load lease_defaults",
			domain.Field{Key: "tenant_id", Value: tenantID.String()},
			domain.Field{Key: "error", Value: err.Error()},
		)
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to load lease defaults", err)
		return
	}

	if req.PaymentProfile != nil {
		mergedProfile, vErr := mergePaymentProfilePatch(current.PaymentProfile, req.PaymentProfile)
		if vErr != nil {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
				vErr.Code, vErr.Message, nil)
			return
		}
		// Cross-field check: every fee_code must be present in the current
		// catalog. We can only validate this AFTER the merge because the
		// caller may supply fee_codes that reference existing catalog entries.
		if mergedProfile.FirstPayment.FeeCodes != nil {
			for _, code := range mergedProfile.FirstPayment.FeeCodes {
				if _, lookErr := current.LookupFee(code); lookErr != nil {
					presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
						"TENANT_LEASE_DEFAULTS_UNKNOWN_FEE_CODE",
						fmt.Sprintf("fee_codes references unknown code %q (not in fee_catalog)", code),
						nil)
					return
				}
			}
		}
		current.PaymentProfile = &mergedProfile
	}

	// Apply field-clear operations AFTER the merge so a single request can
	// override one field and reset another in one round-trip. Clearing a
	// field removes the tenant-level (L2) override and lets the resolver
	// fall back to L1 / L0. See the godoc on Request.Clear above for the
	// supported path vocabulary.
	if len(req.Clear) > 0 {
		if vErr := applyClears(&current, req.Clear); vErr != nil {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
				vErr.Code, vErr.Message, nil)
			return
		}
	}

	if req.StatementDayOfMonth != nil {
		if *req.StatementDayOfMonth < 1 || *req.StatementDayOfMonth > 28 {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
				"TENANT_LEASE_DEFAULTS_INVALID_STATEMENT_DAY",
				"statement_day_of_month must be between 1 and 28 (avoiding 29-31 because not every month has those days)",
				nil)
			return
		}
		current.StatementDayOfMonth = *req.StatementDayOfMonth
	}

	if err := h.repo.UpdateLeaseDefaults(c.Request.Context(), tenantID, current); err != nil {
		h.logger.Error("failed to update lease_defaults",
			domain.Field{Key: "tenant_id", Value: tenantID.String()},
			domain.Field{Key: "error", Value: err.Error()},
		)
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to update lease defaults", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK,
		"Lease defaults updated successfully",
		UpdateLeaseDefaultsResponse{LeaseDefaults: current},
	)
}

// UpdateFeatureFlags handles PATCH /api/v1/tenants/:id/feature-flags.
//
// Flips per-tenant feature flags. Each flag field in the request is optional
// and independent — a patch may touch one or both:
//   - `temporal_enabled` — the Temporal.io pilot kill switch. When false
//     (default), the Workflow Starter Consumer skips dispatch for the target
//     tenant; existing fire-and-forget handlers cover the work. When true,
//     the workflow runs in parallel until Phase 0 cutover removes the legacy
//     path.
//   - `disbursement_clearance_gate_enabled` (F2b-A) — the per-org override
//     for the owner-disbursement clearance gate consulted by
//     DisbursementService.Create. nil/omitted inherits the platform-wide
//     default (config.FeatureFlags.DisbursementClearanceGateEnabled, OFF);
//     an explicit true/false here always wins over that default for this
//     tenant.
//
// Platform admin only: pilot enablement is a cross-tenant operation that
// must not be self-served by agency admins (compliance + rollout cadence
// are platform-team responsibilities). The route is registered under the
// systemAdminRoutes group, which gates on SystemAdminOnlyMiddleware.
//
// Target tenant is taken from the :id URL param (not from JWT) because the
// caller's JWT tenant is the platform/system tenant — they're operating on
// a DIFFERENT tenant's settings.
//
// @Summary      Update tenant feature flags (platform admin only)
// @Description  Flip per-tenant pilot/feature flags: the Temporal.io workflow pilot and the F2b-A owner-disbursement clearance-gate per-org override.
// @Tags         tenants
// @Accept       json
// @Produce      json
// @Param        id   path string true "Target tenant ID (UUID)"
// @Param        request body UpdateFeatureFlagsRequest true "Flag patch — only fields present are updated"
// @Success      200 {object} presentation.SuccessResponse{data=UpdateFeatureFlagsResponse}
// @Failure      400 {object} presentation.APIErrorResponse
// @Failure      401 {object} presentation.APIErrorResponse
// @Failure      403 {object} presentation.APIErrorResponse "Not a platform admin"
// @Failure      500 {object} presentation.APIErrorResponse
// @Security     BearerAuth
// @Router       /api/v1/tenants/{id}/feature-flags [patch]
func (h *TenantSettingsHandler) UpdateFeatureFlags(c *gin.Context) {
	idParam := c.Param("id")
	if idParam == "" {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
			"TENANT_FEATURE_FLAGS_MISSING_ID",
			"Tenant ID is required in URL path",
			nil,
		)
		return
	}
	tenantID, err := domain.ParseID(idParam)
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
			"TENANT_FEATURE_FLAGS_INVALID_ID",
			"Tenant ID must be a valid UUID",
			err,
		)
		return
	}

	var req UpdateFeatureFlagsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	if req.TemporalEnabled == nil && req.DisbursementClearanceGateEnabled == nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
			"TENANT_FEATURE_FLAGS_EMPTY_PATCH",
			"Request body must include at least one flag to update",
			nil,
		)
		return
	}

	resp := UpdateFeatureFlagsResponse{}

	if req.TemporalEnabled != nil {
		if err := h.repo.UpdateTemporalEnabled(c.Request.Context(), tenantID, *req.TemporalEnabled); err != nil {
			h.logger.Error("failed to update temporal_enabled flag",
				domain.Field{Key: "tenant_id", Value: tenantID.String()},
				domain.Field{Key: "requested_value", Value: *req.TemporalEnabled},
				domain.Field{Key: "error", Value: err.Error()},
			)
			presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to update feature flags", err)
			return
		}
		h.logger.Info("feature flag updated by platform admin",
			domain.Field{Key: "target_tenant_id", Value: tenantID.String()},
			domain.Field{Key: "flag", Value: "temporal_enabled"},
			domain.Field{Key: "value", Value: *req.TemporalEnabled},
		)
		resp.TemporalEnabled = req.TemporalEnabled
	}

	if req.DisbursementClearanceGateEnabled != nil {
		if err := h.repo.UpdateDisbursementClearanceGateEnabled(c.Request.Context(), tenantID, *req.DisbursementClearanceGateEnabled); err != nil {
			h.logger.Error("failed to update disbursement_clearance_gate_enabled flag",
				domain.Field{Key: "tenant_id", Value: tenantID.String()},
				domain.Field{Key: "requested_value", Value: *req.DisbursementClearanceGateEnabled},
				domain.Field{Key: "error", Value: err.Error()},
			)
			presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to update feature flags", err)
			return
		}
		h.logger.Info("feature flag updated by platform admin",
			domain.Field{Key: "target_tenant_id", Value: tenantID.String()},
			domain.Field{Key: "flag", Value: "disbursement_clearance_gate_enabled"},
			domain.Field{Key: "value", Value: *req.DisbursementClearanceGateEnabled},
		)
		resp.DisbursementClearanceGateEnabled = req.DisbursementClearanceGateEnabled
	}

	presentation.SendSuccessResponse(c, http.StatusOK,
		"Feature flags updated successfully",
		resp,
	)
}

// UpdateRenterPaymentPolicy handles PATCH /api/v1/tenants/current/renter-payment-policy
// — an agency opts out of renter partial/overpayment (both default ON).
func (h *TenantSettingsHandler) UpdateRenterPaymentPolicy(c *gin.Context) {
	tenantID, ok := extractTenantID(c)
	if !ok {
		return
	}

	var req UpdateRenterPaymentPolicyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	tnt, err := h.repo.FindByID(c.Request.Context(), tenantID)
	if err != nil || tnt == nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to load tenant settings", err)
		return
	}

	// Merge onto the current override so a single field can be changed in isolation.
	policy := tnt.Settings.RenterPayment
	if req.AllowPartialPayments != nil {
		policy.AllowPartialPayments = req.AllowPartialPayments
	}
	if req.AllowOverpayment != nil {
		policy.AllowOverpayment = req.AllowOverpayment
	}

	if err := h.repo.UpdateRenterPaymentPolicy(c.Request.Context(), tenantID, policy); err != nil {
		h.logger.Error("failed to update renter_payment policy",
			domain.Field{Key: "tenant_id", Value: tenantID.String()},
			domain.Field{Key: "error", Value: err.Error()},
		)
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to update renter payment policy", err)
		return
	}

	// Report the effective values (nil → default ON).
	effective := tenantDomain.TenantSettings{RenterPayment: policy}
	presentation.SendSuccessResponse(c, http.StatusOK,
		"Renter payment policy updated successfully",
		UpdateRenterPaymentPolicyResponse{
			AllowPartialPayments: effective.AllowPartialPayments(),
			AllowOverpayment:     effective.AllowOverpayment(),
		},
	)
}

// UpdateControlCenterCloseRequest patches the tenant's Financial Control
// Center month-end-close checklist override (Fix 3,
// finance-control-center-and-clearance.md). Both fields are pointers so an
// omitted field is left unchanged (merge semantics, mirroring
// UpdateRenterPaymentPolicyRequest): Enabled nil leaves the current
// enabled/disabled state; TaskKeys nil leaves the current task-key subset,
// while an explicit `"task_keys": []` clears it back to "all standard
// tasks" (TaskKeys is *[]string, not []string, specifically so this empty-
// array case is distinguishable from "omitted").
//
// NOTE: task keys are NOT validated against reporting's StandardCloseTasks
// here — the tenant module does not import reporting (cross-module coupling
// discipline, same reasoning as control_center_ports.go's two financial
// ports). An unknown key is simply never rendered by
// controlCenterCloseTaskUniverse on the reporting side.
type UpdateControlCenterCloseRequest struct {
	Enabled  *bool     `json:"enabled,omitempty"`
	TaskKeys *[]string `json:"task_keys,omitempty"`
}

// UpdateControlCenterCloseResponse returns the effective override after the
// patch.
type UpdateControlCenterCloseResponse struct {
	Enabled  bool     `json:"enabled"`
	TaskKeys []string `json:"task_keys"`
}

// UpdateControlCenterClose handles PATCH
// /api/v1/tenants/current/control-center-close — an agency disables the
// month-end-close checklist entirely, or restricts it to a subset of the
// standard tasks. Default (never called) = enabled, all standard tasks.
func (h *TenantSettingsHandler) UpdateControlCenterClose(c *gin.Context) {
	tenantID, ok := extractTenantID(c)
	if !ok {
		return
	}

	var req UpdateControlCenterCloseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	tnt, err := h.repo.FindByID(c.Request.Context(), tenantID)
	if err != nil || tnt == nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to load tenant settings", err)
		return
	}

	// Merge onto the current override so a single field can be changed in isolation.
	config := tnt.Settings.ControlCenterClose
	if req.Enabled != nil {
		config.Enabled = req.Enabled
	}
	if req.TaskKeys != nil {
		config.TaskKeys = *req.TaskKeys
	}

	if err := h.repo.UpdateControlCenterClose(c.Request.Context(), tenantID, config); err != nil {
		h.logger.Error("failed to update control_center_close config",
			domain.Field{Key: "tenant_id", Value: tenantID.String()},
			domain.Field{Key: "error", Value: err.Error()},
		)
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to update month-end close configuration", err)
		return
	}

	// Report the effective values (nil Enabled → default true).
	effective := tenantDomain.TenantSettings{ControlCenterClose: config}
	presentation.SendSuccessResponse(c, http.StatusOK,
		"Month-end close configuration updated successfully",
		UpdateControlCenterCloseResponse{
			Enabled:  effective.ControlCenterCloseEnabled(),
			TaskKeys: effective.ControlCenterCloseTaskKeys(),
		},
	)
}
