package handlers

// Tests for the P1 Wave 5 compatibility shim on
// POST /api/v1/accounts/owners/{id}/ledger/payouts.
//
// Coverage:
//   - Legacy path (disbursementService = nil) still calls ownerAccountService.PostPayout
//     and returns 201 with the OwnerAccount response.
//   - Shim path (disbursementService wired): calling the endpoint results in
//     disbursementService.Create being called with payee_type=owner, followed by
//     Transition(request_signature) and Transition(mark_deposited).
//   - Shim path: final response is still 201 with a non-empty body.

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/financial/application/services"
	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// ─── Mock OwnerAccountService that supports GetAccount with an OwnerID ────────

type shimMockOwnerAccountService struct {
	ownerID    sharedDomain.ID
	accountID  sharedDomain.ID
	getErr     error
	postPayoutCalled bool
	postPayoutErr    error
}

func (m *shimMockOwnerAccountService) OpenAccount(ctx context.Context, req services.CreateOwnerAccountRequest, tenantID, userID sharedDomain.ID) (*services.OwnerAccountResponse, error) {
	return nil, nil
}
func (m *shimMockOwnerAccountService) GetAccount(ctx context.Context, id, tenantID sharedDomain.ID) (*services.OwnerAccountResponse, error) {
	if m.getErr != nil {
		return nil, m.getErr
	}
	acct, err := domain.NewOwnerAccount(m.ownerID, tenantID, tenantID, "XOF", "percentage", 10.0, "Test Owner", "", "")
	if err != nil {
		return nil, err
	}
	return &services.OwnerAccountResponse{Account: acct}, nil
}
func (m *shimMockOwnerAccountService) GetAccountByOwner(ctx context.Context, ownerID, tenantID sharedDomain.ID) (*services.OwnerAccountResponse, error) {
	return nil, nil
}
func (m *shimMockOwnerAccountService) ListAllAccounts(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) (*services.OwnerAccountListResponse, error) {
	return &services.OwnerAccountListResponse{}, nil
}
func (m *shimMockOwnerAccountService) ListAccountsByStatus(ctx context.Context, status domain.OwnerAccountStatus, tenantID sharedDomain.ID, limit, offset int) (*services.OwnerAccountListResponse, error) {
	return &services.OwnerAccountListResponse{}, nil
}
func (m *shimMockOwnerAccountService) ListPendingPayout(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) (*services.OwnerAccountListResponse, error) {
	return &services.OwnerAccountListResponse{}, nil
}
func (m *shimMockOwnerAccountService) ListOwnerAccountsFiltered(ctx context.Context, tenantID sharedDomain.ID, filters domain.OwnerAccountFilters, limit, offset int) (*services.OwnerAccountListResponse, error) {
	return &services.OwnerAccountListResponse{}, nil
}
func (m *shimMockOwnerAccountService) GetTotalOwed(ctx context.Context, tenantID sharedDomain.ID) (sharedDomain.Money, error) {
	return sharedDomain.Money{}, nil
}
func (m *shimMockOwnerAccountService) CountByStatus(ctx context.Context, tenantID sharedDomain.ID) (map[domain.OwnerAccountStatus]int64, error) {
	return nil, nil
}
func (m *shimMockOwnerAccountService) CountAll(ctx context.Context, tenantID sharedDomain.ID) (int64, error) {
	return 0, nil
}
func (m *shimMockOwnerAccountService) GetEntries(ctx context.Context, accountID, tenantID sharedDomain.ID, limit, offset int) ([]*domain.LedgerEntry, int64, error) {
	return nil, 0, nil
}
func (m *shimMockOwnerAccountService) PostCredit(ctx context.Context, req services.PostCreditRequest, tenantID, postedBy sharedDomain.ID) (*domain.LedgerEntry, error) {
	return nil, nil
}
func (m *shimMockOwnerAccountService) PostDebit(ctx context.Context, req services.PostDebitRequest, tenantID, postedBy sharedDomain.ID) (*domain.LedgerEntry, error) {
	return nil, nil
}
func (m *shimMockOwnerAccountService) PostPayout(ctx context.Context, req services.PostPayoutRequest, tenantID, postedBy sharedDomain.ID) (*services.OwnerAccountResponse, error) {
	m.postPayoutCalled = true
	if m.postPayoutErr != nil {
		return nil, m.postPayoutErr
	}
	acct, err := domain.NewOwnerAccount(m.ownerID, tenantID, tenantID, "XOF", "percentage", 10.0, "Test Owner", "", "")
	if err != nil {
		return nil, err
	}
	return &services.OwnerAccountResponse{Account: acct}, nil
}
func (m *shimMockOwnerAccountService) HasNoManagedProperties(ctx context.Context, ownerID, tenantID sharedDomain.ID) (bool, error) {
	return false, nil
}
func (m *shimMockOwnerAccountService) GetOwnerLifecycle(ctx context.Context, ownerID, tenantID sharedDomain.ID) (domain.OwnerLifecycle, error) {
	return domain.OwnerLifecycleActive, nil
}

