package domain

import (
	"testing"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

func i64(v int64) *int64 { return &v }
func iptr(v int) *int    { return &v }

func validTerms(from time.Time) PlanTerms {
	return PlanTerms{
		Frequency: PlanFrequencyMonthly, AmountMethod: PlanMethodFixed, FixedAmount: i64(50_000),
		CoversAllProperties: true, EffectiveFrom: from, ShortfallRule: PlanShortfallRequestFunds,
	}
}

func newTestVersion(t *testing.T, from time.Time) *FundingPlanVersion {
	t.Helper()
	plan, err := NewFundingPlan(sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), "xof", sharedDomain.NewID())
	if err != nil {
		t.Fatal(err)
	}
	v, err := NewFundingPlanDraft(plan, 1, validTerms(from), sharedDomain.NewID())
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func wantCode(t *testing.T, err error, code string) {
	t.Helper()
	fe, ok := err.(*FiscalError)
	if !ok || fe.Code != code {
		t.Fatalf("got %v, want code %s", err, code)
	}
}

func TestPlanTermsValidation(t *testing.T) {
	from := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	cases := []struct {
		name string
		mut  func(*PlanTerms)
		code string
	}{
		{"bad frequency", func(p *PlanTerms) { p.Frequency = "weekly" }, ErrCodePlanInvalidFrequency},
		{"bad method", func(p *PlanTerms) { p.AmountMethod = "x" }, ErrCodePlanInvalidMethod},
		{"bad shortfall", func(p *PlanTerms) { p.ShortfallRule = "x" }, ErrCodePlanInvalidShortfall},
		{"fixed without amount", func(p *PlanTerms) { p.FixedAmount = nil }, ErrCodePlanInvalidAmount},
		{"percent out of range", func(p *PlanTerms) {
			p.AmountMethod = PlanMethodPercentOfRent
			p.PercentBps = iptr(10001)
		}, ErrCodePlanInvalidPercent},
		{"percent missing", func(p *PlanTerms) { p.AmountMethod = PlanMethodPercentOfRent; p.PercentBps = nil }, ErrCodePlanInvalidPercent},
		{"negative cap", func(p *PlanTerms) { p.CapPerPeriod = i64(-1) }, ErrCodePlanInvalidCap},
		{"end before start", func(p *PlanTerms) { e := from.AddDate(0, -1, 0); p.EffectiveTo = &e }, ErrCodePlanInvalidPeriod},
		{"no start", func(p *PlanTerms) { p.EffectiveFrom = time.Time{} }, ErrCodePlanEffectiveFromNeeded},
		{"empty list", func(p *PlanTerms) { p.CoversAllProperties = false }, ErrCodePlanInvalidProperties},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := validTerms(from)
			c.mut(&p)
			wantCode(t, p.Validate(), c.code)
		})
	}
	// Frequency none needs no amount terms.
	p := validTerms(from)
	p.Frequency, p.FixedAmount = PlanFrequencyNone, nil
	if err := p.Validate(); err != nil {
		t.Fatalf("frequency none: %v", err)
	}
}

func TestPlanApprovalActivatesWhenEffective(t *testing.T) {
	now := time.Date(2027, 1, 10, 9, 0, 0, 0, time.UTC)
	v := newTestVersion(t, time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC))
	user := sharedDomain.NewID()
	if err := v.Propose(user, now); err != nil {
		t.Fatal(err)
	}
	// Frozen once proposed.
	wantCode(t, v.ReviseDraft(validTerms(now)), ErrCodePlanNotDraft)
	activated, err := v.Approve(sharedDomain.NewID(), "203.0.113.7:5000", now)
	if err != nil || !activated || v.Status != PlanStatusActive {
		t.Fatalf("approve: activated=%v err=%v status=%s", activated, err, v.Status)
	}
	if v.DecidedBy == nil || v.DecidedAt == nil || v.DecidedIP != "203.0.113.7" {
		t.Fatalf("sign-off not recorded: %+v", v)
	}
	if !v.IsRunning(now) || v.IsRunning(time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)) {
		t.Fatal("IsRunning window wrong")
	}
}

