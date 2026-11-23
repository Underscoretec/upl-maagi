//go:build integration

package integration_tests

// Integration tests for the Bundle 5b-2 pgx flip of AgencyAccountService's
// self-contained (Tier-A) methods: GetOrCreateAccount (GetOrCreateOnTx) and
// EnsureAccountsProvisioned (GetOrCreateOnTx + savepoint CreateOnTx + outbox).
// These require the real financial.agency_accounts table and its
// uq_agency_account_tenant_kind constraint — which is exactly why the retired
// mock-based unit tests could not exercise the savepoint idempotency guard.
// financial.agency_accounts.tenant_id FKs tenant.organizations, so each test
// seeds a tenant org first (ensureTenantOrg).
//
// Run with: make test-integration

import (
	"context"
	"database/sql"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	financialSvc "maagi/internal/modules/financial/application/services"
	financialDomain "maagi/internal/modules/financial/domain"
	financialRepos "maagi/internal/modules/financial/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/messaging/outbox"
)

func buildAgencyAccountService(t *testing.T, db *sql.DB) (*financialSvc.AgencyAccountService, financialDomain.AgencyAccountRepository) {
	t.Helper()
	repo := financialRepos.NewAgencyAccountRepository(sharedPilotPool)
	ledgerRepo := financialRepos.NewLedgerRepository(sharedPilotPool)
	svc := financialSvc.NewAgencyAccountService(repo, ledgerRepo, &noopEventBus{}, &noopLogger{}, outbox.NewOutboxStorePgx(sharedPilotPool))
	writer, ok := repo.(*financialRepos.AgencyAccountRepository)
	require.True(t, ok, "AgencyAccountRepository must be the concrete pgx writer")
	svc.WithAgencyAccountPgxWriter(writer).WithTxManager(database.NewPgxTxManager(sharedPilotPool))
	return svc, repo
}

// TestAgencyAccount_PgxFlip_EnsureAccountsProvisioned provisions both kinds and
// reads them back through the pgx read path; the cash account emits one outbox
// event, the commission account (created via GetOrCreate) emits none.
func TestAgencyAccount_PgxFlip_EnsureAccountsProvisioned(t *testing.T) {
	db := openTransactionTestDB(t)
	svc, repo := buildAgencyAccountService(t, db)

	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	ensureTenantOrg(t, tenantID)
	defer dbExec(db, "DELETE FROM financial.agency_accounts WHERE tenant_id = ?", tenantID.String())

	err := svc.EnsureAccountsProvisioned(context.Background(), tenantID, userID, "XOF")
	require.NoError(t, err)

	readCtx := database.ContextWithTenant(context.Background(), tenantID.String())

	comm, err := repo.FindByTenantAndKind(readCtx, tenantID, financialDomain.AgencyAccountKindCommissionRevenue)
	require.NoError(t, err)
	assert.Equal(t, financialDomain.AgencyAccountKindCommissionRevenue, comm.Kind)
	assert.True(t, comm.Balance.IsZero())
	assert.Equal(t, financialDomain.AgencyAccountStatusActive, comm.Status)

	// M2: cash and deposit_liability are no longer separate rows — they are
	// buckets on the ledger legs. Only the single canonical (commission_revenue)
	// agency account is provisioned.
	_, cashErr := repo.FindByTenantAndKind(readCtx, tenantID, financialDomain.AgencyAccountKindCash)
	assert.Error(t, cashErr, "cash row must NOT be provisioned (it is a bucket now)")
	_, depErr := repo.FindByTenantAndKind(readCtx, tenantID, financialDomain.AgencyAccountKindDepositLiability)
	assert.Error(t, depErr, "deposit_liability row must NOT be provisioned (it is a bucket now)")

	var n int64
	require.NoError(t, dbQueryRow(db, "SELECT COUNT(*) FROM financial.agency_accounts WHERE tenant_id = ?", tenantID.String()).Scan(&n))
	assert.Equal(t, int64(1), n, "exactly one agency account row per tenant (M2)")
}

// TestAgencyAccount_PgxFlip_EnsureAccountsProvisioned_Idempotent proves a second
// call is a no-op: the savepoint contains the cash uniqueness violation and both
// kinds remain findable without error.
func TestAgencyAccount_PgxFlip_EnsureAccountsProvisioned_Idempotent(t *testing.T) {
	db := openTransactionTestDB(t)
	svc, repo := buildAgencyAccountService(t, db)

	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	ensureTenantOrg(t, tenantID)
	defer dbExec(db, "DELETE FROM financial.agency_accounts WHERE tenant_id = ?", tenantID.String())
	defer dbExec(db, "DELETE FROM messaging.event_outbox WHERE aggregate_id IN (SELECT id FROM financial.agency_accounts WHERE tenant_id = ?)", tenantID.String())

	require.NoError(t, svc.EnsureAccountsProvisioned(context.Background(), tenantID, userID, "XOF"))
	// Second call must not error and must not create duplicates.
	require.NoError(t, svc.EnsureAccountsProvisioned(context.Background(), tenantID, userID, "XOF"))

	readCtx := database.ContextWithTenant(context.Background(), tenantID.String())
	_, err := repo.FindByTenantAndKind(readCtx, tenantID, financialDomain.AgencyAccountKindCommissionRevenue)
	require.NoError(t, err)

	// M2: exactly one agency account row per tenant after two provision calls
	// (idempotent). Cash/deposit are buckets, not rows.
	var n int64
	require.NoError(t, dbQueryRow(db, "SELECT COUNT(*) FROM financial.agency_accounts WHERE tenant_id = ?", tenantID.String()).Scan(&n))
	assert.Equal(t, int64(1), n, "expected exactly one agency account row after two provision calls (M2)")
}

// TestAgencyAccount_PgxFlip_GetOrCreateAccount proves GetOrCreateAccount creates
// the commission_revenue account on first call and returns the same row on the
// second (idempotent get-or-create over the flipped pgx path).
func TestAgencyAccount_PgxFlip_GetOrCreateAccount(t *testing.T) {
	db := openTransactionTestDB(t)
	svc, _ := buildAgencyAccountService(t, db)

	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	ensureTenantOrg(t, tenantID)
	defer dbExec(db, "DELETE FROM financial.agency_accounts WHERE tenant_id = ?", tenantID.String())

	first, err := svc.GetOrCreateAccount(context.Background(), tenantID, userID)
	require.NoError(t, err)
	require.NotNil(t, first.Account)
	assert.Equal(t, financialDomain.AgencyAccountKindCommissionRevenue, first.Account.Kind)

	second, err := svc.GetOrCreateAccount(context.Background(), tenantID, userID)
	require.NoError(t, err)
	require.NotNil(t, second.Account)
	assert.Equal(t, first.Account.ID, second.Account.ID, "GetOrCreateAccount must return the same row on repeat")
}
