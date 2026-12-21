package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	domain "maagi/internal/modules/financial/domain"
	financialsqlc "maagi/internal/modules/financial/infrastructure/sqlc"
	financialdb "maagi/internal/modules/financial/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// payment_sqlc_reader.go holds the sqlc/pgx READ implementations for
// PaymentRepository — kept separate from the GORM implementation in
// payment_repository.go so the GORM path can be deleted as one file when the
// reads flag is retired (Track C — Phase 1). Each read runs through the
// generated querier bound to a database.RunInTenantTx (SET LOCAL ROLE +
// app.current_tenant_id), so RLS enforces the same tenant isolation the GORM
// path gets from TenantContextMiddleware. The queries carry no tenant_id
// predicate by design — RLS scopes them, even where the GORM path adds a
// redundant tenant_id filter on top (FindManualPaymentByReceiptRef) — and the
// not-found semantics match the GORM path exactly for each method.
//
// GetByID and GetByExternalReference take no tenantID parameter on the domain
// interface: the GORM path relies entirely on the ambient per-request RLS
// transaction that TenantContextMiddleware attaches to ctx via database.WithTx
// (database.GetDB(ctx, r.db)), which was itself opened using
// database.TenantFromContext(ctx) (set by the same middleware from the JWT
// tenant_id claim). The sqlc versions read that identical context value to scope
// the pgx tenant tx — same source of truth, different connection pool.
//
// Single-row, fixed-predicate reads migrated here:
//   - GetByID
//   - GetByExternalReference
//   - FindManualPaymentByReceiptRef
//
// Writes stay on GORM.
//
// PaymentRepository.GetByReference was removed outright (not migrated here):
// its query was `Where("reference = ?", reference)`, but financial.payments has
// no `reference` column at all (real columns are payment_number,
// payment_reference, reference_number, external_reference,
// processor_reference) — a pre-existing schema/domain drift. It could only ever
// error, its only callers (PaymentService/AuditedPaymentService.
// GetPaymentByReference) were not wired to any HTTP/gRPC handler, and there is
// no current demand for a replacement lookup.
//
// Aggregates wave: GetPaymentStats and GetPaymentVolumeByPeriod are also
// migrated here. Both take FIXED (tenantID, from, to[, period]) predicates — no
// dynamic filters — so despite being SUM/GROUP BY shapes rather than point
// reads, they qualify for the sqlc read path. Both sum the LEGACY `amount`
// numeric(15,2) column (× 100 for cents) — not the amount_json Money column —
// matching the GORM raw SQL exactly. GetPaymentStats' two GORM by-group queries
// (ByMethod/ByType) both GROUP BY the same payment_type column with the same
// predicate, so a single GetPaymentAmountsByType query supplies both maps here.
// GetPaymentVolumeByPeriod's day/week/month period switch is three fixed sqlc
// queries selected in Go, mirroring the GORM path's groupBy-string switch.
// Postgres DATE/TIMESTAMPTZ period columns are formatted with time.RFC3339Nano
// to match database/sql's time.Time→*string conversion, which is what GORM's
// raw-SQL Scan(&results) performs when scanning the `period` column into
// domain.PaymentVolume's string Period field.
//
// Final deferred-reads phase: every remaining paginated/list read is migrated
// here too — GetByTenant/GetByPayer/GetByPayee/GetByStatus/GetByDateRange
// (COUNT :one + a LIMIT/OFFSET :many page query, mirroring the renter_statement
// pagination precedent) and the unpaginated-but-still-list
// GetByProperty/GetByContract/GetByInvoice/GetPendingPayments/GetFailedPayments/
// GetExpiredPayments/GetCommissionPayments (a single :many query each). All
// carry the SAME fixed tenant_id (+ other) predicate and ORDER BY the GORM
// path uses, including the redundant explicit tenant_id filter alongside the
// RLS-scoped connection. Empty results map to a non-nil empty slice, matching
// GORM's Find() semantics. GetRetryablePayments is NOT migrated — its
// `retry_count < max_retries` predicate references a column that does not
// exist on financial.payments at all (pre-existing schema/domain drift, same
// class as the removed GetByReference); it stays on GORM (equally broken
// there) rather than inventing a column or dropping the predicate.

