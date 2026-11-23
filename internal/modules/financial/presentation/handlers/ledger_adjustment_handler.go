package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"

	"maagi/internal/modules/financial/application/services"
	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// LedgerAdjustmentHandler handles HTTP requests for the LedgerAdjustment resource.
//
// All endpoints use presentation.SendSuccessResponse / SendErrorResponse.
// No c.JSON calls.
type LedgerAdjustmentHandler struct {
	adjustmentService services.LedgerAdjustmentServiceInterface
	validator         *validator.Validate
}

// NewLedgerAdjustmentHandler creates a new LedgerAdjustmentHandler.
func NewLedgerAdjustmentHandler(svc services.LedgerAdjustmentServiceInterface) *LedgerAdjustmentHandler {
	return &LedgerAdjustmentHandler{
		adjustmentService: svc,
		validator:         validator.New(),
	}
}

// ---------------------------------------------------------------------------
// Request / Response DTOs
// ---------------------------------------------------------------------------

// CreateAdjustmentRequest is the request body for POST /ledger-adjustments.
type CreateAdjustmentRequest struct {
	TargetAccountID         string   `json:"target_account_id" binding:"required"`
	TargetAccountType       string   `json:"target_account_type" binding:"required,oneof=renter owner agency vendor"`
	CounterpartyAccountID   *string  `json:"counterparty_account_id,omitempty"`
	CounterpartyAccountType *string  `json:"counterparty_account_type,omitempty"`
	Amount                  MoneyReq `json:"amount" binding:"required"`
	EntryType               string   `json:"entry_type" binding:"required,oneof=charge payment credit debit refund write_off"`
	Description             string   `json:"description" binding:"required,min=20"`
	Reason                  string   `json:"reason" binding:"required,oneof=data_entry_error legal_settlement migration_correction bank_reconciliation other"`
	ReferencedEntryID       *string  `json:"referenced_entry_id,omitempty"`
}

// MoneyReq carries a monetary value in a request.
type MoneyReq struct {
	Amount   int64  `json:"amount" binding:"required,gt=0"` // minor units
	Currency string `json:"currency" binding:"required,len=3"`
}

// UpdateAdjustmentRequest is the request body for PATCH /ledger-adjustments/:id.
type UpdateAdjustmentRequest struct {
	Description *string  `json:"description,omitempty"`
	Amount      *MoneyReq `json:"amount,omitempty"`
}

// AttachDocumentRequest is the request body for POST /ledger-adjustments/:id/documents.
type AttachDocumentRequest struct {
	FileID string `json:"file_id" binding:"required"`
}

// RejectAdjustmentRequest is the request body for POST /ledger-adjustments/:id/reject.
type RejectAdjustmentRequest struct {
	Reason string `json:"reason" binding:"required,min=10"`
}

// adjustmentResponse is the standard response shape for a single adjustment.
func adjustmentResponse(adj *domain.LedgerAdjustment) gin.H {
	r := gin.H{
		"id":                    adj.ID.String(),
		"tenant_id":             adj.TenantID.String(),
		"target_account_id":     adj.TargetAccountID.String(),
		"target_account_type":   adj.TargetAccountType,
		"amount":                adj.Amount,
		"entry_type":            string(adj.EntryType),
		"description":           adj.Description,
		"reason":                string(adj.Reason),
		"status":                string(adj.Status),
		"created_by":            adj.CreatedBy.String(),
		"supporting_doc_count":  len(adj.SupportingDocumentIDs),
		"supporting_document_ids": adj.SupportingDocumentIDs,
		"created_at":            adj.CreatedAt,
		"updated_at":            adj.UpdatedAt,
	}
	if adj.CounterpartyAccountID != nil {
		r["counterparty_account_id"] = adj.CounterpartyAccountID.String()
	}
	if adj.CounterpartyAccountType != nil {
		r["counterparty_account_type"] = *adj.CounterpartyAccountType
	}
	if adj.ReferencedEntryID != nil {
		r["referenced_entry_id"] = adj.ReferencedEntryID.String()
	}
	if adj.ApprovedBy != nil {
		r["approved_by"] = adj.ApprovedBy.String()
		r["approved_at"] = adj.ApprovedAt
	}
	if adj.SecondApproverID != nil {
		r["second_approver_id"] = adj.SecondApproverID.String()
		r["second_approved_at"] = adj.SecondApprovedAt
	}
	if adj.RejectedBy != nil {
		r["rejected_by"] = adj.RejectedBy.String()
		r["rejected_at"] = adj.RejectedAt
		r["rejection_reason"] = adj.RejectionReason
	}
	if adj.PostedTransactionID != nil {
		r["posted_at"] = adj.PostedAt
		r["posted_transaction_id"] = adj.PostedTransactionID.String()
	}
	if adj.ReversedBy != nil {
		r["reversed_at"] = adj.ReversedAt
		r["reversed_by"] = adj.ReversedBy.String()
	}
	if adj.ReversesAdjustmentID != nil {
		r["reverses_adjustment_id"] = adj.ReversesAdjustmentID.String()
	}
	return r
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

func handleAdjustmentDomainError(c *gin.Context, err error) bool {
	if domErr, ok := err.(*sharedDomain.DomainError); ok {
		if domErr.Type == "ledger_adjustment_not_found" {
			presentation.SendErrorResponse(c, http.StatusNotFound, "Ledger adjustment not found", err)
			return true
		}
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, string(domErr.Type), domErr.Message, nil)
		return true
	}
	return false
}

