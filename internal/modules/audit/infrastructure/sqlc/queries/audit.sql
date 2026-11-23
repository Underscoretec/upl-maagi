-- Audit module sqlc queries.
-- Runs on the RLS-bypassing superuser pgx pool (SuperPgxPool). The dynamic filter
-- queries (QueryEvents/GetAuditTrail/GetAuditStats) can't be sqlc (runtime-built
-- WHERE clauses) and stay raw pgx; DDL (CreatePartition) + batch (RecordEvents)
-- land in Phase 3 (see docs/proposals/architecture/gorm-exit/audit-sqlc-migration.md).

-- name: GetAuditEventData :one
-- Backs GetEventByID: the full event is stored as a single jsonb column
-- (protojson); the caller unmarshals it back to the protobuf.
SELECT event_data FROM audit.audit_events WHERE event_id = $1;

-- name: DeleteAuditEventsBefore :execrows
-- Backs DeleteOldEvents (retention purge).
DELETE FROM audit.audit_events WHERE "timestamp" < $1;

-- name: RecordAuditEvent :exec
-- Backs RecordEvent: a single static insert. The full protobuf is stored as the
-- event_data jsonb (protojson); the other columns are indexed projections. Runs on
-- a tenant-context-pinned connection (set_tenant_context) when a tenant is present.
INSERT INTO audit.audit_events (
    event_id, correlation_id, "timestamp", service_name, method_name, protocol,
    user_id, tenant_id, session_id, duration_ms, request_size_bytes,
    response_size_bytes, status_code, error_message, event_data
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15
);
