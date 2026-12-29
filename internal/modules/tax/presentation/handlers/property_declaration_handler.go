package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"

	"maagi/internal/modules/tax/application/interfaces"
	"maagi/internal/modules/tax/application/services"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// property_declaration_handler.go — the property declarations the agency prepares and files on its owners' behalf
// (property tax redesign P1.3).

// PropertyDeclarationHandler serves /tax/property-declarations and /tax/declaration-campaigns.
type PropertyDeclarationHandler struct {
	*FiscalHandler
	svc *services.PropertyDeclarationService
}

// NewPropertyDeclarationHandler builds the handler.
func NewPropertyDeclarationHandler(svc *services.PropertyDeclarationService, country TenantCountryFunc) *PropertyDeclarationHandler {
	return &PropertyDeclarationHandler{FiscalHandler: &FiscalHandler{country: country, validator: validator.New()}, svc: svc}
}

func (h *PropertyDeclarationHandler) optID(c *gin.Context, name string) (*sharedDomain.ID, bool) {
	v := c.Query(name)
	if v == "" {
		return nil, true
	}
	id, err := sharedDomain.ParseID(v)
	if err != nil {
		h.badRequest(c, "tax.invalid_id", err)
		return nil, false
	}
	return &id, true
}

func (h *PropertyDeclarationHandler) year(c *gin.Context, required bool) (*int, bool) {
	v := c.Query("fiscal_year")
	if v == "" {
		if required {
			h.badRequest(c, "tax.fiscal_year_required", nil)
			return nil, false
		}
		return nil, true
	}
	y, err := strconv.Atoi(v)
	if err != nil || y < 1900 || y > 3000 {
		h.badRequest(c, "tax.invalid_fiscal_year", err)
		return nil, false
	}
	return &y, true
}

// ListDeclarations godoc
// @Summary The property declarations
// @Description The declarations the agency prepares and files for its owners (one per parcel and fiscal year, tied to the tax file), soonest statutory deadline first, with the count per status and, in attention, the open declarations legally_overdue or past_internal_target, over the same filters. Filters: fiscal_year, status (one or several separated by commas), deadline_state (past_internal_target or legally_overdue), kind (annual, initial, supplementary), declaration_category, owner_id, dossier_id, search (owner, parcel, properties; accent- and case-insensitive), include_cancelled. Each declaration carries its statutory deadline, internal targets, next target and deadline_state (on_track, past_internal_target, legally_overdue: only a statutory date in the past is legally overdue), and the actions it allows. Requires tax:view.
// @Tags Tax Declarations
// @Param fiscal_year query int false "Fiscal year"
// @Param status query string false "Status, or several separated by commas"
// @Param deadline_state query string false "Deadline state"
// @Param kind query string false "Kind"
// @Param declaration_category query string false "Declaration category"
// @Param owner_id query string false "Owner ID"
// @Param dossier_id query string false "Tax file ID"
// @Param search query string false "Search"
// @Param include_cancelled query bool false "Include cancelled declarations"
// @Success 200 {object} services.DeclarationListResponse
// @Security BearerAuth
// @Router /api/v1/tax/property-declarations [get]
func (h *PropertyDeclarationHandler) ListDeclarations(c *gin.Context) {
	_, tenantID, ok := h.userAndTenant(c)
	if !ok {
		return
	}
	year, ok := h.year(c, false)
	if !ok {
		return
	}
	owner, ok := h.optID(c, "owner_id")
	if !ok {
		return
	}
	dossier, ok := h.optID(c, "dossier_id")
	if !ok {
		return
	}
	res, err := h.svc.List(c.Request.Context(), tenantID, interfaces.DeclarationListFilter{
		FiscalYear: year, Status: c.Query("status"), Kind: c.Query("kind"), Category: c.Query("declaration_category"),
		Search: c.Query("search"), DeadlineState: c.Query("deadline_state"), OwnerID: owner, DossierID: dossier, IncludeCancelled: c.Query("include_cancelled") == "true",
	})
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "ok", res)
}

// GetDeclaration godoc
// @Summary A property declaration
// @Description One declaration with its form once prepared: the taxpayer (the account number's last four characters only), the parcel and its properties, and one row per lease in force during the reference year (the year before the fiscal year) with the monthly rent, the rent annualised and whether it is included; the annual rental value and the declaration fee (scale fee, charged fee excluding VAT, VAT, total, policy). Error code tax.declaration.not_found (404). Requires tax:view.
// @Tags Tax Declarations
// @Param id path string true "Declaration ID"
// @Success 200 {object} services.DeclarationResponse
// @Security BearerAuth
// @Router /api/v1/tax/property-declarations/{id} [get]
func (h *PropertyDeclarationHandler) GetDeclaration(c *gin.Context) {
	_, tenantID, ok := h.userAndTenant(c)
	if !ok {
		return
	}
	id, ok := h.idParam(c, "id")
	if !ok {
		return
	}
	res, err := h.svc.Get(c.Request.Context(), tenantID, id)
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "ok", res)
}

