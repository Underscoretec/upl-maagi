-- +goose Up
-- Migration: Grant permissions on lease_transfers to maagi_app role
-- Purpose: Allow the application role to access the lease_transfers table
-- Date: 2026-03-03

GRANT SELECT, INSERT, UPDATE, DELETE ON rental.lease_transfers TO maagi_app;

-- +goose Down
REVOKE SELECT, INSERT, UPDATE, DELETE ON rental.lease_transfers FROM maagi_app;
