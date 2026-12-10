//go:build integration

package integration_tests

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	financialSvc "maagi/internal/modules/financial/application/services"
	financialEvents "maagi/internal/modules/financial/infrastructure/events"
	financialRepos "maagi/internal/modules/financial/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/messaging/inbox"
)

// Discriminator: DisbursementService is now driver-free — its unit-of-work runs on
// a persistence.TxManager (pgx), and it posts its ledger transaction through the
// ctx-only CreateTransactionCtx port. To prove the transaction leg never regresses
// to the GORM CreateTransactionInTx path, we build the collaborating
// TransactionService with a NIL GORM db. MarkDeposited must still succeed: the
// disbursement write + transaction post + inline projection all commit on the pgx
// tx; if the transaction leg regressed to GORM, the nil db would fail. (The
// projector keeps a real db purely because its resolveAccountIDs identity reads
// still bridge through GORM — that bridge is out of scope for this conversion and
// unrelated to the disbursement service's own driver-freeness.)
//
// Parity/lifecycle tests (fully db-backed) cannot detect a silently-lost flip of
// the transaction leg; this can.
func TestDisbursementTransition_NilGormDb_ProvesPgxPath(t *testing.T) {
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	// Setup (create + request-signature) via a normal db-backed service.
	setupSvc := buildDisbursementService(t)
	disb, err := setupSvc.Create(ctx, financialSvc.CreateDisbursementRequest{
		PayeeType: "owner", PayeeID: ownerID,
		Amount: sharedDomain.Money{Amount: 300000, Currency: "XOF"}, Method: "cash",
	}, tenantID, actorID)
	require.NoError(t, err)
	defer cleanupDisbursement(t, tenantID, disb.ID)
	_, err = setupSvc.Transition(ctx, disb.ID, financialSvc.ActionRequestSignature,
		financialSvc.TransitionPayload{}, tenantID, actorID)
	require.NoError(t, err)

	// The TransactionService is built with a NIL GORM db so any regression of the
	// transaction leg onto GORM fails. The inbox runs on the pgx pilot pool.
	disbursementRepo := financialRepos.NewDisbursementRepository(sharedPilotPool)
	destinationRepo := financialRepos.NewPartyAccountRepository(sharedPilotPool, nil)
	ledgerRepo := financialRepos.NewLedgerRepository(sharedPilotPool)
	ownerAcctRepo := financialRepos.NewOwnerAccountRepository(sharedPilotPool)
	renterAcctRepo := financialRepos.NewRenterAccountRepository(sharedPilotPool)
	agencyAcctRepo := financialRepos.NewAgencyAccountRepository(sharedPilotPool)
	txSvc := buildTransactionService(t, nil) // nil GORM db — transaction leg must run on pgx
	projector := financialEvents.NewLedgerProjector(ledgerRepo, inbox.NewInboxStorePgx(sharedPilotPool), &noopLogger{})
	projector.WithAccountRepositories(ownerAcctRepo, renterAcctRepo, agencyAcctRepo)
	projector.WithPgxTxWriters(
		ledgerRepo.(*financialRepos.LedgerRepository),
		ownerAcctRepo.(*financialRepos.OwnerAccountRepository),
		renterAcctRepo.(*financialRepos.RenterAccountRepository),
		agencyAcctRepo.(*financialRepos.AgencyAccountRepository),
		financialRepos.NewVendorAccountRepository(sharedPilotPool).(*financialRepos.VendorAccountRepository),
	)

	// Driver-free construction: no GORM db param; the unit-of-work is a pgx TxManager.
	pgxSvc := financialSvc.NewDisbursementService(
		disbursementRepo, destinationRepo, txSvc, projector,
		&noopLogger{}, &integrationStubPayeeResolver{},
	)
	pgxSvc.WithDisbursementPgxWriter(disbursementRepo.(*financialRepos.DisbursementRepository)).
		WithTxManager(database.NewPgxTxManager(sharedPilotPool)).
		WithPaymentRepository(financialRepos.NewDisbursementPaymentRepository(sharedPilotPool)).
		WithChannelValidator(func(_ context.Context, _ sharedDomain.ID, code string) bool { return code != "carrier_pigeon" })

	depositDocID := sharedDomain.NewID()
	_, err = pgxSvc.Transition(ctx, disb.ID, financialSvc.ActionMarkDeposited,
		financialSvc.TransitionPayload{DepositDocumentID: &depositDocID}, tenantID, actorID)
	require.NoError(t, err, "MarkDeposited must succeed with a nil-GORM-db transaction service — proves the pgx Transition path")
	require.Equal(t, int64(1), countTransactionsByDisbursementSource(t, tenantID, disb.ID))
}
