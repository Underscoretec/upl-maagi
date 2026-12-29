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

// fakeSetAsides is an in-memory SetAsideRepository that computes totals the way the SQL does.
type fakeSetAsides struct {
	versions   []*domain.FundingPlanVersion
	mandates   map[sharedDomain.ID]interfaces.PlanMandateInfo
	records    []*domain.SetAsideRecord
	assessed   int64
	notices    int64
	unpaid     int64
	unpaidArgs []unpaidArgs
}

type unpaidArgs struct {
	year  int
	dueOn *time.Time
}

func (f *fakeSetAsides) ListRunningVersions(context.Context, sharedDomain.ID, sharedDomain.ID, time.Time) ([]*domain.FundingPlanVersion, error) {
	return f.versions, nil
}
func (f *fakeSetAsides) PlanMandates(context.Context, sharedDomain.ID, sharedDomain.ID) (map[sharedDomain.ID]interfaces.PlanMandateInfo, error) {
	return f.mandates, nil
}
func (f *fakeSetAsides) GetByAllocation(_ context.Context, _, alloc sharedDomain.ID) (*domain.SetAsideRecord, error) {
	for _, r := range f.records {
		if r.AllocationID != nil && *r.AllocationID == alloc {
			return r, nil
		}
	}
	return nil, nil
}
func (f *fakeSetAsides) Insert(_ context.Context, rec *domain.SetAsideRecord) (bool, error) {
	for _, r := range f.records {
		if rec.AllocationID != nil && r.AllocationID != nil && *r.AllocationID == *rec.AllocationID {
			return false, nil
		}
		if rec.Kind == domain.SetAsideKindMissedPeriod && r.Kind == rec.Kind && r.VersionID == rec.VersionID && r.PeriodStart.Equal(rec.PeriodStart) {
			return false, nil
		}
		if (rec.Kind == domain.SetAsideKindRelease || rec.Kind == domain.SetAsideKindPayment) && r.Kind == rec.Kind && r.LedgerTransactionID != nil && rec.LedgerTransactionID != nil && *r.LedgerTransactionID == *rec.LedgerTransactionID {
			return false, nil
		}
	}
	cp := *rec
	cp.CreatedAt = time.Now()
	f.records = append(f.records, &cp)
	return true, nil
}
func (f *fakeSetAsides) PeriodTotals(_ context.Context, _, planID, versionID sharedDomain.ID, period time.Time, year int) (domain.PeriodTotals, error) {
	var t domain.PeriodTotals
	for _, r := range f.records {
		if r.PlanID != planID {
			continue
		}
		if r.Kind == domain.SetAsideKindSetAside && r.PeriodStart.Equal(period) {
			t.PlanPeriodSetAside += r.Amount
			if r.VersionID == versionID {
				t.VersionPeriodSetAside += r.Amount
			}
		}
		if r.Kind == domain.SetAsideKindSetAside && r.FiscalYear == year {
			t.PlanYearSetAside += r.Amount
		}
		if (r.Kind == domain.SetAsideKindSetAside || r.Kind == domain.SetAsideKindMissedPeriod) && r.PeriodStart.Equal(period) && r.VersionID == versionID {
			t.VersionPeriodTarget += r.TargetIncrement + r.CarriedIn
			t.VersionHasPeriod = true
		}
	}
	return t, nil
}
func (f *fakeSetAsides) PreviousPeriod(_ context.Context, _, planID sharedDomain.ID, before time.Time) (*domain.PreviousPeriod, error) {
	var out *domain.PreviousPeriod
	for _, r := range f.records {
		if r.PlanID != planID || r.Kind == domain.SetAsideKindRelease || r.Kind == domain.SetAsideKindPayment || !r.PeriodStart.Before(before) {
			continue
		}
		if out == nil || !r.PeriodStart.Before(out.PeriodStart) {
			out = &domain.PreviousPeriod{PeriodStart: r.PeriodStart, Shortfall: r.Shortfall}
		}
	}
	return out, nil
}
func (f *fakeSetAsides) ReserveHeld(_ context.Context, _, planID sharedDomain.ID) (int64, error) {
	var held int64
	for _, r := range f.records {
		if r.PlanID != planID {
			continue
		}
		switch r.Kind {
		case domain.SetAsideKindSetAside:
			held += r.Amount
		case domain.SetAsideKindRelease, domain.SetAsideKindPayment:
			held -= r.Amount
		}
	}
	return held, nil
}
func (f *fakeSetAsides) ListPeriods(context.Context, sharedDomain.ID, sharedDomain.ID) ([]domain.PlanPeriod, error) {
	return nil, nil
}
func (f *fakeSetAsides) UnpaidObligations(_ context.Context, _, _ sharedDomain.ID, year int, dueOn *time.Time) (int64, error) {
	f.unpaidArgs = append(f.unpaidArgs, unpaidArgs{year, dueOn})
	return f.unpaid, nil
}
func (f *fakeSetAsides) Assessed(context.Context, sharedDomain.ID, sharedDomain.ID, int, []sharedDomain.ID) (int64, int64, error) {
	return f.assessed, f.notices, nil
}

