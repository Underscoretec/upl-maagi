package handlers

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"maagi/internal/modules/financial/application/services"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// OwnerFundsServiceInterface is the read side behind the Payment Center Funds tab.
type OwnerFundsServiceInterface interface {
	List(ctx context.Context, tenantID sharedDomain.ID, asOf *time.Time) (*services.OwnerFundsList, error)
	Sheet(ctx context.Context, tenantID, ownerID sharedDomain.ID, asOf *time.Time) (*services.OwnerFundsSheet, error)
}

// WithOwnerFundsService wires the owner funds read model (nil-safe: the routes
// answer 503 while it is unwired). Returns the receiver for chaining.
func (h *AccountHandler) WithOwnerFundsService(s OwnerFundsServiceInterface) *AccountHandler {
	h.ownerFunds = s
	return h
}

// parseAsOf reads the optional ?as_of=YYYY-MM-DD query parameter.
func parseAsOf(c *gin.Context) (*time.Time, bool) {
	raw := c.Query("as_of")
	if raw == "" {
		return nil, true
	}
	t, err := time.Parse("2006-01-02", raw)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "invalid_as_of", err)
		return nil, false
	}
	return &t, true
}

// ListOwnerFunds godoc
// @Summary List owner funds before disbursement
// @Description Per owner: brought forward, collected, deductions, balance, disbursements in progress, renter payments not yet cleared, and the amount available to disburse, with totals.
// @Tags accounts
// @Produce json
// @Param as_of query string false "As-of date (YYYY-MM-DD), default today"
// @Success 200 {object} services.OwnerFundsList
// @Router /accounts/owners/funds [get]
func (h *AccountHandler) ListOwnerFunds(c *gin.Context) {
	_, tenantID, err := h.extractContext(c)
	if err != nil {
		return
	}
	if h.ownerFunds == nil {
		presentation.SendErrorResponse(c, http.StatusServiceUnavailable, "owner_funds_unavailable", nil)
		return
	}
	asOf, ok := parseAsOf(c)
	if !ok {
		return
	}
	list, err := h.ownerFunds.List(c.Request.Context(), tenantID, asOf)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "owner_funds_failed", err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Owner funds retrieved", list)
}

// GetOwnerFunds godoc
// @Summary Owner funds sheet
// @Description The owner's funds sheet: summary, every movement in the period with the renter payment behind each collection, disbursements in progress and renter payments not yet cleared.
// @Tags accounts
// @Produce json
// @Param owner_id path string true "Owner ID"
// @Param as_of query string false "As-of date (YYYY-MM-DD), default today"
// @Success 200 {object} services.OwnerFundsSheet
// @Failure 404 {object} map[string]interface{}
// @Router /accounts/owners/funds/{owner_id} [get]
func (h *AccountHandler) GetOwnerFunds(c *gin.Context) {
	_, tenantID, err := h.extractContext(c)
	if err != nil {
		return
	}
	if h.ownerFunds == nil {
		presentation.SendErrorResponse(c, http.StatusServiceUnavailable, "owner_funds_unavailable", nil)
		return
	}
	ownerID, err := sharedDomain.ParseID(c.Param("owner_id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "invalid_owner_id", err)
		return
	}
	asOf, ok := parseAsOf(c)
	if !ok {
		return
	}
	sheet, err := h.ownerFunds.Sheet(c.Request.Context(), tenantID, ownerID, asOf)
	if errors.Is(err, services.ErrOwnerFundsNotFound) {
		presentation.SendErrorResponse(c, http.StatusNotFound, "owner_account_not_found", err)
		return
	}
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "owner_funds_failed", err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Owner funds sheet retrieved", sheet)
}
