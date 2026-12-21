package services

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	sharedDomain "maagi/internal/shared/domain"
)

type fakeRecoveryStore struct {
	plans    map[string]*RecoveryPlanRaw
	open     bool
	locked   []string
	cancelBy string
}

func newFakeRecoveryStore() *fakeRecoveryStore {
	return &fakeRecoveryStore{plans: map[string]*RecoveryPlanRaw{}}
}

func (f *fakeRecoveryStore) LockOwner(_ context.Context, _, ownerID sharedDomain.ID) error {
	f.locked = append(f.locked, ownerID.String())
	return nil
}
func (f *fakeRecoveryStore) HasOpenPlan(context.Context, sharedDomain.ID, sharedDomain.ID) (bool, error) {
	return f.open, nil
}
func (f *fakeRecoveryStore) Create(_ context.Context, _ sharedDomain.ID, p NewRecoveryPlan) (string, error) {
	id := sharedDomain.NewID().String()
	raw := &RecoveryPlanRaw{CreatedBy: p.CreatedBy.String()}
	raw.ID, raw.OwnerID, raw.Currency, raw.Total, raw.Debt = id, p.OwnerID.String(), p.Currency, p.Total, p.Debt
	raw.AgreementRef, raw.Status, raw.Instalments = p.AgreementRef, RecoveryPlanRequested, p.Instalments
	f.plans[id] = raw
	return id, nil
}
func (f *fakeRecoveryStore) Lock(_ context.Context, _, id sharedDomain.ID) (*RecoveryPlanRaw, error) {
	p, ok := f.plans[id.String()]
	if !ok {
		return nil, nil
	}
	cp := *p
	return &cp, nil
}
func (f *fakeRecoveryStore) Decide(_ context.Context, _, id sharedDomain.ID, status, _ string, _ sharedDomain.ID) error {
	f.plans[id.String()].Status = status
	return nil
}
func (f *fakeRecoveryStore) Cancel(_ context.Context, _, id sharedDomain.ID, _ string, actor sharedDomain.ID) error {
	f.plans[id.String()].Status, f.cancelBy = RecoveryPlanCancelled, actor.String()
	return nil
}
func (f *fakeRecoveryStore) List(_ context.Context, _ sharedDomain.ID, _, id *sharedDomain.ID) ([]RecoveryPlanRaw, error) {
	out := []RecoveryPlanRaw{}
	for _, p := range f.plans {
		if id == nil || p.ID == id.String() {
			out = append(out, *p)
		}
	}
	return out, nil
}

type fakeRecoveryFunds struct{ summary *OwnerFundsSummary }

func (f *fakeRecoveryFunds) SummaryForOwner(context.Context, sharedDomain.ID, sharedDomain.ID) (*OwnerFundsSummary, error) {
	return f.summary, nil
}

var recoveryToday = time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC)

func recoverySvc(store *fakeRecoveryStore, balance int64) (*OwnerRecoveryPlanService, *fakeRecoveryFunds) {
	funds := &fakeRecoveryFunds{summary: &OwnerFundsSummary{Balance: balance, Currency: "XOF"}}
	svc := NewOwnerRecoveryPlanService(store, funds)
	svc.now = func() time.Time { return recoveryToday }
	return svc, funds
}

func monthly(n int, amount int64) []RecoveryPlanInstalment {
	out := make([]RecoveryPlanInstalment, n)
	for i := range out {
		out[i] = RecoveryPlanInstalment{DueOn: time.Date(2026, time.Month(12+i), 15, 0, 0, 0, 0, time.UTC), Amount: amount}
	}
	return out
}

func approver() context.Context { return WithAdvanceApprover(context.Background(), true) }

func TestRecoveryPlan_CreateWaitsForTheAgencyOwner(t *testing.T) {
	store := newFakeRecoveryStore()
	svc, _ := recoverySvc(store, -600000)
	owner, actor, tenant := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()

	plan, err := svc.Create(context.Background(), CreateRecoveryPlanInput{OwnerID: owner, AgreementRef: " AG-12 ", Instalments: monthly(6, 100000)}, tenant, actor)
	require.NoError(t, err)
	assert.Equal(t, RecoveryPlanRequested, plan.Status)
	assert.Equal(t, int64(600000), plan.Total)
	assert.Equal(t, int64(600000), plan.Debt)
	assert.Equal(t, "AG-12", plan.AgreementRef)
	assert.Equal(t, []string{owner.String()}, store.locked, "worked out under the owner's lock")
	assert.Equal(t, 6, plan.InstalmentsTotal)
	assert.Equal(t, int64(0), plan.DueSoFar)
	require.NotNil(t, plan.NextDueOn)
	assert.Equal(t, "2026-12-15", plan.NextDueOn.Format("2006-01-02"))
}

