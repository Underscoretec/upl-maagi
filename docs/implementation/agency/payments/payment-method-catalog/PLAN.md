# Payment Method Catalog — Implementation Plan

**Status**: Awaiting approval (Phase 1 kickoff pending)
**Date created**: 2026-05-14
**Source proposal**: [`docs/proposals/bug-fixes/bug-473-add-bank-deposit-payment-method.md`](../../../../proposals/bug-fixes/bug-473-add-bank-deposit-payment-method.md)
**GitHub issue**: #473 ("[BE][FE] Add deposit as payment option")
**Live progress**: [`PROGRESS_TRACKER.md`](./PROGRESS_TRACKER.md)
**API guidelines**: [`CLAUDE-API-GUIDELINES.md`](../../../../../CLAUDE-API-GUIDELINES.md) and [`docs/api/API_GUIDELINES.md`](../../../../api/API_GUIDELINES.md)

---

## 1. Overview

This plan operationalises **Phase 1** of the proposal: ship `bank_deposit` (universal, "Versement Bancaire") and `moov_money` (regional, CI customer ask), while introducing the YAML-anchored `PaymentMethodCatalog` that future phases (DB-backed catalog, agency self-service settings UI) extend without rework.

The single source of truth for payment methods becomes `configs/financial/payment-methods.yaml`. Backend reads it at startup; frontend reads it via a new authenticated endpoint `GET /api/v1/payments/methods` filtered per the caller's tenant `RegulatoryProfile`. The receipt PDF assembler also becomes catalog-backed, fixing a latent French-only-receipts limitation as a side-effect.

This plan **only covers Phase 1**. The DB-backed catalog (Phase 2), Settings UI (Phase 4), gRPC reconciliation (Phase 6), and other long-term phases are explicitly out of scope and tracked separately in the proposal.

---

## 2. Engineering Principles (non-negotiable)

These apply to **every** sub-phase. Deviations require an explicit decision-log entry in the progress tracker.

### 2.1 Test-backed code
- Every new service method, handler, store action, and component change ships with tests.
- No PR merges with failing or skipped tests.
- After every backend change: **`make test-unit` AND `make test-integration` must pass** before declaring a phase complete (per user instruction).
- Frontend: Vitest unit tests for stores/utilities; mounted-component tests where the wiring matters.
- Bug-confirmation tests already in place are **transformed**, not deleted: assertions move from "the value is hardcoded" to "the catalog produces the expected output". Filenames lose the `bug473` suffix per user instruction.

### 2.2 API compliance
All HTTP endpoints **MUST** comply with `CLAUDE-API-GUIDELINES.md`:
- `presentation.SendSuccessResponse()` / `presentation.SendErrorResponse()` / `presentation.SendErrorResponseWithCode()` — no `c.JSON()`, no `gin.H{}` response construction.
- Standard wrapper: `{success, message, data}` for success, `{error, message, details, code}` for errors.
- Tenant + user extraction from JWT context at the top of every handler.
- All response struct fields carry explicit `json:"snake_case_name"` tags. No exceptions.
- Swagger annotations on every handler.
- Resource-oriented URLs (no action verbs).
- Uses the handler template structure from §Handler Template of the guidelines.

### 2.3 No bug numbers in filenames
File names describe the FEATURE, not the ticket:
- ✅ `payment_method_catalog.go`, `payment_method_catalog_test.go`
- ✅ `usePaymentMethodsStore.ts`, `RecordPaymentModal.spec.ts`
- ❌ `payment_dto_bug473_test.go`, `RecordPaymentModal.bug473.spec.ts`

Existing bug-named test files (`payment_dto_bug473_test.go`, `RecordPaymentModal.bug473.spec.ts`) will be **renamed and merged** into the new feature-named test files during Phase 1A / 1E. Their assertions stay valid — only the file home changes.

### 2.4 i18n coverage
Every new customer-facing string ships in **both** English and French:
- YAML carries `label_en` and `label_fr` for each payment method.
- Frontend admin UI (deferred to Phase 4) will eventually carry its own keys; nothing customer-facing is added in Phase 1 outside the YAML labels.
- The receipt PDF assembler resolves the right language via `tenant.Settings.Localization.PrimaryLanguage`.

### 2.5 Goose migrations only
This Phase 1 introduces **no schema changes** — the catalog backing store is YAML, not the database. Phase 2 (separate PR) will introduce the table via Goose. If Phase 1 needs any schema change (e.g. backfill, RLS adjustment), it goes through Goose like every other change.

