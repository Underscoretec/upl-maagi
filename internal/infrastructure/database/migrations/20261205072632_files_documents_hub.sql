-- Migration: which files the Documents Hub shows
-- Purpose: the Documents Hub listed every active file: import source files,
--   property and maintenance photos, move-in/out photos and signatures,
--   cheque scans. It now shows documents only, by an explicit flag a file's
--   producer sets (off by default, so a new kind of file stays out until
--   someone decides): the PDFs of generated documents, documents imported
--   from a ZIP and owner disbursement attachments. Owner and property
--   documents stay on their own screens.
--   Backfill: a file is the PDF of a generated document when its name is a
--   document number of its agency; files the import adapter stored with an
--   entity (uploaded_by = the agency itself) are ZIP-imported documents and
--   disbursement attachments.
--   Import files are encrypted at rest in a self-describing blob ('MAAGIENC1'
--   header) but their rows said otherwise, so downloads served ciphertext:
--   they are marked encrypted (format 'maagienc1') and served decrypted.
--   Rows stored before encryption existed are read as they are (the reader
--   only decrypts a blob carrying the header).
-- Date: 2026-12-05
-- Idempotent, migration_role-runnable (migration_role bypasses RLS, so the
-- backfill covers every agency).

-- +goose Up
-- +goose StatementBegin
ALTER TABLE storage.files ADD COLUMN IF NOT EXISTS in_documents_hub boolean NOT NULL DEFAULT false;
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON COLUMN storage.files.in_documents_hub IS
    'Shown in the Documents Hub: generated document PDFs, ZIP-imported documents, disbursement attachments. Off by default; set by the producer.';
-- +goose StatementEnd

-- +goose StatementBegin
UPDATE storage.files f SET in_documents_hub = true
WHERE NOT f.in_documents_hub
  AND (EXISTS (SELECT 1 FROM documents.documents d
               WHERE d.tenant_id = f.tenant_id
                 AND d.document_number = regexp_replace(COALESCE(NULLIF(f.original_name, ''), f.file_name), '\.pdf$', ''))
       OR (f.uploaded_by = f.tenant_id AND f.entity_type IS NOT NULL));
-- +goose StatementEnd

-- +goose StatementBegin
UPDATE storage.files SET is_encrypted = true, encryption_algorithm = 'maagienc1'
WHERE uploaded_by = tenant_id AND NOT is_encrypted;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS idx_files_documents_hub
    ON storage.files (tenant_id, created_at DESC)
    WHERE in_documents_hub AND file_status = 'active';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS storage.idx_files_documents_hub;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE storage.files DROP COLUMN IF EXISTS in_documents_hub;
-- +goose StatementEnd
