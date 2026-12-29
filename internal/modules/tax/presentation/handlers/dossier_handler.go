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
// @Description The tax file with its fiscal year, taxpayer, current owner, registered taxpayer and funding party, the asset and every property it covers, its tax notices and its instalments, and its totals. accounting_post is the post of the file's notice, else the taxpayer profile's. payments are the Payment Center payments (source payment_center); outside_payments are the payments written outside it (owner_direct, dgi_statement, migration, and the expense copies of earlier years) with their receipt_status, whether they count as paid and whether they can be cancelled. An instalment of kind penalty is a penalty a DGI account statement added. Error code tax.dossier.not_found. Requires tax:view.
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

// DossierActionRequest changes a tax file: records a payment the owner made, records the paid to date of the
// migration, or cancels a payment by the owner.
type DossierActionRequest struct {
	Action string `json:"action" validate:"required,oneof=record_owner_payment record_paid_to_date cancel_payment set_owner_note"`
	// OwnerNote is the agency's note for the owner (set_owner_note; empty clears it).
	OwnerNote string `json:"owner_note" validate:"omitempty,max=2000"`
	// Date and Amount: the payment's date and amount (record_owner_payment, record_paid_to_date), minor units.
	Date   time.Time `json:"date"`
	Amount int64     `json:"amount" validate:"gte=0"`
	// AccountingPost, ReceiptNumber, Notes and Allocations: record_owner_payment only.
	AccountingPost string                                 `json:"accounting_post" validate:"omitempty,max=64"`
	ReceiptNumber  string                                 `json:"receipt_number" validate:"omitempty,max=100"`
	Notes          string                                 `json:"notes" validate:"omitempty,max=1000"`
	Allocations    []services.OwnerPaymentAllocationInput `json:"allocations" validate:"max=200,dive"`
	// PaymentID names the payment to cancel (cancel_payment), as listed in outside_payments.
	PaymentID *sharedDomain.ID `json:"payment_id"`
}

// UpdateDossier godoc
// @Summary Record a payment outside the Payment Center on a tax file, record its paid to date, cancel a payment, or set the note for the owner
// @Description action record_owner_payment: a payment the owner made directly: date, amount, accounting_post (where the owner paid), receipt_number (optional: the payment counts at once and shows receipt_status missing until the receipt is in), notes and allocations ([{installment_id, amount}], adding up to the amount; by default the amount pays the owner's instalments of the asset in due date order, past years included). It writes one payment per instalment (source owner_direct, paid by the owner), recomputes the instalments and raises tax.payment.recorded; no ledger leg, the owner's tax reserve is untouched. An opening payment of a DGI account statement the tax file holds gives way to it (replaced_opening_payment). Returns payment_id, applied and receipt_status. Error codes tax.dossier.not_found, tax.dossier.closed, tax.payment.invalid_allocation, tax.payment.obligation_not_found, tax.payment.obligation_not_payable, tax.payment.obligation_overallocated, tax.payment.currency_mismatch, tax.payment.mixed_posts, tax.invalid_amount. action record_paid_to_date: date and amount, what the owner paid to date when no statement is at hand: a payment (source migration, to confirm with a statement) for the amount above what MAAGI already holds for the file, applied to its instalments in due date order. An amount below what MAAGI holds is refused with tax.payment.paid_to_date_below_held and held in the error details; an amount equal to it writes nothing (payment_id empty). action cancel_payment: payment_id of a payment by the owner whose receipt is not verified (tax.payment.not_cancellable otherwise, tax.payment.not_found); its payments stop counting as paid. action set_owner_note: owner_note, the agency's note for the owner (why a payment is late, what the agency is doing; empty clears it, at most 2000 characters), shown on the register with the reasons it derives; returns the tax file. Requires tax:manage.
// @Tags Tax Files
// @Param id path string true "Tax file ID"
// @Param body body DossierActionRequest true "Action"
// @Security BearerAuth
// @Router /api/v1/tax/dossiers/{id} [patch]
func (h *DossierHandler) UpdateDossier(c *gin.Context) {
	userID, tenantID, ok := h.userAndTenant(c)
	if !ok {
		return
	}
	id, ok := h.idParam(c, "id")
	if !ok {
		return
	}
	var req DossierActionRequest
	if !h.bind(c, &req) {
		return
	}
	switch req.Action {
	case "record_owner_payment", "record_paid_to_date":
		if req.Date.IsZero() || req.Amount <= 0 {
			h.badRequest(c, "tax.validation_failed", nil)
			return
		}
	}
	ctx := c.Request.Context()
	switch req.Action {
	case "record_owner_payment":
		res, err := h.dossiers.RecordOwnerPayment(ctx, tenantID, id, services.RecordOwnerPaymentRequest{Date: req.Date, Amount: req.Amount,
			AccountingPost: req.AccountingPost, ReceiptNumber: req.ReceiptNumber, Notes: req.Notes, Allocations: req.Allocations}, userID)
		if err != nil {
			h.fail(c, err)
			return
		}
		presentation.SendSuccessResponse(c, http.StatusOK, "ok", res)
	case "set_owner_note":
		res, err := h.dossiers.SetOwnerNote(ctx, tenantID, id, req.OwnerNote, userID)
		if err != nil {
			h.fail(c, err)
			return
		}
		presentation.SendSuccessResponse(c, http.StatusOK, "ok", res)
	case "record_paid_to_date":
		res, err := h.dossiers.RecordPaidToDate(ctx, tenantID, id, services.RecordPaidToDateRequest{Date: req.Date, Amount: req.Amount}, userID)
		if err != nil {
			h.fail(c, err)
			return
		}
		presentation.SendSuccessResponse(c, http.StatusOK, "ok", res)
	default:
		if req.PaymentID == nil || req.PaymentID.IsZero() {
			h.badRequest(c, "tax.validation_failed", nil)
			return
		}
		if err := h.dossiers.CancelPayment(ctx, tenantID, id, *req.PaymentID, userID); err != nil {
			h.fail(c, err)
			return
		}
		presentation.SendSuccessResponse(c, http.StatusOK, "ok", gin.H{"payment_id": req.PaymentID.String(), "status": "cancelled"})
	}
}

