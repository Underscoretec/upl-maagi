//go:build integration

package owner

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ownerDomain "maagi/internal/modules/owner/domain"
	repos "maagi/internal/modules/owner/infrastructure/repositories"
	shared "maagi/internal/shared/domain"
)

// The owner directory: categories, contact state, search by representative and phone digits, owner id
// sets, primary contacts on rows, and portfolio counts over the whole agency.
func TestOwnerDirectory_FiltersSearchContactsAndSummary(t *testing.T) {
	f := newFixture(t)
	seedTenant(t, f, f.tenA)
	ctx := ctxFor(f.tenA)
	repo := repos.NewOwnerRepository(f.pool)
	roles := repos.NewSqlcPartyRoleRepository(f.pool)
	user := shared.NewID()

	person := seedOwner(t, f, f.tenA, "Aïcha", "Koné", "", "", "individual")
	estate := seedOwner(t, f, f.tenA, "", "", "AYANTS DROIT Dosso", "", "joint_tenancy")
	sci := seedOwner(t, f, f.tenA, "", "", "SCI Résidence Laguna", "", "company")
	_, err := f.pool.Exec(context.Background(), `UPDATE owner.owners SET phone = '+2250701020304', status = 'active' WHERE id = $1`, person.UUID())
	require.NoError(t, err)
	_, err = f.pool.Exec(context.Background(), `UPDATE owner.owners SET status = 'inactive' WHERE id = $1`, sci.UUID())
	require.NoError(t, err)
	contact := &ownerDomain.PartyRole{TenantID: f.tenA, OwnerID: estate, Role: ownerDomain.RoleContact, FullName: "Fatou Dosso", Phone: "+2250500000001", IsPrimary: true}
	contact.Normalize()
	require.NoError(t, roles.Create(ctx, contact, user, ownerDomain.RoleLegalRepresentative))

	ids := func(p *ownerDomain.PaginatedOwners) []shared.ID {
		out := []shared.ID{}
		for _, o := range p.Owners {
			out = append(out, o.ID)
		}
		return out
	}
	page := func(flt ownerDomain.OwnerFilters) *ownerDomain.PaginatedOwners {
		flt.Page, flt.Limit = 1, 50
		p, err := repo.List(ctx, f.tenA, flt)
		require.NoError(t, err)
		return p
	}

	assert.ElementsMatch(t, []shared.ID{estate, sci}, ids(page(ownerDomain.OwnerFilters{Categories: []string{"joint_tenancy", "company"}})))
	assert.ElementsMatch(t, []shared.ID{estate}, ids(page(ownerDomain.OwnerFilters{ContactState: "assigned"})))
	assert.ElementsMatch(t, []shared.ID{person, sci}, ids(page(ownerDomain.OwnerFilters{ContactState: "missing"})))
	assert.ElementsMatch(t, []shared.ID{estate}, ids(page(ownerDomain.OwnerFilters{Search: "fatou"})), "a representative's name finds the owner")
	assert.ElementsMatch(t, []shared.ID{estate}, ids(page(ownerDomain.OwnerFilters{Search: "dosso"})), "the distinctive part of the legal name")
	assert.ElementsMatch(t, []shared.ID{person}, ids(page(ownerDomain.OwnerFilters{Search: "07 01 02"})), "phone digits")
	assert.ElementsMatch(t, []shared.ID{person}, ids(page(ownerDomain.OwnerFilters{Search: "aicha"})), "accent-insensitive")
	assert.ElementsMatch(t, []shared.ID{sci}, ids(page(ownerDomain.OwnerFilters{IncludeIDs: [][]shared.ID{{sci, person}}, ExcludeIDs: [][]shared.ID{{person}}})))
	assert.Empty(t, ids(page(ownerDomain.OwnerFilters{IncludeIDs: [][]shared.ID{{}}})), "an empty include set matches nothing")

	byName := page(ownerDomain.OwnerFilters{SortBy: "name", SortOrder: "asc"})
	assert.Equal(t, []shared.ID{person, estate, sci}, ids(byName), "name order: Aïcha Koné, AYANTS DROIT Dosso, SCI Résidence Laguna (accent-insensitive)")

	withContact := page(ownerDomain.OwnerFilters{Categories: []string{"joint_tenancy"}})
	require.Len(t, withContact.Owners, 1)
	require.NotNil(t, withContact.Owners[0].PrimaryContact)
	assert.Equal(t, "Fatou Dosso", withContact.Owners[0].PrimaryContact.FullName)

	summary, err := repo.(ownerDomain.OwnerDirectoryRepository).Summary(ctx, f.tenA)
	require.NoError(t, err)
	assert.Equal(t, int64(3), summary.Total)
	assert.Equal(t, int64(1), summary.Inactive)
	assert.Equal(t, int64(1), summary.ByCategory["joint_tenancy"])
}
