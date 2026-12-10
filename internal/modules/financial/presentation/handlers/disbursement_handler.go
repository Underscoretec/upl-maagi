package handlers

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"maagi/internal/modules/financial/application/services"
	"maagi/internal/modules/financial/domain"
	"maagi/internal/modules/financial/presentation/dto"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// ─── Service interface (allows mocking in tests) ──────────────────────────────

// DisbursementServiceInterface defines the subset of DisbursementService used
// by DisbursementHandler. Declaring a narrow interface here — rather than
// depending on the concrete struct — keeps the handler mockable in tests without
// importing the full service layer.
type DisbursementServiceInterface interface {
	Create(ctx context.Context, req services.CreateDisbursementRequest, tenantID, userID sharedDomain.ID) (*domain.Disbursement, error)
	GetByID(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.Disbursement, error)
	List(ctx context.Context, filters domain.DisbursementFilters, tenantID sharedDomain.ID) ([]*domain.Disbursement, int64, error)
	Transition(ctx context.Context, id sharedDomain.ID, action services.TransitionAction, payload services.TransitionPayload, tenantID, userID sharedDomain.ID) (*domain.Disbursement, error)
	UpdateDraft(ctx context.Context, id sharedDomain.ID, edits services.UpdateDraftFields, tenantID, userID sharedDomain.ID) (*domain.Disbursement, error)
	RecordPayment(ctx context.Context, id sharedDomain.ID, in domain.PaymentInput, tenantID, userID sharedDomain.ID) (*domain.Disbursement, *domain.DisbursementPayment, error)
	ListPayments(ctx context.Context, id, tenantID sharedDomain.ID) ([]*domain.DisbursementPayment, error)
}

// ─── Handler ──────────────────────────────────────────────────────────────────

// DisbursementHandler handles HTTP requests for the Disbursement resource.
type DisbursementHandler struct {
	service             DisbursementServiceInterface
	clearedFundsReader  services.OwnerClearedFundsReader // nil-safe; wired via WithClearedFundsReader
}

// NewDisbursementHandler creates a new DisbursementHandler.
func NewDisbursementHandler(service DisbursementServiceInterface) *DisbursementHandler {
	return &DisbursementHandler{service: service}
}

// WithClearedFundsReader wires the derived owner cleared-funds reader (F2b-B)
// backing GetClearedFunds. Nil-safe: without it, GetClearedFunds returns 500.
func (h *DisbursementHandler) WithClearedFundsReader(r services.OwnerClearedFundsReader) *DisbursementHandler {
	h.clearedFundsReader = r
	return h
}

// ─── Error mapping ────────────────────────────────────────────────────────────

// mapDisbursementError converts a service/domain error to the appropriate HTTP
// response code and canonical error code string.
func mapDisbursementError(c *gin.Context, err error) {
	// Clearance gate (F2b-B): a sentinel, not a *sharedDomain.DomainError —
	// checked first so it short-circuits the type switch below. Business-rule
	// rejection → 409, same tier as invalid_disbursement_transition /
	// disbursement_not_editable. INSUFFICIENT_CLEARED_FUNDS is a stable code
	// the frontend localizes from; err.Error() is a developer-facing detail,
	// not the localized message.
	if errors.Is(err, services.ErrInsufficientClearedFunds) {
		presentation.SendErrorResponseWithCode(c, http.StatusConflict, "INSUFFICIENT_CLEARED_FUNDS", err.Error(), nil)
		return
	}
	if domainErr, ok := err.(*sharedDomain.DomainError); ok {
		switch domainErr.Type {
		case "disbursement_not_found", "payment_destination_not_found":
			presentation.SendErrorResponseWithCode(c, http.StatusNotFound, toUpperSnake(string(domainErr.Type)), domainErr.Message, nil)
		case "invalid_disbursement_transition", "disbursement_not_editable",
			"disbursement_not_payable", "disbursement_has_payments", "payment_exceeds_remaining":
			presentation.SendErrorResponseWithCode(c, http.StatusConflict, toUpperSnake(string(domainErr.Type)), domainErr.Message, nil)
		case "missing_deposit_reference", "missing_confirmation_reference",
			"invalid_payee_type", "invalid_disbursement_method", "invalid_amount",
			"invalid_currency", "destination_payee_type_mismatch",
			"destination_payee_id_mismatch", "destination_currency_mismatch",
			"disbursement_cleared_funds_currency_mismatch",
			"unknown_transition_action":
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, toUpperSnake(string(domainErr.Type)), domainErr.Message, nil)
		default:
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, toUpperSnake(string(domainErr.Type)), domainErr.Message, nil)
		}
		return
	}
	presentation.SendErrorResponse(c, http.StatusInternalServerError, "An unexpected error occurred", err)
}

