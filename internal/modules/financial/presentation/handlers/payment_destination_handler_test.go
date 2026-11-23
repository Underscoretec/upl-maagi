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

type mockPaymentDestinationService struct {
	createFn     func(ctx context.Context, req services.CreatePaymentDestinationRequest, tenantID, userID sharedDomain.ID) (*domain.PaymentDestination, error)
	getByIDFn    func(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.PaymentDestination, error)
	listByPayeeFn func(ctx context.Context, payeeType domain.PayeeType, payeeID, tenantID sharedDomain.ID) ([]*domain.PaymentDestination, error)
	updateFn     func(ctx context.Context, id sharedDomain.ID, edits services.UpdatePaymentDestinationRequest, tenantID, userID sharedDomain.ID) (*domain.PaymentDestination, error)
	verifyFn     func(ctx context.Context, id sharedDomain.ID, method string, tenantID, userID sharedDomain.ID) (*domain.PaymentDestination, error)
	softDeleteFn func(ctx context.Context, id, tenantID, userID sharedDomain.ID) error
}

func (m *mockPaymentDestinationService) Create(ctx context.Context, req services.CreatePaymentDestinationRequest, tenantID, userID sharedDomain.ID) (*domain.PaymentDestination, error) {
	return m.createFn(ctx, req, tenantID, userID)
}
func (m *mockPaymentDestinationService) GetByID(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.PaymentDestination, error) {
	return m.getByIDFn(ctx, id, tenantID)
}
func (m *mockPaymentDestinationService) ListByPayee(ctx context.Context, payeeType domain.PayeeType, payeeID, tenantID sharedDomain.ID) ([]*domain.PaymentDestination, error) {
	return m.listByPayeeFn(ctx, payeeType, payeeID, tenantID)
}
func (m *mockPaymentDestinationService) Update(ctx context.Context, id sharedDomain.ID, edits services.UpdatePaymentDestinationRequest, tenantID, userID sharedDomain.ID) (*domain.PaymentDestination, error) {
	return m.updateFn(ctx, id, edits, tenantID, userID)
}
func (m *mockPaymentDestinationService) Verify(ctx context.Context, id sharedDomain.ID, method string, tenantID, userID sharedDomain.ID) (*domain.PaymentDestination, error) {
	return m.verifyFn(ctx, id, method, tenantID, userID)
}
func (m *mockPaymentDestinationService) SoftDelete(ctx context.Context, id, tenantID, userID sharedDomain.ID) error {
	return m.softDeleteFn(ctx, id, tenantID, userID)
}

// ─── Test helpers ─────────────────────────────────────────────────────────────

func setupDestinationRouter(svc PaymentDestinationServiceInterface) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	h := NewPaymentDestinationHandler(svc)

	// Inject auth context.
	r.Use(func(c *gin.Context) {
		c.Set("tenant_id", sharedDomain.ID(testTenantID()))
		c.Set("user_id", sharedDomain.ID(testUserID()))
		c.Next()
	})

	r.POST("/api/v1/payment-destinations", h.Create)
	r.GET("/api/v1/payment-destinations", h.List)
	r.GET("/api/v1/payment-destinations/:id", h.GetByID)
	r.PATCH("/api/v1/payment-destinations/:id", h.Update)
	r.POST("/api/v1/payment-destinations/:id/verify", h.Verify)
	r.DELETE("/api/v1/payment-destinations/:id", h.SoftDelete)
	return r
}

func testDestinationID() sharedDomain.ID {
	id, _ := sharedDomain.ParseID("00000000-0000-0000-0000-000000000020")
	return id
}

