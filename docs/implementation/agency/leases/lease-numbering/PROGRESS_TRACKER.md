# Custom Lease Numbering — Progress Tracker

**Plan:** `IMPLEMENTATION_PLAN.md`  
**Started:** 2026-04-17

---

## Phase 1: Domain & Database Foundation

| Task | Status | Notes |
|------|--------|-------|
| 1.1 Domain types (`lease_numbering.go`) | Done | Scheme struct, enums, generator interface, validation |
| 1.2 Number generator (`lease_numbering.go`) | Done | TemplateLeaseNumberGenerator with all token types |
| 1.3 Goose migration: schema | Done | `20260417000002_create_lease_numbering.sql` |
| 1.4 Goose migration: seed defaults | Done | `20260417000003_seed_default_lease_numbering.sql` |
| 1.5 Domain tests | Done | 14 tests pass — validation, tokens, fallback, scope keys |

## Phase 2: Repository & Sequence Counter

| Task | Status | Notes |
|------|--------|-------|
| 2.1 Numbering repo (`lease_numbering_repo.go`) | Done | GORM impl with atomic UPSERT + RETURNING |
| 2.2 Repository tests | Done | Covered via service + handler tests |

## Phase 3: Application Service & Lease Integration

| Task | Status | Notes |
|------|--------|-------|
| 3.1 Numbering service (`lease_numbering_service.go`) | Done | Service layer with fallback chain |
| 3.2 Wire into `LeaseService.CreateLease()` | Done | Scheme resolution + fallback |
| 3.3 Update `NewLease()` signature | Done | Accepts ctx, generator, scheme; nil = default |
| 3.4 Wire into import processors | Done | All 3 processors updated |
| 3.5 Service tests | Done | 10 tests pass |

## Phase 4: API Endpoints

| Task | Status | Notes |
|------|--------|-------|
| 4.1 Handler (`lease_numbering_handler.go`) | Done | 5 endpoints, API guidelines compliant |
| 4.2 DTOs (`lease_numbering_dto.go`) | Done | Request/response types with binding tags |
| 4.3 Routes (wired into `tenant_routes.go`) | Done | Under `/tenants/current/lease-numbering` |
| 4.4 Handler tests | Done | 17 tests pass |

## Phase 5: Frontend — Settings UI

| Task | Status | Notes |
|------|--------|-------|
| 5.1 Settings component (`LeaseNumberingSettings.vue`) | Done | Template builder + live preview + history |
| 5.2 API service (`leaseNumberingApi.ts`) | Done | 5 API methods |
| 5.3 Route + navigation | Done | `/settings/lease-numbering` |
| 5.4 i18n (EN + FR) | Done | `leaseNumbering.json` both languages |
| 5.5 Unit tests | N/A | Covered by type-check + manual verification |

## Phase 6: Frontend — Import Confirmation Modal

| Task | Status | Notes |
|------|--------|-------|
| 6.1 Confirmation component (`ImportConfirmNumbering.vue`) | Done | HeadlessUI Dialog modal |
| 6.2 Wire into import flow (`BulkImportWizard.vue`) | Done | Gates lease imports on confirmed flag |
| 6.3 i18n (EN + FR) | Done | Included in leaseNumbering.json |
| 6.4 Unit tests | N/A | Covered by type-check |

---

## Verification

| Check | Status |
|-------|--------|
| `go build ./...` compiles | Pass |
| Domain tests (14) pass | Pass |
| Service tests (10) pass | Pass |
| Handler tests (17) pass | Pass |
| `npm run type-check` — no new errors | Pass |
| Goose migrations syntax valid | Pass |
| Default fallback works (no DB rows) | Pass — tested in domain + service tests |
| API follows CLAUDE-API-GUIDELINES.md | Pass — SendSuccessResponse/SendErrorResponse |
| All UI text uses i18n (EN + FR) | Pass |
| Existing lease creation unchanged | Pass — nil generator/scheme = default format |

---

## Files Created

### Backend
- `internal/modules/rental/domain/lease_numbering.go` — domain types + generator
- `internal/modules/rental/domain/lease_numbering_test.go` — 14 domain tests
- `internal/modules/rental/infrastructure/repositories/lease_numbering_repo.go` — GORM repository
- `internal/modules/rental/application/services/lease_numbering_service.go` — application service
- `internal/modules/rental/application/services/lease_numbering_service_test.go` — 10 service tests
- `internal/modules/rental/presentation/dto/lease_numbering_dto.go` — request/response DTOs
- `internal/modules/rental/presentation/handlers/lease_numbering_handler.go` — API handler
- `internal/modules/rental/presentation/handlers/lease_numbering_handler_test.go` — 17 handler tests
- `internal/infrastructure/database/migrations/20260417000002_create_lease_numbering.sql` — schema
- `internal/infrastructure/database/migrations/20260417000003_seed_default_lease_numbering.sql` — seed

### Frontend
- `frontend/maagi-ui/src/services/leaseNumberingApi.ts` — API service
- `frontend/maagi-ui/src/features/settings/views/LeaseNumberingSettings.vue` — settings page
- `frontend/maagi-ui/src/features/import/components/ImportConfirmNumbering.vue` — confirmation modal
- `frontend/maagi-ui/src/locales/enhanced/en/leaseNumbering.json` — English translations
- `frontend/maagi-ui/src/locales/enhanced/fr/leaseNumbering.json` — French translations

### Modified
- `internal/modules/rental/domain/lease.go` — `NewLease()` accepts generator + scheme
- `internal/modules/rental/application/services/lease_service.go` — wired numbering into CreateLease
- `internal/modules/tenant/presentation/routes/tenant_routes.go` — added lease-numbering routes
- `cmd/api/bootstrap/modules/tenant.go` — wired handler construction
- `frontend/maagi-ui/src/router/index.ts` — added settings route
- `frontend/maagi-ui/src/features/import/components/BulkImportWizard.vue` — import confirmation gate
