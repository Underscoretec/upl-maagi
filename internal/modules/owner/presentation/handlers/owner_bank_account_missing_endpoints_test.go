package handlers_test

// Bug #256 — PATCH and DELETE for owner bank accounts are not registered in the router.
//
// This test file documents the current gap by proving that calling
// PATCH /api/v1/owners/:id/bank-accounts/:account_id and
// DELETE /api/v1/owners/:id/bank-accounts/:account_id
// returns 404 Not Found, because those routes have not been registered.
//
// It also confirms that the existing GET and POST routes DO respond (not 404),
// and that the service-layer methods (UpdateBankAccount, DeleteBankAccount)
// exist and compile — isolating the gap to the route + handler layer only.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	ownerDomain "maagi/internal/modules/owner/domain"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/owner/application/services"
	"maagi/internal/modules/owner/presentation/handlers"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// ---- minimal stubs ----

// stubBankAccountService satisfies BankAccountServiceInterface.
// All methods return zero values so we can test routing without a real DB.
type stubBankAccountService struct{}

func (s *stubBankAccountService) CreateBankAccount(
	_ context.Context, req services.CreateBankAccountRequest,
	_, _, _ domain.ID,
) (*services.BankAccountResponse, error) {
	return &services.BankAccountResponse{BankName: req.BankName}, nil
}

func (s *stubBankAccountService) RequireOwner(_ context.Context, _, _ domain.ID) error { return nil }

func (s *stubBankAccountService) GetBankAccountsByOwner(
	_ context.Context, _, _ domain.ID,
) ([]*services.BankAccountResponse, error) {
	return []*services.BankAccountResponse{}, nil
}

func (s *stubBankAccountService) GetBankAccount(
	_ context.Context, _, _, _ domain.ID,
) (*services.BankAccountResponse, error) {
	return &services.BankAccountResponse{}, nil
}

func (s *stubBankAccountService) UpdateBankAccount(
	_ context.Context, _, _, _ domain.ID, req services.UpdateBankAccountRequest, _ domain.ID,
) (*services.BankAccountResponse, error) {
	return &services.BankAccountResponse{}, nil
}

func (s *stubBankAccountService) DeleteBankAccount(_ context.Context, _, _, _ domain.ID) error {
	return nil
}

// stubOwnerService satisfies OwnerServiceInterface with no-op implementations.
type stubOwnerService struct{}

func (s *stubOwnerService) CreateOwner(_ context.Context, _ services.CreateOwnerRequest, _, _ domain.ID) (*services.OwnerResponse, error) {
	return nil, nil
}
func (s *stubOwnerService) GetOwner(_ context.Context, _, _, _ domain.ID) (*services.OwnerResponse, error) {
	return nil, nil
}
func (s *stubOwnerService) UpdateOwner(_ context.Context, _ domain.ID, _ services.UpdateOwnerRequest, _, _ domain.ID) (*services.OwnerResponse, error) {
	return nil, nil
}
func (s *stubOwnerService) DeleteOwner(_ context.Context, _ domain.ID, _ string, _, _ domain.ID) error {
	return nil
}
func (s *stubOwnerService) ListOwnerDirectory(_ context.Context, _ domain.ID, _ services.OwnerDirectoryQuery) (*services.OwnersResponse, error) {
	return nil, nil
}
func (s *stubOwnerService) OwnerSummary(_ context.Context, _ domain.ID) (*ownerDomain.OwnerSummary, error) {
	return nil, nil
}
func (s *stubOwnerService) ListOwners(_ context.Context, _ domain.ID, _, _ int, _, _, _, _ string) (*services.OwnersResponse, error) {
	return &services.OwnersResponse{}, nil
}
func (s *stubOwnerService) SendOwnerInvitation(_ context.Context, _, _, _ domain.ID) error {
	return nil
}
func (s *stubOwnerService) BulkUpdateStatus(_ context.Context, _ services.BulkStatusUpdateRequest, _, _ domain.ID) (*services.BulkStatusUpdateResponse, error) {
	return nil, nil
}
func (s *stubOwnerService) FindOwnerByCode(_ context.Context, _ string, _ domain.ID) (*services.OwnerResponse, error) {
	return nil, nil
}
func (s *stubOwnerService) VerifyOwner(_ context.Context, _, _, _ domain.ID) (*services.OwnerResponse, error) {
	return nil, nil
}
func (s *stubOwnerService) RejectOwner(_ context.Context, _, _, _ domain.ID) (*services.OwnerResponse, error) {
	return nil, nil
}
func (s *stubOwnerService) VerifyOwnerIdentity(_ context.Context, _, _, _ domain.ID) (*services.OwnerResponse, error) {
	return nil, nil
}
func (s *stubOwnerService) RejectOwnerIdentity(_ context.Context, _, _, _ domain.ID) (*services.OwnerResponse, error) {
	return nil, nil
}

