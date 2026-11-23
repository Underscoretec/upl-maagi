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

// GORM-exit: validates the sqlc/pgx tax installment repository against real Postgres with RLS
// (tax.tax_installments is FORCE RLS). Exercises CRUD, the jsonb Money round-trip
// (amount/paid_amount/penalty_amount), the date→timestamptz conversion, the payment_status
// filter (the GORM path queried a non-existent `status` column), batch save/update, and the
// cross-tenant FindPendingDueWithin sweeper routed through the SECURITY DEFINER function.
func TestSqlcTaxInstallmentRepository_Integration(t *testing.T) {
	tb, err := sit.NewTestbed(context.Background())
	require.NoError(t, err, "start testbed")
	defer tb.Close()

	clone := tb.CloneMigrated(t)
	pool, err := pgxpool.New(context.Background(), clone.DSN)
	require.NoError(t, err, "pgx pool from clone DSN")
	defer pool.Close()

	tenantID := sharedDomain.NewID()
	taxAccountID := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	seedPropertyTaxAccount(t, pool, taxAccountID, tenantID)

	repo := NewSqlcTaxInstallmentRepository(pool)
	ctx := sharedb.ContextWithUserRole(
		sharedb.ContextWithTenant(context.Background(), tenantID.String()), "agency_admin")

	now := time.Now().UTC().Truncate(time.Second)
	ref := "INSTREF-1"
	newInstallment := func(num int, due time.Time, status taxDomain.InstallmentStatus) *taxDomain.TaxInstallment {
		i := &taxDomain.TaxInstallment{
			TaxAccountID:      taxAccountID,
			InstallmentNumber: num,
			TaxYear:           2026,
			DueDate:           due,
			Amount:            sharedDomain.Money{Amount: 1000000, Currency: "XOF"},
			PaidAmount:        sharedDomain.Money{Amount: 0, Currency: "XOF"},
			PenaltyAmount:     sharedDomain.Money{Amount: 2500, Currency: "XOF"},
			Status:            status,
			PaymentReference:  &ref,
			Notes:             "integration test installment",
		}
		i.ID = sharedDomain.NewID()
		i.TenantID = tenantID
		i.CreatedBy = userID
		i.UpdatedBy = userID
		i.CreatedAt = now
		i.UpdatedAt = now
		return i
	}

	inst := newInstallment(1, now.AddDate(0, 0, 5), taxDomain.InstallmentStatusPending)
	require.NoError(t, repo.Save(ctx, inst))

	// FindByID round-trips jsonb Money + timestamptz + payment_status.
	got, err := repo.FindByID(ctx, inst.ID)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, int64(1000000), got.Amount.Amount)
	assert.Equal(t, "XOF", got.Amount.Currency)
	assert.Equal(t, int64(2500), got.PenaltyAmount.Amount)
	assert.Equal(t, taxDomain.InstallmentStatusPending, got.Status)
	assert.Equal(t, taxAccountID, got.TaxAccountID)
	assert.Equal(t, 1, got.InstallmentNumber)
	assert.True(t, inst.DueDate.Equal(got.DueDate), "due_date timestamptz round-trip")
	require.NotNil(t, got.PaymentReference)
	assert.Equal(t, "INSTREF-1", *got.PaymentReference)

	// Business queries.
	byAccount, err := repo.FindByTaxAccountID(ctx, taxAccountID)
	require.NoError(t, err)
	require.Len(t, byAccount, 1)

	byYear, err := repo.FindByTaxYear(ctx, tenantID, 2026)
	require.NoError(t, err)
	assert.Len(t, byYear, 1)

	// payment_status filter (GORM queried a non-existent `status` column).
	byStatus, err := repo.FindByStatus(ctx, tenantID, taxDomain.InstallmentStatusPending)
	require.NoError(t, err)
	assert.Len(t, byStatus, 1)

	dueSoon, err := repo.FindDueSoon(ctx, tenantID, 30)
	require.NoError(t, err)
	assert.Len(t, dueSoon, 1)

	// Cross-tenant sweeper via the SECURITY DEFINER function.
	pending, err := repo.FindPendingDueWithin(ctx, 30)
	require.NoError(t, err)
	found := false
	for _, p := range pending {
		if p.ID == inst.ID {
			found = true
			assert.Equal(t, int64(1000000), p.Amount.Amount, "sweeper round-trips jsonb Money")
		}
	}
	assert.True(t, found, "FindPendingDueWithin should return the pending installment")

	// Update changes the paid amount + status.
	got.PaidAmount = sharedDomain.Money{Amount: 400000, Currency: "XOF"}
	got.Status = taxDomain.InstallmentStatusPartial
	require.NoError(t, repo.Update(ctx, got))
	reloaded, err := repo.FindByID(ctx, inst.ID)
	require.NoError(t, err)
	assert.Equal(t, int64(400000), reloaded.PaidAmount.Amount)
	assert.Equal(t, taxDomain.InstallmentStatusPartial, reloaded.Status)

	// SaveBatch adds two more.
	batch := []*taxDomain.TaxInstallment{
		newInstallment(2, now.AddDate(0, 0, 40), taxDomain.InstallmentStatusPending),
		newInstallment(3, now.AddDate(0, 0, 70), taxDomain.InstallmentStatusPending),
	}
	require.NoError(t, repo.SaveBatch(ctx, batch))
	all, err := repo.FindByTaxAccountID(ctx, taxAccountID)
	require.NoError(t, err)
	assert.Len(t, all, 3)

	// UpdateBatch flips both batch rows to overdue.
	for _, b := range batch {
		b.Status = taxDomain.InstallmentStatusOverdue
	}
	require.NoError(t, repo.UpdateBatch(ctx, batch))

	// An overdue installment (pending, due in the past) surfaces in FindOverdue.
	overdueInst := newInstallment(4, now.AddDate(0, 0, -10), taxDomain.InstallmentStatusPending)
	require.NoError(t, repo.Save(ctx, overdueInst))
	overdue, err := repo.FindOverdue(ctx, tenantID)
	require.NoError(t, err)
	assert.GreaterOrEqual(t, len(overdue), 3, "2 batch (overdue) + 1 pending-past-due")

	// Delete; second delete is not-found.
	require.NoError(t, repo.Delete(ctx, inst.ID))
	_, err = repo.FindByID(ctx, inst.ID)
	require.Error(t, err)
	assert.Error(t, repo.Delete(ctx, inst.ID))
}
