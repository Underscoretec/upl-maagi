package seed

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
)

// scheduleDefinitionsFile holds the GLOBAL schedule-definition catalog
// (messaging.schedule_definitions — no tenant_id; the platform's schedule
// taxonomy that tenant schedules are instantiated from). Immutable platform
// catalog → sync semantics (ON CONFLICT DO UPDATE), keyed on schedule_type
// (schedule_definitions_schedule_type_key).
const scheduleDefinitionsFile = "schedule_definitions.json"

type scheduleDefinitionRow struct {
	ScheduleType          string          `json:"schedule_type"`
	Name                  string          `json:"name"`
	Description           *string         `json:"description"`
	Category              string          `json:"category"`
	EventType             string          `json:"event_type"`
	EventStream           string          `json:"event_stream"`
	DefaultCronExpression *string         `json:"default_cron_expression"`
	DefaultConfig         json.RawMessage `json:"default_config"`
	AvailableChannels     json.RawMessage `json:"available_channels"`
	ConfigurableFields    json.RawMessage `json:"configurable_fields"`
	IsSystemSchedule      bool            `json:"is_system_schedule"`
	IsActive              bool            `json:"is_active"`
	Tags                  json.RawMessage `json:"tags"`
	Metadata              json.RawMessage `json:"metadata"`
}

const upsertScheduleDefinitionSQL = `
INSERT INTO messaging.schedule_definitions
    (schedule_type, name, description, category, event_type, event_stream,
     default_cron_expression, default_config, available_channels, configurable_fields,
     is_system_schedule, is_active, tags, metadata)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8::jsonb,$9::jsonb,$10::jsonb,$11,$12,$13::jsonb,$14::jsonb)
ON CONFLICT (schedule_type) DO UPDATE SET
    name                    = EXCLUDED.name,
    description             = EXCLUDED.description,
    category                = EXCLUDED.category,
    event_type              = EXCLUDED.event_type,
    event_stream            = EXCLUDED.event_stream,
    default_cron_expression = EXCLUDED.default_cron_expression,
    default_config          = EXCLUDED.default_config,
    available_channels      = EXCLUDED.available_channels,
    configurable_fields     = EXCLUDED.configurable_fields,
    is_system_schedule      = EXCLUDED.is_system_schedule,
    is_active               = EXCLUDED.is_active,
    tags                    = EXCLUDED.tags,
    metadata                = EXCLUDED.metadata,
    updated_at              = now()
WHERE messaging.schedule_definitions.name                    IS DISTINCT FROM EXCLUDED.name
   OR messaging.schedule_definitions.description             IS DISTINCT FROM EXCLUDED.description
   OR messaging.schedule_definitions.category                IS DISTINCT FROM EXCLUDED.category
   OR messaging.schedule_definitions.event_type              IS DISTINCT FROM EXCLUDED.event_type
   OR messaging.schedule_definitions.event_stream            IS DISTINCT FROM EXCLUDED.event_stream
   OR messaging.schedule_definitions.default_cron_expression IS DISTINCT FROM EXCLUDED.default_cron_expression
   OR messaging.schedule_definitions.default_config          IS DISTINCT FROM EXCLUDED.default_config
   OR messaging.schedule_definitions.available_channels      IS DISTINCT FROM EXCLUDED.available_channels
   OR messaging.schedule_definitions.configurable_fields     IS DISTINCT FROM EXCLUDED.configurable_fields
   OR messaging.schedule_definitions.is_system_schedule      IS DISTINCT FROM EXCLUDED.is_system_schedule
   OR messaging.schedule_definitions.is_active               IS DISTINCT FROM EXCLUDED.is_active
   OR messaging.schedule_definitions.tags                    IS DISTINCT FROM EXCLUDED.tags
   OR messaging.schedule_definitions.metadata                IS DISTINCT FROM EXCLUDED.metadata`

// seedScheduleDefinitions loads the global schedule-definition catalog and syncs
// it. Returns the number of rows processed; absent file → (0, nil).
func (s *ReferenceSeeder) seedScheduleDefinitions(ctx context.Context) (int, error) {
	path := filepath.Join(s.dir, scheduleDefinitionsFile)
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			log.Printf("⚠️ reference seed: %s absent — skipping schedule definitions", path)
			return 0, nil
		}
		return 0, fmt.Errorf("read %s: %w", path, err)
	}

	var rows []scheduleDefinitionRow
	if err := json.Unmarshal(data, &rows); err != nil {
		return 0, fmt.Errorf("parse %s: %w", path, err)
	}
	if len(rows) == 0 {
		return 0, fmt.Errorf("%s contains no schedule definitions", path)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	stmt, err := tx.PrepareContext(ctx, upsertScheduleDefinitionSQL)
	if err != nil {
		return 0, fmt.Errorf("prepare upsert: %w", err)
	}
	defer stmt.Close()

	for _, r := range rows {
		if r.ScheduleType == "" || r.Name == "" {
			return 0, fmt.Errorf("schedule definition row missing schedule_type or name: %+v", r)
		}
		if _, err := stmt.ExecContext(ctx,
			r.ScheduleType, r.Name, r.Description, r.Category, r.EventType, r.EventStream,
			r.DefaultCronExpression,
			jsonOr(r.DefaultConfig, "{}"), jsonOr(r.AvailableChannels, "[]"), jsonOr(r.ConfigurableFields, "{}"),
			r.IsSystemSchedule, r.IsActive, jsonOr(r.Tags, "[]"), jsonOr(r.Metadata, "{}"),
		); err != nil {
			return 0, fmt.Errorf("upsert schedule definition %q: %w", r.ScheduleType, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit: %w", err)
	}
	return len(rows), nil
}

// jsonOr returns the raw JSON text, or def when it is empty/absent — so a missing
// jsonb field in the source becomes its column default rather than SQL NULL.
func jsonOr(raw json.RawMessage, def string) string {
	if len(raw) == 0 || string(raw) == "null" {
		return def
	}
	return string(raw)
}
