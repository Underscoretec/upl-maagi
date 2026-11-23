# Casbin Phase 2 — Enforcement Shim

**Status:** Shim IMPLEMENTED and **ENFORCEMENT LIVE in dev + staging** (prod configured,
not yet deployed). Casbin is authoritative on the request path in dev (`.env.local`
`AUTHZ_CASBIN_ENFORCE_ENABLED=true`) and **staging** (GHA variable, confirmed in
`/opt/maagi/.env`). **Prod** has the GHA variable set but the enforcing value hasn't
shipped yet — it applies on the next prod deploy (`deploy-production-hetzner.yml:770`).
The `false` in `configs/deployment/env.template`/`.env.example` is only the
unset-fallback default. Casbin is authoritative-when-decided but **not yet the sole
authority** — a Casbin non-decision still falls back to legacy `CanAccessResource`;
removing that fallback is Phase 3 (see `authz-casbin-transition.md` §1). Reconciled 2026-09-24.
**Depends on:** Phase 0 (`casbin-phase0-progress.md`, offline parity gate) and Phase 1 (live shadow).
**Reconciliation:** `casbin-authz-path-reconciliation.md` — confirmed Casbin ↔ the enforced path
match **100%** under production wiring, which is the evidence base for turning enforcement on.

## Revision History

