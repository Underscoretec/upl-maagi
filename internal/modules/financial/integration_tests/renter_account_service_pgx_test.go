//go:build integration

package integration_tests

// Integration tests for the Bundle 5b-2 pgx flip of RenterAccountService's
// self-contained (Tier-A) write methods: CreateRenterAccount (Create + outbox),
// the settlement/collections transitions (row-locked read-modify-write +
// outbox) and EnsureRenterAccount's billing-mode flip (pre-tx fetch + in-tx
// UpdateOnTx, no outbox). Each drives a real write through
// database.RunInTenantTx over the package-shared pilot pool and reads the row
// back through the pgx read path.
//
// Run with: make test-integration

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	financialSvc "maagi/internal/modules/financial/application/services"
	financialDomain "maagi/internal/modules/financial/domain"
	financialRepos "maagi/internal/modules/financial/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/messaging/outbox"
)

func buildRenterAccountService(t *testing.T, db *sql.DB) (*financialSvc.RenterAccountService, financialDomain.RenterAccountRepository) {
	t.Helper()
	repo := financialRepos.NewRenterAccountRepository(sharedPilotPool)
	ledgerRepo := financialRepos.NewLedgerRepository(sharedPilotPool)
	svc := financialSvc.NewRenterAccountService(repo, ledgerRepo, &noopEventBus{}, &noopLogger{}, outbox.NewOutboxStorePgx(sharedPilotPool))
	writer, ok := repo.(*financialRepos.RenterAccountRepository)
	require.True(t, ok, "RenterAccountRepository must be the concrete ctx-only pgx writer")
	svc.WithRenterAccountPgxWriter(writer).
		WithTxManager(database.NewPgxTxManager(sharedPilotPool)).
		WithLeaseBillingModeReader(financialRepos.NewLeaseBillingModeReader(sharedPilotPool)).
		WithRenterLanguageReader(financialRepos.NewRenterLanguageReader(sharedPilotPool))
	return svc, repo
}

func newRenterReq() financialSvc.CreateRenterAccountRequest {
	return financialSvc.CreateRenterAccountRequest{
		RenterID:        sharedDomain.NewID(),
		LeaseID:         sharedDomain.NewID(),
		PropertyID:      sharedDomain.NewID(),
		OwnerID:         sharedDomain.NewID(),
		SecurityDeposit: sharedDomain.Money{Amount: 50000, Currency: "XOF"},
		Currency:        "XOF",
		RenterName:      "Awa Ndiaye",
		RenterEmail:     "awa@example.com",
		RenterPhone:     "+221770002222",
	}
}

// TestRenterAccount_PgxFlip_CreateRenterAccount ports the create-path coverage:
// all fields persist and exactly one outbox event is emitted.
func TestRenterAccount_PgxFlip_CreateRenterAccount(t *testing.T) {
	db := openTransactionTestDB(t)
	svc, repo := buildRenterAccountService(t, db)

	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	req := newRenterReq()

	resp, err := svc.CreateRenterAccount(context.Background(), req, tenantID, userID)
	require.NoError(t, err)
	require.NotNil(t, resp)
	acctID := resp.Account.ID
	defer dbExec(db, "DELETE FROM financial.renter_accounts WHERE id = ?", acctID.String())
	defer dbExec(db, "DELETE FROM messaging.event_outbox WHERE aggregate_id = ?", acctID.String())

	readCtx := database.ContextWithTenant(context.Background(), tenantID.String())
	row, err := repo.GetByID(readCtx, acctID, tenantID)
	require.NoError(t, err)
	require.NotNil(t, row)

	assert.Equal(t, req.RenterID, row.RenterID)
	assert.Equal(t, req.LeaseID, row.LeaseID)
	assert.Equal(t, req.PropertyID, row.PropertyID)
	assert.Equal(t, req.OwnerID, row.OwnerID)
	assert.Equal(t, "Awa Ndiaye", row.RenterName)
	assert.Equal(t, financialDomain.RenterAccountStatusCurrent, row.Status)
	// No lease seeded, so resolveLeaseBillingMode falls back to schedule.
	assert.Equal(t, financialDomain.BillingModeSchedule, row.BillingMode)
	assert.Equal(t, int64(50000), row.SecurityDepositHeld.Amount)

	assert.Equal(t, int64(1), countOutboxRows(t, db, acctID), "CreateRenterAccount must emit exactly one outbox event")
}

