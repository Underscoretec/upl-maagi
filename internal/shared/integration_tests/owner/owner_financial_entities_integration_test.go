//go:build integration

package owner

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ownerDomain "maagi/internal/modules/owner/domain"
	repos "maagi/internal/modules/owner/infrastructure/repositories"
	shared "maagi/internal/shared/domain"
)

// Exercises the pgx rental-income + adjustment methods (owner GORM-exit Phase 3).
// A parent statement is created first (StatementID FK); Money columns round-trip
// via domain.Money's Valuer/Scanner; GetXByPeriod joins owner_statements.

func TestFinancialEntities_RentalIncomeAndAdjustment(t *testing.T) {
	f := newFixture(t)
	seedTenant(t, f, f.tenA)
	ownerID := seedOwner(t, f, f.tenA, "Ent", "Owner", "", "ent@test.local", "")
	ctx := ctxFor(f.tenA)
	repo := repos.NewOwnerFinancialRepository(f.pool)

	stmt := newStatement(f, ownerID)
	require.NoError(t, repo.CreateStatementCtx(ctx, stmt))

	// ---- Rental income ----
	income := &ownerDomain.OwnerRentalIncome{
		StatementID:       stmt.ID,
		PropertyID:        shared.NewID(),
		PropertyAddress:   "12 Rue Test, Abidjan",
		PropertyReference: "P-REF-1",
		MonthlyRent:       money(t, 200000),
		RentPeriod:        "2026-01",
		DaysInPeriod:      31,
		RentReceived:      money(t, 200000),
		OutstandingAmount: money(t, 0),
		RenterName:        "Test Renter",
		CommissionType:    ownerDomain.CommissionTypePercentage,
		CommissionRate:    8.5,
		CommissionAmount:  money(t, 17000),
		Notes:             "full month",
	}
	income.ID = shared.NewID()
	income.TenantID = f.tenA
	income.CreatedBy = shared.NewID()
	require.NoError(t, repo.CreateRentalIncome(ctx, income))

	incomes, err := repo.GetRentalIncomes(ctx, f.tenA, stmt.ID)
	require.NoError(t, err)
	require.Len(t, incomes, 1)
	assert.Equal(t, "12 Rue Test, Abidjan", incomes[0].PropertyAddress)
	assert.Equal(t, ownerDomain.CommissionTypePercentage, incomes[0].CommissionType)
	assert.InDelta(t, 8.5, incomes[0].CommissionRate, 0.001)
	assert.Equal(t, int64(200000), incomes[0].MonthlyRent.Amount)
	assert.Equal(t, int64(17000), incomes[0].CommissionAmount.Amount)

	byPeriod, err := repo.GetRentalIncomesByPeriod(ctx, f.tenA, ownerID, ts("2025-12-01T00:00:00Z"), ts("2026-12-31T00:00:00Z"))
	require.NoError(t, err)
	require.Len(t, byPeriod, 1)
	assert.Equal(t, income.ID.String(), byPeriod[0].ID.String())

	// ---- Adjustment ----
	adj := &ownerDomain.OwnerAdjustment{
		StatementID:    stmt.ID,
		AdjustmentType: ownerDomain.AdjustmentTypeCredit,
		Description:    "goodwill credit",
		Amount:         money(t, 5000),
		IsCredit:       true,
		Reason:         "late maintenance",
		Notes:          "approved by manager",
	}
	adj.ID = shared.NewID()
	adj.TenantID = f.tenA
	adj.CreatedBy = shared.NewID()
	require.NoError(t, repo.CreateAdjustment(ctx, adj))

	adjs, err := repo.GetAdjustments(ctx, f.tenA, stmt.ID)
	require.NoError(t, err)
	require.Len(t, adjs, 1)
	assert.Equal(t, ownerDomain.AdjustmentTypeCredit, adjs[0].AdjustmentType)
	assert.True(t, adjs[0].IsCredit)
	assert.Equal(t, int64(5000), adjs[0].Amount.Amount)
	assert.False(t, adjs[0].IsApproved)

	// Approve
	require.NoError(t, repo.ApproveAdjustment(ctx, f.tenA, adj.ID, shared.NewID()))
	afterApprove, err := repo.GetAdjustments(ctx, f.tenA, stmt.ID)
	require.NoError(t, err)
	require.Len(t, afterApprove, 1)
	assert.True(t, afterApprove[0].IsApproved)
	require.NotNil(t, afterApprove[0].ApprovedBy)

	byPeriodAdj, err := repo.GetAdjustmentsByPeriod(ctx, f.tenA, ownerID, ts("2025-12-01T00:00:00Z"), ts("2026-12-31T00:00:00Z"))
	require.NoError(t, err)
	require.Len(t, byPeriodAdj, 1)
}
