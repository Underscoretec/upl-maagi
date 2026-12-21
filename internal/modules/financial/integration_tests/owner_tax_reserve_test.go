//go:build integration

package integration_tests

// Owner tax reserve (property tax redesign P0.3 step 2): money set aside for an owner's property tax is
// ring-fenced in the ledger by the owner_bucket = tax_reserve dimension. The reserve is read from the ledger,
// it is part of the balance but not of the available funds, and the posting pair nets to zero.
//
// Run with: make test-integration

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/financial/application/services"
	financialRepos "maagi/internal/modules/financial/infrastructure/repositories"
	"maagi/internal/modules/owner/application/services/aggregator"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

type reserveIT struct {
	*fundsFixture
	accountID sharedDomain.ID
	ledger    *financialRepos.LedgerRepository
	svc       *services.OwnerTaxReserveService
	ctx       context.Context
}

func newReserveIT(t *testing.T) *reserveIT {
	t.Helper()
	f := newFundsFixture(t)
	r := &reserveIT{fundsFixture: f}
	var id string
	require.NoError(t, f.db.QueryRow(`SELECT id::text FROM financial.owner_accounts WHERE tenant_id = $1 AND owner_id = $2`,
		f.tenantID.String(), f.ownerID.String()).Scan(&id))
	var err error
	r.accountID, err = sharedDomain.ParseID(id)
	require.NoError(t, err)
	r.ledger = financialRepos.NewLedgerRepository(sharedPilotPool).(*financialRepos.LedgerRepository)
	accounts := financialRepos.NewOwnerAccountRepository(sharedPilotPool)
	var locker services.OwnerAccountPgxWriter
	if w, ok := accounts.(*financialRepos.OwnerAccountRepository); ok {
		locker = w
	}
	r.svc = services.NewOwnerTaxReserveService(r.ledger, accounts, database.NewPgxTxManager(sharedPilotPool), locker)
	r.ctx = database.ContextWithTenant(context.Background(), f.tenantID.String())
	t.Cleanup(func() { dbExec(f.db, "DELETE FROM financial.ledger_entries WHERE tenant_id = ?", f.tenantID.String()) })
	return r
}

// rentIncome seeds the owner's share of collected rent on the account, as the invoice poster does.
func (r *reserveIT) rentIncome(t *testing.T, amount int64, day string) {
	t.Helper()
	_, err := r.db.Exec(`INSERT INTO financial.ledger_entries
		(tenant_id, created_by, updated_by, account_id, account_type, entry_type, category, description,
		 amount, balance, transaction_id, occurred_at, posted_by, leg_index)
		VALUES ($1, $2, $2, $3, 'owner', 'credit', 'rent_income', 'rent', jsonb_build_object('amount', $4::bigint, 'currency', 'XOF'),
		 jsonb_build_object('amount', 0, 'currency', 'XOF'), gen_random_uuid(), $5, $2, 0)`,
		r.tenantID.String(), r.actorID.String(), r.accountID.String(), amount, fundsDay(day))
	require.NoError(t, err)
}

func (r *reserveIT) movement(amount int64, key sharedDomain.ID, at time.Time) services.TaxReserveMovement {
	return services.TaxReserveMovement{
		TenantID: r.tenantID, OwnerID: r.ownerID, PostedBy: r.actorID,
		Amount: sharedDomain.NewMoneyFromMinorUnits(amount, "XOF"),
		PlanID: sharedDomain.NewID(), PlanVersionID: sharedDomain.NewID(), PlanVersionNumber: 2,
		OccurredAt: at, IdempotencyKey: key,
	}
}

func (r *reserveIT) summary(t *testing.T, at time.Time) services.OwnerFundsSummary {
	t.Helper()
	raws, err := r.repo.ListOwnerFundsSummaries(context.Background(), r.tenantID, &r.ownerID, at)
	require.NoError(t, err)
	require.Len(t, raws, 1)
	return services.BuildOwnerFundsSummary(raws[0])
}

