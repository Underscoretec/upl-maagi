# Post-Import Findings — Ledger, Owner Accounts, Commission, i18n

**Date:** 2026-05-17
**Status:** Discovery / proposal — review pending
**Scope:** Issues surfaced by the first successful end-to-end import on KCRA Homes (job `9567e450-f124-4a21-9835-fcb07064dfe5`, 7541 payments posted out of 7541 requested). Captures defects, design gaps, and recommended fixes spanning the import path, the financial ledger, owner-account lifecycle, commission application, internationalisation, and the ledger UI.

## Revision History

| Date       | Change                                                                                          |
|------------|-------------------------------------------------------------------------------------------------|
| 2026-05-17 | Initial document — issues 1-7 captured after the first clean KCRA import.                       |
| 2026-05-17 | Review pass: corrected i18n recommendation to reuse `internal/shared/i18n`; added §2.1 on when scheduled payments hit the ledger (operational pipeline already does both legs — import bypasses it); corrected §7 — `AgencyAccount` already exists, what's missing is a separate cash/treasury account; added §10 on using the historical disbursement CSV for accurate per-period commission. |
| 2026-10-10 | **Resolved several of these via the renter-credit lifecycle + per-payment grain.** §7 (treasury): the single per-tenant agency account now carries sub-account **buckets** (cash / commission / deposit_liability / other / **renter_credit**), so trust cash is distinct from commission P&L — see `docs/proposals/agency/ledger/renter-credit-lifecycle.md`. Overpayments are no longer lost: they post an on-ledger `renter_credit` (cash + renter_credit) and are auto-applied at the next invoice issue/settlement. Import-data findings addressed: payments are imported **one allocation per payment** (not aggregated), the invoice total is the clean period charge (`mntloyer × periode`, not the `mntdu` running balance), and pre-window balances are seeded by the new `renter_opening_balances` import. See `renter-payments-import.md` §1.4–1.5 + `opening-balance-semantics.md` §0. |
| 2026-05-17 | Added §1.1 at-a-glance summary: ledger-activity matrices per actor (renter / owner / agency commission / agency cash) showing current vs. after-fixes behaviour, plus a timing table for when entries land. |
| 2026-05-17 | Decisions locked in (§1.2): support both Approach A and C with agency choosing per input file (opening-balance posting fix is therefore in scope); ledger entry descriptions render in the tenant's primary language; single agency cash account per tenant (per-bank-account deferred); §10 commission resolution Approach 3 + formula approved. §8 order of operations rewritten as 7-phase plan. |
| 2026-05-17 | D5 added: owners with zero historical activity stay active; "no managed properties" badge on the owner list. All open questions now resolved. |
| 2026-05-17 | Refactor: folded the standalone `scripts/legacy-migrate/transform_owner_disbursements.py` adapter into the generic `transform.py` + `Migration_Tool_Transform.gs` pipeline. The D4 balance equation is now driven by an optional `commission_derivation` block in `mapping-template.json` (per-customer config), so the KCRA owner-disbursement workflow goes through the same code path as every other import type. Standalone adapter and its test file deleted. |

---

## 1. Context

The KCRA Homes import completed cleanly:

```json
{
  "total_requested": 7541,
  "posted": 7193,
  "failed": 0,
  "skipped": 348,
  "auto_triggered": true
}
```

Reviewing the resulting renter and owner accounts surfaced **seven distinct issues** that need triage before the next full-tenant import (and before any production rollout). Each issue below includes the code reference, the observed symptom, the root cause, and a proposed fix.

This document is the input for a focused fix PR and (where larger) a follow-up design discussion.

### 1.1 At a Glance — Ledger Activity by Actor and Event

The four matrices below summarise **what hits each ledger account, when, and how the fixes proposed in this document change that**. They are the executive view of the rest of the document; each cell links to the issue (§N) that drives the change.

**Legend:** ➕ credit (increase) · ➖ debit (decrease) · ✏️ entry exists, content changes · ❌ no entry today · ✅ entry exists today and is correct · 🆕 entry doesn't exist today, proposed.

#### Renter Account

| Event | Current behaviour | After fixes |
|-------|-------------------|-------------|
| **Renter onboarded** (lease starts) | Account opened, status `current`, balance 0. ✅ | Unchanged. ✅ |
| **Rent charged** — operational, via cron-driven invoice generation | ➖ debit posted by `InvoiceService.maybeAutoPostCharge` → `PostChargeToRenter`. ✅ | Unchanged. ✅ |
| **Rent charged** — historical import | ❌ **No entry.** This is the root cause of every renter showing a negative balance. (§2) | ➖ debit posted alongside payment, derived from CSV `total_amount`. (§2 Option A) |
| **Rent paid** — operational | ➕ credit (negative amount on payment leg) via `PostRentPaymentDoubleEntry`. ✅ | Unchanged. ✅ |
| **Rent paid** — historical import | ➕ credit via same code path. ✅ (works in isolation; only wrong because no matching debit) | Unchanged structurally; net balance is finally meaningful because §2 fix lands the matching debit. |
| **Opening balance at go-live** (legacy migration only) | ❌ No ledger effect — opening-balance row is a stub with status `overdue`, never posted. (`opening-balance-semantics.md`) | ➖ one-shot debit dated at go-live representing pre-MAAGI net position (Approach C in `opening-balance-semantics.md`). 🆕 |
| **Late fee** | ➖ debit if invoiced. ✅ | Unchanged. ✅ |
| **Deposit refund / settlement** | Routed through `RenterAccount.Settle*` flow. ✅ | Unchanged. ✅ |
| **Status transitions** (`current ↔ in_arrears`) | Automatic via `CheckArrearsStatus()` on every charge/payment posting. ✅ | Unchanged mechanism; *result* becomes meaningful once charges are posted (§2). |

