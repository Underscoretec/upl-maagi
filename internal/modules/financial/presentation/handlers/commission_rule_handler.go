package handlers

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	financialServices "maagi/internal/modules/financial/application/services"
	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
	sharedMiddleware "maagi/internal/shared/presentation/middleware"
)

// CommissionRuleHandler is the agency authoring surface for commission overrides
// (financial.commission_rules): create/list/get/update/delete the dedicated rules
// and preview the effective rule for a lease's scope chain. All routes are
// tenant-scoped and gated by the financial-write permission at the route layer.
type CommissionRuleHandler struct {
	svc *financialServices.CommissionRuleService
}

// NewCommissionRuleHandler constructs the handler over the authoring service.
func NewCommissionRuleHandler(svc *financialServices.CommissionRuleService) *CommissionRuleHandler {
	return &CommissionRuleHandler{svc: svc}
}

// --- DTOs (snake_case wire) ---------------------------------------------------

type moneyDTO struct {
	Amount   int64  `json:"amount"`
	Currency string `json:"currency"`
}

// commissionRuleRequest is the create/update body. rate_percent is the
// human-friendly percentage (e.g. 12.5) — converted to/from basis points
// internally; amount is used for fixed rules.
// tierDTO is one band of a tiered rule. up_to is the band's inclusive upper
// bound in minor units; null (or 0) marks the open-ended top band.
type tierDTO struct {
	UpTo        *int64  `json:"up_to"`
	RatePercent float64 `json:"rate_percent"`
}

type commissionRuleRequest struct {
	Scope         string     `json:"scope"`
	ScopeID       *string    `json:"scope_id"`
	Kind          string     `json:"kind"`
	CalcType      string     `json:"calc_type"`
	RatePercent   *float64   `json:"rate_percent"`
	Amount        *moneyDTO  `json:"amount"`
	Tiers         []tierDTO  `json:"tiers"`
	TierMode      string     `json:"tier_mode"`
	Basis         string     `json:"basis"`
	Trigger       string     `json:"trigger"`
	EffectiveFrom *time.Time `json:"effective_from"`
	EffectiveTo   *time.Time `json:"effective_to"`
	Notes         string     `json:"notes"`
}

