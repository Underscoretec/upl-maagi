-- +goose Up
-- Migration: Grant permissions on lease_party_events to maagi_app role
-- Purpose: Allow the application role to access the lease_party_events table
-- Date: 2026-03-03

GRANT SELECT, INSERT, UPDATE, DELETE ON rental.lease_party_events TO maagi_app;

-- +goose Down
REVOKE SELECT, INSERT, UPDATE, DELETE ON rental.lease_party_events FROM maagi_app;
