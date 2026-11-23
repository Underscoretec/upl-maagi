package domain

import (
	"encoding/json"
	"testing"
)

// TestDocumentOutput_JSONMarshal verifies that DocumentOutput round-trips through
// JSON marshaling and unmarshaling with all fields intact.
func TestDocumentOutput_JSONMarshal(t *testing.T) {
	original := DocumentOutput{
		DocumentType: "lease_agreement",
		TemplateID:   "template-uuid-1234",
		Enabled:      true,
		AutoSend:     true,
	}

	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("json.Marshal failed: %v", err)
	}

	var decoded DocumentOutput
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("json.Unmarshal failed: %v", err)
	}

	if decoded.DocumentType != original.DocumentType {
		t.Errorf("DocumentType mismatch: got %q, want %q", decoded.DocumentType, original.DocumentType)
	}
	if decoded.TemplateID != original.TemplateID {
		t.Errorf("TemplateID mismatch: got %q, want %q", decoded.TemplateID, original.TemplateID)
	}
	if decoded.Enabled != original.Enabled {
		t.Errorf("Enabled mismatch: got %v, want %v", decoded.Enabled, original.Enabled)
	}
	if decoded.AutoSend != original.AutoSend {
		t.Errorf("AutoSend mismatch: got %v, want %v", decoded.AutoSend, original.AutoSend)
	}
}

// TestStageConfig_WithDocumentOutputs verifies that StageConfig serializes correctly
// when it carries DocumentOutputs.
func TestStageConfig_WithDocumentOutputs(t *testing.T) {
	stage := StageConfig{
		ID:       "stage_active",
		Required: false,
		Label:    "Active",
		DocumentOutputs: []DocumentOutput{
			{DocumentType: "receipt", Enabled: true, AutoSend: false},
			{DocumentType: "invoice", TemplateID: "tmpl-abc", Enabled: true, AutoSend: true},
		},
	}

	data, err := json.Marshal(stage)
	if err != nil {
		t.Fatalf("json.Marshal StageConfig failed: %v", err)
	}

	var decoded StageConfig
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("json.Unmarshal StageConfig failed: %v", err)
	}

	if len(decoded.DocumentOutputs) != 2 {
		t.Fatalf("DocumentOutputs length: got %d, want 2", len(decoded.DocumentOutputs))
	}
	if decoded.DocumentOutputs[0].DocumentType != "receipt" {
		t.Errorf("first output DocumentType: got %q, want %q", decoded.DocumentOutputs[0].DocumentType, "receipt")
	}
	if decoded.DocumentOutputs[1].TemplateID != "tmpl-abc" {
		t.Errorf("second output TemplateID: got %q, want %q", decoded.DocumentOutputs[1].TemplateID, "tmpl-abc")
	}
}

// TestResolveEffectiveWorkflow_PreservesDocumentOutputs verifies that when no
// overrides are provided, stage DocumentOutputs from the definition are kept as-is.
func TestResolveEffectiveWorkflow_PreservesDocumentOutputs(t *testing.T) {
	def := &WorkflowDefinition{
		WorkflowType: "lease",
		Stages: []StageConfig{
			{
				ID:       "draft",
				Required: true,
				Label:    "Draft",
				DocumentOutputs: []DocumentOutput{
					{DocumentType: "draft_notice", Enabled: true},
				},
			},
			{
				ID:    "active",
				Label: "Active",
				DocumentOutputs: []DocumentOutput{
					{DocumentType: "lease_agreement", TemplateID: "tmpl-default", Enabled: true, AutoSend: true},
				},
			},
		},
	}

	effective := ResolveEffectiveWorkflow(def, nil)

	if len(effective.ActiveStages) != 2 {
		t.Fatalf("expected 2 active stages, got %d", len(effective.ActiveStages))
	}

	// draft stage outputs preserved
	draftStage := effective.ActiveStages[0]
	if len(draftStage.DocumentOutputs) != 1 {
		t.Fatalf("draft stage: expected 1 DocumentOutput, got %d", len(draftStage.DocumentOutputs))
	}
	if draftStage.DocumentOutputs[0].DocumentType != "draft_notice" {
		t.Errorf("draft stage output DocumentType: got %q, want %q", draftStage.DocumentOutputs[0].DocumentType, "draft_notice")
	}

	// active stage outputs preserved
	activeStage := effective.ActiveStages[1]
	if len(activeStage.DocumentOutputs) != 1 {
		t.Fatalf("active stage: expected 1 DocumentOutput, got %d", len(activeStage.DocumentOutputs))
	}
	if activeStage.DocumentOutputs[0].TemplateID != "tmpl-default" {
		t.Errorf("active stage output TemplateID: got %q, want %q", activeStage.DocumentOutputs[0].TemplateID, "tmpl-default")
	}
	if !activeStage.DocumentOutputs[0].AutoSend {
		t.Error("active stage output AutoSend should be true")
	}
}

// TestResolveEffectiveWorkflow_AppliesDocumentOutputOverrides verifies that when
// overrides include DocumentOutputOverrides for a stage, the tenant-specific outputs
// replace the platform defaults for that stage only.
func TestResolveEffectiveWorkflow_AppliesDocumentOutputOverrides(t *testing.T) {
	def := &WorkflowDefinition{
		WorkflowType: "lease",
		Stages: []StageConfig{
			{
				ID:    "draft",
				Label: "Draft",
				DocumentOutputs: []DocumentOutput{
					{DocumentType: "draft_notice", Enabled: true},
				},
			},
			{
				ID:    "active",
				Label: "Active",
				DocumentOutputs: []DocumentOutput{
					{DocumentType: "lease_agreement", TemplateID: "tmpl-default", Enabled: true},
				},
			},
		},
	}

	overrides := &TenantWorkflowOverrides{
		EnabledStages: map[string]bool{
			"draft":  true,
			"active": true,
		},
		DocumentOutputOverrides: map[string][]DocumentOutput{
			// Override only the "active" stage with a stamped template.
			"active": {
				{DocumentType: "lease_agreement", TemplateID: "tmpl-stamped", Enabled: true, AutoSend: true},
			},
		},
	}

	effective := ResolveEffectiveWorkflow(def, overrides)

	if len(effective.ActiveStages) != 2 {
		t.Fatalf("expected 2 active stages, got %d", len(effective.ActiveStages))
	}

	// draft stage should retain its platform-default outputs (no override).
	draftStage := effective.ActiveStages[0]
	if len(draftStage.DocumentOutputs) != 1 {
		t.Fatalf("draft stage: expected 1 DocumentOutput, got %d", len(draftStage.DocumentOutputs))
	}
	if draftStage.DocumentOutputs[0].DocumentType != "draft_notice" {
		t.Errorf("draft stage output DocumentType: got %q, want %q", draftStage.DocumentOutputs[0].DocumentType, "draft_notice")
	}

	// active stage should use the tenant override, not the platform default.
	activeStage := effective.ActiveStages[1]
	if len(activeStage.DocumentOutputs) != 1 {
		t.Fatalf("active stage: expected 1 DocumentOutput from override, got %d", len(activeStage.DocumentOutputs))
	}
	if activeStage.DocumentOutputs[0].TemplateID != "tmpl-stamped" {
		t.Errorf("active stage override TemplateID: got %q, want %q", activeStage.DocumentOutputs[0].TemplateID, "tmpl-stamped")
	}
	if !activeStage.DocumentOutputs[0].AutoSend {
		t.Error("active stage override AutoSend should be true")
	}
}
