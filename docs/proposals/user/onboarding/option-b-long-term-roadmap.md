# Option B: Full Single-Identity — Long-Term Roadmap

**Date:** 2026-04-30
**Prerequisite:** Option A fully shipped and stable in production (Phases 1–3e)
**Status:** Planning — not yet scheduled

---

## Goal

Remove `users.tenant_id` so that each email has exactly one user record. All tenant associations live exclusively in `tenant_memberships`. The `User` entity becomes a pure identity object — who you are is decoupled from which tenants you belong to.

## Why (Benefits Over Option A)

| Benefit | Impact |
|---------|--------|
| Single password per identity | Password changes apply everywhere — no sync needed |
| Single name/email per identity | Profile updates are global — no stale data in other tenants |
| One code path for tenant switching | Remove the dual legacy/membership fallback — cleaner codebase |
| Simplified `FindByEmail` | No tenant_id parameter needed — email is globally unique |
| Remove `FindAllByEmail` | Single record returned, tenant discovery purely via memberships |
| Smaller user table | No duplicate rows — N users instead of N×M |
| Cleaner domain model | `User` doesn't inherit `TenantID` — conceptually correct |

## Prerequisites (Must Be True Before Starting)

- [ ] Option A stable in production for 4+ weeks with no regressions
- [ ] Zero duplicate user records (Phase 3e dedup migration verified in production)
- [ ] All new multi-tenant users created via membership path (no new duplicates)
- [ ] Integration test suite covering: password login, magic link, passkey, tenant switch (all 3 paths), multi-tenant login, owner portal, renter portal
- [ ] No other major feature branches in flight that touch auth/user modules
- [ ] Production database backup taken immediately before starting

## Risk Gates

Each milestone has a **go/no-go decision point**. If any gate fails, pause and stabilize before continuing.

| Gate | Criteria |
|------|----------|
| After Milestone 1 | All existing tests pass. No auth regressions in staging. |
| After Milestone 2 | Login with all 3 auth methods works. Tenant switching works for all user types. |
| After Milestone 3 | Owner portal, renter portal, agency dashboard all load correctly for multi-tenant users. |
| After Milestone 4 | Column dropped. Full regression passes. 48h production soak with no incidents. |

---

## Milestone 1: Decouple JWT from `user.GetTenantID()` (Effort: Medium)

**Goal:** `generateTokens()` accepts `tenantID` as a parameter. No caller relies on `user.GetTenantID()` for JWT tenant resolution.

### Changes

| File | Change |
|------|--------|
| `authentication_service.go` | `generateTokens(user, tenantID)` — add parameter |
| `authentication_service.go` | `Login()` — pass tenant from selected user record or membership |
| `authentication_service.go` | `RefreshToken()` — pass tenant from session.TenantID |
| `tenant_switching_service.go` | `generateEnhancedToken()` — already uses `currentTenantID` param (no change) |
| `magic_link_service.go` | `ValidateMagicLink()` — pass tenant from `magicLink.TenantID` |
| `passkey_service.go` | `FinishLogin()` — pass tenant from `credential.TenantID` |
| `auth_event_handlers.go` | Login/logout events — pass tenant from JWT context |

### Tests
- All existing auth tests updated to pass `tenantID` to `generateTokens`
- New tests: verify JWT `tenant_id` comes from parameter, not from `user.GetTenantID()`

### Risk Gate
- `go test ./internal/modules/auth/...` — all pass
- Manual: login + switch + logout with each auth method

---

## Milestone 2: Replace `FindByEmail(email, tenantID)` with Global Lookup (Effort: Large)

**Goal:** User lookup by email no longer requires `tenantID`. `FindByEmail(email)` returns the single user record. Tenant authorization is checked via membership.

### Changes

| Area | Files | Change |
|------|-------|--------|
| Repository interface | `user/domain/repositories.go`, `auth/application/interfaces/repositories.go`, `shared/repositories/user_repository.go` | `FindByEmail(ctx, email)` — remove `tenantID` param |
| Repository impl | `user/infrastructure/repositories/user_repository.go`, `auth/infrastructure/repositories/user_repository.go` | Query by email only (no `AND tenant_id = ?`) |
| Auth service | `authentication_service.go` | `Login()` — find user by email, then check membership for tenant authorization |
| Magic link service | `magic_link_service.go` | Use `FindByEmail(email)` + verify membership for tenant |
| Invitation service | `team_invitation_service.go` | `AcceptInvitation` — `FindByEmail` without tenant scope |
| Provisioning service | `user_provisioning_service.go` | `FindByEmail` without tenant scope |
| Owner import | `owner/application/import_service.go` | Adapt user lookup |
| Email services | `magic_link_email_service.go`, `password_reset_email_service.go`, `team_invitation_email_service.go` | User language lookup by email only |
| Route adapters | `shared/presentation/routes/repository_adapters.go` | Update adapter |

### New Authorization Pattern

```go
// Before: user lookup implicitly authorized by tenant scope
user, err := repo.FindByEmail(ctx, email, tenantID)

// After: user lookup is global, authorization is explicit
user, err := repo.FindByEmail(ctx, email)
if err != nil { return ErrUserNotFound }

// Check tenant authorization via membership
membership, err := membershipRepo.FindByUserAndTenant(ctx, user.ID, tenantID)
if err != nil { return ErrNotAuthorized }
```

