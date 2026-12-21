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

// ─── Mock service ─────────────────────────────────────────────────────────────

type mockPartyAccountService struct {
	createFn      func(ctx context.Context, req services.CreatePartyAccountRequest, tenantID, userID sharedDomain.ID) (*domain.PartyAccount, error)
	getByIDFn     func(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.PartyAccount, error)
	listByPayeeFn func(ctx context.Context, payeeType domain.HolderType, payeeID, tenantID sharedDomain.ID) ([]*domain.PartyAccount, error)
	updateFn      func(ctx context.Context, id sharedDomain.ID, edits services.UpdatePartyAccountRequest, tenantID, userID sharedDomain.ID) (*domain.PartyAccount, error)
	verifyFn      func(ctx context.Context, id sharedDomain.ID, method string, tenantID, userID sharedDomain.ID) (*domain.PartyAccount, error)
	softDeleteFn  func(ctx context.Context, id, tenantID, userID sharedDomain.ID) error
	listChangesFn func(ctx context.Context, id, tenantID sharedDomain.ID) ([]*domain.PartyAccountChange, error)
	numberChanged map[sharedDomain.ID]time.Time
	numberErr     error
	revealFn      func(ctx context.Context, id, tenantID, userID sharedDomain.ID) (*domain.PartyAccount, error)
}

func (m *mockPartyAccountService) NumberChangedAt(_ context.Context, _ sharedDomain.ID, _ []sharedDomain.ID) (map[sharedDomain.ID]time.Time, error) {
	if m.numberErr != nil {
		return nil, m.numberErr
	}
	return m.numberChanged, nil
}

func (m *mockPartyAccountService) RevealDetails(ctx context.Context, id, tenantID, userID sharedDomain.ID) (*domain.PartyAccount, error) {
	return m.revealFn(ctx, id, tenantID, userID)
}

func (m *mockPartyAccountService) ListChanges(ctx context.Context, id, tenantID sharedDomain.ID) ([]*domain.PartyAccountChange, error) {
	if m.listChangesFn == nil {
		return nil, nil
	}
	return m.listChangesFn(ctx, id, tenantID)
}

func (m *mockPartyAccountService) Create(ctx context.Context, req services.CreatePartyAccountRequest, tenantID, userID sharedDomain.ID) (*domain.PartyAccount, error) {
	return m.createFn(ctx, req, tenantID, userID)
}
func (m *mockPartyAccountService) GetByID(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.PartyAccount, error) {
	if m.getByIDFn == nil {
		// Writes load the account first (agency accounts need an agency admin);
		// by default it is an owner's.
		return newTestDestination(), nil
	}
	return m.getByIDFn(ctx, id, tenantID)
}
func (m *mockPartyAccountService) ListByHolder(ctx context.Context, payeeType domain.HolderType, payeeID, tenantID sharedDomain.ID) ([]*domain.PartyAccount, error) {
	return m.listByPayeeFn(ctx, payeeType, payeeID, tenantID)
}
func (m *mockPartyAccountService) Update(ctx context.Context, id sharedDomain.ID, edits services.UpdatePartyAccountRequest, tenantID, userID sharedDomain.ID) (*domain.PartyAccount, error) {
	return m.updateFn(ctx, id, edits, tenantID, userID)
}
func (m *mockPartyAccountService) Verify(ctx context.Context, id sharedDomain.ID, method string, tenantID, userID sharedDomain.ID) (*domain.PartyAccount, error) {
	return m.verifyFn(ctx, id, method, tenantID, userID)
}
func (m *mockPartyAccountService) SoftDelete(ctx context.Context, id, tenantID, userID sharedDomain.ID) error {
	return m.softDeleteFn(ctx, id, tenantID, userID)
}

// ─── Test helpers ─────────────────────────────────────────────────────────────

func setupDestinationRouter(svc PartyAccountServiceInterface, roles ...string) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	h := NewPartyAccountHandler(svc)

	// Inject auth context.
	r.Use(func(c *gin.Context) {
		c.Set("tenant_id", sharedDomain.ID(testTenantID()))
		c.Set("user_id", sharedDomain.ID(testUserID()))
		if len(roles) > 0 {
			c.Set("user_roles", roles)
		}
		c.Next()
	})

	r.POST("/api/v1/payment-destinations", h.Create)
	r.GET("/api/v1/payment-destinations", h.List)
	r.GET("/api/v1/payment-destinations/:id", h.GetByID)
	r.PATCH("/api/v1/payment-destinations/:id", h.Update)
	r.POST("/api/v1/payment-destinations/:id/verify", h.Verify)
	r.DELETE("/api/v1/payment-destinations/:id", h.SoftDelete)
	r.GET("/api/v1/payment-destinations/:id/history", h.History)
	r.GET("/api/v1/payment-destinations/:id/details", h.Details)
	return r
}

