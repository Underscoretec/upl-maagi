package services

// F10 tests: drop owner_rental_incomes cache-aside writes.
//
// Verified behaviours:
//
//  1. GetStatement with aggregator wired — the returned statement's
//     RentalIncomes[] is rebuilt on-demand from the aggregator, not from the
//     persisted owner_rental_incomes table (whose rows may be empty after F10
//     removes the write paths).
//
//  2. populateRentalIncomesFromAggregator (via GenerateStatement) — the service
//     does NOT call CreateRentalIncome on the financial repo. In-memory incomes
//     are still added for RecalculateAmounts(), but nothing is written to the
//     owner_rental_incomes table.
//
//  3. OnRentPaymentReceived — CreateRentalIncome is NOT called after F10.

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
// Instrumented mock repo that counts CreateRentalIncome calls
// ---------------------------------------------------------------------------

type f10MockFinancialRepository struct {
	MockFinancialRepository
	createRentalIncomeCalls int
}

func (m *f10MockFinancialRepository) CreateRentalIncome(ctx context.Context, income *ownerDomain.OwnerRentalIncome) error {
	m.createRentalIncomeCalls++
	// Mirror the base mock behaviour so other parts of the test still work
	if stmt, ok := m.statements[income.StatementID]; ok {
		stmt.RentalIncomes = append(stmt.RentalIncomes, *income)
	}
	return nil
}

// ---------------------------------------------------------------------------
// Shared fixture helpers
// ---------------------------------------------------------------------------

func buildF10Snapshot(ownerID, propertyID domain.ID, periodStart, periodEnd time.Time) *aggregator.OwnerStatementSnapshot {
	return &aggregator.OwnerStatementSnapshot{
		Owner: aggregator.OwnerHeader{
			ID:             ownerID,
			Name:           "Alice Propriétaire",
			CommissionRate: 10.0,
		},
		Period: aggregator.Period{
			Start: periodStart,
			End:   periodEnd,
			Label: "Juillet 2026",
		},
		Currency: "XOF",
		Properties: []aggregator.PropertySnapshot{
			{
				PropertyID: propertyID,
				Name:       "Villa Cocody",
				Tenants: []aggregator.TenantSnapshot{
					{
						Number:           1,
						Name:             "Bob Locataire",
						MonthlyRent:      300_000,
						AmountRecovered:  300_000,
						AgencyCommission: 30_000,
						UnpaidAmount:     0,
					},
				},
				TotalRecovered:  300_000,
				TotalCommission: 30_000,
			},
		},
		Totals: aggregator.SnapshotTotals{
			TotalRecovered:  300_000,
			TotalCommission: 30_000,
		},
	}
}

