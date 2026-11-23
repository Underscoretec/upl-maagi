package services

// Unit tests for SalesOfferService.AcceptOffer.
//
// Tests verify:
//   - AcceptOffer creates the commission via TransactionService.CreateTransaction
//     with the correct Category, SourceType, and SourceID (the only path).
//   - AcceptOffer fails loud when no TransactionService is wired.
//   - moneyFromRawMessage parses valid and invalid JSON correctly.

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	financialServices "maagi/internal/modules/financial/application/services"
	financialDomain "maagi/internal/modules/financial/domain"
	salesDomain "maagi/internal/modules/sales/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// --------------------------------------------------------------------------
// Stub implementations
// --------------------------------------------------------------------------

// stubOfferRepo implements salesDomain.SalesOfferRepository (minimal stubs).
type stubOfferRepo struct {
	offer       *salesDomain.SalesOffer
	updateCalls int
}

func (r *stubOfferRepo) Create(ctx context.Context, o *salesDomain.SalesOffer) error { return nil }
func (r *stubOfferRepo) Update(ctx context.Context, o *salesDomain.SalesOffer) error {
	r.updateCalls++
	return nil
}
func (r *stubOfferRepo) FindByID(ctx context.Context, id, tenantID sharedDomain.ID) (*salesDomain.SalesOffer, error) {
	return r.offer, nil
}
func (r *stubOfferRepo) FindByListingID(ctx context.Context, listingID, tenantID sharedDomain.ID) ([]*salesDomain.SalesOffer, error) {
	return nil, nil
}
func (r *stubOfferRepo) FindByEngagementID(ctx context.Context, engagementID, tenantID sharedDomain.ID) ([]*salesDomain.SalesOffer, error) {
	return nil, nil
}
func (r *stubOfferRepo) FindPendingOffers(ctx context.Context, listingID, tenantID sharedDomain.ID) ([]*salesDomain.SalesOffer, error) {
	return nil, nil
}
func (r *stubOfferRepo) FindAcceptedOffer(ctx context.Context, listingID, tenantID sharedDomain.ID) (*salesDomain.SalesOffer, error) {
	return nil, nil
}
func (r *stubOfferRepo) List(ctx context.Context, tenantID sharedDomain.ID, filters *salesDomain.OfferFilters, limit, offset int) ([]*salesDomain.SalesOffer, int64, error) {
	return nil, 0, nil
}
func (r *stubOfferRepo) Delete(ctx context.Context, id, tenantID sharedDomain.ID) error { return nil }

// stubListingRepo implements salesDomain.SalesListingRepository.
type stubListingRepo struct {
	listing *salesDomain.SalesListing
}

func (r *stubListingRepo) Create(ctx context.Context, l *salesDomain.SalesListing) error { return nil }
func (r *stubListingRepo) Update(ctx context.Context, l *salesDomain.SalesListing) error { return nil }
func (r *stubListingRepo) FindByID(ctx context.Context, id, tenantID sharedDomain.ID) (*salesDomain.SalesListing, error) {
	return r.listing, nil
}
func (r *stubListingRepo) FindByEngagementID(ctx context.Context, engagementID, tenantID sharedDomain.ID) ([]*salesDomain.SalesListing, error) {
	return nil, nil
}
func (r *stubListingRepo) FindByPropertyID(ctx context.Context, propertyID, tenantID sharedDomain.ID) ([]*salesDomain.SalesListing, error) {
	return nil, nil
}
func (r *stubListingRepo) FindActiveListings(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]*salesDomain.SalesListing, int64, error) {
	return nil, 0, nil
}
func (r *stubListingRepo) List(ctx context.Context, tenantID sharedDomain.ID, filters *salesDomain.ListingFilters, limit, offset int) ([]*salesDomain.SalesListing, int64, error) {
	return nil, 0, nil
}
func (r *stubListingRepo) Delete(ctx context.Context, id, tenantID sharedDomain.ID) error {
	return nil
}

// --------------------------------------------------------------------------
// Test helpers
// --------------------------------------------------------------------------

