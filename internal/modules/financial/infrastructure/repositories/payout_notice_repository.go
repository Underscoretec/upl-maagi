package repositories

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/financial/application/services"
	financialsqlc "maagi/internal/modules/financial/infrastructure/sqlc"
	financialdb "maagi/internal/modules/financial/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// PayoutNoticeRepository records the payout notices sent to owners (payout_notices.sql).
// It implements services.PayoutNoticeLog.
type PayoutNoticeRepository struct {
	pilotPool *pgxpool.Pool
}

// NewPayoutNoticeRepository builds the repository.
func NewPayoutNoticeRepository(pilotPool *pgxpool.Pool) *PayoutNoticeRepository {
	return &PayoutNoticeRepository{pilotPool: pilotPool}
}

var _ services.PayoutNoticeLog = (*PayoutNoticeRepository)(nil)

func (r *PayoutNoticeRepository) run(ctx context.Context, tenantID sharedDomain.ID, fn func(ctx context.Context, q financialdb.Querier) error) error {
	return database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return fn(ctx, financialsqlc.NewQuerier(tx))
		})
}

// RecordPayoutNotice records one notice; a second one for the same payout and channel is ignored.
func (r *PayoutNoticeRepository) RecordPayoutNotice(ctx context.Context, rec services.PayoutNoticeRecord) error {
	status := "sent"
	if rec.Failed {
		status = "failed"
	}
	return r.run(ctx, rec.TenantID, func(ctx context.Context, q financialdb.Querier) error {
		return q.RecordPayoutNotice(ctx, financialdb.RecordPayoutNoticeParams{
			TenantID: idToPgUUID(rec.TenantID), DisbursementID: idToPgUUID(rec.DisbursementID), OwnerID: idToPgUUID(rec.OwnerID),
			Channel: rec.Channel, SentTo: rec.SentTo, Text: rec.Text, Status: status,
			Error: pgtype.Text{String: rec.Error, Valid: rec.Error != ""},
		})
	})
}

// PayoutNoticeSent is one notice as recorded.
type PayoutNoticeSent struct {
	Channel   string
	SentTo    string
	Text      string
	Status    string
	Error     string
	CreatedAt time.Time
}

// ListForDisbursement returns the notices recorded for a payout, oldest first.
func (r *PayoutNoticeRepository) ListForDisbursement(ctx context.Context, tenantID, disbursementID sharedDomain.ID) ([]PayoutNoticeSent, error) {
	var out []PayoutNoticeSent
	err := r.run(ctx, tenantID, func(ctx context.Context, q financialdb.Querier) error {
		rows, err := q.ListPayoutNotices(ctx, financialdb.ListPayoutNoticesParams{
			TenantID: idToPgUUID(tenantID), DisbursementID: idToPgUUID(disbursementID),
		})
		if err != nil {
			return err
		}
		for _, row := range rows {
			out = append(out, PayoutNoticeSent{
				Channel: row.Channel, SentTo: row.SentTo, Text: row.Text, Status: row.Status, Error: row.Error,
				CreatedAt: row.CreatedAt.Time,
			})
		}
		return nil
	})
	return out, err
}