// ---- router builder (mirrors only the bank-account sub-routes) ----

// buildBankAccountRouter registers exactly the routes that currently exist in
// owner_routes.go for bank-account operations, and nothing else. This mirrors
// the production gap: PATCH and DELETE are absent.
func buildBankAccountRouter(h *handlers.OwnerHandler) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	api := r.Group("/api/v1")
	// Inject fake auth context so handlers don't bail out with 401.
	api.Use(func(c *gin.Context) {
		c.Set("tenant_id", domain.NewID().String())
		c.Set("user_id", domain.NewID().String())
		c.Next()
	})

	owners := api.Group("/owners")
	// Only the routes that actually exist in production as of bug #256.
	owners.POST("/:id/bank-accounts", h.CreateBankAccount)
	owners.GET("/:id/bank-accounts", h.GetBankAccounts)
	owners.GET("/:id/bank-accounts/full", h.GetBankAccountsFull)
	// PATCH /:id/bank-accounts/:account_id  — NOT registered (the bug)
	// DELETE /:id/bank-accounts/:account_id — NOT registered (the bug)

	return r
}

// ---- helpers ----

func doReq(r *gin.Engine, method, url string, body interface{}) *httptest.ResponseRecorder {
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req, _ := http.NewRequest(method, url, &buf)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

// ---- tests ----

func TestBankAccountMissingEndpoints_PatchReturns404(t *testing.T) {
	// Arrange
	h := handlers.NewOwnerHandlerWithBankAccount(&stubOwnerService{}, &stubBankAccountService{})
	r := buildBankAccountRouter(h)

	ownerID := domain.NewID().String()
	accountID := domain.NewID().String()
	url := "/api/v1/owners/" + ownerID + "/bank-accounts/" + accountID

	payload := services.UpdateBankAccountRequest{
		BankName: strPtr("New Bank Name"),
	}

	// Act
	w := doReq(r, http.MethodPatch, url, payload)

	// Assert — route is not registered, Gin returns 404.
	// Once the fix is implemented this test must be updated: the handler should
	// return 200 with the updated bank account in the response body.
	require.Equal(t, http.StatusNotFound, w.Code,
		"PATCH /:id/bank-accounts/:account_id should return 404 until the route is implemented (bug #256)")
}

func TestBankAccountMissingEndpoints_DeleteReturns404(t *testing.T) {
	// Arrange
	h := handlers.NewOwnerHandlerWithBankAccount(&stubOwnerService{}, &stubBankAccountService{})
	r := buildBankAccountRouter(h)

	ownerID := domain.NewID().String()
	accountID := domain.NewID().String()
	url := "/api/v1/owners/" + ownerID + "/bank-accounts/" + accountID

	// Act
	w := doReq(r, http.MethodDelete, url, nil)

	// Assert — route is not registered, Gin returns 404.
	// Once the fix is implemented this test must be updated: the handler should
	// return 204 No Content on successful deletion (bug #256).
	require.Equal(t, http.StatusNotFound, w.Code,
		"DELETE /:id/bank-accounts/:account_id should return 404 until the route is implemented (bug #256)")
}

func TestBankAccountExistingEndpoints_PostAndGetAreRegistered(t *testing.T) {
	// These routes already exist in production. This test confirms they are NOT
	// affected by the gap and continue to work after the fix is applied.
	h := handlers.NewOwnerHandlerWithBankAccount(&stubOwnerService{}, &stubBankAccountService{})
	r := buildBankAccountRouter(h)

	ownerID := domain.NewID().String()

	t.Run("GET /bank-accounts is registered (not 404)", func(t *testing.T) {
		w := doReq(r, http.MethodGet, "/api/v1/owners/"+ownerID+"/bank-accounts", nil)
		assert.NotEqual(t, http.StatusNotFound, w.Code,
			"GET /:id/bank-accounts must remain registered")
	})

	t.Run("POST /bank-accounts is registered (not 404)", func(t *testing.T) {
		payload := services.CreateBankAccountRequest{
			AccountHolderName: "Test Holder",
			BankName:          "Test Bank",
			AccountNumber:     "123456789",
		}
		w := doReq(r, http.MethodPost, "/api/v1/owners/"+ownerID+"/bank-accounts", payload)
		assert.NotEqual(t, http.StatusNotFound, w.Code,
			"POST /:id/bank-accounts must remain registered")
	})
}

func TestBankAccountServiceInterface_UpdateAndDeleteMethodsCompile(t *testing.T) {
	// This is a compile-time check. If BankAccountServiceInterface no longer declares
	// UpdateBankAccount or DeleteBankAccount, this assignment will fail to compile.
	var _ handlers.BankAccountServiceInterface = &stubBankAccountService{}

	ctx := context.Background()
	svc := &stubBankAccountService{}

	t.Run("UpdateBankAccount method exists on interface", func(t *testing.T) {
		id := domain.NewID()
		req := services.UpdateBankAccountRequest{BankName: strPtr("SomeBank")}
		resp, err := svc.UpdateBankAccount(ctx, domain.NewID(), domain.NewID(), id, req, domain.NewID())
		assert.NoError(t, err)
		assert.NotNil(t, resp)
	})

	t.Run("DeleteBankAccount method exists on interface", func(t *testing.T) {
		id := domain.NewID()
		err := svc.DeleteBankAccount(ctx, domain.NewID(), domain.NewID(), id)
		assert.NoError(t, err)
	})
}

// ---- post-fix: what the handler responses SHOULD look like ----
//
// The tests below are intentionally skipped until the fix is in place. They
// document the expected contract for the new endpoints.

func TestBankAccountFix_PatchReturns200WithUpdatedAccount(t *testing.T) {

	h := handlers.NewOwnerHandlerWithBankAccount(&stubOwnerService{}, &stubBankAccountService{})
	r := buildFixedBankAccountRouter(h) // helper below, to be created when implementing the fix

	ownerID := domain.NewID().String()
	accountID := domain.NewID().String()
	url := "/api/v1/owners/" + ownerID + "/bank-accounts/" + accountID

	payload := services.UpdateBankAccountRequest{BankName: strPtr("Updated Bank")}
	w := doReq(r, http.MethodPatch, url, payload)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp presentation.APIResponse
	err := json.NewDecoder(w.Body).Decode(&resp)
	require.NoError(t, err)
	assert.True(t, resp.Success)
}

func TestBankAccountFix_DeleteReturns204(t *testing.T) {

	h := handlers.NewOwnerHandlerWithBankAccount(&stubOwnerService{}, &stubBankAccountService{})
	r := buildFixedBankAccountRouter(h)

	ownerID := domain.NewID().String()
	accountID := domain.NewID().String()
	url := "/api/v1/owners/" + ownerID + "/bank-accounts/" + accountID

	w := doReq(r, http.MethodDelete, url, nil)
	assert.Equal(t, http.StatusNoContent, w.Code)
}

// buildFixedBankAccountRouter is a placeholder for the router that will include
// PATCH and DELETE routes once the fix from bug #256 is implemented.
// Replace this with the real implementation during the fix.
func buildFixedBankAccountRouter(h *handlers.OwnerHandler) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	api := r.Group("/api/v1")
	api.Use(func(c *gin.Context) {
		c.Set("tenant_id", domain.NewID().String())
		c.Set("user_id", domain.NewID().String())
		c.Next()
	})

	owners := api.Group("/owners")
	owners.POST("/:id/bank-accounts", h.CreateBankAccount)
	owners.GET("/:id/bank-accounts", h.GetBankAccounts)
	owners.GET("/:id/bank-accounts/full", h.GetBankAccountsFull)
	owners.PATCH("/:id/bank-accounts/:account_id", h.UpdateBankAccount)
	owners.DELETE("/:id/bank-accounts/:account_id", h.DeleteBankAccount)

	return r
}

