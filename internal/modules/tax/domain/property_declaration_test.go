package domain

import (
	"errors"
	"testing"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

func isoDay(s string) time.Time {
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		panic(err)
	}
	return t
}

func declCode(err error) string {
	var fe *FiscalError
	if errors.As(err, &fe) {
		return fe.Code
	}
	return ""
}

func TestDeclarationWorkflowWithoutApproval(t *testing.T) {
	d := &PropertyDeclaration{Kind: DeclarationKindAnnual, Status: InitialStatus(DeclarationKindAnnual)}
	now := isoDay("2026-12-28")
	if err := d.MarkReady(now); declCode(err) != ErrCodeDeclarationInvalidState {
		t.Fatalf("mark ready before review: %v", err)
	}
	if err := d.RecordReview(ReviewOutcomeRequired, "rent changed", true, now); err != nil {
		t.Fatal(err)
	}
	if err := d.MarkReady(now); declCode(err) != ErrCodeDeclarationInvalidState {
		t.Fatalf("mark ready before preparing: %v", err)
	}
	form := DeclarationForm{Leases: []DeclarationFormLease{{LeaseID: "a", AnnualRent: 1_200_000, Included: true}, {LeaseID: "b", AnnualRent: 600_000, Included: true}}}
	if err := d.Prepare(form, form.AnnualRentalValue(), "XOF", DeclarationFeeCharge{Total: 9_000}, now); err != nil {
		t.Fatal(err)
	}
	if d.AnnualRentalValue != 1_800_000 {
		t.Fatalf("rental value %d", d.AnnualRentalValue)
	}
	if err := d.MarkReady(now); err != nil || d.Status != DeclStatusReady {
		t.Fatalf("ready: %v %s", err, d.Status)
	}
	if err := d.Cancel(""); declCode(err) != ErrCodeDeclarationReasonRequired {
		t.Fatalf("cancel without reason: %v", err)
	}
	if err := d.Submit(isoDay("2027-01-10"), "", "DGI-123", sharedDomain.NewID()); err != nil || d.SubmissionMethod != SubmissionPaper {
		t.Fatalf("submit: %v %s", err, d.SubmissionMethod)
	}
	if err := d.Cancel("mistake"); declCode(err) != ErrCodeDeclarationInvalidState {
		t.Fatalf("cancel a filed declaration: %v", err)
	}
	if err := d.Acknowledge(isoDay("2027-01-09"), "", nil); declCode(err) != ErrCodeDeclarationInvalid {
		t.Fatalf("acknowledgement before filing: %v", err)
	}
	if err := d.Acknowledge(isoDay("2027-01-12"), "AR-9", nil); err != nil || !d.IsClosed() {
		t.Fatalf("acknowledge: %v", err)
	}
}

func TestDeclarationReviewOnlyRefusedForAnnualFilers(t *testing.T) {
	now := isoDay("2026-12-28")
	company := &PropertyDeclaration{Kind: DeclarationKindAnnual, Status: DeclStatusReviewScheduled}
	if err := company.RecordReview(ReviewOutcomeReviewOnly, "", true, now); declCode(err) != ErrCodeDeclarationFilingRequired {
		t.Fatalf("company review only: %v", err)
	}
	person := &PropertyDeclaration{Kind: DeclarationKindAnnual, Status: DeclStatusReviewScheduled}
	if err := person.RecordReview(ReviewOutcomeReviewOnly, "unchanged", false, now); err != nil || person.Status != DeclStatusNoFiling || !person.IsClosed() {
		t.Fatalf("individual review only: %v %s", err, person.Status)
	}
}

