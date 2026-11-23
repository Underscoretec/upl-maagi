# Payment Center Disbursements — Implementation Plan

**Proposal:** [payment-center-disbursements.md](../../../../proposals/agency/payments/payment-center-disbursements.md)
**Started:** 2026-05-24
**Option chosen:** B — Disbursement-centric (each disbursement is a first-class entity)
**API style:** RESTful per `CLAUDE-API-GUIDELINES.md` (single `PATCH /disbursements/:id` for both transitions and field edits)

---

## What's already done (pre-Phase 1)

| Item | Where | Date |
|---|---|---|
| Proposal approved + locked Option B + API simplified | `docs/proposals/agency/payments/payment-center-disbursements.md` | 2026-05-24 |
| **Owner banking-details capture gap fixed** — `OwnerCreateView` now exposes a banking section (0..N accounts); persists each via existing `POST /owners/:id/bank-accounts` after owner create. Service: `ownerService.createBankAccount`. Tests: 3 unit specs in `ownerService.test.ts` (snake_case wire mapping, default fields, error surfacing). i18n keys in EN + FR under `owner.create.banking.*`. | `OwnerCreateView.vue` + `ownerService.ts` + locales | 2026-05-24 |
| API spec bumped to **1.16.0** with new disbursement + destinations endpoints documented; CHANGELOG entry written; deprecation policy introduced (zero items eligible for removal this release; formal markers start this release) | `docs/api/openapi.yaml` + `docs/api/CHANGELOG.md` | 2026-05-24 |
| RLS inventory PREVIEW entry added (Rev 23) | `docs/implementation/security/dynamic-credentials/rls-table-inventory.md` | 2026-05-24 |

---

## Phases

### Phase 1 — Foundation: schema + domain + service + REST

**Goal:** land the unified model so Phase 2's UI can be built against a real backend. No new operator-visible UI in this phase (existing `RecordOwnerPayoutModal` keeps working via the compatibility shim).

| Task | Status | Owner | Notes |
|------|--------|-------|-------|
| **1.1 Goose migration — `financial.payment_destination`** | ☐ Pending | backend-api-architect | Plain SQL (no `DO $$` per project memory). RLS enforced. Backfills `financial.bank_accounts` owner rows. Idempotent + reversible. Update `rls-table-inventory.md` from PREVIEW → APPLIED. |
| **1.2 Goose migration — `financial.disbursement`** | ☐ Pending | backend-api-architect | Same conventions. State CHECK constraint matches lifecycle enum. Indexes per proposal §1.1. |
| **1.3 Domain — `Disbursement` aggregate** | ☐ Pending | backend-api-architect | `internal/modules/financial/domain/disbursement.go` with state-machine transition methods (`RequestSignature`, `MarkDeposited`, `Confirm`, `Validate`, `Cancel`, `Fail`). Domain errors typed. Table-driven unit tests for every illegal transition. |
| **1.4 Domain — `PaymentDestination` aggregate** | ☐ Pending | backend-api-architect | `internal/modules/financial/domain/payment_destination.go` with kind-validating constructors. JSONB `details` schema-checked per kind. |
| **1.5 Repository — `DisbursementRepository`** | ☐ Pending | backend-api-architect | GORM impl uses `database.GetDB(ctx, s.db)` to honour RLS (per `feedback_rls_GetDB`). Methods: `Create`, `GetByID`, `List(filters, pagination)`, `Save`. Tests using the existing testcontainer pattern. |
| **1.6 Repository — `PaymentDestinationRepository`** | ☐ Pending | backend-api-architect | Same pattern. Supports the polymorphic `payee_type`+`payee_id` lookup. |
| **1.7 Service — `DisbursementService`** | ☐ Pending | backend-api-architect | `Create`, `Transition`, `GetByID`, `List`. `Transition` to `deposited` emits one `financial.transactions` row via existing `transactionService` (category resolved per payee_type — `owner_period_payout`, `vendor_payment`, `renter_refund` (new enum), `tax_payment` (new enum), `manual_adjustment` for other). Mock-based unit tests for every transition path. |
| **1.8 Service — `PaymentDestinationService`** | ☐ Pending | backend-api-architect | CRUD + verification. Kind-specific validation via constructor delegation. |
| **1.9 Extend `MovementCategory` enum** | ☐ Pending | backend-api-architect | Add `renter_refund` and `tax_payment` to `internal/modules/financial/domain/movement_category.go`. Update validator. Projector handler stubs return empty entries until Phase 2 wires the proper double-entry shape. |
| **1.10 REST handler — `DisbursementHandler`** | ☐ Pending | backend-api-architect | `internal/modules/financial/presentation/handlers/disbursement_handler.go`. Follow `CLAUDE-API-GUIDELINES.md` template: extract tenant + user from JWT, snake_case DTOs, `presentation.SendSuccessResponse` / `SendErrorResponseWithCode`. `PATCH /:id` routes on body `action` presence (transition vs draft edit). Swagger annotations. |
| **1.11 REST handler — `PaymentDestinationHandler`** | ☐ Pending | backend-api-architect | Same pattern. |
| **1.12 Routes wired** | ☐ Pending | backend-api-architect | `internal/modules/financial/presentation/routes/financial_routes.go`. New route group `/disbursements` + `/payment-destinations`. |
| **1.13 Bootstrap wiring** | ☐ Pending | backend-api-architect | `cmd/api/bootstrap/modules/financial.go` constructs the services + repos + handler, registers them. |
| **1.14 Compatibility shim** | ☐ Pending | backend-api-architect | Old `POST /accounts/owners/{id}/ledger/payouts` rewires internally: create disbursement + atomically transition `draft → pending_signature → deposited`. Existing handler tests stay green. |
| **1.15 Handler tests** | ☐ Pending | backend-api-architect | One test per endpoint: success path + each documented error code. Use the existing handler test pattern from `account_handler.go` neighbours. |
| **1.16 Integration test** | ☐ Pending | backend-api-architect | One end-to-end test that creates a disbursement, runs all transitions, asserts the `financial.transactions` row at `deposited`, and confirms the ledger entries via the projector. Uses testcontainers Postgres + real Goose migrations. |
| **1.17 `make test-unit` + `make test-integration` pass clean** | ☐ Pending | backend-api-architect | No regressions. Pre-existing failures in unrelated packages documented in the PR description (per project memory: there are known-unrelated build failures in `bulk_import_job_adapter.go`, `examples/*`, etc.). |
| **1.18 Update API spec with new endpoints + schemas** | ☐ Pending | backend-api-architect | The CHANGELOG entry is already in place; this task adds the actual path + schema definitions to `openapi.yaml`. |
| **1.19 Update PROGRESS.md** | ☐ Pending | backend-api-architect | Mark Phase 1 complete with commit hash. |

