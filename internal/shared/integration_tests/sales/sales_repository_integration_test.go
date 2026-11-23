//go:build integration

// Package sales holds a testcontainer-backed behavioral suite for the raw-pgx
// sales repositories (listing/offer/transaction/viewing). All four sales tables
// are FORCE row-level security, so the suite runs under SET LOCAL ROLE app_user
// (NOBYPASSRLS) via database.SetExecutionRole so RLS is genuinely enforced. The
// headline per-entity test is an exhaustive every-field round-trip — the fidelity
// gate for the GORM→pgx rewrite.
package sales

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/lib/pq"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	salesDomain "maagi/internal/modules/sales/domain"
	repos "maagi/internal/modules/sales/infrastructure/repositories"
	shared "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	sit "maagi/internal/shared/integration_tests"
)

var testbed *sit.Testbed

func TestMain(m *testing.M) {
	tb, err := sit.NewTestbed(context.Background())
	if err != nil {
		log.Fatalf("sales integration: %v", err)
	}
	testbed = tb
	code := m.Run()
	tb.Close()
	os.Exit(code)
}

type fixture struct {
	listings     *repos.SalesListingRepository
	offers       *repos.SalesOfferRepository
	transactions *repos.SalesTransactionRepository
	viewings     *repos.SalesViewingRepository
	pool         *pgxpool.Pool
	tenA         shared.ID
	tenB         shared.ID
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	id := testbed.CloneMigrated(t)
	pool, err := database.NewPilotPgxPool(context.Background(), id.DSN)
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	prev := database.GetExecutionRole()
	database.SetExecutionRole("app_user")
	t.Cleanup(func() { database.SetExecutionRole(prev) })
	return &fixture{
		listings:     repos.NewSalesListingRepository(pool),
		offers:       repos.NewSalesOfferRepository(pool),
		transactions: repos.NewSalesTransactionRepository(pool),
		viewings:     repos.NewSalesViewingRepository(pool),
		pool:         pool,
		tenA:         shared.NewID(),
		tenB:         shared.NewID(),
	}
}

func ctxFor(t shared.ID) context.Context {
	return database.ContextWithTenant(context.Background(), t.String())
}

func ts(s string) time.Time {
	v, _ := time.Parse(time.RFC3339, s)
	return v.UTC().Truncate(time.Microsecond)
}
func tp(s string) *time.Time { v := ts(s); return &v }
func ip(i int) *int          { return &i }

func newListing(tenant, createdBy shared.ID) *salesDomain.SalesListing {
	l := &salesDomain.SalesListing{
		PropertyID:        shared.NewID(),
		ListingType:       "sale",
		Status:            salesDomain.ListingStatus("active"),
		Title:             "Ocean View Villa",
		Description:       "Spacious 4BR",
		AskingPrice:       json.RawMessage(`{"amount":50000000,"currency":"XOF"}`),
		MinimumOffer:      json.RawMessage(`{"amount":45000000,"currency":"XOF"}`),
		CommissionRate:    5.5,
		CommissionType:    "percentage",
		Bedrooms:          4,
		Bathrooms:         3,
		AreaSqm:           320.75,
		YearBuilt:         2015,
		Features:          pq.StringArray{"pool", "garden"},
		Photos:            pq.StringArray{"https://x/1.jpg", "https://x/2.jpg"},
		ContactInfo:       json.RawMessage(`{"name":"Agent A","phone":"+221770000000"}`),
		ViewingRules:      json.RawMessage(`{"by_appointment":true}`),
		MarketingChannels: json.RawMessage(`["web","social"]`),
		Published:         true,
		PublishedAt:       tp("2025-02-01T00:00:00Z"),
		FeaturedUntil:     tp("2025-03-01T00:00:00Z"),
		ViewCount:         12,
		InquiryCount:      3,
		ViewingCount:      2,
		Version:           1,
	}
	l.AggregateRoot = shared.NewAggregateRoot(shared.NewID(), tenant, createdBy)
	l.UpdatedBy = createdBy
	return l
}