### Tests
- All `FindByEmail` callers updated
- New tests: verify `FindByEmail` returns single record regardless of tenant context
- New tests: verify membership check prevents unauthorized tenant access

### Risk Gate
- `go test ./internal/modules/user/... ./internal/modules/auth/...` — all pass
- Manual: login to specific tenant, verify data isolation

---

## Milestone 3: Remove `GetTenantID()` from Event Handlers (Effort: Large)

**Goal:** All 30+ event handlers get `tenantID` from the event payload, not from `user.GetTenantID()`.

### Pattern

Most event handlers follow this pattern today:
```go
user, _ := s.userRepo.FindByID(ctx, event.UserID)
tenantID := user.GetTenantID()
// Use tenantID for RLS context setup
```

After:
```go
tenantID := event.GetTenantID()  // Already available on most events
// Use tenantID for RLS context setup — no user lookup needed for tenant resolution
```

### Changes (30+ files)

All event handlers listed in the Option B file inventory (see `phase-3e-deduplication-options.md` appendix). Each handler is a ~2-line change: replace `user.GetTenantID()` with `event.GetTenantID()` or the tenant from the event payload.

### Tests
- Each handler's tests updated to verify tenant comes from event, not user
- Integration test: publish event → verify handler sets correct RLS context

### Risk Gate
- `go test ./internal/modules/...` — all pass
- Staging: trigger key workflows (payment, document generation, notifications) — verify cross-module events work

---

## Milestone 4: Drop `users.tenant_id` Column (Effort: Medium)

**Goal:** Remove the column from the database schema. `User` domain entity no longer has `TenantID`.

### Prerequisites
- Milestones 1–3 stable in production for 2+ weeks
- No code references `user.GetTenantID()` or `user.TenantID`
- All tenant resolution goes through memberships or event payloads

### Changes

| Step | File | Change |
|------|------|--------|
| 1 | Goose migration | `ALTER TABLE user_management.users DROP COLUMN tenant_id` |
| 2 | Goose migration | `ALTER TABLE user_management.users DROP COLUMN primary_role_id` |
| 3 | Goose migration | Drop `idx_users_email_tenant_unique`, create `idx_users_email_unique` on `(email)` |
| 4 | Goose migration | Update `users` RLS policy: `USING (id IN (SELECT user_id FROM tenant_memberships WHERE tenant_id = app.current_tenant()))` |
| 5 | `shared/domain/entity.go` | Either: (a) `User` stops embedding `Entity`, or (b) add `gorm:"-"` tag to `TenantID` for `User` only |
| 6 | `user/domain/user.go` | Remove `TenantID` from constructors (`NewUser`, `NewUserWithRole`, etc.) |
| 7 | `user/domain/user.go` | Remove `GetTenantID()` method override (if any) |
| 8 | RLS inventory | Update `users` row: `tenant_id: No (via membership join)` |
| 9 | Cleanup | Drop `find_user_tenant_ids_by_email()` function |
| 10 | Cleanup | Remove `FindAllByEmail` from repositories |

### Performance Consideration

The new `users` RLS policy uses a subquery:
```sql
USING (id IN (SELECT user_id FROM tenant_memberships WHERE tenant_id = app.current_tenant()))
```

This is slower than the current `tenant_id = app.current_tenant()`. Mitigations:
- `idx_memberships_tenant_id` index already exists
- The subquery is executed once per transaction (PostgreSQL caches the result within the RLS context)
- If performance is a concern, add a materialized covering index:
  ```sql
  CREATE INDEX idx_memberships_tenant_user ON tenant_memberships(tenant_id, user_id);
  ```

### Tests
- Full regression: all auth flows, all portals, all event handlers
- Performance: measure user query latency before/after

### Risk Gate
- 48h production soak with no incidents
- No degradation in p95 query latency for user-related queries

---

## Timeline Estimate

| Milestone | Effort | Calendar Time | Can Ship Independently |
|-----------|--------|---------------|:----------------------:|
| 1. Decouple JWT | 2–3 days | Week 1 | Yes |
| 2. Global FindByEmail | 3–5 days | Weeks 2–3 | Yes (after M1) |
| 3. Event handlers | 3–4 days | Weeks 3–4 | Yes (after M2) |
| 4. Drop column | 1–2 days | Week 5 | Yes (after M3 + 2w soak) |
| **Total** | **10–14 days** | **5–7 weeks** (with soak periods) | |

Each milestone can be shipped and stabilized independently. If any milestone causes issues, the remaining milestones are deferred until resolved. There is no point-of-no-return until Milestone 4 (column drop).

---

## Decision Log

| Date | Decision | Rationale |
|------|----------|-----------|
| 2026-04-28 | Option A shipped (Phases 1–3d) | Functional benefits delivered with zero schema risk |
| 2026-04-30 | Option A cleanup complete (Phase 3e) | Existing duplicates merged, 0 remaining |
| 2026-04-30 | Option B roadmap created | Long-term architectural target, not yet scheduled |
| TBD | Option B Milestone 1 start | When prerequisites are met and sprint capacity available |
