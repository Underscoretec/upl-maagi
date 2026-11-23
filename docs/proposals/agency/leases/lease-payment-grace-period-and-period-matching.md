# Lease Payment Grace Period & Period-Based Matching — Proposal

**Date:** 2026-06-03
**Status:** Shipped — code-verified 2026-08-08 (see docs/BACKLOG.md §C).
**Related:** `docs/implementation/agency/leases/payment-cadence-and-first-payment/` (shipped Jun 2026, PRs #525 / #526)

## Revision History

| Date | Change |
|------|--------|
| 2026-06-03 | Initial draft — `payment_profile` split into `due_day` + `grace_days`; importer matcher replaced with period-key derivation; backfill plan for existing `due_day=5` leases. |
| 2026-06-03 | Corrected period model: periods are **lease-anchored**, not calendar-anchored. A quarterly lease starting Feb 15 has periods Feb 15-May 14, May 15-Aug 14, etc. — not Q1, Q2. Single `period_index` column (lease-relative, 1-based) replaces `(period_year, period_index)` pair. Updated SQL function signature to take lease anchor. Added Appendix C with EN/FR mockups, including a non-calendar-aligned quarterly example. |
| 2026-06-03 | Reviewer feedback: dropped `Late after` table column (redundant with Payment Terms summary); collapsed helper sub-lines under each payment row. Added new §4.4 covering payment-lifecycle scenarios: partial payments / period top-ups, missed payments, late payments after grace, and overpayment (with allocation model and UI overpayment policy). Added Appendix C.5 with the "Record Payment Received" modal (EN/FR) extending the existing modal with period auto-derivation and the overpayment radio. |
| 2026-06-03 | Corrected §7.4: extend the existing `PATCH /api/v1/rental/payments/:id` (PATCH-with-action) instead of inventing a new `POST /api/v1/rental/leases/:id/payments` endpoint. Documented `POST /api/v1/rental/payments` (`CreatePayment`) fallback for genuinely-orphan receipts. Confirmed the per-period applications drawer stays — it's the timeline view for §4.4's audit-trail goals. |
| 2026-06-03 | Expanded §9 (Import Pipeline) into a complete walkthrough: 10-step per-row algorithm (§9.2), auto-bootstrap for missing schedule rows (§9.3), import-specific drift policy with explicit table vs interactive flow (§9.4), three-layer overpayment policy resolution (§9.5), receipt_id hash-based idempotency (§9.6), structured summary report with named counters (§9.7), and a worked "messy import" example (§9.9). Clarifies the three failure-vs-success outcomes the operator will see in the report. |
| 2026-06-04 | Added §13.6 explaining the boot-time migration model (Goose embedded in API binary; no `make migrate` target; dev vs prod implications). Replaced the partial Appendix B sketch with a full **Appendix D — Implementation Reference: SQL Pack** covering the 4 migrations (period_index column + index, period_index() function, applications JSONB + GIN index, paid_amount trigger). Added **Appendix E — Implementation Reference: Go Pack** with `DerivePeriodIndex` + table-driven tests, `RecurringPaymentMatcher`, deterministic `receipt_id` hashing, and `FindApplicationByReceiptID` (with the rationale: re-run safety for both import and interactive flows, content-hash idempotency, operator-facing split-receipt query). All implementation-reference content is explicitly marked as starter code pending proposal approval. |
| 2026-06-04 | §5.1 rewritten as a 6-row table with one-line summaries and direct cross-references to Appendix D (`§20.1` … `§20.6`), plus an explicit note on inter-migration order constraints (function before backfill, column before trigger). Migration count clarified: 6 SQL files, no separate `grace_days` migration (handled by the code-level value object). Added D.6 for the `credit_balance` migration so every row in the §5.1 table resolves to a working SQL block; renumbered the existing idempotency-check query to D.7. |
| 2026-06-04 | Added §2.4 documenting the typical Ivorian first-payment composition: **2 months security deposit + 2 months prepaid rent** for a monthly cadence, both independently configurable. Clarifies that the renter's next out-of-pocket recurring payment is for period `(1 + prepaid_rent_months)` — i.e. March for a Jan-1 start with 2 prepaid months. Specifies the three rules the recurring matcher and schedule generator must respect (don't hide pre-covered rows, don't double-apply to first-payment-covered periods, first-payment row uses `period_index = 0`). Flagged a future enhancement: a `payment_profile.security_deposit_months` field mirroring `prepaid_rent_months`. Mockup C.2 numbers corrected: First-invoice total 450 000 → 600 000 XOF (3 months → 4 months equivalent); Jan/Feb rows tagged as "(prepaid)" / "(prépayé)" in the Status column; added expanded First-invoice composition drawer (EN + FR). |
| 2026-06-04 | Inserted new §9.1 — Distinguishing first-payment from recurring rows during import. Covers the four signals (explicit CSV column, lease state, chronological position, amount composition), the decision tree, the composition-validation formula (`deposit + prepaid×rent + sum(one-off fees)`), multi-row first-payment installments, the fee-catalog `kind` discriminator (`one_off` / `recurring` / `arrival`), and six edge cases (pre-lease deposit, legacy bootstrap, out-of-order CSV, waived first payment, over-paid+refunded, grandfathered tenant). Added a worked example showing a 6-row mixed CSV with `first_payment_clean=1, clean_match=4, partial_top_up=1`. Renumbered existing §9.1–9.8 → §9.2–9.9 and updated all cross-references. §9.7 (was §9.6) split into "Recurring branch" + "First-payment branch" counters; added `partial_top_up`, `first_payment_clean`, `first_payment_partial`, `first_payment_excess`, `first_payment_likely_misclassified`, `first_payment_bootstrapped`. |
| 2026-06-04 | Real-data calibration pass against the KCRA legacy export (`Paiement_Locataire_2017-2026-v2.csv`, 15,490 rows spanning 2017-2026, the primary tenant for re-import). Added **Appendix F — Real-data calibration & source-data recommendations** (§22) with the headline distribution stats, the 5 remaining real gaps after verifying against `transform.py` output, and a 3-tier source-data ask (MUST: `type_paiement` enum; SHOULD: `mois_couverts` int; COULD: `bundle_id` text) plus the corresponding `transform.py` mappings and backend CSV columns. **Source CSV uses a hybrid schema** for first-payment composition: a `type_paiement` row classifier plus inline component columns (`caution`, `loyer_avance`, `frais_agence`, `frais_autres`) — matches operator workflow (one row per physical receipt) rather than multi-row decomposition. **Validation is hard-reject** on first-payment composition sum mismatches. Brief reference added to §9.1 pointing operators to the source-data primary path; new `source_marker_missing` counter added to §9.7. §7.5 expanded with the 4 new backend CSV columns (`payment_kind`, `line_items`, `coverage_periods`, `bundle_id`). Flagged two future enhancements (not in this proposal): per-lease `overdue_threshold_days` (KCRA's median 8-day lag would render 75% of rows as Overdue under default `grace_days=4`), and a `payment_profile.security_deposit_months` integer field mirroring `prepaid_rent_months`. |
| 2026-08-08 | Status corrected after code-verification — the header had drifted (was "Draft for review"). Evidence: `EffectiveGraceDays()` + `DerivePeriodIndex` (`period_index.go:26`) + matcher hook; migration `20260605162702…`. Tracked in docs/BACKLOG.md §C. |

---

## 1. TL;DR

We currently model lease payment timing with a single `due_day` field on `payment_profile`. This conflates two distinct concepts — **contractual due date** and **end of grace period** — and is causing operator pain on import: a payment dated on the 1st (the day rent is contractually owed) does not match a generated schedule row dated on the 5th (the configured `due_day`), so the importer creates a duplicate row.

This proposal does two things:

1. **Split `payment_profile.due_day` into `due_day` + `grace_days`.** `due_day=1, grace_days=4` represents "owed on the 1st, late after the 5th." Schedule generator emits the contractual date; late-fee / status logic uses `due_day + grace_days`.
2. **Replace exact-date matching in the import pipeline with period-key matching.** Both scheduled rows and incoming payments derive a `period_index` from `(date, lease.start_date, frequency, basis)`; the matcher binds by index, not by exact date. **Periods are lease-anchored, not calendar-anchored** — a quarterly lease starting Feb 15 has periods (Feb 15–May 14), (May 15–Aug 14), etc., not Q1/Q2/Q3/Q4.

The matcher fix is the **root cause** of the duplicate. The model split is the **correct long-term shape** and removes a recurring semantic confusion for operators. Both can ship in one release; the matcher alone can ship first if needed.

---

## 2. Problem

### 2.1 The duplicate

```
Lease setup:    monthly, advance, due_day=5, rent 150 000 XOF
Schedule row:   2025-01-05  unpaid
Import CSV:     paid_at=2025-01-01, amount=150 000 XOF
```

**Today's matcher:** `WHERE lease_id = ? AND due_date = '2025-01-01'` → no match → insert new row dated 2025-01-01, leave 2025-01-05 unpaid.

Result: two rows for January, one marked paid (the imported one) and one still showing as unpaid (the generated one). Owner statements over-count, dashboards mislead, operators must manually reconcile.

### 2.2 The semantic confusion

When asked "what does `due_day` mean?", operators answer two different things:
- "The day the renter contractually owes the rent" (the 1st in most leases here)
- "The last day before late fees kick in" (the 5th)

Today the field models the second, but is named and presented as the first. UI labels, CSV column names, and historical imports all reflect the first interpretation. The model has been silently wrong since the cadence feature shipped.

### 2.3 Scope

This proposal is limited to **recurring rent payments** on residential and commercial leases. Out of scope:
- First-payment artefact internals — already handled separately via `payment_kind='first_payment'`. See §2.4 below for the interaction surface this proposal does need to respect.
- One-off fees and adjustments (no cadence)
- Vendor / utility payments (different domain)

### 2.4 First-payment interaction surface

The first-payment artefact lives outside this proposal but the recurring matcher and the schedule generator need to know what it covers, so the table here doesn't double-bill the renter.

**Typical Ivorian composition** (configurable per lease; both fields independently overridable):

| Component | Default for monthly cadence | Source |
|---|---|---|
| Security deposit | 2× monthly rent (e.g. 300 000 XOF on a 150 000 XOF lease) | `lease.security_deposit` (Money) — operator-entered, no "months" field today |
| Prepaid rent | 2 months of rent | `payment_profile.prepaid_rent_months` (int) |
| Other one-off fees | catalog-driven | `payment_profile.fees[]` |

For a 150 000 XOF monthly lease with the typical defaults, the first invoice totals **600 000 XOF** (300K deposit + 300K prepaid + 0K fees). The renter's **next out-of-pocket recurring payment is due for period (1 + prepaid_rent_months)** — period 3 (March) in this example. Periods 1 and 2 (Jan, Feb) appear on the recurring schedule but their `paid_amount` is set to full from the first-payment receipt at lease activation time; the owner statement attributes them as "recovered from prepayment."

**What this proposal must respect:**

- The schedule generator emits one `rent_payments` row per period from period 1 onwards, regardless of how many are pre-covered. Hiding pre-covered rows would break the owner-statement recovery line.
- The matcher must **not** apply a recurring receipt against a row that's already marked paid by the first-payment artefact. The same-period "already paid" branch in §9.4 handles this (flags as `duplicate_period_conflict`).
- The `period_index` of the first-payment row itself is **0** by convention — distinct from any recurring period. Today's `payment_kind='first_payment'` tag is the discriminator; `period_index = 0` is added by this proposal for indexable lookups (`WHERE payment_kind='first_payment' AND period_index = 0`).

A natural follow-up (NOT in this proposal) would be a `payment_profile.security_deposit_months` field mirroring `prepaid_rent_months`, with the system auto-computing the deposit Money amount from `monthly_rent × security_deposit_months`. Today operators do that arithmetic by hand at lease creation.

---

## 3. Current Model

### 3.1 `payment_profile` (JSONB on `rental.leases.settings` and `tenant.lease_defaults`)

```jsonc
{
  "basis":               "advance" | "arrears",
  "frequency":           "monthly" | "bi_monthly" | "quarterly" | "semi_annually" | "annually",
  "due_day":             1..31,
  "overflow":            "clamp" | "next_month",
  "prepaid_rent_months": int | null
}
```

Resolution: platform default → tenant override → lease override (three-tier merge in `LeaseSettingsResolver`).

### 3.2 Schedule generation (today)

`EffectiveSchedule.DueDateForPeriod(anchor, target)`:
- Advance basis: `due_date = first day of target period, adjusted to due_day`
- Arrears basis: `due_date = first day of (target + 1 period), adjusted to due_day`

Output: one `rental.rent_payments` row per period with `due_date` set to the `due_day`-th day of the appropriate month, `payment_kind = 'recurring'`.

### 3.3 Import matcher (today)

In `LeaseImportProcessor` / `LeaseOnboardingImportProcessor` / `LegacyComboImportProcessor`, the payment-matching step does:

```sql
SELECT * FROM rental.rent_payments
WHERE lease_id = $1
  AND due_date = $2          -- $2 = CSV paid_at, treated as the due date
  AND payment_kind = 'recurring'
LIMIT 1
```

If no row matches, the importer inserts a new one. **This is the bug.** Even when periods align, two different days within the same period don't equate.

---

## 4. Proposed Design

### 4.1 Part A — Split `due_day` into `due_day` + `grace_days`

**New shape:**

```jsonc
{
  "basis":               "advance" | "arrears",
  "frequency":           "monthly" | ...,
  "due_day":             1..31,        // contractual: when rent is owed
  "grace_days":          0..31,        // default 0; "late after due_day + grace_days"
  "overflow":            "clamp" | "next_month",
  "prepaid_rent_months": int | null
}
```

**Semantics:**
- `due_day = 1, grace_days = 4` → rent owed on the 1st, late after the 5th
- `due_day = 5, grace_days = 0` → rent owed on the 5th, late after the 5th (legacy interpretation; default for unmigrated rows)
- `due_day = 1, grace_days = 0` → rent owed on the 1st, late after the 1st

**Resolver merge rules:**
- Both fields are independently overridable per lease (each can be `nil`, falling through to tenant → platform default)
- Tenant default carries both; new tenant setup wizard prompts for both

**Late-fee / status logic** (in `LeaseDomain.ComputeStatusAsOf(payment, asOf)`):
- `effective_late_date = due_date + grace_days`
- If `asOf > effective_late_date AND paid_amount < total_amount` → status `overdue`

**Schedule generator change:**
- Emits `due_date` at the contractual `due_day` (the 1st in the common case)
- `grace_days` is **not** stored on `rent_payments` — it lives on the lease's `payment_profile` and is read at status-eval time

### 4.2 Part B — Period-index matcher

Replace exact-date matching with **lease-anchored period-index** matching.

#### Why lease-anchored, not calendar-anchored

A renter on a **monthly** cadence aligns to calendar months naturally — Feb rent is Feb rent regardless of when the lease started. But a renter on a **quarterly** (or bi-monthly, semi-annual, annual) cadence is paying for a 3-month (resp. 2-/6-/12-month) period anchored to the lease start day. A lease starting **Feb 15, 2025** with quarterly cadence has periods:

| Period | Range |
|---|---|
| 1 | Feb 15 – May 14, 2025 |
| 2 | May 15 – Aug 14, 2025 |
| 3 | Aug 15 – Nov 14, 2025 |
| 4 | Nov 15, 2025 – Feb 14, 2026 |

These do **not** map to Q1/Q2/Q3/Q4. Conflating lease periods with calendar quarters is exactly the kind of mismatch that produces duplicates on import — and would also break owner-statement attribution and renter-facing labels.

#### Period-index derivation

Given a date `d`, lease anchor `a` (= `lease.start_date`), frequency `f`, basis `b`:

```
months_per_period = f.MonthsPerPeriod()    # 1, 2, 3, 6, or 12
months_offset     = months_between(a, d)   # day-precision (Feb 15→May 14 = 2 months, not 3)

period_index(d, a, f, b):
  advance:  max(1, floor(months_offset / months_per_period) + 1)
  arrears:  max(1, floor((months_offset - months_per_period) / months_per_period) + 1)
                 = max(1, floor(months_offset / months_per_period))
```

`months_between(a, d)` uses day-precision: `(d.year - a.year) * 12 + (d.month - a.month) + (d.day < a.day ? -1 : 0)`. This makes period boundaries land on the anchor day-of-month, not the 1st.

#### Worked check (quarterly advance, anchor Feb 15, 2025)

| `d` | `months_offset` | `period_index` (advance) | covers |
|---|---|---|---|
| 2025-02-15 | 0 | 1 | Feb 15 – May 14 |
| 2025-05-14 | 2 | 1 | (still period 1; day < anchor day) |
| 2025-05-15 | 3 | 2 | May 15 – Aug 14 |
| 2025-11-30 | 9 | 4 | Nov 15, 2025 – Feb 14, 2026 |

For **monthly** cadence the math collapses: `period_index = months_offset + 1`, so a lease starting Feb 15 has Period 1 = Feb 2025, Period 2 = Mar 2025, etc. (the day-of-month anchor still matters for boundary precision, but the labels coincide with calendar months by convention).

#### Storage

| Option | Trade-off |
|---|---|
| **Computed** — SQL function `rental.period_index(due_date, anchor, freq, basis)` at query time | No migration on `rent_payments`; flexible. Every list-by-period query pays a function call cost; can't index efficiently. |
| **Stored** — add `period_index INT` to `rental.rent_payments`, populated by generator + matcher | Schema migration + backfill. Indexable: `(lease_id, period_index)`. Fast. |

**Recommendation: stored.** Single int per row, lease-relative, 1-based, never null after backfill. Index `(lease_id, period_index)` is small and exactly matches the matcher's lookup pattern. The SQL function still exists (for backfill and ad-hoc queries) but isn't on the query hot path.

> **Note** — earlier drafts used `(period_year, period_index)` thinking the index could be 1..12 (monthly) or 1..4 (quarterly) within a calendar year. That only works for calendar-aligned leases. The lease-anchored model needs a single monotonically-increasing index per lease, with year/range labels derived at render time.

#### Matcher algorithm (Go pseudocode)

```go
func (m *Matcher) Match(ctx context.Context, leaseID domain.ID, paidAt time.Time, amount domain.Money) (MatchResult, error) {
    lease   := m.repo.GetLease(ctx, leaseID)
    profile := m.resolver.Resolve(ctx, leaseID)             // payment_profile
    idx     := derivePeriodIndex(paidAt, lease.StartDate, profile.Frequency, profile.Basis)

    // 1) Look for an unpaid (or partial) row at the same period_index and same currency.
    row, err := m.repo.FindRecurringByIndex(ctx, leaseID, idx, amount.Currency, statusUnpaidOrPartial)
    if err == nil {
        return MatchResult{Kind: BindToExisting, Row: row}, nil
    }
    if !errors.Is(err, ErrNotFound) {
        return MatchResult{}, err
    }

    // 2) No same-period unpaid row. Fall back to oldest unpaid row of any period (operator may be paying late).
    oldest, err := m.repo.FindOldestUnpaidRecurring(ctx, leaseID, amount.Currency)
    if err == nil {
        return MatchResult{Kind: BindToExistingWithDriftFlag, Row: oldest}, nil
    }

    // 3) Nothing to bind to. Insert as unscheduled, flag for operator review.
    return MatchResult{Kind: InsertUnscheduled, ReviewReason: "no matching scheduled period"}, nil
}
```

The matcher returns a `MatchResult` discriminated by `Kind`; the calling import processor decides whether to write the row directly, partial-update an existing one, or surface the review flag in the import summary.

### 4.3 Part C — Schedule rendering

Two date columns are useful to operators:

| Column | Meaning | Source |
|---|---|---|
| `due_date` (existing) | Contractual date — when rent is owed | Generator output |
| `late_after` (computed) | `due_date + grace_days` — last day before late status | Computed at read time |

`late_after` is exposed in the API as a sibling field; **not stored**. The table view does **not** render it as a column (it's the same value on every row of a given lease — that information belongs in the Payment Terms summary at the top of the tab, not repeated 60 times below). On reports and on individual row tooltips, the "as of" comparison uses `late_after`.

### 4.4 Part D — Payment lifecycle: partial, missed, late, overpayment

The period-matcher gives us "one scheduled row per period." We still need rules for how multiple receipts interact with a single period, and how to handle the cases where the renter's behavior doesn't match the schedule.

#### Data model for receipts vs. periods

Today, `rental.rent_payments` stores a `paid_amount` aggregate per scheduled row; individual receipts that summed into that aggregate are not separately tracked. That works for the simple case but breaks down for:
- partial payments (need history per receipt)
- overpayment split across periods (one receipt, two periods)
- payment-method audit (which receipt was cheque, which was mobile money)

Introduce a JSONB `applications` column on `rental.rent_payments` to capture **the receipts that have been applied to this period row**:

```jsonc
{
  "applications": [
    {
      "receipt_id":       "uuid",            // groups split allocations across periods
      "received_at":      "2025-04-02",      // physical/banking date
      "amount":           { "amount": 75000, "currency": "XOF" },
      "method":           "cheque",
      "transaction_ref":  "TX-12345",
      "cheque_bank":      "SGBCI",
      "cheque_number":    "2113533",
      "cheque_scan_url":  "s3://...",
      "notes":            "partial — operator to follow up",
      "recorded_by":      "user-uuid",
      "recorded_at":      "2025-04-02T14:23:00Z"
    }
  ]
}
```

`paid_amount` becomes `SUM(applications[].amount.amount)` — recomputed on every write to `applications`. We keep the existing `paid_amount` column as a denormalised cache (for index speed on "outstanding" queries); we add a CHECK constraint or trigger to ensure they stay in sync.

#### Scenario 1 — Partial payment / top-up within a period

Renter owes 150 000 XOF for Mar 2025. Pays in two installments:

| Date | Receipt | Application | `paid_amount` after | Status |
|---|---|---|---|---|
| 2025-03-03 | 80 000 XOF | applied to Mar 2025 (period_index=3) | 80 000 | partial |
| 2025-03-12 | 70 000 XOF | applied to Mar 2025 (same period_index) | 150 000 | paid |

Behavior: matcher derives period_index from each receipt independently; both fall in the same period; both append to the same scheduled row's `applications[]`; `paid_amount` recomputes. No new scheduled rows are created. The row's `applications[]` reads as a chronological journal of how the period got paid.

#### Scenario 2 — Missed payment (no receipt by `late_after`)

Period Apr 2025: 150 000 XOF, due 2025-04-01, late after 2025-04-05.

If no receipt arrives by 2025-04-05, the scheduled row's `status` transitions from `unpaid` to `overdue` (computed at query time, not stored — `asOf > late_after AND paid_amount < total_amount`). No new row. No data mutation; the row was always there.

The owner statement for Apr 2025 shows "Rent Apr: 150 000 expected, 0 collected, late since 2025-04-06." The next overdue scan job (`OverdueLeaseScannerJob`) flags the lease for follow-up.

#### Scenario 3 — Late payment (receipt after `late_after`, same period)

Renter finally pays Apr 2025 on 2025-04-20.

| Date | Receipt | Derived period_index | Matches | Outcome |
|---|---|---|---|---|
| 2025-04-20 | 150 000 XOF | 4 (Apr 2025) | Apr scheduled row (overdue) | Apply; status → paid; tag application with `late: true` |

`applications[].late` is a derived flag (`received_at > late_after`) set at write time. Used for late-fee assessment.

#### Scenario 4 — Late payment crossing periods (drift)

Renter is two periods behind. As of 2025-05-25, both Apr and May are unpaid. Renter pays 150 000 XOF.

Matcher derives period_index=5 (May 2025). But Apr (index=4) is also unpaid. Two policies:

| Policy | Behavior | When to use |
|---|---|---|
| **`oldest-unpaid-first`** (default) | Apply to Apr (the oldest unpaid period of the same currency) | Common: renter is "catching up" |
| **`exact-derived-period`** | Apply to May as derived | When the operator knows the renter explicitly designated May |

The Record Payment modal shows a pre-selected target period (defaulting to `oldest-unpaid-first`) and a dropdown to override. The decision is stored on the application row as `applied_period_index_chosen_by: 'auto' | 'operator'` so it's auditable.

#### Scenario 5 — Overpayment

Renter owes 150 000 XOF for Apr 2025 and pays 250 000 XOF on 2025-04-01.

Three possible policies, exposed in the modal as a radio:

| Policy | Behavior |
|---|---|
| **`apply-to-next`** (default) | Apply 150K to Apr (paid in full). Create a second application of 100K on the next scheduled row (May 2025), bringing it to partial (100K of 150K). One receipt, two allocations, same `receipt_id`. |
| **`hold-as-credit`** | Apply 150K to Apr. Park the 100K excess on the lease as a credit (`lease_credit_balance`). Auto-apply on the next billing cycle. |
| **`refund`** | Apply 150K to Apr. Create a refund obligation for 100K (out of scope of this proposal; tracked by AR). |

Default = `apply-to-next` because it matches Ivorian rental practice (renters routinely pre-pay a month ahead). The operator can override per-receipt. The policy choice is recorded on the application row.

**Storage for credits** (only needed if `hold-as-credit` is selected): add `lease_credit_balance JSONB` on `rental.leases` containing `{ amount, currency, source_receipt_ids[] }`. Drained automatically by the next applicable scheduled row at billing time.

#### Scenario 6 — Overpayment exceeding all known scheduled rows

Renter on a lease ending Jul 2025 pays 1 000 000 XOF on 2025-06-01 against a remaining balance of 300 000 XOF.

- Apply 300K across Jun + Jul.
- Excess 700K → must fall back to `hold-as-credit` (cannot `apply-to-next` because no next period exists). Operator is shown a warning: *"This payment exceeds the remaining lease balance by 700 000 F. Excess will be held as credit on the lease."*

#### Scenario 7 — Multi-currency

Receipts must match the scheduled row's currency. Matcher's `FindRecurringByIndex` filters by currency; if no same-currency row exists at the derived period, the receipt is recorded as **unallocated** and flagged for operator review. No auto-conversion.

#### Summary table of the new states

| State on `rent_payments` row | Trigger | Storage |
|---|---|---|
| `unpaid` | No applications, `asOf <= late_after` | Computed |
| `overdue` | No applications, `asOf > late_after` | Computed |
| `partial` | `0 < paid_amount < total_amount` | Computed |
| `paid` | `paid_amount >= total_amount` | Computed |
| `paid-late` (UI tag) | Latest application has `late: true` | Computed from applications |

No new explicit state column. All states are derivable from `(applications[], total_amount, late_after, asOf)`. Keeps the model honest and avoids the "status field disagrees with paid_amount" drift class of bug.

---

## 5. Schema Changes

### 5.1 Migration files

Six migrations land under `internal/infrastructure/database/migrations/`, ordered for safe boot-time application (see §13.6). `grace_days` itself needs no SQL — it's a new optional JSONB key on the existing `payment_profile` column, and the code change in §6.1 handles the read path.

| # | File | What it does | SQL |
|---|---|---|---|
| 1 | `…_add_period_index_to_rent_payments.sql` | Adds nullable `period_index INT` + partial index on `(lease_id, period_index)` filtered to `payment_kind = 'recurring'`. | §20.1 (D.1) |
| 2 | `…_create_period_index_function.sql` | Defines `rental.period_index(d, anchor, freq, basis)` PL/pgSQL function. Pure, `IMMUTABLE`, returns the lease-relative 1-based period. | §20.2 (D.2) |
| 3 | `…_backfill_period_index_on_rent_payments.sql` | One-shot `UPDATE` joining `rent_payments` to `leases` and setting `period_index` via the function above. Idempotent (only fills rows where it's NULL). | §20.3 (D.3) |
| 4 | `…_add_applications_to_rent_payments.sql` | Adds `applications JSONB NOT NULL DEFAULT '[]'` + GIN index using `jsonb_path_ops` for the `@>` containment query that `FindApplicationByReceiptID` uses. | §20.4 (D.4) |
| 5 | `…_paid_amount_trigger_from_applications.sql` | Creates the `BEFORE INSERT OR UPDATE OF applications` trigger that recomputes `paid_amount` from `SUM(applications[].amount.amount)`. Keeps the JSONB array and the denormalised column in sync without app-layer effort. | §20.5 (D.5) |
| 6 | `…_add_credit_balance_to_leases.sql` | Adds `credit_balance JSONB` on `rental.leases`. NULL when no credit is held; otherwise `{amount, currency, source_receipt_ids[]}`. Drained by the next billing cycle for "hold-as-credit" overpayment. | §20.6 (D.6) |

**Order matters.** Migration 2 must precede migration 3 (the backfill calls the function). Migration 4 must precede migration 5 (the trigger references the column). The remaining files are independent; Goose will apply them in timestamp order, so generate them in the order listed above.

**Grace days has no SQL of its own.** The field is consumed by the `EffectivePaymentProfile` value object (§6.1) which reads `coalesce(settings->'payment_profile'->>'grace_days', '0')::int`. Existing rows are interpreted as `grace_days = 0`, preserving the current "due day = late day" behaviour until an operator opts in via the §10.3 banner. The full SQL appears in Appendix D; this section keeps the narrative focused on intent.

### 5.2 Migration 1 — `grace_days` is a JSONB key

No DDL change. `payment_profile` is already JSONB; `grace_days` is a new optional key.

Backward compat: rows without `grace_days` are interpreted as `grace_days = 0` (preserves current behavior — "due on day X, late after day X"). Code reads `coalesce(grace_days, 0)`.

**Tenant defaults backfill** (separate concern, see §10):
- Optional one-time UI prompt for the tenant admin: "Your current setting is `due_day=5, grace_days=0`. Did you mean `due_day=1, grace_days=4`?" — purely opt-in, no automatic flip.

### 5.3 Migration 2 — `rent_payments.period_index`

```sql
-- +goose Up
ALTER TABLE rental.rent_payments
  ADD COLUMN IF NOT EXISTS period_index INT;

CREATE INDEX IF NOT EXISTS idx_rent_payments_lease_period
  ON rental.rent_payments (lease_id, period_index)
  WHERE payment_kind = 'recurring';

COMMENT ON COLUMN rental.rent_payments.period_index IS
  'Lease-relative 1-based ordinal of the rent period this payment covers. '
  'Computed from the row''s due_date plus the lease anchor (lease.start_date) and cadence '
  '(frequency + basis). See rental.period_index() in 20260603xxxxxx_period_index_fn.sql.';

-- +goose Down
DROP INDEX IF EXISTS rental.idx_rent_payments_lease_period;
ALTER TABLE rental.rent_payments DROP COLUMN IF EXISTS period_index;
```

Column nullable to allow incremental backfill; nullability tightened in a follow-up migration once backfill is verified.

### 5.4 Migration 3 — Backfill `period_index` for existing rows

Driven by the SQL function `rental.period_index(d, anchor, frequency, basis)` (Appendix B). Per-batch, idempotent, RLS-aware (runs as `maagi_user` which has `BYPASSRLS`).

```sql
-- +goose Up
-- +goose StatementBegin
UPDATE rental.rent_payments rp
SET period_index = rental.period_index(
      rp.due_date,
      l.start_date,
      (l.settings -> 'payment_profile' ->> 'frequency')::text,
      (l.settings -> 'payment_profile' ->> 'basis')::text
    )
FROM rental.leases l
WHERE rp.lease_id = l.id
  AND rp.payment_kind = 'recurring'
  AND rp.period_index IS NULL;
-- +goose StatementEnd
```

RLS implications: `UPDATE` runs as `maagi_user` (superuser, `BYPASSRLS`), so the cross-tenant join is safe. Existing tenant-scoped runtime queries are unaffected — they only read `rent_payments` and never see other tenants' rows.

### 5.5 Migration 4 — `applications` JSONB column on `rent_payments`

```sql
-- +goose Up
ALTER TABLE rental.rent_payments
  ADD COLUMN IF NOT EXISTS applications JSONB NOT NULL DEFAULT '[]'::jsonb;

CREATE INDEX IF NOT EXISTS idx_rent_payments_applications_receipts
  ON rental.rent_payments USING gin ((applications -> 'receipt_id'));

COMMENT ON COLUMN rental.rent_payments.applications IS
  'Append-only array of payment receipts applied to this scheduled row. Each element: '
  '{receipt_id, received_at, amount, method, transaction_ref, cheque_bank, cheque_number, '
  'cheque_scan_url, notes, recorded_by, recorded_at, late, applied_period_index_chosen_by}. '
  'paid_amount is denormalised from SUM(applications[].amount.amount); kept in sync by trigger.';

-- +goose Down
DROP INDEX IF EXISTS rental.idx_rent_payments_applications_receipts;
ALTER TABLE rental.rent_payments DROP COLUMN IF EXISTS applications;
```

A `BEFORE UPDATE` trigger recomputes `paid_amount` from `applications` whenever the column changes. Existing rows get `applications = '[]'` and a one-shot backfill synthesises a single application from `(paid_amount, last_payment_method, last_payment_ref, ...)` where those exist. The backfill is best-effort — for rows where the older columns are NULL/stale, we synthesise a single "legacy lump" application with the bare-minimum fields.

### 5.6 Migration 5 — `lease_credit_balance` on `rental.leases`

```sql
-- +goose Up
ALTER TABLE rental.leases
  ADD COLUMN IF NOT EXISTS credit_balance JSONB;     -- NULL = no credit; {amount, currency, source_receipt_ids}

COMMENT ON COLUMN rental.leases.credit_balance IS
  'Unallocated overpayment held against the lease. Drained by the next scheduled-row billing '
  'when overpayment policy was hold-as-credit. NULL when no credit is held.';

-- +goose Down
ALTER TABLE rental.leases DROP COLUMN IF EXISTS credit_balance;
```

### 5.7 No RLS changes needed

`rent_payments` and `leases` already have `FORCE ROW LEVEL SECURITY` with the `tenant_isolation` policy. New columns inherit existing policy.

---

## 6. Domain / Application Changes

### 6.1 `payment_profile` value object (`internal/modules/rental/domain/payment_profile.go`)

- New field `GraceDays *int` (pointer to distinguish "not set" from "set to 0")
- `EffectiveGraceDays() int` helper returns `*g` if non-nil, else 0
- Resolver merge: `mergeGraceDays(base, override) → override if non-nil else base`

### 6.2 `EffectiveSchedule` (`internal/modules/rental/domain/schedule.go`)

- `DueDateForPeriod` unchanged in signature; semantically now returns the contractual date (which is what `due_day` already produces — the field's *meaning* changes, not the math)
- New method `LateAfter(dueDate time.Time) time.Time` = `dueDate.AddDate(0, 0, graceDays)`
- Late-status logic updated to compare against `LateAfter`, not `DueDate`

### 6.3 Period-index derivation (`internal/modules/rental/domain/period_index.go` — new file)

```go
// DerivePeriodIndex returns the 1-based, lease-relative ordinal of the rent period
// that `d` falls into, given the lease anchor + cadence.
func DerivePeriodIndex(d, anchor time.Time, freq PaymentFrequency, basis PaymentBasis) int {
    mpp := freq.MonthsPerPeriod()
    monthsOffset := monthsBetween(anchor, d) // day-precision
    var idx int
    switch basis {
    case BasisAdvance:
        idx = (monthsOffset / mpp) + 1
    case BasisArrears:
        idx = monthsOffset / mpp
    }
    if idx < 1 {
        idx = 1
    }
    return idx
}

// monthsBetween returns the integer number of whole calendar months between
// anchor and d, with day precision (Feb 15 → May 14 = 2 months, not 3).
func monthsBetween(anchor, d time.Time) int {
    m := (d.Year()-anchor.Year())*12 + int(d.Month()-anchor.Month())
    if d.Day() < anchor.Day() {
        m--
    }
    return m
}

// PeriodRange returns the [start, end) date range covered by period_index N.
func PeriodRange(anchor time.Time, freq PaymentFrequency, idx int) (start, endExcl time.Time) {
    mpp := freq.MonthsPerPeriod()
    start   = anchor.AddDate(0, (idx-1)*mpp, 0)
    endExcl = anchor.AddDate(0,  idx   *mpp, 0)
    return
}
```

Unit-tested independently of any DB.

### 6.4 Matcher service (`internal/modules/rental/application/services/recurring_payment_matcher.go` — new file)

Pure function over a repo interface. Used by all three import processors (`LeaseImportProcessor`, `LeaseOnboardingImportProcessor`, `LegacyComboImportProcessor`) and also by a future manual-payment-record path.

### 6.5 Repository additions (`infrastructure/repositories/rent_payment_repository.go`)

- `FindRecurringByIndex(ctx, leaseID, periodIndex, currency, statuses) (*RentPayment, error)`
- `FindOldestUnpaidRecurring(ctx, leaseID, currency) (*RentPayment, error)`

Both use the new `(lease_id, period_index)` index.

### 6.6 Schedule generator updates

When inserting a new `rent_payments` row, also write `period_index = DerivePeriodIndex(dueDate, lease.StartDate, freq, basis)`.

### 6.7 Label rendering (`application/services/period_label_service.go` — new file)

The DB stores only the integer. Human labels are computed at read time using `PeriodRange(anchor, freq, idx)` plus locale-aware month formatting. See Appendix C §C.1 for the label format spec.

---

## 7. API Changes

### 7.1 Tenant lease-defaults endpoint

```
PATCH /api/v1/tenants/current/lease-defaults

# Request body (additive)
{
  "payment_profile": {
    "due_day":     1,
    "grace_days":  4,         // NEW
    ...
  }
}
```

### 7.2 Per-lease cadence override

```
PATCH /api/v1/rental/leases/{id}

# Request body (additive)
{
  "settings": {
    "payment_profile": {
      "grace_days": 7         // NEW; per-lease override
    }
  }
}
```

### 7.3 Lease detail response

Adds `grace_days` to `payment_profile`; adds `period`, `late_after`, and `applications[]` to each payment row in `payments[]`:

```jsonc
{
  "id": "…",
  "payment_profile": { "due_day": 1, "grace_days": 4, ... },
  "credit_balance":  null,                  // NEW — or { amount, currency, source_receipt_ids[] }
  "payments": [
    {
      "id": "…",
      "period": {                           // NEW
        "index": 4,
        "label": "Apr 2025"                 // locale-derived; FR variant under Accept-Language: fr
      },
      "due_date":  "2025-04-01",
      "late_after":"2025-04-05",            // computed — not rendered as table column
      "total_amount": { "amount": 150000, "currency": "XOF" },
      "paid_amount":  { "amount":  75000, "currency": "XOF" },
      "status": "partial",                  // computed: unpaid|partial|paid|overdue
      "applications": [                     // NEW — append-only audit trail
        {
          "receipt_id": "…",
          "received_at": "2025-04-02",
          "amount": { "amount": 75000, "currency": "XOF" },
          "method": "cheque",
          "cheque_bank": "SGBCI",
          "cheque_number": "2113533",
          "late": false,
          "applied_period_index_chosen_by": "auto"
        }
      ]
    }
  ]
}
```

### 7.4 Record-payment endpoint — extend existing `PATCH /api/v1/rental/payments/:id`

The current "Record Payment Received" modal already targets the existing PATCH-with-action endpoint:

```
PATCH /api/v1/rental/payments/{rent_payment_id}    # PatchPayment, dispatches to ProcessPayment
```

(Legacy alias `POST /api/v1/rental/payments/{id}/process` continues to work but is deprecated per the API-no-action-verbs convention.)

We extend its existing `{action: "process", ...}` body with two new optional fields. Nothing in the URL changes; the receipt journal stored on `rent_payments.applications[]` (see §5.5) gets one or two new entries depending on whether the operator's amount overflowed.

```
PATCH /api/v1/rental/payments/{rent_payment_id}

# Request body (existing fields shown for context; ★ marks the additions from this proposal)
{
  "action":            "process",
  "received_at":       "2025-04-02",
  "amount":            { "amount": 200000, "currency": "XOF" },
  "method":            "cheque",
  "transaction_ref":   null,
  "cheque_bank":       "SGBCI",
  "cheque_number":     "2113533",
  "cheque_scan_url":   "s3://…",
  "notes":             null,

  "overpayment_policy": "apply-to-next"  // ★ optional; one of: apply-to-next | hold-as-credit
                                         //   only consulted when amount > remaining_balance on this row
                                         //   default = apply-to-next
}

# Response (new fields ★)
{
  "rent_payment_id":   "…",              // the row addressed in the URL
  "status":            "paid",
  "applications": [                      // ★ the journal entries created/updated by this call
    { "rent_payment_id": "…",        "period_index": 4, "applied_amount": { "amount":  75000, "currency": "XOF" } },
    { "rent_payment_id": "<may-id>", "period_index": 5, "applied_amount": { "amount": 125000, "currency": "XOF" } }
  ],
  "credit_balance_after": null           // ★ non-null only if policy was hold-as-credit
}
```

The response is explicit about how the receipt was split. The frontend uses it to render the success toast (*"Apr paid in full; May partial 125 000 F"*).

#### When the operator changes "Applied to" in the modal

The dropdown lets the operator override the matcher's auto-derived target. Mechanically the override simply changes which `rent_payment_id` the PATCH addresses — the frontend re-targets the URL when the operator picks a different period. No new request shape; same handler.

#### When no scheduled row matches (no period to PATCH)

For genuinely orphaned receipts (e.g., an early payment for a future period not yet generated, or a one-off adjustment), the existing `POST /api/v1/rental/payments` (`CreatePayment`) path still applies — the matcher service is called inside `CreatePayment` to derive a `period_index` and bind to a target row if one exists; otherwise the row is created as unscheduled and flagged for operator review.

No new top-level endpoint is added by this proposal.

### 7.5 CSV import — new optional columns

Add to all three lease-import processors:

| Column | Type | Purpose |
|---|---|---|
| `grace_days` | int | Per-lease cadence override. Blank → tenant default. |
| `payment_kind` | enum (`first_payment` \| `recurring`) | Explicit kind classification. Blank → §9.1 heuristics. See Appendix F §F.4 for the source-data ask. |
| `line_items` | JSON array | Decomposed first-payment breakdown (deposit / prepaid / fees) from the source's component columns. Required when `payment_kind=first_payment` AND validation is strict. |
| `coverage_periods` | int, default 1 | Number of consecutive periods a single receipt covers (catch-up payment, multi-month prepay). |
| `bundle_id` | text | Audit-trail grouping for one physical receipt covering multiple leases. |

All five are optional for backward compatibility. The transform layer populates them from the source columns described in Appendix F §F.5.

### 7.6 No backward incompatibility

All additions are optional fields with safe defaults. Clients reading the API today won't break; the `late_after`, `period`, `applications`, `credit_balance` fields are purely additive.

---

## 8. Frontend Changes

### 8.1 `LeaseDefaultsEditor.vue` (Accounting Settings)

Add a `grace_days` number field next to `due_day`. Inline helper text: *"Rent is due on the {due_day} of each period; late after {due_day + grace_days}."*

### 8.2 `LeasePaymentTermsCard.vue` (Lease detail, Payments tab)

Same two fields, same helper text. Sample preview line: *"Due Jan 1, late after Jan 5."*

### 8.3 Payments table (Lease detail)

See mockups in Appendix C.2 / C.3. Five columns only: `Period · Due · Amount · Paid · Status`. No `Late after` column. No per-row helper text. Clicking a row expands an inline drawer that lists the period's `applications[]` (date, amount, method, cheque#/bank, recorded-by).

### 8.4 Record Payment modal (`RecordPaymentModal.vue` — extend existing)

See mockup in Appendix C.5. Two new controls layer onto the existing modal:
- **`Applied to` dropdown** — pre-selected to the matcher-derived target period; operator can override.
- **Overpayment policy radio** — conditionally rendered when `amount_received > remaining_balance` on the selected target. Two options: `apply-to-next` (default) / `hold-as-credit`. `apply-to-next` is disabled when no next scheduled row exists; tooltip explains.

On submit, the modal PATCHes the existing endpoint (`/api/v1/rental/payments/:id` with `{action: "process", ...}` — same one it uses today) extended with `overpayment_policy` (§7.4). The success toast summarises the receipt's split: *"Apr paid in full; May partial 125 000 F"*. If the operator overrode "Applied to," the request just re-targets a different `:id`.

### 8.5 i18n

```
en/leases.json:
  paymentTerms.dueDay:           "Due day"
  paymentTerms.graceDays:        "Grace days"
  paymentTerms.gracePreview:     "Due {dueDay}, late after {lateAfter}"
  payments.recordModal.appliedTo:        "Applied to"
  payments.recordModal.appliedToHint:    "auto-detected from receipt date"
  payments.recordModal.overpayWarning:   "This exceeds the remaining balance by {excess}."
  payments.recordModal.applyToNext:      "Apply {coversAmount} to {targetPeriod}, {excess} to {nextPeriod}"
  payments.recordModal.holdAsCredit:     "Hold {excess} as credit on this lease"
  payments.recordModal.splitSuccess:     "{targetPeriod} paid in full; {nextPeriod} partial {excess}"

fr/leases.json:
  paymentTerms.dueDay:           "Jour d'échéance"
  paymentTerms.graceDays:        "Jours de grâce"
  paymentTerms.gracePreview:     "Échue le {dueDay}, en retard après le {lateAfter}"
  payments.recordModal.appliedTo:        "Appliquer à"
  payments.recordModal.appliedToHint:    "détecté depuis la date de réception"
  payments.recordModal.overpayWarning:   "Le montant dépasse le solde restant de {excess}."
  payments.recordModal.applyToNext:      "Appliquer {coversAmount} à {targetPeriod}, {excess} à {nextPeriod}"
  payments.recordModal.holdAsCredit:     "Conserver {excess} en crédit sur ce bail"
  payments.recordModal.splitSuccess:     "{targetPeriod} payé intégralement ; {nextPeriod} partiel {excess}"
```

---

## 9. Import Pipeline Changes

The import differs from the interactive Record-Payment flow in three important ways: there's no operator to answer "which period?", it processes many rows at once (so order matters), and historical payments may target periods that haven't yet been generated. This section spells out exactly how a CSV row finds its target.

### 9.1 Distinguishing first-payment from recurring rows

> **Primary path: source-data markers.** When the CSV carries the recommended `payment_kind` column (see Appendix F §F.4), classification is deterministic and the heuristic tree below is skipped. The heuristics here are the **fallback** for legacy data and for any tenant that hasn't yet retrofitted their source.

Historical CSVs almost always mix two kinds of receipt: the **first payment** (deposit + prepaid rent + one-off fees) and the **recurring** rent payments that follow. The two land in different parts of the model — `payment_kind='first_payment'` rows versus `payment_kind='recurring'` rows — and a misroute creates broken state (the recurring matcher won't recognise a 4-month lump sum; the first-payment artefact won't accept a single-month receipt). This subsection is the kind-classifier the per-row algorithm in §9.2 calls into before anything else.

#### 9.1.1 The two kinds at a glance

| Kind | `payment_kind` | `period_index` | Composition |
|---|---|---|---|
| First payment | `first_payment` | `0` (sentinel — distinct from any recurring period) | `lease.security_deposit + (prepaid_rent_months × monthly_rent) + sum(one-off fees from catalog)` |
| Recurring | `recurring` | `≥ 1` (lease-relative) | `monthly_rent × months_per_period + sum(recurring fees)` for the period |

#### 9.1.2 Signals available — in decreasing reliability

1. **Explicit `payment_kind` column in the CSV** — operator-tagged at export. The most reliable. Values: `first_payment` | `recurring` | (blank for auto-detect).
2. **Lease state** — if no `first_payment` row exists for the lease yet, the next incoming receipt is most likely the first payment.
3. **Chronological position within a lease** — sorted by `paid_at`, the first row for a lease usually IS the first payment.
4. **Amount composition** — first payments are typically 4× monthly rent (2 deposit + 2 prepaid, per §2.4) plus fees. Recurring payments are 1× monthly rent (or `months_per_period × monthly_rent` for non-monthly cadences) plus any recurring fees.

#### 9.1.3 Decision tree

```
For each CSV row (rows pre-sorted by lease_id, then paid_at ASC):

  1. If CSV has 'payment_kind' column AND non-empty:
        → use that value directly. Skip to step 3 or 4 below.

  2. Auto-detect (no explicit column):
     a. lease_has_first_payment := lookup rental.rent_payments
        WHERE lease_id = row.lease_id
          AND payment_kind = 'first_payment'
        → exists?
     b. IF NOT lease_has_first_payment
        AND this is the first row for this lease in the import batch
        (sort order: lease_id, paid_at ASC):
        → classify as 'first_payment'
     c. ELSE:
        → classify as 'recurring'

  3. If classified as 'first_payment':
     → Run composition validation (§9.1.4).
     → If passes: bootstrap-or-find the first-payment row, append to its applications[].
     → If fails: flag for operator review with the expected breakdown.

  4. If classified as 'recurring':
     → Hand to §9.2 (the 10-step per-row algorithm).
```

#### 9.1.4 First-payment composition validation

Compute the expected total from the lease's current configuration:

```
expected_total = lease.security_deposit
               + (payment_profile.prepaid_rent_months × monthly_rent)
               + sum(fee.amount for fee in payment_profile.fees[] if fee.kind = 'one_off')
```

Compare to the CSV amount with a small tolerance (default ±1 minor unit — i.e., 1 XOF or 1 cent USD — to absorb rounding):

| Comparison | Outcome | Action |
|---|---|---|
| Exact match (within tolerance) | `first_payment_clean` | Apply; build `line_items` from the three components. |
| CSV amount > expected | `first_payment_excess` | Apply expected; surface excess for review. Operator decides: add to fees, hold as credit on lease, refund. |
| CSV amount < expected but ≥ 50% | `first_payment_partial` | Apply as partial first payment (installment — see §9.1.5). |
| CSV amount < 50% of expected | `first_payment_likely_misclassified` | Don't auto-apply. Surface as a misclassification candidate — probably a single recurring payment landed in the first slot due to an out-of-order CSV. |
| CSV amount > 200% of expected | `first_payment_likely_misclassified` | Same — probably two first-payment installments concatenated into a single CSV row, or a different lease's data merged in. |

#### 9.1.5 Multi-row first payments (installments)

Some renters pay the first payment in installments — for example, 300 000 XOF deposit at lease signing on 2024-12-15, then 300 000 XOF prepaid rent on 2025-01-05 when they actually move in. The importer must handle this without misclassifying the second row as a recurring payment.

Detection: a row is treated as an additional first-payment installment if:
- Explicit `payment_kind=first_payment` in the CSV, OR
- The first-payment row exists but `paid_amount < total_amount` AND the receipt date is within (lease_start − 60 days, lease_start + 30 days)

Each installment becomes a new entry in the first-payment row's `applications[]` array — same mechanism as recurring partials (§4.4 Scenario 1). When the cumulative `paid_amount` reaches `total_amount`, the first payment transitions to `paid` and the lease activation gate is satisfied.

#### 9.1.6 Fee catalog interaction

`payment_profile.fees[]` lists the additional charges that compose the first payment and/or each recurring period. Each entry carries a `kind` discriminator:

| Fee `kind` | Where it counts | Examples |
|---|---|---|
| `one_off` | First-payment composition only | Agency commission, inscription fee, key deposit |
| `recurring` | Each recurring period's `total_amount` | Building charges, syndicate fees, mandatory utilities |
| `arrival` | First period only, on top of normal rent | Pro-rated move-in adjustment |

The composition validator in §9.1.4 sums only `kind='one_off'` fees. The recurring schedule generator already adds `kind='recurring'` fees to each period (out of scope for this proposal — existing behaviour).

**Common reason for composition mismatch:** the lease's fee catalog reflects current pricing but the historical CSV row was paid under an older fee structure. The mismatch flag surfaces the expected vs actual breakdown so the operator can either retro-update the lease config and re-import, or accept the mismatch and let the importer record the actual lump sum with a `notes` field explaining the discrepancy.

#### 9.1.7 Edge cases

| Case | Behavior |
|---|---|
| **Deposit paid before lease start** (common: signed Dec 15, lease starts Jan 1) | Allow `paid_at < lease.start_date` *only when* `payment_kind='first_payment'`. The first-payment row's `due_date` is `lease.start_date`; the receipt date can be anywhere in the (lease_start − 60 days, lease_start + 30 days) window. Recurring rows still reject pre-anchor dates. |
| **Lease has no `first_payment` row at all** (legacy data migration) | Bootstrap the row inline (same pattern as recurring bootstrap §9.3) from `lease.security_deposit + (prepaid_months × rent) + one-off fees`. Idempotent. |
| **Recurring rows imported BEFORE the first-payment row for a lease** (out-of-order CSV) | Lease-state inference fails here — the recurring rows look like "first chronologically", and the importer might classify them as first_payment. Mitigations: (a) the per-lease pre-sort by paid_at usually prevents this; (b) the amount composition check catches it (1 month ≠ 4 months); (c) operator can use the explicit `payment_kind` column to disambiguate. |
| **First payment was waived / promotional** | Operator sets `payment_profile.prepaid_rent_months=0` and (if needed) `lease.security_deposit=0` on the lease config before importing. Expected total reduces to fees only; validation passes when CSV row matches. |
| **First payment was over-paid, agency refunded the excess** | CSV shows the gross amount. Mismatch flagged as `first_payment_excess`. Operator records the refund separately as an outgoing transaction. Out of scope here. |
| **Lease never collected a first payment** (rare — long-term tenant grandfathered in) | Operator marks the lease's first-payment row as `waived` (existing field on the artefact, not part of this proposal). Importer skips first-payment classification for that lease entirely. |

#### 9.1.8 Worked example — historical CSV mixing kinds

Lease starts 2025-01-01. Monthly + advance, due_day=1, grace_days=4. Rent 150 000 XOF/month. Config: `prepaid_rent_months=2`, `security_deposit=300 000 XOF`, one fee `agency_commission=150 000 XOF` (one-off). Expected first-payment total = 300K + 300K + 150K = **750 000 XOF**.

CSV (6 rows, no explicit `payment_kind` column — auto-detect):

| Row | paid_at | amount | ref |
|-----|---------|--------|-----|
| 1 | 2024-12-28 | 750 000 | TX-001 |
| 2 | 2025-03-03 | 150 000 | TX-002 |
| 3 | 2025-04-02 | 150 000 | TX-003 |
| 4 | 2025-05-08 |  75 000 | TX-004 |
| 5 | 2025-05-22 |  75 000 | TX-005 |
| 6 | 2025-06-05 | 150 000 | TX-006 |

Processing after pre-sort by paid_at:

| Row | Classification | Reason | Outcome |
|-----|---|---|---|
| 1 | `first_payment` | First row for lease + no existing first-payment row + amount matches expected (750K) | `first_payment_clean`. Applied. Line items: deposit 300K, prepaid Jan 150K, prepaid Feb 150K, agency_commission 150K. |
| 2 | `recurring` | First-payment row now exists; subsequent rows default to recurring | Standard §9.2 → period 3 (Mar) → `clean_match`. |
| 3 | `recurring` | (same) | Standard §9.2 → period 4 (Apr) → `clean_match`. |
| 4 | `recurring` | (same) | Standard §9.2 → period 5 (May) → partial (75K of 150K). |
| 5 | `recurring` | (same) | Standard §9.2 → period 5 (same period_index as row 4) → top up to 150K → `clean_match`. |
| 6 | `recurring` | (same) | Standard §9.2 → period 6 (Jun) → `clean_match`. |

Final state: First payment paid in full. Periods 1 and 2 marked paid-by-prepayment (untouched by this import — they were already covered when the lease activated). Periods 3, 4, 6 paid. Period 5 paid via 2 partial applications. Import summary: `first_payment_clean=1, clean_match=4, partial_top_up=1`.

---

### 9.2 Per-row processing algorithm (recurring rows)

This algorithm runs **only on rows classified as `recurring` by §9.1**. Rows classified as `first_payment` take the first-payment branch in §9.1.4 instead — they do not flow through these 10 steps.

Each recurring CSV row runs through these steps:

```
STEP 1 — Resolve lease
   Lookup lease by (lease_id | lease_number | legacy_lease_id) within the importing tenant.
   Fail row → "lease not found" in import summary.

STEP 2 — Validate currency
   Reject if row.currency != lease.currency.
   Fail row → "currency mismatch (CSV=XOF, lease=USD)" in import summary.
   Rationale: imports cannot do FX conversion. Operator must fix the source data.

STEP 3 — Derive period_index
   period_index = DerivePeriodIndex(
                    paid_at  = row.paid_at,
                    anchor   = lease.start_date,
                    freq     = lease.payment_profile.frequency,
                    basis    = lease.payment_profile.basis
                  )
   This is the same pure function used by the interactive flow (§6.3).

STEP 4 — Find the target scheduled row
   target = repo.FindRecurringByIndex(lease_id, period_index, currency, [unpaid, partial])

   If found     → STEP 6 with target (the "clean match" case)
   If not found → STEP 5

STEP 5 — No same-period unpaid row. Branch by reason:

   5a) The scheduled row exists but is already PAID.
       This usually means a duplicate import. Go to STEP 8 (idempotency check); if
       the receipt is genuinely new, classify as "duplicate-period" and surface
       in the import summary for operator decision. Do not silently double-apply.

   5b) The scheduled row was never generated (lease was created with a partial
       schedule, or the period_index falls inside the lease term but past the
       last-generated row).
       → Auto-bootstrap: synthesise the row(s) from the schedule generator,
         then re-run STEP 4. Idempotent: bootstrap only generates rows that don't
         exist yet, never replaces.

   5c) period_index falls OUTSIDE the lease term (before start_date or after
       end_date / termination_date).
       → Reject row. "Payment date outside lease term." Surface in summary.

   5d) period_index is in-bounds, schedule is fully generated, but no UNPAID
       row exists at that index (rare; means the row was paid earlier and we're
       seeing an overpayment-after-the-fact).
       → Apply per drift policy (§9.4) — most likely route to oldest-unpaid or
         hold-as-credit.

STEP 6 — Compute the split (overpayment if any)
   remaining = target.total_amount - target.paid_amount
   if row.amount <= remaining:
        applications = [{ target, row.amount }]
   else if row.amount  > remaining:
        excess = row.amount - remaining
        per import_overpayment_policy (§9.5):
          apply-to-next   → bootstrap or find next row, applications = [
                              { target,    remaining },
                              { next_row,  excess }
                            ]
          hold-as-credit  → applications = [{ target, remaining }]
                            + lease.credit_balance += excess

STEP 7 — Build a deterministic receipt_id (idempotency key)
   receipt_id = uuid_v5(namespace=tenant_id,
                        name = sha256(lease_id || paid_at || amount || currency
                                      || coalesce(transaction_ref, cheque_number, '')))
   The CSV row's "receipt_id" column overrides this if present. Otherwise the
   hash makes the dedup key deterministic across re-runs of the same file.

STEP 8 — Check idempotency
   exists = repo.FindApplicationByReceiptID(lease_id, receipt_id)
   If exists with same shape → no-op. Increment "already-imported" counter.
   If exists with different amount → import-time conflict; flag for operator
   review, do NOT mutate the existing application silently.

STEP 9 — Apply
   For each application computed in STEP 6:
     append entry to target_row.applications[]
     trigger recomputes target_row.paid_amount
   All applications under one DB transaction so the receipt is atomic.

STEP 10 — Log
   import_summary.append(row_index, action, target_period_index, drift_flag,
                         overpayment_excess, application_ids)
```

### 9.3 Auto-bootstrapping missing scheduled rows (STEP 5b)

Imports routinely arrive for periods that haven't been generated yet:
- Operator creates a new lease (only first-payment row + period 1 generated)
- Operator imports 24 months of historical payments
- Periods 2..24 don't exist as rows → matcher would fail without bootstrapping

The bootstrap inlines the schedule generator: given `(lease, target_period_index)`, generate rows for every period from `max(last_generated_index+1)` through `target_period_index`. The generator is the same one used at lease activation; bootstrapping during import just calls it for a wider range.

Bootstrap is **idempotent and ordering-safe**:
- It only inserts rows that don't already exist
- If multiple CSV rows for the same lease trigger bootstrap concurrently, a unique constraint on `(lease_id, period_index)` prevents duplicates; the second writer no-ops on conflict

### 9.4 Drift policy during import

Drift = the derived `period_index` differs from where the matcher actually binds the payment (because the derived row is paid/missing/etc.). Policy differs from the interactive flow:

| Situation | Interactive policy | Import policy | Rationale |
|---|---|---|---|
| Same-period row is unpaid/partial | Bind there | Bind there | Identical |
| Same-period row is fully paid | Operator-decides | **Flag as "duplicate-period"**; do not auto-apply | No operator present to disambiguate; never silently double-pay |
| Same-period row doesn't exist (in-bounds) | Operator-decides | Auto-bootstrap → bind | The "import 24 months at once" case |
| Same-period row doesn't exist (out-of-bounds) | Operator-decides | Reject row | The payment-before-start / after-end case |
| Multiple unpaid prior periods | Operator picks | **oldest-unpaid-first** (default) | Matches the natural "catching up" assumption |

When drift triggers (oldest-unpaid-first), the application is tagged `applied_period_index_chosen_by: 'import-drift'` so the operator can see at a glance "this wasn't the natural period — the importer picked it." The import summary surfaces every drift case.

### 9.5 Overpayment handling during import

No operator to answer "apply to next or hold as credit?" So we need a default. Three layers of override, evaluated in priority order:

1. **Per-CSV-row column `overpayment_policy`** — if present and non-empty, wins
2. **Per-import setting** — passed in the import-job request body: `{"overpayment_policy": "apply-to-next" | "hold-as-credit"}`
3. **Tenant default** — `tenant.lease_defaults.import_overpayment_policy` (new field, optional; defaults to `apply-to-next` if unset)

`apply-to-next` is the recommended default — matches Ivorian renter practice (pre-paying the next month is common) and stays consistent with the interactive flow's default. If the overflow would land on a period that doesn't exist yet, STEP 5b's bootstrap creates it before applying.

If the overflow exceeds the rest of the lease (no next period possible — terminating lease), **fall back to `hold-as-credit` regardless of policy** and flag in the summary.

### 9.6 Idempotency

The dedup key is `receipt_id` (STEP 7). Three re-run scenarios:

| Scenario | Behavior |
|---|---|
| Re-import the exact same CSV | Every row's hash matches existing application → all rows no-op. Summary says "N already imported." |
| Re-import a CSV with one corrected row (same lease/date/amount, new reference) | Hash changes (reference is part of the input). The new application gets created; the old one stays. Operator sees a duplicate flag and decides. **We never silently overwrite.** |
| Re-import after operator manually corrected one application | Operator's edit lives on the same `receipt_id` (the modal updates the application in place). Re-import sees the matching receipt_id, no-op. |

The hash includes `transaction_ref OR cheque_number OR ''` (in that order) — different references for the same date+amount get distinct hashes (legitimate dual payments same day are handled), but the hash is stable when only optional CSV columns differ.

### 9.7 Import summary report

Every import job produces a structured summary the operator reviews before publishing. Counters are grouped by which branch of §9 produced them:

**Recurring branch (§9.2):**

| Counter | Meaning |
|---|---|
| `clean_match` | Payment landed exactly on the derived period (no drift) |
| `bootstrapped` | Schedule row was synthesised on-the-fly (STEP 5b) |
| `partial_top_up` | Bound to an existing partial row, summing toward full |
| `drift` | Payment bound to a row OTHER than the derived period (oldest-unpaid-first applied) |
| `overpayment_apply_to_next` | Receipt split across 2 periods |
| `overpayment_held_as_credit` | Excess parked on lease |
| `already_imported` | Idempotency no-op |
| `duplicate_period_conflict` | Same-period row already paid AND receipt is new — needs operator decision |
| `currency_mismatch` | Rejected |
| `outside_lease_term` | Rejected |
| `lease_not_found` | Rejected |

**First-payment branch (§9.1):**

| Counter | Meaning |
|---|---|
| `first_payment_clean` | Classified as first payment, composition matched expected total, applied |
| `first_payment_partial` | Classified as first payment, amount < expected, applied as installment |
| `first_payment_excess` | Amount > expected first-payment total — needs operator decision (add to fees, hold as credit, refund) |
| `first_payment_likely_misclassified` | Amount differs from expected by > ±50% — not auto-applied, surfaced as misclassification candidate |
| `first_payment_bootstrapped` | First-payment row didn't exist on the lease; synthesised inline |
| `source_marker_missing` | Row fell through to the heuristic branch because the recommended `payment_kind` column from Appendix F §F.4 was absent. Counter on its own is not an error — it tells the agency how much of the import relied on inference and could benefit from a retrofit. |

Each non-clean category links to the affected CSV row(s) and target lease(s) for one-click follow-up. The summary is rendered in the existing import-report UI; this proposal adds the new counters and per-row drill-down rows.

### 9.8 Applies to all three import processors

The same `RecurringPaymentMatcher` + bootstrap + idempotency path is used by all three lease-payment processors:
- `LeaseImportProcessor` — flat lease-payment CSV
- `LeaseOnboardingImportProcessor` — onboarding bundle (includes historical payments)
- `LegacyComboImportProcessor` — combined legacy file with leases + payments + adjustments

Each processor's per-row hook (where it builds the `RentPaymentInput`) is replaced with a single call to `matcher.Process(ctx, input)`. No business logic moves; only the matching glue.

### 9.9 Worked example — a "messy" import

CSV (5 rows, lease starts 2025-01-05, monthly+advance, `due_day=1, grace_days=4`, rent 150 000 XOF):

| Row | paid_at     | amount  | ref      |
|-----|-------------|---------|----------|
| 1   | 2025-01-01  | 150 000 | TX-001   |
| 2   | 2025-02-01  |  80 000 | TX-002   |
| 3   | 2025-02-15  |  70 000 | TX-003   |
| 4   | 2025-03-01  | 200 000 | TX-004   |
| 5   | 2024-12-20  | 150 000 | TX-005   |

Processing:

| Row | period_index | Outcome |
|-----|---|---|
| 1 | 1 (Jan) | clean_match — bound to Jan scheduled row, paid in full |
| 2 | 2 (Feb) | clean_match — bound to Feb scheduled row, partial (80K of 150K) |
| 3 | 2 (Feb) | clean_match — bound to same Feb row, top up to 150K → paid |
| 4 | 3 (Mar) | overpayment_apply_to_next — 150K to Mar (paid), 50K to Apr (bootstrapped + partial) |
| 5 | 0 → outside_lease_term | rejected — payment dated before lease start (2025-01-05) |

Final state:
- Jan: paid (1 application)
- Feb: paid (2 applications totaling 150K)
- Mar: paid (1 application of 150K)
- Apr: partial 50K (1 application from the row-4 overflow)
- Import summary: `clean_match=3, bootstrapped=1, overpayment_apply_to_next=1, outside_lease_term=1`

---

## 10. Backfill & Migration Plan

### 10.1 What needs backfilling

- **`rent_payments.period_index`** — all ~tens of thousands of recurring rows
- **`grace_days` on existing leases** — *not automatic*. Existing leases keep `due_day=5, grace_days=0` (legacy semantics — "due on the 5th, late after the 5th"). Operators opt in via UI for any lease they want to flip to `due_day=1, grace_days=4`.

### 10.2 Backfill order

1. Deploy schema migration 1 (`grace_days` is a no-op DDL-wise; code reads `coalesce`).
2. Deploy schema migration 2 (new columns, nullable).
3. Deploy schema migration 3 (data backfill) — runs in startup migrations; on a large tenant we may need to chunk this. For first iteration the single-statement UPDATE is fine.
4. Deploy code changes (schedule generator + matcher use the new columns).
5. After 1 release cycle of confidence, ship a follow-up migration to `SET NOT NULL` on both period columns.

### 10.3 Tenant-default flip (opt-in, post-deploy)

Tenant admins see a one-time banner on the Accounting Settings page:

> Your current cadence defaults: rent due on the 5th of each period.
> Most agencies use: rent due on the 1st, with a 4-day grace period.
> [ Switch to 1st + 4 grace days ]   [ Keep current settings ]

Banner stores its dismissal in `tenant_settings.lease_defaults_grace_prompted_at`. Per memory rule (no data mutation during debugging), we **never** auto-flip — operator action only.

### 10.4 Lease-level override

Existing leases that override `due_day` keep doing so; they pick up the new `grace_days` field with default 0 unless operator edits the lease.

---

## 11. Backward Compatibility

| Concern | Resolution |
|---|---|
| Old clients reading API | All new fields additive; old fields unchanged. No-op. |
| Old import CSVs without `grace_days` column | Falls through to tenant default. No-op. |
| Existing `rent_payments` rows with `period_index = NULL` | Backfill migration covers all. New rows always written by generator/matcher. |
| Existing reports / queries that filter on `due_date` | Continue to work. `due_date` semantics now = contractual date, which was already the value the field held (the model split is a naming/UI fix, not a value change). |
| Late-fee jobs currently comparing `due_date` directly | **Must be updated** to compare against `due_date + grace_days`. List of affected jobs: `OverdueLeaseScannerJob`, `LateFeeAccrualJob`, `OwnerStatementBuilder`. All in the same module; one PR. |
| `OwnerStatementBuilder` rounding effects | Verified no change to attribution — period boundaries don't move; only the "as of this date, is X late?" answer shifts by `grace_days`. |

---

## 12. Testing Strategy

### 12.1 Unit tests

- `DerivePeriodKey` — table-driven across 4 frequencies × 2 bases × 12 months × month/year-end edge cases (Dec, Feb 28/29, 31-day overflow)
- `LeaseSettingsResolver.mergeGraceDays` — nil/0/N combinations across 3 tiers
- `RecurringPaymentMatcher` — all 4 frequency × 2 basis combinations, the 4 ambiguity cases from §4.2

### 12.2 Integration tests (with real Postgres)

- Schedule generator writes correct `period_index` for every cadence (including non-calendar-aligned anchors — see Appendix A.5)
- Backfill migration produces identical keys to live generator on a seeded fixture set of ~200 leases
- Import duplicate scenario from §2.1 now produces 1 row, not 2

### 12.3 RLS regression

- Cross-tenant: tenant A imports a payment, tenant B's matcher cannot see A's rows under any period key
- `BYPASSRLS` backfill cannot leak data to runtime queries

### 12.4 Smoke script

Extend `scripts/ops/smoke-lease-cadence.sh` with:
- "import same payment twice → still one row"
- "import payment dated 1st against due_day=1, grace_days=4 → binds to scheduled row"
- "import payment dated 6th against same lease → binds to same row (within grace)"
- "import payment dated 6th against due_day=5, grace_days=0 → marks overdue but binds correctly"

---

## 13. Rollout

| Phase | Action | Verification |
|---|---|---|
| **1. Deploy schema + code** | Migrations 1–3, generator + matcher updates, API responses | `make swagger` clean; integration tests green |
| **2. Run smoke scripts on staging** | All 27 assertions in extended `smoke-lease-cadence.sh` | Manual check |
| **3. Operator dry-run on one pilot tenant** | Pilot tenant re-imports a small CSV with previously-duplicated rows | Operator confirms 1:1 row count |
| **4. Roll out tenant-default prompt** | Banner ships disabled behind feature flag `lease_cadence_grace_prompt` | Enable for pilot tenant first; widen by tenant cohort over 2 weeks |
| **5. Tighten `NOT NULL`** | Migration adds `NOT NULL` on `period_index` once backfill verified | Post-rollout cleanup |

No flag is needed for the matcher fix itself — it's a strict improvement and produces strictly fewer rows. The grace-days *prompt* is flagged because it affects operator-facing UX.

### 13.6 How migrations actually deploy in this codebase

There is **no `make migrate` target** and no separate "apply migrations" ops step. Migrations are embedded into the API binary via `embed.FS` and run automatically on boot through `GooseStartupCoordinator`. This has concrete implications worth pinning down before implementation starts:

| Environment | Path to a new migration |
|---|---|
| Dev | Edit `.sql` under `internal/infrastructure/database/migrations/` → **rebuild the API binary** (`go build ./cmd/api/` or `make build`) → `make run-local` → coordinator reads `goose_db_version`, applies anything new during boot |
| Prod | Same mechanism; the migration is baked into the production image. Deploying a new binary version = applying any bundled migrations on first pod boot. |

**Implications:**

1. **Migration + code deploy are a single atomic unit.** No schema-only hotfix path. Reverting one means reverting the binary.
2. **A broken migration = API won't boot.** Boot fails after the migration step; the new container never goes ready and the deploy rolls back. So: thorough local test → staging → prod.
3. **No automatic Down on boot.** Goose only runs Up by default. Down sections exist for explicit manual rollback only, and we have not wired that path. Treat Down as documentation, not as a "we can revert this" guarantee — write forward-compatible migrations.
4. **Forgetting `go build` after editing `.sql` is the #1 dev-loop trap** — the embedded FS is baked at compile time, so the file change is invisible until rebuild.
5. **Re-running is safe by design.** Goose only applies versions higher than what's in `goose_db_version`. The 5 migrations in this proposal are independently idempotent.

The 5 migrations in §5 therefore must all be deployed together with the code that uses them. The "feature flag the matcher" approach is moot for the schema parts (they're either in the image or they aren't); flagging applies only to the operator-facing UX rollout in §13 phases 3–4.

---

## 14. Risks & Open Questions

### 14.1 Risks

| Risk | Likelihood | Mitigation |
|---|---|---|
| Backfill miscomputes period_index for an exotic lease config (e.g., bi-monthly with mid-year start, day-of-month boundary edges) | Medium | Unit test bi-monthly + every-month-start combo + day-31 anchors before merge. Backfill output diffed against a parallel offline computation on staging snapshot. |
| Drift flag floods import reports for a tenant with historical late payments | High | Add a per-tenant "expected drift" threshold; below the threshold drift is silent. Default threshold: 2 periods. |
| `late_after` rendering confuses operators in the transition window | Low | Both labels visible during the prompt period; in-app help link explains the model. |
| Existing custom queries / saved reports filter on `due_date` and break implicitly | Low | `due_date` value is unchanged — only its conceptual meaning shifts. No downstream change expected, but flag this for the reports team in release notes. |

### 14.2 Open questions for reviewers

1. **Stored vs computed `period_index`** — recommendation is stored, but if the index footprint is a concern on the large tenant, computed is workable. Decision needed before migration 2.
2. **Should `grace_days` allow values > 31?** — useful for "due quarterly, 60-day grace" cases. Default cap is 31; if the team wants 90, raise it. Either way the validator enforces a single number, not e.g. business-day arithmetic.
3. **Drift threshold** — 2 periods is a guess. The team that processes imports daily should weigh in on the right number.
4. **Migration 3 batching** — single UPDATE on tens of thousands of rows is fine today; will need chunking once we cross ~1M rows. Worth adding chunked path now or defer?
5. **Tenant-default prompt copy** — UX team should review the wording in §10.3.

---

## 15. Alternatives Considered

### 15.1 Alt: Matcher-only fix, no model split

Ship just the period-based matcher. Leave `due_day=5` as today.

- **Pro:** smallest possible change. One PR, no UI work, no migration of tenant defaults.
- **Con:** the semantic confusion persists. Operators will keep asking "wait, is due_day when it's owed or when it's late?" The model is still wrong.

Verdict: ship the matcher first if pressed for time; the model split is still net-positive and should follow within a sprint.

### 15.2 Alt: Replace `due_day` with `due_day_start..due_day_end` window

Model the grace period as an explicit window: rent is owed any day in `[due_day_start, due_day_end]`, late after.

- **Pro:** more flexible (e.g., "due between the 1st and 5th, late after the 10th")
- **Con:** nobody asked for this. Conceptually `due_day + grace_days` matches the operator's mental model 1:1. Window adds a third number for negligible benefit.

Verdict: rejected. Could revisit if a real use case emerges.

### 15.3 Alt: Calendar-anchored period_key (`period_year` + `period_index_in_year`)

Earlier draft proposed `(period_year INT, period_index INT)` where index was within the calendar year (1..12 monthly, 1..4 quarterly). Worked for monthly because monthly periods always align to calendar months; broke for any non-monthly lease that did not start on a calendar-period boundary (e.g., a quarterly lease starting Feb 15 has no clean Q1/Q2/Q3/Q4 mapping).

- **Pro:** filter by calendar year / quarter directly with no joins.
- **Con:** wrong model for any non-calendar-aligned lease. Would force every non-aligned lease to either have a "partial" first period (proration headache) or to align awkwardly to a calendar quarter the renter never agreed to.

Verdict: rejected after revision. Single lease-relative `period_index` is the right shape. The label rendering layer derives calendar-year tags when needed.

---

## 16. Appendix A — Worked Examples

> **Reminder:** `period_index` is **lease-relative** (1-based from `lease.start_date`), not calendar-aligned. For monthly leases it happens to coincide with calendar months. For quarterly (and other non-monthly cadences) it depends on the lease anchor — see A.5 for a lease that does NOT line up with calendar quarters.

### A.1 Monthly, Advance — anchor 2025-01-05

Schedule generator:

| sched_id | due_date | period_index | label | covers |
|---|---|---|---|---|
| s1 | 2025-01-05 | 1 | Jan 2025 | Jan 2025 |
| s2 | 2025-02-05 | 2 | Feb 2025 | Feb 2025 |
| s3 | 2025-03-05 | 3 | Mar 2025 | Mar 2025 |

Imports:

| paid_at | derived period_index | matches | note |
|---|---|---|---|
| 2025-01-01 | 1 | s1 | the "1st-vs-5th" duplicate case |
| 2025-01-15 | 1 | s1 | late within Jan |
| 2025-02-01 | 2 | s2 | |
| 2025-03-08 | 3 | s3 | late within Mar |

### A.2 Monthly, Arrears — anchor 2025-01-05

Schedule generator (first row pays Jan, due Feb 5):

| sched_id | due_date | period_index | label | covers |
|---|---|---|---|---|
| s1 | 2025-02-05 | 1 | Jan 2025 | Jan 2025 |
| s2 | 2025-03-05 | 2 | Feb 2025 | Feb 2025 |
| s3 | 2025-04-05 | 3 | Mar 2025 | Mar 2025 |

Imports:

| paid_at | derived period_index | matches | note |
|---|---|---|---|
| 2025-02-01 | 1 | s1 | early payment for Jan |
| 2025-02-05 | 1 | s1 | on time |
| 2025-02-20 | 1 | s1 | late within Feb |
| 2025-03-03 | 2 | s2 | early payment for Feb |
| 2025-01-28 | 0 → clamp 1 | *no match if s1 already paid* | flag for review |

### A.3 Quarterly, Advance — anchor 2025-01-05 (calendar-aligned)

Schedule generator (anchor 2025-01-05 → first period is Jan 5 to Apr 4):

| sched_id | due_date | period_index | label | covers |
|---|---|---|---|---|
| s1 | 2025-01-05 | 1 | Jan–Mar 2025 | Jan 5 – Apr 4, 2025 |
| s2 | 2025-04-05 | 2 | Apr–Jun 2025 | Apr 5 – Jul 4, 2025 |
| s3 | 2025-07-05 | 3 | Jul–Sep 2025 | Jul 5 – Oct 4, 2025 |

Imports:

| paid_at | derived period_index | matches | note |
|---|---|---|---|
| 2025-01-01 | 1 (clamped) | s1 | early payment for period 1 |
| 2025-02-15 | 1 | s1 | mid-period |
| 2025-04-01 | 1 | s1 | still period 1 (day < anchor day 5) |
| 2025-04-05 | 2 | s2 | period 2 starts on the anchor day |
| 2025-07-10 | 3 | s3 | |

### A.4 Quarterly, Arrears — anchor 2025-01-05 (calendar-aligned)

Schedule generator:

| sched_id | due_date | period_index | label | covers |
|---|---|---|---|---|
| s1 | 2025-04-05 | 1 | Jan–Mar 2025 | Jan 5 – Apr 4, 2025 |
| s2 | 2025-07-05 | 2 | Apr–Jun 2025 | Apr 5 – Jul 4, 2025 |
| s3 | 2025-10-05 | 3 | Jul–Sep 2025 | Jul 5 – Oct 4, 2025 |

Imports:

| paid_at | derived period_index | matches | note |
|---|---|---|---|
| 2025-04-01 | 1 | s1 | paying period 1 a few days early |
| 2025-04-05 | 1 | s1 | on time |
| 2025-05-15 | 1 | s1 | late, still paying period 1 |
| 2025-07-08 | 2 | s2 | |
| 2025-10-12 | 3 | s3 | |

### A.5 Quarterly, Advance — anchor 2026-02-15 (NOT calendar-aligned)

This is the case where the older "calendar quarter" model breaks down. The first period starts mid-Feb and crosses the Q1/Q2 calendar boundary.

Schedule generator:

| sched_id | due_date | period_index | label | covers |
|---|---|---|---|---|
| s1 | 2026-02-15 | 1 | Feb–Apr 2026 | Feb 15 – May 14, 2026 |
| s2 | 2026-05-15 | 2 | May–Jul 2026 | May 15 – Aug 14, 2026 |
| s3 | 2026-08-15 | 3 | Aug–Oct 2026 | Aug 15 – Nov 14, 2026 |
| s4 | 2026-11-15 | 4 | Nov 2026 – Jan 2027 | Nov 15, 2026 – Feb 14, 2027 |

Imports:

| paid_at | derived period_index | matches | note |
|---|---|---|---|
| 2026-02-10 | 1 (clamped) | s1 | early payment for period 1 |
| 2026-03-01 | 1 | s1 | mid-period |
| 2026-05-14 | 1 | s1 | last day of period 1 (day < anchor day 15) |
| 2026-05-15 | 2 | s2 | period 2 starts |
| 2026-11-15 | 4 | s4 | period 4 starts; period spans New Year |
| 2026-12-31 | 4 | s4 | still period 4; label spans two calendar years |

The label for period 4 reads "Nov 2026 – Jan 2027" in EN, "nov. 2026 – janv. 2027" in FR. The cross-year label is the responsibility of `PeriodLabelService`, not the DB.

### A.6 Annual cadence — anchor 2025-06-01

Period boundaries follow the anchor; calendar year is irrelevant.

| sched_id | due_date | period_index | label | covers |
|---|---|---|---|---|
| s1 | 2025-06-01 | 1 | Jun 2025 – May 2026 | Jun 1, 2025 – May 31, 2026 |
| s2 | 2026-06-01 | 2 | Jun 2026 – May 2027 | Jun 1, 2026 – May 31, 2027 |

---

## 17. Appendix B — (moved)

Earlier draft carried only the `rental.period_index()` PL/pgSQL function. Replaced and expanded into **Appendix D — Implementation Reference: SQL Pack** below, which covers the full migration chain (column, function, JSONB, trigger).

---

## 18. Effort Estimate

| Slice | Estimate |
|---|---|
| Domain + value object + resolver + tests | 0.5 day |
| Schedule generator update + tests | 0.5 day |
| Period-index derivation + matcher + tests (incl. drift policies) | 1.0 day |
| Receipt / application model + paid_amount trigger + backfill | 1.0 day |
| Overpayment handling (apply-to-next + hold-as-credit) + tests | 0.5 day |
| Repository methods + integration tests | 0.5 day |
| Schema migrations (5) + backfill validation | 0.75 day |
| Import processors integration (3 paths) + smoke scripts | 1.0 day |
| REST API updates (lease detail + record-payment endpoint) + Swagger | 0.5 day |
| Frontend — Settings editor + Lease detail header | 0.5 day |
| Frontend — Payments table (collapsed) + row drawer | 0.75 day |
| Frontend — Record Payment modal (Applied-to + overpayment radio + split toast) | 1.0 day |
| Frontend — i18n (EN/FR) | 0.25 day |
| Rollout / banner / feature flag plumbing | 0.5 day |
| Documentation (CHANGELOG, runbook update, RLS inventory rev) | 0.25 day |
| **Total** | **~9 dev-days** |

Reviewer time on top: design review (this doc), 2× code review (backend, frontend), pilot-tenant verification.

---

## 19. Appendix C — UI Mockups (EN + FR)

These mockups show the Payments tab as it will look once this proposal lands. Two scenarios cover the common case and the edge case the reviewer flagged.

### C.1 Period label format spec

The DB stores only `period_index INT`. Labels are rendered from `PeriodRange(lease.start_date, frequency, idx)` in `PeriodLabelService`:

| Cadence | Locale | Same year | Spans years |
|---|---|---|---|
| Monthly | EN | `Jan 2025` | n/a (always one month) |
| Monthly | FR | `janv. 2025` | n/a |
| Bi-monthly | EN | `Jan–Feb 2025` | `Dec 2025–Jan 2026` |
| Bi-monthly | FR | `janv.–févr. 2025` | `déc. 2025–janv. 2026` |
| Quarterly (calendar-aligned) | EN | `Jan–Mar 2025` | n/a (Jan-start lease) |
| Quarterly (calendar-aligned) | FR | `janv.–mars 2025` | n/a |
| Quarterly (lease-anchored) | EN | `Feb–Apr 2025` | `Nov 2025–Jan 2026` |
| Quarterly (lease-anchored) | FR | `févr.–avr. 2025` | `nov. 2025–janv. 2026` |
| Semi-annual | EN | `Jan–Jun 2025` | `Sep 2025–Feb 2026` |
| Semi-annual | FR | `janv.–juin 2025` | `sept. 2025–févr. 2026` |
| Annual | EN | `2025` | `Jun 2025–May 2026` |
| Annual | FR | `2025` | `juin 2025–mai 2026` |

Q1/Q2/T1/T2 short forms are **not used** — they're only correct for calendar-aligned cadences and we cannot rely on that. Month-range is unambiguous and only ~6 chars longer than `Q1 2025`.

### C.2 Mockup 1 — Monthly + Advance, `due_day=1`, `grace_days=4`

Lease starts 2025-01-01. Late-after is conveyed once in the header — not repeated on every row. The First-invoice composition follows the typical Ivorian convention (§2.4): **2 months security deposit + 2 months prepaid rent**, so the renter's first out-of-pocket recurring payment is for March (period 3).

#### English

```
┌──────────────────────────────────────────────────────────────────────────────┐
│ Payment Terms                                                       [Edit]   │
├──────────────────────────────────────────────────────────────────────────────┤
│ Monthly · Advance · Due 1st · Late after 5th · 2 dep + 2 prepaid · 150 000 F│
└──────────────────────────────────────────────────────────────────────────────┘

┌──────────────────────────────────────────────────────────────────────────────┐
│ Payments                                       [Record payment]  [Export]    │
├──────────┬────────────┬────────────┬────────────┬────────────────────────────┤
│ Period   │ Due        │ Amount     │ Paid       │ Status                     │
├──────────┼────────────┼────────────┼────────────┼────────────────────────────┤
│ First    │ 2025-01-01 │ 600 000 F  │ 600 000 F  │ ● Paid          [Details ▾]│
├──────────┼────────────┼────────────┼────────────┼────────────────────────────┤
│ Jan 2025 │ 2025-01-01 │ 150 000 F  │ 150 000 F  │ ● Paid (prepaid)           │
├──────────┼────────────┼────────────┼────────────┼────────────────────────────┤
│ Feb 2025 │ 2025-02-01 │ 150 000 F  │ 150 000 F  │ ● Paid (prepaid)           │
├──────────┼────────────┼────────────┼────────────┼────────────────────────────┤
│ Mar 2025 │ 2025-03-01 │ 150 000 F  │ 150 000 F  │ ● Paid                     │
├──────────┼────────────┼────────────┼────────────┼────────────────────────────┤
│ Apr 2025 │ 2025-04-01 │ 150 000 F  │  75 000 F  │ ◐ Partial      [Record +]  │
├──────────┼────────────┼────────────┼────────────┼────────────────────────────┤
│ May 2025 │ 2025-05-01 │ 150 000 F  │       0 F  │ ⚠ Overdue 19 d  [Record]   │
├──────────┼────────────┼────────────┼────────────┼────────────────────────────┤
│ Jun 2025 │ 2025-06-01 │ 150 000 F  │       0 F  │ ○ Upcoming      [Record]   │
└──────────┴────────────┴────────────┴────────────┴────────────────────────────┘

Expanded row (click on First to drill into the composition):
┌──────────────────────────────────────────────────────────────────────────────┐
│ First invoice — composition                                                  │
│  · Security deposit (2 months)                                  300 000 F   │
│  · Prepaid rent — Jan 2025                                      150 000 F   │
│  · Prepaid rent — Feb 2025                                      150 000 F   │
│                                                          Total: 600 000 F   │
│  Recorded 2024-12-28 · Cheque #1100247 (Ecobank) · by admin@…               │
└──────────────────────────────────────────────────────────────────────────────┘

Expanded row (click on Mar 2025 to drill into applications):
┌──────────────────────────────────────────────────────────────────────────────┐
│ Mar 2025 — applications                                                      │
│  · 2025-03-03  150 000 F  Cheque #2113533 (SGBCI) — recorded by admin@…     │
└──────────────────────────────────────────────────────────────────────────────┘
```

#### Français

```
┌──────────────────────────────────────────────────────────────────────────────┐
│ Conditions de paiement                                          [Modifier]   │
├──────────────────────────────────────────────────────────────────────────────┤
│ Mensuel · Avance · Échue le 1er · Retard après le 5 · 2 caut + 2 prép · 150K│
└──────────────────────────────────────────────────────────────────────────────┘

┌──────────────────────────────────────────────────────────────────────────────┐
│ Paiements                              [Enregistrer paiement]  [Exporter]    │
├──────────┬────────────┬────────────┬────────────┬────────────────────────────┤
│ Période  │ Échéance   │ Montant    │ Payé       │ Statut                     │
├──────────┼────────────┼────────────┼────────────┼────────────────────────────┤
│ 1re fact.│ 01/01/2025 │ 600 000 F  │ 600 000 F  │ ● Payé          [Détails ▾]│
├──────────┼────────────┼────────────┼────────────┼────────────────────────────┤
│ janv. 25 │ 01/01/2025 │ 150 000 F  │ 150 000 F  │ ● Payé (prépayé)           │
├──────────┼────────────┼────────────┼────────────┼────────────────────────────┤
│ févr. 25 │ 01/02/2025 │ 150 000 F  │ 150 000 F  │ ● Payé (prépayé)           │
├──────────┼────────────┼────────────┼────────────┼────────────────────────────┤
│ mars 25  │ 01/03/2025 │ 150 000 F  │ 150 000 F  │ ● Payé                     │
├──────────┼────────────┼────────────┼────────────┼────────────────────────────┤
│ avr. 25  │ 01/04/2025 │ 150 000 F  │  75 000 F  │ ◐ Partiel      [Compléter] │
├──────────┼────────────┼────────────┼────────────┼────────────────────────────┤
│ mai 25   │ 01/05/2025 │ 150 000 F  │       0 F  │ ⚠ En retard 19j [Enreg.]   │
├──────────┼────────────┼────────────┼────────────┼────────────────────────────┤
│ juin 25  │ 01/06/2025 │ 150 000 F  │       0 F  │ ○ À venir       [Enreg.]   │
└──────────┴────────────┴────────────┴────────────┴────────────────────────────┘

Ligne dépliée (clic sur 1re facture pour voir la composition) :
┌──────────────────────────────────────────────────────────────────────────────┐
│ Première facture — composition                                               │
│  · Caution (2 mois)                                             300 000 F   │
│  · Loyer prépayé — janv. 2025                                   150 000 F   │
│  · Loyer prépayé — févr. 2025                                   150 000 F   │
│                                                          Total: 600 000 F   │
│  Enregistré le 28/12/2024 · Chèque n° 1100247 (Ecobank) · par admin@…       │
└──────────────────────────────────────────────────────────────────────────────┘

Ligne dépliée (clic sur mars 2025 pour voir les versements) :
┌──────────────────────────────────────────────────────────────────────────────┐
│ mars 2025 — versements                                                       │
│  · 03/03/2025  150 000 F  Chèque n° 2113533 (SGBCI) — enreg. par admin@…    │
└──────────────────────────────────────────────────────────────────────────────┘
```

### C.3 Mockup 2 — Quarterly + Advance, NOT calendar-aligned

Edge case: lease starts **Feb 15, 2026**, quarterly advance, `due_day=15`, `grace_days=0`. Periods do not line up with calendar quarters.

#### English

```
┌──────────────────────────────────────────────────────────────────────────────┐
│ Payment Terms                                                       [Edit]   │
├──────────────────────────────────────────────────────────────────────────────┤
│ Quarterly · Advance · Due 15th · No grace · 450 000 F · Anchored Feb 15 2026│
└──────────────────────────────────────────────────────────────────────────────┘

┌────────────────────┬────────────┬────────────┬────────────┬─────────────────┐
│ Period             │ Due        │ Amount     │ Paid       │ Status          │
├────────────────────┼────────────┼────────────┼────────────┼─────────────────┤
│ Feb–Apr 2026       │ 2026-02-15 │ 450 000 F  │ 450 000 F  │ ● Paid          │
├────────────────────┼────────────┼────────────┼────────────┼─────────────────┤
│ May–Jul 2026       │ 2026-05-15 │ 450 000 F  │ 450 000 F  │ ● Paid          │
├────────────────────┼────────────┼────────────┼────────────┼─────────────────┤
│ Aug–Oct 2026       │ 2026-08-15 │ 450 000 F  │       0 F  │ ○ Upcoming      │
├────────────────────┼────────────┼────────────┼────────────┼─────────────────┤
│ Nov 2026–Jan 2027  │ 2026-11-15 │ 450 000 F  │       0 F  │ ○ Upcoming      │
└────────────────────┴────────────┴────────────┴────────────┴─────────────────┘
```

The period label carries the date range; "Anchored Feb 15 2026" in the header tells the operator periods don't align to calendar quarters. No need to repeat covered-range under each row.

#### Français

```
┌──────────────────────────────────────────────────────────────────────────────┐
│ Conditions de paiement                                          [Modifier]   │
├──────────────────────────────────────────────────────────────────────────────┤
│ Trimestriel · Avance · Échue le 15 · Sans grâce · 450 000 F · Ancré 15/02/26│
└──────────────────────────────────────────────────────────────────────────────┘

┌────────────────────┬────────────┬────────────┬────────────┬─────────────────┐
│ Période            │ Échéance   │ Montant    │ Payé       │ Statut          │
├────────────────────┼────────────┼────────────┼────────────┼─────────────────┤
│ févr.–avr. 2026    │ 15/02/2026 │ 450 000 F  │ 450 000 F  │ ● Payé          │
├────────────────────┼────────────┼────────────┼────────────┼─────────────────┤
│ mai–juill. 2026    │ 15/05/2026 │ 450 000 F  │ 450 000 F  │ ● Payé          │
├────────────────────┼────────────┼────────────┼────────────┼─────────────────┤
│ août–oct. 2026     │ 15/08/2026 │ 450 000 F  │       0 F  │ ○ À venir       │
├────────────────────┼────────────┼────────────┼────────────┼─────────────────┤
│ nov. 2026–janv. 27 │ 15/11/2026 │ 450 000 F  │       0 F  │ ○ À venir       │
└────────────────────┴────────────┴────────────┴────────────┴─────────────────┘
```

### C.4 Design notes

- **No `Late after` column.** The cut-off date is constant per lease — it belongs in the Payment Terms header, not duplicated on 60 rows.
- **No helper text under each row.** Reviewer feedback: too noisy. Per-row details (applications, recorded-by, late-by-N-days) move into the expanded-row drawer (click to expand) and the Record Payment modal.
- **Overdue rows show duration** (`⚠ Overdue 19 d`) instead of "late since …" so the at-a-glance signal is the magnitude.
- **Period column** is the new column. Makes "imported on the 1st" align visually with "scheduled on the 1st" — no more two rows per period.
- **Period label is locale-aware** (`janv.`, `févr.`, `juill.` in French; `Jan`, `Feb`, `Jul` in English). Cross-year labels use en-dash with non-breaking spaces.
- **Date format** follows locale: `YYYY-MM-DD` in EN, `DD/MM/YYYY` in FR.
- **Sort key** is `period_index`, not `due_date` — important for arrears cadences and for Mockup 2 where due dates and period coverage drift relative to calendar.

### C.5 Mockup 3 — Record Payment Received modal

Extends the existing modal (cf. screenshot in PR thread) with **two new affordances** driven by this proposal:
1. **"Applied to"** — the matcher's auto-derived target period, with a dropdown to override. Pre-selected to the oldest unpaid period of the same currency (the drift policy default).
2. **Overpayment policy** — radio shown only when `Amount Received > Remaining Balance` on the selected target period.

All the existing fields are preserved: payment method, transaction reference, cheque scan + auto-extract, bank, cheque number, notes. Each becomes one application entry on the chosen period's `applications[]` array (and a second one on the next period if the operator chose `apply-to-next` and the amount overflowed).

#### English

```
┌──────────────────────────────────────────────────────────────────────────────┐
│                       Record Payment Received                                │
│                                                                              │
│  ┌────────────────────────────────────────────────────────────────────────┐ │
│  │ Apr 2025                                                               │ │
│  │ Due date                                                  2025-04-01   │ │
│  │ Amount Due                                              150 000 F CFA  │ │
│  │ Remaining balance                                        75 000 F CFA  │ │
│  └────────────────────────────────────────────────────────────────────────┘ │
│                                                                              │
│  Applied to *                                                                │
│  ┌────────────────────────────────────────────────────────────────────────┐ │
│  │ Apr 2025  (75 000 F outstanding) — auto-detected from receipt date  ▾ │ │
│  └────────────────────────────────────────────────────────────────────────┘ │
│                                                                              │
│  Amount Received *                                                           │
│  ┌────────────────────────────────────────────────────────────────────────┐ │
│  │ 200000                                                          XOF    │ │
│  └────────────────────────────────────────────────────────────────────────┘ │
│                                                                              │
│  ┌────────────────────────────────────────────────────────────────────────┐ │
│  │ ⚠ This exceeds the remaining balance by 125 000 F CFA.                │ │
│  │                                                                        │ │
│  │  ( ● ) Apply 75 000 F to Apr 2025, 125 000 F to May 2025 (next due)   │ │
│  │  (   ) Hold 125 000 F as credit on this lease                          │ │
│  └────────────────────────────────────────────────────────────────────────┘ │
│                                                                              │
│  Payment Method *                                                            │
│  ┌────────────────────────────────────────────────────────────────────────┐ │
│  │ Cheque                                                              ▾ │ │
│  └────────────────────────────────────────────────────────────────────────┘ │
│                                                                              │
│  Transaction Reference                                                       │
│  ┌────────────────────────────────────────────────────────────────────────┐ │
│  │ Optional — receipt or transfer reference                              │ │
│  └────────────────────────────────────────────────────────────────────────┘ │
│                                                                              │
│  Cheque Scan                                                                 │
│  Upload a photo or scan of the cheque                                        │
│  ┌────────────────────────────────────────────────────────────────────────┐ │
│  │ scanchequenew_18014.pdf            ✓ Cheque details extracted     ✕  │ │
│  └────────────────────────────────────────────────────────────────────────┘ │
│                                                                              │
│  Bank *                            Cheque # *                                │
│  ┌──────────────────────────────┐  ┌──────────────────────────────────────┐ │
│  │ SGBCI — Société Générale  ▾ │  │ 2113533                          ⚠ │ │
│  └──────────────────────────────┘  └──────────────────────────────────────┘ │
│                                    ⚠ Verification recommended               │
│                                                                              │
│  Notes                                                                       │
│  ┌────────────────────────────────────────────────────────────────────────┐ │
│  │                                                                        │ │
│  └────────────────────────────────────────────────────────────────────────┘ │
│                                                                              │
│                                       [ Cancel ]  [ Record Payment ]        │
└──────────────────────────────────────────────────────────────────────────────┘
```

#### Français

```
┌──────────────────────────────────────────────────────────────────────────────┐
│                       Enregistrer un Paiement Reçu                           │
│                                                                              │
│  ┌────────────────────────────────────────────────────────────────────────┐ │
│  │ avr. 2025                                                              │ │
│  │ Date d'échéance                                           01/04/2025   │ │
│  │ Montant Dû                                              150 000 F CFA  │ │
│  │ Solde Restant                                            75 000 F CFA  │ │
│  └────────────────────────────────────────────────────────────────────────┘ │
│                                                                              │
│  Appliquer à *                                                               │
│  ┌────────────────────────────────────────────────────────────────────────┐ │
│  │ avr. 2025  (75 000 F restant) — détecté depuis la date de réception ▾│ │
│  └────────────────────────────────────────────────────────────────────────┘ │
│                                                                              │
│  Montant Reçu *                                                              │
│  ┌────────────────────────────────────────────────────────────────────────┐ │
│  │ 200000                                                          XOF    │ │
│  └────────────────────────────────────────────────────────────────────────┘ │
│                                                                              │
│  ┌────────────────────────────────────────────────────────────────────────┐ │
│  │ ⚠ Le montant dépasse le solde restant de 125 000 F CFA.               │ │
│  │                                                                        │ │
│  │  ( ● ) Appliquer 75 000 F à avr. 2025, 125 000 F à mai 2025 (suivant) │ │
│  │  (   ) Conserver 125 000 F en crédit sur ce bail                       │ │
│  └────────────────────────────────────────────────────────────────────────┘ │
│                                                                              │
│  Méthode de Paiement *                                                       │
│  ┌────────────────────────────────────────────────────────────────────────┐ │
│  │ Chèque                                                              ▾ │ │
│  └────────────────────────────────────────────────────────────────────────┘ │
│                                                                              │
│  Référence de Transaction                                                    │
│  ┌────────────────────────────────────────────────────────────────────────┐ │
│  │ Optionnel — reçu ou référence de transfert                            │ │
│  └────────────────────────────────────────────────────────────────────────┘ │
│                                                                              │
│  Scan du Chèque                                                              │
│  Télécharger une photo ou un scan du chèque                                  │
│  ┌────────────────────────────────────────────────────────────────────────┐ │
│  │ scanchequenew_18014.pdf       ✓ Détails du chèque extraits         ✕ │ │
│  └────────────────────────────────────────────────────────────────────────┘ │
│                                                                              │
│  Banque *                           N° de Chèque *                           │
│  ┌──────────────────────────────┐  ┌──────────────────────────────────────┐ │
│  │ SGBCI — Société Générale  ▾ │  │ 2113533                          ⚠ │ │
│  └──────────────────────────────┘  └──────────────────────────────────────┘ │
│                                    ⚠ Vérification recommandée               │
│                                                                              │
│  Notes                                                                       │
│  ┌────────────────────────────────────────────────────────────────────────┐ │
│  │                                                                        │ │
│  └────────────────────────────────────────────────────────────────────────┘ │
│                                                                              │
│                              [ Annuler ]  [ Enregistrer le Paiement ]       │
└──────────────────────────────────────────────────────────────────────────────┘
```

### C.6 Modal design notes

- **Header summary panel** stays as-is from the current modal — but the period label (`Apr 2025` / `avr. 2025`) is now shown above the dates. Identifies the period at a glance.
- **"Applied to" dropdown** is the new control. Default = matcher-derived target (auto). Operator can override by picking another period from the lease (paginated dropdown showing only unpaid/partial periods first, then full ones with a divider).
  - When operator overrides, the application row carries `applied_period_index_chosen_by: 'operator'` for audit.
- **Overpayment block** is conditionally rendered — only shown when `Amount Received > Remaining Balance` for the selected target. Two radios; `apply-to-next` selected by default. The exact split (75 000 vs 125 000) is computed live as the operator types.
  - When the lease has no next scheduled period (lease ending), the `apply-to-next` option is disabled and a tooltip explains why.
- **All other fields** map 1:1 to the existing modal — no behavioral change. The fields are stored into the `applications[]` array entry described in §4.4.
- **Submit** writes a single receipt with `receipt_id = uuid()`, then 1 or 2 application entries on the affected `rent_payments` rows (1 if no split; 2 if split). All under one transaction so the receipt and its applications stay atomic.

---

## 20. Appendix D — Implementation Reference: SQL Pack

> **Implementation reference only.** This appendix collects starter code so reviewers can sanity-check the design against working SQL. None of it is production-ready or compiled into the binary yet — the implementation phase begins after proposal approval. Two boot-time notes (per §13.6) apply: each block is a separate Goose migration; `.sql` edits require a binary rebuild to take effect.

### D.1 Migration `2026MMDDhhmmss_add_period_index_to_rent_payments.sql`

```sql
-- +goose Up
ALTER TABLE rental.rent_payments
  ADD COLUMN IF NOT EXISTS period_index INT;

CREATE INDEX IF NOT EXISTS idx_rent_payments_lease_period
  ON rental.rent_payments (lease_id, period_index)
  WHERE payment_kind = 'recurring';

COMMENT ON COLUMN rental.rent_payments.period_index IS
  '1-based, lease-relative ordinal of the rent period this row covers. '
  'Computed from due_date + lease.start_date + cadence via rental.period_index(). '
  'NULL on legacy rows pending backfill; tightened to NOT NULL in a follow-up.';

-- +goose Down
DROP INDEX IF EXISTS rental.idx_rent_payments_lease_period;
ALTER TABLE rental.rent_payments DROP COLUMN IF EXISTS period_index;
```

### D.2 Migration `2026MMDDhhmmss_create_period_index_function.sql`

```sql
-- +goose Up
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION rental.period_index(
    p_date      DATE,
    p_anchor    DATE,    -- lease.start_date
    p_frequency TEXT,
    p_basis     TEXT
) RETURNS INT
LANGUAGE plpgsql
IMMUTABLE
AS $$
DECLARE
    months_per_period INT;
    months_offset     INT;
    idx               INT;
BEGIN
    months_per_period := CASE p_frequency
        WHEN 'monthly'       THEN 1
        WHEN 'bi_monthly'    THEN 2
        WHEN 'quarterly'     THEN 3
        WHEN 'semi_annually' THEN 6
        WHEN 'annually'      THEN 12
        ELSE NULL
    END;
    IF months_per_period IS NULL THEN
        RAISE EXCEPTION 'rental.period_index: unknown frequency: %', p_frequency;
    END IF;

    -- Day-precision month difference: Feb 15 → May 14 = 2 (not 3).
    months_offset := (EXTRACT(YEAR  FROM p_date)::INT - EXTRACT(YEAR  FROM p_anchor)::INT) * 12
                   + (EXTRACT(MONTH FROM p_date)::INT - EXTRACT(MONTH FROM p_anchor)::INT)
                   + CASE WHEN EXTRACT(DAY FROM p_date) < EXTRACT(DAY FROM p_anchor) THEN -1 ELSE 0 END;

    idx := CASE p_basis
        WHEN 'advance' THEN (months_offset / months_per_period) + 1
        WHEN 'arrears' THEN  months_offset / months_per_period
        ELSE NULL
    END;
    IF idx IS NULL THEN
        RAISE EXCEPTION 'rental.period_index: unknown basis: %', p_basis;
    END IF;

    -- Clamp to 1; matcher decides if a pre-anchor date means reject.
    RETURN GREATEST(idx, 1);
END;
$$;
-- +goose StatementEnd

COMMENT ON FUNCTION rental.period_index(DATE, DATE, TEXT, TEXT) IS
  'Derive the 1-based, lease-relative period_index for a rent payment date. '
  'Periods are anchored to lease.start_date — NOT calendar quarters. '
  'See docs/proposals/agency/leases/lease-payment-grace-period-and-period-matching.md.';

-- +goose Down
DROP FUNCTION IF EXISTS rental.period_index(DATE, DATE, TEXT, TEXT);
```

**Verifies against Appendix A worked examples.** Selected boundary cases:

| `d` | `anchor` | `freq` | `basis` | expected | computed |
|---|---|---|---|---|---|
| 2025-02-04 | 2025-01-05 | monthly | advance | 1 (day < anchor day) | 1 ✓ |
| 2025-02-05 | 2025-01-05 | monthly | advance | 2 (on anchor day) | 2 ✓ |
| 2026-05-14 | 2026-02-15 | quarterly | advance | 1 (P1 last day) | 1 ✓ |
| 2026-05-15 | 2026-02-15 | quarterly | advance | 2 (P2 start) | 2 ✓ |
| 2025-02-01 | 2025-01-05 | monthly | arrears | 1 (early Jan pay) | 0 → clamp 1 ✓ |
| 2024-12-30 | 2025-01-05 | monthly | advance | clamp 1 (pre-anchor) | -1+1=0 → clamp 1 ✓ |

### D.3 Migration `2026MMDDhhmmss_backfill_period_index_on_rent_payments.sql`

```sql
-- +goose Up
-- +goose StatementBegin
UPDATE rental.rent_payments rp
SET period_index = rental.period_index(
      rp.due_date,
      l.start_date,
      (l.settings -> 'payment_profile' ->> 'frequency')::text,
      (l.settings -> 'payment_profile' ->> 'basis')::text
    )
FROM rental.leases l
WHERE rp.lease_id = l.id
  AND rp.payment_kind = 'recurring'
  AND rp.period_index IS NULL;
-- +goose StatementEnd

-- +goose Down
-- Intentional no-op. Down does not un-backfill; rolling back the column is
-- handled by the column-add migration's Down.
SELECT 1;
```

RLS implication: `UPDATE` runs as `maagi_user` (`BYPASSRLS`); cross-tenant join is safe.

### D.4 Migration `2026MMDDhhmmss_add_applications_to_rent_payments.sql`

```sql
-- +goose Up
ALTER TABLE rental.rent_payments
  ADD COLUMN IF NOT EXISTS applications JSONB NOT NULL DEFAULT '[]'::jsonb;

-- jsonb_path_ops + containment query is the fast path for the idempotency
-- lookup (FindApplicationByReceiptID). Smaller index footprint than the
-- default jsonb_ops class.
CREATE INDEX IF NOT EXISTS idx_rent_payments_applications_gin
  ON rental.rent_payments USING gin (applications jsonb_path_ops);

COMMENT ON COLUMN rental.rent_payments.applications IS
  'Append-only array of payment receipts applied to this period. Each entry: '
  '{receipt_id, received_at, amount{amount,currency}, method, transaction_ref, '
  'cheque_bank, cheque_number, cheque_scan_url, notes, recorded_by, recorded_at, '
  'late, applied_period_index_chosen_by}. paid_amount = SUM(applications[].amount.amount), '
  'denormalised by trigger for index speed.';

-- +goose Down
DROP INDEX IF EXISTS rental.idx_rent_payments_applications_gin;
ALTER TABLE rental.rent_payments DROP COLUMN IF EXISTS applications;
```

### D.5 Migration `2026MMDDhhmmss_paid_amount_trigger_from_applications.sql`

```sql
-- +goose Up
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION rental.recompute_paid_amount_from_applications()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
DECLARE
    new_paid BIGINT;
BEGIN
    SELECT COALESCE(SUM((app->'amount'->>'amount')::BIGINT), 0)
      INTO new_paid
      FROM jsonb_array_elements(NEW.applications) AS app;

    NEW.paid_amount := jsonb_build_object(
        'amount',   new_paid,
        'currency', COALESCE(NEW.paid_amount->>'currency',
                             NEW.total_amount->>'currency',
                             'XOF')
    );
    RETURN NEW;
END;
$$;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS trg_rent_payments_paid_amount ON rental.rent_payments;
CREATE TRIGGER trg_rent_payments_paid_amount
  BEFORE INSERT OR UPDATE OF applications ON rental.rent_payments
  FOR EACH ROW
  EXECUTE FUNCTION rental.recompute_paid_amount_from_applications();

-- +goose Down
DROP TRIGGER IF EXISTS trg_rent_payments_paid_amount ON rental.rent_payments;
DROP FUNCTION IF EXISTS rental.recompute_paid_amount_from_applications();
```

`OF applications` makes the trigger cheap on updates that don't touch the column.

### D.6 Migration `2026MMDDhhmmss_add_credit_balance_to_leases.sql`

```sql
-- +goose Up
ALTER TABLE rental.leases
  ADD COLUMN IF NOT EXISTS credit_balance JSONB;

COMMENT ON COLUMN rental.leases.credit_balance IS
  'Unallocated overpayment held against the lease. NULL when no credit is held; '
  'otherwise {amount, currency, source_receipt_ids[]}. Drained by the next '
  'scheduled-row billing when overpayment policy was hold-as-credit.';

-- +goose Down
ALTER TABLE rental.leases DROP COLUMN IF EXISTS credit_balance;
```

`rental.leases` already has `FORCE ROW LEVEL SECURITY` + the `tenant_isolation` policy; the new column inherits it. No `NOT NULL` on the column — NULL is the canonical "no credit" state and is cheaper to read than an empty JSON object.

### D.7 The idempotency-check query (used by `FindApplicationByReceiptID`)

```sql
-- Hot path: cheap EXISTS check using the GIN index.
SELECT EXISTS (
    SELECT 1
    FROM rental.rent_payments
    WHERE lease_id = $1
      AND applications @> jsonb_build_array(jsonb_build_object('receipt_id', $2::text))
) AS already_applied;

-- Operator-facing detail query: full application breakdown across split rows.
SELECT
    rp.id              AS rent_payment_id,
    rp.period_index,
    app.value          AS application,
    (app.value->>'received_at')::date          AS received_at,
    (app.value->'amount'->>'amount')::bigint   AS applied_amount,
    (app.value->'amount'->>'currency')         AS applied_currency
FROM rental.rent_payments rp
CROSS JOIN LATERAL jsonb_array_elements(rp.applications) AS app
WHERE rp.lease_id = $1
  AND (app.value->>'receipt_id') = $2
ORDER BY rp.period_index;
```

The `@>` containment query hits `idx_rent_payments_applications_gin` (D.4) — sub-millisecond even with thousands of applications per lease.

---

## 21. Appendix E — Implementation Reference: Go Pack

> **Implementation reference only.** Same disclaimer as Appendix D: starter code for design validation, not yet committed to a branch.

### E.1 Period derivation — `internal/modules/rental/domain/period_index.go`

```go
package domain

import "time"

type PaymentFrequency string

const (
    FrequencyMonthly      PaymentFrequency = "monthly"
    FrequencyBiMonthly    PaymentFrequency = "bi_monthly"
    FrequencyQuarterly    PaymentFrequency = "quarterly"
    FrequencySemiAnnually PaymentFrequency = "semi_annually"
    FrequencyAnnually     PaymentFrequency = "annually"
)

func (f PaymentFrequency) MonthsPerPeriod() int {
    switch f {
    case FrequencyMonthly:      return 1
    case FrequencyBiMonthly:    return 2
    case FrequencyQuarterly:    return 3
    case FrequencySemiAnnually: return 6
    case FrequencyAnnually:     return 12
    }
    return 0
}

type PaymentBasis string

const (
    BasisAdvance PaymentBasis = "advance"
    BasisArrears PaymentBasis = "arrears"
)

// DerivePeriodIndex returns the 1-based, lease-relative ordinal of the rent
// period that d falls into, given the lease anchor and cadence. Mirrors
// rental.period_index() in the DB exactly.
//
// d before anchor produces a clamped result of 1; the caller must check
// d.Before(anchor) and treat it as "before lease start" before applying.
func DerivePeriodIndex(d, anchor time.Time, freq PaymentFrequency, basis PaymentBasis) int {
    mpp := freq.MonthsPerPeriod()
    if mpp == 0 {
        return 1
    }
    off := monthsBetween(anchor, d)

    var idx int
    switch basis {
    case BasisAdvance:
        idx = (off / mpp) + 1
    case BasisArrears:
        idx = off / mpp
    default:
        return 1
    }
    if idx < 1 {
        return 1
    }
    return idx
}

// monthsBetween returns the integer count of completed whole months from
// anchor to d, with day precision: Feb 15 → May 14 = 2, not 3. Mirrors the
// SQL formula in rental.period_index() byte-for-byte.
func monthsBetween(anchor, d time.Time) int {
    m := (d.Year()-anchor.Year())*12 + int(d.Month()-anchor.Month())
    if d.Day() < anchor.Day() {
        m--
    }
    return m
}

// PeriodRange returns the half-open [start, endExcl) date range that period
// idx covers. For label rendering and "covers …" tooltips.
func PeriodRange(anchor time.Time, freq PaymentFrequency, idx int) (start, endExcl time.Time) {
    mpp := freq.MonthsPerPeriod()
    start   = anchor.AddDate(0, (idx-1)*mpp, 0)
    endExcl = anchor.AddDate(0,  idx   *mpp, 0)
    return
}
```

### E.2 Table-driven test — `period_index_test.go`

```go
package domain_test

import (
    "testing"
    "time"

    "maagi/internal/modules/rental/domain"
)

func date(s string) time.Time {
    t, err := time.Parse("2006-01-02", s)
    if err != nil { panic(err) }
    return t
}

func TestDerivePeriodIndex(t *testing.T) {
    cases := []struct {
        name      string
        d, anchor string
        freq      domain.PaymentFrequency
        basis     domain.PaymentBasis
        want      int
    }{
        // Monthly advance, anchor 2025-01-05
        {"monthly adv on time",     "2025-01-15", "2025-01-05", domain.FrequencyMonthly, domain.BasisAdvance, 1},
        {"monthly adv day<anchor",  "2025-02-04", "2025-01-05", domain.FrequencyMonthly, domain.BasisAdvance, 1},
        {"monthly adv on anchor",   "2025-02-05", "2025-01-05", domain.FrequencyMonthly, domain.BasisAdvance, 2},
        {"monthly adv early Jan",   "2025-01-01", "2025-01-05", domain.FrequencyMonthly, domain.BasisAdvance, 1},
        {"monthly adv pre-anchor",  "2024-12-30", "2025-01-05", domain.FrequencyMonthly, domain.BasisAdvance, 1},

        // Quarterly advance, anchor 2026-02-15 (NOT calendar-aligned)
        {"quarterly adv P1 start",  "2026-02-15", "2026-02-15", domain.FrequencyQuarterly, domain.BasisAdvance, 1},
        {"quarterly adv P1 last",   "2026-05-14", "2026-02-15", domain.FrequencyQuarterly, domain.BasisAdvance, 1},
        {"quarterly adv P2 start",  "2026-05-15", "2026-02-15", domain.FrequencyQuarterly, domain.BasisAdvance, 2},
        {"quarterly adv P4 mid",    "2026-11-30", "2026-02-15", domain.FrequencyQuarterly, domain.BasisAdvance, 4},
        {"quarterly adv cross yr",  "2027-01-15", "2026-02-15", domain.FrequencyQuarterly, domain.BasisAdvance, 4},

        // Monthly arrears, anchor 2025-01-05 (Feb 5 pays Jan)
        {"monthly arr on time",     "2025-02-05", "2025-01-05", domain.FrequencyMonthly, domain.BasisArrears, 1},
        {"monthly arr early",       "2025-02-01", "2025-01-05", domain.FrequencyMonthly, domain.BasisArrears, 1},
        {"monthly arr late within", "2025-02-20", "2025-01-05", domain.FrequencyMonthly, domain.BasisArrears, 1},
        {"monthly arr next period", "2025-03-05", "2025-01-05", domain.FrequencyMonthly, domain.BasisArrears, 2},

        // Annual cadence
        {"annual P1",               "2025-12-01", "2025-06-01", domain.FrequencyAnnually, domain.BasisAdvance, 1},
        {"annual P2",               "2026-06-01", "2025-06-01", domain.FrequencyAnnually, domain.BasisAdvance, 2},
    }
    for _, tc := range cases {
        t.Run(tc.name, func(t *testing.T) {
            got := domain.DerivePeriodIndex(date(tc.d), date(tc.anchor), tc.freq, tc.basis)
            if got != tc.want {
                t.Errorf("DerivePeriodIndex(d=%s, anchor=%s, %s, %s) = %d, want %d",
                    tc.d, tc.anchor, tc.freq, tc.basis, got, tc.want)
            }
        })
    }
}
```

### E.3 Matcher — `internal/modules/rental/application/services/recurring_payment_matcher.go`

```go
package services

import (
    "context"
    "errors"
    "time"

    rentalDomain "maagi/internal/modules/rental/domain"
    sharedDomain "maagi/internal/shared/domain"
)

type MatchKind int

const (
    MatchCleanBind MatchKind = iota
    MatchDriftBind
    MatchBootstrap
    MatchOverpay
    MatchDuplicate
    MatchOutOfBounds
    MatchUnscheduled
)

type MatchResult struct {
    Kind         MatchKind
    BoundRowID   sharedDomain.ID
    BoundPeriod  int
    OverflowRow  sharedDomain.ID
    OverflowAmt  sharedDomain.Money
    ReviewReason string
}

type RecurringPaymentMatcher struct {
    repo     rentalDomain.RentPaymentRepository
    leases   rentalDomain.LeaseRepository
    resolver LeaseSettingsResolver
    boots    ScheduleBootstrapper
}

// Match decides where an incoming receipt should be applied. Pure decision
// logic — does not mutate. The caller writes the application(s) inside a
// single DB transaction.
func (m *RecurringPaymentMatcher) Match(
    ctx context.Context,
    leaseID sharedDomain.ID,
    receiptID string,
    paidAt time.Time,
    amount sharedDomain.Money,
    policy OverpaymentPolicy,
) (MatchResult, error) {

    // 1) Idempotency.
    if existing, err := m.repo.FindApplicationByReceiptID(ctx, leaseID, receiptID); err == nil && len(existing) > 0 {
        return MatchResult{Kind: MatchDuplicate, BoundRowID: existing[0].RentPaymentID, BoundPeriod: existing[0].PeriodIndex}, nil
    }

    // 2) Bounds check.
    lease, err := m.leases.GetByID(ctx, leaseID)
    if err != nil {
        return MatchResult{}, err
    }
    if paidAt.Before(lease.StartDate) {
        return MatchResult{Kind: MatchOutOfBounds, ReviewReason: "payment date before lease start"}, nil
    }
    if !lease.EndDate.IsZero() && paidAt.After(lease.EndDate.AddDate(0, 1, 0)) {
        return MatchResult{Kind: MatchOutOfBounds, ReviewReason: "payment date after lease end + tolerance"}, nil
    }

    profile := m.resolver.Resolve(ctx, leaseID)
    idx := rentalDomain.DerivePeriodIndex(paidAt, lease.StartDate, profile.Frequency, profile.Basis)

    if amount.Currency != lease.Currency() {
        return MatchResult{Kind: MatchUnscheduled, ReviewReason: "currency mismatch"}, nil
    }

    // 3) Find or bootstrap target row.
    row, err := m.repo.FindRecurringByIndex(ctx, leaseID, idx, amount.Currency, rentalDomain.StatusUnpaidOrPartial)
    if errors.Is(err, sharedDomain.ErrNotFound) {
        if paid, _ := m.repo.FindRecurringByIndex(ctx, leaseID, idx, amount.Currency, rentalDomain.StatusPaid); paid != nil {
            return MatchResult{Kind: MatchUnscheduled, ReviewReason: "same-period row already fully paid"}, nil
        }
        bootstrapped, bootErr := m.boots.EnsurePeriodGenerated(ctx, lease, idx)
        if bootErr != nil {
            return MatchResult{}, bootErr
        }
        if bootstrapped == nil {
            return MatchResult{Kind: MatchUnscheduled, ReviewReason: "period outside lease term"}, nil
        }
        row = bootstrapped
    } else if err != nil {
        return MatchResult{}, err
    }

    // 4) Compute split.
    remaining := row.OutstandingAmount()
    if amount.Amount <= remaining.Amount {
        return MatchResult{Kind: MatchCleanBind, BoundRowID: row.ID, BoundPeriod: row.PeriodIndex}, nil
    }
    excess := sharedDomain.NewMoney(amount.Amount-remaining.Amount, amount.Currency)

    switch policy {
    case PolicyApplyToNext:
        nextRow, err := m.boots.EnsurePeriodGenerated(ctx, lease, row.PeriodIndex+1)
        if err != nil { return MatchResult{}, err }
        if nextRow == nil {
            return MatchResult{Kind: MatchOverpay, BoundRowID: row.ID, BoundPeriod: row.PeriodIndex,
                ReviewReason: "no next period; falling back to hold-as-credit", OverflowAmt: excess}, nil
        }
        return MatchResult{Kind: MatchOverpay, BoundRowID: row.ID, BoundPeriod: row.PeriodIndex,
            OverflowRow: nextRow.ID, OverflowAmt: excess}, nil

    case PolicyHoldAsCredit:
        return MatchResult{Kind: MatchOverpay, BoundRowID: row.ID, BoundPeriod: row.PeriodIndex,
            OverflowAmt: excess}, nil
    }
    return MatchResult{}, errors.New("unknown overpayment policy")
}
```

### E.4 Receipt ID hash — `receipt_id.go`

```go
package services

import (
    "crypto/sha256"
    "fmt"
    "time"

    sharedDomain "maagi/internal/shared/domain"
    "github.com/google/uuid"
)

// DeriveReceiptID builds the deterministic dedup key for an incoming receipt.
// Same inputs → same UUID across re-runs, so the idempotency lookup in
// FindApplicationByReceiptID is reliable.
//
// transaction_ref OR cheque_number acts as a tiebreaker, so two legitimately
// distinct same-date same-amount payments produce distinct IDs.
func DeriveReceiptID(tenantID sharedDomain.ID, leaseID sharedDomain.ID,
    paidAt time.Time, amount sharedDomain.Money, ref, chequeNum string) string {

    tie := ref
    if tie == "" { tie = chequeNum }

    payload := fmt.Sprintf("%s|%s|%d|%s|%s",
        leaseID.String(),
        paidAt.UTC().Format("2006-01-02"),
        amount.Amount,
        amount.Currency,
        tie,
    )
    sum := sha256.Sum256([]byte(payload))
    return uuid.NewSHA1(tenantUUID(tenantID), sum[:16]).String()
}

func tenantUUID(t sharedDomain.ID) uuid.UUID {
    out, _ := uuid.Parse(t.String())
    return out
}
```

### E.5 Repository method — `FindApplicationByReceiptID`

The single load-bearing function for re-run safety across both the import pipeline and the interactive flow.

**Value:**

| Situation | Without lookup | With lookup |
|---|---|---|
| Operator re-imports the same CSV (network glitch, retry) | Every recurring row gains a duplicate `applications[]` entry → `paid_amount` doubles → silent double-pay | All rows recognised, no mutations, `already_imported` counter in the summary |
| Modal POST retried after a transient 5xx | Same — double-application | No-op response with the existing receipt details |
| Operator clicks "Record Payment" twice on a flaky connection | Two applications, status "overpaid" looks intentional | Second click is a UI confirmation, not a second mutation |
| Cross-period overpayment split (1 receipt, 2 rows) | Re-import creates 4 entries instead of 2 | Both halves recognised by same `receipt_id` → no-op |

The `receipt_id` is a **content hash** (E.4), not a server-generated UUID. Deterministic input → deterministic ID → reliable dedup without coordination state. Re-runs are safe by construction; the function just confirms the constraint. As a bonus, returning ALL rows that carry the receipt enables the operator-facing "this receipt was split across 2 periods" view.

```go
// ApplicationLocation describes where an existing receipt application landed.
type ApplicationLocation struct {
    RentPaymentID  sharedDomain.ID
    PeriodIndex    int
    AppliedAmount  sharedDomain.Money
    ReceivedAt     time.Time
}

// FindApplicationByReceiptID returns ALL application locations carrying the
// given receipt_id for a lease. Empty slice = "not yet applied". A 1-element
// result is a clean non-split application; a 2-element result is a split
// overpayment (apply-to-next).
func (r *rentPaymentRepository) FindApplicationByReceiptID(
    ctx context.Context,
    leaseID sharedDomain.ID,
    receiptID string,
) ([]ApplicationLocation, error) {
    db := database.GetDB(ctx, r.db) // RLS-aware

    rows, err := db.WithContext(ctx).Raw(`
        SELECT
            rp.id::text                              AS rent_payment_id,
            rp.period_index                          AS period_index,
            (app.value->'amount'->>'amount')::bigint AS applied_amount,
            (app.value->'amount'->>'currency')       AS applied_currency,
            (app.value->>'received_at')::date        AS received_at
        FROM rental.rent_payments rp
        CROSS JOIN LATERAL jsonb_array_elements(rp.applications) AS app
        WHERE rp.lease_id = ?
          AND (app.value->>'receipt_id') = ?
        ORDER BY rp.period_index`, leaseID, receiptID).Rows()
    if err != nil { return nil, err }
    defer rows.Close()

    var out []ApplicationLocation
    for rows.Next() {
        var (
            id, currency string
            periodIdx    int
            applied      int64
            receivedAt   time.Time
        )
        if err := rows.Scan(&id, &periodIdx, &applied, &currency, &receivedAt); err != nil {
            return nil, err
        }
        out = append(out, ApplicationLocation{
            RentPaymentID: sharedDomain.MustParseID(id),
            PeriodIndex:   periodIdx,
            AppliedAmount: sharedDomain.NewMoney(applied, currency),
            ReceivedAt:    receivedAt,
        })
    }
    return out, rows.Err()
}
```

Caller pattern (matcher §E.3, step 1):

```go
if existing, err := m.repo.FindApplicationByReceiptID(ctx, leaseID, receiptID); err == nil && len(existing) > 0 {
    return MatchResult{Kind: MatchDuplicate, BoundRowID: existing[0].RentPaymentID, BoundPeriod: existing[0].PeriodIndex}, nil
}
```

For the interactive flow's response toast: *"Receipt already recorded on Apr 2, 2025 — applied to Apr 2025 (full payment)."* No mutation, no surprise.

---

## 22. Appendix F — Real-data calibration & source-data recommendations

> Calibrated against the KCRA legacy export `Paiement_Locataire_2017-2026-v2.csv` (15,490 rows, 9 years of payment history, primary tenant for re-import). All recommendations assume the agency is willing to retrofit the source data before re-import — confirmed.

### F.1 What was analysed

Single-source dataset:

| Property | Value |
|---|---|
| File | `scripts/legacy-migrate/examples/kcra/Paiement_Locataire_2017-2026-v2.csv` |
| Rows (excluding 2 junk header lines) | 15,490 |
| Date range | 2017-01-01 → 2026-05-xx |
| Distinct units | ~530 |
| Currency | XOF (single-currency) |
| Source format | Excel export, French column names |
| Transform | `scripts/legacy-migrate/transform.py` produces the backend-import CSV |

### F.2 Headline distribution

```
Payment method                            Per-row lag (payment vs due date)
  ESPECES        44.6%                      min       −1,188 d  (3.25 yrs early — first-payment lump)
  ORANGE MONEY   19.3%                      p25       +4 d
  WAVE           17.0%                      p50       +8 d   ← median is 8 days late
  CHEQUE         11.1%                      p75       +14 d
  VIREMENT        4.4%                      p95       +28 d
  OTHER           3.6%                      max     +1,044 d
                                            paid before due:    715 rows (4.6%)
Mobile-money share = 36.8% (now            paid 30+ days late: 154 rows (1.0%)
exceeds cheque)                            paid 90+ days late:  17 rows (0.1%)

Amount ranges
  montant_total_du:   min 2,000   p50 200,000   max 43,500,000  XOF
  montant_total_paye: min 550     p50 155,000   max 21,500,000  XOF

Source-field issues
  id_recouvrement (per-receipt ID): 100% populated, 100% unique — safe to use as idempotency tiebreaker
  id_appel (invoice ID):            92.3% populated — pre-2021 era largely lacks this
  penalite field:                   92.3% populated, but value > 0 in 0% — late-fee tracking never used
  charges field (montant_charge_du>0): 6.7% of rows — fees uncommon in source
```

### F.3 Gaps the data exposed (and which layer fixes each)

| # | Gap | Layer | Severity |
|---|---|---|---|
| 1 | Source has no first-payment marker → importer must guess via heuristics | Source CSV (retrofit) | **HIGH** |
| 2 | Source can't express "this receipt covers N periods" (catch-up, multi-month prepay) | Source CSV (retrofit) | **HIGH** |
| 3 | Median payment lag = 8 days; default `grace_days=4` would mark 75%+ of rows as "Overdue" | Tenant default config | **HIGH** |
| 4 | High-value outliers (12–21.5 M XOF) — may be multi-property bundles or multi-year prepays | Source CSV (retrofit) | MED |
| 5 | Multi-property bundle payments (one cheque, N properties) | Source CSV (retrofit) | MED |

Gaps that turned out to be **not** importer concerns (they're handled at lower layers):

- Cash idempotency — `id_recouvrement` is 100% unique, transform passes it through as `transaction_reference`
- UTF-8 mojibake in renter names — transform's encoding-sniff handles it
- Multi-row junk headers — transform's `skip_rows` parameter handles it
- Component-sum loss — transform collapses `montant_paye + charge_payee + penalite_payee` into `amount_paid` before the importer sees the row; the granularity is lost upstream and not recoverable at import time

### F.4 Source-data recommendations for the agency

Three tiers, written so the agency can read this subsection independently. Validation is **hard-reject** for the first-payment composition sum — better to fail loud during a controlled re-import than to silently absorb mis-keyed components.

#### MUST — without this, first-payment classification stays heuristic-only

Add a `type_paiement` column to every row. Values:

| Value | Meaning |
|---|---|
| `premiere_facture` | First payment — composition columns required |
| `loyer` | Regular rent receipt |
| `frais_isole` | One-off fee paid separately from premiere_facture (rare) |
| `penalite` | Late-fee receipt |

The 1,197 pre-2021 rows that lack `id_appel` particularly need this — they cannot be classified at all without it.

#### Hybrid schema for the first-payment composition (multi-column, not multi-row)

When `type_paiement = premiere_facture`, the row carries these new columns inline:

| New source column | Required for `premiere_facture` | Notes |
|---|---|---|
| `caution` | yes | Security deposit amount. Months count derived as `caution / monthly_rent`. |
| `loyer_avance` | yes | Total prepaid rent amount. Months count derived. |
| `frais_agence` | yes | Agency commission amount (typically 1× monthly rent). Most common one-off; gets its own column. |
| `frais_autres` | yes (may be 0) | Sum of less-common one-offs (inscription, key deposit, etc.). |
| `frais_autres_description` | optional | Free-form text breaking down the `frais_autres` bucket if it matters for the audit trail. |

**Validation rule (hard-reject):**

```
For every row where type_paiement = 'premiere_facture':
   montant_total == caution + loyer_avance + frais_agence + frais_autres
```

If the sum doesn't match: the importer rejects the row with the explicit error
*"Première facture: 750 000 ≠ 300 000 + 300 000 + 150 000 + 0 = 750 000 — please check the breakdown."*

For `type_paiement = loyer` rows the component columns are blank/zero and ignored.

#### Multi-installment first payments

Two rows, same `type_paiement = premiere_facture`, different dates:

```
date_paiement,type_paiement,montant_total,caution,loyer_avance,frais_agence,frais_autres,...
2024-12-15,premiere_facture,300000,300000,0,0,0,...                    # deposit at signing
2025-01-05,premiere_facture,450000,0,300000,150000,0,...               # rest at move-in
```

Transform aggregates these into a single first-payment artefact with two entries in `applications[]` reflecting each installment's contribution. The importer's existing partial-application model (§4.4 Scenario 1) handles the cumulative `paid_amount` until it equals the expected total.

#### SHOULD — closes the multi-period gap

Add a `mois_couverts` column (integer, defaults to 1):

| Cell value | Meaning |
|---|---|
| `1` (default) | Receipt covers a single period |
| `N > 1` | Receipt covers N consecutive periods starting from the period implied by `date_paiement` |
| blank | Treat as 1 |

Examples:
- A renter paying 3 months of rent in one cheque → one row with `montant_total = 3 × monthly_rent`, `mois_couverts = 3`
- A renter pre-paying a full year at signing → `mois_couverts = 12`

The importer spreads the application across N consecutive periods using the existing apply-to-next mechanic from §9.5, but **driven by the explicit count instead of the overpayment heuristic.**

#### COULD — for the high-value outliers

Add a `bundle_id` column (text, optional) that groups rows representing one physical receipt covering multiple leases/properties:

| Cell value | Meaning |
|---|---|
| blank (default) | Standalone row |
| any text token | All rows sharing this token were paid together as one physical receipt. The importer groups them in the audit trail but processes each lease independently. |

Likely needed only for the 50-ish high-value-outlier rows; safe to leave blank for the rest.

### F.5 transform.py changes that go with each source field

| New source column | transform.py change | Backend CSV column produced |
|---|---|---|
| `type_paiement` | Map values → backend enum: `premiere_facture → first_payment`, `loyer → recurring`, etc. | `payment_kind` (new) |
| `caution`, `loyer_avance`, `frais_agence`, `frais_autres` | Build `line_items` JSON for `premiere_facture` rows; cross-validate sum against `montant_total` (hard-reject on mismatch); produce a deterministic line-item array per the catalog | `line_items` (new — JSON column) |
| `mois_couverts` | Pass through unchanged | `coverage_periods` (new) |
| `bundle_id` | Pass through unchanged | `bundle_id` (new) |
| `frais_autres_description` | Pass through unchanged into the notes/line_items metadata | (folded into `line_items`) |

The existing transform validators (`_validate_renter_payment_row`) gain four new checks: `payment_kind` enum, line_items sum-vs-total cross-check, `coverage_periods >= 1`, and `bundle_id` token format.

### F.6 Backend CSV format additions (this proposal)

This proposal's backend importer must accept the following new optional columns. All are optional for backward compatibility with existing imports that don't carry them:

| New backend CSV column | Type | Required? | Purpose |
|---|---|---|---|
| `payment_kind` | enum | optional, default `recurring` | Explicit kind; overrides §9.1 heuristics |
| `line_items` | JSON | optional | Decomposed first-payment breakdown; if absent, importer falls back to deriving from `lease.security_deposit + prepaid + fees` |
| `coverage_periods` | int | optional, default `1` | Number of consecutive periods this receipt covers |
| `bundle_id` | text | optional | Audit-trail grouping for multi-lease receipts |

The §9.1 kind-detection heuristics in this proposal become **the fallback** when these columns are absent — for legacy data already imported and for any non-KCRA tenant who hasn't retrofitted yet.

### F.7 Tenant-level configuration recommendation for KCRA (gap #3)

Default `grace_days = 4` is wrong for KCRA — the median renter pays 8 days late and the p95 pays 28 days late. With default 4, three quarters of all payments would render as "Overdue" the moment they arrive, which is operator-misleading.

Two non-exclusive remediations:

1. **Per-tenant `grace_days` default override:** KCRA's tenant defaults set `grace_days = 14` (their actual operating tolerance). Other tenants keep the platform default of 4 unless they configure otherwise.
2. **`overdue_threshold_days` setting on the lease** (NEW — not in this proposal, recommended follow-up): separates the technical `late_after` state from the operator-facing "Overdue" label. UI shows "Overdue" only when `today > late_after + overdue_threshold_days`. Default 0 (existing behaviour); KCRA sets 21.

Both are configuration changes, not code changes. The proposal's data model already supports option 1 today; option 2 is a future enhancement worth flagging.

### F.8 What landed in the proposal as a result of this calibration

- **§9.1** kind-detection algorithm references this appendix as the source-data-marker primary path; heuristic decision tree becomes the fallback
- **§9.7** import summary report gains a new counter `source_marker_missing` — counts rows that fell through to heuristics because the recommended `type_paiement` column was absent. Operator gets visibility on the cost of not retrofitting.
- **§7.5** CSV import section adds the four new optional backend columns (`payment_kind`, `line_items`, `coverage_periods`, `bundle_id`)
- **Future enhancements flagged (not in scope):** `overdue_threshold_days` per-lease setting, `payment_profile.security_deposit_months` integer field mirroring `prepaid_rent_months`

