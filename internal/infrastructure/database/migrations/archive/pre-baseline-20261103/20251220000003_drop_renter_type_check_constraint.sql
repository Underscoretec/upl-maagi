-- +goose Up
-- +goose StatementBegin
-- Migration: Drop renter type check constraint
-- Purpose: Remove the check constraint that causes issues with GORM inserts
-- Date: 2025-12-20
--
-- The check constraint was causing import failures because GORM inserts
-- columns before database defaults are applied. Validation is now handled
-- in the application layer (domain entity and import processor).

ALTER TABLE rental.renters DROP CONSTRAINT IF EXISTS chk_renter_type_fields;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Note: We intentionally do not recreate the constraint on rollback
-- because it causes issues with the ORM layer
-- +goose StatementEnd