### 2.6 Existing-pattern conformance
- Catalog service lives at `internal/modules/financial/application/services/` alongside `payment_service.go`.
- Endpoint is registered in `internal/modules/financial/presentation/routes/financial_routes.go` inside the existing `paymentRoutes := api.Group("/payments")` block, immediately above the `method-analytics` registration.
- Pinia store follows the `defineStore('paymentMethods', ...)` shape used by other catalog-style stores.
- YAML embedding uses `//go:embed` exactly as `internal/infrastructure/database/goose_migrator.go:16-17` does.

### 2.7 Agent delegation with oversight
- Search/explore tasks → `Explore` agent.
- Backend implementation tasks → `backend-api-architect`.
- Frontend implementation tasks → `vue-frontend-architect`.
- After every fanned-out agent run, the main thread **verifies** by reading critical files, running tests, and updating the progress tracker. No agent result is accepted without verification.
- Parallel fan-out is permitted when sub-phases are truly independent (e.g. 1A is upstream of 1B/1C/1D; 1E can run in parallel with 1B/1C/1D once 1A lands).

---

## 3. Sub-phase decomposition

```
Phase 1A — BE catalog service + YAML
    │
    ├──► Phase 1B — BE DTO parser + import processor wiring
    ├──► Phase 1C — BE endpoint (GET /api/v1/payments/methods)
    ├──► Phase 1D — BE receipt assembler wiring
    └──► Phase 1E — FE store + dropdown + display utility (depends on 1C contract)

After 1B/1C/1D/1E:
    │
    └──► Phase 1F — End-to-end verification (manual smoke + full test suites + tracker update)
```

1A is the foundation. 1B, 1C, 1D, 1E can run in parallel after 1A lands.

---

## Phase 1A — BE catalog service + YAML

### Scope
- Create `configs/financial/payment-methods.yaml` with the 9 platform defaults (cash, bank_transfer, bank_deposit, orange_money, wave, moov_money, mtn_momo, check, card) per the proposal §Short-term fix §1.
- Create `internal/modules/financial/application/services/payment_method_catalog.go`:
  - Embedded YAML via `//go:embed configs/financial/payment-methods.yaml` — wire-up TBD: probably embed at the financial module level to avoid relative-path coupling. Confirm pattern matches `goose_migrator.go`.
  - `PaymentMethodDescriptor` struct: `Code, LabelEN, LabelFR, SortOrder, Regions, RequiresFields`.
  - `PaymentMethodCatalog` with:
    - `LoadFromYAML(data []byte) error` (testable; takes raw bytes so unit tests can pass arbitrary YAML).
    - `Lookup(code string) (PaymentMethodDescriptor, bool)` — used by the receipt assembler.
    - `IsValid(code string, regulatoryProfile string) bool` — used by the DTO parser; respects `Regions`.
    - `ListForTenant(regulatoryProfile string) []PaymentMethodDescriptor` — used by the endpoint; sorted by `SortOrder`.
  - Filtering rule: `Regions == nil || len(Regions) == 0` → universal; otherwise tenant's `regulatoryProfile` must be in the list. Empty/missing tenant profile → universal-only.
- Wire the catalog as a singleton in the financial module's bootstrap (`cmd/api/bootstrap/modules/financial.go` or equivalent).

### Files
| File | Action |
|---|---|
| `configs/financial/payment-methods.yaml` | NEW |
| `internal/modules/financial/application/services/payment_method_catalog.go` | NEW |
| `internal/modules/financial/application/services/payment_method_catalog_test.go` | NEW |
| `cmd/api/bootstrap/modules/financial.go` (or equivalent) | MODIFY — instantiate catalog at startup, fail fast if YAML is malformed |

### Tests
- `TestCatalog_LoadsAllPlatformDefaults` — asserts all 9 codes load.
- `TestCatalog_IsValid_UniversalMethod_AnyTenant` — `bank_deposit` with no regulatory profile → valid.
- `TestCatalog_IsValid_RegionalMethod_MatchingTenant` — `moov_money` with `west_africa` → valid.
- `TestCatalog_IsValid_RegionalMethod_NonMatchingTenant` — `moov_money` with `european_union` → invalid.
- `TestCatalog_IsValid_RegionalMethod_NoTenantProfile` — `moov_money` with `""` → invalid (safe default).
- `TestCatalog_IsValid_UnknownCode` → invalid.
- `TestCatalog_Lookup_ReturnsDescriptor` — `bank_deposit` returns the full descriptor.
- `TestCatalog_ListForTenant_SortedAndFiltered` — west_africa tenant sees universal + west_africa methods, sorted by `SortOrder`.
- `TestCatalog_LoadFromYAML_RejectsMalformed` — invalid YAML returns error.

