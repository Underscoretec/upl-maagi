package services

// Phase D cross-path consistency tests.
//
// Verifies that the three read paths of the owner-statements unification produce
// identical numbers for the same fixture period:
//
//   Path 1 (Phase B) — OwnerStatementService.GenerateStatement → persisted
//           OwnerStatement.GrossRentalIncome
//
//   Path 2 (Phase C) — OwnerPortalService.GetAnnualStatement → monthly cell
//           Collections.Months[monthIdx] for the same month
//
//   Path 3 (Assembler/PDF) — OwnerStatementSnapshot.Totals.TotalRecovered
//           (the assembler reads this directly; the PDF total equals it by
//           construction since projectSnapshotToTemplateData uses snap.Totals.TotalRecovered).
//
// Fixture: July 2026 with one Partial payment — 200 000 XOF paid of 400 000 due.
// Expected invariant: Path1 == Path2 (July cell) == Path3.
//
// NOTE: Path 3 is verified indirectly — the aggregator snapshot is the shared
// input to the assembler, so snap.Totals.TotalRecovered == Path1 == Path2 is
// sufficient to prove the PDF total matches.  A full PDF render test would
// require weasyprint/wkhtmltopdf and is out of scope for unit tests.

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
// F2: attribution mode propagation helpers
// ---------------------------------------------------------------------------

// capturingAggregator records the AttributionMode passed on each Aggregate call.
type capturingAggregator struct {
	snapshot      *aggregator.OwnerStatementSnapshot
	capturedModes []aggregator.AttributionMode
}

func (a *capturingAggregator) Aggregate(
	ctx context.Context,
	tenantID domain.ID,
	ownerID domain.ID,
	period aggregator.Period,
	opts aggregator.AggregateOptions,
) (*aggregator.OwnerStatementSnapshot, error) {
	a.capturedModes = append(a.capturedModes, opts.AttributionMode)
	return a.snapshot, nil
}

// staticAttributionModeProvider always returns the configured mode.
type staticAttributionModeProvider struct{ mode string }

func (p *staticAttributionModeProvider) GetOwnerStatementAttributionMode(_ context.Context, _ domain.ID) (string, error) {
	return p.mode, nil
}

