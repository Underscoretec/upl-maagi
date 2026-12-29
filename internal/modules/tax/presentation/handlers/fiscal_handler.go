package handlers

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"

	"maagi/internal/modules/tax/application/interfaces"
	"maagi/internal/modules/tax/application/services"
	"maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// TenantCountryFunc returns the tenant's ISO country code ("" when unknown). Rules are looked up by the
// tenant's country, not by the regulatory profile.
type TenantCountryFunc func(c *gin.Context, tenantID sharedDomain.ID) string

// FiscalHandler serves the P0.1 endpoints: property fiscal profiles, taxable assets and country rule
// sets with the declaration fee preview. Errors carry a stable code; the frontend localizes.
type FiscalHandler struct {
	service   *services.FiscalService
	country   TenantCountryFunc
	validator *validator.Validate
}

// NewFiscalHandler creates the handler.
func NewFiscalHandler(service *services.FiscalService, country TenantCountryFunc) *FiscalHandler {
	return &FiscalHandler{service: service, country: country, validator: validator.New()}
}

func (h *FiscalHandler) userAndTenant(c *gin.Context) (sharedDomain.ID, sharedDomain.ID, bool) {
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

// fail maps an error to an HTTP status and a code-only body.
func (h *FiscalHandler) fail(c *gin.Context, err error) {
	var fe *domain.FiscalError
	if errors.As(err, &fe) {
		if len(fe.Data) > 0 {
			presentation.SendErrorResponseWithDetails(c, fiscalStatus(fe.Code), fe.Code, fe.Code, fe.Data)
			return
		}
		presentation.SendErrorResponseWithCode(c, fiscalStatus(fe.Code), fe.Code, fe.Code, err)
		return
	}
	if isNotFoundError(err) {
		presentation.SendErrorResponseWithCode(c, http.StatusNotFound, "tax.not_found", "tax.not_found", err)
		return
	}
	presentation.SendErrorResponseWithCode(c, http.StatusInternalServerError, "tax.internal_error", "tax.internal_error", err)
}

func fiscalStatus(code string) int {
	switch code {
	case domain.ErrCodeFiscalProfileNotFound, domain.ErrCodeAssetNotFound, domain.ErrCodeAssetLinkNotFound, domain.ErrCodeRuleSetNotFound,
		domain.ErrCodeFiscalYearNotFound, domain.ErrCodeDossierNotFound, domain.ErrCodeAssessmentNotFound, domain.ErrCodeAuthorityNotFound,
		domain.ErrCodeStatementNotFound, domain.ErrCodePaymentNotFound, domain.ErrCodeReceiptNotFound, domain.ErrCodeReceiptPaymentNotFound,
		domain.ErrCodeReceiptTaxpayerNotFound, domain.ErrCodeStatementRowNotFound, domain.ErrCodeCertificateNotFound,
		domain.ErrCodeDocumentsTaxpayerUnknown, domain.ErrCodeAuthorizationNotFound, domain.ErrCodeDocumentFileNotFound,
		domain.ErrCodeReportNotFound, domain.ErrCodeServiceItemNotFound, domain.ErrCodeArrearsPlanNotFound,
		domain.ErrCodeExpenseLinkNotFound, domain.ErrCodeExpenseLinkExpenseNotFound, domain.ErrCodeDeclarationNotFound:
		return http.StatusNotFound
	case domain.ErrCodeFiscalProfileConflict, domain.ErrCodeAssetLinkExists, domain.ErrCodeFiscalProfileClosed, domain.ErrCodeEffectiveFromNotAfter,
		domain.ErrCodeFiscalYearClosed, domain.ErrCodeDossierClosed, domain.ErrCodeAssessmentExists, domain.ErrCodeNoticeLinesComplete,
		domain.ErrCodeStatementAlreadyRecorded, domain.ErrCodePaymentNotCancellable, domain.ErrCodePaymentPaidToDateBelowHeld,
		domain.ErrCodeReceiptDuplicate, domain.ErrCodeReceiptVerified, domain.ErrCodeReceiptPaymentAlreadyProven,
		domain.ErrCodeStatementDifferenceResolved, domain.ErrCodeStatementNotRecorded, domain.ErrCodeDocumentHeld,
		domain.ErrCodeAuthorizationExists, domain.ErrCodeAuthorizationNotProposed, domain.ErrCodeAuthorizationRevoked,
		domain.ErrCodeDocumentNotAnswered, domain.ErrCodeDocumentAuthorizationRequired, domain.ErrCodeReportAlreadySent,
		domain.ErrCodeReportNotReady, domain.ErrCodeServiceItemCharged, domain.ErrCodeArrearsPlanState, domain.ErrCodeInstalmentsInUse,
		domain.ErrCodeNoticeNumberTaken, domain.ErrCodeDeclarationInvalidState, domain.ErrCodeDeclarationExists:
		return http.StatusConflict
	case domain.ErrCodeDossierTaxpayerRequired, domain.ErrCodeStatementTotalMismatch, domain.ErrCodeStatementOtherTaxpayer,
		domain.ErrCodeStatementAccountNumberMismatch,
		domain.ErrCodeStatementTaxpayerRequired, domain.ErrCodeStatementNoRows,
		domain.ErrCodeReceiptOtherPost, domain.ErrCodeReceiptFileRequired, domain.ErrCodeReceiptPaymentsRequired,
		domain.ErrCodeReceiptNumberRequired, domain.ErrCodeReceiptDateRequired, domain.ErrCodeReceiptInvalidLine,
		domain.ErrCodeReceiptLinkNumberMismatch, domain.ErrCodeStatementFileMissing, domain.ErrCodeStatementNoDifference,
		domain.ErrCodeStatementInvalidOutcome, domain.ErrCodeStatementUnreadable, domain.ErrCodeStatementReadingUnavailable,
		domain.ErrCodeDocumentUnknown, domain.ErrCodeDocumentReasonRequired, domain.ErrCodeCertificateUnknownKind,
		domain.ErrCodeCertificateInvalidYear, domain.ErrCodeAuthorizationInvalidKinds, domain.ErrCodeAuthorizationInvalidDates,
		domain.ErrCodeCertificateFileRequired, domain.ErrCodeReportNoTaxFile, domain.ErrCodeDocumentPackEmpty,
		domain.ErrCodeDocumentPackTooLarge, domain.ErrCodeServiceUnknown, domain.ErrCodeServiceInvalid,
		domain.ErrCodeServiceNoProperty, domain.ErrCodeArrearsPlanInvalid, domain.ErrCodeInvalidInstalmentTerms,
		domain.ErrCodeDeclarationInvalid, domain.ErrCodeDeclarationFilingRequired, domain.ErrCodeDeclarationReasonRequired,
		domain.ErrCodeDeclarationNoForm:
		return http.StatusUnprocessableEntity
	case domain.ErrCodePaymentUnavailable, domain.ErrCodeReportUnavailable:
		return http.StatusServiceUnavailable
	case domain.ErrCodeCountryUnknown, domain.ErrCodeCountryCurrencyUnknown, domain.ErrCodeNoFeeScale:
		return http.StatusUnprocessableEntity
	}
	return http.StatusBadRequest
}

func (h *FiscalHandler) badRequest(c *gin.Context, code string, err error) {
	presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, code, code, err)
}