### Acceptance criteria
- `go build ./...` clean.
- All catalog tests pass.
- `make test-unit` passes (no regressions).
- Catalog instantiable without runtime panic when the API boots.

---

## Phase 1B — BE wiring (DTO parser + import processor)

### Scope
- Refactor `internal/modules/financial/presentation/dto/payment_dto.go:252-271` `ParsePaymentMethod`:
  - Add a tenant context parameter (existing callers pass it through; the handler at `payment_handler.go:82` already has tenant context).
  - Replace the hardcoded switch with a `catalog.IsValid(method, regulatoryProfile)` check.
  - Returned `domain.PaymentMethod` is the raw code (existing constants `PaymentMethodXxx` remain as convenience handles but stop being the validation source).
- Add `PaymentMethodBankDeposit` and `PaymentMethodMoovMoney` constants in `internal/modules/financial/domain/payment.go:91-99` for callers that reference them by name.
- Refactor `internal/modules/import/infrastructure/processors/renter_payment_import_processor.go:446-466`:
  - Replace the hardcoded `validMethods` map with a `catalog.IsValid(...)` call.
  - The processor needs access to the catalog (passed via constructor or set at module wiring).

### Files
| File | Action |
|---|---|
| `internal/modules/financial/domain/payment.go` | MODIFY — add 2 constants |
| `internal/modules/financial/presentation/dto/payment_dto.go` | MODIFY — `ParsePaymentMethod` signature + impl |
| `internal/modules/financial/presentation/dto/payment_dto_test.go` | RENAME from `payment_dto_bug473_test.go`; update tests to pass the catalog and a tenant profile |
| `internal/modules/financial/presentation/handlers/payment_handler.go` | MODIFY — `InitiatePayment` passes regulatoryProfile to `ParsePaymentMethod` |
| `internal/modules/import/infrastructure/processors/renter_payment_import_processor.go` | MODIFY — catalog injection, catalog-backed validation |
| `internal/modules/import/infrastructure/processors/renter_payment_import_processor_test.go` (or equivalent existing test) | MODIFY — verify catalog wiring |

### Tests
- `TestParsePaymentMethod_BankDeposit` — accepts `bank_deposit` for any tenant profile (universal).
- `TestParsePaymentMethod_MoovMoney_WestAfrica` — accepts `moov_money` for `west_africa` tenant.
- `TestParsePaymentMethod_MoovMoney_NonWestAfrica_Rejected` — rejects `moov_money` for non-`west_africa` tenant with `invalid_payment_method` error.
- `TestParsePaymentMethod_KnownValues_StillAccepted` — guardrail; loops over all platform default codes, asserts each is accepted with appropriate profile.
- `TestParsePaymentMethod_UnknownCode_Rejected` — `widget_money` returns the standard error.
- Import processor: `TestRenterPaymentImport_AcceptsCatalogMethods` and `TestRenterPaymentImport_RejectsUnknownMethod`.

### Acceptance criteria
- All BE tests pass; specifically the renamed `payment_dto_test.go` passes for both `bank_deposit` and `moov_money`.
- `make test-unit` passes.
- `make test-integration` passes (no regression).
- The original `payment_dto_bug473_test.go` file is DELETED (renamed).

---

## Phase 1C — BE endpoint `GET /api/v1/payments/methods`

### Scope
- New handler method on the existing `PaymentHandler` (`internal/modules/financial/presentation/handlers/payment_handler.go`):
  - `ListPaymentMethods(c *gin.Context)`.
  - Extract tenant_id from JWT context; resolve to tenant entity; read `Settings.RegulatoryProfile`.
  - Call `catalog.ListForTenant(regulatoryProfile)`.
  - Marshal each `PaymentMethodDescriptor` into a response DTO with `json:"snake_case"` tags: `code`, `label_en`, `label_fr`, `sort_order`, `requires_fields`.
  - Wrap in `presentation.SendSuccessResponse(c, 200, "Payment methods retrieved successfully", gin.H{"items": items})`.
  - Permission: any authenticated tenant member can read. Use `authMiddle.RequirePermission("financial", "read")` to match neighbouring endpoints (`ListPayments`, `GetPayment`).
  - Swagger annotations.
- Register in `internal/modules/financial/presentation/routes/financial_routes.go` inside the existing `paymentRoutes := api.Group("/payments")` block, immediately above `method-analytics` (line 126):
  ```go
  paymentRoutes.GET("/methods", authMiddle.RequirePermission("financial", "read"), paymentHandler.ListPaymentMethods)
  ```

