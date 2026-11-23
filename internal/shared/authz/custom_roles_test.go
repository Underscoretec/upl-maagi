package authz

import "testing"

// These tests exercise Casbin enforcement for CUSTOM, agency-created roles —
// roles that are NOT in the seeded template catalog but are provisioned per
// tenant (via RoleTemplateService / the role-management UI) with an
// agency-chosen permission set. The enforcer must:
//   - grant exactly the role's permissions, in that agency's tenant domain;
//   - deny anything not granted (clean deny, ok=true);
//   - keep each agency's roles isolated to its own tenant domain, even when two
//     agencies pick the SAME role slug with DIFFERENT permissions;
//   - honour custom role hierarchy (a custom role inheriting a base role);
//   - keep a data-scope qualifier (:own) non-deciding, matching the live oracle.
//
// The catalog here mirrors what RepoCatalogLoader.Load() would materialise from
// identity for custom roles: one RolePolicy per (role, tenant) with the
// role's flattened permission slugs and Domain = the tenant UUID.

// loadShadow builds a non-nil, enabled shadow from an explicit custom catalog.
func loadShadow(t *testing.T, policies []RolePolicy) *Shadow {
	t.Helper()
	s := NewShadow(&captureLogger{})
	if err := s.Load(policies); err != nil {
		t.Fatalf("Load custom catalog: %v", err)
	}
	if !s.Enabled() {
		t.Fatal("shadow should be enabled after Load")
	}
	return s
}

// TestCustomRole_GrantsAndDenies: a custom role grants exactly its permission
// set within its own tenant, and cleanly denies everything else.
func TestCustomRole_GrantsAndDenies(t *testing.T) {
	// "billing_clerk" is a custom role agency A (tenant T1) created with a
	// bespoke financial permission set.
	s := loadShadow(t, []RolePolicy{
		{RoleSlug: "billing_clerk", Domain: "T1", PermissionSlugs: []string{"invoices:read", "invoices:write", "payments:read"}},
	})
	t.Cleanup(s.Close)

	cases := []struct {
		resource, action string
		wantAllow        bool
	}{
		{"invoices", "read", true},
		{"invoices", "write", true},
		{"payments", "read", true},
		{"invoices", "delete", false}, // action not granted
		{"payments", "write", false},  // action not granted
		{"properties", "read", false}, // resource not granted at all
	}
	for _, tc := range cases {
		allow, ok := s.Decide([]string{"billing_clerk"}, tc.resource, tc.action, "", "T1")
		if !ok {
			t.Fatalf("%s:%s expected a decision (ok=true), got ok=false", tc.resource, tc.action)
		}
		if allow != tc.wantAllow {
			t.Errorf("billing_clerk %s:%s in T1 = allow %v, want %v", tc.resource, tc.action, allow, tc.wantAllow)
		}
	}
}

// TestCustomRole_TenantIsolation: a custom role's grants apply ONLY in the tenant
// that defined it — the same role in another tenant grants nothing.
func TestCustomRole_TenantIsolation(t *testing.T) {
	s := loadShadow(t, []RolePolicy{
		{RoleSlug: "billing_clerk", Domain: "T1", PermissionSlugs: []string{"invoices:read"}},
	})
	t.Cleanup(s.Close)

	if allow, ok := s.Decide([]string{"billing_clerk"}, "invoices", "read", "", "T1"); !allow || !ok {
		t.Fatalf("billing_clerk invoices:read in own tenant T1 = (allow=%v, ok=%v), want (true, true)", allow, ok)
	}
	// Same role slug + granted permission, but a foreign tenant domain: denied.
	if allow, ok := s.Decide([]string{"billing_clerk"}, "invoices", "read", "", "T2"); allow || !ok {
		t.Fatalf("billing_clerk invoices:read in foreign tenant T2 = (allow=%v, ok=%v), want (false, true)", allow, ok)
	}
}

// TestCustomRole_SameSlugDifferentAgencies is the key property for agency-defined
// roles: two agencies independently create a role with the SAME slug but
// DIFFERENT permission sets. Casbin's domain column must keep them from bleeding
// into each other — each decision is scoped to the requesting tenant.
func TestCustomRole_SameSlugDifferentAgencies(t *testing.T) {
	s := loadShadow(t, []RolePolicy{
		// Agency A (T1): "office_manager" manages properties.
		{RoleSlug: "office_manager", Domain: "T1", PermissionSlugs: []string{"properties:read", "properties:write"}},
		// Agency B (T2): "office_manager" (same slug!) manages expenses instead.
		{RoleSlug: "office_manager", Domain: "T2", PermissionSlugs: []string{"expenses:read", "expenses:write"}},
	})
	t.Cleanup(s.Close)

	// In T1 the role grants properties, NOT expenses.
	if allow, _ := s.Decide([]string{"office_manager"}, "properties", "write", "", "T1"); !allow {
		t.Error("T1 office_manager should have properties:write")
	}
	if allow, _ := s.Decide([]string{"office_manager"}, "expenses", "read", "", "T1"); allow {
		t.Error("T1 office_manager must NOT inherit agency B's expenses:read")
	}
	// In T2 it is the mirror image.
	if allow, _ := s.Decide([]string{"office_manager"}, "expenses", "write", "", "T2"); !allow {
		t.Error("T2 office_manager should have expenses:write")
	}
	if allow, _ := s.Decide([]string{"office_manager"}, "properties", "read", "", "T2"); allow {
		t.Error("T2 office_manager must NOT inherit agency A's properties:read")
	}
}