**Phase 1 acceptance**:
- All 19 tasks ✅
- `make build` + `make test-unit` + `make test-integration` exit 0 on the touched packages
- One disbursement of each payee type can be created via the new endpoint (verified via integration test)
- Old `POST /accounts/owners/{id}/ledger/payouts` keeps working unchanged

### Phase 2 — UI: KPI strip + RecordDisbursementModal + list

**Goal:** the operator-facing surface. Replaces the current Payment Center page wholesale.

| Task | Status | Owner | Notes |
|------|--------|-------|-------|
| 2.1 FE service — `disbursementApi.ts` (typed client; snake_case at wire) | ☐ Pending | vue-frontend-architect | |
| 2.2 FE service — `paymentDestinationApi.ts` | ☐ Pending | vue-frontend-architect | |
| 2.3 Pinia store — `disbursements.ts` (list + filters + create + transition) | ☐ Pending | vue-frontend-architect | |
| 2.4 Pinia store — `paymentDestinations.ts` | ☐ Pending | vue-frontend-architect | |
| 2.5 Component — `RecordDisbursementModal.vue` (5-step) | ☐ Pending | vue-frontend-architect | Type → Payee → Amount+artefact → Destination+method → Confirm. Replaces `RecordOwnerPayoutModal`. Keyboard-navigable. Tests. |
| 2.6 Component — `OwnerPaymentDestinations.vue` (embedded in `OwnerDetailView`) | ☐ Pending | vue-frontend-architect | List + add/edit/verify/soft-delete. Reused by the modal's destination picker. |
| 2.7 View — `PaymentCenterView.vue` (replaces noisy `OwnerPaymentDashboard.vue`) | ☐ Pending | vue-frontend-architect | Action-oriented KPI strip + filter chips + disbursement list per Design B. |
| 2.8 Lifecycle transition UI (bulk action toolbar + per-row actions) | ☐ Pending | vue-frontend-architect | |
| 2.9 i18n keys EN + FR under `paymentCenter.*` and `disbursement.*` | ☐ Pending | vue-frontend-architect | |
| 2.10 Vitest specs + at least one Playwright E2E per payee type | ☐ Pending | vue-frontend-architect | |
| 2.11 Wire `RecordOwnerPayoutModal` to delegate to `RecordDisbursementModal` with pre-filled `payee_type=owner` for backwards compat | ☐ Pending | vue-frontend-architect | |
| 2.12 Update PROGRESS.md | ☐ Pending | vue-frontend-architect | |

