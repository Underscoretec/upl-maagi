package repositories

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	domain "maagi/internal/modules/financial/domain"
	financialsqlc "maagi/internal/modules/financial/infrastructure/sqlc"
	financialdb "maagi/internal/modules/financial/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// commission_sqlc_reader.go holds the sqlc/pgx READ implementations for
// CommissionRepository — kept separate from the GORM implementation in
// commission_repository.go so the GORM path can be deleted as one file when the
// reads flag is retired (Track C — Phase 1). Each read runs through the
// generated querier bound to a database.RunInTenantTx (SET LOCAL ROLE +
// app.current_tenant_id), so RLS enforces the same tenant isolation the GORM
// path gets from TenantContextMiddleware. The queries carry no tenant_id
// predicate by design — RLS scopes them.
//
// GetByID and GetByTransaction take no tenantID parameter in the domain
// interface — the GORM path relies entirely on the RLS-scoped connection that
// TenantContextMiddleware stashes in ctx (via database.GetDB(ctx, r.db)), so it
// never filters by tenant_id in the query itself. The sqlc path reproduces that
// exactly: tenantID for RunInTenantTx comes from database.TenantFromContext(ctx)
// — the same context value the middleware set — rather than a function
// parameter, for GetByID/GetByTransaction specifically.
//
// Aggregates wave: GetCommissionStats and GetAgentCommissionSummary are also
// migrated here. Both take FIXED (tenantID[, agentID], from, to) predicates —
// no dynamic filters — so despite being SUM/AVG shapes rather than point
// reads, they qualify for the sqlc read path. Unlike transactions/payments,
// financial.commissions' base_amount/commission_amount are plain BIGINT
// columns (see the SCHEMA/DOMAIN RECONCILIATION note below), so these
// aggregates SUM the columns directly — no ->>'amount' jsonb extraction.
// GetAgentCommissionSummary has no GROUP BY (it aggregates a single agent's
// rows), so it stays three :one queries — mirroring the GORM path's three
// separate round trips (agent name lookup, aggregate totals, last-payment-date)
// exactly, including which two of the three carry no [from, to] filter.
//
// Final deferred-reads wave: GetByTenant/GetByAgent/GetByStatus/GetByDateRange
// (COUNT + ORDER BY created_at DESC + LIMIT/OFFSET, each a FIXED shape) and the
// two non-paginated fixed-filter list reads GetUnpaidCommissions/
// GetPaidCommissions are migrated here too, reusing commissionRowToDomain for
// every row. Like the aggregate queries, these take tenantID (and agentID/
// status where relevant) as function arguments, so the sqlc queries keep the
// explicit tenant_id predicate alongside RLS, matching the GORM WHERE clause
// verbatim.
//
// SCHEMA/DOMAIN RECONCILIATION: domain.Commission's BaseAmount/CommissionAmount
// used to be tagged `` (a single JSON-shaped Money column),
// while the actual financial.commissions table (migration 20250902002545)
// stores them as plain BIGINT columns paired with separate
// base_currency/commission_currency CHAR(3) columns. That mismatch has been
// reconciled on the GORM side (see domain.Commission in transaction.go):
// BaseAmountValue/BaseCurrency and CommissionAmountValue/CommissionCurrency
// are the raw gorm-mapped fields, and the Money-typed BaseAmount/
// CommissionAmount fields (gorm:"-") are synchronized via
// BeforeCreate/BeforeUpdate/AfterFind hooks — the write-side twin of the
// mapping this file performs on the read side. The domain struct also no
// longer carries TransactionType/PropertyID/ClientID (no matching columns on
// financial.commissions) and PaidAt now maps to the real paid_date column.
// The sqlc mapper below builds Money directly from the real bigint+currency
// columns, matching the reconciled GORM mapping exactly.

