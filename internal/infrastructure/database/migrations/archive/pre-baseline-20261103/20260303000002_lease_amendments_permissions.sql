-- +goose Up
-- +goose StatementBegin

-- Migration: Grant maagi_app permissions on lease_amendments table
-- Purpose: Ensure the app role can access the new lease_amendments table.
--          Separate migration to avoid grant rollback if a later migration fails.
-- Date: 2026-03-03

DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'maagi_app') THEN
        EXECUTE 'GRANT SELECT, INSERT, UPDATE, DELETE ON rental.lease_amendments TO maagi_app';
        EXECUTE 'GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA rental TO maagi_app';
    END IF;
END $$;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'maagi_app') THEN
        EXECUTE 'REVOKE SELECT, INSERT, UPDATE, DELETE ON rental.lease_amendments FROM maagi_app';
    END IF;
END $$;
-- +goose StatementEnd