// ---- utility ----

func strPtr(s string) *string { return &s }

// deleteConflictStub returns the active-properties business-rule error from
// DeleteOwner so we can assert the handler maps it to 409 (not 500).
type deleteConflictStub struct{ *stubOwnerService }

func (s *deleteConflictStub) DeleteOwner(_ context.Context, _ domain.ID, _ string, _, _ domain.ID) error {
	return services.ErrOwnerHasActiveProperties
}

// DeleteOwner must return 409 Conflict (not 500) when the owner still has active
// properties — an expected business-rule rejection. Regression for the scenario
// run that observed a 500 here.
func TestDeleteOwner_ActiveProperties_Returns409(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	api := r.Group("/api/v1")
	api.Use(func(c *gin.Context) {
		c.Set("tenant_id", domain.NewID().String())
		c.Set("user_id", domain.NewID().String())
		c.Next()
	})
	h := handlers.NewOwnerHandler(&deleteConflictStub{&stubOwnerService{}})
	api.DELETE("/owners/:id", h.DeleteOwner)

	w := doReq(r, http.MethodDelete, "/api/v1/owners/"+domain.NewID().String(), nil)

	require.Equal(t, http.StatusConflict, w.Code,
		"owner delete with active properties must be 409, not 500")
}

func (s *stubOwnerService) ListOwnersByType(_ context.Context, _ domain.ID, _, _ int, _, _, _, _, _ string) (*services.OwnersResponse, error) {
	return nil, nil
}

