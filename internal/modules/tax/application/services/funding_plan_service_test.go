package services

import (
	"context"
	"sort"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/tax/application/interfaces"
	"maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"
)

type fakePlanRepo struct {
	plans    map[sharedDomain.ID]*domain.FundingPlan
	versions map[sharedDomain.ID]*domain.FundingPlanVersion
}

func newFakePlanRepo() *fakePlanRepo {
	return &fakePlanRepo{plans: map[sharedDomain.ID]*domain.FundingPlan{}, versions: map[sharedDomain.ID]*domain.FundingPlanVersion{}}
}

func (f *fakePlanRepo) CreatePlan(_ context.Context, p *domain.FundingPlan) error {
	f.plans[p.ID] = p
	return nil
}
func (f *fakePlanRepo) GetPlan(_ context.Context, _, id sharedDomain.ID) (*domain.FundingPlan, error) {
	if p, ok := f.plans[id]; ok {
		return p, nil
	}
	return nil, domain.NewFiscalError(domain.ErrCodePlanNotFound, "")
}
func (f *fakePlanRepo) FindPlan(_ context.Context, _, owner, mandate sharedDomain.ID) (*domain.FundingPlan, error) {
	for _, p := range f.plans {
		if p.OwnerID == owner && p.MandateID == mandate {
			return p, nil
		}
	}
	return nil, nil
}
func (f *fakePlanRepo) ListPlans(_ context.Context, _ sharedDomain.ID, fl interfaces.FundingPlanFilter, _, _ int) ([]*domain.FundingPlan, int64, error) {
	var out []*domain.FundingPlan
	for _, p := range f.plans {
		if fl.OwnerID == nil || *fl.OwnerID == p.OwnerID {
			out = append(out, p)
		}
	}
	return out, int64(len(out)), nil
}
func (f *fakePlanRepo) LockPlan(context.Context, sharedDomain.ID, sharedDomain.ID) error { return nil }
func (f *fakePlanRepo) NextVersionNumber(_ context.Context, _, planID sharedDomain.ID) (int, error) {
	n := 0
	for _, v := range f.versions {
		if v.PlanID == planID && v.VersionNumber > n {
			n = v.VersionNumber
		}
	}
	return n + 1, nil
}
func (f *fakePlanRepo) CreateVersion(_ context.Context, v *domain.FundingPlanVersion) error {
	c := *v
	f.versions[v.ID] = &c
	return nil
}
func (f *fakePlanRepo) UpdateVersion(_ context.Context, v *domain.FundingPlanVersion, expected domain.PlanVersionStatus) error {
	cur, ok := f.versions[v.ID]
	if !ok || cur.Status != expected {
		return domain.NewFiscalError(domain.ErrCodePlanConflict, "")
	}
	c := *v
	f.versions[v.ID] = &c
	return nil
}
func (f *fakePlanRepo) GetVersion(_ context.Context, _, id sharedDomain.ID) (*domain.FundingPlanVersion, error) {
	if v, ok := f.versions[id]; ok {
		c := *v
		return &c, nil
	}
	return nil, domain.NewFiscalError(domain.ErrCodePlanVersionNotFound, "")
}
func (f *fakePlanRepo) ListVersions(_ context.Context, _, planID sharedDomain.ID) ([]*domain.FundingPlanVersion, error) {
	var out []*domain.FundingPlanVersion
	for _, v := range f.versions {
		if v.PlanID == planID {
			c := *v
			out = append(out, &c)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].VersionNumber > out[j].VersionNumber })
	return out, nil
}
func (f *fakePlanRepo) ListVersionsByPlans(ctx context.Context, t sharedDomain.ID, ids []sharedDomain.ID) (map[sharedDomain.ID][]*domain.FundingPlanVersion, error) {
	out := map[sharedDomain.ID][]*domain.FundingPlanVersion{}
	for _, id := range ids {
		out[id], _ = f.ListVersions(ctx, t, id)
	}
	return out, nil
}
func (f *fakePlanRepo) GetActiveVersion(_ context.Context, _, planID sharedDomain.ID) (*domain.FundingPlanVersion, error) {
	for _, v := range f.versions {
		if v.PlanID == planID && v.Status == domain.PlanStatusActive {
			c := *v
			return &c, nil
		}
	}
	return nil, nil
}
func (f *fakePlanRepo) ListApprovedDue(_ context.Context, _ sharedDomain.ID, asOf time.Time) ([]*domain.FundingPlanVersion, error) {
	var out []*domain.FundingPlanVersion
	for _, v := range f.versions {
		if v.Status == domain.PlanStatusApproved && !v.EffectiveFrom.After(asOf) {
			c := *v
			out = append(out, &c)
		}
	}
	return out, nil
}

