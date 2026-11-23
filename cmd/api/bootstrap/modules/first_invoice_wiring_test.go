package modules

// IF-12 / IF-13 — unit coverage for leaseCompositionAdapter.ResolveFirstInvoice
// (the bootstrap glue behind the go-forward First Invoice generator).
//
// IF-12: the adapter must consult the tenant's L1 country-pack payment
// profile (via CountryPackReader.GetPaymentProfileForTenant, narrowed here to
// paymentProfileReader) instead of always passing nil for that layer —
// precedence is platform default (L0) < country pack (L1) < per-lease
// override (L3).
//
// IF-13: the adapter must also resolve the fields FirstInvoiceOnActivation's
// renter_account ensure-step needs (RenterID, PropertyID, OwnerID, UnitID,
// EngagementID, SecurityDeposit, RenterPhone) — sourced from the same
// lease/renter/property rows the billing composition already reads.
//
// docs/BACKLOG.md §A IF-12, IF-13.

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	financialServices "maagi/internal/modules/financial/application/services"
	propertyDomain "maagi/internal/modules/property/domain"
	rentalServices "maagi/internal/modules/rental/application/services"
	rentalDomain "maagi/internal/modules/rental/domain"
	tenantDomain "maagi/internal/modules/tenant/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// ---------------------------------------------------------------------------
// Fakes
// ---------------------------------------------------------------------------

// fakeCountryPackReader is a one-method fake for paymentProfileReader (IF-12).
type fakeCountryPackReader struct {
	snapshot *tenantDomain.PaymentProfileSnapshot
	err      error
	calls    int
}

func (f *fakeCountryPackReader) GetPaymentProfileForTenant(_ context.Context, _ sharedDomain.ID) (*tenantDomain.PaymentProfileSnapshot, error) {
	f.calls++
	return f.snapshot, f.err
}

// fakePropertyReader is a one-method fake for propertyOwnerReader (IF-13).
type fakePropertyReader struct {
	property *propertyDomain.Property
	err      error
	calls    int
}

func (f *fakePropertyReader) FindByID(_ context.Context, _ sharedDomain.ID) (*propertyDomain.Property, error) {
	f.calls++
	return f.property, f.err
}

// ---------------------------------------------------------------------------
// Fixtures
// ---------------------------------------------------------------------------

func newTestLease(t *testing.T, tenantID, renterID, propertyID sharedDomain.ID, billingMode rentalDomain.BillingMode, settings *rentalDomain.LeaseSettings) *rentalDomain.Lease {
	t.Helper()
	rent := sharedDomain.NewMoneyFromMinorUnits(150_000, "XOF")
	deposit := sharedDomain.NewMoneyFromMinorUnits(300_000, "XOF")
	lease, err := rentalDomain.NewLease(
		context.Background(), propertyID, &renterID, tenantID, tenantID,
		rent, deposit,
		time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2027, 9, 1, 0, 0, 0, 0, time.UTC),
		nil, nil, nil,
	)
	require.NoError(t, err)
	lease.BillingMode = billingMode
	lease.Settings = settings
	return lease
}

func newTestRenter(t *testing.T, tenantID sharedDomain.ID, withUser bool) *rentalDomain.Renter {
	t.Helper()
	var userID *sharedDomain.ID
	if withUser {
		id := sharedDomain.NewID()
		userID = &id
	}
	renter, err := rentalDomain.NewRenter(userID, "Jean", "Dupont", "jean@example.com", "+2250708837777", tenantID, sharedDomain.NewID())
	require.NoError(t, err)
	return renter
}

func civPaymentProfileSnapshot() *tenantDomain.PaymentProfileSnapshot {
	prepaid := 2
	return &tenantDomain.PaymentProfileSnapshot{
		Basis:          "advance",
		Frequency:      "monthly",
		DueDay:         1,
		DueDayOverflow: "clamp",
		FirstPayment: tenantDomain.FirstPaymentConfigSnapshot{
			DepositMonths:     2,
			PrepaidRentMonths: &prepaid,
			FeeCodes:          []string{"agency_fee", "registration_fee", "notary_fee"},
		},
	}
}

