# Lease Payment Grace Period + Period-Based Matching — Implementation Plan

**Proposal:** [../../../../proposals/agency/leases/lease-payment-grace-period-and-period-matching.md](../../../../proposals/agency/leases/lease-payment-grace-period-and-period-matching.md)
**Progress:** [PROGRESS.md](./PROGRESS.md)
**Worktree:** `/Users/seby/Projects/maagi-grace-period` (branch `feat/payment-grace-and-period-matching`, cut from `origin/main` at 4fc6ad24)
**Created:** 2026-06-04
**Status:** Draft — awaiting approval before Phase 1 fan-out.

## Revision History

| Date | Change |
|------|--------|
| 2026-06-04 | Initial plan drafted in the new worktree. Seven phases (BE foundation → matcher → API → import → FE → rollout → source-data handoff). |

---

## Scope summary

Implement the design locked in the proposal:

1. **`payment_profile.grace_days`** — split the existing single `due_day` into contractual due date + grace period. Late-fee/status logic uses `due_date + grace_days`; the schedule generator continues to emit `due_date` at the contractual day.
2. **Lease-anchored `period_index`** (1-based, lease-relative) on `rental.rent_payments` — replaces exact-date matching for recurring payments. Periods are NOT calendar-aligned for non-monthly cadences.
3. **`rental.period_index(d, anchor, freq, basis)` PL/pgSQL function** — single source of truth for the derivation, used by both the Go matcher and the backfill SQL.
4. **`rental.rent_payments.applications` JSONB column** — append-only journal of receipts applied to a period; replaces the dual numeric/JSONB `paid_amount` cache (`paid_amount` becomes a trigger-recomputed denormalisation).
5. **`rental.leases.credit_balance` JSONB column** — for the "hold-as-credit" overpayment policy.
6. **`RecurringPaymentMatcher` service** — pure decision logic over a repo interface. Used by all three import processors and by `CreatePayment` for the interactive flow. Returns one of 7 `MatchKind` outcomes (clean, drift, bootstrap, overpay, duplicate, out-of-bounds, unscheduled).
7. **`DeriveReceiptID` deterministic content-hash idempotency key** — `uuid_v5(tenant, sha256(lease_id‖paid_at‖amount‖currency‖tiebreaker))`. Re-runs are safe by construction; `FindApplicationByReceiptID` confirms the constraint.
8. **Extended `PATCH /api/v1/rental/payments/:id`** — existing endpoint gains `overpayment_policy` field; response gains `applications[]` + `credit_balance_after`. No new endpoint.
9. **Lease detail response** — adds `period{index,label}`, `late_after`, `applications[]`, `credit_balance` per row.
10. **First-payment classifier for imports (§9.1)** — primary path consumes the new `payment_kind` column from the source CSV; heuristic decision tree is the fallback (lease-state inference + chronological position + amount composition).
11. **First-payment composition validation (hard-reject)** — `montant_total == caution + loyer_avance + frais_agence + frais_autres` for source rows tagged `premiere_facture`; mismatches reject with explicit error.
12. **Multi-installment first payments** — multiple source rows with `type_paiement=premiere_facture` aggregate into a single first-payment artefact's `applications[]`.
13. **`coverage_periods` int column** on the import CSV — explicit catch-up / multi-month-prepay support without overpayment-policy heuristics.
14. **`bundle_id` text column** on the import CSV — audit-trail grouping for one physical receipt covering multiple leases.
15. **Frontend payments table** — drops `Late after` column (already conveyed in Payment Terms header), drops per-row helper text, adds `Period` column, status renders "paid (prepaid)" + "Overdue Nd"; expandable row drawer shows the `applications[]` timeline.
16. **Record Payment modal** — extends today's modal with "Applied to" dropdown (matcher-derived target, operator-overridable) and a conditional overpayment radio (apply-to-next / hold-as-credit).
17. **EN + FR i18n** — full key parity for all new strings; period labels, modal copy, summary counters.
18. **Import summary report** — split into recurring-branch + first-payment-branch counters; new `source_marker_missing` counter quantifies heuristic-fallback reliance.
19. **Migration runbook + smoke scripts** — extends the existing `scripts/ops/smoke-lease-cadence.sh` and `scripts/ops/smoke-lease-defaults.sh`; adds verification for the new period_index backfill and the cash-payment idempotency hash.
20. **Source-data preparation handoff for KCRA re-import** — three-tier ask (MUST `type_paiement`, SHOULD `mois_couverts`, COULD `bundle_id`) with hybrid component-column composition (caution / loyer_avance / frais_agence / frais_autres). transform.py maps each new source column to the corresponding backend CSV column.