// TestRenterAccount_PgxFlip_InitiateSettlement proves the row-locked
// read-modify-write transitions status to settling, persists the due date, and
// emits the settlement event.
func TestRenterAccount_PgxFlip_InitiateSettlement(t *testing.T) {
	db := openTransactionTestDB(t)
	svc, repo := buildRenterAccountService(t, db)

	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()

	resp, err := svc.CreateRenterAccount(context.Background(), newRenterReq(), tenantID, userID)
	require.NoError(t, err)
	acctID := resp.Account.ID
	defer dbExec(db, "DELETE FROM financial.renter_accounts WHERE id = ?", acctID.String())
	defer dbExec(db, "DELETE FROM messaging.event_outbox WHERE aggregate_id = ?", acctID.String())

	dueDate := time.Now().UTC().AddDate(0, 0, 30)
	settleResp, err := svc.InitiateSettlement(context.Background(), acctID, tenantID, dueDate)
	require.NoError(t, err)
	require.NotNil(t, settleResp)

	readCtx := database.ContextWithTenant(context.Background(), tenantID.String())
	row, err := repo.GetByID(readCtx, acctID, tenantID)
	require.NoError(t, err)
	assert.Equal(t, financialDomain.RenterAccountStatusSettling, row.Status)
	require.NotNil(t, row.SettlementDueDate)
	assert.Equal(t, dueDate.Format("2006-01-02"), row.SettlementDueDate.UTC().Format("2006-01-02"))

	// One event from create + one from the settlement transition.
	assert.Equal(t, int64(2), countOutboxRows(t, db, acctID),
		"expected create + settlement outbox events")
}

// TestRenterAccount_PgxFlip_EnsureRenterAccount_FlipsBillingMode proves the
// EnsureRenterAccount billing-mode flip (pre-tx fetch + in-tx UpdateOnTx)
// persists BillingModeInvoice and emits NO outbox event.
func TestRenterAccount_PgxFlip_EnsureRenterAccount_FlipsBillingMode(t *testing.T) {
	db := openTransactionTestDB(t)
	svc, repo := buildRenterAccountService(t, db)

	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	req := newRenterReq()

	// Create a schedule-mode account (no lease seeded → schedule default).
	resp, err := svc.CreateRenterAccount(context.Background(), req, tenantID, userID)
	require.NoError(t, err)
	acctID := resp.Account.ID
	defer dbExec(db, "DELETE FROM financial.renter_accounts WHERE id = ?", acctID.String())
	defer dbExec(db, "DELETE FROM messaging.event_outbox WHERE aggregate_id = ?", acctID.String())
	require.Equal(t, financialDomain.BillingModeSchedule, resp.Account.BillingMode)

	outboxBefore := countOutboxRows(t, db, acctID)

	// EnsureRenterAccount for the same lease flips billing_mode to invoice.
	err = svc.EnsureRenterAccount(context.Background(), req, tenantID, userID)
	require.NoError(t, err)

	readCtx := database.ContextWithTenant(context.Background(), tenantID.String())
	row, err := repo.GetByLeaseID(readCtx, req.LeaseID, tenantID)
	require.NoError(t, err)
	assert.Equal(t, financialDomain.BillingModeInvoice, row.BillingMode)

	// The billing-mode flip must not emit any outbox event.
	assert.Equal(t, outboxBefore, countOutboxRows(t, db, acctID),
		"EnsureRenterAccount billing-mode flip must not emit an outbox event")
}
