//go:build integration

// An engagement reference fills the agency / property / owner context tokens
// ({TENANT_CODE}, {PROP_CODE}, {OWNER_CODE}) on the insert's own transaction.

package modules

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	engagementServices "maagi/internal/modules/engagement/application/services"
	engagementRepos "maagi/internal/modules/engagement/infrastructure/repositories"
	"maagi/internal/shared/domain"
	sharedb "maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/numbering"
)

func TestEngagementReference_ContextTokens_Integration(t *testing.T) {
	ctx := sharedb.ContextWithUserRole(context.Background(), "agency_admin")
	db, pool := setupModulesDB(t)
	tenantID, ownerID, propertyID, actor := domain.NewID(), domain.NewID(), domain.NewID(), domain.NewID()
	seedOrgStatus(t, db, tenantID, "active")
	seedHandoverProperty(t, db, tenantID, ownerID, propertyID, actor)
	_, err := db.Exec(`UPDATE property.properties SET property_code = 'Y5CW4-2PR5N-J' WHERE id = $1`, propertyID.String())
	require.NoError(t, err)
	_, err = db.Exec(`UPDATE owner.owners SET owner_code = 'P-36RGB' WHERE id = $1`, ownerID.String())
	require.NoError(t, err)
	_, err = db.Exec(`UPDATE tenant.organizations SET company_info = '{"short_code":"Y5CW4"}' WHERE id = $1`, tenantID.String())
	require.NoError(t, err)

	scheme := numbering.DefaultScheme(numbering.DocumentTypeEngagement)
	scheme.TenantID, scheme.CreatedBy = tenantID, actor
	scheme.Template = "ENG-{TENANT_CODE}-{PROP_CODE}-{OWNER_CODE}-{SEQ}"
	require.NoError(t, numbering.NewPgxPoolRepository(pool).SaveScheme(ctx, scheme))

	repo := engagementRepos.NewEngagementRepository(pool)
	svc := engagementServices.NewEngagementService(repo)
	created, err := svc.CreateEngagement(ctx, tenantID, actor, engagementServices.CreateEngagementRequest{
		PropertyID: propertyID, OwnerID: ownerID, EngagementType: "rental",
	})
	require.NoError(t, err)
	got, err := repo.FindByID(ctx, created.ID, tenantID)
	require.NoError(t, err)
	assert.Equal(t, "ENG-Y5CW4-Y5CW4-2PR5N-J-P-36RGB-0001", got.Reference)
}
