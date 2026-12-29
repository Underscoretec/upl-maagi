package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"maagi/internal/modules/tax/application/services"
	"maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// OwnerTaxPortalHandler serves the owner portal's tax files and verified receipt files (property tax redesign P0.4d,
// R6) under /api/v1/owners/me/tax. The owner is resolved from the authenticated portal user, never from the request;
// there is no tax permission, only the owner's own data. Errors carry a stable code; the frontend localizes.
type OwnerTaxPortalHandler struct {
	service *services.OwnerTaxPortalService
	owner   OwnerResolver
}

// NewOwnerTaxPortalHandler creates the handler. owner may be nil, which makes both endpoints answer 403.
func NewOwnerTaxPortalHandler(service *services.OwnerTaxPortalService, owner OwnerResolver) *OwnerTaxPortalHandler {
	return &OwnerTaxPortalHandler{service: service, owner: owner}
}

func (h *OwnerTaxPortalHandler) fail(c *gin.Context, err error) {
	var fe *domain.FiscalError
	if errors.As(err, &fe) {
		status := http.StatusBadRequest
		switch fe.Code {
		case domain.ErrCodeReceiptNotFound:
			status = http.StatusNotFound
		case domain.ErrCodeOwnerPortalOwnerNotResolved:
			status = http.StatusForbidden
		}
		presentation.SendErrorResponseWithCode(c, status, fe.Code, fe.Code, err)
		return
	}
	presentation.SendErrorResponseWithCode(c, http.StatusInternalServerError, "tax.internal_error", "tax.internal_error", err)
}

// resolveOwner reads the tenant and user from the request context and maps the user to their owner profile.
func (h *OwnerTaxPortalHandler) resolveOwner(c *gin.Context) (tenantID, ownerID sharedDomain.ID, ok bool) {
	user, _ := c.Get("user_id")
	tenant, _ := c.Get("tenant_id")
	us, _ := user.(string)
	ts, _ := tenant.(string)
	userID, uerr := sharedDomain.ParseID(us)
	tenantID, terr := sharedDomain.ParseID(ts)
	if uerr != nil || terr != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusUnauthorized, "auth.unauthorized", "auth.unauthorized", errors.New("user or tenant missing"))
		return tenantID, ownerID, false
	}
	if h.owner == nil {
		h.fail(c, domain.NewFiscalError(domain.ErrCodeOwnerPortalOwnerNotResolved, "owner portal unavailable"))
		return tenantID, ownerID, false
	}
	owner, err := h.owner(c.Request.Context(), tenantID, userID)
	if err != nil || owner.IsEmpty() {
		h.fail(c, domain.NewFiscalError(domain.ErrCodeOwnerPortalOwnerNotResolved, "no owner profile for this user"))
		return tenantID, ownerID, false
	}
	return tenantID, owner, true
}

// ListMyFiles godoc
// @Summary My tax files (owner portal)
// @Description The tax files of the authenticated owner, one per property and fiscal year, newest year first; fiscal_year (query) keeps one year. Each carries the assessed amount, what is paid by source (from_reserve: the agency paid from the owner's tax reserve; by_owner; renter_withholding; statement: the DGI account statement or opening position), what remains, the next instalment due (next_due: due_date and amount, absent when nothing is left) and the payments with their receipt_status (missing, received, verified, statement). receipt_id is present only when the receipt is verified: it opens with GET /owners/me/tax/receipts/{id}/file. Amounts are minor units of currency. Reads only the authenticated owner's own tax files. Error codes tax.owner_portal.owner_not_resolved, tax.invalid_request.
// @Tags Owner Portal
// @Param fiscal_year query int false "Fiscal year"
// @Security BearerAuth
// @Router /api/v1/owners/me/tax/files [get]
func (h *OwnerTaxPortalHandler) ListMyFiles(c *gin.Context) {
	tenantID, ownerID, ok := h.resolveOwner(c)
	if !ok {
		return
	}
	var year *int
	if raw := c.Query("fiscal_year"); raw != "" {
		y, err := strconv.Atoi(raw)
		if err != nil || y < 2000 || y > 2200 {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "tax.invalid_request", "tax.invalid_request", errors.New("fiscal_year must be a year"))
			return
		}
		year = &y
	}
	files, err := h.service.ListFiles(c.Request.Context(), tenantID, ownerID, year)
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "ok", files)
}

// GetMyReceiptFile godoc
// @Summary Open a verified tax receipt (owner portal)
// @Description The link (presigned, as GET /files/{id}/url) to the file of a VERIFIED DGI receipt that covers one of the authenticated owner's payments: url, expires_in (seconds) and the receipt's number. Any other receipt (not verified, without a file, covering only other owners' payments, unknown) answers 404 tax.receipt.not_found. Error codes tax.owner_portal.owner_not_resolved, tax.receipt.not_found, tax.invalid_id.
// @Tags Owner Portal
// @Param id path string true "Receipt ID"
// @Security BearerAuth
// @Router /api/v1/owners/me/tax/receipts/{id}/file [get]
func (h *OwnerTaxPortalHandler) GetMyReceiptFile(c *gin.Context) {
	tenantID, ownerID, ok := h.resolveOwner(c)
	if !ok {
		return
	}
	id, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "tax.invalid_id", "tax.invalid_id", err)
		return
	}
	res, err := h.service.ReceiptFile(c.Request.Context(), tenantID, ownerID, id)
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "ok", res)
}