**Out of scope** (deferred to follow-up):
- `overdue_threshold_days` per-lease setting (flagged in §F.7)
- `payment_profile.security_deposit_months` integer field mirroring `prepaid_rent_months` (flagged in §2.4)
- Refund-policy for overpayments (only apply-to-next + hold-as-credit in scope)
- FX conversion for multi-currency receipts
- Bulk regenerate of historical applications from the legacy `paid_amount` field (one-shot synthesised "legacy lump" application is sufficient)

---

## Operating principles

- **Tests with every change.** New code must ship with passing unit tests; integration tests where there's a service or repo touchpoint. `make test-unit` + `make test-integration` clean on touched packages before phase exit.
- **DDD layering preserved.** Domain code depends on nothing module-specific. Cross-module dependencies go through ports defined in the consuming module and adapters in the producing module — same pattern as `OwnerBalanceProvider`, `LeaseScheduleAttributesProvider`.
- **DB changes via Goose only.** Plain SQL preferred; `-- +goose StatementBegin/End` only when truly needed (memory: `feedback_goose_migrations`). Always rebuild binary after editing a `.sql` file. Migration timestamps use today's actual UTC date (memory: `feedback_migration_timestamps_actual_date`).
- **RLS preserved.** New `rental.rent_payments.applications`, `rental.rent_payments.period_index`, and `rental.leases.credit_balance` columns inherit the existing `FORCE ROW LEVEL SECURITY` + `tenant_isolation` policy. No new tables; no new policies needed. Inventory doc still gets a revision row documenting the additions.
- **API guidelines.** Follow `CLAUDE-API-GUIDELINES.md` — `presentation.SendSuccessResponse` / `SendErrorResponseWithCode`, snake_case JSON tags, tenant + user extracted from JWT, pagination metadata inside `data`.
- **i18n on UI + import errors.** EN + FR ship together with full key parity. Backend returns error codes; FE localises (memory: `feedback_backend_error_codes_not_i18n`).
- **Boot-time migrations** (§13.6 of proposal). No `make migrate`. Migration files are baked into the API binary via `embed.FS`; deploys run them automatically on first boot. Always `go build` after editing `.sql`.
- **No commit, no push by agents.** User tests locally first (memory: `feedback_no_push_before_user_tests`). Agents commit when their slice is green; orchestrator pushes only on user signal.
- **No co-author footer in commits** (memory: `feedback_no_coauthor_footer`).
- **Update PROGRESS.md after each phase**, marking tasks ✅ with a one-line note.

---

## Phase 0 — Setup ✅ (this commit)

| # | Task | Owner | Notes |
|---|---|---|---|
| 0.1 | Create worktree at `/Users/seby/Projects/maagi-grace-period` off `origin/main` | orchestrator | Done. Branch `feat/payment-grace-and-period-matching` tracking `origin/main`. |
| 0.2 | Copy proposal into worktree | orchestrator | Done. `docs/proposals/agency/leases/lease-payment-grace-period-and-period-matching.md`. |
| 0.3 | Create PLAN + PROGRESS | orchestrator | This file + sibling. |
| 0.4 | Single commit "docs: proposal + plan + tracker" | orchestrator | No push. User reviews plan before Phase 1 fan-out. |

---

## Phase 1 — Backend foundation (domain + schema)

**Goal:** lay the substrate. Migrations applied; domain types defined; pure functions tested. No service-layer wiring yet.

**Parallelizable:** 1.1 (migrations) and 1.2 (domain types) can run as parallel agents. 1.3 (tests) depends on both.

### 1.1 Goose migrations (6 files)

Per proposal §5.1 / Appendix D. All migrations go under `internal/infrastructure/database/migrations/` with `date -u +%Y%m%d%H%M%S` prefix.

| # | Migration | What it does | Source |
|---|---|---|---|
| 1.1.1 | `…_add_period_index_to_rent_payments.sql` | Nullable `period_index INT` + partial index on `(lease_id, period_index)` filtered to `payment_kind='recurring'` | §D.1 |
| 1.1.2 | `…_create_period_index_function.sql` | `rental.period_index(d, anchor, freq, basis)` PL/pgSQL function, `IMMUTABLE` | §D.2 |
| 1.1.3 | `…_backfill_period_index_on_rent_payments.sql` | One-shot `UPDATE` filling `period_index` via the function, joined to `rental.leases.start_date` and `settings.payment_profile.{frequency,basis}` | §D.3 |
| 1.1.4 | `…_add_applications_to_rent_payments.sql` | `applications JSONB NOT NULL DEFAULT '[]'` + GIN index using `jsonb_path_ops` | §D.4 |
| 1.1.5 | `…_paid_amount_trigger_from_applications.sql` | `BEFORE INSERT OR UPDATE OF applications` trigger recomputing `paid_amount` from `SUM(applications[].amount.amount)` | §D.5 |
| 1.1.6 | `…_add_credit_balance_to_leases.sql` | `credit_balance JSONB` nullable on `rental.leases` | §D.6 |

**Ordering:** 1.1.1 must precede 1.1.3 (backfill needs the column); 1.1.2 must precede 1.1.3 (backfill calls the function); 1.1.4 must precede 1.1.5 (trigger references the column).

