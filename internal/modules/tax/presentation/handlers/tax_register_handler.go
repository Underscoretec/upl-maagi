package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"maagi/internal/modules/tax/application/services"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// tax_register_handler.go — the tax status register (property tax redesign P0.5a).

// TaxRegisterHandler serves GET /tax/register.
type TaxRegisterHandler struct {
	*DossierHandler
	register *services.TaxRegisterService
}

// NewTaxRegisterHandler builds the handler on the tax file handler's helpers.
func NewTaxRegisterHandler(dossiers *DossierHandler, register *services.TaxRegisterService) *TaxRegisterHandler {
	return &TaxRegisterHandler{DossierHandler: dossiers, register: register}
}

// registerFlags are the flag filters the register accepts.
var registerFlags = map[string]bool{
	services.RegisterFlagOverdue: true, services.RegisterFlagShortfall: true, services.RegisterFlagNoNotice: true,
	services.RegisterFlagLinesToComplete: true, services.RegisterFlagReceiptsMissing: true,
	services.RegisterFlagStatementFileMissing: true, services.RegisterFlagDifferences: true,
	services.RegisterFlagStatementToRequest: true, services.RegisterFlagTaxpayerAccountMissing: true,
	services.RegisterFlagCreditsHeld: true, services.RegisterFilterMissingDocuments: true,
}

// GetRegister godoc
// @Summary The tax status register of a fiscal year
// @Description One row per tax file of the fiscal year (default: the current year), read from the records on each call (nothing is stored): the owner, taxpayer type, asset and properties, the accounting post and article number of the notice; assessed and last year's notice total for the same asset (previous_assessed, null without one) with the gap; paid in total and by source (from_reserve, advance, by_owner, opening) and the credits (credits_withholding, credits_relief); obligations, remaining, arrears carried in, next due date and amount, overdue amount, planned (held by payments not yet sent); the owner's tax reserve available (less what payments not yet sent hold) and shortfall (what is overdue on the owner's tax files of the year beyond that reserve; the same on each of the owner's rows); documents (notice held, to_complete or missing; statement held, file_missing or to_request; receipts missing); open_differences; flags (overdue, shortfall, no_notice, lines_to_complete, receipts_missing, statement_file_missing, differences, statement_to_request, taxpayer_account_missing, credits_held); reasons a payment is late (no_notice, reserve_short, owner_paid_receipt_awaited, plan_not_approved, no_plan, arrears, paid_not_booked); and the agency's owner_note. Totals per accounting post and for all rows count each owner's reserve and shortfall once. Amounts are in minor units of currency. Filters: accounting_post, owner_id, flag (one flag, or missing_documents), search (owner, property, asset, article number; accent- and case-insensitive). Not paged. Error codes tax.invalid_fiscal_year, tax.invalid_id, tax.invalid_flag, tax.country_unknown. Requires tax:view.
// @Tags Tax Files
// @Param fiscal_year query int false "Fiscal year (default: the current year)"
// @Param accounting_post query string false "Accounting post"
// @Param owner_id query string false "Owner ID"
// @Param flag query string false "One flag, or missing_documents"
// @Param search query string false "Search on owner, property, asset and article number"
// @Success 200 {object} services.RegisterResponse
// @Security BearerAuth
// @Router /api/v1/tax/register [get]
func (h *TaxRegisterHandler) GetRegister(c *gin.Context) {
	_, tenantID, ok := h.userAndTenant(c)
	if !ok {
		return
	}
	year, ok := h.fiscalYearQuery(c)
	if !ok {
		return
	}
	q := services.RegisterQuery{FiscalYear: year, AccountingPost: c.Query("accounting_post"), Flag: c.Query("flag"), Search: c.Query("search")}
	if q.Flag != "" && !registerFlags[q.Flag] {
		h.badRequest(c, "tax.invalid_flag", nil)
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
	res, err := h.register.Register(c.Request.Context(), tenantID, h.country(c, tenantID), q)
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "ok", res)
}
