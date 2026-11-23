package repositories

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	domain "maagi/internal/modules/financial/domain"
	financialsqlc "maagi/internal/modules/financial/infrastructure/sqlc"
	financialdb "maagi/internal/modules/financial/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// payment_allocation_sqlc_reader.go holds the sqlc/pgx READ implementations
// for PaymentAllocationRepository — kept separate from the GORM
// implementation in payment_allocation_repository.go so the GORM path can be
// deleted as one file when the reads flag is retired.
//
// SumByInvoice (the aggregates wave) takes no tenantID parameter on the
// domain interface — the GORM path (which sums FindByInvoice's rows in app
// code) never filters by tenant_id either, relying entirely on the RLS-scoped
// connection TenantContextMiddleware attaches to ctx. The sqlc reader
// reproduces that exactly: tenant scope for RunInTenantTx comes from
// database.TenantFromContext(ctx), the same pattern as
// commission_sqlc_reader.go / recurring_schedule_sqlc_reader.go.
//
// Final deferred-reads phase: FindByInvoice and FindByPayment are migrated
// the same way (no tenantID parameter either — same RLS-only posture as
// SumByInvoice). FindByReceiptRef DOES carry a tenantID parameter and an
// explicit tenant_id predicate on the GORM side, so its sqlc twin keeps that
// predicate too (redundant with RLS, kept for parity). All three share one
// mapper (paymentAllocationRowToDomain) over the SELECT * query's generated
// FinancialPaymentAllocation model — a new seam; the aggregates wave only
// ever selected the two SUM/MAX scalars, never the full row.
//
// Create/CreateBatch stay on GORM (writes).

// sumByInvoiceSQLC mirrors sumByInvoiceGORM over the pilot pool. The result is
// built directly from the row (not via sharedDomain.NewMoneyFromMinorUnits,
// which would coerce an empty currency to "XOF") so a no-match invoice reads
// as the exact zero-value sharedDomain.Money{} the GORM in-app loop returns.
func (r *PaymentAllocationRepository) sumByInvoiceSQLC(ctx context.Context, invoiceID sharedDomain.ID) (sharedDomain.Money, error) {
	tenantID := database.TenantFromContext(ctx)
	userRole := database.UserRoleFromContext(ctx)

	var result sharedDomain.Money
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID, userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := financialsqlc.NewQuerier(tx).SumPaymentAllocationsByInvoice(ctx, idToPgUUID(invoiceID))
			if err != nil {
				return err
			}
			result = sharedDomain.Money{Amount: row.Total, Currency: row.Currency}
			return nil
		})
	if err != nil {
		return sharedDomain.Money{}, err
	}
	return result, nil
}

// findByInvoiceSQLC mirrors findByInvoiceGORM over the pilot pool. Tenant
// scoping comes from database.TenantFromContext(ctx) since FindByInvoice
// carries no tenantID parameter (same posture as SumByInvoice above).
func (r *PaymentAllocationRepository) findByInvoiceSQLC(ctx context.Context, invoiceID sharedDomain.ID) ([]domain.PaymentAllocation, error) {
	tenantID := database.TenantFromContext(ctx)
	userRole := database.UserRoleFromContext(ctx)

	var allocations []domain.PaymentAllocation
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID, userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := financialsqlc.NewQuerier(tx).ListPaymentAllocationsByInvoice(ctx, idToPgUUID(invoiceID))
			if err != nil {
				return err
			}
			allocations = paymentAllocationRowsToDomain(rows)
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("failed to find allocations by invoice: %w", err)
	}
	return allocations, nil
}

// findByPaymentSQLC mirrors findByPaymentGORM over the pilot pool. Tenant
// scoping comes from database.TenantFromContext(ctx) since FindByPayment
// carries no tenantID parameter.
func (r *PaymentAllocationRepository) findByPaymentSQLC(ctx context.Context, paymentID sharedDomain.ID) ([]domain.PaymentAllocation, error) {
	tenantID := database.TenantFromContext(ctx)
	userRole := database.UserRoleFromContext(ctx)

	var allocations []domain.PaymentAllocation
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID, userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := financialsqlc.NewQuerier(tx).ListPaymentAllocationsByPayment(ctx, idToPgUUID(paymentID))
			if err != nil {
				return err
			}
			allocations = paymentAllocationRowsToDomain(rows)
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("failed to find allocations by payment: %w", err)
	}
	return allocations, nil
}

// findByReceiptRefSQLC mirrors findByReceiptRefGORM over the pilot pool.
// Unlike FindByInvoice/FindByPayment, the GORM path DOES filter by an
// explicit tenant_id predicate here, so tenantID is a function argument (not
// database.TenantFromContext) and the sqlc query carries the same predicate.
func (r *PaymentAllocationRepository) findByReceiptRefSQLC(ctx context.Context, tenantID sharedDomain.ID, receiptRef string) ([]domain.PaymentAllocation, error) {
	userRole := database.UserRoleFromContext(ctx)

	var allocations []domain.PaymentAllocation
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := financialsqlc.NewQuerier(tx).ListPaymentAllocationsByReceiptRef(ctx, financialdb.ListPaymentAllocationsByReceiptRefParams{
				TenantID:   idToPgUUID(tenantID),
				ReceiptRef: receiptRef,
			})
			if err != nil {
				return err
			}
			allocations = paymentAllocationRowsToDomain(rows)
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("failed to find allocations by receipt ref: %w", err)
	}
	return allocations, nil
}

// paymentAllocationRowToDomain maps a generated sqlc row onto the domain
// entity. Method/ReceiptRef are plain (non-pointer) strings on the domain
// struct, so a NULL column decodes to "" via .String, matching GORM's Scan
// behaviour for a nullable varchar into a non-nullable string field.
func paymentAllocationRowToDomain(row financialdb.FinancialPaymentAllocation) domain.PaymentAllocation {
	a := domain.PaymentAllocation{
		PaymentID:  pgUUIDToID(row.PaymentID),
		InvoiceID:  pgUUIDToID(row.InvoiceID),
		Amount:     row.Amount,
		Method:     row.Method.String,
		ReceiptRef: row.ReceiptRef.String,
	}
	a.ID = pgUUIDToID(row.ID)
	a.TenantID = pgUUIDToID(row.TenantID)
	a.CreatedBy = pgUUIDToID(row.CreatedBy)
	a.UpdatedBy = pgUUIDToID(row.UpdatedBy)
	if row.AppliedAt.Valid {
		a.AppliedAt = row.AppliedAt.Time
	}
	if row.CreatedAt.Valid {
		a.CreatedAt = row.CreatedAt.Time
	}
	if row.UpdatedAt.Valid {
		a.UpdatedAt = row.UpdatedAt.Time
	}
	return a
}

// paymentAllocationRowsToDomain maps a page of generated sqlc rows onto
// domain entities, always returning a non-nil (possibly empty) slice —
// matching GORM's Find() semantics, which never returns a nil slice for a
// successful zero-row query.
func paymentAllocationRowsToDomain(rows []financialdb.FinancialPaymentAllocation) []domain.PaymentAllocation {
	allocations := make([]domain.PaymentAllocation, 0, len(rows))
	for _, row := range rows {
		allocations = append(allocations, paymentAllocationRowToDomain(row))
	}
	return allocations
}