func setupF10Service() (*OwnerStatementService, *f10MockFinancialRepository, *MockOwnerRepository) {
	financialRepo := &f10MockFinancialRepository{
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
// Test 1: GetStatement projects rental_incomes from aggregator
// ---------------------------------------------------------------------------

// TestF10_GetStatement_RentalIncomesFromAggregator verifies that when the
// aggregator is wired, GetStatement rebuilds rental_incomes[] on-the-fly.
// The mock repo's GetStatementByID returns a statement with an empty
// RentalIncomes slice (mimicking a post-F10 DB that has no cached rows).
// The returned statement must carry the aggregator-projected incomes.
func TestF10_GetStatement_RentalIncomesFromAggregator(t *testing.T) {
	ctx := context.Background()
	tenantID := domain.NewID()
	ownerID := domain.NewID()
	propertyID := domain.NewID()
	generatedBy := domain.NewID()

	periodStart := time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)
	periodEnd := time.Date(2026, 7, 31, 23, 59, 59, 0, time.UTC)

	svc, financialRepo, ownerRepo := setupF10Service()

	// Seed owner
	require.NoError(t, ownerRepo.Create(ctx, &ownerDomain.Owner{
		ID:        ownerID,
		TenantID:  tenantID,
		FirstName: "Alice",
		LastName:  "Propriétaire",
		Email:     "alice@example.com",
		Phone:     "+221770000001",
	}))

	// Seed a statement with empty RentalIncomes (no cached rows — post-F10 state)
	stmt := ownerDomain.NewOwnerStatement(
		ownerID, tenantID, generatedBy,
		"Alice Propriétaire", "alice@example.com",
		ownerDomain.StatementTypeMonthly,
		ownerDomain.StatementPeriod{
			StartDate: periodStart,
			EndDate:   periodEnd,
			Month:     7,
			Year:      2026,
		},
		"XOF",
	)
	// Store with empty RentalIncomes to simulate the post-F10 DB state
	stmt.GrossRentalIncome = domain.Money{Amount: 300_000, Currency: "XOF"}
	stmt.AgencyCommission = domain.Money{Amount: 30_000, Currency: "XOF"}
	stmt.NetAmount = domain.Money{Amount: 270_000, Currency: "XOF"}
	stmt.AmountDue = domain.Money{Amount: 270_000, Currency: "XOF"}
	require.NoError(t, financialRepo.CreateStatement(ctx, stmt))

	// Wire aggregator with the known snapshot
	snap := buildF10Snapshot(ownerID, propertyID, periodStart, periodEnd)
	svc.SetAggregator(&mockOwnerStatementAggregator{snapshot: snap})

	// Retrieve the statement via the service
	retrieved, err := svc.GetStatement(ctx, stmt.ID, tenantID)
	require.NoError(t, err)
	require.NotNil(t, retrieved)

	// The RentalIncomes array must be projected from the aggregator, not from DB
	assert.Len(t, retrieved.RentalIncomes, 1,
		"GetStatement must project one rental income row from the aggregator")

	income := retrieved.RentalIncomes[0]
	assert.Equal(t, int64(300_000), income.RentReceived.Amount,
		"income.RentReceived must match aggregator AmountRecovered")
	assert.Equal(t, int64(30_000), income.CommissionAmount.Amount,
		"income.CommissionAmount must match aggregator AgencyCommission")
	assert.Equal(t, propertyID, income.PropertyID,
		"income.PropertyID must match the snapshot property")
	assert.Equal(t, "Bob Locataire", income.RenterName,
		"income.RenterName must match the snapshot tenant name")
	assert.Equal(t, "XOF", income.RentReceived.Currency,
		"income currency must be XOF")

	// Scalar fields on the parent statement must be unchanged (loaded from DB)
	assert.Equal(t, int64(300_000), retrieved.GrossRentalIncome.Amount,
		"GrossRentalIncome scalar must be unchanged from DB row")
}

// TestF10_GetStatement_AggregatorFails_FallsBackToDBIncomes verifies that when
// the aggregator errors, GetStatement logs and returns what GetStatementByID
// loaded (may be empty, but does not propagate the aggregator error).
func TestF10_GetStatement_AggregatorFails_FallsBackToDBIncomes(t *testing.T) {
	ctx := context.Background()
	tenantID := domain.NewID()
	ownerID := domain.NewID()
	generatedBy := domain.NewID()

	periodStart := time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)
	periodEnd := time.Date(2026, 7, 31, 23, 59, 59, 0, time.UTC)

	svc, financialRepo, ownerRepo := setupF10Service()

	require.NoError(t, ownerRepo.Create(ctx, &ownerDomain.Owner{
		ID:        ownerID,
		TenantID:  tenantID,
		FirstName: "Alice",
		LastName:  "Owner",
		Email:     "alice@example.com",
		Phone:     "+221770000001",
	}))

	stmt := ownerDomain.NewOwnerStatement(
		ownerID, tenantID, generatedBy,
		"Alice Owner", "alice@example.com",
		ownerDomain.StatementTypeMonthly,
		ownerDomain.StatementPeriod{
			StartDate: periodStart,
			EndDate:   periodEnd,
			Month:     7, Year: 2026,
		},
		"XOF",
	)
	require.NoError(t, financialRepo.CreateStatement(ctx, stmt))

	// Wire a failing aggregator
	svc.SetAggregator(&mockOwnerStatementAggregator{
		err: domain.NewDomainError("agg_fail", "simulated failure"),
	})

	// GetStatement must NOT return an error — aggregator failure is non-fatal
	retrieved, err := svc.GetStatement(ctx, stmt.ID, tenantID)
	require.NoError(t, err, "GetStatement must not propagate aggregator errors")
	require.NotNil(t, retrieved)
	// Falls back to DB-loaded (empty) incomes
	assert.Empty(t, retrieved.RentalIncomes,
		"on aggregator failure fallback returns DB-loaded incomes (empty in test)")
}

// ---------------------------------------------------------------------------
// Test 2: GenerateStatement does NOT call CreateRentalIncome
// ---------------------------------------------------------------------------

