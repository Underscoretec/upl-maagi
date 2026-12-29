//go:build integration

package integration_tests

// Owners with an active engagement and no open ledger account are found across
// agencies (financial.find_owners_without_account) and get their account at
// startup; an owner without an active engagement, or with an open account, is left
// alone, and an account closed by status is reopened.

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	financialSvc "maagi/internal/modules/financial/application/services"
	financialDomain "maagi/internal/modules/financial/domain"
	financialRepos "maagi/internal/modules/financial/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
)

func TestOwnerAccount_OpenMissingAccounts(t *testing.T) {
	db := openTransactionTestDB(t)
	svc, repo := buildOwnerAccountService(t, db)
	ctx := context.Background()
	tenantA, tenantB, actor := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	noAccount, withAccount, closedAccount, inactive, otherAgency :=
		sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()

	conn, err := sharedPilotPool.Acquire(ctx)
	require.NoError(t, err)
	defer conn.Release()
	// Superuser inserts skip the property foreign key of the engagements.
	_, err = conn.Exec(ctx, `SET session_replication_role = replica`)
	require.NoError(t, err)
	defer func() { _, _ = conn.Exec(ctx, `RESET session_replication_role`) }()
	seed := func(tenant, owner sharedDomain.ID, status string) {
		_, err := conn.Exec(ctx, `
			INSERT INTO owner.owners (id, tenant_id, owner_type, first_name, last_name, email, status, created_by, updated_by, created_at, updated_at)
			VALUES ($1::uuid, $2::uuid, 'individual', 'Awa', 'Kone', $1::text || '@example.ci', 'active', $3::uuid, $3::uuid, NOW(), NOW())`,
			owner.String(), tenant.String(), actor.String())
		require.NoError(t, err)
		_, err = conn.Exec(ctx, `
			INSERT INTO engagement.engagements (id, tenant_id, property_id, owner_id, engagement_type, status, created_by, updated_by)
			VALUES (gen_random_uuid(), $1::uuid, gen_random_uuid(), $2::uuid, 'rental', $3, $4::uuid, $4::uuid)`,
			tenant.String(), owner.String(), status, actor.String())
		require.NoError(t, err)
	}
	seed(tenantA, noAccount, "active")
	seed(tenantA, withAccount, "active")
	seed(tenantA, closedAccount, "active")
	seed(tenantA, inactive, "closed")
	seed(tenantB, otherAgency, "active")

	_, err = svc.OpenAccount(ctx, financialSvc.CreateOwnerAccountRequest{OwnerID: withAccount, Currency: "XOF", CommissionRate: 5}, tenantA, actor)
	require.NoError(t, err)
	_, err = svc.OpenAccount(ctx, financialSvc.CreateOwnerAccountRequest{OwnerID: closedAccount, Currency: "XOF", CommissionRate: 5,
		InitialStatus: financialDomain.OwnerAccountStatusClosed}, tenantA, actor)
	require.NoError(t, err)

	reader := financialRepos.NewOwnersWithoutAccountReader(sharedPilotPool)
	found, err := reader.OwnersWithoutAccount(ctx, 1000)
	require.NoError(t, err)
	ours := map[sharedDomain.ID]bool{}
	for _, o := range found {
		if o.TenantID == tenantA || o.TenantID == tenantB {
			ours[o.OwnerID] = true
		}
	}
	assert.Equal(t, map[sharedDomain.ID]bool{noAccount: true, closedAccount: true, otherAgency: true}, ours,
		"active engagement and no open account, in every agency")

	n, err := svc.OpenMissingAccounts(ctx, reader)
	require.NoError(t, err)
	assert.GreaterOrEqual(t, n, 3)
	for _, c := range []struct {
		tenant, owner sharedDomain.ID
	}{{tenantA, noAccount}, {tenantA, closedAccount}, {tenantB, otherAgency}} {
		acc, err := repo.GetByOwnerID(ctx, c.owner, c.tenant)
		require.NoError(t, err)
		assert.Equal(t, financialDomain.OwnerAccountStatusActive, acc.Status)
	}
	_, err = repo.GetByOwnerID(ctx, inactive, tenantA)
	assert.True(t, sharedDomain.IsNotFoundError(err), "no account without an active engagement")

	_, err = svc.OpenMissingAccounts(ctx, reader)
	require.NoError(t, err)
	found, err = reader.OwnersWithoutAccount(ctx, 1000)
	require.NoError(t, err)
	for _, o := range found {
		assert.NotContains(t, []sharedDomain.ID{tenantA, tenantB}, o.TenantID, "nothing left for these agencies")
	}
}
