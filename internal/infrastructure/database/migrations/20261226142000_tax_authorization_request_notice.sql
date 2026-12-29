-- Migration: the owner's message asking them to approve a tax authorization (property tax redesign P0.5b2).
-- Purpose: owner_tax_notices accepts the kind tax_authorization_request (subject: the authorization), so the message
--   goes once per authorization and channel like the other owner tax messages.
-- Date: 2026-12-26
-- migration_role-runnable (ALTER TABLE on a table of the tax schema migration_role owns).

-- +goose Up
-- +goose StatementBegin
ALTER TABLE tax.owner_tax_notices DROP CONSTRAINT IF EXISTS owner_tax_notices_kind_check
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.owner_tax_notices ADD CONSTRAINT owner_tax_notices_kind_check
    CHECK (kind IN ('tax_payment_notice', 'tax_receipt_notice', 'tax_document_request', 'tax_document_reminder', 'tax_authorization_request'))
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM tax.owner_tax_notices WHERE kind = 'tax_authorization_request'
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.owner_tax_notices DROP CONSTRAINT IF EXISTS owner_tax_notices_kind_check
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.owner_tax_notices ADD CONSTRAINT owner_tax_notices_kind_check
    CHECK (kind IN ('tax_payment_notice', 'tax_receipt_notice', 'tax_document_request', 'tax_document_reminder'))
-- +goose StatementEnd
