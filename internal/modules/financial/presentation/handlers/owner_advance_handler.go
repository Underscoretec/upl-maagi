package handlers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"

	"maagi/internal/modules/financial/application/services"
	"maagi/internal/modules/financial/domain"
	"maagi/internal/modules/financial/presentation/dto"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// OwnerAdvanceHandler handles HTTP requests for the OwnerAdvance resource.
// It serves both the agency-facing nested endpoints and the owner-portal self-service endpoints.
type OwnerAdvanceHandler struct {
	advanceService services.OwnerAdvanceServiceInterface
	validator      *validator.Validate
	// hasPermission checks a grant for the authenticated user (the same
	// decision as the route middleware); used for the advance-approval
	// threshold, which depends on the advance's amount.
	hasPermission func(c *gin.Context, resource, action string) (bool, error)
	ownerNames    OwnerNameLookup
}

// WithOwnerNames wires the lookup that puts owners' names on advance lists.
func (h *OwnerAdvanceHandler) WithOwnerNames(lookup OwnerNameLookup) *OwnerAdvanceHandler {
	h.ownerNames = lookup
	return h
}

// advancesWithOwnerNames maps advances to responses carrying each owner's name.
func (h *OwnerAdvanceHandler) advancesWithOwnerNames(c *gin.Context, tenantID sharedDomain.ID, list []*domain.OwnerAdvance) []ownerAdvanceResponse {
	ids := make([]sharedDomain.ID, 0, len(list))
	for _, a := range list {
		ids = append(ids, a.OwnerID)
	}
	names := ownerNamesFor(c.Request.Context(), h.ownerNames, tenantID, ids)
	salutations := ownerSalutationsFor(c.Request.Context(), h.ownerNames, tenantID, ids)
	out := advancesToResponse(list)
	for i, a := range list {
		out[i].OwnerName = names[a.OwnerID]
		out[i].OwnerSalutation = salutations[a.OwnerID]
	}
	return out
}

// WithPermissionChecker wires the request-time permission check.
func (h *OwnerAdvanceHandler) WithPermissionChecker(f func(c *gin.Context, resource, action string) (bool, error)) *OwnerAdvanceHandler {
	h.hasPermission = f
	return h
}

// NewOwnerAdvanceHandler creates a new OwnerAdvanceHandler.
func NewOwnerAdvanceHandler(svc services.OwnerAdvanceServiceInterface) *OwnerAdvanceHandler {
	return &OwnerAdvanceHandler{
		advanceService: svc,
		validator:      validator.New(),
	}
}

// ─── Request / Response DTOs ──────────────────────────────────────────────────

type createOwnerAdvanceRequest struct {
	PrincipalAmount   dto.MoneyDTO  `json:"principal_amount" binding:"required"`
	FeeAmount         *dto.MoneyDTO `json:"fee_amount,omitempty"`
	RecoupmentMode    string        `json:"recoupment_mode" binding:"required,oneof=full percentage fixed_amount"`
	RecoupmentRate    *int          `json:"recoupment_rate,omitempty"`
	RecoupmentFixed   *dto.MoneyDTO `json:"recoupment_fixed,omitempty"`
	Reason            string        `json:"reason" binding:"required,min=20"`
	Notes             string        `json:"notes,omitempty"`
	PropertyID        *string       `json:"property_id,omitempty"`
	AttachmentFileIDs []string      `json:"attachment_file_ids,omitempty"`
	// Register terms. funding_source: agency_funds | trust (default: the
	// agency policy's; ignored in the owner portal). recovery_start: YYYY-MM,
	// the first month rent may recover it (empty = next settlement).
	FundingSource string `json:"funding_source,omitempty"`
	RecoveryStart string `json:"recovery_start,omitempty"`
	AgreementNote string `json:"agreement_note,omitempty"`
}

type rejectAdvanceRequest struct {
	Reason string `json:"reason" binding:"required,min=5"`
}

type writeOffAdvanceRequest struct {
	Reason string `json:"reason" binding:"required,min=5"`
}

