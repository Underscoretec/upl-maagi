package handlers

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"maagi/internal/modules/tenant/application/services"
	tenantDomain "maagi/internal/modules/tenant/domain"
	"maagi/internal/shared/config"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/numbering"
	"maagi/internal/shared/presentation"

	"github.com/gin-gonic/gin"
)

// tenantActionVerbSunset is the RFC 1123 sunset date carried on the 410 Gone
// responses of the removed legacy action-verb POSTs (suspend/activate/reset).
// The replacement is PATCH /api/v1/tenants/:id with an {"action":...} body.
const tenantActionVerbSunset = "Mon, 11 Aug 2026 00:00:00 GMT"

// validAgencyTypes contains all valid agency type values
var validAgencyTypes = map[tenantDomain.AgencyType]bool{
	tenantDomain.AgencyTypeIndependent: true,
	tenantDomain.AgencyTypeFranchise:   true,
	tenantDomain.AgencyTypeNetwork:     true,
	tenantDomain.AgencyTypeBrokerage:   true,
}

// isValidAgencyType checks if an agency type string is a valid AgencyType
func isValidAgencyType(agencyType string) bool {
	return validAgencyTypes[tenantDomain.AgencyType(agencyType)]
}

// getValidAgencyTypeList returns a comma-separated list of valid agency types
func getValidAgencyTypeList() string {
	return "independent_agency, franchise, network, brokerage"
}

// TenantHandler handles HTTP requests for tenant operations
type TenantHandler struct {
	tenantService     *services.TenantService
	onboardingService *services.OnboardingService
	featureFlags      *config.FeatureFlags
}


// NewTenantHandler creates a new tenant handler
func NewTenantHandler(tenantService *services.TenantService, onboardingService *services.OnboardingService, featureFlags *config.FeatureFlags) *TenantHandler {
	if featureFlags == nil {
		featureFlags = config.DefaultFeatureFlags()
	}
	return &TenantHandler{
		tenantService:     tenantService,
		onboardingService: onboardingService,
		featureFlags:      featureFlags,
	}
}

// RegisterTenant handles public self-signup tenant registration.
// Gated by the self_signup_enabled feature flag.
func (h *TenantHandler) RegisterTenant(c *gin.Context) {
	if !h.featureFlags.IsSelfSignupEnabled() {
		presentation.SendErrorResponse(c, http.StatusForbidden, "Self-signup is currently disabled", nil)
		return
	}
	h.CreateTenant(c)
}

// CreateTenant creates a new tenant
func (h *TenantHandler) CreateTenant(c *gin.Context) {
	var req services.CreateTenantRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	// Validate agency_type if provided
	if req.AgencyType != "" && !isValidAgencyType(req.AgencyType) {
		presentation.SendErrorResponse(c, http.StatusBadRequest,
			fmt.Sprintf("Invalid agency_type '%s'. Valid values are: %s", req.AgencyType, getValidAgencyTypeList()), nil)
		return
	}

	tenant, err := h.tenantService.CreateTenant(c.Request.Context(), req)
	if err != nil {
		h.handleError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusCreated, "Tenant created successfully", tenant)
}

// CreateTenantExpress creates a new tenant using express streamlined flow
func (h *TenantHandler) CreateTenantExpress(c *gin.Context) {
	var req services.ExpressTenantRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	// Validate agency_type if provided
	if req.AgencyType != "" && !isValidAgencyType(req.AgencyType) {
		presentation.SendErrorResponse(c, http.StatusBadRequest,
			fmt.Sprintf("Invalid agency_type '%s'. Valid values are: %s", req.AgencyType, getValidAgencyTypeList()), nil)
		return
	}

	tenant, err := h.tenantService.CreateTenantExpress(c.Request.Context(), req)
	if err != nil {
		h.handleError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusCreated, "Express tenant created successfully", tenant)
}

