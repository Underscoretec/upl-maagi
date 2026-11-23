-- +goose Up
-- Drop the paid_amount auto-recompute trigger introduced earlier in this
-- branch (migrations 20260605162705 + 20260606120923).
--
-- Rationale: the trigger was meant to denormalise amount_paid from the
-- applications[] JSONB so a future "operator edits applications" path
-- could rely on a single source of truth. In practice it conflicted with
-- the two writers actually shipping today:
--
--   1. Legacy RecordPayment (manual modal flow) sets amount_paid directly
--      without touching applications. GORM's Save UPDATEs every column
--      including the unchanged applications JSONB, which fires the
--      BEFORE UPDATE OF applications trigger and zeroes the just-set
--      amount_paid back to 0.
--   2. Matcher hook (import flow) appends to applications AND now sets
--      amount_paid + the other flat fields explicitly — no trigger
--      needed.
--
-- Decision: drop the trigger + function. Each writer owns its own
-- amount_paid write. When the operator-edits-applications path eventually
-- ships, it must explicitly mirror amount_paid (one extra line) — the
-- trade-off for not maintaining trigger compatibility across every new
-- writer.
--
-- Net effect on the schema:
--   - Trigger gone.
--   - Legacy `paid_amount` NUMERIC column remains but is no longer
--     auto-synced (matches pre-branch state — that column was stale 0s
--     before this branch existed; reporting aggregator's comment at
--     renter_balances_aggregator.go:84 confirms).
--
-- The applications JSONB column + GIN index + period_index column all
-- stay — they're required by the matcher hook and the FE timeline drawer.

DROP TRIGGER  IF EXISTS trg_rent_payments_paid_amount ON rental.rent_payments;
DROP FUNCTION IF EXISTS rental.recompute_paid_amount_from_applications();

-- +goose Down
-- Restore the most recent trigger body (20260606120923 — INSERT-skip).
-- This is the version that respects the legacy import path. If you ever
-- re-introduce the trigger, also re-add the UPDATE-skip guard from the
-- short-lived 20260606150241 (deleted before deploy) to avoid the GORM
-- Save clobber pattern.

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

    IF TG_OP = 'INSERT' AND NOT has_apps THEN
        RETURN NEW;
    END IF;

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

CREATE TRIGGER trg_rent_payments_paid_amount
    BEFORE INSERT OR UPDATE OF applications ON rental.rent_payments
    FOR EACH ROW
    EXECUTE FUNCTION rental.recompute_paid_amount_from_applications();