func parseContextIDsAdj(c *gin.Context) (tenantID, userID sharedDomain.ID, ok bool) {
	return contextIDs(c)
}

func parseIDParam(c *gin.Context, param string) (sharedDomain.ID, bool) {
	raw := c.Param(param)
	id, err := sharedDomain.ParseID(raw)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid "+param+" format", err)
		return sharedDomain.ID{}, false
	}
	return id, true
}

// ---------------------------------------------------------------------------
// Handlers
// ---------------------------------------------------------------------------

// CreateLedgerAdjustment creates a new ledger adjustment in draft status.
// @Summary Create a ledger adjustment
// @Description Create a new ledger adjustment in draft state. Adjustments must be submitted, approved, and posted before they affect the ledger.
// @Tags LedgerAdjustments
// @Accept json
// @Produce json
// @Param adjustment body CreateAdjustmentRequest true "Adjustment data"
// @Success 201 {object} presentation.SuccessResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /ledger-adjustments [post]
func (h *LedgerAdjustmentHandler) CreateLedgerAdjustment(c *gin.Context) {
	var req CreateAdjustmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.ValidationErrorResponse(c, err.Error())
		return
	}

	tenantID, userID, ok := parseContextIDsAdj(c)
	if !ok {
		return
	}

	targetID, err := sharedDomain.ParseID(req.TargetAccountID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid target_account_id", err)
		return
	}

	svcReq := services.CreateLedgerAdjustmentRequest{
		TargetAccountID:   targetID,
		TargetAccountType: req.TargetAccountType,
		Amount:            sharedDomain.NewMoneyFromMinorUnits(req.Amount.Amount, req.Amount.Currency),
		EntryType:         req.EntryType,
		Description:       req.Description,
		Reason:            req.Reason,
	}

	if req.CounterpartyAccountID != nil {
		id, err := sharedDomain.ParseID(*req.CounterpartyAccountID)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid counterparty_account_id", err)
			return
		}
		svcReq.CounterpartyAccountID = &id
	}
	if req.CounterpartyAccountType != nil {
		t := *req.CounterpartyAccountType
		svcReq.CounterpartyAccountType = &t
	}
	if req.ReferencedEntryID != nil {
		id, err := sharedDomain.ParseID(*req.ReferencedEntryID)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid referenced_entry_id", err)
			return
		}
		svcReq.ReferencedEntryID = &id
	}

	adj, err := h.adjustmentService.Create(c.Request.Context(), svcReq, tenantID, userID)
	if err != nil {
		if handleAdjustmentDomainError(c, err) {
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to create ledger adjustment", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusCreated, "Ledger adjustment created", adjustmentResponse(adj))
}

// ListLedgerAdjustments lists adjustments with optional filters.
// @Summary List ledger adjustments
// @Tags LedgerAdjustments
// @Produce json
// @Param page query int false "Page number (default 1)"
// @Param limit query int false "Items per page (default 50)"
// @Param status query string false "Filter by status"
// @Param reason query string false "Filter by reason"
// @Success 200 {object} presentation.SuccessResponse
// @Security BearerAuth
// @Router /ledger-adjustments [get]
func (h *LedgerAdjustmentHandler) ListLedgerAdjustments(c *gin.Context) {
	tenantID, _, ok := parseContextIDsAdj(c)
	if !ok {
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))

	var filter domain.LedgerAdjustmentFilter

	if statusStr := c.Query("status"); statusStr != "" {
		s := domain.AdjustmentStatus(statusStr)
		filter.Status = &s
	}
	if reasonStr := c.Query("reason"); reasonStr != "" {
		r := domain.AdjustmentReason(reasonStr)
		filter.Reason = &r
	}
	if createdByStr := c.Query("created_by"); createdByStr != "" {
		id, err := sharedDomain.ParseID(createdByStr)
		if err == nil {
			filter.CreatedBy = &id
		}
	}

	adjs, total, err := h.adjustmentService.List(c.Request.Context(), tenantID, filter, page, limit)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to list ledger adjustments", err)
		return
	}

	items := make([]gin.H, 0, len(adjs))
	for _, a := range adjs {
		items = append(items, adjustmentResponse(a))
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Ledger adjustments retrieved", gin.H{
		"items": items,
		"total": total,
		"page":  page,
		"limit": limit,
	})
}

