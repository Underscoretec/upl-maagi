package handlers

// AdminHandler provides platform-admin-only import administration endpoints.
// Currently exposes the tenant-wide pending-payment drain (Follow-Up #1 in
// docs/proposals/architecture/ledger/event-driven-ledger-followups.md), an
// emergency tool for posting payments left at ledger_status='pending' that
// the auto-post hook missed (failed rows, idempotent re-imports, etc.).
//
// All endpoints require system:admin permission — enforced by the route
// group middleware (SystemAdminOnlyMiddleware), not repeated in the handler.

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	importServices "maagi/internal/modules/import/application/services"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// AdminHandler holds the import admin service dependencies.
type AdminHandler struct {
	ledgerPostingService *importServices.LedgerPostingService
}

// NewAdminHandler creates a new AdminHandler.
func NewAdminHandler(ledgerPostingService *importServices.LedgerPostingService) *AdminHandler {
	return &AdminHandler{ledgerPostingService: ledgerPostingService}
}

// PostPendingPayments handles POST /api/v1/imports/post-pending-payments
//
//	@Summary		Drain all pending payments for a tenant
//	@Description	Sweeps every rent_payment for the tenant at ledger_status='pending' and runs the standard posting pipeline against each. Idempotent — already-posted rows are skipped. Platform admin only (gated by SystemAdminOnlyMiddleware). Emergency tool for orphans left behind by failed posts or idempotent re-imports.
//	@Tags			imports-admin
//	@Security		BearerAuth
//	@Produce		json
//	@Param			tenant_id	query		string	true	"Tenant UUID whose pending payments should be drained"
//	@Success		200			{object}	presentation.SuccessResponse
//	@Failure		400			{object}	presentation.APIErrorResponse
//	@Failure		401			{object}	presentation.APIErrorResponse
//	@Failure		403			{object}	presentation.APIErrorResponse
//	@Failure		500			{object}	presentation.APIErrorResponse
//	@Router			/imports/post-pending-payments [post]
func (h *AdminHandler) PostPendingPayments(c *gin.Context) {
	rawTenantID := c.Query("tenant_id")
	if rawTenantID == "" {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "missing_tenant_id",
			"tenant_id query parameter is required", nil)
		return
	}

	if _, err := uuid.Parse(rawTenantID); err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "invalid_tenant_id",
			"tenant_id must be a valid UUID", err)
		return
	}

	tenantID, err := sharedDomain.ParseID(rawTenantID)
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "invalid_tenant_id",
			"tenant_id must be a valid UUID", err)
		return
	}

	// Resolve the operator from auth context so the produced transactions
	// carry an audit trail back to whoever triggered the drain.
	userIDVal, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponseWithCode(c, http.StatusUnauthorized, "missing_user_context",
			"authenticated user context is required", nil)
		return
	}
	userIDStr, ok := userIDVal.(string)
	if !ok {
		presentation.SendErrorResponseWithCode(c, http.StatusInternalServerError, "invalid_user_context",
			"user_id in context is not a string", nil)
		return
	}
	userID, err := sharedDomain.ParseID(userIDStr)
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusInternalServerError, "invalid_user_id",
			"user_id in context is not a valid UUID", err)
		return
	}

	result, err := h.ledgerPostingService.PostPendingForTenant(c.Request.Context(), tenantID, userID)
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusInternalServerError, "post_pending_failed",
			"failed to drain pending payments", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK,
		"Pending payments drain completed", result)
}