// getByIDSQLC mirrors GetByID over the pilot pool.
func (r *CommissionRepository) getByIDSQLC(ctx context.Context, id sharedDomain.ID) (*domain.Commission, error) {
	tenantID := database.TenantFromContext(ctx)
	userRole := database.UserRoleFromContext(ctx)

	var result *domain.Commission
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID, userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := financialsqlc.NewQuerier(tx).GetCommissionByID(ctx, idToPgUUID(id))
			if err != nil {
				return err
			}
			result = commissionRowToDomain(row)
			return nil
		})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, sharedDomain.NewDomainError("commission_not_found", "Commission not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get commission: %w", err)
	}
	return result, nil
}

// getByTransactionSQLC mirrors GetByTransaction over the pilot pool.
func (r *CommissionRepository) getByTransactionSQLC(ctx context.Context, transactionID sharedDomain.ID) (*domain.Commission, error) {
	tenantID := database.TenantFromContext(ctx)
	userRole := database.UserRoleFromContext(ctx)

	var result *domain.Commission
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID, userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := financialsqlc.NewQuerier(tx).GetCommissionByTransactionID(ctx, idToPgUUID(transactionID))
			if err != nil {
				return err
			}
			result = commissionRowToDomain(row)
			return nil
		})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, sharedDomain.NewDomainError("commission_not_found", "Commission not found for transaction")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get commission by transaction: %w", err)
	}
	return result, nil
}

// getCommissionStatsSQLC mirrors getCommissionStatsGORM over the pilot pool: a
// single aggregate query, no GROUP BY. tenantID is a function argument here
// (not database.TenantFromContext), matching the GORM path's explicit
// Where("tenant_id = ?", tenantID) predicate.
func (r *CommissionRepository) getCommissionStatsSQLC(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time) (*domain.CommissionStats, error) {
	userRole := database.UserRoleFromContext(ctx)

	stats := &domain.CommissionStats{
		TenantID: tenantID,
		Period:   fmt.Sprintf("%s to %s", from.Format("2006-01-02"), to.Format("2006-01-02")),
	}

	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			agg, err := financialsqlc.NewQuerier(tx).GetCommissionStatsTotals(ctx, financialdb.GetCommissionStatsTotalsParams{
				TenantID: idToPgUUID(tenantID),
				FromDate: pgTimestamptzFromTime(from),
				ToDate:   pgTimestamptzFromTime(to),
			})
			if err != nil {
				return err
			}
			stats.TotalCommissions = sharedDomain.Money{Amount: agg.TotalCommissions, Currency: "XOF"}
			stats.PaidCommissions = sharedDomain.Money{Amount: agg.PaidCommissions, Currency: "XOF"}
			stats.UnpaidCommissions = sharedDomain.Money{Amount: agg.UnpaidCommissions, Currency: "XOF"}
			stats.AgentCount = agg.AgentCount
			stats.AvgCommissionRate = agg.AvgCommissionRate
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("failed to get commission stats: %w", err)
	}
	return stats, nil
}