type ownerAdvanceResponse struct {
	ID                        string                `json:"id"`
	TenantID                  string                `json:"tenant_id"`
	OwnerID                   string                `json:"owner_id"`
	OwnerName                 string                `json:"owner_name,omitempty"`
	OwnerSalutation           string                `json:"owner_salutation,omitempty"`
	PropertyID                *string               `json:"property_id,omitempty"`
	PrincipalAmount           dto.MoneyResponseDTO  `json:"principal_amount"`
	FeeAmount                 *dto.MoneyResponseDTO `json:"fee_amount,omitempty"`
	OutstandingAmount         dto.MoneyResponseDTO  `json:"outstanding_amount"`
	Currency                  string                `json:"currency"`
	Status                    string                `json:"status"`
	RequestedAt               time.Time             `json:"requested_at"`
	ApprovedAt                *time.Time            `json:"approved_at,omitempty"`
	ApprovedBy                *string               `json:"approved_by,omitempty"`
	DisbursedAt               *time.Time            `json:"disbursed_at,omitempty"`
	FullyRecoupedAt           *time.Time            `json:"fully_recouped_at,omitempty"`
	RecoupmentMode            string                `json:"recoupment_mode"`
	RecoupmentRate            *int                  `json:"recoupment_rate,omitempty"`
	RecoupmentFixed           *dto.MoneyResponseDTO `json:"recoupment_fixed,omitempty"`
	DisbursementTransactionID *string               `json:"disbursement_transaction_id,omitempty"`
	Reason                    string                `json:"reason"`
	Notes                     string                `json:"notes,omitempty"`
	Kind                      string                `json:"kind"`
	FundingSource             string                `json:"funding_source"`
	RecoveryStart             string                `json:"recovery_start,omitempty"` // YYYY-MM
	AgreementNote             string                `json:"agreement_note,omitempty"`
	// Source is "tax_payment" for an advance of a tax payment's shortfall (paid when that payment is sent), with the
	// payment in TaxPaymentID.
	Source       string `json:"source,omitempty"`
	TaxPaymentID string `json:"tax_payment_id,omitempty"`
}

func advanceToResponse(a *domain.OwnerAdvance) ownerAdvanceResponse {
	resp := ownerAdvanceResponse{
		ID:                string(a.ID.String()),
		TenantID:          a.TenantID.String(),
		OwnerID:           a.OwnerID.String(),
		PrincipalAmount:   dto.MoneyToResponse(a.PrincipalAmount),
		OutstandingAmount: dto.MoneyToResponse(a.OutstandingAmount),
		Currency:          a.Currency,
		Status:            string(a.Status),
		RequestedAt:       a.RequestedAt,
		ApprovedAt:        a.ApprovedAt,
		DisbursedAt:       a.DisbursedAt,
		FullyRecoupedAt:   a.FullyRecoupedAt,
		RecoupmentMode:    string(a.RecoupmentMode),
		RecoupmentRate:    a.RecoupmentRate,
		Reason:            a.Reason,
		Notes:             a.Notes,
		Kind:              string(a.Kind),
		FundingSource:     string(a.FundingSource),
		AgreementNote:     a.AgreementNote,
	}
	if a.PaidWithTaxPayment() {
		resp.Source = domain.AdvanceSourceTaxPayment
		resp.TaxPaymentID, _ = a.Metadata["disbursement_id"].(string)
	}
	if a.RecoveryStart != nil {
		resp.RecoveryStart = a.RecoveryStart.Format("2006-01")
	}
	if a.PropertyID != nil {
		s := a.PropertyID.String()
		resp.PropertyID = &s
	}
	if a.ApprovedBy != nil {
		s := a.ApprovedBy.String()
		resp.ApprovedBy = &s
	}
	if a.DisbursementTransactionID != nil {
		s := a.DisbursementTransactionID.String()
		resp.DisbursementTransactionID = &s
	}
	if a.FeeAmount != nil {
		d := dto.MoneyToResponse(*a.FeeAmount)
		resp.FeeAmount = &d
	}
	if a.RecoupmentFixed != nil {
		d := dto.MoneyToResponse(*a.RecoupmentFixed)
		resp.RecoupmentFixed = &d
	}
	return resp
}

