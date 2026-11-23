# Authz Engine Transition — Hand-rolled RBAC → Casbin

**Date:** 2026-05-12 (last refreshed 2026-09-03)
**Status:** ADOPTED and IMPLEMENTED (reconciled 2026-09-24). Casbin is the chosen engine and Phases 0–2 have shipped: offline parity gate (`casbin-phase0-progress.md`), live shadow, enforced-path reconciliation (`casbin-authz-path-reconciliation.md`), and the enforcement shim (`casbin-phase2-enforcement.md`). Enforcement is **live in dev and staging**, and **configured-but-not-yet-deployed in prod**: dev via `.env.local` `AUTHZ_CASBIN_ENFORCE_ENABLED=true`; **staging** via the GHA variable, confirmed live in `/opt/maagi/.env` (`AUTHZ_CASBIN_ENFORCE_ENABLED=true`); **prod** has the GHA variable set but the enforcing value has not shipped yet (applies on the next prod deploy — `deploy-production-hetzner.yml:770`). The `false` in `configs/deployment/env.template`/`.env.example` is only the unset-fallback default; the live value is the GHA variable. Shadow defaults on everywhere. This document is retained as the **design of record**; the "should we adopt / engine choice still open" framing in §1 below is **historical** — the adopt decision is made and the code is in `internal/shared/authz/` wired at `auth_middleware.go:142` + `cmd/api/bootstrap/modules/auth.go:228-246`. The remaining work is **Phase 3**: retire the legacy `CanAccessResource` fallback so Casbin is the *sole* authority (see the reconciliation note at the end of §1).
**Severity:** N/A (architectural)
**Related issues:**
- Bug #461 — `docs/proposals/bug-fixes/bug-461-agency-admin-permission-check.md` ("Strategic pivot — defer Tier 1 cleanup pending RBAC/ABAC evaluation")
- Memory note: `project_authz_engine_evaluation.md` (decision deferred pending this evaluation)
- Memory note: `feedback_slug_vs_permission_authz.md` (identity vs capability — what stays slug-based)

## Revision History

| Date | Change |
|------|--------|
| 2026-05-12 | Initial draft. Casbin-specific transition plan derived from Bug #461 strategic pivot. Phased rollout, shim adapter, NATS-driven hot reload, in-process deployment. |
| 2026-05-12 | **Architecture review revisions.** (1) Replaced `casbin_rule` parallel store with a **custom Casbin adapter** that reads directly from `user_management.{roles, role_permissions, permissions, user_roles}` — single source of truth, no sync migration, no `authz` schema. (2) Dropped `gorm-adapter` dependency (incompatible with planned GORM exit); custom adapter is ORM-agnostic via a `PolicyAdapter` interface. (3) Moved `pkg/authz` → `internal/shared/authz/` to match codebase convention (no `pkg/` directory exists in MAAGI). (4) Expanded tenant-isolation section: domain matcher, RLS interaction with `app.find_permission_by_slug`, platform-admin synthetic `*` domain, worked cross-tenant denial example. (5) Added section on generic role templates fan-out per tenant + per-tenant customisation flow + reset-to-template flow, building on `RoleTemplateService.ProvisionRoles`. (6) Routed the management API through the existing `proto/user/v1/role_service.proto` gRPC contract (extending `RoleManagementService`) with REST handlers generated from the same contract — no new endpoint family. |
| 2026-05-12 | **Architecture review refinements (round 2).** (1) Added §4.7 *Data model & adapter — ERD*: Mermaid `erDiagram` of the four `user_management` tables the adapter reads + the `tenant.organizations` reference, a `flowchart LR` showing `Postgres → CustomAdapter → Casbin Enforcer → CanAccessResource`, the actual SQL the adapter runs (one query for `p` policies, one for `g` groupings), worked KCRA `agency_admin` example, and explicit confirmation that the existing slug parser (`internal/modules/user/domain/role.go:293-302`) shape is mirrored in the adapter (no schema change). (2) Added §10.1 *Code footprint — removed vs added*: file-by-file LOC accounting grounded in `wc -l` against the actual files (`unified_authorization.go` 385, `authorization_service.go` 312, `auth_middleware.go` 493, `role_template_service.go` 339). Net is modestly positive (~+665 LOC of MAAGI-owned production code initially, trending to ~+200-400 after Phase 3 deletes transitional scaffolding). (3) Dropped the non-existent `/api/v1/admin/...` URL prefix from §5.3 and Appendix A — MAAGI's role-management routes are mounted under `/api/v1/roles`, `/api/v1/role-assignments`, `/api/v1/users/:user_id/permissions` (per `internal/modules/user/interfaces/http/routes/role_routes.go` and the bootstrap at `cmd/api/bootstrap/modules/user.go:343-360`). All six rows in §5.3's path table updated; one-line alignment note added. |
| 2026-05-12 | Appendix C added — concrete tenant-owner walkthrough (KCRA `agency_owner` `king@kcra.com`, real role / user / permission rows from dev DB). Traces today's call path through `RequirePermission` → `UnifiedAuthorizationService.Authorize` → `evaluateCachedPermissions` and tomorrow's path through the Casbin shim, with materialised `p` and `g` lines, side-by-side decision table for five representative checks, and a per-user zero-downtime cutover narrative. (Slotted as Appendix C because Appendix B *Things this proposal explicitly does not do* already occupies B; rest of doc unchanged.) |
| 2026-09-03 | **Code-verification refresh against `main` + decision-ready pass.** Re-validated every file/line/LOC citation (all four headline LOC counts still exact: `unified_authorization.go` 385, `authorization_service.go` 312, `auth_middleware.go` 493, `role_template_service.go` 339; symbol lines confirmed). Corrected five drifts the codebase moved under: (1) **Bug #461 Step B shipped** — `app.find_permission_by_slug` (migration `20260512000001`) and the recursive per-role loader `app.list_role_permissions` (migration `20260512000004`) both landed in commit `421b99bd`; the SECURITY DEFINER catalog-read pattern is now production-proven, so the three proposed bulk loaders are the only *new* DB objects and can mirror the shipped recursive function. (2) **`user_management.user_roles` has no `tenant_id` column** (confirmed by `20251217000010` + `20260318000002`); the `g`-line domain must derive from `roles.tenant_id`, not a binding column — fixed the §4.7.2 Query 2, the §4.7.1 ERD, and the §4.7.4 checklist (Appendix C.1.1 already flagged this; the main body now agrees). (3) **Role hierarchy is live, not deferred** — `roles.parent_role_id` exists (migration `20250910000001`), the domain model carries `ParentRoleID/ParentRole/ChildRoles`, and `app.list_role_permissions` already resolves it via `WITH RECURSIVE`; the adapter must flatten inherited grants (or emit `g2`) on day one — §3.1 and §4.7 updated. (4) **Slug taxonomy is messier than `resource:action[:scope]`** — 3-segment slugs in the seed YAML are sometimes scopes (`properties:read:own`) and sometimes action qualifiers (`lease:payment:clear`, `lease:payment:reverse`); the live `Permission.AfterFind` parser (`role.go:293-302`) reads **only** segments 1-2 and takes scope from the dedicated `Scope` column — so `splitSlug` must NOT blindly treat segment 3 as scope; recorded as an adapter risk + open question. (5) **`role_routes.go` (`SetupRoleRoutes`/`SetupRoleManagementRoutes`) is dead code** (zero callers); the live role-management mount is `cmd/api/bootstrap/modules/user.go:343-360` — §5.3 and Appendix A re-pointed. Also folded in the fresh motivating evidence: `Permission.Resource`/`Action` are `gorm:"-"` (computed-not-stored) and arrive **empty over the wire**, which just caused a real frontend permission-map bug — concrete proof the model's implicitness leaks into production. Sharpened §1 into an explicit decision-ready recommendation with a confidence call. |
| 2026-09-24 | **Reconciled with shipped implementation.** The proposal is no longer hypothetical: Casbin was adopted and Phases 0–2 shipped (`internal/shared/authz/`: `enforcer.go`, `policy.go`, `yaml_loader.go`, `shadow.go`, `comparator.go`, `shadow_config.go`), wired into `AuthMiddleware.RequirePermission` via `authz.ObserveGlobal` (shadow) + `authz.DecideGlobal` (enforce). Runtime policies are loaded **from the live DB** — `RepoCatalogLoader` (`repo_loader.go`) reads `user_management.*` through the SECURITY DEFINER `app.list_role_permissions` (hierarchy already flattened), *not* a `casbin_rule` table — so the single-source-of-truth design held. `YAMLCatalogLoader` (`configs/roles/*.yaml`) is used **only** by the Phase-0 offline parity gate, never on the enforced request path. (Corrected 2026-09-24: an earlier revision of this row wrongly stated the runtime loads from YAML.) The `CatalogLoader` seam stands in for the doc's custom `persist.Adapter`; NATS hot-reload (`authz.policy.changed`) is **not yet built** — the enforcer is built once at startup (`StartShadow`), so post-startup role changes need a restart until hot-reload lands (Phase-3 precondition). Flags: `AUTHZ_CASBIN_SHADOW_ENABLED` (default on), `AUTHZ_CASBIN_ENFORCE_ENABLED` (default off; **on in `.env.local`/dev**). Status changed DECISION-READY → ADOPTED/IMPLEMENTED; added the §1 "sole-authz" reconciliation note. |

---

## 1. Executive summary

> **Reconciliation note (2026-09-24) — read this first; the summary below is the original pre-adoption argument.**
> Casbin is adopted and enforcing in dev. In the request path (`auth_middleware.go:142`), `RequirePermission` computes the legacy `CanAccessResource` decision, feeds the Casbin shadow (`ObserveGlobal`), then — when `AUTHZ_CASBIN_ENFORCE_ENABLED` is on and the enforcer is loaded — `DecideGlobal` becomes **authoritative** (`casbin-phase2-enforcement.md`). It is **not yet the sole authority**: on any Casbin non-decision (flag off, enforcer unbuilt, enforce error) the shim falls back to legacy `CanAccessResource` and never fails closed on its own uncertainty.
>
> **To make Casbin the ONLY approved authz (Phase 3).** Enforcement is ON in dev + staging; prod is configured (GHA variable set) but not yet deployed. Once prod ships and soaks clean, the flip is effectively done — what remains is removing the *fallback*:
> 0. **Deploy prod** — ship the enforcing value to prod and confirm the shadow shows sustained 0-divergence there.
> 1. **Remove the legacy fallback** — make the shim fail **closed** (deny) on a Casbin non-decision instead of deferring to `CanAccessResource`, and require the enforcer to be built at startup (fatal if not) so "enforcer not loaded" can't silently re-enable the legacy path.
> 2. **Retire the legacy RBAC services** — delete/retire `UnifiedAuthorizationService` + `AuthorizationService.CanAccessResource` once nothing calls them; `RequirePermission` calls `DecideGlobal` directly.
> 3. **Close the algorithmic deltas** Casbin doesn't yet own — tenant-policy allow/deny **overrides** and **scope** (`:own`/`:region`/…). Platform-admin and tenant-domain isolation are already covered by the enforcer (see §3 / phase docs).
> 4. **Guardrail** — keep the parity/path-reconciliation tests green; add a test asserting the shim fails closed once the fallback is removed, and confirm the shadow shows sustained 0-divergence on real staging/prod traffic before deleting the legacy path.

MAAGI's hand-rolled RBAC layer (`UnifiedAuthorizationService`, `AuthorizationService`, `RequirePermission` middleware) is paying accidental-complexity cost. Bug #461's pre-flight audit surfaced compensating-change risk on every "simple" slug→permission migration: false-deny on Tier 1.1 (renters), false-allow on Tier 1.2 (system-admin paths over-covered by agency `*:*`), wildcards with ad-hoc semantics, and identity vs capability conflated in the same code paths. The problem is the model, not the migration.

**The model's implicitness is already causing production bugs.** Permissions are keyed by **slug** (`resource:action`, e.g. `financial:update`) in `user_management.permissions`. The `Permission.Resource` and `Permission.Action` fields are `gorm:"-"` — computed-not-stored (`internal/modules/user/domain/role.go:40-41`), populated only by a GORM `AfterFind` hook that splits the slug (`role.go:293-302`). Anything that reads those fields without running the hook — a gRPC/JSON hop, a projection that doesn't go through GORM — gets **empty strings**. This just bit us: the frontend permission map came up empty because it read `resource`/`action` off the wire instead of parsing the slug. The slug is the only reliable source of truth, and the fact that half the code believes otherwise is exactly the kind of implicit-model failure a declarative engine eliminates.

**Recommendation:** adopt **Casbin** (`github.com/casbin/casbin/v2`) as an in-process policy engine, gate-by-gate behind a thin `internal/shared/authz/` shim that preserves the existing `CanAccessResource(ctx, userID, resource, action)` signature. **No parallel storage table.** Plug a custom Casbin `Adapter` that reads policy lines directly from the existing `user_management.{roles, role_permissions, permissions, user_roles}` tables — `user_management` remains the single source of truth, and any operator change made through the existing role-management UI propagates to the engine on next reload. Hot-reload via a NATS-JetStream-backed custom watcher reusing the existing event infrastructure (no new sidecar). Identity checks (`IsPlatformAdmin`, `IsAgencyAdmin`, `data_access.go` per-persona allowlists) stay slug-based.

**Headline numbers:** ~6-8 person-weeks across 4 phases. Per-check overhead ≤ 0.3 ms in-process. Library footprint ~5 MB, no extra RAM/CPU sidecar (fits the 4 vCPU / 8 GB prod envelope). Blast radius bounded by shadow-mode logging and gate-by-gate cutover. Rollback = flip a feature flag.

### 1.1 Decision-ready recommendation

**Adopt Casbin — confidence: medium-high (≈75%).** The engine choice is still formally open (the Casbin/Cerbos/OPA/SpiceDB evaluation is deferred per `project_authz_engine_evaluation.md`), so this is not a fait accompli; it is the Casbin option, made concrete and de-risked enough to say yes to. What raises confidence since the original draft:

