-- +goose Up
-- Tax engagements whose yearly fee for p_as_of's year is due and not yet
-- charged, across agencies, for the daily fee job (which then charges each one
-- under its agency, RLS). A fee is due from the later of 1 January and the
-- engagement's start date; it is charged once per engagement and year (the
-- agency_fee transaction carries engagement_id and fee_year in its metadata).
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION engagement.find_due_tax_fees(p_as_of DATE, p_limit INT)
RETURNS TABLE(id UUID, tenant_id UUID)
LANGUAGE sql STABLE SECURITY DEFINER
SET search_path = pg_catalog, engagement, financial
AS $$
    SELECT e.id, e.tenant_id
    FROM engagement.engagements e
    WHERE e.engagement_type = 'tax'
      AND e.status = 'active'
      AND e.commission_type = 'fixed'
      AND e.commission_amount > 0
      AND (e.start_date IS NULL OR e.start_date::date <= p_as_of)
      AND (e.end_date IS NULL OR e.end_date::date >= date_trunc('year', p_as_of)::date)
      AND NOT EXISTS (
          SELECT 1 FROM financial.transactions t
          WHERE t.tenant_id = e.tenant_id
            AND t.category = 'agency_fee'
            AND t.metadata->>'engagement_id' = e.id::text
            AND t.metadata->>'fee_year' = extract(year FROM p_as_of)::int::text
      )
    ORDER BY e.tenant_id, e.id
    LIMIT p_limit;
$$;
-- +goose StatementEnd

-- +goose StatementBegin
REVOKE ALL ON FUNCTION engagement.find_due_tax_fees(DATE, INT) FROM PUBLIC;
-- +goose StatementEnd

-- +goose StatementBegin
GRANT EXECUTE ON FUNCTION engagement.find_due_tax_fees(DATE, INT) TO app_user;
-- +goose StatementEnd

-- +goose Down
DROP FUNCTION IF EXISTS engagement.find_due_tax_fees(DATE, INT);
