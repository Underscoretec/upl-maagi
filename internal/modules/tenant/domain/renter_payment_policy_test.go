package domain

import "testing"

func boolPtr(b bool) *bool { return &b }

func TestRenterPaymentPolicy_DefaultsOn(t *testing.T) {
	var s TenantSettings // nil pointers → inherit platform default
	if !s.AllowPartialPayments() {
		t.Error("partial payments must default ON when unset")
	}
	if !s.AllowOverpayment() {
		t.Error("overpayment must default ON when unset")
	}
}

func TestRenterPaymentPolicy_AgencyOptOut(t *testing.T) {
	s := TenantSettings{RenterPayment: RenterPaymentPolicy{
		AllowPartialPayments: boolPtr(false),
		AllowOverpayment:     boolPtr(false),
	}}
	if s.AllowPartialPayments() {
		t.Error("explicit false must disable partial payments")
	}
	if s.AllowOverpayment() {
		t.Error("explicit false must disable overpayment")
	}
}

func TestRenterPaymentPolicy_ExplicitOn(t *testing.T) {
	s := TenantSettings{RenterPayment: RenterPaymentPolicy{
		AllowPartialPayments: boolPtr(true),
		AllowOverpayment:     boolPtr(true),
	}}
	if !s.AllowPartialPayments() || !s.AllowOverpayment() {
		t.Error("explicit true must keep both allowed")
	}
}
