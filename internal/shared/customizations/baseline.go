package customizations

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"time"
)

// BaselineVersion is one recorded Go-baseline version: a fingerprint of the registry's semantic shape +
// the full snapshot at that version. Lives here (neutral config package) so the store returns it and the
// presentation handler consumes it without a presentation→infrastructure import.
type BaselineVersion struct {
	Version     int             `json:"version"`
	Fingerprint string          `json:"fingerprint"`
	Snapshot    json.RawMessage `json:"snapshot,omitempty"`
	CreatedAt   time.Time       `json:"created_at"`
}

// baseline.go — versioning for the Go L0 baseline (config consolidation, CFG.6 follow-up).
//
// The registry's defaults-of-record ARE the L0 floor (platform_configs holds only admin overrides on top).
// Those defaults live in Go, so a deploy can silently change them. To assess whether the baseline changed
// and to support rollback, we fingerprint the registry's semantic shape and snapshot it: startup records a
// new version whenever the fingerprint differs from the last recorded one (see the platform config store),
// preserving the prior values so an operator can diff or re-pin them as overrides.

// BaselineKnob is one knob's contribution to the baseline snapshot/fingerprint — the SEMANTIC fields that
// affect resolution and validation (not the doc-only Description/Impact).
type BaselineKnob struct {
	Key     string   `json:"key"`
	Type    string   `json:"type"`
	Default any      `json:"default,omitempty"`
	Enum    []string `json:"enum,omitempty"`
	Min     *float64 `json:"min,omitempty"`
	Max     *float64 `json:"max,omitempty"`
	MinRole string   `json:"min_role,omitempty"`
}

// BaselineSnapshot returns the current Go baseline as an ordered list of knobs (registry order, which is
// stable). This is what gets persisted as a version's snapshot and what a rollback reads.
func BaselineSnapshot() []BaselineKnob {
	defs := Registry()
	out := make([]BaselineKnob, 0, len(defs))
	for _, d := range defs {
		out = append(out, BaselineKnob{
			Key:     d.Key,
			Type:    string(d.Type),
			Default: d.Default,
			Enum:    d.Enum,
			Min:     d.Min,
			Max:     d.Max,
			MinRole: string(d.EffectiveMinRole()),
		})
	}
	return out
}

// BaselineFingerprint is a deterministic SHA-256 (hex) over the baseline snapshot — the "version" content
// id. Two builds with identical registry semantics produce the same fingerprint; any change to a key,
// type, default, enum, bound, or min-role changes it. Pure.
func BaselineFingerprint() string {
	// json.Marshal of a struct slice is deterministic (fields in declaration order, map-free), and the
	// registry order is stable, so the bytes are reproducible across runs of the same build.
	raw, err := json.Marshal(BaselineSnapshot())
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}
