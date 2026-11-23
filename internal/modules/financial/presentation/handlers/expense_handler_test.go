package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/financial/application/services"
	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// mockExpenseService is a hand-written mock of services.ExpenseServiceInterface.
type mockExpenseService struct {
	expense    *domain.Expense
	expenses   []*domain.Expense
	total      int64
	stats      *services.ExpenseStatistics
	err        error
	deleteErr  error
}

func (m *mockExpenseService) Create(_ context.Context, _ services.CreateExpenseRequest, _, _ sharedDomain.ID) (*domain.Expense, error) {
	return m.expense, m.err
}
func (m *mockExpenseService) Update(_ context.Context, _ sharedDomain.ID, _ services.UpdateExpenseRequest, _, _ sharedDomain.ID) (*domain.Expense, error) {
	return m.expense, m.err
}
func (m *mockExpenseService) Delete(_ context.Context, _, _, _ sharedDomain.ID) error {
	return m.deleteErr
}
func (m *mockExpenseService) Submit(_ context.Context, _, _, _ sharedDomain.ID) (*domain.Expense, error) {
	return m.expense, m.err
}
func (m *mockExpenseService) Approve(_ context.Context, _, _, _ sharedDomain.ID) (*domain.Expense, error) {
	return m.expense, m.err
}
func (m *mockExpenseService) Reject(_ context.Context, _ sharedDomain.ID, _ services.RejectExpenseRequest, _, _ sharedDomain.ID) (*domain.Expense, error) {
	return m.expense, m.err
}
func (m *mockExpenseService) MarkPaid(_ context.Context, _ sharedDomain.ID, _ services.MarkExpensePaidRequest, _, _ sharedDomain.ID) (*domain.Expense, error) {
	return m.expense, m.err
}
func (m *mockExpenseService) Void(_ context.Context, _ sharedDomain.ID, _ services.VoidExpenseRequest, _, _ sharedDomain.ID) (*domain.Expense, error) {
	return m.expense, m.err
}
func (m *mockExpenseService) AttachReceipt(_ context.Context, _, _, _, _ sharedDomain.ID) (*domain.Expense, error) {
	return m.expense, m.err
}
func (m *mockExpenseService) RemoveReceipt(_ context.Context, _, _, _, _ sharedDomain.ID) (*domain.Expense, error) {
	return m.expense, m.err
}
func (m *mockExpenseService) GetByID(_ context.Context, _, _ sharedDomain.ID) (*domain.Expense, error) {
	return m.expense, m.err
}
func (m *mockExpenseService) List(_ context.Context, _ sharedDomain.ID, _ domain.ExpenseFilter, _, _ int) ([]*domain.Expense, int64, error) {
	return m.expenses, m.total, m.err
}
func (m *mockExpenseService) GetStatistics(_ context.Context, _ sharedDomain.ID, _, _ time.Time) (*services.ExpenseStatistics, error) {
	return m.stats, m.err
}

// testExpense builds a minimal valid Expense for use in test assertions.
func testExpense(tenantID, createdBy sharedDomain.ID) *domain.Expense {
	e, _ := domain.NewExpense(
		tenantID,
		createdBy,
		domain.CategoryMaintenance,
		"Test expense",
		sharedDomain.Money{Amount: 10000, Currency: "XOF"},
		domain.ExpenseBearerAgency,
		domain.ExpenseSourceManual,
		time.Now().UTC().Add(-24*time.Hour),
	)
	return e
}

// setupExpenseRouter creates a gin engine with the expense handler pre-wired,
// injecting tenant_id and user_id from the provided IDs.
func setupExpenseRouter(svc services.ExpenseServiceInterface, tenantID, userID sharedDomain.ID, withAuth bool) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	h := NewExpenseHandler(svc)

	api := r.Group("/api/v1")
	if withAuth {
		api.Use(func(c *gin.Context) {
			c.Set("tenant_id", tenantID)
			c.Set("user_id", userID)
			c.Next()
		})
	}

	expenses := api.Group("/expenses")
	expenses.POST("", h.CreateExpense)
	expenses.GET("/statistics", h.GetExpenseStatistics)
	expenses.GET("", h.ListExpenses)
	expenses.GET("/:id", h.GetExpense)
	expenses.PATCH("/:id", h.PatchExpense)
	expenses.DELETE("/:id", h.DeleteExpense)
	expenses.POST("/:id/submit", h.SubmitExpense)
	expenses.POST("/:id/approve", h.ApproveExpense)
	expenses.POST("/:id/reject", h.RejectExpense)
	expenses.POST("/:id/mark-paid", h.MarkExpensePaid)
	expenses.POST("/:id/void", h.VoidExpense)
	expenses.POST("/:id/receipts", h.AttachExpenseReceipt)
	expenses.DELETE("/:id/receipts/:file_id", h.RemoveExpenseReceipt)
	return r
}

