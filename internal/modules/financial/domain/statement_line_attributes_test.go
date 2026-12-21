package domain

import (
	"errors"
	"testing"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

func domainErrType(err error) string {
	var de *sharedDomain.DomainError
	if errors.As(err, &de) {
		return string(de.Type)
	}
	return ""
}

func TestNormalizeLineAttributes_Defaults(t *testing.T) {
	cases := []struct {
		bearer   ExpenseBearerType
		purpose  LinePurpose
		fundedBy FundedBy
	}{
		{ExpenseBearerOwner, PurposeOwnerCost, FundedByOwnerFunds},
		{ExpenseBearerPassthrough, PurposeOwnerCost, FundedByOwnerFunds},
		{ExpenseBearerAgency, PurposeAgencyCost, ""},
		{ExpenseBearerRenter, PurposeRenterCharge, ""},
	}
	for _, c := range cases {
		got, err := NormalizeLineAttributes(LineAttributes{}, c.bearer)
		if err != nil {
			t.Fatalf("%s: unexpected error %v", c.bearer, err)
		}
		if got.Purpose != c.purpose || got.FundedBy != c.fundedBy {
			t.Errorf("%s: got %q/%q, want %q/%q", c.bearer, got.Purpose, got.FundedBy, c.purpose, c.fundedBy)
		}
	}
}

func TestNormalizeLineAttributes_Rejects(t *testing.T) {
	cases := []struct {
		name   string
		in     LineAttributes
		bearer ExpenseBearerType
		code   string
	}{
		{"unknown purpose", LineAttributes{Purpose: "payout"}, ExpenseBearerOwner, "invalid_purpose"},
		{"owner purpose on agency cost", LineAttributes{Purpose: PurposeRenterRefund}, ExpenseBearerAgency, "purpose_bearer_mismatch"},
		{"agency purpose on owner cost", LineAttributes{Purpose: PurposeAgencyCost}, ExpenseBearerOwner, "purpose_bearer_mismatch"},
		{"unknown funding", LineAttributes{FundedBy: "bank"}, ExpenseBearerOwner, "invalid_funded_by"},
		{"funding on agency cost", LineAttributes{FundedBy: FundedByAgencyAdvance}, ExpenseBearerAgency, "funded_by_not_owner_share"},
		{"unknown recipient", LineAttributes{RecipientType: "notary"}, ExpenseBearerOwner, "invalid_recipient_type"},
		{"name without type", LineAttributes{RecipientName: "SEVEN FORCE"}, ExpenseBearerOwner, "recipient_type_required"},
	}
	for _, c := range cases {
		_, err := NormalizeLineAttributes(c.in, c.bearer)
		if got := domainErrType(err); got != c.code {
			t.Errorf("%s: got error code %q, want %q", c.name, got, c.code)
		}
	}
}

func TestNormalizeLineAttributes_AdvanceFundedCost(t *testing.T) {
	in := LineAttributes{
		FundedBy: FundedByAgencyAdvance, Channel: " mobile_money ", ChannelDetail: "Wave",
		RecipientType: RecipientVendor, RecipientName: " Jardinier ",
	}
	got, err := NormalizeLineAttributes(in, ExpenseBearerOwner)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Purpose != PurposeOwnerCost || got.FundedBy != FundedByAgencyAdvance {
		t.Errorf("an advance-funded works cost stays an owner cost: got %q/%q", got.Purpose, got.FundedBy)
	}
	if got.Channel != "mobile_money" || got.RecipientName != "Jardinier" {
		t.Errorf("expected trimmed channel and recipient, got %q %q", got.Channel, got.RecipientName)
	}
}

func TestExpenseCategory_CostType(t *testing.T) {
	cases := map[ExpenseCategory]CostType{
		CategoryRepair: CostTypeWorks, CategoryMaintenance: CostTypeWorks,
		CategorySecurity: CostTypeService, CategoryCleaning: CostTypeService, CategoryGardening: CostTypeService,
		CategoryUtilities: CostTypeUtilities, CategoryPropertyTax: CostTypeTax, CategoryLandTax: CostTypeTax,
		CategoryLegal: CostTypeLegal, CategoryOther: CostTypeOther,
	}
	for cat, want := range cases {
		if got := cat.CostType(); got != want {
			t.Errorf("%s: got %q, want %q", cat, got, want)
		}
	}
}

func TestNewExpense_SetsLineDefaults(t *testing.T) {
	m, _ := sharedDomain.NewMoney(1000, "XOF")
	e, err := NewExpense(sharedDomain.NewID(), sharedDomain.NewID(), CategoryRepair, "Plomberie", m,
		ExpenseBearerOwner, ExpenseSourceManual, time.Now().UTC())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if e.Purpose != PurposeOwnerCost || e.FundedBy != FundedByOwnerFunds {
		t.Errorf("got %q/%q", e.Purpose, e.FundedBy)
	}
	if err := e.SetLineAttributes(LineAttributes{Purpose: PurposeAgencyCost}); domainErrType(err) != "purpose_bearer_mismatch" {
		t.Errorf("expected purpose_bearer_mismatch, got %v", err)
	}
}
