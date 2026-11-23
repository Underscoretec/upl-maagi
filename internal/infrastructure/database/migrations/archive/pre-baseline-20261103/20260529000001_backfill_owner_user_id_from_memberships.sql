-- +goose Up
-- Migration: backfill owner.owners.user_id from tenant_memberships
-- Purpose: closes the multi-tenant auto-link gap where the owner row predates the
-- user's portal access. After this, owner-portal endpoints can find the owner via
-- user_id without falling back to email lookup.
-- Date: 2026-05-29

UPDATE owner.owners o
SET    user_id    = m.user_id,
       updated_at = NOW()
FROM   user_management.tenant_memberships m
JOIN   user_management.users u ON u.id = m.user_id
WHERE  o.tenant_id = m.tenant_id
  AND  o.user_id IS NULL
  AND  LOWER(o.email) = LOWER(u.email)
  AND  m.status = 'active';

-- +goose Down
-- Cannot reverse — the previous NULL state isn't tracked. No-op is correct
-- because the backfilled FK values are derivable from the source tables.
SELECT 1;