func expenseTestIDs(t *testing.T) (tenantID, userID, expenseID sharedDomain.ID) {
	t.Helper()
	tenantID, _ = sharedDomain.ParseID("550e8400-e29b-41d4-a716-446655440001")
	userID, _ = sharedDomain.ParseID("550e8400-e29b-41d4-a716-446655440002")
	expenseID, _ = sharedDomain.ParseID("550e8400-e29b-41d4-a716-446655440003")
	return
}

func doRequest(t *testing.T, router *gin.Engine, method, path string, body interface{}) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		require.NoError(t, json.NewEncoder(&buf).Encode(body))
	}
	req, err := http.NewRequest(method, path, &buf)
	require.NoError(t, err)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	return w
}

// ── CreateExpense ──────────────────────────────────────────────────────────────

func TestExpenseHandler_CreateExpense_HappyPath(t *testing.T) {
	tenantID, userID, _ := expenseTestIDs(t)
	e := testExpense(tenantID, userID)
	svc := &mockExpenseService{expense: e}
	router := setupExpenseRouter(svc, tenantID, userID, true)

	body := map[string]interface{}{
		"category":      "maintenance",
		"description":   "Fix the roof",
		"bearer_type":   "agency",
		"incurred_date": time.Now().UTC().Add(-24 * time.Hour).Format(time.RFC3339),
		"amount":        map[string]interface{}{"amount": 100.0, "currency": "XOF"},
	}
	w := doRequest(t, router, http.MethodPost, "/api/v1/expenses", body)
	assert.Equal(t, http.StatusCreated, w.Code)
	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.True(t, resp["success"].(bool))
}