// getByIDSQLC mirrors getByIDGORM over the pilot pool. Tenant scoping comes from
// database.TenantFromContext(ctx) since GetByID carries no tenantID parameter.
func (r *PaymentRepository) getByIDSQLC(ctx context.Context, id sharedDomain.ID) (*domain.Payment, error) {
	tenantID := database.TenantFromContext(ctx)
	userRole := database.UserRoleFromContext(ctx)

	var result *domain.Payment
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID, userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := financialsqlc.NewQuerier(tx).GetPaymentByID(ctx, idToPgUUID(id))
			if err != nil {
				return err
			}
			result = paymentRowToDomain(row)
			return nil
		})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, sharedDomain.NewDomainError("payment_not_found", "Payment not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get payment: %w", err)
	}
	return result, nil
}

// getByExternalReferenceSQLC mirrors getByExternalReferenceGORM over the pilot
// pool. Tenant scoping comes from database.TenantFromContext(ctx) since
// GetByExternalReference carries no tenantID parameter.
func (r *PaymentRepository) getByExternalReferenceSQLC(ctx context.Context, externalRef string) (*domain.Payment, error) {
	tenantID := database.TenantFromContext(ctx)
	userRole := database.UserRoleFromContext(ctx)

	var result *domain.Payment
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID, userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := financialsqlc.NewQuerier(tx).GetPaymentByExternalReference(ctx, externalRef)
			if err != nil {
				return err
			}
			result = paymentRowToDomain(row)
			return nil
		})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, sharedDomain.NewDomainError("payment_not_found", "Payment not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get payment by external reference: %w", err)
	}
	return result, nil
}

// findManualPaymentByReceiptRefSQLC mirrors findManualPaymentByReceiptRefGORM
// over the pilot pool. Returns (nil, nil) when receiptRef is empty (no lookup
// key) or when no matching record exists, matching the GORM path exactly.
func (r *PaymentRepository) findManualPaymentByReceiptRefSQLC(ctx context.Context, tenantID sharedDomain.ID, receiptRef string) (*domain.Payment, error) {
	if receiptRef == "" {
		return nil, nil
	}
	userRole := database.UserRoleFromContext(ctx)

	var result *domain.Payment
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := financialsqlc.NewQuerier(tx).FindManualPaymentByReceiptRef(ctx,
				financialdb.FindManualPaymentByReceiptRefParams{
					TenantID:          idToPgUUID(tenantID),
					ExternalReference: receiptRef,
				})
			if err != nil {
				return err
			}
			result = paymentRowToDomain(row)
			return nil
		})
	if errors.Is(err, pgx.ErrNoRows) {
		// No matching record — the GORM path returns (nil, nil) here too.
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("find manual payment by receipt ref: %w", err)
	}
	return result, nil
}

// getPaymentStatsSQLC mirrors getPaymentStatsGORM over the pilot pool: a
// totals aggregate (:one) plus a single by-payment_type breakdown (:many) that
// supplies BOTH ByMethod and ByType — see the file header note on why the two
// GORM queries collapse into one here. tenantID is a function argument here
// (not database.TenantFromContext), matching the GORM path's explicit
// Where("tenant_id = ?", tenantID) predicate.
func (r *PaymentRepository) getPaymentStatsSQLC(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time) (*domain.PaymentStats, error) {
	userRole := database.UserRoleFromContext(ctx)

	stats := &domain.PaymentStats{
		TenantID: tenantID,
		Period:   fmt.Sprintf("%s to %s", from.Format("2006-01-02"), to.Format("2006-01-02")),
		ByMethod: make(map[string]sharedDomain.Money),
		ByType:   make(map[string]sharedDomain.Money),
	}

	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			q := financialsqlc.NewQuerier(tx)

			totals, err := q.GetPaymentStatsTotals(ctx, financialdb.GetPaymentStatsTotalsParams{
				TenantID: idToPgUUID(tenantID),
				FromDate: pgTimestamptzFromTime(from),
				ToDate:   pgTimestamptzFromTime(to),
			})
			if err != nil {
				return err
			}
			stats.TotalCount = totals.TotalCount
			stats.TotalAmount = sharedDomain.Money{Amount: totals.TotalAmount, Currency: "XOF"}
			stats.CompletedCount = totals.CompletedCount
			stats.CompletedAmount = sharedDomain.Money{Amount: totals.CompletedAmount, Currency: "XOF"}
			stats.FailedCount = totals.FailedCount
			stats.PendingCount = totals.PendingCount
			if stats.TotalCount > 0 {
				stats.AvgAmount = sharedDomain.Money{Amount: totals.TotalAmount / stats.TotalCount, Currency: "XOF"}
				stats.SuccessRate = float64(stats.CompletedCount) / float64(stats.TotalCount) * 100
			}

			byType, err := q.GetPaymentAmountsByType(ctx, financialdb.GetPaymentAmountsByTypeParams{
				TenantID: idToPgUUID(tenantID),
				FromDate: pgTimestamptzFromTime(from),
				ToDate:   pgTimestamptzFromTime(to),
			})
			if err != nil {
				return err
			}
			for _, row := range byType {
				money := sharedDomain.Money{Amount: row.Amount, Currency: "XOF"}
				stats.ByMethod[row.PaymentType] = money
				stats.ByType[row.PaymentType] = money
			}
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("failed to get payment stats: %w", err)
	}
	return stats, nil
}