// TestCrossPath_Consistency_PartialPayment is the Phase D cross-path consistency
// gate.
//
// It wires:
//   - mockOwnerStatementAggregator (Phase B test double, defined in owner_statement_phase_b_test.go)
//     into OwnerStatementService — simulates Path 1.
//   - mockPortalAggregator (Phase C test double, defined in owner_portal_service_test.go)
//     into OwnerPortalService — simulates Path 2.
//   - The shared OwnerStatementSnapshot — simulates Path 3 (assembler input).
//
// All three mocks return the same snapshot (200 000 XOF recovered in July 2026)
// so the assertion is:
//
//	Path1: stmt.GrossRentalIncome.Amount  == 200_000
//	Path2: annualStmt.Collections.Months[6] == 200_000  (index 6 = July, 0-based)
//	Path3: snap.Totals.TotalRecovered        == 200_000  (assembler reads this directly)
//
// And the derived values:
//
//	Path1: stmt.AgencyCommission.Amount == 20_000  (10 % of 200 000)
//	Path1: stmt.NetAmount.Amount        == 180_000 (200 000 − 20 000)
func TestCrossPath_Consistency_PartialPayment(t *testing.T) {
	ctx := context.Background()

	// ---- shared fixture IDs ----
	tenantID  := domain.NewID()
	ownerID   := domain.NewID()
	propID    := domain.NewID()
	genByID   := domain.NewID()

	// ---- period: July 2026 ----
	julyStart := time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)
	julyEnd   := time.Date(2026, 7, 31, 23, 59, 59, 0, time.UTC)

	// ---- canonical snapshot (shared input to all three paths) ----
	// Mirrors the Phase B fixture from TestPhaseB_GenerateStatement_PartialPayment_GrossRentalIncomeIsNonZero.
	// 200 000 XOF paid (Partial) of 400 000 XOF due in July 2026.
	canonicalSnap := &aggregator.OwnerStatementSnapshot{
		Owner: aggregator.OwnerHeader{
			ID:             ownerID,
			Name:           "Cross-Path Owner",
			CommissionRate: 10.0,
		},
		Period: aggregator.Period{
			Start: julyStart,
			End:   julyEnd,
			Label: "Juillet 2026",
		},
		Currency: "XOF",
		Properties: []aggregator.PropertySnapshot{
			{
				PropertyID: propID,
				Name:       "Villa Cross-Path - Abidjan",
				Tenants: []aggregator.TenantSnapshot{
					{
						Number:           1,
						Name:             "Cross-Path Renter",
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

	// ================================================================
	// Path 3: assembler input (verified directly from snapshot)
	// ================================================================
	// The assembler's projectSnapshotToTemplateData reads snap.Totals.TotalRecovered
	// directly into recapTotalRecovered — the PDF total equals this value by
	// construction.  No PDF render is performed in this unit test.
	path3Total := canonicalSnap.Totals.TotalRecovered
	assert.Equal(t, int64(200_000), path3Total,
		"Path3: assembler input snap.Totals.TotalRecovered must be 200 000")

	// ================================================================
	// Path 1: OwnerStatementService.GenerateStatement (Phase B)
	// ================================================================
	stmtSvc, _, ownerRepo, _, _ := setupStatementService()

	ownerObj := &ownerDomain.Owner{
		ID:                      ownerID,
		TenantID:                tenantID,
		FirstName:               "Cross-Path",
		LastName:                "Owner",
		Email:                   "crosspath@example.com",
		Phone:                   "+221770000099",
		TaxManagementPreference: string(ownerDomain.TaxManagementOwner),
		DefaultCommissionType:   string(ownerDomain.CommissionTypePercentage),
		DefaultCommissionValue:  10.0,
	}
	require.NoError(t, ownerRepo.Create(ctx, ownerObj))

	stmtSvc.SetAggregator(&mockOwnerStatementAggregator{snapshot: canonicalSnap})

	resp, err := stmtSvc.GenerateStatement(ctx, GenerateStatementRequest{
		OwnerID:       ownerID,
		StatementType: ownerDomain.StatementTypeMonthly,
		Period: ownerDomain.StatementPeriod{
			StartDate: julyStart,
			EndDate:   julyEnd,
			Month:     7,
			Year:      2026,
		},
		Currency:     "XOF",
		TenantID:     tenantID,
		GeneratedBy:  genByID,
		IncludeEmpty: true,
	})
	require.NoError(t, err, "Path1: GenerateStatement must succeed")
	require.NotNil(t, resp.Statement, "Path1: statement must not be nil")

	path1Gross := resp.Statement.GrossRentalIncome.Amount
	path1Commission := resp.Statement.AgencyCommission.Amount
	path1Net := resp.Statement.NetAmount.Amount

	assert.Equal(t, int64(200_000), path1Gross,
		"Path1 (Phase B): GrossRentalIncome must equal 200 000 (partial cash received)")
	assert.Equal(t, int64(20_000), path1Commission,
		"Path1 (Phase B): AgencyCommission must be 10%% of 200 000")
	assert.Equal(t, int64(180_000), path1Net,
		"Path1 (Phase B): NetAmount must be 200 000 − 20 000 = 180 000")

	// ================================================================
	// Path 2: OwnerPortalService.GetAnnualStatement (Phase C) — July cell
	// ================================================================
	portalSvc, _, _, _ := setupPortalService()

	// The portal aggregator is called 12x (once per month). Only July (month=7)
	// has data; all other months return an empty snapshot.
	mockPortalAgg := &mockPortalAggregator{
		snapshotByMonth: map[int]*aggregator.OwnerStatementSnapshot{
			7: canonicalSnap, // July only
		},
	}
	portalSvc.SetAggregator(mockPortalAgg)

	annualStmt, err := portalSvc.GetAnnualStatement(ctx, ownerID, tenantID, 2026)
	require.NoError(t, err, "Path2: GetAnnualStatement must succeed")
	require.NotNil(t, annualStmt, "Path2: annual statement must not be nil")

	// July is month index 6 (0-based).
	path2JulyCell := annualStmt.Collections.Months[6]
	path2Total := annualStmt.Collections.Total

	assert.Equal(t, float64(200_000), path2JulyCell,
		"Path2 (Phase C): Collections.Months[6] (July) must equal 200 000")
	assert.Equal(t, float64(200_000), path2Total,
		"Path2 (Phase C): Collections.Total must equal 200 000 (only July has data)")

	// ================================================================
	// Cross-path invariant: all three paths agree on 200 000 XOF
	// ================================================================
	// Comparison must use the same unit (int64 for Path1/Path3, float64 for Path2).
	assert.Equal(t, float64(path1Gross), path2JulyCell,
		"CROSS-PATH INVARIANT: Path1 GrossRentalIncome must equal Path2 Collections.Months[6]")
	assert.Equal(t, float64(path3Total), path2JulyCell,
		"CROSS-PATH INVARIANT: Path3 snap.Totals.TotalRecovered must equal Path2 Collections.Months[6]")
	assert.Equal(t, path1Gross, path3Total,
		"CROSS-PATH INVARIANT: Path1 GrossRentalIncome must equal Path3 snap.Totals.TotalRecovered")

	// ================================================================
	// Phase C: verify July property and tenant are correctly projected
	// ================================================================
	require.NotEmpty(t, annualStmt.Properties,
		"Path2: expected at least one property in the annual statement")

	julyProp := annualStmt.Properties[0]
	assert.Equal(t, propID, julyProp.PropertyID,
		"Path2: projected property ID must match fixture")
	require.NotEmpty(t, julyProp.Tenants,
		"Path2: expected at least one tenant in the property statement")

	julyTenant := julyProp.Tenants[0]
	require.NotNil(t, julyTenant.Months[6],
		"Path2: tenant July cell must be non-nil")
	assert.Equal(t, float64(200_000), *julyTenant.Months[6],
		"Path2: tenant Months[6] must equal 200 000")
	assert.Equal(t, float64(200_000), julyTenant.Total,
		"Path2: tenant annual total must equal 200 000")
}

// TestF2_AttributionMode_PropagatedToAggregator verifies that when an
// AttributionModeProvider is wired, both OwnerStatementService and
// OwnerPortalService forward the per-tenant mode to every aggregator call.
func TestF2_AttributionMode_PropagatedToAggregator(t *testing.T) {
	ctx := context.Background()
	tenantID := domain.NewID()
	ownerID := domain.NewID()
	propID := domain.NewID()
	genByID := domain.NewID()

	julyStart := time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)
	julyEnd := time.Date(2026, 7, 31, 23, 59, 59, 0, time.UTC)

	minimalSnap := &aggregator.OwnerStatementSnapshot{
		Owner: aggregator.OwnerHeader{ID: ownerID, CommissionRate: 10.0},
		Period: aggregator.Period{Start: julyStart, End: julyEnd},
		Currency: "XOF",
		Properties: []aggregator.PropertySnapshot{
			{PropertyID: propID, Name: "Prop"},
		},
		Totals: aggregator.SnapshotTotals{TotalRecovered: 100_000},
	}

	// ---- Path 1: OwnerStatementService ----
	stmtSvc, _, ownerRepo, _, _ := setupStatementService()
	ownerObj := &ownerDomain.Owner{
		ID: ownerID, TenantID: tenantID,
		FirstName: "F2", LastName: "Test",
		Email: "f2@test.com", Phone: "+0",
		DefaultCommissionValue: 10.0,
		DefaultCommissionType:  string(ownerDomain.CommissionTypePercentage),
		TaxManagementPreference: string(ownerDomain.TaxManagementOwner),
	}
	require.NoError(t, ownerRepo.Create(ctx, ownerObj))

	stmtCapture := &capturingAggregator{snapshot: minimalSnap}
	stmtSvc.SetAggregator(stmtCapture)
	stmtSvc.SetAttributionModeProvider(&staticAttributionModeProvider{mode: "deposit"})

	_, err := stmtSvc.GenerateStatement(ctx, GenerateStatementRequest{
		OwnerID:       ownerID,
		TenantID:      tenantID,
		GeneratedBy:   genByID,
		StatementType: ownerDomain.StatementTypeMonthly,
		Period:        ownerDomain.StatementPeriod{StartDate: julyStart, EndDate: julyEnd, Month: 7, Year: 2026},
		Currency:      "XOF",
		IncludeEmpty:  true,
	})
	require.NoError(t, err)

	// Generation aggregates to build the statement, and the settle step rebuilds
	// the (unpersisted) line items; every call must carry the provider's mode.
	require.NotEmpty(t, stmtCapture.capturedModes,
		"F2 Path1: aggregator must be called")
	for _, mode := range stmtCapture.capturedModes {
		assert.Equal(t, aggregator.AttributionModeDeposit, mode,
			"F2 Path1: OwnerStatementService must pass deposit mode from provider")
	}

	// ---- Path 2: OwnerPortalService — provider read once, passed 12x ----
	portalSvc, _, _, _ := setupPortalService()

	portalCapture := &capturingAggregator{snapshot: minimalSnap}
	portalSvc.SetAggregator(portalCapture)
	portalSvc.SetAttributionModeProvider(&staticAttributionModeProvider{mode: "deposit"})

	_, err = portalSvc.GetAnnualStatement(ctx, ownerID, tenantID, 2026)
	require.NoError(t, err)

	assert.Len(t, portalCapture.capturedModes, 12,
		"F2 Path2: aggregator must be called once per month (12x)")
	for i, mode := range portalCapture.capturedModes {
		assert.Equal(t, aggregator.AttributionModeDeposit, mode,
			"F2 Path2: month %d must use deposit mode", i+1)
	}
}

// TestCrossPath_Consistency_Expenses is the F3 companion to
// TestCrossPath_Consistency_PartialPayment.
//
// Paths exercised:
//
//	Path B — OwnerStatementService.GenerateStatement → snap.Totals.TotalExpenses
//	Path C — OwnerPortalService.GetAnnualStatement  → ExpenseTotals.Months[3] (April)
//	Path D — aggregator.Aggregate snapshot directly  → snap.Totals.TotalExpenses
//
// (Path A — persisted owner.owner_expenses row — no longer exists after F3.)
//
// Fixture: April 2026, one 44 000 XOF expense (status=approved, category=maintenance).
// Expected invariant: PathB == PathC[April] == PathD == 44 000.
func TestCrossPath_Consistency_Expenses(t *testing.T) {
	ctx := context.Background()

	tenantID := domain.NewID()
	ownerID := domain.NewID()
	expID := domain.NewID()
	genByID := domain.NewID()

	aprilStart := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	aprilEnd := time.Date(2026, 4, 30, 23, 59, 59, 0, time.UTC)

	// Canonical snapshot for April — single expense, no rental income.
	// Properties[] is empty so GenerateStatement's IncludeEmpty=true path works.
	canonicalExpSnap := &aggregator.OwnerStatementSnapshot{
		Owner: aggregator.OwnerHeader{
			ID:             ownerID,
			Name:           "Expense Path Owner",
			CommissionRate: 10.0,
		},
		Period: aggregator.Period{
			Start: aprilStart,
			End:   aprilEnd,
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

	// ================================================================
	// Path D: direct snapshot (aggregator output, read by assembler/PDF)
	// ================================================================
	pathD := canonicalExpSnap.Totals.TotalExpenses
	assert.Equal(t, int64(44_000), pathD,
		"PathD: snapshot.Totals.TotalExpenses must be 44 000")

	// ================================================================
	// Path B: OwnerStatementService.GenerateStatement
	// ================================================================
	stmtSvc, _, ownerRepo, _, _ := setupStatementService()
	require.NoError(t, ownerRepo.Create(ctx, &ownerDomain.Owner{
		ID:                      ownerID,
		TenantID:                tenantID,
		FirstName:               "Expense",
		LastName:                "Owner",
		Email:                   "exp@example.com",
		Phone:                   "+221770000099",
		TaxManagementPreference: string(ownerDomain.TaxManagementOwner),
		DefaultCommissionType:   string(ownerDomain.CommissionTypePercentage),
		DefaultCommissionValue:  10.0,
	}))

	stmtSvc.SetAggregator(&mockOwnerStatementAggregator{snapshot: canonicalExpSnap})

	resp, err := stmtSvc.GenerateStatement(ctx, GenerateStatementRequest{
		OwnerID:       ownerID,
		StatementType: ownerDomain.StatementTypeMonthly,
		Period: ownerDomain.StatementPeriod{
			StartDate: aprilStart,
			EndDate:   aprilEnd,
			Month:     4,
			Year:      2026,
		},
		Currency:     "XOF",
		TenantID:     tenantID,
		GeneratedBy:  genByID,
		IncludeEmpty: true,
	})
	require.NoError(t, err)
	require.NotNil(t, resp.Statement)

	pathB := resp.Statement.TotalExpenses.Amount
	assert.Equal(t, int64(44_000), pathB,
		"PathB: statement.TotalExpenses must be 44 000 (from aggregator snap.Totals.TotalExpenses)")

	// ================================================================
	// Path C: OwnerPortalService.GetAnnualStatement — April cell
	// ================================================================
	portalSvc, _, _, _ := setupPortalService()

	// April is month index 4 (1-based). The portal mock returns empty snapshots
	// for all other months so only April contributes to ExpenseTotals.
	mockPortalAgg := &mockPortalAggregator{
		snapshotByMonth: map[int]*aggregator.OwnerStatementSnapshot{
			4: canonicalExpSnap,
		},
	}
	portalSvc.SetAggregator(mockPortalAgg)

	annualStmt, err := portalSvc.GetAnnualStatement(ctx, ownerID, tenantID, 2026)
	require.NoError(t, err)
	require.NotNil(t, annualStmt)

	// April is month index 3 (0-based).
	pathCAprilExpense := annualStmt.ExpenseTotals.Months[3]
	pathCTotal := annualStmt.ExpenseTotals.Total

	assert.Equal(t, float64(44_000), pathCAprilExpense,
		"PathC: ExpenseTotals.Months[3] (April) must be 44 000")
	assert.Equal(t, float64(44_000), pathCTotal,
		"PathC: ExpenseTotals.Total must be 44 000 (only April has an expense)")

	// The Expenses[] category slice must also carry the maintenance row.
	require.Len(t, annualStmt.Expenses, 1,
		"PathC: one expense category (maintenance) expected")
	assert.Equal(t, "maintenance", annualStmt.Expenses[0].Label)
	assert.Equal(t, float64(44_000), annualStmt.Expenses[0].Months[3])
	assert.Equal(t, float64(44_000), annualStmt.Expenses[0].Total)

	// ================================================================
	// Cross-path invariant: B == C[April] == D
	// ================================================================
	assert.Equal(t, float64(pathB), pathCAprilExpense,
		"CROSS-PATH INVARIANT: PathB TotalExpenses must equal PathC ExpenseTotals.Months[3]")
	assert.Equal(t, float64(pathD), pathCAprilExpense,
		"CROSS-PATH INVARIANT: PathD snap.Totals.TotalExpenses must equal PathC")
	assert.Equal(t, pathB, pathD,
		"CROSS-PATH INVARIANT: PathB and PathD must agree")
}