func (h *FiscalHandler) bind(c *gin.Context, req interface{}) bool {
	if err := c.ShouldBindJSON(req); err != nil {
		h.badRequest(c, "tax.invalid_request", err)
		return false
	}
	if err := h.validator.Struct(req); err != nil {
		h.badRequest(c, "tax.validation_failed", err)
		return false
	}
	return true
}

func (h *FiscalHandler) idParam(c *gin.Context, name string) (sharedDomain.ID, bool) {
	id, err := sharedDomain.ParseID(c.Param(name))
	if err != nil {
		h.badRequest(c, "tax.invalid_id", err)
		return sharedDomain.ID{}, false
	}
	return id, true
}

// @Summary List property fiscal profile versions
// @Tags Tax Fiscal Profiles
// @Param property_id query string true "Property ID"
// @Security BearerAuth
// @Router /api/v1/tax/fiscal-profiles [get]
func (h *FiscalHandler) ListFiscalProfiles(c *gin.Context) {
	_, tenantID, ok := h.userAndTenant(c)
	if !ok {
		return
	}
	propertyID, err := sharedDomain.ParseID(c.Query("property_id"))
	if err != nil {
		h.badRequest(c, "tax.property_required", err)
		return
	}
	rows, err := h.service.ListFiscalProfiles(c.Request.Context(), tenantID, propertyID)
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "ok", rows)
}

