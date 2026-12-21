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
	"maagi/internal/modules/financial/presentation/dto"
	sharedDomain "maagi/internal/shared/domain"
)

// ─── Mock service ─────────────────────────────────────────────────────────────

type mockDisbursementService struct {
	createFn        func(ctx context.Context, req services.CreateDisbursementRequest, tenantID, userID sharedDomain.ID) (*domain.Disbursement, error)
	getByIDFn       func(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.Disbursement, error)
	listFn          func(ctx context.Context, filters domain.DisbursementFilters, tenantID sharedDomain.ID) ([]*domain.Disbursement, int64, error)
	transitionFn    func(ctx context.Context, id sharedDomain.ID, action services.TransitionAction, payload services.TransitionPayload, tenantID, userID sharedDomain.ID) (*domain.Disbursement, error)
	updateDraftFn   func(ctx context.Context, id sharedDomain.ID, edits services.UpdateDraftFields, tenantID, userID sharedDomain.ID) (*domain.Disbursement, error)
	recordPaymentFn func(ctx context.Context, id sharedDomain.ID, in domain.PaymentInput, tenantID, userID sharedDomain.ID) (*domain.Disbursement, *domain.DisbursementPayment, error)
	listPaymentsFn  func(ctx context.Context, id, tenantID sharedDomain.ID) ([]*domain.DisbursementPayment, error)
}

func (m *mockDisbursementService) Create(ctx context.Context, req services.CreateDisbursementRequest, tenantID, userID sharedDomain.ID) (*domain.Disbursement, error) {
	return m.createFn(ctx, req, tenantID, userID)
}
func (m *mockDisbursementService) GetByID(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.Disbursement, error) {
	return m.getByIDFn(ctx, id, tenantID)
}
func (m *mockDisbursementService) List(ctx context.Context, filters domain.DisbursementFilters, tenantID sharedDomain.ID) ([]*domain.Disbursement, int64, error) {
	return m.listFn(ctx, filters, tenantID)
}
func (m *mockDisbursementService) Transition(ctx context.Context, id sharedDomain.ID, action services.TransitionAction, payload services.TransitionPayload, tenantID, userID sharedDomain.ID) (*domain.Disbursement, error) {
	return m.transitionFn(ctx, id, action, payload, tenantID, userID)
}
func (m *mockDisbursementService) RecordPayment(ctx context.Context, id sharedDomain.ID, in domain.PaymentInput, tenantID, userID sharedDomain.ID) (*domain.Disbursement, *domain.DisbursementPayment, error) {
	if m.recordPaymentFn != nil {
		return m.recordPaymentFn(ctx, id, in, tenantID, userID)
	}
	return nil, nil, nil
}
func (m *mockDisbursementService) ListPayments(ctx context.Context, id, tenantID sharedDomain.ID) ([]*domain.DisbursementPayment, error) {
	if m.listPaymentsFn != nil {
		return m.listPaymentsFn(ctx, id, tenantID)
	}
	return nil, nil
}
func (m *mockDisbursementService) UpdateDraft(ctx context.Context, id sharedDomain.ID, edits services.UpdateDraftFields, tenantID, userID sharedDomain.ID) (*domain.Disbursement, error) {
	return m.updateDraftFn(ctx, id, edits, tenantID, userID)
}

// ─── Test helpers ─────────────────────────────────────────────────────────────

func setupDisbursementRouter(svc DisbursementServiceInterface) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	h := NewDisbursementHandler(svc)

	// Inject auth context.
	r.Use(func(c *gin.Context) {
		c.Set("tenant_id", sharedDomain.ID(testTenantID()))
		c.Set("user_id", sharedDomain.ID(testUserID()))
		c.Next()
	})

	r.POST("/api/v1/disbursements", h.Create)
	r.GET("/api/v1/disbursements", h.List)
	r.GET("/api/v1/disbursements/kpis", h.GetKPIs)
	r.GET("/api/v1/disbursements/:id", h.GetByID)
	r.PATCH("/api/v1/disbursements/:id", h.Patch)
	r.GET("/api/v1/disbursements/:id/payments", h.ListPayments)
	r.POST("/api/v1/disbursements/:id/payments", h.CreatePayment)
	return r
}