// getPaymentVolumeByPeriodSQLC mirrors getPaymentVolumeByPeriodGORM over the
// pilot pool: the period switch selects one of three fixed sqlc :many queries,
// matching the GORM path's groupBy-string switch exactly (including "day" for
// any unrecognized period, the GORM default). tenantID is a function argument
// here (not database.TenantFromContext), matching the GORM path's explicit
// Where("tenant_id = ?", tenantID) predicate.
func (r *PaymentRepository) getPaymentVolumeByPeriodSQLC(ctx context.Context, tenantID sharedDomain.ID, period string, from, to time.Time) ([]*domain.PaymentVolume, error) {
	userRole := database.UserRoleFromContext(ctx)

	var results []*domain.PaymentVolume
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			q := financialsqlc.NewQuerier(tx)
			switch period {
			case "week":
				rows, err := q.GetPaymentVolumeByWeek(ctx, financialdb.GetPaymentVolumeByWeekParams{
					TenantID: idToPgUUID(tenantID),
					FromDate: pgTimestamptzFromTime(from),
					ToDate:   pgTimestamptzFromTime(to),
				})
				if err != nil {
					return err
				}
				for _, row := range rows {
					results = append(results, &domain.PaymentVolume{
						Period: pgTimestamptzToRFC3339(row.Period),
						Amount: sharedDomain.Money{Amount: row.Amount, Currency: "XOF"},
						Count:  row.Count,
					})
				}
			case "month":
				rows, err := q.GetPaymentVolumeByMonth(ctx, financialdb.GetPaymentVolumeByMonthParams{
					TenantID: idToPgUUID(tenantID),
					FromDate: pgTimestamptzFromTime(from),
					ToDate:   pgTimestamptzFromTime(to),
				})
				if err != nil {
					return err
				}
				for _, row := range rows {
					results = append(results, &domain.PaymentVolume{
						Period: pgTimestamptzToRFC3339(row.Period),
						Amount: sharedDomain.Money{Amount: row.Amount, Currency: "XOF"},
						Count:  row.Count,
					})
				}
			default: // "day" and any unrecognized period, matching the GORM switch's default.
				rows, err := q.GetPaymentVolumeByDay(ctx, financialdb.GetPaymentVolumeByDayParams{
					TenantID: idToPgUUID(tenantID),
					FromDate: pgTimestamptzFromTime(from),
					ToDate:   pgTimestamptzFromTime(to),
				})
				if err != nil {
					return err
				}
				for _, row := range rows {
					results = append(results, &domain.PaymentVolume{
						Period: pgDateToRFC3339(row.Period),
						Amount: sharedDomain.Money{Amount: row.Amount, Currency: "XOF"},
						Count:  row.Count,
					})
				}
			}
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("failed to get payment volume by period: %w", err)
	}
	return results, nil
}

// getByTenantSQLC mirrors getByTenantGORM over the pilot pool: a COUNT :one
// plus a LIMIT/OFFSET :many page query, both carrying the same explicit
// tenant_id predicate the GORM path uses (redundant with RLS, kept for
// parity).
func (r *PaymentRepository) getByTenantSQLC(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Payment, int64, error) {
	userRole := database.UserRoleFromContext(ctx)
	tid := idToPgUUID(tenantID)
	lim, off := int32(limit), int32(offset)

	var (
		payments []*domain.Payment
		total    int64
	)
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			q := financialsqlc.NewQuerier(tx)
			var err error
			total, err = q.CountPaymentsByTenant(ctx, tid)
			if err != nil {
				return fmt.Errorf("count: %w", err)
			}
			rows, err := q.ListPaymentsByTenant(ctx, financialdb.ListPaymentsByTenantParams{
				TenantID: tid, Lim: lim, Off: off,
			})
			if err != nil {
				return fmt.Errorf("list: %w", err)
			}
			payments = paymentRowsToDomain(rows)
			return nil
		})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get payments: %w", err)
	}
	return payments, total, nil
}

