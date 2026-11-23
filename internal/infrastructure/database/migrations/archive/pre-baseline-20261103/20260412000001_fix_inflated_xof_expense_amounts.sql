-- Migration: Fix XOF expense amounts inflated by the old ×100 handler
-- Purpose: The expense create/update handler at
--          internal/modules/financial/presentation/handlers/expense_handler.go
--          previously hardcoded `int64(amount * 100)` for ALL currencies.
--          For XOF (ISO 4217 exponent = 0, no subunits) this was wrong:
--          a user entering 25 000 XOF got 2 500 000 stored.
--          The handler is now fixed to use `NewMoney(amount, currency)` which
--          respects the currency exponent. This migration corrects existing
--          inflated rows.
--
-- Safety: only XOF rows created BEFORE this migration AND whose amount is
--         divisible by 100 are corrected. This avoids touching:
--   - EUR/USD rows (exponent=2, × 100 was correct for those)
--   - Rows already at the right value (e.g. manually inserted or from the
--     Phase 1 backfill which used its own conversion logic)
--   - Rows with amounts not divisible by 100 (impossible under the old handler
--     which always produced multiples of 100)
--
-- Date: 2026-04-12

-- +goose Up

-- Fix financial.expenses amount + total_amount for XOF
UPDATE financial.expenses
SET amount = jsonb_set(amount, '{amount}', to_jsonb(((amount->>'amount')::bigint / 100)::bigint)),
    total_amount = jsonb_set(total_amount, '{amount}', to_jsonb(((total_amount->>'amount')::bigint / 100)::bigint)),
    updated_at = NOW()
WHERE amount->>'currency' = 'XOF'
  AND (amount->>'amount')::bigint > 0
  AND ((amount->>'amount')::bigint % 100) = 0
  AND created_at < '2026-04-12 12:00:00+00';

-- Fix ledger entries posted from expense operations with inflated amounts
UPDATE financial.ledger_entries
SET amount = jsonb_set(amount, '{amount}', to_jsonb(((amount->>'amount')::bigint / 100)::bigint)),
    updated_at = NOW()
WHERE source_type IN ('expense_accrual', 'expense_payment', 'expense_void')
  AND amount->>'currency' = 'XOF'
  AND ABS((amount->>'amount')::bigint) > 0
  AND (ABS((amount->>'amount')::bigint) % 100) = 0
  AND created_at < '2026-04-12 12:00:00+00';

-- Fix tax_amount on expenses if present
UPDATE financial.expenses
SET tax_amount = jsonb_set(tax_amount, '{amount}', to_jsonb(((tax_amount->>'amount')::bigint / 100)::bigint)),
    updated_at = NOW()
WHERE tax_amount IS NOT NULL
  AND tax_amount->>'currency' = 'XOF'
  AND (tax_amount->>'amount')::bigint > 0
  AND ((tax_amount->>'amount')::bigint % 100) = 0
  AND created_at < '2026-04-12 12:00:00+00';

-- +goose Down
-- Cannot reliably reverse — we don't know which rows were originally inflated
-- vs which were correct. A rollback would need to re-inflate, which risks
-- double-inflating rows that were already correct. Leave as-is on rollback.
SELECT 1;