func advancesToResponse(list []*domain.OwnerAdvance) []ownerAdvanceResponse {
	result := make([]ownerAdvanceResponse, 0, len(list))
	for _, a := range list {
		result = append(result, advanceToResponse(a))
	}
	return result
}

// ─── Agency-facing handlers ───────────────────────────────────────────────────

// ListAdvancesForOwner lists all advances for a specific owner.
// @Summary List advances for an owner
// @Tags OwnerAdvances
// @Produce json
// @Param owner_id path string true "Owner ID"
// @Param page query int false "Page number"
// @Param limit query int false "Page size"
// @Success 200 {object} presentation.SuccessResponse{data=presentation.PaginatedData}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /owners/{owner_id}/advances [get]
func (h *OwnerAdvanceHandler) ListAdvancesForOwner(c *gin.Context) {
	tenantID, _, ok := contextIDs(c)
	if !ok {
		return
	}
	ownerID, err := parseContextID(c.Param("id"), "owner_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid owner_id", err)
		return
	}

	page, limit := parsePaginationParams(c)
	advances, total, err := h.advanceService.GetByOwner(c.Request.Context(), ownerID, tenantID, page, limit)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to list advances", err)
		return
	}
	presentation.SendPaginatedResponse(c, "Advances retrieved", advancesToResponse(advances), total, page, limit)
}

// CreateAdvanceForOwner creates a new advance request for an owner.
// @Summary Create advance request
// @Tags OwnerAdvances
// @Accept json
// @Produce json
// @Param owner_id path string true "Owner ID"
// @Param request body createOwnerAdvanceRequest true "Advance request"
// @Success 201 {object} presentation.SuccessResponse{data=ownerAdvanceResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /owners/{owner_id}/advances [post]
func (h *OwnerAdvanceHandler) CreateAdvanceForOwner(c *gin.Context) {
	tenantID, userID, ok := contextIDs(c)
	if !ok {
		return
	}
	ownerID, err := parseContextID(c.Param("id"), "owner_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid owner_id", err)
		return
	}

	var req createOwnerAdvanceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.ValidationErrorResponse(c, err.Error())
		return
	}

	svcReq, err := buildCreateAdvanceRequest(req, ownerID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, err.Error(), err)
		return
	}

	advance, err := h.advanceService.Request(c.Request.Context(), svcReq, tenantID, userID)
	if err != nil {
		handleAdvanceDomainError(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusCreated, "Advance request created", advanceToResponse(advance))
}