// @Summary Get a property fiscal profile version
// @Tags Tax Fiscal Profiles
// @Param id path string true "Fiscal profile ID"
// @Security BearerAuth
// @Router /api/v1/tax/fiscal-profiles/{id} [get]
func (h *FiscalHandler) GetFiscalProfile(c *gin.Context) {
	_, tenantID, ok := h.userAndTenant(c)
	if !ok {
		return
	}
	id, ok := h.idParam(c, "id")
	if !ok {
		return
	}
	row, err := h.service.GetFiscalProfile(c.Request.Context(), tenantID, id)
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "ok", row)
}

// @Summary Create a new property fiscal profile version
// @Description Closes the property's current version the day before effective_from.
// @Tags Tax Fiscal Profiles
// @Security BearerAuth
// @Router /api/v1/tax/fiscal-profiles [post]
func (h *FiscalHandler) CreateFiscalProfile(c *gin.Context) {
	userID, tenantID, ok := h.userAndTenant(c)
	if !ok {
		return
	}
	var req services.CreateFiscalProfileRequest
	if !h.bind(c, &req) {
		return
	}
	row, err := h.service.CreateFiscalProfileVersion(c.Request.Context(), tenantID, userID, h.country(c, tenantID), req)
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusCreated, "created", row)
}

// @Summary List taxable assets
// @Tags Tax Taxable Assets
// @Security BearerAuth
// @Router /api/v1/tax/taxable-assets [get]
func (h *FiscalHandler) ListTaxableAssets(c *gin.Context) {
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
	filter := interfaces.TaxableAssetFilter{}
	if v := c.Query("status"); v != "" {
		st := domain.TaxableAssetStatus(v)
		if !st.IsValid() {
			h.badRequest(c, domain.ErrCodeInvalidAssetStatus, nil)
			return
		}
		filter.Status = &st
	}
	if v := c.Query("property_id"); v != "" {
		pid, err := sharedDomain.ParseID(v)
		if err != nil {
			h.badRequest(c, "tax.invalid_id", err)
			return
		}
		filter.PropertyID = &pid
	}
	res, err := h.service.ListTaxableAssets(c.Request.Context(), tenantID, filter, pp.Offset(), pp.PageSize)
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendPaginatedResponse(c, "ok", res.Assets, res.Total, pp.Page, pp.PageSize)
}

// @Summary Create a taxable asset
// @Tags Tax Taxable Assets
// @Security BearerAuth
// @Router /api/v1/tax/taxable-assets [post]
func (h *FiscalHandler) CreateTaxableAsset(c *gin.Context) {
	userID, tenantID, ok := h.userAndTenant(c)
	if !ok {
		return
	}
	var req services.CreateTaxableAssetRequest
	if !h.bind(c, &req) {
		return
	}
	row, err := h.service.CreateTaxableAsset(c.Request.Context(), tenantID, userID, req)
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusCreated, "created", row)
}

// @Summary Get a taxable asset
// @Tags Tax Taxable Assets
// @Param id path string true "Asset ID"
// @Security BearerAuth
// @Router /api/v1/tax/taxable-assets/{id} [get]
func (h *FiscalHandler) GetTaxableAsset(c *gin.Context) {
	_, tenantID, ok := h.userAndTenant(c)
	if !ok {
		return
	}
	id, ok := h.idParam(c, "id")
	if !ok {
		return
	}
	row, err := h.service.GetTaxableAsset(c.Request.Context(), tenantID, id)
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "ok", row)
}

// @Summary Update a taxable asset
// @Tags Tax Taxable Assets
// @Param id path string true "Asset ID"
// @Security BearerAuth
// @Router /api/v1/tax/taxable-assets/{id} [patch]
func (h *FiscalHandler) UpdateTaxableAsset(c *gin.Context) {
	userID, tenantID, ok := h.userAndTenant(c)
	if !ok {
		return
	}
	id, ok := h.idParam(c, "id")
	if !ok {
		return
	}
	var req services.UpdateTaxableAssetRequest
	if !h.bind(c, &req) {
		return
	}
	row, err := h.service.UpdateTaxableAsset(c.Request.Context(), tenantID, userID, id, req)
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "updated", row)
}