// GetLedgerAdjustment retrieves a single adjustment by ID.
// @Summary Get a ledger adjustment
// @Tags LedgerAdjustments
// @Produce json
// @Param id path string true "Adjustment ID"
// @Success 200 {object} presentation.SuccessResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /ledger-adjustments/{id} [get]
func (h *LedgerAdjustmentHandler) GetLedgerAdjustment(c *gin.Context) {
	tenantID, _, ok := parseContextIDsAdj(c)
	if !ok {
		return
	}

	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}

	adj, err := h.adjustmentService.GetByID(c.Request.Context(), id, tenantID)
	if err != nil {
		if handleAdjustmentDomainError(c, err) {
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get ledger adjustment", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Ledger adjustment retrieved", adjustmentResponse(adj))
}

// UpdateLedgerAdjustment updates a draft adjustment's description or amount.
// @Summary Update a draft ledger adjustment
// @Tags LedgerAdjustments
// @Accept json
// @Produce json
// @Param id path string true "Adjustment ID"
// @Param update body UpdateAdjustmentRequest true "Fields to update"
// @Success 200 {object} presentation.SuccessResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// PatchLedgerAdjustment is the canonical PATCH /ledger-adjustments/:id entrypoint
// (API item 6). The body's optional "action" selects an approval-workflow
// transition; absent/empty falls through to a partial update. Sub-handlers that
// read the body re-read the cached copy via ShouldBindBodyWith.
func (h *LedgerAdjustmentHandler) PatchLedgerAdjustment(c *gin.Context) {
	var peek struct {
		Action string `json:"action"`
	}
	if err := c.ShouldBindBodyWith(&peek, binding.JSON); err != nil {
		presentation.ValidationErrorResponse(c, err.Error())
		return
	}
	switch peek.Action {
	case "":
		h.UpdateLedgerAdjustment(c)
	case "submit":
		h.SubmitLedgerAdjustment(c)
	case "approve":
		h.ApproveLedgerAdjustment(c)
	case "second-approve":
		h.SecondApproveLedgerAdjustment(c)
	case "reject":
		h.RejectLedgerAdjustment(c)
	case "post":
		h.PostLedgerAdjustment(c)
	case "reverse":
		h.ReverseLedgerAdjustment(c)
	default:
		presentation.SendErrorResponse(c, http.StatusBadRequest,
			"Invalid action; expected submit, approve, second-approve, reject, post, or reverse", nil)
	}
}

