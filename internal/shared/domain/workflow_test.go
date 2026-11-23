package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ----------------------------------------------------------------------------
// Helpers
// ----------------------------------------------------------------------------

// leaseWorkflowDef returns a representative WorkflowDefinition for a lease
// workflow with five ordered stages. "draft" and "active" are required; the
// remaining three are optional.
func leaseWorkflowDef() *WorkflowDefinition {
	return &WorkflowDefinition{
		ID:           NewID(),
		WorkflowType: "lease",
		Name:         "Lease Workflow",
		Module:       "rental",
		Version:      1,
		Stages: []StageConfig{
			{ID: "draft", Required: true, Label: "Draft"},
			{ID: "pending_review", Required: false, Label: "Pending Review"},
			{ID: "approved", Required: false, Label: "Approved"},
			{ID: "active", Required: true, Label: "Active"},
			{ID: "completed", Required: false, Label: "Completed"},
		},
		UniversalTransitions: []string{"rejected", "cancelled"},
		TerminalStates:       []string{"completed", "rejected", "cancelled"},
		ReopenableStates:     []string{"rejected"},
		SuspendableStates:    []string{"active"},
		IsActive:             true,
	}
}

// ----------------------------------------------------------------------------
// ResolveEffectiveWorkflow tests
// ----------------------------------------------------------------------------

func TestResolveEffectiveWorkflow_NoOverrides(t *testing.T) {
	def := leaseWorkflowDef()

	eff := ResolveEffectiveWorkflow(def, &TenantWorkflowOverrides{
		EnabledStages: map[string]bool{},
	})

	require.NotNil(t, eff)
	assert.Equal(t, def.WorkflowType, eff.WorkflowType)
	// All five stages should be present because no stage is disabled.
	assert.Len(t, eff.ActiveStages, 5)
	assert.Equal(t, "draft", eff.ActiveStages[0].ID)
	assert.Equal(t, "pending_review", eff.ActiveStages[1].ID)
	assert.Equal(t, "approved", eff.ActiveStages[2].ID)
	assert.Equal(t, "active", eff.ActiveStages[3].ID)
	assert.Equal(t, "completed", eff.ActiveStages[4].ID)
	assert.Equal(t, def.UniversalTransitions, eff.UniversalTransitions)
	assert.Equal(t, def.TerminalStates, eff.TerminalStates)
	assert.Equal(t, def.ReopenableStates, eff.ReopenableStates)
	assert.Equal(t, def.SuspendableStates, eff.SuspendableStates)
}

func TestResolveEffectiveWorkflow_DisableOptionalStages(t *testing.T) {
	def := leaseWorkflowDef()

	overrides := &TenantWorkflowOverrides{
		EnabledStages: map[string]bool{
			"pending_review": false,
			"approved":       false,
		},
	}

	eff := ResolveEffectiveWorkflow(def, overrides)

	require.NotNil(t, eff)
	// "pending_review" and "approved" are disabled; "completed" has no override
	// entry so it defaults to enabled.
	assert.Len(t, eff.ActiveStages, 3)
	assert.Equal(t, "draft", eff.ActiveStages[0].ID)
	assert.Equal(t, "active", eff.ActiveStages[1].ID)
	assert.Equal(t, "completed", eff.ActiveStages[2].ID)
}

func TestResolveEffectiveWorkflow_RequiredStagesCannotBeDisabled(t *testing.T) {
	def := leaseWorkflowDef()

	// Attempt to disable the required "draft" and "active" stages.
	overrides := &TenantWorkflowOverrides{
		EnabledStages: map[string]bool{
			"draft":  false,
			"active": false,
			// disable all optional stages as well
			"pending_review": false,
			"approved":       false,
			"completed":      false,
		},
	}

	eff := ResolveEffectiveWorkflow(def, overrides)

	require.NotNil(t, eff)
	// Only the two required stages must survive.
	assert.Len(t, eff.ActiveStages, 2)
	assert.Equal(t, "draft", eff.ActiveStages[0].ID)
	assert.Equal(t, "active", eff.ActiveStages[1].ID)
}

func TestResolveEffectiveWorkflow_NilOverrides(t *testing.T) {
	def := leaseWorkflowDef()

	eff := ResolveEffectiveWorkflow(def, nil)

	require.NotNil(t, eff)
	// Nil overrides behaves identically to an empty overrides map — all stages
	// are included.
	assert.Len(t, eff.ActiveStages, 5)
	assert.Equal(t, def.WorkflowType, eff.WorkflowType)
}

// ----------------------------------------------------------------------------
// EffectiveWorkflow.NextActiveStage tests
// ----------------------------------------------------------------------------

func TestEffectiveWorkflow_NextActiveStage(t *testing.T) {
	def := leaseWorkflowDef()
	eff := ResolveEffectiveWorkflow(def, nil)

	next := eff.NextActiveStage("draft")
	assert.Equal(t, "pending_review", next)

	next = eff.NextActiveStage("pending_review")
	assert.Equal(t, "approved", next)

	next = eff.NextActiveStage("approved")
	assert.Equal(t, "active", next)

	next = eff.NextActiveStage("active")
	assert.Equal(t, "completed", next)
}

