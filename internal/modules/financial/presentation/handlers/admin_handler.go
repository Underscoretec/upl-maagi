package handlers

// AdminHandler provides platform-admin-only financial administration endpoints.
// Phase 5: ledger rebuild from transactions (replay-transactions-to-ledger).
//
// All endpoints require system:admin permission — enforced by the route group
// middleware (SystemAdminOnlyMiddleware), not repeated inside the handler.

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	financialServices "maagi/internal/modules/financial/application/services"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// AdminHandler holds the financial admin service dependencies.
type AdminHandler struct {
	rebuildService        *financialServices.LedgerRebuildService
	ownerReconcileService *financialServices.OwnerBalanceReconciliationService
}

// NewAdminHandler creates a new AdminHandler.
func NewAdminHandler(
	rebuildService *financialServices.LedgerRebuildService,
	ownerReconcileService *financialServices.OwnerBalanceReconciliationService,
) *AdminHandler {
	return &AdminHandler{
		rebuildService:        rebuildService,
		ownerReconcileService: ownerReconcileService,
	}
}

// ReplayTransactionsToLedger handles POST /api/v1/outbox/replay-transactions-to-ledger
//
//	@Summary		Replay transactions to rebuild the ledger projection
//	@Description	Wipes projector-owned ledger entries for the given tenant and replays all transactions in occurred_at order. Platform admin only.
//	@Tags			outbox
//	@Security		BearerAuth
//	@Produce		json
//	@Param			tenant_id	query		string	true	"Tenant UUID to rebuild"
//	@Success		200			{object}	presentation.SuccessResponse
//	@Failure		400			{object}	presentation.APIErrorResponse
//	@Failure		401			{object}	presentation.APIErrorResponse
//	@Failure		403			{object}	presentation.APIErrorResponse
//	@Failure		500			{object}	presentation.APIErrorResponse
//	@Router			/outbox/replay-transactions-to-ledger [post]
func (h *AdminHandler) ReplayTransactionsToLedger(c *gin.Context) {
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

	result, err := h.rebuildService.RebuildForTenant(c.Request.Context(), tenantID)
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusInternalServerError, "rebuild_failed",
			"ledger rebuild failed", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Ledger rebuild completed successfully", result)
}

// ReconcileOwnerBalances handles POST /api/v1/outbox/reconcile-owner-balances
//
// One-time, operator-invoked remediation for the owner-balance
// non-accumulation defect (fixed in applyRentCollectionSplit): recomputes
// every owner account's financial.owner_accounts.balance in the given tenant
// as Σ(financial.ledger_entries) for that account, and persists it when it
// differs from the cached value. Does NOT touch ledger_entries — those were
// always correct. Idempotent: safe to re-run.
//
//	@Summary		Reconcile owner account balances against the ledger
//	@Description	Recomputes financial.owner_accounts.balance from financial.ledger_entries for every owner account in the given tenant, fixing the cache where it drifted. Platform admin only.
//	@Tags			outbox
//	@Security		BearerAuth
//	@Produce		json
//	@Param			tenant_id	query		string	true	"Tenant UUID to reconcile"
//	@Success		200			{object}	presentation.SuccessResponse
//	@Failure		400			{object}	presentation.APIErrorResponse
//	@Failure		401			{object}	presentation.APIErrorResponse
//	@Failure		403			{object}	presentation.APIErrorResponse
//	@Failure		500			{object}	presentation.APIErrorResponse
//	@Router			/outbox/reconcile-owner-balances [post]
func (h *AdminHandler) ReconcileOwnerBalances(c *gin.Context) {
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

	result, err := h.ownerReconcileService.ReconcileForTenant(c.Request.Context(), tenantID)
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusInternalServerError, "reconcile_failed",
			"owner balance reconciliation failed", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Owner balance reconciliation completed successfully", result)
}