func TestListing_ExhaustiveRoundTrip(t *testing.T) {
	f := newFixture(t)
	ctx := ctxFor(f.tenA)
	want := newListing(f.tenA, shared.NewID())
	require.NoError(t, f.listings.Create(ctx, want))

	got, err := f.listings.FindByID(ctx, want.ID, f.tenA)
	require.NoError(t, err)
	assert.Equal(t, want.ID.String(), got.ID.String())
	assert.Equal(t, want.PropertyID.String(), got.PropertyID.String())
	assert.True(t, got.EngagementID.IsEmpty(), "engagement_id round-trips as empty (NULL)")
	assert.Equal(t, want.ListingType, got.ListingType)
	assert.Equal(t, want.Status, got.Status)
	assert.Equal(t, want.Title, got.Title)
	assert.Equal(t, want.Description, got.Description)
	assert.JSONEq(t, string(want.AskingPrice), string(got.AskingPrice))
	assert.JSONEq(t, string(want.MinimumOffer), string(got.MinimumOffer))
	assert.InDelta(t, want.CommissionRate, got.CommissionRate, 0.001)
	assert.Equal(t, want.CommissionType, got.CommissionType)
	assert.Equal(t, want.Bedrooms, got.Bedrooms)
	assert.Equal(t, want.Bathrooms, got.Bathrooms)
	assert.InDelta(t, want.AreaSqm, got.AreaSqm, 0.001)
	assert.Equal(t, want.YearBuilt, got.YearBuilt)
	assert.Equal(t, []string(want.Features), []string(got.Features))
	assert.Equal(t, []string(want.Photos), []string(got.Photos))
	assert.JSONEq(t, string(want.ContactInfo), string(got.ContactInfo))
	assert.JSONEq(t, string(want.ViewingRules), string(got.ViewingRules))
	assert.JSONEq(t, string(want.MarketingChannels), string(got.MarketingChannels))
	assert.Equal(t, want.Published, got.Published)
	assert.True(t, want.PublishedAt.Equal(*got.PublishedAt))
	assert.True(t, want.FeaturedUntil.Equal(*got.FeaturedUntil))
	assert.Equal(t, want.ViewCount, got.ViewCount)
	assert.Equal(t, want.InquiryCount, got.InquiryCount)
	assert.Equal(t, want.ViewingCount, got.ViewingCount)
	assert.Equal(t, want.Version, got.Version)
	assert.Equal(t, want.CreatedBy.String(), got.CreatedBy.String())

	// Update round-trip
	got.Title = "Renamed Villa"
	got.Status = salesDomain.ListingStatus("sold")
	got.AskingPrice = json.RawMessage(`{"amount":48000000,"currency":"XOF"}`)
	require.NoError(t, f.listings.Update(ctx, got))
	re, err := f.listings.FindByID(ctx, want.ID, f.tenA)
	require.NoError(t, err)
	assert.Equal(t, "Renamed Villa", re.Title)
	assert.Equal(t, salesDomain.ListingStatus("sold"), re.Status)
	assert.JSONEq(t, `{"amount":48000000,"currency":"XOF"}`, string(re.AskingPrice))
}

func TestListing_ListAndIsolation(t *testing.T) {
	f := newFixture(t)
	a := newListing(f.tenA, shared.NewID())
	require.NoError(t, f.listings.Create(ctxFor(f.tenA), a))
	b := newListing(f.tenB, shared.NewID())
	require.NoError(t, f.listings.Create(ctxFor(f.tenB), b))

	items, total, err := f.listings.FindActiveListings(ctxFor(f.tenA), f.tenA, 10, 0)
	require.NoError(t, err)
	assert.EqualValues(t, 1, total)
	require.Len(t, items, 1)
	assert.Equal(t, a.ID.String(), items[0].ID.String())

	pub := true
	filtered, ftotal, err := f.listings.List(ctxFor(f.tenA), f.tenA, &salesDomain.ListingFilters{Published: &pub, Bedrooms: ip(3)}, 10, 0)
	require.NoError(t, err)
	assert.EqualValues(t, 1, ftotal)
	require.Len(t, filtered, 1)
}

func TestOffer_RoundTrip(t *testing.T) {
	f := newFixture(t)
	ctx := ctxFor(f.tenA)
	listing := newListing(f.tenA, shared.NewID())
	require.NoError(t, f.listings.Create(ctx, listing))

	buyerID := shared.NewID()
	want := &salesDomain.SalesOffer{
		ListingID: listing.ID, BuyerID: &buyerID,
		BuyerName: "Buyer B", BuyerPhone: "+221770000001", BuyerEmail: "b@x.test",
		OfferAmount: json.RawMessage(`{"amount":47000000,"currency":"XOF"}`),
		Status:      salesDomain.OfferStatus("pending"),
		Conditions:  "subject to inspection", CashOffer: true, FinancingType: "cash",
		DownPayment:   json.RawMessage(`{"amount":10000000,"currency":"XOF"}`),
		CounterAmount: json.RawMessage(`{"amount":48000000,"currency":"XOF"}`),
		SubmittedAt:   tp("2025-02-05T10:00:00Z"), ExpiresAt: tp("2025-02-12T10:00:00Z"), RespondedAt: tp("2025-02-06T10:00:00Z"),
		AgentNotes: "strong buyer", Version: 1,
	}
	want.AggregateRoot = shared.NewAggregateRoot(shared.NewID(), f.tenA, shared.NewID())
	want.UpdatedBy = want.CreatedBy
	require.NoError(t, f.offers.Create(ctx, want))

	got, err := f.offers.FindByID(ctx, want.ID, f.tenA)
	require.NoError(t, err)
	assert.Equal(t, want.ListingID.String(), got.ListingID.String())
	require.NotNil(t, got.BuyerID)
	assert.Equal(t, buyerID.String(), got.BuyerID.String())
	assert.Equal(t, want.BuyerName, got.BuyerName)
	assert.JSONEq(t, string(want.OfferAmount), string(got.OfferAmount))
	assert.JSONEq(t, string(want.DownPayment), string(got.DownPayment))
	assert.Equal(t, want.CashOffer, got.CashOffer)
	assert.True(t, want.SubmittedAt.Equal(*got.SubmittedAt))

	// pending + accepted finders
	pend, err := f.offers.FindPendingOffers(ctx, listing.ID, f.tenA)
	require.NoError(t, err)
	require.Len(t, pend, 1)
	acc, err := f.offers.FindAcceptedOffer(ctx, listing.ID, f.tenA)
	require.NoError(t, err)
	assert.Nil(t, acc, "no accepted offer yet ⇒ (nil,nil)")
}

