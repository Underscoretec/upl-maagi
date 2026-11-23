package repositories

import (
	"context"
	"encoding/json"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	ownerdb "maagi/internal/modules/owner/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/database/pgconv"
)

// OwnerPaymentBatchWriter performs the payout-batch writes PaymentBatchService
// needs, ctx-only: called inside a persistence.TxManager.WithinTenantTx block it
// enlists in that transaction (via InTenantTx → PgxTxFromContext), so the
// per-owner owner_payments rows and the Transactions the caller records land
// atomically. It replaces the service's former tx.Create / tx.Exec GORM writes.
type OwnerPaymentBatchWriter struct {
	pilotPool *pgxpool.Pool
}

// NewOwnerPaymentBatchWriter builds a writer over the RLS-fenced pool.
func NewOwnerPaymentBatchWriter(pool *pgxpool.Pool) *OwnerPaymentBatchWriter {
	return &OwnerPaymentBatchWriter{pilotPool: pool}
}

// OwnerPaymentRowInput carries the owner.owner_payments column values. It uses
// only primitive/std types so the application-layer port that names it stays
// free of any infrastructure import.
type OwnerPaymentRowInput struct {
	ID              string
	OwnerID         string
	PaymentType     string
	Amount          float64
	Currency        string
	PaymentDate     time.Time
	PaymentMethod   string
	ReferenceNumber string
	Description     string
	Status          string
	Metadata        string
	CreatedBy       string
}

// InsertOwnerPayment inserts one owner.owner_payments row on the ambient tenant
// transaction.
func (w *OwnerPaymentBatchWriter) InsertOwnerPayment(ctx context.Context, tenantID sharedDomain.ID, p OwnerPaymentRowInput) error {
	meta := json.RawMessage(p.Metadata)
	if len(meta) == 0 {
		meta = json.RawMessage("{}")
	}
	return database.InTenantTx(ctx, w.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return ownerdb.New(tx).InsertOwnerPayment(ctx, ownerdb.InsertOwnerPaymentParams{
				ID:              pgconv.UUIDStringToPg(p.ID),
				OwnerID:         pgconv.UUIDStringToPg(p.OwnerID),
				PaymentType:     p.PaymentType,
				Amount:          pgconv.PgNumeric(p.Amount),
				Currency:        pgconv.PgText(p.Currency),
				PaymentDate:     pgconv.PgDate(p.PaymentDate),
				PaymentMethod:   pgconv.PgText(p.PaymentMethod),
				ReferenceNumber: pgconv.PgText(p.ReferenceNumber),
				Description:     pgconv.PgText(p.Description),
				Status:          pgconv.PgText(p.Status),
				Metadata:        meta,
				CreatedBy:       pgconv.UUIDStringToPg(p.CreatedBy),
			})
		})
}

// MarkBatchApproved advances a batch header row to approved. It opens its own
// tenant-scoped tx (best-effort, deliberately NOT enlisted in the caller's
// unit-of-work) so a missing/absent owner.payment_batches row cannot abort the
// per-owner writes — mirroring the service's original swallow-on-error state
// update. The caller decides whether to log a failure.
func (w *OwnerPaymentBatchWriter) MarkBatchApproved(ctx context.Context, tenantID, batchID, approvedBy sharedDomain.ID) error {
	return database.RunInTenantTx(ctx, w.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `
				UPDATE owner.payment_batches
				SET status = 'approved', approved_at = NOW(), approved_by = $1::uuid
				WHERE id = $2::uuid`,
				approvedBy.String(), batchID.String())
			return err
		})
}