// getByPayerSQLC mirrors getByPayerGORM over the pilot pool.
func (r *PaymentRepository) getByPayerSQLC(ctx context.Context, payerID, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Payment, int64, error) {
	userRole := database.UserRoleFromContext(ctx)
	pid, tid := idToPgUUID(payerID), idToPgUUID(tenantID)
	lim, off := int32(limit), int32(offset)

	var (
		payments []*domain.Payment
		total    int64
	)
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			q := financialsqlc.NewQuerier(tx)
			var err error
			total, err = q.CountPaymentsByPayer(ctx, financialdb.CountPaymentsByPayerParams{PayerID: pid, TenantID: tid})
			if err != nil {
				return fmt.Errorf("count payer payments: %w", err)
			}
			rows, err := q.ListPaymentsByPayer(ctx, financialdb.ListPaymentsByPayerParams{
				PayerID: pid, TenantID: tid, Lim: lim, Off: off,
			})
			if err != nil {
				return fmt.Errorf("list payer payments: %w", err)
			}
			payments = paymentRowsToDomain(rows)
			return nil
		})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get payer payments: %w", err)
	}
	return payments, total, nil
}

// getByPayeeSQLC mirrors getByPayeeGORM over the pilot pool.
func (r *PaymentRepository) getByPayeeSQLC(ctx context.Context, payeeID, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Payment, int64, error) {
	userRole := database.UserRoleFromContext(ctx)
	pid, tid := idToPgUUID(payeeID), idToPgUUID(tenantID)
	lim, off := int32(limit), int32(offset)

	var (
		payments []*domain.Payment
		total    int64
	)
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			q := financialsqlc.NewQuerier(tx)
			var err error
			total, err = q.CountPaymentsByPayee(ctx, financialdb.CountPaymentsByPayeeParams{PayeeID: pid, TenantID: tid})
			if err != nil {
				return fmt.Errorf("count payee payments: %w", err)
			}
			rows, err := q.ListPaymentsByPayee(ctx, financialdb.ListPaymentsByPayeeParams{
				PayeeID: pid, TenantID: tid, Lim: lim, Off: off,
			})
			if err != nil {
				return fmt.Errorf("list payee payments: %w", err)
			}
			payments = paymentRowsToDomain(rows)
			return nil
		})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get payee payments: %w", err)
	}
	return payments, total, nil
}

// getByStatusSQLC mirrors getByStatusGORM over the pilot pool.
func (r *PaymentRepository) getByStatusSQLC(ctx context.Context, status domain.PaymentStatus, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Payment, int64, error) {
	userRole := database.UserRoleFromContext(ctx)
	tid := idToPgUUID(tenantID)
	lim, off := int32(limit), int32(offset)
	st := string(status)

	var (
		payments []*domain.Payment
		total    int64
	)
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			q := financialsqlc.NewQuerier(tx)
			var err error
			total, err = q.CountPaymentsByStatus(ctx, financialdb.CountPaymentsByStatusParams{Status: st, TenantID: tid})
			if err != nil {
				return fmt.Errorf("count payments by status: %w", err)
			}
			rows, err := q.ListPaymentsByStatus(ctx, financialdb.ListPaymentsByStatusParams{
				Status: st, TenantID: tid, Lim: lim, Off: off,
			})
			if err != nil {
				return fmt.Errorf("list payments by status: %w", err)
			}
			payments = paymentRowsToDomain(rows)
			return nil
		})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get payments by status: %w", err)
	}
	return payments, total, nil
}

