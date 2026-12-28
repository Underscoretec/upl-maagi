-- Migration: backfill blank owner names on owner accounts and payment batch rows
-- Purpose: accounts opened without a name (advance flow, POST /accounts/owners
--   with only an owner_id) left owner_name empty, so owner funds lists, payment
--   batches and the bank CSV showed no owner names.
-- Date: 2026-12-28

-- +goose Up
-- +goose StatementBegin
UPDATE financial.owner_accounts oa
SET owner_name  = COALESCE(NULLIF(oa.owner_name, ''), NULLIF(CASE WHEN COALESCE(NULLIF(o.owner_type, ''), 'individual') = 'individual'
                      THEN TRIM(BOTH ' ' FROM COALESCE(o.first_name, '') || ' ' || COALESCE(o.last_name, ''))
                      ELSE COALESCE(o.company_name, '') END, '')),
    owner_email = COALESCE(NULLIF(oa.owner_email, ''), NULLIF(o.email, '')),
    owner_phone = COALESCE(NULLIF(oa.owner_phone, ''), NULLIF(o.phone, ''))
FROM owner.owners o
WHERE o.id = oa.owner_id AND o.tenant_id = oa.tenant_id
  AND (COALESCE(oa.owner_name, '') = '' OR COALESCE(oa.owner_email, '') = '' OR COALESCE(oa.owner_phone, '') = '');
-- +goose StatementEnd
-- +goose StatementBegin
UPDATE financial.payment_batch_rows r
SET owner_name = oa.owner_name
FROM financial.owner_accounts oa
WHERE oa.owner_id = r.owner_id AND oa.tenant_id = r.tenant_id
  AND COALESCE(r.owner_name, '') = '' AND COALESCE(oa.owner_name, '') <> '';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
SELECT 1;  -- data backfill; nothing to undo
-- +goose StatementEnd
