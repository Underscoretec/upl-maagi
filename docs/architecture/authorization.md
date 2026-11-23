# Authorization (AuthZ) — Architecture & Design

**Authoritative** reference for how MAAGI decides *who can do what*. Supersedes the scattered
authorization sections in `architecture-design.md` (§8.2–8.5), `SYSTEM_ARCHITECTURE.md`, `architecture-decisions.md`
(ADR-005), and `user-management-architecture.md`; those now point here. The **operational who-can-do-what
matrix** (roles × permissions, endpoint → gate, gap register) lives in
[`../proposals/agency/home-and-leasing/permission-matrix.md`](../proposals/agency/home-and-leasing/permission-matrix.md).

---

## 1. Overview

Authorization is **RBAC with slug permissions, enforced by Casbin**, layered behind tenant isolation:

```
Request
  │
  ▼
RequireAuth            — validate JWT, load user_id/tenant_id/roles into context; seed RLS tenant GUC
  │
  ▼
TenantContextMiddleware — bind the tenant for RLS (Postgres session GUC app.current_tenant)
  │
  ▼
DataAccessMiddleware    — PERSONA ROUTES (Casbin): external personas (renter/owner/vendor) are
  │                       DEFAULT-DENY and may call only the routes granted to their persona in
  │                       internal/shared/authz/persona/routes.yaml (keyMatch2 path + method).
  │                       Staff are not personas and pass through to the gates below.
  │
  ▼
RequirePermission(resource, action)   — the permission gate (only on routes that declare it)
  │   Decision order:
  │     1. superuser short-circuit (platform_admin/system_admin → allow)
  │     2. Casbin enforce (default-ON)  ── authoritative when it can decide
  │     3. fail-safe fallback → AuthorizationService.CanAccessResource (legacy DB check)
  │
  ├─ DENY → 403
  └─ ALLOW → handler executes (handler may still apply ownership/scoping, e.g. /me endpoints)
```

Two independent protections combine: **tenant isolation** (RLS + Casbin domain) ensures a user only ever
touches their tenant's data; **RBAC** ensures they only perform permitted actions within it.

---

## 2. Design Principles

1. **The database is the source of truth at runtime.** Effective grants live in
   `user_management.role_permissions`; Casbin and the legacy checker both read them (via the
   `app.list_role_permissions` SECURITY DEFINER function). YAML role templates are applied only at tenant
   provisioning — see §7.
2. **Permissions are a platform vocabulary; tenants compose, they don't invent.** Slugs come from the
   global `user_management.permissions` catalog.
3. **Casbin is the enforcement engine, fed from the domain tables.** It can be reasoned about and swapped
   without changing the data model.
4. **Fail safe, never fail open.** Any Casbin non-decision (enforcer not loaded, enforce error) falls back
   to the legacy check; an error in the legacy check returns 500, never allow.
5. **Superusers are cross-tenant by slug.** `platform_admin`/`system_admin` short-circuit to allow.
6. **Least privilege for external personas.** Owners/renters/vendors are confined to their `/me` surface by
   persona narrowing and hold only `:own`/`:assigned`/`:rented`-scoped grants.

---

## 3. The permission model

**Permission slug**: `resource:action[:scope]` — e.g. `financial:read`, `properties:approve`,
`financial:read:own`, `financial:*`, `*:*`.

- **resource** — a domain family: `financial`, `properties`, `leases`, `roles`, `tenant`, `reports`, …
- **action** — `read`, `create`, `update`, `delete`, `approve`, `view`, `assign`, `bulk_import`, `*`, …
- **scope** (optional) — `own` / `assigned` / `region` / `office` / `rented`. **See §6 — scope is captured
  in the catalog but NOT yet enforced by the matcher.**

**Wildcards** (matcher semantics): a grant satisfies a check when
`grant.resource == req.resource || grant.resource == "*"` **and**
`grant.action == req.action || grant.action == "*"`. So `financial:*` satisfies `financial:read` and
`financial:view`; `*:*` satisfies everything. `financial:read` does **not** satisfy `financial:view`
(different action).

