-- Migration: live leases are linked to their property's rental engagement
--
-- Lease creation checked that the property has a rental engagement but did not record which one, so a lease
-- created in the app had no engagement_id and commission rules set on the engagement did not reach it. Creation now
-- stores the engagement. This links the live leases (active, pending, draft) still without one to their
-- property's active rental engagement, only where the property has exactly one; any other is left for the agency.
-- Idempotent (only empty engagement ids are filled); migration_role-runnable. Down leaves the data as it is.

-- +goose Up
-- +goose StatementBegin
UPDATE rental.leases l
SET engagement_id = m.engagement_id
FROM (
    SELECT e.tenant_id, e.property_id, (array_agg(e.id))[1] AS engagement_id
    FROM engagement.engagements e
    WHERE e.engagement_type = 'rental' AND e.status = 'active'
    GROUP BY e.tenant_id, e.property_id
    HAVING count(*) = 1
) m
WHERE l.engagement_id IS NULL
  AND l.status IN ('active', 'pending', 'draft')
  AND l.tenant_id = m.tenant_id
  AND l.property_id = m.property_id;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
SELECT 1;
-- +goose StatementEnd
