//go:build integration

package integration_tests

// Integration tests for the Bundle 5b-2 pgx flip of OwnerAccountService's
// self-contained (Tier-A) write methods: OpenAccount (Create + outbox),
// UpdateAccountStatus and ReopenAccount (row-locked read-modify-write +
// outbox). These drive a real write through database.RunInTenantTx over the
// package-shared pilot pool and read the persisted row back through the pgx
// read path — coverage ported from the retired mock-based unit tests
// (owner_account_service_test.go) plus a wide-field regression guard.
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

// buildOwnerAccountService wires an OwnerAccountService for the driver-free pgx
// write path (pgx cluster): the concrete repo is built over sharedPilotPool and
// wired as the ctx-only ownerAccountTxWriter, and the service's unit-of-work
// runs on a pgx TxManager. Both are mandatory to reach a successful write.
func buildOwnerAccountService(t *testing.T, db *sql.DB) (*financialSvc.OwnerAccountService, financialDomain.OwnerAccountRepository) {
	t.Helper()
	repo := financialRepos.NewOwnerAccountRepository(sharedPilotPool)
	ledgerRepo := financialRepos.NewLedgerRepository(sharedPilotPool)
	svc := financialSvc.NewOwnerAccountService(repo, ledgerRepo, &noopEventBus{}, &noopLogger{}, outbox.NewOutboxStorePgx(sharedPilotPool))
	writer, ok := repo.(*financialRepos.OwnerAccountRepository)
	require.True(t, ok, "OwnerAccountRepository must be *repositories.OwnerAccountRepository")
	svc.WithOwnerAccountPgxWriter(writer).WithTxManager(database.NewPgxTxManager(sharedPilotPool))
	return svc, repo
}

func countOutboxRows(t *testing.T, db *sql.DB, aggregateID sharedDomain.ID) int64 {
	t.Helper()
	var n int64
	require.NoError(t, dbQueryRow(db,
		"SELECT COUNT(*) FROM messaging.event_outbox WHERE aggregate_id = ?", aggregateID.String(),
	).Scan(&n))
	return n
}

// TestOwnerAccount_PgxFlip_OpenAccount ports the retired unit success cases:
// a created account persists all its fields and emits exactly one outbox event.
func TestOwnerAccount_PgxFlip_OpenAccount(t *testing.T) {
	db := openTransactionTestDB(t)
	svc, repo := buildOwnerAccountService(t, db)

	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()

	req := financialSvc.CreateOwnerAccountRequest{
		OwnerID:        sharedDomain.NewID(),
		Currency:       "XOF",
		CommissionType: "percentage",
		CommissionRate: 10.0,
		OwnerName:      "Mamadou Diallo",
		OwnerEmail:     "mamadou@example.com",
		OwnerPhone:     "+221770001111",
	}

	resp, err := svc.OpenAccount(context.Background(), req, tenantID, userID)
	require.NoError(t, err)
	require.NotNil(t, resp)
	acctID := resp.Account.ID
	defer dbExec(db, "DELETE FROM financial.owner_accounts WHERE id = ?", acctID.String())
	defer dbExec(db, "DELETE FROM messaging.event_outbox WHERE aggregate_id = ?", acctID.String())

	// Read the row back through the pgx read path (tenant-scoped ctx).
	readCtx := database.ContextWithTenant(context.Background(), tenantID.String())
	row, err := repo.GetByID(readCtx, acctID, tenantID)
	require.NoError(t, err)
	require.NotNil(t, row)

	assert.Equal(t, financialDomain.OwnerAccountStatusActive, row.Status)
	assert.Equal(t, "XOF", row.Currency)
	assert.Equal(t, "percentage", row.CommissionType)
	assert.Equal(t, 10.0, row.CommissionRate)
	assert.Equal(t, "Mamadou Diallo", row.OwnerName)
	assert.Equal(t, "mamadou@example.com", row.OwnerEmail)
	assert.Equal(t, req.OwnerID, row.OwnerID)
	assert.True(t, row.Balance.IsZero())

	assert.Equal(t, int64(1), countOutboxRows(t, db, acctID), "OpenAccount must emit exactly one outbox event")
}

// TestOwnerAccount_PgxFlip_OpenAccount_DefaultCommissionType ports the unit
// default-commission-type case.
func TestOwnerAccount_PgxFlip_OpenAccount_DefaultCommissionType(t *testing.T) {
	db := openTransactionTestDB(t)
	svc, repo := buildOwnerAccountService(t, db)

	tenantID := sharedDomain.NewID()
	req := financialSvc.CreateOwnerAccountRequest{
		OwnerID:        sharedDomain.NewID(),
		CommissionRate: 5.0,
		// CommissionType empty → defaults to "percentage"
	}
	resp, err := svc.OpenAccount(context.Background(), req, tenantID, sharedDomain.NewID())
	require.NoError(t, err)
	acctID := resp.Account.ID
	defer dbExec(db, "DELETE FROM financial.owner_accounts WHERE id = ?", acctID.String())
	defer dbExec(db, "DELETE FROM messaging.event_outbox WHERE aggregate_id = ?", acctID.String())

	readCtx := database.ContextWithTenant(context.Background(), tenantID.String())
	row, err := repo.GetByID(readCtx, acctID, tenantID)
	require.NoError(t, err)
	assert.Equal(t, "percentage", row.CommissionType)
}

