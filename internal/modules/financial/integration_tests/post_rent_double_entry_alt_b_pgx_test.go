//go:build integration

package integration_tests

// Integration tests for the Phase B (Bundle 5b-5c-ii) pgx flip of
// LedgerService.postRentPaymentDoubleEntryAltB. The Alt-B rent double-entry
// unit-of-work now runs on the pgx pilot pool (database.RunInTenantTx over
// sharedPilotPool): CreateTransactionOnTx + ProjectInlineOnTx + the
// renter/owner-account pgx writers + outbox.SaveEventOnTx.
//
// postRentPaymentDoubleEntryAltB is a DOUBLE-WRITE method preserved for GORM
// byte-parity:
//   - The transaction category is rent_collection, and Metadata carries
//     renter_account_id + owner_account_id, so resolveRentCollectionAccounts
//     RESOLVES renter + owner + agency (agency via GetByTenantID, one-per-tenant).
//     ProjectInlineOnTx then locks all three FOR UPDATE in the global sorted order
//     (agency < owner < renter) and writes all three balances from the derived
//     4-leg shape (renter charge, renter payment, owner credit, agency credit).
//   - The caller is then the SOLE authority for the RENTER and OWNER balances: it
//     computes them from the PRE-projector in-memory snapshot and its UpdateOnTx
//     OVERWRITES the projector's renter/owner writes (renter = pre − payment,
//     owner = pre + (payment − commission)). The AGENCY balance is left as the
//     projector wrote it (projector-sole authority: agencyPre + commission).
//
// Run with: make test-integration

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	financialSvc "maagi/internal/modules/financial/application/services"
	financialDomain "maagi/internal/modules/financial/domain"
	financialEvents "maagi/internal/modules/financial/infrastructure/events"
	financialRepos "maagi/internal/modules/financial/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/messaging/inbox"
	"maagi/internal/shared/infrastructure/messaging/outbox"
)

// buildLedgerServiceAltBForRentDouble wires a full LedgerService with
// EventDrivenLedgerForRentCollectionRuntime = true and the pgx pilot-pool
// writers, so PostRentPaymentDoubleEntry routes through the flipped
// postRentPaymentDoubleEntryAltB pgx path. Mirrors the real wiring in
// cmd/api/bootstrap/modules/financial.go (and the buildPaymentReceivedHandler
// harness): repos on sharedPilotPool, projector.WithPgxTxWriters, and
// ledgerSvc.WithPilotPool + WithRenterAccountPgxWriter + WithOwnerAccountPgxWriter.
func buildLedgerServiceAltBForRentDouble(t *testing.T) *financialSvc.LedgerService {
	t.Helper()
	db := openTransactionTestDB(t)

	renterAcctRepo := financialRepos.NewRenterAccountRepository(sharedPilotPool)
	ownerAcctRepo := financialRepos.NewOwnerAccountRepository(sharedPilotPool)
	agencyAcctRepo := financialRepos.NewAgencyAccountRepository(sharedPilotPool)
	vendorAcctRepo := financialRepos.NewVendorAccountRepository(sharedPilotPool)
	ledgerRepo := financialRepos.NewLedgerRepository(sharedPilotPool)
	outboxStore := outbox.NewOutboxStorePgx(sharedPilotPool)
	inboxStore := inbox.NewInboxStorePgx(sharedPilotPool)

	ledgerSvc := financialSvc.NewLedgerService(
		ledgerRepo, renterAcctRepo, ownerAcctRepo, agencyAcctRepo, vendorAcctRepo,
		&noopEventBus{}, &noopLogger{}, outboxStore,
	)
	txSvc := buildTransactionService(t, db)
	projector := financialEvents.NewLedgerProjector(ledgerRepo, inboxStore, &noopLogger{})
	projector.WithAccountRepositories(
		financialRepos.NewOwnerAccountRepository(sharedPilotPool),
		financialRepos.NewRenterAccountRepository(sharedPilotPool),
		financialRepos.NewAgencyAccountRepository(sharedPilotPool),
	)
	projector.WithPgxTxWriters(
		ledgerRepo.(*financialRepos.LedgerRepository),
		ownerAcctRepo.(*financialRepos.OwnerAccountRepository),
		renterAcctRepo.(*financialRepos.RenterAccountRepository),
		agencyAcctRepo.(*financialRepos.AgencyAccountRepository),
		financialRepos.NewVendorAccountRepository(sharedPilotPool).(*financialRepos.VendorAccountRepository),
	)
	ledgerSvc.WithAltBPipeline(txSvc, projector)
	ledgerSvc.WithTxManager(database.NewPgxTxManager(sharedPilotPool)).
		WithRenterAccountPgxWriter(renterAcctRepo.(financialSvc.RenterAccountPgxWriter)).
		WithOwnerAccountPgxWriter(ownerAcctRepo.(financialSvc.OwnerAccountPgxWriter))
	return ledgerSvc
}

