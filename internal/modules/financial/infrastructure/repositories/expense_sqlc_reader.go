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

// expense_sqlc_reader.go holds the sqlc/pgx READ implementations for
// ExpenseRepository — kept separate from the GORM implementation in
// expense_repository.go so the GORM path can be deleted as one file when the
// reads flag is retired (Track C — Phase 1). Both reads run through the
// generated querier bound to a database.InTenantTx (SET LOCAL ROLE +
// app.current_tenant_id), so RLS enforces the same tenant isolation the GORM
// path gets from TenantContextMiddleware. Both take an explicit tenantID
// parameter on the domain interface, and both queries also carry a tenant_id
// predicate — matching the GORM path's explicit "AND tenant_id = ?" filters
// exactly (belt-and-suspenders with RLS, same as the GORM reads).
//
// Point reads migrated here:
//   - GetByID (single row)
//   - GetByStatementPeriod (fixed filter — a hardcoded approved+paid status
//     pair, not List's caller-supplied ExpenseFilter — ordered, unpaginated)
//
// Aggregates wave (Track C — aggregates), also migrated here: TotalByCategory,
// TotalByStatus, TotalByBearer, MonthlyTrend, TopVendors, PendingApprovalTotal,
// TotalByPropertyAndPeriod, CountByStatus. Every one of these takes only fixed
// scalar parameters (tenant_id/from/to/property_id/months/limit — never a
// caller-supplied dynamic filter), so all eight qualify for this wave. See the
// header comment in queries/expense.sql for why every SUM/MAX in that file is
// wrapped in COALESCE — it is not just a type nicety, it is what keeps the
// ungrouped queries (PendingApprovalTotal, TotalByPropertyAndPeriod) from
// panicking pgx's Scan on a true SQL NULL when zero rows match.
//
// List's dynamic ExpenseFilter is migrated here too (final deferred-reads
// phase, below). GetByPropertyID/GetByVendorID (paginated, fixed single-column
// filter) live in expense_repository.go directly (Phase B — Bundle 3).

// getByIDSQLC mirrors getByIDGORM over the pilot pool.
func (r *ExpenseRepository) getByIDSQLC(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.Expense, error) {
	userRole := database.UserRoleFromContext(ctx)

	var result *domain.Expense
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := financialsqlc.NewQuerier(tx).GetExpenseByID(ctx, financialdb.GetExpenseByIDParams{
				ID:       idToPgUUID(id),
				TenantID: idToPgUUID(tenantID),
			})
			if err != nil {
				return err
			}
			result = expenseRowToDomain(row)
			return nil
		})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, sharedDomain.NewDomainError("expense_not_found", "expense not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get expense: %w", err)
	}
	return result, nil
}

// getByStatementPeriodSQLC mirrors getByStatementPeriodGORM over the pilot pool.
func (r *ExpenseRepository) getByStatementPeriodSQLC(
	ctx context.Context,
	bearerID, tenantID sharedDomain.ID,
	bearerType domain.ExpenseBearerType,
	periodStart, periodEnd time.Time,
) ([]*domain.Expense, error) {
	userRole := database.UserRoleFromContext(ctx)

	var result []*domain.Expense
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := financialsqlc.NewQuerier(tx).GetExpensesByStatementPeriod(ctx,
				financialdb.GetExpensesByStatementPeriodParams{
					BearerID:       idToPgUUID(bearerID),
					TenantID:       idToPgUUID(tenantID),
					BearerType:     string(bearerType),
					IncurredDate:   pgDateFromTime(periodStart),
					IncurredDate_2: pgDateFromTime(periodEnd),
				})
			if err != nil {
				return err
			}
			result = make([]*domain.Expense, 0, len(rows))
			for i := range rows {
				result = append(result, expenseRowToDomain(rows[i]))
			}
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("failed to get expenses by statement period: %w", err)
	}
	return result, nil
}

