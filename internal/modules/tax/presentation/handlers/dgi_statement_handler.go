package handlers

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"

	"maagi/internal/modules/tax/application/services"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// DgiStatementHandler serves the DGI account statement of property tax P0.4f: typed by hand as a draft, then
// recorded once. It reuses the fiscal handler's auth, error and binding helpers; errors carry a stable code.
type DgiStatementHandler struct {
	*FiscalHandler
	statements *services.DgiStatementService
}

// NewDgiStatementHandler creates the handler.
func NewDgiStatementHandler(statements *services.DgiStatementService, country TenantCountryFunc) *DgiStatementHandler {
	return &DgiStatementHandler{FiscalHandler: &FiscalHandler{country: country, validator: validator.New()}, statements: statements}
}

// Create godoc
// @Summary Create a DGI account statement as a draft
// @Description The DGI account statement (fiche de compte) of one taxpayer account, typed by hand: taxpayer_profile_id (or owner_id: the owner's taxpayer profile of the tenant's country, created when missing), account_number as printed (NCC), statement_at (the date and time printed), tax_label ("Impôt Foncier"), file_id (the uploaded statement, files module), the total row as printed (total) and one row per notice with the statement's columns: position (Ordre), article_number (N° de l'avis), cadastral_reference, accounting_post and accounting_post_name (PC, Libellé PC), fiscal_year (Exercice), amount_issued, amount_enforced (montant poursuivi), penalties, relief (dégrèvement), allowances (abattements), transfers, paid (montant réglé), payment_in_progress and remaining (reste à payer), in minor units. The currency defaults to the country's. A draft may hold rows that do not add up to the total yet. Error codes tax.statement.taxpayer_required, tax.statement.date_required, tax.statement.invalid_row, tax.statement.duplicate_position, tax.assessment.invalid_article_number, tax.invalid_amount. Requires tax:manage.
// @Tags Tax Account Statements
// @Param body body services.CreateStatementRequest true "Statement"
// @Security BearerAuth
// @Router /api/v1/tax/account-statements [post]
func (h *DgiStatementHandler) Create(c *gin.Context) {
	userID, tenantID, ok := h.userAndTenant(c)
	if !ok {
		return
	}
	var req services.CreateStatementRequest
	if !h.bind(c, &req) {
		return
	}
	res, err := h.statements.Create(c.Request.Context(), tenantID, h.country(c, tenantID), req, userID)
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusCreated, "ok", res)
}

// List godoc
// @Summary DGI account statements
// @Description One page of statements, newest statement first, without their rows (row_count and difference_count instead). Filters: owner_id, taxpayer_profile_id, status (draft, recorded), file_missing (true: statements without their file; false: with it). Each statement carries file_missing. Requires tax:view.
// @Tags Tax Account Statements
// @Security BearerAuth
// @Router /api/v1/tax/account-statements [get]
func (h *DgiStatementHandler) List(c *gin.Context) {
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
	q := services.StatementListQuery{Status: strings.TrimSpace(c.Query("status")), Offset: pp.Offset(), Limit: pp.PageSize}
	switch q.Status {
	case "", "draft", "recorded":
	default:
		h.badRequest(c, "tax.invalid_status", nil)
		return
	}
	if v := strings.TrimSpace(c.Query("file_missing")); v != "" {
		missing, err := strconv.ParseBool(v)
		if err != nil {
			h.badRequest(c, "tax.invalid_request", err)
			return
		}
		q.FileMissing = &missing
	}
	for name, dst := range map[string]**sharedDomain.ID{"owner_id": &q.OwnerID, "taxpayer_profile_id": &q.TaxpayerProfileID} {
		if v := c.Query(name); v != "" {
			id, err := sharedDomain.ParseID(v)
			if err != nil {
				h.badRequest(c, "tax.invalid_id", err)
				return
			}
			*dst = &id
		}
	}
	items, total, err := h.statements.List(c.Request.Context(), tenantID, q)
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendPaginatedResponse(c, "ok", items, total, pp.Page, pp.PageSize)
}