// TestF10_GenerateStatement_DoesNotWriteRentalIncomeRows verifies that
// GenerateStatement with the aggregator wired does NOT persist rows to
// owner_rental_incomes (CreateRentalIncome must never be called).
//
// The in-memory statement still has RentalIncomes populated for
// RecalculateAmounts() — that is intentional and unchanged by F10.
func TestF10_GenerateStatement_DoesNotWriteRentalIncomeRows(t *testing.T) {
	ctx := context.Background()
	tenantID := domain.NewID()
	ownerID := domain.NewID()
	propertyID := domain.NewID()
	generatedBy := domain.NewID()

	periodStart := time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)
	periodEnd := time.Date(2026, 8, 31, 23, 59, 59, 0, time.UTC)

	svc, financialRepo, ownerRepo := setupF10Service()

	require.NoError(t, ownerRepo.Create(ctx, &ownerDomain.Owner{
		ID:        ownerID,
		TenantID:  tenantID,
		FirstName: "Paul",
		LastName:  "Prop",
		Email:     "paul@example.com",
		Phone:     "+221770000002",
		TaxManagementPreference: string(ownerDomain.TaxManagementOwner),
		DefaultCommissionType:   string(ownerDomain.CommissionTypePercentage),
		DefaultCommissionValue:  10.0,
	}))

	snap := buildF10Snapshot(ownerID, propertyID, periodStart, periodEnd)
	svc.SetAggregator(&mockOwnerStatementAggregator{snapshot: snap})

	resp, err := svc.GenerateStatement(ctx, GenerateStatementRequest{
		OwnerID:       ownerID,
		StatementType: ownerDomain.StatementTypeMonthly,
		Period: ownerDomain.StatementPeriod{
			StartDate: periodStart,
			EndDate:   periodEnd,
			Month:     8,
			Year:      2026,
		},
		Currency:    "XOF",
		TenantID:    tenantID,
		GeneratedBy: generatedBy,
		IncludeEmpty: true,
	})
	require.NoError(t, err)
	require.NotNil(t, resp.Statement)

	// Core F10 assertion: CreateRentalIncome must NEVER have been called
	assert.Equal(t, 0, financialRepo.createRentalIncomeCalls,
		"F10: populateRentalIncomesFromAggregator must NOT call CreateRentalIncome")

	// In-memory scalar accumulation must still work (for PDF and statement save)
	stmt := resp.Statement
	assert.Equal(t, int64(300_000), stmt.GrossRentalIncome.Amount,
		"GrossRentalIncome must be computed from aggregator even without DB writes")
	assert.Equal(t, int64(30_000), stmt.AgencyCommission.Amount,
		"AgencyCommission must be computed from aggregator")
}

// ---------------------------------------------------------------------------
// Test 3: OnRentPaymentReceived does NOT call CreateRentalIncome
// ---------------------------------------------------------------------------

// TestF10_OnRentPaymentReceived_DoesNotWriteRentalIncomeRows verifies that
// the event handler ensures a draft statement exists but no longer persists
// a row to owner.owner_rental_incomes via CreateRentalIncome.
func TestF10_OnRentPaymentReceived_DoesNotWriteRentalIncomeRows(t *testing.T) {
	ctx := context.Background()
	tenantID := domain.NewID()
	ownerID := domain.NewID()
	propertyID := domain.NewID()

	financialRepo := &f10MockFinancialRepository{
		MockFinancialRepository: MockFinancialRepository{
			statements: make(map[domain.ID]*ownerDomain.OwnerStatement),
		},
	}
	ownerRepo := NewMockOwnerRepository()
	eventBus := NewMockEventBus()
	logger := NewMockLogger()

	outboxStore := outboxtest.NewFake()

	integrationSvc := NewFinancialIntegrationService(financialRepo, ownerRepo, eventBus, logger, noopTxManager{}, outboxStore)

	owner := &ownerDomain.Owner{
		ID:                     ownerID,
		TenantID:               tenantID,
		FirstName:              "Jane",
		LastName:               "Smith",
		Email:                  "jane@example.com",
		Phone:                  "+221770000003",
		DefaultCommissionType:  string(ownerDomain.CommissionTypePercentage),
		DefaultCommissionValue: 10.0,
		TaxManagementPreference: string(ownerDomain.TaxManagementOwner),
	}
	require.NoError(t, ownerRepo.Create(ctx, owner))
	ownerRepo.propertyOwners = map[domain.ID][]ownerDomain.Owner{
		propertyID: {*owner},
	}

	err := integrationSvc.OnRentPaymentReceived(
		ctx,
		domain.NewID(), // paymentID
		domain.NewID(), // leaseID
		propertyID,
		domain.NewID(), // tenantRenterID
		domain.Money{Amount: 250_000, Currency: "XOF"},
		"bank_transfer",
		"TXN-F10",
		time.Now(),
		tenantID,
	)
	require.NoError(t, err)

	// F10: CreateRentalIncome must NOT have been called
	assert.Equal(t, 0, financialRepo.createRentalIncomeCalls,
		"F10: OnRentPaymentReceived must NOT call CreateRentalIncome")

	// A draft statement must still be created (period-tracking is preserved)
	assert.Greater(t, len(financialRepo.statements), 0,
		"OnRentPaymentReceived must still create a draft statement for period tracking")

	// Verify the statement has no rental income rows (aggregator provides them on read)
	for _, stmt := range financialRepo.statements {
		assert.Empty(t, stmt.RentalIncomes,
			"draft statement must not have persisted rental income rows (F10)")
	}
}
