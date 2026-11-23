# Baseline Reconciliation Reports — Proposal B (SQL Views + Ops Script)

**Date:** 2026-05-08
**Status:** Draft
**Related:** [Proposal A — Agency Roll-Up Reports (moved)](../../reporting/agency-financial-rollup-reports.md), [Migration Overview](./migration-overview.md)

## Revision History

| Date | Change |
|------|--------|
| 2026-05-08 | Initial draft. Three SQL views (`v_baseline_renter_payments`, `v_baseline_owner_disbursements`, `v_baseline_expenses_by_bearer`) + `baseline-report.sh` and `baseline-diff.sh` ops scripts. Recommendation: ship before the API alternative if migration onboarding is imminent; otherwise skip straight to the API proposal. |
| 2026-05-08 | Updated cross-link: Proposal A was renamed and moved to `docs/proposals/agency/reporting/agency-financial-rollup-reports.md`. |
| 2026-10-10 | **Reconciliation note:** a renter's balance is now **derived**, not a stored legacy figure — `Σ open invoices − renter credits + opening balance`. When reconciling against the legacy running balance (`mntdu`), compare MAAGI's *computed* statement balance, and account for the on-ledger **`renter_credit`** bucket (the trust identity is `agency_cash = Σ owner payables + deposit_liability + other + renter_credit + agency(commission − opex)`). Pre-window balances live in the `renter_opening_balances` import, not the payment file. |

---

## Problem

Same as Proposal A: the migration operator needs to capture per-renter, per-owner, and per-bearer totals (with yearly breakdowns) **before** loading the final financial CSVs and **after**, so that the delta can be reconciled against what the legacy system says.

This proposal is the **lighter-weight alternative** to building API endpoints. Instead of new HTTP routes and services, ship a small set of SQL views and a shell script that operators run from the migration host. The audience is **migration operators only** — agency end-users would not see this feature.

---

## Proposed Solution

### 1. Three SQL views

Created via a normal Goose migration (`internal/infrastructure/database/migrations/<timestamp>_baseline_reconciliation_views.sql`). Each view encapsulates one aggregation, parameterized at query time by `tenant_id` and (optionally) `as_of_date`.

#### View 1 — `reporting.v_baseline_renter_payments`

```sql
CREATE OR REPLACE VIEW reporting.v_baseline_renter_payments AS
SELECT
  rp.tenant_id,
  l.tenant_user_id                          AS renter_id,
  rprof.renter_code,
  rprof.first_name || ' ' || rprof.last_name AS renter_name,
  EXTRACT(YEAR FROM rp.period_end)::int     AS year,
  COUNT(DISTINCT rp.lease_id)               AS lease_count,
  SUM(rp.total_amount)                      AS total_due,
  SUM(rp.paid_amount)                       AS total_paid,
  SUM(rp.balance)                           AS total_outstanding,
  rp.source                                 AS source,
  MAX(rp.period_end)                        AS latest_period_end
FROM rental.rent_payments rp
JOIN rental.leases l           ON l.id = rp.lease_id
JOIN rental.renter_profiles rprof ON rprof.id = l.tenant_user_id
GROUP BY rp.tenant_id, l.tenant_user_id, rprof.renter_code,
         rprof.first_name, rprof.last_name, year, rp.source;
```

Operator query:

```sql
SELECT * FROM reporting.v_baseline_renter_payments
WHERE tenant_id = '<tenant>'
  AND latest_period_end <= '<as_of_date>'
ORDER BY renter_code, year;
```

#### View 2 — `reporting.v_baseline_owner_disbursements`