// newAdapter builds a leaseCompositionAdapter with real mocks/fakes for its
// dependencies; any of the last three may be nil to exercise the "not wired"
// (nil-safe) paths.
func newAdapter(leases *rentalServices.MockLeaseRepository, renters *rentalServices.MockRenterProfileRepository, countryPack *fakeCountryPackReader, properties *fakePropertyReader) *leaseCompositionAdapter {
	a := &leaseCompositionAdapter{
		leases:   leases,
		renters:  renters,
		settings: rentalServices.NewLeaseSettingsResolver(),
	}
	if countryPack != nil {
		a.countryPack = countryPack
	}
	if properties != nil {
		a.properties = properties
	}
	return a
}

// ---------------------------------------------------------------------------
// IF-9 gate: schedule-mode leases must see zero activity from this path
// ---------------------------------------------------------------------------

func TestResolveFirstInvoice_ScheduleModeLease_SkipsEntirely(t *testing.T) {
	tenantID, renterID, propertyID, actorID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	lease := newTestLease(t, tenantID, renterID, propertyID, rentalDomain.BillingModeSchedule, nil)

	leases := &rentalServices.MockLeaseRepository{}
	leases.On("GetByIDWithTenant", mock.Anything, lease.ID, tenantID).Return(lease, nil)
	renters := &rentalServices.MockRenterProfileRepository{}
	countryPack := &fakeCountryPackReader{snapshot: civPaymentProfileSnapshot()}

	a := newAdapter(leases, renters, countryPack, nil)
	in, ok, err := a.ResolveFirstInvoice(context.Background(), lease.ID, tenantID, actorID)

	require.NoError(t, err)
	assert.False(t, ok, "schedule-mode lease must never resolve to a billable First Invoice")
	assert.Equal(t, financialServices.GenerateFirstInvoiceInput{}, in)
	renters.AssertNotCalled(t, "GetByIDWithTenant", mock.Anything, mock.Anything, mock.Anything)
	assert.Zero(t, countryPack.calls, "country-pack must not even be consulted for a schedule-mode lease")
}

// ---------------------------------------------------------------------------
// A user-less renter is still billed — the renter-profile id is a valid client
// ---------------------------------------------------------------------------

func TestResolveFirstInvoice_RenterHasNoPortalUser_StillBillsWithProfileID(t *testing.T) {
	tenantID, renterID, propertyID, actorID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	lease := newTestLease(t, tenantID, renterID, propertyID, rentalDomain.BillingModeInvoice, nil)
	renter := newTestRenter(t, tenantID, false /* no UserID */)

	leases := &rentalServices.MockLeaseRepository{}
	leases.On("GetByIDWithTenant", mock.Anything, lease.ID, tenantID).Return(lease, nil)
	renters := &rentalServices.MockRenterProfileRepository{}
	renters.On("GetByIDWithTenant", mock.Anything, renterID, tenantID).Return(renter, nil)

	a := newAdapter(leases, renters, nil, nil)
	in, ok, err := a.ResolveFirstInvoice(context.Background(), lease.ID, tenantID, actorID)

	require.NoError(t, err)
	require.True(t, ok, "a user-less renter still has a valid invoice client: the renter-profile id")
	assert.Equal(t, renter.GetID(), in.ClientID, "ClientID is the renter-profile id, independent of any portal login")
}

// ---------------------------------------------------------------------------
// IF-12 — country pack (L1) is actually consulted
// ---------------------------------------------------------------------------

// TestResolveFirstInvoice_NoCountryPackWired_FallsBackToPlatformDefault proves
// the pre-IF-12 baseline still holds when countryPack is nil (not wired):
// deposit=2 (platform), prepaid=1 (cadence-derived for monthly).
func TestResolveFirstInvoice_NoCountryPackWired_FallsBackToPlatformDefault(t *testing.T) {
	tenantID, renterID, propertyID, actorID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	lease := newTestLease(t, tenantID, renterID, propertyID, rentalDomain.BillingModeInvoice, nil)
	renter := newTestRenter(t, tenantID, true)

	leases := &rentalServices.MockLeaseRepository{}
	leases.On("GetByIDWithTenant", mock.Anything, lease.ID, tenantID).Return(lease, nil)
	renters := &rentalServices.MockRenterProfileRepository{}
	renters.On("GetByIDWithTenant", mock.Anything, renterID, tenantID).Return(renter, nil)

	a := newAdapter(leases, renters, nil /* countryPack not wired */, nil)
	in, ok, err := a.ResolveFirstInvoice(context.Background(), lease.ID, tenantID, actorID)

	require.NoError(t, err)
	require.True(t, ok)
	assert.Equal(t, 2, in.DepositMonths, "platform default deposit_months")
	assert.Equal(t, 1, in.PrepaidMonths, "cadence-derived prepaid for monthly with no overrides")
}