func testDestinationID() sharedDomain.ID {
	id, _ := sharedDomain.ParseID("00000000-0000-0000-0000-000000000020")
	return id
}

func newTestDestination() *domain.PartyAccount {
	tenantID := testTenantID()
	userID := testUserID()
	payeeID := testPayeeID()
	pd, _ := domain.NewBankAccountDestination(
		tenantID, userID,
		domain.HolderTypeOwner, payeeID, "Owner Test",
		domain.BankAccountDetails{
			BankName:      "Test Bank",
			AccountNumber: "12345678",
			AccountName:   "Owner Test",
		},
		false, "XOF",
	)
	pd.ID = testDestinationID()
	pd.CreatedAt = time.Now().UTC()
	pd.UpdatedAt = time.Now().UTC()
	return pd
}

func parseDestinationBody(t *testing.T, w *httptest.ResponseRecorder) map[string]interface{} {
	t.Helper()
	var m map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &m)
	require.NoError(t, err)
	return m
}

// ─── POST /payment-destinations ──────────────────────────────────────────────

func TestPartyAccountHandler_Create_Success(t *testing.T) {
	svc := &mockPartyAccountService{
		createFn: func(_ context.Context, _ services.CreatePartyAccountRequest, _, _ sharedDomain.ID) (*domain.PartyAccount, error) {
			return newTestDestination(), nil
		},
	}
	r := setupDestinationRouter(svc)

	body := bytes.NewBufferString(`{
		"payee_type": "owner",
		"payee_id": "` + testPayeeID().String() + `",
		"payee_name": "Test Owner",
		"destination_kind": "bank_transfer",
		"display_label": "My Bank",
		"details": {"bank_name": "Test Bank", "account_number": "12345", "account_name": "Test Owner"}
	}`)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/payment-destinations", body)
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
	m := parseDestinationBody(t, w)
	assert.Equal(t, true, m["success"])
}

