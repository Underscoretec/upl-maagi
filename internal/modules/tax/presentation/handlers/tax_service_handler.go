package handlers

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"maagi/internal/modules/tax/application/services"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// tax_service_handler.go — the expanded tax service (property tax redesign P0.5e): prices, the services an owner
// signed for, the work done and its charges, the agency's report; and marking a tax office visit done.

// TaxServiceHandler serves /tax/service-prices, /tax/owner-services, /tax/service-items, /tax/service-report and
// POST /tax/office-visits.
type TaxServiceHandler struct {
	*TaxDocumentHandler
	svc   *services.TaxExpandedService
	years func(ctx context.Context, tenantID sharedDomain.ID) (int, error) // the default year of the report
}

// WithDefaultYear sets the year the report opens on when none is asked (the latest year with tax files).
func (h *TaxServiceHandler) WithDefaultYear(f func(ctx context.Context, tenantID sharedDomain.ID) (int, error)) *TaxServiceHandler {
	h.years = f
	return h
}

// NewTaxServiceHandler builds the handler on the documents handler.
func NewTaxServiceHandler(docs *TaxDocumentHandler, svc *services.TaxExpandedService) *TaxServiceHandler {
	return &TaxServiceHandler{TaxDocumentHandler: docs, svc: svc}
}

func optionalOwner(c *gin.Context) (*sharedDomain.ID, bool) {
	raw := strings.TrimSpace(c.Query("owner_id"))
	if raw == "" {
		return nil, true
	}
	id, err := sharedDomain.ParseID(raw)
	return &id, err == nil
}

func optionalYear(c *gin.Context) (*int, bool) {
	raw := strings.TrimSpace(c.Query("fiscal_year"))
	if raw == "" {
		return nil, true
	}
	y, err := strconv.Atoi(raw)
	if err != nil || y < 2000 || y > 2200 {
		return nil, false
	}
	return &y, true
}

// GetPrices godoc
// @Summary The expanded tax service's prices
// @Description Every service of the expanded tax service (history_reconstruction once per taxpayer, history_year per year of history, document_collection per visit, certificate per certificate, representation per case) with the agency's default price in minor units (zero until set). Requires tax:view.
// @Tags Tax Files
// @Success 200 {array} services.TaxServiceResponse
// @Security BearerAuth
// @Router /api/v1/tax/service-prices [get]
func (h *TaxServiceHandler) GetPrices(c *gin.Context) {
	_, tenantID, ok := h.userAndTenant(c)
	if !ok {
		return
	}
	res, err := h.svc.Prices(c.Request.Context(), tenantID)
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "ok", res)
}

// PutPrices godoc
// @Summary Set the expanded tax service's prices
// @Description The agency's default prices (prices: service and amount in minor units, zero or more). They prefill what an owner signs for; an owner is charged only the price they signed. Error codes tax.service.unknown, tax.service.invalid (422). Requires tax:manage.
// @Tags Tax Files
// @Param body body services.SetPricesRequest true "Prices"
// @Success 200 {array} services.TaxServiceResponse
// @Security BearerAuth
// @Router /api/v1/tax/service-prices [put]
func (h *TaxServiceHandler) PutPrices(c *gin.Context) {
	userID, tenantID, ok := h.userAndTenant(c)
	if !ok {
		return
	}
	var req services.SetPricesRequest
	if !h.bind(c, &req) {
		return
	}
	res, err := h.svc.SetPrices(c.Request.Context(), tenantID, req, userID)
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "ok", res)
}

// GetOwnerServices godoc
// @Summary The services an owner signed for
// @Description Every service with signed (the owner signed for it, at amount, on signed_on) or the agency's price. Requires tax:view.
// @Tags Tax Files
// @Param owner_id query string true "Owner ID"
// @Success 200 {object} services.OwnerServicesResponse
// @Security BearerAuth
// @Router /api/v1/tax/owner-services [get]
func (h *TaxServiceHandler) GetOwnerServices(c *gin.Context) {
	_, tenantID, ok := h.userAndTenant(c)
	if !ok {
		return
	}
	owner, ok := optionalOwner(c)
	if !ok || owner == nil {
		h.badRequest(c, "tax.invalid_request", nil)
		return
	}
	res, err := h.svc.OwnerServices(c.Request.Context(), tenantID, *owner)
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "ok", res)
}

// PutOwnerServices godoc
// @Summary Record the services an owner signed for
// @Description Replaces what the owner signed for (with the tax engagement or an amendment): services with their price, signed_on required when any. An empty list: none. Work done from signed_on is charged at these prices. Requires tax:manage.
// @Tags Tax Files
// @Param body body services.SetOwnerServicesRequest true "Services"
// @Success 200 {object} services.OwnerServicesResponse
// @Security BearerAuth
// @Router /api/v1/tax/owner-services [put]
func (h *TaxServiceHandler) PutOwnerServices(c *gin.Context) {
	userID, tenantID, ok := h.userAndTenant(c)
	if !ok {
		return
	}
	var req services.SetOwnerServicesRequest
	if !h.bind(c, &req) {
		return
	}
	res, err := h.svc.SetOwnerServices(c.Request.Context(), tenantID, req, userID)
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "ok", res)
}

