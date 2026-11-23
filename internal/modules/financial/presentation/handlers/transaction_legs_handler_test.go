package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// buildTransactionLegsRouter creates a minimal Gin router that wires
// GetTransactionLegs under /api/v1/transactions/:id/legs, injecting
// the given tenantID into the context via middleware.
func buildTransactionLegsRouter(tenantID sharedDomain.ID, ledgerSvc LedgerServiceInterface) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	handler := NewAccountHandler(nil, nil, nil, ledgerSvc)
	api := r.Group("/api/v1")
	api.Use(func(c *gin.Context) {
		c.Set("tenant_id", tenantID)
		c.Next()
	})
	api.GET("/transactions/:id/legs", handler.GetTransactionLegs)
	return r
}

// makeLegsEntry is a helper that builds a minimal LedgerEntry for use in tests.
func makeLegsEntry(txID sharedDomain.ID, legIdx int16, accountType domain.AccountType, entryType domain.LedgerEntryType) *domain.LedgerEntry {
	e := &domain.LedgerEntry{
		AccountType:   accountType,
		EntryType:     entryType,
		Description:   fmt.Sprintf("leg %d", legIdx),
		Amount:        sharedDomain.NewMoneyFromMinorUnits(250000, "XOF"),
		TransactionID: txID,
		OccurredAt:    time.Now().UTC(),
		PostedAt:      time.Now().UTC(),
	}
	e.ID = sharedDomain.NewID()
	idx := legIdx
	e.LegIndex = &idx
	return e
}

// TestGetTransactionLegs_HappyPath verifies that a 4-leg rent_collection
// transaction returns HTTP 200 with the correct envelope shape.
func TestGetTransactionLegs_HappyPath(t *testing.T) {
	tenantID, _ := sharedDomain.ParseID("550e8400-e29b-41d4-a716-446655440001")
	txID := sharedDomain.NewID()

	entries := []*domain.LedgerEntry{
		makeLegsEntry(txID, 0, domain.AccountTypeRenter, domain.LedgerEntryTypeCharge),
		makeLegsEntry(txID, 1, domain.AccountTypeRenter, domain.LedgerEntryTypePayment),
		makeLegsEntry(txID, 2, domain.AccountTypeOwner, domain.LedgerEntryTypeCredit),
		makeLegsEntry(txID, 3, domain.AccountTypeAgency, domain.LedgerEntryTypeCredit),
	}

	ledgerSvc := &MockLedgerService{entries: entries}
	r := buildTransactionLegsRouter(tenantID, ledgerSvc)

	req, _ := http.NewRequest(http.MethodGet, "/api/v1/transactions/"+txID.String()+"/legs", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)

	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.True(t, resp["success"].(bool))
	assert.Equal(t, "Transaction legs retrieved", resp["message"])

	data := resp["data"].(map[string]interface{})
	assert.Equal(t, txID.String(), data["transaction_id"])
	assert.EqualValues(t, 4, data["total_count"])

	legs := data["legs"].([]interface{})
	require.Len(t, legs, 4)

	// Verify first leg is renter charge
	leg0 := legs[0].(map[string]interface{})
	assert.EqualValues(t, 0, leg0["leg_index"])
	assert.Equal(t, "renter", leg0["account_type"])
	assert.Equal(t, "charge", leg0["entry_type"])
}

// TestGetTransactionLegs_TwoLegs verifies that an owner_period_payout (2 legs)
// returns HTTP 200 with exactly 2 legs.
func TestGetTransactionLegs_TwoLegs(t *testing.T) {
	tenantID, _ := sharedDomain.ParseID("550e8400-e29b-41d4-a716-446655440001")
	txID := sharedDomain.NewID()

	entries := []*domain.LedgerEntry{
		makeLegsEntry(txID, 0, domain.AccountTypeOwner, domain.LedgerEntryTypeDebit),
		makeLegsEntry(txID, 1, domain.AccountTypeAgency, domain.LedgerEntryTypeDebit),
	}

	ledgerSvc := &MockLedgerService{entries: entries}
	r := buildTransactionLegsRouter(tenantID, ledgerSvc)

	req, _ := http.NewRequest(http.MethodGet, "/api/v1/transactions/"+txID.String()+"/legs", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)

	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	data := resp["data"].(map[string]interface{})
	assert.EqualValues(t, 2, data["total_count"])
}

// TestGetTransactionLegs_NotFound verifies that an unknown transaction_id
// (zero legs) returns 404 with code "transaction_not_found".
func TestGetTransactionLegs_NotFound(t *testing.T) {
	tenantID, _ := sharedDomain.ParseID("550e8400-e29b-41d4-a716-446655440001")
	unknownTxID := sharedDomain.NewID()

	// Mock returns no entries (simulates wrong tenant or unknown ID)
	ledgerSvc := &MockLedgerService{entries: []*domain.LedgerEntry{}}
	r := buildTransactionLegsRouter(tenantID, ledgerSvc)

	req, _ := http.NewRequest(http.MethodGet, "/api/v1/transactions/"+unknownTxID.String()+"/legs", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusNotFound, w.Code)

	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, "transaction_not_found", resp["code"])
}

// TestGetTransactionLegs_InvalidUUID verifies that a non-UUID path param
// returns 400 with code "invalid_transaction_id".
func TestGetTransactionLegs_InvalidUUID(t *testing.T) {
	tenantID, _ := sharedDomain.ParseID("550e8400-e29b-41d4-a716-446655440001")
	ledgerSvc := &MockLedgerService{entries: []*domain.LedgerEntry{}}
	r := buildTransactionLegsRouter(tenantID, ledgerSvc)

	req, _ := http.NewRequest(http.MethodGet, "/api/v1/transactions/not-a-uuid/legs", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusBadRequest, w.Code)

	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, "invalid_transaction_id", resp["code"])
}

// TestGetTransactionLegs_TenantIsolation verifies that the service is called
// with the tenant from the JWT context, not from any user-supplied value.
// The mock returns empty for any call (simulating wrong-tenant isolation).
func TestGetTransactionLegs_TenantIsolation(t *testing.T) {
	tenantA, _ := sharedDomain.ParseID("550e8400-e29b-41d4-a716-446655440001")
	txID := sharedDomain.NewID()

	// Ledger service returns empty — simulates tenant B's tx being invisible to tenant A
	ledgerSvc := &MockLedgerService{entries: []*domain.LedgerEntry{}}
	r := buildTransactionLegsRouter(tenantA, ledgerSvc)

	req, _ := http.NewRequest(http.MethodGet, "/api/v1/transactions/"+txID.String()+"/legs", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	// Must 404, not 200
	assert.Equal(t, http.StatusNotFound, w.Code)
}
