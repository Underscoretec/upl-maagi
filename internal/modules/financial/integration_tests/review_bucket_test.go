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
	financialRepos "maagi/internal/modules/financial/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// The review bucket: an imported line that can't be placed is held (trust cash
// into under_review, charged to no one); sorting it out creates the real record
// dated as the line and releases the hold. Open lines are items of the Payment
// Center's approvals and exceptions queue.

func buildReviewService(t *testing.T) *financialSvc.ReviewService {
	t.Helper()
	advances := buildAdvanceRegisterService(t) // inline projector, default policy
	_, txSvc := buildOwnerAdvanceServiceAltB(t)
	projector := buildInlineProjector(t)
	return financialSvc.NewReviewService(
		financialRepos.NewReviewItemRepository(sharedPilotPool),
		database.NewPgxTxManager(sharedPilotPool),
		txSvc, projector, buildExpenseService(t), advances, &noopLogger{},
	).WithPayoutMirror(financialRepos.NewDisbursementRepository(sharedPilotPool),
		financialRepos.NewDisbursementPaymentRepository(sharedPilotPool), financialRepos.NewOwnerNameReader(sharedPilotPool))
}

// agencyBuckets sums the tenant's agency legs per bucket (signed, as the trust
// breakdown reads them).
func agencyBuckets(t *testing.T, tenantID sharedDomain.ID) map[string]int64 {
	t.Helper()
	rows, err := dbQuery(openTransactionTestDB(t), `
		SELECT agency_bucket, SUM(CASE WHEN (amount->>'amount')::bigint < 0 THEN (amount->>'amount')::bigint
		                              WHEN entry_type = 'credit' THEN (amount->>'amount')::bigint
		                              ELSE -(amount->>'amount')::bigint END)
		FROM financial.ledger_entries
		WHERE tenant_id = ? AND account_type = 'agency' AND agency_bucket IS NOT NULL
		GROUP BY agency_bucket`, tenantID)
	require.NoError(t, err)
	defer rows.Close()
	out := map[string]int64{}
	for rows.Next() {
		var b string
		var v int64
		require.NoError(t, rows.Scan(&b, &v))
		out[b] = v
	}
	return out
}

func holdLine(t *testing.T, svc *financialSvc.ReviewService, tenantID, actorID sharedDomain.ID, ref string, amount int64, owner *sharedDomain.ID) *financialDomain.ReviewItem {
	t.Helper()
	item, err := svc.Hold(context.Background(), financialSvc.HoldInput{
		Reason: financialDomain.ReviewNoRule, SourceType: "import", SourceRef: ref,
		Amount: sharedDomain.NewMoneyFromMinorUnits(amount, "XOF"), OwnerID: owner,
		OccurredOn: time.Date(2026, 5, 31, 0, 0, 0, 0, time.UTC), Description: "Provision Remboursement (44) ROSIER",
	}, tenantID, actorID)
	require.NoError(t, err)
	return item
}

func TestReviewBucket_HoldAndDecide(t *testing.T) {
	ctx := context.Background()
	tenantID, ownerID, actorID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	seedAdvanceOwnerAccount(t, tenantID, ownerID, actorID) // also creates the agency account
	db := openTransactionTestDB(t)
	t.Cleanup(func() {
		dbExec(db, `DELETE FROM financial.ledger_entries WHERE tenant_id = ?`, tenantID)
		dbExec(db, `DELETE FROM financial.transactions WHERE tenant_id = ?`, tenantID)
		dbExec(db, `DELETE FROM financial.review_items WHERE tenant_id = ?`, tenantID)
		dbExec(db, `DELETE FROM financial.expenses WHERE tenant_id = ?`, tenantID)
	})
	svc := buildReviewService(t)

	// Hold: cash out of trust into under_review, charged to no one.
	held := holdLine(t, svc, tenantID, actorID, "kcra:19522", 162000, nil)
	assert.Equal(t, financialDomain.ReviewPending, held.Status)
	require.NotNil(t, held.HoldTransactionID)
	b := agencyBuckets(t, tenantID)
	assert.Equal(t, int64(162000), b["under_review"])
	assert.Equal(t, int64(-162000), b["cash"])
	assert.Equal(t, int64(0), ownerBalance(t, tenantID, ownerID), "no owner is charged while in review")

	// The same imported line again is refused, not held twice.
	_, err := svc.Hold(ctx, financialSvc.HoldInput{
		Reason: financialDomain.ReviewNoRule, SourceType: "import", SourceRef: "kcra:19522",
		Amount: sharedDomain.NewMoneyFromMinorUnits(162000, "XOF"), OccurredOn: time.Now(), Description: "again",
	}, tenantID, actorID)
	assert.Equal(t, "review_item_exists", errCode(err))

	// Sort it out as an owner cost, naming the owner it belongs to.
	decided, err := svc.Decide(ctx, held.ID, financialSvc.DecideInput{Outcome: financialDomain.OutcomeOwnerCost,
		OwnerID: &ownerID, Category: financialDomain.CategoryRepair}, tenantID, actorID)
	require.NoError(t, err)
	assert.Equal(t, financialDomain.ReviewDecided, decided.Status)
	assert.Equal(t, "owner_cost", decided.Decision["outcome"])
	assert.Equal(t, ownerID, *decided.OwnerID)
	require.NotNil(t, decided.ReleaseTransactionID)
	b = agencyBuckets(t, tenantID)
	assert.Equal(t, int64(0), b["under_review"], "the hold is released")
	assert.Equal(t, int64(-162000), ownerBalance(t, tenantID, ownerID), "the owner now bears the cost")

	var incurred string
	require.NoError(t, dbQueryRow(db, `SELECT incurred_date::text FROM financial.expenses WHERE tenant_id = ? AND metadata->>'review_item_id' = ?`,
		tenantID, held.ID.String()).Scan(&incurred))
	assert.Equal(t, "2026-05-31", incurred, "dated as the original line")

	_, err = svc.Decide(ctx, held.ID, financialSvc.DecideInput{Outcome: financialDomain.OutcomeAgencyCost}, tenantID, actorID)
	assert.Equal(t, "review_item_decided", errCode(err))
}

