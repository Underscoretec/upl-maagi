# Owner GORM-Exit — Phase 3: Statements / Financial (money path)

Status: **planned** (owner-core / Phase 2 = PR #1000). This is the plan for the
money-path cluster; execute after #1000 merges.

## Scope

| File | Lines | Role |
|------|------:|------|
| `infrastructure/repositories/owner_financial_repository.go` | 1014 | `FinancialRepository` (26 methods) — statements, rental incomes, expenses, adjustments, payment schedules, balances, batch processing |
| `infrastructure/repositories/owner_statement_tx_writer.go` | 117 | statement persist + outbox unit-of-work |
| `infrastructure/repositories/owner_statement_reader.go` | 87 | 2 ad-hoc read queries (existence check, active-lease property IDs) |
| `infrastructure/events/financial_event_handler.go` | 879 | cross-module event handler (writes DB; 10 GORM/tx touch-points) |
| `domain/financial.go` | — | Category D — `gorm` struct tags (strip last, after AutoMigrate harnesses gone) |

Baseline entries retired by this phase: the four infra files above (financial.go
is a tag-only Category D file kept until the tag sweep).

## Why this is ONE coupled cluster (not independent leaves)

- `owner_statement_tx_writer` calls `w.repo.UpdateStatement/CreateStatement`
  (the GORM `FinancialRepository`) **and** `outboxStore.SaveEvent(ctx, tx *gorm.DB, …)`
  inside one `database.RunInTransaction` (GORM tx). Flipping the writer to pgx
  requires the repo's writes to be pgx (`*OnTx`) and the outbox flush to be
  `SaveEventCtx` — otherwise the pgx write and the GORM-tx outbox row are in two
  different transactions.
- `owner_statement_reader` runs on the caller's **request-scoped GORM RLS tx**
  (`database.GetDB(ctx)`), used mid-batch (existence checks). A pgx pool can't
  see rows written by an uncommitted sibling GORM tx → the regression scar noted
  in `[[project_schedule_mode_ledger_feeder_gap]]`. The reader must flip together
  with the writer/service so all statement I/O rides the same pgx tx.
- `financial_event_handler` writes via the repo/services inside handler tx
  boundaries.

**Rule (from prior phases):** writes migrate WITH their tx boundary; do not
half-flip a flow. Convert the statement I/O + its service orchestration + the
outbox flush in one PR (or a tightly-ordered stack), not piecemeal.

## Money-as-JSONB

`owner.owner_statements` stores Money as **JSONB** `{amount, currency}` across 12
columns: `gross_rental_income, total_expenses, agency_commission, net_amount,
tax_withheld, amount_due, tax_amount` (+ `status_history, metadata,
snapshot_line_items, line_item_annotations, deferred_line_item_ids`). The pgx
scan/value must round-trip `sharedDomain.Money` through its JSONB representation
(mirror the financial module's Money-JSONB handling; see
`[[feedback_money_conversion]]` — never hardcode ×100; XOF exponent 0).
`owner_rental_incomes`, `owner_expenses`, `owner_adjustments` follow the same
Money-JSONB pattern.

## Landmines (verify/decide before writing)

1. **Ghost table `owner.property_ownerships`** — referenced in a live query
   (`owner_financial_repository.go:969`, a balance/aggregation path) but the table
   does NOT exist (only `owner.property_owners`). Same class as the owner-core
   insurance/document/bank findings. Decide per method: fix to `property_owners`
   if that was the intent, or return `ErrNotSupported` if the path is dead.
   Confirm reachability first.
2. **Outbox** — `OutboxStore.SaveEventCtx(ctx, event)` already exists (store.go:164)
   as the ctx-based sibling of the GORM `SaveEvent(ctx, tx, event)`. Confirm it
   enlists in the ambient pgx tx (`database.InTenantTx`/`PgxExecutorFromContext`)
   so the statement write + event row commit atomically.
3. **Two quarantined integration suites** (`owner/integration_tests/`
   `financial_automation_integration_test.go`, `payment_statement_sync_integration_test.go`)
   currently `t.Skip` + hand-rolled schema + no `app_user` role. They must migrate
   to the **Goose Testbed harness** (`internal/shared/integration_tests/owner`) as
   part of this phase, un-skipped, exercising the pgx statement/financial path.
4. **`GetOwnerBalance` / `ProcessPaymentBatch` / `FindIssuedStatementForLeasePayment`**
   are the ledger-adjacent, highest-risk methods — port with the most care and
   the strongest tests (`[[project_owner_payout_balance_double_apply]]`).

## Recommended slice order

1. **Additive pgx primitives** on `OwnerFinancialRepository` (dormant, no caller
   flip) — mirror `owner_pgx_writer.go`: `CreateStatementOnTx/CtxWriter`,
   `UpdateStatementOnTx`, expense/income/adjustment writers, with Money-JSONB
   scan/value helpers. Ship + integration-test in isolation.
2. **Flip statement I/O**: reader + tx_writer + the `OwnerStatementService`
   orchestration to pgx (`InTenantTx` + `SaveEventCtx`) in one PR. Migrate the two
   quarantined suites to Testbed here and un-skip.
3. **Remaining `FinancialRepository` reads/writes** (rental incomes, expenses,
   adjustments, payment schedules, balances, batch) → pgx; resolve the
   `property_ownerships` ghost.
4. **`financial_event_handler`** → pgx (Category C), enlisting in the pgx UoW.
5. Retire the four files from the ratchet baseline.

## Verification cadence (per slice)

Dev-DB SQL smoke of every new query (Money-JSONB round-trips especially) → `go build`
+ integration-test compile → `InfraGorm` ratchet → migrated Testbed suites green →
`make pre-push`. Consolidated integration coverage rides with slice 2 (statement
I/O) and slice 3.

## Open questions

- `property_ownerships` refs: fix-to-`property_owners` vs `ErrNotSupported`? (decide from reachability)
- Do any `FinancialRepository` writes run inside an outer service tx that also
  touches OTHER modules' GORM repos? If so, that boundary must move to pgx too
  (widen the cluster) — audit `OwnerStatementService` / `FinancialIntegrationService`.
