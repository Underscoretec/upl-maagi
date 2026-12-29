package handlers

// Phase 9 — Owner statement review/finalize lifecycle HTTP handlers.
// All handlers live in the same package as OwnerFinancialHandler so they can
// share getIDFromContext and the statementService reference.

import (
	"net/http"

	"github.com/gin-gonic/gin"

	ownerServices "maagi/internal/modules/owner/application/services"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// OwnerStatementReviewHandler handles the Phase 9 lifecycle endpoints.
type OwnerStatementReviewHandler struct {
	statementService *ownerServices.OwnerStatementService
}

// NewOwnerStatementReviewHandler constructs the handler.
func NewOwnerStatementReviewHandler(
	statementService *ownerServices.OwnerStatementService,
) *OwnerStatementReviewHandler {
	return &OwnerStatementReviewHandler{statementService: statementService}
}

// ========== helper ==========

func (h *OwnerStatementReviewHandler) parseOwnerAndStatement(c *gin.Context) (ownerID, statementID sharedDomain.ID, tenantID sharedDomain.ID, actorID sharedDomain.ID, ok bool) {
	ownerID, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid owner ID", nil)
		return
	}

	statementID, err = sharedDomain.ParseID(c.Param("statement_id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid statement ID", nil)
		return
	}

	tenantID, err = getIDFromContext(c, "tenant_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	actorID, err = getIDFromContext(c, "user_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	ok = true
	return
}

// handleDomainError maps domain errors to appropriate HTTP status codes.
func (h *OwnerStatementReviewHandler) handleDomainError(c *gin.Context, err error, fallbackMsg string) {
	if domainErr, ok := err.(*sharedDomain.DomainError); ok {
		switch domainErr.Type {
		case "not_found", "owner_statement_not_found":
			presentation.SendErrorResponseWithCode(c, http.StatusNotFound, string(domainErr.Type), domainErr.Message, nil)
		case "invalid_statement_transition", "invalid_statement_reopen":
			presentation.SendErrorResponseWithCode(c, http.StatusConflict, string(domainErr.Type), domainErr.Message, nil)
		default:
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, string(domainErr.Type), domainErr.Message, nil)
		}
		return
	}
	presentation.SendErrorResponse(c, http.StatusInternalServerError, fallbackMsg, err)
}

// ensureStatementOwner answers 404/403 and returns false when the statement
// is missing or belongs to another owner. Every action calls it BEFORE the
// service changes anything, so a wrong owner id never leaves a saved change
// behind a 403.
func (h *OwnerStatementReviewHandler) ensureStatementOwner(c *gin.Context, ownerID, statementID, tenantID sharedDomain.ID) bool {
	actual, err := h.statementService.StatementOwnerID(c.Request.Context(), statementID, tenantID)
	if err != nil {
		h.handleDomainError(c, err, "Failed to load statement")
		return false
	}
	if actual != ownerID {
		presentation.SendErrorResponse(c, http.StatusForbidden, "Statement does not belong to the specified owner", nil)
		return false
	}
	return true
}

// ========== handlers ==========