// Get godoc
// @Summary A DGI account statement with its rows and their outcomes
// @Description The statement with its header, the total row as printed and every row: the columns as typed and, once recorded, what recording did: dossier_id (the tax file), match (article, year_and_asset, created, unmatched), opening_payment, withholding_pending (booked by the DGI, proof pending), penalty_recorded, relief_recorded and the differences (code, dgi_amount, maagi_amount). Error code tax.statement.not_found. Requires tax:view.
// @Tags Tax Account Statements
// @Param id path string true "Statement ID"
// @Security BearerAuth
// @Router /api/v1/tax/account-statements/{id} [get]
func (h *DgiStatementHandler) Get(c *gin.Context) {
	_, tenantID, ok := h.userAndTenant(c)
	if !ok {
		return
	}
	id, ok := h.idParam(c, "id")
	if !ok {
		return
	}
	res, err := h.statements.Get(c.Request.Context(), tenantID, id)
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "ok", res)
}

// Update godoc
// @Summary Edit a draft DGI account statement, or record it
// @Description Without action, edits a draft: the fields given replace what is stored (rows replace all the rows). action record records the statement once, in one transaction, row by row: it matches the row to a tax file by article number, else by fiscal year and the cadastral reference of the taxpayer's assets (a tax file of another taxpayer is refused, tax.statement.other_taxpayer, data position); a row without tax file creates a past-year tax file (origin dgi_statement) with a notice recorded by its total (lines to complete) and its instalments from the pack's calendar of that year; penalties become an obligation of the file (kind penalty) due at the statement's date, relief and allowances a credit (source dgi_relief), transfers stay on the row; what the DGI shows paid beyond what MAAGI holds (payments, sent Payment Center payments, credits of renter withholding, earlier opening payments) is first matched to renter withholding whose proof is pending (withholding_pending), the rest is an opening payment dated at the statement and applied to the instalments by due date; a payment in progress is kept as a payment in progress, not counted as paid; MAAGI's remaining is compared with the DGI's reste à payer. Anything that does not settle is a difference on the row. A later statement of the same taxpayer writes only what it adds. Recording does not need the statement file: a statement without it is recorded and carries file_missing until the file is attached. Raises tax.account_statement.recorded. action attach_file attaches or replaces the file (file_id) of a draft or a recorded statement and changes nothing else; on a recorded statement it raises tax.account_statement.file_attached (error code tax.statement.file_required without file_id). action read_file (P0.5d) reads the draft's attached PDF downloaded from the DGI and replaces its content: date, account number (one that is not the taxpayer's is refused, tax.statement.account_number_mismatch), tax label, the taxpayer's name as printed, the rows and total row, payments (Part 2) and withholdings (Parts 3 and 4); read_issues lists what the reader noticed (rows_total_mismatch, payments_total_mismatch, row_inconsistent, no_rows, date_unreadable); the draft is then reviewed and recorded. A scan has no text (tax.statement.unreadable). Recording matches each Part 2 line by receipt number to a payment MAAGI holds (existing; another amount is the difference payment_amount_mismatch), writes the others as dated payments with their receipt number (recorded) within what the DGI shows paid beyond what MAAGI holds, the rest of that amount staying the opening payment; a row whose own figures do not add up carries the difference row_inconsistent. Error codes tax.statement.not_found, tax.statement.already_recorded, tax.statement.total_mismatch (data columns), tax.statement.other_taxpayer (data position), tax.statement.no_rows, tax.statement.invalid_row, tax.statement.invalid_payment, tax.statement.invalid_withholding, tax.statement.file_required, tax.statement.unreadable, tax.statement.reading_unavailable. Requires tax:manage.
// @Tags Tax Account Statements
// @Param id path string true "Statement ID"
// @Param body body services.UpdateStatementRequest true "Changes or action"
// @Security BearerAuth
// @Router /api/v1/tax/account-statements/{id} [patch]
func (h *DgiStatementHandler) Update(c *gin.Context) {
	userID, tenantID, ok := h.userAndTenant(c)
	if !ok {
		return
	}
	id, ok := h.idParam(c, "id")
	if !ok {
		return
	}
	var req services.UpdateStatementRequest
	if !h.bind(c, &req) {
		return
	}
	res, err := h.statements.Update(c.Request.Context(), tenantID, id, req, userID)
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "ok", res)
}
