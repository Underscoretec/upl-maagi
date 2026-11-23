package repositories

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// payment_reconciliation_reader.go — cross-tenant discovery of stuck-pending
// payments for the reconciliation sweeper (mobile-money Phase 0, P0-4). The sweeper
// runs on the background scheduler with no tenant in scope, so this reads via the
// SECURITY DEFINER function financial.list_stuck_pending_payments in a system tx
// (no app.current_tenant_id) — mirroring the recurring-expense sweep.

// StuckPayment is the minimal identity of a stuck-pending payment: enough to
// resolve its gateway (tenant + provider) and reconcile it (id).
type StuckPayment struct {
	ID       sharedDomain.ID
	TenantID sharedDomain.ID
	Provider string
}

// PaymentReconciliationReader lists stuck-pending payments across tenants.
type PaymentReconciliationReader struct {
	pilotPool *pgxpool.Pool
}

// NewPaymentReconciliationReader binds the reader to the sqlc pilot pool.
func NewPaymentReconciliationReader(pool *pgxpool.Pool) *PaymentReconciliationReader {
	return &PaymentReconciliationReader{pilotPool: pool}
}

// ListStuckPending returns up to limit payments in pending/processing whose
// created_at is before `before`, across all tenants.
func (r *PaymentReconciliationReader) ListStuckPending(ctx context.Context, before time.Time, limit int) ([]StuckPayment, error) {
	var out []StuckPayment
	err := database.RunInSystemTx(ctx, r.pilotPool, func(ctx context.Context, tx pgx.Tx) error {
		rows, err := tx.Query(ctx,
			"SELECT id, tenant_id, provider FROM financial.list_stuck_pending_payments($1, $2)",
			pgTimestamptzFromTime(before), int32(limit))
		if err != nil {
			return fmt.Errorf("query stuck pending payments (pgx): %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			var id, tenantID pgtype.UUID
			var provider string
			if err := rows.Scan(&id, &tenantID, &provider); err != nil {
				return fmt.Errorf("scan stuck payment: %w", err)
			}
			out = append(out, StuckPayment{
				ID:       pgUUIDToID(id),
				TenantID: pgUUIDToID(tenantID),
				Provider: provider,
			})
		}
		return rows.Err()
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}
