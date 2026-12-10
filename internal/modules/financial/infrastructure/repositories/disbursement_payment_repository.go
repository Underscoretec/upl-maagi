package repositories

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	domain "maagi/internal/modules/financial/domain"
	financialsqlc "maagi/internal/modules/financial/infrastructure/sqlc"
	financialdb "maagi/internal/modules/financial/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// DisbursementPaymentRepository stores the payments that settle a payout, on
// sqlc/pgx. Both methods run through database.InTenantTx: they enlist in the
// caller's unit-of-work when the ctx carries one (DisbursementService records a
// payment, its ledger transaction and the disbursement update atomically) and
// open their own tenant-scoped tx otherwise.
type DisbursementPaymentRepository struct {
	pilotPool *pgxpool.Pool
}

// NewDisbursementPaymentRepository constructs the repository over the pilot pool.
func NewDisbursementPaymentRepository(pool *pgxpool.Pool) *DisbursementPaymentRepository {
	return &DisbursementPaymentRepository{pilotPool: pool}
}

var _ domain.DisbursementPaymentRepository = (*DisbursementPaymentRepository)(nil)

// Create inserts one payment.
func (r *DisbursementPaymentRepository) Create(ctx context.Context, p *domain.DisbursementPayment) error {
	err := database.InTenantTx(ctx, r.pilotPool, p.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return financialsqlc.NewQuerier(tx).CreateDisbursementPayment(ctx, financialdb.CreateDisbursementPaymentParams{
				ID:             idToPgUUID(p.ID),
				TenantID:       idToPgUUID(p.TenantID),
				DisbursementID: idToPgUUID(p.DisbursementID),
				Amount:         p.Amount,
				Channel:        p.Channel,
				ChannelDetail:  p.ChannelDetail,
				RecipientType:  string(p.RecipientType),
				RecipientName:  p.RecipientName,
				PaidAt:         pgTimestamptzFromTime(p.PaidAt),
				Reference:      p.Reference,
				DocumentID:     optionalPgUUID(p.DocumentID),
				TransactionID:  optionalPgUUID(p.TransactionID),
				CreatedAt:      pgTimestamptzFromTime(p.CreatedAt),
				CreatedBy:      idToPgUUID(p.CreatedBy),
			})
		})
	if err != nil {
		return fmt.Errorf("failed to create disbursement payment: %w", err)
	}
	return nil
}

// ListByDisbursement returns a payout's payments, oldest first. Never nil.
func (r *DisbursementPaymentRepository) ListByDisbursement(ctx context.Context, disbursementID, tenantID sharedDomain.ID) ([]*domain.DisbursementPayment, error) {
	out := []*domain.DisbursementPayment{}
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := financialsqlc.NewQuerier(tx).ListDisbursementPayments(ctx, financialdb.ListDisbursementPaymentsParams{
				TenantID:       idToPgUUID(tenantID),
				DisbursementID: idToPgUUID(disbursementID),
			})
			if err != nil {
				return err
			}
			for _, row := range rows {
				out = append(out, disbursementPaymentRowToDomain(row))
			}
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("failed to list disbursement payments: %w", err)
	}
	return out, nil
}

func disbursementPaymentRowToDomain(row financialdb.FinancialDisbursementPayment) *domain.DisbursementPayment {
	p := &domain.DisbursementPayment{
		ID:             pgUUIDToID(row.ID),
		TenantID:       pgUUIDToID(row.TenantID),
		DisbursementID: pgUUIDToID(row.DisbursementID),
		Amount:         row.Amount,
		Channel:        row.Channel,
		ChannelDetail:  row.ChannelDetail,
		RecipientType:  domain.PaymentRecipient(row.RecipientType),
		RecipientName:  row.RecipientName,
		Reference:      row.Reference,
		DocumentID:     pgUUIDToIDPtr(row.DocumentID),
		TransactionID:  pgUUIDToIDPtr(row.TransactionID),
		CreatedBy:      pgUUIDToID(row.CreatedBy),
	}
	if row.PaidAt.Valid {
		p.PaidAt = row.PaidAt.Time
	}
	if row.CreatedAt.Valid {
		p.CreatedAt = row.CreatedAt.Time
	}
	return p
}