// ─── Mock DisbursementService that records calls ──────────────────────────────

type recordingDisbursementService struct {
	createdRequests    []services.CreateDisbursementRequest
	transitionActions  []services.TransitionAction
	transitionPayloads []services.TransitionPayload
	updateDraftCalled  bool

	createdDisbursement *domain.Disbursement
	createErr           error
	transitionErr       error
}

func newRecordingDisbursementService() *recordingDisbursementService {
	tenantID := testTenantID()
	ownerID := sharedDomain.NewID()
	disb := &domain.Disbursement{
		AggregateRoot: sharedDomain.NewAggregateRoot(sharedDomain.NewID(), tenantID, ownerID),
		PayeeType:     domain.PayeeTypeOwner,
		PayeeID:       ownerID,
		Amount:        sharedDomain.Money{Amount: 540000, Currency: "XOF"},
		Method:        domain.DisbursementMethodBankTransfer,
		Status:        domain.DisbursementStatusDraft,
	}
	return &recordingDisbursementService{createdDisbursement: disb}
}

func (r *recordingDisbursementService) Create(ctx context.Context, req services.CreateDisbursementRequest, tenantID, userID sharedDomain.ID) (*domain.Disbursement, error) {
	if r.createErr != nil {
		return nil, r.createErr
	}
	r.createdRequests = append(r.createdRequests, req)
	return r.createdDisbursement, nil
}

func (r *recordingDisbursementService) GetByID(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.Disbursement, error) {
	return r.createdDisbursement, nil
}

func (r *recordingDisbursementService) List(ctx context.Context, filters domain.DisbursementFilters, tenantID sharedDomain.ID) ([]*domain.Disbursement, int64, error) {
	return []*domain.Disbursement{r.createdDisbursement}, 1, nil
}

func (r *recordingDisbursementService) Transition(ctx context.Context, id sharedDomain.ID, action services.TransitionAction, payload services.TransitionPayload, tenantID, userID sharedDomain.ID) (*domain.Disbursement, error) {
	if r.transitionErr != nil {
		return nil, r.transitionErr
	}
	r.transitionActions = append(r.transitionActions, action)
	r.transitionPayloads = append(r.transitionPayloads, payload)
	// Advance the status so subsequent reads see the progression.
	switch action {
	case services.ActionRequestSignature:
		r.createdDisbursement.Status = domain.DisbursementStatusPendingSignature
	case services.ActionMarkDeposited:
		r.createdDisbursement.Status = domain.DisbursementStatusDeposited
	}
	return r.createdDisbursement, nil
}

func (r *recordingDisbursementService) RecordPayment(ctx context.Context, id sharedDomain.ID, in domain.PaymentInput, tenantID, userID sharedDomain.ID) (*domain.Disbursement, *domain.DisbursementPayment, error) {
	return nil, nil, nil
}

func (r *recordingDisbursementService) ListPayments(ctx context.Context, id, tenantID sharedDomain.ID) ([]*domain.DisbursementPayment, error) {
	return nil, nil
}

func (r *recordingDisbursementService) UpdateDraft(ctx context.Context, id sharedDomain.ID, edits services.UpdateDraftFields, tenantID, userID sharedDomain.ID) (*domain.Disbursement, error) {
	r.updateDraftCalled = true
	return r.createdDisbursement, nil
}

