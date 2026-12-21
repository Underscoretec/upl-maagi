package processors

import (
	"context"
	"testing"

	importDomain "maagi/internal/modules/import/domain"
	"maagi/internal/shared/domain"
)

type fakeHolder struct {
	got []ReviewHoldRequest
	err error
}

func (f *fakeHolder) HoldImportedLine(_ context.Context, in ReviewHoldRequest, _, _ domain.ID) (domain.ID, error) {
	if f.err != nil {
		return domain.ID{}, f.err
	}
	f.got = append(f.got, in)
	return domain.NewID(), nil
}

type fakeLoanImporter struct {
	got     []LoanPaybackRequest
	created bool
}

func (f *fakeLoanImporter) ImportLoanPayback(_ context.Context, in LoanPaybackRequest, _, _ domain.ID) (domain.ID, bool, error) {
	f.got = append(f.got, in)
	return domain.NewID(), f.created, nil
}

func reviewRecord() map[string]string {
	return map[string]string{
		"reason": "no_rule", "amount": "162000", "currency": "XOF", "occurred_on": "2026-05-31",
		"description": "Provision Remboursement (44) ROSIER", "source_ref": "legacy:19522",
		"legacy_owner_id": "", "proposed_category": "repair",
	}
}

func TestReviewItemImport_HoldsTheLine(t *testing.T) {
	h := &fakeHolder{}
	p := NewReviewItemImportProcessor(h)
	res, err := p.ProcessRecord(context.Background(), reviewRecord(), domain.NewID(), domain.NewID(), importDomain.ProcessOptions{})
	if err != nil || !res.Success || res.Action != importDomain.ImportActionCreated {
		t.Fatalf("expected created, got %+v %v", res, err)
	}
	in := h.got[0]
	if in.Reason != "no_rule" || in.SourceRef != "legacy:19522" ||
		in.Amount.Amount != 162000 || in.OccurredOn.Format("2006-01-02") != "2026-05-31" || in.Proposed["category"] != "repair" {
		t.Errorf("unexpected hold input %+v", in)
	}
}

func TestReviewItemImport_DuplicateIsSkipped(t *testing.T) {
	p := NewReviewItemImportProcessor(&fakeHolder{err: domain.NewDomainError("review_item_exists", "already")})
	res, _ := p.ProcessRecord(context.Background(), reviewRecord(), domain.NewID(), domain.NewID(), importDomain.ProcessOptions{})
	if !res.Success || res.Action != importDomain.ImportActionSkipped || res.Metadata["skip_reason"] != "duplicate" {
		t.Errorf("a re-imported line is skipped, got %+v", res)
	}
}

func TestReviewItemImport_Validation(t *testing.T) {
	p := NewReviewItemImportProcessor(&fakeHolder{})
	rec := reviewRecord()
	rec["reason"], rec["amount"], rec["occurred_on"], rec["source_ref"] = "maybe", "0", "31/05/2026", ""
	if errs := p.ValidateRecord(context.Background(), rec); len(errs) != 4 {
		t.Errorf("expected 4 validation errors, got %d: %+v", len(errs), errs)
	}
}

func TestOwnerAdvanceImport_NeedsAResolvedOwner(t *testing.T) {
	imp := &fakeLoanImporter{created: true}
	p := NewOwnerAdvanceImportProcessor(imp)
	rec := map[string]string{"kind": "loan_payback", "amount": "700000", "paid_on": "2026-06-01", "recovered_on": "2026-07-20",
		"description": "Remboursement prêt à M. KOUAME (01 Juin 2026)", "source_ref": "legacy:19271", "legacy_owner_id": "23"}
	res, _ := p.ProcessRecord(context.Background(), rec, domain.NewID(), domain.NewID(), importDomain.ProcessOptions{})
	if res.Success || len(imp.got) != 0 {
		t.Errorf("without legacy resolution the owner can't be found: the row fails and nothing is imported")
	}
	if errs := p.ValidateRecord(context.Background(), map[string]string{"kind": "gift"}); len(errs) < 5 {
		t.Errorf("expected kind, amount, recovered_on and required-field errors, got %+v", errs)
	}
}
