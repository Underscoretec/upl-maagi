package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/financial/application/services"
	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// --- Mock Service Implementations ---

type MockRenterAccountService struct {
	account  *domain.RenterAccount
	accounts []*domain.RenterAccount
	total    int64
	counts   map[domain.RenterAccountStatus]int64
	money    sharedDomain.Money
	err      error
}

func (m *MockRenterAccountService) CreateRenterAccount(ctx context.Context, req services.CreateRenterAccountRequest, tenantID, userID sharedDomain.ID) (*services.RenterAccountResponse, error) {
	if m.err != nil {
		return nil, m.err
	}
	account, err := domain.NewRenterAccount(
		req.RenterID, req.LeaseID, req.PropertyID, req.OwnerID, tenantID, userID,
		req.UnitID, req.SecurityDeposit, req.Currency,
		req.RenterName, req.RenterEmail, req.RenterPhone,
	)
	if err != nil {
		return nil, err
	}
	return &services.RenterAccountResponse{Account: account}, nil
}

func (m *MockRenterAccountService) GetRenterAccount(ctx context.Context, id, tenantID sharedDomain.ID) (*services.RenterAccountResponse, error) {
	if m.err != nil {
		return nil, m.err
	}
	return &services.RenterAccountResponse{Account: m.account}, nil
}

func (m *MockRenterAccountService) GetRenterAccountByLease(ctx context.Context, leaseID, tenantID sharedDomain.ID) (*services.RenterAccountResponse, error) {
	if m.err != nil {
		return nil, m.err
	}
	return &services.RenterAccountResponse{Account: m.account}, nil
}

func (m *MockRenterAccountService) ListAllRenterAccounts(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) (*services.RenterAccountListResponse, error) {
	if m.err != nil {
		return nil, m.err
	}
	return &services.RenterAccountListResponse{Accounts: m.accounts, Total: m.total}, nil
}

func (m *MockRenterAccountService) ListRenterAccountsByStatus(ctx context.Context, status domain.RenterAccountStatus, tenantID sharedDomain.ID, limit, offset int) (*services.RenterAccountListResponse, error) {
	if m.err != nil {
		return nil, m.err
	}
	return &services.RenterAccountListResponse{Accounts: m.accounts, Total: m.total}, nil
}

func (m *MockRenterAccountService) ListRenterAccountsByProperty(ctx context.Context, propertyID, tenantID sharedDomain.ID, limit, offset int) (*services.RenterAccountListResponse, error) {
	if m.err != nil {
		return nil, m.err
	}
	return &services.RenterAccountListResponse{Accounts: m.accounts, Total: m.total}, nil
}

func (m *MockRenterAccountService) ListInArrears(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) (*services.RenterAccountListResponse, error) {
	if m.err != nil {
		return nil, m.err
	}
	return &services.RenterAccountListResponse{Accounts: m.accounts, Total: m.total}, nil
}

func (m *MockRenterAccountService) ListAwaitingRefund(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) (*services.RenterAccountListResponse, error) {
	if m.err != nil {
		return nil, m.err
	}
	return &services.RenterAccountListResponse{Accounts: m.accounts, Total: m.total}, nil
}

func (m *MockRenterAccountService) ListOverdueRefunds(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) (*services.RenterAccountListResponse, error) {
	if m.err != nil {
		return nil, m.err
	}
	return &services.RenterAccountListResponse{Accounts: m.accounts, Total: m.total}, nil
}

func (m *MockRenterAccountService) GetTotalOutstanding(ctx context.Context, tenantID sharedDomain.ID) (sharedDomain.Money, error) {
	return m.money, m.err
}

func (m *MockRenterAccountService) CountByStatus(ctx context.Context, tenantID sharedDomain.ID) (map[domain.RenterAccountStatus]int64, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.counts, nil
}

func (m *MockRenterAccountService) CountAll(ctx context.Context, tenantID sharedDomain.ID) (int64, error) {
	if m.err != nil {
		return 0, m.err
	}
	var total int64
	for _, c := range m.counts {
		total += c
	}
	return total, nil
}

func (m *MockRenterAccountService) InitiateSettlement(ctx context.Context, accountID, tenantID sharedDomain.ID, dueDate time.Time) (*services.RenterAccountResponse, error) {
	if m.err != nil {
		return nil, m.err
	}
	return &services.RenterAccountResponse{Account: m.account}, nil
}

func (m *MockRenterAccountService) CompleteSettlement(ctx context.Context, accountID, tenantID sharedDomain.ID) (*services.RenterAccountResponse, error) {
	if m.err != nil {
		return nil, m.err
	}
	return &services.RenterAccountResponse{Account: m.account}, nil
}

