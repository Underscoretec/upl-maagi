package handlers

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"

	"maagi/internal/modules/tax/application/services"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// DossierHandler serves property tax P0.2: fiscal years, yearly tax files (dossiers), DGI notices and
// instalments. It reuses the fiscal handler's auth, error and binding helpers; errors carry a stable code.
type DossierHandler struct {
	*FiscalHandler
	dossiers *services.DossierService
}

// NewDossierHandler creates the handler.
func NewDossierHandler(dossiers *services.DossierService, country TenantCountryFunc) *DossierHandler {
	return &DossierHandler{FiscalHandler: &FiscalHandler{country: country, validator: validator.New()}, dossiers: dossiers}
}

func (h *DossierHandler) fiscalYearQuery(c *gin.Context) (int, bool) {
	raw := strings.TrimSpace(c.Query("fiscal_year"))
	if raw == "" {
		return time.Now().UTC().Year(), true
	}
	year, err := strconv.Atoi(raw)
	if err != nil || year <= 0 {
		h.badRequest(c, "tax.invalid_fiscal_year", err)
		return 0, false
	}
	return year, true
}

func (h *DossierHandler) page(c *gin.Context) (presentation.PaginationParams, bool) {
	var pp presentation.PaginationParams
	if err := c.ShouldBindQuery(&pp); err != nil {
		h.badRequest(c, "tax.invalid_request", err)
		return pp, false
	}
	pp.Defaults()
	return pp, true
}

// ListFiscalYears godoc
// @Summary Fiscal years of the tenant's country
// @Description Newest first, with the rule set each uses, its status (open, closing, closed), the number of tax files and unverified_rates. Error code tax.country_unknown. Requires tax:view.
// @Tags Tax Files
// @Security BearerAuth
// @Router /api/v1/tax/fiscal-years [get]
func (h *DossierHandler) ListFiscalYears(c *gin.Context) {
	_, tenantID, ok := h.userAndTenant(c)
	if !ok {
		return
	}
	years, err := h.dossiers.ListFiscalYears(c.Request.Context(), tenantID, h.country(c, tenantID))
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "ok", years)
}

// OpenFiscalYearRequest opens (or refreshes) a fiscal year.
type OpenFiscalYearRequest struct {
	FiscalYear int `json:"fiscal_year" validate:"required,min=2000,max=2200"`
}

// OpenFiscalYear godoc
// @Summary Open a fiscal year, or add the tax files it is missing
// @Description Opens the fiscal year of the tenant's country with that year's rule set and creates a tax file for every active tax engagement (taxpayer of 1 January and the property's taxable asset). A missing taxpayer profile is created with the classification pre-filled from the owner; a property without a taxable asset gets a parcel named after it. What the same taxpayer still owed on the asset at the end of the previous year is carried forward. Calling it again on an open year adds only what is missing (201 when the year was created, 200 otherwise). skipped lists engagements without a tax file, with a reason code. Error codes tax.rule_set.not_found, tax.fiscal_year.closed, tax.country_unknown. Requires tax:manage.
// @Tags Tax Files
// @Param body body OpenFiscalYearRequest true "Fiscal year"
// @Security BearerAuth
// @Router /api/v1/tax/fiscal-years [post]
func (h *DossierHandler) OpenFiscalYear(c *gin.Context) {
	userID, tenantID, ok := h.userAndTenant(c)
	if !ok {
		return
	}
	var req OpenFiscalYearRequest
	if !h.bind(c, &req) {
		return
	}
	res, err := h.dossiers.OpenFiscalYear(c.Request.Context(), tenantID, h.country(c, tenantID), req.FiscalYear, userID)
	if err != nil {
		h.fail(c, err)
		return
	}
	status := http.StatusOK
	if res.Created {
		status = http.StatusCreated
	}
	presentation.SendSuccessResponse(c, status, "ok", res)
}

// ListDossiers godoc
// @Summary Tax files of a fiscal year
// @Description One page of tax files (one per taxable asset and 1 January taxpayer) with the taxpayer (name, title code, owner code), the asset, the first property, and totals (assessed, instalments, paid, carried forward, outstanding, next due date, overdue count). Filters: fiscal_year (default the current year), status (open, closed), owner_id, notice_state (missing, recorded), search (owner, property or asset; accent- and case-insensitive). A year that is not open returns no items. Requires tax:view.
// @Tags Tax Files
// @Security BearerAuth
// @Router /api/v1/tax/dossiers [get]
func (h *DossierHandler) ListDossiers(c *gin.Context) {
	_, tenantID, ok := h.userAndTenant(c)
	if !ok {
		return
	}
	year, ok := h.fiscalYearQuery(c)
	if !ok {
		return
	}
	pp, ok := h.page(c)
	if !ok {
		return
	}
	q := services.DossierListQuery{FiscalYear: year, Status: c.Query("status"), NoticeState: c.Query("notice_state"),
		Search: c.Query("search"), Offset: pp.Offset(), Limit: pp.PageSize}
	switch q.Status {
	case "", "open", "closed":
	default:
		h.badRequest(c, "tax.invalid_status", nil)
		return
	}
	switch q.NoticeState {
	case "", "missing", "recorded":
	default:
		h.badRequest(c, "tax.invalid_notice_state", nil)
		return
	}
	if v := c.Query("owner_id"); v != "" {
		id, err := sharedDomain.ParseID(v)
		if err != nil {
			h.badRequest(c, "tax.invalid_id", err)
			return
		}
		q.OwnerID = &id
	}
	items, total, err := h.dossiers.ListDossiers(c.Request.Context(), tenantID, h.country(c, tenantID), q)
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendPaginatedResponse(c, "ok", items, total, pp.Page, pp.PageSize)
}

