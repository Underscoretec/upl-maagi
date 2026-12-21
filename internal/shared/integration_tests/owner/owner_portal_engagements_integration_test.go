//go:build integration

package owner

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ownerDomain "maagi/internal/modules/owner/domain"
	repos "maagi/internal/modules/owner/infrastructure/repositories"
	shared "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

func seedEngagementRow(t *testing.T, f *fixture, tenant, ownerID, propertyID shared.ID, engagementType, status, reference string) shared.ID {
	t.Helper()
	id := shared.NewID()
	require.NoError(t, database.RunInTenantTx(context.Background(), f.pool, tenant.String(), "app_user",
		func(ctx context.Context, tx pgx.Tx) error {
			_, e := tx.Exec(ctx, `INSERT INTO engagement.engagements
				(id, tenant_id, property_id, owner_id, engagement_type, status, start_date, commission_rate, reference, created_by, updated_by)
				VALUES ($1,$2,$3,$4,$5,$6,'2026-01-01',8,$7,$4,$4)`,
				id.String(), tenant.String(), propertyID.String(), ownerID.String(), engagementType, status, reference)
			return e
		}))
	return id
}

// The owner portal lists the owner's engagements from engagement.engagements (rental, sales and tax),
// leaves drafts out, narrows by type and status, and never shows another agency's engagements.
func TestOwnerPortalEngagements_FromEngagements(t *testing.T) {
	f := newFixture(t)
	seedTenant(t, f, f.tenA)
	seedTenant(t, f, f.tenB)
	owner := seedOwner(t, f, f.tenA, "Mory", "Diaby", "", "mory@test.local", "")
	property := seedPropertyRow(t, f, f.tenA, owner)
	tax := seedEngagementRow(t, f, f.tenA, owner, property, "tax", "active", "ENG-TAX-1")
	rental := seedEngagementRow(t, f, f.tenA, owner, property, "rental", "active", "ENG-RENT-1")
	sales := seedEngagementRow(t, f, f.tenA, owner, property, "sales", "closed", "")
	seedEngagementRow(t, f, f.tenA, owner, property, "rental", "draft", "ENG-DRAFT")

	other := seedOwner(t, f, f.tenB, "Autre", "Agence", "", "autre@test.local", "")
	seedEngagementRow(t, f, f.tenB, other, seedPropertyRow(t, f, f.tenB, other), "tax", "active", "OTHER")

	repo := repos.NewOwnerPortalRepository(f.pool)
	ctx := ctxFor(f.tenA)
	ids := func(list []ownerDomain.OwnerEngagement) []shared.ID {
		out := []shared.ID{}
		for _, e := range list {
			out = append(out, e.ID)
		}
		return out
	}

	all, err := repo.GetEngagementsByOwner(ctx, f.tenA, owner, ownerDomain.OwnerEngagementFilter{})
	require.NoError(t, err)
	assert.ElementsMatch(t, []shared.ID{tax, rental, sales}, ids(all), "the draft is left out")
	for _, e := range all {
		require.NotNil(t, e.PropertyID)
		assert.Equal(t, property, *e.PropertyID)
		assert.Equal(t, "Test Property", e.PropertyTitle)
		assert.Equal(t, 1, e.PropertiesCount)
		switch e.ID {
		case tax:
			assert.Equal(t, ownerDomain.OwnerEngagementTypeTax, e.EngagementType)
			assert.Equal(t, "ENG-TAX-1", e.Reference)
			assert.Equal(t, "percent", e.FeeType)
			assert.Equal(t, 8.0, e.FeeValue)
		case sales:
			assert.Equal(t, ownerDomain.OwnerEngagementTypeSales, e.EngagementType)
		case rental:
			assert.Equal(t, ownerDomain.OwnerEngagementTypeRental, e.EngagementType)
		}
	}

	onlyTax, err := repo.GetEngagementsByOwner(ctx, f.tenA, owner, ownerDomain.OwnerEngagementFilter{Type: "tax"})
	require.NoError(t, err)
	assert.Equal(t, []shared.ID{tax}, ids(onlyTax))

	closed, err := repo.GetEngagementsByOwner(ctx, f.tenA, owner, ownerDomain.OwnerEngagementFilter{Status: "closed"})
	require.NoError(t, err)
	assert.Equal(t, []shared.ID{sales}, ids(closed))

	none, err := repo.GetEngagementsByOwner(ctxFor(f.tenB), f.tenB, owner, ownerDomain.OwnerEngagementFilter{})
	require.NoError(t, err)
	assert.Empty(t, none, "another agency sees none of this owner's engagements")
}
