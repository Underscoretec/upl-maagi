package services

// P9 unit tests: actively-managed property filter + remittance block
//
// Because filterActiveLeaseProperties issues a raw PostgreSQL query against
// rental.leases, the SQLite in-memory DB used by the unit-test harness will
// always fail that query and trigger the conservative fallback (all ownerships
// included). The tests below therefore focus on:
//
//  1. The IncludeEmpty=false filter that runs in pure Go after the DB step.
//  2. The PaymentBatchID field being carried onto the OwnerStatement.
//  3. The BIENS GÉRÉS count (unique properties from rental incomes) matching
//     the filtered income list.
//
// Integration tests covering the full PostgreSQL EXISTS subquery live in
// owner_statement_p9_integration_test.go (tagged "integration").

import (
	"context"
	"testing"
	"time"

	ownerDomain "maagi/internal/modules/owner/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/outbox/outboxtest"

)

// p9MockFinancialRepository extends MockFinancialRepository with configurable
// rental income responses used by the P9 filter tests.
type p9MockFinancialRepository struct {
	MockFinancialRepository
	rentalIncomesByPeriod []ownerDomain.OwnerRentalIncome
}

func (m *p9MockFinancialRepository) GetRentalIncomesByPeriod(
	ctx context.Context,
	tenantID, ownerID domain.ID,
	startDate, endDate time.Time,
) ([]ownerDomain.OwnerRentalIncome, error) {
	return m.rentalIncomesByPeriod, nil
}