type setAsideFixture struct {
	svc      *TaxSetAsideService
	repo     *fakeSetAsides
	tenant   sharedDomain.ID
	owner    sharedDomain.ID
	property sharedDomain.ID
	version  *domain.FundingPlanVersion
}

func newSetAsideFixture(method domain.PlanAmountMethod, mut func(*domain.FundingPlanVersion)) *setAsideFixture {
	f := &setAsideFixture{tenant: sharedDomain.NewID(), owner: sharedDomain.NewID(), property: sharedDomain.NewID()}
	fixed := int64(50_000)
	f.version = &domain.FundingPlanVersion{ID: sharedDomain.NewID(), PlanID: sharedDomain.NewID(), VersionNumber: 2, Status: domain.PlanStatusActive}
	f.version.PlanTerms = domain.PlanTerms{
		Frequency: domain.PlanFrequencyMonthly, AmountMethod: method, FixedAmount: &fixed, CoversAllProperties: true,
		EffectiveFrom: time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC), ShortfallRule: domain.PlanShortfallCarryForward,
	}
	if mut != nil {
		mut(f.version)
	}
	f.repo = &fakeSetAsides{
		versions: []*domain.FundingPlanVersion{f.version},
		mandates: map[sharedDomain.ID]interfaces.PlanMandateInfo{f.version.PlanID: {Currency: "XOF", PropertyID: &f.property}},
	}
	f.svc = NewTaxSetAsideService(f.repo)
	return f
}

func (f *setAsideFixture) request(alloc sharedDomain.ID, share int64, at time.Time) SetAsideRequest {
	return SetAsideRequest{TenantID: f.tenant, OwnerID: f.owner, AllocationID: alloc, PropertyID: &f.property, Currency: "XOF",
		RentCollected: share + 40_000, OwnerShare: share, OccurredAt: at}
}

func (f *setAsideFixture) run(t *testing.T, req SetAsideRequest) *SetAsideDecision {
	t.Helper()
	d, err := f.svc.Decide(context.Background(), req)
	require.NoError(t, err)
	if d != nil {
		require.NoError(t, f.svc.Record(context.Background(), d, nil))
	}
	return d
}

func TestDecide_NoApprovedPlanNoDeduction(t *testing.T) {
	f := newSetAsideFixture(domain.PlanMethodFixed, nil)
	f.repo.versions = nil
	d, err := f.svc.Decide(context.Background(), f.request(sharedDomain.NewID(), 360_000, time.Date(2027, 3, 10, 0, 0, 0, 0, time.UTC)))
	require.NoError(t, err)
	assert.Nil(t, d)
}

func TestDecide_OnlyMonthlyPlansDeductFromRent(t *testing.T) {
	for _, freq := range []domain.PlanFrequency{domain.PlanFrequencyQuarterly, domain.PlanFrequencyPerInstallment, domain.PlanFrequencyAnnual, domain.PlanFrequencyNone} {
		f := newSetAsideFixture(domain.PlanMethodFixed, func(v *domain.FundingPlanVersion) { v.Frequency = freq })
		d, err := f.svc.Decide(context.Background(), f.request(sharedDomain.NewID(), 360_000, time.Date(2027, 3, 10, 0, 0, 0, 0, time.UTC)))
		require.NoError(t, err)
		assert.Nil(t, d, string(freq))
	}
}

func TestDecide_PropertyAndCurrencyMustMatch(t *testing.T) {
	f := newSetAsideFixture(domain.PlanMethodFixed, nil)
	at := time.Date(2027, 3, 10, 0, 0, 0, 0, time.UTC)
	other := sharedDomain.NewID()
	req := f.request(sharedDomain.NewID(), 360_000, at)
	req.PropertyID = &other
	d, err := f.svc.Decide(context.Background(), req)
	require.NoError(t, err)
	assert.Nil(t, d, "a property outside the mandate is not covered")

	req = f.request(sharedDomain.NewID(), 360_000, at)
	req.Currency = "EUR"
	d, err = f.svc.Decide(context.Background(), req)
	require.NoError(t, err)
	assert.Nil(t, d, "another currency is not deducted")
}

