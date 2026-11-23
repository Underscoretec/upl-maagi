# Casbin Authz — Enforced-Path Reconciliation (Phase 1.5)

**Status:** Analysis + DB-backed harness COMPLETE. Non-enforcing. No middleware or runtime
change. Code-, data-, and behaviour-verified 2026-09-05 against the embedded migrations, the running
dev DB, and the live prod API.
**Companion to:** `casbin-phase0-progress.md` (offline parity gate) and `authz-casbin-transition.md`
(the plan). This document reconciles the decision path Phase 0 measured against the one the request
path actually enforces — and **corrects an earlier revision of this doc** that wrongly concluded the
enforced path was RLS-starved.

## Revision History

| Date       | Change |
|------------|--------|
| 2026-09-04 | Initial reconciliation. Mapped the three live decision paths; built a DB-backed parity harness; recorded match rates in two DB contexts. **Superseded** — it modelled the enforced `AuthorizationService` on an RLS-subject (`app_user`) connection and concluded the enforced path silently denies agency users (RLS-starved, "168 routes 403"). That premise was wrong (see below). |
| 2026-09-05 | **Correction.** The enforced `AuthorizationService` is wired to the **superuser** connection (`app.SuperDB`) by design — `cmd/api/bootstrap/modules/auth.go:92-98` — so its catalog read **bypasses RLS**, exactly like Casbin's SECURITY DEFINER reader. Confirmed behaviourally: an agency user gets **HTTP 200** on an enforced `RequirePermission` GET both in dev (with `DB_EXECUTION_ROLE=app_user` active) and on the older **prod** build. Re-ran the harness under production wiring: **Casbin ↔ ENFORCED = 152/152 (100%)**. The former "63% divergence" is reproduced only as a deliberate **counterfactual guard** (enforced service mis-wired to the RLS-subject connection) that documents why authz uses SuperDB. Enforcement-shim verdict stays GREEN, but the rationale changes: Casbin and the enforced path already **agree**; the shim is not a catalog-visibility behaviour change. |
| 2026-09-24 | **Forward note (reconciliation).** On the strength of this 100% match, enforcement was subsequently turned **on in dev + staging** (`AUTHZ_CASBIN_ENFORCE_ENABLED=true`); **prod is configured but not yet deployed**. This doc remains the Phase-1.5 reconciliation record; see `casbin-phase2-enforcement.md` for the enabled state and `authz-casbin-transition.md` §1 for the remaining Phase-3 work (removing the legacy fallback so Casbin is the sole authority). |

---

## 1. Why this exists

Phase 0's go/no-go gate compared Casbin against `CachedPermissions.HasPermission`, reached through
`UnifiedAuthorizationService.evaluateCachedPermissions`, and reported **100%** parity. Phase 1's live
shadow then established that the decision the request path **actually enforces** comes from a
*different* service:

```
AuthMiddleware.RequirePermission(resource, action)   (auth_middleware.go:142)
  └─> AuthorizationService.CanAccessResource          (authorization_service.go:96)
        └─> CheckPermission                           (authorization_service.go:42)
              └─> userRepo.FindByID  → GORM Preload("Roles.Permissions")
```

So the Phase-0 gate proved parity against a code path (`evaluateCachedPermissions`) that is **not the
enforced one** (`CanAccessResource`). This document answers, offline and against a real migrated DB:

1. Do the two *current* paths — `CanAccessResource` (enforced) and
   `evaluateCachedPermissions`/`HasPermission` (Phase-0 oracle) — agree, and where not?
2. Does Casbin match the **enforced** path, under the enforced path's **real wiring**?

The critical wiring fact, missed in the first revision:

> **The `AuthorizationService` reads through `app.SuperDB` (superuser), not the tenant RLS
> connection.** `cmd/api/bootstrap/modules/auth.go:92-98`:
> *"Auth repos use SuperDB (superuser) because login, session creation, and password reset happen
> before authentication — no tenant context is available, so the RLS-subject app connection would
> return 0 rows."*
> The authz permission lookup therefore reads the **global** permission catalog with RLS bypassed —
> the same effective visibility as Casbin's SECURITY DEFINER reader.

## 2. The three decision paths, mapped