#### Owner Account

| Event | Current behaviour | After fixes |
|-------|-------------------|-------------|
| **Engagement onboarded** | Account opened, status `active`, balance 0. ✅ | Account opened, status reflects engagement state at snapshot (`active` if engagement active, `closed`/`suspended` otherwise). (§4 part 1) |
| **Engagement terminated** | ❌ No ledger or status change — domain not wired. (§4) | Status transitions via event handler: balance 0 → `closed`, > 0 → `pending_payout`, < 0 → `overpaid`. (§4 part 2) |
| **Rent collected on owner's behalf** — operational | ➕ credit for `payment − commission` via `PostRentPaymentDoubleEntry`. Commission rate read from `OwnerAccount.CommissionRate`. ✅ | Unchanged. ✅ |
| **Rent collected on owner's behalf** — historical import | ✏️ credit posted, but at **0% commission** (hardcoded in `LedgerPostingService:130`). So owner is over-credited. (§5) | ✏️ credit at correct rate. **Approach 3 (§10):** use the disbursement CSV's implied per-statement rate where available; fall back to `OwnerAccount.CommissionRate` outside the CSV window. |
| **Owner-bearer expense paid** | ➖ debit recorded via expense flow. ✅ | Unchanged on owner-side. ✅ (note: cash-side leg covered below) |
| **Owner disbursement / payout** — operational | ➖ debit via `OwnerAccountService.PostPayout`. Status: `pending_payout` → `active` (or → `overpaid` if balance negative). ✅ on owner side. | Unchanged on owner side. ✅ Cash-side leg added (see Agency Cash table). (§7.1) |
| **Owner disbursement / payout** — historical | ❌ Not imported today. | 🆕 Imported from `Paiement_Proprietaire_*.csv` via new `OwnerDisbursementImportProcessor`. Each row → owner ➖ debit. (§10) |
| **Description language** | `"Historical rent payment (imported, …) (net of 0.0% commission)"` — English only. (§3) | ✏️ Localised via `i18n.T()` using owner's `preferred_language`. (§3) |

#### Agency Commission Account (existing `AgencyAccount`, kind `commission_revenue`)

| Event | Current behaviour | After fixes |
|-------|-------------------|-------------|
| **Account exists** | Yes — `internal/modules/financial/domain/agency_account.go`. ✅ | After §7.1: gains an explicit `kind = 'commission_revenue'` field; existing row keeps this default. ✏️ |
| **Rent paid** — operational | ➕ credit for `payment × commission_rate / 100` via `PostRentPaymentDoubleEntry` (`ledger_service.go:411`). ✅ | Unchanged. ✅ |
| **Rent paid** — historical import | ➕ credit for `payment × 0% = 0` → effectively no entry. (§5) | ➕ credit for correct commission per Approach 3 (§10). Historical commission revenue is finally captured. ✏️ |
| **Owner-bearer expense passed through** | No entry on commission account (correctly — commission is on rent, not expenses). ✅ | Unchanged. ✅ |
| **Description language** | English (`"Commission on rent payment (5.0%)"`). (§3) | Localised. ✏️ |

#### Agency Cash Account (proposed new `AgencyAccount` kind = `cash`)