// expenseRowToDomain maps a generated sqlc row onto the domain entity,
// producing the same shape the GORM path returns. Version is intentionally not
// mapped — the domain carries it via AggregateRoot with gorm:"-" (in-memory
// only), so the GORM read never populates it either.
func expenseRowToDomain(row financialdb.FinancialExpense) *domain.Expense {
	e := &domain.Expense{
		Category:             domain.ExpenseCategory(row.Category),
		Subcategory:          row.Subcategory.String, // NULL ⇒ "", matching the GORM read
		Description:          row.Description,
		Reference:            row.Reference.String, // NULL ⇒ "", matching the GORM read
		Amount:               row.Amount,
		TaxAmount:            row.TaxAmount, // *domain.Money; NULL ⇒ nil, matching the GORM read
		TotalAmount:          row.TotalAmount,
		BearerType:           domain.ExpenseBearerType(row.BearerType),
		BearerID:             pgUUIDToIDPtr(row.BearerID),
		PropertyID:           pgUUIDToIDPtr(row.PropertyID),
		UnitID:               pgUUIDToIDPtr(row.UnitID),
		LeaseID:              pgUUIDToIDPtr(row.LeaseID),
		SourceType:           domain.ExpenseSourceType(row.SourceType),
		SourceID:             pgUUIDToIDPtr(row.SourceID),
		VendorID:             pgUUIDToIDPtr(row.VendorID),
		VendorName:           row.VendorName.String, // NULL ⇒ "", matching the GORM read
		Status:               domain.ExpenseStatus(row.Status),
		RejectionNote:        row.RejectionNote.String, // NULL ⇒ "", matching the GORM read
		AccrualTransactionID: pgUUIDToIDPtr(row.AccrualTransactionID),
		PaymentTransactionID: pgUUIDToIDPtr(row.PaymentTransactionID),
		VoidTransactionID:    pgUUIDToIDPtr(row.VoidTransactionID),
		Receipts:             decodeExpenseReceipts(row.Receipts),
		RecurringScheduleID:  pgUUIDToIDPtr(row.RecurringScheduleID),
		Metadata:             row.Metadata,
		Purpose:              domain.LinePurpose(row.Purpose),
		FundedBy:             domain.FundedBy(row.FundedBy.String),
		Channel:              row.Channel.String,
		ChannelDetail:        row.ChannelDetail.String,
		PaymentReference:     row.PaymentReference.String,
		RecipientType:        domain.RecipientType(row.RecipientType.String),
		RecipientName:        row.RecipientName.String,
	}

	// Date columns (incurred_date/due_date/paid_date are DATE; approved_at/
	// rejected_at are timestamptz).
	if row.IncurredDate.Valid {
		e.IncurredDate = row.IncurredDate.Time
	}
	e.DueDate = pgDateToTimePtr(row.DueDate)
	e.PaidDate = pgDateToTimePtr(row.PaidDate)
	e.ApprovedBy = pgUUIDToIDPtr(row.ApprovedBy)
	e.ApprovedAt = pgTimestamptzPtr(row.ApprovedAt)
	e.RejectedBy = pgUUIDToIDPtr(row.RejectedBy)
	e.RejectedAt = pgTimestamptzPtr(row.RejectedAt)

	// Audit / identity (AggregateRoot embeds Entity).
	e.ID = pgUUIDToID(row.ID)
	e.TenantID = pgUUIDToID(row.TenantID)
	e.CreatedBy = pgUUIDToID(row.CreatedBy)
	e.UpdatedBy = pgUUIDToID(row.UpdatedBy)
	if row.CreatedAt.Valid {
		e.CreatedAt = row.CreatedAt.Time
	}
	if row.UpdatedAt.Valid {
		e.UpdatedAt = row.UpdatedAt.Time
	}
	return e
}

// decodeExpenseReceipts decodes the receipts jsonb array (stored by GORM's
// serializer:json as a JSON array of UUID strings) back into the domain slice.
// A NULL/empty column yields an empty slice, matching the GORM path (which
// initialises the field to []ID{} on NewExpense). Malformed JSON is tolerated
// as an empty slice rather than surfaced — the read must not fail on legacy
// data.
func decodeExpenseReceipts(raw json.RawMessage) []sharedDomain.ID {
	ids := []sharedDomain.ID{}
	if len(raw) == 0 {
		return ids
	}
	_ = json.Unmarshal(raw, &ids)
	if ids == nil {
		ids = []sharedDomain.ID{}
	}
	return ids
}

// totalByCategorySQLC mirrors totalByCategoryGORM over the pilot pool.
func (r *ExpenseRepository) totalByCategorySQLC(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time) (map[domain.ExpenseCategory]int64, error) {
	userRole := database.UserRoleFromContext(ctx)
	scopeType, scopeID := expenseStatsScope(ctx)

	result := make(map[domain.ExpenseCategory]int64)
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := financialsqlc.NewQuerier(tx).SumExpensesByCategory(ctx, financialdb.SumExpensesByCategoryParams{
				BearerType:     scopeType,
				BearerID:       scopeID,
				TenantID:       idToPgUUID(tenantID),
				IncurredDate:   pgDateFromTime(from),
				IncurredDate_2: pgDateFromTime(to),
			})
			if err != nil {
				return err
			}
			for _, rw := range rows {
				result[domain.ExpenseCategory(rw.Category)] = rw.Total
			}
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("expense TotalByCategory: %w", err)
	}
	return result, nil
}