func testTenantID() sharedDomain.ID {
	id, _ := sharedDomain.ParseID("00000000-0000-0000-0000-000000000001")
	return id
}
func testUserID() sharedDomain.ID {
	id, _ := sharedDomain.ParseID("00000000-0000-0000-0000-000000000002")
	return id
}
func testDisbursementID() sharedDomain.ID {
	id, _ := sharedDomain.ParseID("00000000-0000-0000-0000-000000000010")
	return id
}
func testPayeeID() sharedDomain.ID {
	id, _ := sharedDomain.ParseID("00000000-0000-0000-0000-000000000099")
	return id
}

func newTestDisbursement() *domain.Disbursement {
	tenantID := testTenantID()
	userID := testUserID()
	payeeID := testPayeeID()
	amount := sharedDomain.NewMoneyFromMinorUnits(50000, "XOF")
	d, _ := domain.NewDisbursement(
		tenantID, userID,
		domain.PayeeTypeOwner, payeeID,
		[]byte(`{}`),
		amount,
		domain.DisbursementMethodBankTransfer,
		nil, nil,
	)
	d.ID = testDisbursementID()
	d.CreatedAt = time.Now().UTC()
	d.UpdatedAt = time.Now().UTC()
	return d
}

func bodyJSON(v interface{}) *bytes.Buffer {
	b, _ := json.Marshal(v)
	return bytes.NewBuffer(b)
}

func parseBody(t *testing.T, w *httptest.ResponseRecorder) map[string]interface{} {
	t.Helper()
	var m map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &m)
	require.NoError(t, err)
	return m
}

// ─── POST /disbursements ──────────────────────────────────────────────────────

func TestDisbursementHandler_Create_Success(t *testing.T) {
	svc := &mockDisbursementService{
		createFn: func(_ context.Context, _ services.CreateDisbursementRequest, _, _ sharedDomain.ID) (*domain.Disbursement, error) {
			return newTestDisbursement(), nil
		},
	}
	r := setupDisbursementRouter(svc)

	body := bodyJSON(map[string]interface{}{
		"payee_type": "owner",
		"payee_id":   testPayeeID().String(),
		"amount":     map[string]interface{}{"amount": 500.0, "currency": "XOF"},
		"method":     "bank_transfer",
	})
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/disbursements", body)
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
	m := parseBody(t, w)
	assert.Equal(t, true, m["success"])
}

func TestDisbursementHandler_Create_OwnersArePaidFromTheirAvailableFunds(t *testing.T) {
	var got []services.CreateDisbursementRequest
	svc := &mockDisbursementService{
		createFn: func(_ context.Context, req services.CreateDisbursementRequest, _, _ sharedDomain.ID) (*domain.Disbursement, error) {
			got = append(got, req)
			return newTestDisbursement(), nil
		},
	}
	r := setupDisbursementRouter(svc)
	for _, payee := range []string{"owner", "vendor"} {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/v1/disbursements", bodyJSON(map[string]interface{}{
			"payee_type": payee, "payee_id": testPayeeID().String(),
			"amount": map[string]interface{}{"amount": 500.0, "currency": "XOF"}, "method": "bank_transfer",
		}))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)
		require.Equal(t, http.StatusCreated, w.Code)
	}
	require.Len(t, got, 2)
	assert.True(t, got[0].EnforceAvailable, "an owner is checked against the funds read model")
	assert.False(t, got[1].EnforceAvailable, "a supplier is not an owner with funds")
}