// setupP9StatementService creates a service wired with the p9-extended mock.
func setupP9StatementService() (*OwnerStatementService, *p9MockFinancialRepository, *MockOwnerRepository) {
	financialRepo := &p9MockFinancialRepository{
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

// makePropertyOwner creates a PropertyOwner row for test seeding.
func makePropertyOwner(ownerID, propertyID, tenantID domain.ID) ownerDomain.PropertyOwner {
	return ownerDomain.PropertyOwner{
		OwnerID:    ownerID,
		PropertyID: propertyID,
		Active:     true,
	}
}

// makeRentalIncome creates an OwnerRentalIncome for a given property.
func makeRentalIncome(stmtID, propID domain.ID, received int64) ownerDomain.OwnerRentalIncome {
	return ownerDomain.OwnerRentalIncome{
		StatementID:  stmtID,
		PropertyID:   propID,
		PropertyAddress: "Test Property",
		MonthlyRent:  domain.Money{Amount: received, Currency: "XOF"},
		RentReceived: domain.Money{Amount: received, Currency: "XOF"},
		RentPeriod:   "2026-04",
		DaysInPeriod: 30,
		OutstandingAmount: domain.Money{Amount: 0, Currency: "XOF"},
	}
}

// --- Test 1: IncludeEmpty=true (default) retains properties with zero rent received ---
func TestGenerateStatement_IncludeEmpty_True_KeepsZeroRentProperties(t *testing.T) {
	svc, financialRepo, ownerRepo := setupP9StatementService()

	tenantID := domain.NewID()
	ownerID := domain.NewID()
	propA := domain.NewID() // active-lease property WITH activity
	propB := domain.NewID() // active-lease property WITHOUT activity

	// Seed owner
	createTestOwner(ownerRepo, tenantID, ownerID)

	// Two active-lease properties owned by this owner
	ownerRepo.propertyOwnerships = []ownerDomain.PropertyOwner{
		makePropertyOwner(ownerID, propA, tenantID),
		makePropertyOwner(ownerID, propB, tenantID),
	}

	// Seed rental incomes: propA has rent, propB has zero
	stmtID := domain.NewID()
	financialRepo.rentalIncomesByPeriod = []ownerDomain.OwnerRentalIncome{
		makeRentalIncome(stmtID, propA, 150000),
		makeRentalIncome(stmtID, propB, 0),
	}

	now := time.Now()
	req := GenerateStatementRequest{
		OwnerID:      ownerID,
		TenantID:     tenantID,
		GeneratedBy:  domain.NewID(),
		StatementType: ownerDomain.StatementTypeMonthly,
		Period: ownerDomain.StatementPeriod{
			StartDate: now.AddDate(0, -1, 0),
			EndDate:   now,
			Month:     int(now.Month()),
			Year:      now.Year(),
		},
		IncludeEmpty: true, // default: keep zero-rent active-lease properties
	}

	resp, err := svc.GenerateStatement(context.Background(), req)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	// Both properties should be present in the statement's rental incomes.
	if len(resp.Statement.RentalIncomes) != 2 {
		t.Errorf("expected 2 rental incomes (IncludeEmpty=true), got %d", len(resp.Statement.RentalIncomes))
	}
}

// --- Test 2: IncludeEmpty=false drops properties with zero rent received ---
func TestGenerateStatement_IncludeEmpty_False_DropsZeroRentProperties(t *testing.T) {
	svc, financialRepo, ownerRepo := setupP9StatementService()

	tenantID := domain.NewID()
	ownerID := domain.NewID()
	propA := domain.NewID() // active-lease property WITH activity
	propB := domain.NewID() // active-lease property WITHOUT activity in period

	createTestOwner(ownerRepo, tenantID, ownerID)
	ownerRepo.propertyOwnerships = []ownerDomain.PropertyOwner{
		makePropertyOwner(ownerID, propA, tenantID),
		makePropertyOwner(ownerID, propB, tenantID),
	}

	stmtID := domain.NewID()
	financialRepo.rentalIncomesByPeriod = []ownerDomain.OwnerRentalIncome{
		makeRentalIncome(stmtID, propA, 150000),
		makeRentalIncome(stmtID, propB, 0), // zero — should be dropped
	}

	now := time.Now()
	req := GenerateStatementRequest{
		OwnerID:      ownerID,
		TenantID:     tenantID,
		GeneratedBy:  domain.NewID(),
		StatementType: ownerDomain.StatementTypeMonthly,
		Period: ownerDomain.StatementPeriod{
			StartDate: now.AddDate(0, -1, 0),
			EndDate:   now,
			Month:     int(now.Month()),
			Year:      now.Year(),
		},
		IncludeEmpty: false, // drop active-lease properties with no recovered rent
	}

	resp, err := svc.GenerateStatement(context.Background(), req)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	// Only propA should appear (propB had zero rent received).
	if len(resp.Statement.RentalIncomes) != 1 {
		t.Errorf("expected 1 rental income (IncludeEmpty=false), got %d", len(resp.Statement.RentalIncomes))
	}
	if resp.Statement.RentalIncomes[0].PropertyID != propA {
		t.Errorf("expected propA in incomes, got %v", resp.Statement.RentalIncomes[0].PropertyID)
	}
}

// --- Test 3: BIENS GÉRÉS count matches filtered income count ---
func TestGenerateStatement_BiensGereCount_ReflectsFilteredProperties(t *testing.T) {
	svc, financialRepo, ownerRepo := setupP9StatementService()

	tenantID := domain.NewID()
	ownerID := domain.NewID()
	propA := domain.NewID()
	propB := domain.NewID()
	propC := domain.NewID() // no rental income for this period

	createTestOwner(ownerRepo, tenantID, ownerID)
	ownerRepo.propertyOwnerships = []ownerDomain.PropertyOwner{
		makePropertyOwner(ownerID, propA, tenantID),
		makePropertyOwner(ownerID, propB, tenantID),
		makePropertyOwner(ownerID, propC, tenantID),
	}

	stmtID := domain.NewID()
	// Only propA and propB have rental income entries
	financialRepo.rentalIncomesByPeriod = []ownerDomain.OwnerRentalIncome{
		makeRentalIncome(stmtID, propA, 100000),
		makeRentalIncome(stmtID, propB, 200000),
	}

	now := time.Now()
	req := GenerateStatementRequest{
		OwnerID:      ownerID,
		TenantID:     tenantID,
		GeneratedBy:  domain.NewID(),
		StatementType: ownerDomain.StatementTypeMonthly,
		Period: ownerDomain.StatementPeriod{
			StartDate: now.AddDate(0, -1, 0),
			EndDate:   now,
			Month:     int(now.Month()),
			Year:      now.Year(),
		},
		IncludeEmpty: true,
	}

	resp, err := svc.GenerateStatement(context.Background(), req)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	// countUniqueProperties used for BIENS GÉRÉS — should equal number of unique property IDs in incomes.
	count := countUniqueProperties(resp.Statement.RentalIncomes)
	if count != 2 {
		t.Errorf("expected BIENS GÉRÉS=2 (propA+propB in incomes), got %d", count)
	}
}

// --- Test 4: PaymentBatchID is carried onto the statement entity ---
func TestGenerateStatement_PaymentBatchID_CarriedOntoStatement(t *testing.T) {
	svc, _, ownerRepo := setupP9StatementService()

	tenantID := domain.NewID()
	ownerID := domain.NewID()
	batchID := domain.NewID()

	createTestOwner(ownerRepo, tenantID, ownerID)

	now := time.Now()
	req := GenerateStatementRequest{
		OwnerID:      ownerID,
		TenantID:     tenantID,
		GeneratedBy:  domain.NewID(),
		StatementType: ownerDomain.StatementTypeMonthly,
		Period: ownerDomain.StatementPeriod{
			StartDate: now.AddDate(0, -1, 0),
			EndDate:   now,
			Month:     int(now.Month()),
			Year:      now.Year(),
		},
		PaymentBatchID: &batchID,
		IncludeEmpty:   true,
	}

	resp, err := svc.GenerateStatement(context.Background(), req)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if resp.Statement.PaymentBatchID == nil {
		t.Fatal("expected PaymentBatchID to be set on statement, got nil")
	}
	if *resp.Statement.PaymentBatchID != batchID {
		t.Errorf("expected PaymentBatchID=%v, got %v", batchID, *resp.Statement.PaymentBatchID)
	}
}

// --- Test 5: Statement without PaymentBatchID has nil remittance batch field ---
func TestGenerateStatement_NoPaymentBatchID_RemittanceFieldNil(t *testing.T) {
	svc, _, ownerRepo := setupP9StatementService()

	tenantID := domain.NewID()
	ownerID := domain.NewID()

	createTestOwner(ownerRepo, tenantID, ownerID)

	now := time.Now()
	req := GenerateStatementRequest{
		OwnerID:      ownerID,
		TenantID:     tenantID,
		GeneratedBy:  domain.NewID(),
		StatementType: ownerDomain.StatementTypeMonthly,
		Period: ownerDomain.StatementPeriod{
			StartDate: now.AddDate(0, -1, 0),
			EndDate:   now,
			Month:     int(now.Month()),
			Year:      now.Year(),
		},
		// No PaymentBatchID — manual generation
		IncludeEmpty: true,
	}

	resp, err := svc.GenerateStatement(context.Background(), req)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if resp.Statement.PaymentBatchID != nil {
		t.Errorf("expected PaymentBatchID to be nil for manual statement, got %v", resp.Statement.PaymentBatchID)
	}
}

// --- Test 6: BulkGenerate forwards IncludeEmpty and PaymentBatchID to each sub-statement ---
func TestGenerateBulkStatements_ForwardsIncludeEmptyAndBatchID(t *testing.T) {
	svc, _, ownerRepo := setupP9StatementService()

	tenantID := domain.NewID()
	ownerID1 := domain.NewID()
	ownerID2 := domain.NewID()
	batchID := domain.NewID()

	createTestOwner(ownerRepo, tenantID, ownerID1)
	createTestOwner(ownerRepo, tenantID, ownerID2)

	now := time.Now()
	req := BulkGenerateStatementRequest{
		OwnerIDs:      []domain.ID{ownerID1, ownerID2},
		StatementType: ownerDomain.StatementTypeMonthly,
		Period: ownerDomain.StatementPeriod{
			StartDate: now.AddDate(0, -1, 0),
			EndDate:   now,
			Month:     int(now.Month()),
			Year:      now.Year(),
		},
		TenantID:       tenantID,
		GeneratedBy:    domain.NewID(),
		IncludeEmpty:   false,
		PaymentBatchID: &batchID,
	}

	resp, err := svc.GenerateBulkStatements(context.Background(), req)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if resp.TotalGenerated != 2 {
		t.Fatalf("expected 2 generated, got %d (errors: %v)", resp.TotalGenerated, resp.Errors)
	}

	for i, stmt := range resp.Statements {
		if stmt.PaymentBatchID == nil {
			t.Errorf("statement[%d]: expected PaymentBatchID to be set, got nil", i)
			continue
		}
		if *stmt.PaymentBatchID != batchID {
			t.Errorf("statement[%d]: expected PaymentBatchID=%v, got %v", i, batchID, *stmt.PaymentBatchID)
		}
	}
}