// GetDossier godoc
// @Summary A tax file with its tax notices and instalments
// @Description The tax file with its fiscal year, taxpayer, current owner, registered taxpayer and funding party, the asset and every property it covers, its tax notices and its instalments, and its totals. Error code tax.dossier.not_found. Requires tax:view.
// @Tags Tax Files
// @Param id path string true "Tax file ID"
// @Security BearerAuth
// @Router /api/v1/tax/dossiers/{id} [get]
func (h *DossierHandler) GetDossier(c *gin.Context) {
	_, tenantID, ok := h.userAndTenant(c)
	if !ok {
		return
	}
	id, ok := h.idParam(c, "id")
	if !ok {
		return
	}
	res, err := h.dossiers.GetDossier(c.Request.Context(), tenantID, id)
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "ok", res)
}

// RecordNotice godoc
// @Summary Record a tax notice on a tax file
// @Description Records the official amounts as lines, one per tax of the year (components of the tax file) plus penalties, in minor units; the currency defaults to the tax file's. Creates the instalments from the split the taxpayer's category follows in the year's calendar (country pack), the last taking the rounding remainder. A tax file holds one notice at a time; a correction cancels the notice first. When the taxpayer type is unknown the notice is kept and warnings holds tax.obligations.taxpayer_type_required. Error codes tax.dossier.not_found, tax.dossier.closed, tax.dossier.taxpayer_required, tax.assessment.already_recorded, tax.assessment.notice_number_required, tax.assessment.issue_date_required, tax.assessment.unknown_component, tax.assessment.duplicate_component, tax.invalid_amount. Requires tax:manage.
// @Tags Tax Files
// @Param body body services.RecordNoticeRequest true "Notice"
// @Security BearerAuth
// @Router /api/v1/tax/notices [post]
func (h *DossierHandler) RecordNotice(c *gin.Context) {
	userID, tenantID, ok := h.userAndTenant(c)
	if !ok {
		return
	}
	var req services.RecordNoticeRequest
	if !h.bind(c, &req) {
		return
	}
	res, err := h.dossiers.RecordNotice(c.Request.Context(), tenantID, req, userID)
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusCreated, "ok", res)
}

// GetNotice godoc
// @Summary A tax notice
// @Description Error code tax.assessment.not_found. Requires tax:view.
// @Tags Tax Files
// @Param id path string true "Notice ID"
// @Security BearerAuth
// @Router /api/v1/tax/notices/{id} [get]
func (h *DossierHandler) GetNotice(c *gin.Context) {
	_, tenantID, ok := h.userAndTenant(c)
	if !ok {
		return
	}
	id, ok := h.idParam(c, "id")
	if !ok {
		return
	}
	res, err := h.dossiers.GetNotice(c.Request.Context(), tenantID, id)
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "ok", res)
}

// NoticeActionRequest changes a DGI notice. The only action is cancel.
type NoticeActionRequest struct {
	Action string `json:"action" validate:"required,oneof=cancel"`
}

// UpdateNotice godoc
// @Summary Cancel a tax notice
// @Description action cancel: the notice is cancelled with its unpaid instalments; paid instalments stay. Returns cancelled_instalments. Error code tax.assessment.not_found (also when already cancelled). Requires tax:manage.
// @Tags Tax Files
// @Param id path string true "Notice ID"
// @Param body body NoticeActionRequest true "Action"
// @Security BearerAuth
// @Router /api/v1/tax/notices/{id} [patch]
func (h *DossierHandler) UpdateNotice(c *gin.Context) {
	userID, tenantID, ok := h.userAndTenant(c)
	if !ok {
		return
	}
	id, ok := h.idParam(c, "id")
	if !ok {
		return
	}
	var req NoticeActionRequest
	if !h.bind(c, &req) {
		return
	}
	n, err := h.dossiers.CancelNotice(c.Request.Context(), tenantID, id, userID)
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "ok", gin.H{"cancelled_instalments": n})
}

// ListObligations godoc
// @Summary Instalments of tax files
// @Description One page of instalments, earliest due first, with the taxpayer and the asset: for a fiscal year (default the current year) or one tax file (dossier_id). Filters status (pending, due, paid, partial, overdue, waived, cancelled) and due_before (YYYY-MM-DD). Requires tax:view.
// @Tags Tax Files
// @Security BearerAuth
// @Router /api/v1/tax/obligations [get]
func (h *DossierHandler) ListObligations(c *gin.Context) {
	_, tenantID, ok := h.userAndTenant(c)
	if !ok {
		return
	}
	year, ok := h.fiscalYearQuery(c)
	if !ok {
		return
	}
	pp, ok := h.page(c)
	if !ok {
		return
	}
	q := services.ObligationListQuery{FiscalYear: year, Status: c.Query("status"), Offset: pp.Offset(), Limit: pp.PageSize}
	switch q.Status {
	case "", "pending", "due", "paid", "partial", "overdue", "waived", "cancelled":
	default:
		h.badRequest(c, "tax.invalid_status", nil)
		return
	}
	if v := c.Query("dossier_id"); v != "" {
		id, err := sharedDomain.ParseID(v)
		if err != nil {
			h.badRequest(c, "tax.invalid_id", err)
			return
		}
		q.DossierID = &id
	}
	if v := c.Query("due_before"); v != "" {
		d, err := time.Parse("2006-01-02", v)
		if err != nil {
			h.badRequest(c, "tax.invalid_date", err)
			return
		}
		q.DueBefore = &d
	}
	items, total, err := h.dossiers.ListObligations(c.Request.Context(), tenantID, h.country(c, tenantID), q)
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendPaginatedResponse(c, "ok", items, total, pp.Page, pp.PageSize)
}