// ─── POST /api/v1/disbursements ───────────────────────────────────────────────

// Create creates a new disbursement.
// @Summary Create a new disbursement
// @Description Create a new outbound disbursement from the agency to a payee
// @Tags Disbursements
// @Accept json
// @Produce json
// @Param request body dto.CreateDisbursementRequest true "Disbursement creation request"
// @Success 201 {object} presentation.SuccessResponse{data=dto.DisbursementResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /api/v1/disbursements [post]
func (h *DisbursementHandler) Create(c *gin.Context) {
	tenantID, userID, ok := contextIDs(c)
	if !ok {
		return
	}

	var req dto.CreateDisbursementRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	payeeID, err := sharedDomain.ParseID(req.PayeeID)
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_PAYEE_ID", "payee_id must be a valid UUID", nil)
		return
	}

	// Convert MoneyDTO to domain.Money.
	amount := moneyDTOToMoney(req.Amount)

	svcReq := services.CreateDisbursementRequest{
		PayeeType:     req.PayeeType,
		PayeeID:       payeeID,
		Amount:        amount,
		Method:        req.Method,
		Notes:         req.Notes,
		PayeeNameHint: req.PayeeNameHint,
	}

	if req.DestinationID != nil {
		destID, parseErr := sharedDomain.ParseID(*req.DestinationID)
		if parseErr != nil {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_DESTINATION_ID", "destination_id must be a valid UUID", nil)
			return
		}
		svcReq.DestinationID = &destID
	}

	if req.LinkedArtefactID != nil {
		artefactID, parseErr := sharedDomain.ParseID(*req.LinkedArtefactID)
		if parseErr != nil {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_LINKED_ARTEFACT_ID", "linked_artefact_id must be a valid UUID", nil)
			return
		}
		svcReq.LinkedArtefactID = &artefactID
	}

	if req.LinkedArtefactType != "" {
		svcReq.LinkedArtefactType = req.LinkedArtefactType
	}

	if req.ReferencePeriodStart != nil {
		t, parseErr := time.Parse("2006-01-02", *req.ReferencePeriodStart)
		if parseErr != nil {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_PERIOD_START", "reference_period_start must be YYYY-MM-DD", nil)
			return
		}
		svcReq.ReferencePeriodStart = &t
	}

	if req.ReferencePeriodEnd != nil {
		t, parseErr := time.Parse("2006-01-02", *req.ReferencePeriodEnd)
		if parseErr != nil {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_PERIOD_END", "reference_period_end must be YYYY-MM-DD", nil)
			return
		}
		svcReq.ReferencePeriodEnd = &t
	}

	disbursement, svcErr := h.service.Create(c.Request.Context(), svcReq, tenantID, userID)
	if svcErr != nil {
		mapDisbursementError(c, svcErr)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusCreated, "Disbursement created successfully", dto.DisbursementToResponse(disbursement))
}

// ─── GET /api/v1/disbursements ────────────────────────────────────────────────