| Concern | (A) `CanAccessResource` — **ENFORCED** | (B) `evaluateCachedPermissions` — ORACLE | (C) Casbin — shadow |
|---|---|---|---|
| Entry point | `AuthMiddleware.RequirePermission(resource, action)` | `UnifiedAuthorizationService.Authorize` | `authz.Comparator` / `ObserveGlobal` |
| Permission source | `userRepo.FindByID` → GORM `Preload("Roles.Permissions")` **on `app.SuperDB`** | same `userRepo.FindByID` → `buildCachedPermissions` | `RepoCatalogLoader` → `app.list_role_permissions` (SECURITY DEFINER) |
| RLS exposure of the catalog | **Bypasses RLS** — reads via the superuser connection (auth.go:92-98) | **Bypasses RLS** — same SuperDB-wired repo | **Bypasses RLS** (SECURITY DEFINER reader) |
| Resource/action parse | `Permission.AfterFind`: segment 0 + segment 1 of the slug; segment 3 dropped | same | `splitSlug`: seg0/seg1 + a recognised scope qualifier lifted to a non-deciding column |
| Wildcard | `perm.Resource=="*" ‖ perm.Action=="*"` | identical | bare `*` equality-or-star in the matcher (deliberately not `keyMatch`) |
| Scope (`:own` / `:region`) | **Ignored** | **Ignored** | Carried as a column but **non-deciding** in this phase |
| Platform-admin short-circuit | **None** — relies on the role literally holding `*:*` | `isPlatformAdminUser`: system tenant **AND** (admin slug **OR** `UIProfile=="ADMIN_DASHBOARD"`) | `IsSuperuserRole` slug allow-all (`platform_admin`/`system_admin` synonyms), tenant-independent |
| Tenant isolation | **None** — the method takes **no tenant argument** | `cached.TenantID != req.TenantID` → deny (`tenant_mismatch`) | matcher enforces `p.dom == r.dom ‖ p.dom == "*"` |
| Tenant-policy overrides | `policyRepo.FindByResource`; **all** policies for the resource must be `allow`, else deny; repo error → allow | `tenantPolicies.GetOverride(tenant, resource, action)` → allow/deny | not modelled |
| Inactive user | `CheckPermission` returns an **error** (→ HTTP 500 in the middleware) | clean deny, reason `user_inactive` | not modelled (role-level) |

### Where they can still diverge (the real deltas)

Because all three read the global catalog with RLS bypassed, **catalog visibility is not a
divergence.** The genuine differences are algorithmic:

1. **Platform-admin.** (A) has no short-circuit — a platform admin is allowed only because its role
   carries `*:*`. (B) short-circuits on system-tenant + slug/UIProfile. (C) short-circuits on slug
   alone, in any tenant. A non-`*:*` admin, or an admin acting outside the system tenant, resolves
   differently across the three.
2. **UIProfile admin branch is dead code.** (B) checks `role.UIProfile == "ADMIN_DASHBOARD"`
   (uppercase), but the DB constraint `roles_ui_profile_check` stores it **lowercase**
   (`'admin_dashboard'`), so the branch never fires. The harness pins this: a system-tenant role with
   `ui_profile='admin_dashboard'` and a single grant is **not** treated as allow-all by the oracle.
3. **Tenant isolation.** (A) is **tenant-blind** — `CanAccessResource(ctx, userID, resource, action)`
   has no tenant parameter, so a user with the permission passes the check even against a foreign
   tenant. This is safe today because **tenant isolation is enforced at the data layer** (RLS on the
   actual resource queries in handlers, which *do* run on the tenant `app_user` connection), not in
   the permission check. (B) and (C) additionally deny cross-tenant at decision time; Casbin's domain
   matcher would make the permission check itself tenant-aware — a genuine *upgrade*, not a fix for a
   live hole.
4. **Tenant-policy overrides.** (A) and (B) implement different override semantics against different
   stores; (C) does not model overrides at all. Out of scope for the current catalog (overrides are
   unpopulated) but a real divergence if they are ever used.
5. **3-segment slug parsing / scope.** All three agree today because scope is non-deciding and all key
   on `segment0:segment1`. Turning scope on later will diverge unless done in all three (or the single
   shim) at once.