**Verification per file:**
- `bash -n` syntax check on migration runner not applicable (these are .sql files; Goose validates structure at runtime)
- Rebuild API binary; observe Goose log lines reporting each migration applied; verify `goose_db_version` table contains all six version IDs
- Boundary-case verification for the function:
  ```sql
  -- All assertions per §D.2 / Appendix A
  SELECT rental.period_index('2025-02-05', '2025-01-05', 'monthly',   'advance'); -- expect 2
  SELECT rental.period_index('2026-05-15', '2026-02-15', 'quarterly', 'advance'); -- expect 2
  SELECT rental.period_index('2025-02-01', '2025-01-05', 'monthly',   'arrears'); -- expect 1 (clamp)
  ```

### 1.2 Domain types

| # | File | Content |
|---|---|---|
| 1.2.1 | `internal/modules/rental/domain/period_index.go` | `PaymentFrequency`/`MonthsPerPeriod`, `PaymentBasis`, `DerivePeriodIndex`, `monthsBetween` (day-precision), `PeriodRange` — per §E.1 |
| 1.2.2 | `internal/modules/rental/domain/payment_profile.go` (extend existing) | Add `GraceDays *int` field; `EffectiveGraceDays() int` helper; resolver `mergeGraceDays(base, override) → override if non-nil else base` |
| 1.2.3 | `internal/modules/rental/domain/rent_payment.go` (extend existing) | Add `Application` struct + `Applications` slice field on RentPayment; `ApplicationLocation` aux type for repo returns; `OverpaymentPolicy` enum (`PolicyApplyToNext`, `PolicyHoldAsCredit`) |
| 1.2.4 | `internal/modules/rental/domain/lease.go` (extend existing) | Add `CreditBalance *Money` field; `Lease.HoldCredit(amount Money, sourceReceiptID string) error` + `Lease.DrainCredit(amount Money) (drained Money, err error)` |
| 1.2.5 | `internal/modules/rental/domain/payment_kind.go` (already exists per Design A) | No change. PaymentKind enum already defined. |

### 1.3 Domain tests

| # | File | Coverage |
|---|---|---|
| 1.3.1 | `period_index_test.go` | Table-driven; 16+ cases covering monthly/bi-monthly/quarterly/semi-annual/annual × advance/arrears × day-precision edges (Feb 5 vs Feb 4, anchor-day boundaries, year crossings, pre-anchor clamp). Per §E.2. |
| 1.3.2 | `payment_profile_test.go` | `EffectiveGraceDays` (nil → 0, 0 → 0, N → N); resolver merge with three-tier (platform / tenant / lease) and grace_days fall-through |
| 1.3.3 | `rent_payment_test.go` | `Application` JSON round-trip; `OverpaymentPolicy` enum validation; outstanding-amount calc against `Applications` sum |
| 1.3.4 | `lease_credit_test.go` | `HoldCredit` (creates / accumulates), `DrainCredit` (full / partial / over-drain rejected) |

### 1.4 RLS inventory update

Add a new revision row to `docs/implementation/security/dynamic-credentials/rls-table-inventory.md`:

```
| 2026-06-04 | Rev 33 | rental.rent_payments | period_index INT, applications JSONB (added); inherits existing FORCE RLS + tenant_isolation. paid_amount becomes trigger-denormalised from applications. |
| 2026-06-04 | Rev 33 | rental.leases       | credit_balance JSONB (added); inherits existing policy. |
```

**Phase 1 exit criteria:**
- All 6 migrations apply cleanly on a fresh dev DB; `goose_db_version` shows them
- `go build ./internal/modules/rental/...` exit 0
- `make test-unit` clean on `internal/modules/rental/...`
- RLS inventory updated

---

## Phase 2 — Matcher service + repository

**Goal:** the pure decision logic from §E.3 + the repository methods + the receipt-ID hasher. No HTTP handlers yet.

**Parallelizable:** 2.1 (matcher) and 2.2 (repo methods) can run as parallel agents after Phase 1. 2.3 (tests) depends on both.

### 2.1 Matcher service

| # | File | Content |
|---|---|---|
| 2.1.1 | `internal/modules/rental/application/services/recurring_payment_matcher.go` | `RecurringPaymentMatcher` struct + `Match(ctx, leaseID, receiptID, paidAt, amount, policy) (MatchResult, error)` per §E.3. Seven `MatchKind` outcomes. |
| 2.1.2 | `internal/modules/rental/application/services/schedule_bootstrapper.go` | `ScheduleBootstrapper` port + adapter that synthesises missing scheduled rows for in-bounds period_indexes (§9.3 of proposal). Idempotent: unique constraint on `(lease_id, period_index)` prevents race duplicates. |
| 2.1.3 | `internal/modules/rental/application/services/receipt_id.go` | `DeriveReceiptID(tenantID, leaseID, paidAt, amount, ref, chequeNum) string` per §E.4. SHA-256 → UUID v5 with tenant namespace. |

