# Agency Onboarding - Progress Tracker

## Phase 1: Fix the Current Email Flow (Bug Fixes)

| Task | Description | Status | Notes |
|------|-------------|--------|-------|
| 1.1 | Make Frontend Base URL configurable | Done | Adapter accepts `frontendBaseURL` param; `main.go` passes `baseURL` from config; 5 tests pass |
| 1.2 | Ensure Outbox Processor bypasses RLS | Done | Changed `OutboxStore` to use `SuperDB` in `application.go:138` |
| 1.3 | Add RLS Policies for join tables | Done | Migration `20260306000001` with idempotent policy creation + goose down |
| 1.4 | Surface Email Errors (Observability) | Done | Added `email_sent` field to final log; fixed misleading "EMAIL SENT" message |
| 1.5 | Code Cleanup | Done | Renamed `agencyAdminRole` -> `agencyOwnerRole`, `findOrProvisionAdminRole` -> `findOrProvisionOwnerRole`, removed debug logs |

## Phase 2: Optional API Improvements (Non-Blocking)

| Task | Description | Status | Notes |
|------|-------------|--------|-------|
| 2.1 | Document admin_email semantics | Not Started | Swagger annotation |
| 2.2 | Add owner_email alias (optional) | Not Started | Low priority cosmetic |

## Phase 3: Self-Signup Feature Flag

| Task | Description | Status | Notes |
|------|-------------|--------|-------|
| 3.1 | Add Feature Flag to configuration | Done | Added to `FeatureFlags` struct + `feature_flags.json` |
| 3.2 | Add env var loading | Done | `SELF_SIGNUP_ENABLED` in `LoadFromEnv()` |
| 3.3 | Add helper method | Done | `IsSelfSignupEnabled()` + `Update()` case |
| 3.4 | Guard self-signup endpoint | Done | `RegisterTenant()` gates on flag; `/register` route updated |
| 3.5 | Expose feature flag via API | Not Started | `GET /api/v1/config/features` (optional) |
| 3.6 | Add feature flag tests | Done | 8 feature_flags tests + 4 tenant_handler tests, all passing |

## Phase 4: Domain Uniqueness & Soft-Delete Fixes

| Task | Description | Status | Notes |
|------|-------------|--------|-------|
| 4.1 | Fix domain uniqueness blocking recreation | Done | `ExistsByDomain` and `ExistsByDomainExcludingID` now filter out inactive tenants |
| 4.2 | Add soft-delete `DeletedAt` field to Tenant | Done | `gorm.DeletedAt` field; GORM auto-filters deleted records from all queries |
| 4.3 | Update `Deactivate()` to set `DeletedAt` | Done | Sets both `Status=inactive` and `DeletedAt` |
| 4.4 | Create migration for `deleted_at` column | Done | Migration `20260306000002` with index + backfill for existing inactive tenants |
| 4.5 | Add repository tests | Done | 5 sqlmock tests covering domain checks, soft-delete behavior |

## Phase 5: Fix Activation Email Not Sent (Transaction Visibility Bug)

| Task | Description | Status | Notes |
|------|-------------|--------|-------|
| 5.1 | Fix slug unique constraint blocking tenant recreation | Done | Migration `20260306000003` replaces plain UNIQUE with partial index `WHERE deleted_at IS NULL`; removed GORM `uniqueIndex` tags |
| 5.2 | Fix role repos not participating in RLS transaction | Done | `auth/infrastructure/repositories/role_repository.go` and `user/infrastructure/repositories/role_repository.go` changed from `r.db.WithContext(ctx)` to `database.GetDB(ctx, r.db)` so they pick up the tx from `RunInBackgroundRLSContext` |
| 5.3 | Fix permission repo not participating in RLS transaction | Done | `user/infrastructure/repositories/permission_repository_impl.go` same fix as 5.2 |
| 5.4 | Fix activation endpoint RLS violation | Done | `ActivateUser` now uses `RunInBackgroundRLSContext` with tenant ID from activation code; also added `Omit("Roles", "PrimaryRole")` to user `Update` in both auth and user repos to prevent association upserts |

