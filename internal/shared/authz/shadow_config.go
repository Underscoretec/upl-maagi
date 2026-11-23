package authz

import (
	"os"
	"strings"
)

// shadowEnabledEnv is the flag that gates the Phase 1 live shadow. It defaults
// ON (parity with the "new flags default on, off-able in prod" convention); set
// it to a falsey value to disable the shadow entirely — e.g. if it proves noisy
// or costly in production.
const shadowEnabledEnv = "AUTHZ_CASBIN_SHADOW_ENABLED"

// ShadowEnabledFromEnv reports whether the live shadow should be started. It is
// enabled unless AUTHZ_CASBIN_SHADOW_ENABLED is explicitly set to a falsey value
// ("false", "0", "off", "no", "disabled", case-insensitive).
func ShadowEnabledFromEnv() bool {
	v := strings.ToLower(strings.TrimSpace(os.Getenv(shadowEnabledEnv)))
	switch v {
	case "false", "0", "off", "no", "disabled":
		return false
	default:
		return true
	}
}

// enforceEnabledEnv gates Phase 2 ENFORCEMENT (Casbin becomes authoritative at
// RequirePermission). It now defaults ON (parity with the shadow flag and the
// "new flags default on, off-able in prod" convention) after the shadow showed
// sustained parity on real traffic in dev/staging. Set it to a falsey value to
// fall back to the legacy enforced check. Enforcement still requires the shadow
// (it supplies the loaded enforcer); the middleware fails safe to
// CanAccessResource whenever the enforcer isn't loaded or can't decide.
const enforceEnabledEnv = "AUTHZ_CASBIN_ENFORCE_ENABLED"

// EnforceEnabledFromEnv reports whether Casbin enforcement should be on. It is
// ENABLED unless AUTHZ_CASBIN_ENFORCE_ENABLED is explicitly set to a falsey value
// ("false", "0", "off", "no", "disabled", case-insensitive).
func EnforceEnabledFromEnv() bool {
	v := strings.ToLower(strings.TrimSpace(os.Getenv(enforceEnabledEnv)))
	switch v {
	case "false", "0", "off", "no", "disabled":
		return false
	default:
		return true
	}
}
