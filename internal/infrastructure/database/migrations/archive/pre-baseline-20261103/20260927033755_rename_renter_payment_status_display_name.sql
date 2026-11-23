-- Migration: Rename owner.renter_payment_status.tenant_display_name → renter_display_name
-- Purpose: The column holds the RENTER's sanitized display name (e.g. "John D."),
--          not a multi-tenancy "tenant" name. The domain aggregate already calls it
--          RenterDisplayName (json renter_display_name); this aligns storage with it.
-- Date: 2026-09-27

-- +goose Up
ALTER TABLE owner.renter_payment_status RENAME COLUMN tenant_display_name TO renter_display_name;
COMMENT ON COLUMN owner.renter_payment_status.renter_display_name IS 'Sanitized renter name for privacy (e.g. "John D." or "Renter A")';

-- +goose Down
ALTER TABLE owner.renter_payment_status RENAME COLUMN renter_display_name TO tenant_display_name;
