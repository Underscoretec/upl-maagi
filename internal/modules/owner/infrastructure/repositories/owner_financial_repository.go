package repositories

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/owner/domain"
	ownerdb "maagi/internal/modules/owner/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/database/pgconv"
)

// statementFromRow maps a sqlc owner_statements row to the domain aggregate.
// Associations (RentalIncomes/Expenses/Adjustments) are initialised empty and
// loaded separately by the caller (matching the prior DTO.ToOwnerStatement). All
// statement read queries share this projection, so their Row types convert to
// GetStatementByIDRow before mapping.
func statementFromRow(r ownerdb.GetStatementByIDRow) domain.OwnerStatement {
	updatedBy := pgconv.PgUUIDToID(r.CreatedBy)
	if id := pgconv.PgUUIDToIDPtr(r.UpdatedBy); id != nil {
		updatedBy = *id
	}
	entity := sharedDomain.Entity{
		ID:        pgconv.PgUUIDToID(r.ID),
		CreatedAt: pgconv.TimeFromTz(r.CreatedAt),
		UpdatedAt: pgconv.TimeFromTz(r.UpdatedAt),
		CreatedBy: pgconv.PgUUIDToID(r.CreatedBy),
		UpdatedBy: updatedBy,
		TenantID:  pgconv.PgUUIDToID(r.TenantID),
	}
	return domain.OwnerStatement{
		AggregateRoot:   sharedDomain.AggregateRoot{Entity: entity, Version: int(r.Version)},
		StatementNumber: r.StatementNumber,
		StatementType:   domain.OwnerStatementType(r.StatementType),
		Period: domain.StatementPeriod{
			StartDate: pgconv.TimeFromTz(r.PeriodStartDate),
			EndDate:   pgconv.TimeFromTz(r.PeriodEndDate),
			Month:     int(r.PeriodMonth),
			Year:      int(r.PeriodYear),
			Quarter:   int(r.PeriodQuarter),
		},
		OwnerID:            pgconv.PgUUIDToID(r.OwnerID),
		OwnerName:          r.OwnerName,
		OwnerEmail:         r.OwnerEmail,
		GrossRentalIncome:  r.GrossRentalIncome,
		TotalExpenses:      r.TotalExpenses,
		AgencyCommission:   r.AgencyCommission,
		NetAmount:          r.NetAmount,
		TaxWithheld:        r.TaxWithheld,
		AmountDue:          r.AmountDue,
		Status:             domain.OwnerStatementStatus(r.Status),
		StatusHistory:      sharedDomain.JSONRaw(r.StatusHistory),
		IssuedDate:         pgconv.TimeFromTz(r.IssuedDate),
		DueDate:            pgconv.TimeFromTz(r.DueDate),
		SentDate:           pgconv.TimePtrFromTz(r.SentDate),
		PaidDate:           pgconv.TimePtrFromTz(r.PaidDate),
		RentalIncomes:      []domain.OwnerRentalIncome{},
		Expenses:           []domain.OwnerExpense{},
		Adjustments:        []domain.OwnerAdjustment{},
		PaymentID:          pgconv.PgUUIDToIDPtr(r.PaymentID),
		PaymentMethod:      r.PaymentMethod,
		PaymentReference:   r.PaymentReference,
		DocumentPath:       r.DocumentPath,
		DocumentHash:       r.DocumentHash,
		TaxManagement:      domain.TaxManagementPreference(r.TaxManagement),
		TaxRate:            pgconv.NumericToFloat(r.TaxRate),
		TaxAmount:          r.TaxAmount,
		NotificationsSent:  int(r.NotificationsSent),
		LastNotificationAt: pgconv.TimePtrFromTz(r.LastNotificationAt),
		Notes:              r.Notes,
		Metadata:           sharedDomain.JSONRaw(r.Metadata),
	}
}

