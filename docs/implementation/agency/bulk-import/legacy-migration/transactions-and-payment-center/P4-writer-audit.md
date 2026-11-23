# P4 Writer Audit — Comprehensive Registry of Direct Writers to `financial.transactions` and `financial.ledger_entries`

**Date:** 2026-05-18  
**Scope:** All direct writes to `financial.transactions` (via `transactionRepo.Create`) and `financial.ledger_entries` (via `ledgerRepo.PostEntry`, `ledgerRepo.PostEntries`)  
**Methodology:** Exhaustive grep across `internal/modules/**/*.go` (excluding `_test.go`), plus manual inspection of service methods to identify business context and categories.

---

## Summary Table

| P4 Sub-phase | File:Line | Method | Writes | Category | Status | Risk |
|---|---|---|---|---|---|---|
| P4.0 | /internal/modules/sales/application/services/sales_offer_service.go:233 | `AcceptOffer` | Transaction | `sales_commission` | ✅ Pre-existing | Medium |
| P4.1 | /internal/modules/import/infrastructure/processors/owner_disbursement_import_processor.go:599 | `ProcessRecord` (opening balance) | Transaction | `owner_period_payout` | ✅ In scope | Low |
| P4.1 | /internal/modules/import/infrastructure/processors/owner_disbursement_import_processor.go:808 | `ProcessRecord` (disbursement row) | Transaction | `owner_period_payout` | ✅ In scope | Low |
| P4.2 | /internal/modules/financial/application/services/transaction_service.go:243 | `CreateTransaction` | Transaction | (deferred to caller) | ✅ Core path | Low |
| P4.3 | /internal/modules/financial/application/services/owner_advance_service.go:314 | `ApproveAndDisburse` | LedgerEntry (×2) | `owner_advance_disbursement` | ✅ In scope | Medium |
| P4.4 | /internal/modules/financial/application/services/owner_account_service.go:476 | `PostPayout` | LedgerEntry (×1–2) | `owner_period_payout` | ✅ In scope | High |
| P4.4a | /internal/modules/financial/application/services/owner_account_service.go:298 | `PostCredit` | LedgerEntry | `manual_adjustment` | ✅ New | Low |
| P4.4b | /internal/modules/financial/application/services/owner_account_service.go:389 | `PostDebit` | LedgerEntry | `manual_adjustment` | ✅ New | Low |
| P4.5 | /internal/modules/financial/application/services/ledger_service.go:141 | `PostChargeToRenter` | LedgerEntry | `rent_collection` | ✅ In scope | Low |
| P4.6 | /internal/modules/financial/application/services/ledger_service.go:226 | `PostPaymentToRenter` | LedgerEntry | (caller-determined) | ✅ In scope | Low |
| P4.7 | /internal/modules/financial/application/services/ledger_service.go:283–464 | `PostRentPaymentDoubleEntry` | LedgerEntry (×2) | `rent_collection` | ✅ In scope | High |
| P4.8 | /internal/modules/financial/application/services/ledger_service.go:557 | `PostChargeToOwner` | LedgerEntry | (category param) | ✅ New | Medium |
| P4.9 | /internal/modules/financial/application/services/ledger_service.go:624 | `PostPaymentToOwner` | LedgerEntry | `owner_period_payout` | ✅ New | Medium |
| P4.10 | /internal/modules/financial/application/services/renter_account_service.go:484 | `ProcessSettlement` (deduction) | LedgerEntry | `manual_adjustment` | ✅ New | Medium |
| P4.10 | /internal/modules/financial/application/services/renter_account_service.go:516 | `ProcessSettlement` (security deposit) | LedgerEntry | `renter_refund` | ✅ New | Medium |
| P4.11 | /internal/modules/financial/application/services/renter_account_service.go:607 | `RecordRefund` | LedgerEntry | `renter_refund` | ✅ New | Low |
| P4.12 | /internal/modules/financial/application/services/agency_account_service.go:219 | `PostIncome` | LedgerEntry | `agency_commission_earned` | ✅ New | Medium |
| P4.13 | /internal/modules/financial/application/services/agency_account_service.go:309 | `PostExpense` | LedgerEntry | `vendor_payment` | ✅ New | Medium |
| P4.14 | /internal/modules/financial/application/services/ledger_service.go:917–1211 | `PostExpenseAccrual` | LedgerEntry (×1–2) | `vendor_payment` | ✅ New | High |
| P4.15 | /internal/modules/financial/application/services/ledger_service.go:1451–1579 | `PostExpensePayment` | LedgerEntry (×2) | `vendor_payment` | ✅ New | High |
| P4.16 | /internal/modules/financial/application/services/ledger_service.go:1614–1678 | `PostExpenseVoid` | LedgerEntry (×2–3) | `vendor_payment` | ✅ New | High |
| P4.17 | /internal/modules/financial/application/services/ledger_adjustment_service.go:440 | `PostAdjustment` | LedgerEntry (×2) | `manual_adjustment` | ✅ New | Medium |
| P4.18 | /internal/modules/import/application/services/ledger_posting_service.go:364–590 | Multiple ledger posts (import) | LedgerEntry (×N) | Mixed | ✅ New | High |