func TestDecide_FixedOncePerMonthAndIdempotentPerAllocation(t *testing.T) {
	f := newSetAsideFixture(domain.PlanMethodFixed, func(v *domain.FundingPlanVersion) {
		v.EffectiveFrom = time.Date(2027, 3, 1, 0, 0, 0, 0, time.UTC)
	})
	at := time.Date(2027, 3, 10, 0, 0, 0, 0, time.UTC)
	first := sharedDomain.NewID()

	d := f.run(t, f.request(first, 360_000, at))
	require.NotNil(t, d)
	assert.Equal(t, int64(50_000), d.Amount)
	assert.Equal(t, 2, d.VersionNumber)

	// The same allocation again is a replay: same amount, nothing more recorded.
	again, err := f.svc.Decide(context.Background(), f.request(first, 360_000, at))
	require.NoError(t, err)
	assert.True(t, again.Replayed)
	assert.Equal(t, int64(50_000), again.Amount)
	require.NoError(t, f.svc.Record(context.Background(), again, nil))
	assert.Len(t, f.repo.records, 1)

	// A second allocation of the month sets nothing more aside.
	second := f.run(t, f.request(sharedDomain.NewID(), 360_000, at.AddDate(0, 0, 5)))
	require.NotNil(t, second)
	assert.Equal(t, int64(0), second.Amount)
}

func TestDecide_ShortfallIsRecordedAndCarriedForward(t *testing.T) {
	f := newSetAsideFixture(domain.PlanMethodFixed, func(v *domain.FundingPlanVersion) {
		v.EffectiveFrom = time.Date(2027, 3, 1, 0, 0, 0, 0, time.UTC) // carry_forward
	})
	march := time.Date(2027, 3, 10, 0, 0, 0, 0, time.UTC)
	d := f.run(t, f.request(sharedDomain.NewID(), 30_000, march))
	assert.Equal(t, int64(30_000), d.Amount)
	assert.Equal(t, int64(20_000), d.Outcome.Shortfall)

	var march0 *domain.SetAsideRecord
	for _, r := range f.repo.records {
		march0 = r
	}
	assert.Equal(t, int64(20_000), march0.Shortfall, "the gap is recorded on the version's period")

	// April takes the March gap on top of its own amount.
	d = f.run(t, f.request(sharedDomain.NewID(), 360_000, march.AddDate(0, 1, 0)))
	assert.Equal(t, int64(20_000), d.Outcome.CarriedIn)
	assert.Equal(t, int64(70_000), d.Amount)
}

func TestDecide_MissedMonthsAreRecordedWithTheNextAllocation(t *testing.T) {
	f := newSetAsideFixture(domain.PlanMethodFixed, nil)
	f.run(t, f.request(sharedDomain.NewID(), 360_000, time.Date(2027, 1, 10, 0, 0, 0, 0, time.UTC)))
	d := f.run(t, f.request(sharedDomain.NewID(), 360_000, time.Date(2027, 4, 10, 0, 0, 0, 0, time.UTC)))
	require.Len(t, d.Outcome.Missed, 2, "February and March")
	var missed int
	for _, r := range f.repo.records {
		if r.Kind == domain.SetAsideKindMissedPeriod {
			missed++
		}
	}
	assert.Equal(t, 2, missed)
	assert.Equal(t, int64(150_000), d.Amount, "April plus the two missed months carried forward")
}

func TestDecide_SpreadAssessmentUsesTheYearsNotices(t *testing.T) {
	f := newSetAsideFixture(domain.PlanMethodSpreadAssessment, func(v *domain.FundingPlanVersion) { v.FixedAmount = nil })
	at := time.Date(2027, 1, 10, 0, 0, 0, 0, time.UTC)

	d, err := f.svc.Decide(context.Background(), f.request(sharedDomain.NewID(), 360_000, at))
	require.NoError(t, err)
	assert.Nil(t, d, "no assessment recorded yet: nothing to spread")

	f.repo.assessed, f.repo.notices = 1_200_000, 1
	d = f.run(t, f.request(sharedDomain.NewID(), 360_000, at))
	require.NotNil(t, d)
	assert.Equal(t, int64(100_000), d.Amount)
}