// @Summary Delete a taxable asset
// @Tags Tax Taxable Assets
// @Param id path string true "Asset ID"
// @Security BearerAuth
// @Router /api/v1/tax/taxable-assets/{id} [delete]
func (h *FiscalHandler) DeleteTaxableAsset(c *gin.Context) {
	_, tenantID, ok := h.userAndTenant(c)
	if !ok {
		return
	}
	id, ok := h.idParam(c, "id")
	if !ok {
		return
	}
	if err := h.service.DeleteTaxableAsset(c.Request.Context(), tenantID, id); err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "deleted", nil)
}

// @Summary Link a property or unit to a taxable asset
// @Tags Tax Taxable Assets
// @Param id path string true "Asset ID"
// @Security BearerAuth
// @Router /api/v1/tax/taxable-assets/{id}/properties [post]
func (h *FiscalHandler) LinkProperty(c *gin.Context) {
	userID, tenantID, ok := h.userAndTenant(c)
	if !ok {
		return
	}
	id, ok := h.idParam(c, "id")
	if !ok {
		return
	}
	var req services.TaxablePropertyLinkInput
	if !h.bind(c, &req) {
		return
	}
	row, err := h.service.LinkProperty(c.Request.Context(), tenantID, userID, id, req)
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusCreated, "linked", row)
}

// @Summary Unlink a property or unit from a taxable asset
// @Tags Tax Taxable Assets
// @Param id path string true "Asset ID"
// @Param link_id path string true "Link ID"
// @Security BearerAuth
// @Router /api/v1/tax/taxable-assets/{id}/properties/{link_id} [delete]
func (h *FiscalHandler) UnlinkProperty(c *gin.Context) {
	_, tenantID, ok := h.userAndTenant(c)
	if !ok {
		return
	}
	id, ok := h.idParam(c, "id")
	if !ok {
		return
	}
	linkID, ok := h.idParam(c, "link_id")
	if !ok {
		return
	}
	if err := h.service.UnlinkProperty(c.Request.Context(), tenantID, id, linkID); err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "unlinked", nil)
}

// @Summary List the tenant country's tax rule sets
// @Tags Tax Rule Sets
// @Security BearerAuth
// @Router /api/v1/tax/rule-sets [get]
func (h *FiscalHandler) ListRuleSets(c *gin.Context) {
	_, tenantID, ok := h.userAndTenant(c)
	if !ok {
		return
	}
	rows, err := h.service.ListRuleSets(c.Request.Context(), tenantID, h.country(c, tenantID))
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "ok", rows)
}

// @Summary The tax authority of the tenant's country
// @Description Name, short name, taxpayer identifier label, tax centres and accounting posts, from the country pack. Each accounting post carries the agency's payee_id for Payment Center payments to it.
// @Tags Tax Rule Sets
// @Security BearerAuth
// @Router /api/v1/tax/authority [get]
func (h *FiscalHandler) GetTaxAuthority(c *gin.Context) {
	_, tenantID, ok := h.userAndTenant(c)
	if !ok {
		return
	}
	row, err := h.service.TaxAuthority(tenantID, h.country(c, tenantID))
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "ok", row)
}

// @Summary List the fiscal rules catalog of the tenant's country
// @Description Versioned, effective-dated rule entries the yearly rule sets are resolved from. Read only: platform-managed.
// @Tags Tax Rule Sets
// @Param rule_key query string false "Rule key, for example rate.tvha"
// @Param fiscal_year query int false "Only the entries in force that fiscal year"
// @Security BearerAuth
// @Router /api/v1/tax/rules-catalog [get]
func (h *FiscalHandler) ListRulesCatalog(c *gin.Context) {
	_, tenantID, ok := h.userAndTenant(c)
	if !ok {
		return
	}
	year := 0
	if v := strings.TrimSpace(c.Query("fiscal_year")); v != "" {
		y, err := strconv.Atoi(v)
		if err != nil || y <= 0 {
			h.badRequest(c, "tax.invalid_fiscal_year", err)
			return
		}
		year = y
	}
	rows, err := h.service.ListRulesCatalog(h.country(c, tenantID), strings.TrimSpace(c.Query("rule_key")), year)
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "ok", rows)
}