// List retrieves a paginated list of disbursements with optional filters.
// @Summary List disbursements
// @Description List disbursements for the tenant with optional filtering and pagination
// @Tags Disbursements
// @Produce json
// @Param page      query int    false "Page number (default 1)"
// @Param page_size query int    false "Page size (default 25, max 100)"
// @Param status    query string false "Filter by status"
// @Param payee_type query string false "Filter by payee type"
// @Param payee_id   query string false "Filter by payee ID (UUID)"
// @Param method     query string false "Filter by method"
// @Param date_from  query string false "Filter by created_at >= (RFC3339)"
// @Param date_to    query string false "Filter by created_at <= (RFC3339)"
// @Param q          query string false "Free-text search in notes"
// @Success 200 {object} presentation.SuccessResponse{data=dto.DisbursementListResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /api/v1/disbursements [get]
func (h *DisbursementHandler) List(c *gin.Context) {
	tenantID, _, ok := contextIDs(c)
	if !ok {
		return
	}

	page, pageSize := parsePaginationDisbursement(c)
	filters := domain.DisbursementFilters{
		Page:     page,
		PageSize: pageSize,
		Q:        c.Query("q"),
	}

	if s := c.Query("status"); s != "" {
		st := domain.DisbursementStatus(s)
		filters.Status = &st
	}
	if pt := c.Query("payee_type"); pt != "" {
		ptt := domain.PayeeType(pt)
		filters.PayeeType = &ptt
	}
	if pid := c.Query("payee_id"); pid != "" {
		id, parseErr := sharedDomain.ParseID(pid)
		if parseErr != nil {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_PAYEE_ID", "payee_id must be a valid UUID", nil)
			return
		}
		filters.PayeeID = &id
	}
	if m := c.Query("method"); m != "" {
		method := domain.DisbursementMethod(m)
		filters.Method = &method
	}
	if df := c.Query("date_from"); df != "" {
		t, parseErr := time.Parse(time.RFC3339, df)
		if parseErr == nil {
			filters.DateFrom = &t
		}
	}
	if dt := c.Query("date_to"); dt != "" {
		t, parseErr := time.Parse(time.RFC3339, dt)
		if parseErr == nil {
			filters.DateTo = &t
		}
	}

	items, total, svcErr := h.service.List(c.Request.Context(), filters, tenantID)
	if svcErr != nil {
		mapDisbursementError(c, svcErr)
		return
	}

	responses := make([]dto.DisbursementResponse, 0, len(items))
	for _, d := range items {
		responses = append(responses, dto.DisbursementToResponse(d))
	}

	totalPages := 0
	if pageSize > 0 {
		totalPages = int((total + int64(pageSize) - 1) / int64(pageSize))
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Disbursements retrieved successfully", dto.DisbursementListResponse{
		Items:       responses,
		Total:       total,
		Page:        page,
		PageSize:    pageSize,
		TotalPages:  totalPages,
		HasNext:     page < totalPages,
		HasPrevious: page > 1,
	})
}

// ─── GET /api/v1/disbursements/kpis ──────────────────────────────────────────

