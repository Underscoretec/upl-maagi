package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	domain "maagi/internal/modules/financial/domain"
	financialsqlc "maagi/internal/modules/financial/infrastructure/sqlc"
	financialdb "maagi/internal/modules/financial/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// transaction_sqlc_reader.go holds the sqlc/pgx READ implementations for
// TransactionRepository — kept separate from the GORM implementation in
// transaction_repository.go so the GORM path can be deleted as one file when the
// reads flag is retired (Track C — Phase 1). Each read runs through the generated
// querier bound to a database.RunInTenantTx (SET LOCAL ROLE + app.current_tenant_id),
// so RLS enforces the same tenant isolation the GORM path gets from
// TenantContextMiddleware. The queries carry no tenant_id predicate by design —
// RLS scopes them, even where the GORM path adds a redundant tenant_id filter on
// top — and the not-found semantics match the GORM path exactly for each method.
//
// GetByID takes no tenantID parameter on the domain interface: the GORM path
// relies entirely on the ambient per-request RLS transaction that
// TenantContextMiddleware attaches to ctx via database.WithTx, which was itself
// opened using database.TenantFromContext(ctx) (set by the same middleware from
// the JWT tenant_id claim). getByIDSQLC reads that identical context value to
// scope the pgx tenant tx — same source of truth, different connection pool.
//
// Single-row, fixed-predicate reads migrated here:
//   - GetByID
//   - FindByPropertyOwnerDate
//   - FindByIdempotencyKey
//
// Aggregates wave: GetTransactionStats and GetAgentPerformance are also migrated
// here. Both take a FIXED (tenantID, from, to) predicate — no dynamic filters —
// so despite being SUM/AVG/GROUP BY shapes rather than point reads, they qualify
// for the sqlc read path the same way the point reads above do.
//
// Final deferred-reads wave: GetByTenant/GetByProperty/GetByAgent/GetByClient/
// GetByType/GetByDateRange (COUNT + ORDER BY created_at DESC + LIMIT/OFFSET,
// each a FIXED shape — the WHERE clause and ORDER are not caller-composed) and
// the two non-paginated fixed-filter list reads GetCommissionTransactions/
// GetUnpaidCommissions are migrated here too, reusing transactionRowToDomain
// for every row.

// getByIDSQLC mirrors getByIDGORM over the pilot pool. Tenant scoping comes from
// database.TenantFromContext(ctx) since GetByID carries no tenantID parameter.
func (r *TransactionRepository) getByIDSQLC(ctx context.Context, id sharedDomain.ID) (*domain.Transaction, error) {
	tenantID := database.TenantFromContext(ctx)
	userRole := database.UserRoleFromContext(ctx)

	var result *domain.Transaction
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID, userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := financialsqlc.NewQuerier(tx).GetTransactionByID(ctx, idToPgUUID(id))
			if err != nil {
				return err
			}
			result = transactionRowToDomain(row)
			return nil
		})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, sharedDomain.NewDomainError("transaction_not_found", "Transaction not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get transaction: %w", err)
	}
	return result, nil
}

// findByPropertyOwnerDateSQLC mirrors findByPropertyOwnerDateGORM over the pilot
// pool. Returns (nil, nil) when no matching record exists, matching the GORM path.
func (r *TransactionRepository) findByPropertyOwnerDateSQLC(
	ctx context.Context,
	propertyID, ownerID sharedDomain.ID,
	date time.Time,
	tenantID sharedDomain.ID,
) (*domain.Transaction, error) {
	userRole := database.UserRoleFromContext(ctx)
	dayStart := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
	dayEnd := dayStart.Add(24 * time.Hour)

	var result *domain.Transaction
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := financialsqlc.NewQuerier(tx).FindTransactionByPropertyOwnerDate(ctx,
				financialdb.FindTransactionByPropertyOwnerDateParams{
					PropertyID: idToPgUUID(propertyID),
					OwnerID:    idToPgUUID(ownerID),
					DayStart:   pgTimestamptzFromTime(dayStart),
					DayEnd:     pgTimestamptzFromTime(dayEnd),
				})
			if err != nil {
				return err
			}
			result = transactionRowToDomain(row)
			return nil
		})
	if errors.Is(err, pgx.ErrNoRows) {
		// No matching record — the GORM path returns (nil, nil) here too.
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to find transaction by property/owner/date: %w", err)
	}
	return result, nil
}