func TestPartyAccountHandler_Create_InvalidPayload(t *testing.T) {
	svc := &mockPartyAccountService{}
	r := setupDestinationRouter(svc)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/payment-destinations", bytes.NewBufferString("{bad json}"))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestPartyAccountHandler_Create_InvalidPayeeID(t *testing.T) {
	// Note: the DTO uses binding:"required" for payee_id. A "not-a-uuid" string
	// passes the required check but will fail the explicit ParseID call in the
	// handler. Remove the binding uuid tag so we test the handler-level error.
	// The binding layer rejects this at 400 regardless, so we just confirm status.
	svc := &mockPartyAccountService{}
	r := setupDestinationRouter(svc)

	// Send a well-formed JSON body but with a non-UUID payee_id so the handler
	// can reach the ParseID call and emit INVALID_PAYEE_ID.
	body := bytes.NewBufferString(`{
		"payee_type": "owner",
		"payee_id": "not-a-uuid",
		"payee_name": "Test",
		"destination_kind": "bank_transfer",
		"display_label": "My Bank",
		"details": {}
	}`)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/payment-destinations", body)
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	// Either the binding validator or the handler-level ParseID rejects it.
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestPartyAccountHandler_Create_InvalidKind(t *testing.T) {
	svc := &mockPartyAccountService{
		createFn: func(_ context.Context, _ services.CreatePartyAccountRequest, _, _ sharedDomain.ID) (*domain.PartyAccount, error) {
			return nil, sharedDomain.NewDomainError("invalid_destination_kind", "bad kind")
		},
	}
	r := setupDestinationRouter(svc)

	body := bytes.NewBufferString(`{
		"payee_type": "owner",
		"payee_id": "` + testPayeeID().String() + `",
		"payee_name": "Test",
		"destination_kind": "bad_kind",
		"display_label": "My Bank",
		"details": {}
	}`)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/payment-destinations", body)
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	m := parseDestinationBody(t, w)
	assert.Equal(t, "INVALID_DESTINATION_KIND", m["code"])
}

func TestPartyAccountHandler_Create_MissingRequiredField(t *testing.T) {
	svc := &mockPartyAccountService{
		createFn: func(_ context.Context, _ services.CreatePartyAccountRequest, _, _ sharedDomain.ID) (*domain.PartyAccount, error) {
			return nil, sharedDomain.NewDomainError("missing_bank_name", "bank_name is required")
		},
	}
	r := setupDestinationRouter(svc)

	body := bytes.NewBufferString(`{
		"payee_type": "owner",
		"payee_id": "` + testPayeeID().String() + `",
		"payee_name": "Test",
		"destination_kind": "bank_transfer",
		"display_label": "My Bank",
		"details": {"account_number": "12345"}
	}`)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/payment-destinations", body)
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	m := parseDestinationBody(t, w)
	assert.Equal(t, "MISSING_BANK_NAME", m["code"])
}

func postDestination(t *testing.T, svc PartyAccountServiceInterface) *httptest.ResponseRecorder {
	t.Helper()
	r := setupDestinationRouter(svc)
	body := bytes.NewBufferString(`{
		"payee_type": "owner",
		"payee_id": "` + testPayeeID().String() + `",
		"payee_name": "Test",
		"destination_kind": "bank_transfer",
		"display_label": "My Bank",
		"details": {"bank_name": "SGCI", "account_number": "12345", "account_name": "Test"}
	}`)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/payment-destinations", body)
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	return w
}

func TestPartyAccountHandler_Create_DuplicateIsConflict(t *testing.T) {
	w := postDestination(t, &mockPartyAccountService{
		createFn: func(_ context.Context, _ services.CreatePartyAccountRequest, _, _ sharedDomain.ID) (*domain.PartyAccount, error) {
			return nil, sharedDomain.NewDomainError("payment_destination_duplicate", "a matching payment destination already exists")
		},
	})

	assert.Equal(t, http.StatusConflict, w.Code)
	assert.Equal(t, "PAYMENT_DESTINATION_DUPLICATE", parseDestinationBody(t, w)["code"])
}

func TestPartyAccountHandler_Create_UnexpectedErrorHidesDatabaseText(t *testing.T) {
	w := postDestination(t, &mockPartyAccountService{
		createFn: func(_ context.Context, _ services.CreatePartyAccountRequest, _, _ sharedDomain.ID) (*domain.PartyAccount, error) {
			return nil, fmt.Errorf("failed to create payment destination: %w",
				fmt.Errorf(`ERROR: relation "financial.payment_destination" does not exist (SQLSTATE 42P01)`))
		},
	})

	assert.Equal(t, http.StatusInternalServerError, w.Code)
	m := parseDestinationBody(t, w)
	assert.Equal(t, "PAYMENT_DESTINATION_UNEXPECTED_ERROR", m["code"])
	assert.NotContains(t, w.Body.String(), "SQLSTATE")
	assert.NotContains(t, w.Body.String(), "financial.payment_destination")
}

// ─── GET /payment-destinations ───────────────────────────────────────────────

func TestPartyAccountHandler_List_Success(t *testing.T) {
	svc := &mockPartyAccountService{
		listByPayeeFn: func(_ context.Context, _ domain.HolderType, _, _ sharedDomain.ID) ([]*domain.PartyAccount, error) {
			return []*domain.PartyAccount{newTestDestination()}, nil
		},
	}
	r := setupDestinationRouter(svc)

	url := fmt.Sprintf("/api/v1/payment-destinations?payee_type=owner&payee_id=%s", testPayeeID().String())
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, url, nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	m := parseDestinationBody(t, w)
	data := m["data"].(map[string]interface{})
	assert.Equal(t, float64(1), data["total"])
}

func TestPartyAccountHandler_List_MissingQueryParams(t *testing.T) {
	svc := &mockPartyAccountService{}
	r := setupDestinationRouter(svc)

	// Missing payee_id.
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/payment-destinations?payee_type=owner", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	m := parseDestinationBody(t, w)
	assert.Equal(t, "MISSING_QUERY_PARAMS", m["code"])
}

func TestPartyAccountHandler_List_InvalidPayeeType(t *testing.T) {
	svc := &mockPartyAccountService{}
	r := setupDestinationRouter(svc)

	url := fmt.Sprintf("/api/v1/payment-destinations?payee_type=bad&payee_id=%s", testPayeeID().String())
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, url, nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	m := parseDestinationBody(t, w)
	assert.Equal(t, "INVALID_PAYEE_TYPE", m["code"])
}

// ─── GET /payment-destinations/:id ───────────────────────────────────────────

func TestPartyAccountHandler_GetByID_Success(t *testing.T) {
	svc := &mockPartyAccountService{
		getByIDFn: func(_ context.Context, id, _ sharedDomain.ID) (*domain.PartyAccount, error) {
			pd := newTestDestination()
			pd.ID = id
			return pd, nil
		},
	}
	r := setupDestinationRouter(svc)

	url := fmt.Sprintf("/api/v1/payment-destinations/%s", testDestinationID().String())
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, url, nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestPartyAccountHandler_GetByID_NotFound(t *testing.T) {
	svc := &mockPartyAccountService{
		getByIDFn: func(_ context.Context, _, _ sharedDomain.ID) (*domain.PartyAccount, error) {
			return nil, sharedDomain.NewDomainError("payment_destination_not_found", "not found")
		},
	}
	r := setupDestinationRouter(svc)

	url := fmt.Sprintf("/api/v1/payment-destinations/%s", testDestinationID().String())
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, url, nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
	m := parseDestinationBody(t, w)
	assert.Equal(t, "PAYMENT_DESTINATION_NOT_FOUND", m["code"])
}

func TestPartyAccountHandler_GetByID_InvalidID(t *testing.T) {
	svc := &mockPartyAccountService{}
	r := setupDestinationRouter(svc)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/payment-destinations/not-a-uuid", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

// ─── PATCH /payment-destinations/:id ─────────────────────────────────────────

func TestPartyAccountHandler_Update_Success(t *testing.T) {
	svc := &mockPartyAccountService{
		updateFn: func(_ context.Context, _ sharedDomain.ID, _ services.UpdatePartyAccountRequest, _, _ sharedDomain.ID) (*domain.PartyAccount, error) {
			pd := newTestDestination()
			pd.Label = "Updated Label"
			return pd, nil
		},
	}
	r := setupDestinationRouter(svc)

	body := bytes.NewBufferString(`{"display_label": "Updated Label"}`)
	url := fmt.Sprintf("/api/v1/payment-destinations/%s", testDestinationID().String())
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPatch, url, body)
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestPartyAccountHandler_Update_NotFound(t *testing.T) {
	svc := &mockPartyAccountService{
		updateFn: func(_ context.Context, _ sharedDomain.ID, _ services.UpdatePartyAccountRequest, _, _ sharedDomain.ID) (*domain.PartyAccount, error) {
			return nil, sharedDomain.NewDomainError("payment_destination_not_found", "not found")
		},
	}
	r := setupDestinationRouter(svc)

	body := bytes.NewBufferString(`{"display_label": "X"}`)
	url := fmt.Sprintf("/api/v1/payment-destinations/%s", testDestinationID().String())
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPatch, url, body)
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

// ─── POST /payment-destinations/:id/verify ───────────────────────────────────

func TestPartyAccountHandler_Verify_Success(t *testing.T) {
	var capturedMethod string
	svc := &mockPartyAccountService{
		verifyFn: func(_ context.Context, _ sharedDomain.ID, method string, _, _ sharedDomain.ID) (*domain.PartyAccount, error) {
			capturedMethod = method
			pd := newTestDestination()
			pd.Verified = true
			return pd, nil
		},
	}
	r := setupDestinationRouter(svc)

	body := bytes.NewBufferString(`{"method": "micro_deposit"}`)
	url := fmt.Sprintf("/api/v1/payment-destinations/%s/verify", testDestinationID().String())
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, url, body)
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "micro_deposit", capturedMethod)
}

func TestPartyAccountHandler_Verify_NotFound(t *testing.T) {
	svc := &mockPartyAccountService{
		verifyFn: func(_ context.Context, _ sharedDomain.ID, _ string, _, _ sharedDomain.ID) (*domain.PartyAccount, error) {
			return nil, sharedDomain.NewDomainError("payment_destination_not_found", "not found")
		},
	}
	r := setupDestinationRouter(svc)

	body := bytes.NewBufferString(`{"method": "manual_review"}`)
	url := fmt.Sprintf("/api/v1/payment-destinations/%s/verify", testDestinationID().String())
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, url, body)
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

// ─── DELETE /payment-destinations/:id ────────────────────────────────────────

func TestPartyAccountHandler_SoftDelete_Success(t *testing.T) {
	svc := &mockPartyAccountService{
		softDeleteFn: func(_ context.Context, _, _, _ sharedDomain.ID) error {
			return nil
		},
	}
	r := setupDestinationRouter(svc)

	url := fmt.Sprintf("/api/v1/payment-destinations/%s", testDestinationID().String())
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodDelete, url, nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNoContent, w.Code)
}

