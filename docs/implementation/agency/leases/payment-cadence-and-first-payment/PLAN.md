# Lease Payment Cadence + First-Payment — Implementation Plan

**Proposal:** [../../../../proposals/agency/leases/payment-cadence-and-first-payment-configuration.md](../../../../proposals/agency/leases/payment-cadence-and-first-payment-configuration.md)
**Progress:** [PROGRESS.md](./PROGRESS.md)
**Worktree:** `/Users/seby/Projects/maagi-cadence` (branch `feat/lease-payment-cadence-and-first-payment`, cut from `main`)
**Created:** 2026-05-31
**Status:** Draft — awaiting approval before fan-out.

## Revision History

| Date | Change |
|------|--------|
| 2026-05-31 | Initial plan drafted in the cadence worktree. Four phases (BE foundation → import → FE → migration). |

---

## Scope summary

Implement the design locked in the proposal:

1. New `payment_profile` umbrella sub-object on `tenant_settings.lease_defaults` and on a new `rental.leases.settings` column.
2. New `billing_basis` enum (`advance | arrears`).
3. Extended `PaymentFrequency` enum (adds `bimonthly`, `quadrimonthly`, `semi_annually`).
4. Tenant-level `fee_catalog[]` with i18n-aware translations + reference-by-code from leases.
5. New `rental.lease_first_payments` table (1:1 with `rental.leases`), lifecycle `pending_collection | collected | waived`, RLS via `app.current_tenant()` + `FORCE`.
6. `LeaseSettingsResolver` — single service walking platform → tenant → lease.
7. Schedule generator refactored to consume `PaymentProfile`, support cadence-aware periods and billing basis.
8. Owner-statement aggregator adapted to read the effective `billing_basis` when attributing recovered rent to periods.
9. Tenant Settings UI extension (new "Lease Defaults" sub-section under the existing Accounting Settings page).
10. Lease detail UI — new "Payment terms" tab + "First Payment" panel with `pending_collection → collected` action + per-lease "Regenerate schedule" preview action.
11. Three import processors gain optional new columns; CSV references fees by catalog code; i18n-aware error messages.
12. Migration runbook for the clear + re-import rollout.

**Out of scope** (per proposal §Out of scope): `custom_interval_months`, calendar overrides, per-fee `apply_on_renewal`, `percent_of_deposit`/`percent_of_lease_value` fee kinds, partial-period proration, bulk regenerate, per-lease arrears pinning, JSONB UI editor, renter-side edit UI, advance-vs-arrears dashboard reporting, named payment profiles, JIT rent scheduling.

---

## Operating principles

- **Tests with every change.** New code must ship with passing unit tests; integration tests where there's a service or repo touchpoint. `make test-unit` + `make test-integration` clean on touched packages before phase exit.
- **DDD layering preserved.** Domain code depends on nothing module-specific. Cross-module dependencies go through ports defined in the consuming module and adapters in the producing module — same pattern as `AttributionModeProvider`, `OwnerExpenseReader`, `OwnerBalanceProvider`.
- **DB changes via Goose only.** Plain SQL preferred; `-- +goose StatementBegin/End` only when truly needed (memory: `feedback_goose_migrations`). Always rebuild binary after editing a `.sql` file.
- **RLS preserved.** New `rental.lease_first_payments` table follows project convention: `app.current_tenant()` helper + `FORCE ROW LEVEL SECURITY`. Inventory doc gets a revision row.
- **API guidelines.** Follow `CLAUDE-API-GUIDELINES.md` — `presentation.SendSuccessResponse` / `SendErrorResponseWithCode`, snake_case JSON tags, tenant + user extracted from JWT, pagination metadata inside `data`.
- **i18n on UI + import errors.** EN + FR ship together. Backend returns error codes; FE localises (memory: `feedback_backend_error_codes_not_i18n`).
- **No commit, no push by agents.** User tests locally first (memory: `feedback_no_push_before_user_tests`).
- **No co-author footer in commits** (memory: `feedback_no_coauthor_footer`).
- **Update PROGRESS.md after each phase**, marking tasks ✅ with a one-line note.

---

## Phase 1 — Backend foundation

### 1.1 — Goose migrations

