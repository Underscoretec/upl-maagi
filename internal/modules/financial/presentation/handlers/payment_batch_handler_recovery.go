package handlers

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"

	"maagi/internal/modules/financial/application/services"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// RecoveryPlanServiceInterface sets up and decides owner recovery plans.
type RecoveryPlanServiceInterface interface {
	Create(ctx context.Context, in services.CreateRecoveryPlanInput, tenantID, actorID sharedDomain.ID) (*services.RecoveryPlan, error)
	Act(ctx context.Context, tenantID, id sharedDomain.ID, action, reason string, actorID sharedDomain.ID) (*services.RecoveryPlan, error)
	Get(ctx context.Context, tenantID, id sharedDomain.ID) (*services.RecoveryPlan, error)
	List(ctx context.Context, tenantID sharedDomain.ID, ownerID *sharedDomain.ID) ([]services.RecoveryPlan, error)
}

// WithRecoveryPlans wires owner recovery plans (the routes answer 503 while unwired).
func (h *PaymentBatchHandler) WithRecoveryPlans(s RecoveryPlanServiceInterface) *PaymentBatchHandler {
	h.recovery = s
	return h
}

// WithPermissionChecker wires the grant check used for agency-owner decisions.
func (h *PaymentBatchHandler) WithPermissionChecker(f func(c *gin.Context, resource, action string) (bool, error)) *PaymentBatchHandler {
	h.hasPermission = f
	return h
}

type recoveryPlanInstalmentDTO struct {
	DueOn  string `json:"due_on" binding:"required"` // YYYY-MM-DD
	Amount int64  `json:"amount" binding:"required"` // minor units
}

type createRecoveryPlanDTO struct {
	OwnerID      string                      `json:"owner_id" binding:"required"`
	AgreementRef string                      `json:"agreement_ref"`
	Notes        string                      `json:"notes"`
	Instalments  []recoveryPlanInstalmentDTO `json:"instalments" binding:"required"`
}

type recoveryPlanActionDTO struct {
	Action string `json:"action" binding:"required"`
	Reason string `json:"reason"`
}

func (h *PaymentBatchHandler) recoveryContext(c *gin.Context) (tenantID, actorID sharedDomain.ID, ok bool) {
	if h.recovery == nil {
		presentation.SendErrorResponse(c, http.StatusServiceUnavailable, "recovery_plans_unavailable", nil)
		return tenantID, actorID, false
	}
	return contextIDs(c)
}

func (h *PaymentBatchHandler) recoveryError(c *gin.Context, err error) {
	var de *sharedDomain.DomainError
	switch {
	case sharedDomain.IsNotFoundError(err):
		presentation.SendErrorResponseWithCode(c, http.StatusNotFound, "recovery_plan_not_found", "recovery plan not found", nil)
	case errors.As(err, &de):
		status := http.StatusConflict
		switch de.Type {
		case "recovery_plan_approver_required":
			status = http.StatusForbidden
		case "recovery_plan_instalments_invalid", "recovery_plan_instalment_in_past", "recovery_plan_instalments_order", "recovery_plan_action_invalid":
			status = http.StatusBadRequest
		}
		presentation.SendErrorResponseWithCode(c, status, de.Type, de.Message, nil)
	default:
		h.logger.Error("recovery plan request failed", sharedDomain.Field{Key: "error", Value: err.Error()})
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "recovery_plan_failed", nil)
	}
}

// ListRecoveryPlans godoc
// @Summary List owner recovery plans
// @Description Recovery plans, newest first, with their instalments and where each stands (due so far, still to come, next instalment). Status is requested, approved, completed (every instalment has fallen due), rejected or cancelled.
// @Tags PaymentBatch
// @Produce json
// @Param owner_id query string false "Only this owner's plans"
// @Success 200 {object} presentation.SuccessResponse{data=[]services.RecoveryPlan}
// @Security BearerAuth
// @Router /owner-recovery-plans [get]
func (h *PaymentBatchHandler) ListRecoveryPlans(c *gin.Context) {
	tenantID, _, ok := h.recoveryContext(c)
	if !ok {
		return
	}
	var ownerID *sharedDomain.ID
	if raw := c.Query("owner_id"); raw != "" {
		id, err := sharedDomain.ParseID(raw)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "invalid_owner_id", err)
			return
		}
		ownerID = &id
	}
	plans, err := h.recovery.List(c.Request.Context(), tenantID, ownerID)
	if err != nil {
		h.recoveryError(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "", plans)
}