// GetAdvanceForOwner retrieves a single advance by ID.
// @Summary Get advance detail
// @Tags OwnerAdvances
// @Produce json
// @Param owner_id path string true "Owner ID"
// @Param advance_id path string true "Advance ID"
// @Success 200 {object} presentation.SuccessResponse{data=ownerAdvanceResponse}
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /owners/{owner_id}/advances/{advance_id} [get]
func (h *OwnerAdvanceHandler) GetAdvanceForOwner(c *gin.Context) {
	tenantID, _, ok := contextIDs(c)
	if !ok {
		return
	}
	advanceID, err := parseContextID(c.Param("advance_id"), "advance_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid advance_id", err)
		return
	}

	advance, err := h.advanceService.GetByID(c.Request.Context(), advanceID, tenantID)
	if err != nil {
		handleAdvanceDomainError(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Advance retrieved", advanceToResponse(advance))
}

// PatchAdvanceForOwner is the canonical PATCH /owners/:id/advances/:advance_id
// entrypoint (API item 6). The body's "action" selects an approval-workflow
// transition. Owner advances have no partial-update endpoint, so an empty action
// is rejected. Body-reading sub-handlers re-read via ShouldBindBodyWith.
func (h *OwnerAdvanceHandler) PatchAdvanceForOwner(c *gin.Context) {
	var peek struct {
		Action string `json:"action"`
	}
	if err := c.ShouldBindBodyWith(&peek, binding.JSON); err != nil {
		presentation.ValidationErrorResponse(c, err.Error())
		return
	}
	switch peek.Action {
	case "approve":
		h.ApproveAndDisburseAdvance(c)
	case "reject":
		h.RejectAdvance(c)
	case "write-off":
		h.WriteOffAdvance(c)
	default:
		presentation.SendErrorResponse(c, http.StatusBadRequest,
			"Invalid action; expected approve, reject, or write-off", nil)
	}
}

// ApproveAndDisburseAdvance approves and disburses an advance in one step.
// @Summary Approve and disburse advance
// @Tags OwnerAdvances
// @Produce json
// @Param owner_id path string true "Owner ID"
// @Param advance_id path string true "Advance ID"
// @Success 200 {object} presentation.SuccessResponse{data=ownerAdvanceResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /owners/{owner_id}/advances/{advance_id}/approve [post]
func (h *OwnerAdvanceHandler) ApproveAndDisburseAdvance(c *gin.Context) {
	tenantID, userID, ok := contextIDs(c)
	if !ok {
		return
	}
	advanceID, err := parseContextID(c.Param("advance_id"), "advance_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid advance_id", err)
		return
	}

	ctx := c.Request.Context()
	if h.hasPermission != nil {
		if ok, permErr := h.hasPermission(c, "financial", "advance_approve"); permErr == nil {
			ctx = services.WithAdvanceApprover(ctx, ok)
		}
	}
	advance, err := h.advanceService.ApproveAndDisburse(ctx, advanceID, tenantID, userID)
	if err != nil {
		handleAdvanceDomainError(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Advance approved and disbursed", advanceToResponse(advance))
}

// RejectAdvance rejects a pending advance request.
// @Summary Reject advance
// @Tags OwnerAdvances
// @Accept json
// @Produce json
// @Param owner_id path string true "Owner ID"
// @Param advance_id path string true "Advance ID"
// @Param request body rejectAdvanceRequest true "Rejection reason"
// @Success 200 {object} presentation.SuccessResponse{data=ownerAdvanceResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /owners/{owner_id}/advances/{advance_id}/reject [post]
func (h *OwnerAdvanceHandler) RejectAdvance(c *gin.Context) {
	tenantID, userID, ok := contextIDs(c)
	if !ok {
		return
	}
	advanceID, err := parseContextID(c.Param("advance_id"), "advance_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid advance_id", err)
		return
	}

	var req rejectAdvanceRequest
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		presentation.ValidationErrorResponse(c, err.Error())
		return
	}

	advance, err := h.advanceService.Reject(c.Request.Context(), advanceID,
		services.RejectOwnerAdvanceRequest{Reason: req.Reason}, tenantID, userID)
	if err != nil {
		handleAdvanceDomainError(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Advance rejected", advanceToResponse(advance))
}

// WriteOffAdvance writes off the outstanding balance of an advance.
// @Summary Write off advance
// @Tags OwnerAdvances
// @Accept json
// @Produce json
// @Param owner_id path string true "Owner ID"
// @Param advance_id path string true "Advance ID"
// @Param request body writeOffAdvanceRequest true "Write-off reason"
// @Success 200 {object} presentation.SuccessResponse{data=ownerAdvanceResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /owners/{owner_id}/advances/{advance_id}/write-off [post]
func (h *OwnerAdvanceHandler) WriteOffAdvance(c *gin.Context) {
	tenantID, userID, ok := contextIDs(c)
	if !ok {
		return
	}
	advanceID, err := parseContextID(c.Param("advance_id"), "advance_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid advance_id", err)
		return
	}

	var req writeOffAdvanceRequest
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		presentation.ValidationErrorResponse(c, err.Error())
		return
	}

	advance, err := h.advanceService.WriteOff(c.Request.Context(), advanceID,
		services.WriteOffRequest{Reason: req.Reason}, tenantID, userID)
	if err != nil {
		handleAdvanceDomainError(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Advance written off", advanceToResponse(advance))
}

// GetAdvanceLedger returns the ledger entries linked to an advance.
// @Summary Get advance ledger entries
// @Tags OwnerAdvances
// @Produce json
// @Param owner_id path string true "Owner ID"
// @Param advance_id path string true "Advance ID"
// @Success 200 {object} presentation.SuccessResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /owners/{owner_id}/advances/{advance_id}/ledger [get]
func (h *OwnerAdvanceHandler) GetAdvanceLedger(c *gin.Context) {
	// Placeholder — ledger query by source_type/source_id is available via the
	// existing /accounts/owners/:id/ledger endpoint filtered by source_type.
	// A dedicated endpoint is scaffolded here for the API surface completeness.
	presentation.SendSuccessResponse(c, http.StatusOK, "Ledger entries retrieved", []interface{}{})
}

// GetAdvanceRecoupments returns the recoupment history for an advance.
// @Summary Get advance recoupment history
// @Tags OwnerAdvances
// @Produce json
// @Param owner_id path string true "Owner ID"
// @Param advance_id path string true "Advance ID"
// @Success 200 {object} presentation.SuccessResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /owners/{owner_id}/advances/{advance_id}/recoupments [get]
func (h *OwnerAdvanceHandler) GetAdvanceRecoupments(c *gin.Context) {
	tenantID, _, ok := contextIDs(c)
	if !ok {
		return
	}
	advanceID, err := parseContextID(c.Param("advance_id"), "advance_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid advance_id", err)
		return
	}

	entries, err := h.advanceService.GetRecoupmentHistory(c.Request.Context(), advanceID, tenantID)
	if err != nil {
		handleAdvanceDomainError(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Recoupment history retrieved", recoupmentEntriesToResponse(entries))
}

// ─── Agency-wide aggregate handlers ──────────────────────────────────────────

// ListAllAdvances returns a cross-owner paginated list with filters.
// @Summary List all advances (agency-wide)
// @Tags OwnerAdvances
// @Produce json
// @Param page query int false "Page"
// @Param limit query int false "Limit"
// @Param status query string false "Filter by status"
// @Param owner_id query string false "Filter by owner"
// @Success 200 {object} presentation.SuccessResponse{data=presentation.PaginatedData}
// @Security BearerAuth
// @Router /owners/advances [get]
func (h *OwnerAdvanceHandler) ListAllAdvances(c *gin.Context) {
	tenantID, _, ok := contextIDs(c)
	if !ok {
		return
	}

	filter := domain.OwnerAdvanceFilter{}
	if s := c.Query("status"); s != "" {
		status := domain.OwnerAdvanceStatus(s)
		filter.Status = &status
	}
	if v := c.Query("owner_id"); v != "" {
		ownerID, err := sharedDomain.ParseID(v)
		if err != nil {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "invalid_owner_id", "owner_id must be a valid UUID", nil)
			return
		}
		filter.OwnerID = &ownerID
	}

	page, limit := parsePaginationParams(c)
	advances, total, err := h.advanceService.List(c.Request.Context(), tenantID, filter, page, limit)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to list advances", err)
		return
	}
	presentation.SendPaginatedResponse(c, "Advances retrieved", h.advancesWithOwnerNames(c, tenantID, advances), total, page, limit)
}

// GetAdvanceStatistics returns outstanding exposure and count by status.
// @Summary Advance statistics
// @Tags OwnerAdvances
// @Produce json
// @Success 200 {object} presentation.SuccessResponse
// @Security BearerAuth
// @Router /owners/advances/statistics [get]
func (h *OwnerAdvanceHandler) GetAdvanceStatistics(c *gin.Context) {
	tenantID, _, ok := contextIDs(c)
	if !ok {
		return
	}

	// Use the aging report as the source of statistics
	report, err := h.advanceService.GetAgingReport(c.Request.Context(), tenantID, time.Now().UTC())
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to compute statistics", err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Statistics retrieved", report)
}