// GetKPIs returns aggregated KPI counts and totals for the disbursement center.
//
// Phase 1: computes KPIs by calling List per status with a large page cap and
// aggregating in the handler. A Phase-2 optimisation should push this into a
// single aggregate SQL query when the endpoint becomes a hot path.
//
// @Summary Get disbursement KPIs
// @Description Aggregated counts and amounts per workflow stage for the disbursement center dashboard
// @Tags Disbursements
// @Produce json
// @Success 200 {object} presentation.SuccessResponse{data=dto.DisbursementKPIResponse}
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /api/v1/disbursements/kpis [get]
func (h *DisbursementHandler) GetKPIs(c *gin.Context) {
	tenantID, _, ok := contextIDs(c)
	if !ok {
		return
	}

	ctx := c.Request.Context()
	kpi := dto.DisbursementKPIResponse{}

	// Each KPI bucket counts rows AWAITING the named action — i.e. rows in the
	// state immediately BEFORE the action would transition them forward. Example:
	// "PendingValidation" counts rows in status=Confirmed (already confirmed,
	// next action is Validate), NOT status=Validated (which is the terminal
	// success state and counts as "done", not "pending").
	statusBuckets := []struct {
		status domain.DisbursementStatus
		setFn  func(count int, total int64)
	}{
		{
			// Awaiting signature → still in draft, no one has requested signature yet.
			domain.DisbursementStatusDraft,
			func(n int, t int64) { kpi.PendingSignatureCount = n; kpi.PendingSignatureTotal = t },
		},
		{
			// To deposit → signature requested, awaiting bank deposit.
			domain.DisbursementStatusPendingSignature,
			func(n int, t int64) { kpi.PendingDepositCount = n; kpi.PendingDepositTotal = t },
		},
		{
			// To confirm → deposit posted, awaiting confirmation from bank.
			domain.DisbursementStatusDeposited,
			func(n int, t int64) { kpi.PendingConfirmationCount = n; kpi.PendingConfirmationTotal = t },
		},
		{
			// To validate → confirmed, awaiting final operator validation.
			domain.DisbursementStatusConfirmed,
			func(n int, t int64) { kpi.PendingValidationCount = n; kpi.PendingValidationTotal = t },
		},
	}

	dominantCurrency := "XOF"
	var maxTotal int64

	for _, bucket := range statusBuckets {
		st := bucket.status
		filters := domain.DisbursementFilters{
			Status:   &st,
			Page:     1,
			PageSize: 100,
		}
		items, total, err := h.service.List(ctx, filters, tenantID)
		if err != nil {
			mapDisbursementError(c, err)
			return
		}
		// Sum amounts for this bucket.
		var bucketTotal int64
		for _, d := range items {
			bucketTotal += d.Amount.Amount
			if d.Amount.Amount > maxTotal {
				maxTotal = d.Amount.Amount
				if d.Amount.Currency != "" {
					dominantCurrency = d.Amount.Currency
				}
			}
		}
		bucket.setFn(int(total), bucketTotal)
	}

	// Due within 7 days: all non-terminal disbursements (simple Phase-1 proxy
	// since there is no explicit due_date field yet — count pending_signature items
	// created in the last 30 days as due soon). Phase 2 should introduce a proper
	// due_date column.
	sevenDaysAgo := time.Now().UTC().Add(-7 * 24 * time.Hour)
	pendingSig := domain.DisbursementStatusPendingSignature
	recentFilters := domain.DisbursementFilters{
		Status:   &pendingSig,
		DateFrom: &sevenDaysAgo,
		Page:     1,
		PageSize: 100,
	}
	recentItems, recentTotal, err := h.service.List(ctx, recentFilters, tenantID)
	if err != nil {
		mapDisbursementError(c, err)
		return
	}
	var dueTotal int64
	for _, d := range recentItems {
		dueTotal += d.Amount.Amount
	}
	kpi.DueWithin7dCount = int(recentTotal)
	kpi.DueWithin7dTotal = dueTotal
	kpi.Currency = dominantCurrency

	presentation.SendSuccessResponse(c, http.StatusOK, "Disbursement KPIs retrieved successfully", kpi)
}

// ─── GET /api/v1/disbursements/cleared-funds ─────────────────────────────────

