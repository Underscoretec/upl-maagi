-- +goose Up
-- +goose StatementBegin

-- Migration: Grant permissions on sales schema to maagi_app role
-- Purpose: App connects as maagi_app (non-superuser, subject to RLS)
-- Date: 2026-02-21

GRANT USAGE ON SCHEMA sales TO maagi_app;
GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA sales TO maagi_app;
GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA sales TO maagi_app;
ALTER DEFAULT PRIVILEGES IN SCHEMA sales GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO maagi_app;
ALTER DEFAULT PRIVILEGES IN SCHEMA sales GRANT USAGE, SELECT ON SEQUENCES TO maagi_app;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
REVOKE ALL ON ALL TABLES IN SCHEMA sales FROM maagi_app;
REVOKE ALL ON ALL SEQUENCES IN SCHEMA sales FROM maagi_app;
REVOKE USAGE ON SCHEMA sales FROM maagi_app;
ALTER DEFAULT PRIVILEGES IN SCHEMA sales REVOKE ALL ON TABLES FROM maagi_app;
ALTER DEFAULT PRIVILEGES IN SCHEMA sales REVOKE ALL ON SEQUENCES FROM maagi_app;
-- +goose StatementEnd
