package repositories

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	financialServices "maagi/internal/modules/financial/application/services"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// PaymentBatchRepository is the pgx implementation of the paymentBatchRepository
// port (financial/application/services). It backs PaymentBatchService's read +
// retry + completion operations over financial.payment_batches and
// financial.payment_batch_rows, replacing the service's former GORM access so the
// application layer is driver-free. All operations are tenant-scoped via RLS
// (database.InTenantTx sets the tenant GUC) plus an explicit tenant_id predicate.
//
// UUID columns are cast to/from text (::text on read, $n::uuid on write) because
// the callers carry ids as strings — matching the prior GORM scan-into-string
// behaviour.
type PaymentBatchRepository struct {
	pilotPool *pgxpool.Pool
}

// NewPaymentBatchRepository builds a PaymentBatchRepository over the RLS-fenced pool.
func NewPaymentBatchRepository(pool *pgxpool.Pool) *PaymentBatchRepository {
	return &PaymentBatchRepository{pilotPool: pool}
}

const paymentBatchСolsHint = "" // (placeholder to keep gofmt stable; not used)

// batchSelectColumns is the fixed column order for scanPaymentBatch.
const batchSelectColumns = `
	id::text, tenant_id::text, status, total_rows, succeeded_rows, failed_rows,
	created_by::text, created_at, updated_at, auto_deliver_statements, completed_at,
	payment_method, external_reference, statements_generated, statements_delivered`

func scanPaymentBatch(row pgx.Row) (*financialServices.PaymentBatchRecord, error) {
	var b financialServices.PaymentBatchRecord
	if err := row.Scan(
		&b.ID, &b.TenantID, &b.Status, &b.TotalRows, &b.SucceededRows, &b.FailedRows,
		&b.CreatedBy, &b.CreatedAt, &b.UpdatedAt, &b.AutoDeliverStatements, &b.CompletedAt,
		&b.PaymentMethod, &b.ExternalReference, &b.StatementsGenerated, &b.StatementsDelivered,
	); err != nil {
		return nil, err
	}
	return &b, nil
}

const batchRowSelectColumns = `
	id::text, batch_id::text, tenant_id::text, owner_id::text, owner_name, state,
	amount_amount, amount_currency, error_code, created_at, updated_at,
	COALESCE((SELECT CASE WHEN COALESCE(NULLIF(o.owner_type, ''), 'individual') IN ('individual', 'individual_enterprise')
	                      THEN NULLIF(o.salutation, '') END
	            FROM owner.owners o
	           WHERE o.id = payment_batch_rows.owner_id AND o.tenant_id = payment_batch_rows.tenant_id), '') AS owner_salutation`

func scanPaymentBatchRow(rows pgx.Rows) (financialServices.PaymentBatchRowRecord, error) {
	var r financialServices.PaymentBatchRowRecord
	err := rows.Scan(
		&r.ID, &r.BatchID, &r.TenantID, &r.OwnerID, &r.OwnerName, &r.State,
		&r.AmountAmount, &r.AmountCurrency, &r.ErrorCode, &r.CreatedAt, &r.UpdatedAt,
		&r.OwnerSalutation,
	)
	return r, err
}

// GetBatch loads a batch by id, tenant-scoped. Returns
// financialServices.ErrPaymentBatchNotFound when absent.
func (r *PaymentBatchRepository) GetBatch(ctx context.Context, tenantID sharedDomain.ID, batchID string) (*financialServices.PaymentBatchRecord, error) {
	var out *financialServices.PaymentBatchRecord
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			b, scanErr := scanPaymentBatch(tx.QueryRow(ctx,
				`SELECT `+batchSelectColumns+` FROM financial.payment_batches WHERE id = $1::uuid AND tenant_id = $2::uuid`,
				batchID, tenantID.String()))
			if scanErr != nil {
				if errors.Is(scanErr, pgx.ErrNoRows) {
					return financialServices.ErrPaymentBatchNotFound
				}
				return fmt.Errorf("get payment batch: %w", scanErr)
			}
			out = b
			return nil
		})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// GetRows returns all rows for a batch, oldest first.
func (r *PaymentBatchRepository) GetRows(ctx context.Context, tenantID sharedDomain.ID, batchID string) ([]financialServices.PaymentBatchRowRecord, error) {
	return r.queryRows(ctx, tenantID,
		`SELECT `+batchRowSelectColumns+` FROM financial.payment_batch_rows
		 WHERE batch_id = $1::uuid AND tenant_id = $2::uuid ORDER BY created_at ASC`,
		batchID, tenantID.String())
}

// GetRowsByState returns rows in the given state for a batch (unordered, matching
// the prior GORM Find without an Order clause).
func (r *PaymentBatchRepository) GetRowsByState(ctx context.Context, tenantID sharedDomain.ID, batchID string, state financialServices.BatchRowState) ([]financialServices.PaymentBatchRowRecord, error) {
	return r.queryRows(ctx, tenantID,
		`SELECT `+batchRowSelectColumns+` FROM financial.payment_batch_rows
		 WHERE batch_id = $1::uuid AND tenant_id = $2::uuid AND state = $3`,
		batchID, tenantID.String(), string(state))
}