func TestExpenseHandler_CreateExpense_BindError(t *testing.T) {
	tenantID, userID, _ := expenseTestIDs(t)
	router := setupExpenseRouter(&mockExpenseService{}, tenantID, userID, true)

	// Missing required fields
	body := map[string]interface{}{"description": "no category"}
	w := doRequest(t, router, http.MethodPost, "/api/v1/expenses", body)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestExpenseHandler_CreateExpense_MissingTenantID(t *testing.T) {
	_, _, _ = expenseTestIDs(t)
	router := setupExpenseRouter(&mockExpenseService{}, sharedDomain.NewID(), sharedDomain.NewID(), false)

	body := map[string]interface{}{
		"category":      "maintenance",
		"description":   "Fix the roof",
		"bearer_type":   "agency",
		"incurred_date": time.Now().UTC().Add(-24 * time.Hour).Format(time.RFC3339),
		"amount":        map[string]interface{}{"amount": 100.0, "currency": "XOF"},
	}
	w := doRequest(t, router, http.MethodPost, "/api/v1/expenses", body)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

// ── GetExpense ─────────────────────────────────────────────────────────────────

func TestExpenseHandler_GetExpense_HappyPath(t *testing.T) {
	tenantID, userID, expenseID := expenseTestIDs(t)
	e := testExpense(tenantID, userID)
	e.ID = expenseID
	svc := &mockExpenseService{expense: e}
	router := setupExpenseRouter(svc, tenantID, userID, true)

	w := doRequest(t, router, http.MethodGet, "/api/v1/expenses/"+expenseID.String(), nil)
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestExpenseHandler_GetExpense_NotFound(t *testing.T) {
	tenantID, userID, expenseID := expenseTestIDs(t)
	svc := &mockExpenseService{err: sharedDomain.NewDomainError("expense_not_found", "not found")}
	router := setupExpenseRouter(svc, tenantID, userID, true)

	w := doRequest(t, router, http.MethodGet, "/api/v1/expenses/"+expenseID.String(), nil)
	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestExpenseHandler_GetExpense_MissingTenantID(t *testing.T) {
	_, _, expenseID := expenseTestIDs(t)
	router := setupExpenseRouter(&mockExpenseService{}, sharedDomain.NewID(), sharedDomain.NewID(), false)

	w := doRequest(t, router, http.MethodGet, "/api/v1/expenses/"+expenseID.String(), nil)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

// ── ListExpenses ───────────────────────────────────────────────────────────────

func TestExpenseHandler_ListExpenses_HappyPath(t *testing.T) {
	tenantID, userID, _ := expenseTestIDs(t)
	e := testExpense(tenantID, userID)
	svc := &mockExpenseService{expenses: []*domain.Expense{e}, total: 1}
	router := setupExpenseRouter(svc, tenantID, userID, true)

	w := doRequest(t, router, http.MethodGet, "/api/v1/expenses", nil)
	assert.Equal(t, http.StatusOK, w.Code)
	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	data := resp["data"].(map[string]interface{})
	assert.NotNil(t, data["items"])
}

func TestExpenseHandler_ListExpenses_InvalidPage(t *testing.T) {
	tenantID, userID, _ := expenseTestIDs(t)
	svc := &mockExpenseService{expenses: []*domain.Expense{}, total: 0}
	router := setupExpenseRouter(svc, tenantID, userID, true)

	// Invalid page falls back to 1, not an error
	w := doRequest(t, router, http.MethodGet, "/api/v1/expenses?page=-5&limit=abc", nil)
	assert.Equal(t, http.StatusOK, w.Code)
}

// ── UpdateExpense ──────────────────────────────────────────────────────────────

func TestExpenseHandler_UpdateExpense_HappyPath(t *testing.T) {
	tenantID, userID, expenseID := expenseTestIDs(t)
	e := testExpense(tenantID, userID)
	svc := &mockExpenseService{expense: e}
	router := setupExpenseRouter(svc, tenantID, userID, true)

	desc := "Updated description"
	body := map[string]interface{}{"description": desc}
	w := doRequest(t, router, http.MethodPatch, "/api/v1/expenses/"+expenseID.String(), body)
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestExpenseHandler_UpdateExpense_NotEditable(t *testing.T) {
	tenantID, userID, expenseID := expenseTestIDs(t)
	svc := &mockExpenseService{err: sharedDomain.NewDomainError("expense_not_editable", "only draft expenses can be edited")}
	router := setupExpenseRouter(svc, tenantID, userID, true)

	body := map[string]interface{}{"description": "new desc"}
	w := doRequest(t, router, http.MethodPatch, "/api/v1/expenses/"+expenseID.String(), body)
	assert.Equal(t, http.StatusBadRequest, w.Code)
	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, "expense_not_editable", resp["code"])
}

// ── PatchExpense (action dispatcher) ────────────────────────────────────────────

func TestExpenseHandler_PatchExpense_Actions(t *testing.T) {
	tenantID, userID, expenseID := expenseTestIDs(t)
	e := testExpense(tenantID, userID)

	cases := []struct {
		name       string
		body       map[string]interface{}
		wantStatus int
	}{
		{"submit", map[string]interface{}{"action": "submit"}, http.StatusOK},
		{"approve", map[string]interface{}{"action": "approve"}, http.StatusOK},
		{"reject", map[string]interface{}{"action": "reject", "reason": "not valid enough"}, http.StatusOK},
		{"mark-paid", map[string]interface{}{"action": "mark-paid", "paid_at": time.Now().UTC().Format(time.RFC3339)}, http.StatusOK},
		{"void", map[string]interface{}{"action": "void", "reason": "duplicate entry"}, http.StatusOK},
		{"reject missing reason", map[string]interface{}{"action": "reject"}, http.StatusBadRequest},
		{"mark-paid missing date", map[string]interface{}{"action": "mark-paid"}, http.StatusBadRequest},
		{"unknown action", map[string]interface{}{"action": "explode"}, http.StatusBadRequest},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc := &mockExpenseService{expense: e}
			router := setupExpenseRouter(svc, tenantID, userID, true)
			w := doRequest(t, router, http.MethodPatch, "/api/v1/expenses/"+expenseID.String(), tc.body)
			assert.Equal(t, tc.wantStatus, w.Code)
		})
	}
}

// ── DeleteExpense ──────────────────────────────────────────────────────────────

func TestExpenseHandler_DeleteExpense_HappyPath(t *testing.T) {
	tenantID, userID, expenseID := expenseTestIDs(t)
	svc := &mockExpenseService{}
	router := setupExpenseRouter(svc, tenantID, userID, true)

	w := doRequest(t, router, http.MethodDelete, "/api/v1/expenses/"+expenseID.String(), nil)
	assert.Equal(t, http.StatusNoContent, w.Code)
}

func TestExpenseHandler_DeleteExpense_NotFound(t *testing.T) {
	tenantID, userID, expenseID := expenseTestIDs(t)
	svc := &mockExpenseService{deleteErr: sharedDomain.NewDomainError("expense_not_found", "not found")}
	router := setupExpenseRouter(svc, tenantID, userID, true)

	w := doRequest(t, router, http.MethodDelete, "/api/v1/expenses/"+expenseID.String(), nil)
	assert.Equal(t, http.StatusNotFound, w.Code)
}

// ── RejectExpense ──────────────────────────────────────────────────────────────

func TestExpenseHandler_RejectExpense_HappyPath(t *testing.T) {
	tenantID, userID, expenseID := expenseTestIDs(t)
	e := testExpense(tenantID, userID)
	svc := &mockExpenseService{expense: e}
	router := setupExpenseRouter(svc, tenantID, userID, true)

	body := map[string]interface{}{"reason": "Does not comply with policy"}
	w := doRequest(t, router, http.MethodPost, fmt.Sprintf("/api/v1/expenses/%s/reject", expenseID), body)
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestExpenseHandler_RejectExpense_MissingReason(t *testing.T) {
	tenantID, userID, expenseID := expenseTestIDs(t)
	router := setupExpenseRouter(&mockExpenseService{}, tenantID, userID, true)

	body := map[string]interface{}{"reason": "ab"} // too short
	w := doRequest(t, router, http.MethodPost, fmt.Sprintf("/api/v1/expenses/%s/reject", expenseID), body)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

// ── GetExpenseStatistics ───────────────────────────────────────────────────────

func TestExpenseHandler_GetExpenseStatistics_HappyPath(t *testing.T) {
	tenantID, userID, _ := expenseTestIDs(t)
	svc := &mockExpenseService{stats: &services.ExpenseStatistics{
		TotalCount:    3,
		CountByStatus: map[domain.ExpenseStatus]int64{domain.ExpenseStatusDraft: 3},
	}}
	router := setupExpenseRouter(svc, tenantID, userID, true)

	w := doRequest(t, router, http.MethodGet, "/api/v1/expenses/statistics", nil)
	assert.Equal(t, http.StatusOK, w.Code)
	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.True(t, resp["success"].(bool))
}

func TestExpenseHandler_GetExpenseStatistics_MissingTenantID(t *testing.T) {
	router := setupExpenseRouter(&mockExpenseService{}, sharedDomain.NewID(), sharedDomain.NewID(), false)
	w := doRequest(t, router, http.MethodGet, "/api/v1/expenses/statistics", nil)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

// ── MarkExpensePaid ────────────────────────────────────────────────────────────

func TestExpenseHandler_MarkExpensePaid_HappyPath(t *testing.T) {
	tenantID, userID, expenseID := expenseTestIDs(t)
	e := testExpense(tenantID, userID)
	svc := &mockExpenseService{expense: e}
	router := setupExpenseRouter(svc, tenantID, userID, true)

	body := map[string]interface{}{"paid_at": time.Now().UTC().Format(time.RFC3339)}
	w := doRequest(t, router, http.MethodPost, fmt.Sprintf("/api/v1/expenses/%s/mark-paid", expenseID), body)
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestExpenseHandler_MarkExpensePaid_InvalidDate(t *testing.T) {
	tenantID, userID, expenseID := expenseTestIDs(t)
	router := setupExpenseRouter(&mockExpenseService{}, tenantID, userID, true)

	body := map[string]interface{}{"paid_at": "not-a-date"}
	w := doRequest(t, router, http.MethodPost, fmt.Sprintf("/api/v1/expenses/%s/mark-paid", expenseID), body)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}