// @Router /ledger-adjustments/{id} [patch]
func (h *LedgerAdjustmentHandler) UpdateLedgerAdjustment(c *gin.Context) {
	var req UpdateAdjustmentRequest
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		presentation.ValidationErrorResponse(c, err.Error())
		return
	}

	tenantID, userID, ok := parseContextIDsAdj(c)
	if !ok {
		return
	}

	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}

	svcReq := services.UpdateLedgerAdjustmentRequest{
		Description: req.Description,
	}
	if req.Amount != nil {
		m := sharedDomain.NewMoneyFromMinorUnits(req.Amount.Amount, req.Amount.Currency)
		svcReq.Amount = &m
	}

	adj, err := h.adjustmentService.Update(c.Request.Context(), id, svcReq, tenantID, userID)
	if err != nil {
		if handleAdjustmentDomainError(c, err) {
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to update ledger adjustment", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Ledger adjustment updated", adjustmentResponse(adj))
}

// SubmitLedgerAdjustment transitions a draft adjustment to pending_approval.
// @Summary Submit a ledger adjustment for approval
// @Tags LedgerAdjustments
// @Produce json
// @Param id path string true "Adjustment ID"
// @Success 200 {object} presentation.SuccessResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /ledger-adjustments/{id}/submit [post]
func (h *LedgerAdjustmentHandler) SubmitLedgerAdjustment(c *gin.Context) {
	tenantID, userID, ok := parseContextIDsAdj(c)
	if !ok {
		return
	}
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}

	adj, err := h.adjustmentService.Submit(c.Request.Context(), id, tenantID, userID)
	if err != nil {
		if handleAdjustmentDomainError(c, err) {
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to submit ledger adjustment", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Ledger adjustment submitted for approval", adjustmentResponse(adj))
}

// ApproveLedgerAdjustment performs the first-approver sign-off.
// @Summary Approve a ledger adjustment (first approval)
// @Tags LedgerAdjustments
// @Produce json
// @Param id path string true "Adjustment ID"
// @Success 200 {object} presentation.SuccessResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /ledger-adjustments/{id}/approve [post]
func (h *LedgerAdjustmentHandler) ApproveLedgerAdjustment(c *gin.Context) {
	tenantID, userID, ok := parseContextIDsAdj(c)
	if !ok {
		return
	}
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}

	adj, err := h.adjustmentService.Approve(c.Request.Context(), id, tenantID, userID)
	if err != nil {
		if handleAdjustmentDomainError(c, err) {
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to approve ledger adjustment", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Ledger adjustment approved", adjustmentResponse(adj))
}

// SecondApproveLedgerAdjustment performs the four-eyes second-approver sign-off.
// @Summary Second-approve a ledger adjustment (four-eyes)
// @Tags LedgerAdjustments
// @Produce json
// @Param id path string true "Adjustment ID"
// @Success 200 {object} presentation.SuccessResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /ledger-adjustments/{id}/second-approve [post]
func (h *LedgerAdjustmentHandler) SecondApproveLedgerAdjustment(c *gin.Context) {
	tenantID, userID, ok := parseContextIDsAdj(c)
	if !ok {
		return
	}
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}

	adj, err := h.adjustmentService.SecondApprove(c.Request.Context(), id, tenantID, userID)
	if err != nil {
		if handleAdjustmentDomainError(c, err) {
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to second-approve ledger adjustment", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Ledger adjustment second-approved", adjustmentResponse(adj))
}

// RejectLedgerAdjustment rejects an adjustment.
// @Summary Reject a ledger adjustment
// @Tags LedgerAdjustments
// @Accept json
// @Produce json
// @Param id path string true "Adjustment ID"
// @Param rejection body RejectAdjustmentRequest true "Rejection reason"
// @Success 200 {object} presentation.SuccessResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /ledger-adjustments/{id}/reject [post]
func (h *LedgerAdjustmentHandler) RejectLedgerAdjustment(c *gin.Context) {
	var req RejectAdjustmentRequest
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		presentation.ValidationErrorResponse(c, err.Error())
		return
	}

	tenantID, userID, ok := parseContextIDsAdj(c)
	if !ok {
		return
	}
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}

	svcReq := services.RejectLedgerAdjustmentRequest{Reason: req.Reason}
	adj, err := h.adjustmentService.Reject(c.Request.Context(), id, svcReq, tenantID, userID)
	if err != nil {
		if handleAdjustmentDomainError(c, err) {
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to reject ledger adjustment", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Ledger adjustment rejected", adjustmentResponse(adj))
}