### 2.2 Repository methods

| # | File | Methods to add |
|---|---|---|
| 2.2.1 | `internal/modules/rental/infrastructure/repositories/rent_payment_repository.go` | `FindRecurringByIndex(ctx, leaseID, periodIndex, currency, statuses) (*RentPayment, error)`; `FindOldestUnpaidRecurring(ctx, leaseID, currency) (*RentPayment, error)`; `FindApplicationByReceiptID(ctx, leaseID, receiptID) ([]ApplicationLocation, error)` per §E.5. All use `database.GetDB(ctx, r.db)` for RLS context. |
| 2.2.2 | `internal/modules/rental/infrastructure/repositories/lease_repository.go` (extend) | `HoldCredit(ctx, leaseID, amount, sourceReceiptID) error`; `DrainCredit(ctx, leaseID, amount) (drained Money, err error)`. |

### 2.3 Service + repo tests

| # | File | Coverage |
|---|---|---|
| 2.3.1 | `recurring_payment_matcher_test.go` | Mock repo; exercise all 7 MatchKind outcomes including the duplicate-period and out-of-bounds branches; verify the drift-fallback to oldest-unpaid; verify overpayment split logic for both policies. |
| 2.3.2 | `recurring_payment_matcher_test.go` | Idempotency: same `receiptID` → MatchDuplicate without mutating; different `receiptID` for same (lease, date, amount) when tiebreaker differs → not duplicate. |
| 2.3.3 | `schedule_bootstrapper_test.go` | Idempotent: bootstrap-then-bootstrap-same-period → single row (unique constraint). |
| 2.3.4 | `rent_payment_repository_integration_test.go` (build tag `integration`) | Real PG via testcontainers. `FindApplicationByReceiptID` against a row with split application (1 receipt → 2 application entries on 2 different rows): returns 2 ApplicationLocation entries ordered by period_index. |
| 2.3.5 | `paid_amount_trigger_test.go` (build tag `integration`) | Insert with `applications=[]` → paid_amount.amount=0. Update applications to add one entry → paid_amount recomputes. Update to add second entry → sums correctly. Set applications=[] → paid_amount.amount=0. |
| 2.3.6 | `receipt_id_test.go` | Same inputs → same hash across calls; different `transaction_ref` → different hash; different `cheque_number` (when ref empty) → different hash; empty both → same hash (cash-payment edge — paired with §F note: ID `id_recouvrement` is the upstream tiebreaker). |

**Phase 2 exit criteria:**
- `make test-unit` clean
- `make test-integration` clean (touched packages)
- RLS regression: a tenant-A receipt is never visible to tenant-B `FindApplicationByReceiptID` (added to integration test set)

---

## Phase 3 — API layer

**Goal:** extend the existing endpoints per proposal §7 and §F.6. No new top-level endpoints; only request/response shape changes.

### 3.1 Extend `PATCH /api/v1/rental/payments/:id`

| # | File | Change |
|---|---|---|
| 3.1.1 | `internal/modules/rental/presentation/dto/patch_payment_dto.go` | Add `OverpaymentPolicy *string` field (`"apply-to-next" \| "hold-as-credit"`, default `apply-to-next`); add `AppliedTo *AppliedToSelector` for explicit target override |
| 3.1.2 | `internal/modules/rental/presentation/handlers/payment_patch_handler.go` (`dispatchProcess`) | Call `RecurringPaymentMatcher.Match` inside the existing transaction; write 1-or-2 application entries based on `MatchResult`; populate `applications[]` + `credit_balance_after` in response |
| 3.1.3 | swag annotations + `docs/api/CHANGELOG.md` | New behaviour documented; existing legacy `POST /api/v1/rental/payments/:id/process` continues to work but its body schema gains `overpayment_policy` |

### 3.2 Lease detail response

| # | File | Change |
|---|---|---|
| 3.2.1 | `internal/modules/rental/presentation/dto/lease_response.go` | Add `Period *PeriodInfo` (`{index, label}`), `LateAfter *string` (date), `Applications []ApplicationDTO`, `CreditBalance *MoneyDTO` to each `PaymentRow`. |
| 3.2.2 | `internal/modules/rental/application/services/lease_service.go` (response builder) | Compute `late_after = due_date + grace_days`; serialise `applications[]` from JSONB; pass `credit_balance` from lease row. |
| 3.2.3 | `internal/modules/rental/application/services/period_label_service.go` (new) | Renders `PeriodRange(anchor, freq, idx)` into locale-aware labels per §C.1 (`Jan 2025` / `janv. 2025`; `Feb–Apr 2026` / `févr.–avr. 2026`; cross-year en-dash handling). Accepts a locale parameter (`en`/`fr`); reads from `Accept-Language` header in the handler. |