func TestRecoveryPlan_CreateRefusals(t *testing.T) {
	tenant, actor, owner := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	cases := []struct {
		name        string
		balance     int64
		open        bool
		instalments []RecoveryPlanInstalment
		code        string
	}{
		{"no instalments", -100, false, nil, "recovery_plan_instalments_invalid"},
		{"zero amount", -100, false, []RecoveryPlanInstalment{{DueOn: recoveryToday, Amount: 0}}, "recovery_plan_instalments_invalid"},
		{"in the past", -100, false, []RecoveryPlanInstalment{{DueOn: recoveryToday.AddDate(0, 0, -1), Amount: 50}}, "recovery_plan_instalment_in_past"},
		{"out of order", -100, false, []RecoveryPlanInstalment{{DueOn: recoveryToday.AddDate(0, 1, 0), Amount: 50}, {DueOn: recoveryToday.AddDate(0, 1, 0), Amount: 50}}, "recovery_plan_instalments_order"},
		{"already a plan", -100, true, monthly(1, 50), "recovery_plan_exists"},
		{"owes nothing", 0, false, monthly(1, 50), "recovery_plan_nothing_owed"},
		{"more than owed", -100, false, monthly(3, 50), "recovery_plan_exceeds_debt"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			store := newFakeRecoveryStore()
			store.open = tc.open
			svc, _ := recoverySvc(store, tc.balance)
			_, err := svc.Create(context.Background(), CreateRecoveryPlanInput{OwnerID: owner, Instalments: tc.instalments}, tenant, actor)
			var de *sharedDomain.DomainError
			require.ErrorAs(t, err, &de)
			assert.Equal(t, tc.code, de.Type)
			assert.Empty(t, store.plans)
		})
	}
}

func TestRecoveryPlan_PartOfTheDebtCanStayDueNow(t *testing.T) {
	store := newFakeRecoveryStore()
	svc, _ := recoverySvc(store, -600000)
	plan, err := svc.Create(context.Background(), CreateRecoveryPlanInput{OwnerID: sharedDomain.NewID(), Instalments: monthly(2, 100000)}, sharedDomain.NewID(), sharedDomain.NewID())
	require.NoError(t, err)
	assert.Equal(t, int64(200000), plan.Total)
	assert.Equal(t, int64(600000), plan.Debt)
}

func TestRecoveryPlan_OnlyTheAgencyOwnerDecides(t *testing.T) {
	store := newFakeRecoveryStore()
	svc, _ := recoverySvc(store, -600000)
	tenant, actor := sharedDomain.NewID(), sharedDomain.NewID()
	plan, err := svc.Create(context.Background(), CreateRecoveryPlanInput{OwnerID: sharedDomain.NewID(), Instalments: monthly(6, 100000)}, tenant, actor)
	require.NoError(t, err)
	id := sharedDomain.MustParseID(plan.ID)

	_, err = svc.Act(context.Background(), tenant, id, RecoveryPlanActionApprove, "", actor)
	var de *sharedDomain.DomainError
	require.ErrorAs(t, err, &de)
	assert.Equal(t, "recovery_plan_approver_required", de.Type)

	approved, err := svc.Act(approver(), tenant, id, RecoveryPlanActionApprove, "", sharedDomain.NewID())
	require.NoError(t, err)
	assert.Equal(t, RecoveryPlanApproved, approved.Status)

	_, err = svc.Act(approver(), tenant, id, RecoveryPlanActionReject, "", sharedDomain.NewID())
	require.ErrorAs(t, err, &de)
	assert.Equal(t, "recovery_plan_not_pending", de.Type)

	// Cancelling an approved plan is the agency owner's, not whoever proposed it.
	_, err = svc.Act(context.Background(), tenant, id, RecoveryPlanActionCancel, "", actor)
	require.ErrorAs(t, err, &de)
	assert.Equal(t, "recovery_plan_approver_required", de.Type)
	cancelled, err := svc.Act(approver(), tenant, id, RecoveryPlanActionCancel, "agreement ended", sharedDomain.NewID())
	require.NoError(t, err)
	assert.Equal(t, RecoveryPlanCancelled, cancelled.Status)
}