// expenseFromRow maps a sqlc owner_expenses row to the domain aggregate. The
// struct has no owner_id/expense_date fields (both NOT NULL in the table), so
// those columns are written by CreateExpense but not read back here.
func expenseFromRow(r ownerdb.GetExpensesByStatementRow) domain.OwnerExpense {
	e := domain.OwnerExpense{
		StatementID:      pgconv.PgUUIDToID(r.StatementID),
		PropertyID:       pgconv.PgUUIDToIDPtr(r.PropertyID),
		PropertyAddress:  r.PropertyAddress,
		ExpenseType:      domain.OwnerExpenseType(r.ExpenseType),
		Category:         r.Category,
		Description:      r.Description,
		Amount:           r.Amount,
		InvoiceReference: r.InvoiceReference,
		InvoiceDate:      pgconv.TimePtrFromTz(r.InvoiceDate),
		VendorName:       r.VendorName,
		VendorID:         pgconv.PgUUIDToIDPtr(r.VendorID),
		IsApproved:       r.IsApproved,
		ApprovedBy:       pgconv.PgUUIDToIDPtr(r.ApprovedBy),
		ApprovedAt:       pgconv.TimePtrFromTz(r.ApprovedAt),
		Notes:            r.Notes,
		Metadata:         sharedDomain.JSONRaw(r.Metadata),
	}
	e.ID = pgconv.PgUUIDToID(r.ID)
	e.TenantID = pgconv.PgUUIDToID(r.TenantID)
	e.CreatedBy = pgconv.PgUUIDToID(r.CreatedBy)
	e.UpdatedBy = pgconv.PgUUIDToID(r.UpdatedBy)
	e.CreatedAt = pgconv.TimeFromTz(r.CreatedAt)
	e.UpdatedAt = pgconv.TimeFromTz(r.UpdatedAt)
	return e
}

// OwnerFinancialRepository implements the domain.FinancialRepository interface on
// the RLS-fenced pgx pilot pool (owner GORM-exit). All statement / expense /
// balance / payment-batch operations run through sqlc (ownerdb) or, for the two
// genuinely conditional writes, raw pgx — there is no GORM handle.
type OwnerFinancialRepository struct {
	pilotPool *pgxpool.Pool
}

// NewOwnerFinancialRepository creates a new OwnerFinancialRepository. It returns
// the concrete type (which satisfies domain.FinancialRepository) so the pgx write
// primitives are reachable to callers/tests that hold the concrete ref.
func NewOwnerFinancialRepository(pilotPool *pgxpool.Pool) *OwnerFinancialRepository {
	return &OwnerFinancialRepository{pilotPool: pilotPool}
}

// ========== Owner Statement Operations ==========

// CreateStatement creates a new owner statement.
// Uses OwnerStatementDTO to avoid GORM's embedded struct parsing conflict with domain.Money
// (which implements Scanner/Valuer) in association models like OwnerRentalIncome.
// Associations (RentalIncomes, Expenses, Adjustments) are NOT saved here because
// populateStatementData adds existing records for calculation purposes only.
func (r *OwnerFinancialRepository) CreateStatement(ctx context.Context, statement *domain.OwnerStatement) error {
	if err := statement.Validate(); err != nil {
		return fmt.Errorf("invalid statement: %w", err)
	}

	return r.CreateStatementCtx(ctx, statement)
}

// GetStatementByID retrieves a statement by ID, then loads its associations. The
// statement read and each association loader run on the pgx pilot pool in their own
// tenant transaction, so a failing association read can't poison the caller's tx —
// the former GORM SAVEPOINT guard is no longer needed. Association loads are
// best-effort (a failure leaves that slice empty), matching the prior behaviour.
func (r *OwnerFinancialRepository) GetStatementByID(ctx context.Context, tenantID, statementID sharedDomain.ID) (*domain.OwnerStatement, error) {
	var statement domain.OwnerStatement
	if err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			row, e := ownerdb.New(tx).GetStatementByID(ctx, ownerdb.GetStatementByIDParams{
				ID: pgconv.IDToPgUUID(statementID), TenantID: pgconv.IDToPgUUID(tenantID),
			})
			if e != nil {
				return e
			}
			statement = statementFromRow(row)
			enrichOwnerSalutations(ctx, tx, []domain.OwnerStatement{statement}, func(_ int, sal string) { statement.OwnerSalutation = sal })
			return nil
		}); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, sharedDomain.NewDomainError("statement_not_found", "Statement not found")
		}
		return nil, fmt.Errorf("failed to get statement: %w", err)
	}

	if incomes, e := r.GetRentalIncomes(ctx, tenantID, statementID); e == nil {
		statement.RentalIncomes = incomes
	}
	if expenses, e := r.GetExpenses(ctx, tenantID, statementID); e == nil {
		statement.Expenses = expenses
	}
	if adjustments, e := r.GetAdjustments(ctx, tenantID, statementID); e == nil {
		statement.Adjustments = adjustments
	}

	return &statement, nil
}

