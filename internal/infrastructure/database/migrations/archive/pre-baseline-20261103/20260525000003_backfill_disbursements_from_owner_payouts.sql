-- +goose Up
-- Migration: backfill financial.disbursement from existing owner payouts
-- Purpose: Phase 1 of the Payment Center revamp introduced the
--          financial.disbursement aggregate. Tenants that imported owner
--          payouts before the importer was extended to mirror into that
--          table will see an empty Payment Center even though
--          financial.transactions has the historical rows. This migration
--          inserts one disbursement (status='validated', linked back to
--          the transaction) for every owner_period_payout transaction that
--          is not yet mirrored.
-- Date: 2026-05-24

-- Notes:
--   • Idempotent: NOT EXISTS guard skips transactions that already have a
--     mirroring disbursement (e.g. re-running, or rows the new importer
--     mirrored on its own).
--   • Statuses void/cancelled are excluded (those were never real payouts).
--   • amount is taken from net_amount (what the owner actually received);
--     falls back to amount when net_amount is missing or has zero amount.
--   • method is set to bank_transfer (the dominant channel for KCRA's
--     historical data); operators can edit per-row later if needed.

INSERT INTO financial.disbursement (
    id,
    tenant_id,
    created_at,
    updated_at,
    created_by,
    updated_by,
    payee_type,
    payee_id,
    payee_snapshot,
    amount,
    method,
    status,
    signature_requested_at,
    signature_requested_by,
    deposited_at,
    deposited_by,
    confirmed_at,
    confirmed_by,
    validated_at,
    validated_by,
    source_type,
    source_id,
    ledger_transaction_id,
    notes,
    reference,
    metadata
)
SELECT
    gen_random_uuid(),
    t.tenant_id,
    t.transaction_date::timestamptz,
    t.transaction_date::timestamptz,
    t.created_by,
    t.created_by,
    'owner',
    t.client_id,
    jsonb_build_object(
        'name', COALESCE(t.client_name, ''),
        'property', COALESCE(t.property_title, ''),
        'backfilled_from_transaction', t.id::text
    ),
    CASE
        WHEN t.net_amount IS NOT NULL
             AND (t.net_amount->>'amount') IS NOT NULL
             AND (t.net_amount->>'amount')::numeric > 0
        THEN t.net_amount
        ELSE t.amount
    END,
    'bank_transfer',
    'validated',
    t.transaction_date::timestamptz,
    t.created_by,
    t.transaction_date::timestamptz,
    t.created_by,
    t.transaction_date::timestamptz,
    t.created_by,
    t.transaction_date::timestamptz,
    t.created_by,
    'backfill',
    NULL,
    t.id,
    COALESCE('Backfilled from transaction ' || t.transaction_number, ''),
    COALESCE(t.reference, ''),
    jsonb_build_object('backfill_source', 'owner_period_payout', 'backfill_date', '2026-05-24')
FROM financial.transactions t
WHERE t.category = 'owner_period_payout'
  AND t.status NOT IN ('cancelled', 'void')
  AND t.client_id IS NOT NULL
  AND COALESCE((t.amount->>'amount')::numeric, 0) > 0
  AND NOT EXISTS (
      SELECT 1
      FROM financial.disbursement d
      WHERE d.ledger_transaction_id = t.id
  );

-- +goose Down
-- Reverse the backfill by removing only rows we created here, identified by
-- source_type='backfill' AND ledger_transaction_id IS NOT NULL.
DELETE FROM financial.disbursement
WHERE source_type = 'backfill'
  AND ledger_transaction_id IS NOT NULL;
