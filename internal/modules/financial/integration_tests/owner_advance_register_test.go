//go:build integration

package integration_tests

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
	"maagi/internal/shared/infrastructure/messaging/inbox"
)

// Advance register: terms, the approval threshold, trust funding and which
// agency bucket the payout moves.

// buildInlineProjector wires the ledger projector with account repositories
// and pgx writers, so postings project inline in the caller's unit of work.
func buildInlineProjector(t *testing.T) *financialEvents.LedgerProjector {
	t.Helper()
	ledgerRepo := financialRepos.NewLedgerRepository(sharedPilotPool)
	ownerAcctRepo := financialRepos.NewOwnerAccountRepository(sharedPilotPool)
	renterAcctRepo := financialRepos.NewRenterAccountRepository(sharedPilotPool)
	agencyAcctRepo := financialRepos.NewAgencyAccountRepository(sharedPilotPool)
	projector := financialEvents.NewLedgerProjector(ledgerRepo, inbox.NewInboxStorePgx(sharedPilotPool), &noopLogger{})
	projector.WithAccountRepositories(ownerAcctRepo, renterAcctRepo, agencyAcctRepo)
	projector.WithPgxTxWriters(
		ledgerRepo.(*financialRepos.LedgerRepository),
		ownerAcctRepo.(*financialRepos.OwnerAccountRepository),
		renterAcctRepo.(*financialRepos.RenterAccountRepository),
		agencyAcctRepo.(*financialRepos.AgencyAccountRepository),
		financialRepos.NewVendorAccountRepository(sharedPilotPool).(*financialRepos.VendorAccountRepository),
	)
	return projector
}

func buildAdvanceRegisterService(t *testing.T) *financialSvc.OwnerAdvanceService {
	t.Helper()
	svc, _ := buildOwnerAdvanceServiceAltB(t)
	projector := buildInlineProjector(t)
	svc.WithLedgerProjector(projector)
	svc.WithAdvancePolicy(nil) // the platform default: trust funding off
	return svc
}

func seedAdvanceOwnerAccount(t *testing.T, tenantID, ownerID, actorID sharedDomain.ID) {
	t.Helper()
	ensureTenantOrg(t, tenantID)
	acct, err := financialDomain.NewOwnerAccount(ownerID, tenantID, actorID, "XOF", "percentage", 10,
		"Koutou René Kouame", "owner23@test.local", "+2250700000023")
	require.NoError(t, err)
	insertOwnerAccount(t, acct)
	// Agencies already have their agency account; create it up front as a live
	// tenant would have it.
	_, err = financialRepos.NewAgencyAccountRepository(sharedPilotPool).(*financialRepos.AgencyAccountRepository).
		GetOrCreateCtx(context.Background(), tenantID, actorID, "XOF")
	require.NoError(t, err)
	db := openTransactionTestDB(t)
	t.Cleanup(func() {
		dbExec(db, `DELETE FROM financial.ledger_entries WHERE transaction_id IN
		    (SELECT id FROM financial.transactions WHERE tenant_id = ? AND source_type = 'owner_advance')`, tenantID)
		dbExec(db, "DELETE FROM financial.transactions WHERE tenant_id = ? AND source_type = 'owner_advance'", tenantID)
		dbExec(db, "DELETE FROM financial.owner_advances WHERE tenant_id = ?", tenantID)
		dbExec(db, "DELETE FROM financial.owner_accounts WHERE tenant_id = ?", tenantID)
		dbExec(db, "DELETE FROM financial.agency_accounts WHERE tenant_id = ?", tenantID)
	})
}

func advanceRequest(ownerID sharedDomain.ID, amount int64, terms financialDomain.AdvanceTerms) financialSvc.CreateOwnerAdvanceRequest {
	return financialSvc.CreateOwnerAdvanceRequest{
		OwnerID:         ownerID,
		PrincipalAmount: sharedDomain.NewMoneyFromMinorUnits(amount, "XOF"),
		RecoupmentMode:  financialDomain.RecoupmentFull,
		Reason:          "Besoin de fonds pour les travaux de la villa",
		Terms:           terms,
	}
}