```sql
CREATE OR REPLACE VIEW reporting.v_baseline_owner_disbursements AS
-- Cash advances disbursed to the owner.
SELECT
  oa.tenant_id,
  oa.owner_id,
  o.code                                          AS owner_code,
  COALESCE(o.company_name,
           o.first_name || ' ' || o.last_name)    AS owner_name,
  EXTRACT(YEAR FROM oa.disbursed_at)::int          AS year,
  'advance'                                        AS disbursement_kind,
  SUM((oa.principal_amount->>'amount')::bigint)    AS amount,
  oa.principal_amount->>'currency'                 AS currency,
  COUNT(*)                                         AS event_count
FROM financial.owner_advances oa
JOIN owner.owners o ON o.id = oa.owner_id
WHERE oa.status IN ('disbursed','fully_recouped')
GROUP BY oa.tenant_id, oa.owner_id, o.code, o.company_name,
         o.first_name, o.last_name, year, oa.principal_amount->>'currency'

UNION ALL

-- Owner-account ledger debits (e.g., rent forwarded, statement payouts).
SELECT
  le.tenant_id,
  oa2.owner_id,
  o.code,
  COALESCE(o.company_name,
           o.first_name || ' ' || o.last_name),
  EXTRACT(YEAR FROM le.occurred_at)::int,
  'ledger_debit',
  SUM((le.amount->>'amount')::bigint),
  le.amount->>'currency',
  COUNT(*)
FROM financial.ledger_entries le
JOIN financial.owner_accounts oa2 ON oa2.id = le.account_id
JOIN owner.owners o               ON o.id   = oa2.owner_id
WHERE le.account_type = 'owner'
  AND le.entry_type   IN ('debit','payment')
  AND le.source_type <> 'owner_advance_disbursement'  -- avoid double-counting
GROUP BY le.tenant_id, oa2.owner_id, o.code, o.company_name,
         o.first_name, o.last_name, year, le.amount->>'currency';
```

#### View 3 — `reporting.v_baseline_expenses_by_bearer`

```sql
CREATE OR REPLACE VIEW reporting.v_baseline_expenses_by_bearer AS
SELECT
  e.tenant_id,
  e.bearer_type,
  e.bearer_id,
  CASE e.bearer_type
    WHEN 'owner'  THEN COALESCE(o.code,    o.company_name)
    WHEN 'renter' THEN rprof.renter_code
    WHEN 'agency' THEN 'agency'
    ELSE NULL
  END                                          AS bearer_label,
  EXTRACT(YEAR FROM e.incurred_date)::int      AS year,
  e.category,
  e.source_type,
  SUM((e.total_amount->>'amount')::bigint)     AS amount,
  e.total_amount->>'currency'                  AS currency,
  COUNT(*)                                     AS expense_count
FROM financial.expenses e
LEFT JOIN owner.owners o            ON e.bearer_type = 'owner'  AND o.id     = e.bearer_id
LEFT JOIN rental.renter_profiles rprof ON e.bearer_type = 'renter' AND rprof.id = e.bearer_id
GROUP BY e.tenant_id, e.bearer_type, e.bearer_id, bearer_label,
         year, e.category, e.source_type, e.total_amount->>'currency';
```

### 2. Operator script

A bash + psql wrapper at `scripts/legacy-migrate/baseline-report.sh`:

```bash
#!/usr/bin/env bash
# Usage: baseline-report.sh <tenant_id> <output_dir> [as_of_date]
#
# Generates three CSV files for migration reconciliation:
#   1. baseline_renter_payments_<tenant>_<as_of>.csv
#   2. baseline_owner_disbursements_<tenant>_<as_of>.csv
#   3. baseline_expenses_by_bearer_<tenant>_<as_of>.csv
#
# Run BEFORE loading final financial CSVs (to capture pre-state)
# and AFTER (to capture post-state). Diff the two for reconciliation.

set -euo pipefail

TENANT_ID="${1:?tenant_id required}"
OUTPUT_DIR="${2:?output_dir required}"
AS_OF="${3:-$(date -I)}"

mkdir -p "$OUTPUT_DIR"

run_csv () {
  local view=$1; local file=$2; local extra_filter=$3
  podman exec maagi-postgres-dev psql -U maagi_user -d maagi_db -c "\
    COPY (
      SELECT * FROM $view
      WHERE tenant_id = '$TENANT_ID'
      $extra_filter
      ORDER BY 1, 2, 3
    ) TO STDOUT WITH CSV HEADER
  " > "$OUTPUT_DIR/$file"
  echo "  $file ($(wc -l < "$OUTPUT_DIR/$file") rows)"
}

echo "Generating baseline reports for tenant $TENANT_ID as of $AS_OF..."

run_csv "reporting.v_baseline_renter_payments" \
        "baseline_renter_payments_${TENANT_ID}_${AS_OF}.csv" \
        "AND latest_period_end <= '$AS_OF'"

run_csv "reporting.v_baseline_owner_disbursements" \
        "baseline_owner_disbursements_${TENANT_ID}_${AS_OF}.csv" \
        ""  # disbursements use year-bucket; full-year inclusion is fine

run_csv "reporting.v_baseline_expenses_by_bearer" \
        "baseline_expenses_by_bearer_${TENANT_ID}_${AS_OF}.csv" \
        ""

echo "Done. Files written to $OUTPUT_DIR"
```

A diff helper at `scripts/legacy-migrate/baseline-diff.sh`:

```bash
#!/usr/bin/env bash
# Usage: baseline-diff.sh <pre_dir> <post_dir>
#
# For each report kind, joins pre and post on the natural key
# (renter_id+year / owner_id+year / bearer+year) and outputs the delta.
# Use the resulting CSVs as the verification artifact for the agency.
```

### 3. Workflow integration

```
Stage 1: legacy_combo import
   │
   ▼
   ./scripts/legacy-migrate/baseline-report.sh \
     <tenant_id> ./migration-artifacts/pre/  2025-12-31
   │
   ▼
Stage 2: import payments / disbursements / expenses
   │
   ▼
   ./scripts/legacy-migrate/baseline-report.sh \
     <tenant_id> ./migration-artifacts/post/ 2025-12-31
   │
   ▼
   ./scripts/legacy-migrate/baseline-diff.sh \
     ./migration-artifacts/pre/ ./migration-artifacts/post/
   │
   ▼
   Diff CSV → share with agency for sign-off
```

### 4. Verification checklist update

Add to `migration-overview.md` §6:

```diff
+ Before Stage 2:
+ - [ ] ./scripts/legacy-migrate/baseline-report.sh <tenant> ./pre/  <cutoff_date>

  After Stage 2:
+ - [ ] ./scripts/legacy-migrate/baseline-report.sh <tenant> ./post/ <cutoff_date>
+ - [ ] ./scripts/legacy-migrate/baseline-diff.sh ./pre/ ./post/
+ - [ ] Cross-check the diff CSV against the imported source CSV row totals
- [ ] Total renter outstanding matches legacy system
- [ ] Total owner balance matches legacy system
```

---

## Pros / Cons

### Pros

- **Fast to ship** — one migration file (the views) + two short shell scripts. No handlers, no services, no tests beyond a smoke check.
- **Operator-friendly** — doesn't require a running app or auth tokens; works against any environment where `podman exec maagi-postgres-dev psql` (or the equivalent) is available.
- **Easy to evolve** — operators can hand-edit the SQL or add ad-hoc filters without redeploying the API.
- **Reusable from anywhere** — Metabase / Looker / Excel via direct DB connection can point at the views.
- **Diffable** — CSV output goes straight to git or a shared drive as the reconciliation artifact.

### Cons

- **No UI** — agency end-users can't run reports themselves; this stays an internal-ops tool.
- **DB access required** — every operator running this needs psql credentials; not viable for less-trusted contractors.
- **No tenant isolation enforcement** — the script trusts the operator passes the right `tenant_id`. A typo could leak rows. (Mitigation: views could include a `WHERE tenant_id = current_setting('app.tenant_id')` if the app sets that on the connection — but operators connecting via psql don't.)
- **No authentication / audit trail** — who ran the report and when isn't recorded. For high-trust customers this matters.
- **Currency naivety** — the views surface `currency` per row but don't enforce single-currency reporting. Operator must filter or pivot.
- **Re-implementation later** — if Proposal A eventually lands, the views might be retained as the data source for the new endpoints, but the scripts will be retired. So some throwaway work.

---

## Comparison Snapshot

| Dimension | Proposal A (API) | Proposal B (Script) |
|-----------|------------------|---------------------|
| Time to implement | ~3–5 days | ~0.5–1 day |
| Ongoing maintenance | New surface to keep tested | Migration + 2 shell scripts |
| Audience | Agency users + ops | Internal ops only |
| Auth & audit | Yes (existing RBAC) | Whatever psql access is granted |
| Schema change | None | Adds three views |
| Reusable beyond migration | Yes (year-end reports, audits) | Limited — would need wrappers |
| CSV diff workflow | Same shape, both pre/post | Same shape, both pre/post |
| Throwaway risk | Low — survives long-term | Moderate — superseded if A lands |

---

## Recommendation

If migration onboarding is happening **in the next few weeks** for a specific agency, ship **B** first — it unblocks the immediate need and produces the same reconciliation artifact. Then build **A** when there's bandwidth, keeping the views from B as the underlying query layer.

If the agency onboarding pipeline is more than a quarter out, skip straight to **A** and avoid the throwaway scripts.

---

## Open Questions (same as Proposal A)

1. Multi-currency tenants — single-currency assumption everywhere, or per-currency rows?
2. "Disbursement" definition — only `owner_advances` or also rent-collected-on-behalf-of-owner ledger debits?
3. Should the diff helper auto-flag rows where pre+import_csv_total != post (the actual reconciliation check), or just emit the deltas?
