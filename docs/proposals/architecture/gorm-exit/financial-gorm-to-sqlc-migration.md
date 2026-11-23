# Financial Module GORM → sqlc/pgx Migration Strategy

> Companion to the per-module plans + the [master plan](./gorm-exit-master-plan.md).
> Financial is the **money-critical core** and is already deep into its sqlc pilot:
> ~55 `*_sqlc_*.go`/`*_pgx_*.go` sibling files + a full `infrastructure/sqlc/gen`
> package. Only **15 non-test files** still import `gorm.io/gorm`, and most are either
> thin dual-path fallbacks, GORM-RLS-wrapper event handlers, vestigial domain tags, or
> dead code.

## Revision History
| Date | Change |
|------|--------|
| 2026-10-04 | **Phase 3 — `ledger_projector.go` → pgx (baseline 23→22).** Turned out far smaller than feared: the inline path was already pgx (`ProjectInlineCtx`/`ProjectInlineOnTx`); the GORM `ProjectInline` didn't exist. Only two real GORM usages remained: (1) `enrichOwnerExpenseMetadata` (the `financial.expenses` status read) — ported to run on its OWN `database.RunInTenantTx(pilotPool, …)` tx, which always does a fresh `pool.Begin`, so a read error can't poison the surrounding write tx (preserves the Bug #502 isolation invariant **structurally**, no migration/SECDEF needed); a missing row → `pgx.ErrNoRows` → "" → "awaiting" (matches the old GORM no-row behaviour); nil-pool guard keeps it non-fatal. (2) `isUniqueConstraintViolation` — dropped the `gorm.ErrDuplicatedKey` clause (the pgconn 23505 string match already covers pgx). Dropped `db *gorm.DB` from the struct + `NewLedgerProjector`/`RegisterLedgerProjector`; bootstrap + ~19 test callers updated; deleted the obsolete GORM/sqlmock `ledger_projector_bug502_test.go`. Verified: events unit + financial unit + ratchet + projector/expense-accrual/alt-B/sales integration suites. **Remaining financial GORM: `domain/invoice.go` + `domain/transaction.go` tags (Phase 6, LAST) + `presentation/handlers/test_helpers.go` (Phase 5, sqlite harness — pre-existing-broken; gates the tag removal).** |
| 2026-10-04 | **Phase 4 — 7 event handlers → pgx background-RLS (baseline 30→23).** Swapped `database.RunInBackgroundRLSContext(h.db, …)` for the proven pgx twin `database.RunInTenantTx(h.pilotPool, tenantID, RoleAppUser, …)` (the pattern already shipped in owner) across `engagement_closed`, `engagement_terminated`, `tenant_account_provisioning`, `renter_statement_issuing`, `invoice_ledger_posting`, `settlement` (all ignored the inner tx — pure pgx-service bodies), and `payment_received` (ported the raw `rental.rent_payments` payment_id link-back to the ambient pgx tx via `tx.Exec($1::uuid/$2::uuid)`, so the `financial.payments` INSERT + link UPDATE now commit atomically on ONE tenant tx instead of split GORM/pgx connections). Each handler drops `db *gorm.DB`→`pilotPool *pgxpool.Pool`; bootstrap wires `app.PilotPgxPool`. Verified: events unit + financial unit + ratchet + the handler integration suites. **Remaining financial GORM: `ledger_projector.go` (Phase 3, highest care — `enrichOwnerExpenseMetadata` owner_expenses read + inline `ProjectInline`/`gorm.ErrDuplicatedKey`), `domain/invoice.go` + `domain/transaction.go` tags (Phase 6, LAST), `presentation/handlers/test_helpers.go` (Phase 5, sqlite GORM harness — already pre-existing-broken).** |
| 2026-10-04 | **Phase 2 (partial) — `renter_account_repository.go` + `repository_factory.go` → sqlc/pgx (baseline 32→30).** renter_account: thin delegators to the existing sqlc reader + pgx CreateCtx/UpdateCtx; drop `db`; constructor takes `pilotPool`. repository_factory loses its `db` field + gorm import (renter_account was the last repo needing it). ~40 integration call sites migrated to the single-arg constructor; nil-pool (GORM-path) secondary repos repointed at the RLS pgx pool; obsolete GORM↔sqlc read-parity blocks + the GORM-tx-context unit test removed. Engagement/owner commit via pgx already, so the prior import FK-23503 hazard is resolved. |
| 2026-10-04 | **Phase 2 (partial) — `ledger_adjustment_repository.go` → sqlc/pgx (baseline 33→32).** The repo is now a thin delegator: `Create`/`Update` → the existing pgx `CreateCtx`/`UpdateCtx` siblings (`ledger_adjustment_pgx_writer.go`); `GetByID`/`List`/`GetPendingApprovals` → the sqlc reader (`ledger_adjustment_sqlc_reader.go`). Dropped `db *gorm.DB` + the GORM read/write fallbacks; constructor is now `NewLedgerAdjustmentRepository(pilotPool)`. The service already used the pgx siblings, so no production behavior change. Deleted the now-obsolete GORM↔pgx parity tests (`ledger_adjustment_write_parity_test.go`, the GORM-parity block in `ledger_adjustment_read_test.go`, the skipped `ledger_adjustment_repository_integration_test.go`) and repointed the remaining integration callers at the pgx pool. Verified: unit (financial app+repos), ratchet, and the ledger-adjustment integration suites (sqlc_pilot + financial) all green. `renter_account` (dual-path, latent FK hazard) is the next Phase-2 slice. |
| 2026-10-02 | Initial plan from module catalog. 8/10 repos in `repository_factory` are already pgx-only; 2 dual-path repos + the RLS-wrapper event handlers + domain tags remain. |

## 1. Where things stand
- `repository_factory.go`: **8 of 10** repos (invoice, payment, transaction, commission, revenue, recurring_schedule, owner_account, ledger, agency_account) are pgx-only. Only `renter_account` still takes the GORM `db`.
- The event handlers hold `db *gorm.DB` **solely** to call `database.RunInBackgroundRLSContext` — a GORM-bound RLS helper with **no pgx twin yet** (building that twin is the key enabler for the handler tier; the owner/user `RunInTenantTx(pool, tenantID, RoleAppUser, …)` is the model).
- 2 files are DEAD (zero callers): `events/event_aware_unit_of_work.go`, `events/postgres_outbox_repository.go`.

## 2. The 15 files, categorized
| Category | Files (lines) | Conversion |
|----------|---------------|------------|
| **(DEAD) delete** | `events/event_aware_unit_of_work.go` (199), `events/postgres_outbox_repository.go` (212) + the unused `CreateUnitOfWork` in `shared/.../event_system.go` | Delete (verify no DI/reflection). Zero behavior change. |
| **(A) Dual-path repos — finish** | `renter_account_repository.go` (420; twin `renter_account_sqlc_reader`+`_pgx_writer`), `ledger_adjustment_repository.go` (196; twin `ledger_adjustment_sqlc_reader`+`_pgx_writer`) | Flip Create/Save to the existing pgx writer, delete GORM read fallbacks, drop `db`. Then `repository_factory.go` (93) loses its `db` field + import automatically. Money-adjacent → run financial integration suites. |
| **(B) Projector tail** | `events/ledger_projector.go` (643; twin `ledger_projector_pgx.go`) | Async `Handle` is already pgx (`RunInTenantTx`). Port `enrichOwnerExpenseMetadata` (one `owner.owner_expenses` read) + `resolveAccountIDs` reads to pgx, flip inline callers to `ProjectInlineOnTx`. Preserve FOR UPDATE ordering / lost-update invariants (documented in the twin). Highest care. |
| **(C) RLS-wrapper event handlers** | `payment_received_event_handler` (463, incl. a raw `tx.Exec` UPDATE on `rental.rent_payments`), `settlement_event_handler` (206), `engagement_terminated_handler` (239), `engagement_closed_handler` (241), `tenant_account_provisioning_handler` (136), `renter_statement_issuing_event_handler` (128, inbox leaf-batch), `invoice_ledger_posting_event_handler` (145, inbox leaf-batch) | Gated on a **pgx background-RLS twin** (see shared-core plan). Then drop each `db`, wrap service/repo calls in the pgx RLS tx, publish via `SaveEventCtx`. Port the raw `rent_payments` UPDATE to pgx. |
| **(C) Scheduler** | `infrastructure/scheduler/financial_scheduler.go` (366, `db`+`SetDB`) | Swap GORM system/background-RLS context closures for `RunInSystemTx` / the pgx background-RLS helper. Orchestration only. |
| **(D) Domain tags (LAST)** | `domain/invoice.go` (767, **59 tags**, `TableName()`), `domain/transaction.go` (624, **72 tags**, `Transaction`/`Commission`/`Revenue` `TableName()`) | Vestigial — full sqlc readers/writers already exist. Strip `gorm:""` + `TableName()` ONLY after every GORM `.Model()/.Create()/.Find()` against these structs is gone (#945 guardrail). |
| **(E) Test anchor** | `presentation/handlers/test_helpers.go` (997, sqlite GORM harness; the ONLY `outbox.NewOutboxStore(gormDB)` constructor caller in the tree) | Migrate the handler tests off the sqlite GORM harness → unpins the outbox GORM constructor. |

## 3. Transactional / outbox coupling
- Financial's application services already publish via the driver-agnostic `SaveEventCtx` (pgx-aware) — financial is NOT one of the outbox GORM blockers (tax + import are).
- The handler tier's only GORM tie is `RunInBackgroundRLSContext`; building its pgx twin unblocks all 7 handlers + the scheduler at once.

## 4. Cross-module contracts (keep stable)
- The repository interfaces in `application/...` (pgx impls already satisfy them).
- Domain event payloads consumed cross-module (ledger/settlement/invoice events).
- `repository_factory` constructor signatures (drop `db` only when renter_account is pgx).

## 5. Phased plan
1. **Deletes** — the 2 dead event files + dead `CreateUnitOfWork`. Instant ratchet −2/−3.
2. **Dual-path repos** — renter_account + ledger_adjustment → pgx writers; drop `repository_factory.db`. (−3)
3. **Projector tail** — `enrichOwnerExpenseMetadata`/`resolveAccountIDs` → pgx; inline → `ProjectInlineOnTx`. (−1)
4. **Background-RLS pgx twin** (shared-core) → then the 7 event handlers + scheduler. (−8)
5. **Test harness** — handler tests off sqlite GORM → unpins outbox constructor.
6. **Domain tag sweep** — strip tags from `invoice.go`/`transaction.go` LAST. (−2)

## 6. Risks & verification
| Risk | Mitigation |
|------|------------|
| Money correctness (balances, ledger double-entry, approvals) | Convert behind unchanged interfaces; run the full financial integration suites; smoke on populated dev DB. |
| Projector lost-update / FOR UPDATE ordering | Preserve the invariants documented in `ledger_projector_pgx.go`; use `ProjectInlineOnTx` within one tx. |
| Handler RLS/role contract (NOINHERIT `maagi_app`, SET ROLE) | The pgx background-RLS twin must replicate SET ROLE + tenant GUC exactly; assert under `SetExecutionRole("app_user")`. |
| Removing domain tags too early breaks AutoMigrate/`schema_check.go` | Keep tags until all GORM query sites gone (#945); re-evaluate `schema_check.go` when tags go. |
| Cross-module test callers | `make pre-push` before every push. |
