# MAAGI Permission Matrix & Access Catalog

Authoritative catalog of **who can access what**: the role→permission model, the endpoint→gate map, and the
authorization-gap register. Created for Home Phase 1 (access-control foundation); intended to be kept current
as a living reference and as the acceptance baseline for authz changes.

## Revision History

| Date | Change |
|------|--------|
| 2026-09-28 | Initial catalog from a two-part authz recon (roles→permissions, endpoints→gates). Introduces `financial:view`; registers the authorization-gap backlog (imports + systemic `RequireAuth`-only groups). |

---

## 1. How authorization works (must-read before editing)

- **Permissions are slugs** `resource:action[:scope]` (e.g. `financial:read`, `financial:*`, `*:*`).
- **Two layers, DB authoritative at runtime.** `configs/roles/*.yaml` declare which slugs each role gets *per
  plan*, consumed only by `RoleTemplateService.ProvisionRoles` at **tenant creation**. Runtime authorization
  reads `user_management.role_permissions` (via `app.list_role_permissions`, Casbin/`CachedPermissions`).
  **A new permission must be added in BOTH** the YAML (for new tenants) **and** a Goose migration (global
  catalog seed + backfill of existing tenants) — YAML alone is silently skipped; DB alone is lost for new tenants.
- **Wildcard match ignores scope** (`unified_authorization.go:63`): `resource==req||"*"` && `action==req||"*"`.
  So `financial:*` (even `financial:*:own`) satisfies a `financial:view` check, but `financial:read` does not.
  ⚠️ This means a *scoped* wildcard like the enterprise owner's `financial:*:own` **bleeds through** unscoped
  checks — see §4 caveat.
- **Superusers** `platform_admin` / `system_admin` (synonymous) bypass everything, cross-tenant.
- **`DataAccessMiddleware` is a persona-narrowing layer, NOT a grant.** It only restricts a hard-coded set of
  external personas (owner/renter/vendor/…) to allowlisted path prefixes; **any other authenticated tenant
  user falls through and is allowed** (`data_access.go:294`). ⇒ A group gated by only
  `RequireAuth (+Tenant +DataAccess)` with no `RequirePermission` is **open to any authenticated tenant user**.
  This is the root cause of the whole gap register in §5.

---

## 2. Roles (per plan) & classification

| Class | Roles |
|---|---|
| **System/platform** (cross-tenant, not in templates) | `platform_admin` / `system_admin` |
| **Agency staff** (`category: agency`) | `agency_owner`, `agency_admin`, `agency_manager`, `office_manager`, `team_leader`, `senior_property_agent`, `property_agent`, `leasing_agent`, `maintenance_coordinator`, `finance_manager`, `accountant`, `compliance_officer` |
| **External** (`category: external`) | `property_owner` (owner portal), `tenant` (renter portal), `vendor` (service provider) |

Starter = 7 roles, Professional = +agency_manager/finance_manager/vendor (10), Enterprise = +office_manager/
team_leader/senior_property_agent/accountant/compliance_officer (16).

---

## 3. Role × permission-family matrix (condensed)

`*`=action-wildcard · `R/W`=read/write · `(scope)`=scoped · `—`=none. Enterprise `agency_owner`/`agency_admin` = `*:*`.

| role | financial | reports/analytics | properties | users/roles | tenant:bulk_import | payment_gateways |
|---|---|---|---|---|---|---|
| agency_owner | `*` | `*` | `*` | `*` (roles:*) | ✅ | `*` |
| agency_admin | `*` (pro/ent); `read` (starter) | `*` (pro/ent) | `*` | `*` (roles:*); starter roles:read/assign | ✅ | `*` |
| agency_manager | R,W (pro); `*`(region ent) | `*` (pro; region ent) | `*` | R,W users | — | — |
| office_manager (ent) | `*`(office) | `*`(office) | `*`(office) | R/W(office) | — | — |
| finance_manager | `*` | `*` | R | R | — | `read` |
| accountant (ent) | R,W | `*`(finance) | — | — | — | — |
| compliance_officer (ent) | R,audit | `*`(compliance) | R,audit | R,audit | — | — |
| property_agent / leasing_agent | — | R (`:own`) | R (+W assigned) | — | — | — |
| maintenance_coordinator | — | R | R | — | — | — |
| **property_owner** | `read:own` (pro); **`*:own`** (ent ⚠️) | `read:own` | `read:own` | — | **—** | — |
| **tenant** (renter) | — | — | `property:read:rented` | — | **—** | — |
| **vendor** | — | invoices `:own` | `read:assigned` | — | **—** | — |

