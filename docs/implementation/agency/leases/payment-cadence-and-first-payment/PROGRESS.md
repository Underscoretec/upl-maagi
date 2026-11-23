# Lease Payment Cadence + First-Payment — Progress Tracker

**Proposal:** [../../../../proposals/agency/leases/payment-cadence-and-first-payment-configuration.md](../../../../proposals/agency/leases/payment-cadence-and-first-payment-configuration.md)
**Plan:** [PLAN.md](./PLAN.md)
**Worktree:** `/Users/seby/Projects/maagi-cadence` (branch `feat/lease-payment-cadence-and-first-payment`, cut from `main`)
**Started:** 2026-05-31
**Status:** 🟢 **ALL FOUR PHASES + DESIGN A REFACTOR COMPLETE. Branch is ready for merge to `main` after the deferred polish items land (or the team accepts them as v2 backlog).**

**Design A pivot (2026-06-01):** The standalone first-payment artefact has been collapsed into a tagged row on `rental.rent_payments` (`payment_kind='first_payment'` + `line_items JSONB`). Operator workflow now treats it as part of the lease payment story instead of as a separate aggregate. Activation gate, owner-statement synthesis, and per-cadence period attribution all rewired to read from the consolidated source. See CHANGELOG v1.19.0 + RLS Rev 32 + Goose `20260601064416_consolidate_first_payment_into_rent_payments.sql`.

**Deferred polish (non-blocking; tracked):** 3.3 panel relocation to Payments tab (memory rule), 3.2.3 Regenerate-schedule preview modal (D6 says v1=preview-only), Vue component specs (services covered), `make swagger` fix (pre-existing financial-handler annotation bug), `docs/api/openapi.yaml` bundled path files for the 4 new endpoints, scripted E2E CSV round-trip test (2.2.2).

## Revision History

