# Casbin Phase 0 — Shadow-Parity Gate: Progress & Results

**This is the status register for Phase 0 of the Casbin authz transition.** The plan is
`docs/proposals/architecture/authz/authz-casbin-transition.md`; this file tracks what Phase 0 actually
built and records the go/no-go evidence.

**Status:** Phase 0 COMPLETE — **shadow parity gate PASSES at 100%**. Non-enforcing; no middleware
changes. Code-verified 2026-09-04.
**Scope:** Prove a Casbin enforcer built from the existing role/permission catalog produces the
**same** decisions as the current hand-rolled RBAC for the seeded roles. No enforcement.

## Revision History

| Date       | Change |
|------------|--------|
| 2026-09-04 | Initial Phase 0 implementation. Casbin model + in-memory policy builder + YAML/DB catalog loaders + shadow comparator + parity gate test. Recorded 100% parity (660 checks) and the semantic approximations. |
| 2026-09-04 | **Phase 1 — live shadow (log-only) landed.** Non-enforcing observer hooked into `RequirePermission`; enforcer built once from the live catalog and cached; divergence log + Prometheus counters; flag-gated + async. See §12. |
| 2026-09-05 | **Phase 1.5 — enforced-path reconciliation.** Confirmed the request path enforces `AuthorizationService.CanAccessResource`, not the Phase-0 oracle `evaluateCachedPermissions`. A DB-backed harness under **production wiring** shows Casbin ↔ the enforced path match **100% (152/152)**. The enforced path reads the catalog via `app.SuperDB` (RLS-bypass, `auth.go:92-98`), not the tenant RLS connection — verified behaviourally (agency user → HTTP 200 on an enforced GET in dev *and* prod). See `casbin-authz-path-reconciliation.md`. |
| 2026-09-24 | **Forward note (reconciliation).** Since this Phase-0 record, Phase 2 shipped and **enforcement is now live in dev + staging** (`AUTHZ_CASBIN_ENFORCE_ENABLED=true`); **prod is configured but not yet deployed**. This document remains the historical Phase-0 parity record; current state + the path to sole-authority (Phase 3) live in `casbin-phase2-enforcement.md` and `authz-casbin-transition.md` §1. |

> **Reading the "100%" below:** the Phase-0 gate compares Casbin against `evaluateCachedPermissions`
> with the catalog from full data (YAML). Phase 1 found the *enforced* decision is a different service,
> `CanAccessResource`. Phase 1.5 (`casbin-authz-path-reconciliation.md`) reconciled the two: under the
> enforced path's real wiring (reads via `app.SuperDB`, RLS-bypassed) Casbin matches it **100%** too.
> The enforcement-shim verdict is GREEN; the remaining deltas are algorithmic (platform-admin
> definition, tenant-domain enforcement, overrides, scope), not catalog visibility.

---

## 1. Objective and the go/no-go question

Phase 0 answers exactly one question: **can a Casbin enforcer, fed only from MAAGI's existing
role/permission catalog, reproduce the decisions the current authorization layer makes for the
seeded roles?** If yes at a high match rate, the rest of the Casbin plan is funded. If the model
can't express a gate cleanly, the divergences tell us where.

Phase 0 changes **no** enforcement. Nothing here is wired into `RequirePermission` middleware or any
handler. It is a self-contained package plus a test.

## 2. What "current authz" is (the oracle)

The decision the gate compares against is `UnifiedAuthorizationService.evaluateCachedPermissions`
(`internal/modules/auth/application/services/unified_authorization.go:289-321`), which in order:

1. **Platform admin** (`isPlatformAdminUser`, system tenant + admin role slug) → allow everything.
2. Tenant-policy override (deny/allow) — *out of scope for Phase 0*; not part of the role catalog.
3. **Tenant isolation** — a non-admin whose tenant ≠ request tenant is denied.
4. **RBAC** via `CachedPermissions.HasPermission(resource, action)` — matches on `(resource, action)`
   with bare-`*` wildcard semantics.

Two facts about this oracle drive the whole model:

- **Permissions are keyed by slug.** `Permission.Resource`/`Action` are `gorm:"-"` and populated by
  `Permission.AfterFind` (`internal/modules/user/domain/role.go:293-302`), which reads **only slug
  segment 0 (resource) and segment 1 (action)** and ignores everything after.
