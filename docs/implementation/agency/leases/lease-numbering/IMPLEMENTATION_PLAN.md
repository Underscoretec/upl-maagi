# Custom Lease Numbering Scheme — Implementation Plan

**Proposal:** `docs/proposals/agency/leases/custom-lease-numbering-scheme.md`  
**Date:** 2026-04-17  
**Status:** In Progress

---

## Overview

Implement per-tenant configurable lease numbering with token-based templates,
atomic sequence counters, versioned scheme history, and a settings UI with
live preview. The current hardcoded format (`LSE-YYYYMMDD-RAND`) becomes the
default fallback — no tenant is required to configure anything.

---

## Phase 1: Domain & Database Foundation

**Goal:** Define domain types, Goose migrations, and the number generator with full test coverage.

### 1.1 Domain Types (`internal/modules/rental/domain/lease_numbering.go`)

- `LeaseNumberingScheme` struct with GORM tags (stored in `tenant.lease_numbering_schemes`)
- `SequenceResetMode` enum (`yearly`, `monthly`, `never`)
- `DefaultLeaseNumberingScheme()` — hardcoded fallback returning `LSE-{YYYY}{MM}{DD}-{RAND}`
- `LeaseNumberGenerator` interface with `Generate(ctx, scheme, tenantID, propertyCode, unitCode) (string, error)`
- `Validate()` method on `LeaseNumberingScheme` — template must contain `{SEQ}`, `{SEQ:N}`, or `{RAND}`
- `LeaseNumberingSchemeRepository` interface

### 1.2 Number Generator (`internal/modules/rental/domain/lease_number_generator.go`)

- `TemplateLeaseNumberGenerator` — implements `LeaseNumberGenerator`
- Token resolution: `{PREFIX}`, `{YYYY}`, `{YY}`, `{MM}`, `{DD}`, `{SEQ}`, `{SEQ:N}`, `{PROP}`, `{UNIT}`, `{RAND}`
- `{SEQ}` uses padding from scheme config; `{SEQ:N}` overrides padding
- `{RAND}` generates 8 hex chars (current behavior, no DB dependency)

### 1.3 Goose Migration: Schema

File: `internal/infrastructure/database/migrations/20260417000002_create_lease_numbering.sql`

- `tenant.lease_numbering_schemes` table
- `tenant.lease_sequence_counters` table
- `lease_numbering_confirmed` column on `tenant.tenants`
- Partial index on active scheme (`WHERE replaced_at IS NULL`)

### 1.4 Goose Migration: Seed Defaults

File: `internal/infrastructure/database/migrations/20260417000003_seed_default_lease_numbering.sql`

- Insert default scheme for all existing tenants (convenience, not required)
- Idempotent (`WHERE id NOT IN (...)`)

### 1.5 Tests

- `lease_numbering_test.go` — validate template parsing, token resolution, all token types
- `lease_number_generator_test.go` — test each token, edge cases (empty prefix, padding 1-10, `{SEQ:N}` override)
- `DefaultLeaseNumberingScheme()` produces `LSE-YYYYMMDD-RAND` format
- Validation: templates without unique token rejected, prefix length limits, padding bounds

---

## Phase 2: Repository & Sequence Counter

**Goal:** Implement persistence layer with atomic sequence counter.

### 2.1 Numbering Scheme Repository (`internal/modules/rental/infrastructure/repositories/lease_numbering_repo.go`)

- `GetActiveScheme(ctx, tenantID)` — query where `replaced_at IS NULL`
- `SaveScheme(ctx, scheme)` — insert new scheme
- `ArchiveScheme(ctx, schemeID)` — set `replaced_at = NOW()`
- `ListSchemeHistory(ctx, tenantID)` — all versions ordered by `effective_from DESC`
- `NextSequenceValue(ctx, tenantID, scopeKey)` — atomic UPSERT + RETURNING
- `SetSequenceValue(ctx, tenantID, scopeKey, value)` — for starting number configuration

### 2.2 Tests

