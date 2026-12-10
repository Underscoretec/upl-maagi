package repositories

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// StatementAttentionReader counts what makes an owner statement worth a second
// look before it is sent (services.StatementAttentionReader): the owner's lines
// still held for review, and the advances disbursed or manual adjustments
// posted in the statement's period. Reads run in the agency's RLS scope.
type StatementAttentionReader struct {
	pool *pgxpool.Pool
}

// NewStatementAttentionReader builds the reader over the RLS-fenced pool.
func NewStatementAttentionReader(pool *pgxpool.Pool) *StatementAttentionReader {
	return &StatementAttentionReader{pool: pool}
}

// HeldLines counts the owner's lines held in the review bucket, not yet decided.
func (r *StatementAttentionReader) HeldLines(ctx context.Context, tenantID, ownerID domain.ID) (int, error) {
	var n int
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		return tx.QueryRow(ctx, `
			SELECT count(*) FROM financial.review_items
			WHERE tenant_id = $1 AND owner_id = $2 AND status = 'pending'`,
			tenantID.String(), ownerID.String()).Scan(&n)
	})
	return n, err
}

// AdvancesOrAdjustments counts the owner's advances disbursed and manual
// adjustments posted within [start, end].
func (r *StatementAttentionReader) AdvancesOrAdjustments(ctx context.Context, tenantID, ownerID domain.ID, start, end time.Time) (int, error) {
	var n int
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		return tx.QueryRow(ctx, `
			SELECT
			  (SELECT count(*) FROM financial.owner_advances
			    WHERE tenant_id = $1 AND owner_id = $2 AND disbursed_at BETWEEN $3 AND $4)
			+ (SELECT count(*) FROM financial.transactions
			    WHERE tenant_id = $1 AND client_id = $2 AND category = 'manual_adjustment'
			      AND transaction_date BETWEEN $5::date AND $6::date)`,
			tenantID.String(), ownerID.String(), start, end,
			start.Format("2006-01-02"), end.Format("2006-01-02")).Scan(&n)
	})
	return n, err
}