- **The decision ignores scope entirely.** `HasPermission` never looks at `Scope`. So `properties:read:own`
  and `properties:read` are indistinguishable to the current oracle, and `lease:payment:clear`
  decides as `resource=lease, action=payment`.

The comparator uses the **real** `authsvc.CachedPermissions` / `FlatPermission` types and the real
`HasPermission` for the RBAC core, so the oracle is the production code path, not a re-implementation.

## 3. Deliverables — phased checklist

| # | Deliverable | File | Status |
|---|---|---|---|
| 1 | Progress doc (this file) | `docs/proposals/architecture/authz/casbin-phase0-progress.md` | ✅ Done |
| 2 | Casbin model (MAAGI semantics, tenant domain, scope column) | `internal/shared/authz/model.conf` | ✅ Done |
| 3 | In-memory policy builder + enforcer + `scopeMatch` | `internal/shared/authz/enforcer.go` | ✅ Done |
| 3 | Slug → (resource, action, scope) splitter faithful to `AfterFind` | `internal/shared/authz/policy.go` | ✅ Done |
| 3 | YAML catalog loader (seed source of truth, no DB) | `internal/shared/authz/yaml_loader.go` | ✅ Done |
| 3 | DB catalog loader via `app.list_role_permissions` (flattens hierarchy) | `internal/shared/authz/repo_loader.go` | ✅ Done |
| 4 | Shadow comparator `Decide(...) (current, casbin bool)` | `internal/shared/authz/comparator.go` | ✅ Done |
| 5 | Parity gate test (matrix, match rate, divergences) | `internal/shared/authz/casbin_phase0_parity_test.go` | ✅ Done |
| — | `github.com/casbin/casbin/v2` added; `gorm-adapter` NOT added | `go.mod` | ✅ Done |
| — | `go build ./cmd/api/...` green | — | ✅ Done |

## 4. The Casbin model

`internal/shared/authz/model.conf` (embedded via `//go:embed`):

```ini
[request_definition]
r = sub, dom, obj, act, scope
[policy_definition]
p = sub, dom, obj, act, scope, eft
[role_definition]
g = _, _
[policy_effect]
e = some(where (p.eft == allow)) && !some(where (p.eft == deny))
[matchers]
m = g(r.sub, p.sub) && (p.dom == r.dom || p.dom == "*") && (p.obj == r.obj || p.obj == "*") && (p.act == r.act || p.act == "*") && scopeMatch(r.scope, p.scope)
```

Design decisions, and why each is the faithful choice:

- **`sub` = role slug, `dom` = tenant UUID.** A role lives in a tenant domain; system/global roles
  use `"*"` and the matcher's `p.dom == "*"` branch makes them cross-tenant. This is the fix for the
  Bug #461 Tier 1.2 cross-tenant over-cover: an agency `*:*` grant is tagged with that agency's
  tenant, so it cannot satisfy a request in another domain.
- **Plain equality-or-star, not `keyMatch*`.** The only wildcard in the live catalog is a bare `*`
  (from `*:*` grants) — never a partial glob. `(p.obj == r.obj || p.obj == "*")` is **exactly** what
  `HasPermission` does. `keyMatch2` (used in the proposal sketch) adds URL-path segment semantics
  that would risk diverging; we deliberately do not use it.
- **`g` for hierarchy + implicit self-match.** Casbin's default role manager treats every role as a
  member of itself, so a direct role match needs no grouping line; parent inheritance is added as
  `g, child, parent` lines when a catalog carries hierarchy (see §5).
- **`eft` column with deny-override effect.** Phase 0 emits only `allow`, but the column + effect are
  in place so a later phase can add tenant-policy `deny` (`TenantPolicyOverride`) without a model change.
- **`scope` is carried but NON-DECIDING in Phase 0** (see §7).

Superuser handling: `platform_admin` / `platform_administrator` / `system_admin` /
`system_administrator` (all synonymous) get a synthetic `p, <slug>, *, *, *, "", allow` line →
allowed everything cross-tenant, mirroring the platform-admin short-circuit.

## 5. How the catalog is loaded and flattened

`CatalogLoader.Load() ([]RolePolicy, error)` — a `RolePolicy` is `{RoleSlug, Domain, ParentSlug,
PermissionSlugs}` where `PermissionSlugs` is the role's **effective** (flattened) permission set.

Two implementations:

- **`YAMLCatalogLoader`** (`yaml_loader.go`) — reads `configs/roles/*.yaml`, the templates
  `RoleTemplateService.ProvisionRoles` seeds every tenant from. These list each role's permissions
  directly and carry **no `parent_role_id`**, so the sets are already flat; roles appearing in
  multiple plan tiers are unioned. **This is what the gate test uses** — it runs in plain `go test`
  with no DB / testcontainer.
- **`RepoCatalogLoader`** (`repo_loader.go`) — the production path. For each role it calls the
  existing `RoleRepository.ListRolePermissionsBypassRLS`, which invokes the SECURITY DEFINER
  `app.list_role_permissions`. That function walks `parent_role_id` with `WITH RECURSIVE`, so it
  returns permissions **already flattened over the live hierarchy** and includes RLS-hidden global
  permissions. No new pgx pool and no new SQL are introduced; the caller passes a system-context
  ctx and the roles to load.

`LoadRolePolicies(enforcer, policies)` (`enforcer.go`) materialises each `RolePolicy` into Casbin `p`
lines (one per permission via `splitSlug`), a synthetic superuser line where applicable, and a `g`
child→parent line when `ParentSlug` is set, then rebuilds role links.

**Flattening note:** because both loaders deliver already-flattened permission sets (YAML is flat;
`app.list_role_permissions` flattens in SQL), Casbin sees the same effective grants the current
oracle sees — hierarchy is invisible to the enforcer and cannot cause a divergence. The `g`
hierarchy path exists for a future phase that would prefer Casbin-resolved inheritance.

## 6. The shadow comparator

`Comparator.Decide(userRoles, resource, action, scope, tenantID) (current bool, casbin bool)`
(`comparator.go`):

- **current** — replays the live oracle: superuser short-circuit → tenant-isolation gate → the real
  `CachedPermissions.HasPermission`.
- **casbin** — ORs `enforcer.Enforce(role, dom, resource, action, scope)` over the user's roles.

Phase 0 only *compares* the two; it returns/logs `Divergence` records and never enforces. Both
engines are fed from the identical catalog snapshot, so any disagreement is a genuine model gap.

## 7. Semantic approximations the model had to make

These are the spots where the current authz semantics are ambiguous or implicit, and how the model
handled them. All are recorded so review can accept or challenge them.

1. **Scope is non-deciding (deliberate).** The current oracle ignores `Scope` entirely, so a faithful
   Phase-0 model must too. The model *carries* scope in the policy column and evaluates it via the
   registered `scopeMatch`, but `scopeMatch` returns true whenever the request pins no scope — and
   the gate always calls with `scope=""`. Net: scope never changes a Phase-0 decision. The hook is in
   place for a later phase to turn scope on (which will *intentionally* diverge from today's
   scope-blind behaviour — that is a semantic upgrade, not a Phase-0 regression).
2. **3-segment slugs: do NOT use the proposal's taxonomy-aware `splitSlug`.** The plan (§4.7.2)
   proposes folding action qualifiers into a compound action (`lease:payment:clear` → action
   `payment:clear`). That would make Casbin see `act="payment:clear"` while the live oracle sees
   `act="payment"` — an immediate divergence. Phase 0 instead mirrors `AfterFind` exactly: action =
   segment 1, segment 3 dropped unless it is a known scope qualifier (`own|region|office|assigned`),
   in which case it is lifted only into the (non-deciding) scope column. **If the team later
   normalises the slugs**, the taxonomy-aware split becomes safe; until then it is a divergence
   source and is avoided.
3. **Tenant-policy overrides are out of scope.** `TenantPolicyOverride` (allow/deny) is not part of
   the role/permission catalog and is not modelled in Phase 0. The `eft` column reserves room for it.
4. **Platform-admin is modelled as allow-all cross-tenant.** The live check also requires the user be
   in the system tenant; at the role level the superuser slugs are system roles, so the synthetic
   `*,*,*` policy reproduces the effective decision. The identity check itself stays slug-based per
   `feedback_slug_vs_permission_authz.md` and is not migrated.

## 8. Parity test plan

`internal/shared/authz/casbin_phase0_parity_test.go`, table-driven, no DB:

- **Catalog:** all 15 seeded roles from `configs/roles/*.yaml` (unioned across the 3 plan tiers).
- **Matrix:** 22 representative `(resource, action)` checks — exact-grant hits, `*:*` wildcard
  coverage targets, system-only permissions agency roles must NOT hold (`tenants:manage`,
  `system:configure`, `cross_tenant_access:manage`), and a guaranteed-deny control
  (`nonexistent:frobnicate`).
