-- Migration: Backfill financial.expenses from owner.owner_expenses
-- Purpose: Copy every legacy owner expense row into the new first-class
--          financial.expenses table, preserving original UUIDs so that any
--          existing references (owner statements, audit logs) remain valid.
--          The backfill is idempotent: rows already present in financial.expenses
--          are skipped. A per-row exception handler prevents a single bad row from
--          aborting the entire batch — skipped rows are logged via RAISE NOTICE.
--
--          Currency note: owner.owner_expenses.amount is DECIMAL(15,2) stored in
--          major currency units. For XOF (0 decimal places) the value is already
--          in minor units, so we cast directly to BIGINT. For other currencies
--          (e.g. EUR, USD with 2 decimal places) we multiply by 100. The CASE
--          expression below mirrors the currencyExponents map in value_objects.go.
--
-- Date: 2026-04-11

-- +goose Up
-- +goose StatementBegin

DO $$
DECLARE
    r          RECORD;
    v_amount   BIGINT;
    v_currency VARCHAR(3);
    v_money    JSONB;
    v_status   VARCHAR(20);
    v_category VARCHAR(50);
    v_count    INTEGER := 0;
    v_skipped  INTEGER := 0;
BEGIN
    FOR r IN
        SELECT *
        FROM owner.owner_expenses
        WHERE NOT EXISTS (
            SELECT 1 FROM financial.expenses fe WHERE fe.id = owner_expenses.id
        )
    LOOP
        BEGIN
            -- -------------------------------------------------------
            -- Currency minor-unit conversion
            -- XOF, XAF, XPF, JPY, KRW, VND, CLP, ISK, UGX, RWF, DJF,
            -- GNF, KMF, PYG, VUV, MGA, MRU all have 0 decimal places
            -- (amount is already in minor units as an integer value).
            -- All other currencies use 2 decimal places → multiply by 100.
            -- -------------------------------------------------------
            v_currency := COALESCE(r.currency, 'XOF');
            IF v_currency IN (
                'XOF', 'XAF', 'XPF', 'JPY', 'KRW', 'VND', 'CLP', 'ISK',
                'UGX', 'RWF', 'DJF', 'GNF', 'KMF', 'PYG', 'VUV', 'MGA', 'MRU'
            ) THEN
                v_amount := r.amount::BIGINT;
            ELSE
                v_amount := (r.amount * 100)::BIGINT;
            END IF;

            v_money := jsonb_build_object('amount', v_amount, 'currency', v_currency);

            -- -------------------------------------------------------
            -- Status mapping
            -- Legacy values: 'pending' | 'approved' | 'paid' | 'rejected'
            -- New values:    'draft' | 'pending_approval' | 'approved' | 'paid' | 'rejected' | 'voided'
            -- -------------------------------------------------------
            v_status := CASE r.status
                WHEN 'pending'  THEN 'pending_approval'
                WHEN 'approved' THEN 'approved'
                WHEN 'paid'     THEN 'paid'
                WHEN 'rejected' THEN 'rejected'
                ELSE 'draft'
            END;

            -- -------------------------------------------------------
            -- Category mapping
            -- Legacy expense_type: maintenance | repair | insurance |
            --   utility | tax | fee | commission | other
            -- New category enum (22 values, see CHECK constraint in 000012)
            -- commission is not an expense under the new model → 'other'
            -- fee has no direct match → 'other'
            -- -------------------------------------------------------
            v_category := CASE r.expense_type
                WHEN 'maintenance' THEN 'maintenance'
                WHEN 'repair'      THEN 'repair'
                WHEN 'insurance'   THEN 'insurance'
                WHEN 'utility'     THEN 'utilities'
                WHEN 'tax'         THEN 'property_tax'
                WHEN 'fee'         THEN 'other'
                WHEN 'commission'  THEN 'other'
                ELSE 'other'
            END;

            -- -------------------------------------------------------
            -- Insert row into financial.expenses
            -- -------------------------------------------------------
            INSERT INTO financial.expenses (
                id,
                tenant_id,
                category,
                subcategory,
                description,
                reference,
                amount,
                tax_amount,
                total_amount,
                bearer_type,
                bearer_id,
                property_id,
                unit_id,
                lease_id,
                source_type,
                source_id,
                vendor_id,
                vendor_name,
                status,
                incurred_date,
                due_date,
                paid_date,
                approved_by,
                approved_at,
                rejected_by,
                rejected_at,
                rejection_note,
                accrual_transaction_id,
                payment_transaction_id,
                void_transaction_id,
                receipts,
                recurring_schedule_id,
                metadata,
                created_at,
                updated_at,
                created_by,
                updated_by,
                version
            )
            VALUES (
                r.id,
                r.tenant_id,
                v_category,
                NULL,                   -- subcategory — not present in legacy
                COALESCE(r.description, r.expense_type, 'Migrated expense'),
                COALESCE(r.invoice_reference, r.invoice_number),
                v_money,                -- amount JSONB
                NULL,                   -- tax_amount — not tracked in legacy
                v_money,                -- total_amount = amount (no tax split in legacy)
                'owner',                -- bearer_type — legacy was always owner-only
                r.owner_id,             -- bearer_id = owner_id
                r.property_id,
                NULL,                   -- unit_id — not tracked in legacy
                NULL,                   -- lease_id — not tracked in legacy
                'manual',               -- source_type
                NULL,                   -- source_id
                NULL,                   -- vendor_id — legacy stored only vendor_name string;
                                        -- no UUID FK. vendor_id will be linked manually later.
                r.vendor_name,          -- vendor_name (denormalized)
                v_status,
                r.expense_date,         -- incurred_date
                NULL,                   -- due_date — not tracked in legacy
                r.paid_at::DATE,        -- paid_date
                r.approved_by,
                r.approved_at,
                NULL,                   -- rejected_by — not tracked in legacy
                NULL,                   -- rejected_at — not tracked in legacy
                NULL,                   -- rejection_note — not tracked in legacy
                NULL,                   -- accrual_transaction_id — Phase 2
                NULL,                   -- payment_transaction_id — Phase 2
                NULL,                   -- void_transaction_id — Phase 2
                '[]'::jsonb,            -- receipts — receipt_url was plain text, not a doc-hub ID
                NULL,                   -- recurring_schedule_id — legacy is_recurring flag only
                COALESCE(r.metadata, '{}'::jsonb),
                r.created_at,
                r.updated_at,
                r.created_by,
                r.updated_by,
                1
            );

            v_count := v_count + 1;

        EXCEPTION WHEN OTHERS THEN
            -- Log and continue — do not abort the batch for a single bad row
            RAISE NOTICE 'Skipped owner_expense % during backfill: %', r.id, SQLERRM;
            v_skipped := v_skipped + 1;
        END;
    END LOOP;

    RAISE NOTICE 'Backfill complete: % rows inserted into financial.expenses, % rows skipped.',
        v_count, v_skipped;
END $$;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Remove all rows that originated from the owner.owner_expenses backfill.
-- Identified by source_type = 'manual' AND bearer_type = 'owner' AND the id
-- exists in owner.owner_expenses. This is conservative — it will not delete
-- any expense that was created directly in financial.expenses post-migration.
DELETE FROM financial.expenses fe
WHERE fe.source_type = 'manual'
  AND fe.bearer_type = 'owner'
  AND EXISTS (
      SELECT 1 FROM owner.owner_expenses oe WHERE oe.id = fe.id
  );

-- +goose StatementEnd
