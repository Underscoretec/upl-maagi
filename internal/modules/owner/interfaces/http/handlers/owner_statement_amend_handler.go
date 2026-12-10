package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// statementRef reads the tenant, actor and statement of a statement route and
// checks the statement belongs to the owner in the path. On failure it has
// already answered.
func (h *OwnerFinancialHandler) statementRef(c *gin.Context) (tenantID, actorID, statementID sharedDomain.ID, ok bool) {
	ownerID, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_OWNER_ID", "Invalid owner ID", nil)
		return
	}
	statementID, err = sharedDomain.ParseID(c.Param("statement_id"))
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_STATEMENT_ID", "Invalid statement ID", nil)
		return
	}
	if tenantID, err = getIDFromContext(c, "tenant_id"); err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}
	if actorID, err = getIDFromContext(c, "user_id"); err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}
	statement, err := h.statementService.GetStatement(c.Request.Context(), statementID, tenantID)
	if err != nil || statement.OwnerID != ownerID {
		presentation.SendErrorResponseWithCode(c, http.StatusNotFound, "STATEMENT_NOT_FOUND", "Statement not found", nil)
		return
	}
	return tenantID, actorID, statementID, true
}

func sendStatementChangeError(c *gin.Context, err error) {
	var domainErr *sharedDomain.DomainError
	if errors.As(err, &domainErr) {
		status := http.StatusUnprocessableEntity
		if domainErr.Type == "statement_already_superseded" {
			status = http.StatusConflict
		}
		presentation.SendErrorResponseWithCode(c, status, domainErr.Type, domainErr.Message, nil)
		return
	}
	presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to change the statement", err)
}

// AmendStatement handles POST /owners/:id/statements/:statement_id/revisions {reason}:
// a sent statement is locked as the record of what the owner received and a
// corrected revision is created from the current ledger, waiting for review.
func (h *OwnerFinancialHandler) AmendStatement(c *gin.Context) {
	tenantID, actorID, statementID, ok := h.statementRef(c)
	if !ok {
		return
	}
	var req struct {
		Reason string `json:"reason"`
	}
	_ = c.ShouldBindJSON(&req)
	res, err := h.statementService.AmendStatement(c.Request.Context(), statementID, tenantID, actorID, req.Reason)
	if err != nil {
		sendStatementChangeError(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusCreated, "Corrected revision created", res)
}

// UpdateStatement handles PATCH /owners/:id/statements/:statement_id {action, reason}.
// Action "return_to_review" takes a finalized statement that is not sent yet
// back to review, to correct it before finalizing again.
func (h *OwnerFinancialHandler) UpdateStatement(c *gin.Context) {
	tenantID, actorID, statementID, ok := h.statementRef(c)
	if !ok {
		return
	}
	var req struct {
		Action string `json:"action"`
		Reason string `json:"reason"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.Action != "return_to_review" {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_ACTION", "action must be return_to_review", nil)
		return
	}
	statement, err := h.statementService.ReturnToReview(c.Request.Context(), statementID, tenantID, actorID, req.Reason)
	if err != nil {
		sendStatementChangeError(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Statement returned to review", statement)
}