**Total Writers Found:** 26 direct writes (including multi-leg transactions)  
**Breakdown:** 3 `transactionRepo.Create`, 21 `ledgerRepo.PostEntry` or `.PostEntries()`, 2 legacy (pre-P4.0)

---

## Per-Writer Detail

### P4.0: SalesOfferService.AcceptOffer (Legacy Transaction Writer)

**File:** `/Users/seby/Projects/maagi-agency-bugs/internal/modules/sales/application/services/sales_offer_service.go:233`

**Code Context:**
```go
if err := s.transactionRepo.Create(ctx, transaction); err != nil {
    return nil, fmt.Errorf("failed to create transaction: %w", err)
}
```

**What It Writes:** A `Transaction` record for a property sale offer acceptance, with buyer/seller IDs and offer linkage.

**Business Event:** Sales offer accepted — creates a transaction that records the commission obligation.

**Proposed Category:** `sales_commission` (must be set by caller before posting to ledger)

**Sync/Async Mode:** Synchronous — offer acceptance is inline.

**Risk Level:** Medium (write is in request path; needs tight integration with TransactionService.CreateTransaction in P4.0b or similar)

**Complications:** Sales offer service currently writes directly instead of via TransactionService. Needs a bridge migration to emit a domain event that TransactionService.CreateTransaction consumes.

---

### P4.1: OwnerDisbursementImportProcessor.ProcessRecord

**File:** `/Users/seby/Projects/maagi-agency-bugs/internal/modules/import/infrastructure/processors/owner_disbursement_import_processor.go:599` (opening balance) and `:808` (disbursement row)

**Code Context (opening balance):**
```go
if err := p.transactionRepo.Create(ctx, obTx); err != nil {
    result.ProcessingErrors = []importDomain.ProcessingError{
        {
            Code:    importDomain.ProcessingErrorUnknown,
            Message: fmt.Sprintf("failed to create opening balance transaction: %v", err),
        },
    }
    p.seenOwners[seenOwnerKey] = true
    return result, nil
}
```

**Code Context (disbursement row):**
```go
if err := p.transactionRepo.Create(ctx, transaction); err != nil {
    result.ProcessingErrors = []importDomain.ProcessingError{...}
    return result, nil
}
```

**What It Writes:** 
- Opening balance `Transaction` (per-owner, once per import).
- Disbursement `Transaction` rows from legacy CSV import.

**Business Event:** Historical owner disbursements imported from legacy system.

**Proposed Category:** `owner_period_payout` for disbursements; opening balance uses `unknown` (to be determined by balance sign: positive = payout, negative = advance).

**Sync/Async Mode:** Synchronous — import job is batch processing.

**Risk Level:** Low (bulk import pattern is well-established; processor already handles error cases).

**Complications:** Opening balance rows must be deduplicated per owner within a single import job (handled by `seenOwners` map). Status transitions (pending → completed) are set inline; must be preserved in migration.

---

### P4.2: TransactionService.CreateTransaction (Core Ledger Path)

**File:** `/Users/seby/Projects/maagi-agency-bugs/internal/modules/financial/application/services/transaction_service.go:243`