| # | Task | File |
|---|------|------|
| 1.1.1 | Add nullable `settings JSONB` column to `rental.leases` (plain SQL, idempotent) | `internal/infrastructure/database/migrations/<ts>_add_settings_to_leases.sql` |
| 1.1.2 | Create `rental.lease_first_payments` table per proposal SQL spec, with RLS (`ENABLE`, `FORCE`, `tenant_isolation` policy via `app.current_tenant()`); include partial index on `(tenant_id, status) WHERE status = 'pending_collection'` | `internal/infrastructure/database/migrations/<ts>_create_lease_first_payments.sql` |
| 1.1.3 | RLS inventory doc revision bump | `docs/implementation/security/dynamic-credentials/rls-table-inventory.md` |

### 1.2 — Domain types

| # | Task | File / location |
|---|------|----------------|
| 1.2.1 | New `BillingBasis` enum (`advance`, `arrears`) + validation helper | `internal/modules/rental/domain/payment_profile.go` (new file) |
| 1.2.2 | Extend `PaymentFrequency` enum with `bimonthly`, `quadrimonthly`, `semi_annually`; add `MonthsPerPeriod()` helper | `internal/modules/rental/domain/lease_terms.go` (additive) |
| 1.2.3 | New `PaymentProfile` struct grouping `Basis`, `Frequency`, `DueDay`, `DueDayOverflow`, `FirstPayment` | `payment_profile.go` (same file) |
| 1.2.4 | New `FirstPaymentConfig` struct (`DepositMonths`, `PrepaidRentMonths *int` — nil means cadence-derived, `FeeCodes []string`) | same |
| 1.2.5 | Platform defaults constants block (`DefaultPaymentProfile()`) | `internal/modules/rental/domain/lease_defaults.go` (new) |
| 1.2.6 | New `LeaseFirstPayment` aggregate with `pending_collection | collected | waived` state machine + transition methods (`MarkCollected`, `Waive`) + invariants | `internal/modules/rental/domain/lease_first_payment.go` (new) |
| 1.2.7 | Lease activation gate: `Lease.Activate()` checks the linked `LeaseFirstPayment.Status != pending_collection` (via injected reader port) | `internal/modules/rental/domain/lease.go` (additive method or guard) |
| 1.2.8 | Domain tests for every type — BillingBasis enum validation, PaymentFrequency.MonthsPerPeriod, PaymentProfile zero-value, FirstPayment state transitions (happy + invalid) | `*_test.go` files alongside |

### 1.3 — Tenant settings extension

| # | Task | File |
|---|------|------|
| 1.3.1 | Add `LeaseDefaults` field to `TenantSettings` (JSONB sub-object on `tenant.organizations.settings`) — struct with `PaymentProfile` + `FeeCatalog []CatalogFee` | `internal/modules/tenant/domain/tenant.go` |
| 1.3.2 | `CatalogFee` struct (`Code`, `Translations map[string]string`, `DefaultAmount Money`, `DefaultKind`) + validation | same |
| 1.3.3 | Tenant repository methods: `GetLeaseDefaults(ctx, tenantID)`, `UpdateLeaseDefaults(ctx, tenantID, defaults)` | `internal/modules/tenant/domain/repositories.go` + impl in `infrastructure/repositories/tenant_repository.go` |
| 1.3.4 | Domain seeds for default `FeeCatalog` (agency_fee, inventory_fee, commission) with FR + EN translations | platform-default helper called from migration or runtime initialiser |

### 1.4 — Lease repository

| # | Task | File |
|---|------|------|
| 1.4.1 | Add `Settings JSONB` field to `Lease` struct + GORM tag | `internal/modules/rental/domain/lease.go` |
| 1.4.2 | Repo methods round-trip the JSONB; defensive on null | `internal/modules/rental/infrastructure/repositories/lease_repository.go` |
| 1.4.3 | New `LeaseFirstPaymentRepository` interface + impl (Create, GetByLeaseID, Update with optimistic lock) | new file under `repositories/` |
| 1.4.4 | Repo tests (sqlmock or testcontainer per existing pattern) | `*_test.go` |

### 1.5 — LeaseSettingsResolver