### Files
| File | Action |
|---|---|
| `internal/modules/financial/presentation/handlers/payment_handler.go` | MODIFY — add `ListPaymentMethods` |
| `internal/modules/financial/presentation/dto/payment_method_response.go` | NEW — response DTO with snake_case tags |
| `internal/modules/financial/presentation/routes/financial_routes.go` | MODIFY — register route |
| `internal/modules/financial/presentation/handlers/payment_handler_methods_test.go` | NEW — handler-level test |
| `internal/modules/financial/integration_tests/payment_methods_endpoint_test.go` | NEW — integration test (testcontainer pattern, mirrors `list_role_permissions_function_test.go`) |
| `docs/api/openapi.yaml` | MODIFY — add `/payments/methods` ref entry next to existing `/payments/method-analytics` |
| `docs/api/paths/financial.yaml` | MODIFY — add full `/payments/methods` path spec (summary, description, responses, tags: Payments) |

### Tests
- Handler test (mocked tenant lookup + catalog):
  - `TestListPaymentMethods_ReturnsFilteredCatalogForTenant` — west_africa tenant gets all 9 methods.
  - `TestListPaymentMethods_FiltersOutRegionalMethods_NonMatchingTenant` — european_union tenant gets only the universal methods.
  - `TestListPaymentMethods_NoTenantProfile_ReturnsUniversalOnly`.
  - `TestListPaymentMethods_TenantNotFound_Returns500` — defensive.
  - `TestListPaymentMethods_RBAC_RequiresFinancialRead`.
- Integration test (real Postgres + bootstrap):
  - End-to-end `GET /api/v1/payments/methods` with a `west_africa` tenant returns `moov_money`.
  - End-to-end `GET /api/v1/payments/methods` with a non-`west_africa` tenant does not.
  - Response shape matches the documented contract (snake_case, wrapper, items array).

### Acceptance criteria
- `make test-unit` passes.
- `make test-integration` passes.
- Live `curl` against the dev API confirms `bank_deposit` and `moov_money` appear in the response for KCRA (west_africa).
- Endpoint passes the API guidelines §Code Review Checklist.
- `docs/api/openapi.yaml` and `docs/api/paths/financial.yaml` updated; OpenAPI lints (e.g. `swagger-cli validate`) clean.

---

## Phase 1D — BE receipt assembler wiring

### Scope
- Inject `PaymentMethodCatalog` into `internal/modules/documents/application/services/assemblers/lease_receipt_assembler.go`:
  - Add catalog dependency to the assembler constructor.
  - Replace the hardcoded `formatPaymentMethod()` map (lines 557-578) with a method that takes `(code string, lang string)` and returns `descriptor.LabelFR` / `descriptor.LabelEN` from the catalog.
  - Resolve `lang` from the tenant's `Settings.Localization.PrimaryLanguage` (fall back to `fr` to preserve current behaviour for tenants with no localization set).
  - Last-ditch fallback: return the raw code (so legacy data with codes not in the catalog still renders without panicking).
- Update the call site at line 251 to pass `lang`.
- Update bootstrap wiring (`cmd/api/bootstrap/modules/documents.go` or equivalent) to inject the catalog.

### Files
| File | Action |
|---|---|
| `internal/modules/documents/application/services/assemblers/lease_receipt_assembler.go` | MODIFY — catalog injection, formatPaymentMethod refactor |
| `internal/modules/documents/application/services/assemblers/lease_receipt_assembler_test.go` (NEW or EXTEND existing) | NEW/MODIFY |
| `cmd/api/bootstrap/modules/documents.go` (or equivalent) | MODIFY — inject catalog into the assembler |

### Tests
- `TestReceiptAssembler_FormatsKnownMethod_French` — `bank_transfer` → `Virement Bancaire`.
- `TestReceiptAssembler_FormatsBankDeposit_French` — `bank_deposit` → `Versement Bancaire`.
- `TestReceiptAssembler_FormatsBankDeposit_English` — `bank_deposit` → `Bank Deposit`.
- `TestReceiptAssembler_FormatsMoovMoney_BothLocales` — `moov_money` → `Moov Money` regardless of locale (brand name).
- `TestReceiptAssembler_UnknownCode_FallsBackToRawValue` — `widget_money` → `widget_money` (graceful, no panic).
- `TestReceiptAssembler_NoLocalization_DefaultsToFrench` — preserves existing behaviour for tenants without `Settings.Localization.PrimaryLanguage`.
- (If feasible) `TestReceiptAssembler_RendersReceipt_WithMoovMoney` — end-to-end Handlebars render produces HTML containing `Moov Money`, not `moov_money`.