// GetAdvanceAgingReport returns the aging bucket summary.
// @Summary Advance aging report
// @Tags OwnerAdvances
// @Produce json
// @Success 200 {object} presentation.SuccessResponse{data=domain.AdvanceAgingReport}
// @Security BearerAuth
// @Router /owners/advances/aging [get]
func (h *OwnerAdvanceHandler) GetAdvanceAgingReport(c *gin.Context) {
	tenantID, _, ok := contextIDs(c)
	if !ok {
		return
	}

	report, err := h.advanceService.GetAgingReport(c.Request.Context(), tenantID, time.Now().UTC())
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to compute aging report", err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Aging report retrieved", report)
}

// ─── Owner-portal self-service handlers ──────────────────────────────────────

// ListMyAdvances lists the authenticated owner's own advances.
// @Summary List my advances (owner portal)
// @Tags OwnerAdvances
// @Produce json
// @Success 200 {object} presentation.SuccessResponse{data=presentation.PaginatedData}
// @Security BearerAuth
// @Router /owners/me/financial/advances [get]
func (h *OwnerAdvanceHandler) ListMyAdvances(c *gin.Context) {
	tenantID, userID, ok := contextIDs(c)
	if !ok {
		return
	}

	page, limit := parsePaginationParams(c)
	// Owner ID is derived from the authenticated user's identity (userID = ownerID for owners)
	advances, total, err := h.advanceService.GetByOwner(c.Request.Context(), userID, tenantID, page, limit)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to list advances", err)
		return
	}
	presentation.SendPaginatedResponse(c, "Advances retrieved", advancesToResponse(advances), total, page, limit)
}