// seedRenterAccountWithBalance seeds an active renter account with an explicit
// balance (NewRenterAccount defaults to a zero balance; the tests below need a
// known pre-payment balance to prove caller-authority).
func seedRenterAccountWithBalance(
	t *testing.T,
	tenantID, renterID, leaseID, propertyID, ownerID, actorID sharedDomain.ID,
	balanceUnits int64,
	currency string,
) *financialDomain.RenterAccount {
	t.Helper()
	acct, err := financialDomain.NewRenterAccount(
		renterID, leaseID, propertyID, ownerID, tenantID, actorID,
		nil,
		sharedDomain.NewMoneyFromMinorUnits(0, currency),
		currency,
		"Rent Double-Entry Renter", "rent-de-renter@test.local", "+221003",
	)
	require.NoError(t, err)
	acct.UpdateBalance(sharedDomain.NewMoneyFromMinorUnits(balanceUnits, currency))
	acct.ClearEvents()
	insertRenterAccount(t, acct)
	return acct
}

// seedOwnerAccountWithBalance seeds an active owner account with an explicit
// balance in minor units.
func seedOwnerAccountWithBalance(
	t *testing.T,
	tenantID, ownerID, actorID sharedDomain.ID,
	balanceUnits int64,
	currency string,
) *financialDomain.OwnerAccount {
	t.Helper()
	ensureTenantOrg(t, tenantID)
	acct, err := financialDomain.NewOwnerAccount(
		ownerID, tenantID, actorID, currency, "percentage", 10,
		"Rent Double-Entry Owner", "rent-de-owner@test.local", "+221004",
	)
	require.NoError(t, err)
	acct.UpdateBalance(sharedDomain.NewMoneyFromMinorUnits(balanceUnits, currency))
	acct.ClearEvents()
	insertOwnerAccount(t, acct)
	return acct
}

func readRenterAccount(t *testing.T, tenantID, accountID sharedDomain.ID) *financialDomain.RenterAccount {
	t.Helper()
	repo := financialRepos.NewRenterAccountRepository(sharedPilotPool)
	readCtx := database.ContextWithTenant(context.Background(), tenantID.String())
	row, err := repo.GetByID(readCtx, accountID, tenantID)
	require.NoError(t, err)
	require.NotNil(t, row)
	return row
}

// renterLegCountByType counts ledger entries on a specific account within a
// tenant (measures "how many legs did the projector write for this account").
func ledgerLegCountForAccount(t *testing.T, tenantID, accountID sharedDomain.ID, accountType string) int64 {
	t.Helper()
	db := openTransactionTestDB(t)
	var count int64
	require.NoError(t, dbQueryRow(db,
		`SELECT COUNT(*) FROM financial.ledger_entries WHERE tenant_id = ? AND account_id = ? AND account_type = ?`,
		tenantID, accountID, accountType,
	).Scan(&count))
	return count
}

func rentCollectionLegCount(t *testing.T, tenantID sharedDomain.ID) int64 {
	t.Helper()
	db := openTransactionTestDB(t)
	var count int64
	require.NoError(t, dbQueryRow(db,
		`SELECT COUNT(*) FROM financial.ledger_entries WHERE tenant_id = ? AND category = 'rent_collection'`,
		tenantID,
	).Scan(&count))
	return count
}

func rentPaymentTxCount(t *testing.T, tenantID sharedDomain.ID) int64 {
	t.Helper()
	db := openTransactionTestDB(t)
	var count int64
	require.NoError(t, dbQueryRow(db,
		`SELECT COUNT(*) FROM financial.transactions WHERE tenant_id = ? AND transaction_type = 'rent_payment'`,
		tenantID,
	).Scan(&count))
	return count
}

