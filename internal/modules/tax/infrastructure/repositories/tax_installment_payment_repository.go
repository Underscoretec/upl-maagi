package repositories

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/tax/domain"
	taxsqlc "maagi/internal/modules/tax/infrastructure/sqlc"
	taxdb "maagi/internal/modules/tax/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// SqlcInstallmentPaymentRepository records what an instalment is paid (property tax redesign P0.4a). Every payment
// applied to an instalment is a tax.tax_payments row linked to it, and the instalment's paid_amount and status are
// recomputed from its completed payments under a row lock: replaying a payment never pays an instalment twice.
type SqlcInstallmentPaymentRepository struct {
	pool *pgxpool.Pool
}

// NewSqlcInstallmentPaymentRepository builds the repository over the RLS-subject pool.
func NewSqlcInstallmentPaymentRepository(pool *pgxpool.Pool) *SqlcInstallmentPaymentRepository {
	return &SqlcInstallmentPaymentRepository{pool: pool}
}

// InstallmentPaid is an instalment's paid amount and status after a recompute.
type InstallmentPaid struct {
	PaidAmount int64
	Status     domain.InstallmentStatus
	// Applied is false when the payment was already recorded (a replay).
	Applied bool
}

// LinkPaymentAndRecompute links a recorded payment to the instalment it pays and recomputes what it is paid.
func (r *SqlcInstallmentPaymentRepository) LinkPaymentAndRecompute(ctx context.Context, tenantID, paymentID, installmentID sharedDomain.ID) (*InstallmentPaid, error) {
	var out *InstallmentPaid
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), role(ctx), func(ctx context.Context, tx pgx.Tx) error {
		q := taxsqlc.NewQuerier(tx)
		if _, err := q.LockTaxInstallmentForPayment(ctx, taxdb.LockTaxInstallmentForPaymentParams{
			TenantID: idToPgUUID(tenantID), InstallmentID: idToPgUUID(installmentID)}); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return sharedDomain.NewNotFoundError("TaxInstallment", installmentID.String())
			}
			return fmt.Errorf("lock installment: %w", err)
		}
		rows, err := q.LinkTaxPaymentToInstallment(ctx, taxdb.LinkTaxPaymentToInstallmentParams{
			InstallmentID: idToPgUUID(installmentID), TenantID: idToPgUUID(tenantID), PaymentID: idToPgUUID(paymentID)})
		if err != nil {
			return fmt.Errorf("link payment: %w", err)
		}
		if rows == 0 {
			return sharedDomain.NewNotFoundError("TaxPayment", paymentID.String())
		}
		paid, err := recomputePaid(ctx, q, tenantID, installmentID)
		if err != nil {
			return err
		}
		paid.Applied = true
		out = paid
		return nil
	})
	return out, err
}

// RecomputePaid recomputes an instalment's paid amount and status from its payments (P0.4b calls it once its
// allocations are sent).
func (r *SqlcInstallmentPaymentRepository) RecomputePaid(ctx context.Context, tenantID, installmentID sharedDomain.ID) (*InstallmentPaid, error) {
	var out *InstallmentPaid
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), role(ctx), func(ctx context.Context, tx pgx.Tx) error {
		paid, err := recomputePaid(ctx, taxsqlc.NewQuerier(tx), tenantID, installmentID)
		out = paid
		return err
	})
	return out, err
}

func recomputePaid(ctx context.Context, q *taxdb.Queries, tenantID, installmentID sharedDomain.ID) (*InstallmentPaid, error) {
	row, err := q.RecomputeInstallmentPaidAmount(ctx, taxdb.RecomputeInstallmentPaidAmountParams{
		TenantID: idToPgUUID(tenantID), InstallmentID: idToPgUUID(installmentID)})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, sharedDomain.NewNotFoundError("TaxInstallment", installmentID.String())
	}
	if err != nil {
		return nil, fmt.Errorf("recompute installment paid amount: %w", err)
	}
	return &InstallmentPaid{PaidAmount: row.PaidAmount, Status: domain.InstallmentStatus(textVal(row.PaymentStatus))}, nil
}
