//go:build integration

package owner

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ownerDomain "maagi/internal/modules/owner/domain"
	repos "maagi/internal/modules/owner/infrastructure/repositories"
	shared "maagi/internal/shared/domain"
)

func newPropertyOwner(f *fixture, ownerID, propertyID shared.ID, pct float64, primary bool) *ownerDomain.PropertyOwner {
	po := &ownerDomain.PropertyOwner{
		OwnerID:             ownerID,
		PropertyID:          propertyID,
		OwnershipType:       ownerDomain.OwnershipTypePartial,
		OwnershipPercentage: pct,
		AcquisitionDate:     ts("2026-01-15T00:00:00Z"),
		IsPrimary:           primary,
		Active:              true,
		Notes:               "acquired via test",
	}
	po.ID = shared.NewID()
	po.TenantID = f.tenA
	po.CreatedBy = shared.NewID()
	po.UpdatedBy = shared.NewID()
	return po
}

func TestPropertyOwner_RoundTrip(t *testing.T) {
	f := newFixture(t)
	seedTenant(t, f, f.tenA)
	ownerID := seedOwner(t, f, f.tenA, "Ada", "Lovelace", "", "", "")
	ctx := ctxFor(f.tenA)
	repo := repos.NewPropertyOwnerRepository(f.pool)

	propID := shared.NewID()
	want := newPropertyOwner(f, ownerID, propID, 42.5, true)
	require.NoError(t, repo.Create(ctx, want))

	got, err := repo.FindByID(ctx, want.ID)
	require.NoError(t, err)
	require.NotNil(t, got)

	assert.Equal(t, want.ID.String(), got.ID.String())
	assert.Equal(t, want.TenantID.String(), got.TenantID.String())
	assert.Equal(t, want.CreatedBy.String(), got.CreatedBy.String())
	assert.Equal(t, want.UpdatedBy.String(), got.UpdatedBy.String())
	assert.Equal(t, want.OwnerID.String(), got.OwnerID.String())
	assert.Equal(t, want.PropertyID.String(), got.PropertyID.String())
	assert.Equal(t, ownerDomain.OwnershipTypePartial, got.OwnershipType)
	assert.InDelta(t, 42.5, got.OwnershipPercentage, 0.001)
	assert.True(t, got.IsPrimary)
	assert.True(t, got.Active)
	assert.Equal(t, "acquired via test", got.Notes)
	assert.WithinDuration(t, want.AcquisitionDate, got.AcquisitionDate, 0)
}

func TestPropertyOwner_FindByOwnerAndProperty(t *testing.T) {
	f := newFixture(t)
	seedTenant(t, f, f.tenA)
	o1 := seedOwner(t, f, f.tenA, "A", "One", "", "", "")
	o2 := seedOwner(t, f, f.tenA, "B", "Two", "", "", "")
	ctx := ctxFor(f.tenA)
	repo := repos.NewPropertyOwnerRepository(f.pool)

	prop := shared.NewID()
	require.NoError(t, repo.Create(ctx, newPropertyOwner(f, o1, prop, 30, false)))
	require.NoError(t, repo.Create(ctx, newPropertyOwner(f, o2, prop, 70, true)))

	byProp, err := repo.FindByProperty(ctx, prop)
	require.NoError(t, err)
	require.Len(t, byProp, 2)
	// ordered by ownership_percentage DESC
	assert.InDelta(t, 70, byProp[0].OwnershipPercentage, 0.001)
	assert.InDelta(t, 30, byProp[1].OwnershipPercentage, 0.001)

	byOwner, err := repo.FindByOwner(ctx, o1)
	require.NoError(t, err)
	require.Len(t, byOwner, 1)
	assert.Equal(t, o1.String(), byOwner[0].OwnerID.String())

	one, err := repo.FindByPropertyAndOwner(ctx, prop, o2)
	require.NoError(t, err)
	require.NotNil(t, one)
	assert.InDelta(t, 70, one.OwnershipPercentage, 0.001)

	total, err := repo.GetTotalOwnershipPercentage(ctx, prop)
	require.NoError(t, err)
	assert.InDelta(t, 100, total, 0.001)
}

func TestPropertyOwner_SoftDelete(t *testing.T) {
	f := newFixture(t)
	seedTenant(t, f, f.tenA)
	ownerID := seedOwner(t, f, f.tenA, "Del", "Ete", "", "", "")
	ctx := ctxFor(f.tenA)
	repo := repos.NewPropertyOwnerRepository(f.pool)

	prop := shared.NewID()
	po := newPropertyOwner(f, ownerID, prop, 100, true)
	require.NoError(t, repo.Create(ctx, po))

	require.NoError(t, repo.Delete(ctx, po.ID))

	// soft-deleted rows drop out of the active-only owner/property listings
	byProp, err := repo.FindByProperty(ctx, prop)
	require.NoError(t, err)
	assert.Empty(t, byProp)

	total, err := repo.GetTotalOwnershipPercentage(ctx, prop)
	require.NoError(t, err)
	assert.InDelta(t, 0, total, 0.001)
}
