-- +goose Up
-- Fix: the Phase 1 paid_amount trigger (20260605162705) always overwrote
-- amount_paid from applications[] sum. When the legacy import code path
-- INSERTs a row with amount_paid set directly (no applications[] entry),
-- the trigger zeroed it out — producing rows with status='paid' but
-- amount_paid={amount: 0}, which renders as "—" in the FE.
--
-- Behaviour change: on INSERT, the trigger now skips the recompute when
-- applications is empty/null. The caller's amount_paid value is trusted.
-- On UPDATE OF applications, the trigger still recomputes (because the
-- application set changed and amount_paid must reflect the new sum) —
-- this preserves the original use case for the matcher hook + the
-- applications JSONB writer path.
--
-- Net effect:
--   - Legacy import (amount_paid set, applications empty)  → respected
--   - Matcher hook insert (applications populated)         → recomputed
--   - AppendApplication then Update                        → recomputed

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION rental.recompute_paid_amount_from_applications()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
DECLARE
    new_paid  BIGINT;
    currency  TEXT;
    has_apps  BOOLEAN;
BEGIN
    has_apps := NEW.applications IS NOT NULL
              AND jsonb_typeof(NEW.applications) = 'array'
              AND jsonb_array_length(NEW.applications) > 0;

    -- INSERT path: when no applications, leave amount_paid alone so the
    -- caller's value is respected. Legacy code path relies on this.
    IF TG_OP = 'INSERT' AND NOT has_apps THEN
        RETURN NEW;
    END IF;

    -- Sum applications[].amount.amount; missing/non-numeric treated as 0.
    SELECT COALESCE(SUM((app->'amount'->>'amount')::BIGINT), 0)
      INTO new_paid
      FROM jsonb_array_elements(COALESCE(NEW.applications, '[]'::jsonb)) AS app;

    -- Resolve currency from the most specific available source.
    currency := COALESCE(
        NEW.amount_paid->>'currency',
        NEW.amount_due->>'currency',
        (SELECT app->'amount'->>'currency'
           FROM jsonb_array_elements(COALESCE(NEW.applications, '[]'::jsonb)) AS app
           LIMIT 1),
        'XOF'
    );

    NEW.amount_paid := jsonb_build_object(
        'amount',   new_paid,
        'currency', currency
    );
    NEW.paid_amount := new_paid::numeric;

    RETURN NEW;
END;
$$;
-- +goose StatementEnd

-- Trigger definition unchanged — only the function body was patched. The
-- trigger continues to fire BEFORE INSERT OR UPDATE OF applications.

COMMENT ON FUNCTION rental.recompute_paid_amount_from_applications() IS
    'Denormalises rental.rent_payments.amount_paid (JSONB) and paid_amount '
    '(NUMERIC) from SUM(applications[].amount.amount). On INSERT with no '
    'applications, respects the caller-provided amount_paid (legacy import '
    'compatibility — see migration 20260606120923).';

-- +goose Down
-- Restore the Phase 1 trigger body that always overwrites amount_paid.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION rental.recompute_paid_amount_from_applications()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
DECLARE
    new_paid  BIGINT;
    currency  TEXT;
BEGIN
    SELECT COALESCE(SUM((app->'amount'->>'amount')::BIGINT), 0)
      INTO new_paid
      FROM jsonb_array_elements(COALESCE(NEW.applications, '[]'::jsonb)) AS app;

    currency := COALESCE(
        NEW.amount_paid->>'currency',
        NEW.amount_due->>'currency',
        (SELECT app->'amount'->>'currency'
           FROM jsonb_array_elements(COALESCE(NEW.applications, '[]'::jsonb)) AS app
           LIMIT 1),
        'XOF'
    );

    NEW.amount_paid := jsonb_build_object(
        'amount',   new_paid,
        'currency', currency
    );
    NEW.paid_amount := new_paid::numeric;

    RETURN NEW;
END;
$$;
-- +goose StatementEnd
