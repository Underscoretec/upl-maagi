//go:build integration

package tenant_activation

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	tenantServices "maagi/internal/modules/tenant/application/services"
	tenantRepos "maagi/internal/modules/tenant/infrastructure/repositories"
	userServices "maagi/internal/modules/user/application/services"
	userRepos "maagi/internal/modules/user/infrastructure/repositories"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	sharedLogger "maagi/internal/shared/infrastructure/logger"
	"maagi/internal/shared/infrastructure/messaging/outbox"
)

// A new agency's roles get their permissions when they are provisioned the way
// the tenant.created handler does it: inside a background tenant transaction.
// The permission attaches used to run in a separate transaction that could not
// see the roles just inserted, so every role ended up with no permissions.
func TestRoleProvisioningAttachesPermissionsIntegration(t *testing.T) {
	ctx := context.Background()
	id := testbed.CloneMigrated(t)
	pool, err := database.NewPilotPgxPool(ctx, id.DSN)
	require.NoError(t, err)
	t.Cleanup(pool.Close)

	tenantRepo := tenantRepos.NewSqlcTenantRepository(pool)
	tenants := tenantServices.NewTenantService(tenantRepo, tenantRepos.NewSqlcOnboardingRepository(pool), nil, nil,
		sharedLogger.NewTestDomainLogger(), database.NewPgxTxManager(pool), tenantRepo, outbox.NewOutboxStorePgx(pool))
	resp, err := tenants.CreateTenantExpress(ctx, tenantServices.ExpressTenantRequest{
		OrganizationName: "Agence Plateau", AdminEmail: "owner@plateau.test", PlanType: "enterprise", Template: "real-estate",
	})
	require.NoError(t, err)
	tenantID, err := domain.ParseID(resp.TenantID)
	require.NoError(t, err)

	roles := userServices.NewRoleTemplateService(userRepos.NewRoleRepository(pool), userRepos.NewPermissionRepository(pool),
		sharedLogger.NewTestDomainLogger())
	roles.SetCatalogReader(userRepos.NewPostgresRoleTemplateCatalogReader(pool))
	roles.SetTemplateBaseDir("../../../../configs/roles")

	require.NoError(t, userRepos.NewBackgroundRLSRunner(pool).RunInBackgroundRLS(ctx, tenantID.String(), func(rlsCtx context.Context) error {
		return roles.ProvisionRoles(rlsCtx, tenantID, "real-estate", "enterprise")
	}))

	var rolesTotal, rolesWithPerms, ownerPerms int
	require.NoError(t, pool.QueryRow(ctx, `
		SELECT count(*),
		       count(*) FILTER (WHERE n > 0),
		       coalesce(max(n) FILTER (WHERE slug = 'agency_owner'), 0)
		FROM (SELECT r.slug, count(rp.permission_id) AS n
		      FROM identity.roles r LEFT JOIN identity.role_permissions rp ON rp.role_id = r.id
		      WHERE r.tenant_id = $1 GROUP BY r.id, r.slug) x`, tenantID.String()).Scan(&rolesTotal, &rolesWithPerms, &ownerPerms))
	require.Greater(t, rolesTotal, 0, "roles provisioned")
	assert.Equal(t, rolesTotal, rolesWithPerms, "every role has its permissions")
	assert.Greater(t, ownerPerms, 0, "the agency owner role has permissions")
}
