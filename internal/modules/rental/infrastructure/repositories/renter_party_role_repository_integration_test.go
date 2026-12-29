//go:build integration

package repositories

import (
	"context"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// Renter representatives: one active primary per role, the organisation renter's contact mirror
// (contact_person_name and salutation) follows the primary legal representative, and another agency sees
// nothing (row-level security).
func (suite *LeaseRepositoryIntegrationTestSuite) TestRenterPartyRoles_PrimaryMirrorAndTenantIsolation() {
	t := suite.T()
	renter, err := CreateTestRenterProfile(domain.NewID(), suite.TenantID, suite.UserID)
	require.NoError(t, err)
	company := "Société Les Palmiers"
	renter.RenterType = rentalDomain.RenterTypeCompany
	renter.CompanyName = &company
	renter.PostalAddress = &domain.PostalAddress{Fields: map[string]string{"box": "1234", "city": "Abidjan", "zone": "01"}, Line: "01 BP 1234 Abidjan 01"}
	require.NoError(t, suite.renterRepo.Create(suite.Ctx, renter))
	stored, err := suite.renterRepo.GetByIDWithTenant(suite.Ctx, renter.ID, suite.TenantID)
	require.NoError(t, err)
	require.NotNil(t, stored.PostalAddress, "the postal address is stored with the renter")
	assert.Equal(t, "01 BP 1234 Abidjan 01", stored.PostalAddress.Line)

	mirror := func() (name, title string) {
		require.NoError(t, suite.Pool.QueryRow(context.Background(),
			`SELECT COALESCE(contact_person_name, ''), COALESCE(salutation, '') FROM rental.renters WHERE id = $1`, renter.ID.UUID()).Scan(&name, &title))
		return name, title
	}
	repo := NewRenterPartyRoleRepository(suite.Pool)
	legal := rentalDomain.RenterRoleLegalRepresentative

	first := &rentalDomain.RenterPartyRole{TenantID: suite.TenantID, RenterID: renter.ID, Role: legal, FullName: "Jean Kouassi", Salutation: "mr", IsPrimary: true}
	first.Normalize()
	require.NoError(t, repo.Create(suite.Ctx, first, suite.UserID, legal))
	name, title := mirror()
	assert.Equal(t, "Jean Kouassi", name, "the contact person mirrors the primary legal representative")
	assert.Equal(t, "mr", title, "an organisation's salutation is its representative's title")

	second := &rentalDomain.RenterPartyRole{TenantID: suite.TenantID, RenterID: renter.ID, Role: legal, FullName: "Awa Koné", Salutation: "mrs", IsPrimary: true}
	second.Normalize()
	require.NoError(t, repo.Create(suite.Ctx, second, suite.UserID, legal))
	got, err := repo.Get(suite.Ctx, suite.TenantID, renter.ID, first.ID)
	require.NoError(t, err)
	assert.False(t, got.IsPrimary, "the previous primary steps down")
	name, _ = mirror()
	assert.Equal(t, "Awa Koné", name)

	signatory := &rentalDomain.RenterPartyRole{TenantID: suite.TenantID, RenterID: renter.ID, Role: rentalDomain.RenterRoleAuthorizedSignatory, FullName: "Paul Yao", IsPrimary: true}
	signatory.Normalize()
	require.NoError(t, repo.Create(suite.Ctx, signatory, suite.UserID, legal))
	name, _ = mirror()
	assert.Equal(t, "Awa Koné", name, "another role never moves the mirror")

	list, err := repo.List(suite.Ctx, suite.TenantID, renter.ID)
	require.NoError(t, err)
	assert.Len(t, list, 3)

	otherTenant := domain.NewID()
	other, err := repo.List(database.ContextWithTenant(context.Background(), otherTenant.String()), otherTenant, renter.ID)
	require.NoError(t, err)
	assert.Empty(t, other, "another agency sees none")

	require.NoError(t, repo.Delete(suite.Ctx, suite.TenantID, renter.ID, second.ID, suite.UserID, legal))
	name, title = mirror()
	assert.Equal(t, "", name, "no primary legal representative left: the mirror is cleared")
	assert.Equal(t, "", title)

	var de *domain.DomainError
	require.ErrorAs(t, repo.Delete(suite.Ctx, suite.TenantID, renter.ID, second.ID, suite.UserID, legal), &de)
	assert.Equal(t, rentalDomain.ErrCodeRenterRepresentativeNotFound, de.Type)
}
