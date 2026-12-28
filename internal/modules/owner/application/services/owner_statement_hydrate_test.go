package services

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ownerDomain "maagi/internal/modules/owner/domain"
	"maagi/internal/shared/domain"
)

// seedLinelessStatement stores a statement the way the database holds one after
// F10: totals only, no rental-income or expense lines.
func seedLinelessStatement(t *testing.T, gross, commission int64) (*OwnerStatementService, *f10MockFinancialRepository, *ownerDomain.OwnerStatement) {
	t.Helper()
	ctx := context.Background()
	tenantID, ownerID, propertyID := domain.NewID(), domain.NewID(), domain.NewID()
	start := time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 7, 31, 23, 59, 59, 0, time.UTC)

	svc, repo, _ := setupF10Service()
	stmt := ownerDomain.NewOwnerStatement(ownerID, tenantID, domain.NewID(), "Alice Propriétaire", "alice@example.com",
		ownerDomain.StatementTypeMonthly,
		ownerDomain.StatementPeriod{StartDate: start, EndDate: end, Month: 7, Year: 2026}, "XOF")
	stmt.GrossRentalIncome = domain.Money{Amount: gross, Currency: "XOF"}
	stmt.AgencyCommission = domain.Money{Amount: commission, Currency: "XOF"}
	stmt.NetAmount = domain.Money{Amount: gross - commission, Currency: "XOF"}
	stmt.AmountDue = stmt.NetAmount
	require.NoError(t, repo.CreateStatement(ctx, stmt))

	svc.SetAggregator(&mockOwnerStatementAggregator{snapshot: buildF10Snapshot(ownerID, propertyID, start, end)})
	return svc, repo, stmt
}

// A statement saved with 0 (the bug) is repaired when its lines are rebuilt.
func TestRefreshLedgerTotals_RebuildsLinesAndRepairsZeroTotals(t *testing.T) {
	svc, _, stmt := seedLinelessStatement(t, 0, 0)

	require.NoError(t, svc.refreshLedgerTotals(context.Background(), stmt, stmt.TenantID))

	assert.Len(t, stmt.RentalIncomes, 1)
	assert.Equal(t, int64(300_000), stmt.GrossRentalIncome.Amount)
	assert.Equal(t, int64(30_000), stmt.AgencyCommission.Amount)
	assert.Equal(t, int64(270_000), stmt.NetAmount.Amount)
}

// Finalizing freezes the rent lines into the snapshot, and the totals stay.
func TestFinalizeStatement_SnapshotHoldsRebuiltLines(t *testing.T) {
	svc, _, stmt := seedLinelessStatement(t, 300_000, 30_000)
	ctx := context.Background()
	require.NoError(t, stmt.OpenForReview(stmt.CreatedBy))
	require.NoError(t, svc.financialRepo.UpdateStatement(ctx, stmt))

	done, err := svc.FinalizeStatement(ctx, stmt.ID, stmt.TenantID, stmt.CreatedBy)
	require.NoError(t, err)

	assert.Equal(t, int64(300_000), done.GrossRentalIncome.Amount)
	assert.Equal(t, int64(270_000), done.NetAmount.Amount)
	incomes, _ := done.SnapshotLineItems["rental_incomes"].([]map[string]interface{})
	assert.Len(t, incomes, 1, "the frozen snapshot must contain the rent line")
}
