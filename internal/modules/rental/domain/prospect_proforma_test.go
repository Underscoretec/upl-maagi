package domain

import (
	"errors"
	"testing"
	"time"

	"maagi/internal/shared/domain"
)

func newDraft() (*ProspectProforma, domain.ID, time.Time) {
	by := domain.NewID()
	now := time.Date(2026, 11, 14, 10, 0, 0, 0, time.UTC)
	return NewProspectProforma(domain.NewID(), domain.NewID(), domain.NewID(), 1, by, now), by, now
}

func code(err error) string {
	var de *domain.DomainError
	if errors.As(err, &de) {
		return de.Type
	}
	return ""
}

func TestProforma_IssueAcceptWithoutApproval_Agreed(t *testing.T) {
	p, by, now := newDraft()
	if !p.TermsEditable() {
		t.Fatal("a draft's terms are editable")
	}
	if err := p.Issue(15, []byte(`{"lines":[]}`), 832500, "XOF", by, now); err != nil {
		t.Fatal(err)
	}
	if p.Status != ProformaStatusIssued || p.ValidUntil == nil || !p.ValidUntil.Equal(now.AddDate(0, 0, 15)) {
		t.Fatalf("issued state = %+v", p)
	}
	if p.TermsEditable() {
		t.Fatal("issued terms are locked")
	}
	if err := p.Accept(false, "", nil, by, now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if p.Status != ProformaStatusAgreed || p.AgreedAt == nil || p.Approval == nil || p.Approval.Required {
		t.Fatalf("agreed state = %+v", p)
	}
}

func TestProforma_AcceptWithApproval_RequiresJustificationThenApprove(t *testing.T) {
	p, by, now := newDraft()
	_ = p.Issue(15, nil, 1, "XOF", by, now)
	if err := p.Accept(true, "  ", nil, by, now); code(err) != ErrCodeProformaJustification {
		t.Fatalf("blank justification: %v", err)
	}
	if p.Status != ProformaStatusIssued {
		t.Fatal("a rejected accept must not change the status")
	}
	if err := p.Accept(true, "Prospect pays 3 months up front", nil, by, now); err != nil {
		t.Fatal(err)
	}
	if p.Status != ProformaStatusPendingApproval {
		t.Fatalf("status = %s", p.Status)
	}
	owner := domain.NewID()
	if err := p.Approve("ok", owner, now); err != nil {
		t.Fatal(err)
	}
	if p.Status != ProformaStatusAgreed || p.Approval.Decision != "approved" || *p.Approval.DecidedBy != owner {
		t.Fatalf("approved state = %+v", p.Approval)
	}
}

func TestProforma_RejectNeedsNote_Supersedes(t *testing.T) {
	p, by, now := newDraft()
	_ = p.Issue(15, nil, 1, "XOF", by, now)
	_ = p.Accept(true, "why", nil, by, now)
	if err := p.Reject("", by, now); code(err) != "APPROVAL_NOTE_REQUIRED" {
		t.Fatalf("reject without note: %v", err)
	}
	if err := p.Reject("rent floor is 135 000", by, now); err != nil {
		t.Fatal(err)
	}
	if p.Status != ProformaStatusSuperseded || p.Note != "rent floor is 135 000" {
		t.Fatalf("rejected state = %+v", p)
	}
}

func TestProforma_ExtendAndExpire(t *testing.T) {
	p, by, now := newDraft()
	_ = p.Issue(15, nil, 1, "XOF", by, now)
	if err := p.Extend(now.AddDate(0, 0, 10), "too early", by, now); code(err) != ErrCodeProformaExtendDate {
		t.Fatalf("earlier date must be refused: %v", err)
	}
	later := now.AddDate(0, 0, 25)
	if err := p.Extend(later, "waiting on salary", by, now); err != nil {
		t.Fatal(err)
	}
	if !p.ValidUntil.Equal(later) || p.ExtendedFrom == nil || p.ExtendReason != "waiting on salary" || p.Version != 1 {
		t.Fatalf("extended state = %+v", p)
	}
	if p.Expire(later.Add(-time.Hour)) {
		t.Fatal("not expired before valid_until")
	}
	if !p.Expire(later.Add(time.Hour)) || p.Status != ProformaStatusExpired {
		t.Fatalf("expired state = %s", p.Status)
	}
}

func TestProforma_InvalidTransitions(t *testing.T) {
	p, by, now := newDraft()
	for name, err := range map[string]error{
		"accept a draft":  p.Accept(false, "", nil, by, now),
		"approve a draft": p.Approve("", by, now),
		"extend a draft":  p.Extend(now.AddDate(0, 0, 30), "", by, now),
		"revise a draft":  p.Supersede(by, now),
	} {
		if code(err) != ErrCodeProformaInvalidTransition {
			t.Errorf("%s: %v", name, err)
		}
	}
	_ = p.Issue(15, nil, 1, "XOF", by, now)
	if err := p.Issue(15, nil, 1, "XOF", by, now); code(err) != ErrCodeProformaInvalidTransition {
		t.Errorf("issue twice: %v", err)
	}
	if err := p.Supersede(by, now); err != nil || p.Status != ProformaStatusSuperseded {
		t.Errorf("revise an issued version: %v %s", err, p.Status)
	}
}

func TestLapse_OnlyAnIdleDraft(t *testing.T) {
	p, by, now := newDraft()
	if p.Lapse(now.Add(-time.Hour), now) {
		t.Fatal("a draft changed after idleSince must not lapse")
	}
	later := now.AddDate(0, 0, 16)
	if !p.Lapse(now.AddDate(0, 0, 1), later) || p.Status != ProformaStatusExpired || p.ValidUntil == nil || !p.ValidUntil.Equal(later) {
		t.Fatalf("idle draft should lapse to expired at %v, got %s %v", later, p.Status, p.ValidUntil)
	}
	if p.Lapse(later, later.Add(time.Hour)) {
		t.Fatal("an expired version cannot lapse again")
	}

	sent, _, now2 := newDraft()
	_ = sent.Issue(15, nil, 0, "XOF", by, now2)
	if sent.Lapse(now2.AddDate(0, 1, 0), now2.AddDate(0, 1, 0)) {
		t.Fatal("a sent proforma expires by its validity, not by Lapse")
	}
}
