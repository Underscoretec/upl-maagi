package services

import (
	"testing"

	rentalDomain "maagi/internal/modules/rental/domain"
)

func TestReservesUnit_OnlyLeasesStillToStart(t *testing.T) {
	cases := map[rentalDomain.LeaseStatus]bool{
		rentalDomain.LeaseStatusDraft:      true,
		rentalDomain.LeaseStatusPending:    true,
		rentalDomain.LeaseStatusTerminated: false, // an imported past tenancy
		rentalDomain.LeaseStatusExpired:    false,
		rentalDomain.LeaseStatusCancelled:  false,
		rentalDomain.LeaseStatusRenewed:    false,
	}
	for status, want := range cases {
		if got := reservesUnit(status); got != want {
			t.Errorf("reservesUnit(%s) = %v, want %v", status, got, want)
		}
	}
}