// GetClearedFunds returns the derived per-owner "cleared funds" balance
// (F2b-B scaffold): rent collected minus prior payouts, computed from
// financial.ledger_entries. Purely observational — available independently
// of whether the DisbursementClearanceGateEnabled flag is on.
// @Summary Get an owner's cleared-funds balance
// @Description Derived balance (rent collected minus prior payouts) for one owner, computed from the ledger
// @Tags Disbursements
// @Produce json
// @Param owner_id query string true "Owner UUID"
// @Success 200 {object} presentation.SuccessResponse{data=dto.OwnerClearedFundsResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /api/v1/disbursements/cleared-funds [get]
func (h *DisbursementHandler) GetClearedFunds(c *gin.Context) {
	tenantID, _, ok := contextIDs(c)
	if !ok {
		return
	}

	ownerIDStr := c.Query("owner_id")
	if ownerIDStr == "" {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "MISSING_OWNER_ID", "owner_id query parameter is required", nil)
		return
	}
	ownerID, parseErr := sharedDomain.ParseID(ownerIDStr)
	if parseErr != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_OWNER_ID", "owner_id must be a valid UUID", nil)
		return
	}

	if h.clearedFundsReader == nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "cleared-funds reader is not configured", nil)
		return
	}

	cf, svcErr := h.clearedFundsReader.ClearedFundsForOwner(c.Request.Context(), ownerID, tenantID)
	if svcErr != nil {
		mapDisbursementError(c, svcErr)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Owner cleared funds retrieved successfully", dto.OwnerClearedFundsResponse{
		OwnerID:   ownerID.String(),
		Available: dto.MoneyToResponse(cf.Available),
		Collected: dto.MoneyToResponse(cf.Collected),
		PaidOut:   dto.MoneyToResponse(cf.PaidOut),
	})
}

// ─── GET /api/v1/disbursements/:id ───────────────────────────────────────────

// GetByID retrieves a single disbursement.
// @Summary Get disbursement by ID
// @Description Retrieve a single disbursement by its UUID
// @Tags Disbursements
// @Produce json
// @Param id path string true "Disbursement UUID"
// @Success 200 {object} presentation.SuccessResponse{data=dto.DisbursementResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /api/v1/disbursements/{id} [get]
func (h *DisbursementHandler) GetByID(c *gin.Context) {
	tenantID, _, ok := contextIDs(c)
	if !ok {
		return
	}

	id, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_ID", "id must be a valid UUID", nil)
		return
	}

	disbursement, svcErr := h.service.GetByID(c.Request.Context(), id, tenantID)
	if svcErr != nil {
		mapDisbursementError(c, svcErr)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Disbursement retrieved successfully", dto.DisbursementToResponse(disbursement))
}

// ─── PATCH /api/v1/disbursements/:id ─────────────────────────────────────────

// Patch applies either a state-machine transition or a draft-field edit.
//
// The body dispatcher works as follows:
//   - If action is present → Transition (state machine). Edit fields must be absent.
//   - If action is absent  → Draft-edit. At least one edit field must be present.
//   - If both action AND edit fields are present → 400 BODY_MIXES_TRANSITION_AND_EDIT.
//
// @Summary Patch a disbursement
// @Description Apply a state-machine transition (action) or draft field edits to a disbursement
// @Tags Disbursements
// @Accept json
// @Produce json
// @Param id      path string                        true "Disbursement UUID"
// @Param request body dto.PatchDisbursementRequest  true "Patch request"
// @Success 200 {object} presentation.SuccessResponse{data=dto.DisbursementResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 409 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /api/v1/disbursements/{id} [patch]
func (h *DisbursementHandler) Patch(c *gin.Context) {
	tenantID, userID, ok := contextIDs(c)
	if !ok {
		return
	}

	id, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_ID", "id must be a valid UUID", nil)
		return
	}

	var req dto.PatchDisbursementRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	// Guard: mixing modes is rejected.
	if req.Action != nil && req.HasEditFields() {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
			"BODY_MIXES_TRANSITION_AND_EDIT",
			"the request body must not combine action (transition) with amount/notes/destination_id (edit fields)",
			nil)
		return
	}

	if req.Action != nil {
		h.applyTransition(c, id, req, tenantID, userID)
		return
	}

	// Edit mode.
	if !req.HasEditFields() {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
			"EMPTY_PATCH",
			"provide at least one of: action, amount, notes, destination_id",
			nil)
		return
	}
	h.applyDraftEdit(c, id, req, tenantID, userID)
}

