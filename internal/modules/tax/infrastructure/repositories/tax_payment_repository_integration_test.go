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

// GORM-exit: validates the sqlc/pgx tax payment repository against real Postgres with RLS
// (tax.tax_payments is FORCE RLS). Exercises the full CRUD + the split-column Money
// round-trip (amount/penalty/interest) + the summary aggregation — the inline equivalent
// of the GORM AfterFind/BeforeCreate hooks.
func TestSqlcTaxPaymentRepository_Integration(t *testing.T) {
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

	repo := NewSqlcTaxPaymentRepository(pool)
	ctx := sharedb.ContextWithUserRole(
		sharedb.ContextWithTenant(context.Background(), tenantID.String()), "agency_admin")

	payment := &taxDomain.TaxPayment{
		TaxAccountID:   taxAccountID,
		PropertyID:     sharedDomain.NewID(),
		TenantID:       tenantID,
		PaymentNumber:  "TAXPAY-0001",
		TaxYear:        2026,
		Amount:         sharedDomain.Money{Amount: 5000000, Currency: "XOF"},
		PaymentDate:    time.Date(2026, 3, 15, 0, 0, 0, 0, time.UTC),
		PaymentMethod:  "bank_transfer",
		PaymentType:    "regular",
		PaidBy:         "owner",
		PaymentStatus:  taxDomain.PaymentStatusCompleted,
		PenaltyAmount:  sharedDomain.Money{Amount: 12000, Currency: "XOF"},
		InterestAmount: sharedDomain.Money{Amount: 0, Currency: "XOF"},
		IsLate:         true,
		DaysLate:       5,
		ProcessedBy:    &userID,
		Notes:          "integration test payment",
	}
	payment.ID = sharedDomain.NewID()
	payment.CreatedAt = time.Now().UTC()
	payment.UpdatedAt = payment.CreatedAt

	require.NoError(t, repo.Save(ctx, payment))

	// FindByID round-trips the split-column Money + fields.
	got, err := repo.FindByID(ctx, payment.ID)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, "TAXPAY-0001", got.PaymentNumber)
	assert.Equal(t, int64(5000000), got.Amount.Amount)
	assert.Equal(t, "XOF", got.Amount.Currency)
	assert.Equal(t, int64(12000), got.PenaltyAmount.Amount)
	assert.Equal(t, "XOF", got.PenaltyAmount.Currency)
	assert.Equal(t, taxDomain.PaymentStatusCompleted, got.PaymentStatus)
	assert.True(t, got.IsLate)
	assert.Equal(t, 5, got.DaysLate)
	assert.Equal(t, taxAccountID, got.TaxAccountID)
	assert.Equal(t, 2026, got.TaxYear)
	require.NotNil(t, got.ProcessedBy, "created_by → ProcessedBy")
	assert.Equal(t, userID, *got.ProcessedBy)
	assert.Equal(t, 2026, got.PaymentDate.Year())
	assert.Equal(t, time.March, got.PaymentDate.Month())

	// Business queries.
	byAccount, err := repo.FindByTaxAccountID(ctx, taxAccountID)
	require.NoError(t, err)
	require.Len(t, byAccount, 1)

	byYear, err := repo.FindByTaxYear(ctx, tenantID, 2026)
	require.NoError(t, err)
	assert.Len(t, byYear, 1)

	byStatus, err := repo.FindByStatus(ctx, tenantID, taxDomain.PaymentStatusCompleted)
	require.NoError(t, err)
	assert.Len(t, byStatus, 1)

	late, err := repo.FindLatePayments(ctx, tenantID)
	require.NoError(t, err)
	assert.Len(t, late, 1)

	// Aggregation summary.
	summary, err := repo.GetPaymentSummary(ctx, tenantID, 2026)
	require.NoError(t, err)
	assert.Equal(t, int64(1), summary.TotalPayments)
	assert.Equal(t, int64(5000000), summary.TotalAmount.Amount)
	assert.Equal(t, int64(12000), summary.PenaltyAmount.Amount)
	assert.Equal(t, int64(1), summary.LatePayments)

	// Update changes the amount.
	got.Amount = sharedDomain.Money{Amount: 6000000, Currency: "XOF"}
	require.NoError(t, repo.Update(ctx, got))
	reloaded, err := repo.FindByID(ctx, payment.ID)
	require.NoError(t, err)
	assert.Equal(t, int64(6000000), reloaded.Amount.Amount)

	// Delete; second delete is not-found.
	require.NoError(t, repo.Delete(ctx, payment.ID))
	_, err = repo.FindByID(ctx, payment.ID)
	require.Error(t, err)
	assert.Error(t, repo.Delete(ctx, payment.ID))
}

// seedPropertyTaxAccount inserts the minimal property_tax_accounts row that satisfies the
// tax_payments.tax_account_id FK, via a direct superuser pool.Exec (bypasses RLS).
func seedPropertyTaxAccount(t *testing.T, pool *pgxpool.Pool, id, tenantID sharedDomain.ID) {
	t.Helper()
	_, err := pool.Exec(context.Background(), `
		INSERT INTO tax.property_tax_accounts (id, tenant_id, owner_id)
		VALUES ($1::uuid, $2::uuid, $3::uuid)
		ON CONFLICT (id) DO NOTHING`,
		id.String(), tenantID.String(), sharedDomain.NewID().String())
	require.NoError(t, err, "seed tax.property_tax_accounts")
}