| # | Task | File |
|---|------|------|
| 1.5.1 | New service `LeaseSettingsResolver.Resolve(ctx, tenantID, leaseID) → EffectiveLeaseSettings` — walks platform → tenant → lease, returns merged `PaymentProfile` + resolved `FeeCatalog[]` | `internal/modules/rental/application/services/lease_settings_resolver.go` (new) |
| 1.5.2 | Cadence-derived `prepaid_rent_months` logic — if nil in profile, derive from `Frequency.MonthsPerPeriod()` | inside resolver |
| 1.5.3 | Snapshot helper `BuildFirstPaymentSnapshot(profile, leaseRent, locale)` — resolves fee codes via catalog, computes amounts (fixed vs percent_of_monthly_rent), returns JSON-ready snapshot | same file or sibling |
| 1.5.4 | Resolver unit tests — platform-only, tenant-override, lease-override, fee snapshot resolution (incl. unknown-code error), cadence-derived prepaid for each frequency | `*_test.go` |

### 1.6 — Schedule generator refactor

| # | Task | File |
|---|------|------|
| 1.6.1 | New `EffectiveSchedule.NextDueDate(profile PaymentProfile, lastDueDate time.Time)` — replaces today's hard-coded monthly logic | `internal/modules/rental/domain/effective_schedule.go` (new) |
| 1.6.2 | Refactor `LeaseService.generatePaymentSchedule` to take `PaymentProfile` and use cadence + basis to compute due dates | `lease_service.go` |
| 1.6.3 | Adjust schedule start point: recurring schedule begins at `lease_start + prepaid_rent_months × cadence_interval`, rolled to `due_day` per overflow policy | same |
| 1.6.4 | Backwards-compat: `LeaseTerms.GetNextPaymentDate` becomes a thin wrapper invoking `EffectiveSchedule.NextDueDate` with monthly+arrears defaults | `lease_terms.go` |
| 1.6.5 | Generator tests covering every cadence × basis × overflow combination (matrix table-driven) | `*_test.go` |

### 1.7 — First-payment service + REST

| # | Task | File |
|---|------|------|
| 1.7.1 | `LeaseFirstPaymentService` — `Create(leaseID, snapshot)`, `MarkCollected(id, paymentMethod, ref, notes)`, `Waive(id, reason)`, `GetByLease(leaseID)` | `internal/modules/rental/application/services/lease_first_payment_service.go` (new) |
| 1.7.2 | Service creates the row at lease-creation time (called from `LeaseService.Create`) using `BuildFirstPaymentSnapshot` | wiring inside `LeaseService.Create` |
| 1.7.3 | REST handler — `GET /api/v1/rental/leases/:lease_id/first-payment`, `PATCH /api/v1/rental/leases/:lease_id/first-payment` (single endpoint, action in body: `{action: "collect"\|"waive", payment_method?, payment_reference?, notes?}`). PATCH-with-action per project convention (see [feedback_api_no_action_verbs](memory)); validate action field first, dispatch to service method. | `internal/modules/rental/presentation/handlers/lease_first_payment_handler.go` (new) |
| 1.7.4 | Routes registered under existing `rental.Group("/leases")` block in `internal/modules/rental/presentation/routes/rental_routes.go` | |
| 1.7.5 | DTO types with snake_case JSON tags; standard wrapper helpers | `internal/modules/rental/presentation/dto/lease_first_payment_dto.go` |
| 1.7.6 | Handler + service tests | `*_test.go` |

### 1.8 — Lease activation gate

| # | Task | File |
|---|------|------|
| 1.8.1 | `LeaseService.Activate` reads `LeaseFirstPaymentService.GetByLease` and rejects if `pending_collection`. Error code: `LEASE_FIRST_PAYMENT_NOT_COLLECTED`. | `lease_service.go` |
| 1.8.2 | i18n-aware error code mapped to FR/EN in FE error catalog | locale files |
| 1.8.3 | Service test covering the rejection + activation success after `MarkCollected` | `*_test.go` |

### 1.9 — Tenant lease-defaults API