// findByIdempotencyKeySQLC mirrors findByIdempotencyKeyGORM over the pilot pool.
// Returns (nil, nil) when no matching record exists, matching the GORM path.
func (r *TransactionRepository) findByIdempotencyKeySQLC(ctx context.Context, tenantID sharedDomain.ID, key string) (*domain.Transaction, error) {
	userRole := database.UserRoleFromContext(ctx)

	var result *domain.Transaction
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := financialsqlc.NewQuerier(tx).FindTransactionByIdempotencyKey(ctx, key)
			if err != nil {
				return err
			}
			result = transactionRowToDomain(row)
			return nil
		})
	if errors.Is(err, pgx.ErrNoRows) {
		// No matching record — the GORM path returns (nil, nil) here too.
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to find transaction by idempotency key: %w", err)
	}
	return result, nil
}

// getTransactionStatsSQLC mirrors getTransactionStatsGORM over the pilot pool:
// a totals aggregate (:one) plus a by-type breakdown (:many), matching the two
// separate GORM queries exactly. tenantID is a function argument here (not
// database.TenantFromContext), matching the GORM path's explicit
// Where("tenant_id = ?", tenantID) predicate.
func (r *TransactionRepository) getTransactionStatsSQLC(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time) (*domain.TransactionStats, error) {
	userRole := database.UserRoleFromContext(ctx)

	stats := &domain.TransactionStats{
		TenantID: tenantID,
		Period:   fmt.Sprintf("%s to %s", from.Format("2006-01-02"), to.Format("2006-01-02")),
		ByType:   make(map[string]sharedDomain.Money),
	}

	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			q := financialsqlc.NewQuerier(tx)

			totals, err := q.GetTransactionStatsTotals(ctx, financialdb.GetTransactionStatsTotalsParams{
				TenantID: idToPgUUID(tenantID),
				FromDate: pgTimestamptzFromTime(from),
				ToDate:   pgTimestamptzFromTime(to),
			})
			if err != nil {
				return err
			}
			stats.TotalTransactions = totals.TotalTransactions
			stats.TotalValue = sharedDomain.Money{Amount: totals.TotalValue, Currency: "XOF"}
			stats.TotalCommissions = sharedDomain.Money{Amount: totals.TotalCommissions, Currency: "XOF"}
			if stats.TotalTransactions > 0 {
				stats.AvgTransactionValue = sharedDomain.Money{Amount: totals.TotalValue / stats.TotalTransactions, Currency: "XOF"}
				if totals.TotalValue > 0 {
					stats.AvgCommissionRate = float64(totals.TotalCommissions) / float64(totals.TotalValue) * 100
				}
			}

			byType, err := q.GetTransactionStatsByType(ctx, financialdb.GetTransactionStatsByTypeParams{
				TenantID: idToPgUUID(tenantID),
				FromDate: pgTimestamptzFromTime(from),
				ToDate:   pgTimestamptzFromTime(to),
			})
			if err != nil {
				return err
			}
			for _, row := range byType {
				stats.ByType[row.TransactionType] = sharedDomain.Money{Amount: row.Amount, Currency: "XOF"}
			}
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("failed to get transaction stats: %w", err)
	}
	return stats, nil
}

