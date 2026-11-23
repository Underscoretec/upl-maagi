# pgx Ledger/Account Cluster — Conversion Plan (option 2, phase 2)

## Revision History

| Date       | Change                                                                 |
| ---------- | ---------------------------------------------------------------------- |
| 2026-09-10 | Initial plan: cluster inventory, cross-module seam, enablers, ordering. |

## Goal

Finish "option 2" (see `persistence-abstraction-txmanager.md`): remove **both** gorm
and pgx from the financial **application layer** so the guardrail baseline reaches
zero for these files. The small pure-pgx pilots are done (opening_balance, the 3
invoice generators, invoice_service+audited, renter_statement_issuer — PRs
#817–#820). What remains is the **ledger/account cluster**: large, dual gorm+pgx,
interconnected via the projector + account repos, and — unlike the pilots —
**cross-module** (the owner module reaches into financial's transaction seam).

Pattern to apply (proven by the pilots): `pilotPool *pgxpool.Pool` → `persistence.TxManager`;
`RunInTenantTx(pool,…)` → `WithinTenantTx(ctx,…)`; `*OnTx(tx pgx.Tx)` writer ports →
ctx-only ports backed by `database.InTenantTx`; `numberer.NextOnTx`→`Next(ctx)`;
`outbox.SaveEventOnTx`→`OutboxStore.SaveEventCtx`; drop the driver imports + the now-dead `db` field.

## Cluster inventory (financial application/services)

| Service | gorm remnant | pgx surface (tx sites) | Notes / blocker |
| --- | --- | --- | --- |
| `transaction_service` | `db` field; `CreateTransactionInTx(tx *gorm.DB)` impl; 2 GORM `RunInTransaction` | `CreateTransactionOnTx` exists | `CreateTransactionInTx` is the **cross-module seam** (see below) |
| `owner_account_service` | `db`; `CreateTransactionInTx` port | 15 | account-repo `*OnTx` → ctx-only needed |
| `renter_account_service` | `db`; port; raw `rental.leases` read (`resolveLeaseBillingMode`) | 10 | needs a lease-billing-mode reader enabler |
| `agency_account_service` | `db`; port | 6 | |
| `ledger_adjustment_service` | `db`; port; `Reverse` GORM `RunInTransaction` | 17 | flip `Reverse` |
| `owner_advance_service` | `db`; port; `WriteOff` GORM `RunInTransaction` | 11 | flip `WriteOff` |
| `ledger_service` | `db`; `PostRentCollectionSplit` GORM `RunInTransaction` | 11 | flip `PostRentCollectionSplit` |
| `disbursement_service` | `db` field | 4 | likely just the dead `db` field + ctx-only disbursement writer |
| `payment_center_service` | `db`; GORM `GetDB` **reads** of `financial.transactions` | 5 | **read-heavy** — needs sqlc read migration, not just tx |
| `*_alt_b.go` (agency/renter/ledger_adjustment/ledger_service_expense) | pgx import only | 1–4 each | convert alongside their parent service |

Also in the baseline but **read-heavy** (GORM reads, no/low tx — a distinct
"reads→sqlc" workstream, lower priority): `agency_period_summary_service`,
`financial_dashboard_service`, `recurring_invoice_generation_service`,
`payment_batch_service` (financial), `workflow_service`, `commission_service`.

## The cross-module seam: `CreateTransactionInTx`

`TransactionService.CreateTransactionInTx(ctx, tx *gorm.DB, …)` is declared as a
port by 5 financial services (owner/renter/agency account, ledger_adjustment,
owner_advance) **and called live from the owner module**:
- `internal/modules/owner/application/services/payment_batch_service.go:586` (inside a GORM tx, followed by `tx.Exec` to advance batch state)
- `cmd/api/bootstrap/modules/owner.go:68` (adapter forwarding to it)

Its pgx twin `CreateTransactionOnTx(ctx, tx pgx.Tx, …)` already exists. **It cannot
be deleted** until the owner `payment_batch_service` GORM-tx path (14 gorm refs:
`RunInTransaction` + `tx.Exec` batch-state update) is migrated to a pgx unit-of-work
(`WithinTenantTx` + `CreateTransactionOnTx` + a pgx batch-state update). This is an
**owner-module** change and must precede removing the port from the financial services.

> Lesson already paid: a financial-scoped grep missed this caller and a deletion
> broke the build. **Every cluster step must grep repo-wide (internal + cmd, all
> modules) for callers before removing/altering a symbol.**

## Cross-cutting enablers (do first; each unblocks several services)

1. **Account-repo ctx-only writers** — owner/renter/agency account repos currently
   expose `GetByIDForUpdateOnTx`/`UpdateOnTx` (+ `GetOrCreateOnTx`, vendor). Add
   ctx-only wrappers (`InTenantTx`-backed) OR have the services call them inside
   `WithinTenantTx` via `PgxTxFromContext`. Mirrors the invoice `CreateInvoice(ctx)` enabler.
2. **Ledger-repo ctx-only writers** — `PostEntriesOnTx` etc. → ctx-only wrappers.
3. **Lease-billing-mode reader** — a pgx reader for `SELECT billing_mode FROM rental.leases WHERE id=?` (renter_account.resolveLeaseBillingMode), mirroring `PropertyOwnerReader` (#814). (Cross-schema read of `rental.leases`.)
4. **Owner payment_batch pgx migration** — the prerequisite for deleting `CreateTransactionInTx` (see seam above).

## Non-Alt-B GORM methods to flip (self-contained, can go early)

- `ledger_service.PostRentCollectionSplit` (GORM `RunInTransaction`)
- `ledger_adjustment_service.Reverse`
- `owner_advance_service.WriteOff`

Each: flip to `WithinTenantTx` + ctx-only repo writers (same as the earlier ledger flips), preserving exact ledger/balance behavior + adding a nil-db discriminator test.

## Conversion ordering (least → most coupled)

1. **Enablers** (account-repo + ledger-repo ctx-only writers; lease-billing-mode reader).
2. **`disbursement_service`** — smallest (4 tx, likely just the dead `db` field + ctx-only disbursement writer). Good first full cluster conversion.
3. **`agency_account_service`** (+ `agency_account_service_alt_b.go`) — 6 tx, no extra reads.
4. **The 3 non-Alt-B flips** (PostRentCollectionSplit, Reverse, WriteOff) — self-contained.
5. **`renter_account_service`** (+ alt_b) — after the lease-billing-mode reader.
6. **`owner_account_service`** — 15 tx.
7. **`ledger_adjustment_service`** (+ alt_b) — 17 tx.
8. **`ledger_service`** (+ expense alt_b) — 11 tx, the core; convert after the account services (it composes them).
9. **Owner `payment_batch_service` → pgx**, then **delete `CreateTransactionInTx`** from `transaction_service` + the 5 financial port decls + the 4 test mocks.
10. **`transaction_service`** — its remaining `db` field + 2 `RunInTransaction`; last, since it underpins the others.
11. **`payment_center_service`** — reads→sqlc (separate reads workstream; can also be deferred).

Each service is one verified PR (build + `make test-unit` incl. guardrail at the new
baseline + full financial + `sqlc_pilot` integration), removing its baseline line(s).

## Out of scope / notes

- **Projector `resolveAccountIDs` GORM bridge** (`infrastructure/events/ledger_projector.go`)
  keeps gorm (the `db` field + account identity repos). It is **not** in the guarded
  `application/` tree, so it does **not** block the account/ledger service conversions
  or the baseline. Migrating it is a separate later task (see
  `project_projector_resolveaccountids_gorm_bridge`).
- **Non-financial baseline files** (auth, tenant, user, rental, tax, reporting,
  documents, owner, audit) are each their own module effort — out of scope here.
- The read-heavy financial services (`payment_center`, `financial_dashboard`,
  `agency_period_summary`, …) need a **reads→sqlc** migration distinct from the
  tx-write conversions; sequence them after the write cluster.
