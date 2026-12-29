package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"

	"maagi/internal/modules/tax/application/services"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// expense_link_handler.go — property tax paid through owner expenses, linked to the owners' tax files (property tax
// redesign P0.4e).

// ExpenseLinkHandler serves /tax/expense-links.
type ExpenseLinkHandler struct {
	*FiscalHandler
	svc *services.TaxExpenseLinkService
}

// NewExpenseLinkHandler builds the handler.
func NewExpenseLinkHandler(svc *services.TaxExpenseLinkService, country TenantCountryFunc) *ExpenseLinkHandler {
	return &ExpenseLinkHandler{FiscalHandler: &FiscalHandler{country: country, validator: validator.New()}, svc: svc}
}

// ListExpenseLinks godoc
// @Summary Property tax paid through owner expenses
// @Description The agency's paid property tax expenses borne by an owner (land tax included; money held back, purpose reserve_held, left out), outside the old instalment path. Each has paid_with_advance, years (the statement's year and the year before: what it can pay), choices (the owner's open tax files of those years) and either its link (kind tax_file with the tax file, applied and pending, or kind earlier_year) or, when not linked, a hint (suggested, suggest_reason single_file, single_property, no_tax_file or choose) that is never applied without the agency's choice. Totals, and legacy_instalments_without_file (open instalments of the old model without a tax file). Optional owner_id. Requires tax:view.
// @Tags Tax Files
// @Param owner_id query string false "Owner ID"
// @Success 200 {object} services.TaxExpenseAuditResponse
// @Security BearerAuth
// @Router /api/v1/tax/expense-links [get]
func (h *ExpenseLinkHandler) ListExpenseLinks(c *gin.Context) {
	_, tenantID, ok := h.userAndTenant(c)
	if !ok {
		return
	}
	var owner *sharedDomain.ID
	if v := c.Query("owner_id"); v != "" {
		id, err := sharedDomain.ParseID(v)
		if err != nil {
			h.badRequest(c, "tax.invalid_id", err)
			return
		}
		owner = &id
	}
	res, err := h.svc.Audit(c.Request.Context(), tenantID, owner)
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "ok", res)
}

// LinkExpensesRequest links expenses to tax files.
type LinkExpensesRequest struct {
	Links []services.LinkExpenseRequest `json:"links" validate:"required,min=1,max=500,dive"`
}

// CreateExpenseLinks godoc
// @Summary Say what property tax expenses paid
// @Description links: [{expense_id, dossier_id}] for a tax file of the statement's year or the year before, or [{expense_id, earlier_year: true}] for an earlier year already covered by the DGI account statement (nothing is written to a tax file). A linked expense becomes its tax file's payment (source expense), spread over the instalments in due date order; what they cannot take waits on the link and is applied when instalments are created. Each expense on its own: results carry the link, applied and pending, or an error code (tax.expense_link.expense_not_found, tax.expense_link.already_linked, tax.expense_link.file_required, tax.expense_link.invalid_file). Requires tax:manage.
// @Tags Tax Files
// @Param body body LinkExpensesRequest true "Links"
// @Success 200 {array} services.LinkExpenseResult
// @Security BearerAuth
// @Router /api/v1/tax/expense-links [post]
func (h *ExpenseLinkHandler) CreateExpenseLinks(c *gin.Context) {
	userID, tenantID, ok := h.userAndTenant(c)
	if !ok {
		return
	}
	var req LinkExpensesRequest
	if !h.bind(c, &req) {
		return
	}
	res, err := h.svc.Link(c.Request.Context(), tenantID, req.Links, userID)
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "ok", res)
}

// ExpenseLinkActionRequest acts on a link.
type ExpenseLinkActionRequest struct {
	Action string `json:"action" validate:"required,oneof=unlink"`
}

// UpdateExpenseLink godoc
// @Summary Unlink a property tax expense from its tax file
// @Description action unlink: the link ends, its payments are cancelled and the instalments recomputed; the expense can be linked again. Error code tax.expense_link.not_found (404). Requires tax:manage.
// @Tags Tax Files
// @Param id path string true "Link ID"
// @Param body body ExpenseLinkActionRequest true "Action"
// @Success 200 {object} map[string]string
// @Security BearerAuth
// @Router /api/v1/tax/expense-links/{id} [patch]
func (h *ExpenseLinkHandler) UpdateExpenseLink(c *gin.Context) {
	userID, tenantID, ok := h.userAndTenant(c)
	if !ok {
		return
	}
	id, ok := h.idParam(c, "id")
	if !ok {
		return
	}
	var req ExpenseLinkActionRequest
	if !h.bind(c, &req) {
		return
	}
	if err := h.svc.Unlink(c.Request.Context(), tenantID, id, userID); err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "ok", gin.H{"status": "unlinked"})
}