// GetStatementsByOwner retrieves statements for a specific owner with filtering.
// All optional filters are expressed via sqlc.narg; the exclude-list uses a text[]
// array param (`<> ALL`), and the dynamic sort is a whitelisted CASE ORDER BY
// (replacing the prior raw SortBy interpolation). Amount bounds are converted to
// jsonb minor units in Go before binding.
func (r *OwnerFinancialRepository) GetStatementsByOwner(ctx context.Context, tenantID, ownerID sharedDomain.ID, filters domain.StatementFilters) (*domain.PaginatedStatements, error) {
	// Amount bounds: major → minor units for the jsonb comparison (NewMoney handles
	// zero-decimal currencies like XOF). Currency defaults to the tenant's XOF.
	cur := filters.Currency
	if cur == "" {
		cur = "XOF"
	}
	var minAmount, maxAmount *int64
	if filters.MinAmount != nil {
		m, _ := sharedDomain.NewMoney(*filters.MinAmount, cur)
		v := m.Amount
		minAmount = &v
	}
	if filters.MaxAmount != nil {
		m, _ := sharedDomain.NewMoney(*filters.MaxAmount, cur)
		v := m.Amount
		maxAmount = &v
	}

	exclude := filters.ExcludePaymentStatuses
	if exclude == nil {
		exclude = []string{}
	}

	page := filters.Page
	if page < 1 {
		page = 1
	}
	limit := filters.Limit
	if limit < 1 || limit > 100 {
		limit = 20
	}
	offset := (page - 1) * limit

	sortBy := filters.SortBy
	if sortBy == "" {
		sortBy = "created_at"
	}
	// GORM default was DESC; only an explicit "asc" flips it.
	sortDesc := filters.SortOrder != "asc"

	var total int64
	var statements []domain.OwnerStatement
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			q := ownerdb.New(tx)
			n, e := q.CountStatementsByOwner(ctx, ownerdb.CountStatementsByOwnerParams{
				TenantID:        pgconv.IDToPgUUID(tenantID),
				OwnerID:         pgconv.IDToPgUUID(ownerID),
				StatementType:   pgconv.PgText(filters.StatementType),
				Status:          pgconv.PgText(filters.PaymentStatus),
				ExcludeStatuses: exclude,
				PeriodEnd:       pgconv.PgTimestamptzPtr(filters.PeriodEnd),
				PeriodStart:     pgconv.PgTimestamptzPtr(filters.PeriodStart),
				MinAmount:       pgconv.PgInt8Ptr(minAmount),
				MaxAmount:       pgconv.PgInt8Ptr(maxAmount),
			})
			if e != nil {
				return fmt.Errorf("failed to count statements: %w", e)
			}
			total = n
			rows, e := q.ListStatementsByOwner(ctx, ownerdb.ListStatementsByOwnerParams{
				TenantID:        pgconv.IDToPgUUID(tenantID),
				OwnerID:         pgconv.IDToPgUUID(ownerID),
				StatementType:   pgconv.PgText(filters.StatementType),
				Status:          pgconv.PgText(filters.PaymentStatus),
				ExcludeStatuses: exclude,
				PeriodEnd:       pgconv.PgTimestamptzPtr(filters.PeriodEnd),
				PeriodStart:     pgconv.PgTimestamptzPtr(filters.PeriodStart),
				MinAmount:       pgconv.PgInt8Ptr(minAmount),
				MaxAmount:       pgconv.PgInt8Ptr(maxAmount),
				SortBy:          sortBy,
				SortDesc:        sortDesc,
				Lim:             int32(limit),
				Off:             int32(offset),
			})
			if e != nil {
				return fmt.Errorf("failed to get statements: %w", e)
			}
			for _, row := range rows {
				statements = append(statements, statementFromRow(ownerdb.GetStatementByIDRow(row)))
			}
			enrichOwnerSalutations(ctx, tx, statements, func(i int, sal string) { statements[i].OwnerSalutation = sal })
			return nil
		})
	if err != nil {
		return nil, err
	}

	totalPages := int((total + int64(limit) - 1) / int64(limit))
	return &domain.PaginatedStatements{
		Statements:  statements,
		Total:       total,
		Page:        page,
		Limit:       limit,
		TotalPages:  totalPages,
		HasNext:     page < totalPages,
		HasPrevious: page > 1,
	}, nil
}

