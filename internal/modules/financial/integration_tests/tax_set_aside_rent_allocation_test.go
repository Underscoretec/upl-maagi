//go:build integration

package integration_tests

// Tax set-aside on allocated rent (property tax redesign P0.3 part B, section 4.3): when a renter payment is
// allocated and the owner's share is credited, the owner's active funding plan sets money aside into the tax
// reserve in the same flow, after the commission. Real Postgres, the real tax set-aside service and repository,
// the real owner tax reserve service and ledger.
//
// Run with:
//
//	go test -tags integration -count=1 -run TaxSetAside ./internal/modules/financial/integration_tests/

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	financialSvc "maagi/internal/modules/financial/application/services"
	financialDomain "maagi/internal/modules/financial/domain"
	financialRepos "maagi/internal/modules/financial/infrastructure/repositories"
	"maagi/internal/modules/owner/application/services/aggregator"
	taxServices "maagi/internal/modules/tax/application/services"
	taxRepos "maagi/internal/modules/tax/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// taxSetAsideAdapterForTest is the bootstrap adapter's twin over the real tax service.
type taxSetAsideAdapterForTest struct {
	svc *taxServices.TaxSetAsideService
}

func (a taxSetAsideAdapterForTest) CalculateTaxSetAside(ctx context.Context, req financialSvc.TaxSetAsideRequest) (*financialSvc.TaxSetAsideDecision, error) {
	d, err := a.svc.Decide(ctx, taxServices.SetAsideRequest{
		TenantID: req.TenantID, OwnerID: req.OwnerID, AllocationID: req.AllocationID, PropertyID: req.PropertyID,
		Currency: req.OwnerShare.Currency, RentCollected: req.RentCollected.Amount, OwnerShare: req.OwnerShare.Amount,
		Reserved: req.Reserved.Amount, OccurredAt: req.OccurredAt,
	})
	if err != nil || d == nil {
		return nil, err
	}
	return &financialSvc.TaxSetAsideDecision{
		Amount: sharedDomain.NewMoneyFromMinorUnits(d.Amount, d.Currency), PlanID: d.PlanID,
		PlanVersionID: d.VersionID, PlanVersionNumber: d.VersionNumber, Replayed: d.Replayed, Token: d,
	}, nil
}

func (a taxSetAsideAdapterForTest) RecordTaxSetAside(ctx context.Context, d *financialSvc.TaxSetAsideDecision, tx *sharedDomain.ID) error {
	return a.svc.Record(ctx, d.Token.(*taxServices.SetAsideDecision), tx)
}

type setAsideRent struct {
	tenantID, ownerID, actorID, propertyID, leaseID, clientID sharedDomain.ID
	planID, versionID                                         sharedDomain.ID
	accountID                                                 sharedDomain.ID
	poster                                                    *financialSvc.InvoiceLedgerPoster
	ctx                                                       context.Context
	tax                                                       *taxServices.TaxSetAsideService
}

