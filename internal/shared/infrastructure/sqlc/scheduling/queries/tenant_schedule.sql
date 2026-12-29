-- messaging.tenant_schedules — tenant-scoped (ENABLE+FORCE RLS) except the two
-- cross-tenant reads, which go through the SECURITY DEFINER functions
-- messaging.list_active_tenant_schedules() / list_due_tenant_schedules() so the
-- cron scheduler can read every tenant's schedules under the NOBYPASSRLS app_user
-- role (see migration ..._tenant_schedule_cross_tenant_lookup_functions.sql).

-- name: CreateTenantSchedule :exec
INSERT INTO messaging.tenant_schedules (
    id, tenant_id, schedule_definition_id, name, description, timezone,
    cron_expression, occurrence_type, config,
    calendar_event_type, event_title, event_description, event_location,
    event_start_time, event_end_time, event_attendees, event_reminder_minutes,
    is_all_day, is_calendar_event, calendar_event_metadata,
    is_active, status, next_run_at, last_run_at,
    total_runs, successful_runs, failed_runs, last_error, consecutive_failures,
    max_runs, start_date, end_date, tags, metadata,
    created_at, updated_at, deleted_at, created_by, updated_by, version
) VALUES (
    sqlc.arg(id), sqlc.arg(tenant_id), sqlc.arg(schedule_definition_id), sqlc.arg(name), sqlc.arg(description), sqlc.arg(timezone),
    sqlc.arg(cron_expression), sqlc.arg(occurrence_type), sqlc.arg(config),
    sqlc.arg(calendar_event_type), sqlc.arg(event_title), sqlc.arg(event_description), sqlc.arg(event_location),
    sqlc.arg(event_start_time), sqlc.arg(event_end_time), sqlc.arg(event_attendees), sqlc.arg(event_reminder_minutes),
    sqlc.arg(is_all_day), sqlc.arg(is_calendar_event), sqlc.arg(calendar_event_metadata),
    sqlc.arg(is_active), sqlc.arg(status), sqlc.arg(next_run_at), sqlc.arg(last_run_at),
    sqlc.arg(total_runs), sqlc.arg(successful_runs), sqlc.arg(failed_runs), sqlc.arg(last_error), sqlc.arg(consecutive_failures),
    sqlc.arg(max_runs), sqlc.arg(start_date), sqlc.arg(end_date), sqlc.arg(tags), sqlc.arg(metadata),
    sqlc.arg(created_at), sqlc.arg(updated_at), sqlc.arg(deleted_at), sqlc.arg(created_by), sqlc.arg(updated_by), sqlc.arg(version)
);

-- name: GetTenantScheduleByID :one
-- A soft-deleted schedule (deleted_at set) is gone: it is not found.
SELECT * FROM messaging.tenant_schedules WHERE id = $1 AND deleted_at IS NULL;

-- name: GetTenantScheduleByIDAndTenant :one
SELECT * FROM messaging.tenant_schedules WHERE id = $1 AND tenant_id = $2 AND deleted_at IS NULL;

-- name: GetTenantScheduleByIDSystem :one
-- Cross-tenant single-schedule load for the trusted cron executor (SECURITY
-- DEFINER — bypasses RLS). Used only when there is no tenant in the ctx.
SELECT * FROM messaging.get_tenant_schedule_by_id($1);

-- name: CountTenantScheduleByID :one
SELECT COUNT(*) FROM messaging.tenant_schedules WHERE id = $1;

-- name: ListActiveTenantSchedules :many
-- Cross-tenant (startup cron registration) via SECURITY DEFINER fn — bypasses RLS.
SELECT * FROM messaging.list_active_tenant_schedules();

-- name: ListDueTenantSchedules :many
-- Cross-tenant (cron tick) via SECURITY DEFINER fn — bypasses RLS.
SELECT * FROM messaging.list_due_tenant_schedules(sqlc.arg(before)::timestamptz);