// getAgentPerformanceSQLC mirrors getAgentPerformanceGORM over the pilot pool.
// tenantID is a function argument here (not database.TenantFromContext),
// matching the GORM path's explicit Where("tenant_id = ?", tenantID) predicate.
func (r *TransactionRepository) getAgentPerformanceSQLC(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time) ([]*domain.AgentPerformance, error) {
	userRole := database.UserRoleFromContext(ctx)

	var performances []*domain.AgentPerformance
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := financialsqlc.NewQuerier(tx).GetAgentPerformance(ctx, financialdb.GetAgentPerformanceParams{
				TenantID: idToPgUUID(tenantID),
				FromDate: pgTimestamptzFromTime(from),
				ToDate:   pgTimestamptzFromTime(to),
			})
			if err != nil {
				return err
			}
			for _, row := range rows {
				performance := &domain.AgentPerformance{
					AgentID:             pgUUIDToID(row.AgentID),
					AgentName:           row.AgentName.String,
					TransactionCount:    row.TransactionCount,
					TotalValue:          sharedDomain.Money{Amount: row.TotalValue, Currency: "XOF"},
					TotalCommission:     sharedDomain.Money{Amount: row.TotalCommission, Currency: "XOF"},
					AvgTransactionValue: sharedDomain.Money{Amount: row.AvgTransactionValue, Currency: "XOF"},
				}
				if row.TotalValue > 0 {
					performance.CommissionRate = float64(row.TotalCommission) / float64(row.TotalValue) * 100
				}
				performances = append(performances, performance)
			}
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("failed to get agent performance: %w", err)
	}
	return performances, nil
}

// getByTenantSQLC mirrors getByTenantGORM over the pilot pool: a COUNT(*) plus
// a LIMIT/OFFSET page, both scoped by the explicit tenant_id predicate (kept
// alongside RLS to match the GORM WHERE clause verbatim — see transaction.sql).
func (r *TransactionRepository) getByTenantSQLC(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Transaction, int64, error) {
	userRole := database.UserRoleFromContext(ctx)
	tid := idToPgUUID(tenantID)
	lim, off := int32(limit), int32(offset)

	var (
		transactions []*domain.Transaction
		total        int64
	)
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			q := financialsqlc.NewQuerier(tx)
			var err error
			total, err = q.CountTransactionsByTenant(ctx, tid)
			if err != nil {
				return fmt.Errorf("count: %w", err)
			}
			rows, err := q.ListTransactionsByTenant(ctx, financialdb.ListTransactionsByTenantParams{
				TenantID: tid, Lim: lim, Off: off,
			})
			if err != nil {
				return fmt.Errorf("list: %w", err)
			}
			transactions = make([]*domain.Transaction, 0, len(rows))
			for _, row := range rows {
				transactions = append(transactions, transactionRowToDomain(row))
			}
			return nil
		})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get transactions: %w", err)
	}
	return transactions, total, nil
}

// getByPropertySQLC mirrors getByPropertyGORM over the pilot pool.
func (r *TransactionRepository) getByPropertySQLC(ctx context.Context, propertyID, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Transaction, int64, error) {
	userRole := database.UserRoleFromContext(ctx)
	pid, tid := idToPgUUID(propertyID), idToPgUUID(tenantID)
	lim, off := int32(limit), int32(offset)

	var (
		transactions []*domain.Transaction
		total        int64
	)
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			q := financialsqlc.NewQuerier(tx)
			var err error
			total, err = q.CountTransactionsByProperty(ctx, financialdb.CountTransactionsByPropertyParams{
				PropertyID: pid, TenantID: tid,
			})
			if err != nil {
				return fmt.Errorf("count: %w", err)
			}
			rows, err := q.ListTransactionsByProperty(ctx, financialdb.ListTransactionsByPropertyParams{
				PropertyID: pid, TenantID: tid, Lim: lim, Off: off,
			})
			if err != nil {
				return fmt.Errorf("list: %w", err)
			}
			transactions = make([]*domain.Transaction, 0, len(rows))
			for _, row := range rows {
				transactions = append(transactions, transactionRowToDomain(row))
			}
			return nil
		})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get property transactions: %w", err)
	}
	return transactions, total, nil
}

