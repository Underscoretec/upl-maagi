package services

import (
	"errors"
	"testing"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
)

func TestValidateLeaseSettings_FirstPaymentInputs(t *testing.T) {
	if err := validateLeaseSettings(nil); err != nil {
		t.Fatalf("nil settings: %v", err)
	}
	if err := validateLeaseSettings(&rentalDomain.LeaseSettings{}); err != nil {
		t.Fatalf("settings without first_payment: %v", err)
	}
	err := validateLeaseSettings(&rentalDomain.LeaseSettings{FirstPayment: &rentalDomain.FirstPaymentInputs{
		FeeAmounts: map[string]int64{"key_money": -1},
	}})
	var de *domain.DomainError
	if !errors.As(err, &de) || de.Type != "INVALID_FIRST_PAYMENT_INPUTS" {
		t.Fatalf("want INVALID_FIRST_PAYMENT_INPUTS domain error, got %v", err)
	}
}
