# Invoice-first re-import — live-smoke checklist

**Status:** Operational checklist. Confirms that every agency- and renter-facing **read surface** returns invoice-native data for an all-invoice tenant — the IF-11 gap program (G2–G9). Run it **after** the DB verification in [`invoice-first-reimport-runbook.md`](./invoice-first-reimport-runbook.md) §5 passes; that runbook proves the data landed correctly, this proves the **app reads it back** correctly.

## Revision History

| Date | Change |
|------|--------|
| 2026-08-23 | Initial checklist. One live check per IF-11 gap-fixed surface (G2b/G2c, G3, G5a/G5b, G6, G7, G8, G9) plus reconciliation delta-0. |
| 2026-08-24 | Corrected from a live dev rehearsal: G3 needs `start_date`/`end_date`; G8 needs `month=` and returns Money objects (arrears is prior-period); G9 body needs `language`+`title`. Recorded the pre-existing `formatCurrency` receipt-render blocker (mode-independent). G5a/G6/G8/G3 verified live on real invoice-mode data. |
| 2026-08-25 | Added check 11 — Financial Overview (Aperçu Financier) `GET /financial/dashboard-kpi`, which now folds invoice-native collected rent (`payment_allocations`) + agency commission (`commission_income` ledger legs) into the KPIs; distinct from G3's `financial-summary`. |

## Why this is a *live* smoke, not a unit/testcontainer pass