- `lease_numbering_repo_test.go` — unit tests with mock DB
- Sequence counter: concurrent access safety, auto-create on first use, scope key by reset mode

---

## Phase 3: Application Service & Lease Integration

**Goal:** Wire the generator into lease creation and import flows.

### 3.1 Numbering Service (`internal/modules/rental/application/services/lease_numbering_service.go`)

- `GetActiveScheme(ctx, tenantID)` — with fallback to `DefaultLeaseNumberingScheme()`
- `UpdateScheme(ctx, tenantID, req)` — archive old, insert new, reset confirmed flag
- `GetSchemeHistory(ctx, tenantID)` — list versions
- `PreviewScheme(ctx, req)` — generate 3 sample numbers, check collisions
- `ConfirmScheme(ctx, tenantID)` — set `lease_numbering_confirmed = true`
- `IsSchemeConfirmed(ctx, tenantID)` — check confirmation status

### 3.2 Wire into `LeaseService.CreateLease()`

- Load active scheme (with fallback)
- Pass scheme + generator to `NewLease()`
- Single place for the fallback chain

### 3.3 Wire into `NewLease()` domain function

- Accept `LeaseNumberGenerator` and `*LeaseNumberingScheme` parameters
- If generator is nil, fall back to current random format
- Update all callers: `LeaseService`, auto-renewal, import processors

### 3.4 Wire into Import Processors

- All 3 processors (`LeaseImportProcessor`, `LeaseOnboardingImportProcessor`, `LegacyComboImportProcessor`) receive the generator + scheme via service layer
- No direct changes to processor logic — they call `NewLease()` which handles it

### 3.5 Tests

- `lease_numbering_service_test.go` — service layer tests
- Update existing `lease_service_test.go` — verify scheme resolution + fallback
- Update existing `NewLease` tests — verify custom numbering
- Verify import processors still work with new parameter

---

## Phase 4: API Endpoints

**Goal:** REST API for scheme CRUD, preview, and confirmation.

### 4.1 Handler (`internal/modules/rental/presentation/handlers/lease_numbering_handler.go`)

Following `CLAUDE-API-GUIDELINES.md`:
- `GET /api/v1/tenants/current/lease-numbering` — get active scheme
- `PUT /api/v1/tenants/current/lease-numbering` — update scheme
- `GET /api/v1/tenants/current/lease-numbering/history` — version history
- `POST /api/v1/tenants/current/lease-numbering/preview` — generate samples + collision check
- `POST /api/v1/tenants/current/lease-numbering/confirm` — confirm before import

All endpoints use:
- `presentation.SendSuccessResponse()` / `presentation.SendErrorResponse()`
- Tenant ID from JWT context (`c.Get("tenant_id")`)
- User ID from JWT context (`c.Get("user_id")`)
- Swagger/OpenAPI annotations

### 4.2 DTOs (`internal/modules/rental/presentation/dto/lease_numbering_dto.go`)

- `LeaseNumberingSchemeResponse` — active scheme + preview samples
- `UpdateLeaseNumberingRequest` — template, prefix, seq_reset_mode, seq_padding, starting_number
- `PreviewLeaseNumberingRequest` — same fields
- `PreviewLeaseNumberingResponse` — samples array, conflicts array

### 4.3 Routes (`internal/modules/tenant/presentation/routes/tenant_routes.go`)

- Add lease-numbering routes under the `protected` group with `/tenants/current/` prefix

### 4.4 Tests

- `lease_numbering_handler_test.go` — HTTP handler tests
- Test all 5 endpoints with valid/invalid inputs
- Test tenant isolation (JWT context)

---

## Phase 5: Frontend — Settings UI

**Goal:** Settings page for configuring the numbering scheme with live preview.

### 5.1 Settings Component (`frontend/.../settings/LeaseNumberingSettings.vue`)

