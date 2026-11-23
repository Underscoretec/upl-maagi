-- Migration: Backfill user_roles from primary_role_id where the membership is missing
-- Purpose: Fix the role-membership data gap behind docs/proposals/agency/financial-access-matrix.md.
--   Authz maps user→roles via user_management.user_roles; a user that has a
--   primary_role_id but NO matching user_roles row resolves to zero permissions and
--   is dropped to the renter fallback (the finance_manager / agency_manager /
--   property_agent symptom on KCRA). This inserts the missing membership for every
--   such user. The write-path fix (UserRepositoryImpl.Create now persists memberships)
--   prevents recurrence for repo-based creations.
-- Date: 2026-10-18
--
-- Idempotent + collision-safe (ON CONFLICT DO NOTHING on the unique
-- (user_id, role_id)). Cross-tenant: requires BYPASSRLS — satisfied by
-- migration_role (staging/prod) and the superuser (dev/CI). Behaviour-neutral
-- (adds the already-intended primary-role membership; grants no new role).

-- +goose Up
INSERT INTO user_management.user_roles (user_id, role_id, assigned_at)
SELECT u.id, u.primary_role_id, NOW()
FROM user_management.users u
WHERE u.primary_role_id IS NOT NULL
  AND NOT EXISTS (
    SELECT 1 FROM user_management.user_roles ur
    WHERE ur.user_id = u.id AND ur.role_id = u.primary_role_id
  )
ON CONFLICT DO NOTHING;

-- +goose Down
-- No-op: a backfill of primary-role memberships cannot be safely distinguished
-- from pre-existing memberships for reversal, and removing a user's primary-role
-- membership would re-break authorization. Intentionally left as a no-op.
SELECT 1;
