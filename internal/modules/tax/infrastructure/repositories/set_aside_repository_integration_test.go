//go:build integration

package repositories

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/tax/application/interfaces"
	taxDomain "maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// The set-aside records, the running versions and the tax file reads behind the deduction run (P0.3 part B)
// against real Postgres with FORCE RLS.
func TestSqlcSetAsideRepository_Integration(t *testing.T) {
	pool, closeFn := fiscalTestPool(t)
	defer closeFn()
	repo := NewSqlcSetAsideRepository(pool)
	plans := NewSqlcFundingPlanRepository(pool)
	dossiers := NewSqlcDossierRepository(pool)
	assets := NewSqlcTaxableAssetRepository(pool)
	accounts := NewSqlcPropertyTaxAccountRepository(pool, nil)
	tenantID, otherTenant := sharedDomain.NewID(), sharedDomain.NewID()
	ctx := tenantCtx(tenantID)
	user := sharedDomain.NewID()

	owner := seedOwner(t, pool, tenantID, "individual", "OWN-SA")
	villa := seedProperty(t, pool, tenantID, owner, "Villa Plateau")
	mandateID := seedTaxEngagement(t, pool, tenantID, villa, owner, "active")
	_, err := pool.Exec(context.Background(), `
		INSERT INTO financial.owner_accounts (id, tenant_id, created_by, updated_by, owner_id, currency)
		VALUES (gen_random_uuid(), $1::uuid, $2::uuid, $2::uuid, $3::uuid, 'XOF')`, tenantID.String(), user.String(), owner.String())
	require.NoError(t, err)

	// An active plan version running since January 2027, on the owner's tax mandate.
	from := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	plan, err := taxDomain.NewFundingPlan(tenantID, owner, mandateID, "XOF", user)
	require.NoError(t, err)
	require.NoError(t, plans.CreatePlan(ctx, plan))
	amt := int64(50_000)
	v, err := taxDomain.NewFundingPlanDraft(plan, 1, taxDomain.PlanTerms{
		Frequency: taxDomain.PlanFrequencyMonthly, AmountMethod: taxDomain.PlanMethodFixed, FixedAmount: &amt,
		CoversAllProperties: true, EffectiveFrom: from, ShortfallRule: taxDomain.PlanShortfallCarryForward,
	}, user)
	require.NoError(t, err)
	require.NoError(t, plans.CreateVersion(ctx, v))
	require.NoError(t, v.Propose(user, from.AddDate(0, 0, -10)))
	require.NoError(t, plans.UpdateVersion(ctx, v, taxDomain.PlanStatusDraft))
	_, err = v.Approve(sharedDomain.NewID(), "", from)
	require.NoError(t, err)
	require.NoError(t, plans.UpdateVersion(ctx, v, taxDomain.PlanStatusProposed))

	day := time.Date(2027, 3, 10, 12, 0, 0, 0, time.UTC)
	running, err := repo.ListRunningVersions(ctx, tenantID, owner, day)
	require.NoError(t, err)
	require.Len(t, running, 1)
	assert.Equal(t, v.ID, running[0].ID)
	before, err := repo.ListRunningVersions(ctx, tenantID, owner, from.AddDate(0, 0, -1))
	require.NoError(t, err)
	assert.Empty(t, before, "not running before its effective date")
	foreign, err := repo.ListRunningVersions(tenantCtx(otherTenant), otherTenant, owner, day)
	require.NoError(t, err)
	assert.Empty(t, foreign, "another agency sees nothing")

	mandates, err := repo.PlanMandates(ctx, tenantID, owner)
	require.NoError(t, err)
	require.Contains(t, mandates, plan.ID)
	assert.Equal(t, "XOF", mandates[plan.ID].Currency)
	require.NotNil(t, mandates[plan.ID].PropertyID)
	assert.Equal(t, villa, *mandates[plan.ID].PropertyID)

	// Records: an allocation, a missed month, and idempotency of each.
	alloc := sharedDomain.NewID()
	march := taxDomain.PeriodStartOf(day)
	rec := &taxDomain.SetAsideRecord{
		TenantID: tenantID, PlanID: plan.ID, VersionID: v.ID, OwnerID: owner, Kind: taxDomain.SetAsideKindSetAside,
		AllocationID: &alloc, PropertyID: &villa, PeriodStart: march, FiscalYear: 2027,
		TargetIncrement: 50_000, Wanted: 50_000, Amount: 30_000, Shortfall: 20_000,
		ShortfallRule: taxDomain.PlanShortfallCarryForward, Currency: "XOF",
	}
	inserted, err := repo.Insert(ctx, rec)
	require.NoError(t, err)
	assert.True(t, inserted)
	replay := *rec
	replay.ID = sharedDomain.ID{}
	inserted, err = repo.Insert(ctx, &replay)
	require.NoError(t, err)
	assert.False(t, inserted, "the same allocation is recorded once")
	got, err := repo.GetByAllocation(ctx, tenantID, alloc)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, int64(30_000), got.Amount)
	assert.Equal(t, int64(20_000), got.Shortfall)
	none, err := repo.GetByAllocation(ctx, tenantID, sharedDomain.NewID())
	require.NoError(t, err)
	assert.Nil(t, none)

	feb := march.AddDate(0, -1, 0)
	missed := &taxDomain.SetAsideRecord{
		TenantID: tenantID, PlanID: plan.ID, VersionID: v.ID, OwnerID: owner, Kind: taxDomain.SetAsideKindMissedPeriod,
		PeriodStart: feb, FiscalYear: 2027, TargetIncrement: 50_000, Wanted: 50_000, Shortfall: 50_000,
		ShortfallRule: taxDomain.PlanShortfallCarryForward, Currency: "XOF",
	}
	inserted, err = repo.Insert(ctx, missed)
	require.NoError(t, err)
	assert.True(t, inserted)
	again := *missed
	again.ID = sharedDomain.ID{}
	inserted, err = repo.Insert(ctx, &again)
	require.NoError(t, err)
	assert.False(t, inserted, "a missed month is recorded once per version")

	totals, err := repo.PeriodTotals(ctx, tenantID, plan.ID, v.ID, march, 2027)
	require.NoError(t, err)
	assert.Equal(t, taxDomain.PeriodTotals{PlanPeriodSetAside: 30_000, PlanYearSetAside: 30_000, VersionPeriodSetAside: 30_000, VersionPeriodTarget: 50_000, VersionHasPeriod: true}, totals)
	april, err := repo.PeriodTotals(ctx, tenantID, plan.ID, v.ID, march.AddDate(0, 1, 0), 2027)
	require.NoError(t, err)
	assert.False(t, april.VersionHasPeriod)
	assert.Equal(t, int64(30_000), april.PlanYearSetAside)

	prev, err := repo.PreviousPeriod(ctx, tenantID, plan.ID, march.AddDate(0, 1, 0))
	require.NoError(t, err)
	require.NotNil(t, prev)
	assert.True(t, prev.PeriodStart.Equal(march))
	assert.Equal(t, int64(20_000), prev.Shortfall)
	prev, err = repo.PreviousPeriod(ctx, tenantID, plan.ID, feb)
	require.NoError(t, err)
	assert.Nil(t, prev)

	periods, err := repo.ListPeriods(ctx, tenantID, plan.ID)
	require.NoError(t, err)
	require.Len(t, periods, 2)
	assert.True(t, periods[0].PeriodStart.Equal(march), "newest first")
	assert.Equal(t, taxDomain.PlanPeriod{VersionID: v.ID, PeriodStart: periods[0].PeriodStart, Planned: 50_000, SetAside: 30_000, Shortfall: 20_000}, periods[0])
	assert.Equal(t, int64(0), periods[1].SetAside)
	assert.Equal(t, int64(50_000), periods[1].Shortfall)

	// What the plan holds, and a release of part of it (idempotent on its ledger transaction).
	held, err := repo.ReserveHeld(ctx, tenantID, plan.ID)
	require.NoError(t, err)
	assert.Equal(t, int64(30_000), held)
	tx := sharedDomain.NewID()
	release := &taxDomain.SetAsideRecord{
		TenantID: tenantID, PlanID: plan.ID, VersionID: v.ID, OwnerID: owner, Kind: taxDomain.SetAsideKindRelease,
		PeriodStart: time.Date(2027, 12, 1, 0, 0, 0, 0, time.UTC), FiscalYear: 2027, Amount: 10_000, Currency: "XOF",
		LedgerTransactionID: &tx, Reason: string(taxDomain.ReleaseYearClose),
	}
	inserted, err = repo.Insert(ctx, release)
	require.NoError(t, err)
	assert.True(t, inserted)
	dup := *release
	dup.ID = sharedDomain.ID{}
	inserted, err = repo.Insert(ctx, &dup)
	require.NoError(t, err)
	assert.False(t, inserted)
	held, err = repo.ReserveHeld(ctx, tenantID, plan.ID)
	require.NoError(t, err)
	assert.Equal(t, int64(20_000), held)

	// A payment from the reserve (P0.4a) is excluded from what the plan holds, once per ledger transaction.
	payTx, payAlloc := sharedDomain.NewID(), sharedDomain.NewID()
	payment := &taxDomain.SetAsideRecord{
		TenantID: tenantID, PlanID: plan.ID, VersionID: v.ID, OwnerID: owner, Kind: taxDomain.SetAsideKindPayment,
		AllocationID: &payAlloc, PeriodStart: march, FiscalYear: 2027, Amount: 15_000, Currency: "XOF",
		LedgerTransactionID: &payTx, Reason: taxDomain.SetAsideKindPayment,
	}
	inserted, err = repo.Insert(ctx, payment)
	require.NoError(t, err)
	assert.True(t, inserted)
	payDup := *payment
	payDup.ID = sharedDomain.ID{}
	inserted, err = repo.Insert(ctx, &payDup)
	require.NoError(t, err)
	assert.False(t, inserted, "a payment is recorded once")
	held, err = repo.ReserveHeld(ctx, tenantID, plan.ID)
	require.NoError(t, err)
	assert.Equal(t, int64(5_000), held, "set aside 30 000, released 10 000, paid 15 000")
	periodsAfter, err := repo.ListPeriods(ctx, tenantID, plan.ID)
	require.NoError(t, err)
	assert.Len(t, periodsAfter, 2, "a payment is not a period of the plan")
	prevAfter, err := repo.PreviousPeriod(ctx, tenantID, plan.ID, march.AddDate(0, 1, 0))
	require.NoError(t, err)
	assert.Equal(t, int64(20_000), prevAfter.Shortfall, "a payment carries no gap")

	// Tax file reads: the DGI notice of the villa's file is the assessment; instalments are the obligations.
	profile, err := taxDomain.NewPropertyTaxAccount(tenantID, owner, user, "CI", nil)
	require.NoError(t, err)
	profile.TaxpayerType = taxDomain.TaxpayerType("individual")
	require.NoError(t, accounts.Create(ctx, profile))
	fy, _ := openYear(t, ctx, dossiers, assets, tenantID, 2027)
	list, _, err := dossiers.ListDossiers(ctx, tenantID, interfaces.DossierFilter{FiscalYearID: fy.ID, Limit: 20})
	require.NoError(t, err)
	require.Len(t, list, 1)

	amount, notices, err := repo.Assessed(ctx, tenantID, owner, 2027, []sharedDomain.ID{villa})
	require.NoError(t, err)
	assert.Equal(t, int64(0), amount)
	assert.Equal(t, int64(0), notices)

	issued := time.Date(2027, 2, 10, 0, 0, 0, 0, time.UTC)
	notice, err := taxDomain.NewAssessment(tenantID, list[0].ID, profile.ID, "AV-SA-1", issued, nil,
		[]taxDomain.AssessmentLine{{Component: "irf", Amount: 400_000}, {Component: "tvha", Amount: 20_000}},
		"XOF", "", "", taxDomain.AssessmentSourceManual, user)
	require.NoError(t, err)
	lines, err := taxDomain.ScheduleObligations(notice.Total(), taxDomain.InstalmentSplit{Percentages: []int{50, 50}, Dates: []string{"2027-03-15", "2027-06-15"}})
	require.NoError(t, err)
	require.NoError(t, dossiers.RecordAssessment(ctx, notice, 2027, lines))

	amount, notices, err = repo.Assessed(ctx, tenantID, owner, 2027, []sharedDomain.ID{villa})
	require.NoError(t, err)
	assert.Equal(t, int64(420_000), amount)
	assert.Equal(t, int64(1), notices)
	amount, _, err = repo.Assessed(ctx, tenantID, owner, 2027, []sharedDomain.ID{sharedDomain.NewID()})
	require.NoError(t, err)
	assert.Equal(t, int64(0), amount, "another property's notices are not counted")
	amount, _, err = repo.Assessed(ctx, tenantID, owner, 2026, []sharedDomain.ID{villa})
	require.NoError(t, err)
	assert.Equal(t, int64(0), amount, "another fiscal year")

	unpaid, err := repo.UnpaidObligations(ctx, tenantID, owner, 2027, nil)
	require.NoError(t, err)
	assert.Equal(t, int64(420_000), unpaid)
	unpaid, err = repo.UnpaidObligations(ctx, tenantID, owner, 0, nil)
	require.NoError(t, err)
	assert.Equal(t, int64(420_000), unpaid, "every year")
	dueMarch := time.Date(2027, 3, 31, 0, 0, 0, 0, time.UTC)
	unpaid, err = repo.UnpaidObligations(ctx, tenantID, owner, 0, &dueMarch)
	require.NoError(t, err)
	assert.Equal(t, int64(210_000), unpaid, "only the instalment already due")
	unpaid, err = repo.UnpaidObligations(ctx, tenantID, owner, 2026, nil)
	require.NoError(t, err)
	assert.Equal(t, int64(0), unpaid)
}