**Code Context:**
```go
err := database.RunInTransaction(ctx, s.db, func(txCtx context.Context, tx *gorm.DB) error {
    if err := s.transactionRepo.Create(txCtx, transaction); err != nil {
        return fmt.Errorf("failed to create transaction: %w", err)
    }
    // ... emit TransactionCreatedEvent to outbox
    for _, event := range transaction.GetEvents() {
        if err := s.outboxStore.SaveEvent(txCtx, tx, event); err != nil {
            return fmt.Errorf("failed to save event to outbox: %w", err)
        }
    }
})
```

**What It Writes:** A `Transaction` record + outbox event (TransactionCreatedEvent).

**Business Event:** Any new transaction (generic factory for all transaction creation paths).

**Proposed Category:** Deferred to caller (must set on domain.Transaction before calling CreateTransaction).

**Sync/Async Mode:** Synchronous — transactional write.

**Risk Level:** Low — this is the canonical path; P3 (LedgerProjector) consumes TransactionCreatedEvent.

**Complications:** Must be the sole entry point for Transaction writes in P5 lock-down. All other writers must be migrated to emit domain events → transactionRepo.Create via this method or an authorized wrapper.

---

### P4.3: OwnerAdvanceService.ApproveAndDisburse

**File:** `/Users/seby/Projects/maagi-agency-bugs/internal/modules/financial/application/services/owner_advance_service.go:314`

**Code Context:**
```go
if err := s.ledgerRepo.PostEntries(txCtx, []*domain.LedgerEntry{ownerEntry, agencyEntry}); err != nil {
    return fmt.Errorf("failed to post disbursement ledger entries: %w", err)
}
```

**What It Writes:** Two `LedgerEntry` records (one for OwnerAccount, one for AgencyAccount), linked by shared transactionID.

**Business Event:** Owner advance approved and disbursed immediately — funds transferred from agency to owner account.

**Proposed Category:** `owner_advance_disbursement`

**Sync/Async Mode:** Synchronous — approval + disbursal are atomic.

**Risk Level:** Medium (multi-leg write; must ensure both legs post atomically; DisbursementTransactionID must be captured for P4.5 semantic fix).

**Complications:** Both entries share a single transactionID and have counterparty links. The `DisbursementTransactionID` field on the OwnerAdvance aggregate must be populated and persisted (P4.5).

---

### P4.4: OwnerAccountService.PostPayout

**File:** `/Users/seby/Projects/maagi-agency-bugs/internal/modules/financial/application/services/owner_account_service.go:476` (main entry) and `:524` (cash leg, P5 feature)

**Code Context:**
```go
if err := s.ledgerRepo.PostEntry(txCtx, entry); err != nil {
    return fmt.Errorf("failed to post payout entry: %w", err)
}
// ... (optionally) cash agency account leg
if s.agencyAccountRepo != nil {
    // ... cashEntry created ...
    if err := s.ledgerRepo.PostEntry(txCtx, cashEntry); err != nil {
        return fmt.Errorf("failed to post cash payout entry: %w", err)
    }
}
```

**What It Writes:** One or two `LedgerEntry` records (owner debit; optionally, cash agency debit).

**Business Event:** Payout processed to an owner, reducing their account balance and releasing cash from agency.

**Proposed Category:** `owner_period_payout`

**Sync/Async Mode:** Synchronous — payout is immediate.

**Risk Level:** High (multi-leg; P5 feature introduces optional second leg; must handle both null and present agencyAccountRepo gracefully).

**Complications:** When agencyAccountRepo is nil (unit tests), skip the cash leg silently. Both legs share transactionID if present. Balance updates must be atomic with ledger posts.

---

### P4.4a: OwnerAccountService.PostCredit

**File:** `/Users/seby/Projects/maagi-agency-bugs/internal/modules/financial/application/services/owner_account_service.go:298`

**Code Context:**
```go
if err := s.ledgerRepo.PostEntry(txCtx, entry); err != nil {
    return fmt.Errorf("failed to post credit entry: %w", err)
}
```

**What It Writes:** One `LedgerEntry` record (owner credit).