- Template builder with token dropdown + free text input
- Prefix text input (max 20 chars)
- Sequence reset dropdown: Yearly / Monthly / Never
- Padding number input (1-10)
- Starting number input (for migrations)
- Live preview section showing 3 sample numbers (calls preview API)
- Collision warnings from preview response
- Save button with confirmation dialog
- History section — collapsible list of previous schemes with effective dates

### 5.2 API Service (`frontend/.../services/leaseNumberingApi.ts`)

- `getActiveScheme()` — GET active scheme
- `updateScheme(req)` — PUT update
- `getSchemeHistory()` — GET history
- `previewScheme(req)` — POST preview
- `confirmScheme()` — POST confirm

### 5.3 Route

- Add `/settings/lease-numbering` route
- Link from settings page navigation

### 5.4 i18n

- `en/leaseNumbering.json` and `fr/leaseNumbering.json`
- All labels, descriptions, tooltips, validation messages, token descriptions

### 5.5 Tests

- Unit test for preview rendering logic

---

## Phase 6: Frontend — Import Confirmation Modal

**Goal:** One-time confirmation before first lease import.

### 6.1 Confirmation Component (`frontend/.../import/ImportConfirmNumbering.vue`)

- Modal shown before first lease import if `lease_numbering_confirmed = false`
- Shows active scheme template with 3 preview numbers
- "Change scheme" button → navigates to settings page
- "Confirm and proceed" button → calls confirm API, then continues import
- Skipped if already confirmed

### 6.2 Wire into Import Flow

- Check `isSchemeConfirmed` before processing import
- Show modal if not confirmed
- After confirmation, proceed with import normally

### 6.3 i18n

- Confirmation modal strings in both EN and FR

### 6.4 Tests

- Unit test for modal show/hide logic

---

## Implementation Order & Parallelization

```
Phase 1 (Domain + Migrations)
    │
    ├──> Phase 2 (Repository)    ──> Phase 3 (Service + Integration)
    │                                       │
    │                                       ├──> Phase 4 (API)
    │                                       │
    └───────────────────────────────────────>├──> Phase 5 (Settings UI)
                                            │
                                            └──> Phase 6 (Import Modal)
```

- **Phase 1** must complete first (domain types + DB schema)
- **Phase 2** depends on Phase 1 (needs domain types)
- **Phase 3** depends on Phase 2 (needs repository)
- **Phases 4, 5, 6** can run in parallel after Phase 3:
  - Phase 4 (API) — backend agent
  - Phase 5 (Settings UI) — frontend agent
  - Phase 6 (Import modal) — frontend agent (can share with Phase 5)

### Agent Allocation

| Phase | Agent | Dependencies |
|-------|-------|-------------|
| 1 + 2 | Backend agent A | None |
| 3 | Backend agent A | Phase 1 + 2 |
| 4 | Backend agent B | Phase 3 |
| 5 + 6 | Frontend agent | Phase 3 (for API types), Phase 4 (for API endpoints) |

---

## Verification Checklist

### Backend
- [ ] `make test` passes — all new and existing tests
- [ ] `make lint` passes
- [ ] Goose migrations apply cleanly on fresh DB
- [ ] Goose migrations are idempotent (re-runnable)
- [ ] Default fallback works with no DB rows
- [ ] Sequence counter is atomic under concurrent access
- [ ] API follows `CLAUDE-API-GUIDELINES.md` (response format, tenant isolation, error handling)
- [ ] Existing lease creation unchanged when no scheme configured
- [ ] Import processors work with new parameter

### Frontend
- [ ] `npm run type-check` passes
- [ ] `npm run lint` passes
- [ ] All UI text uses i18n (EN + FR)
- [ ] Settings page shows live preview
- [ ] Collision warnings display correctly
- [ ] Import confirmation modal appears only on first import
- [ ] Modal skipped after confirmation

### Integration
- [ ] Create lease via UI → uses active scheme
- [ ] Create lease via import → uses active scheme
- [ ] Change scheme → new leases use new format, old leases untouched
- [ ] No scheme configured → default format works
- [ ] Preview API returns valid samples
- [ ] Collision detection catches duplicates
