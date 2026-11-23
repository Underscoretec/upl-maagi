# Proposed Payment Workflow Changes

# Overview

The current architecture is already strong:

- Lease Payments module = operational rent collection
- Ledger module = accounting/disbursement/reconciliation

The primary goal is to introduce proper separation between:

1. Invoice / rent installment status
2. Payment processing status
3. Settlement / clearing status
4. Owner payout eligibility
5. Tenant credit balances

This can be achieved without a major redesign.

---

# 1. Backend / Domain Model Changes

## A. Separate Invoice Status From Payment Status

Current approach:

```text
Paid / Pending
```

Recommended:

### Invoice Status

```text
unpaid
partial
pending_clearance
paid
reversed
overdue
```

### Payment Status

```text
initiated
processing
completed
failed
reversed
refunded
```

This is the most important architectural improvement.

---

## B. Add Settlement Awareness

Add settlement/clearing logic:

```text
instant
delayed
manual_reconciliation
```

Examples:

| Payment Method | Settlement Type |
|---|---|
| Cash | instant |
| Check | delayed |
| Bank Deposit | manual_reconciliation |
| Bank Transfer | delayed |
| Mobile Money | provider_confirmed |

---

## C. Add Payout Eligibility State

Prevent owner payouts before funds clear.

```text
on_hold
eligible
disbursed
blocked
```

---

## D. Support Partial Payments

Add fields:

```text
amount_due
amount_paid
amount_cleared
balance_remaining
```

Status should become derived instead of relying on a simple paid/unpaid flag.

---

## E. Support Tenant Credit Balance

For overpayments:

Avoid:

```text
invoice.amount_paid > amount_due
```

Use:

```text
tenant.credit_balance
```

This becomes critical for:

- advance payments
- refunds
- future rent application
- owner statements
- trust accounting

---

# 2. Payment Processing Workflow Changes

## A. Method-Based Initial Status

When recording payments:

| Method | Initial Payment Status |
|---|---|
| Cash | completed |
| Card | completed |
| Check | pending_clearance |
| Bank Transfer | processing |
| Bank Deposit | pending_review |

---

## B. Add “Mark as Cleared” Workflow

Needed for delayed settlement methods.

Workflow:

```text
Record Payment
→ Pending Clearance
→ Mark as Cleared
→ Paid
```

---

## C. Add “Reverse Payment” Workflow

Needed for:

- bounced checks
- failed transfers
- reversed mobile money

Workflow:

```text
Reverse Payment
→ reopen invoice
→ apply NSF fee (optional)
```

---

# 3. Lease Payments UI Changes

Keep this module lightweight and operational.

---

## A. Replace Existing Statuses

Current:

```text
Paid
Pending
Overpaid
```

Recommended:

```text
Unpaid
Partial
Pending Clearance
Paid
Reversed
Credit Available
```

---

## B. Add Remaining Balance Column

Current columns:

```text
Amount Due
Amount Paid
```

Recommended:

```text
Amount Due
Amount Paid
Remaining Balance
```

---

## C. Add “Pending Clearance” Badge

Most important operational improvement.

Example:

```text
🟡 Pending Clearance
```

This prevents premature owner disbursement.

---

## D. Add Credit Balance Summary

Example:

```text
Tenant Credit Balance: 150,000 FCFA
```

---

# 4. Payment Modal Changes

The existing modal structure is already good and only needs enhancements.

---

## A. Rename Modal

From:

```text
Record Payment Received
```

To:

```text
Record Payment
```

or:

```text
Record Rent Collection
```

This avoids implying immediate settlement.

---

## B. Add Dynamic Fields Per Payment Method

### Check

```text
Check Number
Bank Name
Deposit Date
Expected Clearance Date
```

---

### Bank Deposit

```text
Deposit Reference
Deposit Slip Upload
```

---

### Mobile Money

```text
Transaction ID
Provider
Phone Number
```

---

## C. Add Settlement Awareness Messaging

Example for checks:

```text
Funds require bank clearance before payout
```

---

# 5. Payment Details Drawer / Modal

Avoid overloading the main table.

Instead provide a payment details drawer showing:

```text
Payment Status
Settlement Status
Disbursement Status
Timeline Events
Reference Numbers
Reversal Information
```

---

# 6. Accounting / Ledger Responsibilities

The accounting/ledger module should handle:

- owner disbursement eligibility
- commissions
- trust accounting
- reconciliation
- settlement tracking
- reversed payments
- unapplied credits
- payout batches

This complexity should NOT live in the lease payment table.

---

# 7. Recommended Business Rules

## Owner Payout Eligibility

NEVER disburse based on invoice status alone.

Only disburse when:

```text
payment.status == completed
AND funds_cleared == true
```

---

## Overpayment Rule

DO NOT over-settle invoices.

Instead:

```text
extra payment → tenant credit balance
```

---

## Partial Payment Rule

Invoice status should derive from:

```text
amount_due
amount_paid
amount_cleared
balance_remaining
```

---

# 8. Recommended Minimal MVP Implementation

If implementing incrementally, start with:

## Backend

Add:

- payment_status
- invoice_status
- tenant_credit_balance

---

## UI

Add:

- Pending Clearance status
- Partial status
- Remaining Balance column

---

## Workflow

Add:

- Mark as Cleared
- Reverse Payment

This minimal implementation already solves most operational and accounting issues without requiring a major redesign.

---

# Final Recommendation

The existing architecture is already well positioned for scaling.

The key improvement is introducing proper separation between:

1. Invoice settlement
2. Payment processing
3. Fund clearance
4. Tenant credit management
5. Owner disbursement eligibility

Once these concepts exist internally, the platform can cleanly support:

- bounced checks
- partial payments
- overpayments
- advance payments
- refunds
- trust accounting
- automated payouts
- reconciliation workflows
- payment provider integrations

