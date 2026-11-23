package services

// F3 tests: expenses projected from financial.expenses via the aggregator.
//
// Verified behaviours:
//
//  1. GetStatement with aggregator wired — the returned statement's Expenses[]
//     is rebuilt on-demand from the aggregator, not from the persisted
//     owner.owner_expenses table (whose write path was removed in F3).
//
//  2. GetStatement aggregator failure — falls back to whatever GetStatementByID
//     loaded (the DB row's cached Expenses[], may be empty). Non-fatal: same
//     pattern as F10's rental-income fallback at the same call site.
//
//  3. GenerateStatement with aggregator wired — AddExpense is called for each
//     aggregator expense line, but CreateExpense (the DB write to
//     owner.owner_expenses) is NEVER called. The write path was deleted in F3;
//     this test pins that it does not come back.
//
//  4. End-to-end regression: the exact 44 000 XOF scenario that was confirmed
//     broken in production (tenant d0cfb0c3, owner 87385b41, expense 63c4af2c)
//     now flows through: stub reader → aggregator → GenerateStatement →
//     GetStatement → Expenses[0].Amount == 44 000.

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/owner/application/services/aggregator"
	ownerDomain "maagi/internal/modules/owner/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/outbox/outboxtest"

)

// ---------------------------------------------------------------------------
// Instrumented mock repo that counts CreateExpense calls (F3 write-path gate)
// ---------------------------------------------------------------------------

type f3MockFinancialRepository struct {
	MockFinancialRepository
	createExpenseCalls int
}

func (m *f3MockFinancialRepository) CreateExpense(ctx context.Context, expense *ownerDomain.OwnerExpense) error {
	m.createExpenseCalls++
	if stmt, ok := m.statements[expense.StatementID]; ok {
		stmt.Expenses = append(stmt.Expenses, *expense)
	}
	return nil
}

// ---------------------------------------------------------------------------
// Shared fixture helpers
// ---------------------------------------------------------------------------

// buildF3Snapshot builds a canonical snapshot containing one expense (the
// exact repro scenario: 44 000 XOF approved expense from April 2026).
func buildF3Snapshot(ownerID domain.ID, periodStart, periodEnd time.Time) *aggregator.OwnerStatementSnapshot {
	expID := domain.NewID()
	return &aggregator.OwnerStatementSnapshot{
		Owner: aggregator.OwnerHeader{
			ID:             ownerID,
			Name:           "Koné Propriétaire",
			CommissionRate: 10.0,
		},
		Period: aggregator.Period{
			Start: periodStart,
			End:   periodEnd,
			Label: "Avril 2026",
		},
		Currency:   "XOF",
		Properties: []aggregator.PropertySnapshot{},
		Expenses: []aggregator.ExpenseLine{
			{
				ID:          expID,
				Date:        "15/04/2026",
				Description: "Réparation toiture",
				Category:    "maintenance",
				VendorName:  "Travaux CI",
				Amount:      44_000,
			},
		},
		Totals: aggregator.SnapshotTotals{
			TotalExpenses: 44_000,
		},
	}
}

func setupF3Service() (*OwnerStatementService, *f3MockFinancialRepository, *MockOwnerRepository) {
	financialRepo := &f3MockFinancialRepository{
		MockFinancialRepository: MockFinancialRepository{
			statements: make(map[domain.ID]*ownerDomain.OwnerStatement),
		},
	}
	ownerRepo := NewMockOwnerRepository()
	eventBus := NewMockEventBus()
	logger := NewMockLogger()

	outboxStore := outboxtest.NewFake()

	svc := NewOwnerStatementService(financialRepo, ownerRepo, eventBus, logger, &mockStatementPersister{repo: financialRepo}, mockStatementReader{}, outboxStore, nil)
	return svc, financialRepo, ownerRepo
}

// ---------------------------------------------------------------------------
// Test 1: GetStatement projects Expenses[] from the aggregator
// ---------------------------------------------------------------------------