func cleanupRentDoubleEntryTenant(t *testing.T, tenantID sharedDomain.ID) {
	t.Cleanup(func() {
		db := openTransactionTestDB(t)
		dbExec(db, "DELETE FROM financial.ledger_entries WHERE tenant_id = ?", tenantID)
		dbExec(db, "DELETE FROM financial.transactions WHERE tenant_id = ?", tenantID)
		dbExec(db, "DELETE FROM financial.renter_accounts WHERE tenant_id = ?", tenantID)
		dbExec(db, "DELETE FROM financial.owner_accounts WHERE tenant_id = ?", tenantID)
		dbExec(db, "DELETE FROM financial.agency_accounts WHERE tenant_id = ?", tenantID)
		dbExec(db, "DELETE FROM messaging.event_outbox WHERE tenant_id = ?", tenantID)
	})
}

// ---------------------------------------------------------------------------
// PARITY (full payment): renter = pre − payment (caller), owner = pre +
// (payment − commission) (caller), agency = agencyPre + commission (projector),
// and the rent_collection legs are written (charge + payment + owner + agency).
// ---------------------------------------------------------------------------

func TestPostRentDoubleEntryAltB_Pgx_Parity_FullPayment(t *testing.T) {
	tenantID := sharedDomain.NewID()
	renterID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	const renterPre = int64(500_000)
	const ownerPre = int64(100_000)
	const payment = int64(200_000)
	const commissionRate = 10.0
	const commission = int64(20_000) // payment * rate/100
	const ownerCredit = payment - commission

	ensureTenantOrg(t, tenantID)
	ensureUser(t, tenantID, actorID)
	agencyPre := seedAgencyAccountForTenant(t, tenantID, actorID, "XOF")
	renterAcct := seedRenterAccountWithBalance(t, tenantID, renterID, leaseID, propertyID, ownerID, actorID, renterPre, "XOF")
	ownerAcct := seedOwnerAccountWithBalance(t, tenantID, ownerID, actorID, ownerPre, "XOF")
	cleanupRentDoubleEntryTenant(t, tenantID)

	svc := buildLedgerServiceAltBForRentDouble(t)
	result, err := svc.PostRentPaymentDoubleEntry(context.Background(), financialSvc.PostRentPaymentDoubleEntryRequest{
		RenterAccountID: renterAcct.GetID(),
		OwnerAccountID:  ownerAcct.GetID(),
		PaymentAmount:   sharedDomain.NewMoneyFromMinorUnits(payment, "XOF"),
		CommissionRate:  commissionRate,
		OccurredAt:      time.Now().UTC(),
	}, tenantID, actorID)
	require.NoError(t, err)
	require.NotNil(t, result)

	// Renter = caller authority: pre − payment.
	assert.Equal(t, renterPre-payment, result.RenterEntry.Balance.Amount, "response renter balance = pre − payment")
	assert.Equal(t, renterPre-payment, readRenterAccount(t, tenantID, renterAcct.GetID()).Balance.Amount,
		"persisted renter balance = pre − payment (caller overwrote the projector's renter write)")

	// Owner = caller authority: pre + (payment − commission).
	assert.Equal(t, ownerPre+ownerCredit, result.OwnerEntry.Balance.Amount, "response owner balance = pre + (payment − commission)")
	assert.Equal(t, ownerPre+ownerCredit, readOwnerAccount(t, tenantID, ownerAcct.GetID()).Balance.Amount,
		"persisted owner balance = pre + (payment − commission) (caller overwrote the projector's owner write)")

	// Agency = projector authority: agencyPre + commission.
	assert.Equal(t, agencyPre+commission, readAgencyBalance(t, tenantID),
		"agency balance = projector derived value (agencyPre + commission)")

	// Full (default rent_legs) shape: renter charge + renter payment + owner + agency = 4 legs.
	assert.Equal(t, int64(4), rentCollectionLegCount(t, tenantID), "full payment writes 4 rent_collection legs")
	assert.Equal(t, int64(2), ledgerLegCountForAccount(t, tenantID, renterAcct.GetID(), "renter"), "renter: charge + payment legs")
	assert.Equal(t, int64(1), ledgerLegCountForAccount(t, tenantID, ownerAcct.GetID(), "owner"), "owner: 1 credit leg")
}