Full per-role slug lists live in `configs/roles/*.yaml`. Note external roles hold only `:own`/`:assigned`/
`:rented` scoped grants — **no agency-wide financial, reporting, or bulk operations**.

---

## 4. `financial:view` — new permission (Home Overview)

**Purpose:** gate the agency-wide **financial-cycle block** on the new Overview (rent collection %, overdue,
reconcile) so the Overview stays generic/accessible while financials are permission-gated — replacing the
current practice of gating financial reads on the broad `financial:read`.

**Granted to** (agency finance-capable roles): `agency_owner`, `agency_admin`, `agency_manager`,
`office_manager`, `finance_manager`, `accountant`. Roles already holding `financial:*` satisfy it via wildcard;
it's added explicitly to read-only finance roles (starter `agency_admin`, `accountant`, pro `agency_manager`)
so they can view without the broad `financial:read`. **Not granted** to `property_agent`, `leasing_agent`,
`maintenance_coordinator` (see the non-financial Overview only) or any external role.

**⚠️ Wildcard bleed-through (partially handled in Phase 1):** because the matcher ignores scope, the
enterprise `property_owner`'s `financial:*:own` would *pass* a bare `financial:view` check. Phase 1 tightens
the **YAML** grant `financial:*:own` → `financial:read:own` (owners read, not write, their own financials), so
**new tenants** are correct and the guard test `TestFinancialViewGrantMapping` enforces it. `financial:view`
is not enforced by any endpoint until Phase 2, so the residual — **existing** enterprise tenants still holding
`financial:*:own` in `role_permissions` — is not yet reachable; a targeted data migration to tighten it ships
**with Phase 2** (before the Overview financial gate goes live). Tracked as a Phase-2 prerequisite.

---

## 5. Authorization-gap register

Groups gated by only `RequireAuth` (+Tenant/+DataAccess) with **no permission/role/persona check** — open to
any authenticated tenant user. Severity, then status.

### P0 — fixed in Phase 1 (this PR)
| # | Surface | Risk | Fix | Status |
|---|---|---|---|---|
| 1 | `POST/… /api/v1/imports/*` (jobs, migration, owners-properties, ledger post) | Any tenant user incl. **property owner** can run bulk imports/ledger posts | enforce `RequirePermission("tenant","bulk_import")` on the group | ✅ |
| 2 | `/api/v1/roles` + `/api/v1/role-assignments` **writes** | **Privilege escalation** — any user can create/assign roles (self-grant admin) | gate writes `roles:{create,update,delete}`; assignments `roles:assign` | ✅ |
| 3 | `/api/v1/events/catalog/*` | **No auth at all** (anonymous) — NATS stream/stats introspection | `RequireAuth` + `TenantContext` + `SystemAdminOnly` (operator tooling) | ✅ |

### P1 — authz-hardening sweep (in progress)

**Sweep strategy (to avoid lock-outs):** prefer gating **writes** with an **existing** permission that the
right agency roles already hold and external roles lack (no new permission, no migration). Only introduce a
new permission when no existing one fits. Read-only config endpoints (e.g. `/customizations`: ui-schemas/
dial-code — all GET) are left broadly readable (not a real gap). Modules with legitimate external-persona
access (maintenance: tenants file requests, vendors see assigned) need per-route scoping, not a blanket gate.

| Surface | Status |
|---|---|
| `/api/v1/numbering/:documentType` **writes** (`PUT`, `POST /confirm`) | ✅ gated `financial:update` (reads left open) |

**Remaining backlog** (each needs per-module grant verification + tests before enforcing):
Whole modules enforce **zero** route-layer permissions today (they rely on the persona fall-through). Fixing
requires confirming each role's YAML grants match before enforcing, so as not to lock out legitimate staff.
Most (engagement/schedules/sales/tax/…) have **no permission vocabulary in YAML** and will need a new
permission per module (YAML + migration + grants), so they proceed one module per PR.