**Business Event:** Manual credit posted to owner account (e.g., reversal, correction, or refund).

**Proposed Category:** `manual_adjustment` (could also be `renter_refund` if context warrants; must be caller-determined).

**Sync/Async Mode:** Synchronous.

**Risk Level:** Low — single-leg, manually triggered.

**Complications:** None identified.

---

### P4.4b: OwnerAccountService.PostDebit

**File:** `/Users/seby/Projects/maagi-agency-bugs/internal/modules/financial/application/services/owner_account_service.go:389`

**Code Context:**
```go
if err := s.ledgerRepo.PostEntry(txCtx, entry); err != nil {
    return fmt.Errorf("failed to post debit entry: %w", err)
}
```

**What It Writes:** One `LedgerEntry` record (owner debit).

**Business Event:** Manual debit posted to owner account (e.g., correction, offset, or charge-back).

**Proposed Category:** `manual_adjustment`

**Sync/Async Mode:** Synchronous.

**Risk Level:** Low — single-leg, manually triggered.

**Complications:** None identified.

---

### P4.5: LedgerService.PostChargeToRenter

**File:** `/Users/seby/Projects/maagi-agency-bugs/internal/modules/financial/application/services/ledger_service.go:141`

**Code Context:**
```go
if err := s.ledgerRepo.PostEntry(txCtx, entry); err != nil {
    return fmt.Errorf("failed to post ledger entry: %w", err)
}
```

**What It Writes:** One `LedgerEntry` record (renter charge).

**Business Event:** Charge posted to renter account (e.g., rent invoice, late fee, or damage charge).

**Proposed Category:** `rent_collection` (default; caller can override via req.Category).

**Sync/Async Mode:** Synchronous.

**Risk Level:** Low — single-leg, well-scoped.

**Complications:** Category is caller-supplied (req.Category); must be validated against FinancialMovementCategory.

---

### P4.6: LedgerService.PostPaymentToRenter

**File:** `/Users/seby/Projects/maagi-agency-bugs/internal/modules/financial/application/services/ledger_service.go:226`

**Code Context:**
```go
if err := s.ledgerRepo.PostEntry(txCtx, entry); err != nil {
    return fmt.Errorf("failed to post ledger entry: %w", err)
}
```

**What It Writes:** One `LedgerEntry` record (renter payment credit).

**Business Event:** Payment received from renter.

**Proposed Category:** `rent_collection` (caller-determined; no override parameter).

**Sync/Async Mode:** Synchronous.

**Risk Level:** Low — single-leg, called by payment-service flows.

**Complications:** Used downstream by PaymentService.RecordRentPayment and RecoupFromPayment (owner advance drainage).

---

### P4.7: LedgerService.PostRentPaymentDoubleEntry

**File:** `/Users/seby/Projects/maagi-agency-bugs/internal/modules/financial/application/services/ledger_service.go:283–464`

**Code Context:**
```go
err := database.RunInTransaction(ctx, s.db, func(txCtx context.Context, tx *gorm.DB) error {
    // ... create two ledger entries (renter payment credit, owner rent credit) ...
    if err := s.ledgerRepo.PostEntries(txCtx, entries); err != nil {
        return fmt.Errorf("failed to post double-entry payment: %w", err)
    }
    // ... emit RentPaymentReceived event to outbox ...
})
```

**What It Writes:** Two `LedgerEntry` records (renter payment credit, owner rent credit), linked by transactionID.

**Business Event:** Rent payment received — posts dual credit to renter (payment) and owner (revenue).

**Proposed Category:** `rent_collection`

**Sync/Async Mode:** Synchronous — transactional.

**Risk Level:** High (multi-leg; complex logic for advance recoupment, tax calculations; P3 LedgerProjector depends on this).

**Complications:** Coordinates with owner advance recoupment; tax calculations may be deferred. Both legs must balance. RentPaymentReceived event is critical for downstream reconciliation.

---

### P4.8: LedgerService.PostChargeToOwner

**File:** `/Users/seby/Projects/maagi-agency-bugs/internal/modules/financial/application/services/ledger_service.go:557`