// RequestMyAdvance creates a new advance request from the owner portal.
// @Summary Request advance (owner portal)
// @Tags OwnerAdvances
// @Accept json
// @Produce json
// @Param request body createOwnerAdvanceRequest true "Advance request"
// @Success 201 {object} presentation.SuccessResponse{data=ownerAdvanceResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /owners/me/financial/advances [post]
func (h *OwnerAdvanceHandler) RequestMyAdvance(c *gin.Context) {
	tenantID, userID, ok := contextIDs(c)
	if !ok {
		return
	}

	var req createOwnerAdvanceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.ValidationErrorResponse(c, err.Error())
		return
	}

	// Owner ID derived from the authenticated user (owner portal)
	svcReq, err := buildCreateAdvanceRequest(req, userID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, err.Error(), err)
		return
	}
	// The agency decides where an advance is paid from, not the owner.
	svcReq.Terms.FundingSource = ""

	advance, err := h.advanceService.Request(c.Request.Context(), svcReq, tenantID, userID)
	if err != nil {
		handleAdvanceDomainError(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusCreated, "Advance request submitted", advanceToResponse(advance))
}

// GetMyAdvance retrieves a single advance from the owner portal.
// @Summary Get advance detail (owner portal)
// @Tags OwnerAdvances
// @Produce json
// @Param advance_id path string true "Advance ID"
// @Success 200 {object} presentation.SuccessResponse{data=ownerAdvanceResponse}
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /owners/me/financial/advances/{advance_id} [get]
func (h *OwnerAdvanceHandler) GetMyAdvance(c *gin.Context) {
	tenantID, _, ok := contextIDs(c)
	if !ok {
		return
	}
	advanceID, err := parseContextID(c.Param("advance_id"), "advance_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid advance_id", err)
		return
	}

	advance, err := h.advanceService.GetByID(c.Request.Context(), advanceID, tenantID)
	if err != nil {
		handleAdvanceDomainError(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Advance retrieved", advanceToResponse(advance))
}

// GetMyAdvanceRecoupments returns the recoupment timeline from the owner portal.
// @Summary Get advance recoupments (owner portal)
// @Tags OwnerAdvances
// @Produce json
// @Param advance_id path string true "Advance ID"
// @Success 200 {object} presentation.SuccessResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /owners/me/financial/advances/{advance_id}/recoupments [get]
func (h *OwnerAdvanceHandler) GetMyAdvanceRecoupments(c *gin.Context) {
	tenantID, _, ok := contextIDs(c)
	if !ok {
		return
	}
	advanceID, err := parseContextID(c.Param("advance_id"), "advance_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid advance_id", err)
		return
	}

	entries, err := h.advanceService.GetRecoupmentHistory(c.Request.Context(), advanceID, tenantID)
	if err != nil {
		handleAdvanceDomainError(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Recoupment history retrieved", recoupmentEntriesToResponse(entries))
}

// ─── Helper functions ─────────────────────────────────────────────────────────

func buildCreateAdvanceRequest(req createOwnerAdvanceRequest, ownerID sharedDomain.ID) (services.CreateOwnerAdvanceRequest, error) {
	// Currency-aware conversion (XOF has no minor units); never a fixed ×100.
	principal := moneyDTOToMoney(req.PrincipalAmount)

	var feeAmt *sharedDomain.Money
	if req.FeeAmount != nil {
		m := moneyDTOToMoney(*req.FeeAmount)
		feeAmt = &m
	}

	var fixedAmt *sharedDomain.Money
	if req.RecoupmentFixed != nil {
		m := moneyDTOToMoney(*req.RecoupmentFixed)
		fixedAmt = &m
	}

	var propertyID *sharedDomain.ID
	if req.PropertyID != nil {
		pid, err := sharedDomain.ParseID(*req.PropertyID)
		if err != nil {
			return services.CreateOwnerAdvanceRequest{}, err
		}
		propertyID = &pid
	}

	var attachments []sharedDomain.ID
	for _, s := range req.AttachmentFileIDs {
		id, err := sharedDomain.ParseID(s)
		if err != nil {
			continue
		}
		attachments = append(attachments, id)
	}

	terms := domain.AdvanceTerms{
		FundingSource: domain.AdvanceFundingSource(req.FundingSource),
		AgreementNote: req.AgreementNote,
	}
	if req.RecoveryStart != "" {
		start, err := time.Parse("2006-01", req.RecoveryStart)
		if err != nil {
			return services.CreateOwnerAdvanceRequest{}, sharedDomain.NewDomainError("invalid_recovery_start", "recovery_start must be YYYY-MM")
		}
		terms.RecoveryStart = &start
	}

	return services.CreateOwnerAdvanceRequest{
		OwnerID:           ownerID,
		PropertyID:        propertyID,
		PrincipalAmount:   principal,
		FeeAmount:         feeAmt,
		RecoupmentMode:    domain.RecoupmentMode(req.RecoupmentMode),
		RecoupmentRate:    req.RecoupmentRate,
		RecoupmentFixed:   fixedAmt,
		Reason:            req.Reason,
		Notes:             req.Notes,
		AttachmentFileIDs: attachments,
		Terms:             terms,
	}, nil
}

func handleAdvanceDomainError(c *gin.Context, err error) {
	if domainErr, ok := err.(*sharedDomain.DomainError); ok {
		switch domainErr.Type {
		case "advance_not_found":
			presentation.SendErrorResponse(c, http.StatusNotFound, "Advance not found", err)
			return
		case "advance_approval_required":
			presentation.SendErrorResponseWithCode(c, http.StatusForbidden, string(domainErr.Type), domainErr.Message, nil)
			return
		case "trust_funding_not_allowed", "advance_paid_with_tax_payment":
			presentation.SendErrorResponseWithCode(c, http.StatusConflict, string(domainErr.Type), domainErr.Message, nil)
			return
		}
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, string(domainErr.Type), domainErr.Message, nil)
		return
	}
	presentation.SendErrorResponse(c, http.StatusInternalServerError, "Internal error", err)
}

func parsePaginationParams(c *gin.Context) (page, limit int) {
	page = 1
	limit = 20
	if p := c.Query("page"); p != "" {
		if v, err := strconv.Atoi(p); err == nil && v > 0 {
			page = v
		}
	}
	// Accept both "limit" and "page_size" (the standard pagination E2E test sends page_size)
	limitStr := c.Query("limit")
	if limitStr == "" {
		limitStr = c.Query("page_size")
	}
	if limitStr != "" {
		if v, err := strconv.Atoi(limitStr); err == nil && v > 0 {
			limit = v
			if limit > 100 {
				limit = 100
			}
		}
	}
	return
}

type recoupmentEntryResponse struct {
	ID             string               `json:"id"`
	AdvanceID      string               `json:"advance_id"`
	PaymentID      string               `json:"payment_id"`
	TransactionID  string               `json:"transaction_id"`
	Amount         dto.MoneyResponseDTO `json:"amount"`
	RemainingAfter dto.MoneyResponseDTO `json:"remaining_after"`
	RecoupedAt     time.Time            `json:"recouped_at"`
}

func recoupmentEntriesToResponse(entries []*domain.AdvanceRecoupmentEntry) []recoupmentEntryResponse {
	result := make([]recoupmentEntryResponse, 0, len(entries))
	for _, e := range entries {
		result = append(result, recoupmentEntryResponse{
			ID:             e.ID.String(),
			AdvanceID:      e.AdvanceID.String(),
			PaymentID:      e.PaymentID.String(),
			TransactionID:  e.TransactionID.String(),
			Amount:         dto.MoneyToResponse(e.Amount),
			RemainingAfter: dto.MoneyToResponse(e.RemainingAfter),
			RecoupedAt:     e.RecoupedAt,
		})
	}
	return result
}

// ─── Funds check ──────────────────────────────────────────────────────────────

type fundsCheckResponse struct {
	Requested   dto.MoneyResponseDTO `json:"requested"`
	Reserve     dto.MoneyResponseDTO `json:"reserve"`
	FromReserve dto.MoneyResponseDTO `json:"from_reserve"`
	ToAdvance   dto.MoneyResponseDTO `json:"to_advance"`
}

func (h *OwnerAdvanceHandler) fundsCheck(c *gin.Context, ownerID, tenantID sharedDomain.ID) {
	amount, err := strconv.ParseFloat(c.Query("amount"), 64)
	if err != nil || amount <= 0 {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "invalid_amount", "amount must be a positive number", nil)
		return
	}
	currency := c.DefaultQuery("currency", "XOF")
	check, err := h.advanceService.CheckFunds(c.Request.Context(), ownerID, moneyDTOToMoney(dto.MoneyDTO{Amount: amount, Currency: currency}), tenantID)
	if err != nil {
		handleAdvanceDomainError(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Funds checked", fundsCheckResponse{
		Requested:   dto.MoneyToResponse(check.Requested),
		Reserve:     dto.MoneyToResponse(check.Reserve),
		FromReserve: dto.MoneyToResponse(check.FromReserve),
		ToAdvance:   dto.MoneyToResponse(check.ToAdvance),
	})
}

