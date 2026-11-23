-- +goose Up
-- Migration: Backfill tenant_memberships from users' home tenant
-- Purpose: The system has two encodings of "which tenant a user belongs to" —
--          users.tenant_id (home tenant) and user_management.tenant_memberships
--          (the authoritative, switchable set). They have drifted: some users
--          have only a home tenant and no membership row, so a membership-only
--          read of tenant access misses them. This backfills an ACTIVE membership
--          for every user's home tenant where one is missing, making
--          tenant_memberships a complete superset of home-tenant access (the
--          single source of truth going forward). role_id is taken from the
--          user's primary role; remaining columns use their table defaults
--          (status='active', joined_at/created_at/updated_at=now()).
--          Idempotent: only inserts where no membership exists for that
--          (user, home tenant). See the multi-tenant identity cleanup proposal.
-- Date: 2026-10-25

INSERT INTO user_management.tenant_memberships (user_id, tenant_id, role_id)
SELECT u.id, u.tenant_id, u.primary_role_id
FROM user_management.users u
WHERE u.tenant_id IS NOT NULL
  AND NOT EXISTS (
    SELECT 1 FROM user_management.tenant_memberships tm
    WHERE tm.user_id = u.id AND tm.tenant_id = u.tenant_id
  );

-- +goose Down
-- No-op: a backfilled home membership is indistinguishable from one created the
-- normal way, and removing it could revoke legitimate tenant access. Intentionally
-- not reversed.
SELECT 1;
