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

// GORM-exit: validates the sqlc/pgx TaxReminderReader. The scheduler's finders are CROSS-TENANT
// (no tenant param) and read via SECURITY DEFINER functions under RunInSystemTx — this seeds two
// DIFFERENT tenants and proves FindOverdueInstallments returns both (a naive tenant-scoped query
// would return zero rows under FORCE RLS), with each row's owner_id enriched from its account.
// Also checks the tenant-scoped UpcomingPaymentsDue path.
func TestSqlcTaxReminderReader_Integration(t *testing.T) {
	tb, err := sit.NewTestbed(context.Background())
	require.NoError(t, err, "start testbed")
	defer tb.Close()

	clone := tb.CloneMigrated(t)
	pool, err := pgxpool.New(context.Background(), clone.DSN)
	require.NoError(t, err, "pgx pool from clone DSN")
	defer pool.Close()

	now := time.Now().UTC().Truncate(time.Second)
	userID := sharedDomain.NewID()

	type tenantFix struct {
		tenantID, accountID, ownerID sharedDomain.ID
	}
	seed := func(t *testing.T) tenantFix {
		f := tenantFix{tenantID: sharedDomain.NewID(), accountID: sharedDomain.NewID(), ownerID: sharedDomain.NewID()}
		_, err := pool.Exec(context.Background(), `
			INSERT INTO tax.property_tax_accounts (id, tenant_id, owner_id)
			VALUES ($1::uuid, $2::uuid, $3::uuid)`,
			f.accountID.String(), f.tenantID.String(), f.ownerID.String())
		require.NoError(t, err, "seed property_tax_account")
		ctx := sharedb.ContextWithUserRole(
			sharedb.ContextWithTenant(context.Background(), f.tenantID.String()), "agency_admin")
		inst := &taxDomain.TaxInstallment{
			TaxAccountID:      f.accountID,
			InstallmentNumber: 1,
			TaxYear:           2026,
			DueDate:           now.AddDate(0, 0, -10), // overdue
			Amount:            sharedDomain.Money{Amount: 500000, Currency: "XOF"},
			PaidAmount:        sharedDomain.Money{Amount: 0, Currency: "XOF"},
			PenaltyAmount:     sharedDomain.Money{Amount: 0, Currency: "XOF"},
			Status:            taxDomain.InstallmentStatusOverdue,
		}
		inst.ID = sharedDomain.NewID()
		inst.TenantID = f.tenantID
		inst.CreatedBy = userID
		inst.UpdatedBy = userID
		inst.CreatedAt, inst.UpdatedAt = now, now
		require.NoError(t, NewSqlcTaxInstallmentRepository(pool).Save(ctx, inst))
		return f
	}

	a := seed(t)
	b := seed(t)

	reader := NewTaxReminderReader(pool)

	// Cross-tenant finder (no tenant in ctx) must see BOTH tenants' overdue installments.
	overdue, err := reader.FindOverdueInstallments(context.Background(), now, []string{
		string(taxDomain.InstallmentStatusPending),
		string(taxDomain.InstallmentStatusPartial),
		string(taxDomain.InstallmentStatusOverdue),
	})
	require.NoError(t, err)

	ownerByTenant := map[string]sharedDomain.ID{}
	for _, row := range overdue {
		ownerByTenant[row.TenantID.String()] = row.OwnerID
	}
	require.Contains(t, ownerByTenant, a.tenantID.String(), "tenant A overdue installment returned cross-tenant")
	require.Contains(t, ownerByTenant, b.tenantID.String(), "tenant B overdue installment returned cross-tenant")
	assert.Equal(t, a.ownerID, ownerByTenant[a.tenantID.String()], "owner_id enriched from account (A)")
	assert.Equal(t, b.ownerID, ownerByTenant[b.tenantID.String()], "owner_id enriched from account (B)")

	// Tenant-scoped path: only tenant A's installment.
	upcoming, err := reader.OverduePayments(context.Background(), now, a.tenantID)
	require.NoError(t, err)
	require.Len(t, upcoming, 1)
	assert.Equal(t, a.tenantID, upcoming[0].TenantID)
}
