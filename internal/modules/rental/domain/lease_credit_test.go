package domain_test

import (
	"errors"
	"testing"

	"maagi/internal/modules/rental/domain"
	sharedDomain "maagi/internal/shared/domain"
)

const receipt1 = "11111111-1111-1111-1111-111111111111"
const receipt2 = "22222222-2222-2222-2222-222222222222"

// TestLease_HoldCredit_FreshLease — first call on a lease with no
// CreditBalance creates the struct with the right amount + receipt audit.
func TestLease_HoldCredit_FreshLease(t *testing.T) {
	l := &domain.Lease{}
	if err := l.HoldCredit(sharedDomain.Money{Amount: 100000, Currency: "XOF"}, receipt1); err != nil {
		t.Fatalf("HoldCredit on fresh lease: %v", err)
	}
	if l.CreditBalance == nil {
		t.Fatal("CreditBalance still nil after HoldCredit")
	}
	if l.CreditBalance.Amount.Amount != 100000 || l.CreditBalance.Amount.Currency != "XOF" {
		t.Errorf("CreditBalance.Amount = %+v, want 100000 XOF", l.CreditBalance.Amount)
	}
	if len(l.CreditBalance.SourceReceiptIDs) != 1 || l.CreditBalance.SourceReceiptIDs[0] != receipt1 {
		t.Errorf("SourceReceiptIDs = %v, want [%q]", l.CreditBalance.SourceReceiptIDs, receipt1)
	}
}

// TestLease_HoldCredit_Accumulates — second hold with same currency adds to
// the existing amount and appends the receipt ID.
func TestLease_HoldCredit_Accumulates(t *testing.T) {
	l := &domain.Lease{}
	_ = l.HoldCredit(sharedDomain.Money{Amount: 100000, Currency: "XOF"}, receipt1)
	if err := l.HoldCredit(sharedDomain.Money{Amount: 50000, Currency: "XOF"}, receipt2); err != nil {
		t.Fatalf("second HoldCredit: %v", err)
	}
	if l.CreditBalance.Amount.Amount != 150000 {
		t.Errorf("accumulated amount = %d, want 150000", l.CreditBalance.Amount.Amount)
	}
	if len(l.CreditBalance.SourceReceiptIDs) != 2 {
		t.Errorf("SourceReceiptIDs len = %d, want 2", len(l.CreditBalance.SourceReceiptIDs))
	}
}

// TestLease_HoldCredit_RejectsCurrencyMismatch — cross-currency overlap is
// not supported. The hold must fail loudly.
func TestLease_HoldCredit_RejectsCurrencyMismatch(t *testing.T) {
	l := &domain.Lease{}
	_ = l.HoldCredit(sharedDomain.Money{Amount: 100000, Currency: "XOF"}, receipt1)
	err := l.HoldCredit(sharedDomain.Money{Amount: 50, Currency: "USD"}, receipt2)
	if err == nil {
		t.Fatal("expected ErrCreditCurrencyMismatch, got nil")
	}
	if !errors.Is(err, domain.ErrCreditCurrencyMismatch) {
		t.Errorf("expected ErrCreditCurrencyMismatch, got: %v", err)
	}
	// Balance must be untouched.
	if l.CreditBalance.Amount.Amount != 100000 {
		t.Errorf("balance was mutated despite error: %d", l.CreditBalance.Amount.Amount)
	}
}

// TestLease_HoldCredit_RejectsInvalidInputs — empty receipt ID and
// non-positive amounts are programmer errors that must surface.
func TestLease_HoldCredit_RejectsInvalidInputs(t *testing.T) {
	l := &domain.Lease{}
	if err := l.HoldCredit(sharedDomain.Money{Amount: 100000, Currency: "XOF"}, ""); err == nil {
		t.Error("expected error on empty receipt ID")
	}
	if err := l.HoldCredit(sharedDomain.Money{Amount: 0, Currency: "XOF"}, receipt1); err == nil {
		t.Error("expected error on zero amount")
	}
	if err := l.HoldCredit(sharedDomain.Money{Amount: -100, Currency: "XOF"}, receipt1); err == nil {
		t.Error("expected error on negative amount")
	}
}