func TestPlanApprovalWaitsForEffectiveFrom(t *testing.T) {
	now := time.Date(2027, 1, 10, 9, 0, 0, 0, time.UTC)
	v := newTestVersion(t, time.Date(2027, 3, 1, 0, 0, 0, 0, time.UTC))
	_ = v.Propose(sharedDomain.NewID(), now)
	activated, err := v.Approve(sharedDomain.NewID(), "", now)
	if err != nil || activated || v.Status != PlanStatusApproved {
		t.Fatalf("want approved and waiting, got %v %v %s", activated, err, v.Status)
	}
	if ok, _ := v.Activate(now); ok || v.Status != PlanStatusApproved {
		t.Fatal("activated before effective_from")
	}
	if ok, err := v.Activate(time.Date(2027, 3, 1, 0, 0, 0, 0, time.UTC)); err != nil || !ok || v.Status != PlanStatusActive {
		t.Fatalf("activate on date: %v %v %s", ok, err, v.Status)
	}
}

func TestPlanRejectAndWithdrawAndStates(t *testing.T) {
	now := time.Now()
	owner := sharedDomain.NewID()
	v := newTestVersion(t, now)
	// Cannot approve or reject a draft.
	_, err := v.Approve(owner, "", now)
	wantCode(t, err, ErrCodePlanNotProposed)
	wantCode(t, v.Reject(owner, "", "no", now), ErrCodePlanNotProposed)
	_ = v.Propose(sharedDomain.NewID(), now)
	if err := v.Reject(owner, "10.0.0.1", " too high ", now); err != nil || v.Status != PlanStatusRejected || v.DecisionReason != "too high" {
		t.Fatalf("reject: %v %+v", err, v)
	}
	wantCode(t, v.Withdraw(owner, now), ErrCodePlanNotWithdrawable)

	w := newTestVersion(t, now)
	_ = w.Propose(owner, now)
	if err := w.Withdraw(owner, now); err != nil || w.Status != PlanStatusWithdrawn {
		t.Fatalf("withdraw proposed: %v", err)
	}
	_, err = w.Approve(owner, "", now)
	wantCode(t, err, ErrCodePlanNotProposed)

	a := newTestVersion(t, now)
	_ = a.Propose(owner, now)
	_, err = a.Approve(sharedDomain.ID{}, "", now)
	wantCode(t, err, ErrCodePlanApproverRequired)
}

func TestPlanSupersedeAndTerminate(t *testing.T) {
	now := time.Date(2027, 1, 10, 0, 0, 0, 0, time.UTC)
	cur := newTestVersion(t, time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC))
	_ = cur.Propose(sharedDomain.NewID(), now)
	_, _ = cur.Approve(sharedDomain.NewID(), "", now)

	next := newTestVersion(t, time.Date(2027, 7, 1, 0, 0, 0, 0, time.UTC))
	if err := cur.SupersedeBy(next); err != nil || cur.Status != PlanStatusSuperseded {
		t.Fatal(err)
	}
	if cur.SupersededAt == nil || !cur.SupersededAt.Equal(time.Date(2027, 7, 1, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("superseded on %v, want the successor's effective_from", cur.SupersededAt)
	}
	wantCode(t, cur.SupersedeBy(next), ErrCodePlanNotActive)

	wantCode(t, next.Terminate(sharedDomain.NewID(), "x", now), ErrCodePlanNotTerminable)
	_ = next.Propose(sharedDomain.NewID(), now)
	_, _ = next.Approve(sharedDomain.NewID(), "", now)
	wantCode(t, next.Terminate(sharedDomain.NewID(), " ", now), ErrCodePlanTerminationReason)
	if err := next.Terminate(sharedDomain.NewID(), "mandate ended", now); err != nil || next.Status != PlanStatusTerminated {
		t.Fatal(err)
	}
	if next.IsRunning(now) {
		t.Fatal("terminated version must not run")
	}
}

func TestPlanEventsAndLabel(t *testing.T) {
	plan, _ := NewFundingPlan(sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), "XOF", sharedDomain.NewID())
	v, _ := NewFundingPlanDraft(plan, 3, validTerms(time.Now()), sharedDomain.NewID())
	if v.Label() != "Set aside for property tax (plan v3)" {
		t.Fatal(v.Label())
	}
	e := NewFundingPlanEvent(EventTypeFundingPlanProposed, plan, v, sharedDomain.NewID())
	if e.GetEventType() != "tax.funding_plan.proposed" || e.Payload["version_number"] != 3 {
		t.Fatalf("%+v", e)
	}
}
