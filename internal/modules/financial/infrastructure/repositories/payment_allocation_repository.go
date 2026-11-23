package repositories

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// PaymentAllocationRepository implements domain.PaymentAllocationRepository on
// sqlc/pgx. Reads use the sqlc bodies in payment_allocation_sqlc_reader.go;
// writes use the pgx bodies in payment_allocation_pgx_writer.go — both over the
// RLS-fenced pilotPool. Writes go through database.InTenantTx, so when the caller
// (e.g. PaymentCorrelationService) runs inside a pgx unit-of-work they enlist in
// that transaction; otherwise they open their own tenant-scoped tx. The former
// GORM read fallbacks + GORM writes were removed once the pilot pool became
// mandatory (the app fails to start without it).
type PaymentAllocationRepository struct {
	pilotPool *pgxpool.Pool
}

// NewPaymentAllocationRepository creates a PaymentAllocationRepository over the
// RLS-fenced sqlc/pgx pilot pool (always injected; the app does not start
// without it).
func NewPaymentAllocationRepository(pilotPool *pgxpool.Pool) domain.PaymentAllocationRepository {
	return &PaymentAllocationRepository{pilotPool: pilotPool}
}

// Create persists a single allocation, enlisting in the caller's pgx tx if one
// is in context (else opening its own).
func (r *PaymentAllocationRepository) Create(ctx context.Context, allocation *domain.PaymentAllocation) error {
	return database.InTenantTx(ctx, r.pilotPool, allocation.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return r.CreateOnTx(ctx, tx, allocation)
		})
}

// CreateBatch persists the allocations produced by one AllocatePayment call, in
// the caller's pgx tx when present.
func (r *PaymentAllocationRepository) CreateBatch(ctx context.Context, allocations []domain.PaymentAllocation) error {
	if len(allocations) == 0 {
		return nil
	}
	return database.InTenantTx(ctx, r.pilotPool, allocations[0].TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return r.CreateBatchOnTx(ctx, tx, allocations)
		})
}

// FindByInvoice returns an invoice's allocations, oldest first.
func (r *PaymentAllocationRepository) FindByInvoice(ctx context.Context, invoiceID sharedDomain.ID) ([]domain.PaymentAllocation, error) {
	return r.findByInvoiceSQLC(ctx, invoiceID)
}

// FindByPayment returns the allocations a single payment produced.
func (r *PaymentAllocationRepository) FindByPayment(ctx context.Context, paymentID sharedDomain.ID) ([]domain.PaymentAllocation, error) {
	return r.findByPaymentSQLC(ctx, paymentID)
}

// FindByReceiptRef returns allocations already recorded for a receipt reference
// (tenant-scoped) — the payment-idempotency probe (proposal 18). A non-empty
// result means the payment was already correlated. Empty receiptRef → no key →
// empty result (the caller must not dedup a payment with no receipt).
func (r *PaymentAllocationRepository) FindByReceiptRef(ctx context.Context, tenantID sharedDomain.ID, receiptRef string) ([]domain.PaymentAllocation, error) {
	if receiptRef == "" {
		return nil, nil
	}
	return r.findByReceiptRefSQLC(ctx, tenantID, receiptRef)
}

// SumByInvoice recomputes an invoice's paid amount = SUM(allocations). Returns
// a zero Money with empty currency when the invoice has no allocations.
func (r *PaymentAllocationRepository) SumByInvoice(ctx context.Context, invoiceID sharedDomain.ID) (sharedDomain.Money, error) {
	return r.sumByInvoiceSQLC(ctx, invoiceID)
}
