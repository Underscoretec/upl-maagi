package services

// Phase B acceptance tests for owner-statements-unification.
//
// These tests verify that OwnerStatementService.GenerateStatement correctly
// uses the aggregator to compute GrossRentalIncome from rental.rent_payments
// rather than from stale owner_rental_incomes rows written by prior statements.
//
// Scenario tested (the exact user-reported bug):
//   - July 2026 lease: rent due 400 000 XOF, renter paid 200 000 XOF (Partial).
//   - GenerateStatement for July 2026 is called on a fresh owner with no prior
//     owner_rental_incomes rows in the database.
//   - Pre-fix: GrossRentalIncome = 0, AgencyCommission = 0, NetAmount = 0.
//   - Post-fix (Phase B): GrossRentalIncome = 200 000, AgencyCommission = 20 000,
//     NetAmount = 180 000.
//
// These are unit-level tests (no Postgres required) that use the mock
// infrastructure already present in owner_statement_service_test.go.  The
// aggregator is stubbed via a mock that returns a pre-built OwnerStatementSnapshot.

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/owner/application/services/aggregator"
	ownerDomain "maagi/internal/modules/owner/domain"
	"maagi/internal/shared/domain"
)

// ---------------------------------------------------------------------------
// Mock aggregator
// ---------------------------------------------------------------------------

// mockOwnerStatementAggregator is a test double for aggregator.OwnerStatementAggregator.
// It returns a pre-built snapshot so tests can control what the aggregator produces
// without needing real DB-backed repos.
type mockOwnerStatementAggregator struct {
	snapshot *aggregator.OwnerStatementSnapshot
	err      error
}

func (m *mockOwnerStatementAggregator) Aggregate(
	ctx context.Context,
	tenantID domain.ID,
	ownerID domain.ID,
	period aggregator.Period,
	opts aggregator.AggregateOptions,
) (*aggregator.OwnerStatementSnapshot, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.snapshot, nil
}

// ---------------------------------------------------------------------------
// Test: Phase B acceptance — July 2026 partial payment
//
// Asserts that the persisted OwnerStatement.GrossRentalIncome equals the amount
// recovered by the aggregator (not zero, which was the pre-fix value).
// ---------------------------------------------------------------------------