### 3.3 Tenant defaults + per-lease cadence override

| # | File | Change |
|---|---|---|
| 3.3.1 | `internal/modules/tenant/presentation/dto/lease_defaults_dto.go` | Add `GraceDays *int` to `PaymentProfileDTO`; sparse-merge semantics preserved (existing pattern from Wave 1E). |
| 3.3.2 | `internal/modules/rental/presentation/dto/update_lease_request.go` | Add `GraceDays *int` to the lease `Settings.PaymentProfile` shape. |
| 3.3.3 | swag annotations + CHANGELOG | Document `grace_days` field on both endpoints. |

### 3.4 CSV import — 4 new optional columns (per §F.6)

| # | File | Change |
|---|---|---|
| 3.4.1 | `internal/modules/import/infrastructure/processors/renter_payment_import_processor.go` | Add 4 columns to the schema: `payment_kind`, `line_items`, `coverage_periods`, `bundle_id`. All optional. |
| 3.4.2 | Same | Validation: `payment_kind` enum (`first_payment`/`recurring`); `line_items` JSON-parseable; `coverage_periods >= 1`; `bundle_id` text. |
| 3.4.3 | Same | Pass through to processor's `RentPaymentInput` so the matcher can consume them. |

**Phase 3 exit criteria:**
- `make swagger` regenerates cleanly with the new annotations
- `make test-unit` + `make test-integration` clean
- Manual smoke: PATCH /api/v1/rental/payments/:id with `overpayment_policy: "apply-to-next"` against an overpaid scenario returns the split correctly

---

## Phase 4 — Import pipeline integration

**Goal:** wire the matcher into all three import processors and implement the §9 algorithms end-to-end.

### 4.1 First-payment classifier (§9.1)

| # | File | Change |
|---|---|---|
| 4.1.1 | `internal/modules/import/application/services/payment_kind_classifier.go` (new) | Per-row classifier: explicit CSV column → lease-state inference → chronological position → amount composition. Returns `KindFirstPayment` / `KindRecurring` plus a `ClassificationReason` for the import summary. |
| 4.1.2 | `internal/modules/import/application/services/first_payment_composition_validator.go` (new) | `montant_total == caution + loyer_avance + frais_agence + frais_autres` with ±1 minor-unit tolerance. Hard-reject on mismatch per §F.4 decision. Returns one of: `clean` / `partial` / `excess` / `likely_misclassified`. |
| 4.1.3 | `internal/modules/import/application/services/multi_installment_first_payment_handler.go` (new) | Per §9.1.5: detect installments via explicit column OR cumulative `paid_amount < total_amount` + receipt date within `[lease_start − 60d, lease_start + 30d]`. Appends to existing first-payment row's `applications[]`. |

### 4.2 Per-row processing algorithm (§9.2)

| # | File | Change |
|---|---|---|
| 4.2.1 | `internal/modules/import/application/services/recurring_row_processor.go` (new) | Implements the 10-step algorithm: resolve lease → currency check → derive period_index → find target / bootstrap / drift → split → idempotency → apply → log. Each step's outcome maps to a summary counter. |
| 4.2.2 | Same | `coverage_periods > 1` → spread receipt across N consecutive periods using the matcher's apply-to-next mechanic (deterministic, not heuristic). |

### 4.3 Three processor integrations

| # | File | Change |
|---|---|---|
| 4.3.1 | `internal/modules/import/infrastructure/processors/renter_payment_import_processor.go` | Replace today's exact-date matching with `classifier.Classify(row) → recurringRowProcessor.Process` OR `firstPaymentBranch.Process`. Per-row hook stays small; classification + processing live in the new services. |
| 4.3.2 | `internal/modules/import/infrastructure/processors/lease_onboarding_import_processor.go` | Same wiring. |
| 4.3.3 | `internal/modules/import/infrastructure/processors/legacy_combo_import_processor.go` | Same wiring. |

### 4.4 Import summary report (§9.7)

| # | File | Change |
|---|---|---|
| 4.4.1 | `internal/modules/import/application/services/import_summary.go` (extend) | Add counters: `clean_match`, `bootstrapped`, `partial_top_up`, `drift`, `overpayment_apply_to_next`, `overpayment_held_as_credit`, `already_imported`, `duplicate_period_conflict`, `currency_mismatch`, `outside_lease_term`, `lease_not_found`, `first_payment_clean`, `first_payment_partial`, `first_payment_excess`, `first_payment_likely_misclassified`, `first_payment_bootstrapped`, `source_marker_missing`. |
| 4.4.2 | Same | Per-row drill-down rows include classification reason + `applied_period_index_chosen_by` (`auto` / `import-drift` / `explicit-column`) for auditability. |

### 4.5 transform.py updates (legacy-migrate)