// getByAgentSQLC mirrors getByAgentGORM over the pilot pool.
func (r *TransactionRepository) getByAgentSQLC(ctx context.Context, agentID, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Transaction, int64, error) {
	userRole := database.UserRoleFromContext(ctx)
	aid, tid := idToPgUUID(agentID), idToPgUUID(tenantID)
	lim, off := int32(limit), int32(offset)

	var (
		transactions []*domain.Transaction
		total        int64
	)
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			q := financialsqlc.NewQuerier(tx)
			var err error
			total, err = q.CountTransactionsByAgent(ctx, financialdb.CountTransactionsByAgentParams{
				AgentID: aid, TenantID: tid,
			})
			if err != nil {
				return fmt.Errorf("count: %w", err)
			}
			rows, err := q.ListTransactionsByAgent(ctx, financialdb.ListTransactionsByAgentParams{
				AgentID: aid, TenantID: tid, Lim: lim, Off: off,
			})
			if err != nil {
				return fmt.Errorf("list: %w", err)
			}
			transactions = make([]*domain.Transaction, 0, len(rows))
			for _, row := range rows {
				transactions = append(transactions, transactionRowToDomain(row))
			}
			return nil
		})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get agent transactions: %w", err)
	}
	return transactions, total, nil
}

// getByClientSQLC mirrors getByClientGORM over the pilot pool.
func (r *TransactionRepository) getByClientSQLC(ctx context.Context, clientID, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Transaction, int64, error) {
	userRole := database.UserRoleFromContext(ctx)
	cid, tid := idToPgUUID(clientID), idToPgUUID(tenantID)
	lim, off := int32(limit), int32(offset)

	var (
		transactions []*domain.Transaction
		total        int64
	)
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			q := financialsqlc.NewQuerier(tx)
			var err error
			total, err = q.CountTransactionsByClient(ctx, financialdb.CountTransactionsByClientParams{
				ClientID: cid, TenantID: tid,
			})
			if err != nil {
				return fmt.Errorf("count: %w", err)
			}
			rows, err := q.ListTransactionsByClient(ctx, financialdb.ListTransactionsByClientParams{
				ClientID: cid, TenantID: tid, Lim: lim, Off: off,
			})
			if err != nil {
				return fmt.Errorf("list: %w", err)
			}
			transactions = make([]*domain.Transaction, 0, len(rows))
			for _, row := range rows {
				transactions = append(transactions, transactionRowToDomain(row))
			}
			return nil
		})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get client transactions: %w", err)
	}
	return transactions, total, nil
}

// getByTypeSQLC mirrors getByTypeGORM over the pilot pool.
func (r *TransactionRepository) getByTypeSQLC(ctx context.Context, transactionType string, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Transaction, int64, error) {
	userRole := database.UserRoleFromContext(ctx)
	tid := idToPgUUID(tenantID)
	lim, off := int32(limit), int32(offset)

	var (
		transactions []*domain.Transaction
		total        int64
	)
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			q := financialsqlc.NewQuerier(tx)
			var err error
			total, err = q.CountTransactionsByType(ctx, financialdb.CountTransactionsByTypeParams{
				TransactionType: transactionType, TenantID: tid,
			})
			if err != nil {
				return fmt.Errorf("count: %w", err)
			}
			rows, err := q.ListTransactionsByType(ctx, financialdb.ListTransactionsByTypeParams{
				TransactionType: transactionType, TenantID: tid, Lim: lim, Off: off,
			})
			if err != nil {
				return fmt.Errorf("list: %w", err)
			}
			transactions = make([]*domain.Transaction, 0, len(rows))
			for _, row := range rows {
				transactions = append(transactions, transactionRowToDomain(row))
			}
			return nil
		})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get transactions by type: %w", err)
	}
	return transactions, total, nil
}

