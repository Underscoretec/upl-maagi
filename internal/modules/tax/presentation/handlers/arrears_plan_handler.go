package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"

	"maagi/internal/modules/tax/application/services"
	"maagi/internal/shared/presentation"
)

// arrears_plan_handler.go — payment plans agreed with the tax office for a taxpayer's arrears (property tax redesign
// P0.4g).

// ArrearsPlanHandler serves /tax/accounts/{id}/arrears-plans and /tax/arrears-plans.
type ArrearsPlanHandler struct {
	*FiscalHandler
	svc *services.CatchUpService
}

// NewArrearsPlanHandler builds the handler.
func NewArrearsPlanHandler(svc *services.CatchUpService, country TenantCountryFunc) *ArrearsPlanHandler {
	return &ArrearsPlanHandler{FiscalHandler: &FiscalHandler{country: country, validator: validator.New()}, svc: svc}
}

// ListPlans godoc
// @Summary A taxpayer's arrears payment plans
// @Description The payment plans agreed with the tax office for the taxpayer's past years' arrears, newest agreement first, each with its progress read against the arrears owed today on the taxpayer's tax files of this year (covered: what the plan takes out of the catch-up; paid since the agreement; each date's remaining and whether it is overdue; the next date). arrears is what the taxpayer owes for past years. Requires tax:view.
// @Tags Tax Files
// @Param id path string true "Taxpayer profile ID"
// @Success 200 {object} services.ArrearsPlansResponse
// @Security BearerAuth
// @Router /api/v1/tax/accounts/{id}/arrears-plans [get]
func (h *ArrearsPlanHandler) ListPlans(c *gin.Context) {
	_, tenantID, ok := h.userAndTenant(c)
	if !ok {
		return
	}
	id, ok := h.idParam(c, "id")
	if !ok {
		return
	}
	res, err := h.svc.Plans(c.Request.Context(), tenantID, id)
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "ok", res)
}

// CreatePlan godoc
// @Summary Record an arrears payment plan
// @Description A plan agreed with the tax office: taxpayer_profile_id, reference (the tax office's), agreed_on, dates with their amounts (the total is their sum), the agreement file, notes. The arrears it covers leave the catch-up and follow its dates. Error codes tax.arrears_plan.invalid (422), tax.document.taxpayer_not_found (404). Requires tax:manage.
// @Tags Tax Files
// @Param body body services.ArrearsPlanRequest true "Plan"
// @Success 201 {object} services.ArrearsPlanResponse
// @Security BearerAuth
// @Router /api/v1/tax/arrears-plans [post]
func (h *ArrearsPlanHandler) CreatePlan(c *gin.Context) {
	userID, tenantID, ok := h.userAndTenant(c)
	if !ok {
		return
	}
	var req services.ArrearsPlanRequest
	if !h.bind(c, &req) {
		return
	}
	res, err := h.svc.CreatePlan(c.Request.Context(), tenantID, req, userID)
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusCreated, "ok", res)
}

// UpdatePlan godoc
// @Summary Cancel an arrears payment plan, or update it
// @Description action cancel (the tax office ended it: its arrears go back into the catch-up) or update (reference, notes, file_id). Error codes tax.arrears_plan.not_found (404), tax.arrears_plan.cancelled (409). Requires tax:manage.
// @Tags Tax Files
// @Param id path string true "Plan ID"
// @Param body body services.UpdatePlanRequest true "Action"
// @Success 200 {object} services.ArrearsPlanResponse
// @Security BearerAuth
// @Router /api/v1/tax/arrears-plans/{id} [patch]
func (h *ArrearsPlanHandler) UpdatePlan(c *gin.Context) {
	_, tenantID, ok := h.userAndTenant(c)
	if !ok {
		return
	}
	id, ok := h.idParam(c, "id")
	if !ok {
		return
	}
	var req services.UpdatePlanRequest
	if !h.bind(c, &req) {
		return
	}
	res, err := h.svc.UpdatePlan(c.Request.Context(), tenantID, id, req)
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "ok", res)
}