// §14 — a resolver-supplied CommissionAmountOverride is used verbatim for the
// commission leg, over the CommissionRate computation: here override 30_000 wins
// over 10% of 200_000 (= 20_000), so owner = pre + (payment − 30_000) and agency
// = agencyPre + 30_000. Proves fixed/override commission posts correctly.
func TestPostRentDoubleEntryAltB_Pgx_CommissionAmountOverride(t *testing.T) {
	tenantID := sharedDomain.NewID()
	renterID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	const renterPre = int64(500_000)
	const ownerPre = int64(100_000)
	const payment = int64(200_000)
	const commissionRate = 10.0              // would give 20_000
	const overrideCommission = int64(30_000) // resolver-supplied; must win
	const ownerCredit = payment - overrideCommission

	ensureTenantOrg(t, tenantID)
	ensureUser(t, tenantID, actorID)
	agencyPre := seedAgencyAccountForTenant(t, tenantID, actorID, "XOF")
	renterAcct := seedRenterAccountWithBalance(t, tenantID, renterID, leaseID, propertyID, ownerID, actorID, renterPre, "XOF")
	ownerAcct := seedOwnerAccountWithBalance(t, tenantID, ownerID, actorID, ownerPre, "XOF")
	cleanupRentDoubleEntryTenant(t, tenantID)

	override := sharedDomain.NewMoneyFromMinorUnits(overrideCommission, "XOF")
	svc := buildLedgerServiceAltBForRentDouble(t)
	result, err := svc.PostRentPaymentDoubleEntry(context.Background(), financialSvc.PostRentPaymentDoubleEntryRequest{
		RenterAccountID:          renterAcct.GetID(),
		OwnerAccountID:           ownerAcct.GetID(),
		PaymentAmount:            sharedDomain.NewMoneyFromMinorUnits(payment, "XOF"),
		CommissionRate:           commissionRate,
		CommissionAmountOverride: &override,
		OccurredAt:               time.Now().UTC(),
	}, tenantID, actorID)
	require.NoError(t, err)
	require.NotNil(t, result)

	assert.Equal(t, ownerPre+ownerCredit, readOwnerAccount(t, tenantID, ownerAcct.GetID()).Balance.Amount,
		"owner balance = pre + (payment − override commission), NOT the rate commission")
	assert.Equal(t, agencyPre+overrideCommission, readAgencyBalance(t, tenantID),
		"agency balance = agencyPre + override commission (30_000), not 10%% (20_000)")
}

// ---------------------------------------------------------------------------
// PARITY (partial payment): rent_charge_amount encodes the full obligation, so
// the projector's renter charge leg reflects arrears — but the caller-authority
// renter balance is still payment-only (pre − payment). This locks in the
// existing "renter = payment-only" behavior.
// ---------------------------------------------------------------------------