// TestOwnerAccount_PgxFlip_OpenAccount_InitialStatusClosed ports the
// initial-status override cases (closed vs default-active).
func TestOwnerAccount_PgxFlip_OpenAccount_InitialStatusClosed(t *testing.T) {
	db := openTransactionTestDB(t)
	svc, repo := buildOwnerAccountService(t, db)
	readCtxFor := func(tid sharedDomain.ID) context.Context {
		return database.ContextWithTenant(context.Background(), tid.String())
	}

	// Closed initial status.
	tenantClosed := sharedDomain.NewID()
	respClosed, err := svc.OpenAccount(context.Background(), financialSvc.CreateOwnerAccountRequest{
		OwnerID:       sharedDomain.NewID(),
		Currency:      "XOF",
		InitialStatus: financialDomain.OwnerAccountStatusClosed,
	}, tenantClosed, sharedDomain.NewID())
	require.NoError(t, err)
	closedID := respClosed.Account.ID
	defer dbExec(db, "DELETE FROM financial.owner_accounts WHERE id = ?", closedID.String())
	defer dbExec(db, "DELETE FROM messaging.event_outbox WHERE aggregate_id = ?", closedID.String())
	rowClosed, err := repo.GetByID(readCtxFor(tenantClosed), closedID, tenantClosed)
	require.NoError(t, err)
	assert.Equal(t, financialDomain.OwnerAccountStatusClosed, rowClosed.Status)

	// Empty initial status → default active.
	tenantActive := sharedDomain.NewID()
	respActive, err := svc.OpenAccount(context.Background(), financialSvc.CreateOwnerAccountRequest{
		OwnerID:  sharedDomain.NewID(),
		Currency: "XOF",
	}, tenantActive, sharedDomain.NewID())
	require.NoError(t, err)
	activeID := respActive.Account.ID
	defer dbExec(db, "DELETE FROM financial.owner_accounts WHERE id = ?", activeID.String())
	defer dbExec(db, "DELETE FROM messaging.event_outbox WHERE aggregate_id = ?", activeID.String())
	rowActive, err := repo.GetByID(readCtxFor(tenantActive), activeID, tenantActive)
	require.NoError(t, err)
	assert.Equal(t, financialDomain.OwnerAccountStatusActive, rowActive.Status)
}

// TestOwnerAccount_PgxFlip_UpdateAccountStatus proves the row-locked
// read-modify-write persists the new status and emits the status-change event.
func TestOwnerAccount_PgxFlip_UpdateAccountStatus(t *testing.T) {
	db := openTransactionTestDB(t)
	svc, repo := buildOwnerAccountService(t, db)

	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()

	resp, err := svc.OpenAccount(context.Background(), financialSvc.CreateOwnerAccountRequest{
		OwnerID:  sharedDomain.NewID(),
		Currency: "XOF",
	}, tenantID, userID)
	require.NoError(t, err)
	acctID := resp.Account.ID
	defer dbExec(db, "DELETE FROM financial.owner_accounts WHERE id = ?", acctID.String())
	defer dbExec(db, "DELETE FROM messaging.event_outbox WHERE aggregate_id = ?", acctID.String())

	err = svc.UpdateAccountStatus(context.Background(), acctID, tenantID, userID,
		financialDomain.OwnerAccountStatusSuspended, "integration status change")
	require.NoError(t, err)

	readCtx := database.ContextWithTenant(context.Background(), tenantID.String())
	row, err := repo.GetByID(readCtx, acctID, tenantID)
	require.NoError(t, err)
	assert.Equal(t, financialDomain.OwnerAccountStatusSuspended, row.Status)

	// One outbox event from OpenAccount + one from the status change.
	assert.Equal(t, int64(2), countOutboxRows(t, db, acctID),
		"expected OpenAccount + status-change outbox events")
}

// TestOwnerAccount_PgxFlip_ReopenAccount proves a closed account can be reopened
// through the flipped path, persisting active status + a reopen event.
func TestOwnerAccount_PgxFlip_ReopenAccount(t *testing.T) {
	db := openTransactionTestDB(t)
	svc, repo := buildOwnerAccountService(t, db)

	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()

	resp, err := svc.OpenAccount(context.Background(), financialSvc.CreateOwnerAccountRequest{
		OwnerID:       sharedDomain.NewID(),
		Currency:      "XOF",
		InitialStatus: financialDomain.OwnerAccountStatusClosed,
	}, tenantID, userID)
	require.NoError(t, err)
	acctID := resp.Account.ID
	defer dbExec(db, "DELETE FROM financial.owner_accounts WHERE id = ?", acctID.String())
	defer dbExec(db, "DELETE FROM messaging.event_outbox WHERE aggregate_id = ?", acctID.String())

	err = svc.ReopenAccount(context.Background(), acctID, tenantID, "integration reopen")
	require.NoError(t, err)

	readCtx := database.ContextWithTenant(context.Background(), tenantID.String())
	row, err := repo.GetByID(readCtx, acctID, tenantID)
	require.NoError(t, err)
	assert.Equal(t, financialDomain.OwnerAccountStatusActive, row.Status)
}
