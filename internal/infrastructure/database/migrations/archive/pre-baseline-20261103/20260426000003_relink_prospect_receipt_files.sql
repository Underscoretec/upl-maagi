-- +goose Up
-- Migration: Re-link receipt files from lease to prospect in files.files table
-- Purpose: The previous migration (20260426000002) updated documents_management.documents
--          but the EntityDocumentBrowser queries files.files. This migration updates
--          the files table so receipts appear in the prospect's document browser.
-- Date: 2026-04-26

-- +goose StatementBegin
DO $$
DECLARE
    r RECORD;
BEGIN
    -- Find receipt files linked to leases that have a prospect
    FOR r IN
        SELECT f.id AS file_id, p.id AS prospect_id
        FROM files.files f
        JOIN rental.prospects p ON p.lease_id = f.entity_id::uuid
        WHERE f.entity_type = 'lease'
          AND f.original_name LIKE 'REC-%'
    LOOP
        UPDATE files.files
        SET entity_type = 'prospect',
            entity_id = r.prospect_id
        WHERE id = r.file_id;
    END LOOP;
END $$;
-- +goose StatementEnd

-- +goose Down
-- No rollback — original entity ref is lost