func TestPostRentDoubleEntryAltB_Pgx_Parity_PartialPayment_RenterPaymentOnly(t *testing.T) {
	tenantID := sharedDomain.NewID()
	renterID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	const renterPre = int64(300_000)
	const ownerPre = int64(0)
	const charge = int64(200_000)  // full rent obligation
	const payment = int64(120_000) // partial payment
	const commissionRate = 10.0
	const commission = int64(12_000) // payment * rate/100
	const ownerCredit = payment - commission

	ensureTenantOrg(t, tenantID)
	ensureUser(t, tenantID, actorID)
	agencyPre := seedAgencyAccountForTenant(t, tenantID, actorID, "XOF")
	renterAcct := seedRenterAccountWithBalance(t, tenantID, renterID, leaseID, propertyID, ownerID, actorID, renterPre, "XOF")
	ownerAcct := seedOwnerAccountWithBalance(t, tenantID, ownerID, actorID, ownerPre, "XOF")
	cleanupRentDoubleEntryTenant(t, tenantID)

	svc := buildLedgerServiceAltBForRentDouble(t)
	result, err := svc.PostRentPaymentDoubleEntry(context.Background(), financialSvc.PostRentPaymentDoubleEntryRequest{
		RenterAccountID: renterAcct.GetID(),
		OwnerAccountID:  ownerAcct.GetID(),
		PaymentAmount:   sharedDomain.NewMoneyFromMinorUnits(payment, "XOF"),
		ChargeAmount:    sharedDomain.NewMoneyFromMinorUnits(charge, "XOF"),
		CommissionRate:  commissionRate,
		OccurredAt:      time.Now().UTC(),
	}, tenantID, actorID)
	require.NoError(t, err)
	require.NotNil(t, result)

	// Renter = caller authority: pre − payment (NOT pre − payment + arrears). This
	// is the "renter = payment-only" balance behavior preserved from GORM.
	assert.Equal(t, renterPre-payment, result.RenterEntry.Balance.Amount, "response renter balance = pre − payment (payment-only)")
	assert.Equal(t, renterPre-payment, readRenterAccount(t, tenantID, renterAcct.GetID()).Balance.Amount,
		"persisted renter balance = pre − payment (payment-only, caller authority)")

	// Owner = caller authority: pre + (payment − commission).
	assert.Equal(t, ownerPre+ownerCredit, readOwnerAccount(t, tenantID, ownerAcct.GetID()).Balance.Amount,
		"persisted owner balance = pre + (payment − commission)")

	// Agency = projector authority: agencyPre + commission (commission on the
	// PAYMENT, not the charge).
	assert.Equal(t, agencyPre+commission, readAgencyBalance(t, tenantID),
		"agency balance = agencyPre + commission (on payment)")

	// 4 legs; the renter charge leg carries the FULL obligation.
	assert.Equal(t, int64(4), rentCollectionLegCount(t, tenantID), "partial payment still writes 4 rent_collection legs")
	db := openTransactionTestDB(t)
	var chargeLeg int64
	require.NoError(t, dbQueryRow(db,
		`SELECT (amount->>'amount')::bigint FROM financial.ledger_entries WHERE tenant_id = ? AND account_id = ? AND account_type = 'renter' AND entry_type = 'charge'`,
		tenantID, renterAcct.GetID(),
	).Scan(&chargeLeg))
	assert.Equal(t, charge, chargeLeg, "renter charge leg reflects the full rent obligation")
}

// ---------------------------------------------------------------------------
// IDEMPOTENCY: rent double-entry uses source_type 'rent_payment', which is NOT
// covered by the partial unique index uq_transactions_tenant_source_idempotent
// (source_type IN ('invoice','payment_allocation')). A re-post is therefore a
// NEW rent collection — a second transaction + a second balance move. This
// guards that documented real behavior.
// ---------------------------------------------------------------------------

func TestPostRentDoubleEntryAltB_Pgx_RePost_CreatesSecondCollection(t *testing.T) {
	tenantID := sharedDomain.NewID()
	renterID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()
	sourceID := sharedDomain.NewID()

	const renterPre = int64(1_000_000)
	const ownerPre = int64(0)
	const payment = int64(100_000)
	const commissionRate = 10.0
	const commission = int64(10_000)
	const ownerCredit = payment - commission

	ensureTenantOrg(t, tenantID)
	ensureUser(t, tenantID, actorID)
	agencyPre := seedAgencyAccountForTenant(t, tenantID, actorID, "XOF")
	renterAcct := seedRenterAccountWithBalance(t, tenantID, renterID, leaseID, propertyID, ownerID, actorID, renterPre, "XOF")
	ownerAcct := seedOwnerAccountWithBalance(t, tenantID, ownerID, actorID, ownerPre, "XOF")
	cleanupRentDoubleEntryTenant(t, tenantID)

	svc := buildLedgerServiceAltBForRentDouble(t)
	req := financialSvc.PostRentPaymentDoubleEntryRequest{
		RenterAccountID: renterAcct.GetID(),
		OwnerAccountID:  ownerAcct.GetID(),
		PaymentAmount:   sharedDomain.NewMoneyFromMinorUnits(payment, "XOF"),
		CommissionRate:  commissionRate,
		SourceType:      "rent_payment",
		SourceID:        &sourceID,
		RentLegs:        "payment_only", // avoid duplicate charge-leg on the 2nd post
		OccurredAt:      time.Now().UTC(),
	}

	_, err := svc.PostRentPaymentDoubleEntry(context.Background(), req, tenantID, actorID)
	require.NoError(t, err)
	_, err = svc.PostRentPaymentDoubleEntry(context.Background(), req, tenantID, actorID)
	require.NoError(t, err, "re-post must succeed — rent_payment is not idempotency-guarded")

	assert.Equal(t, int64(2), rentPaymentTxCount(t, tenantID), "re-post creates a second rent_payment transaction")

	// Agency (projector authority) credited twice.
	assert.Equal(t, agencyPre+2*commission, readAgencyBalance(t, tenantID),
		"agency balance credited once per collection")
	// Renter (caller authority): serial re-posts each read the current committed
	// balance, so it decrements twice.
	assert.Equal(t, renterPre-2*payment, readRenterAccount(t, tenantID, renterAcct.GetID()).Balance.Amount,
		"serial re-posts decrement the renter balance twice")
	// Owner (caller authority): credited twice.
	assert.Equal(t, ownerPre+2*ownerCredit, readOwnerAccount(t, tenantID, ownerAcct.GetID()).Balance.Amount,
		"serial re-posts credit the owner balance twice")
}