// TestResolveFirstInvoice_CountryPackPresent_DrivesPrepaidMonths is the core
// IF-12 proof: a CIV-like country pack sets prepaid_rent_months=2 (the
// cadence-derived default for monthly would otherwise be 1) — the resolved
// composition must reflect the country pack's value, proving L1 is actually
// being read and merged rather than passed as nil.
func TestResolveFirstInvoice_CountryPackPresent_DrivesPrepaidMonths(t *testing.T) {
	tenantID, renterID, propertyID, actorID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	lease := newTestLease(t, tenantID, renterID, propertyID, rentalDomain.BillingModeInvoice, nil)
	renter := newTestRenter(t, tenantID, true)

	leases := &rentalServices.MockLeaseRepository{}
	leases.On("GetByIDWithTenant", mock.Anything, lease.ID, tenantID).Return(lease, nil)
	renters := &rentalServices.MockRenterProfileRepository{}
	renters.On("GetByIDWithTenant", mock.Anything, renterID, tenantID).Return(renter, nil)
	countryPack := &fakeCountryPackReader{snapshot: civPaymentProfileSnapshot()}

	a := newAdapter(leases, renters, countryPack, nil)
	in, ok, err := a.ResolveFirstInvoice(context.Background(), lease.ID, tenantID, actorID)

	require.NoError(t, err)
	require.True(t, ok)
	assert.Equal(t, 1, countryPack.calls, "country pack must be consulted exactly once")
	assert.Equal(t, 2, in.DepositMonths)
	assert.Equal(t, 2, in.PrepaidMonths, "country pack's prepaid_rent_months=2 must win over the cadence-derived default of 1")
}

// TestResolveFirstInvoice_CountryPackLookupError_FallsBackGracefully proves a
// country-pack I/O error never blocks First Invoice generation — it degrades
// to platform default + lease override only, matching CountryPackReader's own
// "no L1 contribution" convention on error elsewhere in the codebase.
func TestResolveFirstInvoice_CountryPackLookupError_FallsBackGracefully(t *testing.T) {
	tenantID, renterID, propertyID, actorID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	lease := newTestLease(t, tenantID, renterID, propertyID, rentalDomain.BillingModeInvoice, nil)
	renter := newTestRenter(t, tenantID, true)

	leases := &rentalServices.MockLeaseRepository{}
	leases.On("GetByIDWithTenant", mock.Anything, lease.ID, tenantID).Return(lease, nil)
	renters := &rentalServices.MockRenterProfileRepository{}
	renters.On("GetByIDWithTenant", mock.Anything, renterID, tenantID).Return(renter, nil)
	countryPack := &fakeCountryPackReader{err: assert.AnError}

	a := newAdapter(leases, renters, countryPack, nil)
	in, ok, err := a.ResolveFirstInvoice(context.Background(), lease.ID, tenantID, actorID)

	require.NoError(t, err, "a country-pack lookup error must not propagate")
	require.True(t, ok)
	assert.Equal(t, 2, in.DepositMonths)
	assert.Equal(t, 1, in.PrepaidMonths, "falls back to cadence-derived default on country-pack error")
}

// TestResolveFirstInvoice_LeaseOverrideTakesPrecedenceOverCountryPack proves
// L3 (lease) > L1 (country pack) > L0 (platform) precedence: the lease sets
// its own prepaid_rent_months, which must win over the country pack's value,
// while fields the lease does NOT override still inherit the country pack.
func TestResolveFirstInvoice_LeaseOverrideTakesPrecedenceOverCountryPack(t *testing.T) {
	tenantID, renterID, propertyID, actorID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	leasePrepaid := 5
	settings := &rentalDomain.LeaseSettings{
		PaymentProfile: &rentalDomain.PaymentProfile{
			FirstPayment: rentalDomain.FirstPaymentConfig{
				PrepaidRentMonths: &leasePrepaid,
			},
		},
	}
	lease := newTestLease(t, tenantID, renterID, propertyID, rentalDomain.BillingModeInvoice, settings)
	renter := newTestRenter(t, tenantID, true)

	leases := &rentalServices.MockLeaseRepository{}
	leases.On("GetByIDWithTenant", mock.Anything, lease.ID, tenantID).Return(lease, nil)
	renters := &rentalServices.MockRenterProfileRepository{}
	renters.On("GetByIDWithTenant", mock.Anything, renterID, tenantID).Return(renter, nil)
	countryPack := &fakeCountryPackReader{snapshot: civPaymentProfileSnapshot()} // deposit=2, prepaid=2

	a := newAdapter(leases, renters, countryPack, nil)
	in, ok, err := a.ResolveFirstInvoice(context.Background(), lease.ID, tenantID, actorID)

	require.NoError(t, err)
	require.True(t, ok)
	assert.Equal(t, 5, in.PrepaidMonths, "lease override (L3) must win over country pack (L1)")
	assert.Equal(t, 2, in.DepositMonths, "deposit_months not overridden at lease level — inherits from country pack")
}