| # | File | Change |
|---|---|---|
| 4.5.1 | `scripts/legacy-migrate/transform.py` | Recognise new source columns: `type_paiement`, `caution`, `loyer_avance`, `frais_agence`, `frais_autres`, `frais_autres_description`, `mois_couverts`, `bundle_id`. |
| 4.5.2 | Same | Map source `type_paiement` values to backend `payment_kind` enum; build `line_items` JSON for `premiere_facture` rows; pass through `mois_couverts` → `coverage_periods` and `bundle_id` unchanged. |
| 4.5.3 | Same | Extend `_validate_renter_payment_row` to enforce composition sum cross-check (hard-reject). |
| 4.5.4 | `scripts/legacy-migrate/test_transform.py` | New tests for each mapping and the hard-reject validation. |

### 4.6 Integration tests

| # | File | Coverage |
|---|---|---|
| 4.6.1 | `internal/modules/import/integration_tests/payment_kind_classification_test.go` | Per-row classification across all 4 signals; explicit column wins; lease-state inference works; chronological-first-row works; amount composition matches/excess/partial/misclassified. |
| 4.6.2 | `internal/modules/import/integration_tests/recurring_matcher_e2e_test.go` | Full §9.1.8 worked example: 6-row mixed CSV → final state matches narrative (`first_payment_clean=1, clean_match=4, partial_top_up=1`). |
| 4.6.3 | `internal/modules/import/integration_tests/import_idempotency_test.go` | Re-import same CSV → all rows recognised as `already_imported`; partially-changed re-import → flagged not silently overwritten. |
| 4.6.4 | `internal/modules/import/integration_tests/cross_tenant_isolation_test.go` | Tenant A imports a receipt; tenant B's matcher cannot see A's rows under any period_index. |

**Phase 4 exit criteria:**
- All 3 processors compile and pass their existing tests + new integration tests
- transform.py tests green
- Manual: run the KCRA-fixture-shaped CSV through `LeaseImportProcessor` end-to-end; summary report shows expected counters

---

## Phase 5 — Frontend

**Goal:** the UI deltas from proposal §8 and Appendix C. EN + FR i18n; component specs deferred per the cadence-phase precedent (services covered).

### 5.1 Settings + lease terms

| # | File | Change |
|---|---|---|
| 5.1.1 | `frontend/maagi-ui/src/features/settings/components/LeaseDefaultsEditor.vue` | Add `grace_days` number field next to `due_day`; inline preview text *"Due {dueDay}, late after {dueDay + graceDays}"*. |
| 5.1.2 | `frontend/maagi-ui/src/features/leases/components/LeasePaymentTermsCard.vue` | Same fields, same preview line. Read mode shows `default` chips on inherited values. |

### 5.2 Payments table (Lease detail Payments tab)

| # | File | Change |
|---|---|---|
| 5.2.1 | `frontend/maagi-ui/src/features/leases/views/LeaseDetailView.vue` | Drop `Late after` column from the table (already in Payment Terms header). Drop per-row helper sub-lines. Add `Period` column. Status renders `paid (prepaid)` / `Overdue Nd` / `partial` / `upcoming`. |
| 5.2.2 | Same | Expandable row drawer: shows the period's `applications[]` timeline (date / amount / method / cheque ref / recorded-by). Drawer reads `payment.applications` from the lease-detail response. |
| 5.2.3 | Same | First row (where `payment_kind=first_payment`) expands to show the composition breakdown (deposit / prepaid lines / fees) per §C.2. |

### 5.3 Record Payment modal

| # | File | Change |
|---|---|---|
| 5.3.1 | `frontend/maagi-ui/src/features/payments/components/RecordPaymentModal.vue` (extend existing) | Add `Applied to` dropdown — pre-selected to matcher-derived target; operator can override (paginated list, unpaid/partial first, then full with a divider). |
| 5.3.2 | Same | Conditional overpayment radio — shown only when `Amount Received > Remaining Balance` on the selected target. Two options (`apply-to-next` default, `hold-as-credit`). `apply-to-next` disabled with tooltip when no next scheduled period exists. |
| 5.3.3 | Same | On submit, PATCH the existing endpoint (`/api/v1/rental/payments/:id` with `{action: "process", overpayment_policy, ...}`). Render the split success toast from the response: *"Apr paid in full; May partial 125 000 F"*. |

### 5.4 i18n (EN + FR full parity)

| # | File | Content |
|---|---|---|
| 5.4.1 | `frontend/maagi-ui/src/locales/enhanced/{en,fr}/leases.json` | `paymentTerms.{dueDay, graceDays, gracePreview}`, period labels (`Jan 2025` / `janv. 2025` + cross-year variants), `paymentStatus.{paidPrepaid, overdueDays, partial, upcoming}`. |
| 5.4.2 | `frontend/maagi-ui/src/locales/enhanced/{en,fr}/payments.json` (extend) | `recordModal.{appliedTo, appliedToHint, overpayWarning, applyToNext, holdAsCredit, splitSuccess}`. Backend error codes mapped to localized messages (memory rule). |