### Acceptance criteria
- `make test-unit` passes.
- `make test-integration` passes.
- Generated receipt HTML for a CI-tenant payment with `moov_money` contains the localised label.

---

## Phase 1E — FE store + dropdown + display utility + i18n

### Scope
- New Pinia store `frontend/maagi-ui/src/stores/paymentMethods.ts`:
  - `defineStore('paymentMethods', ...)`.
  - State: `methods: PaymentMethodDescriptor[]`, `loaded: boolean`, `loading: boolean`, `error: string | null`.
  - Action: `async load()` — calls `GET /api/v1/payments/methods` via the existing `apiClient`, hydrates `methods`. Idempotent (returns early if already loaded).
  - Getter: `options` — returns `methods` mapped to `{ value: code, label: <localised> }` based on the active locale.
  - SSR-safe; no auto-fetch in setup.
- New TypeScript types in `frontend/maagi-ui/src/types/payments.ts`:
  - `PaymentMethodDescriptor { code, label_en, label_fr, sort_order, requires_fields }`.
  - The existing `PaymentMethod` union becomes `string` (or a typed alias resolved from the catalog at runtime). No exhaustive switches today rely on it being narrow.
- Modify `frontend/maagi-ui/src/features/leases/components/RecordPaymentModal.vue:265-274`:
  - Replace the hardcoded `paymentMethods` computed array with `paymentMethodsStore.options`.
  - On mount, ensure `await paymentMethodsStore.load()`.
  - Loading state: while `paymentMethodsStore.loading`, the dropdown is disabled with a placeholder.
  - Error state: surface a contextual error message via the existing error patterns.
- Modify `frontend/maagi-ui/src/utils/paymentMethod.ts`:
  - `formatPaymentMethod(method, t)` consults the catalog store first; falls back to the existing i18n-keyed map for backwards compatibility (legacy data).
  - The store reference is fetched via `usePaymentMethodsStore()`.