func TestPartyAccountHandler_SoftDelete_NotFound(t *testing.T) {
	svc := &mockPartyAccountService{
		softDeleteFn: func(_ context.Context, _, _, _ sharedDomain.ID) error {
			return sharedDomain.NewDomainError("payment_destination_not_found", "not found")
		},
	}
	r := setupDestinationRouter(svc)

	url := fmt.Sprintf("/api/v1/payment-destinations/%s", testDestinationID().String())
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodDelete, url, nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestPartyAccountHandler_SoftDelete_InvalidID(t *testing.T) {
	svc := &mockPartyAccountService{}
	r := setupDestinationRouter(svc)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/payment-destinations/not-a-uuid", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

// ─── Agency collection accounts ──────────────────────────────────────────────

func agencyAccountBody(payeeID string) *bytes.Buffer {
	return bytes.NewBufferString(fmt.Sprintf(`{
		"payee_type": "agency", "payee_id": %q, "payee_name": "AGIRE Group",
		"destination_kind": "bank_transfer", "display_label": "BNI",
		"show_on_documents": true, "sort_order": 2,
		"details": {"bank_name": "BNI", "account_number": "003395090008", "account_name": "AGIRE GROUP"}
	}`, payeeID))
}

func newAgencyAccount() *domain.PartyAccount {
	pd := newTestDestination()
	pd.HolderType = domain.HolderTypeAgency
	pd.HolderID = testTenantID()
	return pd
}

func TestPartyAccountHandler_CreateAgencyAccount_AsAdmin(t *testing.T) {
	var captured services.CreatePartyAccountRequest
	svc := &mockPartyAccountService{
		createFn: func(_ context.Context, req services.CreatePartyAccountRequest, _, _ sharedDomain.ID) (*domain.PartyAccount, error) {
			captured = req
			return newAgencyAccount(), nil
		},
	}
	r := setupDestinationRouter(svc, "agency_admin")

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/payment-destinations", agencyAccountBody(testTenantID().String()))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
	assert.Equal(t, string(domain.HolderTypeAgency), captured.HolderType)
	assert.Equal(t, testTenantID(), captured.HolderID)
	assert.True(t, captured.ShowOnDocuments)
	assert.Equal(t, 2, captured.SortOrder)
	assert.Equal(t, "agency", parseDestinationBody(t, w)["data"].(map[string]interface{})["payee_type"])
}

func TestPartyAccountHandler_CreateAgencyAccount_NotAdmin(t *testing.T) {
	r := setupDestinationRouter(&mockPartyAccountService{}, "finance_manager")

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/payment-destinations", agencyAccountBody(testTenantID().String()))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusForbidden, w.Code)
	assert.Equal(t, "AGENCY_ADMIN_REQUIRED", parseDestinationBody(t, w)["code"])
}

func TestPartyAccountHandler_CreateAgencyAccount_OtherAgency(t *testing.T) {
	r := setupDestinationRouter(&mockPartyAccountService{}, "agency_admin")

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/payment-destinations", agencyAccountBody(testPayeeID().String()))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Equal(t, "INVALID_PAYEE_ID", parseDestinationBody(t, w)["code"])
}

func TestPartyAccountHandler_ListAgencyAccounts(t *testing.T) {
	var holder domain.HolderType
	svc := &mockPartyAccountService{
		listByPayeeFn: func(_ context.Context, holderType domain.HolderType, _, _ sharedDomain.ID) ([]*domain.PartyAccount, error) {
			holder = holderType
			return []*domain.PartyAccount{newAgencyAccount()}, nil
		},
	}
	r := setupDestinationRouter(svc, "agency_staff")

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/payment-destinations?payee_type=agency&payee_id="+testTenantID().String(), nil)
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, domain.HolderTypeAgency, holder)
}

func TestPartyAccountHandler_AgencyAccountWrites_NeedAdmin(t *testing.T) {
	called := false
	svc := &mockPartyAccountService{
		getByIDFn: func(context.Context, sharedDomain.ID, sharedDomain.ID) (*domain.PartyAccount, error) {
			return newAgencyAccount(), nil
		},
		updateFn: func(context.Context, sharedDomain.ID, services.UpdatePartyAccountRequest, sharedDomain.ID, sharedDomain.ID) (*domain.PartyAccount, error) {
			called = true
			return newAgencyAccount(), nil
		},
		softDeleteFn: func(context.Context, sharedDomain.ID, sharedDomain.ID, sharedDomain.ID) error {
			called = true
			return nil
		},
	}
	url := fmt.Sprintf("/api/v1/payment-destinations/%s", testDestinationID().String())

	for _, method := range []string{http.MethodPatch, http.MethodDelete} {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(method, url, bytes.NewBufferString(`{"display_label": "X"}`))
		req.Header.Set("Content-Type", "application/json")
		setupDestinationRouter(svc, "finance_manager").ServeHTTP(w, req)
		assert.Equal(t, http.StatusForbidden, w.Code, method)
	}
	assert.False(t, called, "nothing changes without an agency admin")

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodDelete, url, nil)
	setupDestinationRouter(svc, "Agency Owner").ServeHTTP(w, req)
	assert.Equal(t, http.StatusNoContent, w.Code)
	assert.True(t, called)
}