| Event | Current behaviour | After fixes |
|-------|-------------------|-------------|
| **Account exists** | ❌ No. There is no representation of agency treasury. (§7.1) | 🆕 New `AgencyAccount` row per tenant with `kind = 'cash'` (or `bank` for per-bank-account granularity). |
| **Rent payment received** (any source) | ❌ No cash-side leg. The agency's books don't show money coming in. | **Deferred** — not in immediate fix scope. Once added: ➕ credit for the full payment amount. Would complete the treasury picture. |
| **Owner disbursement / payout** | ❌ No cash-side leg. (§7.1) | 🆕 ➖ debit equal to the disbursement amount, same `TransactionID` as the owner debit. The pair makes the payout a true double-entry. (§7.1) |
| **Owner-bearer expense paid in cash** | ❌ No cash-side leg. | **Deferred** — once added: ➖ debit when expense is settled. |
| **Agency operational expense** | ❌ No cash-side leg. | **Deferred.** |
| **Opening cash balance at go-live** | n/a (account doesn't exist) | 🆕 Opening credit equal to the tenant's go-live bank balance, set during onboarding. |

#### Timing — when do entries actually land?

| Trigger | Frequency | What it writes |
|---------|-----------|----------------|
| **Live invoice generation cron** (`0 0 6 * * *`) | Daily 6 AM | Charge on every renter whose schedule says "rent is due today." Drives the §2.1 steady-state pipeline. |
| **Live payment recorded** (UI / API) | On each payment | Renter credit + owner credit + agency commission credit (double-entry via `PostRentPaymentDoubleEntry`). |
| **Live owner payout** (UI / API) | On each disbursement | Owner debit (+ agency cash debit after §7.1). |
| **Live owner-bearer expense paid** | On each settlement | Owner debit (+ agency cash debit when fix lands). |
| **Import job — end-of-job auto-trigger** | Once per import | Posts all `pending` payments in the job to the ledger. After §2 fix: posts matching charges too. After §10 fix: posts owner disbursements derived from the historical CSV. |
| **Engagement terminated** | On termination | Owner-account status transition (no ledger entry per se — balance is unchanged; only status flips). New behaviour after §4 part 2. |

### 1.2 Decisions Approved

The following product/architecture decisions are **locked in** as of 2026-05-17 and drive the implementation phases in §8.

| # | Decision area | Resolution | Implication |
|---|--------------|------------|-------------|
| **D1** | **Migration approach (§2)** | **Support both Approach A (full history with matching charges) and Approach C (opening balance only).** Agency chooses based on the input file they provide. | Both the matching-charge fix (§2 Option A) *and* the opening-balance posting fix (per `opening-balance-semantics.md`) are in scope. Import processor must detect which shape the CSV represents and dispatch accordingly. |
| **D2** | **i18n locale for ledger entry descriptions (§3)** | **Use the tenant's primary language.** Not renter/owner/user — the *agency's* configured default. | `LedgerService` and `LedgerPostingService` resolve `lang` from `Tenant.PreferredLanguage` (or equivalent agency-level setting) at posting time. Simpler than per-counterparty lookup; single locale per agency. |
| **D3** | **Agency cash-account granularity (§7.1)** | **Single cash account per tenant.** Per-bank-account granularity is deferred. | `AgencyAccount.kind = 'cash'` — exactly one row per tenant. Where the money actually went (XOF bank, USD escrow, mobile-money) is a follow-up modelled later as either sub-accounts or a `bank_reference` field on the cash entries. |
| **D4** | **Commission resolution for historical import (§10)** | **Approach 3 approved: per-statement implied commission from disbursement CSV + fallback to `OwnerAccount.CommissionRate` outside the CSV window.** Implied-commission formula approved as written. | Build the disbursement-CSV adapter and commission-lookup table. `LedgerPostingService` consults the lookup when posting historical renter payments. Coverage report logged per import job. |
| **D5** | **Inactive owners (§4)** | **Keep active.** No auto-close for owners with zero historical activity. Surface a "no managed properties" badge on the owner list. | In the §4 PR (phase P2), badge logic combines property count + active-engagement count + ledger-entry count. Status remains `active` unless the engagement-termination handler (P4) flips it later. |

#### All open questions resolved

- **D5 (§4 Issue 3) — owners with zero historical activity:** **Keep active.** No auto-close. Surface a "no managed properties" badge on the owner list so operators can tell at a glance. Implemented in the §4 PR (phase P2).

---

## 2. Issue 1 — Renter Balances Are Negative; Every Renter Is "Current"

### Observation

Renter `El Saabi Ali`: balance **−4 410 000 F CFA**, status **À jour** ("Current"). Ledger shows 38 entries, all of them payment credits, no charge debits. Same shape across every active renter.

### Sign convention (correct)

`internal/modules/financial/domain/renter_account.go:270-284` `CheckArrearsStatus()`:

- Positive balance → renter owes agency → `in_arrears`.
- Non-positive balance → square or in credit → `current`.

So a negative balance with `current` status is internally consistent — the ledger believes the agency owes the renter money.

### Root cause

The import processes the rent-payment CSV row-by-row and posts **only the payment leg** of each historical transaction. The corresponding **charge leg** (the rent due in the first place) is never generated. Every paid receipt looks like a renter over-payment.

Code path: `LedgerPostingService.PostToLedger` (`internal/modules/import/application/services/ledger_posting_service.go`) loops over `rent_payment` rows and calls `LedgerService.PostRentPaymentDoubleEntry`. That method posts a payment-side credit on the renter account but is not paired with a `PostCharge` debit for the same period.

### Proposed fixes (pick one)

| Option | Description | Trade-off |
|--------|-------------|-----------|
| **A. Post a matching charge per imported payment** | For each row, also post a debit on the renter for `total_amount` (the rent due for that period), then post the payment as credit. Net balance reflects unpaid arrears. | Simplest. Works with the full 2017-2026 import shape. Charges and payments are 1:1 — if a row has partial payment, the unpaid remainder is the arrears. |
| **B. Generate charges from the lease schedule** | At go-live, generate the recurring charges from each lease's payment schedule. Import payments separately and reconcile. | Cleaner long-term. Requires the schedule generator to backfill historical periods. |
| **C. Opening balance only** | Don't import pre-2026 detail. Post a single opening debit per renter on 2026-01-01 (see `opening-balance-semantics.md`). | Smallest dataset, fastest go-live. Loses pre-2026 audit trail inside MAAGI. |

**Resolved (D1):** Both **A** (full history with matching charges) and **C** (opening balance only) are supported. The agency chooses per import by what they put in the CSV. Implementation requirements:

- Approach A path: for every payment row, post a matching renter-side charge debit (derived from `total_amount`) alongside the existing payment credit. Owner/agency legs unchanged.
- Approach C path: requires the opening-balance fix described in `opening-balance-semantics.md` — opening-balance rows must post a real one-shot debit on the renter account (and not a mirror on the owner; owner P&L starts fresh at go-live).
- Detection: the processor decides at row-by-row level. A row with `opening_balance > 0` and either no other payment activity for the lease, or coexisting with later 2026+ payments, is treated as Approach C input. A row that's a normal payment with `total_amount` populated for a historical period is treated as Approach A input.
- The two can mix in the same CSV for the same tenant — some leases use opening balance only, others have full history. Per-row logic handles both transparently.

### 2.1 Operational pipeline already does both legs — only the import is broken

Worth being precise about which code path is wrong, so we don't over-fix:

| Phase | Trigger | Charge leg | Payment leg | Status |
|-------|---------|------------|-------------|:------:|
| **Steady state — invoice generation** | `FinancialScheduler` cron `0 0 6 * * *` (daily 6 AM) calls `RecurringInvoiceGenerationService.GenerateInvoiceFromSchedule` (`internal/modules/financial/application/services/recurring_invoice_generation_service.go:71`). Each invoice → `InvoiceCreatedEvent`. | `InvoiceService.maybeAutoPostCharge` calls `LedgerService.PostChargeToRenter` (`invoice_service.go:1019`). Renter is debited for rent due. | When the renter pays, `PaymentService` calls `LedgerService.PostRentPaymentDoubleEntry` (`payment_service.go:747`). Credits renter, credits owner net of commission, credits agency commission. | ✅ Correct double-entry. |
| **Historical import** | `LedgerPostingService.PostToLedger` (auto-triggered at end of import job). | **Missing.** No charge is posted for the corresponding period. | Posts the renter credit + owner credit only. | ❌ One-sided. |

So the steady-state event-driven pipeline is correct. The fix in §2 Option A is to make the import emit a matching charge alongside each payment so historical data looks the same shape as operational data going forward. We do **not** need to redesign the live pipeline.

---

## 3. Issue 2 & 4 — Ledger Entry Descriptions Hardcoded in English

### Observation

Every imported ledger entry shows English strings in the French UI:

- Renter side: `Historical rent payment (imported, job 9567e450-…)`
- Owner side: `Historical rent payment (imported, job …) (net of 0.0% commission)`
- Commission line: `Commission on rent payment (5.0%)`
- Owner payout: `Owner payout`

### Code references

| File | Line | String |
|------|------|--------|
| `internal/modules/import/application/services/ledger_posting_service.go` | 143 | `"Historical rent payment (imported, job %s)"` |
| `internal/modules/financial/application/services/ledger_service.go` | 369 | `"%s (net of %.1f%% commission)"` |
| `internal/modules/financial/application/services/ledger_service.go` | 411 | `"Commission on rent payment (%.1f%%)"` |
| `internal/modules/financial/application/services/owner_account_service.go` | 404 | `"Owner payout"` |

These are written into the `Description` column of `ledger_entries` at posting time and bypass the frontend's `vue-i18n` layer entirely.

### Existing backend i18n framework — reuse it

The codebase already has a backend i18n package: `internal/shared/i18n/i18n.go` (wraps `go-i18n` with embedded TOML message files under `internal/shared/i18n/messages/{en,fr}.toml`). API:

```go
msg := i18n.T(lang, "RentLineItemDescription", map[string]interface{}{"Month": "Avr 2026"})
```

Established callers: `rental/.../document_service.go`, `rental/.../reminder_service.go`, `rental/.../invoice_preview_service.go`. So **localising at write time is the existing convention** — invoices, lease documents, and email reminders all do it this way using the tenant/user's `preferred_language`.

### Revised recommendation

| Option | Description | Recommendation |
|--------|-------------|----------------|
| **Translate at write time using `shared/i18n`** | Add 4 new keys to `messages/{en,fr}.toml` (e.g. `LedgerHistoricalRentPayment`, `LedgerNetOfCommission`, `LedgerCommissionOnRent`, `LedgerOwnerPayout`). Replace the hardcoded `fmt.Sprintf` calls with `i18n.T(lang, ...)`. Resolve `lang` from the user/tenant preferred language at the call site. | **Preferred.** Consistent with how invoices/reminders work today. Smallest diff. No schema change. |
| **Translate at display time (key + metadata)** | Add `description_key` + `description_metadata JSONB` columns; let the frontend `vue-i18n` render. | Defer. More powerful (locale switch retranslates historical entries) but inconsistent with the rest of the codebase. Revisit if/when invoices/reminders also migrate to display-time translation. |

**Resolved (D2):** Use the **tenant's primary language** (the agency's configured default). Resolve `lang` from `Tenant.PreferredLanguage` at the posting call site — applies uniformly to renter-side and owner-side entries.

