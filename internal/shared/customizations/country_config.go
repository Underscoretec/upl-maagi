package customizations

import (
	"encoding/json"
	"errors"
	"sort"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

// ErrConfigVersionNotFound is the shared sentinel for "the requested target version does not exist for this
// scope" across the config ladder's versioning (the generic AppendVersion/Rollback helper and the bespoke
// country write path both return it). It lives in this neutral package so infrastructure returns it and the
// presentation handlers match it (errors.Is) without a presentation→infrastructure import.
var ErrConfigVersionNotFound = errors.New("config version: target version not found")

// country_config.go — the L1 (country) write surface of the config ladder (CFG.6-country). L1 lives in
// config.country_profiles.config, a JSONB of top-level sub-trees (defaults / workflows / ui_schemas / tax)
// read per-composite — NOT a flat canonical-key map like L0/L2/L3. So the write path is section-grained:
// a platform admin replaces (or clears) one whole top-level section for a country's own row, versioned via
// a whole-row snapshot into config.country_profile_versions. Types live here (neutral config package) so the
// store returns them and the presentation handler consumes them without a presentation→infrastructure import.
// See docs/proposals/architecture/country-profiles-l1-consolidation.md.

// countryEditableSections is the allowlist of top-level config.country_profiles.config sections a
// platform admin may set/clear via the L1 write path. These are exactly the sub-trees the L1 readers
// consume: `defaults` (the regulatory/financial defaults the resolver layers read per composite),
// `workflows`, `ui_schemas` (the country-adaptive forms contract), and `tax` (the per-country fiscal
// sub-tree surfaced in the admin country read). Anything else is rejected so a typo can't write a dead key.
var countryEditableSections = map[string]bool{
	"defaults":   true,
	"workflows":  true,
	"ui_schemas": true,
	"tax":        true,
}

// CountryEditableSection reports whether section is an editable top-level L1 config section.
func CountryEditableSection(section string) bool {
	return countryEditableSections[section]
}

// CountryEditableSections returns the editable section names in stable order (for error messages / docs).
func CountryEditableSections() []string {
	out := make([]string, 0, len(countryEditableSections))
	for s := range countryEditableSections {
		out = append(out, s)
	}
	sort.Strings(out)
	return out
}

// RawCountryProfile is a country's OWN profile row, raw — the editable surface the control-plane country
// editor binds to (the raw `config` sub-trees plus the jurisdictional columns + current version). Unlike the
// resolver reads (which merge the region row and project per-composite), this is the country row verbatim so
// the editor can show/replace each section exactly as stored and PATCH it back.
type RawCountryProfile struct {
	CountryCode string          `json:"country_code"`
	Region      string          `json:"region"`
	Currency    string          `json:"currency,omitempty"`
	LegalSystem string          `json:"legal_system,omitempty"`
	Language    string          `json:"language,omitempty"`
	Version     int             `json:"version"`
	Config      json.RawMessage `json:"config"`
}

// CountryConfigVersion is one row of a country profile's version history — the whole-row snapshot L1
// records on every write (the config sub-trees plus the top-level jurisdictional columns), so a rollback
// restores the complete profile state at that version, not just the config blob.
type CountryConfigVersion struct {
	Version        int              `json:"version"`
	Config         json.RawMessage  `json:"config,omitempty"`
	Currency       string           `json:"currency,omitempty"`
	LegalSystem    string           `json:"legal_system,omitempty"`
	Language       string           `json:"language,omitempty"`
	Countries      []string         `json:"countries,omitempty"`
	ChangedBy      *sharedDomain.ID `json:"changed_by,omitempty"`
	Reason         string           `json:"reason,omitempty"`
	ChangeKind     string           `json:"change_kind"`
	RolledBackFrom *int             `json:"rolled_back_from,omitempty"`
	CreatedAt      time.Time        `json:"created_at"`
}