func TestDisbursementHandler_Create_InvalidPayload(t *testing.T) {
	svc := &mockDisbursementService{}
	r := setupDisbursementRouter(svc)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/disbursements", bytes.NewBufferString("{invalid json}"))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestDisbursementHandler_Create_InvalidPayeeID(t *testing.T) {
	// The DTO's payee_id has binding:"required,uuid" so gin validates it at the
	// binding layer before handler code runs. Either the binding validator or the
	// handler-level ParseID rejects a non-UUID value — both produce 400.
	svc := &mockDisbursementService{}
	r := setupDisbursementRouter(svc)

	body := bodyJSON(map[string]interface{}{
		"payee_type": "owner",
		"payee_id":   "not-a-uuid",
		"amount":     map[string]interface{}{"amount": 500.0, "currency": "XOF"},
		"method":     "bank_transfer",
	})
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/disbursements", body)
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestDisbursementHandler_Create_ServiceDomainError(t *testing.T) {
	svc := &mockDisbursementService{
		createFn: func(_ context.Context, _ services.CreateDisbursementRequest, _, _ sharedDomain.ID) (*domain.Disbursement, error) {
			return nil, sharedDomain.NewDomainError("invalid_payee_type", "bad payee type")
		},
	}
	r := setupDisbursementRouter(svc)

	body := bodyJSON(map[string]interface{}{
		"payee_type": "bad",
		"payee_id":   testPayeeID().String(),
		"amount":     map[string]interface{}{"amount": 500.0, "currency": "XOF"},
		"method":     "bank_transfer",
	})
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/disbursements", body)
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	m := parseBody(t, w)
	assert.Equal(t, "INVALID_PAYEE_TYPE", m["code"])
}

func TestDisbursementHandler_Create_DestinationNotFound(t *testing.T) {
	svc := &mockDisbursementService{
		createFn: func(_ context.Context, _ services.CreateDisbursementRequest, _, _ sharedDomain.ID) (*domain.Disbursement, error) {
			return nil, sharedDomain.NewDomainError("payment_destination_not_found", "destination not found")
		},
	}
	r := setupDisbursementRouter(svc)

	destID := "00000000-0000-0000-0000-000000000005"
	body := bodyJSON(map[string]interface{}{
		"payee_type":     "owner",
		"payee_id":       testPayeeID().String(),
		"amount":         map[string]interface{}{"amount": 500.0, "currency": "XOF"},
		"method":         "bank_transfer",
		"destination_id": destID,
	})
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/disbursements", body)
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

// ─── GET /disbursements ───────────────────────────────────────────────────────

func TestDisbursementHandler_List_Success(t *testing.T) {
	svc := &mockDisbursementService{
		listFn: func(_ context.Context, _ domain.DisbursementFilters, _ sharedDomain.ID) ([]*domain.Disbursement, int64, error) {
			return []*domain.Disbursement{newTestDisbursement()}, 1, nil
		},
	}
	r := setupDisbursementRouter(svc)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/disbursements", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	m := parseBody(t, w)
	data := m["data"].(map[string]interface{})
	assert.Equal(t, float64(1), data["total"])
}

func TestDisbursementHandler_List_PageSizeCappedAt100(t *testing.T) {
	var capturedFilters domain.DisbursementFilters
	svc := &mockDisbursementService{
		listFn: func(_ context.Context, f domain.DisbursementFilters, _ sharedDomain.ID) ([]*domain.Disbursement, int64, error) {
			capturedFilters = f
			return []*domain.Disbursement{}, 0, nil
		},
	}
	r := setupDisbursementRouter(svc)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/disbursements?page_size=9999", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, 100, capturedFilters.PageSize, "page_size must be capped at 100")
}

func TestDisbursementHandler_List_FilterByStatus(t *testing.T) {
	var capturedFilters domain.DisbursementFilters
	svc := &mockDisbursementService{
		listFn: func(_ context.Context, f domain.DisbursementFilters, _ sharedDomain.ID) ([]*domain.Disbursement, int64, error) {
			capturedFilters = f
			return []*domain.Disbursement{}, 0, nil
		},
	}
	r := setupDisbursementRouter(svc)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/disbursements?status=pending_signature", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	require.NotNil(t, capturedFilters.Status)
	assert.Equal(t, domain.DisbursementStatusPendingSignature, *capturedFilters.Status)
}

func TestDisbursementHandler_List_SeveralStatuses(t *testing.T) {
	var capturedFilters domain.DisbursementFilters
	svc := &mockDisbursementService{
		listFn: func(_ context.Context, f domain.DisbursementFilters, _ sharedDomain.ID) ([]*domain.Disbursement, int64, error) {
			capturedFilters = f
			return []*domain.Disbursement{}, 0, nil
		},
	}
	r := setupDisbursementRouter(svc)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/disbursements?status=draft,pending_signature,%20deposited", nil))

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Nil(t, capturedFilters.Status)
	assert.Equal(t, []domain.DisbursementStatus{"draft", "pending_signature", "deposited"}, capturedFilters.Statuses)
}

type fakeFundingReader struct {
	funding map[string]services.DisbursementFunding
}

func (f fakeFundingReader) ForDisbursements(context.Context, sharedDomain.ID, []sharedDomain.ID) (map[string]services.DisbursementFunding, error) {
	return f.funding, nil
}

func TestDisbursementHandler_List_ShowsFunding(t *testing.T) {
	withAdvance, plain := newTestDisbursement(), newTestDisbursement()
	plain.ID = sharedDomain.NewID() // the fixture always uses the same id
	svc := &mockDisbursementService{
		listFn: func(context.Context, domain.DisbursementFilters, sharedDomain.ID) ([]*domain.Disbursement, int64, error) {
			return []*domain.Disbursement{withAdvance, plain}, 2, nil
		},
	}
	batchID := "batch-3"
	gin.SetMode(gin.TestMode)
	r := gin.New()
	h := NewDisbursementHandler(svc).WithFundingReader(fakeFundingReader{funding: map[string]services.DisbursementFunding{
		withAdvance.ID.String(): {Source: "owner_funds", Advance: 50_000, AdvanceStatus: "approved", BatchID: &batchID, BatchReference: "B20261207-03"},
	}})
	r.Use(func(c *gin.Context) {
		c.Set("tenant_id", testTenantID())
		c.Set("user_id", testUserID())
		c.Next()
	})
	r.GET("/api/v1/disbursements", h.List)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/disbursements", nil))
	require.Equal(t, http.StatusOK, w.Code)
	items := parseBody(t, w)["data"].(map[string]interface{})["items"].([]interface{})
	first := items[0].(map[string]interface{})["funding"].(map[string]interface{})
	assert.Equal(t, "owner_funds", first["source"])
	assert.Equal(t, float64(50_000), first["advance"])
	assert.Equal(t, "B20261207-03", first["batch_reference"])
	second := items[1].(map[string]interface{})["funding"].(map[string]interface{})
	assert.Equal(t, "owner_funds", second["source"], "worked out from the payee type when not in a batch")
	assert.Equal(t, float64(0), second["advance"])
}

func TestDisbursementFundingSource(t *testing.T) {
	assert.Equal(t, "owner_funds", services.DisbursementFundingSource("owner"))
	assert.Equal(t, "deposit", services.DisbursementFundingSource("renter"))
	assert.Equal(t, "tax_withheld", services.DisbursementFundingSource("tax_authority"))
	assert.Equal(t, "agency_funds", services.DisbursementFundingSource("vendor"))
}

// ─── GET /disbursements/:id ───────────────────────────────────────────────────

func TestDisbursementHandler_GetByID_Success(t *testing.T) {
	svc := &mockDisbursementService{
		getByIDFn: func(_ context.Context, id, _ sharedDomain.ID) (*domain.Disbursement, error) {
			d := newTestDisbursement()
			d.ID = id
			return d, nil
		},
	}
	r := setupDisbursementRouter(svc)

	w := httptest.NewRecorder()
	url := fmt.Sprintf("/api/v1/disbursements/%s", testDisbursementID().String())
	req := httptest.NewRequest(http.MethodGet, url, nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestDisbursementHandler_GetByID_NotFound(t *testing.T) {
	svc := &mockDisbursementService{
		getByIDFn: func(_ context.Context, _, _ sharedDomain.ID) (*domain.Disbursement, error) {
			return nil, sharedDomain.NewDomainError("disbursement_not_found", "not found")
		},
	}
	r := setupDisbursementRouter(svc)

	w := httptest.NewRecorder()
	url := fmt.Sprintf("/api/v1/disbursements/%s", testDisbursementID().String())
	req := httptest.NewRequest(http.MethodGet, url, nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
	m := parseBody(t, w)
	assert.Equal(t, "DISBURSEMENT_NOT_FOUND", m["code"])
}

func TestDisbursementHandler_GetByID_InvalidID(t *testing.T) {
	svc := &mockDisbursementService{}
	r := setupDisbursementRouter(svc)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/disbursements/not-a-uuid", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	m := parseBody(t, w)
	assert.Equal(t, "INVALID_ID", m["code"])
}

// ─── PATCH /disbursements/:id (action / transition mode) ─────────────────────

func TestDisbursementHandler_Patch_TransitionRequestSignature(t *testing.T) {
	var capturedAction services.TransitionAction
	svc := &mockDisbursementService{
		transitionFn: func(_ context.Context, _ sharedDomain.ID, action services.TransitionAction, _ services.TransitionPayload, _, _ sharedDomain.ID) (*domain.Disbursement, error) {
			capturedAction = action
			return newTestDisbursement(), nil
		},
	}
	r := setupDisbursementRouter(svc)

	action := "request_signature"
	body := bodyJSON(dto.PatchDisbursementRequest{Action: &action})
	w := httptest.NewRecorder()
	url := fmt.Sprintf("/api/v1/disbursements/%s", testDisbursementID().String())
	req := httptest.NewRequest(http.MethodPatch, url, body)
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, services.ActionRequestSignature, capturedAction)
}

func TestDisbursementHandler_Patch_MarkDeposited_MissingReference(t *testing.T) {
	svc := &mockDisbursementService{}
	r := setupDisbursementRouter(svc)

	action := "mark_deposited"
	// Neither deposit_document_id nor deposit_reference provided → rejected.
	body := bodyJSON(dto.PatchDisbursementRequest{Action: &action})
	w := httptest.NewRecorder()
	url := fmt.Sprintf("/api/v1/disbursements/%s", testDisbursementID().String())
	req := httptest.NewRequest(http.MethodPatch, url, body)
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	m := parseBody(t, w)
	assert.Equal(t, "MISSING_DEPOSIT_REFERENCE", m["code"])
}

func TestDisbursementHandler_Patch_MarkDeposited_AcceptsReferenceOnly(t *testing.T) {
	// With a free-text reference and no document UUID, the request must
	// pass handler validation (no MISSING_DEPOSIT_REFERENCE error). Agencies
	// that don't upload scans rely on this. The mock service returns a
	// disbursement so the handler can render a success response.
	gotPayload := services.TransitionPayload{}
	svc := &mockDisbursementService{
		transitionFn: func(_ context.Context, _ sharedDomain.ID, _ services.TransitionAction, payload services.TransitionPayload, _, _ sharedDomain.ID) (*domain.Disbursement, error) {
			gotPayload = payload
			return newTestDisbursement(), nil
		},
	}
	r := setupDisbursementRouter(svc)

	action := "mark_deposited"
	body := bodyJSON(dto.PatchDisbursementRequest{
		Action:           &action,
		DepositReference: "BANK-SLIP-2026-001234",
	})
	w := httptest.NewRecorder()
	url := fmt.Sprintf("/api/v1/disbursements/%s", testDisbursementID().String())
	req := httptest.NewRequest(http.MethodPatch, url, body)
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "BANK-SLIP-2026-001234", gotPayload.DepositReference,
		"handler must forward the free-text deposit_reference to the service")
}

func TestDisbursementHandler_Patch_Confirm_MissingReference(t *testing.T) {
	svc := &mockDisbursementService{}
	r := setupDisbursementRouter(svc)

	action := "confirm"
	body := bodyJSON(dto.PatchDisbursementRequest{Action: &action})
	w := httptest.NewRecorder()
	url := fmt.Sprintf("/api/v1/disbursements/%s", testDisbursementID().String())
	req := httptest.NewRequest(http.MethodPatch, url, body)
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	m := parseBody(t, w)
	assert.Equal(t, "MISSING_CONFIRMATION_REFERENCE", m["code"])
}

func TestDisbursementHandler_Patch_TransitionInvalid(t *testing.T) {
	svc := &mockDisbursementService{
		transitionFn: func(_ context.Context, _ sharedDomain.ID, _ services.TransitionAction, _ services.TransitionPayload, _, _ sharedDomain.ID) (*domain.Disbursement, error) {
			return nil, sharedDomain.NewDomainError("invalid_disbursement_transition", "bad transition")
		},
	}
	r := setupDisbursementRouter(svc)

	action := "validate"
	body := bodyJSON(dto.PatchDisbursementRequest{Action: &action})
	w := httptest.NewRecorder()
	url := fmt.Sprintf("/api/v1/disbursements/%s", testDisbursementID().String())
	req := httptest.NewRequest(http.MethodPatch, url, body)
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusConflict, w.Code)
	m := parseBody(t, w)
	assert.Equal(t, "INVALID_DISBURSEMENT_TRANSITION", m["code"])
}

// ─── PATCH /disbursements/:id (edit / draft-edit mode) ───────────────────────

func TestDisbursementHandler_Patch_EditDraft_Success(t *testing.T) {
	notes := "updated notes"
	svc := &mockDisbursementService{
		updateDraftFn: func(_ context.Context, _ sharedDomain.ID, _ services.UpdateDraftFields, _, _ sharedDomain.ID) (*domain.Disbursement, error) {
			d := newTestDisbursement()
			d.Notes = notes
			return d, nil
		},
	}
	r := setupDisbursementRouter(svc)

	body := bodyJSON(dto.PatchDisbursementRequest{Notes: &notes})
	w := httptest.NewRecorder()
	url := fmt.Sprintf("/api/v1/disbursements/%s", testDisbursementID().String())
	req := httptest.NewRequest(http.MethodPatch, url, body)
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestDisbursementHandler_Patch_EditNotAllowedAfterDraft(t *testing.T) {
	notes := "too late"
	svc := &mockDisbursementService{
		updateDraftFn: func(_ context.Context, _ sharedDomain.ID, _ services.UpdateDraftFields, _, _ sharedDomain.ID) (*domain.Disbursement, error) {
			return nil, sharedDomain.NewDomainError("disbursement_not_editable", "not in draft")
		},
	}
	r := setupDisbursementRouter(svc)

	body := bodyJSON(dto.PatchDisbursementRequest{Notes: &notes})
	w := httptest.NewRecorder()
	url := fmt.Sprintf("/api/v1/disbursements/%s", testDisbursementID().String())
	req := httptest.NewRequest(http.MethodPatch, url, body)
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusConflict, w.Code)
	m := parseBody(t, w)
	assert.Equal(t, "DISBURSEMENT_NOT_EDITABLE", m["code"])
}

// ─── PATCH /disbursements/:id mixed-body rejection ────────────────────────────

func TestDisbursementHandler_Patch_MixedBodyRejected(t *testing.T) {
	svc := &mockDisbursementService{}
	r := setupDisbursementRouter(svc)

	action := "request_signature"
	notes := "also included"
	body := bodyJSON(dto.PatchDisbursementRequest{
		Action: &action,
		Notes:  &notes, // edit field present alongside action — must be rejected
	})
	w := httptest.NewRecorder()
	url := fmt.Sprintf("/api/v1/disbursements/%s", testDisbursementID().String())
	req := httptest.NewRequest(http.MethodPatch, url, body)
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	m := parseBody(t, w)
	assert.Equal(t, "BODY_MIXES_TRANSITION_AND_EDIT", m["code"])
}

// ─── GET /disbursements/kpis ──────────────────────────────────────────────────

func TestDisbursementHandler_GetKPIs_Success(t *testing.T) {
	svc := &mockDisbursementService{
		listFn: func(_ context.Context, filters domain.DisbursementFilters, _ sharedDomain.ID) ([]*domain.Disbursement, int64, error) {
			// Return one item regardless of status bucket.
			d := newTestDisbursement()
			if filters.Status != nil {
				d.Status = *filters.Status
			}
			return []*domain.Disbursement{d}, 1, nil
		},
	}
	r := setupDisbursementRouter(svc)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/disbursements/kpis", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	m := parseBody(t, w)
	data := m["data"].(map[string]interface{})
	assert.NotNil(t, data["pending_signature_count"])
	assert.NotNil(t, data["currency"])
}

// ─── Pagination default + cap ─────────────────────────────────────────────────

func TestParsePaginationDisbursement_Defaults(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	var page, pageSize int
	r.GET("/test", func(c *gin.Context) {
		page, pageSize = parsePaginationDisbursement(c)
		c.Status(http.StatusOK)
	})

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, 1, page)
	assert.Equal(t, 25, pageSize)
}

func TestParsePaginationDisbursement_Cap100(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	var pageSize int
	r.GET("/test", func(c *gin.Context) {
		_, pageSize = parsePaginationDisbursement(c)
		c.Status(http.StatusOK)
	})

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/test?page_size=500", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, 100, pageSize)
}

// ─── /disbursements/:id/payments ──────────────────────────────────────────────

func TestDisbursementHandler_CreatePayment_MapsRequest(t *testing.T) {
	var got domain.PaymentInput
	svc := &mockDisbursementService{
		recordPaymentFn: func(_ context.Context, _ sharedDomain.ID, in domain.PaymentInput, _, _ sharedDomain.ID) (*domain.Disbursement, *domain.DisbursementPayment, error) {
			got = in
			d := newTestDisbursement()
			p := &domain.DisbursementPayment{ID: sharedDomain.NewID(), DisbursementID: d.ID, Amount: in.Amount,
				Channel: in.Channel, RecipientType: domain.PaymentRecipientThirdParty, PaidAt: in.PaidAt}
			return d, p, nil
		},
	}
	r := setupDisbursementRouter(svc)
	body := bodyJSON(map[string]interface{}{
		"amount": map[string]interface{}{"amount": 30000.0, "currency": "XOF"}, "channel": "orange_money",
		"channel_detail": "07 08 29 02 75", "recipient_type": "third_party", "recipient_name": "M. TEH Toh",
		"paid_at": "2026-04-20", "reference": "OM-1",
	})
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/disbursements/"+testDisbursementID().String()+"/payments", body)
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
	assert.Equal(t, int64(30000), got.Amount.Amount)
	assert.Equal(t, "orange_money", got.Channel)
	assert.Equal(t, domain.PaymentRecipientThirdParty, got.RecipientType)
	assert.Equal(t, "M. TEH Toh", got.RecipientName)
	assert.Equal(t, "2026-04-20", got.PaidAt.Format("2006-01-02"))
	data := parseBody(t, w)["data"].(map[string]interface{})
	assert.Equal(t, "orange_money", data["payment"].(map[string]interface{})["channel"])
	assert.NotNil(t, data["disbursement"])
}

func TestDisbursementHandler_CreatePayment_ExceedsRemainingIsConflict(t *testing.T) {
	svc := &mockDisbursementService{
		recordPaymentFn: func(context.Context, sharedDomain.ID, domain.PaymentInput, sharedDomain.ID, sharedDomain.ID) (*domain.Disbursement, *domain.DisbursementPayment, error) {
			return nil, nil, sharedDomain.NewDomainError("payment_exceeds_remaining", "payment is more than what is still owed")
		},
	}
	r := setupDisbursementRouter(svc)
	body := bodyJSON(map[string]interface{}{"amount": map[string]interface{}{"amount": 1.0, "currency": "XOF"}, "channel": "cash"})
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/disbursements/"+testDisbursementID().String()+"/payments", body)
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusConflict, w.Code)
	assert.Contains(t, w.Body.String(), "PAYMENT_EXCEEDS_REMAINING")
}

func TestDisbursementHandler_ListPayments_PaidAndRemaining(t *testing.T) {
	svc := &mockDisbursementService{
		getByIDFn: func(context.Context, sharedDomain.ID, sharedDomain.ID) (*domain.Disbursement, error) {
			return newTestDisbursement(), nil // 50000 XOF
		},
		listPaymentsFn: func(context.Context, sharedDomain.ID, sharedDomain.ID) ([]*domain.DisbursementPayment, error) {
			return []*domain.DisbursementPayment{{ID: sharedDomain.NewID(), Amount: sharedDomain.NewMoneyFromMinorUnits(20000, "XOF"), Channel: "wave"}}, nil
		},
	}
	r := setupDisbursementRouter(svc)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/disbursements/"+testDisbursementID().String()+"/payments", nil))

	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	data := parseBody(t, w)["data"].(map[string]interface{})
	assert.Len(t, data["payments"], 1)
	assert.Equal(t, 20000.0, data["paid"].(map[string]interface{})["amount"])
	assert.Equal(t, 30000.0, data["remaining"].(map[string]interface{})["amount"])
}
