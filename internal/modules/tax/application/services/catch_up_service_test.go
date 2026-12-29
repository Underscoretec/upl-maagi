package services

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/tax/application/interfaces"
	"maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"
)

type fakeCatchUpRepo struct {
	dues     map[sharedDomain.ID][]domain.CatchUpDue
	arrears  map[sharedDomain.ID]interfaces.DossierArrears
	totals   map[sharedDomain.ID]interfaces.DossierCatchUpTotals
	files    map[sharedDomain.ID][]sharedDomain.ID // by profile
	latest   map[interfaces.AssetKey]sharedDomain.ID
	owners   map[sharedDomain.ID]sharedDomain.ID // profile -> owner
	plans    []domain.ArrearsPlan
	ownerDos []sharedDomain.ID
}

func (f *fakeCatchUpRepo) DueDates(_ context.Context, _ sharedDomain.ID, ids []sharedDomain.ID) (map[sharedDomain.ID][]domain.CatchUpDue, error) {
	out := map[sharedDomain.ID][]domain.CatchUpDue{}
	for _, id := range ids {
		out[id] = f.dues[id]
	}
	return out, nil
}
func (f *fakeCatchUpRepo) Arrears(_ context.Context, _ sharedDomain.ID, ids []sharedDomain.ID) (map[sharedDomain.ID]interfaces.DossierArrears, error) {
	out := map[sharedDomain.ID]interfaces.DossierArrears{}
	for _, id := range ids {
		if a, ok := f.arrears[id]; ok {
			out[id] = a
		}
	}
	return out, nil
}
func (f *fakeCatchUpRepo) Totals(_ context.Context, _ sharedDomain.ID, ids []sharedDomain.ID) (map[sharedDomain.ID]interfaces.DossierCatchUpTotals, error) {
	out := map[sharedDomain.ID]interfaces.DossierCatchUpTotals{}
	for _, id := range ids {
		if t, ok := f.totals[id]; ok {
			out[id] = t
		}
	}
	return out, nil
}
func (f *fakeCatchUpRepo) LatestForAssets(context.Context, sharedDomain.ID, []sharedDomain.ID, int) (map[interfaces.AssetKey]sharedDomain.ID, error) {
	return f.latest, nil
}
func (f *fakeCatchUpRepo) ProfileDossiers(_ context.Context, _ sharedDomain.ID, _ int, ps []sharedDomain.ID) (map[sharedDomain.ID][]sharedDomain.ID, error) {
	out := map[sharedDomain.ID][]sharedDomain.ID{}
	for _, p := range ps {
		out[p] = f.files[p]
	}
	return out, nil
}
func (f *fakeCatchUpRepo) ProfileOwner(_ context.Context, _, p sharedDomain.ID) (*sharedDomain.ID, error) {
	if o, ok := f.owners[p]; ok {
		return &o, nil
	}
	return nil, nil
}
func (f *fakeCatchUpRepo) OwnerYearDossiers(context.Context, sharedDomain.ID, sharedDomain.ID, int, []sharedDomain.ID) ([]sharedDomain.ID, error) {
	return f.ownerDos, nil
}
func (f *fakeCatchUpRepo) InsertPlan(_ context.Context, p *domain.ArrearsPlan) error {
	f.plans = append(f.plans, *p)
	return nil
}
func (f *fakeCatchUpRepo) GetPlan(_ context.Context, _, id sharedDomain.ID) (*domain.ArrearsPlan, error) {
	for _, p := range f.plans {
		if p.ID == id {
			cp := p
			return &cp, nil
		}
	}
	return nil, nil
}
func (f *fakeCatchUpRepo) ListPlans(_ context.Context, _ sharedDomain.ID, profile, _ *sharedDomain.ID) ([]domain.ArrearsPlan, error) {
	var out []domain.ArrearsPlan
	for _, p := range f.plans {
		if profile == nil || p.TaxpayerProfileID == *profile {
			out = append(out, p)
		}
	}
	return out, nil
}
func (f *fakeCatchUpRepo) UpdatePlan(_ context.Context, p *domain.ArrearsPlan) error {
	for i := range f.plans {
		if f.plans[i].ID == p.ID {
			f.plans[i] = *p
		}
	}
	return nil
}

func dt(y, m, d int) time.Time { return time.Date(y, time.Month(m), d, 0, 0, 0, 0, time.UTC) }