// getByDateRangeSQLC mirrors getByDateRangeGORM over the pilot pool.
func (r *PaymentRepository) getByDateRangeSQLC(ctx context.Context, tenantID sharedDomain.ID, startDate, endDate time.Time, limit, offset int) ([]*domain.Payment, int64, error) {
	userRole := database.UserRoleFromContext(ctx)
	tid := idToPgUUID(tenantID)
	from, to := pgTimestamptzFromTime(startDate), pgTimestamptzFromTime(endDate)
	lim, off := int32(limit), int32(offset)

	var (
		payments []*domain.Payment
		total    int64
	)
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			q := financialsqlc.NewQuerier(tx)
			var err error
			total, err = q.CountPaymentsByDateRange(ctx, financialdb.CountPaymentsByDateRangeParams{
				TenantID: tid, FromDate: from, ToDate: to,
			})
			if err != nil {
				return fmt.Errorf("count payments by date range: %w", err)
			}
			rows, err := q.ListPaymentsByDateRange(ctx, financialdb.ListPaymentsByDateRangeParams{
				TenantID: tid, FromDate: from, ToDate: to, Lim: lim, Off: off,
			})
			if err != nil {
				return fmt.Errorf("list payments by date range: %w", err)
			}
			payments = paymentRowsToDomain(rows)
			return nil
		})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get payments by date range: %w", err)
	}
	return payments, total, nil
}

// getByPropertySQLC mirrors getByPropertyGORM over the pilot pool. Unpaginated
// list — no COUNT companion, matching the domain interface's single-slice
// return.
func (r *PaymentRepository) getByPropertySQLC(ctx context.Context, propertyID, tenantID sharedDomain.ID) ([]*domain.Payment, error) {
	userRole := database.UserRoleFromContext(ctx)
	var payments []*domain.Payment
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := financialsqlc.NewQuerier(tx).ListPaymentsByProperty(ctx, financialdb.ListPaymentsByPropertyParams{
				PropertyID: idToPgUUID(propertyID), TenantID: idToPgUUID(tenantID),
			})
			if err != nil {
				return err
			}
			payments = paymentRowsToDomain(rows)
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("failed to get payments by property: %w", err)
	}
	return payments, nil
}

// getByContractSQLC mirrors getByContractGORM over the pilot pool.
func (r *PaymentRepository) getByContractSQLC(ctx context.Context, contractID, tenantID sharedDomain.ID) ([]*domain.Payment, error) {
	userRole := database.UserRoleFromContext(ctx)
	var payments []*domain.Payment
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := financialsqlc.NewQuerier(tx).ListPaymentsByContract(ctx, financialdb.ListPaymentsByContractParams{
				ContractID: idToPgUUID(contractID), TenantID: idToPgUUID(tenantID),
			})
			if err != nil {
				return err
			}
			payments = paymentRowsToDomain(rows)
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("failed to get payments by contract: %w", err)
	}
	return payments, nil
}

// getByInvoiceSQLC mirrors getByInvoiceGORM over the pilot pool.
func (r *PaymentRepository) getByInvoiceSQLC(ctx context.Context, invoiceID, tenantID sharedDomain.ID) ([]*domain.Payment, error) {
	userRole := database.UserRoleFromContext(ctx)
	var payments []*domain.Payment
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := financialsqlc.NewQuerier(tx).ListPaymentsByInvoiceID(ctx, financialdb.ListPaymentsByInvoiceIDParams{
				InvoiceID: idToPgUUID(invoiceID), TenantID: idToPgUUID(tenantID),
			})
			if err != nil {
				return err
			}
			payments = paymentRowsToDomain(rows)
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("failed to get payments by invoice: %w", err)
	}
	return payments, nil
}

// getPendingPaymentsSQLC mirrors getPendingPaymentsGORM over the pilot pool.
func (r *PaymentRepository) getPendingPaymentsSQLC(ctx context.Context, tenantID sharedDomain.ID, limit int) ([]*domain.Payment, error) {
	userRole := database.UserRoleFromContext(ctx)
	var payments []*domain.Payment
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := financialsqlc.NewQuerier(tx).ListPendingPayments(ctx, financialdb.ListPendingPaymentsParams{
				TenantID: idToPgUUID(tenantID), Lim: int32(limit),
			})
			if err != nil {
				return err
			}
			payments = paymentRowsToDomain(rows)
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("failed to get pending payments: %w", err)
	}
	return payments, nil
}