func TestEffectiveWorkflow_NextActiveStage_SkipsDisabled(t *testing.T) {
	def := leaseWorkflowDef()
	overrides := &TenantWorkflowOverrides{
		EnabledStages: map[string]bool{
			"pending_review": false,
			"approved":       false,
		},
	}
	eff := ResolveEffectiveWorkflow(def, overrides)
	// Active order is: draft -> active -> completed

	next := eff.NextActiveStage("draft")
	assert.Equal(t, "active", next, "should skip disabled stages and jump to active")

	next = eff.NextActiveStage("active")
	assert.Equal(t, "completed", next)
}

func TestEffectiveWorkflow_NextActiveStage_LastStage(t *testing.T) {
	def := leaseWorkflowDef()
	eff := ResolveEffectiveWorkflow(def, nil)

	next := eff.NextActiveStage("completed")
	assert.Equal(t, "", next, "last stage should return empty string")
}

// ----------------------------------------------------------------------------
// EffectiveWorkflow.IsTerminal tests
// ----------------------------------------------------------------------------

func TestEffectiveWorkflow_IsTerminal(t *testing.T) {
	def := leaseWorkflowDef()
	eff := ResolveEffectiveWorkflow(def, nil)

	t.Run("terminal states return true", func(t *testing.T) {
		assert.True(t, eff.IsTerminal("completed"))
		assert.True(t, eff.IsTerminal("rejected"))
		assert.True(t, eff.IsTerminal("cancelled"))
	})

	t.Run("non-terminal states return false", func(t *testing.T) {
		assert.False(t, eff.IsTerminal("draft"))
		assert.False(t, eff.IsTerminal("active"))
		assert.False(t, eff.IsTerminal("pending_review"))
	})
}

// ----------------------------------------------------------------------------
// EffectiveWorkflow.CanTransition tests
// ----------------------------------------------------------------------------

func TestEffectiveWorkflow_CanTransition_Forward(t *testing.T) {
	def := leaseWorkflowDef()
	eff := ResolveEffectiveWorkflow(def, nil)

	// Sequential forward transitions must be allowed.
	assert.True(t, eff.CanTransition("draft", "pending_review"))
	assert.True(t, eff.CanTransition("pending_review", "approved"))
	assert.True(t, eff.CanTransition("approved", "active"))
	assert.True(t, eff.CanTransition("active", "completed"))
}

func TestEffectiveWorkflow_CanTransition_Universal(t *testing.T) {
	def := leaseWorkflowDef()
	eff := ResolveEffectiveWorkflow(def, nil)

	// Universal transitions must be allowed from any non-terminal stage.
	assert.True(t, eff.CanTransition("draft", "rejected"))
	assert.True(t, eff.CanTransition("draft", "cancelled"))
	assert.True(t, eff.CanTransition("pending_review", "rejected"))
	assert.True(t, eff.CanTransition("active", "cancelled"))

	// Universal transitions must NOT be allowed from terminal states.
	assert.False(t, eff.CanTransition("completed", "cancelled"))
	assert.False(t, eff.CanTransition("rejected", "cancelled"))
}

func TestEffectiveWorkflow_CanTransition_Invalid(t *testing.T) {
	def := leaseWorkflowDef()
	eff := ResolveEffectiveWorkflow(def, nil)

	// Skipping stages is not allowed.
	assert.False(t, eff.CanTransition("draft", "approved"), "skip two stages forward")
	assert.False(t, eff.CanTransition("draft", "active"), "skip three stages forward")
	assert.False(t, eff.CanTransition("draft", "completed"), "skip to last stage")

	// Backward transitions are not allowed.
	assert.False(t, eff.CanTransition("active", "draft"), "backward transition")
	assert.False(t, eff.CanTransition("completed", "draft"), "from terminal backward")

	// Transition to an unknown target is not allowed.
	assert.False(t, eff.CanTransition("draft", "unknown_stage"))
}

// ----------------------------------------------------------------------------
// EffectiveWorkflow.IsReopenable tests
// ----------------------------------------------------------------------------

func TestEffectiveWorkflow_IsReopenable(t *testing.T) {
	def := leaseWorkflowDef()
	eff := ResolveEffectiveWorkflow(def, nil)

	t.Run("reopenable state returns true", func(t *testing.T) {
		assert.True(t, eff.IsReopenable("rejected"))
	})

	t.Run("non-reopenable states return false", func(t *testing.T) {
		assert.False(t, eff.IsReopenable("draft"))
		assert.False(t, eff.IsReopenable("active"))
		assert.False(t, eff.IsReopenable("completed"))
		assert.False(t, eff.IsReopenable("cancelled"))
	})
}

// ----------------------------------------------------------------------------
// EffectiveWorkflow.IsSuspendable tests
// ----------------------------------------------------------------------------

func TestEffectiveWorkflow_IsSuspendable(t *testing.T) {
	def := leaseWorkflowDef()
	eff := ResolveEffectiveWorkflow(def, nil)

	t.Run("suspendable state returns true", func(t *testing.T) {
		assert.True(t, eff.IsSuspendable("active"))
	})

	t.Run("non-suspendable states return false", func(t *testing.T) {
		assert.False(t, eff.IsSuspendable("draft"))
		assert.False(t, eff.IsSuspendable("pending_review"))
		assert.False(t, eff.IsSuspendable("approved"))
		assert.False(t, eff.IsSuspendable("completed"))
		assert.False(t, eff.IsSuspendable("rejected"))
	})
}