-- name: UpdateTenantSchedule :execrows
UPDATE messaging.tenant_schedules SET
    schedule_definition_id = sqlc.arg(schedule_definition_id),
    name = sqlc.arg(name),
    description = sqlc.arg(description),
    timezone = sqlc.arg(timezone),
    cron_expression = sqlc.arg(cron_expression),
    occurrence_type = sqlc.arg(occurrence_type),
    config = sqlc.arg(config),
    calendar_event_type = sqlc.arg(calendar_event_type),
    event_title = sqlc.arg(event_title),
    event_description = sqlc.arg(event_description),
    event_location = sqlc.arg(event_location),
    event_start_time = sqlc.arg(event_start_time),
    event_end_time = sqlc.arg(event_end_time),
    event_attendees = sqlc.arg(event_attendees),
    event_reminder_minutes = sqlc.arg(event_reminder_minutes),
    is_all_day = sqlc.arg(is_all_day),
    is_calendar_event = sqlc.arg(is_calendar_event),
    calendar_event_metadata = sqlc.arg(calendar_event_metadata),
    is_active = sqlc.arg(is_active),
    status = sqlc.arg(status),
    next_run_at = sqlc.arg(next_run_at),
    last_run_at = sqlc.arg(last_run_at),
    total_runs = sqlc.arg(total_runs),
    successful_runs = sqlc.arg(successful_runs),
    failed_runs = sqlc.arg(failed_runs),
    last_error = sqlc.arg(last_error),
    consecutive_failures = sqlc.arg(consecutive_failures),
    max_runs = sqlc.arg(max_runs),
    start_date = sqlc.arg(start_date),
    end_date = sqlc.arg(end_date),
    tags = sqlc.arg(tags),
    metadata = sqlc.arg(metadata),
    updated_at = sqlc.arg(updated_at),
    deleted_at = sqlc.arg(deleted_at),
    updated_by = sqlc.arg(updated_by),
    version = sqlc.arg(version)
WHERE id = sqlc.arg(id);

-- name: UpdateTenantScheduleOptimistic :execrows
UPDATE messaging.tenant_schedules SET
    schedule_definition_id = sqlc.arg(schedule_definition_id),
    name = sqlc.arg(name),
    description = sqlc.arg(description),
    timezone = sqlc.arg(timezone),
    cron_expression = sqlc.arg(cron_expression),
    occurrence_type = sqlc.arg(occurrence_type),
    config = sqlc.arg(config),
    calendar_event_type = sqlc.arg(calendar_event_type),
    event_title = sqlc.arg(event_title),
    event_description = sqlc.arg(event_description),
    event_location = sqlc.arg(event_location),
    event_start_time = sqlc.arg(event_start_time),
    event_end_time = sqlc.arg(event_end_time),
    event_attendees = sqlc.arg(event_attendees),
    event_reminder_minutes = sqlc.arg(event_reminder_minutes),
    is_all_day = sqlc.arg(is_all_day),
    is_calendar_event = sqlc.arg(is_calendar_event),
    calendar_event_metadata = sqlc.arg(calendar_event_metadata),
    is_active = sqlc.arg(is_active),
    status = sqlc.arg(status),
    next_run_at = sqlc.arg(next_run_at),
    last_run_at = sqlc.arg(last_run_at),
    total_runs = sqlc.arg(total_runs),
    successful_runs = sqlc.arg(successful_runs),
    failed_runs = sqlc.arg(failed_runs),
    last_error = sqlc.arg(last_error),
    consecutive_failures = sqlc.arg(consecutive_failures),
    max_runs = sqlc.arg(max_runs),
    start_date = sqlc.arg(start_date),
    end_date = sqlc.arg(end_date),
    tags = sqlc.arg(tags),
    metadata = sqlc.arg(metadata),
    updated_at = sqlc.arg(updated_at),
    deleted_at = sqlc.arg(deleted_at),
    updated_by = sqlc.arg(updated_by),
    version = sqlc.arg(new_version)
WHERE id = sqlc.arg(id) AND version = sqlc.arg(current_version);

-- name: HardDeleteTenantSchedule :execrows
DELETE FROM messaging.tenant_schedules WHERE id = $1;

-- name: SoftDeleteTenantSchedule :execrows
UPDATE messaging.tenant_schedules SET
    deleted_at = sqlc.arg(deleted_at),
    updated_by = sqlc.arg(updated_by),
    updated_at = sqlc.arg(updated_at),
    is_active = false
WHERE id = sqlc.arg(id) AND deleted_at IS NULL;

-- name: UpdateTenantScheduleNextRunAt :execrows
UPDATE messaging.tenant_schedules SET
    next_run_at = sqlc.arg(next_run_at),
    updated_at = sqlc.arg(updated_at)
WHERE id = sqlc.arg(id);

-- name: ExistsTenantScheduleByTenantAndDefinition :one
SELECT COUNT(*) FROM messaging.tenant_schedules
WHERE tenant_id = $1 AND schedule_definition_id = $2 AND deleted_at IS NULL;

-- name: ListTenantSchedulesByTenantAndStatus :many
SELECT * FROM messaging.tenant_schedules
WHERE tenant_id = $1 AND status = $2 AND deleted_at IS NULL
ORDER BY next_run_at ASC;