- **Assertions:**
  - `TestCasbinPhase0Parity` — every (role × check) in the role's own tenant; Casbin must equal
    current. Also asserts a healthy allow/deny mix so the gate can't pass by trivially denying
    everything.
  - `TestCasbinPhase0_TenantIsolation` — every tenant-scoped role acting in a **foreign** tenant;
    both engines must agree (and deny).
  - `TestCasbinPhase0_Superuser` — `platform_admin` / `system_admin` allowed everything in every
    domain by both engines.

## 9. Results — the go/no-go evidence

Run: `go test ./internal/shared/authz/...`

| Matrix | Roles × checks | Checks | Matched | Match rate | Divergences |
|---|---|---|---|---|---|
| Same-tenant | 15 × 22 | 330 | 330 | **100.00%** | 0 |
| Cross-tenant isolation | 15 × 22 | 330 | 330 | **100.00%** | 0 |
| Superuser (2 slugs × 3 domains × 22) | — | 132 | 132 | **100.00%** | 0 |
| **Total** | | **792** | **792** | **100.00%** | **0** |

Non-degeneracy: the same-tenant matrix produced **119 allow / 211 deny** decisions — the gate
exercises both paths, so 100% parity is meaningful, not an all-deny artifact.

**Go/no-go: GO.** For the seeded roles, the Casbin model reproduces the current authorization
decisions exactly, including cross-tenant isolation and platform-admin. The two approximations that
matter (scope non-deciding; `AfterFind`-faithful slug split) are documented and are the direct cause
of the clean match — the model was built to today's semantics, not the proposal's aspirational ones.

## 10. What Phase 0 explicitly did NOT do

- No middleware / handler enforcement changes (shadow only).
- No `gorm-adapter`, no `casbin_rule` table, no schema migration (per plan §4.5).
- No new SECURITY DEFINER bulk loaders — the DB path reuses the shipped `app.list_role_permissions`.
- No hot-reload / NATS watcher (plan §5) — that is Phase 1+.

## 11. Recommended next steps (Phase 1)

1. Wire `RepoCatalogLoader` behind a shadow flag in the real request path and log divergences on live
   traffic (not just seeded roles) to catch data the seed templates don't cover.