// ---------------------------------------------------------------------------
// CONCURRENCY: two rent payments on the SAME renter + owner + agency must not
// deadlock. The projector's FOR-UPDATE locks are taken in the global sorted order
// (account_type asc: agency < owner < renter) and the caller adds no lock of its
// own, so the two txs serialize cleanly. The AGENCY balance (projector authority,
// FOR-UPDATE serialized) must reflect BOTH payments with no lost update; the
// renter/owner (caller authority, last-writer-wins) must land on a valid outcome.
// ---------------------------------------------------------------------------

func TestPostRentDoubleEntryAltB_Pgx_Concurrent_NoDeadlock(t *testing.T) {
	tenantID := sharedDomain.NewID()
	renterID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	const renterPre = int64(1_000_000)
	const ownerPre = int64(0)
	const payment = int64(150_000)
	const commissionRate = 10.0
	const commission = int64(15_000)
	const ownerCredit = payment - commission

	ensureTenantOrg(t, tenantID)
	ensureUser(t, tenantID, actorID)
	agencyPre := seedAgencyAccountForTenant(t, tenantID, actorID, "XOF")
	renterAcct := seedRenterAccountWithBalance(t, tenantID, renterID, leaseID, propertyID, ownerID, actorID, renterPre, "XOF")
	ownerAcct := seedOwnerAccountWithBalance(t, tenantID, ownerID, actorID, ownerPre, "XOF")
	cleanupRentDoubleEntryTenant(t, tenantID)

	svc := buildLedgerServiceAltBForRentDouble(t)
	newReq := func() financialSvc.PostRentPaymentDoubleEntryRequest {
		return financialSvc.PostRentPaymentDoubleEntryRequest{
			RenterAccountID: renterAcct.GetID(),
			OwnerAccountID:  ownerAcct.GetID(),
			PaymentAmount:   sharedDomain.NewMoneyFromMinorUnits(payment, "XOF"),
			CommissionRate:  commissionRate,
			RentLegs:        "payment_only", // both installments same period
			OccurredAt:      time.Now().UTC(),
		}
	}

	var wg sync.WaitGroup
	errs := make([]error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			_, errs[idx] = svc.PostRentPaymentDoubleEntry(context.Background(), newReq(), tenantID, actorID)
		}(i)
	}
	wg.Wait()

	require.NoError(t, errs[0], "first concurrent rent payment must not deadlock")
	require.NoError(t, errs[1], "second concurrent rent payment must not deadlock")

	// Agency = projector authority, FOR-UPDATE serialized → no lost update.
	assert.Equal(t, agencyPre+2*commission, readAgencyBalance(t, tenantID),
		"agency balance reflects both payments (no lost update on the FOR-UPDATE-serialized side)")

	assert.Equal(t, int64(2), rentPaymentTxCount(t, tenantID), "both concurrent payments committed a transaction row")

	// Renter/owner = caller authority (non-locking pre-read + overwrite,
	// last-writer-wins byte-parity with GORM): the final balance reflects one or
	// both payments depending on whether the second tx's pre-read observed the
	// first commit. Assert a valid caller-authority outcome — never inflated.
	renterBal := readRenterAccount(t, tenantID, renterAcct.GetID()).Balance.Amount
	assert.Contains(t, []int64{renterPre - payment, renterPre - 2*payment}, renterBal,
		"renter balance is a valid caller-authority outcome (last-writer-wins)")
	ownerBal := readOwnerAccount(t, tenantID, ownerAcct.GetID()).Balance.Amount
	assert.Contains(t, []int64{ownerPre + ownerCredit, ownerPre + 2*ownerCredit}, ownerBal,
		"owner balance is a valid caller-authority outcome (last-writer-wins)")
}