// getAgentCommissionSummarySQLC mirrors getAgentCommissionSummaryGORM over the
// pilot pool: three separate queries in the same tenant tx, matching the GORM
// path's three separate round trips exactly — including that the agent-name
// lookup and the last-payment-date lookup carry no [from, to] filter, only the
// aggregate totals query does. tenantID/agentID are function arguments here
// (not database.TenantFromContext), matching the GORM path's explicit
// Where("agent_id = ? AND tenant_id = ?", ...) predicate.
func (r *CommissionRepository) getAgentCommissionSummarySQLC(ctx context.Context, agentID, tenantID sharedDomain.ID, from, to time.Time) (*domain.AgentCommissionSummary, error) {
	userRole := database.UserRoleFromContext(ctx)

	summary := &domain.AgentCommissionSummary{
		AgentID: agentID,
		Period:  fmt.Sprintf("%s to %s", from.Format("2006-01-02"), to.Format("2006-01-02")),
	}

	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			q := financialsqlc.NewQuerier(tx)

			agentName, err := q.GetAgentCommissionName(ctx, financialdb.GetAgentCommissionNameParams{
				AgentID:  idToPgUUID(agentID),
				TenantID: idToPgUUID(tenantID),
			})
			if err != nil && !errors.Is(err, pgx.ErrNoRows) {
				return fmt.Errorf("failed to get agent name: %w", err)
			}
			// No commissions found ⇒ empty name, matching the GORM path (which
			// tolerates gorm.ErrRecordNotFound the same way).
			summary.AgentName = agentName

			agg, err := q.GetAgentCommissionSummaryTotals(ctx, financialdb.GetAgentCommissionSummaryTotalsParams{
				AgentID:  idToPgUUID(agentID),
				TenantID: idToPgUUID(tenantID),
				FromDate: pgTimestamptzFromTime(from),
				ToDate:   pgTimestamptzFromTime(to),
			})
			if err != nil {
				return fmt.Errorf("failed to get agent commission summary: %w", err)
			}
			summary.TotalEarned = sharedDomain.Money{Amount: agg.TotalEarned, Currency: "XOF"}
			summary.TotalPaid = sharedDomain.Money{Amount: agg.TotalPaid, Currency: "XOF"}
			summary.Outstanding = sharedDomain.Money{Amount: agg.Outstanding, Currency: "XOF"}
			summary.TransactionCount = agg.TransactionCount
			summary.AvgCommission = sharedDomain.Money{Amount: agg.AvgCommission, Currency: "XOF"}

			lastPaymentDate, err := q.GetAgentCommissionLastPaymentDate(ctx, financialdb.GetAgentCommissionLastPaymentDateParams{
				AgentID:  idToPgUUID(agentID),
				TenantID: idToPgUUID(tenantID),
			})
			if err != nil {
				return fmt.Errorf("failed to get last payment date: %w", err)
			}
			summary.LastPaymentDate = pgTimestamptzPtr(lastPaymentDate)
			return nil
		})
	if err != nil {
		return nil, err
	}
	return summary, nil
}

// getByTenantSQLC mirrors getByTenantGORM over the pilot pool: a COUNT(*) plus
// a LIMIT/OFFSET page, both scoped by the explicit tenant_id predicate (kept
// alongside RLS to match the GORM WHERE clause verbatim — see commission.sql).
func (r *CommissionRepository) getByTenantSQLC(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Commission, int64, error) {
	userRole := database.UserRoleFromContext(ctx)
	tid := idToPgUUID(tenantID)
	lim, off := int32(limit), int32(offset)

	var (
		commissions []*domain.Commission
		total       int64
	)
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			q := financialsqlc.NewQuerier(tx)
			var err error
			total, err = q.CountCommissionsByTenant(ctx, tid)
			if err != nil {
				return fmt.Errorf("count: %w", err)
			}
			rows, err := q.ListCommissionsByTenant(ctx, financialdb.ListCommissionsByTenantParams{
				TenantID: tid, Lim: lim, Off: off,
			})
			if err != nil {
				return fmt.Errorf("list: %w", err)
			}
			commissions = make([]*domain.Commission, 0, len(rows))
			for _, row := range rows {
				commissions = append(commissions, commissionRowToDomain(row))
			}
			return nil
		})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get commissions: %w", err)
	}
	return commissions, total, nil
}

// getByAgentSQLC mirrors getByAgentGORM over the pilot pool.
func (r *CommissionRepository) getByAgentSQLC(ctx context.Context, agentID, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Commission, int64, error) {
	userRole := database.UserRoleFromContext(ctx)
	aid, tid := idToPgUUID(agentID), idToPgUUID(tenantID)
	lim, off := int32(limit), int32(offset)

	var (
		commissions []*domain.Commission
		total       int64
	)
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			q := financialsqlc.NewQuerier(tx)
			var err error
			total, err = q.CountCommissionsByAgent(ctx, financialdb.CountCommissionsByAgentParams{
				AgentID: aid, TenantID: tid,
			})
			if err != nil {
				return fmt.Errorf("count: %w", err)
			}
			rows, err := q.ListCommissionsByAgent(ctx, financialdb.ListCommissionsByAgentParams{
				AgentID: aid, TenantID: tid, Lim: lim, Off: off,
			})
			if err != nil {
				return fmt.Errorf("list: %w", err)
			}
			commissions = make([]*domain.Commission, 0, len(rows))
			for _, row := range rows {
				commissions = append(commissions, commissionRowToDomain(row))
			}
			return nil
		})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get agent commissions: %w", err)
	}
	return commissions, total, nil
}

