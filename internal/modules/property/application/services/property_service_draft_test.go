package services

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	propertyDomain "maagi/internal/modules/property/domain"
	"maagi/internal/shared/domain"
)

func strp(s string) *string   { return &s }
func f64p(f float64) *float64 { return &f }

func TestUpdateProperty_AddressMergesOnlySentFields(t *testing.T) {
	ctx := context.Background()
	repo := new(MockPropertyRepository)
	svc := NewPropertyService(repo, nil, fakeCurrencyResolver{currency: "XOF"})
	tenantID, ownerID, userID := domain.NewID(), domain.NewID(), domain.NewID()
	p, err := propertyDomain.NewProperty("T", "d", propertyDomain.PropertyTypeHouse, domain.Address{
		Street: "1 Old St", City: "Abidjan", District: "Cocody", PostalCode: "225", Country: "CI", Latitude: 5.3, Longitude: -4.0,
	}, ownerID, userID, tenantID)
	require.NoError(t, err)

	repo.On("FindByID", ctx, p.ID).Return(p, nil)
	repo.On("Update", ctx, mock.Anything).Return(nil)

	_, err = svc.UpdateProperty(ctx, p.ID, UpdatePropertyRequest{Address: &AddressPatch{Street: strp("2 New St")}}, userID, tenantID)
	require.NoError(t, err)
	assert.Equal(t, "2 New St", p.Address.Street)
	assert.Equal(t, "Cocody", p.Address.District)
	assert.Equal(t, "225", p.Address.PostalCode)
	assert.Equal(t, 5.3, p.Address.Latitude)
	assert.Equal(t, -4.0, p.Address.Longitude)

	// A coordinate sent as 0 is a real value, not "not sent".
	_, err = svc.UpdateProperty(ctx, p.ID, UpdatePropertyRequest{Address: &AddressPatch{Latitude: f64p(0)}}, userID, tenantID)
	require.NoError(t, err)
	assert.Equal(t, 0.0, p.Address.Latitude)
	assert.Equal(t, -4.0, p.Address.Longitude)
}

func TestUpdateProperty_SetsLandmarkTourAndManager(t *testing.T) {
	ctx := context.Background()
	repo := new(MockPropertyRepository)
	svc := NewPropertyService(repo, nil, fakeCurrencyResolver{currency: "XOF"})
	tenantID, ownerID, userID, managerID := domain.NewID(), domain.NewID(), domain.NewID(), domain.NewID()
	p, _ := propertyDomain.NewProperty("T", "d", propertyDomain.PropertyTypeHouse, domain.Address{Street: "s", City: "c", Country: "x"}, ownerID, userID, tenantID)
	repo.On("FindByID", ctx, p.ID).Return(p, nil)
	repo.On("Update", ctx, mock.Anything).Return(nil)

	_, err := svc.UpdateProperty(ctx, p.ID, UpdatePropertyRequest{
		Landmark: strp("Near the market"), VirtualTourURL: strp("https://tour.example/1"), ManagerID: &managerID,
	}, userID, tenantID)
	require.NoError(t, err)
	assert.Equal(t, "Near the market", p.Landmark)
	assert.Equal(t, "https://tour.example/1", p.VirtualTourURL)
	require.NotNil(t, p.ManagerID)
	assert.Equal(t, managerID, *p.ManagerID)
}

func TestCreateProperty_DraftWithoutOwnerAndCity(t *testing.T) {
	ctx := context.Background()
	repo := new(MockPropertyRepository)
	repo.On("Create", ctx, mock.Anything).Return(nil)
	svc := NewPropertyService(repo, nil, fakeCurrencyResolver{currency: "XOF"})
	tenantID, userID, managerID := domain.NewID(), domain.NewID(), domain.NewID()

	resp, err := svc.CreateProperty(ctx, CreatePropertyRequest{
		Title: "Half done", PropertyType: propertyDomain.PropertyTypeHouse,
		Address: domain.Address{Street: "s"}, Status: propertyDomain.PropertyStatusDraft,
		Landmark: "Behind the church", VirtualTourURL: "https://tour.example/2", ManagerID: &managerID,
	}, userID, tenantID)
	require.NoError(t, err)
	assert.Equal(t, propertyDomain.PropertyStatusDraft, resp.Property.PropertyStatus)
	assert.True(t, resp.Property.OwnerID.IsEmpty())
	assert.Equal(t, "Behind the church", resp.Property.Landmark)
	assert.Equal(t, "https://tour.example/2", resp.Property.VirtualTourURL)
	require.NotNil(t, resp.Property.ManagerID)
}

func TestCreateProperty_NonDraftStillNeedsOwner(t *testing.T) {
	ctx := context.Background()
	svc := NewPropertyService(new(MockPropertyRepository), nil, fakeCurrencyResolver{currency: "XOF"})
	_, err := svc.CreateProperty(ctx, CreatePropertyRequest{
		Title: "No owner", PropertyType: propertyDomain.PropertyTypeHouse, Address: domain.Address{Street: "s"},
	}, domain.NewID(), domain.NewID())
	assert.Error(t, err)
}

func TestCreateProperty_UnknownStatusRefused(t *testing.T) {
	svc := NewPropertyService(new(MockPropertyRepository), nil, fakeCurrencyResolver{currency: "XOF"})
	_, err := svc.CreateProperty(context.Background(), CreatePropertyRequest{
		Title: "x", PropertyType: propertyDomain.PropertyTypeHouse, Address: domain.Address{Street: "s"},
		OwnerID: domain.NewID(), Status: "bogus",
	}, domain.NewID(), domain.NewID())
	assert.Error(t, err)
}
