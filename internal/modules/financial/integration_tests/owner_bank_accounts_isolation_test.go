//go:build integration

package integration_tests

// Owner bank accounts through the real HTTP routes, two agencies, one
// database: the owner routes (owner handlers + BankAccountService), the
// bootstrap adapter that stores them as party accounts, the financial
// PartyAccountService and repository with encryption, and row-level security
// enforced by running as app_user (the role production uses).
//
// It proves that an agency can only reach its own owners' accounts (every
// route answers 404 for another agency's owner or account, and nothing is
// changed), that an account of another owner of the same agency is not
// reachable through the wrong owner, that the Payment Center sees the same
// record, and that account numbers are encrypted at rest.

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/cmd/api/bootstrap/modules"
	financialSvc "maagi/internal/modules/financial/application/services"
	financialDomain "maagi/internal/modules/financial/domain"
	financialRepos "maagi/internal/modules/financial/infrastructure/repositories"
	ownerServices "maagi/internal/modules/owner/application/services"
	ownerRepos "maagi/internal/modules/owner/infrastructure/repositories"
	ownerHandlers "maagi/internal/modules/owner/presentation/handlers"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/encryption"
)

func insertIsolationOwner(t *testing.T, db *sql.DB, id, tenantID, createdBy uuid.UUID, first, last string) {
	t.Helper()
	_, err := db.Exec(`
		INSERT INTO owner.owners (id, tenant_id, owner_type, first_name, last_name, email, status, created_by, updated_by, created_at, updated_at)
		VALUES ($1, $2, 'individual', $3, $4, $5, 'active', $6, $6, NOW(), NOW())`,
		id, tenantID, first, last, id.String()+"@example.ci", createdBy)
	require.NoError(t, err)
}