-- name: ListCalendarEventsByDateRange :many
SELECT * FROM messaging.tenant_schedules
WHERE tenant_id = sqlc.arg(tenant_id)
  AND deleted_at IS NULL
  AND is_active = true
  AND is_calendar_event = true
  AND (
      (occurrence_type = sqlc.arg(one_time)::text AND event_start_time >= sqlc.arg(start_date)::timestamptz AND event_start_time <= sqlc.arg(end_date)::timestamptz)
      OR
      (occurrence_type = sqlc.arg(recurring)::text AND status = sqlc.arg(active_status)::text)
  )
ORDER BY event_start_time ASC, next_run_at ASC;

-- name: ListCalendarEventsByDateRangeForUser :many
-- Per-user variant of ListCalendarEventsByDateRange (Home/My Work Phase 3):
-- restricts to events the user created OR is listed in event_attendees
-- (attendee objects carry a "user_id" key — see event_attendees column
-- comment in 20251123000001_add_calendar_event_support.sql).
SELECT * FROM messaging.tenant_schedules
WHERE tenant_id = sqlc.arg(tenant_id)
  AND deleted_at IS NULL
  AND is_active = true
  AND is_calendar_event = true
  AND (
      created_by = sqlc.arg(user_id)
      OR EXISTS (
          SELECT 1 FROM jsonb_array_elements(event_attendees) AS attendee
          WHERE attendee->>'user_id' = sqlc.arg(user_id)::text
      )
  )
  AND (
      (occurrence_type = sqlc.arg(one_time)::text AND event_start_time >= sqlc.arg(start_date)::timestamptz AND event_start_time <= sqlc.arg(end_date)::timestamptz)
      OR
      (occurrence_type = sqlc.arg(recurring)::text AND status = sqlc.arg(active_status)::text)
  )
ORDER BY event_start_time ASC, next_run_at ASC;

-- name: ListOneTimeEventsByDateRange :many
SELECT * FROM messaging.tenant_schedules
WHERE tenant_id = sqlc.arg(tenant_id)
  AND occurrence_type = sqlc.arg(occurrence_type)
  AND event_start_time >= sqlc.arg(start_date)::timestamptz
  AND event_start_time <= sqlc.arg(end_date)::timestamptz
  AND deleted_at IS NULL
ORDER BY event_start_time ASC;

-- name: ListRecurringSchedules :many
SELECT * FROM messaging.tenant_schedules
WHERE tenant_id = sqlc.arg(tenant_id)
  AND occurrence_type = sqlc.arg(occurrence_type)
  AND deleted_at IS NULL
  AND (sqlc.narg(is_active)::boolean IS NULL OR is_active = sqlc.narg(is_active))
ORDER BY next_run_at ASC;

-- name: ListTenantSchedulesByOccurrenceType :many
SELECT * FROM messaging.tenant_schedules
WHERE tenant_id = $1 AND occurrence_type = $2 AND deleted_at IS NULL
ORDER BY created_at DESC;

-- name: ListActiveSchedulesByTenant :many
SELECT * FROM messaging.tenant_schedules
WHERE tenant_id = $1 AND is_active = true AND status = 'active' AND deleted_at IS NULL
ORDER BY next_run_at ASC;

-- name: ListSchedulesNeedingAttention :many
SELECT * FROM messaging.tenant_schedules
WHERE tenant_id = sqlc.arg(tenant_id)
  AND deleted_at IS NULL
  AND (consecutive_failures >= 3 OR (status = sqlc.arg(paused_status)::text AND last_error IS NOT NULL))
ORDER BY consecutive_failures DESC, last_run_at DESC;

-- name: ClaimTenantScheduleDue :execrows
-- Atomic claim for the River schedule dispatcher: advance next_run_at to the next
-- computed slot (or NULL for a one-time event) ONLY if next_run_at still equals the
-- value the dispatcher observed when it selected this row as due. Exactly one
-- concurrent dispatcher wins (rowcount 1) → the winner enqueues the execute job;
-- losers see rowcount 0. Runs tenant-scoped under RunInTenantTx (FORCE RLS).
UPDATE messaging.tenant_schedules SET
    next_run_at = sqlc.narg(new_next_run_at)::timestamptz,
    updated_at = sqlc.arg(updated_at)::timestamptz,
    version = version + 1
WHERE id = sqlc.arg(id)
  AND status = 'active' AND is_active = true AND deleted_at IS NULL
  AND next_run_at IS NOT DISTINCT FROM sqlc.narg(observed_next_run_at)::timestamptz;
