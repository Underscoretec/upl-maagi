-- +goose Up
-- +goose StatementBegin
-- Migration: Rename schema `health_management` → `health` (schema-rename track, step 3).
-- Purpose:   docs/proposals/architecture/config-schema-consolidation/schema-rename-execution-runbook.md
--            (drop the `_management` suffix; `health` is the platform-health domain schema).
--
-- `ALTER SCHEMA … RENAME` is a single catalog op: every contained object — the four tables
-- (health_metrics, service_health_snapshots, platform_health_aggregates, tenant_health_scores),
-- all indexes, the RLS policies (wave3 20260318000003 + 20260201160000) and grants — follows by OID.
-- No data copy, no re-grant, no policy/index rewrite.
--
-- migration_role-runnable: migration_role OWNS the `health_management` schema, and RENAME needs only
-- owner + CREATE-on-database (both held) — not superuser.
--
-- Deploy note: `health_management` is low-reference, so NO transitional view is scaffolded (per the
-- runbook's low-ref guidance). Blue/green overlap is seconds; health metrics are operational (not
-- customer data), so a few writes lost in the window are acceptable. Per the deployment-cadence
-- decision, prod cuts over once at the end for all renames.
--
-- The matching codemod (raw SQL in the 3 health services, the GORM TableName() in the domain, the
-- reset-parity exclusion set + reset test fixture, and the sqlmock regexes) ships in the SAME PR so
-- new code targets `health.*`. This step also converts the two real-table query paths
-- (tenant_health_scores, platform_health_aggregates) to sqlc — adding the compile/schema safety net
-- this schema previously lacked (it was the only all-raw-SQL rename).
ALTER SCHEMA health_management RENAME TO health;
-- +goose StatementEnd

-- +goose StatementBegin
-- Guard: fail loudly on a half-applied environment.
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM information_schema.schemata WHERE schema_name = 'health') THEN
        RAISE EXCEPTION 'schema rename failed: health schema not present';
    END IF;
    IF EXISTS (SELECT 1 FROM information_schema.schemata WHERE schema_name = 'health_management') THEN
        RAISE EXCEPTION 'schema rename incomplete: health_management schema still present';
    END IF;
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
-- ALTER SCHEMA RENAME moves these two cleanup functions by OID but does NOT rewrite
-- their bodies (schema-qualified table names are stored as text), so they would fail
-- post-rename with "relation health_management.* does not exist". Redefine both so the
-- bodies target health.*. (SQL-only retention helpers, no Go callers; fixed for
-- correctness so a future scheduled-retention wiring doesn't hit a dead reference.)
CREATE OR REPLACE FUNCTION health.cleanup_old_metrics(retention_days integer DEFAULT 90, target_tenant_id uuid DEFAULT NULL::uuid) RETURNS integer
    LANGUAGE plpgsql
    AS $$
DECLARE
    deleted_count INTEGER;
BEGIN
    IF target_tenant_id IS NOT NULL THEN
        DELETE FROM health.health_metrics
        WHERE tenant_id = target_tenant_id
        AND created_at < NOW() - (retention_days || ' days')::INTERVAL;
    ELSE
        DELETE FROM health.health_metrics
        WHERE created_at < NOW() - (retention_days || ' days')::INTERVAL;
    END IF;
    GET DIAGNOSTICS deleted_count = ROW_COUNT;
    RETURN deleted_count;
END;
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION health.cleanup_old_snapshots(retention_days integer DEFAULT 30, target_tenant_id uuid DEFAULT NULL::uuid) RETURNS integer
    LANGUAGE plpgsql
    AS $$
DECLARE
    deleted_count INTEGER;
BEGIN
    IF target_tenant_id IS NOT NULL THEN
        DELETE FROM health.service_health_snapshots
        WHERE tenant_id = target_tenant_id
        AND created_at < NOW() - (retention_days || ' days')::INTERVAL
        AND id NOT IN (
            SELECT DISTINCT ON (service_name) id
            FROM health.service_health_snapshots
            WHERE tenant_id = target_tenant_id
            ORDER BY service_name, last_health_check DESC
        );
    ELSE
        DELETE FROM health.service_health_snapshots
        WHERE created_at < NOW() - (retention_days || ' days')::INTERVAL
        AND id NOT IN (
            SELECT DISTINCT ON (tenant_id, service_name) id
            FROM health.service_health_snapshots
            ORDER BY tenant_id, service_name, last_health_check DESC
        );
    END IF;
    GET DIAGNOSTICS deleted_count = ROW_COUNT;
    RETURN deleted_count;
END;
$$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER SCHEMA health RENAME TO health_management;
-- +goose StatementEnd

-- +goose StatementBegin
-- Restore the cleanup-function bodies to health_management.* (mirror of Up).
CREATE OR REPLACE FUNCTION health_management.cleanup_old_metrics(retention_days integer DEFAULT 90, target_tenant_id uuid DEFAULT NULL::uuid) RETURNS integer
    LANGUAGE plpgsql
    AS $$
DECLARE
    deleted_count INTEGER;
BEGIN
    IF target_tenant_id IS NOT NULL THEN
        DELETE FROM health_management.health_metrics
        WHERE tenant_id = target_tenant_id
        AND created_at < NOW() - (retention_days || ' days')::INTERVAL;
    ELSE
        DELETE FROM health_management.health_metrics
        WHERE created_at < NOW() - (retention_days || ' days')::INTERVAL;
    END IF;
    GET DIAGNOSTICS deleted_count = ROW_COUNT;
    RETURN deleted_count;
END;
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION health_management.cleanup_old_snapshots(retention_days integer DEFAULT 30, target_tenant_id uuid DEFAULT NULL::uuid) RETURNS integer
    LANGUAGE plpgsql
    AS $$
DECLARE
    deleted_count INTEGER;
BEGIN
    IF target_tenant_id IS NOT NULL THEN
        DELETE FROM health_management.service_health_snapshots
        WHERE tenant_id = target_tenant_id
        AND created_at < NOW() - (retention_days || ' days')::INTERVAL
        AND id NOT IN (
            SELECT DISTINCT ON (service_name) id
            FROM health_management.service_health_snapshots
            WHERE tenant_id = target_tenant_id
            ORDER BY service_name, last_health_check DESC
        );
    ELSE
        DELETE FROM health_management.service_health_snapshots
        WHERE created_at < NOW() - (retention_days || ' days')::INTERVAL
        AND id NOT IN (
            SELECT DISTINCT ON (tenant_id, service_name) id
            FROM health_management.service_health_snapshots
            ORDER BY tenant_id, service_name, last_health_check DESC
        );
    END IF;
    GET DIAGNOSTICS deleted_count = ROW_COUNT;
    RETURN deleted_count;
END;
$$;
-- +goose StatementEnd
