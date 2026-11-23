package domain

import (
	"context"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

// PaymentAllocationRepository persists payment->invoice allocations. An
// invoice's paid amount is SUM of its allocations, recomputed in app code
// (there is no DB trigger).
type PaymentAllocationRepository interface {
	Create(ctx context.Context, allocation *PaymentAllocation) error
	CreateBatch(ctx context.Context, allocations []PaymentAllocation) error
	FindByInvoice(ctx context.Context, invoiceID sharedDomain.ID) ([]PaymentAllocation, error)
	FindByPayment(ctx context.Context, paymentID sharedDomain.ID) ([]PaymentAllocation, error)
	// FindByReceiptRef returns allocations already recorded for a receipt
	// reference (tenant-scoped) — the payment-idempotency probe: a non-empty
	// result means this payment was already correlated, so re-correlation must be
	// a no-op (proposal 18). Returns empty for an empty receiptRef (no key).
	FindByReceiptRef(ctx context.Context, tenantID sharedDomain.ID, receiptRef string) ([]PaymentAllocation, error)
	SumByInvoice(ctx context.Context, invoiceID sharedDomain.ID) (sharedDomain.Money, error)
}

// PaymentAllocation is an append-only record linking (part of) a payment to a
// single invoice. It is the normalised form of "how much of which payment
// settled which invoice" — the thing a fused rent_payments row could not
// express. An invoice's paid amount is SUM(allocations for that invoice); a
// payment may allocate across several invoices.
type PaymentAllocation struct {
	sharedDomain.BaseEntity

	PaymentID  sharedDomain.ID    `json:"payment_id"`
	InvoiceID  sharedDomain.ID    `json:"invoice_id"`
	Amount     sharedDomain.Money `json:"amount"`
	AppliedAt  time.Time          `json:"applied_at"`
	Method     string             `json:"method,omitempty"`
	ReceiptRef string             `json:"receipt_ref,omitempty"`
}

// TableName pins the schema-qualified table (schema-per-module).
func (PaymentAllocation) TableName() string { return "financial.payment_allocations" }

// NewPaymentAllocation builds an allocation record for `amount` of `paymentID`
// applied to `invoiceID`.
func NewPaymentAllocation(paymentID, invoiceID, tenantID, by sharedDomain.ID, amount sharedDomain.Money, at time.Time) PaymentAllocation {
	return PaymentAllocation{
		BaseEntity: sharedDomain.NewBaseEntity(sharedDomain.NewID(), tenantID, by),
		PaymentID:  paymentID,
		InvoiceID:  invoiceID,
		Amount:     amount,
		AppliedAt:  at,
	}
}

// AllocatePayment waterfalls a payment of `amount` across `targets` in the
// order given (the order IS the allocation policy — e.g. pass invoices
// oldest-first for FIFO). Each invoice is settled via ApplySettlement, so
// partial, multi-installment, and multi-invoice settlement all fall out of one
// call. It returns one allocation per invoice actually touched and any leftover
// as `credit` (overpayment for the caller to route to the renter credit
// balance). Already-paid invoices in the list are skipped (no zero allocation);
// a draft/cancelled/wrong-currency target surfaces ApplySettlement's error.
func AllocatePayment(
	paymentID, tenantID, by sharedDomain.ID,
	amount sharedDomain.Money,
	targets []*Invoice,
	at time.Time,
) (allocations []PaymentAllocation, credit sharedDomain.Money, err error) {
	zero := sharedDomain.Money{Amount: 0, Currency: amount.Currency}
	if amount.Amount <= 0 {
		return nil, zero, sharedDomain.NewDomainError("invalid_payment_amount", "Payment amount must be positive")
	}

	remaining := amount.Amount
	allocations = make([]PaymentAllocation, 0, len(targets))
	for _, inv := range targets {
		if remaining <= 0 {
			break
		}
		res, applyErr := inv.ApplySettlement(sharedDomain.Money{Amount: remaining, Currency: amount.Currency}, at, by)
		if applyErr != nil {
			return nil, zero, applyErr
		}
		if res.Applied.Amount > 0 {
			allocations = append(allocations, NewPaymentAllocation(paymentID, inv.ID, tenantID, by, res.Applied, at))
			remaining -= res.Applied.Amount
		}
	}

	return allocations, sharedDomain.Money{Amount: remaining, Currency: amount.Currency}, nil
}