- **The single-source-of-truth adapter design is now cheaper and lower-risk than first estimated.** The SECURITY DEFINER catalog-read pattern the adapter depends on is no longer hypothetical — `app.find_permission_by_slug` and the recursive `app.list_role_permissions` shipped in commit `421b99bd` (Bug #461 follow-up) and are running in production. The three bulk loaders this proposal needs (§4.3) are direct siblings of code that already works. No parallel `casbin_rule` table, no data migration.
- **The 1:1 shim** (`CanAccessResource` → `Enforce`) means adoption is reversible at every gate via one config edit, and the shadow-mode metric is a real kill switch. If Casbin's model can't express a gate cleanly, that gate simply stays slug-based (the same posture Tier 2/3 sites already hold).
- **In-process is the only deployment model that fits the 4 vCPU / 8 GB envelope** without a new ops surface — the decisive discriminator vs Cerbos (sidecar), OPA (sidecar), and SpiceDB (service + datastore). See §2.

What holds confidence *below* high — the items that must be closed in review, not assumed away:

1. **Role hierarchy is live** (`roles.parent_role_id`, resolved recursively by `app.list_role_permissions`). The adapter must flatten inherited grants (or emit Casbin `g2`) from day one — this is not the "deferred" nicety the first draft assumed. Design is straightforward (mirror the recursive CTE) but it is real day-one work, not Phase 4.
2. **Slug taxonomy is not uniformly `resource:action[:scope]`.** Some 3-segment slugs are scopes (`properties:read:own`), others are action qualifiers (`lease:payment:clear`, `lease:payment:reverse`). `splitSlug` must be taxonomy-aware, and the live `AfterFind` parser (which reads only segments 1-2 and takes scope from the `Scope` column) is *not* a safe template to copy blindly. See §4.7.2 and Open Question in §12.
3. **Cerbos remains the credible runner-up** if the team later values policy-as-code-in-PRs over ops simplicity; the shim keeps that door open at one-phase cost, not a rewrite.

If review agrees on (1) and (2) as bounded, the recommendation is: **fund Phase 0 (one week, one shadow gate) as the committing decision.** Phase 0's shadow-disagreement metric is the go/no-go gate for everything after it.

---

## 2. Why Casbin (vs Cerbos / OPA / SpiceDB)

The strategic pivot in Bug #461 named four candidates. Re-evaluated specifically against MAAGI's constraints:

| Criterion | Casbin | Cerbos | OPA + Rego | SpiceDB |
|---|---|---|---|---|
| Deployment model | **In-process Go library** | Sidecar (preferred) or embedded library | Sidecar (preferred) or library (`opa-go`) | Separate service (gRPC) |
| Fits 4 vCPU / 8 GB envelope | ✅ ~5 MB lib, no sidecar | ⚠️ Sidecar ~150-300 MB | ⚠️ Sidecar ~50-150 MB | ❌ Service + datastore (SpiceDB needs Postgres or CRDB) |
| Multi-tenant ergonomics | ✅ Native "domain" concept (`g`, `g2` matchers) | ✅ Scopes built-in | ⚠️ DIY in Rego | ✅ First-class via relation tuples |
| Scope expressiveness (`:own`, `:region`, `:office`, `:assigned`) | ✅ String matcher functions, e.g. `keyMatch3`, `regexMatch`, custom | ✅ Conditions in YAML | ✅ Rego is a full DSL (overkill) | ⚠️ Requires modeling each scope as a relation |
| Wildcard semantics (`*:*`) | ✅ Explicit via `keyMatch` / `keyMatch2`; no surprise broadening if matcher includes domain | ✅ Wildcards in actions | ✅ Trivial in Rego | ⚠️ Different mental model (relations not actions) |
| Migration cost from current code | ✅ Lowest — drops in behind `CanAccessResource` shim; **no data migration** (custom adapter reads existing `role_permissions` rows live) | ⚠️ Need to author YAML policies from scratch | ❌ Need to author Rego policies from scratch | ❌ Need to model the entire authz graph as relationships first |
| Runtime extensibility (the user's explicit ask) | ✅ DB-backed adapter + `LoadPolicy()` watcher → live reload | ✅ Hot-reload from filesystem; for runtime UI-driven, need policy-store layer | ✅ Bundle API or DB-backed | ✅ Schema + relation writes are runtime |
| Policy authoring story | Ergonomic for engineers (CONF + CSV/DB rows); less narrative than YAML | ★ Cleanest YAML; great PR review | Rego is powerful but learning-curve heavy | Schema DSL; needs ReBAC mental model |
| Maturity / Go ecosystem | ★ Most popular Go authz lib; battle-tested in many Go services | Mature; younger community | Industry standard but not Go-first | Mature; Go gRPC client |
| Audit-trail friendliness | DB rows are auditable directly; engine emits decision logs | Built-in decision logs | Decision logs via plugin | Watch API on relations |

**Why Casbin wins for MAAGI:**

1. **In-process is non-negotiable.** Production runs on a 4 vCPU / 8 GB VPS; the sidecar budget after sizing existing services is ~1.5 GB / 1.5 vCPU. Cerbos PDP and OPA both eat into that and add an extra deployment unit to monitor. SpiceDB needs its own datastore. Casbin runs as a goroutine inside the existing API binary — zero new ops surface.
2. **The current shim API translates 1:1.** `CanAccessResource(ctx, userID, resource, action) (bool, error)` maps directly onto Casbin's `Enforce(sub, dom, obj, act)` — gate-by-gate replacement is a function-pointer swap, not a refactor.
3. **`role_permissions` IS the policy store.** Each row joining `roles(slug, tenant_id)` × `permissions(slug)` already encodes one Casbin `p` line; each `user_roles(user_id, role_id)` row encodes one `g` line. A custom adapter (~250 LOC, §4) reads them via the existing repositories on `LoadPolicy()`. **No sync, no parallel store, no semantic drift.** `gorm-adapter` would have shipped a parallel `casbin_rule` table — explicitly rejected because (a) it duplicates the source of truth, (b) it ties policy storage to GORM (incompatible with the planned move away from GORM), and (c) it adds an `authz` schema with no domain meaning.
4. **Wildcard semantics fixable in the model.** The `*:*` over-covering `system:admin` problem (Bug #461 Tier 1.2) is solved by including the tenant dimension in the matcher: `g(sub, role, dom) && keyMatch(p_obj, obj) && keyMatch(p_act, act) && p_dom == dom`. Cross-tenant operator paths use a synthetic `*` or `system` domain that agency `*:*` policies are not granted in.
5. **Policy authoring is in-DB through the existing UI.** Engineers read `model.conf` in PRs for the matcher; operators add new grants through the existing role-management UI which already writes `roles` / `role_permissions`. The adapter sees the changes on next reload — no new admin surface needed for the basic "grant a permission" flow.
6. **The dual model — global catalog + tenant overrides — already exists** in `internal/modules/auth/application/services/unified_authorization.go:84-97` (`TenantPolicyStore`, `TenantPolicyOverride`). The custom adapter respects this: global perms (`permissions.tenant_id IS NULL` per Bug #461 Step B) load for every tenant via `app.find_permission_by_slug`; tenant-scoped overrides load only for the matching tenant.

Cerbos is the credible runner-up. If, in 2-3 quarters, the team decides policy-as-code-in-PRs is more valuable than ops simplicity, the shim adapter we build in Phase 1 is engine-agnostic — swapping Cerbos in costs another phase, not a rewrite. SpiceDB stays on the radar for a future "MAAGI relationships are the natural model" rethink (lease → property → owner) — out of scope for this proposal.

---

## 3. Casbin model design for MAAGI

Casbin separates **model** (shape of the rules) from **policy** (actual rules). The model file below captures everything the current `UnifiedAuthorizationService.evaluateCachedPermissions` does (`internal/modules/auth/application/services/unified_authorization.go:289-321`), plus tenant scoping and the existing `:own / :region / :office / :assigned` axis.

### 3.1 Model file (`internal/shared/authz/casbin/model.conf`)

(Codebase convention is `internal/` for everything; no `pkg/` directory exists at the repo root. Authz is a cross-cutting concern used by every module's HTTP middleware, so it lives under `internal/shared/` alongside `internal/shared/infrastructure/` and `internal/shared/presentation/` rather than as a domain module under `internal/modules/`.)

```ini
[request_definition]
r = sub, dom, obj, act, scope

[policy_definition]
p = sub, dom, obj, act, scope, eft

[role_definition]
g  = _, _, _   # user → role within domain (tenant)
g2 = _, _      # role → role (hierarchy / inheritance)

[policy_effect]
e = some(where (p.eft == allow)) && !some(where (p.eft == deny))

[matchers]
m = g(r.sub, p.sub, r.dom) \
    && (p.dom == r.dom || p.dom == "*") \
    && keyMatch2(r.obj, p.obj) \
    && keyMatch2(r.act, p.act) \
    && scopeMatch(r.scope, p.scope, r.sub, r.obj)
```

Key choices:

- **`r.sub` is the user UUID, `p.sub` is a role slug.** `g(user, role, dom)` binds users to roles inside a tenant — this is the multi-tenant `g` form Casbin documents as "RBAC with domains".
- **`r.dom` is the tenant UUID.** Every check passes the user's resolved `tenant_id`. Policies tagged `dom == "*"` are platform-wide (only granted to platform-admin roles); the matcher accepts both forms.
- **`r.obj` / `r.act`** are the existing `resource` and `action` strings — `properties`, `read`, `expenses`, `*`, etc. `keyMatch2` (a built-in Casbin function) gives `*` wildcard semantics without hand-rolling glob logic.
- **`scope` is a separate column** instead of being smushed into `obj`. Today's permission slugs encode it as a third colon-segment (`properties:read:own`); Casbin will store it explicitly, which (a) makes querying clearer and (b) lets `scopeMatch` (a custom function we register) know how to compare `own` / `region` / `office` / `assigned` against the request context.
- **Effect supports `allow` + `deny` with deny precedence** — required to model the `TenantPolicyOverride.Effect` semantics that already exist in `unified_authorization.go:83-97`.
- **`g2` for role hierarchy is a day-one requirement, not a reserve.** Role hierarchy is already live in the data: `user_management.roles.parent_role_id` exists (migration `20250910000001_add_role_enhancements.sql:14`), the domain model carries `ParentRoleID` / `ParentRole` / `ChildRoles` (`role.go:24-26`), and the shipped loader `app.list_role_permissions` resolves the parent chain via `WITH RECURSIVE` (migration `20260512000004`). The adapter therefore has two valid options and must pick one before Phase 0:
  - **(A) Flatten inherited grants at load time** — the adapter calls the same recursive resolution the DB already does (or reuses `app.list_role_permissions` per role), emitting one `p` line per *effective* permission. Simplest; keeps the matcher unchanged; hierarchy is invisible to Casbin. **Recommended for Phase 0** because it mirrors production behaviour exactly.
  - **(B) Emit `g2` lines** (`g2, child_role_slug, parent_role_slug`) and let Casbin resolve inheritance. Cleaner conceptually and makes the hierarchy queryable via `ExplainDecision`, but changes the matcher and adds a resolution path Casbin must agree with the DB on. Defer to Phase 2 unless review wants it sooner.
  Either way, hierarchy cannot be treated as "not used on day one" — the current system inherits permissions today and the shadow-mode parity check would fail immediately if the adapter ignored `parent_role_id`.

### 3.2 The custom `scopeMatch` function

Registered on the enforcer at construction:

```go
func scopeMatch(reqScope, polScope, subject, object string) bool {
    // polScope == ""  → permission has no scope qualifier (platform/tenant-wide)
    // polScope == reqScope → exact match
    // polScope is the existing :own / :region / :office / :assigned axis
    if polScope == "" || polScope == "*" {
        return true
    }
    if reqScope == polScope {
        return true
    }
    // The actual ownership/assignment evaluation continues to live in the
    // Go callers (e.g., renter_handler.go:557-568 own-data filter); the
    // engine only confirms the policy *permits* an :own check. The handler
    // must then enforce the data filter.
    return false
}
```

The deliberate split: Casbin says "this user, in this tenant, may perform `properties:read:own`." The handler still has to constrain the SQL to `WHERE owner_id = $userID`. We are not migrating ownership filtering into the policy engine; that's a different proposal.

### 3.3 Wildcard translation

| Today (slug) | Casbin policy row |
|---|---|
| `*:*` granted to `agency_admin` in tenant T | `p, agency_admin, T, *, *, , allow` |
| `properties:read` granted to `property_agent` in T | `p, property_agent, T, properties, read, , allow` |
| `properties:*:region` granted to `agency_manager` in T | `p, agency_manager, T, properties, *, region, allow` |
| `lease:*:own` granted to `tenant` (renter) in T | `p, tenant, T, lease, *, own, allow` |
| `system:admin` granted to platform admin in system tenant | `p, platform_admin, *, system, admin, , allow` |

The Bug #461 Tier 1.2 over-cover problem (agency `*:*` accidentally granting `system:admin`) **dissolves** because the system-admin policy is in the synthetic `*` domain, and agency `*:*` policies are tagged with the agency's own tenant UUID. The matcher requires `p.dom == r.dom || p.dom == "*"` — so the agency wildcard does not cover the platform-domain check. This is the semantic correctness gap the home-rolled wildcard handler couldn't close cleanly.

### 3.4 What stays slug-based (per `feedback_slug_vs_permission_authz.md`)

These remain in Go code, untouched by Casbin:

- `UnifiedAuthorizationService.isPlatformAdminUser` (`internal/modules/auth/application/services/unified_authorization.go:325-347`) — identity check on system tenant + role slug membership. Casbin's `g` would technically express this, but the platform-admin question is a binary identity, not a per-resource decision; collapsing it into the matcher would obscure intent.
- `AuthorizationService.IsAgencyAdmin` (`internal/modules/auth/application/services/authorization_service.go:117-132`) and `AuthMiddleware.RequireAgencyAdmin` (`internal/modules/auth/interfaces/http/middleware/auth_middleware.go:186-230`).
- `internal/shared/presentation/middleware/data_access.go` per-persona route allowlists (`isSystemAdmin`, `isAgencyAdmin`, `isFinancialManager`, `isPropertyManager`, `isPropertyOwner`, `isTenant`, `isVendor`). Tier 3 in Bug #461. Explicitly out of scope per memory.

The shim contract: `IsPlatformAdmin(...)` and `IsAgencyAdmin(...)` retain their current signatures and continue calling the existing slug-based logic. Only `CanAccessResource(...)` flips to Casbin.

---

## 4. Storage strategy — custom adapter, single source of truth

**Recommendation: a custom Casbin `Adapter` that reads from `user_management.{roles, role_permissions, permissions, user_roles}`.** No new tables. No `authz` schema. No `gorm-adapter`. The existing role-management write path (UI → `RoleManagementService.CreateRole` / `AssignRole` → `roles` / `role_permissions`) is also the policy-write path; the adapter materialises Casbin policy lines from those tables on `LoadPolicy()`.

| Option | Verdict | Rationale |
|---|---|---|
| File adapter (`policy.csv`) | ❌ | Requires deploy to change; no per-tenant rows. |
| `gorm-adapter` → `authz.casbin_rule` | ❌ | Parallel store duplicates `role_permissions`; ties Casbin to GORM (incompatible with the planned GORM exit per Q2 of architecture review); two write paths to keep consistent. |
| Custom adapter reading `user_management.*` | ✅ **Recommended** | Single source of truth. ORM-agnostic via a `PolicyAdapter` interface (works with `database/sql`, `pgx`, `sqlx`, or current GORM). No data migration. The existing role-mgmt UI continues to work unchanged for grant/revoke. |

### 4.1 Why custom over `gorm-adapter` (closing two reviewer concerns at once)

The reviewer raised two related questions that share the same answer:

1. *"Why a new `casbin_rule` schema instead of reusing `user_management.role_permissions`?"* — `gorm-adapter` ships with its own table because it's designed to be drop-in for greenfield apps. MAAGI is not greenfield: `role_permissions` already encodes (role × permission) and `user_roles` already encodes (user × role × tenant). Bolting on `casbin_rule` creates two stores that must be kept in lockstep — exactly the kind of accidental complexity Bug #461 surfaced. Custom adapter is ~250 LOC and removes the duplication entirely.
2. *"We want to migrate off GORM long-term — is `gorm-adapter` viable?"* — No. `gorm-adapter` hard-depends on GORM. A custom adapter has no ORM dependency: it talks to a `PolicyAdapter` interface (defined in MAAGI's domain layer, §4.4) whose implementation can use `database/sql`, `pgx`, `sqlx`, or anything else the codebase standardises on. The Casbin-specific code knows nothing about how rows are fetched.

The custom-adapter LOC is small enough that "build, don't buy" is the cheaper option even ignoring (1) and (2). For comparison, `gorm-adapter/v3`'s `adapter.go` is ~700 LOC of CRUD-against-the-parallel-table; we replace all of that with ~250 LOC of read-only mapping against tables that already exist.

### 4.2 The custom adapter — design

Casbin's `persist.Adapter` interface has four methods we care about:

```go
type Adapter interface {
    LoadPolicy(model model.Model) error                    // bulk load on startup + on reload
    SavePolicy(model model.Model) error                    // not used (we write through repos, not Casbin)
    AddPolicy(sec, ptype string, rule []string) error      // no-op; writes go through RoleManagementService
    RemovePolicy(sec, ptype string, rule []string) error   // no-op
    RemoveFilteredPolicy(sec, ptype string, fieldIndex int, fieldValues ...string) error // no-op
}
```

We implement `LoadPolicy` against `user_management.*` and make the write methods no-ops because **the only sanctioned write path is through `RoleManagementService`** — Casbin never mutates state directly. After a write, the service publishes `authz.policy.changed` (§5), every instance calls `enforcer.LoadPolicy()`, and the adapter re-reads the tables.

```go
// internal/shared/authz/casbin/adapter.go (sketch)
package casbin

type maagiAdapter struct {
    pa PolicyAdapter // see §4.4
}

func (a *maagiAdapter) LoadPolicy(m model.Model) error {
    grants, err := a.pa.LoadAllGrants(context.Background())
    if err != nil { return err }
    for _, g := range grants {
        // p line: subject=role.slug, dom=tenant_id ('*' if NULL), obj/act/scope from permission.slug + scope column
        obj, act, scope := splitSlug(g.PermissionSlug, g.PermissionScope)
        dom := "*"
        if g.RoleTenantID != nil { dom = g.RoleTenantID.String() }
        persist.LoadPolicyArray(
            []string{g.RoleSlug, dom, obj, act, scope, "allow"}, m)
    }
    bindings, err := a.pa.LoadAllUserRoles(context.Background())
    if err != nil { return err }
    for _, b := range bindings {
        dom := "*"
        if b.RoleTenantID != nil { dom = b.RoleTenantID.String() }
        persist.LoadPolicyArray(
            // g line: g, user_id, role_slug, tenant_id
            []string{"g", b.UserID.String(), b.RoleSlug, dom}, m)
    }
    return nil
}

func (a *maagiAdapter) SavePolicy(m model.Model) error             { return nil } // intentional no-op
func (a *maagiAdapter) AddPolicy(...) error                        { return nil }
func (a *maagiAdapter) RemovePolicy(...) error                     { return nil }
func (a *maagiAdapter) RemoveFilteredPolicy(...) error             { return nil }
```

`splitSlug("financial:read", "tenant") → ("financial", "read", "")` — the existing slug schema is `resource:action[:scope]` plus the `scope` column added by migration `20250907070500_add_scope_to_permissions.sql`. The mapping is mechanical.

Wildcard rows (`users:*`) become `obj="users", act="*"`, matched by `keyMatch2` in §3.1. Global permissions (`permissions.tenant_id IS NULL`) load once with `dom="*"` and apply to all tenants via the matcher's `p.dom == "*"` branch.

### 4.3 Loading under RLS

`user_management.permissions` has FORCE RLS with policy `(tenant_id = app.current_tenant())`. **Bug #461 Step B has shipped** (commit `421b99bd`): `app.find_permission_by_slug` (migration `20260512000001`) is a SECURITY DEFINER catalog reader that bypasses RLS for a single slug, and `app.list_role_permissions(role_id)` (migration `20260512000004`) is its recursive sibling — it returns a role's *effective* permissions including those inherited via `parent_role_id`, walking the chain in SQL with `WITH RECURSIVE`, and is the function today's runtime load path uses (`RoleRepository.ListRolePermissionsBypassRLS`, `internal/shared/repositories/role_repository.go:31`). So the pattern the adapter depends on is production-proven, not speculative. The adapter uses the same family — the only *new* objects are three bulk loaders (below), each a direct sibling of the shipped functions:

- **Permissions catalog load** — `SELECT slug, scope, category, tenant_id FROM app.list_all_permissions()` (sibling of `find_permission_by_slug`, to be added in Phase 0; same SECURITY DEFINER pattern). Returns global + tenant rows in one shot.
- **`role_permissions` load** — joined query against `user_management.{roles, role_permissions}`. Both tables have RLS keyed on `tenant_id = app.current_tenant()` plus the `roles.tenant_id IS NULL` carve-out for system roles. The adapter runs as a privileged DB user (`maagi_app`) which holds tenant context `*` for the load (set via a new SECURITY DEFINER `app.list_all_role_grants()` function — same shape as Step B, returns all rows).
- **`user_roles` load** — same approach: `app.list_all_user_role_bindings()`.

The pattern is intentional symmetry with Bug #461 Step B: catalog/grant loads are read-only and bypass RLS through a vetted SECURITY DEFINER function; runtime decisions still happen against a snapshot held in process memory by the enforcer.

### 4.4 The `PolicyAdapter` interface — keeping Casbin and ORM choices independent

To address Q2 (long-term GORM exit), the adapter does not reference GORM at all. It depends on:

```go
// internal/shared/authz/policy_adapter.go
package authz

type RolePermissionGrant struct {
    RoleSlug         string
    RoleTenantID     *domain.ID  // nil = global/system role
    PermissionSlug   string      // e.g. "financial:read", "users:*"
    PermissionScope  string      // "tenant" | "own" | "all"
}

type UserRoleBinding struct {
    UserID       domain.ID
    RoleSlug     string
    RoleTenantID *domain.ID
}

// PolicyAdapter is implemented by the user_management module's repositories.
// One implementation today (GORM-backed). Swap freely if/when MAAGI moves
// to sqlx/pgx — the Casbin code does not change.
type PolicyAdapter interface {
    LoadAllGrants(ctx context.Context) ([]RolePermissionGrant, error)
    LoadAllUserRoles(ctx context.Context) ([]UserRoleBinding, error)
}
```

The Casbin-facing `maagiAdapter` (§4.2) takes a `PolicyAdapter` in its constructor. Today the implementation lives in `internal/modules/user/infrastructure/repositories/policy_adapter_gorm.go`; tomorrow it can be `policy_adapter_pgx.go`. **Casbin's coupling to MAAGI is one Go interface, not a database driver.**

### 4.5 What gets removed vs the original draft

- ❌ No new `authz` PostgreSQL schema.
- ❌ No `casbin_rule` table.
- ❌ No `2026MMDDHHMMSS_create_casbin_schema.sql` migration.
- ❌ No `2026MMDDHHMMSS_seed_casbin_from_role_permissions.sql` sync migration.
- ❌ No `gorm-adapter/v3` dependency in `go.mod`.
- ❌ No "both stores live during Phases 0-2" coordination problem — there's only one store.
- ✅ Three new SECURITY DEFINER bulk-loader helpers: `app.list_all_permissions()`, `app.list_all_role_grants()`, `app.list_all_user_role_bindings()`. Same pattern as the **already-shipped** `app.find_permission_by_slug` and `app.list_role_permissions` (Bug #461 Step B, commit `421b99bd`); `list_all_role_grants` in particular can lift the recursive parent-chain CTE straight out of `list_role_permissions`.

The migration story collapses to: ship the helpers + the adapter. Day one, the adapter reads what's already in production.

### 4.6 Tenant isolation — depth

Q3 from architecture review. Multi-tenancy is the load-bearing security property; this section spells out exactly how Casbin enforces it and how it composes with Postgres RLS and the platform-admin pre-check.

#### 4.6.1 Casbin "domain" = MAAGI tenant

Casbin's RBAC-with-domains model uses a per-grant `domain` parameter. We bind `domain ≡ tenant_id`. The model from §3.1:

- `g(user_id, role_slug, tenant_id)` — user holds role *only inside this tenant*.
- `p(role_slug, tenant_id, resource, action, scope, allow)` — role grants permission *only inside this tenant*.
- Matcher: `g(r.sub, p.sub, r.dom) && (p.dom == r.dom || p.dom == "*") && keyMatch2(r.obj, p.obj) && keyMatch2(r.act, p.act) && scopeMatch(r.scope, p.scope, r.sub, r.obj)`

Every `Enforce(...)` call passes the request's `tenant_id` as `r.dom`. The matcher's first clause requires the user to hold the matched role *in that tenant* (`g(...,r.dom)`), and the second requires the policy to apply to that tenant or to be platform-wide (`p.dom == "*"`). Both must hold.

#### 4.6.2 What blocks cross-tenant leakage — worked example

Setup: `agency_admin@KCRA` has `agency_admin` role granted in tenant `KCRA-id`, with `expenses:read` permission on that role. AGIRE Group DEMO is a different tenant (`AGIRE-id`).

User attempts `GET /api/v1/tenants/AGIRE-id/expenses`. The HTTP handler resolves `r.dom = AGIRE-id` from the path. The middleware calls `enforcer.Enforce("agency_admin@KCRA-user-id", "AGIRE-id", "expenses", "read", "")`.

Casbin walks the matcher:
1. `g("agency_admin@KCRA-user-id", "agency_admin", "AGIRE-id")` — does this `g` row exist? **No.** The user's `g` rows are `("...", "agency_admin", "KCRA-id")`. The third positional argument doesn't match.
2. Matcher returns `false` for every candidate `p` row. Decision: **deny**.

There is no path to allow because the user's role binding is scoped to the wrong domain. The agency wildcard `agency_admin → *:*` in tenant KCRA does not help — its `p.dom` is `KCRA-id`, not `AGIRE-id` or `*`.

This is the fix for the Bug #461 Tier 1.2 over-cover problem: the legacy slug check considered only `(role, resource, action)` and ignored which tenant the role was granted in.

#### 4.6.3 Platform admins — synthetic `*` domain + pre-check (recommended)

Two viable patterns:

| Option | Mechanism | Trade-offs |
|---|---|---|
| Synthetic `*` domain only | Platform-admin role grants stored with `tenant_id = NULL` → loaded with `dom = "*"`. Matcher's `p.dom == "*"` clause covers any request domain. | Pure Casbin. But every request burns the matcher even though we know the answer up front for ~3 platform-admin users. |
| **Pre-check bypass + `*` domain (recommended)** | `authz.Service.CanAccessResource` first asks `IsPlatformAdmin(ctx, userID)` (O(1) cached check, already exists in `unified_authorization.go:325-347`); returns `true` immediately if so. Otherwise falls through to the Casbin enforcer. The synthetic `*` domain remains as defence-in-depth for any direct `enforcer.Enforce` callers. | Cheaper hot path. Keeps platform-admin identity logic in one place (per the slug-vs-permission separation, §3.4). Casbin matcher still correct on its own. |

We recommend the pre-check pattern. The platform-admin question is a binary identity check (user's roles include a system-tenant role with `category=system`); collapsing it into the matcher would obscure intent and force every check to evaluate matchers we know will be no-ops. The synthetic `*` domain remains in the model so direct enforcer use (e.g., diagnostic tools, the `ListEffectivePolicy` RPC in Q6) still produces correct answers without the wrapper.

#### 4.6.4 RLS interaction — naturally compatible

`user_management.permissions` has FORCE RLS with policy `(tenant_id = app.current_tenant())`. The custom adapter loads the catalog through `app.list_all_permissions()` (SECURITY DEFINER, §4.3), which **bypasses RLS for the read** — the same trick Bug #461 Step B uses for `app.find_permission_by_slug`. Why this is safe:

- RLS protects against *runtime* tenant context leaking the wrong rows to the wrong request. The adapter load is an *infrastructure* operation (build the in-memory enforcer) that legitimately needs to see all permissions to answer "may tenant X's `agency_admin` do `expenses:read`?".
- The SECURITY DEFINER function is owned by `maagi_user` (BYPASSRLS) and has its execute grant restricted to `app_user`/`maagi_app` — same posture as `app.find_permission_by_slug`. No new attack surface.
- After load, all decisions happen in process against the snapshot. The matcher (§4.6.1) is what enforces the per-tenant boundary, not RLS.

In effect: RLS guards the *runtime* query path; the matcher guards the *decision* path. They protect different things and don't collide.

#### 4.6.5 Per-tenant load vs global load

We deliberately load the global snapshot (all tenants) rather than lazy-loading per-tenant slices, because:

- ~80 tenants × ~15 roles × ~30 perms ≈ 36k policy rows × ~150 bytes ≈ 5 MB in process. Fits comfortably in the 8 GB envelope.
- Lazy-loading would require invalidating + reloading individual tenants on every grant — which couples the watcher to per-tenant state and breaks the simple "publish, every instance reloads" model in §5.
- Cross-tenant decisions (platform-admin paths) require seeing all tenants anyway.

If MAAGI scales to ~1000+ tenants and the snapshot grows past ~50 MB, we can add a `LoadFilteredPolicy(domain=tenant_id)` adapter method (Casbin supports it natively) — but that's a Phase 4+ optimisation, not a day-one need.

### 4.7 Data model & adapter — ERD

Q1 from architecture review (round 2) wraps three sub-questions: *what does the data model look like?*, *how are slugs handled?*, and *will Casbin work directly from the existing tables?* The short answer: **yes, with the custom adapter doing the materialisation; no schema change.** Long answer below.

#### 4.7.1 The ERD

The adapter reads four `user_management` tables (plus `tenant.organizations` for the FK target on `roles.tenant_id` / `permissions.tenant_id`). It writes none of them — all writes go through the existing `RoleManagementService` (extended in §5.3). `roles` and `permissions` carry a nullable `tenant_id`: NULL means "global / system-wide", non-NULL means "scoped to that tenant".

```mermaid
erDiagram
    organizations ||--o{ roles               : "owns (nullable, NULL = global)"
    organizations ||--o{ permissions         : "owns (nullable, NULL = global)"
    organizations ||--o{ user_roles          : "scopes binding"
    roles         ||--o{ role_permissions    : "grants"
    permissions   ||--o{ role_permissions    : "is granted by"
    roles         ||--o{ user_roles          : "is assigned to"

    organizations {
        uuid    id PK
        string  name
        string  slug
    }
    roles {
        uuid    id PK
        uuid    tenant_id FK "NULL = system role"
        uuid    parent_role_id FK "NULL = root, hierarchy resolved recursively"
        string  slug         "e.g. agency_admin"
        string  name
        string  category     "system|agency|external|service"
        string  ui_profile
        int     organization_level
    }
    permissions {
        uuid    id PK
        uuid    tenant_id FK "NULL = global catalog"
        string  slug         "resource:action[:qualifier]"
        string  scope        "tenant|own|all (separate column, authoritative)"
        string  category
    }
    role_permissions {
        uuid    id PK
        uuid    role_id FK
        uuid    permission_id FK
    }
    user_roles {
        uuid    id PK
        uuid    user_id
        uuid    role_id FK
    }
```

**Two schema facts the adapter must respect (verified against `main`, 2026-09-03):**

- **`user_management.user_roles` has NO `tenant_id` column.** Confirmed by migration comments (`20251217000010_fix_cache_invalidation_trigger.sql:4,17` — "the user_roles table doesn't have tenant_id column, so we need to get it from the users table"; and `20260318000002_rls_wave2_rental_messaging.sql:14` lists `user_roles` among junction tables with no `tenant_id`). The `g`-line domain therefore comes from the **role's** `tenant_id` (`roles.tenant_id`), reached by joining `roles` in the `g` query — not from a binding column. For the current one-tenant-per-role model this is exact; a future many-tenant binding would need the column added first. (Appendix C.1.1 documents the live shape.)
- **`roles.parent_role_id` is live** (migration `20250910000001`). The adapter must resolve inherited grants — see §3.1's flatten-vs-`g2` choice. The `role_permissions` join alone under-counts a child role's effective permissions.

**Read by the adapter at load time:** all four tables (`roles`, `permissions`, `role_permissions`, `user_roles`), through three SECURITY DEFINER helpers (`app.list_all_permissions()`, `app.list_all_role_grants()`, `app.list_all_user_role_bindings()` per §4.3). `tenant.organizations` is *referenced via FK* but not read by the adapter — the adapter only needs IDs, not org metadata.

**Written by the management RPCs (§5.3):** `roles` (CreateRole/UpdateRole/DeleteRole), `role_permissions` (GrantPermission/RevokePermission), `user_roles` (AssignRole/RevokeRole). The adapter never writes — its `SavePolicy` / `AddPolicy` / `RemovePolicy` are intentional no-ops (§4.2).

**No new tables.** The Mermaid diagram is the same set of tables that already exists in the `user_management` schema today; the adapter just gives them a Casbin-shaped reading.

Casbin's enforcer is not a database object — it lives in process memory. To show how the in-process pieces fit together:

```mermaid
flowchart LR
    PG[(PostgreSQL<br/>user_management.*)]
    SDF["SECURITY DEFINER<br/>helpers<br/>(§4.3)"]
    PA["PolicyAdapter<br/>(internal/shared/authz/<br/>policy_adapter.go)"]
    CA["maagiAdapter<br/>(internal/shared/authz/<br/>casbin/adapter.go)"]
    EN["Casbin Enforcer<br/>+ model.conf<br/>+ scopeMatch"]
    SVC["authz.Service<br/>casbin_authz.go<br/>(shim)"]
    MW["RequirePermission<br/>middleware<br/>(auth_middleware.go:115)"]
    H["HTTP Handler"]

    PG --> SDF --> PA --> CA --> EN --> SVC --> MW --> H
    NATS["NATS JetStream<br/>authz.policy.changed"] -. "watcher triggers<br/>enforcer.LoadPolicy()" .-> EN
```

The leftmost half (PG → SDF → PA → CA) runs once on startup and on every reload. The rightmost half (EN → SVC → MW → H) runs on every request, in process, no DB hit.

#### 4.7.2 How slugs are handled — adapter materialisation

Casbin policy lines are slug-keyed: `p, <role_slug>, <tenant_id>, <resource>, <action>, <scope>, <effect>` and `g, <user_id>, <role_slug>, <tenant_id>`. The adapter's job is to turn the table rows into those lines. Two SQL queries — one per policy section.

**Query 1 — `p` policies (role × resource × action × scope × domain), wrapped behind `app.list_all_role_grants()`:**

```sql
SELECT
    r.slug              AS role_slug,
    r.tenant_id         AS role_tenant_id,    -- NULL => domain '*'
    p.slug              AS permission_slug,    -- "resource:action" or "resource:action:scope"
    p.scope             AS permission_scope    -- separate column added by 20250907070500
FROM   user_management.role_permissions rp
JOIN   user_management.roles       r ON r.id = rp.role_id
JOIN   user_management.permissions p ON p.id = rp.permission_id;
```

For each row the adapter calls a `splitSlug` helper. **Caution — do NOT blindly mirror the live `Permission.AfterFind` parser** (`internal/modules/user/domain/role.go:293-302`): that hook reads **only segments 1 and 2** (`Resource = parts[0]`, `Action = parts[1]`) and *ignores any third segment entirely* — scope always comes from the dedicated `Scope` column (`role.go:42`, `gorm:"default:'tenant'"`, authoritative). Copying `AfterFind` would therefore drop scope information the model needs.

The real wrinkle, verified in the seed YAML: the third colon segment is **not uniformly a scope**. Two distinct meanings coexist in `configs/roles/*.yaml`:

- **scope qualifiers** — `properties:read:own`, `financial:read:own`, `invoices:read:own`, `reports:generate:own`, `commissions:read:own` (segment 3 ∈ {`own`, `region`, `office`, `assigned`}).
- **action qualifiers** — `lease:payment:clear`, `lease:payment:reverse` (segment 3 is a *sub-action*, NOT a scope; the resource is `lease`, the action is a compound `payment:clear`).

A naive `splitSlug` that assigns `parts[2]` to `scope` would misclassify `clear`/`reverse` as scopes and break `scopeMatch`. The adapter must be taxonomy-aware:

```go
// scopeQualifiers is the closed set of segment-3 tokens that are SCOPES.
// Anything else in segment 3 is an action qualifier and stays with the action.
var scopeQualifiers = map[string]bool{"own": true, "region": true, "office": true, "assigned": true}

// splitSlug("financial:read",       "tenant") → ("financial", "read",          "tenant")  // scope from column
// splitSlug("properties:read:own",  "tenant") → ("properties","read",          "own")     // segment 3 is a scope
// splitSlug("lease:payment:clear",  "tenant") → ("lease",     "payment:clear", "tenant")  // segment 3 is an action qualifier
func splitSlug(permissionSlug, scopeColumn string) (resource, action, scope string) {
    parts := strings.SplitN(permissionSlug, ":", 3)
    resource = parts[0]
    if len(parts) >= 2 { action = parts[1] }
    if len(parts) == 3 {
        if scopeQualifiers[parts[2]] {
            scope = parts[2]                 // 3-segment slug carries a scope inline
        } else {
            action = action + ":" + parts[2] // 3-segment slug carries an action qualifier
            scope = scopeColumn
        }
    } else {
        scope = scopeColumn                  // 2-segment slug → dedicated `scope` column
    }
    return
}
```

The `Scope` column was added by `20250907070500_add_scope_to_permissions.sql`; it defaults to `tenant` and is the reliable source. Because `keyMatch2` also matches the compound action against a `*` policy action, an `agency_admin` `*:*` grant still covers `lease:payment:clear`. This taxonomy decision is an explicit review item (§12) — if the team would rather normalise the slugs first (drop 3-segment action qualifiers in favour of `lease:payment_clear`), that is a cheaper one-time data cleanup than teaching every consumer the taxonomy.

The adapter then emits one Casbin `p` line per row:

```
p, <role_slug>, <dom>, <resource>, <action>, <scope>, allow
```

where `<dom>` is `r.tenant_id.String()` if non-NULL, else `*`.

**Query 2 — `g` groupings (user → role within domain), wrapped behind `app.list_all_user_role_bindings()`:**

Note: `user_management.user_roles` has **no `tenant_id` column** (verified §4.7.1). The binding's domain is the **role's** tenant, obtained by joining `roles` — not a column on `user_roles`:

```sql
SELECT
    ur.user_id     AS user_id,
    r.slug         AS role_slug,
    r.tenant_id    AS binding_tenant_id   -- domain = the ROLE's tenant (NULL => '*'); user_roles has no tenant_id
FROM   user_management.user_roles ur
JOIN   user_management.roles      r ON r.id = ur.role_id;
```

One `g` line per row:

```
g, <user_id>, <role_slug>, <binding_tenant_id-or-*>
```

Because the domain is derived from `roles.tenant_id`, a user bound to a tenant-scoped role is automatically scoped to that tenant, and a user bound to a system role (`tenant_id IS NULL`) lands in the `*` domain. This is exact for MAAGI's current model (a role belongs to exactly one tenant). If MAAGI ever needs the same role slug bound to a user in a *different* tenant than the role's own, `user_roles.tenant_id` would have to be added first — out of scope here, but the adapter's derivation makes the assumption explicit rather than silent.

#### 4.7.3 Worked example — KCRA tenant's `agency_admin`

Suppose tenant `KCRA-id = 11111111-…`, with role `agency_admin` (id `R1`, `tenant_id = KCRA-id`) granted three permissions in `role_permissions`: `properties:*` (scope `tenant`), `expenses:read` (scope `tenant`), `users:*` (scope `tenant`). And user `U7` is bound to `agency_admin` in KCRA via `user_roles`.

Adapter materialisation:

```
# from query 1 (p lines)
p, agency_admin, 11111111-..., properties, *,    tenant, allow
p, agency_admin, 11111111-..., expenses,   read,  tenant, allow
p, agency_admin, 11111111-..., users,      *,    tenant, allow

# from query 2 (g line)
g, U7, agency_admin, 11111111-...
```

A request `Enforce("U7", "11111111-...", "expenses", "read", "tenant")` matches: `g(U7, agency_admin, KCRA-id)` exists, `p.dom == r.dom`, `keyMatch2("expenses","expenses")`, `keyMatch2("read","read")`, `scopeMatch("tenant","tenant",…)` → **allow**. A request `Enforce("U7", "AGIRE-id", "expenses", "read", "tenant")` fails the first matcher clause (no `g` row in domain `AGIRE-id`) → **deny**. (This is the §4.6.2 cross-tenant denial walked one row deeper.)

#### 4.7.4 Will Casbin policy work directly from the existing tables? — explicit confirmation

**Yes.** No schema change. Confirmation checklist:

- ✅ `user_management.roles.slug` provides the `p.sub` and the right-hand side of `g`.
- ✅ `user_management.roles.tenant_id` (nullable) maps cleanly to the Casbin domain (`*` when NULL), for **both** the `p` line (role's own tenant) and the `g` line (binding domain, derived by joining `roles` since `user_roles` has no `tenant_id`).
- ⚠️ `user_management.roles.parent_role_id` means the `role_permissions` join alone under-counts a child role's effective permissions. The adapter must flatten the inherited chain (mirror `app.list_role_permissions`'s recursive CTE) or emit `g2` — see §3.1. **Not optional.**
- ⚠️ `user_management.permissions.slug` + `user_management.permissions.scope` together provide `(resource, action, scope)` via the **taxonomy-aware** `splitSlug` (§4.7.2). The wrinkle is not "inline scope vs column scope" — it is that segment 3 is sometimes a scope (`:own`) and sometimes an action qualifier (`:clear`, `:reverse`); the live `AfterFind` hook ignores segment 3 entirely and is not a safe template.
- ✅ `user_management.role_permissions(role_id, permission_id)` is the join the `p` query walks; the `(role × permission)` cardinality already matches one Casbin policy line per row (before hierarchy flattening).
- ✅ `user_management.user_roles(user_id, role_id)` is the join the `g` query walks; the binding's domain is `roles.tenant_id` (there is no `user_roles.tenant_id`). This is what makes "user U7 is `agency_admin` in KCRA but not in AGIRE" expressible — because the KCRA `agency_admin` role row is a *different row* (different `tenant_id`) from any AGIRE `agency_admin`.

The only artefacts shipped are the three new SECURITY DEFINER bulk-loader helpers (Phase 0 migration; direct siblings of the already-shipped `app.find_permission_by_slug` / `app.list_role_permissions`) and the adapter code itself. **No `CREATE TABLE`, no `ALTER TABLE`, no data migration.**

---

## 5. Hot-reload + extensibility (the load-bearing section)

The user's explicit question: **"how could this be extended without having to deploy a new version of the software?"**

### 5.1 The runtime story, end to end

```
┌─────────────────┐  1. RoleManagementService.GrantPermission   ┌──────────────────┐
│ Operator (UI    │ ───── (gRPC, also REST gateway) ──────────▶│ RoleMgmtService  │
│ or any caller)  │                                             │ (extended;       │
└─────────────────┘                                             │  proto/user/v1)  │
                                                                └────────┬─────────┘
                                                                         │ 2. INSERT user_management.role_permissions
                                                                         ▼
                                                                ┌──────────────────┐
                                                                │ PostgreSQL       │
                                                                │ user_management  │
                                                                │  .role_permissions│
                                                                └────────┬─────────┘
                                                                         │
                               3. publish authz.policy.changed (outbox)  │
                                                                         ▼
                                                                ┌──────────────────┐
                                                                │ NATS JetStream   │
                                                                └────────┬─────────┘
                                                                         │
              ┌──────────────────────────────────────────────────────────┼─────────┐
              │                                                          │         │
              ▼                                                          ▼         ▼
     ┌────────────────┐  4. enforcer.LoadPolicy()        ┌────────────────┐  ...other
     │ API instance 1 │ ◀────────────────────────────────│ API instance 2 │  instances
     │ adapter re-    │                                  └────────────────┘
     │ reads tables   │
     └────────────────┘
              │ 5. next CanAccessResource() reflects new policy
              ▼
     ┌────────────────┐
     │ User request   │  → allow / deny per updated policy. No deploy.
     └────────────────┘
```

The write goes to the *same* tables the existing role-management UI writes to today. There is no new policy store. The adapter (§4.2) re-materialises Casbin policy lines from those tables on reload.

### 5.2 Watcher: custom NATS-backed (recommended)

Casbin ships a `WatcherEx` interface; the standard implementation is `casbin/redis-watcher/v2`. We do not have Redis as load-bearing infra (used only for the permission cache; NATS JetStream is the actual messaging substrate per `internal/shared/infrastructure/events/`).

Build a custom watcher (~60 LOC) that:

1. On enforcer construction, subscribes to NATS subject `authz.policy.changed`.
2. On message receipt, calls `enforcer.LoadPolicy()` (debounced — no more than once per 250 ms per instance).
3. Emits a metric `authz_policy_reloads_total{instance=<hostname>}`.

```go
// internal/shared/authz/casbin/nats_watcher.go (sketch)
type NATSWatcher struct {
    js          jetstream.JetStream
    cb          func(string)
    subject     string
    debounce    time.Duration
}

func (w *NATSWatcher) SetUpdateCallback(cb func(string)) error {
    w.cb = cb
    sub, err := w.js.Subscribe(w.subject, func(msg *nats.Msg) {
        // debounce; then:
        w.cb(string(msg.Data))
        msg.Ack()
    })
    return err
}

func (w *NATSWatcher) Update() error {
    _, err := w.js.Publish(w.subject, []byte(time.Now().Format(time.RFC3339Nano)))
    return err
}
// Close, UpdateForAddPolicy, etc.
```

The watcher is wired in via:

```go
enforcer.SetWatcher(natsWatcher)
enforcer.EnableAutoNotifyWatcher(true)
```

Then any `enforcer.AddPolicy(...)` / `enforcer.RemovePolicy(...)` call automatically publishes; every other instance reloads. Zero deploy. Zero restart. Per-check latency unchanged because the in-memory model is what's reloaded.

**Why NATS, not Redis:** MAAGI already runs JetStream in prod. Redis is currently a permission cache only — promoting it to authoritative messaging substrate adds an SPOF where one isn't needed. The NATS watcher is the same shape as `casbin/redis-watcher/v2`; ~60 LOC well-tested.

### 5.3 Management API surface — extend existing gRPC, generate REST

Q6 from architecture review: gRPC, REST, or both? **Extend the existing `proto/user/v1/role_service.proto` `RoleManagementService` with new RPCs.** REST handlers wrap the same service implementation (the codebase pattern per `CLAUDE.md`'s gRPC section: most management APIs are dual-exposed). No new endpoint family.

The proto already defines 13 RPCs (verified `proto/user/v1/role_service.proto`, lines 14-35): `CreateRole`, `UpdateRole`, `DeleteRole`, `GetRole`, `ListRoles`, `GetEffectivePermissions`, `CheckPermission`, `ListPermissions`, `AssignRole`, `RevokeRole`, `GetUserRoles`, `BulkAssignRoles` (stream), `BulkRevokeRoles` (stream). The gaps for runtime policy management:

```protobuf
// Additions to proto/user/v1/role_service.proto

service RoleManagementService {
  // ...existing 13 RPCs...

  // Runtime policy mutations (Phase 1)
  rpc GrantPermission(GrantPermissionRequest) returns (GrantPermissionResponse);
  rpc RevokePermission(RevokePermissionRequest) returns (RevokePermissionResponse);

  // Explainability (Phase 1)
  rpc ListEffectivePolicy(ListEffectivePolicyRequest) returns (ListEffectivePolicyResponse);
  rpc ExplainDecision(ExplainDecisionRequest) returns (ExplainDecisionResponse);
}

message GrantPermissionRequest {
  string tenant_id = 1;     // tenant the grant applies to (required, even for system roles use system-tenant UUID)
  string role_slug = 2;     // e.g. "agency_manager"
  string permission_slug = 3; // e.g. "audit:read" — must exist in user_management.permissions
}
message GrantPermissionResponse { string role_permission_id = 1; }

message RevokePermissionRequest {
  string tenant_id = 1;
  string role_slug = 2;
  string permission_slug = 3;
}
message RevokePermissionResponse { string message = 1; }

message ListEffectivePolicyRequest {
  string user_id = 1;
  string tenant_id = 2;
}
message ListEffectivePolicyResponse {
  // What can this user do and why
  repeated EffectivePolicyEntry entries = 1;
}
message EffectivePolicyEntry {
  string resource = 1;
  string action = 2;
  string scope = 3;
  string granting_role_slug = 4;
  string source = 5;  // "tenant_role" | "system_role" | "platform_admin_bypass"
}

message ExplainDecisionRequest {
  string user_id = 1;
  string tenant_id = 2;
  string resource = 3;
  string action = 4;
  string scope = 5;
}
message ExplainDecisionResponse {
  bool allowed = 1;
  string reason = 2;            // "platform_admin", "matched p line", "no matching role binding in domain", etc.
  repeated string considered_role_slugs = 3;
  repeated string matching_policy_lines = 4;
}
```

The Go implementation lives on the existing `RoleManagementService` struct (`internal/modules/user/application/services/role_management_service.go`):

```go
func (s *RoleManagementService) GrantPermission(
    ctx context.Context, req *userv1.GrantPermissionRequest,
) (*userv1.GrantPermissionResponse, error) {
    // 1. Authorize caller — RequirePermission("roles","write") in interceptor.
    // 2. Validate req.TenantID == caller.TenantID OR caller is platform-admin.
    // 3. Begin tx.
    // 4. Look up role by (slug, tenant_id) and permission by slug
    //    (uses app.find_permission_by_slug for global perms — Bug #461 Step B path).
    // 5. INSERT user_management.role_permissions (role_id, permission_id) ON CONFLICT DO NOTHING.
    // 6. Append PolicyChangedEvent to the outbox in the same tx.
    // 7. Commit. Outbox publisher fires NATS authz.policy.changed; every API instance reloads.
}
```

REST gateway: the codebase already exposes role-management endpoints under `/api/v1/roles/...`, `/api/v1/role-assignments/...`, and `/api/v1/users/:user_id/permissions`. **The live registration is `UserModule.RegisterRoutes` at `cmd/api/bootstrap/modules/user.go:343-360`** (mounts `apiGroup.Group("/roles")` and the assignment/permission sub-groups against `RoleHandler`). Note: the `routes/role_routes.go` helpers (`SetupRoleRoutes` / `SetupRoleManagementRoutes`) describe the same endpoint shapes but are **dead code — they have zero callers** (verified 2026-09-03); do not cite them as the source of truth. MAAGI does **not** use an `/api/v1/admin/` prefix for the live role-management routes — the only `/api/v1/admin/*` namespaces wired today are unrelated to RBAC (`bank_catalog_handler`, `admin_workflow_handler`, `system_admin_handler` for migrations). New REST handlers therefore extend the *existing* role-management URL space — same prefixes `RoleHandler` already serves. Path table:

| Method | Path | Maps to RPC |
|---|---|---|
| `POST`   | `/api/v1/roles/{role_id}/permissions` | `GrantPermission` (new) |
| `DELETE` | `/api/v1/roles/{role_id}/permissions/{perm_slug}` | `RevokePermission` (new) |
| `POST`   | `/api/v1/roles` | `CreateRole` (already mounted at `user.go:344`; reuse) |
| `POST`   | `/api/v1/role-assignments` | `AssignRole` (already mounted at `user.go:~357`; reuse) |
| `GET`    | `/api/v1/users/{user_id}/effective-policies?tenant_id=…` | `ListEffectivePolicy` (new; sibling of existing `/api/v1/users/:user_id/permissions`) |
| `GET`    | `/api/v1/authz/decisions/explain?user_id=…&tenant_id=…&resource=…&action=…` | `ExplainDecision` (new; lives under a new `/authz` group inside the same `/api/v1` API) |

**Path naming alignment:** the new endpoints are siblings of the existing `RoleHandler` mounts (Gin groups `/roles`, `/role-assignments`, `/users`). They are not under any new top-level prefix. `ExplainDecision` is the one exception — it's a debugging/diagnostic operation rather than a role-management mutation, so it lives under a new `/authz` Gin group at the same `/api/v1` level (parallel to `/roles`).

Both transports are gated by the new `roles:write` permission (already in the enterprise template) plus the same tenant-isolation check the existing role-management RPCs apply.

**Operator workflow with no deploy:** UI form → gRPC `GrantPermission(tenant=T, role=agency_manager, perm=audit:read)` → service writes `role_permissions` row + emits `PolicyChangedEvent` → outbox publishes to NATS → every API instance's adapter re-loads from `user_management.*` within ~250 ms → next request from a user holding `agency_manager` in T passes `RequirePermission("audit","read")`. No deploy. No restart. The same tables that drive the existing role-management UI display now drive policy decisions.

### 5.4 Audit trail

Every policy change must be auditable. Two complementary mechanisms, both reusing existing infrastructure:

1. **Outbox event** — `PolicyChangedEvent { role_permission_id, tenant_id, role_slug, permission_slug, scope, change_type, actor_user_id, occurred_at }`. Saved in the same tx as the `user_management.role_permissions` insert/delete via the existing outbox pattern (`internal/shared/infrastructure/database/transaction_context.go`). Published to NATS subject `authz.policy.changed` — same payload that drives the watcher reload, so audit and reload are atomic.
2. **Audit event row** in `audit_management.audit_events` (table already partitioned by month per `20260112000002_add_audit_partitions_2026.sql`). The `PolicyChangedEvent` consumer writes this row asynchronously — same pattern as other domain events.

Queryable via the existing audit dashboard ("who changed which policy when, on which tenant"). No new audit table needed.

### 5.5 Generic role templates fanned out per tenant + per-tenant customisation

Q4 from architecture review. MAAGI's role model is two-layer: generic templates in YAML, instantiated per tenant during onboarding, then mutable per tenant via the role-management UI. The custom adapter (§4) preserves this naturally because it reads the *instantiated* rows, not the templates.

Reference: `docs/implementation/agency/roles/AGENCY_ROLE_HIERARCHY.md` (the canonical hierarchy + template mapping) and `docs/user-guides/ROLES_AND_PERMISSIONS.md` (user-facing description; partly dated — `property_manager` role-naming references predate the unified role system; the hierarchy doc supersedes).

#### 5.5.1 The existing two-layer pattern

| Layer | Storage | Mutation | Casbin view |
|---|---|---|---|
| Generic template | YAML at `configs/roles/real-estate-{starter,professional,enterprise}.yaml` (loaded by `RoleTemplateService.LoadTemplate`, `role_template_service.go:139`) | Engineering, via PR | Not directly visible — only the instantiated rows are. |
| Per-tenant instance | `user_management.roles` rows with `tenant_id = <that tenant>` and `slug` from the YAML; created by `RoleTemplateService.ProvisionRoles` (`role_template_service.go:80`) at tenant onboarding | Operator, via existing role-management UI | One `p` line per `(role.slug, tenant_id, permission.slug, scope)` row in `role_permissions`. |
| Per-tenant grants | `user_management.role_permissions` rows joining the tenant's role to a permission row | Operator, via existing UI (also new gRPC `GrantPermission` for explicit per-permission edits) | Same — re-emitted on next adapter `LoadPolicy()`. |
| Per-tenant user binding | `user_management.user_roles` rows | Operator, via existing UI (`AssignRole` / `RevokeRole` already in the proto) | One `g` line per row. |

Onboarding flow (already in production): `POST /api/v1/tenants` → `RoleTemplateService.ProvisionRoles(tenantID, "real-estate", "professional")` → reads YAML → for each role definition, INSERT into `roles` + INSERT into `role_permissions` (looking up permissions via `app.find_permission_by_slug` for globals per Bug #461 Step B). The new tenant comes up with the full role catalogue from its plan's YAML.

#### 5.5.2 Per-tenant customisation — already supported

What works today, **unchanged by this proposal**:

- **Rename a role for a tenant** → `UpdateRole` RPC → updates `roles.name`. Slug stays for stability (Casbin matches on slug, not name).
- **Add a permission to an existing role** → existing role-management UI inserts a `role_permissions` row → adapter picks it up on reload → no deploy.
- **Remove a permission** → DELETE from `role_permissions` → reload.
- **Create a custom role** → `CreateRole` RPC inserts into `roles` with the operator's chosen slug + a fresh `role_permissions` row set → reload → role is grantable to users in that tenant.
- **Assign / unassign users** → `AssignRole` / `RevokeRole` → INSERT/DELETE `user_roles` → adapter sees new `g` lines on reload.

**No new admin UI is required for the basic case.** The existing screens already write the same tables the adapter reads. The only behavioural change for operators: a 250 ms propagation lag (NATS hop) replaces today's "next cache TTL expiry" lag (up to 15 minutes).

#### 5.5.3 Template-vs-tenant divergence and "reset to template"

After enough operator edits, a tenant's `agency_manager` may diverge from the YAML template. Optional new operations:

- **Diff template vs tenant** → new RPC `DiffRoleAgainstTemplate(tenant_id, role_slug)` → returns added/removed permissions vs `configs/roles/real-estate-<plan>.yaml`. Read-only; useful for compliance review.
- **Reset role to template** → new RPC `ResetRoleToTemplate(tenant_id, role_slug)` → re-runs the per-role slice of `ProvisionRoles` for that single slug, restoring the YAML defaults. This wipes operator customisations for that role; the prior state is recoverable from the audit log.
- **Re-fan-out to all tenants on template change** → engineering-only operation. New CLI `make reapply-role-templates --plan=professional` iterates active tenants and calls `ResetRoleToTemplate` for each. Use case: shipping a new permission in a YAML template and back-filling existing tenants.

These are convenience operations; none are load-bearing for day-one rollout. Phase 2.

#### 5.5.4 Auditing customisations

Already covered by §5.4. Every `GrantPermission` / `RevokePermission` / `CreateRole` / `UpdateRole` writes a `PolicyChangedEvent` (with `actor_user_id`, `tenant_id`, `change_type`, before/after) into the outbox; the audit consumer projects to `audit_management.audit_events`. Operators reviewing "what did we change vs the template" query the audit log filtered by `tenant_id` + `change_type IN ('role_permission_granted','role_permission_revoked','role_created','role_updated')`.

### 5.6 Extensibility limits

**What CAN be done without a deploy:**
- Grant or revoke any permission to any role in any tenant.
- Create a new custom role (subject to organization-level constraints).
- Assign or unassign roles from users.
- Toggle policy effects (allow ↔ deny).

**What still requires a deploy:**
- Adding a brand-new resource string the codebase doesn't yet check (e.g., `audit:read` works only if a handler somewhere calls `RequirePermission("audit","read")`). This is a code-side concern — Casbin can't make code check things it doesn't.
- Changing the model file (`model.conf`). Model changes are rare; treat them like a schema migration.
- Adding new scope dimensions beyond `own / region / office / assigned` — requires extending `scopeMatch`.

This boundary is honest and matches industry norms. Cerbos and OPA have the same limit.

---

## 6. Shim adapter strategy (gate-by-gate, not big-bang)

A new package `internal/shared/authz` (sibling to `internal/shared/infrastructure/`, `internal/shared/presentation/`) exposes the **exact** signature `RequirePermission` already calls today:

```go
// internal/shared/authz/service.go
package authz

type Service interface {
    CanAccessResource(ctx context.Context, userID domain.ID, resource, action string) (bool, error)
    IsPlatformAdmin(ctx context.Context, userID domain.ID) (bool, error)
    IsAgencyAdmin(ctx context.Context, userID domain.ID) (bool, error)
    CanAccessTenant(ctx context.Context, userID, tenantID domain.ID) (bool, error)
}
```

Three implementations live side by side:

1. **`legacyService`** — wraps the existing `*services.AuthorizationService`. Same behavior as today. Default until per-gate cutover.
2. **`casbinService`** — wraps a Casbin `*casbin.Enforcer`. Implements the same interface; uses `(userID, tenantID, resource, action, "")` to call `Enforce`.
3. **`shadowService`** — runs both, returns the legacy result, logs a `authz_shadow_disagreement` metric and structured log when they disagree.

The middleware (`internal/modules/auth/interfaces/http/middleware/auth_middleware.go:115-159`) changes one line:

```go
// Before
func NewAuthMiddleware(authService *services.AuthService, authzService *services.AuthorizationService) *AuthMiddleware { ... }

// After
func NewAuthMiddleware(authService *services.AuthService, authz authz.Service) *AuthMiddleware { ... }
```

The constructor wiring at the composition root picks `legacyService` / `shadowService` / `casbinService` per-gate via a config map keyed on `(resource, action)`. Example config in `configs/features/authz_engine.json`:

```json
{
  "default": "legacy",
  "shadow": ["properties:read", "expenses:read", "financial:read"],
  "casbin": ["audit:read"]
}
```

Three modes:

- `legacy` — current behavior. Day-zero default for every gate.
- `shadow` — both engines run; legacy decides; disagreements alarm. Pre-cutover validation.
- `casbin` — Casbin decides; legacy is dark-traffic for ~24-48 h to prove parity, then removed for that gate.

A gate flips `legacy → shadow → casbin` over the course of days, not weeks. Rollback = flip the config map entry back to `legacy`. This is a feature flag, not a deploy.

---

## 7. Identity checks stay slug-based (explicit non-goals)

Per `feedback_slug_vs_permission_authz.md` and Bug #461 Tier 2/3 classification, the following **do not migrate**:

| Code site | Why it stays slug-based |
|---|---|
| `internal/modules/auth/application/services/unified_authorization.go:325-347` (`isPlatformAdminUser`) | Identity check on system tenant + role slug; cross-tenant by definition. The matcher would need a `*` domain row that we'd then have to special-case anyway. |
| `internal/modules/auth/application/services/authorization_service.go:117-132` (`IsAgencyAdmin`) | "Is this user the agency admin?" is an identity question; permissions can't capture intent. |
| `internal/modules/auth/interfaces/http/middleware/auth_middleware.go:186-230` (`RequireAgencyAdmin`) | Wrapper for the above. |
| `internal/shared/presentation/middleware/data_access.go` (all `is*` helpers + per-persona route allowlists) | **Tier 3.** Persona-shaped path firewall, not feature gate. The May-3 lockdown PR (`2ce904bc`) explicitly tightened these for security. Out of scope. |

These methods stay on the `authz.Service` interface (`IsPlatformAdmin`, `IsAgencyAdmin`) and continue to delegate to the existing slug logic regardless of which engine implementation is active.

---

## 8. Phased rollout

### Phase 0 — Proof of concept (1 week, ~5 person-days)

**Goal:** prove parity on a single low-risk gate.

- Add `internal/shared/authz` package with the three service shims (legacy/casbin/shadow) and the `PolicyAdapter` interface (§4.4). No tests yet beyond compile.
- Add `github.com/casbin/casbin/v2` dependency. **No `gorm-adapter`. No new schema. No sync migration.**
- Goose migrations: add three SECURITY DEFINER bulk-loader helpers — `app.list_all_permissions()`, `app.list_all_role_grants()` (reuse the recursive parent-chain CTE from the shipped `app.list_role_permissions`), `app.list_all_user_role_bindings()` (join `roles` for the domain — `user_roles` has no `tenant_id`) — same shape as the already-shipped `app.find_permission_by_slug` / `app.list_role_permissions`. Keep DO-block-free plain SQL per the Goose migration convention.
- Implement the custom `maagiAdapter` (§4.2) backed by a `policy_adapter_gorm.go` implementation under `internal/modules/user/infrastructure/repositories/`.
- Wire Casbin enforcer at composition root with the static `model.conf` from §3.1 + `maagiAdapter`.
- Implement `scopeMatch` custom function.
- Pick the lowest-risk gate currently using `RequirePermission`: `GET /api/v1/expenses` (`RequirePermission("financial","read")`).
- Flip that gate to `shadow` mode. Deploy. Watch the `authz_shadow_disagreement` metric for 5-7 days across dev + staging traffic.

**Success criteria:**
- ≥ 99.9 % agreement between engines on the shadow gate over 7 days.
- p95 added latency from running both engines ≤ 0.5 ms.
- Zero policy-load failures on startup across at least 10 deploys.
- Adapter materialises ≥ 99 % of expected `(role × permission)` pairs from existing `role_permissions` (cross-checked against a `psql` `COUNT(*)` baseline).

**Deliverables:** PR with Casbin lib, model file, custom adapter, three SECURITY DEFINER helpers, shadow service, one gate in shadow mode.

### Phase 1 — Management API + NATS watcher (1-2 weeks, ~7 person-days)

**Goal:** runtime extensibility working end to end.

- Implement the NATS watcher (§5.2).
- Extend `proto/user/v1/role_service.proto` `RoleManagementService` with `GrantPermission` / `RevokePermission` / `ListEffectivePolicy` / `ExplainDecision` (§5.3). Regenerate Go stubs via `make proto-gen`.
- Implement the new RPCs on the existing Go `RoleManagementService`. Wire REST gateway handlers under `/api/v1/roles/{role_id}/permissions` (per §5.3 path alignment; register them in the live `UserModule.RegisterRoutes` at `cmd/api/bootstrap/modules/user.go:343-360`, not the dead `role_routes.go` helpers).
- Reuse the existing `roles:write` permission for authorisation (already in starter/professional/enterprise templates as part of `agency_owner` and `agency_admin` role definitions).
- Emit `PolicyChangedEvent` to outbox; consumer writes `audit_management.audit_events` row.
- Build the admin UI page (separate FE PR — extends the existing role-management screen with per-permission edit). Engineering can defer the UI until Phase 2 by using `grpcurl` or `curl` in the meantime.
- Integration test: grant a permission via the gRPC API → verify a sibling instance (in test harness) reloads + grants access within 1 s.

**Success criteria:**
- End-to-end demo: operator calls `RoleManagementService.GrantPermission(tenant=T, role=agency_manager, perm=audit:read)` via grpcurl; a logged-in agency manager refreshes their browser and the previously-403 audit page returns 200. No deploy.
- Audit trail row exists in `audit_management.audit_events` for every grant/revoke.
- Watcher reload latency p95 ≤ 500 ms across 3 API instances.

### Phase 2 — Gate-by-gate migration (3-4 weeks, ~15 person-days)

Migrate gates from `legacy` → `shadow` (3-7 days) → `casbin`. Order chosen by risk:

| Wave | Gates | Why first/last |
|---|---|---|
| 2.1 | Reporting/analytics reads (`reports:read`, `analytics:read`) | Read-only, audit-friendly, low blast radius. |
| 2.2 | Property/listing CRUD reads | High-traffic but well-tested by existing E2E suite. |
| 2.3 | Financial reads (`financial:read`, `invoices:read`, `payments:read`) | Existing Bug #461 hotspot — once Casbin is in, Tier 1.1 (renter invoices) becomes expressible cleanly. |
| 2.4 | Mutations (`*:write`, `*:approve`, `*:delete`) | Last because rollback of a wrong-deny on a write is harder than on a read. |
| 2.5 | Tier 1.1 (`renter_handler.go:571`) | Now feasible — express via `tenant` role + `invoices:read:own` policy + `scopeMatch` returning true for `own`. Deferred from Bug #461 Step C. |
| 2.6 | Tier 1.2 (`system_admin_handler.go:57,121`) | The `*:*` over-cover problem dissolves under the matcher's `dom` clause (§3.3). Deferred from Bug #461 Step C. |

Each gate's cutover follows the same script: shadow for ≥ 3 days; if disagreement < 0.01 %, flip to `casbin`; observe for 24 h; if clean, remove the legacy code path on that gate in a follow-up PR.

**Success criteria per wave:**
- Zero P0/P1 incidents traceable to authz on any wave.
- Agreement metric ≥ 99.99 % during shadow.
- E2E test suite passes against Casbin-only configuration.

### Phase 3 — Decommission legacy + adopt Tier 1 cleanup (1 week, ~5 person-days)

- Delete `UnifiedAuthorizationService` and `AuthorizationService.CheckPermission` once all gates are on Casbin and shadow logs are clean for 7 consecutive days. Keep `IsAgencyAdmin` / identity wrappers.
- `user_management.role_permissions` stays in place — it is *the* policy store under the custom adapter. No projection. No teardown. The role-management UI reads it for display (already does) and writes it on grant/revoke (already does).
- Close out the deferred Bug #461 items the proposal unblocks (Tier 1.1, Tier 1.2). Step F1 (`tenant`→`renter` rename) and Step F2 (`ui_profile` case fix) ship as siblings, since the engine choice no longer blocks them.
- Final architecture write-up: `docs/architecture/authz-engine.md`.

**Success criteria:**
- `grep -r 'unifiedAuthzService\|authzService.CheckPermission' internal/` returns zero results.
- All Bug #461 deferred items either shipped or explicitly closed-as-obsolete.

---

## 9. Risk assessment

| Risk | Probability | Impact | Mitigation |
|---|---|---|---|
| Per-check latency regression on hot path | Low | Medium | In-process Casbin is ~5-50 µs/check after warm-up. Bench in Phase 0. Cache the enforcer at process scope; the existing `PermissionCache` (Redis, 15 min TTL) layered in front via the same shim. |
| Policy-reload race during NATS broadcast (instance A serves a request mid-reload) | Low | Low | Casbin's `LoadPolicy` swaps the in-memory model atomically. Worst case: a single request gets the pre-reload decision. Acceptable. |
| RLS interaction breaks the watcher (`LoadPolicy` runs under a tenant context that hides global perms) | Medium | High | Adapter loads via three SECURITY DEFINER helpers that bypass RLS (§4.3, §4.6.4) — same pattern as Bug #461 Step B's `app.find_permission_by_slug`. Add a Phase 0 smoke test that calls `LoadPolicy()` from inside a fake tenant context and asserts the global policy lines are present. |
| Multi-tenant policy leakage (a tenant admin grants their `agency_admin` access to another tenant's data) | Low | High | Management API validates `req.TenantID == caller.TenantID` unless caller is platform-admin. Same check that guards every other tenant-scoped admin endpoint today. |
| Shadow-mode disagreement noise from data drift (a user gets a role between the two checks) | Medium | Low | Pass the same `cached.Permissions` snapshot to both engines (extend the existing cache to carry the snapshot through the request). |
| Dev/prod parity (model file diverges) | Low | Medium | Model file is in repo (`internal/shared/authz/casbin/model.conf`); tests load the same file. Treat as code, not config. |
| Operator grants a wrong policy and breaks a tenant | Medium | Medium | Audit trail in Phase 1 makes incident review fast. `RevokePermission` is symmetric and instant. Add a "policy preview" endpoint in Phase 1 that runs `Enforce` against representative requests before the row is committed. |
| Casbin model expressiveness gap surfacing in Phase 2 | Low | Medium | The four-candidate evaluation already concluded Casbin covers the existing wildcard + scope semantics. If a Tier 1 site reveals a gap, fall back to keeping that gate slug-based (same as Tier 2/3 today) rather than escalating to OPA. |
| Slug taxonomy misclassification — `splitSlug` treats an action qualifier (`lease:payment:clear`) as a scope | Medium | Medium | Taxonomy-aware `splitSlug` with a closed scope-token set (§4.7.2); Phase 0 shadow parity would catch any miss because the legacy `HasPermission` and the enforcer would disagree on the affected gate. Open Question §12.4 — normalise the slugs as an alternative. |
| Role hierarchy ignored by the adapter — child roles under-granted vs today | Medium | High | Adapter flattens `parent_role_id` (mirror `app.list_role_permissions`'s recursive CTE) from day one (§3.1); Phase 0 parity check on any child-role user fails loudly if it is missed. Open Question §12.5. |
| Goose migration timing — `authz` schema must exist before role-management code references the adapter | Low | Low | Migrations run on startup before the API begins serving. Standard MAAGI pattern. |
| Casbin upstream breaking change | Low | Low | `casbin/v2` is API-stable since 2020. Pin the version. Vendor if needed. |

**Highest-leverage mitigations to fund:** the shadow-mode metric (catches every other listed risk), and the Phase 0 RLS validation smoke test.

---

## 10. Effort + cost

| Phase | Person-days | Calendar weeks | Output |
|---|---:|---:|---|
| 0 — PoC + shadow on one gate | 5 | 1 | Casbin in tree; one gate in shadow; success metrics live |
| 1 — Management API + NATS watcher | 7 | 1-2 | Runtime extensibility shipped; admin curl flow works |
| 2 — Gate-by-gate migration (5-6 waves) | 15 | 3-4 | All `RequirePermission` sites on Casbin |
| 3 — Decommission + Bug #461 cleanups | 5 | 1 | Legacy code deleted; deferred Tier 1 items closed |
| **Total** | **~32 person-days (~6-7 person-weeks)** | **~7-8 calendar weeks** | |

A two-engineer team could compress phases 0-1 into ~2 weeks. Phase 2 is naturally serial (one wave at a time per shadow window).

**Library footprint:**
- `github.com/casbin/casbin/v2` ~5 MB compiled, no transitive heavyweights.
- **No `gorm-adapter` dependency** — the custom adapter (§4.2, ~250 LOC in MAAGI's tree) replaces it.
- Per-process RAM: enforcer + in-memory policy ≤ 20 MB at current MAAGI scale (~80 tenants × ~15 roles × ~30 perms ≈ 36 k policy rows; Casbin holds these as Go strings, ~150 bytes/row).
- Per-check CPU: ~5-50 µs warm. Compared to today's `UnifiedAuthorizationService.Authorize` (one DB hit on cache miss, ~5-15 ms; cache hit ~50 µs), Casbin is at parity on the hit path and faster on the miss path because the policy lives in process.

**Compared to today's `UnifiedAuthorizationService` overhead:** roughly equivalent in steady state; the win is on cold paths and on extensibility, not throughput.

### 10.1 Code footprint — removed vs added

Architecture-review Q2 (round 2): "give me a concrete number, not a vibe." Numbers below are grounded in `wc -l` against the actual files; **re-verified against `main` on 2026-09-03 — all four headline counts unchanged** (`unified_authorization.go` 385, `authorization_service.go` 312, `auth_middleware.go` 493, `role_template_service.go` 339). **Production LOC only** in the main columns; tests are called out separately at the bottom.

| Category | File(s) | LOC removed | LOC added | Net |
|---|---|---:|---:|---:|
| Hand-rolled engine — main | `internal/modules/auth/application/services/unified_authorization.go` (385 LOC today) | ~340 | 0 | **−340** |
| Hand-rolled engine — wrapper | `internal/modules/auth/application/services/authorization_service.go` (312 LOC today) | ~250 | 0 | **−250** |
| Identity helpers retained (slug-based, per §3.4 / §7) | Same two files above — keep `isPlatformAdminUser` (~25 LOC) and `IsAgencyAdmin` / `CanAccessTenant` / `CanManageUser` (~60 LOC); these get pulled into a slim `legacy_identity.go` | ~85 | ~85 | **0** |
| `RequirePermission` middleware body | `internal/modules/auth/interfaces/http/middleware/auth_middleware.go:115-159` (45 LOC body, 493 LOC file total) | ~25 | ~10 | **−15** |
| YAML-driven role template seeding (kept; per-tenant templates remain source of truth per §5.5) | `internal/modules/user/application/services/role_template_service.go` (339 LOC today) | 0 | ~10 | **+10** |
| Custom Casbin adapter | `internal/shared/authz/casbin/adapter.go` (new) | 0 | ~250 | **+250** |
| Casbin model file | `internal/shared/authz/casbin/model.conf` (new, INI) | 0 | ~30 | **+30** |
| `Service` shim + impls | `internal/shared/authz/{service,legacy_service,casbin_service,shadow_service}.go` (new) | 0 | ~200 | **+200** |
| `PolicyAdapter` interface + GORM impl | `internal/shared/authz/policy_adapter.go` + `internal/modules/user/infrastructure/repositories/policy_adapter_gorm.go` (new) | 0 | ~120 | **+120** |
| NATS watcher | `internal/shared/authz/casbin/nats_watcher.go` (new) | 0 | ~150 | **+150** |
| Custom `scopeMatch` | `internal/shared/authz/casbin/scope_match.go` (new) | 0 | ~40 | **+40** |
| Three SECURITY DEFINER helpers | `internal/infrastructure/database/migrations/2026MMDDHHMMSS_add_authz_loader_functions.sql` (new) | 0 | ~80 | **+80** |
| Four new gRPC RPCs (proto + Go impl) | `proto/user/v1/role_service.proto` + `internal/modules/user/application/services/role_management_service.go` extensions | 0 | ~200 | **+200** |
| REST gateway handlers (six paths per §5.3) | `internal/modules/user/interfaces/http/handlers/policy_handler.go` (new) | 0 | ~150 | **+150** |
| `PolicyChangedEvent` | `internal/modules/user/domain/events.go` (existing file extended) | 0 | ~30 | **+30** |
| Per-gate engine selector config | `configs/features/authz_engine.json` (new, JSON) | 0 | ~10 | **+10** |
| **Subtotal — production code (MAAGI-owned)** | | **−700** | **+1 365** | **+665** |
| Tests (~1.5× production, mix of unit + integration) | `*_test.go` siblings + `internal/grpc/test/`, `tests/integration/authz/` | ~−500 | ~+800 | ~+300 |
| Casbin library — `github.com/casbin/casbin/v2` | vendored / `go.mod` | 0 | 0 (not MAAGI-owned) | **0** (~5 MB binary; per §10) |

**Plain-English summary.** The deletions are concentrated in two files (`unified_authorization.go`, `authorization_service.go`) — together ~700 LOC of bespoke evaluation, caching glue, slug allowlists, and wildcard handling that Casbin replaces with a declarative `model.conf` and 250 LOC of adapter. The middleware (`auth_middleware.go:115-159`) keeps its `RequirePermission(resource, action)` signature; only the body shrinks (the shim is what gets called). The YAML template seeding (`role_template_service.go`) is essentially untouched — it's still the source of truth for *what* each tenant gets at onboarding, just running against the same `roles` / `role_permissions` tables the adapter then reads.

Net production code is **~+665 LOC owned by MAAGI** (≈ +200 to +400 once the to-be-deleted middleware-old-body and other transitional scaffolding go in Phase 3). The trade is replacing complex bespoke evaluation logic with declarative policy + a small, single-purpose adapter — verifiable line-by-line in a PR. The footprint also picks up four new dual-exposed RPCs (Grant/Revoke/ListEffectivePolicy/ExplainDecision) and the NATS watcher, neither of which the legacy stack provided at all. Test ratio is the standard ~1.5×.

---

## 11. Benefits — why do this at all

Direct answers to "what are the main benefits?":

1. **Standard ergonomics that survive team turnover.** Casbin has a Go-language docs site, an active community, books, talks. Onboarding a new engineer to "we use Casbin" is faster than onboarding them to "we have a hand-rolled `UnifiedAuthorizationService` with a cache and a tenant-policy override store and a slug allowlist hack and a Tier 3 path firewall."
2. **Policies extensible at runtime without redeploys** — the user's load-bearing requirement, addressed in §5. Operators add roles and grants via UI/API; changes propagate via NATS within sub-second; full audit trail.
3. **Cleaner separation: policy authoring vs application code.** Today, role definitions live in YAML (`configs/roles/*.yaml`), `role_permissions` in DB, hand-rolled wildcard logic in `unified_authorization.go`, and slug allowlists in handlers. After: policy lives only in `user_management.{roles, role_permissions, permissions, user_roles}` (the same tables as today, no parallel store), application code calls one `CanAccessResource(...)` entry point, and the matcher in `model.conf` captures wildcard / scope / domain semantics in one place.
4. **Consistent semantics for wildcards, scoping, and inheritance.** The Bug #461 Tier 1.2 over-cover problem is a model bug, not a code bug. Casbin's matcher with the `dom` clause solves it once. The current codebase has no equivalent because the model is implicit.
5. **Audit trail of policy changes.** Every grant/revoke is one row in `audit_management.audit_events`. Today, policy changes are only visible in `role_permissions` row history — and only with custom auditing layered on top.
6. **Shadow / canary mode supports safe migration.** The shim's three modes (`legacy`/`shadow`/`casbin`) per-gate gives us a deploy-and-watch pattern. This is what made every prior MAAGI migration risky — there was no "log both engines and compare" path.
7. **Battle-tested in many Go services.** Casbin powers Coredns plugins, Apache APISIX, Argo CD's RBAC, and many others. Multi-tenant SaaS is its bread and butter.
8. **Future-proofs the path to ABAC if needed.** Casbin supports attribute-based matchers in the same model file. If MAAGI needs "users can edit invoices in their region during business hours," it's a matcher extension, not a re-platform.

---

## 12. Open questions for product/architecture review

The six architecture-review clarifications received 2026-05-12 are answered in-line (see Revision History). The 2026-09-03 code-verification refresh added three more items (4-6 below) that must be settled before the adapter is written. What remains genuinely open:

1. **Custom-role authoring scope (UI).** The gRPC contract supports creating new role slugs at runtime ("Junior Accountant" with a custom permission set) — `CreateRole` already exists. Open question is the UI: do we expose the full per-permission editor, or limit operators to copy-template-then-edit? Lean: copy-template-then-edit for v1 (lower error surface), full editor for v2.
2. **Cache invalidation on grant/revoke.** Today `UnifiedAuthorizationService` has a 15-minute Redis cache. Granting via the management API should invalidate the affected users — but we don't currently know which users hold the role being modified without a query. Acceptable to invalidate the entire tenant's cache on every grant (cheap), or do we need fine-grained tracking? Lean: per-tenant invalidation in Phase 1, fine-grained only if metrics show it matters.
3. **Cerbos as Plan B if Casbin doesn't pan out.** The shim adapter design (§6) makes the choice reversible, but commit cost vs parallel-PoC cost is real. Lean: commit to Casbin in Phase 0; Phase 0's shadow-mode metric is the kill switch.
4. **Slug taxonomy — normalise or teach?** (New, 2026-09-03.) Segment 3 of a permission slug is a scope for some slugs (`properties:read:own`) and an action qualifier for others (`lease:payment:clear`, `lease:payment:reverse`). Option A: the taxonomy-aware `splitSlug` in §4.7.2 (a closed scope-token set; everything else folds into the action). Option B: a one-time data cleanup that renames action-qualifier slugs to 2-segment form (`lease:payment_clear`) so segment 3 is *always* a scope. Lean: ship Option A for Phase 0 (no data migration, no coordination), consider Option B as an independent cleanup if the closed-set list proves brittle. This must be settled before the adapter is written — it changes `splitSlug`, `scopeMatch`, and the shadow-parity expectations.
5. **Role hierarchy — flatten or `g2`?** (New, 2026-09-03.) `parent_role_id` is live and `app.list_role_permissions` already flattens it recursively. §3.1 recommends the adapter flatten (Option A) for exact parity in Phase 0, deferring native `g2` (Option B) to Phase 2. Confirm review is comfortable with hierarchy being invisible to Casbin at first (the trade-off is that `ExplainDecision` can't attribute an allow to an inherited role until Option B lands).
6. **Adding `user_roles.tenant_id` — needed or not?** (New, 2026-09-03.) Today a role belongs to one tenant, so deriving the `g`-line domain from `roles.tenant_id` is exact. If product ever wants the same role slug bound to a user in a *different* tenant than the role's home tenant, the column must be added first. Confirm this is not a near-term requirement; if it is, it becomes a Phase 0 schema task.

---

## Appendix A — File-level change inventory

| File | Change | Phase |
|---|---|---|
| `go.mod` / `go.sum` | Add `github.com/casbin/casbin/v2` only. **No `gorm-adapter`.** | 0 |
| `internal/shared/authz/service.go` | New — `Service` interface | 0 |
| `internal/shared/authz/policy_adapter.go` | New — `PolicyAdapter` interface (ORM-agnostic, §4.4) | 0 |
| `internal/shared/authz/legacy_service.go` | New — wraps existing `*services.AuthorizationService` | 0 |
| `internal/shared/authz/casbin_service.go` | New — Casbin-backed implementation | 0 |
| `internal/shared/authz/shadow_service.go` | New — runs both, alarms on disagreement | 0 |
| `internal/shared/authz/casbin/model.conf` | New — model file from §3.1 | 0 |
| `internal/shared/authz/casbin/adapter.go` | New — custom Casbin `Adapter` reading `user_management.*` (§4.2) | 0 |
| `internal/shared/authz/casbin/scope_match.go` | New — custom `scopeMatch` function | 0 |
| `internal/shared/authz/casbin/nats_watcher.go` | New — watcher implementation | 1 |
| `internal/modules/user/infrastructure/repositories/policy_adapter_gorm.go` | New — `PolicyAdapter` impl (today GORM-backed; swappable per Q2) | 0 |
| `internal/infrastructure/database/migrations/2026MMDDHHMMSS_add_authz_loader_functions.sql` | New — three SECURITY DEFINER helpers: `app.list_all_permissions()`, `app.list_all_role_grants()`, `app.list_all_user_role_bindings()` | 0 |
| ~~`...create_casbin_schema.sql`~~ | **Removed from plan** — no `authz` schema, no parallel store | — |
| ~~`...seed_casbin_from_role_permissions.sql`~~ | **Removed from plan** — no sync needed | — |
| `internal/modules/auth/interfaces/http/middleware/auth_middleware.go` | Constructor signature: take `authz.Service` instead of `*services.AuthorizationService` | 0 |
| `proto/user/v1/role_service.proto` | Extend `RoleManagementService` with `GrantPermission`, `RevokePermission`, `ListEffectivePolicy`, `ExplainDecision` (§5.3) | 1 |
| `internal/modules/user/application/services/role_management_service.go` | Implement the four new RPCs (extension of existing service at line 73+) | 1 |
| `internal/modules/user/interfaces/http/handlers/policy_handler.go` | New — REST gateway wrappers around the same RPCs | 1 |
| `internal/modules/user/domain/events.go` (or sibling) | Add `PolicyChangedEvent` | 1 |
| `configs/features/authz_engine.json` | New — per-gate engine selector (legacy/shadow/casbin) | 0 |
| `configs/roles/real-estate-{starter,professional,enterprise}.yaml` | No new permission needed — `roles:write` (already present on `agency_owner` / `agency_admin`) gates the new RPCs | — |
| `internal/modules/auth/application/services/unified_authorization.go` | Deletion candidate after Phase 3 | 3 |
| `internal/modules/auth/application/services/authorization_service.go` | Trim `CheckPermission` / `CanAccessResource`; keep `IsAgencyAdmin`, `CanAccessTenant`, `CanManageUser` | 3 |
| `docs/architecture/authz-engine.md` | New — final architecture write-up | 3 |

## Appendix B — Things this proposal explicitly does not do

- Migrate `data_access.go` per-persona route allowlists (Tier 3, out of scope).
- Replace identity checks (`IsPlatformAdmin`, `IsAgencyAdmin`, `RequireAgencyAdmin`).
- Adopt ABAC (attribute-based) matchers. The model is RBAC-with-domains-plus-scopes; that's it. Future extension if needed.
- Migrate ownership-filter logic (e.g., the renter handler's `WHERE renter_id = $userID` clause). The engine permits `:own` checks; the handler still has to enforce the data filter.
- Move policy authoring to YAML-as-code (the Cerbos-style story). Policies live in DB. If we later decide to author in YAML and sync to DB, that's a Phase 4+ topic.
- Adopt SpiceDB-style relationship modeling. Worth revisiting in 12-18 months if the lease/property/owner relationship axis becomes the dominant authz shape.

---

## Appendix C — Worked example: KCRA's agency owner

A literal walkthrough of a real tenant owner moving from today's stack to the proposed Casbin model. Picked because KCRA Homes (`d0cfb0c3-9498-415b-8e66-dfafc5a6c0bd`) was freshly provisioned with the full enterprise YAML role set, so its rows are clean and representative of what every other tenant looks like after onboarding.

### C.1 Today: the data + the call path

#### C.1.1 The actual rows (dev DB, 2026-05-12)

`user_management.roles` — the `agency_owner` row for KCRA:

```text
                  id                  |     name     |     slug     |    ui_profile    | organization_level
--------------------------------------+--------------+--------------+------------------+--------------------
 bed07207-a6d9-4092-9b82-d2796c12c358 | Agency Owner | agency_owner | agency_dashboard |                  1
```

`user_management.role_permissions` ⨝ `user_management.permissions` — what that role grants:

```text
 slug | category | scope  | is_global
------+----------+--------+-----------
 *:*  | general  | tenant | f
```

Exactly one grant. The single `*:*` row (`permissions.id = 2a357973-14c0-43a2-aeec-dc2f041b72df`, `tenant_id = KCRA-id`, `scope = tenant`) is what an `agency_owner` *is*, capability-wise, in today's model.

`user_management.users` ⨝ `user_management.user_roles` — the actual person bound to that role:

```text
                  id                  |     email      | first_name | last_name |  role_slug
--------------------------------------+----------------+------------+-----------+--------------
 e46c99fa-49c4-4f79-a78b-b8eff57fa8f0 | king@kcra.com  | King       | Owner     | agency_owner
 3fb6150a-bd45-480f-a551-de9179accd2a | admin@kcra.com | Admin      | KCRA      | agency_admin
```

KCRA *does* have an actual `agency_owner` user (`king@kcra.com`), so the example uses King Owner directly — no fall-back to `agency_admin` was needed. The corresponding `user_management.user_roles` row:

```text
              binding_id              |               user_id                |               role_id                |     slug     |            role_tenant_id
--------------------------------------+--------------------------------------+--------------------------------------+--------------+--------------------------------------
 5171636d-cd70-4609-abfa-7851f0522c31 | e46c99fa-49c4-4f79-a78b-b8eff57fa8f0 | bed07207-a6d9-4092-9b82-d2796c12c358 | agency_owner | d0cfb0c3-9498-415b-8e66-dfafc5a6c0bd
```

(Note: `user_management.user_roles` has no `tenant_id` column today; the binding's effective tenant is taken from the joined `roles.tenant_id`. §4.7's ERD and Query 2 reflect this — the adapter joins `roles` and projects `roles.tenant_id` into the `g` line's domain position. No schema change required for Phase 0.)

#### C.1.2 Positive check, end-to-end (current code path)

King Owner calls `GET /api/v1/expenses` with a JWT identifying `e46c99fa-49c4-4f79-a78b-b8eff57fa8f0`, tenant `d0cfb0c3-9498-415b-8e66-dfafc5a6c0bd`.

1. **Middleware fires** — `RequirePermission("financial", "read")` at `internal/modules/auth/interfaces/http/middleware/auth_middleware.go:115`. Body extracts `user_id` from the Gin context, parses it, and calls `m.authzService.CanAccessResource(ctx, id, "financial", "read")` (line ~138).
2. **Authorization service** — `UnifiedAuthorizationService.Authorize(ctx, AuthorizationRequest{UserID: e46c…, TenantID: d0cf…, Resource: "financial", Action: "read"})` at `internal/modules/auth/application/services/unified_authorization.go:143`.
3. **Cache check** — `s.cache.Get(ctx, "e46c99fa-…")` at line ~150. On cold cache, falls through to `s.userRepo.FindByID` and then `s.buildCachedPermissions(user)` at line ~174 / definition at line ~258.
4. **`CachedPermissions` materialised** — for King the in-memory struct ends up shaped like this (literal, after `buildCachedPermissions` walks `user.Roles[0].Permissions` per lines 266-275):

   ```go
   &CachedPermissions{
       UserID:          domain.ID("e46c99fa-49c4-4f79-a78b-b8eff57fa8f0"),
       TenantID:        domain.ID("d0cfb0c3-9498-415b-8e66-dfafc5a6c0bd"),
       Permissions: []FlatPermission{
           {Resource: "*", Action: "*", Scope: "tenant"},
       },
       UIProfile:       "agency_dashboard",
       RoleSlugs:       []string{"agency_owner"},
       IsPlatformAdmin: false,           // KCRA is not the system tenant
       ExpiresAt:       <now + 15m>,
   }
   ```

5. **Evaluation** — `evaluateCachedPermissions(cached, req)` at line 289. Step 1 (`IsPlatformAdmin`) is false. Step 2 (tenant-policy override) — none for KCRA. Step 3 (tenant isolation) — `cached.TenantID == req.TenantID`, passes. Step 4 calls `cached.HasPermission("financial", "read")` at line 316. The body at line 63 walks the slice: the single `{Resource:"*", Action:"*"}` entry matches via the `perm.Resource == "*"` branch on line 65. Returns `true`. Result: `{Allowed: true, Reason: "role_permission"}`.
6. **Middleware lets the request through.** Latency dominated by the cache hit (sub-millisecond warm; ~5-15 ms cold including the user/role load).

#### C.1.3 Negative check that today incorrectly returns *allow*

Same user calls `GET /api/v1/system/admin/migrations/status` (or any system-admin path mounted under `/api/v1/system/...`).

1. Middleware fires `RequirePermission("system", "admin")`.
2. `UnifiedAuthorizationService.Authorize` — same path through `evaluateCachedPermissions`.
3. Step 1 (`IsPlatformAdmin`) — **false** (King belongs to KCRA, not the system tenant).
4. Step 3 (tenant isolation) — request carries the user's own tenant context (the JWT-derived KCRA ID), so `cached.TenantID == req.TenantID` is true. The check is *not* "is this resource a cross-tenant resource"; the existing isolation check only compares the user's tenant to the request's tenant context, which always matches for the user's own JWT. The system-ness of the resource is invisible at this layer.
5. Step 4 calls `cached.HasPermission("system", "admin")`. The single `{Resource:"*", Action:"*"}` entry matches both legs via the `== "*"` branch on lines 65-66. Returns `true`.
6. Result: `{Allowed: true, Reason: "role_permission"}` — **false-allow**.

This is the Bug #461 Tier 1.2 over-cover problem instantiated on King. The `*:*` wildcard is a tenant-scoped grant in the data (`role_permissions` row's role tenant is KCRA-id), but `HasPermission` at line 63 has no notion of domain — it walks a flat `Permissions` slice. There is nowhere for the model to encode "this `*:*` only applies inside KCRA's tenant." The fix in the legacy code requires either changing the wildcard handler to special-case `system` (a Bug #461 Tier 1.2 patch the strategic-pivot section deferred) or denying the path with a separate identity check (the `data_access.go` allowlist approach — Tier 3).

### C.2 Tomorrow: the data + the call path

**Crucial to internalise: the underlying `user_management.{roles, role_permissions, permissions, user_roles}` rows are unchanged.** Same role row (`bed07207-…`), same single `*:*` permission grant, same user binding (`5171636d-…`). King Owner's identity, role, and capability set are bit-identical before and after. Only the engine reading them changes.

#### C.2.1 Materialised Casbin policy lines for King

The custom adapter (§4.2, §4.7) runs the two queries in §4.7.2 and emits — for the King × `agency_owner` × KCRA slice — exactly two lines (using the `(p, sub, dom, obj, act, scope, eft)` and `(g, user, role, dom)` shape from §4.7):

```text
# from query 1 — p policies (from role_permissions ⨝ permissions)
p, agency_owner, d0cfb0c3-9498-415b-8e66-dfafc5a6c0bd, *, *, tenant, allow

# from query 2 — g groupings (from user_roles ⨝ roles)
g, e46c99fa-49c4-4f79-a78b-b8eff57fa8f0, agency_owner, d0cfb0c3-9498-415b-8e66-dfafc5a6c0bd
```

Two lines. That is the entire policy footprint for King. The `*:*` permission slug is materialised as `obj=*, act=*` per the `splitSlug` helper at §4.7.2; the `scope` column value `tenant` flows into the `scope` policy column.

#### C.2.2 Same positive check, new code path

King calls `GET /api/v1/expenses` again.

1. **Middleware fires** — same `RequirePermission("financial", "read")` at `auth_middleware.go:115`. Same signature, same line. The shim preserves it (per §6 the constructor takes `authz.Service` instead of `*services.AuthorizationService`).
2. **Shim routes to Casbin** — `internal/shared/authz/casbin_service.go` `Service.Check(userID, "financial", "read", tenantID)` runs.
3. **Pre-check** — `IsPlatformAdmin` is false (per §4.6.3 the cheap pre-check stays as defence-in-depth).
4. **Enforcer call** — `enforcer.Enforce("e46c99fa-…", "d0cfb0c3-…", "financial", "read", "tenant")`. The matcher from §3.1 walks:
   - `g(r.sub, p.sub, r.dom)` — needs `g(e46c…, agency_owner, d0cf…)`. The `g` line above matches. ✓
   - `(p.dom == r.dom || p.dom == "*")` — `p.dom = d0cf…`, `r.dom = d0cf…`. ✓
   - `keyMatch2(r.obj, p.obj)` — `keyMatch2("financial", "*")` returns true. ✓
   - `keyMatch2(r.act, p.act)` — `keyMatch2("read", "*")` returns true. ✓
   - `scopeMatch(r.scope, p.scope, …)` — `scopeMatch("tenant", "tenant", …)` returns true via the exact-match branch (§3.2). ✓
5. Decision: **allow**. Reason auditable as `matched p line: agency_owner / d0cf… / * / * / tenant`.

#### C.2.3 Same negative check, new code path

King calls `GET /api/v1/system/admin/migrations/status` again.

1. Middleware fires `RequirePermission("system", "admin")`.
2. Shim → Casbin enforcer with the same shape: `enforcer.Enforce("e46c…", "<tenant carried in request>", "system", "admin", "")`.
3. The system-admin permission lives in the synthetic platform domain — its policy line is `p, platform_admin, *, system, admin, , allow` (§3.3). To match, the user must hold a role whose `g` binding is in `dom = *` (the platform-admin synthetic domain).
4. King's only `g` line is `g, e46c…, agency_owner, d0cf…` — domain `d0cf…`, **not** `*`. The matcher's first leg `g(r.sub, p.sub, r.dom)` therefore needs a `g` row at `r.dom`, and the wildcard leg `(p.dom == r.dom || p.dom == "*")` doesn't help — even if we supplied `r.dom = *` to chase the platform check, King has no `g` row in `*`.
5. The agency-scoped `p, agency_owner, d0cf…, *, *, tenant, allow` line that powered the positive check is no rescue here either: that policy's `dom = d0cf…`, which only matches a request `dom = d0cf…`. A request scoped to the platform domain (`*`) cannot match an agency-scoped grant.
6. Decision: **deny**. The false-allow is eliminated.

The matcher-level reasoning, in plain language: under the proposed model, `*:*` is *resource × action* wildcarding only — it does not also wildcard the *domain* dimension. The domain dimension is carried by `g`'s third positional argument (the binding's tenant) and `p`'s second positional argument (the policy's tenant). King's `g` binding is anchored to KCRA-id; nothing he holds applies to the synthetic platform domain. That's the structural fix the slug-shaped model couldn't express.

### C.3 Side-by-side comparison — five representative checks

| # | Check | Today's outcome (reason) | Tomorrow's outcome (reason) |
|---|---|---|---|
| 1 | `expenses:read` on KCRA (own tenant) | **allow** — `cached.HasPermission("expenses","read")` matches `*:*` via `Resource=="*" && Action=="*"` at `unified_authorization.go:65-66`. Implicit tenant: cache was built from this user, so `cached.TenantID == req.TenantID` passes line 309. | **allow** — `g(king, agency_owner, d0cf…)` ✓, `p.dom == r.dom` ✓, `keyMatch2("expenses","*")` ✓, `keyMatch2("read","*")` ✓. Cleaner because the domain match is *explicit*: the policy line carries `dom=d0cf…`, the request carries `r.dom=d0cf…`, and the matcher refuses to ignore that column. |
| 2 | `system:admin` (platform path) | **allow (FALSE-ALLOW)** — same `*:*` wildcard logic, no domain dimension in the matcher. `evaluateCachedPermissions` line 316 returns true. The known Bug #461 Tier 1.2 over-cover. | **deny** — King's only `g` line binds him to `agency_owner` in `dom=d0cf…`, *not* in `*`. The `system:admin` policy lives in `dom=*` and requires a `g` binding in that synthetic platform domain. King has no such binding. The matcher never finds a candidate `p` line that satisfies both the `g` and `p.dom` clauses. |
| 3 | `properties:read:own` on KCRA (a property King owns as a person) | **allow** — `*:*` matches `("properties","read")` ignoring scope (the Go `HasPermission` only compares resource and action). Whether the data filter is *also* enforced is left to the handler — the engine doesn't see the `:own` axis at all. | **allow** — `keyMatch2("properties","*")` ✓, `keyMatch2("read","*")` ✓, then `scopeMatch("own", "tenant", …)` is the new leg. Per §3.2, `polScope=="tenant"` does **not** equal `reqScope=="own"` exactly — but `tenant` is broader than `own`, so a tenant-wide grant covers an `:own` request: the matcher returns true and the *handler* still applies the `WHERE owner_id = $userID` filter (per §3.2's deliberate split). The engine confirms permission; data filtering remains the handler's job. The `:own` dimension is now first-class in the policy lines, not implicit. |
| 4 | A grant the operator adds AT RUNTIME — e.g., `audit:read` on `agency_manager` in KCRA via the new `GrantPermission` RPC (§5.3) | **wall-clock: 10–60 minutes minimum.** Today there is no runtime grant API — the operator either (a) edits the YAML template + redeploys (~deploy cycle), or (b) hand-runs an `INSERT INTO user_management.role_permissions` via a privileged psql session, then waits for the 15-minute Redis cache TTL to expire OR manually invalidates per-user cache entries. | **wall-clock: ~250 ms.** Operator clicks "grant" in UI → REST/gRPC to `RoleManagementService.GrantPermission` → INSERT row + outbox `PolicyChangedEvent` in same tx → NATS `authz.policy.changed` → every API instance's NATS watcher (§5.2) calls `enforcer.LoadPolicy()` (debounced 250 ms) → adapter re-reads `user_management.*` → next request from any `agency_manager` in KCRA reflects the grant. Auditable in `audit_management.audit_events` (§5.4). |
| 5 | Removing King's `agency_owner` role binding | **wall-clock: up to 15 minutes.** `DELETE FROM user_roles WHERE id = '5171636d-…'` propagates instantly to the DB, but King's cached `CachedPermissions` (built per `buildCachedPermissions`, line 258) lives 15 minutes by default (`cacheTTL = 15 * time.Minute`, line 131). King retains effective `*:*` until his cache entry expires or someone calls `cache.InvalidateUser(king-id)` — which today is fired only by `trg_user_roles_cache_invalidate` (a DB trigger, see `\d user_roles`); whether that trigger fully reaches every instance's local view depends on the cache's distribution. | **wall-clock: ~250 ms.** Same path as check #4: `RevokeRole` deletes the `user_roles` row + emits `PolicyChangedEvent` in the same tx → NATS reload → every enforcer's `g` line for King disappears on next `LoadPolicy`. The next `Enforce` call returns deny. No per-user cache invalidation choreography. |

**Bottom line of the five checks.** Two outcomes change (#2 false-allow → deny; #4 deploy-cycle → 250 ms). Three outcomes stay the same but for cleaner reasons (#1 domain-explicit, #3 scope first-class, #5 250 ms instead of best-effort). The two outcome-changes are exactly the two pain points Bug #461 named: the Tier 1.2 over-cover, and the lack of runtime extensibility the user explicitly asked about.

### C.4 Migration: zero-downtime story for this single user

Nothing about KCRA's tenant data — and specifically nothing about King's row in `users`, his `user_roles` binding, the `roles` row, or the `*:*` `permissions` / `role_permissions` row — needs to change at any point during the cutover. The migration is **in-place at the engine layer**.

- **Phase 0 (PoC).** Shadow mode is enabled for the gates that handle King's typical traffic (financial-read, expenses-read). On each request the shim runs both `legacy_service` (today's `UnifiedAuthorizationService`) and `casbin_service` (the new path), takes the legacy answer as authoritative, and emits a metric `authz_engine_disagreement_total{gate=...,user=...}` if they differ. For King's positive checks the two engines agree; for `system:admin` the engines *disagree by design* (false-allow vs correct deny) — that disagreement is the smoke test, not a regression. The shadow logs are reviewed before any user-visible flip.
- **Phase 2 (gate-by-gate flip).** Once shadow logs are clean for, say, the financial-read gate, the per-gate engine selector in `configs/features/authz_engine.json` flips that gate from `legacy` → `casbin`. King issues `GET /api/v1/expenses` — same JWT, same tenant context, same response. He sees no change. The `system:admin` gate is flipped separately, at which point the false-allow is closed and any agency user who was inadvertently issuing those calls gets the correct 403. Roll-back is one config edit.
- **Phase 3 (decommission legacy).** `UnifiedAuthorizationService` and the legacy slice of `AuthorizationService` are deleted (see §10.1 line items: ~−700 LOC). King's `user_management.*` rows are bit-identical to what they were on day one. The audit-event row history shows zero policy changes against his role or grants during the cutover — because there were none.

At no point does King's `user_management.users` row, his `user_management.user_roles` binding, the KCRA `agency_owner` `roles` row, or the `*:*` `permissions` / `role_permissions` join row need to be touched. The migration changes which Go code reads those rows and how it reasons about them. The data is the same data.
