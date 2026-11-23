//go:build integration

package repositories

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	taxDomain "maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"
	sharedb "maagi/internal/shared/infrastructure/database"
	sit "maagi/internal/shared/integration_tests"
)

// GORM-exit: validates the sqlc/pgx TaxReportsReader + TaxStatementReader against real Postgres
// with RLS. Seeds an account + declaration + installments and exercises the JOIN-heavy
// aggregation methods (the scan-error-prone ones): YearlyTotals, FindOverdueInstallments,
// AggregateOwnerStatus, OwnerStatementDeclarations, OwnerPropertyRows, QuarterlyBreakdown,
// InstallmentsByAccountYear, PaidSumByAccountYear.
func TestTaxReaders_Integration(t *testing.T) {
	tb, err := sit.NewTestbed(context.Background())
	require.NoError(t, err, "start testbed")
	defer tb.Close()

	clone := tb.CloneMigrated(t)
	pool, err := pgxpool.New(context.Background(), clone.DSN)
	require.NoError(t, err, "pgx pool from clone DSN")
	defer pool.Close()

	tenantID := sharedDomain.NewID()
	taxAccountID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	const ownerCode = "OWN-1"
	const year = 2026

	// Seed the parent property_tax_account with an owner_code (the readers filter on it).
	_, err = pool.Exec(context.Background(), `
		INSERT INTO tax.property_tax_accounts (id, tenant_id, owner_id, owner_code)
		VALUES ($1::uuid, $2::uuid, $3::uuid, $4)`,
		taxAccountID.String(), tenantID.String(), ownerID.String(), ownerCode)
	require.NoError(t, err, "seed property_tax_account")

	ctx := sharedb.ContextWithUserRole(
		sharedb.ContextWithTenant(context.Background(), tenantID.String()), "agency_admin")
	now := time.Now().UTC().Truncate(time.Second)

	// A declaration for the account+year, assessed 1,000,000.
	decl := &taxDomain.TaxDeclaration{
		TaxAccountID:      taxAccountID,
		DeclarationNumber: "DECL-R1",
		TaxYear:           year,
		DeclarationType:   taxDomain.DeclarationTypeAnnual,
		Status:            taxDomain.DeclarationStatusSubmitted,
		PeriodStart:       time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC),
		PeriodEnd:         time.Date(year, 12, 31, 0, 0, 0, 0, time.UTC),
		FilingDate:        now,
		FilingDeadline:    time.Date(year, 4, 30, 0, 0, 0, 0, time.UTC),
		AssessedAmount:    sharedDomain.Money{Amount: 1000000, Currency: "XOF"},
		PropertyCode:      "PROP-R1",
	}
	decl.ID = sharedDomain.NewID()
	decl.TenantID = tenantID
	decl.CreatedBy = userID
	decl.UpdatedBy = userID
	decl.CreatedAt, decl.UpdatedAt = now, now
	require.NoError(t, NewSqlcTaxDeclarationRepository(pool).Save(ctx, decl))

	// Two installments: one paid, one overdue (past due, unpaid).
	mkInst := func(num int, due time.Time, paid int64, status taxDomain.InstallmentStatus) {
		i := &taxDomain.TaxInstallment{
			TaxAccountID:      taxAccountID,
			InstallmentNumber: num,
			TaxYear:           year,
			DueDate:           due,
			Amount:            sharedDomain.Money{Amount: 500000, Currency: "XOF"},
			PaidAmount:        sharedDomain.Money{Amount: paid, Currency: "XOF"},
			PenaltyAmount:     sharedDomain.Money{Amount: 0, Currency: "XOF"},
			Status:            status,
		}
		i.ID = sharedDomain.NewID()
		i.TenantID = tenantID
		i.CreatedBy = userID
		i.UpdatedBy = userID
		i.CreatedAt, i.UpdatedAt = now, now
		require.NoError(t, NewSqlcTaxInstallmentRepository(pool).Save(ctx, i))
	}
	mkInst(1, now.AddDate(0, 0, -10), 500000, taxDomain.InstallmentStatusPaid)    // paid
	mkInst(2, now.AddDate(0, 0, -5), 0, taxDomain.InstallmentStatusOverdue)       // overdue, unpaid

	reports := NewTaxReportsReader(pool)
	statement := NewTaxStatementReader(pool)

	// --- reports reader ---
	decls, err := reports.DeclarationsByTenantYear(ctx, tenantID, year)
	require.NoError(t, err)
	assert.Len(t, decls, 1)

	oc, err := reports.OwnerCodeByTaxAccountID(ctx, taxAccountID)
	require.NoError(t, err)
	require.NotNil(t, oc)
	assert.Equal(t, ownerCode, *oc)

	insts, err := reports.InstallmentsByAccountYear(ctx, taxAccountID, year)
	require.NoError(t, err)
	assert.Len(t, insts, 2)

	overdue, err := reports.FindOverdueInstallments(ctx, tenantID, year, now)
	require.NoError(t, err)
	require.Len(t, overdue, 1, "only the unpaid past-due installment")
	assert.Equal(t, int64(500000), overdue[0].Amount.Amount)
	assert.Equal(t, int64(0), overdue[0].PaidAmount.Amount)
	require.NotNil(t, overdue[0].OwnerCode)
	assert.Equal(t, ownerCode, *overdue[0].OwnerCode)
	assert.Equal(t, decl.ID, overdue[0].DeclarationID)

	agg, err := reports.AggregateOwnerStatus(ctx, tenantID, year, 10, 0)
	require.NoError(t, err)
	require.Len(t, agg, 1)
	assert.Equal(t, int64(1000000), agg[0].TotalAssessed)
	assert.Equal(t, int64(500000), agg[0].TotalPaid)

	dOwners, err := reports.CountDistinctOwners(ctx, tenantID, year)
	require.NoError(t, err)
	assert.Equal(t, int64(1), dOwners)

	ocOverdue, err := reports.CountOverdueInstallmentsByOwner(ctx, ownerID, year, now)
	require.NoError(t, err)
	assert.Equal(t, int64(1), ocOverdue)

	propRows, err := reports.OwnerPropertyRows(ctx, tenantID, ownerCode, year)
	require.NoError(t, err)
	require.Len(t, propRows, 1)
	assert.Equal(t, int64(1000000), propRows[0].Assessed)
	assert.Equal(t, int64(500000), propRows[0].Paid)

	// --- statement reader ---
	stDecls, err := statement.OwnerStatementDeclarations(ctx, tenantID, ownerCode, year)
	require.NoError(t, err)
	require.Len(t, stDecls, 1)
	assert.Equal(t, int64(1000000), stDecls[0].AssessedAmount)
	assert.Equal(t, "PROP-R1", stDecls[0].PropertyCode)

	assert.Equal(t, int64(500000), statement.PaidSumByAccountYear(ctx, taxAccountID, year))
	assert.Len(t, statement.InstallmentsByAccountYear(ctx, taxAccountID, year), 2)

	totals := statement.YearlyTotals(ctx, tenantID, year)
	assert.Equal(t, int64(1000000), totals.TotalAssessed)
	assert.Equal(t, int64(500000), totals.TotalCollected)
	assert.Equal(t, int64(1), totals.DeclarationCount)

	quarters := statement.QuarterlyBreakdown(ctx, tenantID, year)
	assert.Len(t, quarters, 2, "two installment numbers")
}
