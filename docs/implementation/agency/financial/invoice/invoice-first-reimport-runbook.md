# Invoice-first re-import runbook

**Status:** Operational runbook. Executes a clear-and-reimport that lands a tenant's portfolio **invoice-native** (leases `billing_mode='invoice'`, invoices as the source of truth, no schedule feeder). Grounded in [`reimport-invoice-first-behavior.md`](./reimport-invoice-first-behavior.md) (the why) and [`IF6-flag-enablement-runbook.md`](./IF6-flag-enablement-runbook.md) (the flag).

## Revision History

| Date | Change |
|------|--------|
| 2026-08-21 | Initial runbook. Clear → flag ON → import (entities → invoices → payments) → verify, with a per-step verification checklist and rollback. |
| 2026-08-25 | Added a pointer to `reimport.sh --invoice-first` (§4 automation callout); noted that imported invoices post the renter-AR charge leg on issue (§4 step 2); added §5.9 (renter balances reflect invoice charges — **Alt-B-correct**: check `renter_accounts.balance` ≈ invoices outstanding, **not** `source_type='invoice'` ledger rows, which Alt-B doesn't write) and §5.10 (import counts reconcile: created + skipped + failed = total, duplicates counted as skips). |

## 0. The one rule that governs the whole run

`billing_mode` is stamped **per lease at creation, from the global flag** (`lease_service.go:715`). So the flag **must be ON before any lease is imported**, or those leases come in `schedule`-mode and the whole run is legacy, not invoice-first. It is **not** retroactive — you cannot flip the flag afterward to fix already-imported leases; you would have to clear and re-import.

**Order is therefore load-bearing: clear → flag ON + restart → import.**

## Conventions

Shell blocks are marked by where they run: **[App Server]** (the API host), **[DB]** (via the DB container), **[any laptop]** (needs only network/API).

- **Prod** DB access: `docker exec maagi-postgres psql -U maagi_user -d maagi_db -c "…"` (blue/green: the DB host is separate from `maagi-app`; single-g `maagi_user`).
- **Dev** DB access: `podman exec maagi-postgres-dev psql -U maagi_user -d maagi_db -c "…"` (double-g `maagi_user`/`maagi_db`).

Every verification query is tenant-scoped — substitute `:tid` with the target tenant UUID.

## 1. Pre-flight

1. **Confirm the tenant UUID** and that you are pointed at the right environment.
   - [DB] `SELECT id, name FROM tenant.organizations WHERE id = ':tid';`
2. **Back up first** — the clear is a hard delete. Take a DB snapshot / `pg_dump` of the tenant (or full DB) you can restore from.
3. **Dry-run the clear** to see exactly what will be removed (no deletion):
   - [App Server] `bash scripts/clear_tenant_data.sh :tid --dry-run`
   - Review the per-table counts (it covers rental, property, owner, financial — including `invoices`, `payment_allocations`, `ledger_entries`, `renter_accounts`, `owner_accounts`, `payments` — sales, maintenance, tax). This is the comprehensive clear; the older `clear_import_data.sql` does **not** touch financial and must not be used for an invoice-first re-import.
4. **Have the import files staged** (see §4 for shapes/order).

## 2. Clear the tenant

```
[App Server]
bash scripts/clear_tenant_data.sh :tid            # prompts, or add --yes to skip
```

**Verify empty** (all zero):

```
[DB]
SELECT
  (SELECT count(*) FROM rental.leases            WHERE tenant_id=':tid') AS leases,
  (SELECT count(*) FROM rental.rent_payments     WHERE tenant_id=':tid') AS rent_payments,
  (SELECT count(*) FROM financial.invoices       WHERE tenant_id=':tid') AS invoices,
  (SELECT count(*) FROM financial.payment_allocations WHERE tenant_id=':tid') AS allocations,
  (SELECT count(*) FROM financial.ledger_entries WHERE tenant_id=':tid') AS ledger;
```

Leaving stale `financial.invoices`/`ledger_entries` behind is the classic way to corrupt the re-imported books (orphaned arrears, doubled balances) — this check guards against it.

## 3. Turn the flag ON (before importing leases)

Per [`IF6-flag-enablement-runbook.md`](./IF6-flag-enablement-runbook.md): `invoice_generation_enabled` is read from the global singleton **at startup**, so it needs a restart.

- **Dev:** start the API with `INVOICE_GENERATION_ENABLED=true` and restart.
- **Staging/Prod:** plumb via the **GHA variable / `env.template`** pattern (never hand-edit `/opt/maagi/.env`), then redeploy/restart.

**Verify it took effect** — create one throwaway lease (or import a single lease) and confirm it's invoice-mode, or check the effective flag via the app's config/health surface. If a test lease was created, delete it before the real import so numbering stays clean.

## 4. Import — order matters

> **Automation:** `scripts/legacy-migrate/reimport.sh --invoice-first` orchestrates this whole section — it runs the combo import with `skip_payment_schedule=true` (no schedule feeder), then the standalone **Invoices** import, then the invoice-native **`renter_payments_invoice`** payments, in the correct order. It **requires `INVOICE_GENERATION_ENABLED=true`** (guards and refuses otherwise) and is self-documented in its header. Use it for the mechanical run; the manual steps below are the contract it implements and what the §5 checklist verifies.

1. **Entities:** owners → properties → renters → **leases**. (Leases must be created with the flag ON → `billing_mode='invoice'`.)
2. **Invoices — standalone Invoices import** (`EntityTypeInvoices`): one invoice per billed period, **paid AND unpaid**. Unpaid-period invoices land fully outstanding and become the arrears. Run this **before** payments so payments can correlate. Each imported invoice also emits `invoice.created` in-tx (`BuildImportedInvoiceCreatedEvent`, PDF suppressed), so — with the flag ON and the lease invoice-mode — it **posts a renter-AR charge leg** to the ledger on import (verified in §5.9), not just a read-side balance.
3. **Payments — invoice-native importer** (`EntityTypeRenterPaymentsInvoice`, IF-11): each payment becomes a **`financial.payments`** row that settles its invoice via allocation (by-reference `invoice_legacy_id`, or the inline `invoice_*` block). Paid-period invoices drop to `outstanding = 0`. **No `rent_payments` row is written.** A payment that can't be tied to an invoice is recorded flagged **needs-reconciliation** on `financial.payments` (money kept, surfaced in §5.4).

> **Which payment importer?** Use **`renter_payments_invoice`** (invoice-native, no shadow) for an invoice-first re-import. The legacy **`renter_payments`** importer still exists for rollback — it writes the `rent_payments` shadow and is only for schedule-mode / dual-run. Picking the entity type per job *is* the rollback switch.

**File-shape note:** an unpaid period has no payment, so it **cannot** ride the payment file's inline invoice block — it must come through the standalone Invoices import (step 2). Plan for two inputs: an invoices file (all billed periods) and a payments file.

## 5. Post-import verification checklist

Run all against the target tenant. Expected results in **bold**.

1. **All leases are invoice-mode** — expect a single `invoice` row:
   ```
   SELECT billing_mode, count(*) FROM rental.leases WHERE tenant_id=':tid' GROUP BY billing_mode;
   ```
2. **Zero `rent_payments` for invoice-mode leases** — the invoice-native importer writes none, and IF-10 stops the schedule feeder. With the `renter_payments_invoice` importer this is now a strict zero (no shadow rows):
   ```
   SELECT count(*) FROM rental.rent_payments rp
   JOIN rental.leases l ON l.id = rp.lease_id AND l.tenant_id = rp.tenant_id
   WHERE rp.tenant_id=':tid' AND l.billing_mode='invoice';
   ```
   Expect **0**. (A non-zero count means the *legacy* `renter_payments` importer was used, or schedule-feeder leakage — investigate.)
3. **Every settled payment is a `financial.payments` row with an allocation** — the invoice-native identity + join point:
   ```
   SELECT count(*) AS settled_payments FROM financial.payments p
   WHERE p.tenant_id=':tid' AND p.provider='manual'
     AND p.metadata->>'needs_reconciliation' IS DISTINCT FROM 'true'
     AND EXISTS (SELECT 1 FROM financial.payment_allocations a WHERE a.payment_id = p.id);
   ```
   Expect this to match the count of settled payment rows imported.
4. **Invoices exist for billed periods; unpaid ones carry outstanding (arrears):**
   ```
   SELECT status, count(*),
          sum((outstanding_amount->>'amount')::bigint) AS outstanding
   FROM financial.invoices WHERE tenant_id=':tid' GROUP BY status;
   ```
   Expect paid periods at `outstanding = 0` and unpaid/sent invoices carrying the arrears.
5. **Unlinked-payment worklist** (record+flag) — payments recorded but not tied to an invoice; **review and reconcile**. Now lives on `financial.payments` (the reason is in `metadata`):
   ```
   SELECT id, external_reference AS receipt_ref, (amount_json->>'amount') AS amount,
          metadata->>'reconciliation_reason' AS reason
   FROM financial.payments
   WHERE tenant_id=':tid' AND provider='manual' AND metadata->>'needs_reconciliation' = 'true';
   ```
   A non-zero count is expected only for genuine gaps; each should be resolved (create/point the invoice + allocate, or accept as credit).
6. **Re-import safety — every payment has a stable reference** (proposal 18). A `financial.payments` row with an empty `external_reference` is **not** dedupable, so re-running would double-record it. The import log also prints `no_stable_ref=N`; this is the durable check:
   ```
   SELECT count(*) FROM financial.payments
   WHERE tenant_id=':tid' AND provider='manual' AND (external_reference IS NULL OR external_reference = '');
   ```
   Expect **0** before relying on re-runnability. A non-zero count means those payment rows lacked a `transaction_reference` — supply stable references and re-import (after clearing) to make the run idempotent.
7. **Reconciliation delta-0** — the invoice↔ledger reconciliation (IF-1) should reconcile per lease; any lease with needs-reconciliation payments (§5.5) will show a gap until those are cleared.
8. **Spot-check the UI:** owner statement, renter balance, and arrears for a known lease read from the invoices (not schedule) and match the source data.
9. **Renter balances reflect the invoice charges** — the invoice-first path posts a renter-AR charge on invoice issue (`invoice.created` → `InvoiceLedgerPostingHandler.PostCharge`, gated on flag ON + `billing_mode='invoice'`). **Under the Alt-B ledger** (`EventDrivenLedgerForPostChargeToRenter`, the current default) this routes through `TransactionService` + `LedgerProjector` — landing as a `financial.transactions` row projected to the ledger and folded into `renter_accounts.balance` — **not** a `source_type='invoice'` row in `financial.ledger_entries` (querying for that returns 0 by design; don't use it as the check). The durable invariant is that renter balances track invoice outstanding:
   ```
   SELECT
     (SELECT sum((balance->>'amount')::bigint)            FROM financial.renter_accounts WHERE tenant_id=':tid') AS renter_balance_sum,
     (SELECT sum((outstanding_amount->>'amount')::bigint) FROM financial.invoices        WHERE tenant_id=':tid') AS invoices_outstanding_sum;
   ```
   Expect the two sums to **match closely** (small deltas from credits/rounding are fine). A large gap — especially `renter_balance_sum` ≈ 0 while invoices carry outstanding — means the charges did not post: check that the flag was ON in the process that **handled** the `invoice.created` events (a stray non-`dev-hot` API instance runs flag-OFF and silently no-ops the charge — see §7), and that accounts are `billing_mode='invoice'` (§5.1).
10. **Import counts reconcile** — for each import job, `successful (created) + skipped (duplicates) + failed (real errors) = total`. Duplicates of the same `(lease, billing_role, period_start)` are counted as **skipped**, not failed (a legacy export with re-issued/correcting rows for a period is normal, and re-importing would double-bill). A non-zero `failed_records` is a real problem to inspect; a non-zero `skipped_records` is expected and benign:
    ```
    SELECT type, total_records, successful_records, skipped_records, failed_records
    FROM import_management.import_jobs
    WHERE tenant_id=':tid' AND type IN ('invoices','renter_payments_invoice')
    ORDER BY created_at DESC LIMIT 5;
    ```
    Expect `successful + skipped + failed = total` on each row, and `failed_records = 0` (any failures are surfaced in the job's `validation_errors`).

## 6. Rollback

- **Flag:** set `INVOICE_GENERATION_ENABLED=false` (or remove) + restart. New leases revert to `schedule`; already-created invoice-mode leases keep their mode (they're invoice-fed and reconcile delta-0). No data migration to turn it off.
- **Bad import:** re-run `scripts/clear_tenant_data.sh :tid` and restore from the §1 backup, then restart the run.

## 7. Known caveats

- **Two payment importers — pick the invoice-native one.** `renter_payments_invoice` (IF-11) writes **no** `rent_payments` — each payment is a `financial.payments` row + allocation, so §5.2 is a strict zero. The **legacy** `renter_payments` importer still writes the `rent_payments` shadow (settled rows + `ledger_status='unlinked'` for gaps) and exists only for rollback / schedule-mode dual-run; if you use it, §5.2 will be non-zero and the unlinked worklist lives on `rent_payments.ledger_status` instead of `financial.payments`. The invoice-native importer is safe to re-run (idempotency is on `financial.payments` + allocations by receipt, proposal 18 — no shadow needed).
- **The flag is process-wide, not per-tenant.** While it is ON, *every* tenant that creates a lease gets invoice-mode. For a single-tenant re-import on a shared environment, keep the ON window tight (flag ON → import → decide whether to leave on for go-forward).
- **G5 fee composition** affects only *go-forward* first-invoice generation; imported invoices carry their own line items from the export, so G5 is not a blocker for the re-import.