// ─── GET /payment-destinations/:id/payments ──────────────────────────────────

type fakeCollectionPayments struct {
	from, to time.Time
	items    []domain.CollectionAccountPayment
}

func (f *fakeCollectionPayments) ListByCollectionAccount(_ context.Context, _, _ sharedDomain.ID, from, to time.Time) ([]domain.CollectionAccountPayment, error) {
	f.from, f.to = from, to
	return f.items, nil
}

func TestPartyAccountHandler_ListPayments_TotalsCompletedOnly(t *testing.T) {
	reader := &fakeCollectionPayments{items: []domain.CollectionAccountPayment{
		{Amount: sharedDomain.NewMoneyFromMinorUnits(150000, "XOF"), Status: "completed", InvoiceNumber: "AE0205.18/0061"},
		{Amount: sharedDomain.NewMoneyFromMinorUnits(160000, "XOF"), Status: "completed"},
		{Amount: sharedDomain.NewMoneyFromMinorUnits(50000, "XOF"), Status: "pending"},
	}}
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set("tenant_id", sharedDomain.ID(testTenantID()))
		c.Set("user_id", sharedDomain.ID(testUserID()))
	})
	h := NewPartyAccountHandler(&mockPartyAccountService{}).WithPaymentReader(reader)
	r.GET("/api/v1/payment-destinations/:id/payments", h.ListPayments)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet,
		fmt.Sprintf("/api/v1/payment-destinations/%s/payments?from=2026-10-01&to=2026-10-31", testDestinationID()), nil))

	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	data := parseDestinationBody(t, w)["data"].(map[string]interface{})
	assert.Equal(t, float64(3), data["count"])
	assert.Equal(t, float64(1), data["pending_count"])
	assert.Equal(t, []interface{}{map[string]interface{}{"amount": float64(310000), "currency": "XOF"}}, data["total_received"])
	assert.Equal(t, "2026-10-01", reader.from.Format("2006-01-02"))
	assert.Equal(t, "2026-10-31", reader.to.Format("2006-01-02"))

	// Default period: the current month.
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/v1/payment-destinations/%s/payments", testDestinationID()), nil))
	require.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, 1, reader.from.Day())
	assert.Equal(t, reader.from.Month(), reader.to.Month())
}