**Roles** are tenant-scoped records with a `category` (`agency` internal, `external`, `system`) and a
`ui_profile` (one of the 7 frontend profiles). `platform_admin`/`system_admin` are cross-tenant superusers.

---

## 4. Data model

```
user_management.users
    │  N:M via user_roles
    ▼
user_management.user_roles        (user_id, role_id)
    ▼
user_management.roles             (id, tenant_id, slug, name, category, ui_profile, organization_level)
    │  N:M via role_permissions
    ▼
user_management.role_permissions  (role_id, permission_id)  — the EFFECTIVE grant table (authoritative)
    ▼
user_management.permissions       (id, name, slug, description, category, scope, tenant_id)
                                   tenant_id NULL = global catalog row; slug is unique
```

- **Effective grants are read** through `app.list_role_permissions(role_ids)` — a SECURITY DEFINER function
  with a pinned `search_path`, so authorization can read the RLS-fenced catalog before/without a tenant
  transaction (login happens pre-tenant-context). See
  [`../proposals/architecture/re-org/analysis/security-definer-catalog.md`](../proposals/architecture/re-org/analysis/security-definer-catalog.md).
- **Tenant isolation** is enforced by Postgres RLS (`app.current_tenant()` + FORCE) on tenant-bearing
  tables, and by the Casbin **domain** dimension (below). See
  [`multi-tenancy-architecture.md`](./multi-tenancy-architecture.md).

---

## 5. Enforcement

### 5.1 The middleware gate

`AuthMiddleware.RequirePermission(resource, action)` (`internal/modules/auth/interfaces/http/middleware/auth_middleware.go`)
is applied per route group / route. It:

1. extracts the caller (`user_id`) and roles/tenant from context (set by `RequireAuth`);
2. computes the legacy decision `AuthorizationService.CanAccessResource(userID, resource, action)`;
3. asks Casbin via `authz.DecideGlobal(roles, resource, action, scope, tenant)` — which **overrides** the
   decision when enforcement is on and the enforcer can decide;
4. returns 403 on deny, 500 on a hard error (never allow), calls the handler on allow.

`DecideGlobal` (`internal/shared/authz/shadow.go`) applies the **superuser short-circuit** first
(`platform_admin`/`system_admin` → allow, since they have no policy rows), then the Casbin enforce.

### 5.2 Casbin