func (m *MockRenterAccountService) WriteOffAccount(ctx context.Context, accountID, tenantID, approvedBy sharedDomain.ID, reason string) (*services.RenterAccountResponse, error) {
	if m.err != nil {
		return nil, m.err
	}
	return &services.RenterAccountResponse{Account: m.account}, nil
}

func (m *MockRenterAccountService) EscalateToCollections(ctx context.Context, accountID, tenantID sharedDomain.ID, reason string) (*services.RenterAccountResponse, error) {
	if m.err != nil {
		return nil, m.err
	}
	return &services.RenterAccountResponse{Account: m.account}, nil
}

func (m *MockRenterAccountService) ListRenterAccountsFiltered(ctx context.Context, tenantID sharedDomain.ID, filters domain.RenterAccountFilters, limit, offset int) (*services.RenterAccountListResponse, error) {
	if m.err != nil {
		return nil, m.err
	}
	return &services.RenterAccountListResponse{Accounts: m.accounts, Total: m.total}, nil
}

type MockLedgerService struct {
	entry   *domain.LedgerEntry
	entries []*domain.LedgerEntry
	total   int64
	err     error
}

func (m *MockLedgerService) PostChargeToRenter(ctx context.Context, req services.PostChargeToRenterRequest, tenantID, postedBy sharedDomain.ID) (*domain.LedgerEntry, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.entry, nil
}

func (m *MockLedgerService) PostPaymentToRenter(ctx context.Context, req services.PostPaymentToRenterRequest, tenantID, postedBy sharedDomain.ID) (*domain.LedgerEntry, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.entry, nil
}

func (m *MockLedgerService) GetAccountLedger(ctx context.Context, accountID, tenantID sharedDomain.ID, limit, offset int) ([]*domain.LedgerEntry, int64, error) {
	if m.err != nil {
		return nil, 0, m.err
	}
	return m.entries, m.total, nil
}

func (m *MockLedgerService) GetAccountLedgerByDateRange(ctx context.Context, accountID, tenantID sharedDomain.ID, from, to time.Time, limit, offset int) ([]*domain.LedgerEntry, int64, error) {
	if m.err != nil {
		return nil, 0, m.err
	}
	return m.entries, m.total, nil
}

func (m *MockLedgerService) GetTransactionEntries(ctx context.Context, transactionID, tenantID sharedDomain.ID) ([]*domain.LedgerEntry, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.entries, nil
}

func (m *MockLedgerService) PostRentPaymentDoubleEntry(ctx context.Context, req services.PostRentPaymentDoubleEntryRequest, tenantID, postedBy sharedDomain.ID) (*services.DoubleEntryResult, error) {
	if m.err != nil {
		return nil, m.err
	}
	return &services.DoubleEntryResult{
		RenterEntry: m.entry,
		OwnerEntry:  m.entry,
	}, nil
}

func (m *MockLedgerService) PostBatchRenterEntries(ctx context.Context, req services.BatchLedgerRequest, tenantID, postedBy sharedDomain.ID) (*services.BatchLedgerResponse, error) {
	if m.err != nil {
		return nil, m.err
	}
	return &services.BatchLedgerResponse{
		TotalCount:   len(req.Entries),
		SuccessCount: len(req.Entries),
		FailureCount: 0,
		TotalAmount:  sharedDomain.NewMoneyFromMinorUnits(0, "XOF"),
		Results:      []services.BatchEntryResult{},
	}, nil
}

func (m *MockLedgerService) PostBatchOwnerEntries(ctx context.Context, req services.BatchLedgerRequest, tenantID, postedBy sharedDomain.ID) (*services.BatchLedgerResponse, error) {
	if m.err != nil {
		return nil, m.err
	}
	return &services.BatchLedgerResponse{
		TotalCount:   len(req.Entries),
		SuccessCount: len(req.Entries),
		FailureCount: 0,
		TotalAmount:  sharedDomain.NewMoneyFromMinorUnits(0, "XOF"),
		Results:      []services.BatchEntryResult{},
	}, nil
}

func (m *MockLedgerService) ListEntries(ctx context.Context, accountID, tenantID sharedDomain.ID, filters domain.LedgerEntryFilters, limit, offset int) ([]*domain.LedgerEntry, int64, error) {
	if m.err != nil {
		return nil, 0, m.err
	}
	return m.entries, m.total, nil
}

// --- MockOwnerAccountService for P7 badge tests ---

type MockOwnerAccountService struct {
	listResp              *services.OwnerAccountListResponse
	hasNoManagedPropsResult bool
	hasNoManagedPropsErr    error
	err                     error
}

