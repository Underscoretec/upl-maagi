-- +goose Up
-- +goose StatementBegin
-- Migration: Rename tenant_responsibilities to renter_responsibilities in lease_terms
-- Purpose: Consistent terminology in JSONB fields
-- Part of: Renter terminology & architecture refactor
-- Date: 2025-12-17

-- Rename tenant_responsibilities key to renter_responsibilities within JSONB terms column
UPDATE rental.leases
SET terms = terms - 'tenant_responsibilities' || jsonb_build_object('renter_responsibilities', terms->'tenant_responsibilities')
WHERE terms ? 'tenant_responsibilities';

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Rollback: Restore tenant_responsibilities key

UPDATE rental.leases
SET terms = terms - 'renter_responsibilities' || jsonb_build_object('tenant_responsibilities', terms->'renter_responsibilities')
WHERE terms ? 'renter_responsibilities';

-- +goose StatementEnd
