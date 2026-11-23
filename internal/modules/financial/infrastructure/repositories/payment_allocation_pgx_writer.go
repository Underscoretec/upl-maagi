package repositories

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"maagi/internal/modules/financial/domain"
	financialsqlc "maagi/internal/modules/financial/infrastructure/sqlc"
	financialdb "maagi/internal/modules/financial/infrastructure/sqlc/gen"
)

// payment_allocation_pgx_writer.go — Bundle 5a-4 (additive): pgx write
// primitives for PaymentAllocationRepository, alongside the existing GORM
// writers (Create/CreateBatch) in payment_allocation_repository.go —
// untouched, still the live path; nothing is flipped by this file. Mirrors
// invoice_pgx_writer.go's CreateOnTx shape: the caller supplies a tx (from
// database.RunInTenantTx) so the write commits atomically with whatever else
// runs in the same transaction.

// CreateOnTx inserts a single payment allocation on a pgx transaction.
// Mirrors PaymentAllocationRepository.Create's GORM db.Create(allocation).
func (r *PaymentAllocationRepository) CreateOnTx(ctx context.Context, tx pgx.Tx, allocation *domain.PaymentAllocation) error {
	if err := financialsqlc.NewQuerier(tx).CreatePaymentAllocation(ctx, paymentAllocationToCreateParams(allocation)); err != nil {
		return fmt.Errorf("create payment allocation (pgx): %w", err)
	}
	return nil
}

// CreateBatchOnTx inserts the allocations produced by one AllocatePayment call
// on a pgx transaction, looping CreatePaymentAllocation on the same tx —
// mirroring PaymentAllocationRepository.CreateBatch's GORM
// `Create(&allocations)` (itself a batch INSERT of the same columns).
// No-op on an empty slice, matching the GORM guard.
func (r *PaymentAllocationRepository) CreateBatchOnTx(ctx context.Context, tx pgx.Tx, allocations []domain.PaymentAllocation) error {
	if len(allocations) == 0 {
		return nil
	}
	q := financialsqlc.NewQuerier(tx)
	for i := range allocations {
		if err := q.CreatePaymentAllocation(ctx, paymentAllocationToCreateParams(&allocations[i])); err != nil {
			return fmt.Errorf("create payment allocations (pgx): %w", err)
		}
	}
	return nil
}

// paymentAllocationToCreateParams maps a domain.PaymentAllocation onto
// CreatePaymentAllocation's params, mirroring GORM's column set exactly.
func paymentAllocationToCreateParams(a *domain.PaymentAllocation) financialdb.CreatePaymentAllocationParams {
	return financialdb.CreatePaymentAllocationParams{
		ID:        idToPgUUID(a.ID),
		TenantID:  idToPgUUID(a.TenantID),
		CreatedBy: idToPgUUID(a.CreatedBy),
		UpdatedBy: idToPgUUID(a.UpdatedBy),
		CreatedAt: pgTimestamptzFromTime(a.CreatedAt),
		UpdatedAt: pgTimestamptzFromTime(a.UpdatedAt),

		PaymentID: idToPgUUID(a.PaymentID),
		InvoiceID: idToPgUUID(a.InvoiceID),
		Amount:    a.Amount,
		AppliedAt: pgTimestamptzFromTime(a.AppliedAt),

		Method:     pgText(a.Method),
		ReceiptRef: pgText(a.ReceiptRef),
	}
}
