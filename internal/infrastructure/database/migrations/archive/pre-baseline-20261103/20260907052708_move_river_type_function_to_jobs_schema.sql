-- Self-heal River's `river_job_state` enum type and `river_job_state_in_bitmask`
-- function into the `jobs` schema on any database where they were left behind in
-- `public`.
--
-- Why this exists: 20260907022422_move_river_tables_to_jobs_schema moved the five
-- river_* tables AND (in its final form) the enum type + function into `jobs`.
-- Some databases applied an INTERIM version of that migration that moved only the
-- tables, before the type/function ALTERs were added. Goose tracks a migration by
-- version_id and never re-runs it, so those databases are stuck half-migrated:
-- tables in `jobs`, type + function still in `public`. River (river.Config.Schema
-- = "jobs") then emits `jobs.river_job_state` / `jobs.river_job_state_in_bitmask`
-- and fails with 42704 / 42883.
--
-- This migration is idempotent: it moves each object ONLY if it is still in
-- `public`, so it repairs a half-migrated DB and is a no-op on a fresh/prod DB
-- where 20260907022422 already placed both in `jobs`. Move the FUNCTION first
-- (its `river_job_state` argument type still resolves via the search_path while
-- the type is in `public`), then the TYPE.

-- +goose Up
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM pg_proc p
        JOIN pg_namespace n ON n.oid = p.pronamespace
        WHERE p.proname = 'river_job_state_in_bitmask' AND n.nspname = 'public'
    ) THEN
        ALTER FUNCTION public.river_job_state_in_bitmask(bit, river_job_state) SET SCHEMA jobs;
    END IF;

    IF EXISTS (
        SELECT 1 FROM pg_type t
        JOIN pg_namespace n ON n.oid = t.typnamespace
        WHERE t.typname = 'river_job_state' AND n.nspname = 'public'
    ) THEN
        ALTER TYPE public.river_job_state SET SCHEMA jobs;
    END IF;
END $$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM pg_type t
        JOIN pg_namespace n ON n.oid = t.typnamespace
        WHERE t.typname = 'river_job_state' AND n.nspname = 'jobs'
    ) THEN
        ALTER TYPE jobs.river_job_state SET SCHEMA public;
    END IF;

    IF EXISTS (
        SELECT 1 FROM pg_proc p
        JOIN pg_namespace n ON n.oid = p.pronamespace
        WHERE p.proname = 'river_job_state_in_bitmask' AND n.nspname = 'jobs'
    ) THEN
        ALTER FUNCTION jobs.river_job_state_in_bitmask(bit, river_job_state) SET SCHEMA public;
    END IF;
END $$;
-- +goose StatementEnd
