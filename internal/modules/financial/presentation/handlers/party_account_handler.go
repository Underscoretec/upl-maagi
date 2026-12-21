package handlers

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"

	"maagi/internal/modules/financial/application/services"
	"maagi/internal/modules/financial/domain"
	"maagi/internal/modules/financial/presentation/dto"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
	"maagi/internal/shared/presentation/middleware"
)

// ─── Service interface (allows mocking in tests) ──────────────────────────────

// PartyAccountServiceInterface defines the subset of
// PartyAccountService used by PartyAccountHandler.
type PartyAccountServiceInterface interface {
	Create(ctx context.Context, req services.CreatePartyAccountRequest, tenantID, userID sharedDomain.ID) (*domain.PartyAccount, error)
	GetByID(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.PartyAccount, error)
	ListByHolder(ctx context.Context, holderType domain.HolderType, holderID, tenantID sharedDomain.ID) ([]*domain.PartyAccount, error)
	Update(ctx context.Context, id sharedDomain.ID, edits services.UpdatePartyAccountRequest, tenantID, userID sharedDomain.ID) (*domain.PartyAccount, error)
	Verify(ctx context.Context, id sharedDomain.ID, method string, tenantID, userID sharedDomain.ID) (*domain.PartyAccount, error)
	SoftDelete(ctx context.Context, id, tenantID, userID sharedDomain.ID) error
	ListChanges(ctx context.Context, id, tenantID sharedDomain.ID) ([]*domain.PartyAccountChange, error)
	NumberChangedAt(ctx context.Context, tenantID sharedDomain.ID, ids []sharedDomain.ID) (map[sharedDomain.ID]time.Time, error)
	RevealDetails(ctx context.Context, id, tenantID, userID sharedDomain.ID) (*domain.PartyAccount, error)
}

// ─── Handler ──────────────────────────────────────────────────────────────────

// PartyAccountHandler handles HTTP requests for the PartyAccount resource.
type PartyAccountHandler struct {
	service  PartyAccountServiceInterface
	payments domain.CollectionAccountPaymentReader // GET /:id/payments (WithPaymentReader)
}

// NewPartyAccountHandler creates a new PartyAccountHandler.
func NewPartyAccountHandler(service PartyAccountServiceInterface) *PartyAccountHandler {
	return &PartyAccountHandler{service: service}
}

// ─── Error mapping ────────────────────────────────────────────────────────────

// mapDestinationError converts a service/domain error to the appropriate HTTP
// response code and error code string.
func mapDestinationError(c *gin.Context, err error) {
	if domainErr, ok := err.(*sharedDomain.DomainError); ok {
		switch domainErr.Type {
		case "payment_destination_not_found", "payment_destination_no_primary":
			presentation.SendErrorResponseWithCode(c, http.StatusNotFound, toUpperSnake(string(domainErr.Type)), domainErr.Message, nil)
		case "invalid_payee_type", "invalid_destination_kind",
			"missing_bank_name", "missing_account_number", "missing_account_name",
			"missing_provider", "missing_phone",
			"missing_pickup_location", "missing_contact_name",
			"missing_payable_to", "missing_mailing_address",
			"missing_swift_code", "missing_description",
			"details_marshal_error", "invalid_payee_id",
			"invalid_holder_type", "invalid_holder_id", "invalid_purpose", "invalid_purposes":
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, toUpperSnake(string(domainErr.Type)), domainErr.Message, nil)
		case "payment_destination_duplicate":
			presentation.SendErrorResponseWithCode(c, http.StatusConflict, toUpperSnake(string(domainErr.Type)), domainErr.Message, nil)
		default:
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, toUpperSnake(string(domainErr.Type)), domainErr.Message, nil)
		}
		return
	}
	// Database and driver text never reaches the client.
	slog.ErrorContext(c.Request.Context(), "payment destination request failed", "error", err)
	presentation.SendErrorResponseWithCode(c, http.StatusInternalServerError, "PAYMENT_DESTINATION_UNEXPECTED_ERROR", "An unexpected error occurred", nil)
}