// GetStatementsByTenant mirrors GetStatementsByOwner but lists across the whole
// tenant (no owner_id predicate), via the sibling CountStatementsByTenant /
// ListStatementsByTenant sqlc queries. Backs the shared statements.Source
// tenant-wide listing (no party_id filter).
func (r *OwnerFinancialRepository) GetStatementsByTenant(ctx context.Context, tenantID sharedDomain.ID, filters domain.StatementFilters) (*domain.PaginatedStatements, error) {
	cur := filters.Currency
	if cur == "" {
		cur = "XOF"
	}
	var minAmount, maxAmount *int64
	if filters.MinAmount != nil {
		m, _ := sharedDomain.NewMoney(*filters.MinAmount, cur)
		v := m.Amount
		minAmount = &v
	}
	if filters.MaxAmount != nil {
		m, _ := sharedDomain.NewMoney(*filters.MaxAmount, cur)
		v := m.Amount
		maxAmount = &v
	}

	exclude := filters.ExcludePaymentStatuses
	if exclude == nil {
		exclude = []string{}
	}

	page := filters.Page
	if page < 1 {
		page = 1
	}
	limit := filters.Limit
	if limit < 1 || limit > 100 {
		limit = 20
	}
	offset := (page - 1) * limit

	sortBy := filters.SortBy
	if sortBy == "" {
		sortBy = "created_at"
	}
	sortDesc := filters.SortOrder != "asc"

	var total int64
	var statements []domain.OwnerStatement
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			q := ownerdb.New(tx)
			n, e := q.CountStatementsByTenant(ctx, ownerdb.CountStatementsByTenantParams{
				TenantID:        pgconv.IDToPgUUID(tenantID),
				StatementType:   pgconv.PgText(filters.StatementType),
				Status:          pgconv.PgText(filters.PaymentStatus),
				ExcludeStatuses: exclude,
				PeriodEnd:       pgconv.PgTimestamptzPtr(filters.PeriodEnd),
				PeriodStart:     pgconv.PgTimestamptzPtr(filters.PeriodStart),
				MinAmount:       pgconv.PgInt8Ptr(minAmount),
				MaxAmount:       pgconv.PgInt8Ptr(maxAmount),
			})
			if e != nil {
				return fmt.Errorf("failed to count statements: %w", e)
			}
			total = n
			rows, e := q.ListStatementsByTenant(ctx, ownerdb.ListStatementsByTenantParams{
				TenantID:        pgconv.IDToPgUUID(tenantID),
				StatementType:   pgconv.PgText(filters.StatementType),
				Status:          pgconv.PgText(filters.PaymentStatus),
				ExcludeStatuses: exclude,
				PeriodEnd:       pgconv.PgTimestamptzPtr(filters.PeriodEnd),
				PeriodStart:     pgconv.PgTimestamptzPtr(filters.PeriodStart),
				MinAmount:       pgconv.PgInt8Ptr(minAmount),
				MaxAmount:       pgconv.PgInt8Ptr(maxAmount),
				SortBy:          sortBy,
				SortDesc:        sortDesc,
				Lim:             int32(limit),
				Off:             int32(offset),
			})
			if e != nil {
				return fmt.Errorf("failed to get statements: %w", e)
			}
			for _, row := range rows {
				statements = append(statements, statementFromRow(ownerdb.GetStatementByIDRow(row)))
			}
			enrichOwnerSalutations(ctx, tx, statements, func(i int, sal string) { statements[i].OwnerSalutation = sal })
			return nil
		})
	if err != nil {
		return nil, err
	}

	totalPages := int((total + int64(limit) - 1) / int64(limit))
	return &domain.PaginatedStatements{
		Statements:  statements,
		Total:       total,
		Page:        page,
		Limit:       limit,
		TotalPages:  totalPages,
		HasNext:     page < totalPages,
		HasPrevious: page > 1,
	}, nil
}