| Date       | Change |
|------------|--------|
| 2026-09-05 | Phase 2 enforcement shim landed (default OFF). Added a synchronous, thread-safe `Shadow.Decide` + the process-global `DecideGlobal` seam; wired it into `AuthMiddleware.RequirePermission` behind `AUTHZ_CASBIN_ENFORCE_ENABLED`; fail-safe fallback to the legacy `CanAccessResource` on any non-decision. Unit tests for the decision surface + flag gating. |
| 2026-09-05 | **Dev enforcement verified.** Drove the flip gate locally with `scripts/authz_shadow_sweep.sh` (7 roles × 3 tenants, allow+deny+cross-tenant): shadow = 0 divergences; enforcement ON = identical status distribution (267×200/123×403), 0 enforce errors, per-role correct. |
| 2026-09-05 | **Concurrency: `SyncedEnforcer` (Phase 2.1).** Swapped `NewEnforcer` to return a `*casbin.SyncedEnforcer` (internally RLock'd `Enforce`) and removed the coarse `enforceMu` serialisation, so request-path `Decide` and the async shadow worker Enforce concurrently. Added a `-race` concurrency test. |
| 2026-09-24 | **Enforcement enabled in dev + staging (doc reconciliation).** `AUTHZ_CASBIN_ENFORCE_ENABLED=true` in dev (`.env.local`) and staging (GHA variable, confirmed in staging `/opt/maagi/.env`). Prod has the GHA variable configured but the enforcing value has not been deployed yet (ships on the next prod deploy). Casbin is authoritative on the request path in dev + staging; the legacy `CanAccessResource` fallback remains for non-decisions (Phase 3 removes it). Status + flag table updated. No code change in this revision — reconciliation only. |

---

## 1. What the shim does

Phase 1 computes the Casbin decision **asynchronously** and only logs divergences. Phase 2 adds a
**synchronous** decision on the request path and lets it become authoritative behind a flag:

```
AuthMiddleware.RequirePermission(resource, action):
  current, err := authzService.CanAccessResource(...)      // legacy path (unchanged)
  if err == nil { authz.ObserveGlobal(current, ...) }       // Phase 1 shadow (unchanged)

  decision, decisionErr := current, err
  if allow, ok := authz.DecideGlobal(roles, resource, action, "", tenant); ok {
      decision, decisionErr = allow, nil                     // Phase 2: Casbin authoritative
  }
  // 500 on decisionErr; 403 on !decision; else next
```

- **`DecideGlobal` returns `ok=false` for any non-decision** — enforcement flag off, enforcer not yet
  built, no roles, or every `Enforce` errored. In every such case the legacy `CanAccessResource`
  result governs unchanged. **The shim never fails closed on its own uncertainty.**
- When enforcement is on **and** the enforcer is loaded, Casbin is authoritative — including the
  parts where it is stricter than the legacy path (see §3).

## 2. Flag + rollout

| Flag | Default | Meaning |
|---|---|---|
| `AUTHZ_CASBIN_SHADOW_ENABLED` | **on** | Build the enforcer + log divergences (Phase 1). Enforcement needs this — it supplies the loaded enforcer. |
| `AUTHZ_CASBIN_ENFORCE_ENABLED` | code-default **off**; **`true` in dev (`.env.local`) and staging (GHA var, live in `/opt/maagi/.env`)**; **prod configured but not yet deployed** | Make Casbin authoritative at `RequirePermission` (Phase 2). |

`SetEnforceEnabled` is also a runtime kill switch. Enforcement requested while the shadow is off is
refused (logged) — there is no enforcer to decide with.

**Rollout gate:** flip `AUTHZ_CASBIN_ENFORCE_ENABLED` only after the Phase-1 shadow shows **sustained
near-zero divergence** on real traffic (`maagi_authz_shadow_divergences_total`). Offline parity is
already 100% (reconciliation doc); the shadow confirms it on production data before the flip.
Recommended order: dev → staging soak → prod, one environment at a time, watching the divergence and
`maagi_authz_shadow_enforce_errors_total` counters. Revert = set the flag off (no deploy needed if
driven by a runtime toggle).

## 3. Behaviour deltas when enforcement is ON

Catalog visibility is **not** a delta — the legacy path reads the global catalog via `app.SuperDB`
(RLS-bypass) and Casbin reads it via the SECURITY DEFINER function, so both see the same permissions
(reconciliation doc §2/§4). The real deltas are algorithmic and each is intentional:

1. **Tenant-domain enforcement (the main one).** Casbin's matcher enforces `p.dom == r.dom || p.dom
   == "*"`, so the permission check itself now respects the request tenant. `CanAccessResource` is
   tenant-blind (takes no tenant argument); today isolation is enforced only at the data layer (RLS).
   Enforcement makes the permission check tenant-aware too — defence-in-depth, not a hole being
   closed. Legitimate same-tenant requests are unaffected; a permission used cross-tenant (outside a
   global/superuser role) is denied.
2. **Platform-admin = slug-based, tenant-independent.** `platform_admin`/`system_admin` (synonyms)
   are allowed everything in any domain via a synthetic `*` policy. The legacy oracle's
   `UIProfile=="ADMIN_DASHBOARD"` branch is **not** replicated — it is dead code (the DB stores
   lowercase `admin_dashboard`).
3. **Scope stays non-deciding.** `:own` / `:region` are ignored by all paths today; parity depends on
   it. Object-level scope is a later, separate step.
4. **Tenant-policy overrides are not modelled** by Casbin yet. They are unpopulated today, so this is
   not a live gap; model them (or declare them unsupported) before any tenant relies on them.

## 4. Concurrency + safety

- `Shadow.Decide` calls Enforce on a `*casbin.SyncedEnforcer` (Phase 2.1), whose `Enforce` takes an
  internal RLock — so the request-path `Decide` and the async shadow worker Enforce concurrently and
  safely, with no external serialisation. (Earlier it used a coarse `enforceMu` around a plain
  `casbin.Enforcer`; that was removed.) A `-race` test hammers concurrent `Decide`+`Observe`.
- The enforcer is built once from the live catalog on a background goroutine (Phase 1 `StartShadow`);
  enforcement simply consumes it. If the build failed, `DecideGlobal` returns `ok=false` and the
  legacy path governs — startup is never blocked and requests never fail because of the shim.
- `Enforce` errors are counted (`maagi_authz_shadow_enforce_errors_total`) and treated as
  non-decisions, never as denies.

## 5. Files

| File | Change |
|---|---|
| `internal/shared/authz/shadow.go` | `Shadow.Decide` + shared `enforce` loop; process-global `enforceEnabled`, `SetEnforceEnabled`, `EnforceEnabledGlobal`, `DecideGlobal`. Enforcer is a `*casbin.SyncedEnforcer` (2.1). |
| `internal/shared/authz/enforcer.go` | `NewEnforcer` returns `*casbin.SyncedEnforcer`; `LoadRolePolicies` accepts it (2.1). |
| `internal/shared/authz/comparator.go` | `Comparator.enforcer` is `*casbin.SyncedEnforcer` (2.1). |
| `internal/shared/authz/shadow_config.go` | `EnforceEnabledFromEnv` (`AUTHZ_CASBIN_ENFORCE_ENABLED`, default off). |
| `internal/modules/auth/interfaces/http/middleware/auth_middleware.go` | Enforcement seam in `RequirePermission` (fail-safe fallback). |
| `cmd/api/bootstrap/modules/auth.go` | Wire `SetEnforceEnabled` from env after the shadow starts. |
| `internal/shared/authz/enforce_test.go` | Unit tests: decision surface, tenant-domain enforcement, flag gating, fail-safe non-decision. |

## 6. Next

- Dev enforcement is verified (§ revision history); leave it soaking with the flag on.
- Soak on staging, confirm near-zero divergence, then flip per §2. `SyncedEnforcer` (2.1) makes this
  safe under staging/prod concurrency.
- Later: model tenant-policy overrides; and only after that, consider turning scope into a deciding
  dimension.
