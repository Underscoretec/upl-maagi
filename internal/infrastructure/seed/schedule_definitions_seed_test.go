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

// scheduleDefinitionsDDL mirrors messaging.schedule_definitions (PK + unique
// schedule_type + category CHECK + jsonb defaults).
const scheduleDefinitionsDDL = `
CREATE SCHEMA IF NOT EXISTS messaging;
CREATE TABLE messaging.schedule_definitions (
    id                      uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    schedule_type           varchar NOT NULL UNIQUE,
    name                    varchar NOT NULL,
    description             text,
    category                varchar NOT NULL CHECK (category IN ('notification','financial','reporting','maintenance','system','calendar_event')),
    event_type              varchar NOT NULL,
    event_stream            varchar NOT NULL DEFAULT 'schedule-events',
    default_cron_expression varchar,
    default_config          jsonb DEFAULT '{}'::jsonb,
    available_channels      jsonb DEFAULT '[]'::jsonb,
    configurable_fields     jsonb DEFAULT '{}'::jsonb,
    is_system_schedule      boolean NOT NULL DEFAULT false,
    is_active               boolean NOT NULL DEFAULT true,
    tags                    jsonb DEFAULT '[]'::jsonb,
    metadata                jsonb DEFAULT '{}'::jsonb,
    created_at              timestamptz NOT NULL DEFAULT now(),
    updated_at              timestamptz NOT NULL DEFAULT now()
);`

func freshScheduleDefinitionsDB(t *testing.T) *sql.DB {
	t.Helper()
	db := newPGContainer(t)
	_, err := db.ExecContext(context.Background(), scheduleDefinitionsDDL)
	require.NoError(t, err)
	return db
}

func TestSeedScheduleDefinitions_RealFile(t *testing.T) {
	ctx := context.Background()
	db := freshScheduleDefinitionsDB(t)

	refDir := filepath.Join(repoRoot(t), "configs", "reference")
	require.FileExists(t, filepath.Join(refDir, "schedule_definitions.json"))

	s := NewReferenceSeeder(db, refDir)
	n, err := s.seedScheduleDefinitions(ctx)
	require.NoError(t, err)
	assert.Equal(t, 19, n)
	assert.Equal(t, 19, count(t, db, "SELECT count(*) FROM messaging.schedule_definitions"))

	// Idempotent + no updated_at churn.
	var before string
	require.NoError(t, db.QueryRow("SELECT max(updated_at)::text FROM messaging.schedule_definitions").Scan(&before))
	_, err = s.seedScheduleDefinitions(ctx)
	require.NoError(t, err)
	var after string
	require.NoError(t, db.QueryRow("SELECT max(updated_at)::text FROM messaging.schedule_definitions").Scan(&after))
	assert.Equal(t, before, after, "no-op reseed must not bump updated_at")
	assert.Equal(t, 19, count(t, db, "SELECT count(*) FROM messaging.schedule_definitions"))
}

func TestSeedScheduleDefinitions_FixtureContract(t *testing.T) {
	ctx := context.Background()
	db := freshScheduleDefinitionsDB(t)

	dir := t.TempDir()
	write := func(json string) {
		require.NoError(t, os.WriteFile(filepath.Join(dir, "schedule_definitions.json"), []byte(json), 0o644))
	}
	// Omit jsonb fields + description/cron to exercise column defaults / NULLs.
	write(`[
      {"schedule_type":"foo","name":"Foo","category":"system","event_type":"foo.fired","event_stream":"schedule-events","is_system_schedule":true,"is_active":true}
    ]`)

	s := NewReferenceSeeder(db, dir)
	_, err := s.seedScheduleDefinitions(ctx)
	require.NoError(t, err)

	var cfg, channels, tags string
	var desc, cron sql.NullString
	require.NoError(t, db.QueryRow(`SELECT default_config::text, available_channels::text, tags::text, description, default_cron_expression
	    FROM messaging.schedule_definitions WHERE schedule_type='foo'`).Scan(&cfg, &channels, &tags, &desc, &cron))
	assert.Equal(t, "{}", cfg, "missing jsonb object → column default")
	assert.Equal(t, "[]", channels)
	assert.Equal(t, "[]", tags)
	assert.False(t, desc.Valid, "missing description → NULL")
	assert.False(t, cron.Valid, "missing cron → NULL")

	// Edit propagates.
	write(`[
      {"schedule_type":"foo","name":"Foo Renamed","description":"now set","category":"financial","event_type":"foo.fired","event_stream":"schedule-events","default_config":{"k":1},"is_system_schedule":true,"is_active":false}
    ]`)
	_, err = s.seedScheduleDefinitions(ctx)
	require.NoError(t, err)
	var name, category, cfg2 string
	var active bool
	require.NoError(t, db.QueryRow(`SELECT name, category, default_config::text, is_active FROM messaging.schedule_definitions WHERE schedule_type='foo'`).Scan(&name, &category, &cfg2, &active))
	assert.Equal(t, "Foo Renamed", name)
	assert.Equal(t, "financial", category)
	assert.JSONEq(t, `{"k":1}`, cfg2)
	assert.False(t, active)
}