**Authoritative path for enforcement today:** (A) `CanAccessResource`. That is what returns 403.
(B) is a parallel service used by other callers; (C) is shadow-only.

## 3. The DB-backed parity harness

`internal/shared/integration_tests/authz_reconciliation/path_reconciliation_test.go`
(`//go:build integration`, run name `TestAuthzPathReconciliationIntegration`).

It spins up `postgres:17-alpine`, runs the **embedded Goose migrations end-to-end** (real RLS, real
`app.list_role_permissions`), seeds a curated role×permission matrix mirroring the `configs/roles`
templates (all permission rows **global**, `tenant_id = zero-UUID`, exactly as production seeds them),
creates one user per role, and drives **all three real deciders** over a representative matrix. Casbin
is built from the Phase-0 `RepoCatalogLoader` + `Comparator`; the enforced and oracle paths are the
real `AuthorizationService` / `UnifiedAuthorizationService`.

It runs the matrix in two DB contexts:

- **Production wiring** (`ProductionWiring_AuthzViaSuperDB`) — the enforced service is built on the
  **superuser** handle, mirroring `app.SuperDB`. This is how the app reads the catalog. All three paths
  see full data; any mismatch is a pure decision-algorithm difference. **This is the
  production-representative parity run.**
- **Invariant guard** (`InvariantGuard_AuthzMustNotUseRLSSubjectConn`) — a **counterfactual**. The
  enforced service is deliberately mis-wired to the `app_user` RLS-subject connection (SET ROLE +
  pinned `app.current_tenant_id`) to prove that *if* authz ever read the catalog under tenant RLS, the
  global catalog would be invisible and it would deny granted perms. It asserts RLS is actually in
  force first (so a green run can't mean "RLS was off"). This is **not** production; it guards the
  SuperDB wiring against regression.

### Results (2026-09-05)

| Run | Casbin ↔ ENFORCED | ENFORCED ↔ ORACLE |
|---|---|---|
| **Production wiring** (authz via SuperDB) | **152/152 = 100%** | **152/152 = 100%** |
| Invariant guard (counterfactual: enforced mis-wired to `app_user`) | 72/114 = 63.2% (42 `casbin=allow / enforced=deny`) | 114/114 = 100% |
| Cross-tenant probe | enforced **allows** foreign-tenant `properties:read` (tenant-blind by design); oracle **denies** (`tenant_mismatch`) | — |

**Under production wiring, Casbin matches the enforced path exactly (100%).** The 63.2% row is the
counterfactual guard only: it reproduces what would happen if the enforced service were wired to the
RLS-subject connection — which the app deliberately does not do.

## 4. Why the enforced path is NOT RLS-starved

The catalog *is* global and RLS *is* forced on it — that part of the earlier analysis is correct:

- `user_management.permissions` has `FORCE ROW LEVEL SECURITY` with policy
  `USING (tenant_id = app.current_tenant())` (migration `20260318000003`), and the catalog is global
  (dev DB: 151 `NULL` + 20 zero-UUID + 5 system, **0** per-agency). So an `app_user` connection pinned
  to an agency tenant sees **0** permission rows — verified directly.

But the enforced authz lookup **does not run on that connection.** It runs on `app.SuperDB`:

- `cmd/api/bootstrap/modules/auth.go:92-98` builds the auth `userRepo`/`roleRepo` (and hence
  `AuthorizationService`) on `app.SuperDB` (falls back to `app.DB` only if SuperDB is nil). SuperDB is
  the privileged connection (login role `maagi_user`, `SUPERUSER`/`BYPASSRLS`), so its catalog read
  bypasses RLS.
- Behavioural confirmation (the decisive evidence):
  - **Dev**, with `DB_EXECUTION_ROLE=app_user` active (startup log: `Using DB execution role: app_user`):
    agency admin `admin@maagi-demo.com` → `GET /api/v1/reporting/jobs` (enforced `reports:view`) → **200**.
  - **Prod** (older build), agency owner `ceo@butlerhomes.com` → `GET /api/v1/invoices` (enforced
    `financial:read`) → **200**.
  - If the enforced check ran under the tenant `app_user` RLS context, both would be **403**. They are
    **200**, so the enforced path sees the global catalog.

The first revision's "168 routes 403 all agency users" and "same RLS-starvation bug class as
`GetUserEffectivePermissions`" conclusions are therefore **withdrawn**: `CanAccessResource` was never
starved, because it never reads through the tenant RLS connection.

### Residual hardening note (optional, not a bug)
The enforced path's correctness *depends on* the auth repos being wired to a bypass-capable connection
(`SuperDB`). That is an implicit invariant: if `app.SuperDB` were ever pointed at a non-superuser /
non-bypass role, or the auth repos were rewired to the tenant `app_user` connection, authz would
silently start denying agency users. Making `CanAccessResource` resolve permissions through the
explicit `ListRolePermissionsBypassRLS` / `app.list_role_permissions` reader (as
`GetUserEffectivePermissions` already does) would make the bypass intent explicit and remove the
dependency on connection identity. The `InvariantGuard` run exists to fail loudly if this wiring
regresses.

## 5. Findings / go-no-go for an enforcement shim

**Does Casbin match the enforced path?** Yes — **100%** under production wiring. Both read the global
catalog with RLS bypassed and both key on `resource:action` with equal-or-`*` semantics, so they
agree across the seeded matrix.

**Do the two current paths agree?** Yes — `ENFORCED ↔ ORACLE` is 100% in both runs.

**Verdict: GREEN to build the enforcement shim.** Unlike the earlier revision, switching to Casbin is
**not** a catalog-visibility behaviour change (the enforced path already sees the full catalog). The
shim's behavioural deltas are the *algorithmic* ones below, each of which must be an intentional
decision, not an accident.

### Shortlist — what must be true before flipping the shim on

1. **Permission source = the SECURITY DEFINER reader.** The shim builds its policy from
   `app.list_role_permissions` (already the case via `RepoCatalogLoader`). It must **never** read the
   catalog through the tenant RLS connection.
2. **Own the platform-admin definition.** Adopt Casbin's slug-based superuser
   (`platform_admin`/`system_admin` synonyms). Do **not** replicate the oracle's
   `UIProfile=="ADMIN_DASHBOARD"` branch — it is dead code (case mismatch). Decide explicitly whether
   superuser stays tenant-independent (Casbin today) or is gated to the system tenant (oracle today).
3. **Tenant isolation is an intentional upgrade.** The shim will enforce the request domain in the
   permission check itself, tightening the current tenant-blindness of `CanAccessResource`. Isolation
   is already enforced at the data layer via RLS, so this is defence-in-depth, not a hole being closed.
   Ensure `rolesFromContext` / `tenantIDFromContext` (already wired in the Phase-1 observer) reliably
   supply the request domain, and that superuser/global roles still resolve cross-tenant.
4. **Keep scope non-deciding for now.** `:own` / `:region` are ignored by all three paths today;
   parity depends on it. Object-level scope enforcement is a separate later step and must land in the
   shim atomically.
5. **Reconcile tenant-policy overrides before they matter.** Overrides are unpopulated today, but the
   two current paths implement them differently and Casbin not at all. Model them in the shim (or
   explicitly declare them unsupported) before any tenant relies on them.
6. **Validate on a populated DB with a live shadow.** Phase 1's shadow observer already logs Casbin vs
   the enforced decision in production. Gate the flip on that shadow showing sustained parity over real
   tenant traffic (expected, given 100% offline), not just the offline gate.
7. **Optional hardening:** make the SuperDB dependency explicit by reading the catalog via
   `ListRolePermissionsBypassRLS` in `CanAccessResource`, so the enforced path no longer relies on
   connection identity for correctness (see §4 residual note).

## 6. How to run

```
DOCKER_HOST=unix://$HOME/.maagi/podman-docker.sock TESTCONTAINERS_RYUK_DISABLED=true \
  go test -tags integration -run TestAuthzPathReconciliationIntegration \
  ./internal/shared/integration_tests/authz_reconciliation/ -v -count=1 -timeout 600s
```

The test prints `RECONCILE <run> <pair> match=…/… (…%) divergences=…` lines and enumerates every
divergence (role, resource, action, each path's verdict). Expected: `prod-wiring` 100% on both pairs;
`rls-guard` ~63% Casbin↔enforced (the counterfactual) and 100% enforced↔oracle.