// ─── Agency collection accounts ───────────────────────────────────────────────

// agencyPayeeType is the payee_type of the agency's own collection accounts:
// where renters pay. payee_id must be the caller's agency.
const agencyPayeeType = "agency"

const payeeTypesMessage = "payee_type must be one of: agency, owner, vendor, renter, tax_authority, other"

// resolveHolder maps payee_type/payee_id to the account holder. The agency is
// a holder only for itself.
func resolveHolder(c *gin.Context, payeeType, payeeIDStr string, tenantID sharedDomain.ID) (domain.HolderType, sharedDomain.ID, bool) {
	if payeeType != agencyPayeeType && !domain.IsValidPayeeType(payeeType) {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_PAYEE_TYPE", payeeTypesMessage, nil)
		return "", sharedDomain.ID{}, false
	}
	payeeID, err := sharedDomain.ParseID(payeeIDStr)
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_PAYEE_ID", "payee_id must be a valid UUID", nil)
		return "", sharedDomain.ID{}, false
	}
	if payeeType == agencyPayeeType {
		if payeeID != tenantID {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_PAYEE_ID", "payee_id must be your agency for payee_type agency", nil)
			return "", sharedDomain.ID{}, false
		}
		return domain.HolderTypeAgency, payeeID, true
	}
	return domain.HolderTypeOf(domain.PayeeType(payeeType)), payeeID, true
}

// requireAgencyAdmin: changing where renters pay is limited to agency admins.
func requireAgencyAdmin(c *gin.Context) bool {
	if middleware.CallerIsAgencyAdmin(c) {
		return true
	}
	presentation.SendErrorResponseWithCode(c, http.StatusForbidden, "AGENCY_ADMIN_REQUIRED",
		"Only agency administrators can change the agency's collection accounts", nil)
	return false
}

// guardAgencyAccountWrite loads the account and applies requireAgencyAdmin
// when it belongs to the agency.
func (h *PartyAccountHandler) guardAgencyAccountWrite(c *gin.Context, id, tenantID sharedDomain.ID) bool {
	pd, err := h.service.GetByID(c.Request.Context(), id, tenantID)
	if err != nil {
		mapDestinationError(c, err)
		return false
	}
	if pd.HolderType == domain.HolderTypeAgency {
		return requireAgencyAdmin(c)
	}
	return true
}

// accountResponse is the API view of an account: its numbers
// (domain.MaskedDetailKeys) are masked to their last four characters for
// every account and every caller. The full values are GET /:id/details, a
// recorded read. Documents read the accounts through the service, unmasked.
func accountResponse(pd *domain.PartyAccount) dto.PartyAccountResponse {
	r := dto.PartyAccountToResponse(pd)
	domain.MaskDetails(r.Details)
	return r
}

// accountResponses maps accounts to their API view, with number_changed_at
// (one query for all of them).
func (h *PartyAccountHandler) accountResponses(c *gin.Context, tenantID sharedDomain.ID, items []*domain.PartyAccount) ([]dto.PartyAccountResponse, error) {
	ids := make([]sharedDomain.ID, 0, len(items))
	for _, pd := range items {
		ids = append(ids, pd.ID)
	}
	changed, err := h.service.NumberChangedAt(c.Request.Context(), tenantID, ids)
	if err != nil {
		return nil, err
	}
	out := make([]dto.PartyAccountResponse, 0, len(items))
	for _, pd := range items {
		r := accountResponse(pd)
		if at, ok := changed[pd.ID]; ok {
			s := at.UTC().Format(time.RFC3339)
			r.NumberChangedAt = &s
		}
		out = append(out, r)
	}
	return out, nil
}