---

## 4. Issue 3 — All 113 Owner Accounts Show "Actif" Including Owners No Longer Under Management

### Observation

The Comptes propriétaires tab lists 113 owners, every one tagged `Actif`. Some of those owners no longer have an active management mandate.

### Root cause

`OwnerAccount.Status` defaults to `"active"` (`internal/modules/financial/domain/owner_account.go:25`). The lifecycle:

```
active → pending_payout → payout_processing → overpaid | suspended | closed
```

…is driven entirely by **payout activity**, not by **engagement (mandate) state**. The OwnerAccount domain and the Engagement domain are not wired together. Nothing in the import or in the engagement-termination flow transitions an owner account to `suspended` or `closed`.

### Proposed fix

Two-part:

1. **At import time.** When creating the OwnerAccount for an owner, check the owner's engagement state at the import snapshot date. If no active engagement, create the account with `status = closed` (zero balance) or `suspended` (non-zero balance pending wind-down).
2. **Continuous reconciliation.** On `engagement.terminated` domain event, an OwnerAccount event handler transitions the account:
   - balance == 0 → `closed`
   - balance > 0 → `pending_payout` (agency still owes the owner)
   - balance < 0 → `overpaid` (review required)

Part 2 is the durable answer; Part 1 ensures the initial dataset is correct on day one.