func (r *PaymentBatchRepository) queryRows(ctx context.Context, tenantID sharedDomain.ID, sql string, args ...interface{}) ([]financialServices.PaymentBatchRowRecord, error) {
	var out []financialServices.PaymentBatchRowRecord
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			rows, qErr := tx.Query(ctx, sql, args...)
			if qErr != nil {
				return qErr
			}
			defer rows.Close()
			for rows.Next() {
				rec, scanErr := scanPaymentBatchRow(rows)
				if scanErr != nil {
					return scanErr
				}
				out = append(out, rec)
			}
			return rows.Err()
		})
	if err != nil {
		return nil, fmt.Errorf("query payment batch rows: %w", err)
	}
	return out, nil
}

// CountRowsByState counts rows in the given state for a batch.
func (r *PaymentBatchRepository) CountRowsByState(ctx context.Context, tenantID sharedDomain.ID, batchID string, state financialServices.BatchRowState) (int64, error) {
	var count int64
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return tx.QueryRow(ctx,
				`SELECT COUNT(*) FROM financial.payment_batch_rows
				 WHERE batch_id = $1::uuid AND tenant_id = $2::uuid AND state = $3`,
				batchID, tenantID.String(), string(state)).Scan(&count)
		})
	if err != nil {
		return 0, fmt.Errorf("count payment batch rows: %w", err)
	}
	return count, nil
}

// RequeueFailedRows resets failed rows → queued (clearing error_code) and returns
// the rows affected.
func (r *PaymentBatchRepository) RequeueFailedRows(ctx context.Context, tenantID sharedDomain.ID, batchID string) (int64, error) {
	var affected int64
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			tag, execErr := tx.Exec(ctx,
				`UPDATE financial.payment_batch_rows
				 SET state = $4, error_code = NULL, updated_at = $5
				 WHERE batch_id = $1::uuid AND tenant_id = $2::uuid AND state = $3`,
				batchID, tenantID.String(), string(financialServices.BatchRowStateFailed),
				string(financialServices.BatchRowStateQueued), time.Now().UTC())
			if execErr != nil {
				return execErr
			}
			affected = tag.RowsAffected()
			return nil
		})
	if err != nil {
		return 0, fmt.Errorf("requeue failed rows: %w", err)
	}
	return affected, nil
}

// UpdateBatchStatusAndFailedRows sets a batch's status + failed_rows counter.
func (r *PaymentBatchRepository) UpdateBatchStatusAndFailedRows(ctx context.Context, tenantID sharedDomain.ID, batchID string, status financialServices.BatchStatus, failedRows int) error {
	return r.exec(ctx, tenantID,
		`UPDATE financial.payment_batches SET status = $3, failed_rows = $4, updated_at = $5
		 WHERE id = $1::uuid AND tenant_id = $2::uuid`,
		batchID, tenantID.String(), string(status), failedRows, time.Now().UTC())
}

// MarkBatchCompleted transitions a batch to completed, optionally stamping
// payment_method / external_reference (only when non-nil, matching the prior
// conditional GORM update).
func (r *PaymentBatchRepository) MarkBatchCompleted(ctx context.Context, tenantID sharedDomain.ID, batchID string, completedAt time.Time, paymentMethod, externalReference *string) error {
	return r.exec(ctx, tenantID,
		`UPDATE financial.payment_batches
		 SET status = $3, completed_at = $4, updated_at = $4,
		     payment_method = COALESCE($5, payment_method),
		     external_reference = COALESCE($6, external_reference)
		 WHERE id = $1::uuid AND tenant_id = $2::uuid`,
		batchID, tenantID.String(), string(financialServices.BatchStatusCompleted),
		completedAt, paymentMethod, externalReference)
}

// UpdateStatementCounts sets the statement generation/delivery counters.
func (r *PaymentBatchRepository) UpdateStatementCounts(ctx context.Context, tenantID sharedDomain.ID, batchID string, generated, delivered int) error {
	return r.exec(ctx, tenantID,
		`UPDATE financial.payment_batches
		 SET statements_generated = $3, statements_delivered = $4, updated_at = $5
		 WHERE id = $1::uuid AND tenant_id = $2::uuid`,
		batchID, tenantID.String(), generated, delivered, time.Now().UTC())
}

func (r *PaymentBatchRepository) exec(ctx context.Context, tenantID sharedDomain.ID, sql string, args ...interface{}) error {
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			_, execErr := tx.Exec(ctx, sql, args...)
			return execErr
		})
	if err != nil {
		return fmt.Errorf("update payment batch: %w", err)
	}
	return nil
}
