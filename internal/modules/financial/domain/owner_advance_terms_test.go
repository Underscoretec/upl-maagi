package domain

import (
	"testing"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

func newRequestedAdvance(t *testing.T, amount int64) *OwnerAdvance {
	t.Helper()
	a, err := NewOwnerAdvance(sharedDomain.NewID(), nil, xof(amount), nil, RecoupmentFull, nil, nil,
		"Besoin de fonds pour les travaux de la villa", "", nil, sharedDomain.NewID(), sharedDomain.NewID())
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func TestNewOwnerAdvance_RegisterDefaults(t *testing.T) {
	a := newRequestedAdvance(t, 700000)
	if a.Kind != AdvanceKindAdvance || a.FundingSource != FundingAgencyFunds || a.RecoveryStart != nil {
		t.Errorf("unexpected defaults %q %q %v", a.Kind, a.FundingSource, a.RecoveryStart)
	}
}

func TestSetTerms(t *testing.T) {
	a := newRequestedAdvance(t, 700000)
	start := time.Date(2026, 7, 18, 9, 0, 0, 0, time.UTC)
	if err := a.SetTerms(AdvanceTerms{FundingSource: FundingTrust, RecoveryStart: &start, AgreementNote: "  Convenu par téléphone avec M. Kouame  "}); err != nil {
		t.Fatal(err)
	}
	if a.FundingSource != FundingTrust || !a.RecoveryStart.Equal(time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("got %q %v", a.FundingSource, a.RecoveryStart)
	}
	if a.AgreementNote != "Convenu par téléphone avec M. Kouame" {
		t.Errorf("note not trimmed: %q", a.AgreementNote)
	}
	if err := a.SetTerms(AdvanceTerms{FundingSource: "bank"}); err == nil {
		t.Error("unknown funding source must be refused")
	}
	_ = a.Approve(sharedDomain.NewID())
	if err := a.SetTerms(AdvanceTerms{}); err == nil {
		t.Error("terms are locked once approved")
	}
}

func TestNewFundsCheck(t *testing.T) {
	cases := []struct{ requested, reserve, from, advance int64 }{
		{700000, 0, 0, 700000},
		{700000, 250000, 250000, 450000},
		{700000, 900000, 700000, 0},
		{700000, -120000, 0, 700000},
	}
	for _, c := range cases {
		got := NewFundsCheck(xof(c.requested), xof(c.reserve))
		if got.FromReserve.Amount != c.from || got.ToAdvance.Amount != c.advance || got.Reserve.Amount != c.reserve {
			t.Errorf("%+v: got from=%d advance=%d reserve=%d", c, got.FromReserve.Amount, got.ToAdvance.Amount, got.Reserve.Amount)
		}
	}
}

func TestAdvancePolicy_NeedsApprover(t *testing.T) {
	p := DefaultAdvancePolicy()
	if !p.NeedsApprover(xof(1)) {
		t.Error("by default every advance needs the agency owner")
	}
	withAmount := AdvancePolicy{ApprovalThreshold: 150000}
	if withAmount.NeedsApprover(xof(150000)) || !withAmount.NeedsApprover(xof(150001)) {
		t.Error("an agency amount: only advances above it need the agency owner")
	}
	if !(AdvancePolicy{}).NeedsApprover(xof(1)) {
		t.Error("a zero threshold means every advance needs an approver")
	}
	if p.TrustFundingAllowed || p.DefaultFundingSource != FundingAgencyFunds {
		t.Error("trust funding is off and agency funds the default")
	}
}

func TestNewCostAdvance(t *testing.T) {
	expenseID, txID := sharedDomain.NewID(), sharedDomain.NewID()
	a, err := NewCostAdvance(sharedDomain.NewID(), nil, xof(117500), expenseID, "Travaux de jardinage", txID,
		sharedDomain.NewID(), sharedDomain.NewID())
	if err != nil {
		t.Fatal(err)
	}
	if a.Status != AdvanceFullyRecouped || *a.DisbursementTransactionID != txID || a.OutstandingAmount.Amount != 0 {
		t.Errorf("a cost advance is carried on the owner balance, never recovered again: %s %v %d", a.Status, a.DisbursementTransactionID, a.OutstandingAmount.Amount)
	}
	if a.RecoveryDueOn(time.Now()) {
		t.Error("rent must not recover a cost advance a second time")
	}
	if a.Metadata["expense_id"] != expenseID.String() || a.FundingSource != FundingTrust {
		t.Errorf("must link the expense and record trust funding: %v %q", a.Metadata, a.FundingSource)
	}
}