// sendAccount answers one account in its API view.
func (h *PartyAccountHandler) sendAccount(c *gin.Context, status int, message string, tenantID sharedDomain.ID, pd *domain.PartyAccount) {
	items, err := h.accountResponses(c, tenantID, []*domain.PartyAccount{pd})
	if err != nil {
		mapDestinationError(c, err)
		return
	}
	presentation.SendSuccessResponse(c, status, message, items[0])
}

func parseOptionalID(c *gin.Context, raw *string, field string) (*sharedDomain.ID, bool) {
	if raw == nil || *raw == "" {
		return nil, true
	}
	id, err := sharedDomain.ParseID(*raw)
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_"+toUpperSnake(field), field+" must be a valid UUID", nil)
		return nil, false
	}
	return &id, true
}

// ─── POST /api/v1/payment-destinations ───────────────────────────────────────

// Create creates a new payment destination.
// @Summary Create a payment destination
// @Description Register a new payment destination (bank account, mobile money, etc.) for a payee
// @Tags PartyAccounts
// @Accept json
// @Produce json
// @Param request body dto.CreatePartyAccountRequest true "Payment destination creation request"
// @Success 201 {object} presentation.SuccessResponse{data=dto.PartyAccountResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /api/v1/payment-destinations [post]
func (h *PartyAccountHandler) Create(c *gin.Context) {
	tenantID, userID, ok := contextIDs(c)
	if !ok {
		return
	}

	var req dto.CreatePartyAccountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	holderType, holderID, ok := resolveHolder(c, req.PayeeType, req.PayeeID, tenantID)
	if !ok {
		return
	}
	if holderType == domain.HolderTypeAgency && !requireAgencyAdmin(c) {
		return
	}
	bankID, ok := parseOptionalID(c, req.BankID, "bank_id")
	if !ok {
		return
	}

	svcReq := services.CreatePartyAccountRequest{
		HolderType:      string(holderType),
		HolderID:        holderID,
		HolderName:      req.PayeeName,
		DestinationKind: req.DestinationKind,
		DisplayLabel:    req.DisplayLabel,
		IsPrimary:       req.IsPrimary,
		Currency:        req.Currency,
		Details:         req.Details,
		Purposes:        req.Purposes,
		BankID:          bankID,
		ShowOnDocuments: req.ShowOnDocuments,
		SortOrder:       req.SortOrder,
		Notes:           req.Notes,
	}

	pd, svcErr := h.service.Create(c.Request.Context(), svcReq, tenantID, userID)
	if svcErr != nil {
		mapDestinationError(c, svcErr)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusCreated, "Payment destination created successfully", accountResponse(pd))
}

// ─── GET /api/v1/payment-destinations ────────────────────────────────────────

// List lists all active payment destinations for a payee.
// Both payee_type and payee_id query parameters are required.
// @Summary List payment destinations for a payee
// @Description List all active payment destinations registered for a specific payee. Account numbers, IBANs, RIB keys and routing numbers are masked to their last 4 characters (GET /payment-destinations/{id}/details shows them, recorded)
// @Tags PartyAccounts
// @Produce json
// @Param payee_type query string true  "Payee type (agency, owner, vendor, renter, tax_authority, other); agency = your agency's collection accounts"
// @Param payee_id   query string true  "Payee UUID"
// @Success 200 {object} presentation.SuccessResponse{data=dto.PartyAccountListResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /api/v1/payment-destinations [get]
func (h *PartyAccountHandler) List(c *gin.Context) {
	tenantID, _, ok := contextIDs(c)
	if !ok {
		return
	}

	payeeTypeStr := c.Query("payee_type")
	payeeIDStr := c.Query("payee_id")

	if payeeTypeStr == "" || payeeIDStr == "" {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
			"MISSING_QUERY_PARAMS",
			"both payee_type and payee_id query parameters are required", nil)
		return
	}

	holderType, holderID, ok := resolveHolder(c, payeeTypeStr, payeeIDStr, tenantID)
	if !ok {
		return
	}

	items, svcErr := h.service.ListByHolder(c.Request.Context(), holderType, holderID, tenantID)
	if svcErr != nil {
		mapDestinationError(c, svcErr)
		return
	}

	responses, err := h.accountResponses(c, tenantID, items)
	if err != nil {
		mapDestinationError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Payment destinations retrieved successfully", dto.PartyAccountListResponse{
		Items: responses,
		Total: len(responses),
	})
}