func TestDecide_SpreadEstimateStaysInertWithoutAnAssessment(t *testing.T) {
	f := newSetAsideFixture(domain.PlanMethodSpreadEstimate, func(v *domain.FundingPlanVersion) { v.FixedAmount = nil })
	d, err := f.svc.Decide(context.Background(), f.request(sharedDomain.NewID(), 360_000, time.Date(2027, 1, 10, 0, 0, 0, 0, time.UTC)))
	require.NoError(t, err)
	assert.Nil(t, d)
}

// --- year close and termination ---------------------------------------------------------------------

type fakeReleaser struct {
	calls []ReserveRelease
}

func (f *fakeReleaser) ReleaseTaxReserve(_ context.Context, r ReserveRelease) (*ReserveReleaseResult, error) {
	for _, c := range f.calls {
		if c.TransactionID == r.TransactionID {
			return &ReserveReleaseResult{Replayed: true}, nil
		}
	}
	f.calls = append(f.calls, r)
	return &ReserveReleaseResult{Released: r.Amount}, nil
}

func releaseFixture(t *testing.T, handling domain.PlanTerminationHandling) (*planFixture, *fakeSetAsides, *fakeReleaser, *domain.FundingPlanVersion) {
	t.Helper()
	f := newPlanFixture()
	repo := &fakeSetAsides{}
	rel := &fakeReleaser{}
	f.svc.WithReserve(repo, rel)

	req := monthlyFixed("2027-01-01")
	req.MandateID = f.mandate
	req.TerminationHandling = handling
	plan, err := f.svc.CreateVersion(context.Background(), f.tenant, f.agency, req)
	require.NoError(t, err)
	vid := plan.Versions[0].ID
	_, err = f.svc.AgencyTransition(context.Background(), f.tenant, f.agency, vid, PlanActionPropose, "")
	require.NoError(t, err)
	_, err = f.svc.OwnerDecide(context.Background(), f.tenant, vid, PlanActionApprove, f.owners())
	require.NoError(t, err)
	v := f.repo.versions[vid]
	require.Equal(t, domain.PlanStatusActive, v.Status)
	// The plan has set 300000 aside.
	repo.records = append(repo.records, &domain.SetAsideRecord{PlanID: v.PlanID, VersionID: v.ID, Kind: domain.SetAsideKindSetAside, Amount: 300_000})
	return f, repo, rel, v
}

func TestReleaseReserve_YearCloseHoldsBackUnpaidObligations(t *testing.T) {
	f, repo, rel, v := releaseFixture(t, domain.PlanTerminationReleaseToOwner)
	repo.unpaid = 120_000

	resp, err := f.svc.ReleaseReserve(context.Background(), f.tenant, f.agency, v.ID, 2027)
	require.NoError(t, err)
	require.NotNil(t, resp.ReserveRelease)
	assert.Equal(t, int64(180_000), resp.ReserveRelease.Released)
	assert.Equal(t, int64(120_000), resp.ReserveRelease.HeldBack)
	require.Len(t, rel.calls, 1)
	assert.Equal(t, int64(180_000), rel.calls[0].Amount)
	assert.Equal(t, 2027, repo.unpaidArgs[0].year)
	assert.Nil(t, repo.unpaidArgs[0].dueOn)

	// Closing the same year again changes nothing.
	again, err := f.svc.ReleaseReserve(context.Background(), f.tenant, f.agency, v.ID, 2027)
	require.NoError(t, err)
	assert.Equal(t, int64(0), again.ReserveRelease.Released, "nothing more than the held-back obligations is left")
	assert.Len(t, rel.calls, 1)
	held, _ := repo.ReserveHeld(context.Background(), f.tenant, v.PlanID)
	assert.Equal(t, int64(120_000), held, "what the plan holds after the release")
}

func TestReleaseReserve_NeedsAFiscalYearAndAVersionThatRan(t *testing.T) {
	f, _, _, v := releaseFixture(t, domain.PlanTerminationReleaseToOwner)
	_, err := f.svc.ReleaseReserve(context.Background(), f.tenant, f.agency, v.ID, 0)
	wantFiscal(t, err, domain.ErrCodePlanInvalidPeriod)

	draft := newPlanFixture()
	draft.svc.WithReserve(&fakeSetAsides{}, &fakeReleaser{})
	req := monthlyFixed("2027-01-01")
	req.MandateID = draft.mandate
	plan, err := draft.svc.CreateVersion(context.Background(), draft.tenant, draft.agency, req)
	require.NoError(t, err)
	_, err = draft.svc.ReleaseReserve(context.Background(), draft.tenant, draft.agency, plan.Versions[0].ID, 2027)
	wantFiscal(t, err, domain.ErrCodePlanNotRunning)
}