// getFailedPaymentsSQLC mirrors getFailedPaymentsGORM over the pilot pool.
func (r *PaymentRepository) getFailedPaymentsSQLC(ctx context.Context, tenantID sharedDomain.ID, limit int) ([]*domain.Payment, error) {
	userRole := database.UserRoleFromContext(ctx)
	var payments []*domain.Payment
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := financialsqlc.NewQuerier(tx).ListFailedPayments(ctx, financialdb.ListFailedPaymentsParams{
				TenantID: idToPgUUID(tenantID), Lim: int32(limit),
			})
			if err != nil {
				return err
			}
			payments = paymentRowsToDomain(rows)
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("failed to get failed payments: %w", err)
	}
	return payments, nil
}

// getExpiredPaymentsSQLC mirrors getExpiredPaymentsGORM over the pilot pool.
// `now` is computed here (not passed in), matching the GORM path's own
// time.Now().UTC() call inside the method body.
// getRetryablePaymentsSQLC mirrors GetRetryablePayments: failed payments with
// retries left, oldest first. The GORM predicate referenced a non-existent
// max_retries column (pre-existing drift); the sqlc query uses the schema
// default max of 3 (see ListRetryablePayments). No live caller.
func (r *PaymentRepository) getRetryablePaymentsSQLC(ctx context.Context, tenantID sharedDomain.ID) ([]*domain.Payment, error) {
	userRole := database.UserRoleFromContext(ctx)
	var payments []*domain.Payment
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := financialsqlc.NewQuerier(tx).ListRetryablePayments(ctx, idToPgUUID(tenantID))
			if err != nil {
				return err
			}
			payments = paymentRowsToDomain(rows)
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("failed to get retryable payments: %w", err)
	}
	return payments, nil
}

func (r *PaymentRepository) getExpiredPaymentsSQLC(ctx context.Context, tenantID sharedDomain.ID) ([]*domain.Payment, error) {
	userRole := database.UserRoleFromContext(ctx)
	now := time.Now().UTC()
	var payments []*domain.Payment
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := financialsqlc.NewQuerier(tx).ListExpiredPayments(ctx, financialdb.ListExpiredPaymentsParams{
				TenantID: idToPgUUID(tenantID), Now: pgTimestamptzFromTime(now),
			})
			if err != nil {
				return err
			}
			payments = paymentRowsToDomain(rows)
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("failed to get expired payments: %w", err)
	}
	return payments, nil
}

// getCommissionPaymentsSQLC mirrors getCommissionPaymentsGORM over the pilot pool.
func (r *PaymentRepository) getCommissionPaymentsSQLC(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time) ([]*domain.Payment, error) {
	userRole := database.UserRoleFromContext(ctx)
	var payments []*domain.Payment
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := financialsqlc.NewQuerier(tx).ListCommissionPayments(ctx, financialdb.ListCommissionPaymentsParams{
				TenantID: idToPgUUID(tenantID), FromDate: pgTimestamptzFromTime(from), ToDate: pgTimestamptzFromTime(to),
			})
			if err != nil {
				return err
			}
			payments = paymentRowsToDomain(rows)
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("failed to get commission payments: %w", err)
	}
	return payments, nil
}

// paymentRowsToDomain maps a page of generated sqlc rows onto domain entities,
// always returning a non-nil (possibly empty) slice — matching GORM's Find()
// semantics, which never returns a nil slice for a successful zero-row query.
func paymentRowsToDomain(rows []financialdb.FinancialPayment) []*domain.Payment {
	payments := make([]*domain.Payment, 0, len(rows))
	for _, row := range rows {
		payments = append(payments, paymentRowToDomain(row))
	}
	return payments
}

// pgDateToRFC3339 formats a non-null pgtype.Date with time.RFC3339Nano,
// matching database/sql's time.Time→*string conversion (convertAssignRows) —
// what GORM's raw-SQL Scan(&results) performs when scanning a DATE column
// straight into domain.PaymentVolume's string Period field.
func pgDateToRFC3339(d pgtype.Date) string {
	if !d.Valid {
		return ""
	}
	return d.Time.Format(time.RFC3339Nano)
}

// pgTimestamptzToRFC3339 is pgDateToRFC3339's TIMESTAMPTZ twin, used for the
// DATE_TRUNC('week'/'month', ...) period columns.
func pgTimestamptzToRFC3339(ts pgtype.Timestamptz) string {
	if !ts.Valid {
		return ""
	}
	return ts.Time.Format(time.RFC3339Nano)
}