// totalByStatusSQLC mirrors totalByStatusGORM over the pilot pool.
func (r *ExpenseRepository) totalByStatusSQLC(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time) (map[domain.ExpenseStatus]int64, error) {
	userRole := database.UserRoleFromContext(ctx)
	scopeType, scopeID := expenseStatsScope(ctx)

	result := make(map[domain.ExpenseStatus]int64)
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := financialsqlc.NewQuerier(tx).SumExpensesByStatus(ctx, financialdb.SumExpensesByStatusParams{
				BearerType:     scopeType,
				BearerID:       scopeID,
				TenantID:       idToPgUUID(tenantID),
				IncurredDate:   pgDateFromTime(from),
				IncurredDate_2: pgDateFromTime(to),
			})
			if err != nil {
				return err
			}
			for _, rw := range rows {
				result[domain.ExpenseStatus(rw.Status)] = rw.Total
			}
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("expense TotalByStatus: %w", err)
	}
	return result, nil
}

// totalByBearerSQLC mirrors totalByBearerGORM over the pilot pool.
func (r *ExpenseRepository) totalByBearerSQLC(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time) (map[domain.ExpenseBearerType]int64, error) {
	userRole := database.UserRoleFromContext(ctx)
	scopeType, scopeID := expenseStatsScope(ctx)

	result := make(map[domain.ExpenseBearerType]int64)
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := financialsqlc.NewQuerier(tx).SumExpensesByBearer(ctx, financialdb.SumExpensesByBearerParams{
				BearerType:     scopeType,
				BearerID:       scopeID,
				TenantID:       idToPgUUID(tenantID),
				IncurredDate:   pgDateFromTime(from),
				IncurredDate_2: pgDateFromTime(to),
			})
			if err != nil {
				return err
			}
			for _, rw := range rows {
				result[domain.ExpenseBearerType(rw.BearerType)] = rw.Total
			}
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("expense TotalByBearer: %w", err)
	}
	return result, nil
}

// monthlyTrendSQLC mirrors monthlyTrendGORM over the pilot pool. months is
// already normalized to a positive value by the caller (MonthlyTrend).
func (r *ExpenseRepository) monthlyTrendSQLC(ctx context.Context, tenantID sharedDomain.ID, months int) ([]domain.ExpenseMonthlyPoint, error) {
	userRole := database.UserRoleFromContext(ctx)
	scopeType, scopeID := expenseStatsScope(ctx)

	var points []domain.ExpenseMonthlyPoint
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := financialsqlc.NewQuerier(tx).GetExpenseMonthlyTrend(ctx, financialdb.GetExpenseMonthlyTrendParams{
				BearerType: scopeType,
				BearerID:   scopeID,
				TenantID:   idToPgUUID(tenantID),
				Column2:    int32(months),
			})
			if err != nil {
				return err
			}
			points = make([]domain.ExpenseMonthlyPoint, len(rows))
			for i, rw := range rows {
				cur := rw.Currency
				if cur == "" {
					cur = "XOF"
				}
				points[i] = domain.ExpenseMonthlyPoint{
					Month:       rw.Month,
					TotalAmount: sharedDomain.NewMoneyFromMinorUnits(rw.Total, cur),
					Count:       rw.Cnt,
				}
			}
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("expense MonthlyTrend: %w", err)
	}
	return points, nil
}

// topVendorsSQLC mirrors topVendorsGORM over the pilot pool. limit is already
// normalized to a positive value by the caller (TopVendors).
func (r *ExpenseRepository) topVendorsSQLC(ctx context.Context, tenantID sharedDomain.ID, limit int, from, to time.Time) ([]domain.VendorAmountEntry, error) {
	userRole := database.UserRoleFromContext(ctx)
	scopeType, scopeID := expenseStatsScope(ctx)

	var entries []domain.VendorAmountEntry
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := financialsqlc.NewQuerier(tx).GetTopExpenseVendors(ctx, financialdb.GetTopExpenseVendorsParams{
				BearerType:     scopeType,
				BearerID:       scopeID,
				TenantID:       idToPgUUID(tenantID),
				IncurredDate:   pgDateFromTime(from),
				IncurredDate_2: pgDateFromTime(to),
				Limit:          int32(limit),
			})
			if err != nil {
				return err
			}
			entries = make([]domain.VendorAmountEntry, len(rows))
			for i, rw := range rows {
				cur := rw.Currency
				if cur == "" {
					cur = "XOF"
				}
				entries[i] = domain.VendorAmountEntry{
					VendorID:    pgUUIDToID(rw.VendorID),
					VendorName:  rw.VendorName,
					TotalAmount: sharedDomain.NewMoneyFromMinorUnits(rw.Total, cur),
					Count:       rw.Cnt,
				}
			}
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("expense TopVendors: %w", err)
	}
	return entries, nil
}