| # | Task | File |
|---|------|------|
| 1.9.1 | Extend existing `PATCH /api/v1/tenants/current/accounting-settings` OR add a sibling `PATCH /api/v1/tenants/current/lease-defaults` — decide at implementation time based on what's cleaner | `internal/modules/tenant/presentation/handlers/...` |
| 1.9.2 | Validation: enum values valid, fee codes unique, due_day 1..31, etc. | inside handler |
| 1.9.3 | Handler tests covering success + each validation error with i18n error codes | `*_test.go` |

### 1.10 — Owner-statement aggregator adaptation

| # | Task | File |
|---|------|------|
| 1.10.1 | Aggregator reads effective `PaymentProfile.Basis` per lease via a new `LeaseBillingBasisProvider` port (consuming module: owner; adapter in rental) | `internal/modules/owner/application/services/aggregator/owner_statement_aggregator.go` |
| 1.10.2 | Period attribution function: for `arrears` leases, payment paid on `due_date` covers the prior period; for `advance`, it covers the current period | inside aggregator |
| 1.10.3 | Synthetic recovered-rent rows for prepaid months (one row per covered month from the first-payment snapshot) | aggregator helper |
| 1.10.4 | Cross-path consistency test extended to cover advance + arrears scenarios | `cross_path_consistency_test.go` |

### 1.11 — Phase 1 bookkeeping

| # | Task |
|---|------|
| 1.11.1 | `make test-unit` + `make test-integration` clean on touched packages (rental, tenant, owner) |
| 1.11.2 | OpenAPI bump: new endpoints + updated request schemas; CHANGELOG entry; version bump |
| 1.11.3 | RLS inventory rev bumped, all new fields documented |

---

## Phase 2 — Import integration

### 2.1 — CSV column additions (all three processors)

| # | Task | File |
|---|------|------|
| 2.1.1 | Add columns: `billing_basis`, `payment_due_day` (alias for existing `payment_day`), `payment_frequency`, `deposit_months`, `prepaid_rent_months`, `first_payment_fees` (pipe-separated catalog codes) | `internal/modules/import/*/lease_import_processor.go`, `lease_onboarding_import_processor.go`, `legacy_combo_import_processor.go` |
| 2.1.2 | Validation: enum values for basis + frequency; `due_day` 1..31 (widen from 1..28); empty `prepaid_rent_months` → cadence-derived; unknown fee codes → i18n-aware error message | inside each processor |
| 2.1.3 | Conflicting columns warning: if both `security_deposit` and `deposit_months` set → `deposit_months` wins, emit `ImportWarning` | shared helper |
| 2.1.4 | Snapshot the first-payment composition at import time via `BuildFirstPaymentSnapshot` | inside each processor |

### 2.2 — Sample data + templates

| # | Task | File |
|---|------|------|
| 2.2.1 | `SampleData []map[string]string` in each processor's `GetTemplate()` gains the new columns with concrete values demonstrating the feature | each processor |
| 2.2.2 | Downloaded CSV sample is verified end-to-end (download → edit → re-upload → assert lease created with expected profile + first-payment row) | integration test |

### 2.3 — i18n error catalog

| # | Task | File |
|---|------|------|
| 2.3.1 | New error codes: `LEASE_IMPORT_INVALID_BILLING_BASIS`, `LEASE_IMPORT_INVALID_FREQUENCY`, `LEASE_IMPORT_INVALID_DUE_DAY`, `LEASE_IMPORT_UNKNOWN_FEE_CODE`, `LEASE_IMPORT_DEPOSIT_CONFLICT` | error code constants in import module |
| 2.3.2 | FE locale entries for EN + FR for each new code; per-tenant catalog list is interpolated into the "unknown fee code" message | `src/locales/enhanced/{en,fr}/import.json` |

### 2.4 — Phase 2 bookkeeping

| # | Task |
|---|------|
| 2.4.1 | Unit tests per processor for each new column + each error path |
| 2.4.2 | Integration test: full import round-trip with the v2 sample CSV |

---

## Phase 3 — Frontend

### 3.1 — Tenant Settings: Lease Defaults sub-section