- **Model** (`internal/shared/authz`): RBAC with a tenant **domain** — `g(user_or_role, role, domain)` and a
  matcher keyed on `(sub, dom, obj=resource, act=action)`. The domain enforces cross-tenant isolation at the
  policy layer (a role's policies live in its tenant domain).
- **Enforcer** is built at startup from the **live catalog** (`app.list_role_permissions`) by the shadow
  loader — off the request path, on a background goroutine; on any failure it stays uninstalled and the
  request path uses the fallback.
- **Flags** (`internal/shared/authz/shadow_config.go`), both **default-ON** (off-able):
  - `AUTHZ_CASBIN_SHADOW_ENABLED` — build the enforcer + observe/log divergences.
  - `AUTHZ_CASBIN_ENFORCE_ENABLED` — make Casbin authoritative (requires the shadow).
- **Reconciliation**: the shadow logs `maagi_authz_shadow_divergences_total{current,casbin}` whenever Casbin
  disagrees with the legacy decision (see §10 for how to drive/measure it).

### 5.3 Authorizers (single enforced path)

| Component | Role |
|---|---|
| **Casbin** (`internal/shared/authz`) | The enforced decision (default-on), with fail-safe fallback. |
| **`AuthorizationService.CanAccessResource`** (`auth/application/services`) | The legacy DB check — now the fail-safe fallback; wired to the superuser pool (RLS-bypass) because it runs pre-tenant-context. |
| ~~`UnifiedAuthorizationService`~~ | **Retired from the runtime.** The type remains only as the parity oracle for the reconciliation harness. |

The end-state (WS H) is **Casbin as the single authorizer**, retiring the legacy checker once parity is
proven durably.

---

### 5.4 Persona routes (external personas)

External personas are decided by a second Casbin model (`internal/shared/authz/persona/model.conf`) over
the route grants in `internal/shared/authz/persona/routes.yaml`:

- **Default deny.** A renter, property owner or vendor may call only the routes granted to one of their
  personas (union across personas). Path patterns use `keyMatch2` (`/api/v1/renters/me/*`), methods
  `regexMatch`. Staff roles (platform admin included) are not personas and are not decided here.
- **No grants, no sign-in.** A user whose roles are all personas without any grant gets no token
  (`generateTokens` → `ErrPortalNotAvailable`, HTTP 403 `portal_not_available`). Today that is vendors:
  the vendor portal is planned; granting routes to `vendor` in `routes.yaml` opens it.
- **Fail closed.** If the policy does not load, personas are denied.
- **Ownership stays in the handlers / queries** (e.g. `/renters/me/maintenance` scopes by requestor and
  leased unit) and tenant isolation in RLS: route grants say *which endpoints*, not *which rows*.
- A user holding a staff role and a persona is confined to the persona routes (unchanged behaviour).

## 6. Known limitations & target improvements

These are deliberate, documented gaps. Some ideas are adapted from a reference two-layer design and would
strengthen MAAGI.

1. **Scope is not enforced (highest-value gap).** The matcher ignores the `:scope` suffix, so
   `financial:read:own` and `financial:read` are equivalent at runtime — the `own`/`assigned` scopes provide
   no protection today; owner/renter data is instead protected by **persona narrowing** (`/me` prefixes) and
   **ownership checks inside handlers**. **Target:** a Layer-2 resource-instance / ownership check — Casbin
   `keyMatch2` on an object like `lease:<uuid>` (`m = ... && keyMatch2(r.obj, p.obj)`), evaluated only when a
   flat permission is insufficient, so `:own` grants become genuinely restrictive. Grants have already been
   pre-scoped (e.g. owners now hold `financial:read:own`) so this lands cleanly.
2. **No explicit `deny` effect.** Grants are allow-only; there is no per-permission deny that overrides
   allows. **Target:** add an `effect` (allow|deny) with **deny-wins** semantics for exceptions.
3. **Hot-path cost.** The gate consults the DB-backed decision per request (mitigated by a 15-min permission
   cache, `auth/infrastructure/cache`). **Target:** compute a **flat permission set into the JWT at login**
   for a zero-DB Layer-1 check, reserving Casbin for Layer-2 instance checks.
4. **No direct (roleless) grants.** All grants flow through roles. **Target:** optional
   `user_permission_grants` (with expiry) for time-limited, per-user exceptions.
5. **Route-gate coverage is partial.** Many route groups still rely only on persona narrowing, not an
   explicit `RequirePermission` — tracked as the P1 hardening backlog in the permission-matrix. **Target:** a
   CI guard that fails when a new route group is added without a permission/role/persona gate.

---

## 7. Adding or changing a permission

Both are required — YAML alone is skipped at provisioning; a DB row alone is lost for new tenants.

1. **YAML** (`configs/roles/*.yaml`, all three plan templates: starter/professional/enterprise) — add the
   slug to the intended roles. Wildcard holders (`resource:*`, `*:*`) need no explicit entry.
2. **Goose migration** — seed the global catalog row (`INSERT … permissions … tenant_id = NULL … ON CONFLICT
   (slug) DO NOTHING`) and **backfill** existing tenants' `role_permissions`. NULL-tenant inserts need
   BYPASSRLS (migration_role in staging/prod, superuser in dev/CI). Canonical example:
   `internal/infrastructure/database/migrations/20260924215142_provision_payment_gateways_permissions.sql`.
3. No function change — `app.list_role_permissions` and the cache pick up new rows automatically (cache TTL
   15 min).

**Enforcing a permission on a route:** add `authMiddleware.RequirePermission(resource, action)` to the route
/ group. Verify the intended roles actually hold it (or you lock out staff) — the permission-matrix guard
tests (`internal/modules/user/application/services/*_grant_test.go`) codify the mapping.

---

## 8. Roles, categories & UI profiles

| Category | Examples | Notes |
|---|---|---|
| **system** | `platform_admin` / `system_admin` | Cross-tenant superusers (not in templates). |
| **agency** (internal staff) | `agency_owner`, `agency_admin`, `agency_manager`, `office_manager`, `finance_manager`, `accountant`, `property_agent`, `leasing_agent`, `maintenance_coordinator`, … | Tenant-scoped; `ui_profile` selects the dashboard. |
| **external** | `property_owner`, `tenant` (renter), `vendor` | Confined to their `/me` portal by persona narrowing; only `:own`/`:assigned`/`:rented` grants. |

Templates are provisioned per plan by `RoleTemplateService.ProvisionRoles` at tenant creation. Backfilling
new grants into existing tenants is done via migration (§7). Francophone tenant templates default users to
French.

**Slug-based vs permission-based checks:** *identity/routing* decisions (which dashboard, `/me` allowlist,
superuser) are **slug/persona**-based; *feature/capability* gates are **permission**-based
(`RequirePermission`). Keep the two distinct.

---

## 9. Implementation components

| Component | Location |
|---|---|
| Permission gate middleware | `internal/modules/auth/interfaces/http/middleware/auth_middleware.go` (`RequirePermission`, superuser-aware) |
| Legacy checker (fallback) | `internal/modules/auth/application/services/authorization_service.go` (`CanAccessResource`) |
| Casbin model / enforcer / shadow / comparator | `internal/shared/authz/` (`enforcer.go`, `shadow.go`, `comparator.go`, `policy.go`, `shadow_config.go`) |
| Enforcement seam | `authz.DecideGlobal` / `authz.ObserveGlobal` |
| Effective-grant reader | `app.list_role_permissions` SECURITY DEFINER fn (migration `20260512000004`) |
| Permission cache | `internal/modules/auth/infrastructure/cache/postgres_permission_cache.go` (15-min TTL) |
| Persona routes (Casbin) | model `internal/shared/authz/persona/model.conf`, grants `internal/shared/authz/persona/routes.yaml`, decided in `DataAccessMiddleware` (`internal/shared/presentation/middleware/data_access.go`) |
| Role templates | `configs/roles/real-estate-{starter,professional,enterprise}.yaml` |
| Role provisioning | `internal/modules/user/application/services/role_template_service.go` |
| Parity oracle (test only) | `internal/modules/auth/application/services/unified_authorization.go` |

---

## 10. Operations — detecting anomalies

- **Reconciliation harness** (authoritative, DB-backed parity): `go test -tags integration
  ./internal/shared/integration_tests/authz_reconciliation/...` — reconciles Casbin vs the enforced check
  vs the oracle across the full seeded role×permission matrix and enumerates every divergence.
- **Shadow sweep / pre-deploy gate**: `bash scripts/authz_shadow_sweep.sh` drives real login-as-all-roles
  traffic and reports `maagi_authz_shadow_*` metrics; `REGRESSION_MODE=1` turns it into a pass/fail gate
  (fails on any new Casbin-vs-enforced divergence during the run).
- **Playwright per-role E2E**: `frontend/maagi-ui/tests/e2e/profiles/*`, `role-based-navigation.spec.ts` —
  catches user-facing authz regressions per profile.

---

## 11. Related documents

- Operational who-can-do-what matrix + gap register: [`permission-matrix.md`](../proposals/agency/home-and-leasing/permission-matrix.md)
- Multi-tenancy / RLS: [`multi-tenancy-architecture.md`](./multi-tenancy-architecture.md)
- SECURITY DEFINER catalog: [`../proposals/architecture/re-org/analysis/security-definer-catalog.md`](../proposals/architecture/re-org/analysis/security-definer-catalog.md)
- Portal per-party isolation (defence-in-depth for external users): [`../proposals/architecture/authz/portal-party-isolation.md`](../proposals/architecture/authz/portal-party-isolation.md)
- Casbin transition history (background, not authoritative): `../proposals/architecture/authz/`
