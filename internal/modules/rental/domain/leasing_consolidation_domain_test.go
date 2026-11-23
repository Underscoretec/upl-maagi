package domain

import (
	"testing"
	"time"

	"maagi/internal/shared/domain"
)

// Leasing consolidation — domain mechanism:
//   - DepositCustody value type + refund guard
//   - computed lease sub-states
//   - Upcoming renter state

func TestDepositCustody_IsValidAndAgencyHeld(t *testing.T) {
	cases := []struct {
		val        DepositCustody
		valid      bool
		agencyHeld bool
	}{
		{DepositHeldByAgency, true, true},
		{DepositHeldByOwner, true, false},
		{DepositPreviouslySatisfied, true, false},
		{DepositNoneRequired, true, false},
		{DepositCustody("bogus"), false, false},
	}
	for _, c := range cases {
		if got := c.val.IsValid(); got != c.valid {
			t.Errorf("%q IsValid()=%v want %v", c.val, got, c.valid)
		}
		if got := c.val.IsAgencyHeld(); got != c.agencyHeld {
			t.Errorf("%q IsAgencyHeld()=%v want %v", c.val, got, c.agencyHeld)
		}
	}
}

func TestDefaultDepositCustody(t *testing.T) {
	if got := DefaultDepositCustody(0); got != DepositNoneRequired {
		t.Errorf("DefaultDepositCustody(0)=%q want %q", got, DepositNoneRequired)
	}
	if got := DefaultDepositCustody(150000); got != DepositHeldByAgency {
		t.Errorf("DefaultDepositCustody(150000)=%q want %q", got, DepositHeldByAgency)
	}
}

func TestDepositCustody_ScanValue(t *testing.T) {
	var d DepositCustody
	if err := d.Scan(nil); err != nil || d != DepositHeldByAgency {
		t.Fatalf("Scan(nil)=%v,%q want held_by_agency", err, d)
	}
	if err := d.Scan("held_by_owner"); err != nil || d != DepositHeldByOwner {
		t.Fatalf("Scan(held_by_owner)=%v,%q", err, d)
	}
	if err := d.Scan("nonsense"); err == nil {
		t.Fatalf("Scan(nonsense) should error")
	}
	v, err := DepositHeldByOwner.Value()
	if err != nil || v.(string) != "held_by_owner" {
		t.Fatalf("Value()=%v,%v", v, err)
	}
	// empty normalizes to the default on write
	v, err = DepositCustody("").Value()
	if err != nil || v.(string) != string(DepositHeldByAgency) {
		t.Fatalf("empty Value()=%v,%v want held_by_agency", v, err)
	}
}

// GetRefundableAmount must only include the deposit when it is both refundable
// AND agency-held.
func TestGetRefundableAmount_CustodyGuard(t *testing.T) {
	mk := func(custody DepositCustody, refundable bool) *Lease {
		return &Lease{
			MonthlyRent:     domain.Money{Amount: 200000, Currency: "XOF"},
			SecurityDeposit: domain.Money{Amount: 400000, Currency: "XOF"},
			DepositCustody:  custody,
			LeaseTerms:      LeaseTerms{SecurityDepositRefundable: refundable},
		}
	}
	cases := []struct {
		name    string
		lease   *Lease
		wantAmt int64
	}{
		{"agency-held refundable → included", mk(DepositHeldByAgency, true), 400000},
		{"agency-held not-refundable → excluded", mk(DepositHeldByAgency, false), 0},
		{"owner-held refundable → excluded (agency never held it)", mk(DepositHeldByOwner, true), 0},
		{"previously-satisfied refundable → excluded", mk(DepositPreviouslySatisfied, true), 0},
		{"none-required refundable → excluded", mk(DepositNoneRequired, true), 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := c.lease.GetRefundableAmount(); got.Amount != c.wantAmt {
				t.Errorf("GetRefundableAmount()=%d want %d", got.Amount, c.wantAmt)
			}
		})
	}
}

func TestComputeSubState(t *testing.T) {
	signed := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	grandfathered := time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)

	cases := []struct {
		name             string
		lease            *Lease
		firstPaymentPaid bool
		want             LeaseSubState
	}{
		{"draft unsigned → ready_for_signature", &Lease{Status: LeaseStatusDraft}, false, LeaseSubStateReadyForSignature},
		{"pending unsigned → ready_for_signature", &Lease{Status: LeaseStatusPending}, false, LeaseSubStateReadyForSignature},
		{"signed unpaid → awaiting_initial_payment", &Lease{Status: LeaseStatusPending, SignedDate: &signed}, false, LeaseSubStateAwaitingInitialPayment},
		{"signed paid → ready_to_activate", &Lease{Status: LeaseStatusPending, SignedDate: &signed}, true, LeaseSubStateReadyToActivate},
		{"signed grandfathered unpaid → ready_to_activate", &Lease{Status: LeaseStatusDraft, SignedDate: &signed, ImportGrandfatheredAt: &grandfathered}, false, LeaseSubStateReadyToActivate},
		{"active → active", &Lease{Status: LeaseStatusActive}, false, LeaseSubStateActive},
		{"terminated → terminated", &Lease{Status: LeaseStatusTerminated}, true, LeaseSubStateTerminated},
		{"cancelled → cancelled", &Lease{Status: LeaseStatusCancelled}, false, LeaseSubStateCancelled},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := c.lease.ComputeSubState(c.firstPaymentPaid); got != c.want {
				t.Errorf("ComputeSubState(%v)=%q want %q", c.firstPaymentPaid, got, c.want)
			}
		})
	}
}

func TestRenterStatusUpcoming(t *testing.T) {
	if !RenterStatusUpcoming.IsValid() {
		t.Fatal("RenterStatusUpcoming should be valid")
	}
	rp := &Renter{}
	// Upcoming → Active is allowed (activation derives Active).
	if !rp.isValidStatusTransition(RenterStatusUpcoming, RenterStatusActive) {
		t.Error("upcoming→active should be allowed")
	}
	// Upcoming → Former is allowed (lease cancelled before activation).
	if !rp.isValidStatusTransition(RenterStatusUpcoming, RenterStatusFormer) {
		t.Error("upcoming→former should be allowed")
	}
	// Active → Upcoming is NOT allowed (no going back).
	if rp.isValidStatusTransition(RenterStatusActive, RenterStatusUpcoming) {
		t.Error("active→upcoming should NOT be allowed")
	}
}
