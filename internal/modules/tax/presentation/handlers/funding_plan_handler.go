package handlers

import (
	"context"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"

	"maagi/internal/modules/tax/application/services"
	"maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// OwnerResolver maps the authenticated portal user to the owner record they act as (the owner portal "me"
// pattern: the owner id is never taken from the request).
type OwnerResolver func(ctx context.Context, tenantID, userID sharedDomain.ID) (sharedDomain.ID, error)

// FundingPlanHandler serves the owner-approved tax funding plans (P0.3): agency endpoints under
// /api/v1/tax/funding-plans and owner portal endpoints under /api/v1/owners/me/tax/funding-plans. State
// changes are PATCH with an "action" field. Errors carry a stable code; the frontend localizes.
type FundingPlanHandler struct {
	service   *services.FundingPlanService
	owner     OwnerResolver
	validator *validator.Validate
}

// NewFundingPlanHandler creates the handler. owner may be nil, which disables the owner portal endpoints.
func NewFundingPlanHandler(service *services.FundingPlanService, owner OwnerResolver) *FundingPlanHandler {
	return &FundingPlanHandler{service: service, owner: owner, validator: validator.New()}
}

func (h *FundingPlanHandler) userAndTenant(c *gin.Context) (sharedDomain.ID, sharedDomain.ID, bool) {
	user, _ := c.Get("user_id")
	tenant, _ := c.Get("tenant_id")
	us, _ := user.(string)
	ts, _ := tenant.(string)
	userID, uerr := sharedDomain.ParseID(us)
	tenantID, terr := sharedDomain.ParseID(ts)
	if uerr != nil || terr != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusUnauthorized, "auth.unauthorized", "auth.unauthorized", errors.New("user or tenant missing"))
		return sharedDomain.ID{}, sharedDomain.ID{}, false
	}
	return userID, tenantID, true
}

func (h *FundingPlanHandler) fail(c *gin.Context, err error) {
	var fe *domain.FiscalError
	if errors.As(err, &fe) {
		presentation.SendErrorResponseWithCode(c, fundingPlanStatus(fe.Code), fe.Code, fe.Code, err)
		return
	}
	presentation.SendErrorResponseWithCode(c, http.StatusInternalServerError, "tax.internal_error", "tax.internal_error", err)
}

func fundingPlanStatus(code string) int {
	switch code {
	case domain.ErrCodePlanNotFound, domain.ErrCodePlanVersionNotFound:
		return http.StatusNotFound
	case domain.ErrCodePlanNotDraft, domain.ErrCodePlanNotProposed, domain.ErrCodePlanNotActive, domain.ErrCodePlanNotWithdrawable,
		domain.ErrCodePlanNotTerminable, domain.ErrCodePlanInNegotiation, domain.ErrCodePlanConflict, domain.ErrCodePlanNotRunning:
		return http.StatusConflict
	case domain.ErrCodePlanOwnerNotResolved:
		return http.StatusForbidden
	case domain.ErrCodePlanReserveUnavailable:
		return http.StatusServiceUnavailable
	case domain.ErrCodePlanMandateInvalid, domain.ErrCodePlanCurrencyRequired:
		return http.StatusUnprocessableEntity
	}
	return http.StatusBadRequest
}

func (h *FundingPlanHandler) badRequest(c *gin.Context, code string, err error) {
	presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, code, code, err)
}

func (h *FundingPlanHandler) idParam(c *gin.Context, name string) (sharedDomain.ID, bool) {
	id, err := sharedDomain.ParseID(c.Param(name))
	if err != nil {
		h.badRequest(c, "tax.invalid_id", err)
		return sharedDomain.ID{}, false
	}
	return id, true
}

// ListPlans lists the agency's funding plans with their versions.
// @Summary List tax funding plans
// @Tags Tax Funding Plans
// @Param owner_id query string false "Owner ID"
// @Security BearerAuth
// @Router /api/v1/tax/funding-plans [get]
func (h *FundingPlanHandler) ListPlans(c *gin.Context) {
	_, tenantID, ok := h.userAndTenant(c)
	if !ok {
		return
	}
	var pp presentation.PaginationParams
	if err := c.ShouldBindQuery(&pp); err != nil {
		h.badRequest(c, "tax.invalid_request", err)
		return
	}
	pp.Defaults()
	var ownerID *sharedDomain.ID
	if v := c.Query("owner_id"); v != "" {
		id, err := sharedDomain.ParseID(v)
		if err != nil {
			h.badRequest(c, "tax.invalid_id", err)
			return
		}
		ownerID = &id
	}
	res, err := h.service.ListPlans(c.Request.Context(), tenantID, ownerID, pp.Offset(), pp.PageSize)
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendPaginatedResponse(c, "ok", res.Plans, res.Total, pp.Page, pp.PageSize)
}

// GetPlan returns one plan with its versions.
// @Summary Get a tax funding plan
// @Tags Tax Funding Plans
// @Param id path string true "Funding plan ID"
// @Security BearerAuth
// @Router /api/v1/tax/funding-plans/{id} [get]
func (h *FundingPlanHandler) GetPlan(c *gin.Context) {
	_, tenantID, ok := h.userAndTenant(c)
	if !ok {
		return
	}
	id, ok := h.idParam(c, "id")
	if !ok {
		return
	}
	res, err := h.service.GetPlan(c.Request.Context(), tenantID, id)
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "ok", res)
}

