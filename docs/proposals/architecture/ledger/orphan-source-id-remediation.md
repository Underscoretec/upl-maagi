# Ledger orphan `source_id` remediation

## Revision History

| Date       | Author | Change |
|------------|--------|--------|
| 2026-10-06 | sdeby  | Initial draft — characterization + deterministic backfill plan |

## Problem

On every API startup the Phase 2b ledger invariant check
(`cmd/api/init_modules.go`) logs:

```
WARN Ledger invariant violation: entries without source_id exist
  orphan_count=1558
  remediation="Investigate these rows and either backfill source_id or reverse them via LedgerAdjustmentService."
```

`financial.ledger_entries.source_id` (+ `source_type`) is the traceable link from
a ledger entry back to the business object that caused it (a payment, an expense
accrual, a commission, an invoice…). 1558 of 3397 entries (~46%) on Dev have a
NULL `source_id`, so they cannot be traced to their origin and are invisible to
the application-level idempotency guard that keys on `(source_type, source_id)`.

> **Scope note:** all figures below are from the **Dev** database. Production
> must be characterized with the same queries (Appendix A) before any remediation
> runs — counts and the dangling-row set will differ.

## Findings

### The orphans are backfillable — their transactions carry the source

Every orphan has a NOT-NULL `transaction_id`, and the linked
`financial.transactions` row **does** carry `source_type` + `source_id` (the
projector stamps the ledger entry from the transaction; these rows were written
by a path that didn't copy it). So the source is recoverable deterministically by
joining on `transaction_id` — no guessing.

| Orphan transactions by `transaction_type` | count | with source_type | with source_id |
|---|---|---|---|
| expense_accrual  | 758 | 758 | 758 |
| rent_payment     | 13  | 13  | 13  |
| sales_commission | 1   | 1   | 1   |

**Backfill coverage:** 1530 of 1558 orphans (98.2%) join to a transaction that
has both `source_type` and `source_id` → fully recoverable. The remaining **~28**
have a `transaction_id` with no matching `financial.transactions` row (dangling)
and need separate handling (see Remediation step 3).

### Collision-safe

The only uniqueness constraint on `ledger_entries` is
`uq_ledger_entries_transaction_leg (transaction_id, leg_index)`. There is **no**
unique index on `(tenant_id, source_type, source_id)` in the DB (the idempotency
on source is enforced in application code, not the schema). So setting
`source_id`/`source_type` on existing rows — including the multiple legs of one
transaction that share a source — cannot raise a duplicate-key error.

### Timeline — historical, trending down

| Month (2026) | orphans created |
|---|---|
| May  | 508 |
| Jun  | 648 |
| Jul  | 216 |
| Aug  | 24  |
| Sep  | 162 |

No orphans created in October. The one live path we confirmed —
`PaymentService` rent-payment auto-ledger (`payment_service.go:1085`) — **now
stamps** `SourceType:"payment"` / `SourceID:&paymentID`, so it is not a current
source of orphans. The bulk (expense_accrual) predates the fix window. The
declining trend is consistent with the write paths having been progressively
corrected, but this is **not proof** every path is fixed (see step 2).

## Remediation

Three independent steps; do them in order. Nothing here is executed yet — this is
a draft for approval. Per the repo's no-mutation rule, the backfill runs only
after sign-off and after Appendix A is run against Production.

### 1. Deterministic backfill (the 1530)

A forward-only goose migration copies the source from each orphan's transaction:

```sql
UPDATE financial.ledger_entries le
SET source_type = t.source_type,
    source_id   = t.source_id,
    updated_at  = now(),
    updated_by  = '00000000-0000-0000-0000-000000000000'  -- system
FROM financial.transactions t
WHERE le.transaction_id = t.id
  AND le.source_id IS NULL
  AND t.source_id IS NOT NULL
  AND t.source_type IS NOT NULL AND t.source_type <> '';
```

- Idempotent (`WHERE le.source_id IS NULL`) — re-runnable, no-op once applied.
- Collision-safe (only `(transaction_id, leg_index)` is unique).
- Runs under `migration_role`, which owns `financial.ledger_entries`.
- Behaviour-neutral: `source_*` is metadata/traceability only; no amount, balance,
  account, or leg changes — reported figures are untouched.

### 2. Root-cause audit (prevent regression)

Before/while backfilling, audit every code path that writes `ledger_entries` to
confirm each stamps `source_type`/`source_id`:

- `ledger_service_rent.go` / `ledger_service_expense.go` (+ their `_alt_b`
  variants), `agency_account_service.go`, `owner_advance_service.go`,
  `ledger_adjustment_service.go`, and `ledger_projector_derive.go`.
- The request types already carry `SourceType`/`SourceID`; the gap is **call
  sites** that leave them empty (the rent-payment path was exactly this until it
  was fixed at `payment_service.go:1091-1092`).
- Keep the startup invariant WARN as the regression tripwire; additionally
  consider surfacing `orphan_count` as a Prometheus gauge so a post-backfill
  uptick is alertable rather than buried in logs.

> A DB-level `NOT NULL` on `source_id` is **not** recommended yet — it would hard-
> fail any legitimate path that cannot resolve a source, turning a soft invariant
> into a boot/commit failure. Revisit only after step 2 proves every path stamps
> it.

### 3. The ~28 dangling orphans

Orphans whose `transaction_id` has no `financial.transactions` row can't be
backfilled from a transaction. For each:

- Inspect `entry_type`, `description`, `amount`, `account_id`, `created_at` to
  identify the true source (likely a payment reference embedded in
  `description` = `"Payment PAY_…"`).
- If a real source is identifiable → targeted `UPDATE` (one-off, reviewed).
- If not recoverable → reverse via `LedgerAdjustmentService` (preserves
  double-entry integrity) rather than deleting, and document why.

## Verification

- Post-backfill: `SELECT count(*) FROM financial.ledger_entries WHERE source_id IS NULL`
  → equals only the unresolved dangling set (then 0 after step 3).
- Startup invariant check logs the "passed" INFO line.
- Spot-check a sample of backfilled rows: `le.source_id = t.source_id` and
  `le.source_type = t.source_type` for their `transaction_id`.
- Re-run Appendix A to confirm no new orphans appear after a full
  payment/expense/commission cycle (guards against a still-broken path from
  step 2).

## Rollout

1. Run Appendix A on **Production** — capture real counts + the dangling set.
2. Land step 2 code audit/fixes first (so the backfill isn't immediately re-dirtied).
3. Ship the step 1 backfill migration; verify on Dev, then Prod.
4. Handle step 3 dangling rows as a reviewed one-off per environment.

## Out of scope

- Changing the ledger double-entry model or the idempotency strategy.
- Adding a `(tenant_id, source_type, source_id)` unique index (separate decision;
  would need dedup first).

## Appendix A — characterization queries (read-only)

```sql
-- Orphan count + backfillability
SELECT count(*) AS orphans,
       count(*) FILTER (WHERE t.source_id IS NOT NULL AND t.source_type IS NOT NULL AND t.source_type <> '') AS backfillable
FROM financial.ledger_entries le
LEFT JOIN financial.transactions t ON t.id = le.transaction_id
WHERE le.source_id IS NULL;

-- Dangling (no matching transaction)
SELECT count(*) FROM financial.ledger_entries le
LEFT JOIN financial.transactions t ON t.id = le.transaction_id
WHERE le.source_id IS NULL AND t.id IS NULL;

-- Breakdown by source transaction type
SELECT t.transaction_type, count(*)
FROM financial.ledger_entries le JOIN financial.transactions t ON t.id = le.transaction_id
WHERE le.source_id IS NULL GROUP BY 1 ORDER BY 2 DESC;
```
