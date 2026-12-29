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

func managerMirror(t *testing.T, f *fixture, ownerID shared.ID) (name, salutation string) {
	t.Helper()
	require.NoError(t, f.pool.QueryRow(context.Background(),
		`SELECT COALESCE(manager_name, ''), COALESCE(manager_salutation, '') FROM owner.owners WHERE id = $1`, ownerID.UUID()).Scan(&name, &salutation))
	return name, salutation
}

// Representatives: one active primary per role, the owner's manager mirror follows the primary legal
// representative, and another agency sees nothing (row-level security).
func TestOwnerPartyRoles_PrimaryMirrorAndTenantIsolation(t *testing.T) {
	f := newFixture(t)
	seedTenant(t, f, f.tenA)
	seedTenant(t, f, f.tenB)
	ctx := ctxFor(f.tenA)
	repo := repos.NewSqlcPartyRoleRepository(f.pool)
	owner := seedOwner(t, f, f.tenA, "", "", "SCI Les Palmiers", "sci@example.test", "company")
	user := shared.NewID()

	first := &ownerDomain.PartyRole{TenantID: f.tenA, OwnerID: owner, Role: ownerDomain.RoleLegalRepresentative, FullName: "Jean Kouassi", Salutation: "mr", IsPrimary: true, Capacity: "gerant"}
	first.Normalize()
	require.NoError(t, repo.Create(ctx, first, user, ownerDomain.RoleLegalRepresentative))
	stored, err := repo.Get(ctx, f.tenA, owner, first.ID)
	require.NoError(t, err)
	assert.Equal(t, "gerant", stored.Capacity, "the capacity is stored")
	name, sal := managerMirror(t, f, owner)
	assert.Equal(t, "Jean Kouassi", name, "the manager mirrors the primary legal representative")
	assert.Equal(t, "mr", sal)

	second := &ownerDomain.PartyRole{TenantID: f.tenA, OwnerID: owner, Role: ownerDomain.RoleLegalRepresentative, FullName: "Awa Koné", Salutation: "mrs", IsPrimary: true}
	second.Normalize()
	require.NoError(t, repo.Create(ctx, second, user, ownerDomain.RoleLegalRepresentative))
	got, err := repo.Get(ctx, f.tenA, owner, first.ID)
	require.NoError(t, err)
	assert.False(t, got.IsPrimary, "the previous primary steps down")
	name, _ = managerMirror(t, f, owner)
	assert.Equal(t, "Awa Koné", name)

	signatory := &ownerDomain.PartyRole{TenantID: f.tenA, OwnerID: owner, Role: ownerDomain.RoleAuthorizedSignatory, FullName: "Paul Yao", IsPrimary: true}
	signatory.Normalize()
	require.NoError(t, repo.Create(ctx, signatory, user, ownerDomain.RoleLegalRepresentative))
	name, _ = managerMirror(t, f, owner)
	assert.Equal(t, "Awa Koné", name, "another role never moves the mirror")

	list, err := repo.List(ctx, f.tenA, owner)
	require.NoError(t, err)
	assert.Len(t, list, 3)

	other, err := repo.List(ctxFor(f.tenB), f.tenB, owner)
	require.NoError(t, err)
	assert.Empty(t, other, "another agency sees none")

	require.NoError(t, repo.Delete(ctx, f.tenA, owner, second.ID, user, ownerDomain.RoleLegalRepresentative))
	name, sal = managerMirror(t, f, owner)
	assert.Equal(t, "", name, "no primary legal representative left: the mirror is cleared")
	assert.Equal(t, "", sal)

	var de *shared.DomainError
	require.ErrorAs(t, repo.Delete(ctx, f.tenA, owner, second.ID, user, ownerDomain.RoleLegalRepresentative), &de)
	assert.Equal(t, ownerDomain.ErrCodeRepresentativeNotFound, de.Type)
}