// CreateDeclaration godoc
// @Summary Create a property declaration on a tax file
// @Description kind annual (starts at the yearly review), initial (a new acquisition) or supplementary (a change under CGI article 177: trigger is one of the rule set's supplementary triggers, discovery_date defaults to today, effective_date optional). requires_owner_approval sends it to the owner before filing (off by default). The statutory deadline comes from the declaration window of the taxpayer's category; a supplementary declaration has none computed (its internal target is the discovery date plus the agency's supplementary days) unless statutory_due_date is given. Error codes tax.declaration.invalid (422), tax.declaration.exists (409, the tax file already has its annual or initial declaration), tax.dossier.not_found (404), tax.dossier.closed (409). Requires tax:manage.
// @Tags Tax Declarations
// @Param body body services.CreateDeclarationRequest true "Declaration"
// @Success 201 {object} services.DeclarationResponse
// @Security BearerAuth
// @Router /api/v1/tax/property-declarations [post]
func (h *PropertyDeclarationHandler) CreateDeclaration(c *gin.Context) {
	userID, tenantID, ok := h.userAndTenant(c)
	if !ok {
		return
	}
	var req services.CreateDeclarationRequest
	if !h.bind(c, &req) {
		return
	}
	res, err := h.svc.Create(c.Request.Context(), tenantID, req, userID)
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusCreated, "ok", res)
}

// UpdateDeclaration godoc
// @Summary Move a property declaration through its workflow
// @Description action record_review (outcome declaration_required or annual_review_only, note; annual_review_only is refused for a taxpayer whose category files every year: tax.declaration.filing_required), prepare (fills the form from the agency's data and calculates the fee; again while in preparation to refresh it, keeping the rows left out), set_lease (lease_id, included, reason required to leave one out), mark_ready (to the owner for approval when required, otherwise ready to file; tax.declaration.form_missing before preparing), record_approval (approved true with date, note, file_id; or false with the owner's corrections in note, back to preparation), set_owner_approval (requires_owner_approval, until marked ready), submit (date, reference stamped by the tax office, method paper or online; charges the declaration fee to the owner once), acknowledge (date, reference, file_id: the stamped copy), set_statutory_due_date (date; empty clears), notes (note), cancel (reason; not once filed). Error codes tax.declaration.not_found (404), tax.declaration.invalid_state (409), tax.declaration.invalid, tax.declaration.reason_required, tax.declaration.filing_required, tax.declaration.form_missing (422). Requires tax:manage.
// @Tags Tax Declarations
// @Param id path string true "Declaration ID"
// @Param body body services.UpdateDeclarationRequest true "Action"
// @Success 200 {object} services.DeclarationResponse
// @Security BearerAuth
// @Router /api/v1/tax/property-declarations/{id} [patch]
func (h *PropertyDeclarationHandler) UpdateDeclaration(c *gin.Context) {
	userID, tenantID, ok := h.userAndTenant(c)
	if !ok {
		return
	}
	id, ok := h.idParam(c, "id")
	if !ok {
		return
	}
	var req services.UpdateDeclarationRequest
	if !h.bind(c, &req) {
		return
	}
	res, err := h.svc.Update(c.Request.Context(), tenantID, id, req, userID)
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "ok", res)
}

// ListCampaigns godoc
// @Summary The declaration campaigns of a fiscal year
// @Description One entry per declaration category of the fiscal year's rule set (individual, legal entity, the DGE/DME sectors), soonest deadline first: the declaration window, whether the category files every year, how many open tax files have a taxpayer in it and how many already have their annual declaration. unclassified counts the tax files whose taxpayer has no type yet. Error code tax.fiscal_year.not_found (404). Requires tax:view.
// @Tags Tax Declarations
// @Param fiscal_year query int true "Fiscal year"
// @Success 200 {object} services.CampaignsResponse
// @Security BearerAuth
// @Router /api/v1/tax/declaration-campaigns [get]
func (h *PropertyDeclarationHandler) ListCampaigns(c *gin.Context) {
	_, tenantID, ok := h.userAndTenant(c)
	if !ok {
		return
	}
	year, ok := h.year(c, true)
	if !ok {
		return
	}
	res, err := h.svc.Campaigns(c.Request.Context(), tenantID, *year)
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "ok", res)
}

// StartCampaign godoc
// @Summary Start the declarations of a fiscal year for a category
// @Description Creates the annual declaration of every open tax file of fiscal_year whose taxpayer is in declaration_category and has none yet, with the category's statutory deadline and internal targets; requires_owner_approval applies to each. Running it again creates only the missing ones. Error codes tax.declaration.invalid (422, unknown category), tax.fiscal_year.not_found (404). Requires tax:manage.
// @Tags Tax Declarations
// @Param body body services.StartCampaignRequest true "Campaign"
// @Success 201 {object} services.StartCampaignResponse
// @Security BearerAuth
// @Router /api/v1/tax/declaration-campaigns [post]
func (h *PropertyDeclarationHandler) StartCampaign(c *gin.Context) {
	userID, tenantID, ok := h.userAndTenant(c)
	if !ok {
		return
	}
	var req services.StartCampaignRequest
	if !h.bind(c, &req) {
		return
	}
	res, err := h.svc.StartCampaign(c.Request.Context(), tenantID, req, userID)
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusCreated, "ok", res)
}