// @Summary Get a tax rule set
// @Tags Tax Rule Sets
// @Param id path string true "Rule set ID"
// @Security BearerAuth
// @Router /api/v1/tax/rule-sets/{id} [get]
func (h *FiscalHandler) GetRuleSet(c *gin.Context) {
	_, tenantID, ok := h.userAndTenant(c)
	if !ok {
		return
	}
	row, err := h.service.GetRuleSet(c.Request.Context(), tenantID, h.country(c, tenantID), c.Param("id"))
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "ok", row)
}

// @Summary Preview the declaration fee under a rule set
// @Description annual_rental_value is in minor units of the fee scale currency. The result is a projection.
// @Tags Tax Rule Sets
// @Param id path string true "Rule set ID"
// @Param annual_rental_value query int true "Annual rental value, minor units"
// @Param currency query string false "Currency (defaults to the fee scale currency)"
// @Param owner_id query string false "Owner whose fee override applies"
// @Security BearerAuth
// @Router /api/v1/tax/rule-sets/{id}/fee-preview [get]
func (h *FiscalHandler) FeePreview(c *gin.Context) {
	_, tenantID, ok := h.userAndTenant(c)
	if !ok {
		return
	}
	value, err := strconv.ParseInt(strings.TrimSpace(c.Query("annual_rental_value")), 10, 64)
	if err != nil {
		h.badRequest(c, domain.ErrCodeInvalidAnnualRentalValue, err)
		return
	}
	var ownerID *sharedDomain.ID
	if v := c.Query("owner_id"); v != "" {
		id, perr := sharedDomain.ParseID(v)
		if perr != nil {
			h.badRequest(c, "tax.invalid_id", perr)
			return
		}
		ownerID = &id
	}
	res, err := h.service.PreviewDeclarationFee(c.Request.Context(), tenantID, h.country(c, tenantID), c.Param("id"), value, strings.ToUpper(c.Query("currency")), ownerID)
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "ok", res)
}

// @Summary Declaration fees forgone by the agency for a fiscal year
// @Description Per owner and per property: annual rental value, scale fee, charged fee and forgone fee, with totals. rental_value_source says how the rental value is derived. Owners are paged, most forgone first; totals and counts cover every owner.
// @Tags Tax Reports
// @Param fiscal_year query int true "Fiscal year"
// @Param owner_status query string false "active (default), inactive or all"
// @Param search query string false "Owner name or code, property title or code"
// @Param only_forgone query bool false "Only owners with a forgone fee"
// @Param page query int false "Page (default 1)"
// @Param page_size query int false "Owners per page (default 20, at most 100)"
// @Security BearerAuth
// @Router /api/v1/tax/reports/declaration-fees [get]
func (h *FiscalHandler) ForgoneFees(c *gin.Context) {
	_, tenantID, ok := h.userAndTenant(c)
	if !ok {
		return
	}
	year, err := strconv.Atoi(strings.TrimSpace(c.Query("fiscal_year")))
	if err != nil || year <= 0 {
		h.badRequest(c, "tax.invalid_fiscal_year", err)
		return
	}
	var pp presentation.PaginationParams
	if err := c.ShouldBindQuery(&pp); err != nil {
		h.badRequest(c, "tax.invalid_request", err)
		return
	}
	pp.Defaults()
	status := c.DefaultQuery("owner_status", services.OwnerStatusFilterActive)
	switch status {
	case services.OwnerStatusFilterActive, services.OwnerStatusFilterInactive, services.OwnerStatusFilterAll:
	default:
		h.badRequest(c, "tax.invalid_owner_status", nil)
		return
	}
	search := c.Query("search")
	if search == "" {
		search = c.Query("q")
	}
	opts := services.ForgoneFeesOptions{
		OwnerStatus: status, Search: search, OnlyForgone: c.Query("only_forgone") == "true",
		Page: pp.Page, PageSize: pp.PageSize,
	}
	res, err := h.service.ForgoneFees(c.Request.Context(), tenantID, h.country(c, tenantID), year, opts)
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "ok", res)
}