func TestPartyAccountHandler_ListPayments_OtherAgencyAccountIsNotFound(t *testing.T) {
	svc := &mockPartyAccountService{getByIDFn: func(context.Context, sharedDomain.ID, sharedDomain.ID) (*domain.PartyAccount, error) {
		return nil, sharedDomain.NewDomainError("payment_destination_not_found", "not found")
	}}
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set("tenant_id", sharedDomain.ID(testTenantID()))
		c.Set("user_id", sharedDomain.ID(testUserID()))
	})
	reader := &fakeCollectionPayments{}
	r.GET("/api/v1/payment-destinations/:id/payments", NewPartyAccountHandler(svc).WithPaymentReader(reader).ListPayments)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/v1/payment-destinations/%s/payments", testDestinationID()), nil))
	assert.Equal(t, http.StatusNotFound, w.Code)
	assert.True(t, reader.from.IsZero(), "nothing is read for an account the agency does not own")
}

// Account numbers are masked for every account and every caller, agency
// admins included; the full values are GET /:id/details.
func TestPartyAccountHandler_NumbersMaskedForEveryone(t *testing.T) {
	agency := newAgencyAccount()
	agency.Details = sharedDomain.JSONRaw(`{"bank_name":"BNI","account_number":"003395090008","rib_key":"74","iban":"CI93 CI09 2010 0900 3395 0900 0874","account_name":"AGENCY","swift_code":"BNICCIAB"}`)
	owner := newTestDestination()
	svc := &mockPartyAccountService{}
	list := func(role, payeeType, payeeID string, pd *domain.PartyAccount) map[string]interface{} {
		svc.listByPayeeFn = func(context.Context, domain.HolderType, sharedDomain.ID, sharedDomain.ID) ([]*domain.PartyAccount, error) {
			return []*domain.PartyAccount{pd}, nil
		}
		w := httptest.NewRecorder()
		setupDestinationRouter(svc, role).ServeHTTP(w, httptest.NewRequest(http.MethodGet,
			"/api/v1/payment-destinations?payee_type="+payeeType+"&payee_id="+payeeID, nil))
		require.Equal(t, http.StatusOK, w.Code)
		items := parseDestinationBody(t, w)["data"].(map[string]interface{})["items"].([]interface{})
		return items[0].(map[string]interface{})["details"].(map[string]interface{})
	}

	for _, role := range []string{"finance_manager", "agency_admin"} {
		d := list(role, "agency", testTenantID().String(), agency)
		assert.Equal(t, "••••0008", d["account_number"], role)
		assert.Equal(t, "••••0874", d["iban"], role)
		assert.Equal(t, "••", d["rib_key"], role)
		assert.Equal(t, "BNI", d["bank_name"], role)
		assert.Equal(t, "BNICCIAB", d["swift_code"], role)

		d = list(role, "owner", testPayeeID().String(), owner)
		assert.Equal(t, "••••5678", d["account_number"], role)
	}

	// The detail and write responses are masked too.
	svc.getByIDFn = func(context.Context, sharedDomain.ID, sharedDomain.ID) (*domain.PartyAccount, error) {
		return owner, nil
	}
	w := httptest.NewRecorder()
	setupDestinationRouter(svc, "agency_admin").ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/payment-destinations/"+owner.ID.String(), nil))
	require.Equal(t, http.StatusOK, w.Code)
	assert.NotContains(t, w.Body.String(), "12345678")
}