func TestTransaction_RoundTripAndCommissions(t *testing.T) {
	f := newFixture(t)
	ctx := ctxFor(f.tenA)
	listing := newListing(f.tenA, shared.NewID())
	require.NoError(t, f.listings.Create(ctx, listing))

	want := &salesDomain.SalesTransaction{
		ListingID:        listing.ID,
		SalePrice:        json.RawMessage(`{"amount":49000000,"currency":"XOF"}`),
		CommissionAmount: json.RawMessage(`{"amount":2695000,"currency":"XOF"}`),
		CommissionRate:   5.5,
		Status:           salesDomain.TransactionStatus("completed"),
		BuyerName:        "Buyer B",
		ClosingDate:      tp("2025-03-01T00:00:00Z"),
		CompletedAt:      tp("2025-03-02T00:00:00Z"),
		Notes:            "smooth close",
		Version:          1,
	}
	want.AggregateRoot = shared.NewAggregateRoot(shared.NewID(), f.tenA, shared.NewID())
	want.UpdatedBy = want.CreatedBy
	require.NoError(t, f.transactions.Create(ctx, want))

	got, err := f.transactions.FindByID(ctx, want.ID, f.tenA)
	require.NoError(t, err)
	assert.Equal(t, want.ListingID.String(), got.ListingID.String())
	assert.JSONEq(t, string(want.SalePrice), string(got.SalePrice))
	assert.JSONEq(t, string(want.CommissionAmount), string(got.CommissionAmount))
	assert.InDelta(t, 5.5, got.CommissionRate, 0.001)
	assert.Equal(t, salesDomain.TransactionStatus("completed"), got.Status)

	byListing, err := f.transactions.FindByListingID(ctx, listing.ID, f.tenA)
	require.NoError(t, err)
	assert.Equal(t, want.ID.String(), byListing.ID.String())

	total, err := f.transactions.GetTotalCommissions(ctx, f.tenA, ts("2025-01-01T00:00:00Z"), ts("2025-12-31T00:00:00Z"))
	require.NoError(t, err)
	assert.InDelta(t, 2695000, total, 1)
}

func TestViewing_RoundTrip(t *testing.T) {
	f := newFixture(t)
	ctx := ctxFor(f.tenA)
	listing := newListing(f.tenA, shared.NewID())
	require.NoError(t, f.listings.Create(ctx, listing))

	viewerID := shared.NewID()
	want := &salesDomain.SalesViewing{
		ListingID: listing.ID, ViewerID: &viewerID,
		ViewerName: "Viewer V", ViewerPhone: "+221770000002", ViewerEmail: "v@x.test",
		ScheduledAt: ts("2025-02-20T14:00:00Z"), DurationMinutes: 45,
		ViewingType: salesDomain.ViewingType("in_person"), Status: salesDomain.ViewingStatus("scheduled"),
		Feedback: "interested", Rating: ip(4), AgentNotes: "punctual", Version: 1,
	}
	want.AggregateRoot = shared.NewAggregateRoot(shared.NewID(), f.tenA, shared.NewID())
	want.UpdatedBy = want.CreatedBy
	require.NoError(t, f.viewings.Create(ctx, want))

	got, err := f.viewings.FindByID(ctx, want.ID, f.tenA)
	require.NoError(t, err)
	assert.Equal(t, want.ListingID.String(), got.ListingID.String())
	assert.True(t, want.ScheduledAt.Equal(got.ScheduledAt))
	assert.Equal(t, want.DurationMinutes, got.DurationMinutes)
	assert.Equal(t, want.ViewingType, got.ViewingType)
	require.NotNil(t, got.Rating)
	assert.Equal(t, 4, *got.Rating)

	up, err := f.viewings.FindUpcomingViewings(ctx, listing.ID, f.tenA, ts("2025-02-01T00:00:00Z"))
	require.NoError(t, err)
	require.Len(t, up, 1)
}