// TestPhaseB_GenerateStatement_PartialPayment_GrossRentalIncomeIsNonZero is
// the acceptance test that would have caught the original reported bug.
//
// Scenario: July 2026 lease, 400 000 XOF due, 200 000 XOF paid (Partial).
// Expected persisted values after GenerateStatement:
//   - GrossRentalIncome.Amount == 200 000
//   - AgencyCommission.Amount  == 20 000  (10 % of 200 000)
//   - NetAmount.Amount         == 180 000 (200 000 − 20 000)
func TestPhaseB_GenerateStatement_PartialPayment_GrossRentalIncomeIsNonZero(t *testing.T) {
	// ---- fixture IDs ----
	ctx := context.Background()
	tenantID := domain.NewID()
	ownerID := domain.NewID()
	propertyID := domain.NewID()
	generatedBy := domain.NewID()

	// ---- period: July 2026 ----
	periodStart := time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)
	periodEnd := time.Date(2026, 7, 31, 23, 59, 59, 0, time.UTC)

	// ---- wire service with mock aggregator ----
	svc, financialRepo, ownerRepo, _, _ := setupStatementService()

	// Create owner with 10 % commission
	owner := &ownerDomain.Owner{
		ID:                      ownerID,
		TenantID:                tenantID,
		FirstName:               "Marie",
		LastName:                "Dupont",
		Email:                   "marie.dupont@example.com",
		Phone:                   "+221770000001",
		TaxManagementPreference: string(ownerDomain.TaxManagementOwner),
		DefaultCommissionType:   string(ownerDomain.CommissionTypePercentage),
		DefaultCommissionValue:  10.0,
	}
	require.NoError(t, ownerRepo.Create(ctx, owner))

	// Build an aggregator snapshot that matches the partial-payment fixture:
	//   AmountRecovered = 200 000  (paid 200 000 of 400 000 due)
	//   AgencyCommission = 20 000  (10 % of 200 000)
	//   UnpaidAmount     = 200 000 (outstanding balance)
	snap := &aggregator.OwnerStatementSnapshot{
		Owner: aggregator.OwnerHeader{
			ID:             ownerID,
			Name:           "Marie Dupont",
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
				Name:       "Villa Test - Cocody",
				Tenants: []aggregator.TenantSnapshot{
					{
						Number:           1,
						Name:             "Jean Locataire",
						MonthlyRent:      400_000,
						Arrears:          0,
						RentDue:          400_000,
						AmountRecovered:  200_000,
						MonthsRecovered:  "Acpte Juil-2026",
						AgencyCommission: 20_000,
						UnpaidAmount:     200_000,
					},
				},
				TotalMonthlyRent: 400_000,
				TotalRecovered:   200_000,
				TotalCommission:  20_000,
				TotalUnpaid:      200_000,
			},
		},
		Totals: aggregator.SnapshotTotals{
			TotalMonthlyRents: 400_000,
			TotalRecovered:    200_000,
			TotalCommission:   20_000,
			TotalUnpaid:       200_000,
		},
	}

	mockAgg := &mockOwnerStatementAggregator{snapshot: snap}
	svc.SetAggregator(mockAgg)

	// ---- generate statement ----
	req := GenerateStatementRequest{
		OwnerID:       ownerID,
		StatementType: ownerDomain.StatementTypeMonthly,
		Period: ownerDomain.StatementPeriod{
			StartDate: periodStart,
			EndDate:   periodEnd,
			Month:     7,
			Year:      2026,
		},
		Currency:    "XOF",
		TenantID:    tenantID,
		GeneratedBy: generatedBy,
		IncludeEmpty: true,
	}

	resp, err := svc.GenerateStatement(ctx, req)
	require.NoError(t, err)
	require.NotNil(t, resp)
	require.NotNil(t, resp.Statement)

	// ---- retrieve persisted statement from mock repo ----
	stmt := resp.Statement

	// Verify the persisted statement (this is the row that would have shown 0
	// in the FE list view before Phase B).
	assert.Equal(t, int64(200_000), stmt.GrossRentalIncome.Amount,
		"REGRESSION: GrossRentalIncome must be 200 000 (partial cash received), not 0")

	assert.Equal(t, int64(20_000), stmt.AgencyCommission.Amount,
		"AgencyCommission must be 10%% of 200 000 = 20 000")

	assert.Equal(t, int64(180_000), stmt.NetAmount.Amount,
		"NetAmount must be GrossRentalIncome − AgencyCommission = 180 000")

	// The income row must also be persisted (AddRentalIncome is called per tenant)
	var incomeRows int
	for _, s := range financialRepo.statements {
		incomeRows += len(s.RentalIncomes)
	}
	assert.Greater(t, incomeRows, 0, "at least one OwnerRentalIncome row must be persisted")

	// Confirm the income row carries the correct amounts
	if len(stmt.RentalIncomes) > 0 {
		income := stmt.RentalIncomes[0]
		assert.Equal(t, int64(200_000), income.RentReceived.Amount,
			"persisted income row RentReceived must match AmountRecovered")
		assert.Equal(t, int64(20_000), income.CommissionAmount.Amount,
			"persisted income row CommissionAmount must be 10%% of 200 000")
		assert.Equal(t, propertyID, income.PropertyID,
			"persisted income row PropertyID must match snapshot PropertyID")
	}
}