// number_changed_at comes from the history; it is absent when the number
// never changed.
func TestPartyAccountHandler_NumberChangedAt(t *testing.T) {
	changedAt := time.Date(2026, 12, 1, 9, 30, 0, 0, time.UTC)
	svc := &mockPartyAccountService{
		listByPayeeFn: func(context.Context, domain.HolderType, sharedDomain.ID, sharedDomain.ID) ([]*domain.PartyAccount, error) {
			other := newTestDestination()
			other.ID = sharedDomain.NewID()
			return []*domain.PartyAccount{newTestDestination(), other}, nil
		},
		numberChanged: map[sharedDomain.ID]time.Time{testDestinationID(): changedAt},
	}
	w := httptest.NewRecorder()
	setupDestinationRouter(svc).ServeHTTP(w, httptest.NewRequest(http.MethodGet,
		"/api/v1/payment-destinations?payee_type=owner&payee_id="+testPayeeID().String(), nil))
	require.Equal(t, http.StatusOK, w.Code)
	items := parseDestinationBody(t, w)["data"].(map[string]interface{})["items"].([]interface{})
	require.Len(t, items, 2)
	assert.Equal(t, "2026-12-01T09:30:00Z", items[0].(map[string]interface{})["number_changed_at"])
	_, has := items[1].(map[string]interface{})["number_changed_at"]
	assert.False(t, has)

	// When it cannot be read the list fails rather than hide the warning.
	svc.numberErr = assert.AnError
	w = httptest.NewRecorder()
	setupDestinationRouter(svc).ServeHTTP(w, httptest.NewRequest(http.MethodGet,
		"/api/v1/payment-destinations?payee_type=owner&payee_id="+testPayeeID().String(), nil))
	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

// ─── GET /payment-destinations/:id/details ───────────────────────────────────

func TestPartyAccountHandler_Details_ShowsFullNumbersAndRecordsTheView(t *testing.T) {
	var viewer sharedDomain.ID
	svc := &mockPartyAccountService{
		revealFn: func(_ context.Context, _, _, userID sharedDomain.ID) (*domain.PartyAccount, error) {
			viewer = userID
			return newTestDestination(), nil
		},
	}
	w := httptest.NewRecorder()
	setupDestinationRouter(svc).ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/payment-destinations/"+testDestinationID().String()+"/details", nil))
	require.Equal(t, http.StatusOK, w.Code)
	data := parseDestinationBody(t, w)["data"].(map[string]interface{})
	assert.Equal(t, testDestinationID().String(), data["id"])
	assert.Equal(t, "12345678", data["details"].(map[string]interface{})["account_number"])
	assert.Equal(t, testUserID(), viewer, "the view is recorded for the caller")
}

func TestPartyAccountHandler_Details_FailsWhenTheViewIsNotRecorded(t *testing.T) {
	svc := &mockPartyAccountService{
		revealFn: func(context.Context, sharedDomain.ID, sharedDomain.ID, sharedDomain.ID) (*domain.PartyAccount, error) {
			return nil, assert.AnError
		},
	}
	w := httptest.NewRecorder()
	setupDestinationRouter(svc).ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/payment-destinations/"+testDestinationID().String()+"/details", nil))
	assert.Equal(t, http.StatusInternalServerError, w.Code)
	assert.NotContains(t, w.Body.String(), "12345678")
}

func TestPartyAccountHandler_Details_AgencyAccountNeedsAdmin(t *testing.T) {
	revealed := false
	svc := &mockPartyAccountService{
		getByIDFn: func(context.Context, sharedDomain.ID, sharedDomain.ID) (*domain.PartyAccount, error) {
			return newAgencyAccount(), nil
		},
		revealFn: func(context.Context, sharedDomain.ID, sharedDomain.ID, sharedDomain.ID) (*domain.PartyAccount, error) {
			revealed = true
			return newAgencyAccount(), nil
		},
	}
	w := httptest.NewRecorder()
	setupDestinationRouter(svc, "finance_manager").ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/payment-destinations/"+testDestinationID().String()+"/details", nil))
	assert.Equal(t, http.StatusForbidden, w.Code)
	assert.False(t, revealed)

	w = httptest.NewRecorder()
	setupDestinationRouter(svc, "agency_admin").ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/payment-destinations/"+testDestinationID().String()+"/details", nil))
	assert.Equal(t, http.StatusOK, w.Code)
	assert.True(t, revealed)
}

// ─── GET /payment-destinations/:id/history ───────────────────────────────────

func TestPartyAccountHandler_History_EmptyIsAnEmptyList(t *testing.T) {
	r := setupDestinationRouter(&mockPartyAccountService{}) // service returns a nil slice

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/payment-destinations/"+testDestinationID().String()+"/history", nil))

	require.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), `"data":[]`, "a nil slice must not serialize as null")
}

