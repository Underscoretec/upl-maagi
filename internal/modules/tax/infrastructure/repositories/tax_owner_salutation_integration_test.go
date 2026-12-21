//go:build integration

package repositories

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	sharedDomain "maagi/internal/shared/domain"
	sharedb "maagi/internal/shared/infrastructure/database"
	sit "maagi/internal/shared/integration_tests"
)

// An owner shown in a tax report carries their title when a person, and none when a
// company (whose stored title, if any, is its manager's).
func TestTaxOwnerSalutation_PersonYesCompanyNo_Integration(t *testing.T) {
	tb, err := sit.NewTestbed(context.Background())
	require.NoError(t, err, "start testbed")
	defer tb.Close()

	clone := tb.CloneMigrated(t)
	pool, err := pgxpool.New(context.Background(), clone.DSN)
	require.NoError(t, err)
	defer pool.Close()

	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	_, err = pool.Exec(context.Background(), `
		INSERT INTO owner.owners (id, tenant_id, owner_type, first_name, last_name, email, created_by, owner_code, salutation)
		VALUES (gen_random_uuid(), $1::uuid, 'individual', 'Affoue', 'Kouame', 'a@example.com', $2::uuid, 'OWN-P', 'mrs')`,
		tenantID.String(), userID.String())
	require.NoError(t, err)
	_, err = pool.Exec(context.Background(), `
		INSERT INTO owner.owners (id, tenant_id, owner_type, company_name, email, created_by, owner_code, salutation)
		VALUES (gen_random_uuid(), $1::uuid, 'company', 'SCI Konan', 'c@example.com', $2::uuid, 'OWN-C', 'mr')`,
		tenantID.String(), userID.String())
	require.NoError(t, err)

	ctx := sharedb.ContextWithUserRole(
		sharedb.ContextWithTenant(context.Background(), tenantID.String()), "agency_admin")

	reports := NewTaxReportsReader(pool)
	assert.Equal(t, "mrs", reports.LookupOwnerSalutationByCode(ctx, tenantID, "OWN-P"))
	assert.Equal(t, "", reports.LookupOwnerSalutationByCode(ctx, tenantID, "OWN-C"))
	assert.Equal(t, "", reports.LookupOwnerSalutationByCode(ctx, tenantID, "UNKNOWN"))

	store := NewConsolidatedTaxStore(pool, nil, nil)
	assert.Equal(t, "mrs", store.LookupOwnerSalutation(ctx, tenantID, "OWN-P"))
	assert.Equal(t, "", store.LookupOwnerSalutation(ctx, tenantID, "OWN-C"))
}
