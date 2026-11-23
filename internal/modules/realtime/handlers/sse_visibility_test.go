package handlers

import (
	"testing"

	"maagi/internal/modules/auth/interfaces/http/middleware"
)

func TestIsStaff_NotByLiteralRoleName(t *testing.T) {
	cases := []struct {
		claims middleware.UserClaims
		want   bool
	}{
		{middleware.UserClaims{Role: "Agency Administrator", Roles: []string{"Agency Administrator", "agency_admin"}}, true},
		{middleware.UserClaims{Role: "Property Agent", Roles: []string{"property_agent"}}, true},
		{middleware.UserClaims{Role: "Renter", Roles: []string{"Renter", "renter"}}, false},
		{middleware.UserClaims{Role: "Property Owner", Roles: []string{"property_owner"}}, false},
	}
	for _, tc := range cases {
		c := tc.claims
		if got := isStaff(&c); got != tc.want {
			t.Errorf("isStaff(%v) = %v, want %v", c.Roles, got, tc.want)
		}
	}
}

func TestMaintenanceEventVisible(t *testing.T) {
	ev := func(tenant, user, requestor string) map[string]interface{} {
		return map[string]interface{}{"tenant_id": tenant, "user_id": user, "payload": map[string]interface{}{"requestor_id": requestor}}
	}
	// A renter (user r1) files a request in tenant t1.
	filed := ev("t1", "r1", "r1")
	if !maintenanceEventVisible(filed, "t1", "staff-1", true) {
		t.Error("agency staff must see a renter's new request")
	}
	if maintenanceEventVisible(filed, "t2", "staff-2", true) {
		t.Error("another agency must not see it")
	}
	if !maintenanceEventVisible(filed, "t1", "r1", false) {
		t.Error("the renter sees their own request")
	}
	if !maintenanceEventVisible(ev("t1", "staff-1", "r1"), "t1", "r1", false) {
		t.Error("the renter sees staff updates on a request they filed")
	}
	if maintenanceEventVisible(filed, "t1", "r2", false) {
		t.Error("another renter must not see it")
	}
}