// A taxpayer with two assets: villa (behind, with arrears) and land (on schedule).
func catchUpFixture() (*CatchUpService, *fakeCatchUpRepo, sharedDomain.ID, sharedDomain.ID, sharedDomain.ID, sharedDomain.ID) {
	profile, owner := sharedDomain.NewID(), sharedDomain.NewID()
	villa, land := sharedDomain.NewID(), sharedDomain.NewID()
	repo := &fakeCatchUpRepo{
		dues: map[sharedDomain.ID][]domain.CatchUpDue{
			villa: {{Date: dt(2026, 3, 15), Outstanding: 75_000}, {Date: dt(2026, 6, 15), Outstanding: 75_000}, {Date: dt(2026, 9, 15), Outstanding: 75_000}, {Date: dt(2026, 12, 15), Outstanding: 75_000}},
			land:  {{Date: dt(2026, 9, 15), Outstanding: 10_000}, {Date: dt(2026, 12, 15), Outstanding: 10_000}},
		},
		arrears: map[sharedDomain.ID]interfaces.DossierArrears{
			villa: {DossierID: villa, ProfileID: &profile, OwnerID: owner, Arrears: 120_000},
			land:  {DossierID: land, ProfileID: &profile, OwnerID: owner, Arrears: 0},
		},
		totals: map[sharedDomain.ID]interfaces.DossierCatchUpTotals{
			villa: {FiscalYear: 2026, Remaining: 300_000}, land: {FiscalYear: 2026, Remaining: 20_000},
		},
		files:  map[sharedDomain.ID][]sharedDomain.ID{profile: {villa, land}},
		owners: map[sharedDomain.ID]sharedDomain.ID{profile: owner},
	}
	svc := NewCatchUpService(repo, func(context.Context, sharedDomain.ID) string { return "CI" })
	svc.now = func() time.Time { return dt(2026, 7, 1) }
	return svc, repo, profile, owner, villa, land
}

func TestCatchUpService_SchedulesWithAndWithoutAPlan(t *testing.T) {
	ctx := context.Background()
	svc, _, profile, _, villa, land := catchUpFixture()
	tenant, user := sharedDomain.NewID(), sharedDomain.NewID()

	res, err := svc.ForDossiers(ctx, tenant, []sharedDomain.ID{villa, land})
	require.NoError(t, err)
	v := res[villa]
	assert.Equal(t, int64(120_000), v.Arrears)
	assert.Equal(t, int64(420_000), v.Schedule.Owed, "300 000 still owed this year + 120 000 arrears")
	require.Len(t, v.Schedule.Coming, 2)
	assert.Equal(t, int64(210_000), v.Schedule.Coming[0].CatchUp)
	assert.True(t, v.Schedule.Behind)
	assert.False(t, res[land].Schedule.Behind, "on schedule")

	// A plan agreed with the tax office takes the arrears out of the spread.
	agreed := dt(2026, 6, 1)
	plan, err := svc.CreatePlan(ctx, tenant, ArrearsPlanRequest{TaxpayerProfileID: profile, Reference: "RECETTE-908/2026", AgreedOn: &agreed,
		Dates: []ArrearsPlanDateInput{{DueDate: dt(2026, 8, 31), Amount: 60_000}, {DueDate: dt(2026, 11, 30), Amount: 60_000}}}, user)
	require.NoError(t, err)
	assert.Equal(t, int64(120_000), plan.Total)
	assert.Equal(t, int64(120_000), plan.Progress.Covered)
	res, err = svc.ForDossiers(ctx, tenant, []sharedDomain.ID{villa})
	require.NoError(t, err)
	v = res[villa]
	assert.Equal(t, int64(120_000), v.ArrearsCovered)
	assert.Equal(t, int64(300_000), v.Schedule.Owed, "the plan's arrears follow its own dates")
	assert.Equal(t, int64(150_000), v.Schedule.Coming[0].CatchUp)

	// Cancelled by the tax office: the arrears come back into the catch-up.
	_, err = svc.UpdatePlan(ctx, tenant, plan.ID, UpdatePlanRequest{Action: "cancel"})
	require.NoError(t, err)
	_, err = svc.UpdatePlan(ctx, tenant, plan.ID, UpdatePlanRequest{Action: "cancel"})
	assert.ErrorContains(t, err, domain.ErrCodeArrearsPlanState)
	res, err = svc.ForDossiers(ctx, tenant, []sharedDomain.ID{villa})
	require.NoError(t, err)
	assert.Equal(t, int64(420_000), res[villa].Schedule.Owed)

	// A plan needs its date of agreement and an amount per date.
	_, err = svc.CreatePlan(ctx, tenant, ArrearsPlanRequest{TaxpayerProfileID: profile, AgreedOn: &agreed,
		Dates: []ArrearsPlanDateInput{{DueDate: dt(2026, 8, 31), Amount: 1}, {DueDate: dt(2026, 8, 31), Amount: 2}}}, user)
	assert.ErrorContains(t, err, domain.ErrCodeArrearsPlanInvalid, "one amount per date")
	future := dt(2027, 1, 1)
	_, err = svc.CreatePlan(ctx, tenant, ArrearsPlanRequest{TaxpayerProfileID: profile, AgreedOn: &future,
		Dates: []ArrearsPlanDateInput{{DueDate: dt(2027, 2, 1), Amount: 1}}}, user)
	assert.ErrorContains(t, err, domain.ErrCodeArrearsPlanInvalid)
}

