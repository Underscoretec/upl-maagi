package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"maagi/internal/modules/rental/application/services"
	"maagi/internal/shared/presentation"
)

// GetMyAccountStatement handles GET /api/v1/renters/me/account-statement —
// the renter-portal self-service computed Renter Account Statement
// (build-order step 2). Self-scoped: resolves the caller's own renter profile
// from the JWT, same as the other /me endpoints. Optional query params:
// ?lease_id=, ?from=YYYY-MM-DD, ?to=YYYY-MM-DD.
func (h *RenterPortalHandler) GetMyAccountStatement(c *gin.Context) {
	if h.statementService == nil {
		presentation.SendErrorResponse(c, http.StatusServiceUnavailable, "Account statement service is not available", nil)
		return
	}

	renterID, tenantID, err := h.getRenterIDFromUserContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusNotFound, "No renter account linked to this user", nil)
		return
	}

	leaseID, from, to, err := parseStatementQuery(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid query parameters", err)
		return
	}

	view, err := h.statementService.GetStatement(services.WithLocale(c.Request.Context(), c.GetHeader("Accept-Language")), tenantID, renterID, leaseID, from, to)
	if err != nil {
		if errors.Is(err, services.ErrRenterHasNoActiveLease) {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "renter_has_no_active_lease", "The renter has no active lease", nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to compute account statement", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Account statement computed successfully", view)
}

// PreviewMyAccountStatement handles
// GET /api/v1/renters/me/account-statement/preview — the renter-portal
// self-service HTML preview of the Renter Account Statement, rendered
// WITHOUT persisting a Document/PDF or assigning a sequence number (same
// no-persist contract as the agency preview endpoint). Self-scoped: resolves
// the caller's own renter profile from the JWT. Optional query params:
// ?lease_id=, ?from=YYYY-MM-DD, ?to=YYYY-MM-DD.
func (h *RenterPortalHandler) PreviewMyAccountStatement(c *gin.Context) {
	if h.documentService == nil {
		presentation.SendErrorResponse(c, http.StatusServiceUnavailable, "Document generation service is not available", nil)
		return
	}

	renterID, tenantID, err := h.getRenterIDFromUserContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusNotFound, "No renter account linked to this user", nil)
		return
	}

	userID, err := getUserIDFromContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not found", nil)
		return
	}

	data, err := buildAccountStatementPreviewData(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid query parameters", err)
		return
	}

	html, err := renderAccountStatementPreviewHTML(c, h.documentService, tenantID, renterID, userID, data)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to render account statement preview", err)
		return
	}

	c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(html))
}