// TestPhaseB_GenerateStatement_FullyPaid_CorrectTotals verifies the standard
// (fully paid) case still works correctly after the Phase B refactor.
//
// Scenario: July 2026 lease, 500 000 XOF due, 500 000 XOF paid (Paid).
// Expected: GrossRentalIncome = 500 000, Commission = 50 000, Net = 450 000.
func TestPhaseB_GenerateStatement_FullyPaid_CorrectTotals(t *testing.T) {
	ctx := context.Background()
	tenantID := domain.NewID()
	ownerID := domain.NewID()
	propertyID := domain.NewID()
	generatedBy := domain.NewID()

	periodStart := time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)
	periodEnd := time.Date(2026, 7, 31, 23, 59, 59, 0, time.UTC)

	svc, _, ownerRepo, _, _ := setupStatementService()

	owner := &ownerDomain.Owner{
		ID:                      ownerID,
		TenantID:                tenantID,
		FirstName:               "Paul",
		LastName:                "Owner",
		Email:                   "paul@example.com",
		Phone:                   "+221770000002",
		TaxManagementPreference: string(ownerDomain.TaxManagementOwner),
		DefaultCommissionType:   string(ownerDomain.CommissionTypePercentage),
		DefaultCommissionValue:  10.0,
	}
	require.NoError(t, ownerRepo.Create(ctx, owner))

	snap := &aggregator.OwnerStatementSnapshot{
		Owner: aggregator.OwnerHeader{
			ID:             ownerID,
			Name:           "Paul Owner",
			CommissionRate: 10.0,
		},
		Period:   aggregator.Period{Start: periodStart, End: periodEnd, Label: "Juillet 2026"},
		Currency: "XOF",
		Properties: []aggregator.PropertySnapshot{
			{
				PropertyID: propertyID,
				Name:       "Residence Les Pins",
				Tenants: []aggregator.TenantSnapshot{
					{
						Number:           1,
						Name:             "Sophie Renter",
						MonthlyRent:      500_000,
						AmountRecovered:  500_000,
						MonthsRecovered:  "Juil-2026",
						AgencyCommission: 50_000,
					},
				},
				TotalRecovered:  500_000,
				TotalCommission: 50_000,
			},
		},
		Totals: aggregator.SnapshotTotals{
			TotalRecovered:  500_000,
			TotalCommission: 50_000,
		},
	}

	svc.SetAggregator(&mockOwnerStatementAggregator{snapshot: snap})

	resp, err := svc.GenerateStatement(ctx, GenerateStatementRequest{
		OwnerID:       ownerID,
		StatementType: ownerDomain.StatementTypeMonthly,
		Period: ownerDomain.StatementPeriod{
			StartDate: periodStart,
			EndDate:   periodEnd,
			Month:     7,
			Year:      2026,
		},
		Currency:    "XOF",
		TenantID:    tenantID,
		GeneratedBy: generatedBy,
		IncludeEmpty: true,
	})
	require.NoError(t, err)
	require.NotNil(t, resp.Statement)

	stmt := resp.Statement
	assert.Equal(t, int64(500_000), stmt.GrossRentalIncome.Amount, "fully paid: gross must be 500 000")
	assert.Equal(t, int64(50_000), stmt.AgencyCommission.Amount, "fully paid: commission must be 50 000")
	assert.Equal(t, int64(450_000), stmt.NetAmount.Amount, "fully paid: net must be 450 000")
}

// TestPhaseB_GenerateStatement_AggregatorFails_FallsBackToLegacy verifies that
// when the aggregator returns an error, the service falls back to the legacy
// GetRentalIncomesByPeriod path (which returns empty results for fresh statements,
// but at least doesn't crash — non-fatal fallback).
func TestPhaseB_GenerateStatement_AggregatorFails_FallsBackToLegacy(t *testing.T) {
	ctx := context.Background()
	tenantID := domain.NewID()
	ownerID := domain.NewID()
	generatedBy := domain.NewID()

	svc, _, ownerRepo, _, _ := setupStatementService()

	owner := &ownerDomain.Owner{
		ID:                      ownerID,
		TenantID:                tenantID,
		FirstName:               "Fallback",
		LastName:                "Test",
		Email:                   "fallback@example.com",
		Phone:                   "+221770000003",
		TaxManagementPreference: string(ownerDomain.TaxManagementOwner),
	}
	require.NoError(t, ownerRepo.Create(ctx, owner))

	// Wire an aggregator that always fails
	svc.SetAggregator(&mockOwnerStatementAggregator{
		err: domain.NewDomainError("aggregator_error", "simulated aggregator failure"),
	})

	// Statement generation must NOT fail even when the aggregator errors
	resp, err := svc.GenerateStatement(ctx, GenerateStatementRequest{
		OwnerID:       ownerID,
		StatementType: ownerDomain.StatementTypeMonthly,
		Period: ownerDomain.StatementPeriod{
			StartDate: time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC),
			EndDate:   time.Date(2026, 7, 31, 23, 59, 59, 0, time.UTC),
			Month:     7,
			Year:      2026,
		},
		Currency:    "XOF",
		TenantID:    tenantID,
		GeneratedBy: generatedBy,
	})
	// The service must complete without error (non-fatal aggregator fallback)
	require.NoError(t, err, "GenerateStatement must not fail when aggregator errors — fallback is non-fatal")
	require.NotNil(t, resp.Statement, "statement must be created even on aggregator failure")
}

