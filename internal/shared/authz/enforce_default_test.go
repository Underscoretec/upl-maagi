package authz

import "testing"

// TestEnforceEnabledFromEnv_DefaultOn verifies enforcement now defaults ON and is
// off-able only via an explicit falsey value (parity with the shadow flag and the
// "flags default on" convention).
func TestEnforceEnabledFromEnv_DefaultOn(t *testing.T) {
	t.Setenv(enforceEnabledEnv, "")
	if !EnforceEnabledFromEnv() {
		t.Fatalf("default (unset) = false, want true (default ON)")
	}
	for _, off := range []string{"false", "0", "off", "no", "disabled", "FALSE", "Off"} {
		t.Setenv(enforceEnabledEnv, off)
		if EnforceEnabledFromEnv() {
			t.Fatalf("value %q = true, want false", off)
		}
	}
	for _, on := range []string{"true", "1", "on", "anything-else"} {
		t.Setenv(enforceEnabledEnv, on)
		if !EnforceEnabledFromEnv() {
			t.Fatalf("value %q = false, want true", on)
		}
	}
}

// TestDecideGlobal_SuperuserShortCircuit verifies that with enforcement ON, a
// platform-admin/system-admin superuser is allowed everything even when no enforcer
// is loaded — mirroring the enforced CanAccessResource path. Without this, flipping
// enforcement on would lock superusers out (they have no Casbin policy rows).
func TestDecideGlobal_SuperuserShortCircuit(t *testing.T) {
	prevEnforce := EnforceEnabledGlobal()
	prevShadow := GlobalShadow()
	t.Cleanup(func() {
		SetEnforceEnabled(prevEnforce)
		SetGlobalShadow(prevShadow)
	})

	SetEnforceEnabled(true)
	SetGlobalShadow(nil) // no enforcer loaded

	for _, role := range []string{"platform_admin", "system_admin", "platform_administrator", "system_administrator"} {
		if allow, ok := DecideGlobal([]string{role}, "anything", "delete", "", "T1"); !allow || !ok {
			t.Fatalf("superuser %q = (allow=%v, ok=%v), want (true, true)", role, allow, ok)
		}
	}

	// A non-superuser role with no enforcer loaded is still "not decided".
	if allow, ok := DecideGlobal([]string{"agency_admin"}, "properties", "read", "", "T1"); allow || ok {
		t.Fatalf("non-superuser+no-enforcer = (allow=%v, ok=%v), want (false, false)", allow, ok)
	}
}