**Root cause**: During tenant creation, `TenantCreatedHandler` runs within `RunInBackgroundRLSContext` which stores a transaction in context via `WithTx()`. Role provisioning (`ProvisionRoles`) creates roles within this transaction. However, the subsequent role lookup (`FindBySlug`) used `r.db.WithContext(ctx)` which ignores the transaction in context, querying on a separate DB connection that can't see uncommitted roles. All lookups returned rows:0, causing `findOrProvisionOwnerRole` to fail, rolling back the entire transaction. No user was created, no activation email was sent.

## Test Summary

| Suite | Tests | Status |
|-------|-------|--------|
| `cmd/api/bootstrap/adapters` | 5 | Pass |
| `internal/shared/config` | 8 | Pass |
| `internal/modules/tenant/presentation/handlers` | 4 new + existing | Pass |
| `internal/modules/tenant/infrastructure/repositories` | 5 | Pass |
| `internal/modules/auth/application/services` | 9 (prior session) | Pass |
| `internal/shared/presentation/middleware` | 22 (prior session) | Pass |

## Files Changed

### Modified
- `cmd/api/bootstrap/adapters/email_service_adapter.go` - Configurable `frontendBaseURL`, removed debug prints
- `cmd/api/main.go` - Pass `baseURL` to email adapter
- `cmd/api/bootstrap/application.go` - Outbox store uses `SuperDB`
- `cmd/api/bootstrap/modules/tenant.go` - Pass feature flags to tenant handler
- `internal/modules/user/application/services/user_provisioning_service.go` - Renamed variables, removed debug logs, added `email_sent` tracking
- `internal/shared/config/feature_flags.go` - Added `SelfSignupEnabled` field, env var, helper, Update case
- `configs/features/feature_flags.json` - Added `self_signup_enabled: false`
- `internal/modules/tenant/presentation/handlers/tenant_handler.go` - Added `featureFlags` field, `RegisterTenant()` method
- `internal/modules/tenant/presentation/routes/tenant_routes.go` - Public `/register` uses `RegisterTenant`
- `internal/shared/integration_tests/tenant_user_provisioning_e2e_test.go` - Updated `NewTenantHandler` call signature
- `internal/modules/tenant/domain/tenant.go` - Added `DeletedAt gorm.DeletedAt` field, updated `Deactivate()`
- `internal/modules/tenant/infrastructure/repositories/tenant_repository.go` - `ExistsByDomain`/`ExistsByDomainExcludingID` filter inactive tenants
- `internal/modules/auth/infrastructure/repositories/role_repository.go` - Use `database.GetDB(ctx, r.db)` for transaction awareness
- `internal/modules/user/infrastructure/repositories/role_repository.go` - Use `database.GetDB(ctx, r.db)` for transaction awareness
- `internal/modules/user/infrastructure/repositories/permission_repository_impl.go` - Use `database.GetDB(ctx, r.db)` for transaction awareness
- `internal/modules/user/application/services/user_provisioning_service.go` - `ActivateUser` uses `RunInBackgroundRLSContext` for RLS-aware activation
- `internal/modules/user/infrastructure/repositories/user_repository.go` - `Update` uses `Omit("Roles", "PrimaryRole")` to prevent association upserts

### Created
- `cmd/api/bootstrap/adapters/email_service_adapter_test.go` - 5 tests
- `internal/shared/config/feature_flags_test.go` - 8 tests
- `internal/modules/tenant/presentation/handlers/tenant_handler_test.go` - 4 tests
- `internal/modules/tenant/infrastructure/repositories/tenant_repository_test.go` - 5 tests
- `internal/infrastructure/database/migrations/20260306000001_add_rls_policies_user_roles_join_tables.sql` - RLS migration
- `internal/infrastructure/database/migrations/20260306000002_add_deleted_at_to_tenant_organizations.sql` - Soft-delete column + backfill
- `internal/infrastructure/database/migrations/20260306000003_fix_unique_constraints_for_soft_delete.sql` - Partial unique indexes for slug/domain
- `docs/implementation/agency/onboarding/PROGRESS.md` - This file