// makeAcceptableOffer builds an offer in Pending status (the only state from
// which Accept() succeeds) with a valid JSONB offer_amount.
func makeAcceptableOffer(t *testing.T) (*salesDomain.SalesOffer, *salesDomain.SalesListing) {
	t.Helper()
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	listingID := sharedDomain.NewID()
	engagementID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()

	offerAmount, _ := json.Marshal(sharedDomain.Money{Amount: 50000000, Currency: "XOF"})

	offer, err := salesDomain.NewSalesOffer(listingID, engagementID, tenantID, userID, "Buyer A", offerAmount)
	require.NoError(t, err)

	listing := &salesDomain.SalesListing{
		AggregateRoot:  sharedDomain.NewAggregateRoot(listingID, tenantID, userID),
		PropertyID:     propertyID,
		EngagementID:   engagementID,
		Status:         salesDomain.ListingStatusActive,
		Title:          "Test Property",
		CommissionRate: 5.0,
		Published:      true,
	}

	return offer, listing
}

// --------------------------------------------------------------------------
// Tests
// --------------------------------------------------------------------------

// TestAcceptOffer_UsesTransactionService verifies that AcceptOffer creates the
// commission transaction via TransactionService.CreateTransaction with
// Category=sales_commission, SourceType="sales_offer", and SourceID pointing to
// the accepted offer. (altBOverrideForTest substitutes the real service, which
// needs a DB.)
func TestAcceptOffer_UsesTransactionService(t *testing.T) {
	offer, listing := makeAcceptableOffer(t)

	offerRepo := &stubOfferRepo{offer: offer}
	listingRepo := &stubListingRepo{listing: listing}

	svc := NewSalesOfferService(offerRepo, listingRepo)

	// Intercept the routing via the same-package test hook so the test runs
	// without a real TransactionService + database.
	var capturedReq financialServices.CreateTransactionRequest
	var capturedTenantID sharedDomain.ID
	serviceWasCalled := false
	svc.altBOverrideForTest = func(ctx context.Context, req financialServices.CreateTransactionRequest, tenantID sharedDomain.ID) error {
		serviceWasCalled = true
		capturedReq = req
		capturedTenantID = tenantID
		return nil
	}

	tenantID := offer.TenantID
	userID := offer.CreatedBy

	resp, err := svc.AcceptOffer(context.Background(), tenantID, offer.ID, userID)
	require.NoError(t, err)
	require.NotNil(t, resp)

	assert.True(t, serviceWasCalled, "expected TransactionService.CreateTransaction to be called")
	assert.Equal(t, financialDomain.CategorySalesCommission, capturedReq.Category,
		"category must be sales_commission")
	assert.Equal(t, "sales_offer", capturedReq.SourceType,
		"source_type must be 'sales_offer'")
	require.NotNil(t, capturedReq.SourceID, "source_id must not be nil")
	assert.Equal(t, offer.ID, *capturedReq.SourceID,
		"source_id must match the accepted offer's ID")
	assert.Equal(t, tenantID, capturedTenantID, "tenantID must be forwarded correctly")
}

// TestAcceptOffer_ServiceNil_FailsLoud verifies that when no TransactionService
// has been injected (and no test override), AcceptOffer fails loud rather than
// silently skipping the commission transaction.
func TestAcceptOffer_ServiceNil_FailsLoud(t *testing.T) {
	offer, listing := makeAcceptableOffer(t)

	offerRepo := &stubOfferRepo{offer: offer}
	listingRepo := &stubListingRepo{listing: listing}

	svc := NewSalesOfferService(offerRepo, listingRepo)
	// Deliberately DO NOT inject a TransactionService → the nil guard must fire.

	tenantID := offer.TenantID
	userID := offer.CreatedBy

	resp, err := svc.AcceptOffer(context.Background(), tenantID, offer.ID, userID)
	require.Error(t, err)
	require.Nil(t, resp)
	assert.Contains(t, err.Error(), "ledger pipeline is not wired")
}

// --------------------------------------------------------------------------
// moneyFromRawMessage unit tests
// --------------------------------------------------------------------------

func TestMoneyFromRawMessage_ValidMoney(t *testing.T) {
	raw, _ := json.Marshal(sharedDomain.Money{Amount: 75000, Currency: "XOF"})
	m, err := moneyFromRawMessage(raw)
	require.NoError(t, err)
	assert.Equal(t, int64(75000), m.Amount)
	assert.Equal(t, "XOF", m.Currency)
}

func TestMoneyFromRawMessage_EmptyInput(t *testing.T) {
	_, err := moneyFromRawMessage(nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "empty")
}

func TestMoneyFromRawMessage_InvalidJSON(t *testing.T) {
	_, err := moneyFromRawMessage(json.RawMessage("not-json"))
	require.Error(t, err)
}
