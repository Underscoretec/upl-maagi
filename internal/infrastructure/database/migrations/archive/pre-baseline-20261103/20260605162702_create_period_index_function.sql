-- +goose Up
-- rental.period_index(d, anchor, freq, basis) → INT
--
-- Single source of truth for period derivation. Mirrors the Go function
-- DerivePeriodIndex in internal/modules/rental/domain/period_index.go
-- byte-for-byte so backfill SQL and runtime Go code agree.
--
-- Day-precision month arithmetic: Feb 15 → May 14 = 2 months (not 3).
-- Clamps result to 1 to handle early payments cleanly; callers decide if
-- pre-anchor dates should be rejected.

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION rental.period_index(
    p_date      DATE,
    p_anchor    DATE,    -- lease.start_date
    p_frequency TEXT,
    p_basis     TEXT
) RETURNS INT
LANGUAGE plpgsql
IMMUTABLE
AS $$
DECLARE
    months_per_period INT;
    months_offset     INT;
    idx               INT;
BEGIN
    -- Six frequencies — must match PaymentFrequency in
    -- internal/modules/rental/domain/lease_terms.go.
    months_per_period := CASE p_frequency
        WHEN 'monthly'       THEN 1
        WHEN 'bimonthly'     THEN 2
        WHEN 'quarterly'     THEN 3
        WHEN 'quadrimonthly' THEN 4
        WHEN 'semi_annually' THEN 6
        WHEN 'annually'      THEN 12
        ELSE NULL
    END;
    IF months_per_period IS NULL THEN
        RAISE EXCEPTION 'rental.period_index: unknown frequency: %', p_frequency;
    END IF;

    -- Day-precision month difference.
    months_offset := (EXTRACT(YEAR  FROM p_date)::INT - EXTRACT(YEAR  FROM p_anchor)::INT) * 12
                   + (EXTRACT(MONTH FROM p_date)::INT - EXTRACT(MONTH FROM p_anchor)::INT)
                   + CASE WHEN EXTRACT(DAY FROM p_date) < EXTRACT(DAY FROM p_anchor) THEN -1 ELSE 0 END;

    idx := CASE p_basis
        WHEN 'advance' THEN (months_offset / months_per_period) + 1
        WHEN 'arrears' THEN  months_offset / months_per_period
        ELSE NULL
    END;
    IF idx IS NULL THEN
        RAISE EXCEPTION 'rental.period_index: unknown basis: %', p_basis;
    END IF;

    -- Clamp early payments to period 1; matcher decides if pre-anchor → reject.
    RETURN GREATEST(idx, 1);
END;
$$;
-- +goose StatementEnd

COMMENT ON FUNCTION rental.period_index(DATE, DATE, TEXT, TEXT) IS
    'Derive the 1-based, lease-relative period_index for a rent payment date. '
    'Periods are anchored to lease.start_date — NOT calendar quarters. '
    'See docs/proposals/agency/leases/lease-payment-grace-period-and-period-matching.md (§4.2 + Appendix D.2).';

-- +goose Down
DROP FUNCTION IF EXISTS rental.period_index(DATE, DATE, TEXT, TEXT);
