-- +goose Up
-- Migration: add free-text reference fields to financial.disbursement
-- Purpose: The original Phase 1 schema only allowed UUID references for the
--          deposit and confirmation steps, expecting them to link to rows in
--          documents.documents. This forces every agency to upload a scan
--          before they can mark a deposit complete, which doesn't match how
--          smaller agencies actually work (they typically have a bank slip
--          number, a wire transfer reference, or a free-form note).
--
--          deposit_reference and confirmation_reference are free-text columns
--          that let operators record whatever identifier their workflow uses
--          (bank slip number, transfer ref, "Cheque #12345", etc.).
--          deposit_document_id / confirmation_document_id stay in place for
--          agencies that DO upload scans — both are now optional.
-- Date: 2026-05-25

ALTER TABLE financial.disbursement
    ADD COLUMN IF NOT EXISTS deposit_reference TEXT NOT NULL DEFAULT '';

ALTER TABLE financial.disbursement
    ADD COLUMN IF NOT EXISTS confirmation_reference TEXT NOT NULL DEFAULT '';

COMMENT ON COLUMN financial.disbursement.deposit_reference IS
    'Free-text reference recorded when the disbursement is marked deposited '
    '(e.g. bank slip number, transfer reference). Complement to '
    'deposit_document_id (used when a scanned document is also uploaded).';

COMMENT ON COLUMN financial.disbursement.confirmation_reference IS
    'Free-text reference recorded when the disbursement is confirmed '
    '(e.g. bank confirmation number). Complement to '
    'confirmation_document_id (used when a scanned document is also uploaded).';

-- +goose Down
ALTER TABLE financial.disbursement DROP COLUMN IF EXISTS confirmation_reference;
ALTER TABLE financial.disbursement DROP COLUMN IF EXISTS deposit_reference;