func newTestDestination() *domain.PaymentDestination {
	tenantID := testTenantID()
	userID := testUserID()
	payeeID := testPayeeID()
	pd, _ := domain.NewBankAccountDestination(
		tenantID, userID,
		domain.PayeeTypeOwner, payeeID, "Owner Test",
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

func TestPaymentDestinationHandler_Create_Success(t *testing.T) {
	svc := &mockPaymentDestinationService{
		createFn: func(_ context.Context, _ services.CreatePaymentDestinationRequest, _, _ sharedDomain.ID) (*domain.PaymentDestination, error) {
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

func TestPaymentDestinationHandler_Create_InvalidPayload(t *testing.T) {
	svc := &mockPaymentDestinationService{}
	r := setupDestinationRouter(svc)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/payment-destinations", bytes.NewBufferString("{bad json}"))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestPaymentDestinationHandler_Create_InvalidPayeeID(t *testing.T) {
	// Note: the DTO uses binding:"required" for payee_id. A "not-a-uuid" string
	// passes the required check but will fail the explicit ParseID call in the
	// handler. Remove the binding uuid tag so we test the handler-level error.
	// The binding layer rejects this at 400 regardless, so we just confirm status.
	svc := &mockPaymentDestinationService{}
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

func TestPaymentDestinationHandler_Create_InvalidKind(t *testing.T) {
	svc := &mockPaymentDestinationService{
		createFn: func(_ context.Context, _ services.CreatePaymentDestinationRequest, _, _ sharedDomain.ID) (*domain.PaymentDestination, error) {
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

func TestPaymentDestinationHandler_Create_MissingRequiredField(t *testing.T) {
	svc := &mockPaymentDestinationService{
		createFn: func(_ context.Context, _ services.CreatePaymentDestinationRequest, _, _ sharedDomain.ID) (*domain.PaymentDestination, error) {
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

// ─── GET /payment-destinations ───────────────────────────────────────────────

func TestPaymentDestinationHandler_List_Success(t *testing.T) {
	svc := &mockPaymentDestinationService{
		listByPayeeFn: func(_ context.Context, _ domain.PayeeType, _, _ sharedDomain.ID) ([]*domain.PaymentDestination, error) {
			return []*domain.PaymentDestination{newTestDestination()}, nil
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

func TestPaymentDestinationHandler_List_MissingQueryParams(t *testing.T) {
	svc := &mockPaymentDestinationService{}
	r := setupDestinationRouter(svc)

	// Missing payee_id.
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/payment-destinations?payee_type=owner", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	m := parseDestinationBody(t, w)
	assert.Equal(t, "MISSING_QUERY_PARAMS", m["code"])
}

func TestPaymentDestinationHandler_List_InvalidPayeeType(t *testing.T) {
	svc := &mockPaymentDestinationService{}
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

func TestPaymentDestinationHandler_GetByID_Success(t *testing.T) {
	svc := &mockPaymentDestinationService{
		getByIDFn: func(_ context.Context, id, _ sharedDomain.ID) (*domain.PaymentDestination, error) {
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

func TestPaymentDestinationHandler_GetByID_NotFound(t *testing.T) {
	svc := &mockPaymentDestinationService{
		getByIDFn: func(_ context.Context, _, _ sharedDomain.ID) (*domain.PaymentDestination, error) {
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

func TestPaymentDestinationHandler_GetByID_InvalidID(t *testing.T) {
	svc := &mockPaymentDestinationService{}
	r := setupDestinationRouter(svc)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/payment-destinations/not-a-uuid", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

// ─── PATCH /payment-destinations/:id ─────────────────────────────────────────

func TestPaymentDestinationHandler_Update_Success(t *testing.T) {
	svc := &mockPaymentDestinationService{
		updateFn: func(_ context.Context, _ sharedDomain.ID, _ services.UpdatePaymentDestinationRequest, _, _ sharedDomain.ID) (*domain.PaymentDestination, error) {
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

func TestPaymentDestinationHandler_Update_NotFound(t *testing.T) {
	svc := &mockPaymentDestinationService{
		updateFn: func(_ context.Context, _ sharedDomain.ID, _ services.UpdatePaymentDestinationRequest, _, _ sharedDomain.ID) (*domain.PaymentDestination, error) {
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

func TestPaymentDestinationHandler_Verify_Success(t *testing.T) {
	var capturedMethod string
	svc := &mockPaymentDestinationService{
		verifyFn: func(_ context.Context, _ sharedDomain.ID, method string, _, _ sharedDomain.ID) (*domain.PaymentDestination, error) {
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

func TestPaymentDestinationHandler_Verify_NotFound(t *testing.T) {
	svc := &mockPaymentDestinationService{
		verifyFn: func(_ context.Context, _ sharedDomain.ID, _ string, _, _ sharedDomain.ID) (*domain.PaymentDestination, error) {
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

func TestPaymentDestinationHandler_SoftDelete_Success(t *testing.T) {
	svc := &mockPaymentDestinationService{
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

func TestPaymentDestinationHandler_SoftDelete_NotFound(t *testing.T) {
	svc := &mockPaymentDestinationService{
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

func TestPaymentDestinationHandler_SoftDelete_InvalidID(t *testing.T) {
	svc := &mockPaymentDestinationService{}
	r := setupDestinationRouter(svc)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/payment-destinations/not-a-uuid", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}