// getByDateRangeSQLC mirrors getByDateRangeGORM over the pilot pool.
func (r *TransactionRepository) getByDateRangeSQLC(ctx context.Context, tenantID sharedDomain.ID, startDate, endDate time.Time, limit, offset int) ([]*domain.Transaction, int64, error) {
	userRole := database.UserRoleFromContext(ctx)
	tid := idToPgUUID(tenantID)
	from, to := pgTimestamptzFromTime(startDate), pgTimestamptzFromTime(endDate)
	lim, off := int32(limit), int32(offset)

	var (
		transactions []*domain.Transaction
		total        int64
	)
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			q := financialsqlc.NewQuerier(tx)
			var err error
			total, err = q.CountTransactionsByDateRange(ctx, financialdb.CountTransactionsByDateRangeParams{
				TenantID: tid, FromDate: from, ToDate: to,
			})
			if err != nil {
				return fmt.Errorf("count: %w", err)
			}
			rows, err := q.ListTransactionsByDateRange(ctx, financialdb.ListTransactionsByDateRangeParams{
				TenantID: tid, FromDate: from, ToDate: to, Lim: lim, Off: off,
			})
			if err != nil {
				return fmt.Errorf("list: %w", err)
			}
			transactions = make([]*domain.Transaction, 0, len(rows))
			for _, row := range rows {
				transactions = append(transactions, transactionRowToDomain(row))
			}
			return nil
		})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get transactions by date range: %w", err)
	}
	return transactions, total, nil
}

// getCommissionTransactionsSQLC mirrors getCommissionTransactionsGORM over the
// pilot pool. Not paginated — no COUNT companion, matching the domain method's
// ([]*Transaction, error) signature.
func (r *TransactionRepository) getCommissionTransactionsSQLC(ctx context.Context, agentID, tenantID sharedDomain.ID, from, to time.Time) ([]*domain.Transaction, error) {
	userRole := database.UserRoleFromContext(ctx)

	var transactions []*domain.Transaction
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := financialsqlc.NewQuerier(tx).ListCommissionTransactions(ctx, financialdb.ListCommissionTransactionsParams{
				AgentID:  idToPgUUID(agentID),
				TenantID: idToPgUUID(tenantID),
				FromDate: pgTimestamptzFromTime(from),
				ToDate:   pgTimestamptzFromTime(to),
			})
			if err != nil {
				return err
			}
			transactions = make([]*domain.Transaction, 0, len(rows))
			for _, row := range rows {
				transactions = append(transactions, transactionRowToDomain(row))
			}
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("failed to get commission transactions: %w", err)
	}
	return transactions, nil
}

// getUnpaidCommissionsSQLC mirrors getUnpaidCommissionsGORM over the pilot
// pool. Not paginated — no COUNT companion, matching the domain method's
// ([]*Transaction, error) signature.
func (r *TransactionRepository) getUnpaidCommissionsSQLC(ctx context.Context, tenantID sharedDomain.ID) ([]*domain.Transaction, error) {
	userRole := database.UserRoleFromContext(ctx)

	var transactions []*domain.Transaction
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := financialsqlc.NewQuerier(tx).ListUnpaidCommissionTransactions(ctx, idToPgUUID(tenantID))
			if err != nil {
				return err
			}
			transactions = make([]*domain.Transaction, 0, len(rows))
			for _, row := range rows {
				transactions = append(transactions, transactionRowToDomain(row))
			}
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("failed to get unpaid commission transactions: %w", err)
	}
	return transactions, nil
}

// ListByTenantChronologicalOnTx reads a page of a tenant's transactions ordered
// by transaction_date ASC on the caller's pgx tx — the tx-composable read
// LedgerRebuildService.RebuildForTenant paginates over to replay projections in
// occurred_at order. Unlike the getBy*SQLC readers above it does NOT open its own
// RunInTenantTx: it runs on the caller's single rebuild transaction so the delete
// + replay are one atomic unit-of-work. Each row is mapped via transactionRowToDomain.
func (r *TransactionRepository) ListByTenantChronologicalOnTx(ctx context.Context, tx pgx.Tx, tenantID sharedDomain.ID, limit, offset int32) ([]*domain.Transaction, error) {
	rows, err := financialsqlc.NewQuerier(tx).ListTransactionsByTenantChronological(ctx, financialdb.ListTransactionsByTenantChronologicalParams{
		TenantID: idToPgUUID(tenantID),
		Lim:      limit,
		Off:      offset,
	})
	if err != nil {
		return nil, fmt.Errorf("list transactions by tenant chronological (pgx): %w", err)
	}
	transactions := make([]*domain.Transaction, 0, len(rows))
	for _, row := range rows {
		transactions = append(transactions, transactionRowToDomain(row))
	}
	return transactions, nil
}

