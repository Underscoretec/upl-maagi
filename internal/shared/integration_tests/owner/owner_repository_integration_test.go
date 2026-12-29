//go:build integration

package owner

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ownerDomain "maagi/internal/modules/owner/domain"
	repos "maagi/internal/modules/owner/infrastructure/repositories"
	shared "maagi/internal/shared/domain"
)

func newOwnerAgg(f *fixture, email string) *ownerDomain.Owner {
	code := "P-TEST1"
	o := &ownerDomain.Owner{
		OwnerType:               "individual",
		FirstName:               "Chinua",
		LastName:                "Achebe",
		Email:                   email,
		Phone:                   "+2250700000000",
		OwnerCode:               &code,
		Status:                  "active",
		VerificationStatus:      "verified",
		IDVerificationStatus:    "pending",
		InvitationStatus:        "none",
		AddressCity:             "Abidjan",
		AddressCountry:          "CI",
		TaxManagementPreference: "agency",
		DefaultCommissionType:   "percentage",
		DefaultCommissionValue:  12.5,
		Metadata:                shared.JSONMap{"source": "integration-test"},
	}
	o.ID = shared.NewID()
	o.TenantID = f.tenA
	o.CreatedBy = shared.NewID()
	o.UpdatedBy = shared.NewID()
	return o
}

func TestOwnerRepo_RoundTripAndLookups(t *testing.T) {
	f := newFixture(t)
	seedTenant(t, f, f.tenA)
	ctx := ctxFor(f.tenA)
	repo := repos.NewOwnerRepository(f.pool)

	want := newOwnerAgg(f, "chinua@test.local")
	require.NoError(t, repo.Create(ctx, want))

	got, err := repo.GetByID(ctx, f.tenA, want.ID)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, want.ID.String(), got.ID.String())
	assert.Equal(t, "Chinua", got.FirstName)
	assert.Equal(t, "Achebe", got.LastName)
	assert.Equal(t, "chinua@test.local", got.Email)
	assert.Equal(t, "individual", got.OwnerType)
	assert.Equal(t, "+2250700000000", got.Phone)
	require.NotNil(t, got.OwnerCode)
	assert.Equal(t, "P-TEST1", *got.OwnerCode)
	assert.Equal(t, "Abidjan", got.AddressCity)
	assert.InDelta(t, 12.5, got.DefaultCommissionValue, 0.001)
	assert.Equal(t, "integration-test", got.Metadata["source"])

	// Lookups
	byEmail, err := repo.GetByEmail(ctx, f.tenA, "chinua@test.local")
	require.NoError(t, err)
	require.NotNil(t, byEmail)
	assert.Equal(t, want.ID.String(), byEmail.ID.String())

	byCode, err := repo.GetByOwnerCode(ctx, f.tenA, "P-TEST1")
	require.NoError(t, err)
	require.NotNil(t, byCode)
	assert.Equal(t, want.ID.String(), byCode.ID.String())

	exists, err := repo.OwnerCodeExists(ctx, f.tenA, "P-TEST1")
	require.NoError(t, err)
	assert.True(t, exists)

	// Missing lookups return (nil, nil) (except GetByID).
	none, err := repo.GetByEmail(ctx, f.tenA, "nobody@test.local")
	require.NoError(t, err)
	assert.Nil(t, none)
}