func wantFiscal(t *testing.T, err error, code string) {
	t.Helper()
	fe, ok := err.(*domain.FiscalError)
	require.True(t, ok, "got %v", err)
	assert.Equal(t, code, fe.Code)
}

func TestTerminate_ReleaseToOwnerGivesTheWholeReserveBack(t *testing.T) {
	f, repo, rel, v := releaseFixture(t, domain.PlanTerminationReleaseToOwner)
	repo.unpaid = 120_000

	resp, err := f.svc.AgencyTransition(context.Background(), f.tenant, f.agency, v.ID, PlanActionTerminate, "mandate ended")
	require.NoError(t, err)
	require.NotNil(t, resp.ReserveRelease)
	assert.Equal(t, int64(300_000), resp.ReserveRelease.Released)
	assert.Equal(t, int64(0), resp.ReserveRelease.HeldBack)
	require.Len(t, rel.calls, 1)
	assert.Empty(t, repo.unpaidArgs, "release_to_owner does not look at the obligations")
}

func TestTerminate_ApplyToObligationsKeepsWhatIsAlreadyDue(t *testing.T) {
	f, repo, rel, v := releaseFixture(t, domain.PlanTerminationApplyToObligations)
	repo.unpaid = 120_000

	resp, err := f.svc.AgencyTransition(context.Background(), f.tenant, f.agency, v.ID, PlanActionTerminate, "property sold")
	require.NoError(t, err)
	assert.Equal(t, int64(180_000), resp.ReserveRelease.Released)
	assert.Equal(t, int64(120_000), resp.ReserveRelease.HeldBack)
	require.Len(t, repo.unpaidArgs, 1)
	assert.Equal(t, 0, repo.unpaidArgs[0].year, "obligations of every year")
	require.NotNil(t, repo.unpaidArgs[0].dueOn, "only those already due")
	assert.Equal(t, int64(180_000), rel.calls[0].Amount)
}

func TestTerminate_KeepsTheReserveWhileAnotherVersionRuns(t *testing.T) {
	f, _, rel, v := releaseFixture(t, domain.PlanTerminationReleaseToOwner)
	// A second approved version waiting for its date is terminated: the active one keeps running.
	waiting := *v
	waiting.ID = sharedDomain.NewID()
	waiting.VersionNumber = 3
	waiting.Status = domain.PlanStatusApproved
	f.repo.versions[waiting.ID] = &waiting

	resp, err := f.svc.AgencyTransition(context.Background(), f.tenant, f.agency, waiting.ID, PlanActionTerminate, "changed mind")
	require.NoError(t, err)
	assert.Nil(t, resp.ReserveRelease)
	assert.Empty(t, rel.calls)
}

// A payment from the reserve is recorded on the plan: what the plan holds, and a year-close release, exclude it.
func TestRecordReservePayment_ExcludedFromWhatThePlanHolds(t *testing.T) {
	f, repo, rel, v := releaseFixture(t, domain.PlanTerminationReleaseToOwner)
	p := PlanReservePayment{
		TenantID: f.tenant, PlanID: v.PlanID, VersionID: v.ID, OwnerID: sharedDomain.NewID(),
		AllocationID: sharedDomain.NewID(), LedgerTransactionID: sharedDomain.NewID(),
		Amount: 200_000, Currency: "XOF", PaidOn: time.Date(2027, 3, 14, 0, 0, 0, 0, time.UTC),
	}
	ok, err := f.svc.RecordReservePayment(context.Background(), p)
	require.NoError(t, err)
	assert.True(t, ok)
	again, err := f.svc.RecordReservePayment(context.Background(), p)
	require.NoError(t, err)
	assert.False(t, again, "the same payment is recorded once")

	held, _ := repo.ReserveHeld(context.Background(), f.tenant, v.PlanID)
	assert.Equal(t, int64(100_000), held, "300 000 set aside less 200 000 paid")

	resp, err := f.svc.ReleaseReserve(context.Background(), f.tenant, f.agency, v.ID, 2027)
	require.NoError(t, err)
	assert.Equal(t, int64(100_000), resp.ReserveRelease.Released, "the year close does not count money already paid")
	require.Len(t, rel.calls, 1)

	bad := p
	bad.Amount = 0
	_, err = f.svc.RecordReservePayment(context.Background(), bad)
	wantFiscal(t, err, domain.ErrCodePlanInvalidPayment)
}
