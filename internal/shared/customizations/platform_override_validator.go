package customizations

import (
	"encoding/json"
	"fmt"
)

// platform_override_validator.go — validation for platform-admin L0 override writes (config
// consolidation CFG.6). A write targets one key in config.platform_configs:
//
//   - A SCALAR registry knob (e.g. "localization.default_currency") is validated by the registry's
//     ValidateJSON (type / enum / bounds).
//   - A STRUCT knob is overridden as a WHOLE struct at its prefix key (e.g. "billing.payment_schedule"),
//     because that is how ResolveL0[T] reads it. Its default-of-record lives in the owning DOMAIN
//     (DefaultPaymentProfile is in rental), which the shared registry cannot import — so the domain
//     registers a validator for its prefix at bootstrap, mirroring the EntityOwnership registry.
//
// Keeping this in the shared customizations package lets the generic /admin/config write handler validate
// any key without importing any domain.

// PlatformOverrideValidatorFunc validates a proposed raw JSON override value for a struct-prefix key.
type PlatformOverrideValidatorFunc func(raw json.RawMessage) error

// PlatformOverrideValidators is the registry of struct-prefix validators, with a registry-backed scalar
// fallback. Zero value is NOT ready — use NewPlatformOverrideValidators.
type PlatformOverrideValidators struct {
	byKey map[string]PlatformOverrideValidatorFunc
}

// NewPlatformOverrideValidators builds an empty validator registry (scalar knobs still validate via the
// config registry; only struct-prefix keys need explicit registration).
func NewPlatformOverrideValidators() *PlatformOverrideValidators {
	return &PlatformOverrideValidators{byKey: map[string]PlatformOverrideValidatorFunc{}}
}

// Register adds (or replaces) the validator for a struct-prefix override key.
func (v *PlatformOverrideValidators) Register(key string, fn PlatformOverrideValidatorFunc) {
	if v == nil || fn == nil || key == "" {
		return
	}
	v.byKey[key] = fn
}

// Validate checks a proposed L0 override: a registered struct-prefix validator if one exists, else the
// registry's scalar ValidateJSON (which itself rejects an unknown key). A nil registry still validates
// scalars via the registry, so the write path is safe even if no struct validators were wired.
func (v *PlatformOverrideValidators) Validate(key string, raw json.RawMessage) error {
	if len(raw) == 0 {
		return fmt.Errorf("empty value for %q", key)
	}
	if v != nil {
		if fn, ok := v.byKey[key]; ok {
			return fn(raw)
		}
	}
	return ValidateJSON(key, raw)
}

// Knows reports whether key is writable — a registered struct prefix or a known registry knob.
func (v *PlatformOverrideValidators) Knows(key string) bool {
	if v != nil {
		if _, ok := v.byKey[key]; ok {
			return true
		}
	}
	_, ok := Def(key)
	return ok
}
