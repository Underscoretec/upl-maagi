package seed

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
)

// workflowDefinitionsFile holds the 5 GLOBAL platform workflow state-machines
// (tenant.workflow_definitions — no tenant_id despite the schema; see the
// hygiene note in the plan). Immutable platform config → sync semantics, keyed
// on workflow_type (workflow_definitions_workflow_type_key).
const workflowDefinitionsFile = "workflow_definitions.json"

type workflowDefinitionRow struct {
	WorkflowType string          `json:"workflow_type"`
	Name         string          `json:"name"`
	Module       string          `json:"module"`
	Version      int             `json:"version"`
	Config       json.RawMessage `json:"config"`
	IsActive     bool            `json:"is_active"`
}

const upsertWorkflowDefinitionSQL = `
INSERT INTO tenant.workflow_definitions (workflow_type, name, module, version, config, is_active)
VALUES ($1, $2, $3, $4, $5::jsonb, $6)
ON CONFLICT (workflow_type) DO UPDATE SET
    name       = EXCLUDED.name,
    module     = EXCLUDED.module,
    version    = EXCLUDED.version,
    config     = EXCLUDED.config,
    is_active  = EXCLUDED.is_active,
    updated_at = now()
WHERE tenant.workflow_definitions.name      IS DISTINCT FROM EXCLUDED.name
   OR tenant.workflow_definitions.module    IS DISTINCT FROM EXCLUDED.module
   OR tenant.workflow_definitions.version   IS DISTINCT FROM EXCLUDED.version
   OR tenant.workflow_definitions.config    IS DISTINCT FROM EXCLUDED.config
   OR tenant.workflow_definitions.is_active IS DISTINCT FROM EXCLUDED.is_active`

// seedWorkflowDefinitions loads the global workflow catalog and syncs it.
// Returns the number of rows processed; absent file → (0, nil).
func (s *ReferenceSeeder) seedWorkflowDefinitions(ctx context.Context) (int, error) {
	path := filepath.Join(s.dir, workflowDefinitionsFile)
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			log.Printf("⚠️ reference seed: %s absent — skipping workflow definitions", path)
			return 0, nil
		}
		return 0, fmt.Errorf("read %s: %w", path, err)
	}

	var rows []workflowDefinitionRow
	if err := json.Unmarshal(data, &rows); err != nil {
		return 0, fmt.Errorf("parse %s: %w", path, err)
	}
	if len(rows) == 0 {
		return 0, fmt.Errorf("%s contains no workflow definitions", path)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	stmt, err := tx.PrepareContext(ctx, upsertWorkflowDefinitionSQL)
	if err != nil {
		return 0, fmt.Errorf("prepare upsert: %w", err)
	}
	defer stmt.Close()

	for _, r := range rows {
		if r.WorkflowType == "" || r.Name == "" {
			return 0, fmt.Errorf("workflow definition row missing workflow_type or name: %+v", r)
		}
		if _, err := stmt.ExecContext(ctx, r.WorkflowType, r.Name, r.Module, r.Version, jsonOr(r.Config, "{}"), r.IsActive); err != nil {
			return 0, fmt.Errorf("upsert workflow definition %q: %w", r.WorkflowType, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit: %w", err)
	}
	return len(rows), nil
}