// CreateVersion drafts a version on the owner's plan for a tax mandate (creating the plan on first use).
// @Summary Draft a tax funding plan version
// @Tags Tax Funding Plans
// @Security BearerAuth
// @Router /api/v1/tax/funding-plans [post]
func (h *FundingPlanHandler) CreateVersion(c *gin.Context) {
	userID, tenantID, ok := h.userAndTenant(c)
	if !ok {
		return
	}
	var req services.CreateFundingPlanVersionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.badRequest(c, "tax.invalid_request", err)
		return
	}
	res, err := h.service.CreateVersion(c.Request.Context(), tenantID, userID, req)
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusCreated, "created", res)
}

// agencyPatch is the body of PATCH /tax/funding-plans/versions/:id. With an action it moves the version
// (propose, withdraw, terminate, release_reserve); without one it revises the terms of a draft.
type agencyPatch struct {
	Action string `json:"action"`
	Reason string `json:"reason"`
	// FiscalYear is the year a release_reserve action closes.
	FiscalYear int `json:"fiscal_year"`
	services.PlanTermsRequest
}

// PatchVersion revises a draft or moves a version: propose, withdraw, terminate, or release the plan's
// tax reserve at year close (release_reserve with fiscal_year).
// @Summary Change a tax funding plan version
// @Tags Tax Funding Plans
// @Param id path string true "Version ID"
// @Security BearerAuth
// @Router /api/v1/tax/funding-plans/versions/{id} [patch]
func (h *FundingPlanHandler) PatchVersion(c *gin.Context) {
	userID, tenantID, ok := h.userAndTenant(c)
	if !ok {
		return
	}
	id, ok := h.idParam(c, "id")
	if !ok {
		return
	}
	var req agencyPatch
	if err := c.ShouldBindJSON(&req); err != nil {
		h.badRequest(c, "tax.invalid_request", err)
		return
	}
	var (
		res *services.FundingPlanVersionResponse
		err error
	)
	switch req.Action {
	case "":
		res, err = h.service.ReviseDraft(c.Request.Context(), tenantID, id, req.PlanTermsRequest)
	case services.PlanActionReleaseReserve:
		res, err = h.service.ReleaseReserve(c.Request.Context(), tenantID, userID, id, req.FiscalYear)
	default:
		res, err = h.service.AgencyTransition(c.Request.Context(), tenantID, userID, id, req.Action, req.Reason)
	}
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "ok", res)
}

func (h *FundingPlanHandler) resolveOwner(c *gin.Context) (userID, tenantID, ownerID sharedDomain.ID, ok bool) {
	userID, tenantID, ok = h.userAndTenant(c)
	if !ok {
		return
	}
	if h.owner == nil {
		h.fail(c, domain.NewFiscalError(domain.ErrCodePlanOwnerNotResolved, "owner portal unavailable"))
		return userID, tenantID, ownerID, false
	}
	owner, err := h.owner(c.Request.Context(), tenantID, userID)
	if err != nil || owner.IsEmpty() {
		h.fail(c, domain.NewFiscalError(domain.ErrCodePlanOwnerNotResolved, "no owner profile for this user"))
		return userID, tenantID, ownerID, false
	}
	return userID, tenantID, owner, true
}

// ListMyPlans lists the authenticated owner's own plans with their versions.
// @Summary List my tax funding plans (owner portal)
// @Tags Owner Portal
// @Security BearerAuth
// @Router /api/v1/owners/me/tax/funding-plans [get]
func (h *FundingPlanHandler) ListMyPlans(c *gin.Context) {
	_, tenantID, ownerID, ok := h.resolveOwner(c)
	if !ok {
		return
	}
	var pp presentation.PaginationParams
	if err := c.ShouldBindQuery(&pp); err != nil {
		h.badRequest(c, "tax.invalid_request", err)
		return
	}
	pp.Defaults()
	res, err := h.service.ListPlans(c.Request.Context(), tenantID, &ownerID, pp.Offset(), pp.PageSize)
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendPaginatedResponse(c, "ok", res.Plans, res.Total, pp.Page, pp.PageSize)
}

type ownerDecision struct {
	Action string `json:"action" validate:"required,oneof=approve reject"`
	Reason string `json:"reason" validate:"max=2000"`
}

// DecideMyVersion records the owner's approval or rejection of one proposed version.
// @Summary Approve or reject a proposed tax funding plan version (owner portal)
// @Tags Owner Portal
// @Param id path string true "Version ID"
// @Security BearerAuth
// @Router /api/v1/owners/me/tax/funding-plans/versions/{id} [patch]
func (h *FundingPlanHandler) DecideMyVersion(c *gin.Context) {
	userID, tenantID, ownerID, ok := h.resolveOwner(c)
	if !ok {
		return
	}
	id, ok := h.idParam(c, "id")
	if !ok {
		return
	}
	var req ownerDecision
	if err := c.ShouldBindJSON(&req); err != nil {
		h.badRequest(c, "tax.invalid_request", err)
		return
	}
	if err := h.validator.Struct(&req); err != nil {
		h.badRequest(c, domain.ErrCodePlanInvalidAction, err)
		return
	}
	res, err := h.service.OwnerDecide(c.Request.Context(), tenantID, id, req.Action, services.OwnerSignOff{
		OwnerID: ownerID, ApproverID: userID, IP: c.ClientIP(), Reason: req.Reason,
	})
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "ok", res)
}