// paymentRowToDomain maps a generated sqlc row onto the domain entity,
// producing the same shape the GORM path returns. Version is intentionally not
// mapped — the domain carries it via AggregateRoot with gorm:"-" (in-memory
// only), so the GORM read never populates it either.
//
// Columns selected (SELECT *) with no matching domain field are deliberately
// left unmapped, exactly as the GORM path's field-name convention leaves them:
// amount (legacy numeric, superseded by amount_json), payment_date,
// reference_number, processor_reference, processing_fee, notes, receipt_url,
// and payment_reference (redirected to a different column — see
// PaymentReference below).
func paymentRowToDomain(row financialdb.FinancialPayment) *domain.Payment {
	p := &domain.Payment{
		// PaymentReference is persisted to payment_number (gorm:"column:payment_number"),
		// not the payment_reference column, which is a separate, unmapped column.
		PaymentReference:     row.PaymentNumber,
		ExternalReference:    row.ExternalReference.String, // NULL ⇒ "", matching the GORM read
		Amount:               row.AmountJson,
		Currency:             row.Currency.String, // NULL ⇒ "", matching the GORM read
		Description:          row.Description.String,
		PayerID:              pgUUIDToID(row.PayerID), // NULL ⇒ zero ID, same as GORM's ID.Scan(nil)
		PayeeID:              pgUUIDToID(row.PayeeID),
		PayerEmail:           row.PayerEmail.String,
		PayerPhone:           row.PayerPhone.String,
		PaymentMethod:        domain.PaymentMethod(row.PaymentMethod.String),
		Provider:             row.Provider.String,
		ProviderDetails:      decodePaymentProviderDetails(row.ProviderDetails),
		Status:               domain.PaymentStatus(row.Status.String),
		StatusHistory:        sharedDomain.JSONRaw(row.StatusHistory),
		ProcessedAt:          pgTimestamptzPtr(row.ProcessedAt),
		CompletedAt:          pgTimestamptzPtr(row.CompletedAt),
		ExpiresAt:            pgTimestamptzPtr(row.ExpiresAt),
		PropertyID:           pgUUIDToIDPtr(row.PropertyID),
		ContractID:           pgUUIDToIDPtr(row.ContractID),
		InvoiceID:            pgUUIDToIDPtr(row.InvoiceID),
		CollectionAccountID:  pgUUIDToIDPtr(row.CollectionAccountID),
		PaymentType:          domain.PaymentType(row.PaymentType),
		Category:             row.Category.String,
		Tags:                 stringSliceFromBytes(row.Tags),
		Metadata:             sharedDomain.JSONRaw(row.Metadata),
		PaymentMethodDetails: sharedDomain.JSONRaw(row.PaymentMethodDetails),
		IPAddress:            row.IpAddress.String,
		UserAgent:            row.UserAgent.String,
		DeviceFingerprint:    row.DeviceFingerprint.String,
		ComplianceChecks:     sharedDomain.JSONRaw(row.ComplianceChecks),
		ErrorCode:            row.ErrorCode.String,
		ErrorMessage:         row.ErrorMessage.String,
		FailureReason:        row.FailureReason.String,
		RetryCount:           int(row.RetryCount.Int32),
		NextRetryAt:          pgTimestamptzPtr(row.NextRetryAt),
	}
	p.ID = pgUUIDToID(row.ID)
	p.TenantID = pgUUIDToID(row.TenantID)
	p.CreatedBy = pgUUIDToID(row.CreatedBy)
	p.UpdatedBy = pgUUIDToID(row.UpdatedBy)
	// InitiatedAt's DB column is nullable — NewPayment always sets it, so in
	// practice this is always populated; a NULL leaves the zero value rather
	// than reproducing a GORM scan error on that edge case.
	if row.InitiatedAt.Valid {
		p.InitiatedAt = row.InitiatedAt.Time
	}
	if row.CreatedAt.Valid {
		p.CreatedAt = row.CreatedAt.Time
	}
	if row.UpdatedAt.Valid {
		p.UpdatedAt = row.UpdatedAt.Time
	}
	return p
}

// decodePaymentProviderDetails decodes the provider_details jsonb column
// (stored by GORM's PaymentProviderDetails.Value()/Scan() as a JSON object)
// into the domain struct, matching that Scan() behavior. A NULL/empty column
// yields the zero-value struct, mirroring PaymentProviderDetails.Scan(nil).
func decodePaymentProviderDetails(raw json.RawMessage) domain.PaymentProviderDetails {
	var pd domain.PaymentProviderDetails
	if len(raw) == 0 || string(raw) == "null" {
		return pd
	}
	if err := json.Unmarshal(raw, &pd); err != nil {
		return domain.PaymentProviderDetails{}
	}
	return pd
}