// UpdateStatement updates an existing statement.
// Uses OwnerStatementDTO to avoid GORM's embedded struct parsing conflict with domain.Money.
func (r *OwnerFinancialRepository) UpdateStatement(ctx context.Context, statement *domain.OwnerStatement) error {
	if err := statement.Validate(); err != nil {
		return fmt.Errorf("invalid statement: %w", err)
	}

	return r.UpdateStatementCtx(ctx, statement)
}

// UpdateStatementDocumentPath updates only the document_path field on a statement.
func (r *OwnerFinancialRepository) UpdateStatementDocumentPath(ctx context.Context, statementID sharedDomain.ID, documentPath string) error {
	tenantID, _ := sharedDomain.ParseID(database.TenantFromContext(ctx))
	return r.UpdateStatementDocumentPathCtx(ctx, tenantID, statementID, documentPath)
}

// DeleteStatement soft-deletes a statement by ID, scoped to the given tenant and owner.
// Only removes the PDF reference (document_path) and sets deleted_at — the financial
// snapshot records (rental incomes, expenses, adjustments) are preserved for audit.
// The actual PDF file deletion is handled by the service layer via the Documents module.
func (r *OwnerFinancialRepository) DeleteStatement(ctx context.Context, tenantID, ownerID, statementID sharedDomain.ID) error {
	return database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			q := ownerdb.New(tx)
			count, err := q.CountStatementForOwner(ctx, ownerdb.CountStatementForOwnerParams{
				ID: pgconv.IDToPgUUID(statementID), TenantID: pgconv.IDToPgUUID(tenantID), OwnerID: pgconv.IDToPgUUID(ownerID),
			})
			if err != nil {
				return fmt.Errorf("failed to verify statement: %w", err)
			}
			if count == 0 {
				return sharedDomain.NewDomainError("statement_not_found", "Statement not found")
			}
			// Soft-delete + clear the document references (financial snapshot rows preserved).
			if _, err := q.SoftDeleteStatement(ctx, ownerdb.SoftDeleteStatementParams{
				ID: pgconv.IDToPgUUID(statementID), TenantID: pgconv.IDToPgUUID(tenantID), OwnerID: pgconv.IDToPgUUID(ownerID),
			}); err != nil {
				return fmt.Errorf("failed to soft-delete statement: %w", err)
			}
			return nil
		})
}

// GetStatementsByPeriod retrieves all statements for a specific period.
// Uses OwnerStatementDTO to avoid GORM's Money/embedded parsing conflict.
func (r *OwnerFinancialRepository) GetStatementsByPeriod(ctx context.Context, tenantID sharedDomain.ID, period domain.StatementPeriod) ([]domain.OwnerStatement, error) {
	var statements []domain.OwnerStatement
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			rows, e := ownerdb.New(tx).GetStatementsByPeriod(ctx, ownerdb.GetStatementsByPeriodParams{
				TenantID: pgconv.IDToPgUUID(tenantID), PeriodMonth: int32(period.Month), PeriodYear: int32(period.Year),
			})
			if e != nil {
				return e
			}
			for _, row := range rows {
				statements = append(statements, statementFromRow(ownerdb.GetStatementByIDRow(row)))
			}
			enrichOwnerSalutations(ctx, tx, statements, func(i int, sal string) { statements[i].OwnerSalutation = sal })
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("failed to get statements by period: %w", err)
	}
	return statements, nil
}

// Rental Income Operations are implemented on the pgx pilot pool in
// owner_financial_entities_pgx.go (owner GORM-exit Phase 3).

// ========== Expense Operations ==========

