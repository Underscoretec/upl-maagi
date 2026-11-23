//go:build integration

package seed

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const workflowDefinitionsDDL = `
CREATE SCHEMA IF NOT EXISTS tenant;
CREATE TABLE tenant.workflow_definitions (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    workflow_type text NOT NULL UNIQUE,
    name          text NOT NULL,
    module        text NOT NULL,
    version       integer NOT NULL DEFAULT 1,
    config        jsonb NOT NULL,
    is_active     boolean NOT NULL DEFAULT true,
    created_at    timestamptz NOT NULL DEFAULT now(),
    updated_at    timestamptz NOT NULL DEFAULT now()
);`

func freshWorkflowDefinitionsDB(t *testing.T) *sql.DB {
	t.Helper()
	db := newPGContainer(t)
	_, err := db.ExecContext(context.Background(), workflowDefinitionsDDL)
	require.NoError(t, err)
	return db
}

func TestSeedWorkflowDefinitions_RealFile(t *testing.T) {
	ctx := context.Background()
	db := freshWorkflowDefinitionsDB(t)

	refDir := filepath.Join(repoRoot(t), "configs", "reference")
	require.FileExists(t, filepath.Join(refDir, "workflow_definitions.json"))

	s := NewReferenceSeeder(db, refDir)
	n, err := s.seedWorkflowDefinitions(ctx)
	require.NoError(t, err)
	assert.Equal(t, 5, n)
	assert.Equal(t, 5, count(t, db, "SELECT count(*) FROM tenant.workflow_definitions"))

	// Idempotent + no updated_at churn.
	var before string
	require.NoError(t, db.QueryRow("SELECT max(updated_at)::text FROM tenant.workflow_definitions").Scan(&before))
	_, err = s.seedWorkflowDefinitions(ctx)
	require.NoError(t, err)
	var after string
	require.NoError(t, db.QueryRow("SELECT max(updated_at)::text FROM tenant.workflow_definitions").Scan(&after))
	assert.Equal(t, before, after, "no-op reseed must not bump updated_at")
}

func TestSeedWorkflowDefinitions_FixtureContract(t *testing.T) {
	ctx := context.Background()
	db := freshWorkflowDefinitionsDB(t)

	dir := t.TempDir()
	write := func(json string) {
		require.NoError(t, os.WriteFile(filepath.Join(dir, "workflow_definitions.json"), []byte(json), 0o644))
	}
	write(`[{"workflow_type":"wf","name":"WF","module":"rental","version":1,"config":{"states":["a","b"]},"is_active":true}]`)

	s := NewReferenceSeeder(db, dir)
	_, err := s.seedWorkflowDefinitions(ctx)
	require.NoError(t, err)
	var cfg string
	require.NoError(t, db.QueryRow("SELECT config::text FROM tenant.workflow_definitions WHERE workflow_type='wf'").Scan(&cfg))
	assert.JSONEq(t, `{"states":["a","b"]}`, cfg)

	// Edit propagates.
	write(`[{"workflow_type":"wf","name":"WF v2","module":"financial","version":2,"config":{"states":["a","b","c"]},"is_active":false}]`)
	_, err = s.seedWorkflowDefinitions(ctx)
	require.NoError(t, err)
	var name, module string
	var version int
	var active bool
	require.NoError(t, db.QueryRow("SELECT name, module, version, is_active FROM tenant.workflow_definitions WHERE workflow_type='wf'").Scan(&name, &module, &version, &active))
	assert.Equal(t, "WF v2", name)
	assert.Equal(t, "financial", module)
	assert.Equal(t, 2, version)
	assert.False(t, active)
}