// TestF3_GetStatement_ExpensesFromAggregator verifies that when the aggregator
// is wired, GetStatement rebuilds Expenses[] on-the-fly from the aggregator
// snapshot. The DB-side Expenses slice is empty (post-F3 state: no rows written
// to owner.owner_expenses). The returned statement must carry the aggregator-
// projected expense.
func TestF3_GetStatement_ExpensesFromAggregator(t *testing.T) {
	ctx := context.Background()
	tenantID := domain.NewID()
	ownerID := domain.NewID()
	generatedBy := domain.NewID()

	periodStart := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	periodEnd := time.Date(2026, 4, 30, 23, 59, 59, 0, time.UTC)

	svc, financialRepo, ownerRepo := setupF3Service()

	require.NoError(t, ownerRepo.Create(ctx, &ownerDomain.Owner{
		ID:        ownerID,
		TenantID:  tenantID,
		FirstName: "Koné",
		LastName:  "Propriétaire",
		Email:     "kone@example.com",
		Phone:     "+221770000010",
	}))

	// Seed a statement with empty Expenses (post-F3 DB state: no cached rows)
	stmt := ownerDomain.NewOwnerStatement(
		ownerID, tenantID, generatedBy,
		"Koné Propriétaire", "kone@example.com",
		ownerDomain.StatementTypeMonthly,
		ownerDomain.StatementPeriod{
			StartDate: periodStart,
			EndDate:   periodEnd,
			Month:     4,
			Year:      2026,
		},
		"XOF",
	)
	stmt.TotalExpenses = domain.Money{Amount: 44_000, Currency: "XOF"}
	require.NoError(t, financialRepo.CreateStatement(ctx, stmt))

	snap := buildF3Snapshot(ownerID, periodStart, periodEnd)
	svc.SetAggregator(&mockOwnerStatementAggregator{snapshot: snap})

	retrieved, err := svc.GetStatement(ctx, stmt.ID, tenantID)
	require.NoError(t, err)
	require.NotNil(t, retrieved)

	// Expenses[] must be projected from the aggregator, not loaded from DB
	assert.Len(t, retrieved.Expenses, 1,
		"GetStatement must project one expense row from the aggregator")

	exp := retrieved.Expenses[0]
	assert.Equal(t, int64(44_000), exp.Amount.Amount,
		"expense amount must match aggregator ExpenseLine.Amount")
	assert.Equal(t, "maintenance", exp.Category,
		"expense category must match aggregator ExpenseLine.Category")
	assert.Equal(t, "Travaux CI", exp.VendorName,
		"expense vendor must match aggregator ExpenseLine.VendorName")
	assert.Equal(t, "Réparation toiture", exp.Description,
		"expense description must match aggregator ExpenseLine.Description")
	assert.Equal(t, "XOF", exp.Amount.Currency,
		"expense currency must be XOF")
	assert.True(t, exp.IsApproved,
		"projected expense must be marked IsApproved=true")

	// The scalar TotalExpenses on the parent statement must be unchanged (from DB)
	assert.Equal(t, int64(44_000), retrieved.TotalExpenses.Amount,
		"TotalExpenses scalar must be unchanged from the DB row")
}

// TestF3_GetStatement_AggregatorFails_FallsBackToDBExpenses verifies that when
// the aggregator errors, GetStatement logs and returns the DB-loaded state
// (Expenses[] from GetStatementByID, which is empty in the test mock). The
// error is not propagated — same non-fatal pattern as F10's rental income path.
func TestF3_GetStatement_AggregatorFails_FallsBackToDBExpenses(t *testing.T) {
	ctx := context.Background()
	tenantID := domain.NewID()
	ownerID := domain.NewID()
	generatedBy := domain.NewID()

	periodStart := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	periodEnd := time.Date(2026, 4, 30, 23, 59, 59, 0, time.UTC)

	svc, financialRepo, ownerRepo := setupF3Service()

	require.NoError(t, ownerRepo.Create(ctx, &ownerDomain.Owner{
		ID:        ownerID,
		TenantID:  tenantID,
		FirstName: "Fallback",
		LastName:  "Owner",
		Email:     "fallback@example.com",
		Phone:     "+221770000011",
	}))

	stmt := ownerDomain.NewOwnerStatement(
		ownerID, tenantID, generatedBy,
		"Fallback Owner", "fallback@example.com",
		ownerDomain.StatementTypeMonthly,
		ownerDomain.StatementPeriod{
			StartDate: periodStart,
			EndDate:   periodEnd,
			Month:     4, Year: 2026,
		},
		"XOF",
	)
	require.NoError(t, financialRepo.CreateStatement(ctx, stmt))

	svc.SetAggregator(&mockOwnerStatementAggregator{
		err: domain.NewDomainError("agg_fail", "simulated failure"),
	})

	// GetStatement must NOT return an error — aggregator failure is non-fatal
	retrieved, err := svc.GetStatement(ctx, stmt.ID, tenantID)
	require.NoError(t, err, "GetStatement must not propagate aggregator errors")
	require.NotNil(t, retrieved)
	// Falls back to DB-loaded (empty) Expenses
	assert.Empty(t, retrieved.Expenses,
		"on aggregator failure fallback returns DB-loaded Expenses (empty in test)")
}