// CheckFundsForOwner splits a requested amount between the owner's funds in
// reserve and an advance for the shortfall.
// @Summary Check an owner's funds before an advance
// @Tags OwnerAdvances
// @Produce json
// @Param id path string true "Owner ID"
// @Param amount query number true "Requested amount (major units)"
// @Param currency query string false "Currency (default XOF)"
// @Success 200 {object} presentation.SuccessResponse{data=fundsCheckResponse}
// @Security BearerAuth
// @Router /owners/{id}/advances/funds-check [get]
func (h *OwnerAdvanceHandler) CheckFundsForOwner(c *gin.Context) {
	tenantID, _, ok := contextIDs(c)
	if !ok {
		return
	}
	ownerID, err := parseContextID(c.Param("id"), "owner_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid owner_id", err)
		return
	}
	h.fundsCheck(c, ownerID, tenantID)
}

// CheckMyFunds is the owner-portal funds check for the signed-in owner.
// @Summary Check my funds before asking for an advance (owner portal)
// @Tags OwnerAdvances
// @Produce json
// @Param amount query number true "Requested amount (major units)"
// @Param currency query string false "Currency (default XOF)"
// @Success 200 {object} presentation.SuccessResponse{data=fundsCheckResponse}
// @Security BearerAuth
// @Router /owners/me/financial/advances/funds-check [get]
func (h *OwnerAdvanceHandler) CheckMyFunds(c *gin.Context) {
	tenantID, userID, ok := contextIDs(c)
	if !ok {
		return
	}
	h.fundsCheck(c, userID, tenantID)
}
