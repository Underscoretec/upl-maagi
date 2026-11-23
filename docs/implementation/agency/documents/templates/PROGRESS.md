# Progress Tracker: Template Versioning & System Tenant (Approach 3)

**Started**: 2026-03-19
**Status**: Complete

---

## Phase 1: Domain Layer Changes

| Task | Status | Notes |
|------|--------|-------|
| 1.1 Add `SystemTenantID` constant | Done | `internal/shared/domain/constants.go` |
| 1.2 Update `template.go` — `SetActiveVersion()` | Done | Replaces `PublishVersion()`, assigns version number |
| 1.3 Update `template_version.go` — idempotent `Publish()` | Done | Returns nil instead of error for already-published |
| 1.4 Domain unit tests | Done | 12 tests: 5 SetActiveVersion + 4 NewTemplate + 3 Publish |

## Phase 2: Infrastructure Layer Changes

| Task | Status | Notes |
|------|--------|-------|
| 2.1 Fix GORM `default:1` → `default:0` | Done | `template_repository.go` line 37 |
| 2.2 Update repository queries for system tenant ID | Done | FindByID, List, GetDefault, Update — 4 methods |
| 2.3 Update `document_generation_service.go` version resolution | Done | 3 call sites use `CurrentVersionID` with `GetLatestPublished` fallback |

## Phase 3: Service Layer Changes

| Task | Status | Notes |
|------|--------|-------|
| 3.1 Update `template_service.go` — PublishVersion, Rollback, guards | Done | 6 immutability guards simplified, rollback is pointer op |
| 3.2 Add `SetActiveVersion()` to `TemplateService` | Done | Validates ownership, system protection, published status |
| 3.3 Service-level tests | Done | 6 tests: SetActiveVersion (4), Rollback (1), PublishVersion (1) |

## Phase 4: Command & HTTP Handler Layer

| Task | Status | Notes |
|------|--------|-------|
| 4.1 Create `SetActiveVersionCommand` + handler | Done | `set_active_version_command.go` |
| 4.2 Add `SetActiveVersion` HTTP handler | Done | `PUT /templates/:id/active-version` |
| 4.3 Update routes | Done | New route registered |
| 4.4 Wire in bootstrap | Done | `documents.go` wires handler + route |

## Phase 5: Database Migration

| Task | Status | Notes |
|------|--------|-------|
| 5.1 Create versioning fix migration | Done | `20260319000001_fix_template_versioning.sql` — fixes default, v2 bug, syncs versions, migrates NULL tenant_id, updates RLS |

## Phase 6: Frontend Changes

| Task | Status | Notes |
|------|--------|-------|
| 6.1 Update `documentTemplatesApi.ts` | Done | Added `setActiveVersion()`, updated rollback types, added `current_version_id` |
| 6.2 Update `useTemplateManagement.ts` | Done | Added `setActiveVersion()` composable method |
| 6.3 Update `TemplateVersionHistory.vue` | Done | "Active" badge via `activeVersionId` prop, "Use this version" button |
| 6.4 Update `TemplateRollbackDialog.vue` | Done | Version picker dropdown replaces number input |
| 6.5 Update `TemplateManagementView.vue` | Done | Wires `set-active-version` event, passes props |
| 6.6 Update i18n files (en + fr) | Done | Added `active`, `useThisVersion`, `useThisVersionConfirm`, `activateSuccess` |

---

## Verification Results

| Check | Result |
|-------|--------|
| `go test ./internal/modules/documents/domain/...` | 28 tests pass |
| `go test ./internal/modules/documents/application/services/...` | 6 new + existing pass |
| `go build ./internal/modules/documents/...` | Clean |
| `go build ./cmd/api/...` | Clean |
| `npx vue-tsc --noEmit` (frontend) | Clean |

## Files Changed (21 total)

| # | File | Action |
|---|------|--------|
| 1 | `internal/shared/domain/constants.go` | **New** |
| 2 | `internal/modules/documents/domain/template.go` | **Modified** |
| 3 | `internal/modules/documents/domain/template_version.go` | **Modified** |
| 4 | `internal/modules/documents/domain/template_test.go` | **New** |
| 5 | `internal/modules/documents/domain/template_version_test.go` | **New** |
| 6 | `internal/modules/documents/infrastructure/repositories/template_repository.go` | **Modified** |
| 7 | `internal/modules/documents/application/services/document_generation_service.go` | **Modified** |
| 8 | `internal/modules/documents/application/services/template_service.go` | **Modified** |
| 9 | `internal/modules/documents/application/services/template_service_test.go` | **New** |
| 10 | `internal/modules/documents/application/commands/set_active_version_command.go` | **New** |
| 11 | `internal/modules/documents/interfaces/http/template_handler.go` | **Modified** |
| 12 | `internal/modules/documents/interfaces/http/routes.go` | **Modified** |
| 13 | `cmd/api/bootstrap/modules/documents.go` | **Modified** |
| 14 | `internal/infrastructure/database/migrations/20260319000001_fix_template_versioning.sql` | **New** |
| 15 | `frontend/maagi-ui/src/services/documentTemplatesApi.ts` | **Modified** |
| 16 | `frontend/maagi-ui/src/features/documents/composables/useTemplateManagement.ts` | **Modified** |
| 17 | `frontend/maagi-ui/src/features/documents/components/TemplateVersionHistory.vue` | **Modified** |
| 18 | `frontend/maagi-ui/src/features/documents/components/TemplateRollbackDialog.vue` | **Modified** |
| 19 | `frontend/maagi-ui/src/features/documents/views/TemplateManagementView.vue` | **Modified** |
| 20 | `frontend/maagi-ui/src/locales/enhanced/en/documents.json` | **Modified** |
| 21 | `frontend/maagi-ui/src/locales/enhanced/fr/documents.json` | **Modified** |