// ─── GET /api/v1/payment-destinations/:id ────────────────────────────────────

// GetByID retrieves a single payment destination.
// @Summary Get payment destination by ID
// @Description Retrieve a single payment destination by its UUID
// @Tags PartyAccounts
// @Produce json
// @Param id path string true "PartyAccount UUID"
// @Success 200 {object} presentation.SuccessResponse{data=dto.PartyAccountResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /api/v1/payment-destinations/{id} [get]
func (h *PartyAccountHandler) GetByID(c *gin.Context) {
	tenantID, _, ok := contextIDs(c)
	if !ok {
		return
	}

	id, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_ID", "id must be a valid UUID", nil)
		return
	}

	pd, svcErr := h.service.GetByID(c.Request.Context(), id, tenantID)
	if svcErr != nil {
		mapDestinationError(c, svcErr)
		return
	}

	h.sendAccount(c, http.StatusOK, "Payment destination retrieved successfully", tenantID, pd)
}

// ─── PATCH /api/v1/payment-destinations/:id ──────────────────────────────────

// Update updates mutable fields of a payment destination.
// @Summary Update a payment destination
// @Description Update display label, primary flag, or details of a payment destination
// @Tags PartyAccounts
// @Accept json
// @Produce json
// @Param id      path string                              true "PartyAccount UUID"
// @Param request body dto.UpdatePartyAccountRequest true "Update request"
// @Success 200 {object} presentation.SuccessResponse{data=dto.PartyAccountResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /api/v1/payment-destinations/{id} [patch]
// Patch is the canonical PATCH /payment-destinations/:id entrypoint (API item 6).
// The body's optional "action" selects a transition (verify); absent/empty falls
// through to a partial update. Sub-handlers re-read the cached body via
// ShouldBindBodyWith.
func (h *PartyAccountHandler) Patch(c *gin.Context) {
	var peek struct {
		Action string `json:"action"`
	}
	if err := c.ShouldBindBodyWith(&peek, binding.JSON); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}
	switch peek.Action {
	case "":
		h.Update(c)
	case "verify":
		h.Verify(c)
	default:
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid action; expected verify", nil)
	}
}

func (h *PartyAccountHandler) Update(c *gin.Context) {
	tenantID, userID, ok := contextIDs(c)
	if !ok {
		return
	}

	id, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_ID", "id must be a valid UUID", nil)
		return
	}

	var req dto.UpdatePartyAccountRequest
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	bankID, ok := parseOptionalID(c, req.BankID, "bank_id")
	if !ok {
		return
	}
	if !h.guardAgencyAccountWrite(c, id, tenantID) {
		return
	}

	edits := services.UpdatePartyAccountRequest{
		DisplayLabel:    req.DisplayLabel,
		IsPrimary:       req.IsPrimary,
		Details:         req.Details,
		Purposes:        req.Purposes,
		BankID:          bankID,
		ShowOnDocuments: req.ShowOnDocuments,
		SortOrder:       req.SortOrder,
		Notes:           req.Notes,
		Currency:        req.Currency,
	}

	pd, svcErr := h.service.Update(c.Request.Context(), id, edits, tenantID, userID)
	if svcErr != nil {
		mapDestinationError(c, svcErr)
		return
	}

	h.sendAccount(c, http.StatusOK, "Payment destination updated successfully", tenantID, pd)
}

// ─── POST /api/v1/payment-destinations/:id/verify ────────────────────────────