// CreateExpense creates a new expense entry
func (r *OwnerFinancialRepository) CreateExpense(ctx context.Context, expense *domain.OwnerExpense) error {
	now := time.Now().UTC()
	if expense.CreatedAt.IsZero() {
		expense.CreatedAt = now
	}
	expense.UpdatedAt = now
	updatedBy := expense.UpdatedBy
	if updatedBy.IsEmpty() {
		updatedBy = expense.CreatedBy
	}
	// expense_date is NOT NULL but absent from the domain struct: use the invoice
	// date when present, else the created-at date (drift reconciliation).
	expenseDate := expense.CreatedAt
	if expense.InvoiceDate != nil {
		expenseDate = *expense.InvoiceDate
	}
	return database.InTenantTx(ctx, r.pilotPool, expense.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			q := ownerdb.New(tx)
			// owner_id is NOT NULL but absent from the struct: derive from the statement.
			ownerID, err := q.GetStatementOwnerID(ctx, ownerdb.GetStatementOwnerIDParams{
				ID: pgconv.IDToPgUUID(expense.StatementID), TenantID: pgconv.IDToPgUUID(expense.TenantID),
			})
			if err != nil {
				return fmt.Errorf("resolve statement owner for expense: %w", err)
			}
			if err := q.CreateExpense(ctx, ownerdb.CreateExpenseParams{
				ID:               pgconv.IDToPgUUID(expense.ID),
				OwnerID:          ownerID,
				StatementID:      pgconv.IDToPgUUID(expense.StatementID),
				PropertyID:       pgconv.IDPtrToPgUUID(expense.PropertyID),
				PropertyAddress:  pgconv.PgText(expense.PropertyAddress),
				ExpenseType:      string(expense.ExpenseType),
				Category:         pgconv.PgText(expense.Category),
				Description:      pgconv.PgText(expense.Description),
				Amount:           expense.Amount,
				InvoiceReference: pgconv.PgText(expense.InvoiceReference),
				InvoiceDate:      pgconv.PgTimestamptzPtr(expense.InvoiceDate),
				VendorName:       pgconv.PgText(expense.VendorName),
				VendorID:         pgconv.IDPtrToPgUUID(expense.VendorID),
				IsApproved:       pgconv.PgBool(expense.IsApproved),
				ApprovedBy:       pgconv.IDPtrToPgUUID(expense.ApprovedBy),
				ApprovedAt:       pgconv.PgTimestamptzPtr(expense.ApprovedAt),
				Notes:            pgconv.PgText(expense.Notes),
				Metadata:         jsonOrEmpty(expense.Metadata, "{}"),
				TenantID:         pgconv.IDToPgUUID(expense.TenantID),
				CreatedAt:        pgconv.PgTimestamptz(expense.CreatedAt),
				UpdatedAt:        pgconv.PgTimestamptz(expense.UpdatedAt),
				CreatedBy:        pgconv.IDToPgUUID(expense.CreatedBy),
				UpdatedBy:        pgconv.IDOrNull(updatedBy),
				ExpenseDate:      pgconv.PgDate(expenseDate),
			}); err != nil {
				return fmt.Errorf("failed to create expense: %w", err)
			}
			return nil
		})
}

// GetExpenses retrieves all expenses for a statement
func (r *OwnerFinancialRepository) GetExpenses(ctx context.Context, tenantID, statementID sharedDomain.ID) ([]domain.OwnerExpense, error) {
	var expenses []domain.OwnerExpense
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			rows, e := ownerdb.New(tx).GetExpensesByStatement(ctx, ownerdb.GetExpensesByStatementParams{
				StatementID: pgconv.IDToPgUUID(statementID), TenantID: pgconv.IDToPgUUID(tenantID),
			})
			if e != nil {
				return e
			}
			for _, row := range rows {
				expenses = append(expenses, expenseFromRow(row))
			}
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("failed to get expenses: %w", err)
	}
	return expenses, nil
}

// GetExpensesByPeriod retrieves all expenses for an owner within a period.
// Wrapped in a SAVEPOINT so that schema-mismatch errors (e.g. missing columns)
// don't poison the outer RLS transaction and break downstream queries.
func (r *OwnerFinancialRepository) GetExpensesByPeriod(ctx context.Context, tenantID, ownerID sharedDomain.ID, startDate, endDate time.Time) ([]domain.OwnerExpense, error) {
	var expenses []domain.OwnerExpense
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			rows, e := ownerdb.New(tx).GetExpensesByOwnerPeriod(ctx, ownerdb.GetExpensesByOwnerPeriodParams{
				TenantID:        pgconv.IDToPgUUID(tenantID),
				OwnerID:         pgconv.IDToPgUUID(ownerID),
				PeriodStartDate: pgconv.PgTimestamptz(startDate),
				PeriodEndDate:   pgconv.PgTimestamptz(endDate),
			})
			if e != nil {
				return e
			}
			for _, row := range rows {
				expenses = append(expenses, expenseFromRow(ownerdb.GetExpensesByStatementRow(row)))
			}
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("failed to get expenses by period: %w", err)
	}
	return expenses, nil
}

