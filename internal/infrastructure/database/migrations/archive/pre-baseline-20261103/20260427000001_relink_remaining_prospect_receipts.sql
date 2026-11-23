-- +goose Up
-- Migration: Re-link remaining receipts from lease entity to prospect entity
-- Purpose: Receipts generated after the first relinking migration may still
--          reference 'lease:{id}' if they were created before the adapter fix.
--          This is a repeat of 20260426000002 to catch any stragglers.
-- Date: 2026-04-27

-- +goose StatementBegin
DO $$
DECLARE
    r RECORD;
    cnt INT := 0;
BEGIN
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
        cnt := cnt + 1;
    END LOOP;
    RAISE NOTICE 'Re-linked % receipt(s) from lease to prospect', cnt;
END $$;
-- +goose StatementEnd

-- +goose Down
-- No rollback — the original entity ref is lost
