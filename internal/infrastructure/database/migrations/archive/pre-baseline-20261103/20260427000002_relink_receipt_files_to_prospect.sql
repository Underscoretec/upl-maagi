-- +goose Up
-- Migration: Re-link receipt files from lease entity to prospect entity
-- Purpose: The document generation service was using EntityRef (lease) instead of
--          RelatedEntity (prospect) when registering PDFs in the file store.
--          This fixes existing receipt files so they appear in the prospect's document browser.
-- Date: 2026-04-27

-- +goose StatementBegin
DO $$
DECLARE
    r RECORD;
    cnt INT := 0;
BEGIN
    -- Find receipt files stored under lease entities where the lease has a prospect
    FOR r IN
        SELECT f.id AS file_id, p.id AS prospect_id
        FROM files.files f
        JOIN rental.prospects p ON p.lease_id = f.entity_id
        WHERE f.entity_type = 'lease'
          AND f.original_name LIKE 'REC-%'
    LOOP
        UPDATE files.files
        SET entity_type = 'prospect',
            entity_id = r.prospect_id
        WHERE id = r.file_id;
        cnt := cnt + 1;
    END LOOP;
    RAISE NOTICE 'Re-linked % receipt file(s) from lease to prospect entity', cnt;
END $$;
-- +goose StatementEnd

-- +goose Down
-- No rollback — the original entity ref is lost