// pendingApprovalTotalSQLC mirrors pendingApprovalTotalGORM over the pilot pool.
func (r *ExpenseRepository) pendingApprovalTotalSQLC(ctx context.Context, tenantID sharedDomain.ID) (int64, int64, error) {
	userRole := database.UserRoleFromContext(ctx)
	scopeType, scopeID := expenseStatsScope(ctx)

	var count, total int64
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := financialsqlc.NewQuerier(tx).GetPendingApprovalExpenseTotal(ctx, financialdb.GetPendingApprovalExpenseTotalParams{
				TenantID: idToPgUUID(tenantID), BearerType: scopeType, BearerID: scopeID,
			})
			if err != nil {
				return err
			}
			count = row.Cnt
			total = row.Total
			return nil
		})
	if err != nil {
		return 0, 0, fmt.Errorf("expense PendingApprovalTotal: %w", err)
	}
	return count, total, nil
}

// totalByPropertyAndPeriodSQLC mirrors totalByPropertyAndPeriodGORM over the pilot pool.
func (r *ExpenseRepository) totalByPropertyAndPeriodSQLC(ctx context.Context, propertyID, tenantID sharedDomain.ID, from, to time.Time) (int64, string, error) {
	userRole := database.UserRoleFromContext(ctx)

	var total int64
	currency := "XOF"
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := financialsqlc.NewQuerier(tx).GetExpenseTotalByPropertyAndPeriod(ctx, financialdb.GetExpenseTotalByPropertyAndPeriodParams{
				TenantID:       idToPgUUID(tenantID),
				PropertyID:     idToPgUUID(propertyID),
				IncurredDate:   pgDateFromTime(from),
				IncurredDate_2: pgDateFromTime(to),
			})
			if err != nil {
				return err
			}
			total = row.Total
			if row.Currency != "" {
				currency = row.Currency
			}
			return nil
		})
	if err != nil {
		return 0, "XOF", fmt.Errorf("expense TotalByPropertyAndPeriod: %w", err)
	}
	return total, currency, nil
}

// countByStatusSQLC mirrors countByStatusGORM over the pilot pool.
func (r *ExpenseRepository) countByStatusSQLC(ctx context.Context, tenantID sharedDomain.ID) (map[domain.ExpenseStatus]int64, error) {
	userRole := database.UserRoleFromContext(ctx)
	scopeType, scopeID := expenseStatsScope(ctx)

	result := make(map[domain.ExpenseStatus]int64)
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := financialsqlc.NewQuerier(tx).CountExpensesByStatus(ctx, financialdb.CountExpensesByStatusParams{
				TenantID: idToPgUUID(tenantID), BearerType: scopeType, BearerID: scopeID,
			})
			if err != nil {
				return err
			}
			for _, rw := range rows {
				result[domain.ExpenseStatus(rw.Status)] = rw.Count
			}
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("failed to count expenses by status: %w", err)
	}
	return result, nil
}

// --- Final deferred-reads phase: List's dynamic ExpenseFilter --------------

// expenseCountParams maps the filter onto the shared WHERE clause of the list, count and summary
// queries (minor-unit amount bounds converted here).
func expenseCountParams(filter domain.ExpenseFilter, tenantID sharedDomain.ID) financialdb.CountExpensesFilteredParams {
	var category, bearerType, status, sourceType pgtype.Text
	if filter.Category != nil {
		category = pgText(string(*filter.Category))
	}
	if filter.BearerType != nil {
		bearerType = pgText(string(*filter.BearerType))
	}
	if filter.Status != nil {
		status = pgText(string(*filter.Status))
	}
	if filter.SourceType != nil {
		sourceType = pgText(string(*filter.SourceType))
	}

	var minAmount, maxAmount pgtype.Int8
	if filter.MinAmount != nil {
		cur := filter.Currency
		if cur == "" {
			cur = "XOF"
		}
		minMoney, _ := sharedDomain.NewMoney(*filter.MinAmount, cur)
		minAmount = pgtype.Int8{Int64: minMoney.Amount, Valid: true}
	}
	if filter.MaxAmount != nil {
		cur := filter.Currency
		if cur == "" {
			cur = "XOF"
		}
		maxMoney, _ := sharedDomain.NewMoney(*filter.MaxAmount, cur)
		maxAmount = pgtype.Int8{Int64: maxMoney.Amount, Valid: true}
	}

	return financialdb.CountExpensesFilteredParams{
		TenantID:     idToPgUUID(tenantID),
		Category:     category,
		BearerType:   bearerType,
		BearerID:     optionalPgUUID(filter.BearerID),
		PropertyID:   optionalPgUUID(filter.PropertyID),
		VendorID:     optionalPgUUID(filter.VendorID),
		Status:       status,
		SourceType:   sourceType,
		SourceID:     optionalPgUUID(filter.SourceID),
		IncurredFrom: pgDateFromPtr(filter.IncurredFrom),
		IncurredTo:   pgDateFromPtr(filter.IncurredTo),
		PaidFrom:     pgDateFromPtr(filter.PaidFrom),
		PaidTo:       pgDateFromPtr(filter.PaidTo),
		MinAmount:    minAmount,
		MaxAmount:    maxAmount,
		Search:       optionalPgText(filter.Search),
	}
}

