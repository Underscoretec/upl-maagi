-- +goose Up
-- +goose StatementBegin

-- Migration: Grant permissions on engagement schema to maagi_app role
-- Purpose: The engagement schema was created in 20260213000001 but without
--          granting access to the application role (maagi_app). All API requests
--          run as maagi_app which is subject to RLS, so it needs explicit grants.
-- Date: 2026-02-13

-- Grant to CURRENT_USER (migration runner)
GRANT USAGE ON SCHEMA engagement TO CURRENT_USER;
GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA engagement TO CURRENT_USER;

-- Grant to maagi_app (application role, subject to RLS)
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'maagi_app') THEN
        EXECUTE 'GRANT USAGE ON SCHEMA engagement TO maagi_app';
        EXECUTE 'GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA engagement TO maagi_app';
        EXECUTE 'GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA engagement TO maagi_app';
        EXECUTE 'ALTER DEFAULT PRIVILEGES IN SCHEMA engagement GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO maagi_app';
        EXECUTE 'ALTER DEFAULT PRIVILEGES IN SCHEMA engagement GRANT USAGE, SELECT ON SEQUENCES TO maagi_app';
    END IF;
END $$;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'maagi_app') THEN
        EXECUTE 'REVOKE ALL ON ALL TABLES IN SCHEMA engagement FROM maagi_app';
        EXECUTE 'REVOKE ALL ON ALL SEQUENCES IN SCHEMA engagement FROM maagi_app';
        EXECUTE 'REVOKE USAGE ON SCHEMA engagement FROM maagi_app';
    END IF;
END $$;

-- +goose StatementEnd