// RecordNotice godoc
// @Summary Record a tax notice on a tax file
// @Description Records the notice as printed: one line per nature code of the tax authority (nature_code, nature_label, base, rate_bps, amount; the component comes from the country pack's mapping of the code and is empty when none fits, the line then flagged unmapped), or a line by component (a tax of the year or penalties), in minor units; the total is the sum of the lines (total, when given, must equal it). article_number is the authority's key (spaces removed, digits only). total_only records the notice by its total alone (no lines): it is flagged lines_status to_complete until PATCH complete_lines. The currency defaults to the tax file's. accounting_post is the post the notice is paid at (the taxpayer profile's post when empty). Creates the instalments from the total and the split the taxpayer's category follows in the year's calendar (country pack), the last taking the rounding remainder. A tax file holds one notice at a time; a correction cancels the notice first. When the taxpayer type is unknown the notice is kept and warnings holds tax.obligations.taxpayer_type_required. Error codes tax.dossier.not_found, tax.dossier.closed, tax.dossier.taxpayer_required, tax.assessment.already_recorded, tax.assessment.notice_number_required, tax.assessment.issue_date_required, tax.assessment.unknown_component, tax.assessment.duplicate_component, tax.assessment.line_identity_required, tax.assessment.invalid_nature_code, tax.assessment.nature_label_required, tax.assessment.invalid_article_number, tax.assessment.total_mismatch, tax.assessment.total_only_with_lines, tax.invalid_amount. Requires tax:manage.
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

// NoticeActionRequest changes a DGI notice: cancel, complete_lines (the lines of a notice recorded by its
// total, with the article number when known) or set_accounting_post.
type NoticeActionRequest struct {
	Action        string                     `json:"action" validate:"required,oneof=cancel complete_lines set_accounting_post set_instalment_terms"`
	Lines         []services.NoticeLineInput `json:"lines" validate:"max=50,dive"`
	ArticleNumber string                     `json:"article_number" validate:"omitempty,max=40"`
	// AccountingPost is the post the notice is paid at (action set_accounting_post); empty clears it.
	AccountingPost string `json:"accounting_post" validate:"omitempty,max=64"`
	// InstalmentTerms are the instalment terms printed on the notice (action set_instalment_terms).
	InstalmentTerms string `json:"instalment_terms" validate:"omitempty,max=40"`
}

