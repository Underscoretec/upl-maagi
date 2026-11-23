package domain

import (
	"encoding/json"
	"time"
)

// WorkflowDefinition represents a platform-level configurable workflow stored in
// tenant.workflow_definitions. Each definition captures the ordered stages for a
// given business process (e.g. "lease", "maintenance_request") together with the
// set of universal exit transitions and terminal / lifecycle state identifiers.
type WorkflowDefinition struct {
	ID                   ID            `json:"id"`
	WorkflowType         string        `json:"workflow_type"`
	Name                 string        `json:"name"`
	Module               string        `json:"module"`
	Version              int           `json:"version"`
	Stages               []StageConfig `json:"stages"`
	UniversalTransitions []string      `json:"universal_transitions"`
	TerminalStates       []string      `json:"terminal_states"`
	ReopenableStates     []string      `json:"reopenable_states,omitempty"`
	SuspendableStates    []string      `json:"suspendable_states,omitempty"`
	IsActive             bool          `json:"is_active"`
	CreatedAt            time.Time     `json:"created_at"`
	UpdatedAt            time.Time     `json:"updated_at"`
}

// DocumentOutput defines a document that should be generated when an entity
// enters a workflow stage. Each stage can have zero or more document outputs,
// configurable per-tenant via TenantWorkflowOverrides.
type DocumentOutput struct {
	DocumentType string `json:"document_type"`
	TemplateID   string `json:"template_id,omitempty"` // empty = auto-select via smart defaults
	Enabled      bool   `json:"enabled"`
	AutoSend     bool   `json:"auto_send,omitempty"`
}

// StageConfig describes a single stage within a workflow definition.
// Required stages must always be included in the effective workflow regardless
// of any per-tenant overrides.
type StageConfig struct {
	ID              string           `json:"id"`
	Required        bool             `json:"required"`
	Label           string           `json:"label"`
	DocumentOutputs []DocumentOutput `json:"document_outputs,omitempty"`
}

// TenantWorkflowOverrides holds per-tenant stage toggle configuration stored in
// tenant settings. A false value for a given stage ID disables that stage for
// the tenant, provided the stage is not marked as required in the definition.
type TenantWorkflowOverrides struct {
	EnabledStages map[string]bool `json:"enabled_stages"`

	// DocumentOutputOverrides allows tenants to customize document outputs per stage.
	// Key is the stage ID, value is the tenant's configured outputs for that stage.
	// If a stage is not present here, the platform default outputs from StageConfig are used.
	DocumentOutputOverrides map[string][]DocumentOutput `json:"document_output_overrides,omitempty"`
}

// EffectiveWorkflow is the resolved workflow for a specific tenant after applying
// the tenant's overrides to the platform-level WorkflowDefinition. It contains
// only the active stages and inherits all transition / state metadata from the
// source definition.
type EffectiveWorkflow struct {
	WorkflowType         string        `json:"workflow_type"`
	ActiveStages         []StageConfig `json:"active_stages"`
	UniversalTransitions []string      `json:"universal_transitions"`
	TerminalStates       []string      `json:"terminal_states"`
	ReopenableStates     []string      `json:"reopenable_states,omitempty"`
	SuspendableStates    []string      `json:"suspendable_states,omitempty"`
}

// RegulatoryProfile is a country-level configuration bundle stored in
// tenant.regulatory_profiles. It groups one or more countries under a named
// region and bundles the per-workflow overrides that apply to all tenants
// operating under that profile.
type RegulatoryProfile struct {
	ID        string                  `json:"id"`
	Name      string                  `json:"name"`
	Region    string                  `json:"region"`
	Countries []string                `json:"countries"`
	Config    RegulatoryProfileConfig `json:"config"`
	IsActive  bool                    `json:"is_active"`
	CreatedAt time.Time               `json:"created_at"`
	UpdatedAt time.Time               `json:"updated_at"`
	UpdatedBy *ID                     `json:"updated_by,omitempty"`

	// ChangeReason is a transient (non-persisted) field carrying the operator's
	// reason for a write. Update() records it on the appended version-history row
	// (tenant.regulatory_profile_versions); it is never stored on the profile
	// itself. See docs/proposals/customizations/13-config-schema-versioning.md.
	ChangeReason string `json:"-"`
}

// RegulatoryProfileVersion is one immutable snapshot of a country pack's config,
// appended on every write (config schema & versioning Phase 2). History is
// append-only; a rollback is a new version whose config equals the target's.
type RegulatoryProfileVersion struct {
	ID             ID                      `json:"id"`
	ProfileID      string                  `json:"profile_id"`
	Version        int                     `json:"version"`
	Config         RegulatoryProfileConfig `json:"config"`
	ChangedBy      *ID                     `json:"changed_by,omitempty"`
	Reason         string                  `json:"reason,omitempty"`
	ChangeKind     string                  `json:"change_kind"` // set | rollback | backfill
	RolledBackFrom *int                    `json:"rolled_back_from,omitempty"`
	CreatedAt      time.Time               `json:"created_at"`
}

