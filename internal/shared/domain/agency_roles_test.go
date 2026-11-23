package domain

import "testing"

func TestIsAgencyAdminRole(t *testing.T) {
	for _, r := range []string{"agency_admin", "Agency Administrator", "Agency Admin", "agency_owner", "Agency Owner"} {
		if !IsAgencyAdminRole(r) {
			t.Errorf("%q should have agency administration rights", r)
		}
	}
	for _, r := range []string{"agency_manager", "agency_staff", "finance_manager", "system_admin", "renter", ""} {
		if IsAgencyAdminRole(r) {
			t.Errorf("%q must not have agency administration rights", r)
		}
	}
}