// Verify marks a payment destination as verified.
// Idempotent: calling it on an already-verified destination updates the
// timestamp and verifier but does not return an error.
// @Summary Verify a payment destination
// @Description Mark a payment destination as verified (idempotent)
// @Tags PartyAccounts
// @Accept json
// @Produce json
// @Param id      path string                              true "PartyAccount UUID"
// @Param request body dto.VerifyPartyAccountRequest true "Verification request"
// @Success 200 {object} presentation.SuccessResponse{data=dto.PartyAccountResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /api/v1/payment-destinations/{id}/verify [post]
func (h *PartyAccountHandler) Verify(c *gin.Context) {
	tenantID, userID, ok := contextIDs(c)
	if !ok {
		return
	}

	id, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_ID", "id must be a valid UUID", nil)
		return
	}

	var req dto.VerifyPartyAccountRequest
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	if !h.guardAgencyAccountWrite(c, id, tenantID) {
		return
	}

	pd, svcErr := h.service.Verify(c.Request.Context(), id, req.Method, tenantID, userID)
	if svcErr != nil {
		mapDestinationError(c, svcErr)
		return
	}

	h.sendAccount(c, http.StatusOK, "Payment destination verified successfully", tenantID, pd)
}

// ─── DELETE /api/v1/payment-destinations/:id ─────────────────────────────────

// SoftDelete deactivates a payment destination (soft delete — row retained for audit).
// @Summary Soft-delete a payment destination
// @Description Deactivate a payment destination; the row is retained for audit and snapshot purposes
// @Tags PartyAccounts
// @Produce json
// @Param id path string true "PartyAccount UUID"
// @Success 204
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /api/v1/payment-destinations/{id} [delete]
func (h *PartyAccountHandler) SoftDelete(c *gin.Context) {
	tenantID, userID, ok := contextIDs(c)
	if !ok {
		return
	}

	id, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_ID", "id must be a valid UUID", nil)
		return
	}

	if !h.guardAgencyAccountWrite(c, id, tenantID) {
		return
	}

	if svcErr := h.service.SoftDelete(c.Request.Context(), id, tenantID, userID); svcErr != nil {
		mapDestinationError(c, svcErr)
		return
	}

	c.Status(http.StatusNoContent)
}

// ─── GET /api/v1/payment-destinations/:id/payments ───────────────────────────

// WithPaymentReader enables the list of payments a collection account received.
func (h *PartyAccountHandler) WithPaymentReader(reader domain.CollectionAccountPaymentReader) *PartyAccountHandler {
	h.payments = reader
	return h
}

// collectionAccountPaymentsResponse is what one collection account received
// over a period: the payments to tick off against the bank or operator
// statement, the total received (completed payments) and how many still await
// clearance.
type collectionAccountPaymentsResponse struct {
	AccountID     string                            `json:"account_id"`
	From          string                            `json:"from"`
	To            string                            `json:"to"`
	Items         []domain.CollectionAccountPayment `json:"items"`
	Count         int                               `json:"count"`
	TotalReceived []sharedDomain.Money              `json:"total_received"`
	PendingCount  int                               `json:"pending_count"`
}