func TestReviewBucket_DecideAsAdvance(t *testing.T) {
	ctx := context.Background()
	tenantID, ownerID, actorID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	seedAdvanceOwnerAccount(t, tenantID, ownerID, actorID)
	db := openTransactionTestDB(t)
	t.Cleanup(func() {
		dbExec(db, `DELETE FROM financial.ledger_entries WHERE tenant_id = ?`, tenantID)
		dbExec(db, `DELETE FROM financial.transactions WHERE tenant_id = ?`, tenantID)
		dbExec(db, `DELETE FROM financial.review_items WHERE tenant_id = ?`, tenantID)
	})
	svc := buildReviewService(t)

	item := holdLine(t, svc, tenantID, actorID, "kcra:18578", 840000, &ownerID)
	_, err := svc.Decide(ctx, item.ID, financialSvc.DecideInput{Outcome: financialDomain.OutcomeOwnerAdvance}, tenantID, actorID)
	require.NoError(t, err)
	b := agencyBuckets(t, tenantID)
	assert.Equal(t, int64(0), b["under_review"])
	assert.Equal(t, int64(840000), b["owner_advances"], "recorded as an advance lent from trust")
	assert.Equal(t, int64(-840000), b["cash"], "the cash left once, not twice")
	assert.Equal(t, int64(0), ownerBalance(t, tenantID, ownerID), "advances are held apart from the owner balance")

	noOwner := holdLine(t, svc, tenantID, actorID, "kcra:18981", 50000, nil)
	for _, outcome := range []financialDomain.ReviewOutcome{financialDomain.OutcomeOwnerCost, financialDomain.OutcomeOwnerPayout} {
		_, err = svc.Decide(ctx, noOwner.ID, financialSvc.DecideInput{Outcome: outcome}, tenantID, actorID)
		assert.Equal(t, "review_owner_required", errCode(err), "%s needs an owner", outcome)
	}
	_, err = svc.Decide(ctx, noOwner.ID, financialSvc.DecideInput{Outcome: "lost"}, tenantID, actorID)
	assert.Equal(t, "invalid_review_outcome", errCode(err))
}

