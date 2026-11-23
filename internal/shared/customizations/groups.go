package customizations

// groups.go — config reorg axis B1: the logical-group taxonomy + a registry
// mapping each resolver-managed configuration knob to its group.
//
// Per docs/proposals/customizations/01-framework-proposal.md §"Logical groupings
// of configurations", knobs are organized into orthogonal business-domain groups
// layered on top of the L0–L3 technical resolution model. The grouping drives the
// Settings-UX navigation, permission scoping, and audit filtering.
//
// This registry is the machine-readable companion to the per-group tables in
// docs/proposals/customizations/config-inventory-by-level.md. It is extended one
// entry at a time as config knobs migrate onto customizations.Resolve[T]
// (config reorg axis A1).

// Group is a logical business-domain grouping for configuration knobs.
type Group string

const (
	GroupFinancial       Group = "financial"
	GroupLegalRegulatory Group = "legal_regulatory"
	GroupOperations      Group = "operations"
	GroupIdentityAccess  Group = "identity_access"
	GroupBranding        Group = "branding_communication"
	GroupApprovals       Group = "approvals"
)

// Valid reports whether g is a known logical group.
func (g Group) Valid() bool {
	switch g {
	case GroupFinancial, GroupLegalRegulatory, GroupOperations,
		GroupIdentityAccess, GroupBranding, GroupApprovals:
		return true
	default:
		return false
	}
}

// knobGroups maps a resolver-managed knob — keyed by its canonical knob name
// (the string passed as Spec.Name / the settings JSON key) — to its logical
// group. It is DERIVED from the typed knob registry (registry.go) so the
// registry is the single source of truth; adding a ConfigDef automatically
// registers its group here. Kept as a map for the existing GroupForKnob /
// KnobGroups API.
var knobGroups = func() map[string]Group {
	m := make(map[string]Group, len(registry))
	for _, d := range registry {
		m[d.Key] = d.Group
	}
	return m
}()

// GroupForKnob returns the logical group a knob belongs to, and whether it is
// registered. Unregistered knobs return ("", false) — callers decide whether an
// unknown knob is a hard error (governance) or a soft "ungrouped" bucket (UI).
func GroupForKnob(knob string) (Group, bool) {
	// Normalize a legacy key to its canonical name (CFG.1.5) so old callers resolve.
	g, ok := knobGroups[CanonicalKey(knob)]
	return g, ok
}

// KnobGroups returns a copy of the knob→group registry (defensive — callers
// must not mutate the canonical map).
func KnobGroups() map[string]Group {
	out := make(map[string]Group, len(knobGroups))
	for k, v := range knobGroups {
		out[k] = v
	}
	return out
}
