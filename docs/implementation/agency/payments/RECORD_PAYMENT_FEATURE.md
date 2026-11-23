# Record Payment - Lease Detail Payments Tab

**Date**: February 20, 2026
**Status**: Completed
**Branch**: `fix/agency-bugs`

---

## Overview

Agency staff can record that a tenant's rent payment was received directly from the Lease Detail view. The **"Record Payment"** button is always visible at the top of the **Payments** tab for any active lease. It works in two modes:

1. **Ad-hoc mode** (top-level button): Creates a new rent payment entry and records it as paid in one step. Used when no payment schedule entries exist yet.
2. **Row mode** (per-row button): Records payment against an existing pending/partial/overdue payment entry.

Both modes call the same backend endpoints: `POST /api/v1/rental/payments` (create) and `POST /api/v1/rental/payments/:id/process` (process).

### Scope

- Updates `rental.rent_payments` (rent payment schedule tracking).
- Automatically posts a payment entry to the renter's financial account ledger via the `PaymentReceivedEvent` → `PaymentReceivedEventHandler` pipeline. When a rent payment is recorded, the corresponding ledger entry is created in `financial.account_entries` with category `rent_payment`.
- Supports full and partial payments. A partial payment keeps the status as `partial`; paying the full remaining balance sets it to `completed`.

---

## How to Access

### Navigation Path

```
Leasing (sidebar) → Leases → Click a lease row → Payments tab → "Record Payment" button
```

### Step-by-step

1. Navigate to **Leases** from the sidebar under **Leasing**.
2. Click on any lease to open its **Lease Detail** view.
3. Select the **Payments** tab (second tab, was previously named "Payment History").
4. Click the **"Record Payment"** button in the top-right corner of the tab.
5. Fill in the form and submit.

Alternatively, if the payment schedule has existing rows:

4. Each row with status **pending**, **partial**, or **overdue** also displays a **"Record Payment"** button on the right side.
5. Click the row button to open the modal pre-filled with that payment's remaining balance.

### Who Can Access

Any user with access to the lease detail view (agency administrators, agency managers, property managers). The top-level button is visible whenever the lease status is **active** or **expiring_soon**. Row-level buttons appear on both desktop (table row) and mobile (card) layouts.

---

## Record Payment Modal

### Two Modes

#### Ad-hoc mode (no pre-selected payment)

The modal shows all form fields including a **Due Date** picker (defaults to today). On submit, it first creates a pending payment entry via `POST /rental/payments`, then immediately processes it via `POST /rental/payments/:id/process`.

#### Row mode (existing payment selected)

The modal displays read-only context from the selected payment at the top, and the amount is pre-filled with the remaining balance. The due date field is hidden since it comes from the existing entry.

### Read-only Context (row mode only)

| Field             | Source                                        |
|-------------------|-----------------------------------------------|
| Due Date          | `payment.due_date`                            |
| Amount Due        | `payment.amount_due`                          |
| Late Fee          | `payment.late_fee_amount` (if applied)        |
| Remaining Balance | `amount_due - amount_paid + late_fee` (computed) |

### Form Fields

| Field                   | Type     | Required | Shown In       | Notes                                      |
|-------------------------|----------|----------|----------------|----------------------------------------------|
| Amount Received         | number   | Yes      | Both modes     | Pre-filled with remaining balance in row mode; empty in ad-hoc mode. Validated: > 0 (and <= remaining in row mode). |
| Due Date                | date     | Yes      | Ad-hoc only    | Defaults to today. Hidden in row mode (comes from existing entry). |
| Payment Method          | dropdown | Yes      | Both modes     | Options: Cash, Bank Transfer, Orange Money, Wave, MTN MoMo, Check, Card, Other |
| Transaction Reference   | text     | Yes      | Both modes     | Receipt number or bank reference            |
| Notes                   | textarea | No       | Both modes     | Optional notes about the payment            |

### Submit Flow

**Ad-hoc mode:**
1. Creates payment entry via `POST /api/v1/rental/payments` with `{ lease_id, amount_due, due_date }`
2. Processes it via `POST /api/v1/rental/payments/{id}/process` with `{ amount_paid, payment_method, transaction_id }`
3. On success: modal closes, success toast appears, payment list reloads.

**Row mode:**
1. Calls `POST /api/v1/rental/payments/{paymentId}/process` directly.
2. On success: modal closes, success toast appears, payment list reloads.

On error (both modes): inline error message shown inside the modal (does not close).

---

## Files

### Frontend (Modified)