func agencyBucketsFor(t *testing.T, advanceID sharedDomain.ID) []string {
	t.Helper()
	db := openTransactionTestDB(t)
	rows, err := dbQuery(db, `SELECT COALESCE(le.agency_bucket, '') FROM financial.ledger_entries le
	    JOIN financial.transactions tx ON tx.id = le.transaction_id
	    WHERE tx.source_id = ? AND le.account_type = 'agency'`, advanceID)
	require.NoError(t, err)
	defer rows.Close()
	var out []string
	for rows.Next() {
		var b string
		require.NoError(t, rows.Scan(&b))
		out = append(out, b)
	}
	return out
}

func TestAdvanceRegister_TermsRoundTripAndDefaults(t *testing.T) {
	ctx := context.Background()
	tenantID, ownerID, actorID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	seedAdvanceOwnerAccount(t, tenantID, ownerID, actorID)
	svc := buildAdvanceRegisterService(t)

	start := time.Date(2026, 7, 15, 0, 0, 0, 0, time.UTC)
	a, err := svc.Request(ctx, advanceRequest(ownerID, 700000, financialDomain.AdvanceTerms{
		RecoveryStart: &start, AgreementNote: "Convenu par téléphone : remboursement à partir de juillet",
	}), tenantID, actorID)
	require.NoError(t, err)

	got, err := svc.GetByID(ctx, a.ID, tenantID)
	require.NoError(t, err)
	assert.Equal(t, financialDomain.AdvanceKindAdvance, got.Kind)
	assert.Equal(t, financialDomain.FundingAgencyFunds, got.FundingSource, "agency funds is the default")
	require.NotNil(t, got.RecoveryStart)
	assert.Equal(t, "2026-07-01", got.RecoveryStart.Format("2006-01-02"))
	assert.Equal(t, "Convenu par téléphone : remboursement à partir de juillet", got.AgreementNote)

	_, err = svc.Request(ctx, advanceRequest(ownerID, 100000, financialDomain.AdvanceTerms{FundingSource: financialDomain.FundingTrust}), tenantID, actorID)
	assert.Equal(t, "trust_funding_not_allowed", errCode(err), "trust funding is off by default")
}

func TestAdvanceRegister_ApprovalThreshold(t *testing.T) {
	ctx := context.Background()
	tenantID, ownerID, actorID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	seedAdvanceOwnerAccount(t, tenantID, ownerID, actorID)
	svc := buildAdvanceRegisterService(t)

	// By default every advance needs the agency owner, however small.
	tiny, err := svc.Request(ctx, advanceRequest(ownerID, 1000, financialDomain.AdvanceTerms{}), tenantID, actorID)
	require.NoError(t, err)
	_, err = svc.ApproveAndDisburse(ctx, tiny.ID, tenantID, actorID)
	assert.Equal(t, "advance_approval_required", errCode(err), "by default every advance needs the agency owner")

	// An agency that sets an amount: only advances above it need the agency owner.
	svc.WithAdvancePolicy(func(context.Context, sharedDomain.ID) financialDomain.AdvancePolicy {
		p := financialDomain.DefaultAdvancePolicy()
		p.ApprovalThreshold = 150000
		return p
	})
	big, err := svc.Request(ctx, advanceRequest(ownerID, 700000, financialDomain.AdvanceTerms{}), tenantID, actorID)
	require.NoError(t, err)
	_, err = svc.ApproveAndDisburse(ctx, big.ID, tenantID, actorID)
	assert.Equal(t, "advance_approval_required", errCode(err), "above the agency amount needs the agency owner")

	small, err := svc.Request(ctx, advanceRequest(ownerID, 150000, financialDomain.AdvanceTerms{}), tenantID, actorID)
	require.NoError(t, err)
	paid, err := svc.ApproveAndDisburse(ctx, small.ID, tenantID, actorID)
	require.NoError(t, err, "up to the agency amount anyone allowed to pay out can approve")
	assert.Equal(t, financialDomain.AdvanceDisbursed, paid.Status)

	paid, err = svc.ApproveAndDisburse(approverCtx(), big.ID, tenantID, actorID)
	require.NoError(t, err)
	assert.Equal(t, financialDomain.AdvanceDisbursed, paid.Status)
}