| # | Task | File |
|---|------|------|
| 3.1.1 | Extend existing Accounting Settings page with a new "Lease Defaults" sub-section (collapsible card) | `frontend/maagi-ui/src/features/settings/views/AccountingSettings.vue` (or its sibling) |
| 3.1.2 | Payment Profile editor — basis dropdown, frequency dropdown, due_day input, due_day_overflow dropdown, first-payment block (deposit_months, prepaid_rent_months, fee_codes multi-select) | new component `LeaseDefaultsEditor.vue` |
| 3.1.3 | Fee Catalog editor — list view + add/edit/delete fee entries (code, translations FR+EN, default_amount, default_kind) | new component `FeeCatalogEditor.vue` |
| 3.1.4 | API service adapter for `GET`/`PATCH` lease-defaults | extend `tenantSettingsService.ts` |
| 3.1.5 | i18n EN + FR for all new labels, tooltips, validation messages | new namespace `settings.leaseDefaults.*` |

### 3.2 — Lease detail: Payment terms tab

| # | Task | File |
|---|------|------|
| 3.2.1 | New "Payment terms" tab on the lease detail page | `frontend/maagi-ui/src/features/leases/views/LeaseDetailView.vue` |
| 3.2.2 | Field editor showing effective values with `(default)` chips on inherited fields; explicit override toggle per field | new component `LeasePaymentTermsTab.vue` |
| 3.2.3 | "Regenerate schedule" preview action — opens a modal showing the diff (rows added / removed / shifted); write mode deferred per D6 | new component `RegenerateSchedulePreviewModal.vue` |
| 3.2.4 | Save flow PATCHes `lease.settings.payment_profile` with the sparse override | extend `leaseService.ts` |

### 3.3 — Lease detail: First Payment panel

| # | Task | File |
|---|------|------|
| 3.3.1 | New "First Payment" panel on the lease detail page showing snapshot lines (deposit, prepaid rent, fees) + total + status badge | new component `LeaseFirstPaymentPanel.vue` |
| 3.3.2 | "Record collection" action — opens modal capturing payment method + reference + notes; `PATCH /api/v1/rental/leases/:id/first-payment` with body `{action: "collect", payment_method, payment_reference?, notes?}` | new component `RecordFirstPaymentModal.vue` |
| 3.3.3 | "Waive" action — confirms + `PATCH /api/v1/rental/leases/:id/first-payment` with body `{action: "waive", notes}` | inline in panel |
| 3.3.4 | Lease activation button disabled with explanatory tooltip while first-payment is `pending_collection` | `LeaseDetailView.vue` |
| 3.3.5 | Component unit tests (panel renders, collect modal submits, status transitions update UI) | `*.spec.ts` |

### 3.4 — Phase 3 bookkeeping

| # | Task |
|---|------|
| 3.4.1 | `npx vue-tsc --noEmit` clean |
| 3.4.2 | `npm run test:unit` passes for new specs |
| 3.4.3 | Route count guard — `grep -c "name:" src/router/index.ts` must not decrease (memory: `feedback_router_regression`) |
| 3.4.4 | i18n EN + FR ship together; no missing-key warnings on the new pages |

---

## Phase 4 — Migration runbook + validation

### 4.1 — Runbook

| # | Task | File |
|---|------|------|
| 4.1.1 | Operations runbook documenting the clear + re-import procedure (per-tenant), including the SQL to write `tenant_settings.lease_defaults` with seeded `fee_catalog`, the tables to truncate (`rental.lease_first_payments`, `rental.rent_payments`, `rental.leases`), and the re-import order | `docs/operations/lease-cadence-rollout-runbook.md` (new) |
| 4.1.2 | Pre-rollout checklist (DB snapshot, off-peak window, dry-run on staging) | inside runbook |
| 4.1.3 | Rollback plan (restore snapshot, revert binary) | inside runbook |

### 4.2 — Smoke validation

| # | Task |
|---|------|
| 4.2.1 | Backend smoke: create lease via API with each cadence + basis combination, verify first-payment row created, verify schedule generated starts at correct offset |
| 4.2.2 | Frontend smoke: tenant operator changes lease defaults; new lease inherits; existing lease overrides via Payment Terms tab; first-payment collection flow works |
| 4.2.3 | Import smoke: download v2 sample CSV, edit, re-upload, verify all imported leases have correct profile + first-payment snapshot |
| 4.2.4 | Realtime smoke: record a rent payment on an advance lease vs an arrears lease, verify owner statement attributes the payment to the correct period |