// ListByTenantChronological is the ctx-only sibling of
// ListByTenantChronologicalOnTx: it enlists in the pgx transaction carried by
// ctx (database.InTenantTx → the ambient WithinTenantTx unit-of-work), so the
// application layer need not hold a pgx.Tx. Called inside LedgerRebuildService's
// rebuild transaction, InTenantTx resolves the same tx (no fresh tx opened).
func (r *TransactionRepository) ListByTenantChronological(ctx context.Context, tenantID sharedDomain.ID, limit, offset int32) ([]*domain.Transaction, error) {
	var out []*domain.Transaction
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			var e error
			out, e = r.ListByTenantChronologicalOnTx(ctx, tx, tenantID, limit, offset)
			return e
		})
	return out, err
}

// transactionRowToDomain maps a generated sqlc row onto the domain entity,
// producing the same shape the GORM path returns. Version is intentionally not
// mapped — the domain carries it via AggregateRoot with gorm:"-" (in-memory
// only), so the GORM read never populates it either. subcategory, reference,
// posted_at, reconciled_at, debit_account, and credit_account are selected (the
// query is SELECT *) but have no matching domain field (debit_account/
// credit_account are explicitly gorm:"-" on the domain struct, and the rest have
// no corresponding field at all) — the GORM path never reads them either, so they
// are deliberately left unmapped here.
func transactionRowToDomain(row financialdb.FinancialTransaction) *domain.Transaction {
	t := &domain.Transaction{
		TransactionNumber:   row.TransactionNumber,
		ExternalReference:   row.ExternalReference.String, // NULL ⇒ "", matching the GORM read
		TransactionType:     row.TransactionType,
		Description:         row.Description,
		Category:            domain.FinancialMovementCategory(row.Category),
		SourceType:          row.SourceType.String, // NULL ⇒ "", matching the GORM read
		SourceID:            pgUUIDToIDPtr(row.SourceID),
		IdempotencyKey:      pgTextPtr(row.IdempotencyKey),
		Amount:              row.Amount,
		Currency:            row.Currency.String, // NULL ⇒ "", matching the GORM read
		CommissionAmount:    row.CommissionAmount,
		CommissionRate:      numericToFloat(row.CommissionRate),
		ClientID:            pgUUIDToID(row.ClientID),
		ClientName:          row.ClientName.String, // NULL ⇒ "", matching the GORM read
		AgentID:             pgUUIDToID(row.AgentID),
		AgentName:           row.AgentName.String, // NULL ⇒ "", matching the GORM read
		PropertyID:          pgUUIDToID(row.PropertyID),
		PropertyTitle:       row.PropertyTitle.String, // NULL ⇒ "", matching the GORM read
		ContractID:          pgUUIDToIDPtr(row.ContractID),
		InvoiceID:           pgUUIDToIDPtr(row.InvoiceID),
		PaymentID:           pgUUIDToIDPtr(row.PaymentID),
		Status:              domain.TransactionStatus(row.Status.String),
		StatusHistory:       sharedDomain.JSONRaw(row.StatusHistory),
		TaxAmount:           row.TaxAmount,
		TaxRate:             numericToFloat(row.TaxRate),
		NetAmount:           row.NetAmount,
		CommissionStatus:    domain.CommissionStatus(row.CommissionStatus.String),
		CommissionDueDate:   pgTimestamptzPtr(row.CommissionDueDate),
		CommissionPaidDate:  pgTimestamptzPtr(row.CommissionPaidDate),
		CommissionPaymentID: pgUUIDToIDPtr(row.CommissionPaymentID),
		Notes:               row.Notes.String, // NULL ⇒ "", matching the GORM read
		Tags:                stringSliceFromBytes(row.Tags),
		Metadata:            sharedDomain.JSONRaw(row.Metadata),
		Source:              row.Source.String, // NULL ⇒ "", matching the GORM read
		LedgerStatus:        row.LedgerStatus,
		ImportJobID:         pgUUIDToStringPtr(row.ImportJobID),
		ApprovedBy:          pgUUIDToIDPtr(row.ApprovedBy),
		ApprovedAt:          pgTimestamptzPtr(row.ApprovedAt),
	}
	t.ID = pgUUIDToID(row.ID)
	t.TenantID = pgUUIDToID(row.TenantID)
	t.CreatedBy = pgUUIDToID(row.CreatedBy)
	t.UpdatedBy = pgUUIDToID(row.UpdatedBy)
	if row.TransactionDate.Valid {
		t.TransactionDate = row.TransactionDate.Time
	}
	if row.EffectiveDate.Valid {
		t.EffectiveDate = row.EffectiveDate.Time
	}
	t.CompletedAt = pgTimestamptzPtr(row.CompletedAt)
	t.CancelledAt = pgTimestamptzPtr(row.CancelledAt)
	if row.CreatedAt.Valid {
		t.CreatedAt = row.CreatedAt.Time
	}
	if row.UpdatedAt.Valid {
		t.UpdatedAt = row.UpdatedAt.Time
	}
	return t
}