// newSetAsideRent seeds an invoice-mode renter account, an owner account at 8% commission and an active
// monthly fixed plan of 50000 on the owner's tax mandate for the property.
func newSetAsideRent(t *testing.T, mutate string) *setAsideRent {
	t.Helper()
	db := openTransactionTestDB(t)
	r := &setAsideRent{
		tenantID: sharedDomain.NewID(), ownerID: sharedDomain.NewID(), actorID: sharedDomain.NewID(),
		propertyID: sharedDomain.NewID(), leaseID: sharedDomain.NewID(), clientID: sharedDomain.NewID(),
		planID: sharedDomain.NewID(), versionID: sharedDomain.NewID(),
	}
	acct := seedRenterAccount(t, r.tenantID, r.clientID, r.leaseID, r.propertyID, r.ownerID, r.actorID, 0, "XOF")
	setBillingMode(t, r.tenantID, acct.GetID(), financialDomain.BillingModeInvoice)
	ensureTenantOrg(t, r.tenantID)
	ensureUser(t, r.tenantID, r.actorID)
	owner := seedOwnerAccountWithCommission(t, db, r.tenantID, r.ownerID, r.actorID, 8.0, "XOF")
	r.accountID = owner.GetID()
	cleanupOwnerAgencyLedgerFixtures(t, db, r.tenantID)

	mandateID := sharedDomain.NewID()
	ctx := context.Background()
	conn, err := sharedPilotPool.Acquire(ctx)
	require.NoError(t, err)
	defer conn.Release()
	// Superuser inserts skip the owner and property foreign keys of the mandate.
	_, err = conn.Exec(ctx, `SET session_replication_role = replica`)
	require.NoError(t, err)
	defer func() { _, _ = conn.Exec(ctx, `RESET session_replication_role`) }()
	_, err = conn.Exec(ctx, `
		INSERT INTO engagement.engagements (id, tenant_id, property_id, owner_id, engagement_type, status, created_by, updated_by)
		VALUES ($1::uuid, $2::uuid, $3::uuid, $4::uuid, 'tax', 'active', $5::uuid, $5::uuid)`,
		mandateID.String(), r.tenantID.String(), r.propertyID.String(), r.ownerID.String(), r.actorID.String())
	require.NoError(t, err)
	_, err = conn.Exec(ctx, `
		INSERT INTO tax.funding_plans (id, tenant_id, owner_id, mandate_id, currency, created_by)
		VALUES ($1::uuid, $2::uuid, $3::uuid, $4::uuid, 'XOF', $5::uuid)`,
		r.planID.String(), r.tenantID.String(), r.ownerID.String(), mandateID.String(), r.actorID.String())
	require.NoError(t, err)
	monthStart := time.Now().UTC()
	monthStart = time.Date(monthStart.Year(), monthStart.Month(), 1, 0, 0, 0, 0, time.UTC)
	_, err = conn.Exec(ctx, `
		INSERT INTO tax.funding_plan_versions (id, tenant_id, plan_id, version_number, status, frequency, amount_method,
			fixed_amount, covers_all_properties, effective_from, shortfall_rule, created_by)
		VALUES ($1::uuid, $2::uuid, $3::uuid, 1, $6, 'monthly', 'fixed', 50000, true, $4::date, 'carry_forward', $5::uuid)`,
		r.versionID.String(), r.tenantID.String(), r.planID.String(), monthStart, r.actorID.String(), mutate)
	require.NoError(t, err)
	t.Cleanup(func() {
		dbExec(db, "DELETE FROM tax.funding_plan_set_asides WHERE tenant_id = ?", r.tenantID.String())
		dbExec(db, "DELETE FROM tax.funding_plan_versions WHERE tenant_id = ?", r.tenantID.String())
		dbExec(db, "DELETE FROM tax.funding_plans WHERE tenant_id = ?", r.tenantID.String())
		dbExec(db, "DELETE FROM engagement.engagements WHERE tenant_id = ?", r.tenantID.String())
	})

	r.poster, _, _ = buildInvoiceLedgerPoster(t, db, flagAlwaysOn)
	ledger := financialRepos.NewLedgerRepository(sharedPilotPool).(*financialRepos.LedgerRepository)
	accounts := financialRepos.NewOwnerAccountRepository(sharedPilotPool)
	var locker financialSvc.OwnerAccountPgxWriter
	if w, ok := accounts.(*financialRepos.OwnerAccountRepository); ok {
		locker = w
	}
	reserve := financialSvc.NewOwnerTaxReserveService(ledger, accounts, database.NewPgxTxManager(sharedPilotPool), locker)
	r.tax = taxServices.NewTaxSetAsideService(taxRepos.NewSqlcSetAsideRepository(sharedPilotPool))
	r.poster.SetTaxSetAside(taxSetAsideAdapterForTest{svc: r.tax}, reserve)
	r.ctx = database.ContextWithTenant(context.Background(), r.tenantID.String())
	return r
}

// collect allocates a full payment of a new rent invoice, as the payment correlation does.
func (r *setAsideRent) collect(t *testing.T, rent int64) (*financialDomain.Invoice, financialDomain.PaymentAllocation) {
	t.Helper()
	db := openTransactionTestDB(t)
	inv := seedIssuedInvoice(t, db, r.tenantID, r.clientID, r.leaseID, r.propertyID, r.actorID, rent, "XOF")
	t.Cleanup(func() { dbExec(db, "DELETE FROM financial.ledger_entries WHERE tenant_id = ?", r.tenantID.String()) })
	require.NoError(t, r.poster.PostCharge(r.ctx, inv.ID, r.tenantID, r.actorID))
	alloc := financialDomain.NewPaymentAllocation(sharedDomain.NewID(), inv.ID, r.tenantID, r.actorID,
		sharedDomain.NewMoneyFromMinorUnits(rent, "XOF"), time.Now().UTC())
	require.NoError(t, r.poster.PostPaymentForAllocation(r.ctx, r.tenantID, r.actorID, inv, alloc))
	return inv, alloc
}