- Update `frontend/maagi-ui/src/locales/enhanced/en/leases.json` and `fr/leases.json`:
  - Keep the existing `paymentMethods.*` keys for backwards compatibility (used by display-only sites until Phase 3).
  - Add EN and FR entries for `bank_deposit` and `moov_money` matching the catalog labels (so the FE i18n fallback in `formatPaymentMethod` still renders correctly if the store hasn't loaded yet).
- Update or replace `frontend/maagi-ui/src/features/leases/components/__tests__/RecordPaymentModal.bug473.spec.ts`:
  - Rename to `RecordPaymentModal.spec.ts` (no bug number).
  - Replace the "lists bank_deposit/moov_money in dropdown options" assertion (which inspected the .vue source) with a behavioural assertion: mount the component with a stubbed `paymentMethodsStore` returning the expected options, assert the dropdown renders them.
  - Keep the EN/FR locale-key assertions (now covering both `bank_deposit` and `moov_money`); they remain valid as the i18n fallback path.

### Files
| File | Action |
|---|---|
| `frontend/maagi-ui/src/stores/paymentMethods.ts` | NEW |
| `frontend/maagi-ui/src/stores/__tests__/paymentMethods.test.ts` | NEW |
| `frontend/maagi-ui/src/types/payments.ts` | MODIFY — add `PaymentMethodDescriptor`, widen `PaymentMethod` |
| `frontend/maagi-ui/src/features/leases/components/RecordPaymentModal.vue` | MODIFY — dropdown is API-driven |
| `frontend/maagi-ui/src/utils/paymentMethod.ts` | MODIFY — catalog-first lookup with i18n fallback |
| `frontend/maagi-ui/src/utils/__tests__/paymentMethod.test.ts` | NEW |
| `frontend/maagi-ui/src/locales/enhanced/en/leases.json` | MODIFY — add `bank_deposit` and `moov_money` |
| `frontend/maagi-ui/src/locales/enhanced/fr/leases.json` | MODIFY — add `bank_deposit` and `moov_money` |
| `frontend/maagi-ui/src/features/leases/components/__tests__/RecordPaymentModal.spec.ts` | RENAME from `RecordPaymentModal.bug473.spec.ts` + transform assertions |

### Tests
- Pinia store: idempotent load, error path, `options` getter respects locale.
- `formatPaymentMethod` utility: catalog-loaded path returns store labels; catalog-not-loaded path returns i18n fallback; unknown code returns title-cased fallback.
- `RecordPaymentModal.spec.ts`:
  - Locale assertions for `bank_deposit` (EN: "Bank Deposit", FR: "Versement Bancaire") and `moov_money` (both: "Moov Money").
  - Mounted-component assertion: with stubbed store, dropdown renders options including `bank_deposit` and `moov_money`.

### Acceptance criteria
- `npm run type-check` passes.
- `npm run test:unit` passes (specifically the new tests).
- `npm run lint` passes.
- Manual smoke: open `/leases/<id>` as `king@kcra.com`, click Record Payment, dropdown contains "Bank Deposit" and "Moov Money".

---

## Phase 1F — End-to-end verification + tracker close

### Scope
- Manual smoke test against the dev environment:
  - Log in as `king@kcra.com` (KCRA, west_africa). Open Record Payment dialog. Verify both `Bank Deposit` and `Moov Money` appear in the dropdown.
  - Record a payment with `moov_money`; verify it persists.
  - Generate a receipt PDF for the payment; verify it shows "Moov Money" (not `moov_money`).
  - Switch the user locale to English; record another payment; verify the receipt shows "Bank Deposit" (English label).
  - Confirm `mtn_momo`/`other` (which the FE used to list) are still in the dropdown for the west_africa tenant.
- Run full BE test suite: `make test-unit && make test-integration`.
- Run full FE test suite: `npm run test:unit && npm run lint && npm run type-check`.
- Run E2E (Playwright) smoke if a payment-recording spec exists.
- Update `PROGRESS_TRACKER.md` final status to `Complete`.
- Open follow-up issue for Phase 2 referencing this PR.

### Acceptance criteria
- All test suites green.
- Manual smoke confirms both methods work end-to-end.
- Progress tracker reflects completion of every sub-phase.
- No new known regressions in adjacent flows (renter payment history, owner statement totals, ledger reconciliation).

---

## 4. File inventory (consolidated)

### New files (10)
- `configs/financial/payment-methods.yaml`
- `internal/modules/financial/application/services/payment_method_catalog.go`
- `internal/modules/financial/application/services/payment_method_catalog_test.go`
- `internal/modules/financial/presentation/dto/payment_method_response.go`
- `internal/modules/financial/presentation/handlers/payment_handler_methods_test.go`
- `internal/modules/financial/integration_tests/payment_methods_endpoint_test.go`
- `internal/modules/documents/application/services/assemblers/lease_receipt_assembler_test.go` (or extend if exists)
- `frontend/maagi-ui/src/stores/paymentMethods.ts`
- `frontend/maagi-ui/src/stores/__tests__/paymentMethods.test.ts`
- `frontend/maagi-ui/src/utils/__tests__/paymentMethod.test.ts`

### Modified files (12)
- `internal/modules/financial/domain/payment.go`
- `internal/modules/financial/presentation/dto/payment_dto.go`
- `internal/modules/financial/presentation/handlers/payment_handler.go`
- `internal/modules/financial/presentation/routes/financial_routes.go`
- `internal/modules/import/infrastructure/processors/renter_payment_import_processor.go`
- `internal/modules/documents/application/services/assemblers/lease_receipt_assembler.go`
- `cmd/api/bootstrap/modules/financial.go` (or wherever the financial module is wired)
- `cmd/api/bootstrap/modules/documents.go` (assembler injection)
- `frontend/maagi-ui/src/types/payments.ts`
- `frontend/maagi-ui/src/features/leases/components/RecordPaymentModal.vue`
- `frontend/maagi-ui/src/utils/paymentMethod.ts`
- `frontend/maagi-ui/src/locales/enhanced/en/leases.json`
- `frontend/maagi-ui/src/locales/enhanced/fr/leases.json`
- `docs/api/openapi.yaml`
- `docs/api/paths/financial.yaml`

### Renamed (2)
- `internal/modules/financial/presentation/dto/payment_dto_bug473_test.go` → `payment_dto_test.go`
- `frontend/maagi-ui/src/features/leases/components/__tests__/RecordPaymentModal.bug473.spec.ts` → `RecordPaymentModal.spec.ts`

---

---

## Phase 1G — Backfill `regulatory_profile` for existing tenants (PRODUCTION HOTFIX)

### Why
Catalog correctly returns universal-only methods when tenant `Settings.RegulatoryProfile` is empty (safe default). But every existing production tenant has it empty — they were created before the catalog existed. Result: West African customers (e.g. KCRA in dev, Bob Rock in prod) see only 6 universal methods, not the 10 they need. **Surfaced by Bob Rock's screenshot 2026-05-14**.

### Scope
- New Goose migration that backfills `regulatory_profile` for tenants whose value is currently NULL/empty.
- Joins `tenant.organizations.company_info->>'address'->>'country'` against `tenant.regulatory_profiles.countries[]` (the existing seeded mapping table).
- For tenants whose country matches a known profile → set `Settings.regulatory_profile` to the profile's `region` (e.g. `west_africa`, `north_america`, `france`).
- For tenants whose country is unknown OR empty → fall back to `west_africa` (current MAAGI customer base is overwhelmingly West Africa; an admin can correct via the regulatory-profile API if wrong).
- Idempotent: only updates rows where `settings->>'regulatory_profile'` IS NULL or `''`.

### Files
| File | Action |
|---|---|
| `internal/infrastructure/database/migrations/<ts>_backfill_tenant_regulatory_profile.sql` | NEW |
| `internal/infrastructure/database/migrations/<ts>_backfill_tenant_regulatory_profile_test.go` | NEW (build-tagged `integration`; testcontainer pattern; mirrors `list_role_permissions_function_test.go`) |

### Tests
- Integration test using testcontainer + Goose: seed tenants with mixed country values (CI, US, FR, empty); apply migration; assert each gets the right `regulatory_profile`.
- Test that an already-set tenant is NOT overwritten.

### Acceptance criteria
- Migration applies cleanly via Goose against a fresh testcontainer.
- `make test-integration` passes.
- Manual verification on dev DB: existing tenants get profile populated; previously-set ones unchanged.
- After deploy to prod: Bob Rock's tenant `regulatory_profile` is no longer empty; dropdown returns 10 items.

---

## Phase 1H — Onboarding wires `regulatory_profile` (A1)

### Why
Backfill (1G) fixes existing tenants. Onboarding wiring prevents the next signup from hitting the same wall. Without this, a new agency in CI registering via the public form would still land with empty `regulatory_profile` and see the 6-item dropdown.

### Scope
- `TenantService.CreateTenantExpress` (`internal/modules/tenant/application/services/tenant_service.go:295`) currently sets `Settings` from the template but never sets `RegulatoryProfile`.
- Inject `domain.RegulatoryProfileRepository` (interface already exists at `internal/shared/domain/interfaces.go:194` with `GetByCountry(ctx, country)`) into `TenantService`.
- After the express request resolves the country, look up the matching profile via `regulatoryProfileRepo.GetByCountry(req.Country)`.
- If found, set `tenant.Settings.RegulatoryProfile = profile.Region` before persistence.
- If no profile matches the country, leave empty (safe default — admin can fix later via the existing regulatory-profile API).

### Files
| File | Action |
|---|---|
| `internal/modules/tenant/application/services/tenant_service.go` | MODIFY — add `regulatoryProfileRepo` field + constructor param + lookup in `CreateTenantExpress` |
| `internal/modules/tenant/application/services/tenant_service_test.go` (NEW or extend) | NEW — assert profile is set when country matches; not set when unknown |
| `cmd/api/bootstrap/modules/tenant.go` | MODIFY — inject the repo into `TenantService` |

### Tests
- Unit: `TestCreateTenantExpress_SetsRegulatoryProfile_KnownCountry` (CI → `west_africa`).
- Unit: `TestCreateTenantExpress_LeavesProfileEmpty_UnknownCountry` (XX → empty).
- Unit: `TestCreateTenantExpress_LeavesProfileEmpty_NoCountry` (empty → empty).

### Acceptance criteria
- `make test-unit` passes.
- `make test-integration` passes.
- Live test: register a new tenant with country=CI; verify `tenant.organizations.settings.regulatory_profile = 'west_africa'`.

---

## Phase 1I — Receipt locale plumbing (A2)

### Why
Phase 1D injected `lang` resolution into the receipt assembler but the document generation caller passes `options["language"]` (a different key). The assembler ignores `language` and reads `lang`, defaulting to French. Result: receipts never reflect the tenant's chosen primary language.

### Scope
- Change the assembler key from `options["lang"]` → `options["language"]` to match the existing convention used by `document_generation_service.go:1147-1148`.
- Add a fallback: if `options["language"]` is empty AND the tenant has `Settings.Localization.PrimaryLanguage` set, use that. Otherwise default to `fr` (preserves current behaviour for tenants with no localization).
- The fallback requires the assembler to have access to the tenant entity. Check whether the assembler's existing `tenantID` chain can fetch the tenant cheaply (or whether the doc generation service should resolve language and pass it).

### Files
| File | Action |
|---|---|
| `internal/modules/documents/application/services/assemblers/lease_receipt_assembler.go` | MODIFY — read `options["language"]` (not `lang`); fallback chain |
| `internal/modules/documents/application/services/assemblers/lease_receipt_assembler_test.go` | UPDATE — adjust the existing language-related test to use `language`; add fallback test |
| `internal/modules/documents/application/services/document_generation_service.go` (possibly) | MODIFY only if the doc service is the right place to resolve fallback to tenant primary lang |

### Tests
- `TestReceiptAssembler_UsesLanguageOption_French` — `options["language"] = "fr"` → `Versement Bancaire`.
- `TestReceiptAssembler_UsesLanguageOption_English` — `options["language"] = "en"` → `Bank Deposit`.
- `TestReceiptAssembler_NoLanguageOption_FallsBackToFrench` — preserves current default.
- (If feasible) integration test: tenant with `Localization.PrimaryLanguage = "en"` generates a receipt → English label appears.

### Acceptance criteria
- `make test-unit` passes.
- `make test-integration` passes.
- Existing receipt-rendering behaviour for French tenants is unchanged (regression check).

---

## 5. Out of scope (explicit)

The following are intentionally **NOT** in this PR; they are tracked separately in the proposal as Phases 2–6:

- DB-backed catalog table (`financial.payment_methods`) — Phase 2.
- Read-only display sites migrating from i18n keys to the catalog labels (`PaymentHistoryItem.vue`, `LeaseDetailView.vue`) — Phase 3.
- Agency Settings UI for self-service catalog management — Phase 4.
- Drop the `domain.PaymentMethodXxx` constants — Phase 5.
- gRPC enum reconciliation — Phase 6.
- Backfill of existing payment rows that store legacy method strings (`mtn_momo`, `other`) into a catalog "Unknown" entry — Phase 2 follow-up.

---

## 6. Risks and mitigations

| Risk | Likelihood | Mitigation |
|---|---|---|
| Catalog YAML embedding diverges from the Go struct shape | Low | Catalog has a `LoadFromYAML` test; CI catches schema mismatch on every build. |
| Existing callers of `ParsePaymentMethod` break when signature gains a `regulatoryProfile` parameter | Medium | grep all call sites in 1B; update them in the same commit. |
| Receipt assembler's catalog dependency creates a circular import (financial ↔ documents) | Medium | Verify in 1A: the catalog lives in `financial/application/services` and is imported into `documents`; there should be no reverse import. If a cycle exists, move the catalog interface to `internal/shared/`. |
| FE Pinia store called before authentication completes | Low | Store's `load()` is guarded by `loaded`; called from `RecordPaymentModal.onMounted()` which only fires after the user is authenticated. |
| Storefront FE test with mounted Vue component is heavy and flakes | Medium | Keep the mounted-component test minimal (only assert option presence). Heavy interaction kept to E2E. |
| `make test-integration` historically slow / flaky | Medium | If a pre-existing flake fires unrelated to this work, document it in the tracker and skip-with-note rather than block. |

---

## 7. Coordination plan for fan-out

After approval, work fans out as follows:

1. **Sequential first**: Phase 1A is implemented by `backend-api-architect` (foundation for everything else). Main thread verifies + updates tracker.
2. **Parallel batch**: Once 1A is verified, three agents fan out in parallel:
   - `backend-api-architect` — Phase 1B (DTO parser + import processor wiring).
   - `backend-api-architect` (separate invocation) — Phase 1C (endpoint).
   - `backend-api-architect` (separate invocation) — Phase 1D (receipt assembler).
3. **Parallel with 1B/1C/1D**: `vue-frontend-architect` runs Phase 1E. The endpoint contract is fully specified in this plan, so the FE work doesn't need 1C to be done first — only the contract (which is locked by Phase 1A).
4. **Sequential last**: Main thread runs Phase 1F (end-to-end verification + final tracker update).

After every fanned-out agent run, the main thread:
- reads the modified files to confirm the implementation matches the plan,
- runs the relevant test suite,
- updates the `PROGRESS_TRACKER.md` with timestamp + status + any deviations.

No agent result is accepted without verification.

---

## 8. Definition of done

- [ ] All 6 sub-phases complete and verified.
- [ ] `make test-unit` passes.
- [ ] `make test-integration` passes.
- [ ] `npm run test:unit` passes.
- [ ] `npm run type-check` passes.
- [ ] `npm run lint` passes.
- [ ] Manual smoke (Phase 1F) passes for both methods, both locales, receipt rendering.
- [ ] No bug-numbered filenames remain.
- [ ] `PROGRESS_TRACKER.md` reflects completion.
- [ ] Bug #473 closable with a link to the PR.
