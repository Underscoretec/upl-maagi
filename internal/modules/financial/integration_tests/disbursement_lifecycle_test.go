//go:build integration

package integration_tests

// End-to-end integration tests for the Disbursement lifecycle (P1 Wave 5 / task 1.16).
//
// These tests require a running PostgreSQL instance with the full MAAGI schema
// (including the financial.disbursement and financial.payment_destination tables
// introduced by migrations 20260525000001 + 20260525000002).
//
// Run with:
//
//	make test-integration
//
// or directly:
//
//	go test -tags=integration ./internal/modules/financial/integration_tests/... -run "Disbursement"
//
// DATABASE_URL may override the default local DSN.

import (
	"context"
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

// ─── stub PayeeResolver for integration tests ─────────────────────────────────

type integrationStubPayeeResolver struct{}

func (r *integrationStubPayeeResolver) Resolve(
	ctx context.Context,
	payeeType financialDomain.PayeeType,
	payeeID, tenantID sharedDomain.ID,
) (map[string]interface{}, error) {
	return map[string]interface{}{
		"id":   payeeID.String(),
		"type": string(payeeType),
	}, nil
}

// ─── service builders ─────────────────────────────────────────────────────────

func buildDisbursementService(t *testing.T) *financialSvc.DisbursementService {
	t.Helper()
	db := openTransactionTestDB(t)

	// Phase B: disbursement is GORM-free — bound to the package-shared pgx pool
	// (sharedPilotPool, opened in main_test.go over the same testcontainer DSN
	// as sharedTestDB). No execution role is set for this package, so
	// RunInTenantTx connects as the testcontainer superuser (no SET ROLE),
	// matching the GORM path's superuser-bypasses-RLS posture these tests were
	// written against.
	disbursementRepo := financialRepos.NewDisbursementRepository(sharedPilotPool)
	destinationRepo := financialRepos.NewPartyAccountRepository(sharedPilotPool, nil)
	ledgerRepo := financialRepos.NewLedgerRepository(sharedPilotPool)
	inboxStore := inbox.NewInboxStorePgx(sharedPilotPool)
	outboxStore := outbox.NewOutboxStorePgx(sharedPilotPool)

	txSvc := buildTransactionService(t, db)
	projector := financialEvents.NewLedgerProjector(ledgerRepo, inboxStore, &noopLogger{})

	// Wire account repositories so the projector can update per-account balances
	// when owner_period_payout entries are projected.
	ownerAcctRepo := financialRepos.NewOwnerAccountRepository(sharedPilotPool)
	renterAcctRepo := financialRepos.NewRenterAccountRepository(sharedPilotPool)
	agencyAcctRepo := financialRepos.NewAgencyAccountRepository(sharedPilotPool)
	projector.WithAccountRepositories(ownerAcctRepo, renterAcctRepo, agencyAcctRepo)
	// Transition now projects on the caller's pgx tx (ProjectInlineOnTx).
	projector.WithPgxTxWriters(
		ledgerRepo.(*financialRepos.LedgerRepository),
		ownerAcctRepo.(*financialRepos.OwnerAccountRepository),
		renterAcctRepo.(*financialRepos.RenterAccountRepository),
		agencyAcctRepo.(*financialRepos.AgencyAccountRepository),
		financialRepos.NewVendorAccountRepository(sharedPilotPool).(*financialRepos.VendorAccountRepository),
	)

	svc := financialSvc.NewDisbursementService(
		disbursementRepo,
		destinationRepo,
		txSvc,
		projector,
		&noopLogger{},
		&integrationStubPayeeResolver{},
	)
	svc.WithDisbursementPgxWriter(disbursementRepo.(*financialRepos.DisbursementRepository)).
		WithOutbox(outboxStore).
		WithTxManager(database.NewPgxTxManager(sharedPilotPool)).
		WithPaymentRepository(financialRepos.NewDisbursementPaymentRepository(sharedPilotPool)).
		WithChannelValidator(func(_ context.Context, _ sharedDomain.ID, code string) bool { return code != "carrier_pigeon" })
	return svc
}

func buildPartyAccountService(t *testing.T) *financialSvc.PartyAccountService {
	t.Helper()
	destinationRepo := financialRepos.NewPartyAccountRepository(sharedPilotPool, nil)
	return financialSvc.NewPartyAccountService(destinationRepo, destinationRepo, database.NewPgxTxManager(sharedPilotPool), &noopLogger{})
}

// ─── helpers ──────────────────────────────────────────────────────────────────

// seedBankAccountDestination creates a bank_account PartyAccount for an
// owner and returns it. The caller is responsible for cleanup.
func seedBankAccountDestination(
	t *testing.T,
	tenantID, ownerID, actorID sharedDomain.ID,
) *financialDomain.PartyAccount {
	t.Helper()
	svc := buildPartyAccountService(t)

	req := financialSvc.CreatePartyAccountRequest{
		HolderType:      "owner",
		HolderID:        ownerID,
		HolderName:      "Integration Test Owner",
		DestinationKind: "bank_transfer",
		IsPrimary:       true,
		Currency:        "XOF",
		Details: map[string]interface{}{
			"bank_name":      "CBAO Sénégal",
			"account_number": "SN-123456789",
			"account_name":   "Integration Test Owner",
		},
	}

	dest, err := svc.Create(context.Background(), req, tenantID, actorID)
	require.NoError(t, err, "failed to seed bank account destination")
	return dest
}

// seedMobileMoneyDestination creates a mobile_money PartyAccount.
func seedMobileMoneyDestination(
	t *testing.T,
	tenantID, ownerID, actorID sharedDomain.ID,
) *financialDomain.PartyAccount {
	t.Helper()
	svc := buildPartyAccountService(t)

	req := financialSvc.CreatePartyAccountRequest{
		HolderType:      "owner",
		HolderID:        ownerID,
		HolderName:      "Mobile Money Test Owner",
		DestinationKind: "mobile_money",
		IsPrimary:       false,
		Currency:        "XOF",
		Details: map[string]interface{}{
			"provider":     "Orange Money",
			"phone":        "+22177123456",
			"account_name": "Mobile Money Test Owner",
		},
	}

	dest, err := svc.Create(context.Background(), req, tenantID, actorID)
	require.NoError(t, err, "failed to seed mobile money destination")
	return dest
}

// countTransactionsByDisbursementSource counts financial.transactions rows where
// source_id = disbursementID, confirming exactly one row per deposited transition.
func countTransactionsByDisbursementSource(t *testing.T, tenantID, disbursementID sharedDomain.ID) int64 {
	t.Helper()
	db := openTransactionTestDB(t)
	var count int64
	err := dbQueryRow(db,
		`SELECT COUNT(*) FROM financial.transactions
		 WHERE tenant_id = ? AND source_id = ? AND source_type = 'disbursement'`,
		tenantID, disbursementID,
	).Scan(&count)
	require.NoError(t, err)
	return count
}

// countLedgerEntriesByTransaction counts ledger entries joined to a specific
// transaction via transaction_id.
func countLedgerEntriesForDisbursementTx(t *testing.T, tenantID, disbursementID sharedDomain.ID) int64 {
	t.Helper()
	db := openTransactionTestDB(t)
	var count int64
	err := dbQueryRow(db,
		`SELECT COUNT(*) FROM financial.ledger_entries le
		 JOIN financial.transactions tx ON le.transaction_id = tx.id
		 WHERE tx.tenant_id = ? AND tx.source_id = ? AND tx.source_type = 'disbursement'`,
		tenantID, disbursementID,
	).Scan(&count)
	require.NoError(t, err)
	return count
}

// assertTransactionCategory asserts that the single transaction row for the
// disbursement has the expected category.
func assertTransactionCategory(t *testing.T, tenantID, disbursementID sharedDomain.ID, wantCategory financialDomain.FinancialMovementCategory) {
	t.Helper()
	db := openTransactionTestDB(t)
	var category string
	err := dbQueryRow(db,
		`SELECT category FROM financial.transactions
		 WHERE tenant_id = ? AND source_id = ? AND source_type = 'disbursement'
		 LIMIT 1`,
		tenantID, disbursementID,
	).Scan(&category)
	require.NoError(t, err, "failed to query transaction category")
	assert.Equal(t, string(wantCategory), category,
		"transaction category must match the disbursement payee type")
}

// cleanupDisbursement removes test rows for a given tenant + disbursement.
func cleanupDisbursement(t *testing.T, tenantID, disbursementID sharedDomain.ID) {
	t.Helper()
	db := openTransactionTestDB(t)
	dbExec(db,
		`DELETE FROM financial.ledger_entries WHERE transaction_id IN
		 (SELECT id FROM financial.transactions WHERE tenant_id = ? AND source_id = ?)`,
		tenantID, disbursementID,
	)
	dbExec(db,
		`DELETE FROM financial.transactions WHERE tenant_id = ? AND source_id = ?`,
		tenantID, disbursementID,
	)
	dbExec(db,
		`DELETE FROM financial.disbursement WHERE id = ? AND tenant_id = ?`,
		disbursementID, tenantID,
	)
}

// cleanupDestination removes a payment_destination row.
func cleanupDestination(t *testing.T, tenantID, destID sharedDomain.ID) {
	t.Helper()
	db := openTransactionTestDB(t)
	dbExec(db,
		`DELETE FROM financial.payment_destination WHERE id = ? AND tenant_id = ?`,
		destID, tenantID,
	)
}

// ─── Happy-path lifecycle ─────────────────────────────────────────────────────

// TestDisbursementLifecycle_HappyPath exercises the complete lifecycle:
// draft → pending_signature → deposited (Sent) → confirmed (Paid).
//
// It asserts:
//   - Status progresses correctly at each step.
//   - Exactly ONE financial.transactions row exists after mark_deposited.
//   - The transaction category is owner_period_payout (for payee_type=owner).
//   - The transaction's idempotency_key contains the disbursement ID.
//   - At least one ledger entry is projected synchronously (visible before return).
//   - confirmed (Paid) is final: nothing more can be done to it.
func TestDisbursementLifecycle_HappyPath(t *testing.T) {
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	// Seed a bank_account destination.
	dest := seedBankAccountDestination(t, tenantID, ownerID, actorID)
	defer cleanupDestination(t, tenantID, dest.ID)

	svc := buildDisbursementService(t)

	// ── Step 1: Create (draft) ────────────────────────────────────────────────
	createReq := financialSvc.CreateDisbursementRequest{
		PayeeType:     "owner",
		PayeeID:       ownerID,
		Amount:        sharedDomain.Money{Amount: 540000, Currency: "XOF"},
		Method:        "bank_transfer",
		DestinationID: &dest.ID,
		Notes:         "lifecycle integration test",
	}

	disb, err := svc.Create(ctx, createReq, tenantID, actorID)
	require.NoError(t, err, "Create must succeed")
	defer cleanupDisbursement(t, tenantID, disb.ID)

	assert.Equal(t, financialDomain.DisbursementStatusDraft, disb.Status,
		"newly created disbursement must be in draft status")
	assert.Equal(t, int64(540000), disb.Amount.Amount)
	assert.Equal(t, "XOF", disb.Amount.Currency)
	assert.Equal(t, financialDomain.PayeeTypeOwner, disb.PayeeType)
	assert.Equal(t, ownerID, disb.PayeeID)
	assert.NotNil(t, disb.DestinationID, "destination_id must be stored")

	// ── Step 2: request_signature ─────────────────────────────────────────────
	disb, err = svc.Transition(ctx, disb.ID, financialSvc.ActionRequestSignature,
		financialSvc.TransitionPayload{}, tenantID, actorID)
	require.NoError(t, err, "request_signature transition must succeed")
	assert.Equal(t, financialDomain.DisbursementStatusPendingSignature, disb.Status,
		"status must advance to pending_signature")

	// ── Step 3: mark_deposited — critical: creates the transaction row ────────
	depositDocID := sharedDomain.NewID()
	disb, err = svc.Transition(ctx, disb.ID, financialSvc.ActionMarkDeposited,
		financialSvc.TransitionPayload{DepositDocumentID: &depositDocID},
		tenantID, actorID)
	require.NoError(t, err, "mark_deposited transition must succeed")
	assert.Equal(t, financialDomain.DisbursementStatusDeposited, disb.Status)

	// CRITICAL: exactly ONE financial.transactions row must have been created.
	txCount := countTransactionsByDisbursementSource(t, tenantID, disb.ID)
	assert.Equal(t, int64(1), txCount,
		"mark_deposited must create exactly one financial.transactions row")

	// The transaction's category must be owner_period_payout.
	assertTransactionCategory(t, tenantID, disb.ID, financialDomain.CategoryOwnerPeriodPayout)

	// Verify idempotency_key contains the disbursement ID.
	db := openTransactionTestDB(t)
	var idempotencyKey string
	err = dbQueryRow(db,
		`SELECT idempotency_key FROM financial.transactions
		 WHERE tenant_id = ? AND source_id = ? AND source_type = 'disbursement'
		 LIMIT 1`,
		tenantID, disb.ID,
	).Scan(&idempotencyKey)
	require.NoError(t, err, "must query idempotency_key")
	assert.Contains(t, idempotencyKey, disb.ID.String(),
		"idempotency_key must contain the disbursement ID")

	// The projector must have materialised at least one ledger entry synchronously.
	ledgerCount := countLedgerEntriesForDisbursementTx(t, tenantID, disb.ID)
	assert.GreaterOrEqual(t, ledgerCount, int64(1),
		"projector must materialise at least one ledger entry for the deposited transaction")

	// ── Step 4: confirm ───────────────────────────────────────────────────────
	confirmDocID := sharedDomain.NewID()
	disb, err = svc.Transition(ctx, disb.ID, financialSvc.ActionConfirm,
		financialSvc.TransitionPayload{ConfirmationDocumentID: &confirmDocID},
		tenantID, actorID)
	require.NoError(t, err, "confirm transition must succeed")
	assert.Equal(t, financialDomain.DisbursementStatusConfirmed, disb.Status)
	assert.NotNil(t, disb.ConfirmedAt, "confirmed_at must be set")
	assert.NotNil(t, disb.ConfirmationDocumentID, "confirmation_document_id must be set")

	// Paid is final.
	_, err = svc.Transition(ctx, disb.ID, financialSvc.ActionCancel,
		financialSvc.TransitionPayload{Reason: "too late"}, tenantID, actorID)
	require.Error(t, err, "a paid disbursement cannot be cancelled")
}

// ─── Error path: invalid transition from draft ────────────────────────────────

// TestDisbursementLifecycle_InvalidTransition_DraftToConfirm asserts that
// attempting to confirm a draft disbursement (skipping required steps) returns
// the domain error invalid_disbursement_transition and does NOT modify the row.
func TestDisbursementLifecycle_InvalidTransition_DraftToConfirm(t *testing.T) {
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	dest := seedBankAccountDestination(t, tenantID, ownerID, actorID)
	defer cleanupDestination(t, tenantID, dest.ID)

	svc := buildDisbursementService(t)

	disb, err := svc.Create(ctx, financialSvc.CreateDisbursementRequest{
		PayeeType: "owner",
		PayeeID:   ownerID,
		Amount:    sharedDomain.Money{Amount: 100000, Currency: "XOF"},
		Method:    "bank_transfer",
		Notes:     "invalid transition test",
	}, tenantID, actorID)
	require.NoError(t, err)
	defer cleanupDisbursement(t, tenantID, disb.ID)

	// Attempt direct confirm from draft — must fail.
	_, err = svc.Transition(ctx, disb.ID, financialSvc.ActionConfirm,
		financialSvc.TransitionPayload{ConfirmationReference: "REF-1"}, tenantID, actorID)
	require.Error(t, err, "confirm from draft must return an error")

	domainErr, ok := err.(*sharedDomain.DomainError)
	require.True(t, ok, "error must be a *sharedDomain.DomainError")
	assert.Equal(t, "invalid_disbursement_transition", domainErr.Type,
		"error type must be INVALID_TRANSITION")

	// The disbursement must still be in draft.
	reloaded, err := svc.GetByID(ctx, disb.ID, tenantID)
	require.NoError(t, err)
	assert.Equal(t, financialDomain.DisbursementStatusDraft, reloaded.Status,
		"status must remain draft after a failed transition")
}

// ─── Error path: mixed transition+edit body ───────────────────────────────────

// TestDisbursementLifecycle_MixedBodyRejection asserts that the Transition
// service only processes the action field. The handler layer (exercised via HTTP
// in full API integration tests) is responsible for rejecting bodies that mix
// transition and edit fields at the HTTP level; at the service layer each method
// is separate so this test validates that UpdateDraft correctly rejects
// non-draft disbursements when attempting a field edit.
func TestDisbursementLifecycle_MixedBodyRejection_UpdateDraftOnNonDraft(t *testing.T) {
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	svc := buildDisbursementService(t)

	// Create + advance to pending_signature.
	disb, err := svc.Create(ctx, financialSvc.CreateDisbursementRequest{
		PayeeType: "owner",
		PayeeID:   ownerID,
		Amount:    sharedDomain.Money{Amount: 200000, Currency: "XOF"},
		Method:    "bank_transfer",
	}, tenantID, actorID)
	require.NoError(t, err)
	defer cleanupDisbursement(t, tenantID, disb.ID)

	disb, err = svc.Transition(ctx, disb.ID, financialSvc.ActionRequestSignature,
		financialSvc.TransitionPayload{}, tenantID, actorID)
	require.NoError(t, err)
	require.Equal(t, financialDomain.DisbursementStatusPendingSignature, disb.Status)

	// Now attempt to edit a field — must be rejected because it is past draft.
	newAmount := sharedDomain.Money{Amount: 999999, Currency: "XOF"}
	_, err = svc.UpdateDraft(ctx, disb.ID, financialSvc.UpdateDraftFields{
		Amount: &newAmount,
	}, tenantID, actorID)
	require.Error(t, err, "UpdateDraft must reject a non-draft disbursement")

	domainErr, ok := err.(*sharedDomain.DomainError)
	require.True(t, ok)
	assert.Equal(t, "disbursement_not_editable", domainErr.Type,
		"error type must be disbursement_not_editable")
}

// ─── PartyAccount polymorphism ─────────────────────────────────────────

// TestDisbursementLifecycle_MobileMoneyDestination verifies that a disbursement
// can be created and deposited using a mobile_money destination. The polymorphic
// destination snapshot is stored correctly and the lifecycle proceeds as normal.
func TestDisbursementLifecycle_MobileMoneyDestination(t *testing.T) {
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	// Seed a mobile_money destination (secondary, not primary).
	mobileDest := seedMobileMoneyDestination(t, tenantID, ownerID, actorID)
	defer cleanupDestination(t, tenantID, mobileDest.ID)

	// Also seed a primary bank destination to satisfy any primary constraint checks.
	bankDest := seedBankAccountDestination(t, tenantID, ownerID, actorID)
	defer cleanupDestination(t, tenantID, bankDest.ID)

	svc := buildDisbursementService(t)

	// Create using the mobile_money destination.
	disb, err := svc.Create(ctx, financialSvc.CreateDisbursementRequest{
		PayeeType:     "owner",
		PayeeID:       ownerID,
		Amount:        sharedDomain.Money{Amount: 75000, Currency: "XOF"},
		Method:        "mobile_money",
		DestinationID: &mobileDest.ID,
		Notes:         "mobile money polymorphism test",
	}, tenantID, actorID)
	require.NoError(t, err, "Create with mobile_money destination must succeed")
	defer cleanupDisbursement(t, tenantID, disb.ID)

	assert.Equal(t, financialDomain.DisbursementStatusDraft, disb.Status)
	assert.NotNil(t, disb.DestinationID,
		"destination_id must be stored for mobile_money disbursement")
	assert.NotNil(t, disb.DestinationSnapshot,
		"destination_snapshot must be stored")

	// Verify the destination snapshot carries the kind.
	require.NotEmpty(t, string(disb.DestinationSnapshot))
	snapshotStr := string(disb.DestinationSnapshot)
	assert.Contains(t, snapshotStr, "mobile_money",
		"destination_snapshot must record the kind=mobile_money")

	// Drive through deposited to confirm the full lifecycle works.
	disb, err = svc.Transition(ctx, disb.ID, financialSvc.ActionRequestSignature,
		financialSvc.TransitionPayload{}, tenantID, actorID)
	require.NoError(t, err)

	depositDocID := sharedDomain.NewID()
	disb, err = svc.Transition(ctx, disb.ID, financialSvc.ActionMarkDeposited,
		financialSvc.TransitionPayload{DepositDocumentID: &depositDocID},
		tenantID, actorID)
	require.NoError(t, err, "mark_deposited must succeed for mobile_money destination")
	assert.Equal(t, financialDomain.DisbursementStatusConfirmed, disb.Status, "mobile money is paid when it is sent")
	assert.NotNil(t, disb.ConfirmedAt)

	// disbursement.paid is in the outbox, committed with the status: the owner's payout notice goes out.
	var paidEvents int
	require.NoError(t, dbQueryRow(openTransactionTestDB(t),
		`SELECT count(*) FROM messaging.event_outbox WHERE tenant_id = ? AND aggregate_id = ? AND event_type = 'disbursement.paid'`,
		tenantID, disb.ID).Scan(&paidEvents))
	assert.Equal(t, 1, paidEvents)
	t.Cleanup(func() {
		dbExec(openTransactionTestDB(t), `DELETE FROM messaging.event_outbox WHERE tenant_id = ?`, tenantID)
	})

	// Exactly one transactions row.
	txCount := countTransactionsByDisbursementSource(t, tenantID, disb.ID)
	assert.Equal(t, int64(1), txCount,
		"mobile_money disbursement must create exactly one transaction row")
}

// ─── Idempotency: mark_deposited is at-most-once ──────────────────────────────

// TestDisbursementLifecycle_MarkDeposited_AtMostOne_PerDisbursement verifies
// that calling mark_deposited twice on the same disbursement ID results in
// exactly one financial.transactions row. The second call must fail with
// invalid_disbursement_transition (already deposited), not create a duplicate.
func TestDisbursementLifecycle_MarkDeposited_AtMostOne_PerDisbursement(t *testing.T) {
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	svc := buildDisbursementService(t)

	disb, err := svc.Create(ctx, financialSvc.CreateDisbursementRequest{
		PayeeType: "owner",
		PayeeID:   ownerID,
		Amount:    sharedDomain.Money{Amount: 300000, Currency: "XOF"},
		Method:    "cash",
	}, tenantID, actorID)
	require.NoError(t, err)
	defer cleanupDisbursement(t, tenantID, disb.ID)

	_, err = svc.Transition(ctx, disb.ID, financialSvc.ActionRequestSignature,
		financialSvc.TransitionPayload{}, tenantID, actorID)
	require.NoError(t, err)

	depositDocID := sharedDomain.NewID()
	_, err = svc.Transition(ctx, disb.ID, financialSvc.ActionMarkDeposited,
		financialSvc.TransitionPayload{DepositDocumentID: &depositDocID},
		tenantID, actorID)
	require.NoError(t, err)

	// Second mark_deposited must be rejected.
	_, err = svc.Transition(ctx, disb.ID, financialSvc.ActionMarkDeposited,
		financialSvc.TransitionPayload{DepositDocumentID: &depositDocID},
		tenantID, actorID)
	require.Error(t, err, "second mark_deposited must fail")

	// Only one transaction row must exist (no duplicate).
	txCount := countTransactionsByDisbursementSource(t, tenantID, disb.ID)
	assert.Equal(t, int64(1), txCount,
		"mark_deposited idempotency: exactly one transactions row even after duplicate attempt")
}

// ─── Cancellation: terminal state ────────────────────────────────────────────

// TestDisbursementLifecycle_Cancel_FromDraft asserts that a draft disbursement
// can be cancelled and transitions to the cancelled terminal state.
func TestDisbursementLifecycle_Cancel_FromDraft(t *testing.T) {
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	svc := buildDisbursementService(t)

	disb, err := svc.Create(ctx, financialSvc.CreateDisbursementRequest{
		PayeeType: "owner",
		PayeeID:   ownerID,
		Amount:    sharedDomain.Money{Amount: 150000, Currency: "XOF"},
		Method:    "bank_transfer",
		Notes:     "cancel test",
	}, tenantID, actorID)
	require.NoError(t, err)
	defer cleanupDisbursement(t, tenantID, disb.ID)

	disb, err = svc.Transition(ctx, disb.ID, financialSvc.ActionCancel,
		financialSvc.TransitionPayload{Reason: "test cancellation"},
		tenantID, actorID)
	require.NoError(t, err, "cancel from draft must succeed")
	assert.Equal(t, financialDomain.DisbursementStatusCancelled, disb.Status)
	assert.NotEmpty(t, disb.CancellationReason)
	assert.NotNil(t, disb.CancelledAt)
	assert.NotNil(t, disb.CancelledBy)

	// No transaction row must exist (cancellation fires no ledger write).
	txCount := countTransactionsByDisbursementSource(t, tenantID, disb.ID)
	assert.Equal(t, int64(0), txCount,
		"cancellation must not create a financial.transactions row")
}

// TestDisbursementLifecycle_Cancel_FromPendingSignature asserts that a
// disbursement can be cancelled after request_signature (before deposit) and
// transitions to the cancelled terminal state.
//
// Moved from the services unit suite (was TestDisbursementTransition_Cancel_
// FromPendingSignature): the cancel transition now runs its unit-of-work on the
// pilot pgx pool, so it requires a live pool.
func TestDisbursementLifecycle_Cancel_FromPendingSignature(t *testing.T) {
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	svc := buildDisbursementService(t)

	disb, err := svc.Create(ctx, financialSvc.CreateDisbursementRequest{
		PayeeType: "other",
		PayeeID:   ownerID,
		Amount:    sharedDomain.Money{Amount: 120000, Currency: "XOF"},
		Method:    "cash",
		Notes:     "cancel from pending_signature test",
	}, tenantID, actorID)
	require.NoError(t, err)
	defer cleanupDisbursement(t, tenantID, disb.ID)

	// Advance to pending_signature.
	disb, err = svc.Transition(ctx, disb.ID, financialSvc.ActionRequestSignature,
		financialSvc.TransitionPayload{}, tenantID, actorID)
	require.NoError(t, err)
	require.Equal(t, financialDomain.DisbursementStatusPendingSignature, disb.Status)

	// Cancel from pending_signature — must succeed.
	disb, err = svc.Transition(ctx, disb.ID, financialSvc.ActionCancel,
		financialSvc.TransitionPayload{Reason: "ops error"}, tenantID, actorID)
	require.NoError(t, err, "cancel from pending_signature must succeed")
	assert.Equal(t, financialDomain.DisbursementStatusCancelled, disb.Status)
	assert.NotEmpty(t, disb.CancellationReason)
	assert.NotNil(t, disb.CancelledAt)
	assert.NotNil(t, disb.CancelledBy)

	// No transaction row must exist (cancellation fires no ledger write).
	txCount := countTransactionsByDisbursementSource(t, tenantID, disb.ID)
	assert.Equal(t, int64(0), txCount,
		"cancellation from pending_signature must not create a transactions row")
}

// TestDisbursementLifecycle_Fail_FromPendingSignature asserts that a disbursement
// can be marked failed after request_signature (e.g. the bank rejected it) and
// transitions to the failed terminal state.
//
// Moved from the services unit suite (was TestDisbursementTransition_Fail_
// FromPendingSignature): the fail transition now runs its unit-of-work on the
// pilot pgx pool, so it requires a live pool.
func TestDisbursementLifecycle_Fail_FromPendingSignature(t *testing.T) {
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	svc := buildDisbursementService(t)

	disb, err := svc.Create(ctx, financialSvc.CreateDisbursementRequest{
		PayeeType: "other",
		PayeeID:   ownerID,
		Amount:    sharedDomain.Money{Amount: 90000, Currency: "XOF"},
		Method:    "mobile_money",
		Notes:     "fail from pending_signature test",
	}, tenantID, actorID)
	require.NoError(t, err)
	defer cleanupDisbursement(t, tenantID, disb.ID)

	// Advance to pending_signature.
	disb, err = svc.Transition(ctx, disb.ID, financialSvc.ActionRequestSignature,
		financialSvc.TransitionPayload{}, tenantID, actorID)
	require.NoError(t, err)
	require.Equal(t, financialDomain.DisbursementStatusPendingSignature, disb.Status)

	// Fail from pending_signature — must succeed.
	disb, err = svc.Transition(ctx, disb.ID, financialSvc.ActionFail,
		financialSvc.TransitionPayload{Reason: "bank rejected"}, tenantID, actorID)
	require.NoError(t, err, "fail from pending_signature must succeed")
	assert.Equal(t, financialDomain.DisbursementStatusFailed, disb.Status)

	// No transaction row must exist (failure before deposit fires no ledger write).
	txCount := countTransactionsByDisbursementSource(t, tenantID, disb.ID)
	assert.Equal(t, int64(0), txCount,
		"failure from pending_signature must not create a transactions row")
}

// TestDisbursementLifecycle_MarkDeposited_RequiresReferenceOrDocument asserts that
// mark_deposited is rejected with the missing_deposit_reference domain error when
// neither a deposit document ID nor a deposit reference is supplied.
//
// Moved from the services unit suite (was TestDisbursementTransition_MarkDeposited_
// RequiresReferenceOrDocument): the mark_deposited transition now runs its
// unit-of-work on the pilot pgx pool, so it requires a live pool.
func TestDisbursementLifecycle_MarkDeposited_RequiresReferenceOrDocument(t *testing.T) {
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	svc := buildDisbursementService(t)

	disb, err := svc.Create(ctx, financialSvc.CreateDisbursementRequest{
		PayeeType: "owner",
		PayeeID:   ownerID,
		Amount:    sharedDomain.Money{Amount: 100000, Currency: "XOF"},
		Method:    "bank_transfer",
		Notes:     "missing deposit reference test",
	}, tenantID, actorID)
	require.NoError(t, err)
	defer cleanupDisbursement(t, tenantID, disb.ID)

	// Advance to pending_signature.
	disb, err = svc.Transition(ctx, disb.ID, financialSvc.ActionRequestSignature,
		financialSvc.TransitionPayload{}, tenantID, actorID)
	require.NoError(t, err)
	require.Equal(t, financialDomain.DisbursementStatusPendingSignature, disb.Status)

	// mark_deposited with an EMPTY payload — neither doc ID nor reference → rejected.
	_, err = svc.Transition(ctx, disb.ID, financialSvc.ActionMarkDeposited,
		financialSvc.TransitionPayload{}, tenantID, actorID)
	require.Error(t, err, "mark_deposited without reference or document must be rejected")

	domainErr, ok := err.(*sharedDomain.DomainError)
	require.True(t, ok, "error must be a *sharedDomain.DomainError")
	assert.Equal(t, "missing_deposit_reference", domainErr.Type,
		"error type must be missing_deposit_reference")

	// The disbursement must remain in pending_signature and create no transaction row.
	reloaded, err := svc.GetByID(ctx, disb.ID, tenantID)
	require.NoError(t, err)
	assert.Equal(t, financialDomain.DisbursementStatusPendingSignature, reloaded.Status,
		"status must remain pending_signature after the rejected mark_deposited")
	txCount := countTransactionsByDisbursementSource(t, tenantID, disb.ID)
	assert.Equal(t, int64(0), txCount,
		"rejected mark_deposited must not create a transactions row")
}

// ─── Transaction row assertion line (for report-back) ────────────────────────

// The key assertion from the happy-path test, reproduced here for clarity in
// the agent report:
//
//	txCount := countTransactionsByDisbursementSource(t, tenantID, disb.ID)
//	assert.Equal(t, int64(1), txCount,
//		"mark_deposited must create exactly one financial.transactions row")

// ─── Timing / cleanup guard ───────────────────────────────────────────────────

// TestDisbursementLifecycle_CreatedAt_IsRecent verifies that the created_at
// timestamp on a newly created disbursement is within the last 10 seconds
// (guards against accidental epoch-zero timestamps from missing DB defaults).
func TestDisbursementLifecycle_CreatedAt_IsRecent(t *testing.T) {
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	svc := buildDisbursementService(t)
	before := time.Now().UTC().Add(-2 * time.Second)

	disb, err := svc.Create(ctx, financialSvc.CreateDisbursementRequest{
		PayeeType: "owner",
		PayeeID:   ownerID,
		Amount:    sharedDomain.Money{Amount: 10000, Currency: "XOF"},
		Method:    "cash",
	}, tenantID, actorID)
	require.NoError(t, err)
	defer cleanupDisbursement(t, tenantID, disb.ID)

	after := time.Now().UTC().Add(2 * time.Second)
	assert.True(t, disb.CreatedAt.After(before),
		"created_at must be after the test started")
	assert.True(t, disb.CreatedAt.Before(after),
		"created_at must be before the test ended")
}