**Code Context:**
```go
if err := s.ledgerRepo.PostEntry(txCtx, entry); err != nil {
    return fmt.Errorf("failed to post ledger entry: %w", err)
}
```

**What It Writes:** One `LedgerEntry` record (owner charge).

**Business Event:** Charge posted to owner account (e.g., commission reduction, expense offset).

**Proposed Category:** Caller-supplied (category param); must validate against FinancialMovementCategory.

**Sync/Async Mode:** Synchronous.

**Risk Level:** Medium (caller-determined category; must enforce validation).

**Complications:** Used by SalesOfferService via financial_adapter to post commission charges to owner accounts.

---

### P4.9: LedgerService.PostPaymentToOwner

**File:** `/Users/seby/Projects/maagi-agency-bugs/internal/modules/financial/application/services/ledger_service.go:624`

**Code Context:**
```go
if err := s.ledgerRepo.PostEntry(txCtx, entry); err != nil {
    return fmt.Errorf("failed to post ledger entry: %w", err)
}
```

**What It Writes:** One `LedgerEntry` record (owner payment/credit).

**Business Event:** Payment/credit posted to owner account (e.g., rent revenue, commission).

**Proposed Category:** `owner_period_payout` (default; caller-determined description).

**Sync/Async Mode:** Synchronous.

**Risk Level:** Medium (called by financial_adapter in sales context; must validate category).

**Complications:** None identified.

---

### P4.10: RenterAccountService.ProcessSettlement

**File:** `/Users/seby/Projects/maagi-agency-bugs/internal/modules/financial/application/services/renter_account_service.go:484` (deduction) and `:516` (security deposit credit)

**Code Context (deduction):**
```go
if err := s.ledgerRepo.PostEntry(txCtx, entry); err != nil {
    return fmt.Errorf("failed to post deduction entry: %w", err)
}
```

**Code Context (security deposit):**
```go
if err := s.ledgerRepo.PostEntry(txCtx, entry); err != nil {
    return fmt.Errorf("failed to post security deposit entry: %w", err)
}
```

**What It Writes:** Two `LedgerEntry` records within ProcessSettlement (one deduction charge, one security deposit credit).

**Business Event:** Lease settlement — final accounting when renter vacates. Deductions (damages, unpaid charges) offset security deposit refund.

**Proposed Category:** 
- Deduction: `manual_adjustment` or new category `settlement_deduction`
- Security deposit: `renter_refund`

**Sync/Async Mode:** Synchronous — settlement is final.

**Risk Level:** Medium (multi-step ledger logic; running balance calculations; must be atomic).

**Complications:** Uses running balance across multiple deductions; security deposit return reduces balance. If balance reaches zero, account closes. Must preserve all intermediate balance states.

---

### P4.11: RenterAccountService.RecordRefund

**File:** `/Users/seby/Projects/maagi-agency-bugs/internal/modules/financial/application/services/renter_account_service.go:607`

**Code Context:**
```go
if err := s.ledgerRepo.PostEntry(txCtx, entry); err != nil {
    return fmt.Errorf("failed to post refund entry: %w", err)
}
```

**What It Writes:** One `LedgerEntry` record (security deposit refund).

**Business Event:** Deposit refund processed to renter.

**Proposed Category:** `renter_refund`

**Sync/Async Mode:** Synchronous.

**Risk Level:** Low — single-leg, straightforward refund logic.

**Complications:** Closes renter account if balance reaches zero after refund.

---

### P4.12: AgencyAccountService.PostIncome

**File:** `/Users/seby/Projects/maagi-agency-bugs/internal/modules/financial/application/services/agency_account_service.go:219`

**Code Context:**
```go
if err := s.ledgerRepo.PostEntry(txCtx, entry); err != nil {
    return fmt.Errorf("failed to post ledger entry: %w", err)
}
```

**What It Writes:** One `LedgerEntry` record (agency income/credit).

**Business Event:** Income posted to agency account (e.g., commission collected, administrative fee).

**Proposed Category:** `agency_commission_earned`

**Sync/Async Mode:** Synchronous.

**Risk Level:** Medium (agency account is non-standard; balance logic may differ from renter/owner).

**Complications:** None identified.

---