func (m *MockOwnerAccountService) OpenAccount(ctx context.Context, req services.CreateOwnerAccountRequest, tenantID, userID sharedDomain.ID) (*services.OwnerAccountResponse, error) {
	return nil, m.err
}
func (m *MockOwnerAccountService) GetAccount(ctx context.Context, id, tenantID sharedDomain.ID) (*services.OwnerAccountResponse, error) {
	return nil, m.err
}
func (m *MockOwnerAccountService) GetAccountByOwner(ctx context.Context, ownerID, tenantID sharedDomain.ID) (*services.OwnerAccountResponse, error) {
	return nil, m.err
}
func (m *MockOwnerAccountService) ListAllAccounts(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) (*services.OwnerAccountListResponse, error) {
	if m.err != nil {
		return nil, m.err
	}
	if m.listResp != nil {
		return m.listResp, nil
	}
	return &services.OwnerAccountListResponse{Accounts: nil, Total: 0}, nil
}
func (m *MockOwnerAccountService) ListAccountsByStatus(ctx context.Context, status domain.OwnerAccountStatus, tenantID sharedDomain.ID, limit, offset int) (*services.OwnerAccountListResponse, error) {
	if m.err != nil {
		return nil, m.err
	}
	if m.listResp != nil {
		return m.listResp, nil
	}
	return &services.OwnerAccountListResponse{Accounts: nil, Total: 0}, nil
}
func (m *MockOwnerAccountService) ListPendingPayout(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) (*services.OwnerAccountListResponse, error) {
	return &services.OwnerAccountListResponse{}, m.err
}
func (m *MockOwnerAccountService) GetTotalOwed(ctx context.Context, tenantID sharedDomain.ID) (sharedDomain.Money, error) {
	return sharedDomain.Money{}, m.err
}
func (m *MockOwnerAccountService) CountByStatus(ctx context.Context, tenantID sharedDomain.ID) (map[domain.OwnerAccountStatus]int64, error) {
	return nil, m.err
}
func (m *MockOwnerAccountService) CountAll(ctx context.Context, tenantID sharedDomain.ID) (int64, error) {
	return 0, m.err
}
func (m *MockOwnerAccountService) GetEntries(ctx context.Context, accountID, tenantID sharedDomain.ID, limit, offset int) ([]*domain.LedgerEntry, int64, error) {
	return nil, 0, m.err
}
func (m *MockOwnerAccountService) PostCredit(ctx context.Context, req services.PostCreditRequest, tenantID, postedBy sharedDomain.ID) (*domain.LedgerEntry, error) {
	return nil, m.err
}
func (m *MockOwnerAccountService) PostDebit(ctx context.Context, req services.PostDebitRequest, tenantID, postedBy sharedDomain.ID) (*domain.LedgerEntry, error) {
	return nil, m.err
}
func (m *MockOwnerAccountService) PostPayout(ctx context.Context, req services.PostPayoutRequest, tenantID, postedBy sharedDomain.ID) (*services.OwnerAccountResponse, error) {
	return nil, m.err
}
func (m *MockOwnerAccountService) HasNoManagedProperties(ctx context.Context, ownerID, tenantID sharedDomain.ID) (bool, error) {
	return m.hasNoManagedPropsResult, m.hasNoManagedPropsErr
}
func (m *MockOwnerAccountService) GetOwnerLifecycle(ctx context.Context, ownerID, tenantID sharedDomain.ID) (domain.OwnerLifecycle, error) {
	return domain.OwnerLifecycleActive, nil
}

func (m *MockOwnerAccountService) ListOwnerAccountsFiltered(ctx context.Context, tenantID sharedDomain.ID, filters domain.OwnerAccountFilters, limit, offset int) (*services.OwnerAccountListResponse, error) {
	if m.err != nil {
		return nil, m.err
	}
	if m.listResp != nil {
		return m.listResp, nil
	}
	return &services.OwnerAccountListResponse{Accounts: nil, Total: 0}, nil
}

// --- Test Setup ---

func setupAccountTestRouter(renterSvc *MockRenterAccountService, ledgerSvc *MockLedgerService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()

	handler := NewAccountHandler(renterSvc, nil, nil, ledgerSvc)

	tenantID, _ := sharedDomain.ParseID("550e8400-e29b-41d4-a716-446655440001")
	userID, _ := sharedDomain.ParseID("550e8400-e29b-41d4-a716-446655440002")

	api := router.Group("/api/v1")
	api.Use(func(c *gin.Context) {
		c.Set("tenant_id", tenantID)
		c.Set("user_id", userID)
		c.Next()
	})

	accounts := api.Group("/accounts/renters")
	{
		accounts.POST("", handler.CreateRenterAccount)
		accounts.GET("", handler.ListRenterAccounts)
		accounts.GET("/stats", handler.GetRenterAccountStats)
		accounts.GET("/:id", handler.GetRenterAccount)
		accounts.POST("/:id/initiate-settlement", handler.InitiateSettlement)
		accounts.POST("/:id/complete-settlement", handler.CompleteSettlement)
		accounts.POST("/:id/write-off", handler.WriteOffAccount)
		accounts.POST("/:id/escalate", handler.EscalateToCollections)
		accounts.POST("/:id/ledger/charges", handler.PostCharge)
		accounts.POST("/:id/ledger/payments", handler.PostPayment)
		accounts.GET("/:id/ledger", handler.GetAccountLedger)
	}

	return router
}

