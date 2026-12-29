-- Migration: deleted owners get their deletion time
-- Purpose: since owner writes moved to sqlc, deleting an owner set status 'deleted' but left deleted_at
--   empty, so readers that filter on deleted_at (the owner portal, lease checks) still saw deleted owners.
--   The soft delete now sets both; this fills deleted_at for the owners deleted meanwhile, with their last
--   update (the deletion was their last write).
-- Date: 2026-12-20
-- Pure DML, idempotent, migration_role-runnable.

-- +goose Up
-- +goose StatementBegin
UPDATE owner.owners SET deleted_at = updated_at WHERE status = 'deleted' AND deleted_at IS NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Nothing to undo: deleted_at is the deletion time of owners already deleted.
SELECT 1;
-- +goose StatementEnd
