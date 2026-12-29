package domain

import (
	"testing"

	sharedDomain "maagi/internal/shared/domain"
)

func TestOwnerAdvance_Reject_ClearsOutstanding(t *testing.T) {
	a := &OwnerAdvance{
		AggregateRoot:     sharedDomain.NewAggregateRoot(sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()),
		PrincipalAmount:   sharedDomain.Money{Amount: 500000, Currency: "XOF"},
		OutstandingAmount: sharedDomain.Money{Amount: 500000, Currency: "XOF"},
		Currency:          "XOF",
		Status:            AdvanceRequested,
	}
	if err := a.Reject(sharedDomain.NewID(), "not eligible"); err != nil {
		t.Fatal(err)
	}
	if a.Status != AdvanceRejected {
		t.Fatalf("status = %v", a.Status)
	}
	if a.OutstandingAmount.Amount != 0 || a.OutstandingAmount.Currency != "XOF" {
		t.Errorf("outstanding = %+v, want 0 XOF", a.OutstandingAmount)
	}
	if a.PrincipalAmount.Amount != 500000 {
		t.Errorf("principal must be kept, got %d", a.PrincipalAmount.Amount)
	}
}