### Resolved (D5)

Owners with zero historical activity (no leases ever imported) are **kept active**. No auto-close. The owner list surfaces a "no managed properties" badge so operators can tell at a glance which active owners have no current portfolio. Badge logic: count of properties + count of active engagements + count of historical ledger entries, all zero → badge.

---

## 5. Issue 5 — Commission Rate Not Applied During Import

### Observation

Owner ledger entries say `(net of 0.0% commission)` despite the owner card showing `Taux de commission 5%`. No commission ledger lines exist on the agency account either.

### Root cause

`internal/modules/import/application/services/ledger_posting_service.go:130`:

```go
commissionRate := float64(0)
```

Hardcoded zero, never reads the owner's configured rate. Downstream:

`internal/modules/financial/application/services/ledger_service.go:306-315`:

```go
commissionAmount = paymentAmount × commissionRate / 100
ownerCredit      = paymentAmount − commissionAmount   // → owner account
agencyShare      = commissionAmount                   // → agency account (separate entry)
```

With `commissionRate=0`: owner gets the full payment, agency gets nothing recorded.

### Proposed fix

One-line change in the import posting loop, using the owner account we already fetched for the double-entry:

```go
commissionRate := ownerAccountResp.Account.CommissionRate
```

### Caveats

- **Historical rate drift.** If the agency's commission rate has changed since 2017, the import will retroactively apply today's rate, which will misstate the agency's historical share. Worth flagging to the agency before re-importing 9-year history. If historical accuracy matters, we'd need either (a) a per-row `commission_rate_override` CSV column or (b) a historical rate ledger per owner-engagement.
- **Currency rounding.** Commission is computed as `int64(amount × rate / 100)`. For XOF (exponent 0) this is exact, but for currencies with cents the integer truncation needs review.

---

## 6. Issue 6 — Ledger UI Lacks Filtering / Slice-and-Dice

### Observation

The "Grand livre des comptes" view shows the full ledger as a flat list. No way to filter by year, property, source, entry type, or counterparty.

### Backend support — already there

`ledger_entries` rows are partitioned on every dimension worth filtering on:

- `occurred_at` — date range / year
- `property_id`, `engagement_id`, `lease_id` — scope
- `payment_type` (renter side) / `reference_type` (ledger entry)
- `payment_method`
- `source` (`import`, `manual`, `system`)
- `account_type` / counterparty

The repo's `ListEntries` method just needs filter parameters added.

### Proposed fix

Add filters to the ledger list endpoint and the corresponding UI:

| Filter | Priority | Notes |
|--------|----------|-------|
| Date range (with year quick-select) | **P0** | Most-requested by the agency. |
| Property | **P0** | Critical for owner statements. |
| Entry type | P1 | rent_payment / commission / payout / opening_balance / adjustment |
| Source | P1 | Distinguishes imported rows from operational ones. |
| Counterparty | P2 | Renter vs owner vs agency-cash. |

Rough effort: 1 day backend + frontend + tests. Self-contained.

---

## 7. Issue 7 — Owner Disbursement Is Not a Full Double-Entry

### Observation

`OwnerAccountService.PostPayout` (`internal/modules/financial/application/services/owner_account_service.go:372-435`) creates a single ledger entry on the owner account when a payout is recorded:

| Field | Value |
|-------|-------|
| `EntryType` | `payment` |
| `ReferenceType` | `payout` |
| `Description` | `"Owner payout"` |
| `Amount` | negative (reduces what agency owes owner) |
| `TransactionID` | fresh ID |

It also updates the owner's status: `pending_payout` / `payout_processing` → `active` if balance hits zero, or `overpaid` if it goes negative.

### Two gaps

#### 7.1 No offsetting agency-cash leg

Currently the payout debits the owner account but does not credit anything representing cash leaving the agency. The agency's books do not reflect outgoing cash, so:

- Bank reconciliation against MAAGI ledger is impossible.
- An "agency cash" balance can't be computed.
- A treasurer can't trace where money went.

