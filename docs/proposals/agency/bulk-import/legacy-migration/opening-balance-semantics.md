# Opening Balance — Semantics, Current Behaviour, Migration Approaches

**Date:** 2026-05-17
**Status:** Resolved — see §0 (2026-10). A dedicated `renter_opening_balances` import now seeds pre-window balances.
**Scope:** How pre-window balances are migrated and how they interact with the renter-payments import and the financial ledger.

## Revision History

| Date       | Change                                                                 |
|------------|------------------------------------------------------------------------|
| 2026-10-10 | **Resolved — dedicated `renter_opening_balances` import shipped** (§0). Pre-window net balance per renter-unit: positive → opening-balance arrears invoice; negative → on-ledger renter credit; 0 → skip. Run after invoices, before payments. |
| 2026-05-17 | Initial document — captures discovery during Butler/KCRA go-live work. |

---

## 0. Resolution (2026-10) — the `renter_opening_balances` import

The migration shape is now explicit and does **not** rely on folding balances into the payment file.

**Source:** a pre-window snapshot, one row per **(renter, unit)**, with a signed net balance (KCRA: `02-Balance_Locataires_Dec2025.csv`, column `montant_reste`). Dated at a fixed opening cutoff (e.g. `2025-12-31`), just before the import window.

**Routing by sign** (dedicated `EntityTypeRenterOpeningBalances` / `RenterOpeningBalanceImportProcessor`):

| `balance` | meaning | seeded as |
|---|---|---|
| `> 0` | renter owes | **opening-balance arrears invoice** (`billing_role=opening_balance`, synthesized `SOLDE-<date>-<renter>-<unit>` id, idempotent upsert). The statement issuer treats these as the carried-arrears seed, so they surface on the arrears line. |
| `< 0` | agency owes renter | **standing renter credit** of `|balance|`, seeded **on the trust ledger** (`agency cash + agency renter_credit` via `PostAgencyCashIn`, un-flag-gated so a migration runs regardless of the invoice-first flag) + the per-client `renter_credit_entries` detail. Idempotent by a deterministic source id. |
| `== 0` | settled | skipped |

**Why on-ledger (not just a side-table credit):** the renter-credit lifecycle consumes `renter_credit −A` on-ledger at the next invoice issue/settlement; if the opening credit weren't posted `+A` on-ledger, consumption would drive the bucket negative. See `docs/proposals/agency/ledger/renter-credit-lifecycle.md`.

**No double-count:** the pre-window snapshot's payments are all ≤ the cutoff, so `montant_reste` doesn't overlap the in-window payment file. In-window overpayments are handled separately by the renter-credit lifecycle (Phase 2).

**Import order (hard rules):** bundle imports first; then invoices; then **`renter_opening_balances`** (credits must be on-ledger before anything reads the balance; arrears before statements); then `renter_payments`.