// OpenForReview transitions a draft statement to pending_review.
//
// @Summary      Open statement for review
// @Tags         owner-statements
// @Produce      json
// @Param        id            path  string  true  "Owner ID"
// @Param        statement_id  path  string  true  "Statement ID"
// @Success      200  {object}  presentation.Response
// @Failure      400,401,404,409  {object}  presentation.APIErrorResponse
// @Router       /api/v1/owners/{id}/statements/{statement_id}/open-review [post]
func (h *OwnerStatementReviewHandler) OpenForReview(c *gin.Context) {
	ownerID, statementID, tenantID, actorID, ok := h.parseOwnerAndStatement(c)
	if !ok {
		return
	}

	if !h.ensureStatementOwner(c, ownerID, statementID, tenantID) {
		return
	}

	statement, err := h.statementService.OpenForReview(c.Request.Context(), statementID, tenantID, actorID)
	if err != nil {
		h.handleDomainError(c, err, "Failed to open statement for review")
		return
	}

	if statement.OwnerID != ownerID {
		presentation.SendErrorResponse(c, http.StatusForbidden, "Statement does not belong to the specified owner", nil)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Statement opened for review", statement)
}

// RefreshFromLedger refreshes the statement's expense totals from the ledger.
//
// @Summary      Refresh statement from ledger
// @Tags         owner-statements
// @Produce      json
// @Param        id            path  string  true  "Owner ID"
// @Param        statement_id  path  string  true  "Statement ID"
// @Success      200  {object}  presentation.Response
// @Failure      400,401,404,409  {object}  presentation.APIErrorResponse
// @Router       /api/v1/owners/{id}/statements/{statement_id}/refresh [post]
func (h *OwnerStatementReviewHandler) RefreshFromLedger(c *gin.Context) {
	ownerID, statementID, tenantID, actorID, ok := h.parseOwnerAndStatement(c)
	if !ok {
		return
	}

	if !h.ensureStatementOwner(c, ownerID, statementID, tenantID) {
		return
	}

	statement, err := h.statementService.RefreshFromLedger(c.Request.Context(), statementID, tenantID, actorID)
	if err != nil {
		h.handleDomainError(c, err, "Failed to refresh statement from ledger")
		return
	}

	if statement.OwnerID != ownerID {
		presentation.SendErrorResponse(c, http.StatusForbidden, "Statement does not belong to the specified owner", nil)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Statement refreshed from ledger", statement)
}

// DeferLineItem defers a ledger entry to the next statement period.
//
// @Summary      Defer a line item
// @Tags         owner-statements
// @Accept       json
// @Produce      json
// @Param        id            path  string  true  "Owner ID"
// @Param        statement_id  path  string  true  "Statement ID"
// @Param        body          body  ownerServices.DeferLineItemRequest  true  "Defer request"
// @Success      200  {object}  presentation.Response
// @Failure      400,401,404,409  {object}  presentation.APIErrorResponse
// @Router       /api/v1/owners/{id}/statements/{statement_id}/defer-line [post]
func (h *OwnerStatementReviewHandler) DeferLineItem(c *gin.Context) {
	ownerID, statementID, tenantID, actorID, ok := h.parseOwnerAndStatement(c)
	if !ok {
		return
	}

	var req ownerServices.DeferLineItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	if req.LedgerEntryID.IsEmpty() {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "ledger_entry_id is required", nil)
		return
	}

	if !h.ensureStatementOwner(c, ownerID, statementID, tenantID) {
		return
	}

	statement, err := h.statementService.DeferLineItem(c.Request.Context(), statementID, req, tenantID, actorID)
	if err != nil {
		h.handleDomainError(c, err, "Failed to defer line item")
		return
	}

	if statement.OwnerID != ownerID {
		presentation.SendErrorResponse(c, http.StatusForbidden, "Statement does not belong to the specified owner", nil)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Line item deferred", statement)
}

// AnnotateLineItem attaches an admin note to a ledger entry.
//
// @Summary      Annotate a line item
// @Tags         owner-statements
// @Accept       json
// @Produce      json
// @Param        id            path  string  true  "Owner ID"
// @Param        statement_id  path  string  true  "Statement ID"
// @Param        body          body  ownerServices.AnnotateLineItemRequest  true  "Annotate request"
// @Success      200  {object}  presentation.Response
// @Failure      400,401,404,409  {object}  presentation.APIErrorResponse
// @Router       /api/v1/owners/{id}/statements/{statement_id}/annotate-line [post]
func (h *OwnerStatementReviewHandler) AnnotateLineItem(c *gin.Context) {
	ownerID, statementID, tenantID, actorID, ok := h.parseOwnerAndStatement(c)
	if !ok {
		return
	}

	var req ownerServices.AnnotateLineItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	if req.LedgerEntryID.IsEmpty() {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "ledger_entry_id is required", nil)
		return
	}

	if !h.ensureStatementOwner(c, ownerID, statementID, tenantID) {
		return
	}

	statement, err := h.statementService.AnnotateLineItem(c.Request.Context(), statementID, req, tenantID, actorID)
	if err != nil {
		h.handleDomainError(c, err, "Failed to annotate line item")
		return
	}

	if statement.OwnerID != ownerID {
		presentation.SendErrorResponse(c, http.StatusForbidden, "Statement does not belong to the specified owner", nil)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Line item annotated", statement)
}

// Finalize transitions a statement from pending_review to finalized.
//
// @Summary      Finalize a statement
// @Tags         owner-statements
// @Produce      json
// @Param        id            path  string  true  "Owner ID"
// @Param        statement_id  path  string  true  "Statement ID"
// @Success      200  {object}  presentation.Response
// @Failure      400,401,404,409  {object}  presentation.APIErrorResponse
// @Router       /api/v1/owners/{id}/statements/{statement_id}/finalize [post]
func (h *OwnerStatementReviewHandler) Finalize(c *gin.Context) {
	ownerID, statementID, tenantID, actorID, ok := h.parseOwnerAndStatement(c)
	if !ok {
		return
	}

	if !h.ensureStatementOwner(c, ownerID, statementID, tenantID) {
		return
	}

	statement, err := h.statementService.FinalizeStatement(c.Request.Context(), statementID, tenantID, actorID)
	if err != nil {
		h.handleDomainError(c, err, "Failed to finalize statement")
		return
	}

	if statement.OwnerID != ownerID {
		presentation.SendErrorResponse(c, http.StatusForbidden, "Statement does not belong to the specified owner", nil)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Statement finalized", statement)
}

// MarkSent marks a finalized statement as sent.
//
// @Summary      Mark statement as sent
// @Tags         owner-statements
// @Produce      json
// @Param        id            path  string  true  "Owner ID"
// @Param        statement_id  path  string  true  "Statement ID"
// @Success      200  {object}  presentation.Response
// @Failure      400,401,404,409  {object}  presentation.APIErrorResponse
// @Router       /api/v1/owners/{id}/statements/{statement_id}/mark-sent [post]
func (h *OwnerStatementReviewHandler) MarkSent(c *gin.Context) {
	ownerID, statementID, tenantID, actorID, ok := h.parseOwnerAndStatement(c)
	if !ok {
		return
	}

	if !h.ensureStatementOwner(c, ownerID, statementID, tenantID) {
		return
	}

	statement, err := h.statementService.MarkStatementSent(c.Request.Context(), statementID, tenantID, actorID)
	if err != nil {
		h.handleDomainError(c, err, "Failed to mark statement as sent")
		return
	}

	if statement.OwnerID != ownerID {
		presentation.SendErrorResponse(c, http.StatusForbidden, "Statement does not belong to the specified owner", nil)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Statement marked as sent", statement)
}

// Discard transitions a draft or pending_review statement to discarded.
//
// @Summary      Discard a statement
// @Tags         owner-statements
// @Accept       json
// @Produce      json
// @Param        id            path  string  true  "Owner ID"
// @Param        statement_id  path  string  true  "Statement ID"
// @Param        body          body  ownerServices.DiscardRequest  true  "Discard request"
// @Success      200  {object}  presentation.Response
// @Failure      400,401,404,409  {object}  presentation.APIErrorResponse
// @Router       /api/v1/owners/{id}/statements/{statement_id}/discard [post]
func (h *OwnerStatementReviewHandler) Discard(c *gin.Context) {
	ownerID, statementID, tenantID, actorID, ok := h.parseOwnerAndStatement(c)
	if !ok {
		return
	}

	var req ownerServices.DiscardRequest
	// Reason is optional at the HTTP layer; the domain enforces it only when meaningful.
	_ = c.ShouldBindJSON(&req)

	if !h.ensureStatementOwner(c, ownerID, statementID, tenantID) {
		return
	}

	statement, err := h.statementService.DiscardStatement(c.Request.Context(), statementID, req, tenantID, actorID)
	if err != nil {
		h.handleDomainError(c, err, "Failed to discard statement")
		return
	}

	if statement.OwnerID != ownerID {
		presentation.SendErrorResponse(c, http.StatusForbidden, "Statement does not belong to the specified owner", nil)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Statement discarded", statement)
}

// Reopen transitions a sent statement back to pending_review.
//
// @Summary      Reopen a sent statement
// @Tags         owner-statements
// @Accept       json
// @Produce      json
// @Param        id            path  string  true  "Owner ID"
// @Param        statement_id  path  string  true  "Statement ID"
// @Param        body          body  ownerServices.ReopenRequest  true  "Reopen request"
// @Success      200  {object}  presentation.Response
// @Failure      400,401,404,409  {object}  presentation.APIErrorResponse
// @Router       /api/v1/owners/{id}/statements/{statement_id}/reopen [post]
func (h *OwnerStatementReviewHandler) Reopen(c *gin.Context) {
	ownerID, statementID, tenantID, actorID, ok := h.parseOwnerAndStatement(c)
	if !ok {
		return
	}

	var req ownerServices.ReopenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	if req.Reason == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "reason is required when reopening a statement", nil)
		return
	}

	if !h.ensureStatementOwner(c, ownerID, statementID, tenantID) {
		return
	}

	statement, err := h.statementService.ReopenStatement(c.Request.Context(), statementID, req, tenantID, actorID)
	if err != nil {
		h.handleDomainError(c, err, "Failed to reopen statement")
		return
	}

	if statement.OwnerID != ownerID {
		presentation.SendErrorResponse(c, http.StatusForbidden, "Statement does not belong to the specified owner", nil)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Statement reopened", statement)
}