func TestPartyAccountHandler_History_ReturnsChangesInSnakeCase(t *testing.T) {
	by := testUserID()
	svc := &mockPartyAccountService{
		listChangesFn: func(_ context.Context, id, _ sharedDomain.ID) ([]*domain.PartyAccountChange, error) {
			return []*domain.PartyAccountChange{{
				ID: sharedDomain.NewID(), PartyAccountID: id, Action: domain.PartyAccountChangeUpdated,
				ChangedBy: &by, ChangedByName: "Awa Koné", ChangedAt: time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC),
				Changes: map[string]domain.FieldChange{"account_number": {From: "••••0008", To: "••••1234"}},
			}}, nil
		},
	}
	r := setupDestinationRouter(svc)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/payment-destinations/"+testDestinationID().String()+"/history", nil))

	require.Equal(t, http.StatusOK, w.Code)
	data := parseDestinationBody(t, w)["data"].([]interface{})
	require.Len(t, data, 1)
	item := data[0].(map[string]interface{})
	assert.Equal(t, "updated", item["action"])
	assert.Equal(t, by.String(), item["changed_by"])
	assert.Equal(t, "Awa Koné", item["changed_by_name"])
	assert.Equal(t, "2026-12-13T10:00:00Z", item["changed_at"])
	change := item["changes"].(map[string]interface{})["account_number"].(map[string]interface{})
	assert.Equal(t, "••••0008", change["from"])
	assert.Equal(t, "••••1234", change["to"])
}

func TestPartyAccountHandler_History_NotFoundAndBadID(t *testing.T) {
	svc := &mockPartyAccountService{
		listChangesFn: func(context.Context, sharedDomain.ID, sharedDomain.ID) ([]*domain.PartyAccountChange, error) {
			return nil, domain.ErrPartyAccountNotFound
		},
	}
	r := setupDestinationRouter(svc)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/payment-destinations/"+testDestinationID().String()+"/history", nil))
	assert.Equal(t, http.StatusNotFound, w.Code)

	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/payment-destinations/not-a-uuid/history", nil))
	assert.Equal(t, http.StatusBadRequest, w.Code)
}