### P4.13: AgencyAccountService.PostExpense

**File:** `/Users/seby/Projects/maagi-agency-bugs/internal/modules/financial/application/services/agency_account_service.go:309`

**Code Context:**
```go
if err := s.ledgerRepo.PostEntry(txCtx, entry); err != nil {
    return fmt.Errorf("failed to post ledger entry: %w", err)
}
```

**What It Writes:** One `LedgerEntry` record (agency expense/debit).

**Business Event:** Expense posted to agency account (e.g., vendor payment, operating cost).

**Proposed Category:** `vendor_payment`

**Sync/Async Mode:** Synchronous.

**Risk Level:** Medium (agency account balances may go negative; no arrears check like renter accounts).

**Complications:** None identified.

---

### P4.14: LedgerService.PostExpenseAccrual

**File:** `/Users/seby/Projects/maagi-agency-bugs/internal/modules/financial/application/services/ledger_service.go:917–1211`

**Code Context:**
```go
if err := s.ledgerRepo.PostEntries(txCtx, entries); err != nil {
    return fmt.Errorf("failed to post accrual ledger entries: %w", err)
}
// Entries include: vendor expense accrual, property charge to renter, and optional landlord charge
```

**What It Writes:** One to two `LedgerEntry` records (vendor accrual; optionally property charge and landlord charge).

**Business Event:** Expense accrued (e.g., maintenance, tax, insurance invoice received).

**Proposed Category:** `vendor_payment`

**Sync/Async Mode:** Synchronous — accrual is immediate.

**Risk Level:** High (complex multi-leg logic; optional expense-pass-through to renter; must handle partial charges and landlord co-pays).

**Complications:** Distinguishes between agency-absorbed vs. renter-charged expenses. Landlord co-pay reduces agency exposure. All legs must balance.

---

### P4.15: LedgerService.PostExpensePayment

**File:** `/Users/seby/Projects/maagi-agency-bugs/internal/modules/financial/application/services/ledger_service.go:1451–1579`

**Code Context:**
```go
if err := s.ledgerRepo.PostEntries(txCtx, entries); err != nil {
    return fmt.Errorf("failed to post payment ledger entries: %w", err)
}
// Entries: vendor expense payment (reverses accrual), cash outflow, optional underpayment
```

**What It Writes:** Two or three `LedgerEntry` records (vendor payment; cash outflow; optionally underpayment liability).

**Business Event:** Expense paid to vendor (invoice settled).

**Proposed Category:** `vendor_payment`

**Sync/Async Mode:** Synchronous.

**Risk Level:** High (reversal of accrual; multi-leg logic; underpayment handling is complex).

**Complications:** Must match against prior accrual. Partial payments create underpayment liability entries. All legs must balance.

---

### P4.16: LedgerService.PostExpenseVoid

**File:** `/Users/seby/Projects/maagi-agency-bugs/internal/modules/financial/application/services/ledger_service.go:1614–1678`

**Code Context:**
```go
if err := s.ledgerRepo.PostEntries(txCtx, allEntriesToPost); err != nil {
    return fmt.Errorf("failed to post void ledger entries: %w", err)
}
// Entries: mirror entries for original accrual + payment, reversed balances
```

**What It Writes:** Two to three `LedgerEntry` records (reversals of accrual, payment, and optional underpayment).

**Business Event:** Expense voided (e.g., invoice cancelled, duplicate removed).

**Proposed Category:** `vendor_payment`

**Sync/Async Mode:** Synchronous.

**Risk Level:** High (reversal logic is complex; must mirror original entries with opposite signs; balance calculations must be exact).

**Complications:** Creates reversed entries that mirror the original accrual/payment pair. Balance calculations are reversed (new balance = old balance + (opposite of original amount)).

---

### P4.17: LedgerAdjustmentService.PostAdjustment

**File:** `/Users/seby/Projects/maagi-agency-bugs/internal/modules/financial/application/services/ledger_adjustment_service.go:440` and `:584`

**Code Context:**
```go
if err := s.ledgerRepo.PostEntries(txCtx, []*domain.LedgerEntry{targetEntry, counterEntry}); err != nil {
    return fmt.Errorf("failed to post adjustment ledger entries: %w", err)
}
```

