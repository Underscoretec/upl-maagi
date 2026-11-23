# Multi-tenant identity: tenant_memberships as the source of truth

## Revision History

| Version | Date       | Change                                                                 |
|---------|------------|------------------------------------------------------------------------|
| 1.0     | 2026-10-25 | Initial proposal — problem, data, decision, phased plan (P1 shipped).  |

## Problem

The system encodes "which tenant(s) a user belongs to" in **two** places that have
drifted apart:

- `user_management.users.tenant_id` — the user's **home** tenant.
- `user_management.tenant_memberships (user_id, tenant_id, role_id, status)` — the
  switchable set of tenants the user can act in.

Because reads sometimes consult one and sometimes the other, accepted owners and
renters became invisible in tenants they had genuinely joined. Concretely, on
**KCRA Homes** the owner/renter tabs showed **0 accepted** even though the people
had accepted — because:

1. Some users had only a home tenant and **no membership row** (the two stores
   disagreed), and
2. The **entity link** (`owner.owners.user_id` / `rental.renters.user_id`) was
   never written on accept, so the portal (which resolves "my records" by
   `user_id`) and the agency's accepted/linked status found nothing.

## Findings (dev data + code)

- **Identity is global.** `users.email` is globally unique (0 duplicates) — one
  user row per person. A person belongs to a tenant via their **home**
  `users.tenant_id` **or** an **active `tenant_membership`**.
- **Memberships are incomplete.** 17 of 88 users have **zero** membership rows —
  their only tenancy is the home tenant. So membership is *not* currently a
  complete superset of access. (A prior backfill existed but did not cover these,
  and some user-creation paths never wrote a home membership.)
- **The "current tenant" is per-session, not `users.tenant_id`.** Tenant isolation
  across **149 tables** is enforced by `tenant_isolation: tenant_id =
  app.current_tenant()`, where `app.current_tenant()` comes from the **JWT active-
  tenant claim** (chosen from memberships at login/switch). `users.tenant_id` is
  not the hot-path isolation source.
- **One place `users.tenant_id` is load-bearing:** the RLS policy on the `users`
  table itself (`tenant_id = app.current_tenant()`). ~810 Go files reference
  `.TenantID`.
- **Two orthogonal links** were conflated:

  | Link | Connects | Governs |
  |------|----------|---------|
  | Membership (`tenant_memberships`) | user ↔ tenant | can log in / switch to the tenant |
  | Entity link (`owner.user_id` / `renter.user_id`) | owner/renter record ↔ user | does the tenant know "this record is that login" (portal data, accepted status) |

  A membership backfill alone does **not** fix the symptom — e.g. `francoisezorogou`
  already had an active KCRA membership yet still showed as not-accepted, purely
  because `owner.user_id` was NULL.

## Decision

- **`tenant_memberships` becomes the single source of truth for tenant _access_.**
- **Do not drop `users.tenant_id`.** Repurpose it as a non-authoritative
  **default/home** tenant (where to land at login). Dropping it would force a
  rewrite of the security-critical `users`-table RLS policy into a membership-join
  and churn ~810 references — high cost, low payoff.
- **The active (current) tenant stays per-session** (JWT claim → `app.current_tenant()`),
  unchanged. Switching selects one tenant from the user's memberships.
- **Entity links are a separate, always-required step** from membership.

## Plan

### Phase 1 — foundations (SHIPPED)

- **Backfill home-tenant memberships** — migration `20261025112206`: insert an
  active membership for every user's home tenant where missing. Result on dev:
  membership gap 0.
- **Reconcile entity links** — migration `20261025112207`: link each unlinked
  `owner.owners` / `rental.renters` to its global user by (globally-unique) email,
  gated on the user belonging to the entity's tenant (home **or** active
  membership); set `invitation_status='accepted'`. Result: KCRA 1 owner + 3 renters
  linked and accepted.
- **Close the creation-path leak** — new users now always get a home membership:
  - `TeamInvitationService.AcceptInvitation` (main signup path) creates a
    membership for the new user's home tenant.
  - `UserProvisioningService` creates a membership for the provisioned admin.
  (Both best-effort/non-fatal; the backfill migration is the safety net.)
- **Link the entity on accept** — `AcceptInvitation` now calls the owner linker by
  **email** (robust to stale/absent `metadata.owner_id`, which is why the KCRA
  owner originally failed to link); a no-op when no owner matches (staff/vendor).

### Phase 2 — make membership authoritative (NEXT)

- Route all "which tenants" / login / tenant-switch reads through
  `tenant_memberships` only; stop consulting `users.tenant_id` for access.
- Demote `users.tenant_id` to "default landing tenant" semantics.
- Add a guard so every user-creation path (not just the two above) writes a home
  membership — ideally a single chokepoint or a lightweight invariant check.

### Phase 3 — repurpose the column (DEFERRED, optional)

- Rename `users.tenant_id` → `default_tenant_id` (nullable). Only consider
  *dropping* it if the `users`-table RLS is reworked to a membership join —
  **not recommended** at this time.

## Forward-safety / self-healing

- The two Phase-1 migrations are **idempotent** and re-run safely on each deploy,
  so staging/prod self-heal when they pick up the changes.
- With the creation-path + accept-link fixes, new acceptances link without any
  future backfill.

## Out of scope / risks

- Dropping `users.tenant_id` (Phase 3 only, discouraged).
- Cross-tenant portal UX beyond linking (a person seeing multiple tenants' portals
  is already supported via membership switch).
- The renter acceptance path is a separate flow (`RenterInvitationService`,
  token-on-entity); it already links by `renter_id`, and legacy orphans are covered
  by the reconciliation migration.