Every gap fix crosses the rental/owner/documents → financial boundary and reads RLS-scoped `financial.invoices` / `payment_allocations` under a **tenant-context** connection. Testcontainers run as a single superuser and **miss GRANT/RLS/role bugs** — the exact class that has bitten this program before (e.g. the RLS raw-read that defaulted `billing_mode` to schedule, #610). So this must run against the **populated dev DB** (or the freshly re-imported target), with the API under a **real tenant user** — never `sysadmin@maagi.com` (system-tenant scope gives misleading results for tenant-scoped endpoints).

## Prerequisites

- Runbook §5 DB verification **passed** for the target tenant (`:tid`): all leases `billing_mode='invoice'`, zero `rent_payments`, invoices present, allocations settle paid periods.
- The flag is **ON** and the API was restarted (the leases were imported invoice-mode).
- You have credentials for:
  - an **agency admin / manager** on the target tenant (agency surfaces) — e.g. `king@kcra.com` for KCRA, or `admin@maagi-demo.com` on demo.
  - a **renter** on the target tenant with at least one invoice-mode lease (renter surfaces).
- Pick one **known lease** with a **paid** period and one with an **unpaid/arrears** period — you'll reference both.

## Setup (any laptop with API network access)

```
[any laptop]
export BASE=https://<api-host>/api/v1          # dev: http://localhost:8080/api/v1
# Agency token
export ATOK=$(curl -s $BASE/auth/login -H 'Content-Type: application/json' \
  -d '{"email":"king@kcra.com","password":"<pw>"}' | jq -r '.data.access_token')
# Renter token
export RTOK=$(curl -s $BASE/auth/login -H 'Content-Type: application/json' \
  -d '{"email":"<renter-email>","password":"<pw>"}' | jq -r '.data.access_token')
# Sanity: confirm you are the expected tenant/user, NOT sysadmin
curl -s $BASE/users/profile -H "Authorization: Bearer $ATOK" | jq '.data | {email, tenant_id, roles}'
# → email/tenant_id must be the TARGET tenant's agency user, not sysadmin@maagi.com / the system tenant.
export LEASE=<known-invoice-mode-lease-id>      # a paid-period lease
export ARR_LEASE=<known-arrears-lease-id>       # an unpaid/arrears lease
```

All API responses use the standard `{success, data}` wrapper (snake_case). The pass rule everywhere: **the surface returns real invoice figures, not empty and not lease-template zeros.**

## Per-surface checks

Substitute tokens as noted. Expected result in **bold**.

| # | Gap | Surface | Call | Expect (PASS) |
|---|-----|---------|------|---------------|
| 1 | **G2c** | Renter dashboard cards | `curl -s $BASE/rental/renters/me/home -H "Authorization: Bearer $RTOK" \| jq '{next:.data.next_payment, recent:(.data.recent_payments\|length)}'` | `next_payment` populated (an owed invoice) and/or `recent_payments` **non-empty** — not `null` / `[]`. |
| 2 | **G2b** | Renter payment history | `curl -s "$BASE/rental/renters/me/payments?page=1&limit=20" -H "Authorization: Bearer $RTOK" \| jq '{total:.data.total, first:.data.payments[0]}'` | `total > 0`; each row has real `amount`/`paid_amount`/`status` (paid/overdue/partial/pending). |
| 3 | **G3** | Agency financial summary (KPI) | `curl -s "$BASE/rental/payments/financial-summary?start_date=2025-01-01&end_date=2026-12-31" -H "Authorization: Bearer $ATOK" \| jq '.data \| {collected:.total_collected.amount, outstanding:.total_outstanding.amount, rate:.collection_rate}'` | **`start_date`/`end_date` are required** (YYYY-MM-DD). Amounts are Money objects (`.amount`/`.currency`). Collected / outstanding / rate **include the invoice-mode leases** (non-zero for a tenant with billed + arrears). |
| 4 | **G5a** | Agency per-lease payment list | `curl -s $BASE/rental/leases/$LEASE/payments -H "Authorization: Bearer $ATOK" \| jq '{total:.data.total, rows:(.data.payments\|length)}'` | `total > 0` — invoice rows mapped as payments, not empty. |
| 5 | **G5b** | Agency tenant-wide lists | `for p in "" /overdue /pending; do echo "$p:"; curl -s "$BASE/rental/payments$p?page=1&limit=20" -H "Authorization: Bearer $ATOK" \| jq '.data.total'; done` + `curl -s "$BASE/rental/payments/due-in-range?start_date=2025-01-01&end_date=2026-12-31&page=1&limit=20" -H "Authorization: Bearer $ATOK" \| jq '.data.total'` | Each list **non-empty** for the all-invoice tenant (`overdue` reflects the arrears lease). |
| 6 | **G6** | Per-lease payment summary | `curl -s $BASE/rental/leases/$ARR_LEASE/payment-summary -H "Authorization: Bearer $ATOK" \| jq '{due:.data.total_due, paid:.data.total_paid, arrears:.data.total_arrears, rate:.data.collection_rate}'` | `total_due`/`total_paid`/`total_arrears`/`collection_rate` **reflect the invoice ledger** (arrears lease shows non-zero `total_arrears`), not all-zero. |
| 7 | **G8** | Monthly invoice preview | `curl -s "$BASE/rental/leases/$ARR_LEASE/invoice-preview?month=2026-11" -H "Authorization: Bearer $ATOK" \| jq '.data \| {arrears:.arrears_amount.amount, penalties:.penalties_amount.amount}'` | **`month=YYYY-MM` is required.** Amounts are Money objects (`.amount`). `arrears_amount` is **prior-period** outstanding, so preview a month **after** the arrears lease's unpaid invoices → expect **non-zero** (0 for a month at/before the first unpaid period is correct). |
| 8 | **G9** | Tenant receipt PDF | `curl -s $BASE/documents/generate -H "Authorization: Bearer $ATOK" -H 'Content-Type: application/json' -d "{\"document_type\":\"receipt\",\"language\":\"fr\",\"title\":\"Quittance\",\"entity_ref\":\"lease:$LEASE\",\"data\":{\"billingMonth\":\"<YYYY-MM>\"}}" \| jq '{doc:.data.document_id, pdf:.data.pdf_path}'` then open the PDF/preview | **`language` and `title` are required** in the body; `data` is passed to the assembler as options (`billingMonth`, or `paymentID` = an invoice id). Receipt generates; **paid/amount-due lines match the invoice** (a partially-paid period shows the real paid amount + remaining balance, NOT the lease's nominal rent as fully paid). **⚠ Known blocker (pre-existing, mode-independent): the seeded receipt template calls `formatCurrency` with too few args → render 500. See "Known cautions".** |
| 9 | **G7** | Rent reminders (scheduled job) | Not an on-demand HTTP surface. Confirm indirectly: after the reminder job runs, an invoice-mode renter with a due/overdue invoice has a rent-due / overdue **notification** (check the renter's notifications, or the job log). | Invoice-mode renters **receive** rent-due + overdue reminders (were silent before G7). |
| 10 | **Recon** | Invoice↔ledger delta-0 | `curl -s "$BASE/financial/reconciliation/invoice-ledger?lease_id=$LEASE" -H "Authorization: Bearer $ATOK" \| jq '{match:.data.match, delta:.data.delta}'` | **`match: true, delta: 0`** for a lease with no needs-reconciliation payments. |
| 11 | **KPI** | Financial Overview (Aperçu Financier) | `curl -s "$BASE/financial/dashboard-kpi" -H "Authorization: Bearer $ATOK" \| jq '.data \| {rent:.total_rent_collected.amount, comm:.total_commissions.amount, has:.has_data, n:.transaction_count}'` | Distinct from G3's `financial-summary`. For an all-invoice tenant this adds invoice-native collected rent from `payment_allocations` and agency commission from `commission_income` ledger entries — so `total_rent_collected` and `total_commissions` are **non-zero** and `has_data:true` (they read **0** off `financial.transactions` alone; the fix folds in the invoice-native surfaces). |

### G9 receipt — verify the content, not just the 200

The G9 fix is specifically about the *figures*. For a **partially-paid** period, open the generated receipt and confirm `amountPaid` = the actual allocation sum and `remainingBalance` > 0. A receipt that shows the lease's nominal monthly rent as fully paid means the invoice source did **not** engage (regression to the lease-template fallback) — fail it and check the G9 wiring log line `invoice-native receipt reader wired`.

## Operator DB hints (only if a check fails)

These are for diagnosis, not the primary check (keep the smoke API-driven). Dev: `podman exec maagi-postgres-dev psql -U maagi_user -d maagi_db -c "…"`.

- A read surface returns empty but the invoices exist → suspect the **RLS/tenant-context** path (the adapter reads under tenant context; a GRANT/role gap returns zero rows silently). Compare a direct count: `SELECT count(*) FROM financial.invoices WHERE tenant_id=':tid';`
- G5b returns empty → confirm the gate: the tenant-wide lists route to invoices **only when `rent_payments` is zero**. `SELECT count(*) FROM rental.rent_payments WHERE tenant_id=':tid';` must be **0** (a stray row keeps the schedule-only path).
- G3/G5b show a **doubled** figure → suspect schedule-mode shadow invoices being counted; the queries JOIN `billing_mode='invoice'`, so this should not happen on an all-invoice tenant — investigate any schedule-mode lease.

## Known cautions

- **Real tenant user, never `sysadmin`.** System-tenant scope makes tenant-scoped endpoints read wrong. For negative cases, flip the *real* user's settings temporarily, don't switch to sysadmin.
- **Mixed tenants keep schedule-only lists (by design).** G5b/G2b/G2c route to invoices only when the tenant/renter has **zero** `rent_payments`. On a genuine all-invoice re-import that's the case; if you're smoking a mixed dev tenant, the tenant-wide lists will still read schedule — that's the documented fast-follow (doc 20 §4), not a failure.
- **Don't run the go-forward generator smoke on a DB that already carries smoke dupes** — the unique-index migration (`20260809031929`) fails on pre-existing duplicate postings. Use a fresh DB / the freshly re-imported tenant. (See [`go-forward-readiness.md`](./go-forward-readiness.md).)
- **⚠ Receipt render blocker (pre-existing, mode-independent).** Check 8 (G9) currently 500s with `Helper 'formatCurrency' called with wrong number of arguments, needed 3 but got 1` at `data.amountPaid`. Root cause: the `formatCurrency` handlebars helper needs **amount + currency**, but several seeded *receipt* template blocks call it with only `data.amountPaid`. This breaks **both** schedule- and invoice-mode receipts (verified live), so it is **not** a G9 regression — the G9 assembler produces the data correctly; rendering fails downstream. Must be fixed separately (make the helper tolerant of a missing currency, and/or correct the seeded templates) before G9 receipts render. Until then, treat check 8 as **blocked, not failed**, and verify G9 at the data layer instead (the invoice surfaces as a payment row via check 4 / `GET /leases/:id/payments`).

## Cautionary record — the 5 gaps a prior live smoke found

A single seeded end-to-end test once masked five distinct gaps that only a full live path surfaced. Scrutinise any failure here against these before assuming the fix is wrong:

1. Flag precedence — env overridden by config file (#608).
2. First-invoice composition ignored the country-pack profile (#609).
3. No `renter_account` created on activation (#609).
4. `renter.UserID` guard skipped user-less renters; RLS raw-read defaulted `billing_mode` to schedule (#610).
5. Charge posted twice — idempotency broken under Alt-B (#611).

## Sign-off

| Check | Result | Notes |
|-------|--------|-------|
| 1 · G2c dashboard cards | ☐ pass / ☐ fail | |
| 2 · G2b payment history | ☐ pass / ☐ fail | |
| 3 · G3 financial summary | ☐ pass / ☐ fail | |
| 4 · G5a per-lease list | ☐ pass / ☐ fail | |
| 5 · G5b tenant-wide lists | ☐ pass / ☐ fail | |
| 6 · G6 payment summary | ☐ pass / ☐ fail | |
| 7 · G8 invoice preview | ☐ pass / ☐ fail | |
| 8 · G9 receipt figures | ☐ pass / ☐ fail | |
| 9 · G7 reminders | ☐ pass / ☐ fail | |
| 10 · reconciliation delta-0 | ☐ pass / ☐ fail | |
| 11 · Financial Overview KPI | ☐ pass / ☐ fail | |

All pass → the invoice-native read surfaces are confirmed live for `:tid`; the re-import is complete and safe to hand back to the agency.