// A line that was money paid to the owner becomes a completed payout dated as
// the line, shown in the Payment Center; a line settled before go-live or
// imported twice records nothing and gives the cash back.
func TestReviewBucket_PayoutAndLinesThatRecordNothing(t *testing.T) {
	ctx := context.Background()
	tenantID, ownerID, actorID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	seedAdvanceOwnerAccount(t, tenantID, ownerID, actorID)
	db := openTransactionTestDB(t)
	t.Cleanup(func() {
		dbExec(db, `DELETE FROM financial.disbursement_payments WHERE tenant_id = ?`, tenantID)
		dbExec(db, `DELETE FROM financial.disbursement WHERE tenant_id = ?`, tenantID)
		dbExec(db, `DELETE FROM financial.ledger_entries WHERE tenant_id = ?`, tenantID)
		dbExec(db, `DELETE FROM financial.transactions WHERE tenant_id = ?`, tenantID)
		dbExec(db, `DELETE FROM financial.review_items WHERE tenant_id = ?`, tenantID)
	})
	svc := buildReviewService(t)

	paid := holdLine(t, svc, tenantID, actorID, "kcra:18196", 2200000, &ownerID)
	dup := holdLine(t, svc, tenantID, actorID, "kcra:9999", 280000, &ownerID)
	before := holdLine(t, svc, tenantID, actorID, "kcra:17001", 90000, nil)

	// The queue shows the three lines to sort out.
	records, err := financialRepos.NewPaymentExceptionRepository(sharedPilotPool).ListRecords(ctx, tenantID, time.Now().Add(-time.Hour))
	require.NoError(t, err)
	lines := 0
	for _, r := range records {
		if r.Kind == financialSvc.PaymentExceptionStatementLine {
			lines++
			assert.Equal(t, "no_rule", r.Detail)
			assert.Equal(t, "Provision Remboursement (44) ROSIER", r.Description)
		}
	}
	assert.Equal(t, 3, lines)

	decided, err := svc.Decide(ctx, paid.ID, financialSvc.DecideInput{Outcome: financialDomain.OutcomeOwnerPayout,
		Method: financialDomain.DisbursementMethodMobileMoney}, tenantID, actorID)
	require.NoError(t, err)
	assert.Equal(t, "owner_payout", decided.Decision["outcome"])
	assert.NotEmpty(t, decided.Decision["record_id"])
	assert.Equal(t, int64(-2200000), ownerBalance(t, tenantID, ownerID), "the payout leaves the owner's balance")

	var status, method, paidOn string
	require.NoError(t, dbQueryRow(db, `SELECT status, method, confirmed_at::date::text FROM financial.disbursement
		WHERE tenant_id = ? AND source_type = 'review_item' AND source_id = ?`, tenantID, paid.ID).Scan(&status, &method, &paidOn))
	assert.Equal(t, []string{"confirmed", "mobile_money", "2026-05-31"}, []string{status, method, paidOn},
		"shown in the Payment Center as a completed payout dated as the line")

	for _, item := range []*financialDomain.ReviewItem{dup, before} {
		outcome := financialDomain.OutcomeDuplicate
		if item == before {
			outcome = financialDomain.OutcomeSettledBeforeGoLive
		}
		d, err := svc.Decide(ctx, item.ID, financialSvc.DecideInput{Outcome: outcome}, tenantID, actorID)
		require.NoError(t, err, outcome)
		assert.Nil(t, d.Decision["record_id"], "%s records nothing", outcome)
	}
	b := agencyBuckets(t, tenantID)
	assert.Equal(t, int64(0), b["under_review"], "every hold is released")
	assert.Equal(t, int64(-2200000), b["cash"], "only the payout left the agency's cash")
	assert.Equal(t, int64(-2200000), ownerBalance(t, tenantID, ownerID), "nothing more charged to the owner")

	records, err = financialRepos.NewPaymentExceptionRepository(sharedPilotPool).ListRecords(ctx, tenantID, time.Now().Add(-time.Hour))
	require.NoError(t, err)
	for _, r := range records {
		assert.NotEqual(t, financialSvc.PaymentExceptionStatementLine, r.Kind, "sorted-out lines leave the queue")
	}
}

// The review list's "open" filter returns every line not decided yet, including
// older lines that had a question asked; the owner-name reader names their owners.
func TestReviewBucket_OpenFilterAndOwnerNames(t *testing.T) {
	ctx := context.Background()
	tenantID, ownerID, actorID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	seedAdvanceOwnerAccount(t, tenantID, ownerID, actorID)
	db := openTransactionTestDB(t)
	t.Cleanup(func() {
		dbExec(db, `DELETE FROM financial.ledger_entries WHERE tenant_id = ?`, tenantID)
		dbExec(db, `DELETE FROM financial.transactions WHERE tenant_id = ?`, tenantID)
		dbExec(db, `DELETE FROM financial.review_items WHERE tenant_id = ?`, tenantID)
	})
	svc := buildReviewService(t)

	holdLine(t, svc, tenantID, actorID, "kcra:1", 10000, &ownerID)
	asked := holdLine(t, svc, tenantID, actorID, "kcra:2", 20000, &ownerID)
	dbExec(db, `UPDATE financial.review_items SET status = 'asked' WHERE id = ?`, asked.ID)
	decided := holdLine(t, svc, tenantID, actorID, "kcra:3", 30000, &ownerID)
	_, err := svc.Decide(ctx, decided.ID, financialSvc.DecideInput{Outcome: financialDomain.OutcomeOwnerCost}, tenantID, actorID)
	require.NoError(t, err)

	open := financialDomain.ReviewOpen
	items, total, err := svc.List(ctx, tenantID, financialDomain.ReviewItemFilter{Status: &open, Page: 1, Limit: 1})
	require.NoError(t, err)
	assert.Equal(t, int64(2), total, "pending and asked, not decided")
	assert.Len(t, items, 1, "paged")

	names, err := financialRepos.NewOwnerNameReader(sharedPilotPool).
		OwnerNames(ctx, tenantID, []sharedDomain.ID{ownerID, sharedDomain.NewID()})
	require.NoError(t, err)
	assert.Equal(t, map[sharedDomain.ID]string{ownerID: "Koutou René Kouame"}, names, "an owner without an account is absent")
}