**What It Writes:** Two `LedgerEntry` records (target account adjustment, counter-party adjustment).

**Business Event:** Manual ledger adjustment (correction, reversal, or reallocation).

**Proposed Category:** `manual_adjustment`

**Sync/Async Mode:** Synchronous.

**Risk Level:** Medium (paired adjustment; must preserve counterparty relationship; both legs must balance).

**Complications:** Creates a debit-credit pair; balances are adjusted in opposite directions. Must maintain referential integrity between target and counter entries.

---

### P4.18: LedgerPostingService (Import Ledger Posts)

**File:** `/Users/seby/Projects/maagi-agency-bugs/internal/modules/import/application/services/ledger_posting_service.go:364–590`

**Code Context:**
```go
// Examples:
_, chargeErr := s.ledgerService.PostChargeToRenter(ctx, chargeReq, tenantID, userID)
_, postErr := s.ledgerService.PostRentPaymentDoubleEntry(ctx, doubleEntryReq, tenantID, userID)
_, postErr := s.ledgerService.PostExpenseAccrual(ctx, accrualReq, tenantID, userID)
```

**What It Writes:** N `LedgerEntry` records (via LedgerService methods; charges, payments, accruals).

**Business Event:** Bulk import of historical rent payments, charges, and expenses.

**Proposed Category:** Mixed (rent_collection, vendor_payment, manual_adjustment per entry type).

**Sync/Async Mode:** Synchronous — import batch.

**Risk Level:** High (bulk processing; many entry types; must handle partial failures and ensure idempotency).

**Complications:** Orchestrates multiple LedgerService methods; must coordinate date ranges, deduplication, and error handling across many records. Uses LedgerPostingService as a facade to route to appropriate ledger methods.

---

## Cross-Reference to P4 Sub-phases

| Original | Confirmed? | Notes |
|---|---|---|
| P4.1 OwnerDisbursementImportProcessor | ✅ Yes | Lines 599 and 808 in owner_disbursement_import_processor.go |
| P4.2 SalesOfferService | ✅ Yes (as P4.0) | sales_offer_service.go:233 |
| P4.3 OwnerAdvanceService.DisburseAdvance | ✅ Yes | owner_advance_service.go:314 (uses PostEntries, plural) |
| P4.4 OwnerAccountService.PostPayout | ✅ Yes | owner_account_service.go:476 and 524 |
| P4.5 OwnerAdvance.DisbursementTransactionID | ✅ Yes (semantic fix) | Paired with P4.3; must capture transactionID from ledger posts |
| P4.6 LedgerService.PostRentPaymentDoubleEntry | ✅ Yes | ledger_service.go:283–464 |
| P4.7 LedgerPostingService.PostToLedger | ✅ Yes (as P4.18) | ledger_posting_service.go:364–590 |

---

## New Sub-phases Discovered (P4.8+)

| P4 Sub-phase | Method | File:Line | Category | Effort | Notes |
|---|---|---|---|---|---|
| P4.8 | `PostChargeToOwner` | ledger_service.go:557 | caller-determined | Low | Single-leg; used by sales adapter |
| P4.9 | `PostPaymentToOwner` | ledger_service.go:624 | owner_period_payout | Low | Single-leg; used by sales adapter |
| P4.10 | `ProcessSettlement` (deduction + deposit) | renter_account_service.go:484–516 | manual_adjustment / renter_refund | Medium | Multi-leg; settlement logic; account closure |
| P4.11 | `RecordRefund` | renter_account_service.go:607 | renter_refund | Low | Single-leg; deposit refund |
| P4.12 | `PostIncome` | agency_account_service.go:219 | agency_commission_earned | Medium | Non-standard account type |
| P4.13 | `PostExpense` | agency_account_service.go:309 | vendor_payment | Medium | Non-standard account type |
| P4.14 | `PostExpenseAccrual` | ledger_service.go:917–1211 | vendor_payment | High | Complex; multi-leg; pass-through logic |
| P4.15 | `PostExpensePayment` | ledger_service.go:1451–1579 | vendor_payment | High | Reversal logic; underpayment handling |
| P4.16 | `PostExpenseVoid` | ledger_service.go:1614–1678 | vendor_payment | High | Reversal logic; balance mirroring |
| P4.17 | `PostAdjustment` | ledger_adjustment_service.go:440 / 584 | manual_adjustment | Medium | Paired adjustment; counterparty logic |
| P4.18 | `LedgerPostingService` (import facade) | ledger_posting_service.go:364–590 | Mixed | High | Bulk import orchestration |
| P4.4a | `PostCredit` | owner_account_service.go:298 | manual_adjustment | Low | Manual credit |
| P4.4b | `PostDebit` | owner_account_service.go:389 | manual_adjustment | Low | Manual debit |