func TestRecoveryPlan_ProposerCanWithdrawWhileWaiting(t *testing.T) {
	store := newFakeRecoveryStore()
	svc, _ := recoverySvc(store, -600000)
	tenant, actor := sharedDomain.NewID(), sharedDomain.NewID()
	plan, err := svc.Create(context.Background(), CreateRecoveryPlanInput{OwnerID: sharedDomain.NewID(), Instalments: monthly(6, 100000)}, tenant, actor)
	require.NoError(t, err)
	id := sharedDomain.MustParseID(plan.ID)

	_, err = svc.Act(context.Background(), tenant, id, RecoveryPlanActionCancel, "", sharedDomain.NewID())
	var de *sharedDomain.DomainError
	require.ErrorAs(t, err, &de, "someone else cannot withdraw it")
	out, err := svc.Act(context.Background(), tenant, id, RecoveryPlanActionCancel, "", actor)
	require.NoError(t, err)
	assert.Equal(t, RecoveryPlanCancelled, out.Status)
}

func TestRecoveryPlan_ApprovalRefusedWhenTheDebtDroppedBelowThePlan(t *testing.T) {
	store := newFakeRecoveryStore()
	svc, funds := recoverySvc(store, -600000)
	tenant := sharedDomain.NewID()
	plan, err := svc.Create(context.Background(), CreateRecoveryPlanInput{OwnerID: sharedDomain.NewID(), Instalments: monthly(6, 100000)}, tenant, sharedDomain.NewID())
	require.NoError(t, err)

	funds.summary.Balance = -450000 // rent came in meanwhile
	_, err = svc.Act(approver(), tenant, sharedDomain.MustParseID(plan.ID), RecoveryPlanActionApprove, "", sharedDomain.NewID())
	var de *sharedDomain.DomainError
	require.ErrorAs(t, err, &de)
	assert.Equal(t, "recovery_plan_exceeds_debt", de.Type)
	assert.Equal(t, RecoveryPlanRequested, store.plans[plan.ID].Status)
}

func TestRecoveryPlan_WhereItStands(t *testing.T) {
	store := newFakeRecoveryStore()
	svc, _ := recoverySvc(store, 0)
	raw := RecoveryPlanRaw{}
	raw.Status, raw.Total = RecoveryPlanApproved, 300000
	raw.Instalments = []RecoveryPlanInstalment{
		{Seq: 1, DueOn: recoveryToday.AddDate(0, -1, 0), Amount: 100000},
		{Seq: 2, DueOn: time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC), Amount: 100000}, // due today
		{Seq: 3, DueOn: recoveryToday.AddDate(0, 1, 0), Amount: 100000},
	}
	p := svc.build(raw)
	assert.Equal(t, int64(200000), p.DueSoFar)
	assert.Equal(t, int64(100000), p.Remaining)
	assert.Equal(t, 2, p.InstalmentsDue)
	assert.Equal(t, RecoveryPlanApproved, p.Status)
	assert.True(t, p.Instalments[1].Due)
	assert.False(t, p.Instalments[2].Due)

	raw.Instalments = raw.Instalments[:2]
	raw.Total = 200000
	assert.Equal(t, RecoveryPlanCompleted, svc.build(raw).Status, "every instalment has fallen due")
}

func TestOwnerFunds_RecoveryPlanDefersInstalmentsNotYetDue(t *testing.T) {
	// Owes 600 000; a plan defers 500 000; 150 000 came in.
	row := BuildOwnerFundsSummary(OwnerFundsRawSummary{Balance: -450000, Deferred: 500000, InProgress: 20000, Currency: "XOF"})
	assert.Equal(t, int64(30000), row.Available)
	assert.Equal(t, OwnerFundsStatusReady, row.Status)

	// Instalments due are not covered: owes the agency what has fallen due.
	row = BuildOwnerFundsSummary(OwnerFundsRawSummary{Balance: -450000, Deferred: 300000, Currency: "XOF"})
	assert.Equal(t, int64(-150000), row.Available)
	assert.Equal(t, OwnerFundsStatusOwesAgency, row.Status)

	// Covered, but the rest is already in a disbursement: not owing.
	row = BuildOwnerFundsSummary(OwnerFundsRawSummary{Balance: -450000, Deferred: 500000, InProgress: 50000, Currency: "XOF"})
	assert.Equal(t, OwnerFundsStatusInProgress, row.Status)
}