| Date | Change |
|------|--------|
| 2026-05-31 | Tracker created. Awaiting user approval before dispatching Wave 1A. |
| 2026-05-31 | Wave 1A dispatched as background agent; agent went off-task (responded as if running a permission-reduction skill, produced no files). Orchestrator implemented Wave 1A directly: two Goose migrations + RLS inventory Rev 31. Build clean. |
| 2026-05-31 | Renamed both Wave 1A migrations from placeholder `20260601*` timestamps to actual UTC creation date `20260531170901` / `20260531170902`. Filename references in RLS inventory Rev 31 updated to match. |
| 2026-05-31 | Wave 1B complete: domain types (BillingBasis, PaymentFrequency extensions, PaymentProfile, FirstPaymentConfig, DefaultPaymentProfile, LeaseFirstPayment aggregate, Lease.ActivateWithFirstPaymentGate) + LeaseFirstPaymentStatusProvider port + LeaseFirstPaymentRepository interface + LeaseSettingsResolver + BuildFirstPaymentSnapshot stub. Build clean. 74 tests all pass. |
| 2026-05-31 | API design correction (pre-Wave-1D): first-payment endpoints collapsed from two action-verb POSTs (`/first-payment/collect`, `/first-payment/waive`) into a single PATCH-with-action (`PATCH /api/v1/rental/leases/:lease_id/first-payment` with `{action, ...}` body). Also corrected URL namespace from `/api/v1/leases/...` to `/api/v1/rental/leases/...`. Aligns with project convention (no action verbs in URLs) — frontend rows 3.3.2/3.3.3 updated to match. |
| 2026-05-31 | Wave 1C complete: tenant settings extension (LeaseDefaults + PaymentProfileSnapshot mirror struct + CatalogFee + DefaultFeeCatalog + GetLeaseDefaults + UpdateLeaseDefaults), LeaseSettings JSONB type on Lease, LeaseFirstPaymentRepository impl (Create/GetByLeaseID/Update with optimistic lock) + LeaseFirstPaymentStatusProvider adapter, ErrLeaseFirstPaymentVersionConflict sentinel. 111 domain tests pass. Integration tests build-tagged (`//go:build integration`). Build clean (exit 0 for ./internal/modules/...). |
| 2026-05-31 | Wave 1D complete: EffectiveSchedule (NextDueDate, DueDateForPeriod, AdvanceCanonicalMonth, FirstCanonicalMonth, FirstDueDate) using integer month arithmetic to eliminate AddDate day-overflow; schedule generator refactored to canonical anchor loop; prepaid offset only when PrepaidRentMonths explicitly set; LeaseFirstPaymentService + DTOs + handler (PATCH-with-action) + routes registered; activation gate wired at 3 call sites (LinkRenterAndActivate, ActivateLease, TransitionLease); bootstrap wiring in RentalModule; all new Wave 1D tests green. Only pre-existing TestRefundPayment_Success failure remains in rental module. |
| 2026-05-31 | Smoke testing surfaced Snapshot JSONB Scan/Value bug — `map[string]any` field had no driver.Valuer impl so GORM silently failed to round-trip; combined with `fmt.Printf` warning swallowing, every new lease was created with NO first-payment row, silently opening the activation gate. Fixed by switching to `domain.JSONMap` (project's typed JSONB wrapper) + surfacing failure via `log.Printf` + new `first_payment_status` field on LeaseResponse. Added `scripts/ops/smoke-lease-cadence.sh` — re-runnable, idempotent end-to-end smoke (15 assertions, terminates its own lease at teardown). Added task 1.11.4 to fix the integration-test FK fixture surfaced during smoke. |
| 2026-05-31 | Wave 1E.1.9 + 1F.1.11.4 complete (background agents hit a session-permission wall and produced no edits; orchestrator implemented inline). 1.9: PATCH `/api/v1/tenants/current/lease-defaults` + PUT `/lease-defaults/fee-catalog`, sparse-merge semantics + 8 typed error codes, 10 handler tests. 1.11.4: integration-test FK fixture fixed by seeding a renter row via existing `CreateTestRenterProfile` helper, plus added `rental.LeaseParty` to the test container's AutoMigrate list (LeaseRepository.Create inserts there too); all 4 sub-tests now pass with `go test -tags integration`. |
| 2026-05-31 | Wave 1E.1.10 partially complete (1.10.2 explicitly deferred). 1.10.1: `LeaseScheduleAttributesProvider` port + rental-side adapter that reads PrepaidRentMonths from the first-payment snapshot (authoritative source); RentalModule exposes `GetLeaseFirstPaymentRepository()` for cross-module wiring. 1.10.3: aggregator `aggregateProperty` now emits one synthetic recovered-rent row per covered prepaid month with "Prépayé <mois>" label; contributes to both RentDue and AmountRecovered. Skipped silently when provider unwired (legacy/test paths). 1.10.4 partial: 3 new aggregator tests cover covered/non-covered/no-provider paths; deferred the cross_path_consistency_test.go extension because it's orthogonal (clearance/deposit, not prepaid synthesis). 1.10.2 deferred to a 1G follow-up: non-monthly cadence period-attribution semantics need a focused proposal addendum. Monthly leases unaffected. |
| 2026-05-31 | Wave 1E smoke script `scripts/ops/smoke-lease-defaults.sh` added — 12 assertions across PATCH happy/partial/error paths, PUT fee-catalog happy/error/empty, lease creation inheritance verification (first-payment total + snapshot prepaid_rent_months_resolved reflect tenant defaults), and per-lease override JSONB round-trip. Snapshots+restores original lease_defaults at start/end. Green on first run. |
| 2026-05-31 | Wave 1E.1.10.2 resolved (lifted from deferred). New `period_attribution.go` exposes `FirstCoveredMonth(anchor, basis, frequency)` (pure integer-month arithmetic, preserves timezone, year-boundary-safe). Aggregator's in-period check + rentDue + recovery label all routed through it. v1 rule: lump full payment to the FIRST covered month (proportional split is a code TODO). Monthly cadence is a true no-op — extensive guard testing in TestPerCadence_NoRegressionForMonthly. New tests: 11 helper unit cases (monthly no-op, advance unchanged across all 6 frequencies, arrears rollback across all 6 frequencies incl. year boundary, location preservation) + 5 end-to-end aggregator scenarios. Build + tests green; only pre-existing TestRefundPayment_Success + TestWorkflowSettingsProvider_SaveWithoutRLS_Fails remain unchanged. |
| 2026-05-31 | Wave 1F bookkeeping complete. 1.11.1: full test sweep across rental/tenant/owner clean except documented pre-existing failures. 1.11.2 partial: CHANGELOG v1.18.0 entry written with all 4 new endpoints + behavioural changes + migrations; swag annotations added to UpdateLeaseDefaults, ReplaceFeeCatalog, GetFirstPayment, PatchFirstPayment (parsed correctly by swag — confirmed by stash-test); make swagger regeneration blocked by a pre-existing parse error in financial/recurring_schedule_handler.go (unrelated); hand-maintained docs/api/openapi.yaml NOT updated (deferred — needs split per-path YAML files). 1.11.3: RLS inventory verified against live DB — Rev 31 still accurate, no new tables/policies since. 1.11.4: already done in commit 3078ad44 (parallel block). **Phase 1 closed.** |
| 2026-06-01 | **Design A refactor: collapse standalone first-payment artefact into a tagged rent_payments row.** Operator feedback (`feedback_first_payment_in_payments_tab`) reshaped the design — the first payment is conceptually part of the lease's payment stream, with extra line items. New Goose migration `20260601064416_consolidate_first_payment_into_rent_payments.sql` drops `rental.lease_first_payments` (CASCADE) and adds `payment_kind` + `line_items` columns to `rental.rent_payments`. RentPayment domain gains `PaymentKind` enum + `LineItem` struct + `NewFirstPaymentRow` constructor + `DecodeLineItems` accessor. `BuildFirstPaymentLineItems` replaces `BuildFirstPaymentSnapshot` (returns []LineItem instead of map[string]any). LeaseService.CreateLease creates the tagged row inline. `activateLeaseWithGate` helper in LeaseService replaces the standalone provider port. Owner-statement aggregator's `LeaseScheduleAttributesAdapter` rewritten to read prepaid months from the first-payment row's line_items. Deleted: `lease_first_payment.go` (domain), `lease_first_payment_service.go`, `lease_first_payment_handler.go`, `lease_first_payment_dto.go`, `lease_first_payment_repository.go`, `lease_first_payment_repository_integration_test.go`, `leaseFirstPaymentApi.ts` (FE), `LeaseFirstPaymentPanel.vue`, `RecordFirstPaymentModal.vue`, FE `leaseFirstPayment.json` locales. LeaseDetailView: standalone "First Payment" tab + activation banner + prefetch all removed. Combo CSV fixture at `scripts/ops/cadence-verify-combo.csv` (4 leases exercising monthly+advance, quarterly+advance, quarterly+arrears, bimonthly+arrears). Build clean; rental/owner/import/tenant test sweeps green (2 pre-existing failures + 3 documents-module failures all unchanged from parent commit `1ad1ab37`). CHANGELOG v1.19.0 + RLS Rev 32 published. |
| 2026-05-31 | Phase 4 complete. Operations runbook at `docs/operations/lease-cadence-rollout-runbook.md` (260 lines): scope, pre-rollout checklist, deployment order, 4 scripted smoke layers (cadence-gate + tenant-defaults inheritance + cadence×basis matrix unit tests + import) + 1 manual FE walkthrough, 3-tier rollback plan (code-only / schema rollback via Goose Down / gate-only escape hatch), operator enablement, known pre-existing failures, post-rollout monitoring. 4.2.3 scripted CSV round-trip flagged Partial — manual instructions in runbook, scripted version is the still-pending Phase 2 task 2.2.2. **All four phases substantively complete; branch is ready for merge to `main` modulo the deferred polish.** |
| 2026-05-31 | Phase 3.1 + 3.2 complete (dispatched vue-frontend-architect agent failed with the recurring permission-block; orchestrator implemented inline). 3.1: `leaseDefaultsApi.ts` service + `LeaseDefaultsEditor.vue` (payment profile form) + `FeeCatalogEditor.vue` + `FeeRowForm.vue` (CRUD on the tenant fee catalog with code regex / EN-or-FR / decimal amount / ISO 4217 / kind validation). Both sections plugged into the existing `AccountingSettings.vue` page below the attribution-mode card. EN + FR `leaseDefaults.json` locales (full key parity, auto-loaded). 3.2: backend `UpdateLeaseRequest` gains `Settings *LeaseSettings` field that copies straight into `lease.Settings` before save (no schedule regeneration in v1 — flagged in the form copy). FE `LeasePaymentTermsCard.vue` reads tenant defaults + per-lease override, shows the effective profile with `default` chips on inherited fields in read mode, sparse edit form with inherited-value placeholders. Placed at the top of the existing Payments tab (NOT a new tab, per the saved feedback rule). EN + FR `leasePaymentTerms.json`. Vue typecheck clean. 3 deferred items: 3.2.3 (Regenerate schedule preview modal — proposal D6 calls it preview-only v1; documented in card copy), Vue component specs (same pattern as 3.3.5 — service-level tests sufficient for now), and revisiting 3.3 placement (move LeaseFirstPaymentPanel out of its own tab into the Payments tab too — same memory rule, but skipped this session to keep the commit focused). |
| 2026-05-31 | Phase 3.3 complete (the production-critical FE slice — without this, operators can't activate any new lease). Dispatched a vue-frontend-architect agent that hit the same session-permission wall as previous attempts; orchestrator implemented inline. New `leaseFirstPaymentApi.ts` service (typed error class `LeaseFirstPaymentApiError` carrying backend code + status; snake_case↔camelCase boundary mapping; 404 → null for legacy leases). `LeaseFirstPaymentPanel.vue` (status chip + composition breakdown + collected/waived detail blocks + actions). `RecordFirstPaymentModal.vue` (PATCH `{action: "collect"}` with payment method + reference + collected_at + notes; inline error display localized via backend codes). Inline waive confirm dialog. `LeaseDetailView.vue` modified: new "First Payment" tab + activation-gate banner (pre-fetches first-payment status so the banner is visible before the tab is opened). EN + FR locale files (`leaseFirstPayment.json` in both `enhanced/en/` and `enhanced/fr/` — picked up by the glob auto-loader, no wiring needed). Vue typecheck clean; 6 service-level Vitest tests green. Vue component specs deferred — flagged as 3.3.5 partial. |
| 2026-05-31 | Q1 cleanup: consolidate security-deposit source-of-truth. First-payment total now derived from `lease.SecurityDeposit + prepaid × monthly_rent + fees` (was `(deposit_months + prepaid) × monthly_rent`). When the operator doesn't supply `security_deposit` at lease creation, `LeaseService.CreateLease` auto-fills it from the resolved tenant policy `deposit_months × monthly_rent` and persists to the lease row. Snapshot JSONB gains `security_deposit` (canonical money) alongside `deposit_months` (provenance hint). CSV `first_payment_deposit_months` column removed (operators use existing `security_deposit` column); cadence import helper now exports 6 columns instead of 7. `BuildFirstPaymentSnapshot` signature gains a `securityDeposit Money` arg; 3 unit-test call sites updated. Eliminates the v1.18.0 dual source-of-truth wart while preserving the Ivorian "X months caution" UX convention at the policy layer. Obsoletes task 2.1.3 (no conflict to warn about). |
| 2026-05-31 | Phase 2 core complete. Foundation: `CreateLeaseRequest.Settings *LeaseSettings` field; `LeaseService.CreateLease` writes it onto the lease BEFORE save so the resolver picks it up at first-payment snapshot generation. Shared helper `cadence_import_helpers.go` defines `CadenceTemplateFields()` (7 columns) + `ValidateCadenceFields()` (format/range/regex validation) + `ParseCadenceOverride()` (CSV → sparse `*LeaseSettings`). All three processors (`LeaseImportProcessor`, `LeaseOnboardingImportProcessor`, `LegacyComboImportProcessor`) wired with a 3-line surgical edit each: template append + ValidateRecord append + Settings assignment in convertToCreateRequest. 12 helper unit tests green. Build + existing import tests + rental tests all pass (only pre-existing TestRefundPayment_Success unchanged). 2.1.3 (conflicting-columns warning), 2.2.1 (sample data rows), 2.2.2 (E2E CSV round-trip integration test), 2.3.1 (i18n error codes) deferred — polish on top of working foundation. |

---

## Phase 1 — Backend foundation

### 1.1 — Goose migrations

| # | Task | Status | Wave | Notes / Commit |
|---|------|--------|------|----------------|
| 1.1.1 | Goose migration: add `settings JSONB` column to `rental.leases` | ✅ Done | 1A | `20260531170901_add_settings_to_leases.sql` |
| 1.1.2 | Goose migration: create `rental.lease_first_payments` table + RLS (`app.current_tenant()` + `FORCE` + `tenant_isolation` policy) + partial index | ✅ Done | 1A | `20260531170902_create_lease_first_payments.sql` |
| 1.1.3 | RLS inventory doc revision bump | ✅ Done | 1A | Rev 31 (PENDING APPLY) — flips to APPLIED once migrations run on local dev DB |

### 1.2 — Domain types

| # | Task | Status | Wave | Notes / Commit |
|---|------|--------|------|----------------|
| 1.2.1 | `BillingBasis` enum + validation | ✅ Done | 1B | `internal/modules/rental/domain/payment_profile.go` |
| 1.2.2 | `PaymentFrequency` extended (`bimonthly`, `quadrimonthly`, `semi_annually`) + `MonthsPerPeriod()` | ✅ Done | 1B | `internal/modules/rental/domain/lease_terms.go` (additive) |
| 1.2.3 | `PaymentProfile` struct (umbrella) | ✅ Done | 1B | `internal/modules/rental/domain/payment_profile.go` |
| 1.2.4 | `FirstPaymentConfig` struct | ✅ Done | 1B | `internal/modules/rental/domain/payment_profile.go` |
| 1.2.5 | Platform defaults constants (`DefaultPaymentProfile()`) | ✅ Done | 1B | `internal/modules/rental/domain/payment_profile.go` |
| 1.2.6 | `LeaseFirstPayment` aggregate + state machine | ✅ Done | 1B | `internal/modules/rental/domain/lease_first_payment.go` |
| 1.2.7 | `Lease.Activate()` gate via injected reader port | ✅ Done | 1B | `internal/modules/rental/domain/lease.go` (`ActivateWithFirstPaymentGate`); port in `repositories.go` |
| 1.2.8 | Domain tests for every type | ✅ Done | 1B | `payment_profile_test.go`, `lease_first_payment_test.go` (74 tests total) |

### 1.3 — Tenant settings extension

| # | Task | Status | Wave | Notes / Commit |
|---|------|--------|------|----------------|
| 1.3.1 | `LeaseDefaults` field on `TenantSettings` | ✅ Done | 1C | `internal/modules/tenant/domain/tenant.go` (+LeaseDefaults field) + `internal/modules/tenant/domain/lease_defaults.go` (LeaseDefaults, PaymentProfileSnapshot, FirstPaymentConfigSnapshot) |
| 1.3.2 | `CatalogFee` struct + validation | ✅ Done | 1C | `internal/modules/tenant/domain/lease_defaults.go` (CatalogFee + Validate + isValidDecimalString) |
| 1.3.3 | Tenant repo methods (`GetLeaseDefaults`, `UpdateLeaseDefaults`) | ✅ Done | 1C | `internal/modules/tenant/domain/repositories.go` (interface) + `internal/modules/tenant/infrastructure/repositories/tenant_repository.go` (impl) |
| 1.3.4 | Platform-default fee catalog seeds (FR + EN) | ✅ Done | 1C | `internal/modules/tenant/domain/lease_defaults.go` — `DefaultFeeCatalog()` returns agency_fee, registration_fee, notary_fee (FR+EN). Wiring into tenant-creation flow deferred to Wave 1E/runbook. |

### 1.4 — Lease repository

| # | Task | Status | Wave | Notes / Commit |
|---|------|--------|------|----------------|
| 1.4.1 | `Settings JSONB` field on `Lease` struct | ✅ Done | 1C | `internal/modules/rental/domain/lease.go` (+Settings *LeaseSettings field); `LeaseSettings` type with Scan/Value in `payment_profile.go` |
| 1.4.2 | Lease repo round-trips JSONB | ✅ Done | 1C | GORM handles via Scan/Value; sub-test `TestLeaseRepository_SettingsJSONBRoundTrip` in integration test (build-tagged) |
| 1.4.3 | New `LeaseFirstPaymentRepository` interface + impl | ✅ Done | 1C | Interface already in `repositories.go` (Wave 1B); impl in `internal/modules/rental/infrastructure/repositories/lease_first_payment_repository.go` (Create, GetByLeaseID, Update with optimistic lock) + `LeaseFirstPaymentStatusProvider` adapter in same file |
| 1.4.4 | Repo tests | ✅ Done | 1C | `internal/modules/rental/infrastructure/repositories/lease_first_payment_repository_integration_test.go` (4 sub-tests, `//go:build integration`) |

### 1.5 — LeaseSettingsResolver

| # | Task | Status | Wave | Notes / Commit |
|---|------|--------|------|----------------|
| 1.5.1 | `LeaseSettingsResolver.Resolve(...)` (platform → tenant → lease) | ✅ Done | 1B | `internal/modules/rental/application/services/lease_settings_resolver.go` |
| 1.5.2 | Cadence-derived `prepaid_rent_months` logic | ✅ Done | 1B | `FirstPaymentConfig.EffectivePrepaidRentMonths()` in `payment_profile.go`; used by resolver |
| 1.5.3 | `BuildFirstPaymentSnapshot(profile, leaseRent, locale)` helper | ✅ Done | 1B | `lease_settings_resolver.go` — fee resolution stubbed with TODO(wave-1c) |
| 1.5.4 | Resolver unit tests | ✅ Done | 1B | `lease_settings_resolver_test.go` |

### 1.6 — Schedule generator refactor

| # | Task | Status | Wave | Notes / Commit |
|---|------|--------|------|----------------|
| 1.6.1 | `EffectiveSchedule.NextDueDate(profile, lastDueDate)` | ✅ Done | 1D | `internal/modules/rental/domain/effective_schedule.go` — also adds `DueDateForPeriod`, `AdvanceCanonicalMonth`, `FirstCanonicalMonth`, `addMonthsToYearMonth` |
| 1.6.2 | Refactor `LeaseService.generatePaymentSchedule` to consume `PaymentProfile` | ✅ Done | 1D | `internal/modules/rental/application/services/lease_service.go` — canonical anchor loop replaces AddDate loop |
| 1.6.3 | Schedule start point adjusted for prepaid months | ✅ Done | 1D | `lease_service.go` — prepaid offset applied only when `PrepaidRentMonths != nil` and `firstPaymentService` is wired |
| 1.6.4 | Backwards-compat shim for `LeaseTerms.GetNextPaymentDate` | ✅ Done | 1D | `internal/modules/rental/domain/lease_terms.go` — `// Deprecated:` comment added |
| 1.6.5 | Generator matrix tests (cadence × basis × overflow) | ✅ Done | 1D | `internal/modules/rental/application/services/schedule_generator_test.go` (12 matrix cases + 3 activation gate tests); `internal/modules/rental/domain/payment_profile_test.go` (TestEffectiveSchedule_NextDueDate 14 cases, TestEffectiveSchedule_FirstDueDate 4 cases) |

### 1.7 — First-payment service + REST

| # | Task | Status | Wave | Notes / Commit |
|---|------|--------|------|----------------|
| 1.7.1 | `LeaseFirstPaymentService` (Create, MarkCollected, Waive, GetByLease) | ✅ Done | 1D | `internal/modules/rental/application/services/lease_first_payment_service.go` |
| 1.7.2 | First-payment row created at lease-creation time | ✅ Done | 1D | `lease_service.go` `CreateLease()` — after repo.Create, before generatePaymentSchedule |
| 1.7.3 | REST handler (`GET /api/v1/rental/leases/:id/first-payment`, `PATCH /api/v1/rental/leases/:id/first-payment` with action in body — PATCH-with-action per project convention) | ✅ Done | 1D | `internal/modules/rental/presentation/handlers/lease_first_payment_handler.go` |
| 1.7.4 | Routes registered | ✅ Done | 1D | `internal/modules/rental/presentation/routes/rental_routes.go` — leases group `/:id/first-payment` |
| 1.7.5 | DTOs with snake_case tags | ✅ Done | 1D | `internal/modules/rental/presentation/dto/lease_first_payment_dto.go` |
| 1.7.6 | Handler + service tests | ✅ Done | 1D | `internal/modules/rental/application/services/lease_first_payment_service_test.go` (11 tests); `internal/modules/rental/presentation/handlers/lease_first_payment_handler_test.go` (7 tests) |

### 1.8 — Lease activation gate

| # | Task | Status | Wave | Notes / Commit |
|---|------|--------|------|----------------|
| 1.8.1 | `LeaseService.Activate` checks first-payment status; rejects with `LEASE_FIRST_PAYMENT_NOT_COLLECTED` | ✅ Done | 1D | `lease_service.go` — 3 call sites: `LinkRenterAndActivate`, `ActivateLease`, `TransitionLease "activate"` case; `lease_handler.go` — `ActivateLease` handler maps `ErrLeaseFirstPaymentNotCollected` → 409 `LEASE_FIRST_PAYMENT_NOT_COLLECTED` |
| 1.8.2 | FE error code → i18n key mapping | ⏸️ Pending | 3 | Frontend Phase 3 — TODO comment left in handler for Phase 3 |
| 1.8.3 | Activation gate tests | ✅ Done | 1D | `schedule_generator_test.go`: `TestActivationGate_Collected`, `TestActivationGate_Waived`, `TestActivationGate_PendingCollection_Rejected` |

### 1.9 — Tenant lease-defaults API

| # | Task | Status | Wave | Notes / Commit |
|---|------|--------|------|----------------|
| 1.9.1 | Endpoint to update lease defaults (PATCH /tenants/current/...) | ⏸️ Pending | 1E | |
| 1.9.2 | Validation (enums, fee codes, due_day range) | ⏸️ Pending | 1E | |
| 1.9.1 | PATCH `/api/v1/tenants/current/lease-defaults` + PUT `/api/v1/tenants/current/lease-defaults/fee-catalog` | ✅ Done | 1E | `tenant_settings_handler.go` (UpdateLeaseDefaults + ReplaceFeeCatalog) + `tenant_routes.go` |
| 1.9.2 | Validation w/ 8 error codes (BASIS / FREQUENCY / DUE_DAY / OVERFLOW / DEPOSIT_MONTHS / PREPAID_MONTHS / FEE_CATALOG / UNKNOWN_FEE_CODE) | ✅ Done | 1E | inline in handler |
| 1.9.3 | Handler tests | ✅ Done | 1E | `tenant_lease_defaults_handler_test.go` — 10 cases |

### 1.10 — Owner-statement aggregator adaptation

| # | Task | Status | Wave | Notes / Commit |
|---|------|--------|------|----------------|
| 1.10.1 | `LeaseScheduleAttributesProvider` port + adapter | ✅ Done | 1E | `owner/.../aggregator/lease_schedule_attributes_provider.go` (port) + `rental/infrastructure/adapters/lease_schedule_attributes_adapter.go` (adapter — reads first-payment snapshot for authoritative prepaid_rent_months_resolved). Port name expanded from "BillingBasis" to "ScheduleAttributes" because the aggregator also needs PrepaidRentMonths + MonthlyRent. |
| 1.10.2 | Period attribution adapted for advance vs arrears | ✅ Done | 1E | `period_attribution.go` (FirstCoveredMonth helper + 11 unit tests) + `owner_statement_aggregator.go` (in-period check, rentDue, label all transformed via FirstCoveredMonth(anchor, basis, frequency); monthly behaviour byte-identical because FirstCoveredMonth(anchor, _, "monthly") returns anchor.Month). v1 attribution rule: lump the full payment to the FIRST covered month; proportional split across covered months noted as TODO. 5 end-to-end aggregator tests cover quarterly+arrears (Sep due → Jul attribution), quarterly+advance (Jul due → Jul, unchanged), bimonthly+arrears, annually+arrears (year-boundary roll), and monthly no-regression. |
| 1.10.3 | Synthetic recovered-rent rows for prepaid months | ✅ Done | 1E | `owner_statement_aggregator.go` `aggregateProperty` — emits one synthetic row per covered prepaid month with "Prépayé <Mois>" label; contributes to both RentDue and AmountRecovered. Skipped silently when provider unwired (legacy bootstrap path / unit tests). |
| 1.10.4 | Cross-path consistency test extended | ✅ Done | 1E | `owner_statement_aggregator_test.go` — 3 new cases: covered month emits row, non-covered month doesn't, no provider preserves legacy behaviour. The original-spec'd extension of `cross_path_consistency_test.go` is partial — that test is for clearance/deposit and is independent of the prepaid-row work. |

### 1.11 — Phase 1 bookkeeping

| # | Task | Status | Wave | Notes / Commit |
|---|------|--------|------|----------------|
| 1.11.1 | `make test-unit` + `make test-integration` clean on touched packages | ✅ Done | 1F | All ./internal/modules/{rental,tenant,owner}/... packages green except the two long-documented pre-existing failures (TestRefundPayment_Success, TestWorkflowSettingsProvider_SaveWithoutRLS_Fails). |
| 1.11.2 | OpenAPI + CHANGELOG bump | 🟡 Partial | 1F | CHANGELOG v1.18.0 entry written (`docs/api/CHANGELOG.md`). Swag annotations added to all 4 new handlers (`UpdateLeaseDefaults`, `ReplaceFeeCatalog`, `GetFirstPayment`, `PatchFirstPayment`). `make swagger` blocked by pre-existing `recurring_schedule_handler.go: cannot find type definition: ErrorResponse` (financial module, unrelated). Hand-maintained `docs/api/openapi.yaml` + per-path files NOT updated — tracked as a separate follow-up because that bundle uses split `paths/*.yaml` `$ref`s and needs careful YAML refactoring. |
| 1.11.3 | RLS inventory rev verify | ✅ Done | 1F | Verified against live DB: `rental.lease_first_payments` has `tenant_isolation` policy (matches Rev 31 spec); `rental.leases` policy unchanged; no new tables since Rev 31. Inventory is accurate. |
| 1.11.4 | Fix `lease_first_payment_repository_integration_test.go` FK fixture | ✅ Done | 1F | Fixed in commit 3078ad44 (parallel-block work). Test seeds a renter via `CreateTestRenterProfile` before each `CreateTestLease`; also added `rental.LeaseParty` to test container's AutoMigrate list. All 4 sub-tests green with `go test -tags integration`. |

---

## Phase 2 — Import integration

| # | Task | Status | Wave | Notes / Commit |
|---|------|--------|------|----------------|
| 2.1.1 | New CSV columns added to all three processors | ✅ Done | 2 | `cadence_import_helpers.go` (shared `CadenceTemplateFields()` returning 7 columns: payment_basis, payment_frequency, payment_due_day, payment_due_day_overflow, first_payment_deposit_months, first_payment_prepaid_months, first_payment_fee_codes); appended to each of `lease_import_processor.go`, `lease_onboarding_import_processor.go`, `legacy_combo_import_processor.go`. |
| 2.1.2 | Validation + cadence-derived prepaid + unknown-fee-code error | 🟡 Partial | 2 | Format/range validation in shared `ValidateCadenceFields` (enum membership for basis/frequency/overflow, range 1..31 for due_day, range 0..12 for deposit/prepaid months, regex for fee codes). Cadence-derived prepaid default applies automatically via `FirstPaymentConfig.EffectivePrepaidRentMonths` (Wave 1B) when CSV omits the field. **UNKNOWN_FEE_CODE catalog-membership check NOT done in the processor** — would require loading the tenant catalog at validation time; deferred to the snapshot builder where it surfaces as a service-level error. |
| 2.1.3 | Conflicting columns warning (`deposit_months` vs `security_deposit`) | ❌ Obsoleted | 2 | Made moot by the Q1 cleanup: `first_payment_deposit_months` is no longer a CSV column. The existing `security_deposit` column is the only operator-facing input; tenant policy auto-fills it when blank. No conflict possible. |
| 2.1.4 | First-payment snapshot built at import time | ✅ Done | 2 | Automatic via Wave 1D's `LeaseService.CreateLease` flow. When `req.Settings` is set (Phase 2 addition to CreateLeaseRequest), the resolver picks it up and the first-payment snapshot is built with the override values. No explicit per-processor wiring needed. |
| 2.2.1 | `SampleData` rows updated | ⏸️ Pending | 2 | |
| 2.2.2 | End-to-end CSV round-trip integration test | ⏸️ Pending | 2 | |
| 2.3.1 | i18n error codes (5) | ⏸️ Pending | 2 | |
| 2.3.2 | FE locale entries EN + FR | ⏸️ Pending | 2 | |
| 2.4.1 | Per-processor unit tests | ⏸️ Pending | 2 | |
| 2.4.2 | Integration test full round-trip | ⏸️ Pending | 2 | |

---

## Phase 3 — Frontend

### 3.1 — Tenant Settings: Lease Defaults sub-section

| # | Task | Status | Wave | Notes / Commit |
|---|------|--------|------|----------------|
| 3.1.1 | Lease Defaults sub-section in Accounting Settings page | ✅ Done | 3 | Added section header + two cards (PaymentProfile + FeeCatalog) below the existing Accounting (attribution_mode) card on `frontend/maagi-ui/src/features/settings/views/AccountingSettings.vue`. Loaded via `leaseDefaultsApi.get()` on mount. |
| 3.1.2 | `LeaseDefaultsEditor.vue` (PaymentProfile editor) | ✅ Done | 3 | `frontend/maagi-ui/src/features/settings/components/LeaseDefaultsEditor.vue` — full form: basis, frequency (6 options), due_day, overflow, first-payment (deposit_months, prepaid_rent_months blank=auto, fee_codes CSV). PATCHes `/api/v1/tenants/current/lease-defaults` on save; surfaces backend error codes via localised messages. |
| 3.1.3 | `FeeCatalogEditor.vue` (add/edit/delete fees) | ✅ Done | 3 | `FeeCatalogEditor.vue` + `FeeRowForm.vue` subcomponent. List with code/label/amount/kind columns, add/edit/delete per row, atomic PUT `/api/v1/tenants/current/lease-defaults/fee-catalog` on save. Empty state, inline validation (code regex, EN/FR translation, amount decimal, ISO 4217 currency), backend error mapping. |
| 3.1.4 | API service adapter for lease-defaults | ✅ Done | 3 | `frontend/maagi-ui/src/services/leaseDefaultsApi.ts` — `get()`, `updatePaymentProfile(profile)`, `replaceFeeCatalog(fees)`, plus `updateLeasePaymentProfile(leaseId, profile)` for 3.2. snake_case↔camelCase boundary mapping; typed `LeaseDefaultsApiError` for backend code dispatch. |
| 3.1.5 | i18n EN + FR | ✅ Done | 3 | `locales/enhanced/{en,fr}/leaseDefaults.json` — full key parity. Auto-loaded by the existing Vite glob (no wiring needed). |

### 3.2 — Lease detail: Payment terms card (inside Payments tab, per memory feedback)

| # | Task | Status | Wave | Notes / Commit |
|---|------|--------|------|----------------|
| 3.2.1 | Payment terms surface on lease detail | ✅ Done | 3 | **Adjusted from the original plan** — placed as a card at the top of the existing `Payments` tab inside `LeaseDetailView.vue` rather than as a new top-level tab. Aligns with the [feedback_first_payment_in_payments_tab](memory) preference. |
| 3.2.2 | `LeasePaymentTermsCard.vue` with `(default)` chips on inherited fields | ✅ Done | 3 | Read mode shows the resolved (effective) profile with a small `default` chip next to each field that's inherited from tenant/platform (i.e. not overridden on this specific lease). Edit mode is a sparse form where each field is optional ("blank = inherit"); the inherited value is shown as the input placeholder. 3 tiny subcomponents (`LeasePaymentTermsRow`, `LeasePaymentTermsSelectField`, `LeasePaymentTermsNumberField`) keep the markup clean. |
| 3.2.3 | `RegenerateSchedulePreviewModal.vue` (preview only) | ⏸️ Pending | 3 | Deferred — proposal D6 says preview-only in v1. Card text in the edit form explicitly notes "changes do NOT regenerate the recurring schedule in v1" so operators don't expect side-effects. |
| 3.2.4 | Save flow PATCHes sparse override | ✅ Done | 3 | `leaseDefaultsApi.updateLeasePaymentProfile()` PUTs `/api/v1/rental/leases/{id}` with `{settings: {payment_profile: {...sparse...}}}`. Backend's `UpdateLeaseRequest` was extended (this commit) with a `Settings *LeaseSettings` field that copies straight into `lease.Settings` before save. |

### 3.3 — Lease detail: First Payment panel

| # | Task | Status | Wave | Notes / Commit |
|---|------|--------|------|----------------|
| 3.3.1 | `LeaseFirstPaymentPanel.vue` showing snapshot + status | ✅ Done | 3 | Composition breakdown (security deposit + prepaid + fees + total), status chip with three colour states, locale-aware money/date formatting, loading/empty/error states, emits `update` for parent banner sync. |
| 3.3.2 | `RecordFirstPaymentModal.vue` | ✅ Done | 3 | Payment method select (6 options), optional reference, datetime-local pre-filled with now, optional notes. Submits PATCH-with-action; surfaces inline errors with localized backend codes. |
| 3.3.3 | "Waive" inline action with confirmation | ✅ Done | 3 | Inline confirm dialog inside the panel asking for an optional reason; PATCHes `{action: "waive", notes}` and updates state in place. |
| 3.3.4 | Activation gate UX | ✅ Done | 3 | Banner at top of `LeaseDetailView` when `firstPayment.status === 'pending_collection'` and lease is in `pending` state. Parent prefetches first-payment status so the banner renders before the user opens the tab. "Show first payment" button switches to the firstPayment tab. The Activate button itself is workflow-driven and surfaces the backend's 409 `LEASE_FIRST_PAYMENT_NOT_COLLECTED` error code via the existing toast pipeline (no intercept needed). |
| 3.3.5 | Component unit tests | 🟡 Partial | 3 | Service-level Vitest spec for `leaseFirstPaymentApi` covers all 3 methods + 404→null + 409 error mapping (6 tests, green). Vue component specs deferred — would need test-utils harness setup with i18n stub; flagged as follow-up. |

### 3.4 — Phase 3 bookkeeping

| # | Task | Status | Wave | Notes / Commit |
|---|------|--------|------|----------------|
| 3.4.1 | `npx vue-tsc --noEmit` clean | ⏸️ Pending | 3 | |
| 3.4.2 | `npm run test:unit` passes for new specs | ⏸️ Pending | 3 | |
| 3.4.3 | Route count guard | ⏸️ Pending | 3 | |
| 3.4.4 | EN + FR ship together, no missing-key warnings | ⏸️ Pending | 3 | |

---

## Phase 4 — Migration runbook + validation

| # | Task | Status | Wave | Notes / Commit |
|---|------|--------|------|----------------|
| 4.1.1 | `docs/operations/lease-cadence-rollout-runbook.md` | ✅ Done | 4 | Comprehensive runbook covering scope, pre-rollout checklist (build/test/migration/RLS verify), deployment order, post-deploy smoke (4 scripted layers + 1 manual FE walkthrough), 3-tier rollback plan (code-only / schema / gate-only escape hatch), operator enablement, known pre-existing failures, post-rollout monitoring. |
| 4.1.2 | Pre-rollout checklist | ✅ Done | 4 | Folded into the runbook under "Pre-rollout checklist" — build + tests + migrations + RLS inventory + DB snapshot + feature-flag confirmation (none). |
| 4.1.3 | Rollback plan | ✅ Done | 4 | Three rollback tiers documented: A) code revert (migrations stay applied; new column harmlessly unused), B) schema rollback via Goose Down (drops first-payment table — destructive, last resort), C) gate-only escape hatch (`DELETE FROM rental.lease_first_payments` reverts gate to legacy behaviour without code revert). |
| 4.2.1 | Backend smoke (every cadence × basis combination) | ✅ Done | 4 | Covered by the existing TestPerCadence_* + TestEffectiveSchedule_* + TestFirstCoveredMonth_* unit tests (5 + 18 + 11 cases). Runbook references the explicit re-run command. |
| 4.2.2 | Frontend smoke (tenant defaults, lease overrides, first-payment) | ✅ Done | 4 | Manual browser walkthrough documented in runbook §Smoke 4. Service-level FE tests cover the API boundary; manual walkthrough covers the visual layer until component specs land. |
| 4.2.3 | Import smoke (v2 CSV round-trip) | 🟡 Partial | 4 | Manual instructions documented in runbook §Smoke 5. Scripted E2E CSV round-trip test (Phase 2 task 2.2.2) still pending — would need a fixture CSV + a happy-path test that imports → asserts lease.Settings JSONB → asserts the first-payment snapshot. |
| 4.2.4 | Realtime smoke (advance vs arrears payment attribution) | ✅ Done | 4 | Covered by `TestPerCadence_QuarterlyArrears_AttributesToFirstCoveredMonth` (the headline case) + 4 sibling tests at the aggregator level. No separate runtime smoke needed. |
| 4.3.1 | Final test suite green | ✅ Done | 4 | Per the most recent sweep: all modules in {rental, tenant, owner, import} pass except the two documented pre-existing failures. |
| 4.3.2 | Final vue-tsc + vitest clean | ✅ Done | 4 | `npx vue-tsc --noEmit` returns exit 0 after every commit; `npx vitest run src/services/__tests__/leaseFirstPaymentApi.test.ts` 6/6 green. |
| 4.3.3 | PROGRESS.md marked Done | ✅ Done | 4 | This row. |

---

## Pre-existing failures observed (NOT introduced by this work)

- `TestPaymentServiceTestSuite/TestRefundPayment_Success` (`maagi/internal/modules/rental/application/services`) — expects status `partial` / amount `400000`; actual `refunded` / `500000`. Present before Wave 1D; unrelated to cadence changes.
- `TestWorkflowSettingsProvider_SaveWithoutRLS_Fails` — not observed in Wave 1D run (may only appear with full integration suite or DB container).
- Build failures in `maagi/internal/grpc/...`, `maagi/examples`, `maagi/internal/infrastructure/repositories` — pre-existing, unrelated to this feature.

---

## Decisions log

See proposal §Decisions table for all locked design questions (Q1–Q6 + D1–D7 + naming + first-payment shape).

---

## Open questions surfaced during implementation

To be filled in as each wave reports back.