// ApproveExpense approves an expense
func (r *OwnerFinancialRepository) ApproveExpense(ctx context.Context, tenantID, expenseID, approvedBy sharedDomain.ID) error {
	now := time.Now().UTC()
	return database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			n, err := ownerdb.New(tx).ApproveExpense(ctx, ownerdb.ApproveExpenseParams{
				ID:         pgconv.IDToPgUUID(expenseID),
				TenantID:   pgconv.IDToPgUUID(tenantID),
				ApprovedBy: pgconv.IDOrNull(approvedBy),
				ApprovedAt: pgconv.PgTimestamptz(now),
			})
			if err != nil {
				return fmt.Errorf("failed to approve expense: %w", err)
			}
			if n == 0 {
				return sharedDomain.NewDomainError("expense_not_found", "Expense not found")
			}
			return nil
		})
}

// Payment Schedule Operations are implemented on the pgx pilot pool in
// owner_payment_schedule_pgx.go (owner GORM-exit Phase 3).

// ========== Financial Operations ==========

// GetOwnerBalance retrieves the current balance for an owner
func (r *OwnerFinancialRepository) GetOwnerBalance(ctx context.Context, tenantID, ownerID sharedDomain.ID) (*domain.OwnerBalance, error) {
	var balance domain.OwnerBalance
	balance.OwnerID = ownerID
	balance.Currency = "XOF" // Default currency

	// amount_due / amount are stored in minor units; for XOF (exponent=0) minor ==
	// major, so the aggregated bigints map directly to the float64 balance fields.
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			q := ownerdb.New(tx)
			paid, e := q.BalancePaidAggregate(ctx, ownerdb.BalancePaidAggregateParams{
				TenantID: pgconv.IDToPgUUID(tenantID), OwnerID: pgconv.IDToPgUUID(ownerID),
			})
			if e != nil {
				return fmt.Errorf("failed to calculate paid balance: %w", e)
			}
			balance.CurrentBalance = float64(paid.TotalPaid)
			balance.LastStatementDate = pgconv.TimePtrFromTz(paid.LastStatementDate)

			pendingIncome, e := q.BalancePendingIncome(ctx, ownerdb.BalancePendingIncomeParams{
				TenantID: pgconv.IDToPgUUID(tenantID), OwnerID: pgconv.IDToPgUUID(ownerID),
			})
			if e != nil {
				return fmt.Errorf("failed to calculate pending income: %w", e)
			}
			balance.PendingIncome = float64(pendingIncome)

			pendingExpenses, e := q.BalancePendingExpenses(ctx, ownerdb.BalancePendingExpensesParams{
				TenantID: pgconv.IDToPgUUID(tenantID), OwnerID: pgconv.IDToPgUUID(ownerID),
			})
			if e != nil {
				return fmt.Errorf("failed to calculate pending expenses: %w", e)
			}
			balance.PendingExpenses = float64(pendingExpenses)

			count, e := q.CountActiveOwnerships(ctx, pgconv.IDToPgUUID(ownerID))
			if e != nil {
				return fmt.Errorf("failed to count properties: %w", e)
			}
			balance.TotalPropertiesManaged = int(count)
			return nil
		})
	if err != nil {
		return nil, err
	}

	// Next payment date from the payment schedule (its own pilot-pool read).
	schedule, err := r.GetPaymentSchedule(ctx, tenantID, ownerID)
	if err == nil && schedule != nil {
		balance.NextPaymentDate = &schedule.NextExecution
	}

	return &balance, nil
}