// TestPhaseB_GenerateStatement_SumInvariant verifies the core invariant:
//
//	GrossRentalIncome == sum(snapshot.Properties[].Tenants[].AmountRecovered)
//
// This is the invariant from the plan's acceptance criteria.
func TestPhaseB_GenerateStatement_SumInvariant(t *testing.T) {
	ctx := context.Background()
	tenantID := domain.NewID()
	ownerID := domain.NewID()
	prop1ID := domain.NewID()
	prop2ID := domain.NewID()
	generatedBy := domain.NewID()

	periodStart := time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)
	periodEnd := time.Date(2026, 8, 31, 23, 59, 59, 0, time.UTC)

	svc, _, ownerRepo, _, _ := setupStatementService()

	owner := &ownerDomain.Owner{
		ID:                      ownerID,
		TenantID:                tenantID,
		FirstName:               "Multi",
		LastName:                "Property",
		Email:                   "multi@example.com",
		Phone:                   "+221770000004",
		TaxManagementPreference: string(ownerDomain.TaxManagementOwner),
		DefaultCommissionValue:  10.0,
	}
	require.NoError(t, ownerRepo.Create(ctx, owner))

	// Two properties, one tenant each, different statuses (Partial + Overpaid)
	// Property 1: Partial 200 000 of 400 000
	// Property 2: Overpaid 800 000 against 400 000 due
	// Sum of AmountRecovered: 200 000 + 800 000 = 1 000 000
	snap := &aggregator.OwnerStatementSnapshot{
		Owner:    aggregator.OwnerHeader{ID: ownerID, Name: "Multi Property", CommissionRate: 10.0},
		Period:   aggregator.Period{Start: periodStart, End: periodEnd, Label: "Août 2026"},
		Currency: "XOF",
		Properties: []aggregator.PropertySnapshot{
			{
				PropertyID: prop1ID,
				Name:       "Immeuble A",
				Tenants: []aggregator.TenantSnapshot{
					{Number: 1, Name: "Renter A", MonthlyRent: 400_000, AmountRecovered: 200_000, AgencyCommission: 20_000},
				},
				TotalRecovered:  200_000,
				TotalCommission: 20_000,
			},
			{
				PropertyID: prop2ID,
				Name:       "Villa B",
				Tenants: []aggregator.TenantSnapshot{
					{Number: 1, Name: "Renter B", MonthlyRent: 400_000, AmountRecovered: 800_000, AgencyCommission: 80_000},
				},
				TotalRecovered:  800_000,
				TotalCommission: 80_000,
			},
		},
		Totals: aggregator.SnapshotTotals{
			TotalRecovered:  1_000_000,
			TotalCommission: 100_000,
		},
	}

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

	stmt := resp.Statement

	// Core invariant: GrossRentalIncome == sum(snapshot.Tenants[].AmountRecovered)
	var sumRecovered int64
	for _, prop := range snap.Properties {
		for _, tenant := range prop.Tenants {
			sumRecovered += tenant.AmountRecovered
		}
	}

	assert.Equal(t, sumRecovered, stmt.GrossRentalIncome.Amount,
		"INVARIANT: persisted GrossRentalIncome must equal sum of snapshot tenant AmountRecovered values")

	// Also verify commission and net
	assert.Equal(t, int64(100_000), stmt.AgencyCommission.Amount,
		"AgencyCommission must be 10%% of 1 000 000 = 100 000")
	assert.Equal(t, int64(900_000), stmt.NetAmount.Amount,
		"NetAmount must be 1 000 000 − 100 000 = 900 000")
}