// TestCustomRole_Hierarchy: a custom role that inherits a base role gets the
// base role's permissions (via the g grouping line) plus its own — all within
// the same tenant domain.
func TestCustomRole_Hierarchy(t *testing.T) {
	s := loadShadow(t, []RolePolicy{
		// Base role in T1.
		{RoleSlug: "agent", Domain: "T1", PermissionSlugs: []string{"leases:read"}},
		// Custom role in T1 that extends "agent" with an extra capability.
		{RoleSlug: "senior_agent", Domain: "T1", ParentSlug: "agent", PermissionSlugs: []string{"leases:write"}},
	})
	t.Cleanup(s.Close)

	// Own permission.
	if allow, _ := s.Decide([]string{"senior_agent"}, "leases", "write", "", "T1"); !allow {
		t.Error("senior_agent should have its own leases:write")
	}
	// Inherited permission.
	if allow, _ := s.Decide([]string{"senior_agent"}, "leases", "read", "", "T1"); !allow {
		t.Error("senior_agent should inherit leases:read from agent")
	}
	// Neither role grants delete.
	if allow, ok := s.Decide([]string{"senior_agent"}, "leases", "delete", "", "T1"); allow || !ok {
		t.Errorf("senior_agent leases:delete = (allow=%v, ok=%v), want (false, true)", allow, ok)
	}
	// Inheritance does not leak across tenants: senior_agent in T2 inherits nothing.
	if allow, _ := s.Decide([]string{"senior_agent"}, "leases", "read", "", "T2"); allow {
		t.Error("senior_agent in foreign tenant T2 must not inherit T1's grants")
	}
}

// TestCustomRole_ScopeNonDeciding: a custom permission carrying a data-scope
// qualifier (:own) still decides on (resource, action) alone — scope is
// non-deciding in this phase, matching the live oracle (HasPermission ignores
// scope). A scoped grant therefore allows both scope-less and scoped requests.
func TestCustomRole_ScopeNonDeciding(t *testing.T) {
	s := loadShadow(t, []RolePolicy{
		{RoleSlug: "field_agent", Domain: "T1", PermissionSlugs: []string{"properties:read:own"}},
	})
	t.Cleanup(s.Close)

	if allow, _ := s.Decide([]string{"field_agent"}, "properties", "read", "", "T1"); !allow {
		t.Error("scoped grant properties:read:own should allow a scope-less properties:read")
	}
	if allow, _ := s.Decide([]string{"field_agent"}, "properties", "read", "own", "T1"); !allow {
		t.Error("scoped grant properties:read:own should allow properties:read scope=own")
	}
	if allow, _ := s.Decide([]string{"field_agent"}, "properties", "write", "", "T1"); allow {
		t.Error("properties:read:own must not grant properties:write")
	}
}

// TestCustomRole_EnforcedViaDecideGlobal exercises the exact process-global seam
// the middleware calls (DecideGlobal), with enforcement flipped ON, for a custom
// agency role — the end-to-end shape of the Phase-2 flip for custom roles.
func TestCustomRole_EnforcedViaDecideGlobal(t *testing.T) {
	prevEnforce := EnforceEnabledGlobal()
	prevShadow := GlobalShadow()
	t.Cleanup(func() {
		SetEnforceEnabled(prevEnforce)
		SetGlobalShadow(prevShadow)
	})

	s := loadShadow(t, []RolePolicy{
		{RoleSlug: "billing_clerk", Domain: "T1", PermissionSlugs: []string{"invoices:read"}},
	})
	t.Cleanup(s.Close)
	SetGlobalShadow(s)
	SetEnforceEnabled(true)

	if allow, ok := DecideGlobal([]string{"billing_clerk"}, "invoices", "read", "", "T1"); !allow || !ok {
		t.Fatalf("enforced custom role granted = (allow=%v, ok=%v), want (true, true)", allow, ok)
	}
	if allow, ok := DecideGlobal([]string{"billing_clerk"}, "invoices", "delete", "", "T1"); allow || !ok {
		t.Fatalf("enforced custom role not-granted = (allow=%v, ok=%v), want (false, true)", allow, ok)
	}
	if allow, ok := DecideGlobal([]string{"billing_clerk"}, "invoices", "read", "", "T2"); allow || !ok {
		t.Fatalf("enforced custom role cross-tenant = (allow=%v, ok=%v), want (false, true)", allow, ok)
	}
}