### 4.3 — Phase 4 bookkeeping

| # | Task |
|---|------|
| 4.3.1 | Final `make test-unit` + `make test-integration` clean on full repo (pre-existing failures documented but not yours) |
| 4.3.2 | Final `vue-tsc --noEmit` + `npm run test:unit` clean |
| 4.3.3 | PROGRESS.md marked Done with summary |

---

## Agent fan-out plan

| Wave | Agent | Scope | Depends on |
|------|-------|-------|------------|
| 1A | `backend-api-architect` | Phase 1.1 (Goose migrations + RLS doc) | none |
| 1B | `backend-api-architect` | Phase 1.2 + 1.5 (domain types + LeaseSettingsResolver) | 1A |
| 1C | `backend-api-architect` | Phase 1.3 + 1.4 (tenant settings extension + lease repo + lease_first_payment repo) | 1B |
| 1D | `backend-api-architect` | Phase 1.6 + 1.7 + 1.8 (schedule generator refactor + first-payment service + activation gate) | 1B + 1C |
| 1E | `backend-api-architect` | Phase 1.9 (tenant lease-defaults API) + 1.10 (aggregator adaptation) | 1C + 1D |
| 1F | orchestrator | Phase 1.11 bookkeeping (test sweep, OpenAPI, RLS doc verify) | 1A–1E |
| 2 | `backend-api-architect` | Phase 2 (all three import processors + sample data + i18n catalog) | Phase 1 done |
| 3 | `vue-frontend-architect` | Phase 3 (Lease Defaults editor + Payment Terms tab + First Payment panel + tests + i18n) | Phase 1 done |
| 4 | orchestrator | Phase 4 (runbook + smoke walk-through + final bookkeeping) | Phases 1–3 done |

Waves 1A → 1B → 1C are strictly sequential. 1D and 1E can run in parallel after 1C lands. Phases 2 and 3 are independent of each other (can run in parallel once Phase 1 ships).

Each agent reports: files modified, test counts, pre-existing failures observed, anything punted. Progress tracker updated after each wave.

---

## Risks and mitigations

| Risk | Mitigation |
|------|------------|
| Schedule generator refactor breaks existing leases | Backwards-compat shim — `LeaseTerms.GetNextPaymentDate` still works for callers that don't pass a profile; matrix-table tests cover every cadence × basis × overflow combination before the old path is removed |
| Cross-module port (`LeaseBillingBasisProvider`) creates import cycle | Define interface in owner domain; adapter in rental; wire via bootstrap setter (same pattern as `AttributionModeProvider`, `OwnerExpenseReader`) |
| Catalog code unknown at import time | Validate codes against tenant catalog before processing rows; emit i18n-aware error message listing valid codes |
| Lease activation gate triggers on legacy leases (created before this feature) | The gate only fires when a `lease_first_payments` row exists. Legacy leases have no row → no gate. Only new leases (post-rollout, post-re-import) carry the gate. |
| Tenant operator deletes a fee code from the catalog while leases reference it | The fee snapshot is frozen on lease creation (per Q3), so deleted codes don't break existing leases. New leases that try to reference deleted codes fail at creation with `UNKNOWN_FEE_CODE`. |
| Cross-currency arithmetic on cadence-derived prepaid (e.g. lease in EUR but tenant default in XOF) | Resolver validates currency match at lease creation; rejects with `LEASE_CURRENCY_MISMATCH` if any |
| Migration data loss | Pre-rollout DB snapshot mandatory in the runbook; rollback plan tested on staging first |

---

## Acceptance signal for implementation done

1. All four phases marked ✅ in PROGRESS.md.
2. `make test-unit` + `make test-integration` green on touched packages.
3. `vue-tsc --noEmit` + `npm run test:unit` clean.
4. Migration runbook reviewed by user + dry-run on staging completed.
5. End-to-end smoke walkthrough completed by user in browser for: tenant default change, lease create with inherited defaults, per-lease override, first-payment collect, full re-import via the v2 CSV.
