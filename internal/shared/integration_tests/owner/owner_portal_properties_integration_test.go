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
	"maagi/internal/shared/infrastructure/database"
)

// An owner with a property must get it listed. The smoke test only covers an owner with no
// properties, so no row was ever scanned: po.is_active (boolean) was scanned into the string
// OwnerProperty.Status and every owner with a property got a 500 on GET /owners/me/properties.
func TestGetOwnerProperties_ListsAnOwnedProperty(t *testing.T) {
	f := newFixture(t)
	seedTenant(t, f, f.tenA)
	ownerID := seedOwner(t, f, f.tenA, "Prop", "Owner", "", "props@test.local", "")
	propertyID := seedPropertyRow(t, f, f.tenA, ownerID)
	require.NoError(t, database.RunInTenantTx(context.Background(), f.pool, f.tenA.String(), "app_user",
		func(ctx context.Context, tx pgx.Tx) error {
			_, e := tx.Exec(ctx, `INSERT INTO owner.property_owners
				(owner_id, property_id, ownership_percentage, start_date, created_by, tenant_id, is_active)
				VALUES ($1, $2, 60, CURRENT_DATE, $1, $3, true)`,
				ownerID.String(), propertyID.String(), f.tenA.String())
			return e
		}))

	props, err := repos.NewOwnerPortalRepository(f.pool).GetOwnerProperties(ctxFor(f.tenA), f.tenA, ownerID, ownerDomain.PropertyFilters{})
	require.NoError(t, err)
	require.EqualValues(t, 1, props.Total)
	require.Len(t, props.Properties, 1)
	p := props.Properties[0]
	assert.Equal(t, propertyID, p.PropertyID)
	assert.Equal(t, "Test Property", p.Title)
	assert.Equal(t, "Dakar", p.Address.City)
	assert.Empty(t, p.Address.Region, "NULL region scans to empty")
	assert.InDelta(t, 60, p.OwnershipPercentage, 0.001)
}
