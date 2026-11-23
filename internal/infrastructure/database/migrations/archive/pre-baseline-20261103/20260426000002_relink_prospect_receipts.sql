-- +goose Up
-- Migration: Re-link receipts from lease entity to prospect entity
-- Purpose: Receipts generated during the prospect workflow were stored with
--          related_entity = 'lease:{id}'. They should reference the prospect
--          so they appear in the prospect's document section alongside invoices.
-- Date: 2026-04-26

-- +goose StatementBegin
DO $$
DECLARE
    r RECORD;
BEGIN
    -- Find receipts linked to leases that have a prospect
    FOR r IN
        SELECT d.id AS doc_id, p.id AS prospect_id
        FROM documents_management.documents d
        JOIN rental.leases l ON d.related_entity = 'lease:' || l.id::text
        JOIN rental.prospects p ON p.lease_id = l.id
        WHERE d.document_type = 'receipt'
          AND d.related_entity LIKE 'lease:%'
    LOOP
        UPDATE documents_management.documents
        SET related_entity = 'prospect:' || r.prospect_id::text
        WHERE id = r.doc_id;
    END LOOP;
END $$;
-- +goose StatementEnd

-- +goose Down
-- No rollback — the original entity ref is lost