// ─── Router setup for compat-shim tests ──────────────────────────────────────

func setupPayoutShimRouter(ownerSvc *shimMockOwnerAccountService, disbSvc DisbursementServiceInterface) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	handler := NewAccountHandler(nil, ownerSvc, nil, nil)
	if disbSvc != nil {
		handler.WithDisbursementService(disbSvc)
	}

	tenantID, _ := sharedDomain.ParseID("550e8400-e29b-41d4-a716-446655440001")
	userID, _ := sharedDomain.ParseID("550e8400-e29b-41d4-a716-446655440002")

	api := r.Group("/api/v1")
	api.Use(func(c *gin.Context) {
		c.Set("tenant_id", tenantID)
		c.Set("user_id", userID)
		c.Next()
	})

	ownerRoutes := api.Group("/accounts/owners")
	ownerRoutes.POST("/:id/ledger/payouts", handler.PostOwnerPayout)

	return r
}

func makePayoutRequest(t *testing.T, r *gin.Engine, accountID string, body map[string]interface{}) *httptest.ResponseRecorder {
	t.Helper()
	b, err := json.Marshal(body)
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodPost,
		fmt.Sprintf("/api/v1/accounts/owners/%s/ledger/payouts", accountID),
		bytes.NewReader(b),
	)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

// ─── Test: legacy path unaffected when disbursementService is nil ────────────

// TestPostOwnerPayout_LegacyPath_CallsPostPayoutDirectly asserts that when
// disbursementService is nil the handler delegates to ownerAccountService.PostPayout
// (the pre-shim code path). Existing callers see no behaviour change.
func TestPostOwnerPayout_LegacyPath_CallsPostPayoutDirectly(t *testing.T) {
	ownerID := sharedDomain.NewID()
	accountID := sharedDomain.NewID()

	ownerSvc := &shimMockOwnerAccountService{
		ownerID:   ownerID,
		accountID: accountID,
	}
	// No disbursement service — legacy path.
	r := setupPayoutShimRouter(ownerSvc, nil)

	w := makePayoutRequest(t, r, accountID.String(), map[string]interface{}{
		"amount":   500000,
		"currency": "XOF",
		"notes":    "legacy test payout",
	})

	assert.Equal(t, http.StatusCreated, w.Code, "legacy path must return 201")
	assert.True(t, ownerSvc.postPayoutCalled, "PostPayout must be called on the owner service")

	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, true, resp["success"], "response must have success=true")
}

// TestPostOwnerPayout_LegacyPath_MissingAmount asserts that a missing amount
// still returns 400 — validation is unchanged from the legacy path.
func TestPostOwnerPayout_LegacyPath_MissingAmount(t *testing.T) {
	ownerID := sharedDomain.NewID()
	accountID := sharedDomain.NewID()

	ownerSvc := &shimMockOwnerAccountService{
		ownerID:   ownerID,
		accountID: accountID,
	}
	r := setupPayoutShimRouter(ownerSvc, nil)

	w := makePayoutRequest(t, r, accountID.String(), map[string]interface{}{
		"currency": "XOF",
	})

	assert.Equal(t, http.StatusBadRequest, w.Code, "missing amount must return 400")
	assert.False(t, ownerSvc.postPayoutCalled, "PostPayout must NOT be called when validation fails")
}

// ─── Test: shim path creates disbursement and drives lifecycle ────────────────

