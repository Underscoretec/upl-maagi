package handlers

import (
	"context"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"maagi/internal/modules/financial/application/services"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// PaymentExceptionServiceInterface is the Payment Center's "Approvals and exceptions" queue.
type PaymentExceptionServiceInterface interface {
	List(ctx context.Context, tenantID sharedDomain.ID, filter services.PaymentExceptionFilter) (*services.PaymentExceptionList, error)
	Assign(ctx context.Context, tenantID, actorID sharedDomain.ID, key string, assigneeID *sharedDomain.ID) error
	Note(ctx context.Context, tenantID, actorID sharedDomain.ID, key, note string) error
	Resolve(ctx context.Context, tenantID, actorID sharedDomain.ID, key, resolution string) error
}

// WithPaymentExceptions wires the approvals and exceptions queue (nil-safe: its routes answer 503
// while unwired). Returns the receiver for chaining.
func (h *PaymentBatchHandler) WithPaymentExceptions(s PaymentExceptionServiceInterface) *PaymentBatchHandler {
	h.exceptions = s
	return h
}

func (h *PaymentBatchHandler) exceptionContext(c *gin.Context) (tenantID, actorID sharedDomain.ID, ok bool) {
	if h.exceptions == nil {
		presentation.SendErrorResponse(c, http.StatusServiceUnavailable, "payment_exceptions_unavailable", nil)
		return tenantID, actorID, false
	}
	userVal, hasUser := c.Get("user_id")
	tenantVal, hasTenant := c.Get("tenant_id")
	if !hasUser || !hasTenant {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "unauthorized", nil)
		return tenantID, actorID, false
	}
	var err error
	if actorID, err = parseContextID(userVal, "user_id"); err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "unauthorized", err)
		return tenantID, actorID, false
	}
	if tenantID, err = parseContextID(tenantVal, "tenant_id"); err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "unauthorized", err)
		return tenantID, actorID, false
	}
	return tenantID, actorID, true
}

// ListPaymentExceptions godoc
// @Summary Approvals and exceptions
// @Description Everything about paying out that needs a person, oldest first: advances waiting for approval, disbursements waiting for a signature, bank transfers with no bank details, payments failed in the last 60 days, owners whose money is not cleared yet, and owners who owe the agency. Each item has a key and who handles it; counts cover every kind whatever the filter.
// @Tags PaymentBatch
// @Produce json
// @Param assignee query string false "me: only the items assigned to the caller"
// @Param kind query string false "Only this kind"
// @Param group query string false "Only this group: approval, exception or monitoring"
// @Param state query string false "closed: the resolved and dismissed items instead of the open ones"
// @Success 200 {object} presentation.SuccessResponse{data=services.PaymentExceptionList}
// @Security BearerAuth
// @Router /payment-exceptions [get]
func (h *PaymentBatchHandler) ListPaymentExceptions(c *gin.Context) {
	tenantID, actorID, ok := h.exceptionContext(c)
	if !ok {
		return
	}
	filter := services.PaymentExceptionFilter{Kind: c.Query("kind"), Group: c.Query("group"), Closed: c.Query("state") == "closed"}
	if c.Query("assignee") == "me" {
		filter.AssigneeID = &actorID
	}
	list, err := h.exceptions.List(c.Request.Context(), tenantID, filter)
	if err != nil {
		h.logger.Error("list payment exceptions failed", sharedDomain.Field{Key: "error", Value: err.Error()})
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "payment_exceptions_failed", nil)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "", list)
}

type patchPaymentExceptionDTO struct {
	Action     string `json:"action" binding:"required"`
	AssigneeID string `json:"assignee_id"`
	Note       string `json:"note"`
}

// PatchPaymentException godoc
// @Summary Assign an approvals and exceptions item
// @Description {"action":"assign","assignee_id":"..."} gives the item to a team member (it then appears in their My Work); {"action":"unassign"} takes it back to the agency queue; {"action":"note","note":"..."} sets its note; {"action":"resolve"} or {"action":"dismiss"} closes it at its current amount (it opens again if the amount changes); {"action":"reopen"} opens it again.
// @Tags PaymentBatch
// @Accept json
// @Produce json
// @Param key path string true "Item key, <kind>:<entity_id>"
// @Param body body patchPaymentExceptionDTO true "action and assignee_id"
// @Success 204
// @Failure 400 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /payment-exceptions/{key} [patch]
func (h *PaymentBatchHandler) PatchPaymentException(c *gin.Context) {
	tenantID, actorID, ok := h.exceptionContext(c)
	if !ok {
		return
	}
	var body patchPaymentExceptionDTO
	if err := c.ShouldBindJSON(&body); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "invalid_request", err)
		return
	}
	ctx, key := c.Request.Context(), c.Param("key")
	var err error
	switch body.Action {
	case "assign":
		id, perr := sharedDomain.ParseID(body.AssigneeID)
		if perr != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "invalid_assignee_id", perr)
			return
		}
		err = h.exceptions.Assign(ctx, tenantID, actorID, key, &id)
	case "unassign":
		err = h.exceptions.Assign(ctx, tenantID, actorID, key, nil)
	case "note":
		err = h.exceptions.Note(ctx, tenantID, actorID, key, body.Note)
	case "resolve":
		err = h.exceptions.Resolve(ctx, tenantID, actorID, key, services.PaymentExceptionResolved)
	case "dismiss":
		err = h.exceptions.Resolve(ctx, tenantID, actorID, key, services.PaymentExceptionDismissed)
	case "reopen":
		err = h.exceptions.Resolve(ctx, tenantID, actorID, key, "")
	default:
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "invalid_action", "action must be assign, unassign, note, resolve, dismiss or reopen", nil)
		return
	}
	if err != nil {
		var de *sharedDomain.DomainError
		if errors.As(err, &de) {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, de.Type, de.Message, nil)
			return
		}
		h.logger.Error("assign payment exception failed", sharedDomain.Field{Key: "error", Value: err.Error()})
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "payment_exceptions_failed", nil)
		return
	}
	c.Status(http.StatusNoContent)
}