// getByStatusSQLC mirrors getByStatusGORM over the pilot pool.
func (r *CommissionRepository) getByStatusSQLC(ctx context.Context, status domain.CommissionStatus, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Commission, int64, error) {
	userRole := database.UserRoleFromContext(ctx)
	tid := idToPgUUID(tenantID)
	statusStr := string(status)
	lim, off := int32(limit), int32(offset)

	var (
		commissions []*domain.Commission
		total       int64
	)
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			q := financialsqlc.NewQuerier(tx)
			var err error
			total, err = q.CountCommissionsByStatus(ctx, financialdb.CountCommissionsByStatusParams{
				Status: statusStr, TenantID: tid,
			})
			if err != nil {
				return fmt.Errorf("count: %w", err)
			}
			rows, err := q.ListCommissionsByStatus(ctx, financialdb.ListCommissionsByStatusParams{
				Status: statusStr, TenantID: tid, Lim: lim, Off: off,
			})
			if err != nil {
				return fmt.Errorf("list: %w", err)
			}
			commissions = make([]*domain.Commission, 0, len(rows))
			for _, row := range rows {
				commissions = append(commissions, commissionRowToDomain(row))
			}
			return nil
		})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get commissions by status: %w", err)
	}
	return commissions, total, nil
}

// getByDateRangeSQLC mirrors getByDateRangeGORM over the pilot pool.
func (r *CommissionRepository) getByDateRangeSQLC(ctx context.Context, tenantID sharedDomain.ID, startDate, endDate time.Time, limit, offset int) ([]*domain.Commission, int64, error) {
	userRole := database.UserRoleFromContext(ctx)
	tid := idToPgUUID(tenantID)
	from, to := pgTimestamptzFromTime(startDate), pgTimestamptzFromTime(endDate)
	lim, off := int32(limit), int32(offset)

	var (
		commissions []*domain.Commission
		total       int64
	)
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			q := financialsqlc.NewQuerier(tx)
			var err error
			total, err = q.CountCommissionsByDateRange(ctx, financialdb.CountCommissionsByDateRangeParams{
				TenantID: tid, FromDate: from, ToDate: to,
			})
			if err != nil {
				return fmt.Errorf("count: %w", err)
			}
			rows, err := q.ListCommissionsByDateRange(ctx, financialdb.ListCommissionsByDateRangeParams{
				TenantID: tid, FromDate: from, ToDate: to, Lim: lim, Off: off,
			})
			if err != nil {
				return fmt.Errorf("list: %w", err)
			}
			commissions = make([]*domain.Commission, 0, len(rows))
			for _, row := range rows {
				commissions = append(commissions, commissionRowToDomain(row))
			}
			return nil
		})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get commissions by date range: %w", err)
	}
	return commissions, total, nil
}

// getUnpaidCommissionsSQLC mirrors getUnpaidCommissionsGORM over the pilot
// pool. Not paginated — no COUNT companion, matching the domain method's
// ([]*Commission, error) signature.
func (r *CommissionRepository) getUnpaidCommissionsSQLC(ctx context.Context, agentID, tenantID sharedDomain.ID) ([]*domain.Commission, error) {
	userRole := database.UserRoleFromContext(ctx)

	var commissions []*domain.Commission
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := financialsqlc.NewQuerier(tx).ListUnpaidCommissions(ctx, financialdb.ListUnpaidCommissionsParams{
				AgentID:  idToPgUUID(agentID),
				TenantID: idToPgUUID(tenantID),
			})
			if err != nil {
				return err
			}
			commissions = make([]*domain.Commission, 0, len(rows))
			for _, row := range rows {
				commissions = append(commissions, commissionRowToDomain(row))
			}
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("failed to get unpaid commissions: %w", err)
	}
	return commissions, nil
}

