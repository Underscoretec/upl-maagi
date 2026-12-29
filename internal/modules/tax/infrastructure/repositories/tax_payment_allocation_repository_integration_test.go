//go:build integration

package repositories

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/tax/application/interfaces"
	taxDomain "maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// Property tax redesign P0.4b: a payment to the tax authority allocated to instalments, against real Postgres with
// FORCE RLS — locked and checked at draft creation, held while planned, counted in the instalment's paid amount
// once sent (with the plan's reserve payment recorded), released on cancel, and shown on the obligations list.
func TestSqlcTaxPaymentAllocationRepository_Integration(t *testing.T) {
	pool, closeFn := fiscalTestPool(t)
	defer closeFn()
	repo := NewSqlcTaxPaymentAllocationRepository(pool)
	dossiers := NewSqlcDossierRepository(pool)
	assets := NewSqlcTaxableAssetRepository(pool)
	accounts := NewSqlcPropertyTaxAccountRepository(pool, nil)
	plans := NewSqlcFundingPlanRepository(pool)
	tenantID, otherTenant := sharedDomain.NewID(), sharedDomain.NewID()
	ctx := tenantCtx(tenantID)
	user := sharedDomain.NewID()

	owner := seedOwner(t, pool, tenantID, "individual", "OWN-PAY")
	villa := seedProperty(t, pool, tenantID, owner, "Villa Riviera")
	mandateID := seedTaxEngagement(t, pool, tenantID, villa, owner, "active")
	profile, err := taxDomain.NewPropertyTaxAccount(tenantID, owner, user, "CI", nil)
	require.NoError(t, err)
	profile.TaxpayerType = taxDomain.TaxpayerType("individual")
	require.NoError(t, accounts.Create(ctx, profile))
	fy, _ := openYear(t, ctx, dossiers, assets, tenantID, 2027)
	files, _, err := dossiers.ListDossiers(ctx, tenantID, interfaces.DossierFilter{FiscalYearID: fy.ID, Limit: 10})
	require.NoError(t, err)
	require.Len(t, files, 1)
	file := files[0]
	notice, err := taxDomain.NewAssessment(tenantID, file.ID, profile.ID, "AV-2027-PAY", time.Date(2027, 2, 1, 0, 0, 0, 0, time.UTC), nil,
		[]taxDomain.AssessmentLine{{Component: "ipf", Amount: 400_000}}, "XOF", "", "", taxDomain.AssessmentSourceManual, user)
	require.NoError(t, err)
	lines, err := taxDomain.ScheduleObligations(notice.Total(), taxDomain.InstalmentSplit{Percentages: []int{25, 25, 25, 25},
		Dates: []string{"2027-03-15", "2027-06-15", "2027-09-15", "2027-12-15"}})
	require.NoError(t, err)
	require.NoError(t, dossiers.RecordAssessment(ctx, notice, 2027, lines))
	detail, err := dossiers.GetDossier(ctx, tenantID, file.ID)
	require.NoError(t, err)
	require.Len(t, detail.Obligations, 4)
	inst1, inst2 := detail.Obligations[0].ID, detail.Obligations[1].ID

	// The owner's running plan on the mandate: the reserve payment is recorded on it.
	plan, err := taxDomain.NewFundingPlan(tenantID, owner, mandateID, "XOF", user)
	require.NoError(t, err)
	require.NoError(t, plans.CreatePlan(ctx, plan))
	amt := int64(50_000)
	from := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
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

	disb1, disb3 := sharedDomain.NewID(), sharedDomain.NewID()
	locked, err := repo.LockInstallmentsForAllocation(ctx, tenantID, []sharedDomain.ID{inst2, inst1})
	require.NoError(t, err)
	require.Len(t, locked, 2)
	assert.True(t, locked[0].ID.String() < locked[1].ID.String(), "locked in id order")
	for _, l := range locked {
		assert.Equal(t, owner, l.OwnerID)
		assert.Equal(t, int64(100_000), l.Amount)
		assert.Equal(t, "XOF", l.Currency)
		assert.Equal(t, 2027, l.FiscalYear)
		require.NotNil(t, l.PropertyID)
		assert.Equal(t, villa, *l.PropertyID)
	}
	planID, versionID, err := repo.FindPlanForAsset(ctx, tenantID, owner, detail.Dossier.TaxableAssetID)
	require.NoError(t, err)
	require.NotNil(t, planID, "the plan covering the asset is found")
	assert.Equal(t, plan.ID, *planID)
	assert.Equal(t, v.ID, *versionID)
	none, _, err := repo.FindPlanForAsset(ctx, tenantID, sharedDomain.NewID(), detail.Dossier.TaxableAssetID)
	require.NoError(t, err)
	assert.Nil(t, none)

	alloc := func(disb, inst sharedDomain.ID, amount int64) *taxDomain.TaxPaymentAllocation {
		return &taxDomain.TaxPaymentAllocation{ID: taxDomain.TaxPaymentAllocationID(tenantID, disb, inst), TenantID: tenantID,
			DisbursementID: disb, DossierID: file.ID, InstallmentID: inst, OwnerID: owner, TaxableAssetID: detail.Dossier.TaxableAssetID,
			PropertyID: &villa, PlanID: planID, PlanVersionID: versionID, Amount: amount, FromReserve: amount, Currency: "XOF",
			Status: taxDomain.AllocationPlanned, CreatedBy: user}
	}
	// Draft 1 holds 60 000 of instalment 1; saving it again inserts nothing.
	a1 := alloc(disb1, inst1, 60_000)
	require.NoError(t, repo.Insert(ctx, []*taxDomain.TaxPaymentAllocation{a1}))
	require.NoError(t, repo.Insert(ctx, []*taxDomain.TaxPaymentAllocation{a1}))
	planned, err := repo.PlannedForInstallments(ctx, tenantID, []sharedDomain.ID{inst1, inst2})
	require.NoError(t, err)
	assert.Equal(t, int64(60_000), planned[inst1])
	assert.Zero(t, planned[inst2])

	held, err := repo.PlannedFromReserve(ctx, tenantID, nil, []sharedDomain.ID{owner})
	require.NoError(t, err)
	assert.Equal(t, int64(60_000), held[owner])
	held, err = repo.PlannedFromReserve(ctx, tenantID, &disb1, []sharedDomain.ID{owner})
	require.NoError(t, err)
	assert.Zero(t, held[owner], "a payment's own allocations are excluded")

	// The Pay tax list: payable instalments of every year, with what open drafts hold.
	rows, total, err := dossiers.ListObligations(ctx, tenantID, interfaces.ObligationFilter{Payable: true, OwnerID: &owner, Limit: 20})
	require.NoError(t, err)
	assert.Equal(t, int64(4), total)
	assert.Equal(t, inst1, rows[0].ID)
	assert.Equal(t, int64(60_000), rows[0].Allocated)
	assert.Equal(t, 2027, rows[0].FiscalYear)
	assert.Empty(t, rows[0].AccountingPost)

	// Sent: instalment 1 partial at 60 000; marking it sent again changes nothing.
	ledger := sharedDomain.NewID()
	changed, err := repo.MarkSent(ctx, tenantID, a1.ID, &ledger, time.Date(2027, 3, 10, 9, 0, 0, 0, time.UTC))
	require.NoError(t, err)
	assert.True(t, changed)
	changed, err = repo.MarkSent(ctx, tenantID, a1.ID, &ledger, time.Now())
	require.NoError(t, err)
	assert.False(t, changed, "a replay")
	require.NoError(t, repo.RecomputeInstallmentPaid(ctx, tenantID, inst1))
	require.NoError(t, repo.RecomputeInstallmentPaid(ctx, tenantID, inst1))
	detail, err = dossiers.GetDossier(ctx, tenantID, file.ID)
	require.NoError(t, err)
	assert.Equal(t, int64(60_000), detail.Obligations[0].Paid, "counted once")
	assert.Equal(t, "partial", detail.Obligations[0].Status)
	assert.Zero(t, detail.Obligations[0].Allocated, "sent allocations are paid, not held")
	sentList, err := repo.ListByDisbursement(ctx, tenantID, disb1, taxDomain.AllocationSent)
	require.NoError(t, err)
	require.Len(t, sentList, 1)
	require.NotNil(t, sentList[0].LedgerTransactionID)
	assert.Equal(t, ledger, *sentList[0].LedgerTransactionID)

	// Draft 3 on instalment 2, cancelled: released, nothing held, nothing paid.
	require.NoError(t, repo.Insert(ctx, []*taxDomain.TaxPaymentAllocation{alloc(disb3, inst2, 100_000)}))
	n, err := repo.ReleaseByDisbursement(ctx, tenantID, disb3, time.Now())
	require.NoError(t, err)
	assert.Equal(t, int64(1), n)
	planned, err = repo.PlannedForInstallments(ctx, tenantID, []sharedDomain.ID{inst2})
	require.NoError(t, err)
	assert.Zero(t, planned[inst2])
	require.NoError(t, repo.RecomputeInstallmentPaid(ctx, tenantID, inst2))

	views, err := repo.ListViews(ctx, tenantID, interfaces.TaxPaymentAllocationViewFilter{DossierID: &file.ID})
	require.NoError(t, err)
	require.Len(t, views, 2)
	statuses := map[sharedDomain.ID]string{}
	for _, v := range views {
		statuses[v.DisbursementID] = v.Status
		assert.Equal(t, "Villa Riviera", v.AssetLabel)
		assert.Equal(t, 2027, v.FiscalYear)
		assert.Equal(t, "missing", v.ReceiptStatus)
		assert.NotEmpty(t, v.OwnerName)
	}
	assert.Equal(t, "sent", statuses[disb1])
	assert.Equal(t, "released", statuses[disb3])
	byDisb, err := repo.ListViews(ctx, tenantID, interfaces.TaxPaymentAllocationViewFilter{DisbursementIDs: []sharedDomain.ID{disb1}})
	require.NoError(t, err)
	require.Len(t, byDisb, 1)
	assert.Equal(t, int64(60_000), byDisb[0].FromReserve)

	// Another agency sees nothing and cannot lock the instalment.
	otherCtx := tenantCtx(otherTenant)
	foreign, err := repo.ListViews(otherCtx, otherTenant, interfaces.TaxPaymentAllocationViewFilter{DossierID: &file.ID})
	require.NoError(t, err)
	assert.Empty(t, foreign)
	foreignLock, err := repo.LockInstallmentsForAllocation(otherCtx, otherTenant, []sharedDomain.ID{inst2})
	require.NoError(t, err)
	assert.Empty(t, foreignLock)
}
