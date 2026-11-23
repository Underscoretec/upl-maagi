# Proposal: Database-enforced per-party isolation for the portals (owner / renter / vendor)

Assessment of MAAGI's current portal access isolation against a **defence-in-depth, DB-enforced**
per-party model, and a phased adoption plan. Portals serve **external, low-trust** users (property owners,
renters, vendors) — unlike the agency app whose users are trusted staff — so per-party confinement should be
**enforced by Postgres**, not left to each handler's `WHERE`/ownership check.

Companion: [`../../../architecture/authorization.md`](../../../architecture/authorization.md) (authz model),
[`../../agency/home-and-leasing/permission-matrix.md`](../../agency/home-and-leasing/permission-matrix.md).

## Revision History

| Date | Change |
|------|--------|
| 2026-09-28 | Initial assessment + adoption plan, grounded in a code recon of the owner/renter portals and the RLS/JWT layers. |

---

## 1. Current state (measured)

| Layer | MAAGI today | Verdict |
|---|---|---|
| **Tenant isolation** | RLS on tenant-bearing tables keyed on `app.current_tenant()` (+ FORCE); set from the JWT tenant by `TenantContextMiddleware`; portal reads run on the RLS-fenced pilot pool. | ✅ DB-enforced |
| **Persona narrowing** | `DataAccessMiddleware` confines external personas (owner/renter/vendor) to the `/owners/me/*`, `/renters/me/*` allow-listed prefixes. | ✅ (route confinement) |
| **Per-party isolation** | **Handler-enforced only** — services call `validateOwnerAccess(ownerID, tenantID)` and filter by an `ownerID`/`renterID` resolved server-side; there is **no `app.current_party` GUC and no per-party RLS**. | ❌ **Not DB-enforced** |
| **Token party binding** | **None** — the JWT carries `user_id`/`tenant_id`/`roles`, but **no `party_type`/`party_id`**. The portal's owner/renter identity is resolved from the user→party link, not an explicit token claim. | ⚠️ implicit |
| **Document authorization** | Entity-tagged private files gated by tenant + `<entity_type>:read`; **no per-party file-ownership check**. | ❌ gap (same as reference) |

**The core gap:** within one tenant there are hundreds of owners/renters. Today, owner A not seeing owner B's
disbursements depends entirely on **every portal handler** calling `validateOwnerAccess` and filtering by the
right id. A single missing check, a new endpoint that forgets it, or a query with a wrong `WHERE` leaks
another party's rows — because Postgres does not know about "party" at all. For low-trust external users this
is the wrong trust boundary.

---

## 2. Target model (DB-enforced per-party isolation)

Three independent layers; a failure in one is contained by the others:

```
Portal login → JWT { tenant_id, party_type, party_id, roles:[owner_portal|renter_portal|vendor_portal] }
   │
   ▼ TenantContextMiddleware → app.current_tenant           ── Layer 1 (tenant RLS, already live)
   ▼ RequirePermission(portal:<type>) → gate the route group ── role/permission gate
   ▼ RunInPartyTx → app.current_party (tx-local GUC)         ── Layer 2 (per-party RLS) ← NEW
   ▼ Handler → filters by TOKEN party_id, never client input
   ▼ storage.Authorize → file.entity_id == token party_id    ── Layer 3 (documents) ← NEW
```

**Key idea:** a **RESTRICTIVE** `portal_party_isolation` RLS policy, `AND`-ed with the existing PERMISSIVE
tenant policy, driven by a request-scoped `app.current_party` GUC set from the token — **fail-closed**:

```sql
-- one app role (pilot app_user); NO per-portal Postgres roles.
CREATE POLICY portal_party_isolation ON financial.invoices
  AS RESTRICTIVE FOR ALL TO <app_role>
  USING (
    NULLIF(current_setting('app.current_party', TRUE), '') IS NULL   -- agency/staff path: unconstrained
    OR client_id = current_setting('app.current_party', TRUE)::uuid  -- portal path: confined to the party
  );
```

When `app.current_party` is unset (agency/staff), the first branch is true → no extra constraint. When set
(portal), rows are confined to that party **even if the handler's `WHERE` is wrong or missing** — Postgres
refuses the others. Because a forgotten GUC yields the "no party" (unconstrained) branch, portal routes are
**also** gated by the portal permission at the app layer, so an unscoped portal read cannot occur.