// TestPostOwnerPayout_CompatShim_CreatesDisbursement is the primary Wave 5 test.
// It asserts that when disbursementService is injected:
//   - disbursementService.Create is called with payee_type=owner and the correct amount.
//   - Two Transition calls follow: request_signature then mark_deposited.
//   - mark_deposited receives a non-nil DepositDocumentID (the sentinel UUID).
//   - The HTTP response is still 201 with a non-empty body (compat contract preserved).
func TestPostOwnerPayout_CompatShim_CreatesDisbursement(t *testing.T) {
	ownerID := sharedDomain.NewID()
	accountID := sharedDomain.NewID()

	ownerSvc := &shimMockOwnerAccountService{
		ownerID:   ownerID,
		accountID: accountID,
	}
	disbSvc := newRecordingDisbursementService()
	// Override the disbursement's payeeID to match the ownerID returned by GetAccount.
	disbSvc.createdDisbursement.PayeeID = ownerID

	r := setupPayoutShimRouter(ownerSvc, disbSvc)

	w := makePayoutRequest(t, r, accountID.String(), map[string]interface{}{
		"amount":          540000,
		"currency":        "XOF",
		"payout_reference": "REF-2026-001",
		"notes":           "owner payout via shim",
	})

	assert.Equal(t, http.StatusCreated, w.Code, "shim path must return 201")

	// PostPayout on the owner service must NOT be called — the shim bypasses it.
	assert.False(t, ownerSvc.postPayoutCalled,
		"legacy PostPayout must not be called when shim is active")

	// disbursementService.Create must have been called exactly once.
	require.Len(t, disbSvc.createdRequests, 1, "exactly one disbursement must be created")
	createReq := disbSvc.createdRequests[0]
	assert.Equal(t, "owner", createReq.PayeeType, "payee_type must be 'owner'")
	assert.Equal(t, ownerID, createReq.PayeeID, "payee_id must be the resolved ownerID")
	assert.Equal(t, int64(540000), createReq.Amount.Amount, "amount must match the request")
	assert.Equal(t, "XOF", createReq.Amount.Currency, "currency must match the request")
	assert.Equal(t, "bank_transfer", createReq.Method, "method must default to bank_transfer")
	assert.Contains(t, createReq.Notes, "REF-2026-001", "notes must carry the payout_reference")

	// Two transitions must fire in order.
	require.Len(t, disbSvc.transitionActions, 2, "two transitions must be called (request_signature + mark_deposited)")
	assert.Equal(t, services.ActionRequestSignature, disbSvc.transitionActions[0],
		"first transition must be request_signature")
	assert.Equal(t, services.ActionMarkDeposited, disbSvc.transitionActions[1],
		"second transition must be mark_deposited")

	// mark_deposited must carry a non-nil sentinel DepositDocumentID.
	depositPayload := disbSvc.transitionPayloads[1]
	require.NotNil(t, depositPayload.DepositDocumentID,
		"mark_deposited must carry a sentinel DepositDocumentID")

	// UpdateDraft (notes annotation) must have been called.
	assert.True(t, disbSvc.updateDraftCalled, "UpdateDraft must be called to annotate notes")

	// Response body must be valid JSON with success=true.
	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, true, resp["success"], "response must have success=true")
}

// TestPostOwnerPayout_CompatShim_AccountNotFound asserts that a missing owner
// account returns 404 even when the shim is active.
func TestPostOwnerPayout_CompatShim_AccountNotFound(t *testing.T) {
	ownerID := sharedDomain.NewID()
	accountID := sharedDomain.NewID()

	ownerSvc := &shimMockOwnerAccountService{
		ownerID: ownerID,
		getErr:  sharedDomain.NewNotFoundError("owner_account", accountID.String()),
	}
	disbSvc := newRecordingDisbursementService()
	r := setupPayoutShimRouter(ownerSvc, disbSvc)

	w := makePayoutRequest(t, r, accountID.String(), map[string]interface{}{
		"amount":   100000,
		"currency": "XOF",
	})

	assert.Equal(t, http.StatusNotFound, w.Code,
		"missing owner account must yield 404 even with shim wired")
	assert.Empty(t, disbSvc.createdRequests,
		"disbursement must NOT be created when account lookup fails")
}

// TestPostOwnerPayout_CompatShim_InvalidAccountID asserts that a malformed UUID
// in the path still returns 400.
func TestPostOwnerPayout_CompatShim_InvalidAccountID(t *testing.T) {
	ownerID := sharedDomain.NewID()
	ownerSvc := &shimMockOwnerAccountService{ownerID: ownerID}
	disbSvc := newRecordingDisbursementService()
	r := setupPayoutShimRouter(ownerSvc, disbSvc)

	b, _ := json.Marshal(map[string]interface{}{"amount": 100000})
	req := httptest.NewRequest(http.MethodPost,
		"/api/v1/accounts/owners/not-a-uuid/ledger/payouts",
		bytes.NewReader(b),
	)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}