func makeAccountTestEntry(t *testing.T) *domain.LedgerEntry {
	t.Helper()
	entry, err := domain.NewLedgerEntry(
		sharedDomain.NewID(), domain.AccountTypeRenter, domain.LedgerEntryTypeCharge,
		"rent", "Monthly rent",
		sharedDomain.NewMoneyFromMinorUnits(100000, "XOF"),
		sharedDomain.NewMoneyFromMinorUnits(100000, "XOF"),
		sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(),
		time.Now().UTC(),
	)
	require.NoError(t, err)
	return entry
}

func makeAccountTestAccount(t *testing.T) *domain.RenterAccount {
	t.Helper()
	account, err := domain.NewRenterAccount(
		sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(),
		sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(),
		nil, sharedDomain.NewMoneyFromMinorUnits(500000, "XOF"),
		"XOF", "Test Renter", "test@example.com", "+225001234",
	)
	require.NoError(t, err)
	return account
}

// --- Tests ---

func TestAccountHandler_CreateRenterAccount(t *testing.T) {
	renterSvc := &MockRenterAccountService{}
	ledgerSvc := &MockLedgerService{}
	router := setupAccountTestRouter(renterSvc, ledgerSvc)

	body := `{
		"renter_id": "550e8400-e29b-41d4-a716-446655440010",
		"lease_id": "550e8400-e29b-41d4-a716-446655440011",
		"property_id": "550e8400-e29b-41d4-a716-446655440012",
		"owner_id": "550e8400-e29b-41d4-a716-446655440013",
		"security_deposit": 500000,
		"currency": "XOF",
		"renter_name": "Test Renter"
	}`

	req, _ := http.NewRequest("POST", "/api/v1/accounts/renters", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	var resp map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.True(t, resp["success"].(bool))
}

func TestAccountHandler_CreateRenterAccount_MissingFields(t *testing.T) {
	renterSvc := &MockRenterAccountService{}
	ledgerSvc := &MockLedgerService{}
	router := setupAccountTestRouter(renterSvc, ledgerSvc)

	body := `{"renter_name": "Missing required fields"}`
	req, _ := http.NewRequest("POST", "/api/v1/accounts/renters", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestAccountHandler_GetRenterAccount(t *testing.T) {
	account := makeAccountTestAccount(t)
	renterSvc := &MockRenterAccountService{account: account}
	ledgerSvc := &MockLedgerService{}
	router := setupAccountTestRouter(renterSvc, ledgerSvc)

	req, _ := http.NewRequest("GET", "/api/v1/accounts/renters/"+account.GetID().String(), nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.True(t, resp["success"].(bool))
}

func TestAccountHandler_GetRenterAccount_NotFound(t *testing.T) {
	renterSvc := &MockRenterAccountService{
		err: sharedDomain.NewNotFoundError("renter_account", "not found"),
	}
	ledgerSvc := &MockLedgerService{}
	router := setupAccountTestRouter(renterSvc, ledgerSvc)

	req, _ := http.NewRequest("GET", "/api/v1/accounts/renters/550e8400-e29b-41d4-a716-446655440099", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestAccountHandler_GetRenterAccount_InvalidID(t *testing.T) {
	renterSvc := &MockRenterAccountService{}
	ledgerSvc := &MockLedgerService{}
	router := setupAccountTestRouter(renterSvc, ledgerSvc)

	req, _ := http.NewRequest("GET", "/api/v1/accounts/renters/invalid-uuid", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestAccountHandler_ListRenterAccounts_Default(t *testing.T) {
	account := makeAccountTestAccount(t)
	renterSvc := &MockRenterAccountService{
		accounts: []*domain.RenterAccount{account},
		total:    1,
	}
	ledgerSvc := &MockLedgerService{}
	router := setupAccountTestRouter(renterSvc, ledgerSvc)

	req, _ := http.NewRequest("GET", "/api/v1/accounts/renters", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.True(t, resp["success"].(bool))

	data := resp["data"].(map[string]interface{})
	assert.Equal(t, float64(1), data["total_count"])
}

func TestAccountHandler_ListRenterAccounts_WithStatus(t *testing.T) {
	renterSvc := &MockRenterAccountService{
		accounts: []*domain.RenterAccount{},
		total:    0,
	}
	ledgerSvc := &MockLedgerService{}
	router := setupAccountTestRouter(renterSvc, ledgerSvc)

	req, _ := http.NewRequest("GET", "/api/v1/accounts/renters?status=in_arrears", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestAccountHandler_GetRenterAccountStats(t *testing.T) {
	renterSvc := &MockRenterAccountService{
		counts: map[domain.RenterAccountStatus]int64{
			domain.RenterAccountStatusCurrent:   5,
			domain.RenterAccountStatusInArrears: 2,
		},
		money: sharedDomain.NewMoneyFromMinorUnits(250000, "XOF"),
	}
	ledgerSvc := &MockLedgerService{}
	router := setupAccountTestRouter(renterSvc, ledgerSvc)

	req, _ := http.NewRequest("GET", "/api/v1/accounts/renters/stats", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.True(t, resp["success"].(bool))
}

func TestAccountHandler_InitiateSettlement(t *testing.T) {
	account := makeAccountTestAccount(t)
	renterSvc := &MockRenterAccountService{account: account}
	ledgerSvc := &MockLedgerService{}
	router := setupAccountTestRouter(renterSvc, ledgerSvc)

	body := `{"settlement_due_date": "2026-03-15"}`
	req, _ := http.NewRequest("POST", "/api/v1/accounts/renters/"+account.GetID().String()+"/initiate-settlement", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestAccountHandler_InitiateSettlement_InvalidDate(t *testing.T) {
	account := makeAccountTestAccount(t)
	renterSvc := &MockRenterAccountService{account: account}
	ledgerSvc := &MockLedgerService{}
	router := setupAccountTestRouter(renterSvc, ledgerSvc)

	body := `{"settlement_due_date": "not-a-date"}`
	req, _ := http.NewRequest("POST", "/api/v1/accounts/renters/"+account.GetID().String()+"/initiate-settlement", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestAccountHandler_CompleteSettlement(t *testing.T) {
	account := makeAccountTestAccount(t)
	renterSvc := &MockRenterAccountService{account: account}
	ledgerSvc := &MockLedgerService{}
	router := setupAccountTestRouter(renterSvc, ledgerSvc)

	req, _ := http.NewRequest("POST", "/api/v1/accounts/renters/"+account.GetID().String()+"/complete-settlement", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestAccountHandler_WriteOff(t *testing.T) {
	account := makeAccountTestAccount(t)
	renterSvc := &MockRenterAccountService{account: account}
	ledgerSvc := &MockLedgerService{}
	router := setupAccountTestRouter(renterSvc, ledgerSvc)

	body := `{"reason": "Bad debt - uncollectible"}`
	req, _ := http.NewRequest("POST", "/api/v1/accounts/renters/"+account.GetID().String()+"/write-off", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestAccountHandler_WriteOff_MissingReason(t *testing.T) {
	renterSvc := &MockRenterAccountService{}
	ledgerSvc := &MockLedgerService{}
	router := setupAccountTestRouter(renterSvc, ledgerSvc)

	body := `{}`
	req, _ := http.NewRequest("POST", "/api/v1/accounts/renters/550e8400-e29b-41d4-a716-446655440010/write-off", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestAccountHandler_EscalateToCollections(t *testing.T) {
	account := makeAccountTestAccount(t)
	renterSvc := &MockRenterAccountService{account: account}
	ledgerSvc := &MockLedgerService{}
	router := setupAccountTestRouter(renterSvc, ledgerSvc)

	body := `{"reason": "Non-payment after 60 days"}`
	req, _ := http.NewRequest("POST", "/api/v1/accounts/renters/"+account.GetID().String()+"/escalate", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestAccountHandler_PostCharge(t *testing.T) {
	entry := makeAccountTestEntry(t)
	renterSvc := &MockRenterAccountService{}
	ledgerSvc := &MockLedgerService{entry: entry}
	router := setupAccountTestRouter(renterSvc, ledgerSvc)

	body := `{
		"amount": 100000,
		"description": "Monthly rent charge",
		"category": "rent"
	}`

	accountID := sharedDomain.NewID()
	req, _ := http.NewRequest("POST", "/api/v1/accounts/renters/"+accountID.String()+"/ledger/charges", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	var resp map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.True(t, resp["success"].(bool))
}

func TestAccountHandler_PostCharge_MissingDescription(t *testing.T) {
	renterSvc := &MockRenterAccountService{}
	ledgerSvc := &MockLedgerService{}
	router := setupAccountTestRouter(renterSvc, ledgerSvc)

	body := `{"amount": 100000}`
	accountID := sharedDomain.NewID()
	req, _ := http.NewRequest("POST", "/api/v1/accounts/renters/"+accountID.String()+"/ledger/charges", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestAccountHandler_PostPayment(t *testing.T) {
	entry := makeAccountTestEntry(t)
	renterSvc := &MockRenterAccountService{}
	ledgerSvc := &MockLedgerService{entry: entry}
	router := setupAccountTestRouter(renterSvc, ledgerSvc)

	body := `{
		"amount": 100000,
		"description": "Rent payment received",
		"category": "rent_payment"
	}`

	accountID := sharedDomain.NewID()
	req, _ := http.NewRequest("POST", "/api/v1/accounts/renters/"+accountID.String()+"/ledger/payments", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
}

func TestAccountHandler_GetAccountLedger(t *testing.T) {
	entry := makeAccountTestEntry(t)
	renterSvc := &MockRenterAccountService{}
	ledgerSvc := &MockLedgerService{
		entries: []*domain.LedgerEntry{entry},
		total:   1,
	}
	router := setupAccountTestRouter(renterSvc, ledgerSvc)

	accountID := sharedDomain.NewID()
	req, _ := http.NewRequest("GET", "/api/v1/accounts/renters/"+accountID.String()+"/ledger", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.True(t, resp["success"].(bool))

	data := resp["data"].(map[string]interface{})
	assert.Equal(t, float64(1), data["total_count"])
}

func TestAccountHandler_GetAccountLedger_WithDateRange(t *testing.T) {
	renterSvc := &MockRenterAccountService{}
	ledgerSvc := &MockLedgerService{
		entries: []*domain.LedgerEntry{},
		total:   0,
	}
	router := setupAccountTestRouter(renterSvc, ledgerSvc)

	accountID := sharedDomain.NewID()
	req, _ := http.NewRequest("GET", "/api/v1/accounts/renters/"+accountID.String()+"/ledger?from_date=2026-01-01&to_date=2026-02-28", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestAccountHandler_GetAccountLedger_InvalidDateFormat(t *testing.T) {
	renterSvc := &MockRenterAccountService{}
	ledgerSvc := &MockLedgerService{}
	router := setupAccountTestRouter(renterSvc, ledgerSvc)

	accountID := sharedDomain.NewID()
	req, _ := http.NewRequest("GET", "/api/v1/accounts/renters/"+accountID.String()+"/ledger?from_date=not-a-date", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestAccountHandler_NoAuthContext(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()

	renterSvc := &MockRenterAccountService{}
	ledgerSvc := &MockLedgerService{}
	handler := NewAccountHandler(renterSvc, nil, nil, ledgerSvc)

	// No auth middleware — missing tenant_id/user_id
	router.GET("/api/v1/accounts/renters/stats", handler.GetRenterAccountStats)

	req, _ := http.NewRequest("GET", "/api/v1/accounts/renters/stats", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

// --- P7: Ledger filter tests ---

func setupP7FilterRouter(ledgerSvc *MockLedgerService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()

	renterSvc := &MockRenterAccountService{}
	handler := NewAccountHandler(renterSvc, nil, nil, ledgerSvc)

	tenantID, _ := sharedDomain.ParseID("550e8400-e29b-41d4-a716-446655440001")
	userID, _ := sharedDomain.ParseID("550e8400-e29b-41d4-a716-446655440002")

	api := router.Group("/api/v1")
	api.Use(func(c *gin.Context) {
		c.Set("tenant_id", tenantID)
		c.Set("user_id", userID)
		c.Next()
	})

	api.GET("/accounts/:id/ledger/filtered", handler.GetAccountLedgerFiltered)
	return router
}

func TestP7_GetAccountLedgerFiltered_NoFilters(t *testing.T) {
	entry := makeAccountTestEntry(t)
	ledgerSvc := &MockLedgerService{entries: []*domain.LedgerEntry{entry}, total: 1}
	router := setupP7FilterRouter(ledgerSvc)

	accountID := sharedDomain.NewID()
	req, _ := http.NewRequest("GET", "/api/v1/accounts/"+accountID.String()+"/ledger/filtered", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.True(t, resp["success"].(bool))
	data := resp["data"].(map[string]interface{})
	assert.Equal(t, float64(1), data["total_count"])
}

func TestP7_GetAccountLedgerFiltered_DateFromOnly(t *testing.T) {
	entry := makeAccountTestEntry(t)
	ledgerSvc := &MockLedgerService{entries: []*domain.LedgerEntry{entry}, total: 1}
	router := setupP7FilterRouter(ledgerSvc)

	accountID := sharedDomain.NewID()
	req, _ := http.NewRequest("GET", "/api/v1/accounts/"+accountID.String()+"/ledger/filtered?date_from=2026-01-01", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestP7_GetAccountLedgerFiltered_DateRangeValid(t *testing.T) {
	entry := makeAccountTestEntry(t)
	ledgerSvc := &MockLedgerService{entries: []*domain.LedgerEntry{entry}, total: 1}
	router := setupP7FilterRouter(ledgerSvc)

	accountID := sharedDomain.NewID()
	req, _ := http.NewRequest("GET",
		"/api/v1/accounts/"+accountID.String()+"/ledger/filtered?date_from=2026-01-01&date_to=2026-12-31", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestP7_GetAccountLedgerFiltered_DateRangeInvalid_Returns400(t *testing.T) {
	ledgerSvc := &MockLedgerService{}
	router := setupP7FilterRouter(ledgerSvc)

	accountID := sharedDomain.NewID()
	// date_from after date_to
	req, _ := http.NewRequest("GET",
		"/api/v1/accounts/"+accountID.String()+"/ledger/filtered?date_from=2026-12-31&date_to=2026-01-01", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestP7_GetAccountLedgerFiltered_InvalidDateFrom_Returns400(t *testing.T) {
	ledgerSvc := &MockLedgerService{}
	router := setupP7FilterRouter(ledgerSvc)

	accountID := sharedDomain.NewID()
	req, _ := http.NewRequest("GET",
		"/api/v1/accounts/"+accountID.String()+"/ledger/filtered?date_from=not-a-date", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestP7_GetAccountLedgerFiltered_InvalidPropertyID_Returns400(t *testing.T) {
	ledgerSvc := &MockLedgerService{}
	router := setupP7FilterRouter(ledgerSvc)

	accountID := sharedDomain.NewID()
	req, _ := http.NewRequest("GET",
		"/api/v1/accounts/"+accountID.String()+"/ledger/filtered?property_id=not-a-uuid", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestP7_GetAccountLedgerFiltered_ValidPropertyID(t *testing.T) {
	entry := makeAccountTestEntry(t)
	ledgerSvc := &MockLedgerService{entries: []*domain.LedgerEntry{entry}, total: 1}
	router := setupP7FilterRouter(ledgerSvc)

	accountID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()
	req, _ := http.NewRequest("GET",
		"/api/v1/accounts/"+accountID.String()+"/ledger/filtered?property_id="+propertyID.String(), nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestP7_GetAccountLedgerFiltered_ValidEntryType(t *testing.T) {
	entry := makeAccountTestEntry(t)
	ledgerSvc := &MockLedgerService{entries: []*domain.LedgerEntry{entry}, total: 1}
	router := setupP7FilterRouter(ledgerSvc)

	accountID := sharedDomain.NewID()
	for _, et := range []string{"rent_payment", "commission", "payout", "opening_balance", "adjustment"} {
		req, _ := http.NewRequest("GET",
			"/api/v1/accounts/"+accountID.String()+"/ledger/filtered?entry_type="+et, nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code, "entry_type=%s should be accepted", et)
	}
}

func TestP7_GetAccountLedgerFiltered_InvalidEntryType_Returns400(t *testing.T) {
	ledgerSvc := &MockLedgerService{}
	router := setupP7FilterRouter(ledgerSvc)

	accountID := sharedDomain.NewID()
	req, _ := http.NewRequest("GET",
		"/api/v1/accounts/"+accountID.String()+"/ledger/filtered?entry_type=unknown_type", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, "INVALID_ENTRY_TYPE", resp["code"])
}

func TestP7_GetAccountLedgerFiltered_ValidSource(t *testing.T) {
	entry := makeAccountTestEntry(t)
	ledgerSvc := &MockLedgerService{entries: []*domain.LedgerEntry{entry}, total: 1}
	router := setupP7FilterRouter(ledgerSvc)

	accountID := sharedDomain.NewID()
	for _, src := range []string{"import", "manual", "system"} {
		req, _ := http.NewRequest("GET",
			"/api/v1/accounts/"+accountID.String()+"/ledger/filtered?source="+src, nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code, "source=%s should be accepted", src)
	}
}

func TestP7_GetAccountLedgerFiltered_InvalidSource_Returns400(t *testing.T) {
	ledgerSvc := &MockLedgerService{}
	router := setupP7FilterRouter(ledgerSvc)

	accountID := sharedDomain.NewID()
	req, _ := http.NewRequest("GET",
		"/api/v1/accounts/"+accountID.String()+"/ledger/filtered?source=bad_source", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, "INVALID_SOURCE", resp["code"])
}

func TestP7_GetAccountLedgerFiltered_CombinedFilters(t *testing.T) {
	entry := makeAccountTestEntry(t)
	ledgerSvc := &MockLedgerService{entries: []*domain.LedgerEntry{entry}, total: 1}
	router := setupP7FilterRouter(ledgerSvc)

	accountID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()
	url := "/api/v1/accounts/" + accountID.String() + "/ledger/filtered" +
		"?date_from=2026-01-01&date_to=2026-12-31" +
		"&property_id=" + propertyID.String() +
		"&entry_type=rent_payment" +
		"&source=import"
	req, _ := http.NewRequest("GET", url, nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.True(t, resp["success"].(bool))
}

func TestP7_GetAccountLedgerFiltered_InvalidAccountID_Returns400(t *testing.T) {
	ledgerSvc := &MockLedgerService{}
	router := setupP7FilterRouter(ledgerSvc)

	req, _ := http.NewRequest("GET", "/api/v1/accounts/not-a-uuid/ledger/filtered", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

// --- P7: Owner list badge tests ---

func setupP7OwnerListRouter(ownerSvc *MockOwnerAccountService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()

	renterSvc := &MockRenterAccountService{}
	ledgerSvc := &MockLedgerService{}
	handler := NewAccountHandler(renterSvc, ownerSvc, nil, ledgerSvc)

	tenantID, _ := sharedDomain.ParseID("550e8400-e29b-41d4-a716-446655440001")
	userID, _ := sharedDomain.ParseID("550e8400-e29b-41d4-a716-446655440002")

	api := router.Group("/api/v1")
	api.Use(func(c *gin.Context) {
		c.Set("tenant_id", tenantID)
		c.Set("user_id", userID)
		c.Next()
	})

	api.GET("/accounts/owners", handler.ListOwnerAccounts)
	return router
}

func makeOwnerAccount(t *testing.T) *domain.OwnerAccount {
	t.Helper()
	ownerID := sharedDomain.NewID()
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	acct, err := domain.NewOwnerAccount(ownerID, tenantID, userID, "XOF", "percentage", 5.0, "Test Owner", "owner@test.com", "+2250000000")
	require.NoError(t, err)
	return acct
}

func TestP7_ListOwnerAccounts_IncludesHasNoManagedPropertiesBadge(t *testing.T) {
	acct := makeOwnerAccount(t)
	ownerSvc := &MockOwnerAccountService{
		listResp:              &services.OwnerAccountListResponse{Accounts: []*domain.OwnerAccount{acct}, Total: 1},
		hasNoManagedPropsResult: true, // badge = true for this owner
	}
	router := setupP7OwnerListRouter(ownerSvc)

	req, _ := http.NewRequest("GET", "/api/v1/accounts/owners", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.True(t, resp["success"].(bool))

	data := resp["data"].(map[string]interface{})
	accounts := data["accounts"].([]interface{})
	require.Len(t, accounts, 1)

	row := accounts[0].(map[string]interface{})
	// The badge field must be present and reflect the service's return value
	assert.True(t, row["has_no_managed_properties"].(bool))
}

func TestP7_ListOwnerAccounts_BadgeFalseWhenPortfolioExists(t *testing.T) {
	acct := makeOwnerAccount(t)
	ownerSvc := &MockOwnerAccountService{
		listResp:              &services.OwnerAccountListResponse{Accounts: []*domain.OwnerAccount{acct}, Total: 1},
		hasNoManagedPropsResult: false, // owner has properties
	}
	router := setupP7OwnerListRouter(ownerSvc)

	req, _ := http.NewRequest("GET", "/api/v1/accounts/owners", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))

	data := resp["data"].(map[string]interface{})
	accounts := data["accounts"].([]interface{})
	require.Len(t, accounts, 1)
	row := accounts[0].(map[string]interface{})
	assert.False(t, row["has_no_managed_properties"].(bool))
}

func TestP7_ListOwnerAccounts_EmptyList(t *testing.T) {
	ownerSvc := &MockOwnerAccountService{
		listResp: &services.OwnerAccountListResponse{Accounts: nil, Total: 0},
	}
	router := setupP7OwnerListRouter(ownerSvc)

	req, _ := http.NewRequest("GET", "/api/v1/accounts/owners", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.True(t, resp["success"].(bool))
}

func TestP7_ListOwnerAccounts_BadgeErrorContinues(t *testing.T) {
	// When HasNoManagedProperties errors, the list still succeeds — badge defaults to false
	acct := makeOwnerAccount(t)
	ownerSvc := &MockOwnerAccountService{
		listResp:           &services.OwnerAccountListResponse{Accounts: []*domain.OwnerAccount{acct}, Total: 1},
		hasNoManagedPropsErr: fmt.Errorf("repo unavailable"),
	}
	router := setupP7OwnerListRouter(ownerSvc)

	req, _ := http.NewRequest("GET", "/api/v1/accounts/owners", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// List must succeed even if badge resolution errors
	assert.Equal(t, http.StatusOK, w.Code)
	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	data := resp["data"].(map[string]interface{})
	accounts := data["accounts"].([]interface{})
	require.Len(t, accounts, 1)
	row := accounts[0].(map[string]interface{})
	// badge must be false (conservative default) when error occurs
	assert.False(t, row["has_no_managed_properties"].(bool))
}
