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

// Property tax redesign P0.4a: an instalment's paid amount is recomputed from its payments, never incremented, so a
// redelivered expense.paid pays it once, and a legacy payment without a link still counts once.
func TestSqlcInstallmentPaymentRepository_Integration(t *testing.T) {
	tb, err := sit.NewTestbed(context.Background())
	require.NoError(t, err, "start testbed")
	defer tb.Close()
	clone := tb.CloneMigrated(t)
	pool, err := pgxpool.New(context.Background(), clone.DSN)
	require.NoError(t, err)
	defer pool.Close()

	tenantID, taxAccountID, userID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	seedPropertyTaxAccount(t, pool, taxAccountID, tenantID)
	ctx := sharedb.ContextWithUserRole(sharedb.ContextWithTenant(context.Background(), tenantID.String()), "agency_admin")
	installments := NewSqlcTaxInstallmentRepository(pool)
	payments := NewSqlcTaxPaymentRepository(pool)
	repo := NewSqlcInstallmentPaymentRepository(pool)

	newInst := func(num int) *taxDomain.TaxInstallment {
		i := &taxDomain.TaxInstallment{
			TaxAccountID: taxAccountID, InstallmentNumber: num, TaxYear: 2026,
			DueDate: time.Date(2026, time.Month(num*3), 15, 0, 0, 0, 0, time.UTC),
			Amount:  sharedDomain.Money{Amount: 1_000_000, Currency: "XOF"}, PaidAmount: sharedDomain.Money{Currency: "XOF"},
			PenaltyAmount: sharedDomain.Money{Currency: "XOF"}, Status: taxDomain.InstallmentStatusDue,
		}
		i.ID, i.TenantID, i.CreatedBy, i.UpdatedBy = sharedDomain.NewID(), tenantID, userID, userID
		i.CreatedAt, i.UpdatedAt = time.Now().UTC(), time.Now().UTC()
		require.NoError(t, installments.Save(ctx, i))
		return i
	}

	first := newInst(1)

	// Legacy payment without a link: counted once by tax account, year and quarter, and once again after linking.
	second := newInst(2)
	quarter := 2
	legacy := &taxDomain.TaxPayment{
		TaxAccountID: taxAccountID, PropertyID: sharedDomain.NewID(), TenantID: tenantID, PaymentNumber: "TAXPAY-LEGACY-2",
		TaxYear: 2026, Quarter: &quarter, Amount: sharedDomain.Money{Amount: 250_000, Currency: "XOF"},
		PaymentDate: time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC), PaymentMethod: "bank_transfer", PaymentType: "regular",
		PaidBy: "owner", PaymentStatus: taxDomain.PaymentStatusCompleted,
		PenaltyAmount: sharedDomain.Money{Currency: "XOF"}, InterestAmount: sharedDomain.Money{Currency: "XOF"}, ProcessedBy: &userID,
	}
	legacy.ID = sharedDomain.NewID()
	legacy.CreatedAt, legacy.UpdatedAt = time.Now().UTC(), time.Now().UTC()
	require.NoError(t, payments.Save(ctx, legacy))

	recomputed, err := repo.RecomputePaid(ctx, tenantID, second.ID)
	require.NoError(t, err)
	assert.Equal(t, int64(250_000), recomputed.PaidAmount)
	assert.Equal(t, taxDomain.InstallmentStatusPartial, recomputed.Status)
	linked, err := repo.LinkPaymentAndRecompute(ctx, tenantID, legacy.ID, second.ID)
	require.NoError(t, err)
	assert.Equal(t, int64(250_000), linked.PaidAmount, "linking does not count the payment twice")
	twice, err := repo.LinkPaymentAndRecompute(ctx, tenantID, legacy.ID, second.ID)
	require.NoError(t, err)
	assert.Equal(t, int64(250_000), twice.PaidAmount, "recording the same payment again changes nothing")

	// The first instalment's payments are not the second's.
	firstAgain, err := repo.RecomputePaid(ctx, tenantID, first.ID)
	require.NoError(t, err)
	assert.Zero(t, firstAgain.PaidAmount)

	// Another agency cannot touch the instalment.
	other := sharedDomain.NewID()
	otherCtx := sharedb.ContextWithUserRole(sharedb.ContextWithTenant(context.Background(), other.String()), "agency_admin")
	_, err = repo.LinkPaymentAndRecompute(otherCtx, other, legacy.ID, first.ID)
	assert.Error(t, err, "not found for another tenant")
}
