-- +goose Up
-- Migration: Add missing lease_status enum values
-- Purpose: Support draft, renewed, and cancelled lease statuses
-- Date: 2026-01-01

-- Add 'draft' status for leases without a renter assigned
ALTER TYPE rental.lease_status ADD VALUE IF NOT EXISTS 'draft';

-- Add 'renewed' status for renewed leases
ALTER TYPE rental.lease_status ADD VALUE IF NOT EXISTS 'renewed';

-- Add 'cancelled' status for cancelled leases
ALTER TYPE rental.lease_status ADD VALUE IF NOT EXISTS 'cancelled';

-- +goose Down
-- Note: PostgreSQL does not support removing enum values directly
-- The enum values will remain but won't be used if this migration is rolled back