### Phase 3 — Owner-portal real-time visibility

| Task | Status | Owner |
|------|--------|-------|
| 3.1 Owner portal page lists own disbursements with status timeline | ☐ Pending | vue-frontend-architect |
| 3.2 Bank confirmation document downloadable from statement entry | ☐ Pending | vue-frontend-architect |
| 3.3 State-transition push notification (opt-in per owner) | ☐ Pending | backend-api-architect + vue-frontend-architect |
| 3.4 Backfill historical owner-payout ledger entries into `financial.disbursement` rows so historical view is populated | ☐ Pending | backend-api-architect |

### Phase 4 — Bank reconciliation feed (long-term)

| Task | Status |
|------|--------|
| 4.1 File-feed ingestion (CSV/XML per common regional banks) | ☐ Pending |
| 4.2 Auto-match bank confirmations → auto-transition `deposited` → `confirmed` | ☐ Pending |
| 4.3 Exception queue for unmatched lines | ☐ Pending |

---

## Agent coordination contract

When Phase 1 ships, work is fanned out to multiple agents in parallel where dependencies allow. Each agent gets:

1. **Read first**: this PLAN.md, the proposal doc, and the specific tasks they're assigned
2. **Read also**: `CLAUDE-API-GUIDELINES.md` + project memories on Goose/RLS/snake_case/no-Co-Authored-By
3. **Files YOU may touch**: explicit list per task
4. **Files YOU MUST NOT touch**: explicit list of sibling-agent territory
5. **Report back**: root cause (if diagnostic), changes summary, test results, cross-cutting concerns for sibling agents, PROGRESS.md entry

Tight coordination is **required** when:
- Phase 1.10 (handler) and Phase 1.7 (service) are dispatched in parallel → handler agent depends on service signatures; recommended to do 1.7 first, then 1.10 + 1.11 + 1.12 in parallel
- Phase 1.1 + 1.2 migrations must apply BEFORE any 1.5/1.6 repository tests run (testcontainer setup runs them automatically)
- Phase 2 (UI) blocks on Phase 1 endpoints existing

When dispatching, write the prompt as a self-contained brief (per the parent agent contract): scope, files, constraints, acceptance criteria, expected report shape.

---

## Standing project conventions (apply to every task)

- **No Co-Authored-By footer** in commits or PRs
- **Don't push** branches — user pulls and pushes themselves
- **API params snake_case at wire** (map at the service layer if FE uses camelCase)
- **Backend errors carry codes** — `presentation.SendErrorResponseWithCode(c, status, "CODE", msg, err)`; FE maps codes to i18n keys
- **psql output**: `-c`, not `-tAc`, when sharing
- **DB schema/policy changes**: Goose migration only. Plain SQL preferred (avoid `DO $$` blocks)
- **Read-only psql during debugging** — never mutate state without explicit operator ask
- **Test with real-tenant users** (`king@kcra.com`), not `sysadmin@maagi.com`
- **Router changes must not delete routes** — count before/after if you touch router files
- **Frontend i18n**: every operator-visible string in EN AND FR — no exceptions
- **Test discipline**: `make test-unit` + `make test-integration` exit 0 on touched packages before declaring a phase done

---

## Risks + mitigations

| Risk | Mitigation |
|------|------------|
| `financial.payment_destination` polymorphism makes queries ugly | Constrain to the documented `destination_kind` enum; lean on JSONB GIN index for the `details` blob; never join across destinations of mixed kinds — always filter by kind first |
| Polymorphic `payee_id` makes FK invalid (different tables per payee_type) | Accept that; use the `payee_snapshot` JSONB to freeze display info so historical reads don't break when a payee is hard-deleted; add a per-payee_type resolver in the service layer |
| The `PATCH /:id` "switch on body action" pattern is unusual | Documented in the OpenAPI description AND in the handler godoc; reject ambiguous bodies (action + non-action fields together → 400 `BODY_MIXES_TRANSITION_AND_EDIT`); thorough handler tests |
| Phase 2 UI ships before all payee-type backends are ready (e.g. tax remit picker needs a tax-notice list endpoint that doesn't exist yet) | Each step of the modal's "linked artefact" picker degrades to "skip — record without artefact link" when its source list is empty. Operator can still create the disbursement. |
| Old `bank_accounts` table reads diverge from new `payment_destination` after backfill | One-shot backfill (no dual-write); freeze old table writes by routing the existing `POST /owners/:id/bank-accounts` to ALSO write a `payment_destination` row, then remove old-table read paths in a follow-up. Tracked as a Phase 3 task. |