**Existing state.** `AgencyAccount` already exists (`internal/modules/financial/domain/agency_account.go`, status `active/suspended/closed`). `PostRentPaymentDoubleEntry` already credits it with the **commission revenue** line at posting time (`ledger_service.go:411`). So we have one agency account that represents *commission earnings*, but **nothing represents the agency's cash position** (bank balance, cash-on-hand, etc.).

**Proposed fix — two options:**

| Option | Description | Trade-off |
|--------|-------------|-----------|
| **A. Sub-type the existing `AgencyAccount`** | Add an `AccountKind` field (`commission_revenue` \| `cash` \| `bank`) and let tenants have multiple agency accounts. Payout credits the cash/bank account. | Reuses domain, minimal new code. Small schema migration. |
| **B. Introduce a separate `AgencyCashAccount` aggregate** | New domain type alongside `AgencyAccount`. | Cleaner separation but more code; risks confusion (two "agency" aggregates). |

**Recommendation: Option A.** Keep one aggregate, segregate by kind. Default `agency_accounts.kind = 'commission_revenue'` for the existing row (no behaviour change); add a new `kind = 'cash'` row per tenant. The payout becomes:

- Debit (negative) on `OwnerAccount` — what's there today.
- Credit (negative cash-out) on the tenant's `cash` `AgencyAccount` — new leg.

Same `TransactionID` links both legs. Existing entries are not migrated; the new cash account starts with the tenant's go-live opening balance.

**Resolved (D3):** Single `cash` account per tenant. Per-bank-account granularity is deferred — it can be modelled later as either sub-accounts under the cash account or a `bank_reference` field on cash-side ledger entries. Where the money actually went (XOF main, USD escrow, mobile-money, etc.) is not represented in the ledger at this phase; bank reconciliation against external statements remains a downstream concern.

#### 7.2 No payment-wave reporting

Payouts can be tagged with a `statement_id` (the model supports it) but no UI surfaces "payment wave N covered owners X, Y, Z — total disbursed M". Most agencies disburse in monthly batches; the report is a hard requirement for the finance team.

**Proposed fix.** Add a `payment_wave` (or `disbursement_statement`) read model + UI. Out of scope for the immediate fix PR; tracked separately.

### Aside: renter-side equivalent

The screenshot of `El Saabi Ali` shows a "Initier le règlement" (Initiate settlement) button. That goes through the **renter** settlement flow (`RenterAccount.Settle*`), which is structurally distinct from owner payout — it's about returning deposits / refunding over-payments to renters, not paying owners. Different domain, different lifecycle, not affected by this issue.

---

## 8. Order of Operations — 7-Phase Plan

This section reflects the decisions in §1.2. Each phase is a self-contained PR (or PR pair) with its own regression suite. Phases P1 and P2 are **blocking the next full-tenant production import**; P3-P7 are sequenced for dependency and capacity reasons, not correctness.

### Phase summary

| Phase | Bundle | Drives issues | Effort | Blocking next prod import? | Depends on |
|:----:|--------|---------------|:------:|:--:|------------|
| **P1** | Commission rate read from owner account **+** matching renter-charge per imported payment | §5, §2 (Approach A) | ~1 day | **Yes** | — |
| **P2** | Owner-account status reflects engagement state at import time **+** opening-balance posting fix | §4 part 1, §2 (Approach C / D1) | ~1 day | **Yes** | — |
| **P3** | i18n: 4 new TOML keys + replace `fmt.Sprintf` with `i18n.T()` using tenant primary language (D2) | §3 | ~½ day | No (cosmetic) | — |
| **P4** | Engagement-termination event handler → owner-account status transition | §4 part 2 | ~½ day | No | — |
| **P5** | `AgencyAccount.kind` field + single `cash` row per tenant + payout cash-side leg (D3) | §7.1 | ~2 days | No | — |
| **P6** | Disbursement CSV adapter + `OwnerDisbursementImportProcessor` + per-statement commission lookup (D4) | §10, refines §5 | ~2-3 days | No | P5 (needs cash account to credit) |
| **P7** | Ledger UI filters | §6 | ~1 day | No | parallelisable with P3-P6 |

**Total estimate:** ~8-9 dev-days end-to-end; ~2 days for blocking phases (P1+P2).

### Phase detail

#### P1 — Posting correctness (BLOCKING)

Single PR touching `internal/modules/import/application/services/ledger_posting_service.go`:

- Read `commissionRate := ownerAccountResp.Account.CommissionRate` instead of hardcoded `0.0` (§5).
- For each row, post a matching `PostChargeToRenter` debit (amount = CSV `total_amount`, dated at `due_date`) before posting the existing payment credit (§2 Approach A).
- Regression tests for: zero-commission case, non-zero commission case, partial payment, payment > charge (over-payment / credit balance).

After P1: re-import KCRA, verify renter balances now reflect arrears correctly and owner accounts show correct commission split.

#### P2 — Lifecycle & opening balance (BLOCKING)

Two changes, can be one PR or split:

- At import time, look up the owner's engagement state at the import snapshot date. Create the `OwnerAccount` with `status = active | suspended | closed` accordingly (§4 part 1).
- Opening-balance fix per `opening-balance-semantics.md`: in `LedgerPostingService`, add a branch that treats `PaymentType == "opening_balance"` as a one-shot debit on the renter account (§2 Approach C / D1). Sets `LedgerStatus = "posted"` so re-runs are idempotent.

After P2: re-import a synthetic mixed-shape CSV (some leases with opening balance only, some with full history). Verify both shapes resolve to correct net balances.

#### P3 — i18n

Add to `internal/shared/i18n/messages/{en,fr}.toml`:

- `LedgerHistoricalRentPayment`
- `LedgerNetOfCommission`
- `LedgerCommissionOnRent`
- `LedgerOwnerPayout`

Replace the 4 hardcoded `fmt.Sprintf` call sites identified in §3. Resolve `lang` from `Tenant.PreferredLanguage` (D2).

Backfill: existing ledger entries keep their English text — only entries written after P3 are localised. No migration of historical rows.

#### P4 — Engagement-termination handler

New event handler in the financial module subscribing to `engagement.terminated`:

- balance == 0 → `OwnerAccount.UpdateStatus(closed)`
- balance > 0 → `OwnerAccount.UpdateStatus(pending_payout)`
- balance < 0 → `OwnerAccount.UpdateStatus(overpaid)` (review surface)

#### P5 — Agency cash account & payout double-entry

Per D3 (single cash account per tenant):

1. Migration: `ALTER TABLE financial.agency_accounts ADD COLUMN kind VARCHAR(32) NOT NULL DEFAULT 'commission_revenue'`.
2. Backfill: existing row per tenant stays as `commission_revenue`. Insert one new row per tenant with `kind = 'cash'`, balance 0, status `active`.
3. Tenant onboarding: also create the `cash` row alongside the `commission_revenue` row.
4. `OwnerAccountService.PostPayout` writes the existing owner-side debit AND a new credit on the tenant's `cash` `AgencyAccount`. Same `TransactionID`.
5. Tests: payout posts both legs; sum balances; idempotency.

Note: cash-side legs for **rent-in**, **expense-out**, and **opening cash balance** remain deferred — only payouts get the cash leg in this phase.

#### P6 — Historical disbursement import

Depends on P5 (the cash account is the destination).

1. **Adapter** (`scripts/legacy-migrate/`): `Paiement_Proprietaire_*.csv` → canonical `owner_disbursements.csv` per the existing `owner-disbursements-import.md` spec. Computes `commission_amount` from the D4 formula.
2. **Processor**: `OwnerDisbursementImportProcessor` per the existing spec. Each row → one `OwnerPayout` ledger entry pair (owner debit + agency-cash debit).
3. **Commission lookup**: per-owner-per-period table populated from these rows, consulted by `LedgerPostingService.PostToLedger` to apply per-statement commission to historical renter payments (D4 Approach 3). Outside the CSV window: fall back to `OwnerAccount.CommissionRate`.
4. **Coverage report**: per import, log how many payment rows had a statement-driven rate vs. the fallback. Threshold for warning to be tuned post-launch.

After P6: re-import KCRA payments with the disbursement CSV loaded; verify commission totals match the legacy system per year per owner.

#### P7 — Ledger UI filters

Parallel-track frontend work. API params on `ListEntries`, Vue date-range + property + entry-type filters. No backend dependency on the other phases.

### What's needed to start P1

With D1-D4 resolved, the only remaining prerequisites are:

1. **A baseline reconciliation snapshot** from the legacy system: per-renter outstanding balance, per-owner cumulative payable, per-year commission total. Frozen before P1 lands so we can assert MAAGI matches after each phase.
2. **A clean test tenant** (KCRA or a copy) for re-import between phases.
3. **Backend capacity allocation** (~2 dev-days for P1+P2, then ~1 dev for 2 weeks to complete P3-P7).
4. **Sign-off on this proposal as a whole** so we can open the P1 PR.

### Out of scope here (tracked separately)

- Cash-side legs for rent-in, owner-bearer expense settlement, agency operational expenses (extension of P5; needs separate scoping).
- Per-bank-account granularity for the cash account (deferred per D3).
- Payment-wave / disbursement statement reporting (§7.2).
- Slice-and-dice analytics beyond the basic ledger filters in P7 (dashboards, exports).

---

## 10. Using the Historical Disbursement CSV to Drive Accurate Commission

The agency provided a historical disbursement export (`Paiement_Proprietaire_<from>-<to>.csv`) covering 2017-01-01 → 2026-05-06 with 2 553 rows. This file is the **system of record for what was actually disbursed to owners** in the legacy system, and crucially carries per-statement commission data — which resolves the "historical rate drift" caveat in §5.

### Column shape (relevant subset)

