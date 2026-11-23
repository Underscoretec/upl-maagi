# Auth ↔ User Module Reconciliation Strategy (GORM → sqlc, post‑Casbin)

**Status:** Proposal for review
**Owner:** Platform / Architecture
**Supersedes the open questions in:** [`docs/design/auth-user-modules-analysis.md`](../../design/auth-user-modules-analysis.md) (2025‑08‑15) and [`docs/implementation/auth-user-module-conflict-resolution-proposal.md`](../../implementation/auth-user-module-conflict-resolution-proposal.md) (Sept 2025)
**Builds on:** [`gorm-to-sqlc-migration.md`](./gorm-to-sqlc-migration.md), [`gorm-exit-master-plan.md`](./gorm-exit-master-plan.md), [`authz-casbin-transition.md`](./authz-casbin-transition.md), [`casbin-authz-path-reconciliation.md`](./casbin-authz-path-reconciliation.md)

## Revision History

| Date | Change |
|------|--------|
| 2026-09-18 | Initial strategy. Written after the user module landed on sqlc (PR #926) and the auth‑coupled GORM remnants (task #407) were isolated. |
| 2026-09-19 | **Phase 1 DONE + merged (PR #928).** Records that Phase 1 *diverged* from this doc's original app_user‑on‑pilot‑pool thesis: the auth‑owned repos went onto a **new superuser pgx pool (`SuperPgxPool`) + `RunInSuperTx`** (RLS‑bypass), the pgx equivalent of `SuperDB` — not the RLS‑fenced pilot pool. §2.2, §3, and the Phase‑1/2 plan are corrected accordingly. Adds the concrete Phase‑2 findings from two code investigations (why the coupling exists; the auth↔user impl diff). |
| 2026-09-19 | **Phase 2 (dedup) DONE** (Option A). Deleted auth's duplicate `user_repository.go`/`role_repository.go`; auth now consumes the user module's sqlc repos in RLS‑bypass mode (`NewSuperUserRepository`/`NewSuperRoleRepository` on `SuperPgxPool`) — one implementation, two wirings. Auth baseline **5 → 3**. Findings during implementation: (a) `SuperDB` (GORM) **cannot be retired** — still used by the outbox store, an audit log, and a login read; only the user/role dependency on it was removed; (b) the parity oracle caught a latent #926 bug — `permissionFromParts` used `SplitN(slug,":",2)` (Action=`read:own` for scoped slugs) instead of the domain `AfterFind` hook's `Split(slug,":")` (Action=`read`); fixed to match, restoring 100% ProductionWiring parity. The two SECURITY‑DEFINER tenant readers (`tenant_login_reader`/`tenant_switch_reader`) are **deferred to Phase 2b** (mechanical driver swap; kept this PR focused on the dedup). |

---

## 1. Purpose

Define how to finish the GORM→sqlc exit for the **auth** module and the small set of **auth‑coupled user‑module remnants** left behind by PR #926, and — in the same arc — resolve the long‑standing **auth ↔ user repository duplication**.

Two things have changed since the 2025 analysis/proposal that make this tractable now, and they are the crux of this strategy:

1. **Authorization moved to Casbin.** Permission decisions no longer depend on GORM `Preload` of `user.Roles → role.Permissions`. Casbin is fed by the live catalog through the `app.list_role_permissions` **SECURITY DEFINER** function (see `internal/shared/authz/repo_loader.go` and the Casbin docs).
2. **The user module is now sqlc/pgx** (PR #926), and its repositories already solve the *cross‑tenant, pre‑tenant‑context* reads that previously forced auth onto a superuser connection — via the same SECURITY DEFINER functions.

Together these remove the architectural reason auth still runs on GORM + `SuperDB`. This document lays out the strategy to capitalize on that.

---

## 2. Where things stand today (2026‑09‑18)

### 2.1 User module — DONE (sqlc), main baseline 158→143
PR #926 migrated the user module to sqlc‑on‑pgx over the RLS‑fenced pilot pool (`app.PilotPgxPool`): leaf/identity repos, `role_repository` (M2M), `user_repository` (nested roles), `cross_tenant_access`, `background_rls_runner`, `team_invitation_tx_writer`, `user_event_publisher`. Cross‑tenant login lookups (`FindByEmailGlobal`/`FindAllByEmail`) go through `find_user_tenant_ids_by_email` (SECURITY DEFINER) + per‑tenant fetch — **proving the pattern that unblocks auth**.

### 2.2 Auth module — Phase 1 DONE (#928); 5 GORM files remain

**Update (2026‑09‑19, PR #928):** the 9 auth‑owned repos are migrated. Auth infra baseline **14 → 5**. Phase 1 **diverged** from the original plan below: rather than the RLS‑fenced pilot pool + `app_user` + SECURITY DEFINER, it introduced a dedicated **superuser pgx pool** `Application.SuperPgxPool` (opened from `cfg.GetMigrationDSN()`, same superuser creds as `SuperDB`) and `database.RunInSuperTx` (plain `Begin`/commit, **no** `SET ROLE`, **no** tenant GUC → bypasses RLS exactly like `SuperDB`). This was the faithful, low‑risk driver‑swap for repos whose reads are pre‑auth/tenant‑less; building SECURITY DEFINER functions for every such read was deferred as larger‑surface work. Converted: `session`, `otp`, `magic_link`, `passkey_credential`, `passkey_session`, `password_reset_token`, `authorization_audit`, `permission_cache` → sqlc; `policy` → raw pgx (phantom `user_management.policies` table, sqlc can't model it; behavior‑preserving no‑op, its consumer fail‑opens).

**Remaining 5 GORM files** (all still on `internal/architecture/gorm_infra_baseline.txt`), the subject of Phases 2–3:

| Group | Files | Phase |
|-------|-------|-------|
| **Duplicate shared‑interface repos** | `user_repository.go`, `role_repository.go` | Implement `shared/repositories.{User,Role}Repository` — the **same interfaces** the user module now implements in sqlc. This is the duplication. **Phase 2.** |
| **Cross‑tenant readers (already SECURITY DEFINER)** | `tenant_login_reader.go`, `tenant_switch_reader.go` | Already call `find_user_memberships_by_email` / `find_user_tenant_ids_by_email` via GORM `Raw`. Only the driver needs swapping. **Phase 2** (thin pgx wrappers). |
| **Transactional writer** | `registration_tx_writer.go` | GORM `RunInTransaction` + outbox; mixed‑driver flow with the user provisioning path. **Phase 3.** |

**Wiring today:** the still‑GORM `user_repository`/`role_repository` remain on **`app.SuperDB`** (superuser GORM handle) per `cmd/api/bootstrap/modules/auth.go`. The 9 Phase‑1 repos already moved to `app.SuperPgxPool` (pgx superuser). So auth now uses **two** superuser handles transitionally — the GORM `SuperDB` (user/role dup only) and the pgx `SuperPgxPool` (everything migrated). Phase 2 removes the former.

### 2.3 The auth‑coupled user remnants (task #407)
These user‑module files are still GORM **only because they drive work through auth's GORM repos**, so converting them to a pgx transaction in isolation would break atomicity or RLS context:

| File | Coupling |
|------|----------|
| `user/…/user_provisioning_tx_writer.go` | Wired with the **auth** GORM `userRepo` (`authUserRepo`); a pgx tx here would not enlist the GORM repo → user + activation‑code + membership writes split across transactions. |
| `user/…/events/user_event_handlers.go` (`TenantCreatedHandler`) | Wraps `UserProvisioningService` in `RunInBackgroundRLSContext` (GORM), setting the RLS context the GORM provisioning path needs. |
| `user/…/interfaces/http/handlers/team_invitation_handler.go` | `AcceptInvitation` uses auth's GORM user/role repos; the handler's `RunInBackgroundRLSContext` sets *their* RLS context. |
| `user/domain/role.go` | Inert `gorm:"…"` struct tags — cosmetic, part of the global tag sweep, not blocking. |

### 2.4 How the duplication arose
The Sept‑2025 conflict‑resolution proposal intentionally created shared interfaces (`internal/shared/repositories/{user,role,permission}_repository.go`) and **copied** the auth repos into the user module ("keep existing auth module repositories during transition"). The transition's cleanup step — collapsing back to one implementation — was never done. PR #926 converted the *user* copy to sqlc; the *auth* copy remains GORM. We now have two implementations of the same interfaces over the same `user_management` tables, wired to two different connections (app pool vs SuperDB).

---

## 3. What Casbin + SECURITY DEFINER change

The SuperDB dependency exists to solve one problem: **pre‑tenant‑context reads must see rows that RLS would hide** (global role/permission catalog; a user looked up by email before we know their tenant). Historically that was a raw `SELECT` over an RLS table, so it needed a bypass connection.

That problem is already solved two independent ways in the current codebase, neither of which needs superuser:

1. **Authorization catalog → Casbin via SECURITY DEFINER.** `RepoCatalogLoader.Load()` calls `RoleRepository.ListRolePermissionsBypassRLS` → `app.list_role_permissions(role_id)` (`LANGUAGE sql STABLE SECURITY DEFINER`). The function owner bypasses RLS; the *caller* need only be `app_user`. Authz decisions therefore do **not** require SuperDB.
2. **Cross‑tenant identity lookups → SECURITY DEFINER functions.** `find_user_tenant_ids_by_email`, `find_user_memberships_by_email`, `find_permission_by_slug`, `lookup_activation_code`, `lookup_invitation_tenant` are all SECURITY DEFINER. Auth's own `tenant_login_reader`/`tenant_switch_reader` already use them; PR #926's user `UserRepository.FindByEmailGlobal` uses `find_user_tenant_ids_by_email` then fetches each user in its own tenant tx. **This is the sanctioned replacement for "read as superuser".**

**Conclusion (original, partially revised — see §3.1):** SECURITY DEFINER + Casbin remove the SuperDB dependency *for the authorization‑catalog and email‑lookup paths*. They do **not**, on their own, cover every user/role read auth makes pre‑tenant‑context. The two code investigations (2026‑09‑19) found several such reads that `app_user` + the *existing* functions cannot serve — see §3.1. Phase 1 therefore kept an RLS‑bypass path, but as **pgx** (`SuperPgxPool` + `RunInSuperTx`) rather than GORM `SuperDB`. The end state is not "no bypass" but "one pgx bypass pool, used only where genuinely pre‑auth/cross‑tenant, alongside SECURITY DEFINER where a typed function already exists."

### 3.1 What the code investigations actually found (2026‑09‑19)

Two facts reshape Phase 2:

**(a) The coupling is execution‑context, not interface.** Auth's `user_repository.go`/`role_repository.go` are a *single concrete struct* exposed via two constructors (`NewUserRepository` → shared type; `NewAuthUserRepository` → auth‑local type). The auth‑local `interfaces.{User,Role}Repository` are **strict subsets** of `shared/repositories.{User,Role}Repository` (shared = auth‑local ∪ {`FindByIDs`,`AddRole`,`RemoveRoleAssociation`} for users; ∪ {`FindByCategory`,`FindSystemRoles`,`GetEffectivePermissions`,`ListRolePermissionsBypassRLS`,`GetUserCountsByRoleIDs`,`GetPermissionCountsByRoleIDs`} for roles). Production always builds the shared constructors and wires `SuperDB`; the auth‑local interfaces are just narrower consumer contracts. **The user module's sqlc repos already satisfy every method auth needs** — no signature gap.

**(b) But several auth reads are pre‑auth/tenant‑less and need RLS bypass**, which the user module's sqlc impls (app_user, RLS‑subject via `RunInTenantTx`/`RunInSystemTx`) return 0 rows / fail‑closed for. If auth consumed the user impls **as‑is**, these break:

| Auth read | Where | Why it breaks on app_user |
|-----------|-------|---------------------------|
| **Casbin catalog `List` (highest impact)** | `authz.StartShadow` at startup, `context.Background()` (no tenant) | user `List`→`RunInSystemTx`, RLS→**0 roles**→catalog loads empty→authz silently broken |
| `UpdateLastLoginAt` | login / passkey, unauthenticated (no tenant yet) | user impl calls `RunInTenantTx(TenantFromContext)`→**fail‑closed** "empty tenantID" |
| pre‑tenant `FindByID` | refresh, passkey, password‑reset (no tenant in ctx) | user impl→`RunInSystemTx`→RLS→**0 rows**→`ErrNotFound` |
| `FindByName` (global/system roles) | registration + authz role seeding | user impl is tenant‑bound and can't see `tenant_id IS NULL` globals→treats as missing→**duplicates** |
| `FindByEmailGlobal` non‑active users | password‑reset, passkey | user impl's `find_user_tenant_ids_by_email` hard‑codes `status='active'`→**misses pending/suspended** |

Reads that would already survive: `FindByEmail(ctx,email,tenantID)`, `FindAllByEmail` (uses the SECURITY DEFINER function), `FindBySlug(ctx,tenantID,slug)`, `Create`/`Update` (tenant on the aggregate).

**Behavioral diffs to reconcile** (beyond the bypass need): the user impl drops `PrimaryRole` hydration on most reads (`withPrimary=false` except `FindAllByEmail`) whereas auth always preloads it; `FindByIDs` role hydration is reversed; not‑found error type differs (`domain.ErrNotFound` vs `fmt.Errorf`). Verify which auth consumers read `user.PrimaryRole` before assuming parity is free.

---

## 4. The real blocker for #407: transaction enlistment

The remnants are not blocked by RLS — they are blocked by **two persistence drivers that don't share a transaction**:

- `database.RunInTransaction` opens a **GORM** tx and stashes it for GORM repos (`database.GetDB(ctx)`).
- `database.RunInTenantTx`/`InTenantTx` open a **pgx** tx and stash it for pgx repos (`WithPgxTx`, enlisted via `InTenantTx`).

A pgx repo inside a GORM tx (or vice‑versa) opens its *own* separate transaction → writes are not atomic, and a pgx connection cannot see rows written by an uncommitted GORM tx (the renter‑account / import scar, see `project_schedule_mode_ledger_feeder_gap`). Therefore a mixed flow must be converted **whole**, not per‑repo. Provisioning and invitation‑accept are mixed today (auth GORM user repo + user pgx activation/membership repos), which is precisely why #926 left them alone.

**The fix is to make every repo a flow touches speak pgx, so a single `RunInTenantTx` boundary enlists all of them.**

---

## 5. Strategy

### 5.1 Recommended: consolidate onto the user module's sqlc repos, then convert the flows

**Option A (recommended — decision confirmed 2026‑09‑19).** Delete auth's duplicate `UserRepository`/`RoleRepository` and have auth consume the **user module's** sqlc implementations. Because the coupling is execution‑context, not interface (§3.1a), this is *one implementation with two wirings*, not two implementations:

- **user module** keeps its existing wiring — user's sqlc repos on the RLS‑fenced pilot pool via `RunInTenantTx`/`RunInSystemTx` (RLS‑subject, post‑auth, tenant‑scoped). **Unchanged.**
- **auth module** constructs the *same* user sqlc repos in an **RLS‑bypass mode** — bound to `SuperPgxPool` with reads routed through `RunInSuperTx` (the Phase‑1 foundation). This serves the pre‑auth/tenant‑less reads (§3.1b) that `app_user` cannot.

Concretely this needs a small, additive change to the user sqlc repos: a bypass constructor (e.g. `NewSuperUserRepository(superPool)` / a read‑strategy the repo selects) that routes reads via `RunInSuperTx` instead of `readTenantOrSystem`, plus reconciling the three behavioral diffs from §3.1: (i) `PrimaryRole` hydration parity (bypass mode hydrates primary where auth relies on it — audit consumers first), (ii) `FindByEmailGlobal` returns all statuses in bypass mode (direct cross‑tenant query on the super pool, not the `status='active'` SECURITY DEFINER function), (iii) accept or normalize the not‑found error type. Where a typed SECURITY DEFINER function already exists and suffices (`FindAllByEmail`), keep using it; use the super pool only where no such function covers the read.

Why A:
- **Removes the duplication for good** — one set of queries/mappers/fidelity suite; the outcome the 2025 proposal intended but never reached.
- **Reuses Phase 1's `SuperPgxPool` + `RunInSuperTx`** — no new bypass mechanism; the pre‑auth reads keep working with faithful semantics (no active‑only surprise, catalog `List` sees all roles).
- **Unblocks #407** — once auth's user/role reads are the user module's pgx repos and the tx‑writers open a pgx boundary, provisioning / invitation‑accept enlist in one transaction.

Cost / risk: auth login/registration/tenant‑switch/**Casbin catalog load** are the highest‑stakes flows; the catalog `List` on an empty result is a *silent* failure (authz degrades open/closed with no error) — it MUST be covered by the `authz_reconciliation` parity oracle and an explicit "catalog non‑empty" assertion.

**Option B (fallback).** Convert auth's *own* `user_repository`/`role_repository` to sqlc on `SuperPgxPool` (the exact mechanical pattern of Phase 1) — keeping them as separate impls. Lower risk, faithful behavior, doesn't touch the user module, but **perpetuates the duplication** (two sqlc impls of the same tables), which defeats the consolidation goal. Reserve B only if Option A's bypass‑mode + parity reconciliation proves more invasive than expected. **The coupling itself (RLS‑bypass pre‑auth reads) cannot be eliminated under either option** — it is intrinsic to auth resolving identity before a tenant is known.

**Option C.** Status quo (defer). Rejected as the end state — it blocks the module's baseline reaching 0 and keeps a dual‑driver seam in the most security‑sensitive module — but is the correct *interim* posture until Phase 0 prerequisites are met.

### 5.2 Guiding rules (unchanged from the adopted policy)
- sqlc‑on‑pgx over the pilot pool; `<mod>sqlc.NewQuerier(tx)` + a `rls_bypass_lint_test`; jsonb→`json.RawMessage` overrides; hand row↔domain mappers. See `gorm-to-sqlc-migration.md`.
- Pre‑tenant‑context / cross‑tenant reads → SECURITY DEFINER functions under `RunInSystemTx`; never a bypass connection. `RETURNS TABLE(...)` functions that sqlc can't type stay as raw `tx.Query` inside `RunInSystemTx` (documented carve‑out, as in the user module).
- Whole‑flow conversion for anything transactional (tx‑writers + their repos together).

---

## 6. Phased execution plan

Each phase is its own PR, gated by `make pre-push` (compiles **both** test lanes over the curated `INTEGRATION_TEST_PACKAGES` — the gate that catches cross‑module test callers; a scoped `go build` does **not**) plus the relevant integration/e2e suites.

### Phase 0 — Prerequisites (no code migration)
- **Decide Casbin enforcement posture.** Confirm whether `AUTHZ_CASBIN_ENFORCE_ENABLED` is on in the target environment; the reconciliation must not change the enforced authz decision. Use the existing `authz_reconciliation` harness as the regression oracle before/after.
- **Unblock the provisioning e2e.** `internal/shared/integration_tests/tenant_user_provisioning_e2e_test.go` sits in a package with a historical import cycle; ensure it compiles and is in the CI list so provisioning is actually exercised. Without it, Phase 3 is under‑verified.
- **Confirm prod pilot‑pool role.** The pilot pool must `SET ROLE app_user` on the prod (Vault NOINHERIT) creds via `AfterConnect` (see `feedback_dedicated_pgx_pool_needs_afterconnect_set_role`); dev superuser masks a missing grant.
- ~~**Add an `authdb` sqlc block**~~ ✅ DONE in Phase 1 (#928) for the auth‑owned tables (sessions, otp, magic_link, passkey_*, password_reset_tokens, authorization_audit, permission_cache). `policies` is a phantom table → raw pgx, not modeled.

### Phase 1 — Auth‑owned entity repos → sqlc — ✅ DONE (PR #928, 2026‑09‑19)
Migrated `session`, `otp`, `magic_link`, `passkey_credential`, `passkey_session`, `password_reset_token`, `authorization_audit`, `permission_cache` → sqlc; `policy` → raw pgx (phantom table). **Actual wiring diverged from the original draft:** wired to the new `app.SuperPgxPool` (superuser pgx, RLS‑bypass) via `database.RunInSuperTx`, *not* the pilot pool + `app_user` — because these reads are pre‑auth/tenant‑less and app_user would return 0 rows without SECURITY DEFINER functions that don't yet exist for them. Added the `authdb` sqlc block + `authsqlc.NewQuerier` + rls‑bypass lint. Baseline 14→5. Validated: unit + guardrail + rls‑lint, session & magic_link integration round‑trips on a testcontainer, `make pre-push`.

### Phase 2 — Resolve the User/Role duplication (Option A) — the consolidation step
Grounded in §3.1. **One implementation, two wirings.**

**Phase 2a (dedup) — ✅ DONE (this PR).** **Phase 2b (tenant readers + SuperDB assessment) — pending.**

1. ✅ **RLS‑bypass mode on the user sqlc repos** (additive; `bypass` field, default false → user module unchanged): `NewSuperUserRepository`/`NewSuperRoleRepository` route reads *and* writes through `database.RunInSuperTx`. In bypass: reads always hydrate `PrimaryRole` (`withPrimary || bypass`); `FindByEmailGlobal`/`FindAllByEmail` use direct all‑tenant, all‑status queries (`GetUserByEmailGlobal`/new `ListUsersByEmail`) — no `status='active'` filter. **Bonus fix:** `permissionFromParts` now uses `strings.Split(slug,":")` (Action=`read` for `properties:read:own`) matching the domain `AfterFind` hook — the previous `SplitN(,2)` was a latent #926 bug the parity oracle exposed.
2. ✅ **Wired auth to the bypass instance & deleted the dup.** `bootstrap/modules/auth.go` builds `m.userRepo`/`m.roleRepo` from `userRepos.NewSuper*Repository(app.SuperPgxPool)`; deleted auth's `user_repository.go`/`role_repository.go` (+ the `NewAuthUserRepository`/`NewAuthRoleRepository` aliases); updated `path_reconciliation_test.go` and the non‑CI auth integration tests. Auth baseline **5 → 3**.
3. ⏳ **Phase 2b:** convert `tenant_login_reader.go`/`tenant_switch_reader.go` → thin pgx wrappers over the same SECURITY DEFINER functions on `SuperPgxPool` (driver swap only). Baseline 3 → 1 (leaving only `registration_tx_writer`, Phase 3).
4. ⏳ **Phase 2b (assessment only):** `SuperDB` (GORM) **cannot be fully retired** — it is still used by the outbox store (`application.go`), an audit log and a login read (`main.go`). Phase 2a removed only the user/role dependency on it. Retiring it entirely is a separate effort (convert outbox/audit to the pgx super pool) — out of scope here.
- ✅ **Highest‑risk item handled:** the Casbin catalog `List` at startup (`authz.StartShadow`, no tenant) returns all roles on the bypass instance; the `authz_reconciliation` prod‑wiring parity run is **100%** post‑change (it caught the `permissionFromParts` regression before merge).
- ✅ Verified: `authz_reconciliation` parity (prod‑wiring 100%, invariant‑guard divergence preserved), `role_parity` + `shared/integration_tests/user` suites, user unit tests, `make pre-push`.

### Phase 3 — Convert the mixed flows (unblocks #407)
With all repos on pgx, convert the transactional writers to a single pgx boundary (`RunInTenantTx`, repos enlist via `InTenantTx`, outbox via `SaveEventCtx`) — the exact pattern already used for `user_tx_writer` / `team_invitation_tx_writer` in #926:
- `auth/…/registration_tx_writer.go`
- `user/…/user_provisioning_tx_writer.go` (now wired with a pgx user repo → enlists)
- `user/…/events/user_event_handlers.go` `TenantCreatedHandler` → `RunInTenantTx(tenantID)` (or the pgx `BackgroundRLSRunner`, already converted)
- `user/…/interfaces/http/handlers/team_invitation_handler.go` → pgx background RLS
- Verify: provisioning e2e (from Phase 0), invitation accept/revoke e2e, both under `app_user`.

### Phase 4 — Tag cleanup
Once the module is import‑free of `gorm.io/gorm` **and** no `AutoMigrate` reads the structs, strip the inert `gorm:"…"` tags (`user/domain/role.go`, auth domain structs) in the global sweep — see `project_gorm_struct_tag_cleanup_plan`. Then the auth entries leave `gorm_infra_baseline.txt`.

---

## 7. Risks & verification

| Risk | Mitigation |
|------|------------|
| **Break login / registration** (highest stakes; pre‑tenant‑context RLS) | Phase 2's bypass instance runs on `SuperPgxPool`/`RunInSuperTx`, preserving RLS‑bypass semantics (no new SECURITY‑DEFINER dependency for the pre‑auth reads); keep the GORM `SuperDB` handle until the pgx bypass instance is proven, then retire it; the `authz_reconciliation` harness is the parity oracle; smoke every unauth flow on the populated dev DB. |
| **Casbin decision drift** | Run `authz_reconciliation` before/after each phase; the prod‑wiring run must remain 100% match. Do not change `AUTHZ_CASBIN_ENFORCE_ENABLED` as a side effect. |
| **Transaction atomicity regressions** in provisioning/invitation | Whole‑flow conversion only (Phase 3 after Phase 2); provisioning + invitation e2e; never flip a single repo in a mixed flow. |
| **Prod RLS surprise** (dev superuser masks missing grants) | Pilot pool `AfterConnect SET ROLE app_user`; run RLS‑real suites under `SetExecutionRole("app_user")`; smoke on the populated dev DB, not only testcontainers. |
| **Cross‑module test callers** (bit us on #926) | `make pre-push` before every push (compiles all test files in both lanes); grep callers repo‑wide incl `_test.go`. |
| **`RETURNS TABLE(...)` functions sqlc can't type** | Keep those specific reads as raw `tx.Query` inside `RunInSystemTx` (documented carve‑out), same as the user module. |

---

## 8. Effort & sequencing

Independent, individually shippable PRs, in order: **Phase 0 → 1 → 2 → 3 → 4.** Phase 1 is mechanical and can proceed immediately. Phase 2 is the consolidation decision point (A vs B) and the SuperDB retirement — the highest‑value, highest‑care step. Phase 3 mechanically follows once Phase 2 lands. Phase 4 is cosmetic and batched with the repo‑wide tag sweep at baseline 0.

`task #407` maps to **Phases 2–4**; the auth‑owned repos are **Phase 1**.

## 9. Open decisions for reviewers
1. ~~Option A vs B~~ **DECIDED: Option A** (2026‑09‑19). The coupling is execution‑context, not interface (§3.1a) and cannot be eliminated; the user sqlc repos already satisfy every method auth needs, so we consolidate to one implementation with an RLS‑bypass wiring for auth (§5.1). Fall back to B only if the bypass‑mode + `PrimaryRole`/`FindByEmailGlobal` reconciliation proves more invasive than a mechanical Phase‑1‑style conversion of auth's own repos.
2. **`PrimaryRole` hydration scope** — confirm which auth consumers actually read `user.PrimaryRole` (grep `\.PrimaryRole`) so the bypass mode hydrates it only where needed rather than paying the join everywhere.
3. **`FindByEmailGlobal` semantics** — Phase 2 restores auth's all‑status behavior in bypass mode; confirm no user‑module caller depends on the active‑only filter (it uses the SECURITY DEFINER function, which is unchanged).
4. **Retire the GORM `SuperDB` handle for auth** once Phase 2 lands — audit non‑repo `app.SuperDB` uses first; `SuperPgxPool` replaces it.
5. **Casbin enforcement**: confirm the target‑env `AUTHZ_CASBIN_ENFORCE_ENABLED` state so the reconciliation is decision‑neutral; the catalog‑`List` visibility (§3.1b, highest risk) is the specific thing to guard.