// PostLedgerAdjustment posts an approved adjustment to the ledger.
// @Summary Post a ledger adjustment to the ledger
// @Description Posts the adjustment, creating two balanced ledger entries and updating account balances. Requires second approval for high-value adjustments.
// @Tags LedgerAdjustments
// @Produce json
// @Param id path string true "Adjustment ID"
// @Success 200 {object} presentation.SuccessResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 409 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /ledger-adjustments/{id}/post [post]
func (h *LedgerAdjustmentHandler) PostLedgerAdjustment(c *gin.Context) {
	tenantID, userID, ok := parseContextIDsAdj(c)
	if !ok {
		return
	}
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}

	adj, err := h.adjustmentService.Post(c.Request.Context(), id, tenantID, userID)
	if err != nil {
		if domErr, ok := err.(*sharedDomain.DomainError); ok {
			if domErr.Type == "ledger_adjustment_not_found" {
				presentation.SendErrorResponse(c, http.StatusNotFound, "Ledger adjustment not found", err)
				return
			}
			if domErr.Type == "second_approval_required" {
				presentation.SendErrorResponseWithCode(c, http.StatusConflict, string(domErr.Type), domErr.Message, nil)
				return
			}
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, string(domErr.Type), domErr.Message, nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to post ledger adjustment", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Ledger adjustment posted to ledger", adjustmentResponse(adj))
}

// ReverseLedgerAdjustment reverses a posted adjustment.
// @Summary Reverse a posted ledger adjustment
// @Tags LedgerAdjustments
// @Produce json
// @Param id path string true "Adjustment ID"
// @Success 200 {object} presentation.SuccessResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /ledger-adjustments/{id}/reverse [post]
func (h *LedgerAdjustmentHandler) ReverseLedgerAdjustment(c *gin.Context) {
	tenantID, userID, ok := parseContextIDsAdj(c)
	if !ok {
		return
	}
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}

	adj, err := h.adjustmentService.Reverse(c.Request.Context(), id, tenantID, userID)
	if err != nil {
		if handleAdjustmentDomainError(c, err) {
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to reverse ledger adjustment", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Ledger adjustment reversed", adjustmentResponse(adj))
}

// AttachAdjustmentDocument attaches a supporting document to a draft adjustment.
// @Summary Attach a supporting document
// @Tags LedgerAdjustments
// @Accept json
// @Produce json
// @Param id path string true "Adjustment ID"
// @Param document body AttachDocumentRequest true "Document file ID"
// @Success 200 {object} presentation.SuccessResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /ledger-adjustments/{id}/documents [post]
func (h *LedgerAdjustmentHandler) AttachAdjustmentDocument(c *gin.Context) {
	var req AttachDocumentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.ValidationErrorResponse(c, err.Error())
		return
	}

	tenantID, userID, ok := parseContextIDsAdj(c)
	if !ok {
		return
	}
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}

	docID, err := sharedDomain.ParseID(req.FileID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid file_id format", err)
		return
	}

	adj, err := h.adjustmentService.AttachDocument(c.Request.Context(), id, docID, tenantID, userID)
	if err != nil {
		if handleAdjustmentDomainError(c, err) {
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to attach document", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Document attached to ledger adjustment", adjustmentResponse(adj))
}

// GetPendingApprovals lists adjustments awaiting first approval.
// @Summary List adjustments pending approval
// @Tags LedgerAdjustments
// @Produce json
// @Param page query int false "Page number (default 1)"
// @Param limit query int false "Items per page (default 50)"
// @Success 200 {object} presentation.SuccessResponse
// @Security BearerAuth
// @Router /ledger-adjustments/pending [get]
func (h *LedgerAdjustmentHandler) GetPendingApprovals(c *gin.Context) {
	tenantID, _, ok := parseContextIDsAdj(c)
	if !ok {
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))

	adjs, total, err := h.adjustmentService.GetPendingApprovals(c.Request.Context(), tenantID, page, limit)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get pending approvals", err)
		return
	}

	items := make([]gin.H, 0, len(adjs))
	for _, a := range adjs {
		items = append(items, adjustmentResponse(a))
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Pending approvals retrieved", gin.H{
		"items": items,
		"total": total,
		"page":  page,
		"limit": limit,
	})
}