type fakeMandates struct{ m *interfaces.FundingPlanMandate }

func (f fakeMandates) GetTaxMandate(context.Context, sharedDomain.ID, sharedDomain.ID) (*interfaces.FundingPlanMandate, error) {
	return f.m, nil
}

type fakePlanEvents struct{ types []string }

func (f *fakePlanEvents) SaveEventCtx(_ context.Context, e sharedDomain.DomainEvent) error {
	f.types = append(f.types, e.GetEventType())
	return nil
}

type fakeNotifier struct{ proposed []int }

func (f *fakeNotifier) NotifyPlanProposed(_ context.Context, _ *domain.FundingPlan, v *domain.FundingPlanVersion) {
	f.proposed = append(f.proposed, v.VersionNumber)
}

type planFixture struct {
	svc      *FundingPlanService
	repo     *fakePlanRepo
	events   *fakePlanEvents
	notifier *fakeNotifier
	tenant   sharedDomain.ID
	owner    sharedDomain.ID
	mandate  sharedDomain.ID
	agency   sharedDomain.ID
	portal   sharedDomain.ID
	clock    time.Time
}

func newPlanFixture() *planFixture {
	f := &planFixture{
		repo: newFakePlanRepo(), events: &fakePlanEvents{}, notifier: &fakeNotifier{},
		tenant: sharedDomain.NewID(), owner: sharedDomain.NewID(), mandate: sharedDomain.NewID(),
		agency: sharedDomain.NewID(), portal: sharedDomain.NewID(),
		clock: time.Date(2027, 1, 15, 9, 0, 0, 0, time.UTC),
	}
	f.svc = NewFundingPlanService(f.repo, fakeMandates{&interfaces.FundingPlanMandate{ID: f.mandate, OwnerID: f.owner, Status: "active", OwnerCurrency: "XOF"}}, fakeTx{}, f.events).WithNotifier(f.notifier)
	f.svc.now = func() time.Time { return f.clock }
	return f
}

func monthlyFixed(from string) CreateFundingPlanVersionRequest {
	amt := int64(60_000)
	return CreateFundingPlanVersionRequest{
		PlanTermsRequest: PlanTermsRequest{
			Frequency: domain.PlanFrequencyMonthly, AmountMethod: domain.PlanMethodFixed, FixedAmount: &amt,
			CoversAllProperties: true, EffectiveFrom: from, ShortfallRule: domain.PlanShortfallRequestFunds,
		},
	}
}

func (f *planFixture) draftAndPropose(t *testing.T, from string) *FundingPlanVersionResponse {
	t.Helper()
	req := monthlyFixed(from)
	req.MandateID = f.mandate
	plan, err := f.svc.CreateVersion(context.Background(), f.tenant, f.agency, req)
	require.NoError(t, err)
	v, err := f.svc.AgencyTransition(context.Background(), f.tenant, f.agency, plan.Versions[0].ID, PlanActionPropose, "")
	require.NoError(t, err)
	return v
}

func (f *planFixture) owners() OwnerSignOff {
	return OwnerSignOff{OwnerID: f.owner, ApproverID: f.portal, IP: "198.51.100.4"}
}

func TestCreateVersion_CreatesPlanAndOneInNegotiation(t *testing.T) {
	f := newPlanFixture()
	req := monthlyFixed("2027-02-01")
	req.MandateID = f.mandate
	plan, err := f.svc.CreateVersion(context.Background(), f.tenant, f.agency, req)
	require.NoError(t, err)
	assert.Equal(t, "XOF", plan.Currency, "currency defaults from the owner account")
	require.Len(t, plan.Versions, 1)
	assert.Equal(t, domain.PlanStatusDraft, plan.Versions[0].Status)
	assert.Equal(t, 1, plan.Versions[0].VersionNumber)

	_, err = f.svc.CreateVersion(context.Background(), f.tenant, f.agency, req)
	wantPlanCode(t, err, domain.ErrCodePlanInNegotiation)
}