### 5.5 Frontend tests

| # | File | Coverage |
|---|---|---|
| 5.5.1 | `frontend/maagi-ui/src/services/__tests__/leasePaymentsApi.spec.ts` | New service methods + DTO shape; PATCH body assembly with `overpayment_policy`. |
| 5.5.2 | `frontend/maagi-ui/src/services/__tests__/recordPaymentModalLogic.spec.ts` | Pure-logic: split-amount computation as operator types; `apply-to-next` disabled when no next period; backend error code → i18n key mapping. |
| 5.5.3 | Vue component specs | **Deferred** — same precedent as Phase 3.3 in the cadence work. Service-level tests + manual walkthrough sufficient for v1. |

**Phase 5 exit criteria:**
- Vue typecheck clean
- `npm run test:unit` green (touched suites)
- Vite build clean
- Manual walkthrough: record overpayment in modal → success toast shows split; expand a row → drawer shows applications timeline; switch language → all new strings render in FR

---

## Phase 6 — Migration / rollout

**Goal:** operations-ready: runbook, smoke scripts, banner for the KCRA-specific grace tuning.

### 6.1 Operations runbook

| # | File | Content |
|---|---|---|
| 6.1.1 | `docs/operations/lease-grace-and-period-matching-rollout-runbook.md` (new) | Scope, pre-rollout checklist, deployment order, smoke layers, rollback plan (3-tier: code-only / schema rollback via Goose Down / migrator-bypass escape hatch), operator enablement, known pre-existing failures. |
| 6.1.2 | Same | Documents the KCRA-specific tenant default: `grace_days=14` (per §F.7). |
| 6.1.3 | Same | Boot-time migration implications per §13.6: atomic deploy of code + schema; broken migration = API won't boot; no automatic Down. |

### 6.2 Smoke scripts

| # | File | Change |
|---|---|---|
| 6.2.1 | `scripts/ops/smoke-lease-cadence.sh` (extend) | New assertions: import same payment twice → 1 row not 2; import payment dated 1st against `due_day=1, grace_days=4` → binds to scheduled row; import payment dated 6th → binds within grace; overdue computed against `late_after`. |
| 6.2.2 | `scripts/ops/smoke-lease-defaults.sh` (extend) | `grace_days` round-trip on tenant default + per-lease override. |
| 6.2.3 | `scripts/ops/smoke-period-matcher.sh` (new) | End-to-end: create lease → import 6-row mixed CSV (per §9.1.8) → assert final state matches counters; re-run script → all rows `already_imported`. |

### 6.3 Tenant-default flip banner

| # | File | Change |
|---|---|---|
| 6.3.1 | `frontend/maagi-ui/src/features/settings/components/GraceDaysBannerCard.vue` (new) | One-time banner on the Accounting Settings page when tenant currently has `due_day=5, grace_days=0` (legacy) OR when `grace_days < 14` for tenants whose payment history shows median lag > 10 days (KCRA-specific). |
| 6.3.2 | Same | Dismissal stored in `tenant_settings.lease_defaults_grace_prompted_at`. Memory rule: **never auto-flip** — operator action only. |
| 6.3.3 | Feature flag | `lease_cadence_grace_prompt` (existing — already wired by the cadence work). |

### 6.4 Backfill verification