**Total New Sub-phases:** 13 (P4.8–P4.18, plus P4.4a–P4.4b)  
**Total Effort Estimate:** 34–40 engineering days across all new phases.

---

## Waivers (Writers NOT Requiring Migration)

None identified. All 26 direct writers are either:
1. Already on the correct path (TransactionService.CreateTransaction)
2. In scope for P4 migration
3. Part of LedgerService methods that coordinate with P3 (LedgerProjector)

Test files (`*_test.go`) and migration scripts are excluded from this audit per scope.

---

## New FinancialMovementCategory Values Required

No new categories needed. All writers map to existing values:

- `rent_collection` (PostChargeToRenter, PostPaymentToRenter, PostRentPaymentDoubleEntry)
- `owner_period_payout` (OwnerDisbursementImportProcessor, OwnerAccountService.PostPayout, PostPaymentToOwner)
- `owner_advance_disbursement` (OwnerAdvanceService.ApproveAndDisburse)
- `agency_commission_earned` (AgencyAccountService.PostIncome)
- `vendor_payment` (AgencyAccountService.PostExpense, PostExpenseAccrual, PostExpensePayment, PostExpenseVoid)
- `renter_refund` (ProcessSettlement security deposit, RecordRefund)
- `manual_adjustment` (PostCredit, PostDebit, ProcessSettlement deduction, LedgerAdjustmentService.PostAdjustment)
- `sales_commission` (SalesOfferService.AcceptOffer)

**Flag:** ProcessSettlement deduction may warrant a dedicated `settlement_deduction` category for audit trail clarity, but `manual_adjustment` is acceptable fallback.

---

## Conclusion

**Total Writers Confirmed:** 26 direct writes (3 transactionRepo.Create, 23 ledgerRepo.PostEntry/PostEntries)

**Confirmed P4 Sub-phases:** 7 (P4.0–P4.7, originally P4.1–P4.7 with P4.0 as new discovery)

**New Sub-phases Proposed:** 13 (P4.8–P4.18, including P4.4a–P4.4b for manual owner account operations)

**Total P4 Sub-phases:** 20

**Key Surprises:**
1. **SalesOfferService writes directly** (P4.0) — should be migrated to emit a domain event that TransactionService.CreateTransaction consumes.
2. **LedgerService has 8+ direct PostEntry callers** — these are mostly sanctioned higher-level operations (charges, payments, accruals), but must be audited for P5 lock-down to ensure no rogue paths bypass them.
3. **RenterAccountService.ProcessSettlement is multi-leg** — deduction + security deposit credit in one flow; must be carefully migrated to emit events.
4. **LedgerAdjustmentService exists** — provides manual adjustment capability; scope and authorization need review.
5. **AgencyAccountService writes are non-standard** — agency account is not a renter, owner, or vendor; balance semantics may differ and need validation.

**Recommendation:** 
- P4.0 (SalesOfferService migration) should be prioritized to unblock sales commission flows.
- P4.1–P4.7 are confirmed as originally planned.
- P4.8–P4.18 (13 new sub-phases) represent significant additional scope; recommend batching into P4.8–P4.10 (agency, owner manual ops), P4.11–P4.13 (renter settlement/refund), and P4.14–P4.18 (expense and adjustment flows), each with dedicated design review.
- P5 lock-down must validate that all 20 sub-phases have been migrated; any transactionRepo.Create or ledgerRepo.PostEntry outside TransactionService and authorized LedgerService methods is a violation.