2. Decide the slug-normalisation question (approximation #2) before turning scope on.
3. Introduce the `authz.Service` shim (`CanAccessResource` → `Enforce`) gate-by-gate, still
   non-enforcing, comparing against the current oracle per request.

---

## 12. Phase 1 — Live shadow (log-only) — DONE

**Status:** IMPLEMENTED, non-enforcing. Step 1 of §11 is done: the Casbin decision is now computed on
**live** authorization checks and any disagreement with the enforced decision is logged + counted.
Casbin never affects the response.

### 12.1 Where the shadow hooks in (and how the import cycle is avoided)

The request-time authorization entrypoint is `AuthMiddleware.RequirePermission`
(`internal/modules/auth/interfaces/http/middleware/auth_middleware.go`). It calls
`AuthorizationService.CanAccessResource(...)` and that boolean is the **enforced** decision. Right
after it is computed (and before the allow/deny branch), the middleware calls:

```go
authz.ObserveGlobal(hasPermission, rolesFromContext(c), resource, action, "", tenantIDFromContext(c))
```

- **Roles** come from the gin context (`c.Get("roles")`, the JWT role slugs set by `RequireAuth`);
  **tenant** from `c.Get("tenant_id")`. Both via small helpers in the middleware file.
- **Import cycle avoided:** `internal/shared/authz` imports `authsvc`
  (`auth/application/services`), so the hook could NOT live inside `authsvc`. It lives one layer
  **above** authsvc — in the presentation middleware, which is free to import both `authsvc` and
  `authz`. `authz` does not import the middleware package, so there is no cycle. Verified by
  `go build ./cmd/api/...` (green).
- The observation feeds a **process-global** observer (`authz.SetGlobalShadow` / `ObserveGlobal`), so
  no dependency has to be threaded through the many `NewAuthMiddleware(...)` call sites. `ObserveGlobal`
  is a cheap no-op until a shadow is installed and enabled.

### 12.2 Enforcer caching strategy

- The Casbin enforcer is built **once** at startup from the **live** catalog via `RepoCatalogLoader`
  (`app.list_role_permissions`, hierarchy flattened in SQL) and cached in process
  (`internal/shared/authz/shadow.go`, `Shadow.enforcer`, guarded by a `sync.RWMutex`).
- Per-request work is just `enforcer.Enforce(role, dom, obj, act, scope)` OR-ed over the user's roles
  — no DB hit on the hot path.
- **Refresh / invalidation:** `Shadow.Load(policies)` builds a *fresh* enforcer and swaps it in under
  the write lock, so the cache can be rebuilt without a restart. A NATS-driven watcher to call this on
  `role_permissions` changes is deferred to a later phase (plan §5); today the snapshot is refreshed on
  process restart. Because roles/permissions change rarely, a startup snapshot is acceptable for a
  log-only phase.
- **Concurrency:** a **single worker goroutine** performs every `Enforce`, so the cached enforcer is
  never called concurrently (Casbin's default enforcer is not guaranteed goroutine-safe for concurrent
  Enforce). `Load` only ever mutates a newly built enforcer before the swap. `go test -race` is clean.

### 12.3 Graceful degradation

`authz.StartShadow(roleRepo, logger)` (called from `AuthModule.Startup`) returns immediately and does
the (potentially many) per-role catalog reads on a **background goroutine**, so startup is never
blocked. If loading roles, loading the catalog, or building the enforcer fails, it **logs once and
leaves the shadow uninstalled** — `ObserveGlobal` then stays a no-op. Nothing about the shadow can
block startup or fail a request.

### 12.4 The flag

- Env var **`AUTHZ_CASBIN_SHADOW_ENABLED`**, read by `authz.ShadowEnabledFromEnv()`.
- **Defaults ON** (parity with the "new flags default on, off-able in prod" convention). Set it to a
  falsey value (`false`/`0`/`off`/`no`/`disabled`) to skip building the shadow entirely — the runtime
  kill switch if it proves noisy or costly.
- Latency safety independent of the flag: `Observe` enqueues onto a **bounded** channel
  (`shadowBufferSize`) and **drops** (counted) when full — it never blocks the request. All Enforce +
  compare + log happens on the worker, off the request path.

### 12.5 Divergence log + metrics (how to read them)

On a divergence (`casbin != current`) the worker emits a structured `Warn`:

> `authz shadow divergence: Casbin decision differs from enforced decision`
> fields: `roles`, `resource`, `action`, `scope`, `tenant`, `current`, `casbin`.

Prometheus counters (namespace `maagi`, subsystem `authz_shadow`):

| Metric | Type | Meaning |
|---|---|---|
| `maagi_authz_shadow_checks_total` | counter | Every check the shadow evaluated. |
| `maagi_authz_shadow_divergences_total{current,casbin}` | counter vec | Checks where Casbin ≠ enforced, labelled by both decisions (`current="false",casbin="true"` = would-allow / false-deny risk; `current="true",casbin="false"` = would-deny / false-allow risk). |
| `maagi_authz_shadow_enforce_errors_total` | counter | Swallowed Casbin errors (never enforced). |
| `maagi_authz_shadow_dropped_total` | counter | Observations dropped due to a full queue (load-shedding). |

Divergence **rate** = `rate(maagi_authz_shadow_divergences_total[5m]) / rate(maagi_authz_shadow_checks_total[5m])`.
A rate at/near 0 on live traffic is the Phase-1 go signal for wiring the enforcing shim (§11 step 3).

### 12.6 Files

| File | Role |
|---|---|
| `internal/shared/authz/shadow.go` | `Shadow` observer: cached enforcer, async worker, metrics, `StartShadow`, global install. |
| `internal/shared/authz/shadow_config.go` | `ShadowEnabledFromEnv` flag. |
| `internal/shared/authz/shadow_test.go` | Unit tests: parity → no divergence; injected false-deny + false-allow → logged & counted; async path; disabled/global no-ops. `-race` clean. |
| `internal/modules/auth/interfaces/http/middleware/auth_middleware.go` | `ObserveGlobal` hook + context extractors. |
| `cmd/api/bootstrap/modules/auth.go` | Flag-gated `StartShadow` wiring. |

### 12.7 What Phase 1 still does NOT do

- No enforcement change — the current decision governs 100% of the time.
- No NATS hot-reload watcher — snapshot refresh is per-restart (plan §5, later phase).
- No `authz.Service` `CanAccessResource → Enforce` shim yet (§11 step 3).
- Scope stays non-deciding (Phase-0 approximation #1 unchanged).
