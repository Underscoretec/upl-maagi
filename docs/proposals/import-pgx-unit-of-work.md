# Import as a single pgx unit-of-work (fixes zero-commission regression)

## Revision History

| Date | Change |
|------|--------|
| 2026-09-13 | Initial plan — root cause + staged migration (B-full, atomicity folded in) |

## Problem

After the financial-module GORM→pgx migration, a data reimport leaves the agency
dashboard **Total Commissions = 0** (dev), while prod (pre-pgx build) shows the
correct ~19,024,040 XOF. Rent-collected is identical on both, so only commissions
are affected.

### Root cause — a mixed-driver transaction

The whole import job runs inside **one GORM transaction**:
`import_event_handler.go:153` → `RunInBackgroundRLS` → `database.RunInBackgroundRLSContext`
(`tenant_context.go:306` `sqlDB.BeginTx`), committed only when the job finishes.

Entity writes (owner, property, unit, **engagement**, renter, **lease**) go through
still-GORM repos (`database.GetDB(ctx)`), so they are **uncommitted** for the whole
job. But several financial writers were already flipped to pgx (`WithinTenantTx` /
`CreateCtx` on `app.PilotPgxPool`) — a **separate connection** that cannot see the
import's uncommitted GORM rows. Two failures result, same cause:

1. **FK 23503** — `RenterAccountService.CreateRenterAccount` (pgx) inserts
   `financial.renter_accounts.engagement_id`; the FK
   `fk_renter_accounts_engagement → engagement.engagements` can't see the
   uncommitted GORM engagement → `634/636` accounts fail (only the 2 with a NULL
   engagement_id succeed). Logged as `"failed to create RenterAccount … (pgx): …
   fk_renter_accounts_engagement (SQLSTATE 23503)"`.
2. **Wrong billing mode** — `resolveLeaseBillingMode` (pgx reader) can't see the
   uncommitted GORM lease, so it falls back to `schedule`. The imported leases are
   correctly `invoice` (943/943), but the accounts (if they were created) would be
   `schedule`.

With almost no renter accounts, the invoice-first ledger poster's
`resolveRenterAccount` returns not-found and skips every charge/payment leg
(`"could not resolve renter account for invoice, skipping"`) → no agency-commission
`ledger_entries` → Total Commissions 0. Even once accounts exist, a `schedule`
billing mode makes `InvoiceLedgerPoster` (IF-9) skip them → still 0. Both must be
fixed, and both are the same visibility bug.

### Why prod works
Prod still uses the **GORM** renter-account writer, which runs on the same
connection/tx as the engagement and lease → sees them → FK passes, billing mode
reads correctly.

### This is an infra-migration ordering violation
The app layer is fully GORM-free (guardrail-enforced). The **infra** layer still
has GORM in 181 files. Financial infra was migrated to pgx **ahead of** the modules
it depends on at write time (engagement, owner, property, rental). Per the project
rule *"migrate each repo to sqlc/pgx before flipping its service; account repos are
coupled to their caller's tx — don't flip them to pgx as leaves ahead of the
caller."*

## Goal

Run the import's per-row entity + financial writes in **one shared pgx
transaction**, so every write sees the others and commits/rolls back atomically.
This fixes commissions (FK + billing mode) AND the latent atomicity/orphan hazards
(all the already-pgx writes currently escape the GORM tx and commit independently).

## Design

- **One pgx unit-of-work per import row (or per job).** Replace the GORM
  `RunInBackgroundRLSContext` transaction wrapping the import with a pgx
  `TxManager.WithinTenantTx(ctx, tenantID, fn)` (pilot pool, `SET LOCAL ROLE` +
  `app.current_tenant_id`). `database.InTenantTx` already **reuses an ambient pgx
  tx** from ctx, so every writer's `CreateCtx`/`*OnTx` composes into the one tx.
- **Migrate the entity writers GORM→pgx** (sqlc query + generated code + pgx writer
  with `*OnTx(tx pgx.Tx)` + `CreateCtx` via `InTenantTx`), following the
  owner_account template (`owner_account_pgx_writer.go`, `sqlc/queries/owner_account.sql`).
- The already-pgx financial writers (renter/owner/agency/tax accounts, ledger,
  invoice, expense, disbursement, transaction) then **enlist in the shared tx**
  instead of each opening its own.
- **App layer stays driver-free** throughout — services call repo interfaces /
  `TxManager`; only infra gains pgx. Guardrail (`persistence_abstraction_test`)
  must stay green.

## Stages (each a reviewable unit)

**Stage 1 — engagement → pgx** (dependency root; the direct FK target)
- New `internal/modules/engagement/infrastructure/sqlc/{queries/engagement.sql,gen/}`
  (module has no sqlc today) wired into `sqlc.yaml`.
- Queries: Create, Update, FindByPropertyAndType, FindActiveByPropertyAndType,
  GetByID, FindByOwnerID (writes + the dedup reads used during import).
- `engagement_pgx_writer.go` (`CreateOnTx`/`UpdateOnTx`/`CreateCtx`/`UpdateCtx`).
- Wire `app.PilotPgxPool` into the engagement repository (bootstrap).
- **RLS/grants:** `engagement.engagements` currently grants only `app_user`
  (has RLS+FORCE). Add `GRANT … TO maagi_app` (Goose migration) so the pilot pool
  role can DML; confirm the tenant policy uses `app.current_tenant()`.

**Stage 2 — rental → pgx**: lease repo (`lease_repository.go`) + its side-effect
writes (unit/property status via `lease_service.go:794,802,815`, rent_payments via
`rent_payment_repository.go`) + renter-profile repo (`renter_repository.go`).

**Stage 3 — property → pgx**: property (`property_repository.go`) + unit
(`unit_repository.go`) repos.

**Stage 4 — owner → pgx**: owner repo (`owner_repository.go`).

**Stage 5 — import tx boundary (the fold-in)**: replace the import's
`RunInBackgroundRLSContext` with a pgx `WithinTenantTx` unit-of-work; thread the
one tx through every write via ctx/`*OnTx`; make the already-pgx financial writers
enlist in it. Delete no GORM twins until their callers are all pgx.

## RLS / grants checklist (every newly-pgx table)
- `GRANT SELECT, INSERT, UPDATE, DELETE … TO maagi_app` (pilot pool role).
- RLS policy `USING (tenant_id = app.current_tenant())` + `FORCE ROW LEVEL SECURITY`.
- Dev pilot pool may run as superuser (RLS bypassed) — validate with a
  role-accurate (NOSUPERUSER) integration test, not just dev smoke.

## Validation
- **Clean reimport** (NOT `--skip-clean`, which appends duplicates): after Stage 5,
  `financial.renter_accounts` ≈ distinct lease/renter count, `billing_mode='invoice'`,
  `financial.ledger_entries` populated, dashboard Total Commissions ≈ 19,024,040 XOF.
- Role-accurate integration test per newly-pgx table (tenant isolation + grants).
- Atomicity: a forced mid-row failure rolls back the whole row (no orphan pgx rows).
- Guardrail + `make test-unit` green.

## Out of scope (separate follow-ups)
- **Import idempotency on `--skip-clean`**: re-runs duplicate properties/leases/
  engagements/renters (dedup keys not matching). Independent of the driver bug.
- Full 181-file infra GORM removal beyond the import's cluster.

## Rollback
Each stage is additive (pgx writer added alongside GORM) until Stage 5 flips the
caller. If Stage 5 regresses, revert the tx-boundary commit; the entity pgx writers
remain dormant and harmless.