// FindPendingByInvoice returns the pending (awaiting-clearance) payments staged
// against an invoice — used to surface the "pending clearance" state on
// invoice-mode payment rows and to locate the staged payment to clear.
func (r *PaymentRepository) FindPendingByInvoice(ctx context.Context, invoiceID, tenantID sharedDomain.ID) ([]*domain.Payment, error) {
	userRole := database.UserRoleFromContext(ctx)
	var payments []*domain.Payment
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := financialsqlc.NewQuerier(tx).ListPendingPaymentsByInvoice(ctx, idToPgUUID(invoiceID))
			if err != nil {
				return fmt.Errorf("list pending payments by invoice: %w", err)
			}
			payments = paymentRowsToDomain(rows)
			return nil
		})
	if err != nil {
		return nil, err
	}
	return payments, nil
}

// FindLeaseAdvances returns the lease's payments recorded without an invoice
// (advances), pending clearance or completed, newest first.
func (r *PaymentRepository) FindLeaseAdvances(ctx context.Context, leaseID, tenantID sharedDomain.ID) ([]*domain.Payment, error) {
	userRole := database.UserRoleFromContext(ctx)
	var payments []*domain.Payment
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := financialsqlc.NewQuerier(tx).ListLeaseAdvancePayments(ctx, idToPgUUID(leaseID))
			if err != nil {
				return fmt.Errorf("list lease advance payments: %w", err)
			}
			payments = paymentRowsToDomain(rows)
			return nil
		})
	if err != nil {
		return nil, err
	}
	return payments, nil
}

// FindByIDs returns the payments with the given ids, keyed by id. Unknown ids
// are simply absent.
func (r *PaymentRepository) FindByIDs(ctx context.Context, ids []sharedDomain.ID, tenantID sharedDomain.ID) (map[sharedDomain.ID]*domain.Payment, error) {
	out := make(map[sharedDomain.ID]*domain.Payment, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	pgIDs := make([]pgtype.UUID, 0, len(ids))
	for _, id := range ids {
		pgIDs = append(pgIDs, idToPgUUID(id))
	}
	userRole := database.UserRoleFromContext(ctx)
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := financialsqlc.NewQuerier(tx).ListPaymentsByIDs(ctx, pgIDs)
			if err != nil {
				return fmt.Errorf("list payments by ids: %w", err)
			}
			for _, p := range paymentRowsToDomain(rows) {
				out[p.ID] = p
			}
			return nil
		})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// ListByCollectionAccount lists the payments one agency collection account
// received between two dates (domain.CollectionAccountPaymentReader).
func (r *PaymentRepository) ListByCollectionAccount(ctx context.Context, tenantID, accountID sharedDomain.ID, from, to time.Time) ([]domain.CollectionAccountPayment, error) {
	userRole := database.UserRoleFromContext(ctx)
	out := []domain.CollectionAccountPayment{}
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := financialsqlc.NewQuerier(tx).ListPaymentsByCollectionAccount(ctx, financialdb.ListPaymentsByCollectionAccountParams{
				TenantID:            idToPgUUID(tenantID),
				CollectionAccountID: idToPgUUID(accountID),
				FromDate:            pgtype.Date{Time: from, Valid: true},
				ToDate:              pgtype.Date{Time: to, Valid: true},
			})
			if err != nil {
				return err
			}
			for _, row := range rows {
				amount := row.AmountJson
				if amount.Currency == "" {
					amount.Currency = row.Currency.String
				}
				out = append(out, domain.CollectionAccountPayment{
					ID:              pgUUIDToID(row.ID),
					PaymentNumber:   row.PaymentNumber,
					PaymentDate:     row.PaymentDate.Time,
					Amount:          amount,
					Method:          row.PaymentMethod.String,
					Status:          row.Status.String,
					ReceiptRef:      row.ExternalReference.String,
					InvoiceID:       pgUUIDToIDPtr(row.InvoiceID),
					InvoiceNumber:   row.InvoiceNumber.String,
					PayerName:       row.ClientName.String,
					PayerSalutation: row.PayerSalutation,
				})
			}
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("failed to list payments of collection account: %w", err)
	}
	return out, nil
}