// getPaidCommissionsSQLC mirrors getPaidCommissionsGORM over the pilot pool.
// Not paginated — no COUNT companion, matching the domain method's
// ([]*Commission, error) signature.
func (r *CommissionRepository) getPaidCommissionsSQLC(ctx context.Context, agentID, tenantID sharedDomain.ID, from, to time.Time) ([]*domain.Commission, error) {
	userRole := database.UserRoleFromContext(ctx)

	var commissions []*domain.Commission
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := financialsqlc.NewQuerier(tx).ListPaidCommissions(ctx, financialdb.ListPaidCommissionsParams{
				AgentID:  idToPgUUID(agentID),
				TenantID: idToPgUUID(tenantID),
				FromDate: pgTimestamptzFromTime(from),
				ToDate:   pgTimestamptzFromTime(to),
			})
			if err != nil {
				return err
			}
			commissions = make([]*domain.Commission, 0, len(rows))
			for _, row := range rows {
				commissions = append(commissions, commissionRowToDomain(row))
			}
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("failed to get paid commissions: %w", err)
	}
	return commissions, nil
}

// commissionRowToDomain maps a generated sqlc row onto the domain entity,
// producing the same shape the GORM path returns from GetByID/GetByTransaction.
// Version is intentionally not mapped — the domain carries it gorm:"-"
// (in-memory only), so the GORM read never populates it either.
func commissionRowToDomain(row financialdb.FinancialCommission) *domain.Commission {
	c := &domain.Commission{
		CommissionNumber: row.CommissionNumber,
		AgentID:          pgUUIDToID(row.AgentID),
		AgentName:        row.AgentName,
		TransactionID:    pgUUIDToID(row.TransactionID),
		// BaseAmount/CommissionAmount: built from the real bigint+currency column
		// pair — see the SCHEMA/DOMAIN RECONCILIATION note above. Also sets the
		// raw *Value/*Currency fields so a round-trip through GORM's
		// BeforeCreate/Update hooks would re-derive the same Money values.
		BaseAmountValue:       row.BaseAmount,
		BaseCurrency:          row.BaseCurrency,
		CommissionRate:        numericToFloat(row.CommissionRate),
		CommissionAmountValue: row.CommissionAmount,
		CommissionCurrency:    row.CommissionCurrency,
		BaseAmount: sharedDomain.Money{
			Amount:   row.BaseAmount,
			Currency: row.BaseCurrency,
		},
		CommissionAmount: sharedDomain.Money{
			Amount:   row.CommissionAmount,
			Currency: row.CommissionCurrency,
		},
		Status:    domain.CommissionStatus(row.Status),
		PaymentID: pgUUIDToIDPtr(row.PaymentID), // column name matches the domain field; GORM maps this one too
		Notes:     row.Notes.String,             // NULL ⇒ "", matching the GORM read
		Metadata:  sharedDomain.JSONRaw(row.Metadata),
	}
	c.ID = pgUUIDToID(row.ID)
	c.TenantID = pgUUIDToID(row.TenantID)
	c.CreatedBy = pgUUIDToID(row.CreatedBy)
	c.UpdatedBy = pgUUIDToID(row.UpdatedBy)
	if row.CalculatedAt.Valid {
		c.CalculatedAt = row.CalculatedAt.Time
	}
	if row.DueDate.Valid {
		c.DueDate = row.DueDate.Time
	}
	if row.CreatedAt.Valid {
		c.CreatedAt = row.CreatedAt.Time
	}
	if row.UpdatedAt.Valid {
		c.UpdatedAt = row.UpdatedAt.Time
	}
	return c
}
