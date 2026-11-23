-- +goose Up
-- +goose StatementBegin
-- Migration: Rename schema `audit_management` → `audit` (schema-rename track, step 5).
-- Purpose:   docs/proposals/architecture/config-schema-consolidation/schema-rename-execution-runbook.md
--            (drop the `_management` suffix; `audit` is the audit-domain schema,
--            shared by the audit module (audit_events) and the auth module
--            (authorization_decisions)).
--
-- `ALTER SCHEMA … RENAME` is a single catalog op: the partitioned `audit_events`
-- parent AND all 15 of its monthly child partitions, `authorization_decisions`,
-- their indexes, RLS policies, grants, and all 5 functions follow by OID. No data
-- copy, no re-grant, no policy/index rewrite, no partition re-attach.
--
-- migration_role-runnable: migration_role OWNS the `audit_management` schema, and
-- RENAME needs only owner + CREATE-on-database (both held) — not superuser.
--
-- FUNCTION-BODY GOTCHA: `RENAME` moves functions by OID but does NOT rewrite their
-- bodies. The 3 SECURITY DEFINER functions (set_tenant_context, clear_tenant_context,
-- validate_tenant_access) reference the schema only by their own (now-renamed) name,
-- so they need no body rewrite. But the 2 partition-maintenance functions embed the
-- schema name in their bodies (string literals + dynamic DDL), so they are
-- CREATE OR REPLACE'd below to target `audit.*`. (Same pattern as health's cleanup_*.)
--
-- Deploy note: low-reference at the catalog level, so NO transitional view (per the
-- runbook low-ref guidance); prod cuts over once at the end for all renames.
--
-- The matching codemod (audit + auth sqlc query files, the raw-SQL
-- postgres_audit_repository, cross-module reset lists/comments, scripts) ships in
-- the SAME PR so new code targets `audit.*`. sqlc regenerates the auth gen package
-- (AuditManagementAuthorizationDecision → AuditAuthorizationDecision type name).
ALTER SCHEMA audit_management RENAME TO audit;
-- +goose StatementEnd

-- +goose StatementBegin
-- Rewrite the two partition-maintenance function bodies to target `audit.*`
-- (RENAME moved the functions but left their bodies pointing at audit_management.*).
CREATE OR REPLACE FUNCTION audit.cleanup_old_partitions(retention_months integer DEFAULT 12)
 RETURNS integer
 LANGUAGE plpgsql
AS $function$
DECLARE
    partition_record RECORD;
    cutoff_date DATE;
    dropped_count INTEGER := 0;
BEGIN
    cutoff_date := date_trunc('month', CURRENT_DATE) - (retention_months || ' months')::INTERVAL;

    FOR partition_record IN
        SELECT schemaname, tablename
        FROM pg_tables
        WHERE schemaname = 'audit'
        AND tablename LIKE 'audit_events_%'
        AND tablename ~ '^audit_events_\d{4}_\d{2}$'
    LOOP
        -- Extract date from partition name and check if it's older than cutoff
        DECLARE
            partition_year INTEGER;
            partition_month INTEGER;
            partition_date DATE;
        BEGIN
            partition_year := substring(partition_record.tablename from 'audit_events_(\d{4})_\d{2}')::INTEGER;
            partition_month := substring(partition_record.tablename from 'audit_events_\d{4}_(\d{2})')::INTEGER;
            partition_date := make_date(partition_year, partition_month, 1);

            IF partition_date < cutoff_date THEN
                EXECUTE format('DROP TABLE IF EXISTS audit.%I', partition_record.tablename);
                RAISE NOTICE 'Dropped old partition: %', partition_record.tablename;
                dropped_count := dropped_count + 1;
            END IF;
        EXCEPTION
            WHEN OTHERS THEN
                RAISE WARNING 'Failed to process partition %: %', partition_record.tablename, SQLERRM;
        END;
    END LOOP;

    RETURN dropped_count;
END;
$function$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION audit.create_monthly_partition(partition_date date)
 RETURNS void
 LANGUAGE plpgsql
AS $function$
DECLARE
    start_date DATE;
    end_date DATE;
    partition_name TEXT;
    year_month TEXT;