func TestDeclarationOwnerApproval(t *testing.T) {
	now := isoDay("2026-12-28")
	d := &PropertyDeclaration{Kind: DeclarationKindSupplementary, Status: InitialStatus(DeclarationKindSupplementary), RequiresApproval: true}
	if d.Status != DeclStatusRequired {
		t.Fatalf("supplementary starts at %s", d.Status)
	}
	_ = d.Prepare(DeclarationForm{}, 0, "XOF", DeclarationFeeCharge{}, now)
	if err := d.MarkReady(now); err != nil || d.Status != DeclStatusAwaitingApproval {
		t.Fatalf("to approval: %v %s", err, d.Status)
	}
	if err := d.SetRequiresApproval(false); declCode(err) != ErrCodeDeclarationInvalidState {
		t.Fatalf("change approval once sent: %v", err)
	}
	if err := d.RecordApproval(false, now, "", nil); declCode(err) != ErrCodeDeclarationReasonRequired {
		t.Fatalf("corrections without a note: %v", err)
	}
	if err := d.RecordApproval(false, now, "wrong unit", nil); err != nil || d.Status != DeclStatusInPreparation {
		t.Fatalf("corrections: %v %s", err, d.Status)
	}
	_ = d.MarkReady(now)
	if err := d.RecordApproval(true, now, "", nil); err != nil || d.Status != DeclStatusReady || d.ApprovedOn == nil {
		t.Fatalf("approved: %v %s", err, d.Status)
	}
}

func TestDeclarationDeadlines(t *testing.T) {
	rs := &RuleSet{
		Calendar: RuleCalendar{DeclarationWindows: []DeclarationWindow{
			{TaxpayerCategory: "company", Start: "2027-01-01", End: "2027-01-15", AnnualRequired: true},
			{TaxpayerCategory: "individual", Start: "2026-10-01", End: "2026-11-15"},
		}},
		InternalCalendar: InternalCalendar{SupplementaryInternalDay: 30, Targets: []InternalTarget{
			{TaxpayerCategory: "company", Step: StepReview, Date: "2026-12-01"},
			{TaxpayerCategory: "company", Step: StepFiling, Date: "2027-01-10"},
		}},
	}
	statutory, targets := DeclarationDeadlines(rs, "company", DeclarationKindAnnual, nil)
	if statutory == nil || !statutory.Equal(isoDay("2027-01-15")) || targets.Review == nil || !targets.Filing.Equal(isoDay("2027-01-10")) {
		t.Fatalf("company deadlines: %v %+v", statutory, targets)
	}
	if !AnnualRequired(rs, "company") || AnnualRequired(rs, "individual") {
		t.Fatal("annual required")
	}
	disc := isoDay("2026-12-01")
	statutory, targets = DeclarationDeadlines(rs, "individual", DeclarationKindSupplementary, &disc)
	if statutory != nil || targets.Filing == nil || !targets.Filing.Equal(isoDay("2026-12-31")) {
		t.Fatalf("supplementary: %v %+v", statutory, targets)
	}

	d := &PropertyDeclaration{Status: DeclStatusReviewScheduled, Targets: DeclarationTargets{Review: targets.Filing}}
	if s := d.DeadlineState(isoDay("2027-01-05")); s != DeadlinePastInternal {
		t.Fatalf("past internal: %s", s)
	}
	due := isoDay("2027-01-02")
	d.StatutoryDueDate = &due
	if s := d.DeadlineState(isoDay("2027-01-05")); s != DeadlineLegallyOverdue {
		t.Fatalf("legally overdue: %s", s)
	}
	if s := d.DeadlineState(isoDay("2026-12-01")); s != DeadlineOnTrack {
		t.Fatalf("on track: %s", s)
	}
}

func TestDeclarationFormExclusionsSurviveRefresh(t *testing.T) {
	old := DeclarationForm{Leases: []DeclarationFormLease{{LeaseID: "a", AnnualRent: 100, Included: true}, {LeaseID: "b", AnnualRent: 50, Included: true}}}
	if !old.SetLeaseIncluded("b", false, "owner-occupied") || old.SetLeaseIncluded("z", false, "") {
		t.Fatal("set included")
	}
	fresh := DeclarationForm{Leases: []DeclarationFormLease{{LeaseID: "a", AnnualRent: 120, Included: true}, {LeaseID: "b", AnnualRent: 50, Included: true}}}
	fresh.KeepExclusions(old)
	if fresh.AnnualRentalValue() != 120 || fresh.Leases[1].ExcludeReason != "owner-occupied" {
		t.Fatalf("refresh: %+v", fresh.Leases)
	}
}
