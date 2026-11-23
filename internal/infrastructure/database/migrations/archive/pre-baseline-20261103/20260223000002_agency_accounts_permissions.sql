-- Migration: Grant permissions on agency_accounts to maagi_app role
-- Purpose: Allow the application role to access the agency_accounts table
-- Date: 2026-02-23
-- Note: Separate migration so permissions don't roll back if a later migration fails

-- +goose Up

-- Grant permissions for the agency_accounts table to maagi_app
GRANT SELECT, INSERT, UPDATE, DELETE ON financial.agency_accounts TO maagi_app;

-- +goose Down
REVOKE SELECT, INSERT, UPDATE, DELETE ON financial.agency_accounts FROM maagi_app;