// Summarize returns the count and total (minor units) of every expense matching the filter.
func (r *ExpenseRepository) Summarize(ctx context.Context, tenantID sharedDomain.ID, filter domain.ExpenseFilter) (count, total int64, currency string, err error) {
	params := financialdb.SummarizeExpensesFilteredParams(expenseCountParams(filter, tenantID))
	err = database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			row, qerr := financialsqlc.NewQuerier(tx).SummarizeExpensesFiltered(ctx, params)
			if qerr != nil {
				return qerr
			}
			count, total, currency = row.N, row.Total, row.Currency
			return nil
		})
	if err != nil {
		err = fmt.Errorf("summarize expenses: %w", err)
	}
	return count, total, currency, err
}

// listSQLC mirrors listGORM over the pilot pool. ExpenseFilter's 13 optional
// predicates ride sqlc.narg("NULL OR =") — see
// ListExpensesFiltered/CountExpensesFiltered in expense.sql. MinAmount/
// MaxAmount are major-unit *float64 on the filter; the currency-aware
// conversion to minor units (the exact same sharedDomain.NewMoney call
// applyExpenseFilter makes) happens here in Go, before binding narg, so the
// SQL only ever compares minor-unit bigints. page/limit already normalized
// by List. tenant_id stays an explicit fixed param (mirrors the GORM path's
// `tenant_id = ?`).
func (r *ExpenseRepository) listSQLC(ctx context.Context, tenantID sharedDomain.ID, filter domain.ExpenseFilter, page, limit int) ([]*domain.Expense, int64, error) {
	userRole := database.UserRoleFromContext(ctx)
	offset := (page - 1) * limit

	countParams := expenseCountParams(filter, tenantID)
	listParams := financialdb.ListExpensesFilteredParams{
		TenantID: countParams.TenantID, Category: countParams.Category, BearerType: countParams.BearerType,
		BearerID: countParams.BearerID, PropertyID: countParams.PropertyID, VendorID: countParams.VendorID,
		Status: countParams.Status, SourceType: countParams.SourceType, SourceID: countParams.SourceID,
		IncurredFrom: countParams.IncurredFrom, IncurredTo: countParams.IncurredTo,
		PaidFrom: countParams.PaidFrom, PaidTo: countParams.PaidTo,
		MinAmount: countParams.MinAmount, MaxAmount: countParams.MaxAmount, Search: countParams.Search,
		Lim: int32(limit), Off: int32(offset),
	}

	var (
		expenses []*domain.Expense
		total    int64
	)
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			q := financialsqlc.NewQuerier(tx)

			count, err := q.CountExpensesFiltered(ctx, countParams)
			if err != nil {
				return err
			}
			total = count

			rows, err := q.ListExpensesFiltered(ctx, listParams)
			if err != nil {
				return err
			}
			expenses = make([]*domain.Expense, 0, len(rows))
			for i := range rows {
				expenses = append(expenses, expenseRowToDomain(rows[i]))
			}
			return nil
		})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list expenses: %w", err)
	}
	return expenses, total, nil
}

// expenseStatsScope reads the bearer scope the statistics were asked for (domain.WithExpenseBearerScope) as
// query arguments; both are NULL when the statistics cover every expense.
func expenseStatsScope(ctx context.Context) (pgtype.Text, pgtype.UUID) {
	bearerType, bearerID := domain.ExpenseBearerScopeFromContext(ctx)
	var t pgtype.Text
	if bearerType != "" {
		t = pgtype.Text{String: string(bearerType), Valid: true}
	}
	var id pgtype.UUID
	if bearerID != nil {
		id = idToPgUUID(*bearerID)
	}
	return t, id
}