// GetTenantTemplates retrieves available tenant templates
func (h *TenantHandler) GetTenantTemplates(c *gin.Context) {
	templates := []map[string]interface{}{
		{
			"id":          "real-estate",
			"name":        "Real Estate Agency",
			"description": "Complete setup for real estate agencies with sales and rental operations",
			"agencyType":  "independent_agency",
			"features": []string{
				"Property listings management",
				"Client relationship tools",
				"Transaction tracking",
				"Marketing automation",
				"Commission management",
			},
			"limits": map[string]interface{}{
				"maxUsers":      25,
				"maxProperties": 500,
			},
			"recommended": true,
		},
		{
			"id":          "property-owner",
			"name":        "Property Owner",
			"description": "Optimized for individual property owners managing their portfolios",
			"agencyType":  "independent_agency",
			"features": []string{
				"Portfolio management",
				"Rental income tracking",
				"Maintenance scheduling",
				"Tenant communications",
				"Financial reporting",
			},
			"limits": map[string]interface{}{
				"maxUsers":      5,
				"maxProperties": 100,
			},
			"recommended": false,
		},
		{
			"id":          "management",
			"name":        "Property Management Company",
			"description": "Designed for property management companies handling multiple clients",
			"agencyType":  "brokerage",
			"features": []string{
				"Multi-client management",
				"Bulk operations",
				"Advanced reporting",
				"Vendor management",
				"Compliance tracking",
			},
			"limits": map[string]interface{}{
				"maxUsers":      50,
				"maxProperties": 1000,
			},
			"recommended": false,
		},
		{
			"id":          "custom",
			"name":        "Custom Setup",
			"description": "Blank setup allowing full customization",
			"agencyType":  "independent_agency",
			"features": []string{
				"Empty configuration",
				"Manual feature selection",
				"Custom role definitions",
				"Flexible workflows",
				"Tailored permissions",
			},
			"limits": map[string]interface{}{
				"maxUsers":      10,
				"maxProperties": 50,
			},
			"recommended": false,
		},
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Templates retrieved successfully", templates)
}

// GetTenant retrieves a tenant by ID
func (h *TenantHandler) GetTenant(c *gin.Context) {
	idStr := c.Param("id")
	id, err := domain.ParseID(idStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", err)
		return
	}

	tenant, err := h.tenantService.GetTenant(c.Request.Context(), id)
	if err != nil {
		h.handleError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Tenant retrieved successfully", tenant)
}

// GetCurrentTenant retrieves the authenticated user's tenant information
func (h *TenantHandler) GetCurrentTenant(c *gin.Context) {
	// Extract tenant ID from authenticated user context (set by auth middleware as "tenant_id")
	tenantIDValue, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant ID not found in context", nil)
		return
	}

	// Auth middleware stores tenant_id as domain.ID, but handle string for compatibility
	var tenantID domain.ID
	switch v := tenantIDValue.(type) {
	case domain.ID:
		tenantID = v
	case string:
		parsed, err := domain.ParseID(v)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", err)
			return
		}
		tenantID = parsed
	default:
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Invalid tenant ID format in context", nil)
		return
	}

	tenant, err := h.tenantService.GetTenant(c.Request.Context(), tenantID)
	if err != nil {
		h.handleError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Current tenant retrieved successfully", tenant)
}

// SetAgencyCode sets the current agency's short code (the {TENANT_CODE}
// numbering token). PUT /api/v1/tenants/current/agency-code
func (h *TenantHandler) SetAgencyCode(c *gin.Context) {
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
	var req struct {
		ShortCode string `json:"short_code"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}
	tenant, err := h.tenantService.SetAgencyShortCode(c.Request.Context(), tenantID, req.ShortCode)
	if err != nil {
		if errors.Is(err, services.ErrInvalidAgencyShortCode) {
			presentation.SendErrorResponseWithDetails(c, http.StatusBadRequest, numbering.CodeAgencyShortCodeInvalid,
				"Agency code must be 2-10 characters: letters, digits and hyphens", map[string]string{"field": "short_code"})
			return
		}
		h.handleError(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Agency code updated", tenant)
}

// UpdateTenant updates an existing tenant
func (h *TenantHandler) UpdateTenant(c *gin.Context) {
	idStr := c.Param("id")
	id, err := domain.ParseID(idStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", err)
		return
	}

	var req services.UpdateTenantRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	tenant, err := h.tenantService.UpdateTenant(c.Request.Context(), id, req)
	if err != nil {
		h.handleError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Tenant updated successfully", tenant)
}

// ListTenants retrieves a paginated list of tenants
func (h *TenantHandler) ListTenants(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	tenants, err := h.tenantService.ListTenants(c.Request.Context(), page, limit)
	if err != nil {
		h.handleError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Tenants retrieved successfully", tenants)
}

// SearchTenants searches for tenants
func (h *TenantHandler) SearchTenants(c *gin.Context) {
	query := c.Query("q")
	if query == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Search query is required", nil)
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	tenants, err := h.tenantService.SearchTenants(c.Request.Context(), query, page, limit)
	if err != nil {
		h.handleError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Search completed successfully", tenants)
}

// SuspendTenant is the removed legacy action-verb endpoint.
//
// Removed: use PATCH /api/v1/tenants/:id with {"action":"suspend","reason":"..."}
// instead. Returns 410 Gone. See docs/proposals/api-simplification/
// patch-on-action-migration-tenant-admin-actions.md.
//
// @Deprecated
func (h *TenantHandler) SuspendTenant(c *gin.Context) {
	presentation.SendEndpointRemoved(c, presentation.DeprecationInfo{
		Sunset:    tenantActionVerbSunset,
		Successor: "/api/v1/tenants/:id",
		Message:   `Use PATCH /api/v1/tenants/:id with {"action":"suspend","reason":"..."}`,
	})
}

// ActivateTenant is the removed legacy action-verb endpoint.
//
// Removed: use PATCH /api/v1/tenants/:id with {"action":"activate"} instead.
// Returns 410 Gone.
//
// @Deprecated
func (h *TenantHandler) ActivateTenant(c *gin.Context) {
	presentation.SendEndpointRemoved(c, presentation.DeprecationInfo{
		Sunset:    tenantActionVerbSunset,
		Successor: "/api/v1/tenants/:id",
		Message:   `Use PATCH /api/v1/tenants/:id with {"action":"activate"}`,
	})
}

// DeleteTenant deletes a tenant
func (h *TenantHandler) DeleteTenant(c *gin.Context) {
	idStr := c.Param("id")
	id, err := domain.ParseID(idStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", err)
		return
	}

	type DeleteRequest struct {
		Reason string `json:"reason" binding:"required"`
	}

	var req DeleteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "The 'reason' field is required", nil)
		return
	}

	if err := h.tenantService.DeleteTenant(c.Request.Context(), id, req.Reason); err != nil {
		h.handleError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Tenant deactivated successfully", nil)
}

// ResetTenantData is the removed legacy action-verb endpoint.
//
// Removed: use PATCH /api/v1/tenants/:id with
// {"action":"reset","reason":"...","confirmation":"<tenant-name>"} instead.
// Returns 410 Gone.
//
// @Deprecated
func (h *TenantHandler) ResetTenantData(c *gin.Context) {
	presentation.SendEndpointRemoved(c, presentation.DeprecationInfo{
		Sunset:    tenantActionVerbSunset,
		Successor: "/api/v1/tenants/:id",
		Message:   `Use PATCH /api/v1/tenants/:id with {"action":"reset","reason":"...","confirmation":"<tenant-name>"}`,
	})
}

// ─── PATCH /tenants/:id (dispatch-on-action) ─────────────────────────
//
// Single endpoint that replaces the three legacy action-verb POSTs:
//
//   POST /:id/suspend  → PATCH /:id { action: "suspend",  reason }
//   POST /:id/activate → PATCH /:id { action: "activate" }
//   POST /:id/reset    → PATCH /:id { action: "reset", reason, confirmation }
//
// Architecture per docs/proposals/api-simplification/patch-on-action-migration-tenant-admin-actions.md
// (Phase 1 — dispatcher alongside legacy POSTs; +Phase 3 — Deprecation
// headers on the legacy POSTs from this commit forward).
//
// Same three rules as the lease lifecycle dispatcher (F7):
//   1. `action` is required — missing → 400 TENANT_ACTION_MISSING.
//   2. Action set is closed — unknown → 400 TENANT_ACTION_UNKNOWN.
//   3. Body must not mix transition + edit. The existing PUT /:id
//      handles full-resource edits (name, settings, etc.); PATCH /:id
//      handles transitions. Sending both in one body → 400
//      TENANT_BODY_MIXES_TRANSITION_AND_EDIT.

// PatchTenantRequest carries the action discriminator + every optional
// per-action field. Field-edit fields (name, etc.) are deliberately
// rejected here — they belong on PUT /:id. Keeping the discriminator
// surface narrow means we don't have to re-validate the full edit path.
type PatchTenantRequest struct {
	Action       string `json:"action"`
	Reason       string `json:"reason,omitempty"`
	Confirmation string `json:"confirmation,omitempty"`

	// Field-edit fields included so the dispatcher can detect "you
	// tried to mix an action with edit semantics" and reject loudly.
	// Adding to this list as the PUT /:id payload grows is a one-line
	// change; missing fields silently fall through (caller's problem).
	Name *string `json:"name,omitempty"`
}

// HasFieldEdits returns true if any of the field-edit fields is set.
// Used to enforce mutual-exclusion with the action discriminator.
func (r PatchTenantRequest) HasFieldEdits() bool {
	return r.Name != nil
}

// PatchTenant dispatches state transitions on the tenant aggregate.
//
// @Summary      Patch tenant (state transitions)
// @Description  Single endpoint for tenant state transitions via the {action} discriminator. Replaces POST /:id/{suspend,activate,reset}. The existing PUT /:id remains for full-resource edits.
// @Tags         Tenant Management
// @Accept       json
// @Produce      json
// @Param        id    path      string             true  "Tenant ID"
// @Param        body  body      PatchTenantRequest true  "Action + per-action fields"
// @Success      200   {object}  presentation.SuccessResponse
// @Failure      400   {object}  presentation.APIErrorResponse "TENANT_ACTION_MISSING | TENANT_ACTION_UNKNOWN | TENANT_BODY_MIXES_TRANSITION_AND_EDIT | TENANT_ACTION_FIELD_MISSING"
// @Failure      401   {object}  presentation.APIErrorResponse
// @Failure      403   {object}  presentation.APIErrorResponse
// @Failure      404   {object}  presentation.APIErrorResponse
// @Failure      500   {object}  presentation.APIErrorResponse
// @Security     BearerAuth
// @Router       /tenants/{id} [patch]
func (h *TenantHandler) PatchTenant(c *gin.Context) {
	idStr := c.Param("id")
	id, err := domain.ParseID(idStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", err)
		return
	}

	var req PatchTenantRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	if req.Action == "" {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
			"TENANT_ACTION_MISSING",
			"PATCH /tenants/:id requires an 'action' field. Use PUT /tenants/:id for full-resource updates.",
			nil)
		return
	}
	if req.HasFieldEdits() {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
			"TENANT_BODY_MIXES_TRANSITION_AND_EDIT",
			"A single PATCH body cannot mix an action with field-edit fields (e.g. name). Send either {action: ...} or PUT the full resource.",
			nil)
		return
	}

	switch req.Action {
	case "suspend":
		h.dispatchSuspend(c, id, req)
	case "activate":
		h.dispatchActivate(c, id)
	case "reset":
		h.dispatchReset(c, id, req)
	default:
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
			"TENANT_ACTION_UNKNOWN",
			fmt.Sprintf("Unknown action %q. Valid actions: suspend, activate, reset.", req.Action),
			nil)
	}
}

func (h *TenantHandler) dispatchSuspend(c *gin.Context, id domain.ID, req PatchTenantRequest) {
	if req.Reason == "" {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
			"TENANT_ACTION_FIELD_MISSING",
			"action=suspend requires a 'reason' field.", nil)
		return
	}
	if err := h.tenantService.SuspendTenant(c.Request.Context(), id, req.Reason); err != nil {
		h.handleError(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Tenant suspended successfully", nil)
}

func (h *TenantHandler) dispatchActivate(c *gin.Context, id domain.ID) {
	if err := h.tenantService.ActivateTenant(c.Request.Context(), id); err != nil {
		h.handleError(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Tenant activated successfully", nil)
}

func (h *TenantHandler) dispatchReset(c *gin.Context, id domain.ID, req PatchTenantRequest) {
	if req.Reason == "" {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
			"TENANT_ACTION_FIELD_MISSING",
			"action=reset requires a 'reason' field.", nil)
		return
	}
	if req.Confirmation == "" {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
			"TENANT_ACTION_FIELD_MISSING",
			"action=reset requires a 'confirmation' field that matches the tenant name.", nil)
		return
	}

	// Re-fetch tenant to validate the confirmation token. Same guard as
	// the legacy POST /:id/reset endpoint — reset is destructive, the
	// confirmation must equal the current tenant name.
	tenant, err := h.tenantService.GetTenant(c.Request.Context(), id)
	if err != nil {
		h.handleError(c, err)
		return
	}
	if req.Confirmation != tenant.Name {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
			"TENANT_RESET_CONFIRMATION_MISMATCH",
			fmt.Sprintf("'confirmation' must match the tenant name. Expected %q.", tenant.Name),
			nil)
		return
	}

	result, err := h.tenantService.ResetTenantData(c.Request.Context(), id, req.Reason)
	if err != nil {
		if strings.HasPrefix(err.Error(), "purge_no_rows_affected:") {
			presentation.SendErrorResponseWithCode(c, http.StatusInternalServerError,
				"purge_no_rows_affected",
				"Reset executed but no rows were deleted; tenant data may still be present",
				err)
			return
		}
		h.handleError(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Tenant data reset successfully", result)
}

// GetTenantStats retrieves tenant statistics
func (h *TenantHandler) GetTenantStats(c *gin.Context) {
	stats, err := h.tenantService.GetTenantStats(c.Request.Context())
	if err != nil {
		h.handleError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Statistics retrieved successfully", stats)
}

// GetOnboardingStatus retrieves onboarding status for a tenant
func (h *TenantHandler) GetOnboardingStatus(c *gin.Context) {
	idStr := c.Param("id")
	id, err := domain.ParseID(idStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", err)
		return
	}

	status, err := h.onboardingService.GetOnboardingStatus(c.Request.Context(), id)
	if err != nil {
		h.handleError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Onboarding status retrieved successfully", status)
}

// CompleteOnboardingStep completes an onboarding step
func (h *TenantHandler) CompleteOnboardingStep(c *gin.Context) {
	idStr := c.Param("id")
	id, err := domain.ParseID(idStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", err)
		return
	}

	var req services.OnboardingStepRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	status, err := h.onboardingService.CompleteOnboardingStep(c.Request.Context(), id, req)
	if err != nil {
		h.handleError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Onboarding step completed successfully", status)
}

// GetOnboardingMetrics retrieves onboarding analytics
func (h *TenantHandler) GetOnboardingMetrics(c *gin.Context) {
	metrics, err := h.onboardingService.GetOnboardingMetrics(c.Request.Context())
	if err != nil {
		h.handleError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Onboarding metrics retrieved successfully", metrics)
}

// ListTenantsInOnboarding lists tenants currently in onboarding
func (h *TenantHandler) ListTenantsInOnboarding(c *gin.Context) {
	tenants, err := h.onboardingService.ListTenantsInOnboarding(c.Request.Context())
	if err != nil {
		h.handleError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Tenants in onboarding retrieved successfully", tenants)
}

// handleError handles errors and returns appropriate HTTP responses
func (h *TenantHandler) handleError(c *gin.Context, err error) {
	switch e := err.(type) {
	case *domain.ValidationError:
		presentation.SendErrorResponse(c, http.StatusBadRequest, e.Error(), e)
	case *domain.NotFoundError:
		presentation.SendErrorResponse(c, http.StatusNotFound, e.Error(), e)
	case *domain.BusinessLogicError:
		presentation.SendErrorResponse(c, http.StatusConflict, e.Error(), e)
	default:
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "An internal error occurred", err)
	}
}