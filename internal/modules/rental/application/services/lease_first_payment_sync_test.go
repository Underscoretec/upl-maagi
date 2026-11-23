package services

import (
	"context"
	"testing"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
)

func writeValue(w *fakeEntityWriter, key string) (string, bool) {
	for _, x := range w.last {
		if x.Key == key {
			return string(x.Value), x.Value != nil
		}
	}
	return "", false
}

// Per-lease first-payment inputs are written to the store even when the payment profile inherits.
func TestSyncLeaseOverridesToStore_FirstPaymentInputs(t *testing.T) {
	ctx, tenant := context.Background(), domain.NewID()

	t.Run("inputs only → one write with the values", func(t *testing.T) {
		w := &fakeEntityWriter{}
		s := &LeaseService{entityConfigWriter: w}
		lease := &rentalDomain.Lease{ID: domain.NewID(), Settings: &rentalDomain.LeaseSettings{
			FirstPayment: &rentalDomain.FirstPaymentInputs{FeeAmounts: map[string]int64{"key_money": 500000}, Skip: true},
		}}
		s.syncLeaseOverridesToStore(ctx, lease, tenant)
		if w.calls != 1 {
			t.Fatalf("calls=%d, want 1", w.calls)
		}
		if v, ok := writeValue(w, rentalDomain.KeyFirstPaymentFeeAmounts); !ok || v != `{"key_money":500000}` {
			t.Errorf("fee_amounts write = %q (set=%v)", v, ok)
		}
		if v, ok := writeValue(w, rentalDomain.KeyFirstPaymentSkip); !ok || v != "true" {
			t.Errorf("skip write = %q (set=%v)", v, ok)
		}
		if _, ok := writeValue(w, rentalDomain.KeyFirstPaymentFeeQuantities); ok {
			t.Errorf("fee_quantities must be a clear when unset")
		}
	})

	t.Run("explicit empty inputs → clears are written", func(t *testing.T) {
		w := &fakeEntityWriter{}
		s := &LeaseService{entityConfigWriter: w}
		lease := &rentalDomain.Lease{ID: domain.NewID(), Settings: &rentalDomain.LeaseSettings{FirstPayment: &rentalDomain.FirstPaymentInputs{}}}
		s.syncLeaseOverridesToStore(ctx, lease, tenant)
		if w.calls != 1 {
			t.Fatalf("calls=%d, want 1 (an explicit clear must reach an existing row)", w.calls)
		}
		for _, k := range []string{rentalDomain.KeyFirstPaymentFeeQuantities, rentalDomain.KeyFirstPaymentFeeAmounts, rentalDomain.KeyFirstPaymentSkip} {
			if _, ok := writeValue(w, k); ok {
				t.Errorf("%s should be cleared", k)
			}
		}
	})

	t.Run("no inputs and inherited profile → no write", func(t *testing.T) {
		w := &fakeEntityWriter{}
		s := &LeaseService{entityConfigWriter: w}
		s.syncLeaseOverridesToStore(ctx, &rentalDomain.Lease{ID: domain.NewID(), Settings: &rentalDomain.LeaseSettings{}}, tenant)
		if w.calls != 0 {
			t.Fatalf("calls=%d, want 0", w.calls)
		}
	})
}

func TestCarryFirstPaymentClear(t *testing.T) {
	prev := &rentalDomain.LeaseSettings{FirstPayment: &rentalDomain.FirstPaymentInputs{Skip: true}}
	next := &rentalDomain.LeaseSettings{}
	carryFirstPaymentClear(prev, next)
	if next.FirstPayment == nil || next.FirstPayment.Skip {
		t.Fatalf("dropping inputs on update must carry an empty FirstPayment, got %+v", next.FirstPayment)
	}
	untouched := &rentalDomain.LeaseSettings{}
	carryFirstPaymentClear(&rentalDomain.LeaseSettings{}, untouched)
	if untouched.FirstPayment != nil {
		t.Fatalf("no previous inputs → nothing to clear")
	}
}

// Dropping a stored payment-profile override (e.g. back to the default deposit) clears it in the store.
func TestCarryFirstPaymentClear_DroppedPaymentProfileOverride_WritesClears(t *testing.T) {
	prev := &rentalDomain.LeaseSettings{PaymentProfile: &rentalDomain.PaymentProfile{
		FirstPayment: rentalDomain.FirstPaymentConfig{DepositMonths: 3},
	}}
	next := &rentalDomain.LeaseSettings{FirstPayment: &rentalDomain.FirstPaymentInputs{FeeQuantities: map[string]float64{"stamp_duty": 22}}}
	carryFirstPaymentClear(prev, next)
	if next.PaymentProfile == nil || !next.ClearStoredOverrides {
		t.Fatalf("a dropped payment-profile override must be carried as an explicit clear: %+v", next)
	}

	w := &fakeEntityWriter{}
	s := &LeaseService{entityConfigWriter: w}
	s.syncLeaseOverridesToStore(context.Background(), &rentalDomain.Lease{ID: domain.NewID(), Settings: &rentalDomain.LeaseSettings{
		PaymentProfile: &rentalDomain.PaymentProfile{}, ClearStoredOverrides: true,
	}}, domain.NewID())
	if w.calls != 1 {
		t.Fatalf("calls=%d, want 1 (the clears must reach the existing row)", w.calls)
	}
	if v, ok := writeValue(w, "billing.first_payment.security_deposit_months"); ok {
		t.Fatalf("deposit override must be cleared, got %s", v)
	}
	found := false
	for _, x := range w.last {
		if x.Key == "billing.first_payment.security_deposit_months" {
			found = true
		}
	}
	if !found {
		t.Fatal("the deposit key must be in the write set (as a clear)")
	}
}