func (r *setAsideRent) summary(t *testing.T) financialSvc.OwnerFundsSummary {
	t.Helper()
	raws, err := financialRepos.NewOwnerFundsRepository(sharedPilotPool).ListOwnerFundsSummaries(context.Background(), r.tenantID, &r.ownerID, time.Now().UTC().Add(time.Minute))
	require.NoError(t, err)
	require.Len(t, raws, 1)
	return financialSvc.BuildOwnerFundsSummary(raws[0])
}

func TestTaxSetAside_RentAllocationSetsMoneyAsideUnderTheActivePlan(t *testing.T) {
	r := newSetAsideRent(t, "active")
	db := openTransactionTestDB(t)
	inv, alloc := r.collect(t, 100_000)

	// Commission 8% = 8000, owner share 92000, set aside 50000: two legs of category owner_tax_reserve.
	var legs, bucketed int
	var sum int64
	require.NoError(t, dbQueryRow(db, `SELECT count(*), count(owner_bucket), COALESCE(sum((amount->>'amount')::bigint), 0)
		FROM financial.ledger_entries WHERE tenant_id = ? AND category = 'owner_tax_reserve'`, r.tenantID.String()).Scan(&legs, &bucketed, &sum))
	assert.Equal(t, 2, legs)
	assert.Equal(t, 1, bucketed, "one leg carries the tax_reserve bucket")
	assert.Equal(t, int64(0), sum, "the two owner legs net to zero")

	s := r.summary(t)
	assert.Equal(t, int64(92_000), s.Balance, "the set-aside does not move the owner balance")
	assert.Equal(t, int64(50_000), s.TaxReserved)
	assert.Equal(t, int64(42_000), s.Available, "available = balance - tax reserved")

	// Statement line: purpose reserve_held, labelled with the plan version.
	rows, err := financialRepos.NewOwnerExpenseReader(sharedPilotPool).ListByOwnerInPeriod(r.ctx, r.tenantID, r.ownerID,
		aggregator.Period{Start: time.Now().UTC().Add(-24 * time.Hour), End: time.Now().UTC().Add(24 * time.Hour)})
	require.NoError(t, err)
	var lines int
	for _, row := range rows {
		if row.Purpose == "reserve_held" {
			lines++
			assert.Equal(t, int64(50_000), row.TotalAmount)
			assert.Equal(t, "Set aside for property tax (plan v1)", row.Description)
		}
	}
	assert.Equal(t, 1, lines)

	// The decision is recorded against the allocation.
	var amount, shortfall int64
	var kind string
	require.NoError(t, dbQueryRow(db, `SELECT kind, amount, shortfall FROM tax.funding_plan_set_asides
		WHERE tenant_id = ? AND allocation_id = ?`, r.tenantID.String(), alloc.ID.String()).Scan(&kind, &amount, &shortfall))
	assert.Equal(t, "set_aside", kind)
	assert.Equal(t, int64(50_000), amount)
	assert.Equal(t, int64(0), shortfall)

	// Replaying the allocation posts nothing more, and the tax service reports it as replayed.
	require.NoError(t, r.poster.PostPaymentForAllocation(r.ctx, r.tenantID, r.actorID, inv, alloc))
	assert.Equal(t, int64(50_000), r.summary(t).TaxReserved)
	d, err := r.tax.Decide(r.ctx, taxServices.SetAsideRequest{
		TenantID: r.tenantID, OwnerID: r.ownerID, AllocationID: alloc.ID, PropertyID: &r.propertyID, Currency: "XOF",
		RentCollected: 100_000, OwnerShare: 92_000, OccurredAt: time.Now().UTC(),
	})
	require.NoError(t, err)
	require.NotNil(t, d)
	assert.True(t, d.Replayed)

	// A second collection in the same month sets nothing more aside (the fixed amount is met).
	_, _ = r.collect(t, 100_000)
	s = r.summary(t)
	assert.Equal(t, int64(184_000), s.Balance)
	assert.Equal(t, int64(50_000), s.TaxReserved)
}

func TestTaxSetAside_NoActiveVersionNoDeduction(t *testing.T) {
	r := newSetAsideRent(t, "approved") // signed off but not active yet
	_, _ = r.collect(t, 100_000)

	s := r.summary(t)
	assert.Equal(t, int64(92_000), s.Balance)
	assert.Equal(t, int64(0), s.TaxReserved)
	assert.Equal(t, int64(92_000), s.Available)
	db := openTransactionTestDB(t)
	var n int
	require.NoError(t, dbQueryRow(db, `SELECT count(*) FROM financial.ledger_entries WHERE tenant_id = ? AND category = 'owner_tax_reserve'`, r.tenantID.String()).Scan(&n))
	assert.Equal(t, 0, n)
}