// ---------------------------------------------------------------------------
// IF-13 — renter_account ensure-step fields
// ---------------------------------------------------------------------------

func TestResolveFirstInvoice_PopulatesRenterAccountFields(t *testing.T) {
	tenantID, renterID, propertyID, ownerID, actorID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	unitID := sharedDomain.NewID()
	engagementID := sharedDomain.NewID()
	settings := (*rentalDomain.LeaseSettings)(nil)
	lease := newTestLease(t, tenantID, renterID, propertyID, rentalDomain.BillingModeInvoice, settings)
	lease.UnitID = &unitID
	lease.EngagementID = &engagementID
	renter := newTestRenter(t, tenantID, true)

	leases := &rentalServices.MockLeaseRepository{}
	leases.On("GetByIDWithTenant", mock.Anything, lease.ID, tenantID).Return(lease, nil)
	renters := &rentalServices.MockRenterProfileRepository{}
	renters.On("GetByIDWithTenant", mock.Anything, renterID, tenantID).Return(renter, nil)

	property := &propertyDomain.Property{OwnerID: ownerID}
	properties := &fakePropertyReader{property: property}

	a := newAdapter(leases, renters, nil, properties)
	in, ok, err := a.ResolveFirstInvoice(context.Background(), lease.ID, tenantID, actorID)

	require.NoError(t, err)
	require.True(t, ok)
	assert.Equal(t, renter.GetID(), in.RenterID, "RenterID must be the rental Renter aggregate id, not the portal user id")
	assert.Equal(t, renter.GetID(), in.ClientID, "ClientID is the renter PROFILE id (canonical billing party), independent of portal login")
	assert.Equal(t, in.RenterID, in.ClientID, "ClientID and RenterID now both key on the renter-profile id")
	assert.Equal(t, propertyID, in.PropertyID)
	assert.Equal(t, ownerID, in.OwnerID)
	assert.Equal(t, &unitID, in.UnitID)
	assert.Equal(t, &engagementID, in.EngagementID)
	assert.Equal(t, lease.SecurityDeposit, in.SecurityDeposit)
	assert.Equal(t, renter.Phone, in.RenterPhone)
	assert.Equal(t, 1, properties.calls)
}

// TestResolveFirstInvoice_PropertyLookupFails_LeavesOwnerEmptyNonFatally
// proves a property/owner resolution failure degrades gracefully: the
// composition is still resolved (ok=true, billable), just with an empty
// OwnerID — FirstInvoiceOnActivation's ensure-step is the one that decides
// what to do about a missing owner (IF-13's non-fatal skip), not this
// resolver.
func TestResolveFirstInvoice_PropertyLookupFails_LeavesOwnerEmptyNonFatally(t *testing.T) {
	tenantID, renterID, propertyID, actorID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	lease := newTestLease(t, tenantID, renterID, propertyID, rentalDomain.BillingModeInvoice, nil)
	renter := newTestRenter(t, tenantID, true)

	leases := &rentalServices.MockLeaseRepository{}
	leases.On("GetByIDWithTenant", mock.Anything, lease.ID, tenantID).Return(lease, nil)
	renters := &rentalServices.MockRenterProfileRepository{}
	renters.On("GetByIDWithTenant", mock.Anything, renterID, tenantID).Return(renter, nil)
	properties := &fakePropertyReader{err: assert.AnError}

	a := newAdapter(leases, renters, nil, properties)
	in, ok, err := a.ResolveFirstInvoice(context.Background(), lease.ID, tenantID, actorID)

	require.NoError(t, err)
	require.True(t, ok)
	assert.True(t, in.OwnerID.IsEmpty(), "owner lookup failure must degrade to an empty OwnerID, not an error")
}