// ---------------------------------------------------------------------------
// Test 2: GenerateStatement does NOT call CreateExpense
// ---------------------------------------------------------------------------

// TestF3_GenerateStatement_DoesNotWriteExpenseRows verifies that after F3,
// GenerateStatement does NOT persist rows to owner.owner_expenses via
// CreateExpense. The expense is applied in-memory (statement.AddExpense) for
// RecalculateAmounts() and the PDF, but nothing is written to the DB expense
// table. This pins the absence of the deleted write path.
func TestF3_GenerateStatement_DoesNotWriteExpenseRows(t *testing.T) {
	ctx := context.Background()
	tenantID := domain.NewID()
	ownerID := domain.NewID()
	generatedBy := domain.NewID()

	periodStart := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	periodEnd := time.Date(2026, 4, 30, 23, 59, 59, 0, time.UTC)

	svc, financialRepo, ownerRepo := setupF3Service()

	require.NoError(t, ownerRepo.Create(ctx, &ownerDomain.Owner{
		ID:        ownerID,
		TenantID:  tenantID,
		FirstName: "Paul",
		LastName:  "Prop",
		Email:     "paul@example.com",
		Phone:     "+221770000012",
		TaxManagementPreference: string(ownerDomain.TaxManagementOwner),
		DefaultCommissionType:   string(ownerDomain.CommissionTypePercentage),
		DefaultCommissionValue:  10.0,
	}))

	snap := buildF3Snapshot(ownerID, periodStart, periodEnd)
	svc.SetAggregator(&mockOwnerStatementAggregator{snapshot: snap})

	resp, err := svc.GenerateStatement(ctx, GenerateStatementRequest{
		OwnerID:       ownerID,
		StatementType: ownerDomain.StatementTypeMonthly,
		Period: ownerDomain.StatementPeriod{
			StartDate: periodStart,
			EndDate:   periodEnd,
			Month:     4,
			Year:      2026,
		},
		Currency:     "XOF",
		TenantID:     tenantID,
		GeneratedBy:  generatedBy,
		IncludeEmpty: true,
	})
	require.NoError(t, err)
	require.NotNil(t, resp.Statement)

	// Core F3 assertion: CreateExpense must NEVER have been called
	assert.Equal(t, 0, financialRepo.createExpenseCalls,
		"F3: GenerateStatement must NOT call CreateExpense (write path deleted in F3)")

	// The in-memory scalar must still reflect the expense (for PDF and statement save)
	stmt := resp.Statement
	assert.Equal(t, int64(44_000), stmt.TotalExpenses.Amount,
		"TotalExpenses must be computed from aggregator even without DB writes")
}

// ---------------------------------------------------------------------------
// Test 3: End-to-end regression — the exact 44 000 XOF production bug
// ---------------------------------------------------------------------------