// RegulatoryProfileConfig is the nested configuration payload inside a
// RegulatoryProfile. Each key in Workflows is a workflow type string mapping to
// the tenant-level stage overrides for that workflow.
//
// Defaults carries the customizations framework's L1 country-pack defaults
// (fee catalog, payment profile, first-payment composition, etc.) as an
// opaque JSON message. The tenant module unmarshals into its own typed
// shape at the boundary (see internal/modules/tenant/application/resolvers/
// postgres_country_pack_reader.go) — keeping shared/domain free of
// dependencies on module-specific types.
//
// UISchemas carries the country pack's UI-schema declarations — the
// per-form field lists that describe how country-adaptive forms render.
// Same opacity pattern as Defaults: shared/domain treats it as raw JSON;
// the tenant module unmarshals into typed customizations.UISchemaSet at
// the resolver boundary.
//
// See docs/proposals/customizations/01-framework-proposal.md
// §"Country packs — the new lever" for Defaults, and
// docs/proposals/customizations/02-country-adaptive-forms.md for
// UISchemas.
type RegulatoryProfileConfig struct {
	Workflows map[string]TenantWorkflowOverrides `json:"workflows"`
	Defaults  json.RawMessage                    `json:"defaults,omitempty"`
	UISchemas json.RawMessage                    `json:"ui_schemas,omitempty"`
}

// ResolveEffectiveWorkflow applies the given overrides to a workflow definition
// and returns the resolved EffectiveWorkflow for a specific tenant.
//
// Resolution rules:
//   - A stage is active when overrides is nil, when the stage has no entry in
//     EnabledStages, or when its EnabledStages entry is true.
//   - Required stages are always included regardless of the override value.
func ResolveEffectiveWorkflow(def *WorkflowDefinition, overrides *TenantWorkflowOverrides) *EffectiveWorkflow {
	active := make([]StageConfig, 0, len(def.Stages))

	for _, stage := range def.Stages {
		if stage.Required {
			// Required stages are never suppressed.
			if overrides != nil && overrides.DocumentOutputOverrides != nil {
				if outputOverride, ok := overrides.DocumentOutputOverrides[stage.ID]; ok {
					stage.DocumentOutputs = outputOverride
				}
			}
			active = append(active, stage)
			continue
		}

		if overrides == nil {
			// No overrides means all stages are enabled.
			active = append(active, stage)
			continue
		}

		enabled, exists := overrides.EnabledStages[stage.ID]
		if !exists || enabled {
			if overrides.DocumentOutputOverrides != nil {
				if outputOverride, ok := overrides.DocumentOutputOverrides[stage.ID]; ok {
					stage.DocumentOutputs = outputOverride
				}
			}
			active = append(active, stage)
		}
	}

	return &EffectiveWorkflow{
		WorkflowType:         def.WorkflowType,
		ActiveStages:         active,
		UniversalTransitions: def.UniversalTransitions,
		TerminalStates:       def.TerminalStates,
		ReopenableStates:     def.ReopenableStates,
		SuspendableStates:    def.SuspendableStates,
	}
}

// NextActiveStage returns the ID of the next active stage that follows the
// stage identified by currentStageID. If currentStageID is the last active
// stage, or if it is not found in the active stage list, an empty string is
// returned.
func (ew *EffectiveWorkflow) NextActiveStage(currentStageID string) string {
	for i, stage := range ew.ActiveStages {
		if stage.ID == currentStageID {
			if i+1 < len(ew.ActiveStages) {
				return ew.ActiveStages[i+1].ID
			}
			return ""
		}
	}
	return ""
}

// IsTerminal returns true when stageID is listed as a terminal state in the
// effective workflow.
func (ew *EffectiveWorkflow) IsTerminal(stageID string) bool {
	for _, s := range ew.TerminalStates {
		if s == stageID {
			return true
		}
	}
	return false
}

// IsUniversalTransition returns true when target is listed as a universal
// transition (e.g. "rejected", "cancelled") in the effective workflow.
func (ew *EffectiveWorkflow) IsUniversalTransition(target string) bool {
	for _, t := range ew.UniversalTransitions {
		if t == target {
			return true
		}
	}
	return false
}

// CanTransition returns true when a transition from current to target is valid.
//
// Valid transitions are:
//   - Forwarding to the immediately next active stage.
//   - Moving to any universal transition target from a non-terminal state.
//
// Transitions from a terminal state are never valid.
func (ew *EffectiveWorkflow) CanTransition(current, target string) bool {
	if ew.IsTerminal(current) {
		return false
	}

	// Forward to the next sequential active stage.
	if ew.NextActiveStage(current) == target {
		return true
	}

	// Universal transitions (e.g. rejected, cancelled) are always allowed
	// from any non-terminal state.
	return ew.IsUniversalTransition(target)
}

// IsReopenable returns true when stageID is listed in the reopenable states of
// the effective workflow.
func (ew *EffectiveWorkflow) IsReopenable(stageID string) bool {
	for _, s := range ew.ReopenableStates {
		if s == stageID {
			return true
		}
	}
	return false
}

// IsSuspendable returns true when stageID is listed in the suspendable states
// of the effective workflow (e.g. "on_hold").
func (ew *EffectiveWorkflow) IsSuspendable(stageID string) bool {
	for _, s := range ew.SuspendableStates {
		if s == stageID {
			return true
		}
	}
	return false
}
