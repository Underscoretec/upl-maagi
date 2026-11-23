-- +goose Up
-- Migration: Reconcile owner/renter entity links to their global user
-- Purpose: Owner/renter invitation acceptances via the legacy flow created a
--          global user account (and tenant access via home tenant or an active
--          membership) but never wrote the ENTITY link — owner.owners.user_id /
--          rental.renters.user_id stayed NULL and invitation_status stayed
--          'none'. As a result the owner/renter portal (which resolves "my
--          records" by user_id) and the agency's accepted/linked status show
--          nothing for people who have genuinely accepted.
--
--          This links each unlinked entity to the global user whose email matches
--          (user_management.users.email is globally unique, so the match is
--          unambiguous) AND who belongs to the entity's tenant — either it is
--          their home tenant or they hold an active tenant_membership there. The
--          belongs-to gate is what keeps cross-tenant email reuse safe: a person
--          is only linked in a tenant they actually have access to.
--
--          Idempotent: only touches rows where user_id IS NULL. Runs after the
--          home-tenant membership backfill (20261025112206), so by now
--          "belongs to tenant" is fully expressible via home tenant or membership.
--          Assumption: an entity's email identifies its portal user; a staff user
--          sharing an owner/renter record's email in the same tenant would be
--          linked — not observed in the data, and emails are distinct in practice.
-- Date: 2026-10-25

UPDATE owner.owners e
SET user_id = u.id,
    invitation_status = 'accepted',
    updated_at = now()
FROM user_management.users u
WHERE e.user_id IS NULL
  AND lower(u.email) = lower(e.email)
  AND (
        u.tenant_id = e.tenant_id
        OR EXISTS (
          SELECT 1 FROM user_management.tenant_memberships tm
          WHERE tm.user_id = u.id AND tm.tenant_id = e.tenant_id AND tm.status = 'active'
        )
      );

UPDATE rental.renters e
SET user_id = u.id,
    invitation_status = 'accepted',
    invitation_accepted_at = COALESCE(e.invitation_accepted_at, now()),
    updated_at = now()
FROM user_management.users u
WHERE e.user_id IS NULL
  AND lower(u.email) = lower(e.email)
  AND (
        u.tenant_id = e.tenant_id
        OR EXISTS (
          SELECT 1 FROM user_management.tenant_memberships tm
          WHERE tm.user_id = u.id AND tm.tenant_id = e.tenant_id AND tm.status = 'active'
        )
      );

-- +goose Down
-- No-op: these links reflect real invitation acceptances; reversing them would
-- re-orphan the portal accounts. Intentionally not reversed.
SELECT 1;