func TestCatchUpService_PrefillSharesTheNextCatchUpOldestFirst(t *testing.T) {
	ctx := context.Background()
	svc, repo, _, owner, villa, land := catchUpFixture()
	villaAsset, landAsset := sharedDomain.NewID(), sharedDomain.NewID()
	past := sharedDomain.NewID() // the villa's 2024 tax file, owing arrears
	repo.latest = map[interfaces.AssetKey]sharedDomain.ID{{OwnerID: owner, AssetID: villaAsset}: villa, {OwnerID: owner, AssetID: landAsset}: land}
	rows := []PayableInstalment{
		{InstalmentID: sharedDomain.NewID(), DossierID: villa, OwnerID: owner, AssetID: villaAsset, DueDate: dt(2026, 9, 15), Payable: 75_000},
		{InstalmentID: sharedDomain.NewID(), DossierID: past, OwnerID: owner, AssetID: villaAsset, DueDate: dt(2024, 6, 15), Payable: 120_000},
		{InstalmentID: sharedDomain.NewID(), DossierID: villa, OwnerID: owner, AssetID: villaAsset, DueDate: dt(2026, 3, 15), Payable: 75_000},
		{InstalmentID: sharedDomain.NewID(), DossierID: land, OwnerID: owner, AssetID: landAsset, DueDate: dt(2026, 9, 15), Payable: 10_000},
	}
	got, err := svc.Prefill(ctx, sharedDomain.NewID(), rows)
	require.NoError(t, err)
	// The villa's next catch-up is 210 000: the 2024 arrears first, then the missed March instalment, then September.
	assert.Equal(t, int64(120_000), got[rows[1].InstalmentID])
	assert.Equal(t, int64(75_000), got[rows[2].InstalmentID])
	assert.Equal(t, int64(15_000), got[rows[0].InstalmentID])
	_, ok := got[rows[3].InstalmentID]
	assert.False(t, ok, "the land is on schedule: Pay tax keeps its usual pre-fill")
}

func TestCatchUpService_SetAsideFundsArrearsOutsidePlansAndPlanDatesOfTheYear(t *testing.T) {
	ctx := context.Background()
	svc, repo, profile, owner, villa, land := catchUpFixture()
	repo.ownerDos = []sharedDomain.ID{villa, land}
	amount, err := svc.SetAsideArrearsForOwner(ctx, sharedDomain.NewID(), owner, 2026, []sharedDomain.ID{sharedDomain.NewID()})
	require.NoError(t, err)
	assert.Equal(t, int64(120_000), amount, "all the arrears, no plan")

	// A plan over two years: only its 2026 dates are funded this year.
	repo.plans = []domain.ArrearsPlan{{ID: sharedDomain.NewID(), TaxpayerProfileID: profile, Status: domain.ArrearsPlanActive, Total: 120_000,
		AgreedOn: dt(2026, 6, 1), Dates: []domain.ArrearsPlanDate{{DueDate: dt(2026, 11, 30), Amount: 40_000}, {DueDate: dt(2027, 3, 31), Amount: 80_000}}}}
	amount, err = svc.SetAsideArrearsForOwner(ctx, sharedDomain.NewID(), owner, 2026, []sharedDomain.ID{sharedDomain.NewID()})
	require.NoError(t, err)
	assert.Equal(t, int64(40_000), amount)
}