func TestOwnerTaxReserve_FundsFormulaAndPostingPair(t *testing.T) {
	r := newReserveIT(t)
	now := time.Now().UTC()
	r.rentIncome(t, 1_000_000, now.AddDate(0, 0, -1).Format("2006-01-02"))

	before := r.summary(t, now.Add(time.Minute))
	assert.Equal(t, int64(1_000_000), before.Balance)
	assert.Equal(t, int64(0), before.TaxReserved)
	assert.Equal(t, int64(1_000_000), before.Available)

	key := sharedDomain.NewID()
	res, err := r.svc.SetAside(r.ctx, r.movement(300_000, key, now))
	require.NoError(t, err)
	assert.Equal(t, int64(300_000), res.Reserved.Amount)

	after := r.summary(t, now.Add(time.Minute))
	assert.Equal(t, int64(1_000_000), after.Balance, "the pair nets to zero: the balance does not move")
	assert.Equal(t, int64(300_000), after.TaxReserved)
	assert.Equal(t, int64(700_000), after.Available, "available = balance + deferred - in progress - tax reserved")
	assert.Equal(t, int64(0), after.Deductions, "a set-aside is not a deduction")
	assert.Equal(t, int64(0), after.Adjustments)
	assert.Equal(t, after.Balance, after.BroughtForward+after.Collected-after.Deductions+after.Adjustments, "the sheet still adds up")

	// The stored owner balance projection is untouched.
	var legs, bucketed int
	require.NoError(t, r.db.QueryRow(`SELECT count(*), count(owner_bucket) FROM financial.ledger_entries
		WHERE tenant_id = $1 AND category = 'owner_tax_reserve'`, r.tenantID.String()).Scan(&legs, &bucketed))
	assert.Equal(t, 2, legs)
	assert.Equal(t, 1, bucketed)
	total, err := r.ledger.RecomputeOwnerBalanceFromLedger(r.ctx, r.accountID, r.tenantID)
	require.NoError(t, err)
	assert.Equal(t, int64(1_000_000), total.Amount)

	// Replaying the key posts nothing.
	again, err := r.svc.SetAside(r.ctx, r.movement(300_000, key, now))
	require.NoError(t, err)
	assert.True(t, again.Replayed)
	assert.Equal(t, int64(300_000), r.summary(t, now.Add(time.Minute)).TaxReserved)

	// A release gives money back to the available funds; it cannot overdraw the reserve.
	_, err = r.svc.Release(r.ctx, r.movement(100_000, sharedDomain.NewID(), now))
	require.NoError(t, err)
	released := r.summary(t, now.Add(time.Minute))
	assert.Equal(t, int64(200_000), released.TaxReserved)
	assert.Equal(t, int64(800_000), released.Available)
	_, err = r.svc.Release(r.ctx, r.movement(200_001, sharedDomain.NewID(), now))
	assert.ErrorIs(t, err, services.ErrTaxReserveInsufficient)
}

// Reserved money cannot fund a payout: the disbursement locked-funds check reads Available, and the legacy
// cleared-funds reader (payout gate, advance reserve) leaves the reserve out too.
func TestOwnerTaxReserve_CannotFundPayout(t *testing.T) {
	r := newReserveIT(t)
	now := time.Now().UTC()
	r.rentIncome(t, 1_000_000, now.AddDate(0, 0, -1).Format("2006-01-02"))
	_, err := r.svc.SetAside(r.ctx, r.movement(400_000, sharedDomain.NewID(), now))
	require.NoError(t, err)

	funds := services.NewOwnerFundsService(r.repo)
	available, err := funds.AvailableForOwner(context.Background(), r.tenantID, r.ownerID)
	require.NoError(t, err)
	assert.Equal(t, int64(600_000), available.Amount)

	cleared := services.NewOwnerClearedFundsReader(r.ledger, financialRepos.NewOwnerAccountRepository(sharedPilotPool))
	got, err := cleared.ClearedFundsForOwner(r.ctx, r.ownerID, r.tenantID)
	require.NoError(t, err)
	assert.Equal(t, int64(1_000_000), got.Collected.Amount)
	assert.Equal(t, int64(400_000), got.TaxReserved.Amount)
	assert.Equal(t, int64(600_000), got.Available.Amount)
}