func TestOwnerBankAccounts_AgencyIsolation_HTTP(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test (testcontainer)")
	}
	require.NotNil(t, sharedTestDB, "sharedTestDB must be provisioned by TestMain")

	// Row-level security applies only to a non-superuser: run every tenant
	// transaction as app_user, as production does.
	prevRole := database.GetExecutionRole()
	database.SetExecutionRole("app_user")
	defer database.SetExecutionRole(prevRole)

	actor := uuid.New()
	agencyA, agencyB := uuid.New(), uuid.New()
	insertPaymentMethodTenant(t, sharedTestDB, agencyA, actor, "isolation_a_"+agencyA.String()[:8], "west_africa")
	insertPaymentMethodTenant(t, sharedTestDB, agencyB, actor, "isolation_b_"+agencyB.String()[:8], "west_africa")
	ownerA, ownerA2, ownerB := uuid.New(), uuid.New(), uuid.New()
	insertIsolationOwner(t, sharedTestDB, ownerA, agencyA, actor, "Awa", "Koné")
	insertIsolationOwner(t, sharedTestDB, ownerA2, agencyA, actor, "Yao", "Kouassi")
	insertIsolationOwner(t, sharedTestDB, ownerB, agencyB, actor, "Brou", "Aka")

	// Real services and repositories, encryption on.
	t.Setenv("PARTY_ACCOUNTS_IT_KEY", base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{5}, 32)))
	keys, err := encryption.NewLocalKeyProvider(&encryption.LocalKeyProviderConfig{
		EnvKeyName: "PARTY_ACCOUNTS_IT_KEY", EnvVersionName: "PARTY_ACCOUNTS_IT_KEY_VERSION",
	})
	require.NoError(t, err)
	partyRepo := financialRepos.NewPartyAccountRepository(sharedPilotPool, encryption.NewFieldEncryptor(keys))
	partySvc := financialSvc.NewPartyAccountService(partyRepo, partyRepo, database.NewPgxTxManager(sharedPilotPool), &noopLogger{})
	ownerSvc := ownerServices.NewOwnerService(ownerRepos.NewOwnerRepository(sharedPilotPool), nil)
	accounts := modules.NewOwnerPartyAccounts()
	accounts.Wire(partySvc, func(ctx context.Context, tenantID, ownerID sharedDomain.ID) (string, error) {
		o, err := ownerSvc.GetOwner(ctx, tenantID, ownerID)
		if err != nil {
			return "", err
		}
		return o.GetFullName(), nil
	})
	bankSvc := ownerServices.NewBankAccountService(accounts, ownerSvc)
	handler := ownerHandlers.NewOwnerHandlerWithBankAccount(nil, bankSvc)

	gin.SetMode(gin.TestMode)
	routerFor := func(agency uuid.UUID) *gin.Engine {
		r := gin.New()
		userID := uuid.New().String()
		r.Use(func(c *gin.Context) {
			// What the auth and tenant middleware put on a real request.
			c.Set("tenant_id", agency.String())
			c.Set("user_id", userID)
			ctx := database.ContextWithTenant(c.Request.Context(), agency.String())
			ctx = database.ContextWithUserID(ctx, userID)
			ctx = database.ContextWithUserRole(ctx, "agency_admin")
			c.Request = c.Request.WithContext(ctx)
			c.Next()
		})
		g := r.Group("/api/v1/owners")
		g.POST("/:id/bank-accounts", handler.CreateBankAccount)
		g.GET("/:id/bank-accounts", handler.GetBankAccounts)
		g.PATCH("/:id/bank-accounts/:account_id", handler.UpdateBankAccount)
		g.DELETE("/:id/bank-accounts/:account_id", handler.DeleteBankAccount)
		return r
	}
	asA, asB := routerFor(agencyA), routerFor(agencyB)

	do := func(r *gin.Engine, method, path string, body interface{}) *httptest.ResponseRecorder {
		var buf bytes.Buffer
		if body != nil {
			require.NoError(t, json.NewEncoder(&buf).Encode(body))
		}
		req := httptest.NewRequest(method, path, &buf)
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w
	}
	accountsPath := func(owner uuid.UUID) string { return "/api/v1/owners/" + owner.String() + "/bank-accounts" }
	listCount := func(r *gin.Engine, owner uuid.UUID) int {
		w := do(r, http.MethodGet, accountsPath(owner), nil)
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
		var env struct {
			Data []map[string]interface{} `json:"data"`
		}
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &env))
		return len(env.Data)
	}

	// Agency A creates an account for its owner.
	w := do(asA, http.MethodPost, accountsPath(ownerA), map[string]interface{}{
		"account_holder_name": "Awa Koné", "bank_name": "SGBCI", "account_number": "000111222333", "is_primary": true,
	})
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
	var created struct {
		Data struct {
			ID            string `json:"id"`
			AccountNumber string `json:"account_number"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &created))
	accountID := uuid.MustParse(created.Data.ID)
	assert.Equal(t, "********2333", created.Data.AccountNumber, "responses carry the masked number")
	accountPath := accountsPath(ownerA) + "/" + accountID.String()

	t.Run("the Payment Center sees the same account", func(t *testing.T) {
		ctx := database.ContextWithUserRole(database.ContextWithTenant(context.Background(), agencyA.String()), "agency_admin")
		list, err := partySvc.ListByHolder(ctx, financialDomain.HolderTypeOwner, sharedDomain.IDFromUUID(ownerA), sharedDomain.IDFromUUID(agencyA))
		require.NoError(t, err)
		require.Len(t, list, 1)
		assert.Equal(t, accountID.String(), list[0].ID.String())
		assert.Equal(t, "000111222333", list[0].DetailString("account_number"))
		assert.Equal(t, "Awa Koné", list[0].HolderName)
		assert.True(t, list[0].HasPurpose(financialDomain.AccountPurposePayout))
	})

	t.Run("the account number is encrypted at rest", func(t *testing.T) {
		var clear string
		var sensitive []byte
		require.NoError(t, sharedTestDB.QueryRow(
			`SELECT details::text, sensitive_details FROM financial.party_accounts WHERE id = $1`, accountID).
			Scan(&clear, &sensitive))
		assert.NotContains(t, clear, "000111222333")
		assert.NotEmpty(t, sensitive)
		assert.NotContains(t, string(sensitive), "000111222333")
	})

	t.Run("another agency gets 404 on every route and changes nothing", func(t *testing.T) {
		assert.Equal(t, http.StatusNotFound, do(asB, http.MethodGet, accountsPath(ownerA), nil).Code)
		assert.Equal(t, http.StatusNotFound, do(asB, http.MethodPost, accountsPath(ownerA), map[string]interface{}{
			"account_holder_name": "Intrus", "bank_name": "X", "account_number": "999",
		}).Code)
		assert.Equal(t, http.StatusNotFound, do(asB, http.MethodPatch, accountPath, map[string]interface{}{
			"account_number": "999999999999",
		}).Code)
		assert.Equal(t, http.StatusNotFound, do(asB, http.MethodDelete, accountPath, nil).Code)
		// Its own owner with agency A's account id.
		assert.Equal(t, http.StatusNotFound, do(asB, http.MethodPatch, accountsPath(ownerB)+"/"+accountID.String(), map[string]interface{}{
			"account_number": "999999999999",
		}).Code)
		assert.Equal(t, http.StatusNotFound, do(asB, http.MethodDelete, accountsPath(ownerB)+"/"+accountID.String(), nil).Code)

		var n int
		require.NoError(t, sharedTestDB.QueryRow(
			`SELECT count(*) FROM financial.party_accounts WHERE holder_id = $1`, ownerA).Scan(&n))
		assert.Equal(t, 1, n, "agency B created nothing for agency A's owner")
		assert.Equal(t, 1, listCount(asA, ownerA), "agency A's account is still active")
	})

	t.Run("row-level security hides the row from the other agency", func(t *testing.T) {
		// GetPartyAccountByID filters on the id alone: only the RLS policy
		// keeps agency B from reading agency A's row.
		ctxB := database.ContextWithUserRole(database.ContextWithTenant(context.Background(), agencyB.String()), "agency_admin")
		_, err := partyRepo.FindByID(ctxB, sharedDomain.IDFromUUID(accountID), sharedDomain.IDFromUUID(agencyB))
		assert.ErrorIs(t, err, financialDomain.ErrPartyAccountNotFound)
	})

	t.Run("agency A cannot reach agency B's owner either", func(t *testing.T) {
		assert.Equal(t, http.StatusNotFound, do(asA, http.MethodGet, accountsPath(ownerB), nil).Code)
	})

	t.Run("an account is reachable only through its own owner", func(t *testing.T) {
		wrongOwnerPath := accountsPath(ownerA2) + "/" + accountID.String()
		assert.Equal(t, http.StatusNotFound, do(asA, http.MethodPatch, wrongOwnerPath, map[string]interface{}{"bank_name": "Changed"}).Code)
		assert.Equal(t, http.StatusNotFound, do(asA, http.MethodDelete, wrongOwnerPath, nil).Code)
	})

	t.Run("agency A updates and removes its own account", func(t *testing.T) {
		w := do(asA, http.MethodPatch, accountPath, map[string]interface{}{"bank_name": "SGBCI Plateau"})
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
		assert.Contains(t, w.Body.String(), "SGBCI Plateau")

		require.Equal(t, http.StatusNoContent, do(asA, http.MethodDelete, accountPath, nil).Code)
		assert.Equal(t, 0, listCount(asA, ownerA))

		var active bool
		require.NoError(t, sharedTestDB.QueryRow(`SELECT active FROM financial.party_accounts WHERE id = $1`, accountID).Scan(&active))
		assert.False(t, active, "deleted accounts are kept inactive for disbursement history")
	})
}