| Column | Meaning |
|--------|---------|
| `idpro` | Legacy owner ID. |
| `idreleve` | Statement ID. |
| `datereleve` | Statement date. |
| `total_recouvre` | Total rent collected for the period covered by the statement. |
| `total_depense` | Total owner-bearer expenses paid in the period (utilities, repairs, etc.). |
| `solde_anciens_restant` | Carry-forward balance from prior statements (can be negative). |
| `caution` | Security deposit retained. |
| `solde_a_reverser` | Net amount payable to owner = the actual disbursement. |
| `date_paiement` | Date the disbursement was paid. |
| `montant_du_releve` | Amount of the payment statement. |
| `modepaiement` | Payment method (e.g. `VERSEMENT SUR COMPTE`). |
| `proprietaire`, `contactmandant`, `cnimandant` | Owner identity/contact + scan of ID. |

### Derivable commission per statement

The implicit commission for a statement is:

```
implied_commission = total_recouvre − total_depense − caution − solde_a_reverser + solde_anciens_restant
```

**Resolved (D4):** Formula approved as written. `solde_anciens_restant` is added (its sign carries the prior-period adjustment correctly). Edge cases where the computed `implied_commission` is negative or exceeds `total_recouvre` are logged as warnings and the row falls back to the owner's default `CommissionRate`.

This gives us the **actual commission collected per period per owner**, not a single flat rate. It can be:

- A **fixed amount** (some agencies bill flat XOF per month regardless of collection).
- A **percentage** that varies (5% standard, 7% for short-stay, discounted to 3% for long-term renewals, etc.).
- A **hybrid** (% of collection with a minimum or maximum).

### Three ways to use the file

| Approach | Description | Trade-off |
|----------|-------------|-----------|
| **1. Disbursement-driven historical commission (most accurate)** | Import the disbursement CSV as `OwnerPayout` entries (Issue 7 cash leg). For each historical payment row, look up the statement period covering it and apply the implied commission rate from that statement. | Most accurate. Reflects real history. Requires the resolver to map each payment to a statement (by owner + date range). |
| **2. Effective average rate per owner** | Compute the average effective commission rate from the disbursement CSV per owner; store it as `OwnerAccount.CommissionRate`. Apply that rate uniformly to all imported payments for that owner. | Simpler. Loses per-period accuracy but gets the right totals per owner over the import window. |
| **3. Hybrid** | Use disbursement-driven (Approach 1) where the CSV has a covering statement. For payments outside the CSV window, fall back to the owner's default rate. | Best of both. Handles edge cases (early-2017 payments before the first statement, or 2026 payments after the last statement). |

**Resolved (D4): Approach 3.** Get accuracy where we have data, fall back to the default rate where we don't. Logs a per-row warning so the agency can spot-check coverage.

### Knock-on benefits of importing the disbursement CSV

Once we import this file as a new entity type (`historical_owner_disbursements` or similar):

- **§7 owner-payout double-entry** has source data to backfill (each row → one `OwnerPayout` entry).
- **§7.2 payment-wave reporting** has a `statement_id` per row, so historical statements appear in the wave view immediately.
- **§5 commission caveat** is resolved (Approach 3 above).
- **§4 owner-account status** has a real signal: an owner with no statements after 2024-12 is probably no longer under management — auto-suspend, surface for review.

### Proposed implementation

A spec already exists at `owner-disbursements-import.md` for an `OwnerDisbursementImportProcessor`. It defines a clean column shape (`amount`, `commission_amount`, `commission_rate`, `net_amount`, `period_start`, `period_end`, …) that's friendlier than the legacy export. **Recommended path:** keep the agency's legacy `Paiement_Proprietaire_*.csv` as the source of truth, write a small **adapter step** that maps it to the canonical `owner_disbursements` CSV (compute `commission_amount` per the formula above, fill in `period_start/end` from `idreleve`/`datereleve`), and feed that into the existing processor design rather than introducing a parallel format.

Then:

1. **Adapter:** legacy `Paiement_Proprietaire_*.csv` → canonical `owner_disbursements.csv`. Lives in `scripts/legacy-migrate/` alongside the renter-payments adapter.
2. **Processor:** `OwnerDisbursementImportProcessor` per the existing spec. Each row → one `OwnerPayout` ledger entry (debit owner, credit agency cash account once §7.1 lands).
3. **Commission lookup:** a per-owner-per-period `commission_rate` table populated from these rows, consulted by `LedgerPostingService` when posting historical renter payments (Approach 3 above).
4. **Coverage report:** for the payments import, log how many rows had a statement-driven commission vs the fallback rate.

This is a separate sized effort — likely 2-3 days for the adapter + processor + lookup + tests — and depends on §7.1 landing first so we have a destination for the cash leg.

---

## 9. Related Documents

- `opening-balance-semantics.md` — Sister document on opening-balance handling and the three migration shapes (A/B/C).
- `renter-payments-import.md` — CSV column specification for the renter-payments processor.
- `owner-disbursements-import.md` — CSV column specification for the disbursement processor (referenced by §10).
- `migration-overview.md` — End-to-end legacy migration playbook.
- `baseline-reconciliation-reports-script.md` — Reports used to verify post-import balances.
- `internal/shared/i18n/i18n.go` — Backend i18n framework (referenced by §3 revised recommendation).
- `internal/modules/financial/infrastructure/scheduler/financial_scheduler.go` — Cron that drives steady-state invoice generation (referenced by §2.1).
- `docs/architecture/system-tenant-and-role-architecture.md` — Role/tenant rules referenced by status-transition logic.