func TestAdvanceRegister_FundingSourceDecidesThePosting(t *testing.T) {
	ctx := context.Background()
	tenantID, ownerID, actorID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	seedAdvanceOwnerAccount(t, tenantID, ownerID, actorID)
	svc := buildAdvanceRegisterService(t)
	svc.WithAdvancePolicy(trustAllowed)

	agencyFunded, err := svc.Request(ctx, advanceRequest(ownerID, 700000, financialDomain.AdvanceTerms{}), tenantID, actorID)
	require.NoError(t, err)
	paid, err := svc.ApproveAndDisburse(approverCtx(), agencyFunded.ID, tenantID, actorID)
	require.NoError(t, err)
	assert.Equal(t, financialDomain.AdvanceDisbursed, paid.Status)
	assert.Nil(t, paid.DisbursementTransactionID, "paid from the agency's own money: nothing posts in trust")
	assert.Empty(t, agencyBucketsFor(t, agencyFunded.ID))
	assert.Equal(t, int64(0), ownerBalance(t, tenantID, ownerID), "the owner's balance is untouched")

	trustFunded, err := svc.Request(ctx, advanceRequest(ownerID, 160000, financialDomain.AdvanceTerms{FundingSource: financialDomain.FundingTrust}), tenantID, actorID)
	require.NoError(t, err)
	_, err = svc.ApproveAndDisburse(approverCtx(), trustFunded.ID, tenantID, actorID)
	require.NoError(t, err)
	assert.ElementsMatch(t, []string{"owner_advances", "cash"}, agencyBucketsFor(t, trustFunded.ID),
		"trust cash moves into the owner_advances bucket (posted inline)")
	assert.Equal(t, int64(0), ownerBalance(t, tenantID, ownerID), "still untouched: the advance is held apart")
}

func TestAdvanceRegister_FundsCheck(t *testing.T) {
	svc := buildAdvanceRegisterService(t)
	tenantID, ownerID := sharedDomain.NewID(), sharedDomain.NewID()

	_, err := svc.CheckFunds(context.Background(), ownerID, sharedDomain.NewMoneyFromMinorUnits(700000, "XOF"), tenantID)
	assert.Equal(t, "funds_check_unavailable", errCode(err), "no reserve reader: refuse rather than guess")

	svc.WithReserveReader(func(context.Context, sharedDomain.ID, sharedDomain.ID, string) (sharedDomain.Money, error) {
		return sharedDomain.NewMoneyFromMinorUnits(250000, "XOF"), nil
	})
	check, err := svc.CheckFunds(context.Background(), ownerID, sharedDomain.NewMoneyFromMinorUnits(700000, "XOF"), tenantID)
	require.NoError(t, err)
	assert.Equal(t, int64(250000), check.FromReserve.Amount)
	assert.Equal(t, int64(450000), check.ToAdvance.Amount, "only the shortfall is advanced")
}

func trustAllowed(context.Context, sharedDomain.ID) financialDomain.AdvancePolicy {
	p := financialDomain.DefaultAdvancePolicy()
	p.TrustFundingAllowed = true
	return p
}

func ownerBalance(t *testing.T, tenantID, ownerID sharedDomain.ID) int64 {
	t.Helper()
	var amount int64
	require.NoError(t, dbQueryRow(openTransactionTestDB(t),
		"SELECT (balance->>'amount')::bigint FROM financial.owner_accounts WHERE tenant_id = ? AND owner_id = ?",
		tenantID, ownerID).Scan(&amount))
	return amount
}