func TestOwnerTaxReserve_SheetLinesAndStatementLine(t *testing.T) {
	r := newReserveIT(t)
	now := time.Now().UTC()
	r.rentIncome(t, 500_000, now.AddDate(0, 0, -1).Format("2006-01-02"))
	_, err := r.svc.SetAside(r.ctx, r.movement(120_000, sharedDomain.NewID(), now))
	require.NoError(t, err)

	funds := services.NewOwnerFundsService(r.repo)
	sheet, err := funds.Sheet(context.Background(), r.tenantID, r.ownerID, nil)
	require.NoError(t, err)
	assert.Equal(t, int64(0), sheet.Unexplained)
	kinds := map[string]int{}
	for _, l := range sheet.Lines {
		kinds[l.Kind]++
	}
	assert.Equal(t, 2, kinds[services.OwnerFundsLineTaxReserve], "both legs of the pair, kind tax_reserve")
	assert.Equal(t, int64(120_000), sheet.Summary.TaxReserved)

	// The owner statement reads the set-aside as a line of purpose reserve_held labelled with the plan version.
	rows, err := financialRepos.NewOwnerExpenseReader(sharedPilotPool).ListByOwnerInPeriod(r.ctx, r.tenantID, r.ownerID,
		aggregator.Period{Start: now.Add(-24 * time.Hour), End: now.Add(24 * time.Hour)})
	require.NoError(t, err)
	var reserveLines int
	for _, row := range rows {
		if row.Purpose == "reserve_held" {
			reserveLines++
			assert.Equal(t, int64(120_000), row.TotalAmount)
			assert.Contains(t, row.Description, "Set aside for property tax (plan v2)")
		}
	}
	assert.Equal(t, 1, reserveLines)
}

// Another agency's legs never count: the reserve of one tenant is invisible to another.
func TestOwnerTaxReserve_TenantIsolation(t *testing.T) {
	r := newReserveIT(t)
	now := time.Now().UTC()
	r.rentIncome(t, 500_000, now.AddDate(0, 0, -1).Format("2006-01-02"))
	_, err := r.svc.SetAside(r.ctx, r.movement(120_000, sharedDomain.NewID(), now))
	require.NoError(t, err)

	other := sharedDomain.NewID()
	otherCtx := database.ContextWithTenant(context.Background(), other.String())
	got, err := r.ledger.SumOwnerTaxReserved(otherCtx, r.accountID, other)
	require.NoError(t, err)
	assert.Equal(t, int64(0), got.Amount)

	_, err = r.svc.SetAside(otherCtx, services.TaxReserveMovement{
		TenantID: other, OwnerID: r.ownerID, PostedBy: r.actorID,
		Amount: sharedDomain.NewMoneyFromMinorUnits(1, "XOF"), PlanID: sharedDomain.NewID(),
		PlanVersionID: sharedDomain.NewID(), PlanVersionNumber: 1, IdempotencyKey: sharedDomain.NewID(),
	})
	assert.Error(t, err, "the other tenant has no such owner account")

	// The owner bucket is only valid on owner legs.
	_, err = r.db.Exec(`INSERT INTO financial.ledger_entries
		(tenant_id, created_by, updated_by, account_id, account_type, entry_type, description, amount, balance, transaction_id, occurred_at, owner_bucket)
		VALUES ($1, $2, $2, gen_random_uuid(), 'agency', 'credit', 'x', '{"amount":1,"currency":"XOF"}', '{"amount":0,"currency":"XOF"}', gen_random_uuid(), now(), 'tax_reserve')`,
		r.tenantID.String(), r.actorID.String())
	assert.Error(t, err)
}