// ListPayments lists the payments a collection account received between
// ?from and ?to (YYYY-MM-DD, inclusive; default: the current month).
func (h *PartyAccountHandler) ListPayments(c *gin.Context) {
	tenantID, _, ok := contextIDs(c)
	if !ok {
		return
	}
	if h.payments == nil {
		presentation.SendErrorResponseWithCode(c, http.StatusServiceUnavailable, "PAYMENTS_UNAVAILABLE", "Payments are not available", nil)
		return
	}
	id, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_ID", "id must be a valid UUID", nil)
		return
	}
	now := time.Now().UTC()
	from := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	to := from.AddDate(0, 1, -1)
	for param, target := range map[string]*time.Time{"from": &from, "to": &to} {
		if v := c.Query(param); v != "" {
			d, perr := time.Parse("2006-01-02", v)
			if perr != nil {
				presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_DATE", param+" must be YYYY-MM-DD", nil)
				return
			}
			*target = d
		}
	}
	if to.Before(from) {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_DATE", "to must not be before from", nil)
		return
	}
	// The account must be the caller's (404 otherwise, as for every account route).
	if _, svcErr := h.service.GetByID(c.Request.Context(), id, tenantID); svcErr != nil {
		mapDestinationError(c, svcErr)
		return
	}

	items, err := h.payments.ListByCollectionAccount(c.Request.Context(), tenantID, id, from, to)
	if err != nil {
		mapDestinationError(c, err)
		return
	}
	resp := collectionAccountPaymentsResponse{
		AccountID: id.String(), From: from.Format("2006-01-02"), To: to.Format("2006-01-02"),
		Items: items, Count: len(items), TotalReceived: []sharedDomain.Money{},
	}
	totals := map[string]int64{}
	var currencies []string
	for _, p := range items {
		if p.Status != "completed" {
			resp.PendingCount++
			continue
		}
		if _, seen := totals[p.Amount.Currency]; !seen {
			currencies = append(currencies, p.Amount.Currency)
		}
		totals[p.Amount.Currency] += p.Amount.Amount
	}
	for _, cur := range currencies {
		resp.TotalReceived = append(resp.TotalReceived, sharedDomain.NewMoneyFromMinorUnits(totals[cur], cur))
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Payments retrieved successfully", resp)
}

// ─── GET /api/v1/payment-destinations/:id/history ────────────────────────────

// History lists the changes made to a payment destination, newest first.
// @Summary Change history of a payment destination
// @Description Who created, changed, verified or removed the account, and when, with the fields that changed ({from, to}); account numbers, IBANs and the like are masked to their last 4 characters
// @Tags PartyAccounts
// @Produce json
// @Param id path string true "PartyAccount UUID"
// @Success 200 {object} presentation.SuccessResponse{data=[]dto.PartyAccountChangeResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /api/v1/payment-destinations/{id}/history [get]
func (h *PartyAccountHandler) History(c *gin.Context) {
	tenantID, _, ok := contextIDs(c)
	if !ok {
		return
	}
	id, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_ID", "id must be a valid UUID", nil)
		return
	}
	items, svcErr := h.service.ListChanges(c.Request.Context(), id, tenantID)
	if svcErr != nil {
		mapDestinationError(c, svcErr)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Payment destination history retrieved successfully", dto.PartyAccountChangesToResponse(items))
}

// ─── GET /api/v1/payment-destinations/:id/details ────────────────────────────

// Details shows an account's full numbers. Every call is recorded in the
// account's history (action viewed); when it cannot be recorded, nothing is
// shown. The agency's own collection accounts are shown to agency admins only.
// @Summary Full details of a payment destination
// @Description The account's details unmasked (account number, IBAN, RIB key, routing number). Each call adds a "viewed" entry to the account's history.
// @Tags PartyAccounts
// @Produce json
// @Param id path string true "PartyAccount UUID"
// @Success 200 {object} presentation.SuccessResponse{data=dto.PartyAccountDetailsResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 403 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /api/v1/payment-destinations/{id}/details [get]
func (h *PartyAccountHandler) Details(c *gin.Context) {
	tenantID, userID, ok := contextIDs(c)
	if !ok {
		return
	}
	id, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_ID", "id must be a valid UUID", nil)
		return
	}
	if !h.guardAgencyAccountWrite(c, id, tenantID) {
		return
	}
	pd, svcErr := h.service.RevealDetails(c.Request.Context(), id, tenantID, userID)
	if svcErr != nil {
		mapDestinationError(c, svcErr)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Payment destination details retrieved successfully", dto.PartyAccountDetailsToResponse(pd))
}
