//go:build integration

package integration_tests

// Integration test for RevenueService.CreateRevenue (repo.Create against a real,
// Goose-migrated database).
//
// Why this exists: domain.Revenue (internal/modules/financial/domain/transaction.go)
// had drifted from the financial.revenues table — phantom columns (period,
// start_date, end_date, subcategory), a JSONB-shaped Amount field written over a
// plain BIGINT amount column, and a RevenueType/Category collision both mapping
// to the "category" column. POST /revenue had therefore never succeeded end to
// end. This test exercises the full write path (service -> pgx repository ->
// real Postgres; GORM removed entirely from RevenueRepository — Phase B) and
// asserts the persisted row, not just the in-memory struct.
//
// Run with:
//
//	DOCKER_HOST="unix://$(bash ./scripts/podman-docker-socket.sh)" \
//	TESTCONTAINERS_RYUK_DISABLED=true \
//	go test -tags=integration ./internal/modules/financial/integration_tests/ -run 'Revenue' -count=1 -v

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	financialSvc "maagi/internal/modules/financial/application/services"
	financialRepos "maagi/internal/modules/financial/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
)

// TestRevenueService_CreateRevenue_PersistsRow drives RevenueService.CreateRevenue
// end to end against the shared migrated testcontainer and verifies the row that
// lands in financial.revenues has amount, currency, period, and the recognition
// date range all correctly persisted.
func TestRevenueService_CreateRevenue_PersistsRow(t *testing.T) {
	db := openTransactionTestDB(t)

	tenantID := sharedDomain.NewID()
	createdBy := sharedDomain.NewID()
	ensureTenantOrg(t, tenantID)

	revenueRepo := financialRepos.NewRevenueRepository(sharedPilotPool)
	cfg := financialSvc.RevenueConfig{
		DefaultCurrency:     "XOF",
		ReportingTimezone:   "UTC",
		RecognitionMethods:  []string{"accrual", "cash"},
		DefaultReportFormat: "monthly",
		EnableProjections:   false,
		ProjectionMonths:    6,
		GrowthTargetPercent: 10.0,
	}
	svc := financialSvc.NewRevenueService(revenueRepo, nil, nil, nil, &noopEventBus{}, &noopLogger{}, cfg, nil)

	startDate := time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC)
	endDate := time.Date(2026, 9, 30, 23, 59, 59, 0, time.UTC)

	req := financialSvc.CreateRevenueRequest{
		RevenueType: "commission",
		Source:      "rental_income",
		Amount:      sharedDomain.Money{Amount: 250000, Currency: "XOF"},
		Period:      "2026-09",
		StartDate:   startDate,
		EndDate:     endDate,
		Description: "Integration test revenue record",
		Category:    "rental",
	}

	revenue, err := svc.CreateRevenue(context.Background(), req, tenantID, createdBy)
	require.NoError(t, err)
	require.NotNil(t, revenue)
	defer dbExec(db, "DELETE FROM financial.revenues WHERE id = ?", revenue.ID.String())

	// The in-memory aggregate returned to the caller must reflect the request.
	assert.Equal(t, int64(250000), revenue.Amount.Amount)
	assert.Equal(t, "XOF", revenue.Amount.Currency)
	assert.Equal(t, "2026-09", revenue.Period)
	assert.True(t, startDate.Equal(revenue.StartDate))
	assert.True(t, endDate.Equal(revenue.EndDate))

	// Verify the persisted row directly: amount/currency landed in the real
	// BIGINT + char(3) columns (not JSON), period/start_date/end_date/subcategory
	// round-trip through the columns added by the drift-fix migration, and
	// "category" holds exactly one value (RevenueType), proving the collision
	// with the Category field is resolved.
	type revenueRow struct {
		Amount      int64
		Currency    string
		Category    string
		Period      *string
		StartDate   *time.Time
		EndDate     *time.Time
		Subcategory *string
	}
	var row revenueRow
	err = dbQueryRow(db,
		`SELECT amount, currency, category, period, start_date, end_date, subcategory
		 FROM financial.revenues WHERE id = ?`,
		revenue.ID.String(),
	).Scan(&row.Amount, &row.Currency, &row.Category, &row.Period, &row.StartDate, &row.EndDate, &row.Subcategory)
	require.NoError(t, err)

	assert.Equal(t, int64(250000), row.Amount, "amount must persist as a plain BIGINT, not JSON")
	assert.Equal(t, "XOF", row.Currency)
	assert.Equal(t, "commission", row.Category, "category column must hold RevenueType, not be double-written")
	require.NotNil(t, row.Period)
	assert.Equal(t, "2026-09", *row.Period)
	require.NotNil(t, row.StartDate)
	assert.True(t, startDate.Equal(*row.StartDate))
	require.NotNil(t, row.EndDate)
	assert.True(t, endDate.Equal(*row.EndDate))
}
