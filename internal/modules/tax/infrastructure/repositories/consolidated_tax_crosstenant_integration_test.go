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

// GORM-exit PR-5: validates the cross-tenant tax-account read used by the background
// installment-due sweeper. tax.tax_accounts is FORCE RLS, so the sweeper (no tenant in scope,
// NOBYPASSRLS runtime role) must go through the tax.get_tax_account_by_id SECURITY DEFINER function
// under RunInSystemTx. A naive tenant-scoped read from a DIFFERENT tenant must see nothing — proving
// RLS is active and the SECDEF path is what makes the cross-tenant read work (not a bypass pool).
func TestConsolidatedTaxRepository_GetTaxAccountByIDCrossTenant_Integration(t *testing.T) {
	tb, err := sit.NewTestbed(context.Background())
	require.NoError(t, err, "start testbed")
	defer tb.Close()

	clone := tb.CloneMigrated(t)
	pool, err := pgxpool.New(context.Background(), clone.DSN)
	require.NoError(t, err, "pgx pool from clone DSN")
	defer pool.Close()

	tenantA := sharedDomain.NewID()
	tenantB := sharedDomain.NewID()
	userID := sharedDomain.NewID()

	repo := NewConsolidatedTaxRepository(pool, nil)
	ctxA := sharedb.ContextWithUserRole(
		sharedb.ContextWithTenant(context.Background(), tenantA.String()), "agency_admin")
	now := time.Now().UTC().Truncate(time.Second)

	acc := &taxDomain.TaxAccount{
		PropertyID:        sharedDomain.NewID(),
		OwnerID:           sharedDomain.NewID(),
		TaxIdentifier:     "NCC-XT-0001",
		Status:            taxDomain.TaxAccountStatus("active"),
		Country:           "SN",
		TaxJurisdiction:   "Dakar",
		PaymentSchedule:   taxDomain.PaymentScheduleType("quarterly"),
		Currency:          "XOF",
		Language:          "fr",
		LegalSystem:       taxDomain.LegalSystemType("civil_law"),
		CurrentAssessment: sharedDomain.Money{Amount: 5000000, Currency: "XOF"},
		YearlyTaxAmount:   sharedDomain.Money{Amount: 1200000, Currency: "XOF"},
		CurrentTaxYear:    2026,
		TaxPeriodStart:    time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		TaxPeriodEnd:      time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC),
		IsCompliant:       true,
		ComplianceScore:   90.0,
	}
	acc.ID = sharedDomain.NewID()
	acc.TenantID = tenantA
	acc.CreatedBy = userID
	acc.UpdatedBy = userID
	acc.Version = 1
	acc.CreatedAt = now
	acc.UpdatedAt = now
	require.NoError(t, repo.CreateTaxAccount(ctxA, acc))

	// Cross-tenant read with NO tenant in scope (the sweeper's situation): succeeds via SECDEF.
	gotXT, err := repo.GetTaxAccountByIDCrossTenant(context.Background(), acc.ID)
	require.NoError(t, err, "cross-tenant SECDEF read should succeed with no tenant in scope")
	require.NotNil(t, gotXT)
	assert.Equal(t, acc.ID, gotXT.ID)
	assert.Equal(t, tenantA, gotXT.TenantID)
	assert.Equal(t, int64(5000000), gotXT.CurrentAssessment.Amount, "Money reconstructed by taxAccountToDomain")
	assert.Equal(t, "NCC-XT-0001", gotXT.TaxIdentifier)

	// Negative control: a tenant-scoped read from a DIFFERENT tenant sees nothing (RLS active).
	ctxB := sharedb.ContextWithUserRole(
		sharedb.ContextWithTenant(context.Background(), tenantB.String()), "agency_admin")
	_, err = repo.GetTaxAccountByID(ctxB, acc.ID, tenantB)
	require.Error(t, err, "RLS must hide tenant A's account from tenant B")
}