// applyTransition handles the action-mode branch of Patch.
func (h *DisbursementHandler) applyTransition(
	c *gin.Context,
	id sharedDomain.ID,
	req dto.PatchDisbursementRequest,
	tenantID, userID sharedDomain.ID,
) {
	action := services.TransitionAction(*req.Action)

	payload := services.TransitionPayload{
		Reason:                req.Reason,
		DepositReference:      req.DepositReference,
		ConfirmationReference: req.ConfirmationReference,
	}

	if req.DepositDocumentID != nil {
		docID, parseErr := sharedDomain.ParseID(*req.DepositDocumentID)
		if parseErr != nil {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_DEPOSIT_DOCUMENT_ID", "deposit_document_id must be a valid UUID", nil)
			return
		}
		payload.DepositDocumentID = &docID
	}

	if req.ConfirmationDocumentID != nil {
		docID, parseErr := sharedDomain.ParseID(*req.ConfirmationDocumentID)
		if parseErr != nil {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_CONFIRMATION_DOCUMENT_ID", "confirmation_document_id must be a valid UUID", nil)
			return
		}
		payload.ConfirmationDocumentID = &docID
	}

	// Per-action payload validation at the handler layer (belt-and-braces
	// before the service does its own check). At least one of {doc_id,
	// reference} must be present so the deposit / confirmation is traceable.
	switch action {
	case services.ActionMarkDeposited:
		if payload.DepositDocumentID == nil && payload.DepositReference == "" {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
				"MISSING_DEPOSIT_REFERENCE",
				"deposit_document_id or deposit_reference is required for the mark_deposited action", nil)
			return
		}
	case services.ActionConfirm:
		if payload.ConfirmationDocumentID == nil && payload.ConfirmationReference == "" {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
				"MISSING_CONFIRMATION_REFERENCE",
				"confirmation_document_id or confirmation_reference is required for the confirm action", nil)
			return
		}
	}

	disbursement, svcErr := h.service.Transition(c.Request.Context(), id, action, payload, tenantID, userID)
	if svcErr != nil {
		mapDisbursementError(c, svcErr)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Disbursement updated successfully", dto.DisbursementToResponse(disbursement))
}