func TestCreateVersion_UnknownMandate(t *testing.T) {
	f := newPlanFixture()
	f.svc.mandates = fakeMandates{nil}
	req := monthlyFixed("2027-02-01")
	_, err := f.svc.CreateVersion(context.Background(), f.tenant, f.agency, req)
	wantPlanCode(t, err, domain.ErrCodePlanMandateInvalid)
}

func wantPlanCode(t *testing.T, err error, code string) {
	t.Helper()
	var fe *domain.FiscalError
	require.ErrorAs(t, err, &fe)
	assert.Equal(t, code, fe.Code)
}

func TestProposeEmitsEventAndNotifies_ProposedVersionIsFrozen(t *testing.T) {
	f := newPlanFixture()
	v := f.draftAndPropose(t, "2027-02-01")
	assert.Equal(t, domain.PlanStatusProposed, v.Status)
	assert.Equal(t, []string{domain.EventTypeFundingPlanProposed}, f.events.types)
	assert.Equal(t, []int{1}, f.notifier.proposed)

	_, err := f.svc.ReviseDraft(context.Background(), f.tenant, v.ID, monthlyFixed("2027-03-01").PlanTermsRequest)
	wantPlanCode(t, err, domain.ErrCodePlanNotDraft)
}

func TestOwnerApprove_RecordsSignOffAndActivatesFromEffectiveDate(t *testing.T) {
	f := newPlanFixture()
	v := f.draftAndPropose(t, "2027-01-01") // already effective
	got, err := f.svc.OwnerDecide(context.Background(), f.tenant, v.ID, PlanActionApprove, f.owners())
	require.NoError(t, err)
	assert.Equal(t, domain.PlanStatusActive, got.Status)
	require.NotNil(t, got.DecidedBy)
	assert.Equal(t, f.portal, *got.DecidedBy)
	assert.Equal(t, "198.51.100.4", got.DecidedIP)
	assert.NotNil(t, got.DecidedAt)
	assert.Equal(t, []string{domain.EventTypeFundingPlanProposed, domain.EventTypeFundingPlanApproved}, f.events.types)
}

func TestOwnerApprove_FutureVersionWaitsThenActivateDueSupersedes(t *testing.T) {
	f := newPlanFixture()
	v1 := f.draftAndPropose(t, "2027-01-01")
	_, err := f.svc.OwnerDecide(context.Background(), f.tenant, v1.ID, PlanActionApprove, f.owners())
	require.NoError(t, err)

	// Any change is a new version and a new sign-off.
	v2 := f.draftAndPropose(t, "2027-07-01")
	assert.Equal(t, 2, v2.VersionNumber)
	got, err := f.svc.OwnerDecide(context.Background(), f.tenant, v2.ID, PlanActionApprove, f.owners())
	require.NoError(t, err)
	assert.Equal(t, domain.PlanStatusApproved, got.Status, "waits for its effective date")
	cur, _ := f.repo.GetVersion(context.Background(), f.tenant, v1.ID)
	assert.Equal(t, domain.PlanStatusActive, cur.Status, "the last approved version keeps running")

	n, err := f.svc.ActivateDue(context.Background(), f.tenant, time.Date(2027, 6, 30, 0, 0, 0, 0, time.UTC))
	require.NoError(t, err)
	assert.Equal(t, 0, n)
	n, err = f.svc.ActivateDue(context.Background(), f.tenant, time.Date(2027, 7, 1, 0, 0, 0, 0, time.UTC))
	require.NoError(t, err)
	assert.Equal(t, 1, n)
	cur, _ = f.repo.GetVersion(context.Background(), f.tenant, v1.ID)
	nxt, _ := f.repo.GetVersion(context.Background(), f.tenant, v2.ID)
	assert.Equal(t, domain.PlanStatusSuperseded, cur.Status)
	assert.Equal(t, domain.PlanStatusActive, nxt.Status)
	assert.True(t, cur.SupersededAt.Equal(time.Date(2027, 7, 1, 0, 0, 0, 0, time.UTC)))
}

func TestOwnerApprove_SupersedesPreviousWhenImmediatelyEffective(t *testing.T) {
	f := newPlanFixture()
	v1 := f.draftAndPropose(t, "2027-01-01")
	_, _ = f.svc.OwnerDecide(context.Background(), f.tenant, v1.ID, PlanActionApprove, f.owners())
	v2 := f.draftAndPropose(t, "2027-01-10")
	_, err := f.svc.OwnerDecide(context.Background(), f.tenant, v2.ID, PlanActionApprove, f.owners())
	require.NoError(t, err)
	old, _ := f.repo.GetVersion(context.Background(), f.tenant, v1.ID)
	assert.Equal(t, domain.PlanStatusSuperseded, old.Status)
}