// TestLease_DrainCredit_ExactAmount — drain returns the requested amount
// when fully available; balance reduces, fully drains to nil.
func TestLease_DrainCredit_ExactAmount(t *testing.T) {
	l := &domain.Lease{}
	_ = l.HoldCredit(sharedDomain.Money{Amount: 100000, Currency: "XOF"}, receipt1)

	drained, err := l.DrainCredit(sharedDomain.Money{Amount: 100000, Currency: "XOF"})
	if err != nil {
		t.Fatalf("DrainCredit: %v", err)
	}
	if drained.Amount != 100000 {
		t.Errorf("drained = %d, want 100000", drained.Amount)
	}
	if l.CreditBalance != nil {
		t.Errorf("CreditBalance should be nil after full drain, got %+v", l.CreditBalance)
	}
}

// TestLease_DrainCredit_PartialAmount — drain less than available; balance
// reduces but stays non-nil.
func TestLease_DrainCredit_PartialAmount(t *testing.T) {
	l := &domain.Lease{}
	_ = l.HoldCredit(sharedDomain.Money{Amount: 100000, Currency: "XOF"}, receipt1)

	drained, err := l.DrainCredit(sharedDomain.Money{Amount: 30000, Currency: "XOF"})
	if err != nil {
		t.Fatalf("DrainCredit: %v", err)
	}
	if drained.Amount != 30000 {
		t.Errorf("drained = %d, want 30000", drained.Amount)
	}
	if l.CreditBalance == nil || l.CreditBalance.Amount.Amount != 70000 {
		t.Errorf("remaining balance wrong: %+v", l.CreditBalance)
	}
}

// TestLease_DrainCredit_ExceedsBalance — request more than available.
// Returns the available amount AND ErrCreditExceedsBalance so the caller
// knows to log the shortfall. Balance becomes nil regardless.
func TestLease_DrainCredit_ExceedsBalance(t *testing.T) {
	l := &domain.Lease{}
	_ = l.HoldCredit(sharedDomain.Money{Amount: 100000, Currency: "XOF"}, receipt1)

	drained, err := l.DrainCredit(sharedDomain.Money{Amount: 150000, Currency: "XOF"})
	if err == nil {
		t.Fatal("expected ErrCreditExceedsBalance, got nil")
	}
	if !errors.Is(err, domain.ErrCreditExceedsBalance) {
		t.Errorf("expected ErrCreditExceedsBalance, got: %v", err)
	}
	if drained.Amount != 100000 {
		t.Errorf("drained = %d, want 100000 (available amount)", drained.Amount)
	}
	if l.CreditBalance != nil {
		t.Errorf("CreditBalance should be nil after over-drain, got %+v", l.CreditBalance)
	}
}

// TestLease_DrainCredit_NoCredit — drain on a lease with no balance is a
// no-op: returns zero Money, no error.
func TestLease_DrainCredit_NoCredit(t *testing.T) {
	l := &domain.Lease{}
	drained, err := l.DrainCredit(sharedDomain.Money{Amount: 100000, Currency: "XOF"})
	if err != nil {
		t.Fatalf("DrainCredit on empty: %v", err)
	}
	if drained.Amount != 0 {
		t.Errorf("drained = %d, want 0", drained.Amount)
	}
	if l.CreditBalance != nil {
		t.Errorf("CreditBalance should still be nil, got %+v", l.CreditBalance)
	}
}

// TestLease_DrainCredit_RejectsCurrencyMismatch — same rule as HoldCredit.
func TestLease_DrainCredit_RejectsCurrencyMismatch(t *testing.T) {
	l := &domain.Lease{}
	_ = l.HoldCredit(sharedDomain.Money{Amount: 100000, Currency: "XOF"}, receipt1)

	_, err := l.DrainCredit(sharedDomain.Money{Amount: 50, Currency: "USD"})
	if err == nil {
		t.Fatal("expected ErrCreditCurrencyMismatch, got nil")
	}
	if !errors.Is(err, domain.ErrCreditCurrencyMismatch) {
		t.Errorf("expected ErrCreditCurrencyMismatch, got: %v", err)
	}
}
