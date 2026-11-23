-- +goose Up
-- Migration: Add missing prospect_status enum values
-- Purpose: The Go domain defines 14 prospect statuses but the PostgreSQL enum
--          only has 6. The workflow system added visiting, in_vetting, lease_created,
--          payment_received, pre_delivery, delivering, keys_handed_over, closed
--          but the enum was never updated.
-- Date: 2026-04-25

ALTER TYPE rental.prospect_status ADD VALUE IF NOT EXISTS 'in_vetting';
ALTER TYPE rental.prospect_status ADD VALUE IF NOT EXISTS 'visiting';
ALTER TYPE rental.prospect_status ADD VALUE IF NOT EXISTS 'lease_created';
ALTER TYPE rental.prospect_status ADD VALUE IF NOT EXISTS 'payment_received';
ALTER TYPE rental.prospect_status ADD VALUE IF NOT EXISTS 'pre_delivery';
ALTER TYPE rental.prospect_status ADD VALUE IF NOT EXISTS 'delivering';
ALTER TYPE rental.prospect_status ADD VALUE IF NOT EXISTS 'keys_handed_over';
ALTER TYPE rental.prospect_status ADD VALUE IF NOT EXISTS 'closed';

-- +goose Down
-- PostgreSQL does not support removing enum values. No rollback possible.