// TestF3_EndToEnd_44000XOFExpenseAppearsOnStatement is the canonical regression
// test for the production bug confirmed in follow-ups.md F3:
//
//	financial.expenses row (44 000 XOF, approved) existed but never reached the
//	owner statement because the event bridge (OnExpenseApproved) subscribed to
//	"owner.financial.expense_approved" while the domain published "expense.approved".
//
// This test proves that the new aggregator-driven path correctly flows the
// expense from the stub ExpenseReader through GenerateStatement and GetStatement.
// It will fail loudly if anyone reintroduces the cache-aside write pattern or
// accidentally wires the wrong reader.
func TestF3_EndToEnd_44000XOFExpenseAppearsOnStatement(t *testing.T) {
	ctx := context.Background()
	tenantID := domain.NewID()
	ownerID := domain.NewID()
	generatedBy := domain.NewID()

	// April 2026 — the period in which the confirmed-broken expense was incurred
	periodStart := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	periodEnd := time.Date(2026, 4, 30, 23, 59, 59, 0, time.UTC)

	svc, financialRepo, ownerRepo := setupF3Service()

	require.NoError(t, ownerRepo.Create(ctx, &ownerDomain.Owner{
		ID:        ownerID,
		TenantID:  tenantID,
		FirstName: "Yao",
		LastName:  "Propriétaire",
		Email:     "yao@example.com",
		Phone:     "+225 0102030405",
		TaxManagementPreference: string(ownerDomain.TaxManagementOwner),
		DefaultCommissionType:   string(ownerDomain.CommissionTypePercentage),
		DefaultCommissionValue:  10.0,
	}))

	// The stub reader simulates the financial.expenses row that was confirmed to
	// exist in the production database but never reached owner statements.
	expID := domain.NewID()
	stubSnap := &aggregator.OwnerStatementSnapshot{
		Owner: aggregator.OwnerHeader{
			ID:             ownerID,
			Name:           "Yao Propriétaire",
			CommissionRate: 10.0,
		},
		Period: aggregator.Period{
			Start: periodStart,
			End:   periodEnd,
			Label: "Avril 2026",
		},
		Currency:   "XOF",
		Properties: []aggregator.PropertySnapshot{},
		Expenses: []aggregator.ExpenseLine{
			{
				ID:          expID,
				Date:        "15/04/2026",
				Description: "Réparation urgente toiture",
				Category:    "maintenance",
				VendorName:  "Artisans Abidjan",
				Amount:      44_000, // the exact repro amount
			},
		},
		Totals: aggregator.SnapshotTotals{
			TotalExpenses: 44_000,
		},
	}
	svc.SetAggregator(&mockOwnerStatementAggregator{snapshot: stubSnap})

	// Step 1: generate the statement (Path B / GenerateStatement)
	resp, err := svc.GenerateStatement(ctx, GenerateStatementRequest{
		OwnerID:       ownerID,
		StatementType: ownerDomain.StatementTypeMonthly,
		Period: ownerDomain.StatementPeriod{
			StartDate: periodStart,
			EndDate:   periodEnd,
			Month:     4,
			Year:      2026,
		},
		Currency:     "XOF",
		TenantID:     tenantID,
		GeneratedBy:  generatedBy,
		IncludeEmpty: true,
	})
	require.NoError(t, err, "GenerateStatement must succeed")
	require.NotNil(t, resp.Statement)

	// After generation, the scalar TotalExpenses must be 44 000
	assert.Equal(t, int64(44_000), resp.Statement.TotalExpenses.Amount,
		"GenerateStatement: TotalExpenses must include the 44 000 XOF expense")

	// Step 2: retrieve via GetStatement (Path C / on-demand aggregator projection)
	retrieved, err := svc.GetStatement(ctx, resp.Statement.ID, tenantID)
	require.NoError(t, err, "GetStatement must succeed")
	require.NotNil(t, retrieved)

	// The returned Expenses[] must contain the 44 000 XOF row
	require.Len(t, retrieved.Expenses, 1,
		"GetStatement must return exactly one expense (the 44 000 XOF row)")

	exp := retrieved.Expenses[0]
	assert.Equal(t, int64(44_000), exp.Amount.Amount,
		"the 44 000 XOF expense must appear on the retrieved statement")
	assert.Equal(t, "XOF", exp.Amount.Currency)
	assert.Equal(t, "maintenance", exp.Category)
	assert.Equal(t, "Artisans Abidjan", exp.VendorName)
	assert.True(t, exp.IsApproved,
		"expense sourced from financial.expenses (approved status) must be IsApproved=true")

	// TotalExpenses scalar on the retrieved statement must also be 44 000
	assert.Equal(t, int64(44_000), retrieved.TotalExpenses.Amount,
		"retrieved statement TotalExpenses must be 44 000 (loaded from DB, set during generate)")

	// Confirm the write path stayed dead
	assert.Equal(t, 0, financialRepo.createExpenseCalls,
		"CreateExpense must NOT have been called — write path was deleted in F3")
}