// UpdateNotice godoc
// @Summary Cancel a tax notice, enter the lines of a notice recorded by its total, set its accounting post or its instalment terms
// @Description action cancel: the notice is cancelled with its unpaid instalments; paid instalments stay. Returns cancelled_instalments. Error code tax.assessment.not_found (also when already cancelled). action complete_lines: lines (as on POST /tax/notices) and optionally article_number for a notice recorded by its total alone; the lines must add up to the recorded total (tax.assessment.total_mismatch otherwise; a different total is a correction: cancel and record again), the instalments are unchanged, and the notice becomes lines_status complete. Returns the notice. Error codes tax.assessment.not_found, tax.assessment.lines_already_complete, tax.assessment.total_mismatch, tax.dossier.closed and the line codes of POST /tax/notices. action set_accounting_post: accounting_post is the post the notice is paid at (it belongs to the notice: the tax file and the Pay tax grouping read it from here, and the taxpayer profile's post is only the default for a new notice); empty clears it. Returns the notice. Error codes tax.assessment.not_found, tax.invalid_accounting_post. action set_instalment_terms: instalment_terms (one of the tax file's instalment_terms_options) are the terms the DGI printed on the notice; its instalments are rescheduled from its total. Returns the notice. Error codes tax.assessment.not_found, tax.assessment.invalid_instalment_terms, tax.assessment.instalments_in_use (something already pays an instalment: cancel the notice and record it again), tax.dossier.closed. Requires tax:manage.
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
	if req.Action == "complete_lines" {
		res, err := h.dossiers.CompleteNoticeLines(c.Request.Context(), tenantID, id,
			services.CompleteNoticeLinesRequest{Lines: req.Lines, ArticleNumber: req.ArticleNumber}, userID)
		if err != nil {
			h.fail(c, err)
			return
		}
		presentation.SendSuccessResponse(c, http.StatusOK, "ok", res)
		return
	}
	if req.Action == "set_instalment_terms" {
		res, err := h.dossiers.SetNoticeInstalmentTerms(c.Request.Context(), tenantID, id, req.InstalmentTerms, userID)
		if err != nil {
			h.fail(c, err)
			return
		}
		presentation.SendSuccessResponse(c, http.StatusOK, "ok", res)
		return
	}
	if req.Action == "set_accounting_post" {
		res, err := h.dossiers.SetNoticeAccountingPost(c.Request.Context(), tenantID, id, req.AccountingPost, userID)
		if err != nil {
			h.fail(c, err)
			return
		}
		presentation.SendSuccessResponse(c, http.StatusOK, "ok", res)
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
// @Description One page of instalments, earliest due first, with the taxpayer and the asset: for a fiscal year (default the current year) or one tax file (dossier_id). Filters status (pending, due, paid, partial, overdue, waived, cancelled), due_before (YYYY-MM-DD), owner_id, accounting_post, and payable=true (instalments still to pay of every fiscal year, past years first, then by due date). Each row carries its fiscal_year, accounting_post (country pack code, empty for the authority itself), allocated and payable (what payments not yet sent hold, what is left), and the funding of a payment from the owner's tax reserve: reserve_available, reserve_committed, proposed_from_reserve and shortfall. Requires tax:view.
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
	if v := c.Query("owner_id"); v != "" {
		id, err := sharedDomain.ParseID(v)
		if err != nil {
			h.badRequest(c, "tax.invalid_id", err)
			return
		}
		q.OwnerID = &id
	}
	q.AccountingPost = strings.TrimSpace(c.Query("accounting_post"))
	switch c.Query("payable") {
	case "", "false":
	case "true":
		q.Payable = true
	default:
		h.badRequest(c, "tax.invalid_filter", nil)
		return
	}
	items, total, err := h.dossiers.ListObligations(c.Request.Context(), tenantID, h.country(c, tenantID), q)
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendPaginatedResponse(c, "ok", items, total, pp.Page, pp.PageSize)
}