| # | File | Change |
|---|---|---|
| 6.4.1 | `scripts/ops/verify-period-index-backfill.sh` (new) | Read-only. For a tenant, compare `period_index` on every `rent_payments` row to a parallel offline computation (replicates `DerivePeriodIndex` in bash/python from the lease's anchor + cadence). Flags any divergence. |
| 6.4.2 | Documented in runbook | Run on staging before prod cutover; non-zero divergence blocks the deploy. |

**Phase 6 exit criteria:**
- Runbook complete; manually walked
- All 3 smoke scripts green on dev
- Backfill verification script green on a staging snapshot (when available)

---

## Phase 7 — Source-data preparation handoff

**Goal:** ship the §F.4 + §F.5 recommendations as an artifact the agency can read directly + adopt before re-import. Coordinated with the agency operator, not engineered into the codebase.

### 7.1 Standalone handoff document

| # | File | Content |
|---|---|---|
| 7.1.1 | `docs/operations/agency-source-csv-preparation-guide.md` (new) | Excerpts §F.4 + §F.5 of the proposal as a self-contained doc for the agency. Three-tier ask (MUST / SHOULD / COULD); hybrid composition columns; hard-reject validation rule with examples; one sample row per `type_paiement` value (EN + FR labels). |
| 7.1.2 | Same | Includes the KCRA-specific recommendation: `grace_days=14` tenant default. |

### 7.2 transform.py source-validation pass

| # | File | Change |
|---|---|---|
| 7.2.1 | `scripts/legacy-migrate/transform.py` (`_validate_renter_payment_row`, extend) | Three new validators: `type_paiement` enum; composition sum cross-check; `mois_couverts` integer. |
| 7.2.2 | `scripts/legacy-migrate/test_transform.py` | Tests for each validator + roundtrip. |
| 7.2.3 | `scripts/legacy-migrate/README.md` | Document the new source columns and the cross-check behaviour. |

### 7.3 Re-import dry-run plan

| # | File | Content |
|---|---|---|
| 7.3.1 | `scripts/legacy-migrate/examples/kcra/README-reimport.md` (new) | Concrete plan for the KCRA re-import: take the agency's retrofitted CSV → transform → import to a staging tenant → verify import summary counters → review `source_marker_missing` count and address before prod. |

**Phase 7 exit criteria:**
- Handoff doc + agency operator have synced on the source-CSV ask
- transform.py validates the retrofit before letting it through to the importer
- Dry-run plan documented; staging tenant exists for it

---

## Fan-out coordination

When the plan is approved, agents are dispatched per phase with explicit hand-off contracts:

- **Phase 1**: `backend-api-architect` agent does migrations + domain types + tests in one pass (3 parallel sub-tasks within the agent). Reports completion with `make test-unit` output appended.
- **Phase 2**: `backend-api-architect` again — matcher + repo + receipt-id-hasher. Depends on Phase 1.
- **Phase 3**: `backend-api-architect` — API extensions. Depends on Phase 2.
- **Phase 4**: `backend-api-architect` — import pipeline. Depends on Phase 3. May parallelise sub-tasks (classifier, processor, transform.py).
- **Phase 5**: `vue-frontend-architect` — FE table + modal + i18n. May start once Phase 3 API contracts are stable (DTOs frozen).
- **Phase 6**: orchestrator (operations-heavy; runbook drafting, smoke scripts).
- **Phase 7**: orchestrator + agency liaison (docs handoff).

**Orchestrator responsibilities:**
- Verify each agent's work (memory rule: "trust but verify"); spot-check files exist and pass `bash -n` / `go build`
- Update PROGRESS.md after each phase with one-line summary
- Run `make test-unit` + `make test-integration` after each backend phase (per user's standing instruction)
- Run `npx vue-tsc --noEmit` + `npm run test:unit` after each frontend phase
- Collect agent reports; reconcile against actual file diffs
- Surface blockers immediately; do not silently accept "deferred" without flagging in PROGRESS

**No agent commits without orchestrator review.** No push from any agent. User tests locally and approves before any push.

---

## Risk register

| Risk | Mitigation |
|---|---|
| Backfill miscomputes `period_index` for a quarterly lease with mid-year anchor | Phase 1.3 has table-driven tests covering the Feb-15 case; Phase 6.4 verification script reads the live DB and compares against an offline replica computation. |
| Trigger on `applications` causes performance regression on bulk inserts | Trigger uses `OF applications` clause → no fire on updates that don't touch the column. Bulk import inserts the whole row at once (single trigger fire per row). Benchmarked acceptable for KCRA's ~15k rows. |
| Operator opts in to `grace_days=14` then late-fee jobs change behaviour for ALL leases | Tenant-default change applies only to leases without a per-lease override. Existing leases keep their current behaviour. New leases pick up the new default. Banner copy spells this out. |
| KCRA agency can't retrofit source CSV in time → re-import falls through to heuristic-only classification | §9.1 heuristics work without source markers. The `source_marker_missing` counter quantifies the reliance. Operator reviews the import summary before publishing. |
| Import drift policy floods the summary with `drift` flags for a tenant with many historical late payments | Per-tenant "expected drift" threshold defaults to 2 periods; configurable. Below threshold, drift is silent. Discussed with agency before threshold is set. |
| `make swagger` regression (per the cadence phase's known pre-existing financial-handler bug) | Verified before Phase 3 exit. If still pre-existing, document in PROGRESS and continue; not blocking. |
| Vue `tsbuildinfo` cache produces phantom typecheck errors (memory: this happened on cadence) | Document in Phase 5 exit checklist: `rm node_modules/.tmp/*.tsbuildinfo` if typecheck looks wrong. |

---

## Effort estimate

Carried forward from proposal §18, adjusted for added Phase 7:

| Phase | Estimate |
|---|---|
| Phase 1 (foundation) | 1.5 day |
| Phase 2 (matcher + repo) | 1.5 day |
| Phase 3 (API) | 0.75 day |
| Phase 4 (import) | 2.0 day |
| Phase 5 (frontend) | 2.5 day |
| Phase 6 (rollout) | 0.75 day |
| Phase 7 (source-data handoff) | 0.5 day |
| Orchestration overhead (review, integration, PROGRESS updates) | 0.5 day |
| **Total** | **~10 dev-days** |

Reviewer time on top: this plan review, 2× code review (backend, frontend), pilot-tenant verification on staging.