// stringSliceFromBytes decodes the tags jsonb *array* column (generated as
// json.RawMessage) into a []string, matching how GORM's serializer:json Scans the
// column into the domain's []string Tags field. A NULL/empty/`null` column yields
// a nil slice (the Go zero value), matching the GORM read when the serializer is
// never invoked on a NULL source. Malformed JSON is tolerated as nil rather than
// surfaced — the read must not fail on legacy data.
func stringSliceFromBytes(raw []byte) []string {
	if len(raw) == 0 || string(raw) == "null" {
		return nil
	}
	var s []string
	if err := json.Unmarshal(raw, &s); err != nil {
		return nil
	}
	return s
}

// pgUUIDToStringPtr converts a nullable pgtype.UUID to *string in canonical
// hyphenated form (SQL NULL ⇒ nil). financial.transactions.import_job_id is a UUID
// column but the domain field is *string (ImportJobID), not *sharedDomain.ID — pq
// scans a uuid column into a *string as its canonical text form, so this mirrors
// that GORM behaviour instead of routing through pgUUIDToIDPtr.
func pgUUIDToStringPtr(u pgtype.UUID) *string {
	if !u.Valid {
		return nil
	}
	s := uuid.UUID(u.Bytes).String()
	return &s
}

// FindOrphanedImportPayouts returns owner-period-payout transactions imported by
// jobID that have no matching disbursement row yet — the owner-disbursement
// import mirror-retry worklist. Replaces a raw GORM JOIN formerly run on app.DB
// in cmd/api/bootstrap/modules/import.go; reads on the pilot pgx pool under RLS.
func (r *TransactionRepository) FindOrphanedImportPayouts(ctx context.Context, tenantID, jobID sharedDomain.ID) ([]*domain.Transaction, error) {
	userRole := database.UserRoleFromContext(ctx)
	var out []*domain.Transaction
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := financialsqlc.NewQuerier(tx).ListOrphanedImportPayouts(ctx, financialdb.ListOrphanedImportPayoutsParams{
				TenantID: idToPgUUID(tenantID),
				SourceID: idToPgUUID(jobID),
			})
			if err != nil {
				return err
			}
			out = make([]*domain.Transaction, 0, len(rows))
			for _, row := range rows {
				out = append(out, transactionRowToDomain(row))
			}
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("find orphaned import payouts: %w", err)
	}
	return out, nil
}
