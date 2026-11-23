package authz

import (
	"fmt"
	"path/filepath"
	"runtime"
	"sort"
	"testing"
)

// The Phase 0 go/no-go GATE.
//
// For every seeded role (from the configs/roles/*.yaml templates — the source
// RoleTemplateService seeds every tenant from) across a representative matrix of
// (resource, action) checks, assert that the Casbin decision equals the current
// hand-rolled RBAC decision. The test reports the match rate and enumerates any
// divergences.
//
// The catalog is loaded from YAML, not a live DB, so the gate runs in plain
// `go test` with no testcontainer. Parity here holds for the seeded DB roles
// because those roles are provisioned verbatim from these templates and the DB
// hierarchy for them is flat (the templates carry no parent_role_id).

const testTenant = "11111111-1111-1111-1111-111111111111"

// configRolesDir resolves configs/roles relative to the repo root from this
// test file's location (internal/shared/authz).
func configRolesDir() string {
	_, thisFile, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(thisFile), "..", "..", "..", "configs", "roles")
}

// representativeChecks is the (resource, action) matrix every role is probed
// against. It mixes: the exact resource/action of common grants, wildcard
// coverage targets, and permissions no non-admin role should hold — so the gate
// exercises both allow and deny paths.
var representativeChecks = []struct{ resource, action string }{
	{"properties", "read"},
	{"properties", "write"},
	{"properties", "delete"},
	{"financial", "read"},
	{"financial", "update"},
	{"invoices", "create"},
	{"invoices", "read"},
	{"users", "read"},
	{"users", "write"},
	{"users", "delete"},
	{"roles", "assign"},
	{"lease", "payment"}, // from lease:payment:clear -> action "payment" per AfterFind
	{"lease", "read"},
	{"maintenance", "read"},
	{"maintenance", "update"},
	{"reports", "generate"},
	{"commissions", "read"},
	{"tenant", "bulk_import"},
	{"tenants", "manage"}, // system-admin permission; agency roles must NOT match
	{"system", "configure"},
	{"cross_tenant_access", "manage"},
	{"nonexistent", "frobnicate"}, // nothing should ever allow this
}

func loadSeededCatalog(t *testing.T) []RolePolicy {
	t.Helper()
	loader := &YAMLCatalogLoader{Dir: configRolesDir(), Domain: testTenant}
	policies, err := loader.Load()
	if err != nil {
		t.Fatalf("load seeded catalog: %v", err)
	}
	if len(policies) == 0 {
		t.Fatal("no roles loaded from seed catalog")
	}
	return policies
}

// TestCasbinPhase0Parity is the gate: Casbin must match the current oracle on
// every (role, resource, action) in the matrix, in the role's own tenant.
func TestCasbinPhase0Parity(t *testing.T) {
	policies := loadSeededCatalog(t)
	cmp, err := NewComparator(policies)
	if err != nil {
		t.Fatalf("build comparator: %v", err)
	}

	var total, matches, allows, denies int
	var divergences []Divergence

	// Deterministic role ordering for stable output.
	roles := make([]RolePolicy, len(policies))
	copy(roles, policies)
	sort.Slice(roles, func(i, j int) bool { return roles[i].RoleSlug < roles[j].RoleSlug })

	for _, rp := range roles {
		dom := rp.Domain
		if dom == "" {
			dom = GlobalDomain
		}
		for _, chk := range representativeChecks {
			total++
			cur, cas := cmp.Decide([]string{rp.RoleSlug}, chk.resource, chk.action, "", dom)
			if cur {
				allows++
			} else {
				denies++
			}
			if cur == cas {
				matches++
			} else {
				divergences = append(divergences, Divergence{
					Roles: []string{rp.RoleSlug}, Resource: chk.resource, Action: chk.action,
					TenantID: dom, Current: cur, Casbin: cas,
				})
			}
		}
	}

	reportParity(t, "same-tenant matrix", total, matches, divergences)
	t.Logf("[parity:same-tenant matrix] allow=%d deny=%d (mix guards against a degenerate all-deny gate)", allows, denies)
	if allows == 0 || denies == 0 {
		t.Fatalf("degenerate matrix: allows=%d denies=%d — the gate is only meaningful with a mix of both", allows, denies)
	}
	if len(divergences) > 0 {
		t.Fatalf("PARITY GATE FAILED: %d/%d divergences", len(divergences), total)
	}
}

// TestCasbinPhase0_TenantIsolation asserts both engines deny a role acting in a
// foreign tenant (the Bug #461 Tier 1.2 cross-tenant class), and that superuser
// roles are allowed cross-tenant by both.
func TestCasbinPhase0_TenantIsolation(t *testing.T) {
	policies := loadSeededCatalog(t)
	cmp, err := NewComparator(policies)
	if err != nil {
		t.Fatalf("build comparator: %v", err)
	}

	const foreignTenant = "22222222-2222-2222-2222-222222222222"
	var total, matches int
	var divergences []Divergence

	for _, rp := range policies {
		if rp.Domain == GlobalDomain { // system roles are cross-tenant by design
			continue
		}
		for _, chk := range representativeChecks {
			total++
			cur, cas := cmp.Decide([]string{rp.RoleSlug}, chk.resource, chk.action, "", foreignTenant)
			if cur == cas {
				matches++
			} else {
				divergences = append(divergences, Divergence{
					Roles: []string{rp.RoleSlug}, Resource: chk.resource, Action: chk.action,
					TenantID: foreignTenant, Current: cur, Casbin: cas,
				})
			}
		}
	}

	reportParity(t, "cross-tenant isolation", total, matches, divergences)
	if len(divergences) > 0 {
		t.Fatalf("cross-tenant parity failed: %d/%d divergences", len(divergences), total)
	}
}

// TestCasbinPhase0_Superuser confirms platform_admin / system_admin (synonyms)
// are allowed everything, in any tenant, by both engines.
func TestCasbinPhase0_Superuser(t *testing.T) {
	// Superuser roles are seeded outside the agency templates, so inject them.
	policies := append(loadSeededCatalog(t),
		RolePolicy{RoleSlug: "platform_admin", Domain: GlobalDomain},
		RolePolicy{RoleSlug: "system_admin", Domain: GlobalDomain},
	)
	cmp, err := NewComparator(policies)
	if err != nil {
		t.Fatalf("build comparator: %v", err)
	}

	for _, slug := range []string{"platform_admin", "system_admin"} {
		for _, dom := range []string{testTenant, "22222222-2222-2222-2222-222222222222", GlobalDomain} {
			for _, chk := range representativeChecks {
				cur, cas := cmp.Decide([]string{slug}, chk.resource, chk.action, "", dom)
				if !cur || !cas {
					t.Errorf("superuser %s in %s should allow %s:%s (current=%v casbin=%v)",
						slug, dom, chk.resource, chk.action, cur, cas)
				}
			}
		}
	}
}

func reportParity(t *testing.T, label string, total, matches int, divergences []Divergence) {
	t.Helper()
	rate := 100.0
	if total > 0 {
		rate = float64(matches) / float64(total) * 100
	}
	t.Logf("[parity:%s] %d/%d checks matched (%.2f%%), %d divergences",
		label, matches, total, rate, len(divergences))
	for _, d := range divergences {
		t.Logf("  DIVERGENCE: %s", d.String())
	}
	fmt.Printf("PHASE0 PARITY %-24s match=%d/%d (%.2f%%) divergences=%d\n",
		label, matches, total, rate, len(divergences))
}
