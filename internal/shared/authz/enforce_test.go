package authz

import (
	"sync"
	"testing"
)

// TestShadow_Decide covers the synchronous enforcement decision surface added in
// Phase 2: allow/deny, tenant-domain enforcement, and the ok=false "no decision"
// signal the request path relies on for its fail-safe fallback.
func TestShadow_Decide(t *testing.T) {
	s := newLoadedShadow(t, &captureLogger{})
	t.Cleanup(s.Close)

	cases := []struct {
		name                     string
		roles                    []string
		resource, action, tenant string
		wantAllow, wantOK        bool
	}{
		{"granted in own tenant", []string{"agency_admin"}, "properties", "read", "T1", true, true},
		{"not granted, clean deny", []string{"agency_admin"}, "properties", "delete", "T1", false, true},
		{"granted perm but foreign tenant is denied", []string{"agency_admin"}, "properties", "read", "T2", false, true},
		{"role without the perm", []string{"renter"}, "properties", "read", "T1", false, true},
		{"unknown role, decided deny", []string{"nope"}, "properties", "read", "T1", false, true},
		{"no roles → no decision", nil, "properties", "read", "T1", false, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			allow, ok := s.Decide(tc.roles, tc.resource, tc.action, "", tc.tenant)
			if allow != tc.wantAllow || ok != tc.wantOK {
				t.Fatalf("Decide(%v %s:%s dom=%s) = (allow=%v, ok=%v), want (allow=%v, ok=%v)",
					tc.roles, tc.resource, tc.action, tc.tenant, allow, ok, tc.wantAllow, tc.wantOK)
			}
		})
	}
}

// TestShadow_Decide_ConcurrentRace hammers Decide and Observe from many
// goroutines at once. It exists to catch a regression if the enforcer stops
// being a *casbin.SyncedEnforcer (whose Enforce is internally locked) — run
// under `go test -race`. A plain casbin.Enforcer would trip the race detector.
func TestShadow_Decide_ConcurrentRace(t *testing.T) {
	s := newLoadedShadow(t, &captureLogger{})
	t.Cleanup(s.Close)

	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				_, _ = s.Decide([]string{"agency_admin"}, "properties", "read", "", "T1")
				s.Observe(true, []string{"renter"}, "leases", "read", "", "T1")
			}
		}()
	}
	wg.Wait()
}

// TestShadow_Decide_NoEnforcerLoaded proves an un-Loaded shadow returns ok=false
// so the request path falls back to the legacy decision instead of denying.
func TestShadow_Decide_NoEnforcerLoaded(t *testing.T) {
	s := NewShadow(&captureLogger{})
	t.Cleanup(s.Close)
	if allow, ok := s.Decide([]string{"agency_admin"}, "properties", "read", "", "T1"); allow || ok {
		t.Fatalf("Decide on un-Loaded shadow = (allow=%v, ok=%v), want (false, false)", allow, ok)
	}
}

// TestDecideGlobal_FlagGating covers the process-global enforcement seam the
// middleware calls: it must return ok=false (no decision → fall back) whenever
// enforcement is off or no shadow is installed, and only decide when both hold.
func TestDecideGlobal_FlagGating(t *testing.T) {
	// Snapshot and restore the process globals this test mutates.
	prevEnforce := EnforceEnabledGlobal()
	prevShadow := GlobalShadow()
	t.Cleanup(func() {
		SetEnforceEnabled(prevEnforce)
		SetGlobalShadow(prevShadow)
	})

	SetEnforceEnabled(false)
	SetGlobalShadow(nil)

	// Enforcement off, no shadow → not decided.
	if allow, ok := DecideGlobal([]string{"agency_admin"}, "properties", "read", "", "T1"); allow || ok {
		t.Fatalf("disabled+no-shadow = (allow=%v, ok=%v), want (false, false)", allow, ok)
	}

	s := newLoadedShadow(t, &captureLogger{})
	t.Cleanup(s.Close)
	SetGlobalShadow(s)

	// Shadow installed but enforcement still off → not decided (shadow-only).
	if allow, ok := DecideGlobal([]string{"agency_admin"}, "properties", "read", "", "T1"); allow || ok {
		t.Fatalf("shadow-on+enforce-off = (allow=%v, ok=%v), want (false, false)", allow, ok)
	}

	// Enforcement on → Casbin decides.
	SetEnforceEnabled(true)
	if allow, ok := DecideGlobal([]string{"agency_admin"}, "properties", "read", "", "T1"); !allow || !ok {
		t.Fatalf("enforce-on granted = (allow=%v, ok=%v), want (true, true)", allow, ok)
	}
	if allow, ok := DecideGlobal([]string{"agency_admin"}, "properties", "delete", "", "T1"); allow || !ok {
		t.Fatalf("enforce-on not-granted = (allow=%v, ok=%v), want (false, true)", allow, ok)
	}
}