| Surface | Notes | File |
|---|---|---|
| `/api/v1/schedules/*` | run-now/run-due/pause/delete, no DataAccess even | `scheduling.go:255` |
| `/api/v1/maintenance/*` | full CRUD requests/work-orders/contractors | `maintenance_routes.go:123` |
| `/api/v1/tax/*` | accounts/assessments/legal-proceedings/statements | `tax_routes.go:85` |
| `/api/v1/sales/*` | listings/viewings/offers | `sales_routes.go:34` |
| `/api/v1/engagements` | mandate CRUD | `engagement_routes.go:32` |
| `/api/v1/documents/*` | template/brand/automation writes | `documents.go:593` |
| `/api/v1/conversations`,`/announcements`,`/message-templates` | broadcast + template writes | `messaging routes.go:35` |
| `/api/v1/numbering/:documentType` | numbering config writes | `numbering_routes.go:26` |
| `/api/v1/customizations` | tenant config | `customizations_routes.go:31` |
| `/api/v1/agreements`, `/api/v1/owners` (agreement + interfaces/http dup) | statement generate/send ungated | `agreement_routes.go:27`, `owner/interfaces/http/routes.go:20` |
| `/api/v1/leases`,`/rent-payments`,`/renters`,`/prospects`,`/reminders` | rental CRUD | `rental_routes.go:69` |
| `/api/v1/units`,`/listings`,`/viewings` | property CRUD | `property_routes.go:117` |
| `/api/v1/reporting/kpi-dashboard`, `/analytics/*` base | ungated financial/BI reads (financial-module KPI reads ARE gated on `financial:read`) | `reporting_routes.go:165,128` |

### Enforced permission vocabulary today (route layer)
Only these pairs are actually enforced: `financial:{read,create,update,delete}`, `reports:view`,
`owners:approve`, `system:admin`, `payment_gateways:{read,manage}`, `notifications:create`,
`properties:approve` (+ this PR adds `tenant:bulk_import`, `roles:{create,update,delete,assign}`). Every other
module's YAML permissions are declared but **not enforced at the route layer** — the P1 backlog.

---

## 5b. Three authorizers — only one enforces (consolidation backlog)

The runtime has three authorization implementations, but only one is on the request path:

| Authorizer | Status |
|---|---|
| **`AuthorizationService.CanAccessResource`** | **The enforced gate** — called by `AuthMiddleware.RequirePermission`, wired to SuperDB (RLS-bypass). |
| **Casbin** (`internal/shared/authz`) | **Now the default-ON enforced decision.** `AUTHZ_CASBIN_ENFORCE_ENABLED` defaults ON (off-able); with the shadow (also default ON) supplying the enforcer, `DecideGlobal` is authoritative at `RequirePermission`, with a fail-safe fallback to `CanAccessResource` whenever the enforcer can't decide. A **superuser short-circuit** in `DecideGlobal` allows `platform_admin`/`system_admin` (no Casbin policy rows) so the flip can't lock them out. |
| **`UnifiedAuthorizationService`** | **Retired from the runtime** — its dormant app wiring (construction, registry entry, getter, audit-log dep) was removed; it was never on the request path. The *type* is kept as the parity oracle for the `authz_reconciliation` harness (and owns the `CachedPermissions` wildcard matcher shared by the comparator). Full type removal awaits retiring/reworking that harness. |

**Interaction in `RequirePermission`:** `CanAccessResource` decides → Casbin `ObserveGlobal` logs divergence
→ Casbin `DecideGlobal` overrides only when enforce-flag on (else the enforced result stands). Unified is
not involved. **Backlog (WS H / authz cutover):** make Casbin the single enforced authorizer and retire
`AuthorizationService` + `UnifiedAuthorizationService`; `UnifiedAuthorizationService` is already effectively
dead runtime code (removal candidate once the parity harness no longer needs it).

## 6. Guard (proposed)

To prevent regressions of the imports-style gap, a CI check (architecture test) can fail when a new route
group is registered with `RequireAuth()` but no `RequirePermission`/`RequireRole`/persona gate, unless
explicitly allowlisted. Tracked with the P1 hardening work.
