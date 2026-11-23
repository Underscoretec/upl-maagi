-- +goose Up
-- BEFORE INSERT OR UPDATE OF applications trigger recomputing the paid
-- columns from SUM(applications[].amount.amount).
--
-- Updates BOTH paid representations:
--   - amount_paid JSONB  (authoritative, per memory feedback_rent_payments_columns)
--   - paid_amount NUMERIC (legacy denormalised mirror, kept in sync for any
--                          existing readers that haven't migrated to JSONB)
--
-- The "OF applications" clause makes the trigger cheap on updates that don't
-- touch the column (status transitions, late-fee tags, etc.).
--
-- Currency inheritance: first non-null of (existing amount_paid currency,
-- amount_due currency, applications[0] currency, 'XOF').

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION rental.recompute_paid_amount_from_applications()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
DECLARE
    new_paid  BIGINT;
    currency  TEXT;
BEGIN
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

DROP TRIGGER IF EXISTS trg_rent_payments_paid_amount ON rental.rent_payments;

CREATE TRIGGER trg_rent_payments_paid_amount
    BEFORE INSERT OR UPDATE OF applications ON rental.rent_payments
    FOR EACH ROW
    EXECUTE FUNCTION rental.recompute_paid_amount_from_applications();

COMMENT ON FUNCTION rental.recompute_paid_amount_from_applications() IS
    'Denormalises rental.rent_payments.amount_paid (JSONB, authoritative) and '
    'paid_amount (NUMERIC, legacy mirror) from SUM(applications[].amount.amount). '
    'See migration 20260605162704 for the applications schema.';

-- +goose Down
DROP TRIGGER IF EXISTS trg_rent_payments_paid_amount ON rental.rent_payments;
DROP FUNCTION IF EXISTS rental.recompute_paid_amount_from_applications();
