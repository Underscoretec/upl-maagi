package persona

import "testing"

// The persona route policy keeps the renter and owner portals exactly as the former hardcoded
// allowlists did (minus the renter's access to the agency maintenance routes) and gives vendors nothing.
func TestAllowRoute_PersonaGrants(t *testing.T) {
	renter := []string{"Renter", "renter"}
	owner := []string{"Property Owner", "property_owner"}
	vendor := []string{"Vendor", "vendor"}
	staff := []string{"Agency Admin", "agency_admin"}

	cases := []struct {
		name   string
		roles  []string
		method string
		path   string
		want   bool
	}{
		{"renter: own leases", renter, "GET", "/api/v1/renters/me/leases", true},
		{"renter: own profile", renter, "GET", "/api/v1/renters/me", true},
		{"renter: submit maintenance", renter, "POST", "/api/v1/renters/me/maintenance", true},
		{"renter: rate maintenance", renter, "PUT", "/api/v1/renters/me/maintenance/abc/rating", true},
		{"renter: statements", renter, "GET", "/api/v1/renter-statements/me", true},
		{"renter: accept invitation", renter, "POST", "/api/v1/rental/invitations/accept", true},
		{"renter: realtime", renter, "GET", "/api/v1/realtime/sse", true},
		{"renter: file download", renter, "GET", "/api/v1/files/f1/download", true},
		{"renter: file upload refused", renter, "POST", "/api/v1/files/f1/upload", false},
		{"renter: agency maintenance list refused", renter, "GET", "/api/v1/maintenance/requests", false},
		{"renter: agency maintenance create refused", renter, "POST", "/api/v1/maintenance/requests", false},
		{"renter: agency leases refused", renter, "GET", "/api/v1/leases", false},
		{"renter: another renter refused", renter, "GET", "/api/v1/renters/123", false},
		{"renter: owner portal refused", renter, "GET", "/api/v1/owners/me/properties", false},
		{"owner: own portal", owner, "GET", "/api/v1/owners/me/statements", true},
		{"owner: notifications", owner, "PUT", "/api/v1/notifications/n1/read", true},
		{"owner: agency owners list refused", owner, "GET", "/api/v1/owners", false},
		{"owner: renter portal refused", owner, "GET", "/api/v1/renters/me/leases", false},
		{"vendor: maintenance refused", vendor, "GET", "/api/v1/maintenance/requests", false},
		{"vendor: work orders refused", vendor, "GET", "/api/v1/maintenance/work-orders", false},
		{"vendor: notifications refused", vendor, "GET", "/api/v1/notifications", false},
		{"staff: not decided here", staff, "DELETE", "/api/v1/leases/1", true},
		{"renter+vendor: renter portal kept", append(renter, vendor...), "GET", "/api/v1/renters/me/leases", true},
		{"renter+vendor: agency routes still refused", append(renter, vendor...), "GET", "/api/v1/maintenance/requests", false},
	}
	for _, tc := range cases {
		if got := AllowRoute(tc.roles, tc.path, tc.method); got != tc.want {
			t.Errorf("%s: %s %s → %v, want %v", tc.name, tc.method, tc.path, got, tc.want)
		}
	}
}

func TestCanSignIn(t *testing.T) {
	cases := []struct {
		roles []string
		want  bool
	}{
		{[]string{"Vendor", "vendor"}, false},                     // no grants yet: no token
		{[]string{"Service Provider", "service_provider"}, false}, // vendor alias
		{[]string{"Renter", "renter"}, true},                      // renter portal
		{[]string{"Property Owner", "property_owner"}, true},      // owner portal
		{[]string{"vendor", "renter"}, true},                      // any granted persona
		{[]string{"vendor", "agency_admin"}, true},                // staff are not restricted here
		{[]string{"agency_admin"}, true},
		{nil, true},
	}
	for _, tc := range cases {
		if got := CanSignIn(tc.roles); got != tc.want {
			t.Errorf("CanSignIn(%v) = %v, want %v", tc.roles, got, tc.want)
		}
	}
}

func TestBuild_RejectsABrokenPolicy(t *testing.T) {
	if _, err := buildPersonaEnforcer(personaModelConf, []byte("personas: [")); err == nil {
		t.Fatal("an unparsable policy must fail (and the callers then deny personas)")
	}
	if _, err := buildPersonaEnforcer(personaModelConf, []byte("personas:\n  renter:\n    - { path: /x }\n")); err == nil {
		t.Fatal("a grant without methods must fail")
	}
}