func setOwnerBalance(t *testing.T, tenantID, ownerID sharedDomain.ID, amount int64) {
	t.Helper()
	dbExec(openTransactionTestDB(t),
		`UPDATE financial.owner_accounts SET balance = jsonb_build_object('amount', ?::bigint, 'currency', 'XOF') WHERE tenant_id = ? AND owner_id = ?`,
		amount, tenantID, ownerID)
}

func disbursedAdvance(t *testing.T, svc *financialSvc.OwnerAdvanceService, tenantID, ownerID, actorID sharedDomain.ID, amount int64, terms financialDomain.AdvanceTerms) *financialDomain.OwnerAdvance {
	t.Helper()
	a, err := svc.Request(context.Background(), advanceRequest(ownerID, amount, terms), tenantID, actorID)
	require.NoError(t, err)
	a, err = svc.ApproveAndDisburse(approverCtx(), a.ID, tenantID, actorID)
	require.NoError(t, err)
	return a
}

// Rent collected for the owner recovers the advance after commission; what the
// owner's balance can't cover (the period's costs come first) carries over.
func TestAdvanceRecovery_TrustFunded_CarriesOver(t *testing.T) {
	ctx := context.Background()
	tenantID, ownerID, actorID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	seedAdvanceOwnerAccount(t, tenantID, ownerID, actorID)
	svc := buildAdvanceRegisterService(t)
	svc.WithAdvancePolicy(trustAllowed)
	a := disbursedAdvance(t, svc, tenantID, ownerID, actorID, 700000, financialDomain.AdvanceTerms{FundingSource: financialDomain.FundingTrust})

	// July: 540 000 credited, but 25 000 of owner costs already sit on the balance.
	setOwnerBalance(t, tenantID, ownerID, 515000)
	july := sharedDomain.NewID()
	got, err := svc.RecoverFromCollection(ctx, ownerID, sharedDomain.NewMoneyFromMinorUnits(540000, "XOF"), july,
		time.Date(2026, 7, 20, 0, 0, 0, 0, time.UTC), tenantID, actorID)
	require.NoError(t, err)
	assert.Equal(t, int64(515000), got.Amount, "capped by the balance: costs come first")
	assert.Equal(t, int64(0), ownerBalance(t, tenantID, ownerID), "the owner's share went to the advance")

	reloaded, err := svc.GetByID(ctx, a.ID, tenantID)
	require.NoError(t, err)
	assert.Equal(t, int64(185000), reloaded.OutstandingAmount.Amount, "the rest carries over")
	assert.Equal(t, financialDomain.AdvancePartiallyRecouped, reloaded.Status)

	// Same collection again (retry/redelivery): nothing more is taken.
	setOwnerBalance(t, tenantID, ownerID, 515000)
	got, err = svc.RecoverFromCollection(ctx, ownerID, sharedDomain.NewMoneyFromMinorUnits(540000, "XOF"), july,
		time.Date(2026, 7, 20, 0, 0, 0, 0, time.UTC), tenantID, actorID)
	require.NoError(t, err)
	assert.Equal(t, int64(0), got.Amount, "a collection recovers an advance once")

	// August clears it.
	setOwnerBalance(t, tenantID, ownerID, 600000)
	got, err = svc.RecoverFromCollection(ctx, ownerID, sharedDomain.NewMoneyFromMinorUnits(600000, "XOF"), sharedDomain.NewID(),
		time.Date(2026, 8, 20, 0, 0, 0, 0, time.UTC), tenantID, actorID)
	require.NoError(t, err)
	assert.Equal(t, int64(185000), got.Amount)
	reloaded, err = svc.GetByID(ctx, a.ID, tenantID)
	require.NoError(t, err)
	assert.Equal(t, financialDomain.AdvanceFullyRecouped, reloaded.Status)
	assert.Equal(t, int64(415000), ownerBalance(t, tenantID, ownerID), "the rest of August's share stays with the owner")

	history, err := svc.GetRecoupmentHistory(ctx, a.ID, tenantID)
	require.NoError(t, err)
	assert.Len(t, history, 2)
}

