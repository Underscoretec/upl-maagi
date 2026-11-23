//go:build integration

package owner

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ownerDomain "maagi/internal/modules/owner/domain"
	repos "maagi/internal/modules/owner/infrastructure/repositories"
	shared "maagi/internal/shared/domain"
)

func newGroup(f *fixture, name string) *ownerDomain.OwnerGroup {
	return &ownerDomain.OwnerGroup{
		ID:          shared.NewID(),
		TenantID:    f.tenA,
		Name:        name,
		Description: "test group",
		GroupType:   ownerDomain.OwnerGroupTypeManual,
		Status:      ownerDomain.OwnerGroupStatusActive,
		Rules:       shared.JSONMap{"auto_add": true, "region": "dakar"},
		IsSystem:    false,
		CreatedBy:   shared.NewID(),
		UpdatedBy:   shared.NewID(),
		Version:     0,
	}
}

func TestOwnerGroup_RoundTripAndMemberCount(t *testing.T) {
	f := newFixture(t)
	seedTenant(t, f, f.tenA)
	ctx := ctxFor(f.tenA)
	repo := repos.NewOwnerGroupRepository(f.pool)

	g := newGroup(f, "Coastal Owners")
	require.NoError(t, repo.Create(ctx, g))

	got, err := repo.GetByID(ctx, f.tenA, g.ID)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, "Coastal Owners", got.Name)
	assert.Equal(t, "test group", got.Description)
	assert.Equal(t, ownerDomain.OwnerGroupTypeManual, got.GroupType)
	assert.Equal(t, ownerDomain.OwnerGroupStatusActive, got.Status)
	assert.Equal(t, true, got.Rules["auto_add"])
	assert.Equal(t, "dakar", got.Rules["region"])
	assert.Equal(t, int64(0), got.MemberCount)

	// Add a member and confirm enrichment + member count.
	ownerID := seedOwner(t, f, f.tenA, "Grace", "Hopper", "", "grace@test.local", "individual")
	member := &ownerDomain.OwnerGroupMember{
		ID:             shared.NewID(),
		GroupID:        g.ID,
		OwnerID:        ownerID,
		TenantID:       f.tenA,
		MembershipType: ownerDomain.MembershipTypeManual,
		AddedBy:        shared.NewID(),
		AddedAt:        time.Now().UTC(),
	}
	require.NoError(t, repo.AddMember(ctx, member))

	members, err := repo.GetMembers(ctx, g.ID)
	require.NoError(t, err)
	require.Len(t, members, 1)
	assert.Equal(t, "Grace Hopper", members[0].OwnerName)
	assert.Equal(t, "grace@test.local", members[0].OwnerEmail)
	assert.Equal(t, "individual", members[0].OwnerType)

	withCount, err := repo.GetByID(ctx, f.tenA, g.ID)
	require.NoError(t, err)
	assert.Equal(t, int64(1), withCount.MemberCount)

	// GetGroupsByOwner surfaces the group for that owner.
	groups, err := repo.GetGroupsByOwner(ctx, f.tenA, ownerID)
	require.NoError(t, err)
	require.Len(t, groups, 1)
	assert.Equal(t, g.ID.String(), groups[0].ID.String())

	// RemoveMember drops it back to zero.
	require.NoError(t, repo.RemoveMember(ctx, g.ID, ownerID))
	after, err := repo.GetMembers(ctx, g.ID)
	require.NoError(t, err)
	assert.Empty(t, after)
}

func TestOwnerGroup_OptimisticLockUpdate(t *testing.T) {
	f := newFixture(t)
	seedTenant(t, f, f.tenA)
	ctx := ctxFor(f.tenA)
	repo := repos.NewOwnerGroupRepository(f.pool)

	g := newGroup(f, "V1 Name")
	require.NoError(t, repo.Create(ctx, g))

	g.Name = "V2 Name"
	require.NoError(t, repo.Update(ctx, g))
	assert.Equal(t, 1, g.Version, "version should increment after update")

	got, err := repo.GetByID(ctx, f.tenA, g.ID)
	require.NoError(t, err)
	assert.Equal(t, "V2 Name", got.Name)
	assert.Equal(t, 1, got.Version)

	// A stale version must be rejected (optimistic lock conflict).
	stale := *g
	stale.Version = 0
	stale.Name = "V3 stale"
	err = repo.Update(ctx, &stale)
	assert.Error(t, err, "stale-version update must conflict")
}

func TestOwnerGroup_ListAndDelete(t *testing.T) {
	f := newFixture(t)
	seedTenant(t, f, f.tenA)
	ctx := ctxFor(f.tenA)
	repo := repos.NewOwnerGroupRepository(f.pool)

	require.NoError(t, repo.Create(ctx, newGroup(f, "Alpha Group")))
	require.NoError(t, repo.Create(ctx, newGroup(f, "Beta Group")))

	page, err := repo.List(ctx, f.tenA, ownerDomain.OwnerGroupFilters{Page: 1, Limit: 10})
	require.NoError(t, err)
	assert.GreaterOrEqual(t, page.Total, int64(2))
	assert.GreaterOrEqual(t, len(page.Groups), 2)

	// Search filter narrows results.
	searched, err := repo.List(ctx, f.tenA, ownerDomain.OwnerGroupFilters{Search: "Alpha", Page: 1, Limit: 10})
	require.NoError(t, err)
	require.GreaterOrEqual(t, len(searched.Groups), 1)
	for _, g := range searched.Groups {
		assert.Contains(t, g.Name, "Alpha")
	}

	// Delete removes it (GetByID → ErrOwnerGroupNotFound).
	del := newGroup(f, "Doomed")
	require.NoError(t, repo.Create(ctx, del))
	require.NoError(t, repo.Delete(ctx, f.tenA, del.ID))
	_, err = repo.GetByID(ctx, f.tenA, del.ID)
	assert.ErrorIs(t, err, ownerDomain.ErrOwnerGroupNotFound)
}
