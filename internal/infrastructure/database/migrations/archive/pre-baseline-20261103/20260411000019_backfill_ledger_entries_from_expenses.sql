-- Migration: Backfill ledger entries for historic expenses
-- Purpose: Post accrual ledger transactions for any financial.expenses rows
--          created before Phase 2. Idempotent via accrual_transaction_id check.
--          Scope: owner-bearer rows only in this conservative backfill.
--          Agency-bearer and renter-bearer rows will be handled by the forward
--          path when they are next approved.
-- Date: 2026-04-11

-- +goose Up
-- +goose StatementBegin

DO $$
DECLARE
    r              RECORD;
    v_txn_id       UUID;
    v_owner_acc    UUID;
    v_agency_acc   UUID;
    v_count        INTEGER := 0;
    v_skipped      INTEGER := 0;
BEGIN
    FOR r IN
        SELECT e.*
        FROM financial.expenses e
        WHERE e.accrual_transaction_id IS NULL
          AND e.status IN ('approved', 'paid', 'voided')
          AND e.bearer_type = 'owner'
          AND e.bearer_id IS NOT NULL
        ORDER BY e.incurred_date ASC, e.id ASC
    LOOP
        BEGIN
            -- Look up owner account for this bearer
            SELECT id INTO v_owner_acc
            FROM financial.owner_accounts
            WHERE tenant_id = r.tenant_id
              AND owner_id = r.bearer_id
            LIMIT 1;

            IF v_owner_acc IS NULL THEN
                RAISE NOTICE 'Skipped expense % — no owner account for bearer_id %', r.id, r.bearer_id;
                v_skipped := v_skipped + 1;
                CONTINUE;
            END IF;

            -- Look up agency account for this tenant
            SELECT id INTO v_agency_acc
            FROM financial.agency_accounts
            WHERE tenant_id = r.tenant_id
            LIMIT 1;

            IF v_agency_acc IS NULL THEN
                RAISE NOTICE 'Skipped expense % — no agency account for tenant %', r.id, r.tenant_id;
                v_skipped := v_skipped + 1;
                CONTINUE;
            END IF;

            v_txn_id := gen_random_uuid();

            -- Leg A: Owner debit — the owner is bearing this expense cost
            INSERT INTO financial.ledger_entries (
                id,
                tenant_id,
                account_id,
                account_type,
                entry_type,
                amount,
                balance,
                category,
                description,
                transaction_id,
                counterparty_account_id,
                counterparty_account_type,
                source_type,
                source_id,
                property_id,
                occurred_at,
                posted_at,
                posted_by,
                created_at,
                updated_at,
                created_by,
                updated_by
            ) VALUES (
                gen_random_uuid(),
                r.tenant_id,
                v_owner_acc,
                'owner',
                'debit',
                jsonb_build_object(
                    'amount',   -((r.total_amount->>'amount')::bigint),
                    'currency', r.total_amount->>'currency'
                ),
                jsonb_build_object('amount', 0, 'currency', r.total_amount->>'currency'),
                'expense',
                COALESCE(r.description, 'Backfilled expense'),
                v_txn_id,
                v_agency_acc,
                'agency',
                'expense_accrual',
                r.id,
                r.property_id,
                r.incurred_date::timestamptz,
                NOW(),
                r.created_by,
                NOW(),
                NOW(),
                r.created_by,
                r.created_by
            );

            -- Leg B: Agency credit — treated as agency-side payable until a real
            -- vendor ledger leg exists (Phase 2 forward path will post that).
            INSERT INTO financial.ledger_entries (
                id,
                tenant_id,
                account_id,
                account_type,
                entry_type,
                amount,
                balance,
                category,
                description,
                transaction_id,
                counterparty_account_id,
                counterparty_account_type,
                source_type,
                source_id,
                property_id,
                occurred_at,
                posted_at,
                posted_by,
                created_at,
                updated_at,
                created_by,
                updated_by
            ) VALUES (
                gen_random_uuid(),
                r.tenant_id,
                v_agency_acc,
                'agency',
                'credit',
                jsonb_build_object(
                    'amount',   (r.total_amount->>'amount')::bigint,
                    'currency', r.total_amount->>'currency'
                ),
                jsonb_build_object('amount', 0, 'currency', r.total_amount->>'currency'),
                'expense',
                COALESCE(r.description, 'Backfilled expense'),
                v_txn_id,
                v_owner_acc,
                'owner',
                'expense_accrual',
                r.id,
                r.property_id,
                r.incurred_date::timestamptz,
                NOW(),
                r.created_by,
                NOW(),
                NOW(),
                r.created_by,
                r.created_by
            );

            -- Link the accrual transaction back on the source row
            UPDATE financial.expenses
            SET accrual_transaction_id = v_txn_id,
                updated_at = NOW()
            WHERE id = r.id;

            -- Payment and void legs: the Phase 2 forward path will post these
            -- on the next approval/payment/void cycle for accuracy.
            IF r.status = 'paid' THEN
                RAISE NOTICE 'Expense % is paid — payment leg skipped, forward path will post it.', r.id;
            END IF;
            IF r.status = 'voided' THEN
                RAISE NOTICE 'Expense % is voided — void leg skipped, forward path will post it.', r.id;
            END IF;

            v_count := v_count + 1;

        EXCEPTION WHEN OTHERS THEN
            -- PL/pgSQL EXCEPTION block implicitly rolls back only the work done
            -- in this iteration's BEGIN..EXCEPTION block, not the whole DO block.
            RAISE NOTICE 'Skipped expense % during ledger backfill: %', r.id, SQLERRM;
            v_skipped := v_skipped + 1;
        END;
    END LOOP;

    RAISE NOTICE 'Phase 2 backfill complete: % accrual transactions posted, % rows skipped.', v_count, v_skipped;
END $$;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Reverse the backfill: remove ledger entries posted by this migration and
-- clear the accrual_transaction_id linkage on the source expense rows.
-- Identifies backfilled entries as those whose source_type='expense_accrual'
-- and whose source_id expense row still carries that same transaction_id.
DELETE FROM financial.ledger_entries le
WHERE le.source_type = 'expense_accrual'
  AND EXISTS (
      SELECT 1
      FROM financial.expenses e
      WHERE e.id = le.source_id
        AND e.accrual_transaction_id = le.transaction_id
  );

-- Clear the linkage where no ledger entry remains for the transaction.
UPDATE financial.expenses
SET accrual_transaction_id = NULL,
    updated_at = NOW()
WHERE accrual_transaction_id IS NOT NULL
  AND NOT EXISTS (
      SELECT 1
      FROM financial.ledger_entries
      WHERE transaction_id = financial.expenses.accrual_transaction_id
  );

-- +goose StatementEnd