func TestOwnerReject_NeedsReasonAndKeepsLastApprovedRunning(t *testing.T) {
	f := newPlanFixture()
	v1 := f.draftAndPropose(t, "2027-01-01")
	_, _ = f.svc.OwnerDecide(context.Background(), f.tenant, v1.ID, PlanActionApprove, f.owners())
	v2 := f.draftAndPropose(t, "2027-04-01")

	_, err := f.svc.OwnerDecide(context.Background(), f.tenant, v2.ID, PlanActionReject, f.owners())
	wantPlanCode(t, err, domain.ErrCodePlanRejectReason)

	who := f.owners()
	who.Reason = "too high"
	got, err := f.svc.OwnerDecide(context.Background(), f.tenant, v2.ID, PlanActionReject, who)
	require.NoError(t, err)
	assert.Equal(t, domain.PlanStatusRejected, got.Status)
	assert.Equal(t, "too high", got.DecisionReason)
	cur, _ := f.repo.GetVersion(context.Background(), f.tenant, v1.ID)
	assert.Equal(t, domain.PlanStatusActive, cur.Status)
	assert.Contains(t, f.events.types, domain.EventTypeFundingPlanRejected)

	// The agency revises and resends as a new version.
	v3 := f.draftAndPropose(t, "2027-04-01")
	assert.Equal(t, 3, v3.VersionNumber)
}

func TestOwnerDecide_OtherOwnersVersionIsNotFound_NotProposedIsRefused(t *testing.T) {
	f := newPlanFixture()
	v := f.draftAndPropose(t, "2027-02-01")
	stranger := f.owners()
	stranger.OwnerID = sharedDomain.NewID()
	_, err := f.svc.OwnerDecide(context.Background(), f.tenant, v.ID, PlanActionApprove, stranger)
	wantPlanCode(t, err, domain.ErrCodePlanVersionNotFound)

	_, err = f.svc.OwnerDecide(context.Background(), f.tenant, v.ID, PlanActionApprove, OwnerSignOff{ApproverID: f.portal})
	wantPlanCode(t, err, domain.ErrCodePlanOwnerNotResolved)

	_, err = f.svc.OwnerDecide(context.Background(), f.tenant, v.ID, "terminate", f.owners())
	wantPlanCode(t, err, domain.ErrCodePlanInvalidAction)

	// Withdrawn versions cannot be approved: the error says it is not proposed.
	_, err = f.svc.AgencyTransition(context.Background(), f.tenant, f.agency, v.ID, PlanActionWithdraw, "")
	require.NoError(t, err)
	_, err = f.svc.OwnerDecide(context.Background(), f.tenant, v.ID, PlanActionApprove, f.owners())
	wantPlanCode(t, err, domain.ErrCodePlanNotProposed)
}

func TestAgencyTerminate_EmitsEvent(t *testing.T) {
	f := newPlanFixture()
	v := f.draftAndPropose(t, "2027-01-01")
	_, _ = f.svc.OwnerDecide(context.Background(), f.tenant, v.ID, PlanActionApprove, f.owners())
	_, err := f.svc.AgencyTransition(context.Background(), f.tenant, f.agency, v.ID, PlanActionTerminate, "")
	wantPlanCode(t, err, domain.ErrCodePlanTerminationReason)
	got, err := f.svc.AgencyTransition(context.Background(), f.tenant, f.agency, v.ID, PlanActionTerminate, "mandate ended")
	require.NoError(t, err)
	assert.Equal(t, domain.PlanStatusTerminated, got.Status)
	assert.Contains(t, f.events.types, domain.EventTypeFundingPlanTerminated)
}

func TestListPlans_OwnerScopeAndEmptySlices(t *testing.T) {
	f := newPlanFixture()
	f.draftAndPropose(t, "2027-02-01")
	mine, err := f.svc.ListPlans(context.Background(), f.tenant, &f.owner, 0, 20)
	require.NoError(t, err)
	require.Len(t, mine.Plans, 1)
	assert.True(t, mine.Plans[0].AwaitingOwner)
	other := sharedDomain.NewID()
	none, err := f.svc.ListPlans(context.Background(), f.tenant, &other, 0, 20)
	require.NoError(t, err)
	assert.NotNil(t, none.Plans)
	assert.Empty(t, none.Plans)
}