// applyDraftEdit handles the edit-mode branch of Patch.
func (h *DisbursementHandler) applyDraftEdit(
	c *gin.Context,
	id sharedDomain.ID,
	req dto.PatchDisbursementRequest,
	tenantID, userID sharedDomain.ID,
) {
	edits := services.UpdateDraftFields{
		Notes: req.Notes,
	}

	if req.Amount != nil {
		m := moneyDTOToMoney(*req.Amount)
		edits.Amount = &m
	}

	if req.DestinationID != nil {
		destID, parseErr := sharedDomain.ParseID(*req.DestinationID)
		if parseErr != nil {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_DESTINATION_ID", "destination_id must be a valid UUID", nil)
			return
		}
		edits.DestinationID = &destID
	}

	disbursement, svcErr := h.service.UpdateDraft(c.Request.Context(), id, edits, tenantID, userID)
	if svcErr != nil {
		mapDisbursementError(c, svcErr)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Disbursement updated successfully", dto.DisbursementToResponse(disbursement))
}

// ─── Internal pagination helper ───────────────────────────────────────────────

// parsePaginationDisbursement reads page and page_size from query params.
// Defaults: page=1, page_size=25. Cap: page_size ≤ 100.
func parsePaginationDisbursement(c *gin.Context) (page, pageSize int) {
	page = 1
	pageSize = 25

	if p, err := strconv.Atoi(c.Query("page")); err == nil && p >= 1 {
		page = p
	}
	if ps, err := strconv.Atoi(c.Query("page_size")); err == nil && ps >= 1 {
		if ps > 100 {
			ps = 100
		}
		pageSize = ps
	}
	return
}

// ─── Internal money helper ────────────────────────────────────────────────────

// moneyDTOToMoney converts a dto.MoneyDTO to sharedDomain.Money.
// The DTO Amount is in major units (float64); we convert to minor units using
// the ISO 4217 exponent (XOF exponent=0, USD exponent=2, etc.).
func moneyDTOToMoney(m dto.MoneyDTO) sharedDomain.Money {
	exp := sharedDomain.GetCurrencyExponent(m.Currency)
	multiplier := float64(1)
	for i := 0; i < exp; i++ {
		multiplier *= 10
	}
	minorUnits := int64(m.Amount * multiplier)
	return sharedDomain.NewMoneyFromMinorUnits(minorUnits, m.Currency)
}

// ─── Internal string helper ───────────────────────────────────────────────────

// toUpperSnake converts a domain error type (lowercase_snake) to an
// UPPER_SNAKE code for API error responses.
func toUpperSnake(s string) string {
	out := make([]byte, 0, len(s))
	for i := 0; i < len(s); i++ {
		ch := s[i]
		if ch >= 'a' && ch <= 'z' {
			ch = ch - 'a' + 'A'
		}
		out = append(out, ch)
	}
	return string(out)
}

// ─── Payments ─────────────────────────────────────────────────────────────────

// ListPayments lists the payments of a payout with what is paid and still owed.
// @Summary List disbursement payments
// @Tags Disbursements
// @Produce json
// @Param id path string true "Disbursement ID"
// @Success 200 {object} presentation.SuccessResponse{data=dto.DisbursementPaymentsResponse}
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /api/v1/disbursements/{id}/payments [get]
func (h *DisbursementHandler) ListPayments(c *gin.Context) {
	tenantID, _, ok := contextIDs(c)
	if !ok {
		return
	}
	id, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_ID", "id must be a valid UUID", nil)
		return
	}
	d, err := h.service.GetByID(c.Request.Context(), id, tenantID)
	if err != nil {
		mapDisbursementError(c, err)
		return
	}
	ps, err := h.service.ListPayments(c.Request.Context(), id, tenantID)
	if err != nil {
		mapDisbursementError(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Disbursement payments retrieved successfully", dto.DisbursementPaymentsToResponse(d, ps))
}

// CreatePayment records one payment against a signed payout. A payout can be
// paid in several payments; it is deposited when they add up to its amount.
// @Summary Record a disbursement payment
// @Tags Disbursements
// @Accept json
// @Produce json
// @Param id path string true "Disbursement ID"
// @Param request body dto.RecordDisbursementPaymentRequest true "Payment"
// @Success 201 {object} presentation.SuccessResponse{data=dto.RecordDisbursementPaymentResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 409 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /api/v1/disbursements/{id}/payments [post]
func (h *DisbursementHandler) CreatePayment(c *gin.Context) {
	tenantID, userID, ok := contextIDs(c)
	if !ok {
		return
	}
	id, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_ID", "id must be a valid UUID", nil)
		return
	}
	var req dto.RecordDisbursementPaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error(), nil)
		return
	}
	in := domain.PaymentInput{
		Amount:        moneyDTOToMoney(req.Amount),
		Channel:       req.Channel,
		ChannelDetail: req.ChannelDetail,
		RecipientType: domain.PaymentRecipient(req.RecipientType),
		RecipientName: req.RecipientName,
		Reference:     req.Reference,
	}
	if req.PaidAt != "" {
		paidAt, perr := dto.ParseFlexibleDate(req.PaidAt)
		if perr != nil {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_PAID_AT", "paid_at must be RFC3339 or YYYY-MM-DD", nil)
			return
		}
		in.PaidAt = paidAt
	}
	if req.DocumentID != nil {
		docID, derr := sharedDomain.ParseID(*req.DocumentID)
		if derr != nil {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_DOCUMENT_ID", "document_id must be a valid UUID", nil)
			return
		}
		in.DocumentID = &docID
	}
	d, p, err := h.service.RecordPayment(c.Request.Context(), id, in, tenantID, userID)
	if err != nil {
		mapDisbursementError(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusCreated, "Disbursement payment recorded successfully", dto.RecordDisbursementPaymentResponse{
		Payment:      dto.DisbursementPaymentToResponse(p),
		Disbursement: dto.DisbursementToResponse(d),
	})
}