// GetRecoveryPlan godoc
// @Summary Get an owner recovery plan
// @Tags PaymentBatch
// @Produce json
// @Param id path string true "Plan ID"
// @Success 200 {object} presentation.SuccessResponse{data=services.RecoveryPlan}
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /owner-recovery-plans/{id} [get]
func (h *PaymentBatchHandler) GetRecoveryPlan(c *gin.Context) {
	tenantID, _, ok := h.recoveryContext(c)
	if !ok {
		return
	}
	id, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "invalid_recovery_plan_id", err)
		return
	}
	plan, err := h.recovery.Get(c.Request.Context(), tenantID, id)
	if err != nil {
		h.recoveryError(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "", plan)
}

// CreateRecoveryPlan godoc
// @Summary Propose an owner recovery plan
// @Description For an owner who owes the agency: the instalments of the agreement (each due on a date, in minor units), adding up to at most what the owner owes. The plan waits for the agency owner. 409 recovery_plan_exists, recovery_plan_nothing_owed, recovery_plan_exceeds_debt.
// @Tags PaymentBatch
// @Accept json
// @Produce json
// @Param request body createRecoveryPlanDTO true "Plan"
// @Success 201 {object} presentation.SuccessResponse{data=services.RecoveryPlan}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 409 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /owner-recovery-plans [post]
func (h *PaymentBatchHandler) CreateRecoveryPlan(c *gin.Context) {
	tenantID, actorID, ok := h.recoveryContext(c)
	if !ok {
		return
	}
	var body createRecoveryPlanDTO
	if err := c.ShouldBindBodyWith(&body, binding.JSON); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "invalid_request", err)
		return
	}
	ownerID, err := sharedDomain.ParseID(body.OwnerID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "invalid_owner_id", err)
		return
	}
	in := services.CreateRecoveryPlanInput{OwnerID: ownerID, AgreementRef: body.AgreementRef, Notes: body.Notes}
	for _, inst := range body.Instalments {
		due, err := time.Parse("2006-01-02", inst.DueOn)
		if err != nil {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "recovery_plan_instalments_invalid", "due_on must be YYYY-MM-DD", nil)
			return
		}
		in.Instalments = append(in.Instalments, services.RecoveryPlanInstalment{DueOn: due, Amount: inst.Amount})
	}
	plan, err := h.recovery.Create(c.Request.Context(), in, tenantID, actorID)
	if err != nil {
		h.recoveryError(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusCreated, "", plan)
}

// PatchRecoveryPlan godoc
// @Summary Approve, reject or cancel an owner recovery plan
// @Description action approve or reject (the agency owner: financial:advance_approve), or cancel (a plan waiting for approval: whoever proposed it or the agency owner; an approved plan: the agency owner — the whole debt is then due). Approving is refused with 409 recovery_plan_exceeds_debt when the owner now owes less than the plan.
// @Tags PaymentBatch
// @Accept json
// @Produce json
// @Param id path string true "Plan ID"
// @Param request body recoveryPlanActionDTO true "Action"
// @Success 200 {object} presentation.SuccessResponse{data=services.RecoveryPlan}
// @Failure 403 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 409 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /owner-recovery-plans/{id} [patch]
func (h *PaymentBatchHandler) PatchRecoveryPlan(c *gin.Context) {
	tenantID, actorID, ok := h.recoveryContext(c)
	if !ok {
		return
	}
	id, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "invalid_recovery_plan_id", err)
		return
	}
	var body recoveryPlanActionDTO
	if err := c.ShouldBindBodyWith(&body, binding.JSON); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "invalid_request", err)
		return
	}
	ctx := c.Request.Context()
	if h.hasPermission != nil {
		if ok, permErr := h.hasPermission(c, "financial", "advance_approve"); permErr == nil {
			ctx = services.WithAdvanceApprover(ctx, ok)
		}
	}
	plan, err := h.recovery.Act(ctx, tenantID, id, body.Action, body.Reason, actorID)
	if err != nil {
		h.recoveryError(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "", plan)
}
