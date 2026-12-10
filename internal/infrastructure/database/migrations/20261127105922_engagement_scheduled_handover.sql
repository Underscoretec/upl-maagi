-- +goose Up
-- An engagement activated with a future start date waits as 'scheduled'; a daily
-- job activates it on its start date, closing the engagement it replaces.
ALTER TABLE engagement.engagements DROP CONSTRAINT IF EXISTS engagements_status_check;
ALTER TABLE engagement.engagements ADD CONSTRAINT engagements_status_check
    CHECK (status IN ('draft', 'scheduled', 'active', 'paused', 'closed'));

-- At most one scheduled engagement per property and service.
CREATE UNIQUE INDEX IF NOT EXISTS idx_engagements_unique_scheduled
    ON engagement.engagements (tenant_id, property_id, engagement_type) WHERE status = 'scheduled';

-- Scheduled engagements whose start date has come, across agencies, for the
-- daily handover job (which then works agency by agency under RLS).
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION engagement.find_due_scheduled_engagements(p_as_of DATE, p_limit INT)
RETURNS TABLE(id UUID, tenant_id UUID)
LANGUAGE sql STABLE SECURITY DEFINER
SET search_path = pg_catalog, engagement
AS $$
    SELECT e.id, e.tenant_id
    FROM engagement.engagements e
    WHERE e.status = 'scheduled'
      AND e.start_date IS NOT NULL
      AND e.start_date::date <= p_as_of
    ORDER BY e.start_date ASC, e.id
    LIMIT p_limit;
$$;
-- +goose StatementEnd

-- +goose StatementBegin
REVOKE ALL ON FUNCTION engagement.find_due_scheduled_engagements(DATE, INT) FROM PUBLIC;
-- +goose StatementEnd

-- +goose StatementBegin
GRANT EXECUTE ON FUNCTION engagement.find_due_scheduled_engagements(DATE, INT) TO app_user;
-- +goose StatementEnd

-- +goose Down
DROP FUNCTION IF EXISTS engagement.find_due_scheduled_engagements(DATE, INT);
DROP INDEX IF EXISTS engagement.idx_engagements_unique_scheduled;
UPDATE engagement.engagements SET status = 'draft' WHERE status = 'scheduled';
ALTER TABLE engagement.engagements DROP CONSTRAINT IF EXISTS engagements_status_check;
ALTER TABLE engagement.engagements ADD CONSTRAINT engagements_status_check
    CHECK (status IN ('draft', 'active', 'paused', 'closed'));