BEGIN
    start_date := date_trunc('month', partition_date);
    end_date := start_date + INTERVAL '1 month';
    year_month := to_char(start_date, 'YYYY_MM');
    partition_name := 'audit_events_' || year_month;

    -- Check if partition already exists
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.tables
        WHERE table_schema = 'audit'
        AND table_name = partition_name
    ) THEN
        EXECUTE format('CREATE TABLE audit.%I PARTITION OF audit.audit_events FOR VALUES FROM (%L) TO (%L)',
                       partition_name, start_date, end_date);

        RAISE NOTICE 'Created partition % for date range % to %', partition_name, start_date, end_date;
    ELSE
        RAISE NOTICE 'Partition % already exists', partition_name;
    END IF;
END;
$function$;
-- +goose StatementEnd

-- +goose StatementBegin
-- Guard: fail loudly on a half-applied environment.
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM information_schema.schemata WHERE schema_name = 'audit') THEN
        RAISE EXCEPTION 'schema rename failed: audit schema not present';
    END IF;
    IF EXISTS (SELECT 1 FROM information_schema.schemata WHERE schema_name = 'audit_management') THEN
        RAISE EXCEPTION 'schema rename incomplete: audit_management schema still present';
    END IF;
    IF NOT EXISTS (
        SELECT 1 FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace
        WHERE n.nspname = 'audit' AND c.relname = 'audit_events' AND c.relkind = 'p'
    ) THEN
        RAISE EXCEPTION 'schema rename incomplete: partitioned audit.audit_events not present';
    END IF;
END $$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER SCHEMA audit RENAME TO audit_management;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION audit_management.cleanup_old_partitions(retention_months integer DEFAULT 12)
 RETURNS integer
 LANGUAGE plpgsql
AS $function$
DECLARE
    partition_record RECORD;
    cutoff_date DATE;
    dropped_count INTEGER := 0;
BEGIN
    cutoff_date := date_trunc('month', CURRENT_DATE) - (retention_months || ' months')::INTERVAL;

    FOR partition_record IN
        SELECT schemaname, tablename
        FROM pg_tables
        WHERE schemaname = 'audit_management'
        AND tablename LIKE 'audit_events_%'
        AND tablename ~ '^audit_events_\d{4}_\d{2}$'
    LOOP
        DECLARE
            partition_year INTEGER;
            partition_month INTEGER;
            partition_date DATE;
        BEGIN
            partition_year := substring(partition_record.tablename from 'audit_events_(\d{4})_\d{2}')::INTEGER;
            partition_month := substring(partition_record.tablename from 'audit_events_\d{4}_(\d{2})')::INTEGER;
            partition_date := make_date(partition_year, partition_month, 1);

            IF partition_date < cutoff_date THEN
                EXECUTE format('DROP TABLE IF EXISTS audit_management.%I', partition_record.tablename);
                RAISE NOTICE 'Dropped old partition: %', partition_record.tablename;
                dropped_count := dropped_count + 1;
            END IF;
        EXCEPTION
            WHEN OTHERS THEN
                RAISE WARNING 'Failed to process partition %: %', partition_record.tablename, SQLERRM;
        END;
    END LOOP;

    RETURN dropped_count;
END;
$function$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION audit_management.create_monthly_partition(partition_date date)
 RETURNS void
 LANGUAGE plpgsql
AS $function$
DECLARE
    start_date DATE;
    end_date DATE;
    partition_name TEXT;
    year_month TEXT;
BEGIN
    start_date := date_trunc('month', partition_date);
    end_date := start_date + INTERVAL '1 month';
    year_month := to_char(start_date, 'YYYY_MM');
    partition_name := 'audit_events_' || year_month;

    IF NOT EXISTS (
        SELECT 1 FROM information_schema.tables
        WHERE table_schema = 'audit_management'
        AND table_name = partition_name
    ) THEN
        EXECUTE format('CREATE TABLE audit_management.%I PARTITION OF audit_management.audit_events FOR VALUES FROM (%L) TO (%L)',
                       partition_name, start_date, end_date);

        RAISE NOTICE 'Created partition % for date range % to %', partition_name, start_date, end_date;
    ELSE
        RAISE NOTICE 'Partition % already exists', partition_name;
    END IF;
END;
$function$;
-- +goose StatementEnd