type commissionRuleResponse struct {
	ID            string     `json:"id"`
	Scope         string     `json:"scope"`
	ScopeID       *string    `json:"scope_id,omitempty"`
	Kind          string     `json:"kind"`
	CalcType      string     `json:"calc_type"`
	RatePercent   *float64   `json:"rate_percent,omitempty"`
	Amount        *moneyDTO  `json:"amount,omitempty"`
	Tiers         []tierDTO  `json:"tiers,omitempty"`
	TierMode      string     `json:"tier_mode,omitempty"`
	Basis         string     `json:"basis"`
	Trigger       string     `json:"trigger"`
	EffectiveFrom *time.Time `json:"effective_from,omitempty"`
	EffectiveTo   *time.Time `json:"effective_to,omitempty"`
	Notes         string     `json:"notes,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
	Version       int        `json:"version"`
}

func toResponse(r *domain.CommissionRule) commissionRuleResponse {
	resp := commissionRuleResponse{
		ID: r.ID.String(), Scope: string(r.Scope), Kind: string(r.Kind),
		CalcType: string(r.CalcType), Basis: string(r.Basis), Trigger: r.Trigger,
		EffectiveFrom: r.EffectiveFrom, EffectiveTo: r.EffectiveTo, Notes: r.Notes,
		CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt, Version: r.Version,
	}
	if r.ScopeID != nil {
		s := r.ScopeID.String()
		resp.ScopeID = &s
	}
	if r.CalcType == domain.CommissionCalcPercentage {
		p := float64(r.RateBP) / 100.0
		resp.RatePercent = &p
	}
	if r.Amount != nil {
		resp.Amount = &moneyDTO{Amount: r.Amount.Amount, Currency: r.Amount.Currency}
	}
	if r.CalcType == domain.CommissionCalcTiered {
		resp.Tiers = tiersToDTO(r.Tiers)
		resp.TierMode = string(r.TierMode)
		if resp.TierMode == "" {
			resp.TierMode = string(domain.CommissionTierFlatByBand)
		}
	}
	return resp
}

func tiersToDTO(tiers []domain.CommissionTier) []tierDTO {
	out := make([]tierDTO, 0, len(tiers))
	for _, t := range tiers {
		d := tierDTO{RatePercent: float64(t.RateBP) / 100.0}
		if t.UpTo > 0 {
			upTo := t.UpTo
			d.UpTo = &upTo
		}
		out = append(out, d)
	}
	return out
}

func tiersFromDTO(in []tierDTO) []domain.CommissionTier {
	out := make([]domain.CommissionTier, 0, len(in))
	for _, d := range in {
		t := domain.CommissionTier{RateBP: int(d.RatePercent*100 + 0.5)}
		if d.UpTo != nil {
			t.UpTo = *d.UpTo
		}
		out = append(out, t)
	}
	return out
}

// toDomain maps the request body onto a domain rule (validation happens in the
// service). rate_percent → basis points (rounded; the DB rate is 2-decimal exact).
func (req commissionRuleRequest) toDomain() (*domain.CommissionRule, error) {
	rule := &domain.CommissionRule{
		Scope:         domain.CommissionScope(req.Scope),
		Kind:          domain.CommissionKind(req.Kind),
		CalcType:      domain.CommissionCalcType(req.CalcType),
		Basis:         domain.CommissionBasis(req.Basis),
		Trigger:       req.Trigger,
		EffectiveFrom: req.EffectiveFrom,
		EffectiveTo:   req.EffectiveTo,
		Notes:         req.Notes,
	}
	if req.ScopeID != nil && *req.ScopeID != "" {
		id, err := sharedDomain.ParseID(*req.ScopeID)
		if err != nil {
			return nil, sharedDomain.NewValidationError("COMMISSION_RULE_INVALID_SCOPE_ID", "scope_id is not a valid id")
		}
		rule.ScopeID = &id
	}
	if req.RatePercent != nil {
		rule.RateBP = int(*req.RatePercent*100 + 0.5)
	}
	if req.Amount != nil {
		m := sharedDomain.NewMoneyFromMinorUnits(req.Amount.Amount, req.Amount.Currency)
		rule.Amount = &m
	}
	if len(req.Tiers) > 0 {
		rule.Tiers = tiersFromDTO(req.Tiers)
	}
	rule.TierMode = domain.CommissionTierMode(req.TierMode)
	return rule, nil
}

// --- handlers -----------------------------------------------------------------

// Create handles POST /commission-rules.
func (h *CommissionRuleHandler) Create(c *gin.Context) {
	tenantID, ok := tenantFromContext(c)
	if !ok {
		return
	}
	var req commissionRuleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}
	rule, err := req.toDomain()
	if err != nil {
		h.sendError(c, err)
		return
	}
	if !h.mayWriteScope(c, rule.Scope) {
		return
	}
	created, err := h.svc.Create(c.Request.Context(), tenantID, rule)
	if err != nil {
		h.sendError(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusCreated, "Commission rule created", toResponse(created))
}

// List handles GET /commission-rules (filters: scope, scope_id, kind, include_expired).
func (h *CommissionRuleHandler) List(c *gin.Context) {
	tenantID, ok := tenantFromContext(c)
	if !ok {
		return
	}
	var filter domain.CommissionRuleFilter
	if s := c.Query("scope"); s != "" {
		sc := domain.CommissionScope(s)
		filter.Scope = &sc
	}
	if s := c.Query("scope_id"); s != "" {
		id, err := sharedDomain.ParseID(s)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid scope_id", err)
			return
		}
		filter.ScopeID = &id
	}
	if s := c.Query("kind"); s != "" {
		k := domain.CommissionKind(s)
		filter.Kind = &k
	}
	filter.IncludeExpired = c.Query("include_expired") == "true"

	rules, err := h.svc.List(c.Request.Context(), tenantID, filter)
	if err != nil {
		h.sendError(c, err)
		return
	}
	out := make([]commissionRuleResponse, 0, len(rules))
	for _, r := range rules {
		out = append(out, toResponse(r))
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Commission rules retrieved", out)
}

// Get handles GET /commission-rules/:id.
func (h *CommissionRuleHandler) Get(c *gin.Context) {
	tenantID, ok := tenantFromContext(c)
	if !ok {
		return
	}
	id, ok := h.idParam(c)
	if !ok {
		return
	}
	rule, err := h.svc.Get(c.Request.Context(), id, tenantID)
	if err != nil {
		h.sendError(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Commission rule retrieved", toResponse(rule))
}

// Update handles PATCH /commission-rules/:id — partial update of the mutable
// fields (calc/value, basis, trigger, window, notes); scope/kind are immutable.
func (h *CommissionRuleHandler) Update(c *gin.Context) {
	tenantID, ok := tenantFromContext(c)
	if !ok {
		return
	}
	id, ok := h.idParam(c)
	if !ok {
		return
	}
	existing, err := h.svc.Get(c.Request.Context(), id, tenantID)
	if err != nil {
		h.sendError(c, err)
		return
	}
	if !h.mayWriteScope(c, existing.Scope) {
		return
	}
	var req commissionRuleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}
	// Partial overlay onto the existing mutable state.
	updates := &domain.CommissionRule{
		CalcType: existing.CalcType, RateBP: existing.RateBP, Amount: existing.Amount,
		Tiers: existing.Tiers, TierMode: existing.TierMode,
		Basis: existing.Basis, Trigger: existing.Trigger,
		EffectiveFrom: existing.EffectiveFrom, EffectiveTo: existing.EffectiveTo, Notes: existing.Notes,
	}
	if req.CalcType != "" {
		updates.CalcType = domain.CommissionCalcType(req.CalcType)
	}
	if req.RatePercent != nil {
		updates.RateBP = int(*req.RatePercent*100 + 0.5)
	}
	if req.Amount != nil {
		m := sharedDomain.NewMoneyFromMinorUnits(req.Amount.Amount, req.Amount.Currency)
		updates.Amount = &m
	}
	if len(req.Tiers) > 0 {
		updates.Tiers = tiersFromDTO(req.Tiers)
	}
	if req.TierMode != "" {
		updates.TierMode = domain.CommissionTierMode(req.TierMode)
	}
	if req.Basis != "" {
		updates.Basis = domain.CommissionBasis(req.Basis)
	}
	if req.Trigger != "" {
		updates.Trigger = req.Trigger
	}
	if req.EffectiveFrom != nil {
		updates.EffectiveFrom = req.EffectiveFrom
	}
	if req.EffectiveTo != nil {
		updates.EffectiveTo = req.EffectiveTo
	}
	if req.Notes != "" {
		updates.Notes = req.Notes
	}
	// A percentage→fixed (or vice-versa) switch clears the other value so Validate
	// enforces the right one.
	if updates.CalcType == domain.CommissionCalcFixed {
		updates.RateBP = 0
	} else if updates.CalcType == domain.CommissionCalcPercentage {
		updates.Amount = nil
	}

	saved, err := h.svc.Update(c.Request.Context(), id, tenantID, updates)
	if err != nil {
		h.sendError(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Commission rule updated", toResponse(saved))
}

// Delete handles DELETE /commission-rules/:id.
func (h *CommissionRuleHandler) Delete(c *gin.Context) {
	tenantID, ok := tenantFromContext(c)
	if !ok {
		return
	}
	id, ok := h.idParam(c)
	if !ok {
		return
	}
	existing, err := h.svc.Get(c.Request.Context(), id, tenantID)
	if err != nil {
		h.sendError(c, err)
		return
	}
	if !h.mayWriteScope(c, existing.Scope) {
		return
	}
	if err := h.svc.Delete(c.Request.Context(), id, tenantID); err != nil {
		h.sendError(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Commission rule deleted", gin.H{"id": id.String()})
}

// Effective handles GET /commission-rules/effective — the single rule the posting
// path would apply for a lease's scope chain (query: lease_id, unit_id,
// property_id, engagement_id, kind, as_of). nil result → data:null (caller falls
// back to the engagement/owner-account rate).
func (h *CommissionRuleHandler) Effective(c *gin.Context) {
	tenantID, ok := tenantFromContext(c)
	if !ok {
		return
	}
	chain := domain.CommissionScopeChain{}
	for _, p := range []struct {
		q   string
		dst **sharedDomain.ID
	}{
		{"lease_id", &chain.LeaseID}, {"unit_id", &chain.UnitID},
		{"property_id", &chain.PropertyID}, {"engagement_id", &chain.EngagementID},
	} {
		if s := c.Query(p.q); s != "" {
			id, err := sharedDomain.ParseID(s)
			if err != nil {
				presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid "+p.q, err)
				return
			}
			*p.dst = &id
		}
	}
	asOf := time.Time{}
	if s := c.Query("as_of"); s != "" {
		t, err := time.Parse(time.RFC3339, s)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid as_of (want RFC3339)", err)
			return
		}
		asOf = t
	}
	rule, err := h.svc.ResolveEffective(c.Request.Context(), tenantID, chain, domain.CommissionKind(c.Query("kind")), asOf)
	if err != nil {
		h.sendError(c, err)
		return
	}
	if rule == nil {
		presentation.SendSuccessResponse(c, http.StatusOK, "No authored commission rule for the scope chain", nil)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Effective commission rule resolved", toResponse(rule))
}

// --- helpers ------------------------------------------------------------------

// tenantFromContext extracts the tenant id set by the auth/tenant middleware,
// sending the appropriate error response and returning ok=false on failure.
func tenantFromContext(c *gin.Context) (sharedDomain.ID, bool) {
	raw, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return sharedDomain.ID{}, false
	}
	tenantID, err := parseContextID(raw, "tenant_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return sharedDomain.ID{}, false
	}
	return tenantID, true
}

func (h *CommissionRuleHandler) idParam(c *gin.Context) (sharedDomain.ID, bool) {
	id, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid commission rule id", err)
		return sharedDomain.ID{}, false
	}
	return id, true
}

// sendError maps domain errors to HTTP: validation → 400 with the stable code,
// not-found → 404, else 500.
// mayWriteScope enforces that only the agency administrator sets the agency
// default (scope "tenant"); the route already requires lease/commission write for
// the other scopes. Sends the 403 and returns false when refused.
func (h *CommissionRuleHandler) mayWriteScope(c *gin.Context, scope domain.CommissionScope) bool {
	if scope != domain.CommissionScopeTenant || sharedMiddleware.CallerIsAgencyAdmin(c) {
		return true
	}
	presentation.SendErrorResponseWithCode(c, http.StatusForbidden, "COMMISSION_RULE_AGENCY_DEFAULT_ADMIN_ONLY",
		"Only the agency administrator can change the agency default commission", nil)
	return false
}

func (h *CommissionRuleHandler) sendError(c *gin.Context, err error) {
	var ve *sharedDomain.ValidationError
	if errors.As(err, &ve) {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, ve.Field, ve.Message, ve)
		return
	}
	var nf *sharedDomain.NotFoundError
	if errors.As(err, &nf) {
		presentation.SendErrorResponseWithCode(c, http.StatusNotFound, "COMMISSION_RULE_NOT_FOUND", "Commission rule not found", nf)
		return
	}
	presentation.SendErrorResponse(c, http.StatusInternalServerError, "Commission rule operation failed", err)
}
