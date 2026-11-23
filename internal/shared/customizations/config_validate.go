package customizations

// config_validate.go — write-path helpers that validate incoming config JSON
// against the typed knob registry (registry.go). Used by the config write
// handlers (country-pack payment profile, tenant lease defaults) so a bad value
// is rejected at the door instead of silently corrupting a resolver layer.

import (
	"encoding/json"
	"fmt"
)

// ValidatePaymentProfileJSON validates the leaf fields of a payment_profile JSON
// object against the registry (keys "payment_profile.*" and
// "payment_profile.first_payment.*"). It is sparse-patch friendly:
//
//   - fields not present in the object are skipped (not required),
//   - a field whose value is "" or null is treated as "unset / inherit" and skipped
//     (matches the resolver's non-zero-overrides-only merge semantics),
//   - a field with no matching ConfigDef is ignored (forward-compat with
//     knobs not yet declared) — this is NOT reject-unknown, because the
//     payment_profile object legitimately carries sub-structures the registry
//     doesn't enumerate leaf-by-leaf.
//
// Returns the first validation error, or nil.
func ValidatePaymentProfileJSON(raw json.RawMessage) error {
	if len(raw) == 0 || isSkippableJSON(raw) {
		return nil
	}
	var top map[string]json.RawMessage
	if err := json.Unmarshal(raw, &top); err != nil {
		return fmt.Errorf("payment_profile: malformed JSON: %w", err)
	}
	for field, val := range top {
		if field == "first_payment" {
			if isSkippableJSON(val) {
				continue
			}
			var fp map[string]json.RawMessage
			if err := json.Unmarshal(val, &fp); err != nil {
				return fmt.Errorf("payment_profile.first_payment: malformed JSON: %w", err)
			}
			for ff, fv := range fp {
				if err := validateLeaf("payment_profile.first_payment."+ff, fv); err != nil {
					return err
				}
			}
			continue
		}
		if err := validateLeaf("payment_profile."+field, val); err != nil {
			return err
		}
	}
	return nil
}

// validateLeaf validates one leaf value against its ConfigDef if declared and the
// value is not an unset sentinel. Undeclared keys are skipped (see doc above).
func validateLeaf(key string, val json.RawMessage) error {
	if isSkippableJSON(val) {
		return nil
	}
	if _, ok := Def(key); !ok {
		return nil
	}
	return ValidateJSON(key, val)
}

// isSkippableJSON reports whether a raw JSON value is an "unset / inherit"
// sentinel: null or an empty string. (Zero numbers are NOT skippable — 0 is a
// legitimate value for grace_days/deposit_months and is range-checked.)
func isSkippableJSON(raw json.RawMessage) bool {
	s := trimJSONSpace(raw)
	return s == "null" || s == `""`
}

func trimJSONSpace(raw json.RawMessage) string {
	i, j := 0, len(raw)
	for i < j && (raw[i] == ' ' || raw[i] == '\t' || raw[i] == '\n' || raw[i] == '\r') {
		i++
	}
	for j > i && (raw[j-1] == ' ' || raw[j-1] == '\t' || raw[j-1] == '\n' || raw[j-1] == '\r') {
		j--
	}
	return string(raw[i:j])
}