// ListWork godoc
// @Summary Work of the expanded tax service
// @Description The work done, of owner_id and fiscal_year when given, newest first: service, quantity, unit_amount and amount (what the owner pays, zero when they did not sign for the service), charged (on the owner's account). Requires tax:view.
// @Tags Tax Files
// @Param owner_id query string false "Owner ID"
// @Param fiscal_year query int false "Fiscal year"
// @Success 200 {array} services.TaxServiceItemResponse
// @Security BearerAuth
// @Router /api/v1/tax/service-items [get]
func (h *TaxServiceHandler) ListWork(c *gin.Context) {
	_, tenantID, ok := h.userAndTenant(c)
	if !ok {
		return
	}
	owner, ook := optionalOwner(c)
	year, yok := optionalYear(c)
	if !ook || !yok {
		h.badRequest(c, "tax.invalid_request", nil)
		return
	}
	res, err := h.svc.Work(c.Request.Context(), tenantID, owner, year)
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "ok", res)
}

// RecordWork godoc
// @Summary Record work of the expanded tax service
// @Description Work done for an owner (history_reconstruction, history_year with quantity the years, representation; certificates and visits are recorded on their own): charged to the owner, on the next owner statement, when they signed for the service. Error codes tax.service.unknown, tax.service.invalid (422). Requires tax:manage.
// @Tags Tax Files
// @Param body body services.RecordWorkRequest true "Work"
// @Success 201 {object} services.TaxServiceItemResponse
// @Security BearerAuth
// @Router /api/v1/tax/service-items [post]
func (h *TaxServiceHandler) RecordWork(c *gin.Context) {
	userID, tenantID, ok := h.userAndTenant(c)
	if !ok {
		return
	}
	var req services.RecordWorkRequest
	if !h.bind(c, &req) {
		return
	}
	res, _, err := h.svc.RecordWork(c.Request.Context(), tenantID, req, &userID)
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusCreated, "ok", res)
}

// DeleteWork godoc
// @Summary Remove work recorded by mistake
// @Description Only while it is not charged. Error codes tax.service.item_not_found (404), tax.service.item_charged (409). Requires tax:manage.
// @Tags Tax Files
// @Param id path string true "Work ID"
// @Success 200 {object} presentation.APIResponse
// @Security BearerAuth
// @Router /api/v1/tax/service-items/{id} [delete]
func (h *TaxServiceHandler) DeleteWork(c *gin.Context) {
	_, tenantID, ok := h.userAndTenant(c)
	if !ok {
		return
	}
	id, ok := h.idParam(c, "id")
	if !ok {
		return
	}
	if err := h.svc.DeleteWork(c.Request.Context(), tenantID, id); err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "ok", gin.H{"id": id.String(), "deleted": true})
}

// GetReport godoc
// @Summary The expanded tax service's report
// @Description Per owner for fiscal_year (default: the latest year up to this one with tax files): the work done per service, the fees charged, the time spent on tax tasks and the fee per hour; tasks naming no owner (a visit for many) in a row of their own. Requires tax:view.
// @Tags Tax Files
// @Param fiscal_year query int false "Fiscal year"
// @Success 200 {object} services.TaxServiceReport
// @Security BearerAuth
// @Router /api/v1/tax/service-report [get]
func (h *TaxServiceHandler) GetReport(c *gin.Context) {
	_, tenantID, ok := h.userAndTenant(c)
	if !ok {
		return
	}
	year, yok := yearQuery(c, "fiscal_year")
	if !yok {
		h.badRequest(c, "tax.invalid_fiscal_year", nil)
		return
	}
	if year == 0 {
		year = time.Now().UTC().Year()
		if h.years != nil {
			y, err := h.years(c.Request.Context(), tenantID)
			if err != nil {
				h.fail(c, err)
				return
			}
			year = y
		}
	}
	res, err := h.svc.Report(c.Request.Context(), tenantID, year)
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "ok", res)
}

// RecordOfficeVisit godoc
// @Summary Mark a visit to the tax office done
// @Description Records the visit to accounting_post on visited_on (default today) as work of the expanded service for each taxpayer on the post's visit sheet, once per owner, post and day. Requires tax:manage.
// @Tags Tax Files
// @Param body body services.RecordOfficeVisitRequest true "Visit"
// @Success 201 {object} services.RecordOfficeVisitResponse
// @Security BearerAuth
// @Router /api/v1/tax/office-visits [post]
func (h *TaxServiceHandler) RecordOfficeVisit(c *gin.Context) {
	userID, tenantID, ok := h.userAndTenant(c)
	if !ok {
		return
	}
	var req services.RecordOfficeVisitRequest
	if !h.bind(c, &req) {
		return
	}
	res, err := h.docs.RecordOfficeVisit(c.Request.Context(), tenantID, req, userID)
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusCreated, "ok", res)
}