Crucially, this is **not** the Casbin path. Casbin/RBAC answers *"may you use the portal at all?"*; the
database answers *"which party's rows may you see?"* Keeping row-scoping in the DB (not a Casbin policy row or
a handler) is the whole point for low-trust users — see `authorization.md` §6 (scope is not enforced by the
matcher; this is the DB-enforced answer for portals).

---

## 3. Adoption plan for MAAGI (phased, each shippable)

1. **Token party binding.** Add `party_type` + `party_id` to the JWT, set at **invite acceptance** (owner/
   renter invite flows already exist) and carried through login/refresh/tenant-switch — bound from the
   server-trusted invite payload, never client input. Portal handlers read the party from the token, not from
   a user→party lookup. (MAAGI's `/renters/me` and `/owners/me` already resolve a single party; this makes it
   explicit and tamper-proof.)
2. **`RunInPartyTx` helper.** Extend the existing tenant-tx pattern (pilot pgx pool + `InTenantTx`) with a
   variant that also `set_config('app.current_party', partyID, true)` tx-locally. Portal services call it in
   place of the plain tenant tx. (Respect the pilot pool's `SET ROLE`/RLS conventions —
   [[feedback_raw_sql_outside_gorm_needs_set_role]], [[feedback_rls_policy_convention]].)
3. **RESTRICTIVE per-party RLS** on the party-scoped tables, one migration per table family, `AND`-ed with
   tenant RLS, fail-closed. MAAGI key mapping (important — see [[project_invoice_client_id_is_renter_profile_id]]):
   - `financial.invoices` / ledger → **`client_id`** (the renter-profile id, NOT the user id) for renters; owner-scoped rows by owner id.
   - `financial.payments` / `rental.rent_payments` → renter id.
   - owner statements / disbursements → owner id.
   - vendor payables (`financial.expenses`/vendor rows) → vendor id (enables a **vendor portal**, a natural
     extension given mobile-money vendor payouts already exist — [[project_mobile_money_integration_planned]]).
4. **Portal permission gate.** Introduce `portal:owner` / `portal:renter` / `portal:vendor` permissions on the
   portal role(s) and gate the `/…/me/*` groups with `RequirePermission` (today they rely on the DataAccess
   `/me` allowlist). This makes the fail-closed guarantee explicit and removes reliance on persona-string
   matching. Ties into the authz P1 route-gate hardening.
5. **Document layer per-party check.** Extend the storage `Authorize`/presigned-URL path so a portal principal
   may fetch an entity-tagged private file only when the file's `entity_id == token party_id` — closing the
   one place party confinement is not enforced (the reference flags this as an open item for all portals).
6. **Tests.** Per-party isolation tests (party A gets **zero** rows for party B across every portal endpoint,
   enforced at the DB layer with a deliberately wrong handler `WHERE`), invite→bind→access flow tests, and a
   staff-path test proving the unset-GUC branch keeps agency access unconstrained.

---

## 4. Why this is worth doing

- **Defence in depth for the highest-risk surface.** Portal users are external/low-trust; a single handler
  bug currently leaks cross-party data. DB-enforced RLS makes that structurally impossible.
- **It composes with the authz direction.** `authorization.md` already names "scope (`:own`) is not enforced"
  as the top gap. For *staff*, the answer is Casbin Layer-2 instance checks; for *portals*, this per-party RLS
  is the stronger, DB-level answer. Both can proceed independently.
- **Vendor portal falls out for free.** The machinery is party-type agnostic; once owner/renter are on it,
  vendor is a mechanical extension over the existing mobile-money vendor data.
- **Unified portal frontend.** With `party_type` in the token, one role-aware portal app can serve all three
  external personas; authorization stays enforced in the API + DB regardless of what the client renders.

## 5. Scope & sequencing

Sizeable, security-sensitive, multi-PR. Recommended order: (1) token party binding → (2) `RunInPartyTx` →
(3) RESTRICTIVE RLS per table family (behind the binding; behaviour-neutral until portals adopt it) →
(4) portal permission gate → (5) document check. Land on the **populated dev DB** and verify with
per-party isolation tests before staging ([[feedback_smoke_on_populated_db_not_testcontainer]]). No change to
agency/staff behaviour (unset `app.current_party` → unconstrained branch).

**Decision (2026-09-28):** folded into **WS H** (identity grouping + Casbin cutover) — see the re-org tracker. Phased delivery per §5 (token party binding → RunInPartyTx → RESTRICTIVE RLS per family → portal permission gates → document check).