// GetPendingStatements retrieves all pending statements for a tenant.
// Uses OwnerStatementDTO to avoid GORM's Money/embedded parsing conflict.
func (r *OwnerFinancialRepository) GetPendingStatements(ctx context.Context, tenantID sharedDomain.ID) ([]domain.OwnerStatement, error) {
	var statements []domain.OwnerStatement
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			rows, e := ownerdb.New(tx).GetPendingStatements(ctx, pgconv.IDToPgUUID(tenantID))
			if e != nil {
				return e
			}
			for _, row := range rows {
				statements = append(statements, statementFromRow(ownerdb.GetStatementByIDRow(row)))
			}
			enrichOwnerSalutations(ctx, tx, statements, func(i int, sal string) { statements[i].OwnerSalutation = sal })
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("failed to get pending statements: %w", err)
	}
	return statements, nil
}

// ProcessPaymentBatch marks a batch of statements paid and advances the affected
// owners' payment schedules, atomically on one pgx tenant transaction. The
// schedule-advance is a raw exec (a conditional CASE update sqlc can't express);
// the statement marking uses the sqlc MarkStatementPaid query.
func (r *OwnerFinancialRepository) ProcessPaymentBatch(ctx context.Context, tenantID sharedDomain.ID, paymentBatch *domain.PaymentBatch) error {
	now := time.Now().UTC()
	statementIDs := make([]string, len(paymentBatch.StatementIDs))
	for i, id := range paymentBatch.StatementIDs {
		statementIDs[i] = id.String()
	}
	return database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			q := ownerdb.New(tx)
			for _, statementID := range paymentBatch.StatementIDs {
				n, err := q.MarkStatementPaid(ctx, ownerdb.MarkStatementPaidParams{
					ID:               pgconv.IDToPgUUID(statementID),
					TenantID:         pgconv.IDToPgUUID(tenantID),
					PaidDate:         pgconv.PgTimestamptzPtr(&now),
					PaymentReference: pgconv.PgText(paymentBatch.TransferReference),
				})
				if err != nil {
					return fmt.Errorf("failed to update statement %s: %w", statementID, err)
				}
				if n == 0 {
					return fmt.Errorf("failed to find statement %s", statementID)
				}
			}
			// Advance the affected owners' payment schedules (conditional CASE — raw exec).
			if _, err := tx.Exec(ctx, `
				UPDATE owner.payment_schedules
				SET last_executed = $1,
				    next_execution = CASE
				        WHEN DATE_PART('day', $2::timestamptz) = payment_day1 THEN
				            DATE_TRUNC('month', $2::timestamptz) + (payment_day2 || ' days')::interval
				        ELSE
				            DATE_TRUNC('month', $2::timestamptz + interval '1 month') + (payment_day1 || ' days')::interval
				    END,
				    updated_at = $1
				WHERE tenant_id = $3
				  AND owner_id IN (
				      SELECT DISTINCT owner_id FROM owner.owner_statements WHERE id = ANY($4::uuid[])
				  )`,
				now, paymentBatch.PaymentDate, tenantID.String(), statementIDs); err != nil {
				return fmt.Errorf("failed to update payment schedules: %w", err)
			}
			return nil
		})
}

// FindIssuedStatementForLeasePayment returns the ID of the first published owner
// statement (status IN 'issued', 'sent', 'viewed', 'finalized') whose statement
// period covers paidDate, for the owner of the property associated with leaseID.
//
// The join path is:
//
//	rental.leases → property.units             (via unit_id)
//	              → owner.property_owners       (via property_id)
//	              → owner.owner_statements      (via owner_id + tenant_id + period)
//
// When the lease has no unit (direct property lease), the join falls back through
// property_id directly. Returns nil, nil when no matching statement is found.
func (r *OwnerFinancialRepository) FindIssuedStatementForLeasePayment(
	ctx context.Context,
	tenantID, leaseID sharedDomain.ID,
	paidDate time.Time,
) (*sharedDomain.ID, error) {
	var result *sharedDomain.ID
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			id, e := ownerdb.New(tx).FindIssuedStatementForLeasePayment(ctx, ownerdb.FindIssuedStatementForLeasePaymentParams{
				TenantID: pgconv.IDToPgUUID(tenantID),
				PaidDate: pgconv.PgTimestamptz(paidDate),
				LeaseID:  pgconv.IDToPgUUID(leaseID),
			})
			if errors.Is(e, pgx.ErrNoRows) {
				return nil
			}
			if e != nil {
				return e
			}
			result = pgconv.PgUUIDToIDPtr(id)
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("FindIssuedStatementForLeasePayment: %w", err)
	}
	return result, nil
}