func TestAdvanceRecovery_StartMonthAndAgencyFunds(t *testing.T) {
	ctx := context.Background()
	tenantID, ownerID, actorID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	seedAdvanceOwnerAccount(t, tenantID, ownerID, actorID)
	svc := buildAdvanceRegisterService(t)
	july := time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)
	a := disbursedAdvance(t, svc, tenantID, ownerID, actorID, 700000, financialDomain.AdvanceTerms{RecoveryStart: &july})

	// June collection: recovery agreed from July, so the owner keeps June's rent.
	setOwnerBalance(t, tenantID, ownerID, 1265000)
	got, err := svc.RecoverFromCollection(ctx, ownerID, sharedDomain.NewMoneyFromMinorUnits(1265000, "XOF"), sharedDomain.NewID(),
		time.Date(2026, 6, 18, 0, 0, 0, 0, time.UTC), tenantID, actorID)
	require.NoError(t, err)
	assert.Equal(t, int64(0), got.Amount, "not due before the agreed month")

	// July collection recovers it; the agency, which paid it from its own funds, is repaid.
	setOwnerBalance(t, tenantID, ownerID, 850000)
	got, err = svc.RecoverFromCollection(ctx, ownerID, sharedDomain.NewMoneyFromMinorUnits(850000, "XOF"), sharedDomain.NewID(),
		time.Date(2026, 7, 20, 0, 0, 0, 0, time.UTC), tenantID, actorID)
	require.NoError(t, err)
	assert.Equal(t, int64(700000), got.Amount)
	assert.Equal(t, int64(150000), ownerBalance(t, tenantID, ownerID))
	assert.Equal(t, []string{"commission"}, agencyBucketsFor(t, a.ID), "the agency's commission bucket is repaid")
}

// A historical loan paid outside any statement and paid back on a later one:
// recorded as a trust advance on its date and recovered in full on the payback,
// once, however often the line is imported.
func TestImportLoanPayback_RecordsLoanAndPayback(t *testing.T) {
	ctx := context.Background()
	tenantID, ownerID, actorID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	seedAdvanceOwnerAccount(t, tenantID, ownerID, actorID)
	svc := buildAdvanceRegisterService(t)
	paid := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	in := financialSvc.LoanPaybackInput{
		OwnerID: ownerID, Amount: sharedDomain.NewMoneyFromMinorUnits(700000, "XOF"), PaidOn: &paid,
		RecoveredOn: time.Date(2026, 7, 20, 0, 0, 0, 0, time.UTC),
		Description: "Remboursement prêt à M. KOUAME (01 Juin 2026)", SourceRef: "legacy:19271",
	}
	a, created, err := svc.ImportLoanPayback(ctx, in, tenantID, actorID)
	require.NoError(t, err)
	assert.True(t, created)
	got, err := svc.GetByID(ctx, a.ID, tenantID)
	require.NoError(t, err)
	assert.Equal(t, financialDomain.AdvanceFullyRecouped, got.Status)
	assert.Equal(t, financialDomain.FundingTrust, got.FundingSource)
	assert.Equal(t, "2026-06-01", got.DisbursedAt.UTC().Format("2006-01-02"), "the loan is dated as it was paid")
	assert.Equal(t, int64(-700000), ownerBalance(t, tenantID, ownerID), "the payback was taken from the owner's share")

	again, created, err := svc.ImportLoanPayback(ctx, in, tenantID, actorID)
	require.NoError(t, err)
	assert.False(t, created, "a re-import of the same line is a no-op")
	assert.Equal(t, a.ID, again.ID)
	assert.Equal(t, int64(-700000), ownerBalance(t, tenantID, ownerID))
}