| File | Change |
|------|--------|
| `frontend/maagi-ui/src/features/renters/services/paymentApi.ts` | Added `createRentPayment()` and `processRentPayment()` methods |
| `frontend/maagi-ui/src/features/leases/views/LeaseDetailView.vue` | Renamed tab to "Payments", added top-level Record Payment button, added per-row buttons, wired modal with `leaseId` prop |
| `frontend/maagi-ui/src/locales/enhanced/en/leases.json` | Added `payments` tab label + 13 record payment translation keys under `detail` |
| `frontend/maagi-ui/src/locales/enhanced/fr/leases.json` | Added matching French translations |

### Frontend (New)

| File | Purpose |
|------|---------|
| `frontend/maagi-ui/src/features/leases/components/RecordPaymentModal.vue` | Modal dialog with dual-mode support (ad-hoc + row) |

### Database Migration (New)

| File | Purpose |
|------|---------|
| `internal/infrastructure/database/migrations/20260225000001_fix_rent_payments_legacy_columns.sql` | Makes legacy NOT NULL columns nullable, drops generated `balance` column, expands status CHECK constraint to include `cancelled`/`refunded`/`failed` |

### Backend (Existing, unchanged)

| File | Purpose |
|------|---------|
| `internal/modules/rental/presentation/handlers/payment_handler.go:60` | `CreatePayment` handler — `POST /rental/payments` |
| `internal/modules/rental/presentation/handlers/payment_handler.go:171` | `ProcessPayment` handler — `POST /rental/payments/:id/process` |
| `internal/modules/rental/application/services/payment_service.go:48` | `CreatePaymentRequest` struct |
| `internal/modules/rental/application/services/payment_service.go:29` | `ProcessPaymentRequest` struct |

---

## Backend API Reference

### `POST /api/v1/rental/payments` (Create)

**Request Body** (`CreatePaymentRequest`):

```go
type CreatePaymentRequest struct {
    LeaseID   domain.ID    `json:"lease_id" binding:"required"`
    AmountDue domain.Money `json:"amount_due" binding:"required"`  // { amount, currency }
    DueDate   time.Time    `json:"due_date" binding:"required"`
}
```

**Response**: `201` with `{ payment: RentPayment }`

### `POST /api/v1/rental/payments/{id}/process` (Record)

**Request Body** (`ProcessPaymentRequest`):

```go
type ProcessPaymentRequest struct {
    PaymentID         domain.ID    `json:"payment_id"`          // Set from URL param
    AmountPaid        domain.Money `json:"amount_paid"`         // { amount, currency }
    PaymentMethod     string       `json:"payment_method"`      // e.g. "cash", "bank_transfer"
    TransactionID     string       `json:"transaction_id"`      // Receipt/reference number
    ProcessorResponse *string      `json:"processor_response"`  // Optional
}
```

**Responses**:

| Status | Description |
|--------|-------------|
| 200    | Payment processed successfully |
| 400    | Invalid request (bad ID, validation error) |
| 401    | Not authenticated |
| 404    | Payment not found |
| 500    | Server error |

---

## Translation Keys

Tab label key: `leases.detail.payments`

All record-payment keys are under `leases.detail.*`:

| Key | EN | FR |
|-----|----|----|
| `payments` | Payments | Paiements |
| `recordPayment` | Record Payment | Enregistrer le Paiement |
| `recordPaymentTitle` | Record Payment Received | Enregistrer un Paiement Reçu |
| `amountToRecord` | Amount Received | Montant Reçu |
| `paymentMethod` | Payment Method | Methode de Paiement |
| `transactionReference` | Transaction Reference | Reference de Transaction |
| `transactionReferencePlaceholder` | Receipt or reference number | Numero de recu ou reference |
| `remainingBalance` | Remaining Balance | Solde Restant |
| `recordingPayment` | Recording... | Enregistrement... |
| `paymentRecorded` | Payment recorded successfully | Paiement enregistre avec succes |
| `paymentRecordFailed` | Failed to record payment | Echec de l'enregistrement du paiement |
| `paymentMethods.*` | Cash, Bank Transfer, Orange Money, Wave, MTN MoMo, Check, Card, Other | Especes, Virement Bancaire, Orange Money, Wave, MTN MoMo, Cheque, Carte, Autre |

---

## Known Gaps

1. **No receipt generation trigger**: After recording a payment, the system does not automatically generate a receipt PDF. Users can manually generate receipts from the Documents tab.

2. **No email notification**: The tenant is not notified when a payment is recorded. This would require a notification handler to be wired to the `rental.payment.received` event.