**Generic core:** the processor is a thin strategy over a party-agnostic `OpeningBalanceImportProcessor` (`PartyOpeningBalanceStrategy`: resolve party → route by sign → `SeedObligation`/`SeedCredit`), so owner (and expense) opening balances become parallel strategies — owners invert the sign meaning (a balance is the agency's payable).

The sections below are retained as the original discovery/rationale.

---

## 1. Scenario That Triggered This Document

Agency has legacy data spanning **2017-01-01 → 2025-12-31** and wants to go live on **MAAGI on 2026-01-01**.

Proposed migration plan (the question that started this):

1. Compute a remaining balance per renter for the legacy period (2017–2025) and load it via the `opening_balance` column.
2. Also import the entire payment history (2017–2026) via the renter-payments CSV.

This document explains why that combination is **incorrect today**, what the opening-balance feature actually does in the current code, and which migration shape we should adopt.

---

## 2. What `opening_balance` Does Today (Code Walkthrough)

### 2.1 Where it is created

`internal/modules/import/infrastructure/processors/renter_payment_import_processor.go:665-715`

When the processor sees the **first row for a given lease** within an import job and that row carries a positive `opening_balance`:

```text
opening_balance = 720000  (XOF)
  ↓
NewRentPayment(lease.ID, total=720000, due_date, tenant, user)
  ↓
  PaymentType   = "opening_balance"
  TotalAmount   = 720000
  AmountPaid    = 0
  Status        = "overdue"
  Source        = "import"
  LedgerStatus  = "pending"
  PaymentNotes  = "Solde reporté du système précédent / Opening balance from legacy system"
  ImportJobID   = <current job>
```

Deduplication is via `paymentRepo.FindOpeningBalanceByLease(lease.ID, tenantID)` — only one opening_balance row per lease per tenant.

### 2.2 What happens during ledger posting

`internal/modules/import/application/services/ledger_posting_service.go:84-95`

The auto-trigger and the manual `PostToLedger` endpoint both filter payments before posting:

```go
if payment.Status != PaymentStatusPaid && payment.Status != PaymentStatusPartial {
    result.Skipped++
    continue
}
```

Opening balances have `Status = "overdue"`. They are **silently skipped**. No double-entry transaction is written, no ledger entry lands on the renter account, and `renter_account.balance` is unchanged.

### 2.3 Where it is read elsewhere

`grep -rn "opening_balance\|PaymentTypeOpeningBalance"` shows only three call sites outside the processor:

| Location | Use |
|----------|-----|
| `rental/infrastructure/repositories/rent_payment_repository.go:364` | `FindOpeningBalanceByLease` — dedup lookup used by the processor itself. |
| `rental/infrastructure/repositories/renter_portal_repository.go:155` | Surfaces `payment_type` as a display tag in the renter portal payment list. |
| `rental/domain/rent_payment.go:20` | Enum definition. |

**The opening balance is nowhere summed into a financial total.** It is not consulted by `renter_account.balance`, the ledger, the owner P&L, the financial-dashboard counters, or any reconciliation report.

### 2.4 Net effect today

The `opening_balance` column behaves like an **annotation**: it creates a row that says "the legacy system says this renter owed 720,000 XOF on day one", visible in the renter's payment list, but the renter's actual MAAGI balance reads as zero.

This is the half-built state of the feature.

---

## 3. Why the "Both" Approach Double-Counts

If the migration plan ships:
- An opening balance per renter representing pre-2026 net position, AND
- The full 2017-2026 payment history,

then the pre-2026 economic activity is represented twice:

1. **Once explicitly**, in every paid/partial 2017-2025 row that posts to the ledger via the auto-trigger and increases the renter's account balance.
2. **Once implicitly**, in the opening_balance row.

Today the second source has no ledger effect, so the double-count is latent. But:
- Any future fix that wires `opening_balance` into the ledger immediately turns this latent double-count into a real one.
- Even in today's state, the payment list shows a confusing duplicate: 9 years of paid receipts AND a phantom "overdue" balance from before 2017.

The opening balance is **a substitute for** legacy detail, not a supplement to it.

---

## 4. The Three Migration Shapes

### Approach A — Opening Balance Only (recommended for go-live)

| What | How |
|------|-----|
| **CSV contents** | One `opening_balance` row per renter (carries the net pre-2026 position) + 2026 transactions onward. |
| **Pre-2026 detail** | Not imported. Lives only in the legacy system / archive. |
| **Ledger starts** | 2026-01-01 with a single opening debit per renter equal to the carry-forward. |

**Pros**
- Small, fast import. Reports start clean at go-live.
- Easy to reconcile: one number per renter against the legacy trial balance.
- No requirement for legacy data to match MAAGI's invoice/charge granularity.

**Cons**
- **Requires a code fix** (see §5). Today the opening_balance never posts to the ledger, so the renter's MAAGI balance reads zero on day one regardless of what they actually owed.
- No drill-down into pre-2026 transactions inside MAAGI. Historical audits must consult the legacy system.

### Approach B — Full History, No Opening Balance

| What | How |
|------|-----|
| **CSV contents** | Every charge + every payment from 2017 onward. No `opening_balance` column used. |
| **Pre-2026 detail** | Fully imported as individual rows. |
| **Ledger starts** | At the earliest imported transaction (2017). |

**Pros**
- Works with today's code.
- Full audit trail inside MAAGI.

**Cons**
- 9 years of CSV data must be clean and complete (both charges and payments).
- Reports default to the full period unless filtered.
- Larger ledger; potentially slower aggregations for high-volume tenants.
- If legacy charges are missing, every renter looks like they're in advance.

### Approach C — Both (the proposed plan)

Don't ship this. Either harmless-but-wasteful today (opening_balance ignored) or actively wrong tomorrow (double-counted once the posting fix lands).

---

## 5. Code Change Required to Make Approach A Work

In `LedgerPostingService.PostToLedger`, add a branch that treats `PaymentType == "opening_balance"` as a special case:

- Post a **one-shot debit** to the renter account equal to `TotalAmount`, dated at `DueDate` (typically 2026-01-01).
- Use a dedicated `LedgerEntryType` such as `opening_balance` (new) or reuse `charge` with a tag in the description.
- **Do not mirror** the entry on the owner account. Owner P&L should start fresh at go-live; pre-2026 commission and disbursement history is not MAAGI's record of truth.
- After posting, set `payment.LedgerStatus = "posted"` so re-runs of the auto-trigger don't double-post.

This is roughly 30-50 lines plus a regression test. It does **not** require changes to the CSV format or the processor.

### Reconciliation reports (post-fix)

- A renter's MAAGI balance immediately after import should equal the `opening_balance` value carried in the CSV, plus/minus any 2026 activity that was also in the same import.
- The total of all opening balances should equal the agency's legacy AR trial balance as of 2025-12-31.

---

## 6. Decision Required Before Next Go-Live Import

| Question | Recommended answer | Owner |
|----------|--------------------|-------|
| Approach A, B, or C? | **A** — opening balance only + 2026 onward. | Agency + product |
| Ship the opening-balance posting fix before go-live? | **Yes** — Approach A is non-functional without it. | Backend |
| Should owner accounts receive a mirror entry for opening balances? | **No** — owner P&L starts fresh on 2026-01-01. | Finance |
| What date should opening balances be dated at? | **The MAAGI go-live date** (e.g. 2026-01-01), not the legacy cutoff. | Backend (default in code) |

---

## 7. Related Documents

- `renter-payments-import.md` — CSV column spec for the renter-payments processor.
- `migration-overview.md` — End-to-end legacy migration playbook.
- `baseline-reconciliation-reports-script.md` — Reports used to verify post-import balances.
- `../bug-fixes/*` (under `docs/proposals/bug-fixes/`) — Recent fixes to the ledger-posting auto-trigger that surfaced this discovery.