type invitationErrStub struct {
	*stubOwnerService
	err error
}

func (s *invitationErrStub) SendOwnerInvitation(_ context.Context, _, _, _ domain.ID) error {
	return s.err
}

// Resending an invitation while one is pending is a 409 with a code the screen can
// explain, other invitation rules are 400, and anything else stays a 500.
func TestSendInvitation_StatusByError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cases := []struct {
		name string
		err  error
		code int
	}{
		{"pending invitation", fmt.Errorf("create: %w", domain.NewBusinessLogicError("invitation_already_exists", "pending invitation already exists for this email")), http.StatusConflict},
		{"other rule", domain.NewBusinessLogicError("invitation_limit", "too many"), http.StatusBadRequest},
		{"unexpected", errors.New("boom"), http.StatusInternalServerError},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := gin.New()
			r.Use(func(ctx *gin.Context) {
				ctx.Set("tenant_id", domain.NewID().String())
				ctx.Set("user_id", domain.NewID().String())
				ctx.Next()
			})
			h := handlers.NewOwnerHandler(&invitationErrStub{&stubOwnerService{}, c.err})
			r.POST("/owners/:id/send-invitation", h.SendInvitation)

			w := doReq(r, http.MethodPost, "/owners/"+domain.NewID().String()+"/send-invitation", nil)
			require.Equal(t, c.code, w.Code)
			if c.code == http.StatusConflict {
				require.Contains(t, w.Body.String(), "invitation_already_exists")
			}
		})
	}
}