func TestOwnerRepo_ListSearchUpdateDelete(t *testing.T) {
	f := newFixture(t)
	seedTenant(t, f, f.tenA)
	ctx := ctxFor(f.tenA)
	repo := repos.NewOwnerRepository(f.pool)

	a := newOwnerAgg(f, "ada@test.local")
	a.FirstName, a.LastName = "Ada", "Lovelace"
	b := newOwnerAgg(f, "grace@test.local")
	b.FirstName, b.LastName, b.OwnerCode = "Grace", "Hopper", nil
	require.NoError(t, repo.Create(ctx, a))
	require.NoError(t, repo.Create(ctx, b))

	// List
	page, err := repo.List(ctx, f.tenA, ownerDomain.OwnerFilters{Page: 1, Limit: 10})
	require.NoError(t, err)
	assert.GreaterOrEqual(t, page.Total, int64(2))

	// Search by name (List lowercases the term; concatenated name variants match)
	searched, err := repo.List(ctx, f.tenA, ownerDomain.OwnerFilters{Search: "lovelace", Page: 1, Limit: 10})
	require.NoError(t, err)
	require.GreaterOrEqual(t, len(searched.Owners), 1)
	found := false
	for _, o := range searched.Owners {
		if o.ID.String() == a.ID.String() {
			found = true
		}
	}
	assert.True(t, found, "search should surface Ada Lovelace")

	// Update (the postal address round-trips through the writer and the readers)
	a.FirstName = "Augusta"
	a.PostalAddress = &shared.PostalAddress{Fields: map[string]string{"zone": "08", "box": "2422", "city": "Abidjan"}, Line: "08 BP 2422 Abidjan 08"}
	require.NoError(t, repo.Update(ctx, a))
	got, err := repo.GetByID(ctx, f.tenA, a.ID)
	require.NoError(t, err)
	require.NotNil(t, got.PostalAddress)
	assert.Equal(t, "08 BP 2422 Abidjan 08", got.PostalAddress.Line)
	assert.Equal(t, "2422", got.PostalAddress.Fields["box"])
	listed, err := repo.List(ctx, f.tenA, ownerDomain.OwnerFilters{Search: "augusta", Page: 1, Limit: 10})
	require.NoError(t, err)
	require.NotEmpty(t, listed.Owners)
	require.NotNil(t, listed.Owners[0].PostalAddress, "the list reader reads it too")
	assert.Equal(t, "Augusta", got.FirstName)

	// Soft delete (status 'deleted' and the deletion time in deleted_at) → excluded from reads
	require.NoError(t, repo.Delete(ctx, f.tenA, a.ID))
	var deletedAtSet bool
	require.NoError(t, f.pool.QueryRow(context.Background(),
		`SELECT deleted_at IS NOT NULL FROM owner.owners WHERE id = $1`, a.ID.UUID()).Scan(&deletedAtSet))
	assert.True(t, deletedAtSet, "a deleted owner has its deletion time")
	assert.Error(t, repo.Delete(ctx, f.tenA, a.ID), "deleting it again finds nothing")
	_, err = repo.GetByID(ctx, f.tenA, a.ID)
	assert.Error(t, err, "GetByID on a deleted owner errors (not found)")
	gone, err := repo.GetByEmail(ctx, f.tenA, "ada@test.local")
	require.NoError(t, err)
	assert.Nil(t, gone)
}

func TestOwnerRepo_PropertyOwnershipDelegation(t *testing.T) {
	f := newFixture(t)
	seedTenant(t, f, f.tenA)
	ctx := ctxFor(f.tenA)
	repo := repos.NewOwnerRepository(f.pool)

	owner := newOwnerAgg(f, "prop@test.local")
	require.NoError(t, repo.Create(ctx, owner))

	po := &ownerDomain.PropertyOwner{
		OwnerID:             owner.ID,
		PropertyID:          shared.NewID(),
		OwnershipType:       ownerDomain.OwnershipTypeFull,
		OwnershipPercentage: 100,
		AcquisitionDate:     ts("2026-01-01T00:00:00Z"),
		IsPrimary:           true,
		Active:              true,
	}
	po.ID = shared.NewID()
	po.TenantID = f.tenA
	po.CreatedBy = shared.NewID()
	po.UpdatedBy = shared.NewID()
	require.NoError(t, repo.CreatePropertyOwnership(ctx, po))

	list, err := repo.GetPropertyOwnerships(ctx, f.tenA, owner.ID)
	require.NoError(t, err)
	require.Len(t, list, 1)
	assert.Equal(t, po.PropertyID.String(), list[0].PropertyID.String())
	assert.InDelta(t, 100, list[0].OwnershipPercentage, 0.001)
}

func TestOwnerRepo_RetiredPathsReturnErrNotSupported(t *testing.T) {
	f := newFixture(t)
	ctx := ctxFor(f.tenA)
	repo := repos.NewOwnerRepository(f.pool)
	id := shared.NewID()

	assert.ErrorIs(t, repo.CreateBankAccount(ctx, &ownerDomain.BankAccount{}), ownerDomain.ErrNotSupported)
	_, err := repo.GetBankAccounts(ctx, f.tenA, id)
	assert.ErrorIs(t, err, ownerDomain.ErrNotSupported)
	assert.ErrorIs(t, repo.SetPrimaryBankAccount(ctx, f.tenA, id, id), ownerDomain.ErrNotSupported)

	_, err = repo.GetInsurances(ctx, f.tenA, id)
	assert.ErrorIs(t, err, ownerDomain.ErrNotSupported)
	assert.ErrorIs(t, repo.CreateInsurance(ctx, &ownerDomain.Insurance{}), ownerDomain.ErrNotSupported)

	_, err = repo.GetDocuments(ctx, f.tenA, id, "")
	assert.ErrorIs(t, err, ownerDomain.ErrNotSupported)
	assert.ErrorIs(t, repo.CreateDocument(ctx, &ownerDomain.Document{}), ownerDomain.ErrNotSupported)

	// sanity: errors.Is works through the typed sentinel
	assert.True(t, errors.Is(ownerDomain.ErrNotSupported, ownerDomain.ErrNotSupported))
}
