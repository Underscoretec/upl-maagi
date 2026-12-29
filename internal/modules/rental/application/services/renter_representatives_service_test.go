package services

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
)

// memoryRenterPartyRoles keeps renter representatives for the service tests (no mirror).
type memoryRenterPartyRoles struct {
	roles []rentalDomain.RenterPartyRole
}

func (m *memoryRenterPartyRoles) List(_ context.Context, _, _ domain.ID) ([]rentalDomain.RenterPartyRole, error) {
	return append([]rentalDomain.RenterPartyRole(nil), m.roles...), nil
}
func (m *memoryRenterPartyRoles) Get(_ context.Context, _, _, id domain.ID) (*rentalDomain.RenterPartyRole, error) {
	for i := range m.roles {
		if m.roles[i].ID == id {
			r := m.roles[i]
			return &r, nil
		}
	}
	return nil, nil
}
func (m *memoryRenterPartyRoles) Create(_ context.Context, r *rentalDomain.RenterPartyRole, _ domain.ID, _ string) error {
	r.ID = domain.NewID()
	m.roles = append(m.roles, *r)
	return nil
}
func (m *memoryRenterPartyRoles) Update(_ context.Context, r *rentalDomain.RenterPartyRole, _ domain.ID, _ string) error {
	for i := range m.roles {
		if m.roles[i].ID == r.ID {
			m.roles[i] = *r
		}
	}
	return nil
}
func (m *memoryRenterPartyRoles) Delete(_ context.Context, _, _, _, _ domain.ID, _ string) error {
	return nil
}

func TestSyncFromContactPerson(t *testing.T) {
	ctx, user := context.Background(), domain.NewID()
	name, title := "  Jean  Kouassi ", "mr"

	// A new organisation: its contact person becomes its primary legal representative and contact.
	repo := &memoryRenterPartyRoles{}
	svc := NewRenterRepresentativesService(repo, nil)
	company := &rentalDomain.Renter{RenterType: rentalDomain.RenterTypeCompany, ContactPersonName: &name, Salutation: &title}
	company.ID, company.TenantID = domain.NewID(), domain.NewID()
	require.NoError(t, svc.SyncFromContactPerson(ctx, company, user, true))
	require.Len(t, repo.roles, 2)
	assert.Equal(t, rentalDomain.RenterRoleLegalRepresentative, repo.roles[0].Role)
	assert.Equal(t, "Jean Kouassi", repo.roles[0].FullName)
	assert.Equal(t, "mr", repo.roles[0].Salutation)
	assert.Equal(t, rentalDomain.RenterRoleContact, repo.roles[1].Role)

	// An edit renames the legal representative only.
	renamed := "Awa Koné"
	company.ContactPersonName = &renamed
	require.NoError(t, svc.SyncFromContactPerson(ctx, company, user, false))
	require.Len(t, repo.roles, 2)
	assert.Equal(t, "Awa Koné", repo.roles[0].FullName)
	assert.Equal(t, "Jean Kouassi", repo.roles[1].FullName, "the contact keeps its own person")

	// A natural person: the contact person becomes their contact, without their own title.
	repo = &memoryRenterPartyRoles{}
	svc = NewRenterRepresentativesService(repo, nil)
	person := &rentalDomain.Renter{RenterType: rentalDomain.RenterTypeIndividual, ContactPersonName: &name, Salutation: &title}
	person.ID, person.TenantID = domain.NewID(), domain.NewID()
	require.NoError(t, svc.SyncFromContactPerson(ctx, person, user, true))
	require.Len(t, repo.roles, 1)
	assert.Equal(t, rentalDomain.RenterRoleContact, repo.roles[0].Role)
	assert.Equal(t, "", repo.roles[0].Salutation, "a person's salutation is their own")

	// No contact person: nothing changes.
	person.ContactPersonName = nil
	require.NoError(t, svc.SyncFromContactPerson(ctx, person, user, false))
	assert.Len(t, repo.roles, 1)
}
