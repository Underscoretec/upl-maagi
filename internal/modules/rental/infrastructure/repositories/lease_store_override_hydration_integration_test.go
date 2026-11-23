//go:build integration

package repositories

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/customizations"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	sharedRepos "maagi/internal/shared/infrastructure/repositories"
)

// StoreOverrideHydrationIntegrationTestSuite covers the L3 reader after CFG.C3.5 dropped
// rental.leases.settings: a lease's per-lease override comes SOLELY from the centralized store
// (config.entity_configs), hydrated onto l.Settings.PaymentProfile as a sparse DELTA (only the fields that
// differ from the inherited default). Non-delta fields stay zero at the repo layer and are filled by the
// downstream non-zero-wins resolver — so consumers must resolve, never read the sparse profile directly.
type StoreOverrideHydrationIntegrationTestSuite struct {
	suite.Suite
	IntegrationTestSuite
	repo  rentalDomain.LeaseRepository // store hydration is unconditional post-C3.5
	store *sharedRepos.PostgresEntityConfigStore
}

func (suite *StoreOverrideHydrationIntegrationTestSuite) SetupSuite() {
	suite.IntegrationTestSuite.SetupSuite(suite.T())
	suite.repo = NewLeaseRepository(suite.Pool)
	suite.store = sharedRepos.NewPostgresEntityConfigStore(suite.Pool)
	suite.IntegrationTestSuite.Ctx = database.ContextWithTenant(context.Background(), suite.TenantID.String())
}

func (suite *StoreOverrideHydrationIntegrationTestSuite) TearDownSuite() {
	suite.IntegrationTestSuite.TearDownSuite(suite.T())
}

func (suite *StoreOverrideHydrationIntegrationTestSuite) SetupTest() {
	suite.IntegrationTestSuite.SetupTest(suite.T())
}

// seedLease creates a bare lease (no L3 override). Post-C3.5 the settings column is gone, so the lease
// carries no override until one is written to the store.
func (suite *StoreOverrideHydrationIntegrationTestSuite) seedLease() *rentalDomain.Lease {
	lease, err := suite.mkLease(domain.NewID(), domain.NewID(), suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)
	require.NoError(suite.T(), suite.repo.Create(suite.Ctx, lease))
	return lease
}

// writeStoreDelta writes pp as the DELTA of pp against the platform default (config consolidation A) into
// config.entity_configs — exactly as the lease_crud → store sync does.
func (suite *StoreOverrideHydrationIntegrationTestSuite) writeStoreDelta(leaseID domain.ID, pp rentalDomain.PaymentProfile) {
	ref := customizations.EntityRef{TenantID: suite.TenantID, Type: "lease", ID: leaseID}
	writes := rentalDomain.PaymentProfileDeltaWrites(pp, rentalDomain.DefaultPaymentProfile())
	require.NoError(suite.T(), suite.store.ApplyEntityOverrides(suite.Ctx, ref, &suite.UserID, "test seed", writes))
}

// TestStoreDeltaHydratedIntoSettings: a store delta is hydrated onto the read lease's PaymentProfile (the
// overridden field wins); non-delta fields are left zero (the resolver fills them downstream).
func (suite *StoreOverrideHydrationIntegrationTestSuite) TestStoreDeltaHydratedIntoSettings() {
	lease := suite.seedLease()
	// Only basis differs from the default (advance → arrears) → a single-key delta.
	pp := rentalDomain.DefaultPaymentProfile()
	pp.Basis = rentalDomain.BillingBasisArrears
	suite.writeStoreDelta(lease.ID, pp)

	got, err := suite.repo.GetByIDWithTenant(suite.Ctx, lease.ID, suite.TenantID)
	require.NoError(suite.T(), err)
	require.NotNil(suite.T(), got.Settings)
	require.NotNil(suite.T(), got.Settings.PaymentProfile)
	assert.Equal(suite.T(), rentalDomain.BillingBasisArrears, got.Settings.PaymentProfile.Basis,
		"store delta hydrated onto the read lease")
}

// TestOverlayAcrossReadPaths checks the store overlay reaches every read choke point (enriched list, base
// multi-row, single-row+parties), not just GetByIDWithTenant.
func (suite *StoreOverrideHydrationIntegrationTestSuite) TestOverlayAcrossReadPaths() {
	lease := suite.seedLease()
	pp := rentalDomain.DefaultPaymentProfile()
	pp.Basis = rentalDomain.BillingBasisArrears
	suite.writeStoreDelta(lease.ID, pp)

	listed, err := suite.repo.ListWithFilters(suite.Ctx, suite.TenantID, nil, 0, 10)
	require.NoError(suite.T(), err)
	require.Len(suite.T(), listed, 1)
	require.NotNil(suite.T(), listed[0].Settings)
	require.NotNil(suite.T(), listed[0].Settings.PaymentProfile)
	assert.Equal(suite.T(), rentalDomain.BillingBasisArrears, listed[0].Settings.PaymentProfile.Basis)

	drafts, err := suite.repo.FindByStatus(suite.Ctx, rentalDomain.LeaseStatusDraft, suite.TenantID)
	require.NoError(suite.T(), err)
	require.Len(suite.T(), drafts, 1)
	require.NotNil(suite.T(), drafts[0].Settings)
	require.NotNil(suite.T(), drafts[0].Settings.PaymentProfile)
	assert.Equal(suite.T(), rentalDomain.BillingBasisArrears, drafts[0].Settings.PaymentProfile.Basis)

	byID, err := suite.repo.GetByID(suite.Ctx, lease.ID)
	require.NoError(suite.T(), err)
	require.NotNil(suite.T(), byID.Settings)
	require.NotNil(suite.T(), byID.Settings.PaymentProfile)
	assert.Equal(suite.T(), rentalDomain.BillingBasisArrears, byID.Settings.PaymentProfile.Basis)
}

// TestNoStoreRow_InheritsNilSettings: a lease with no store row has NO L3 override — Settings stays nil, so
// the resolver yields L0→L2 (a default-matching lease is never silently given an empty profile).
func (suite *StoreOverrideHydrationIntegrationTestSuite) TestNoStoreRow_InheritsNilSettings() {
	lease := suite.seedLease()

	got, err := suite.repo.GetByIDWithTenant(suite.Ctx, lease.ID, suite.TenantID)
	require.NoError(suite.T(), err)
	if got.Settings != nil && got.Settings.PaymentProfile != nil {
		suite.T().Errorf("a lease with no store row must have no hydrated PaymentProfile (inherit), got %+v",
			*got.Settings.PaymentProfile)
	}
}

// TestDelete_RemovesStoreRow: deleting a lease removes its config.entity_configs override row (no orphan).
func (suite *StoreOverrideHydrationIntegrationTestSuite) TestDelete_RemovesStoreRow() {
	lease := suite.seedLease()
	pp := rentalDomain.DefaultPaymentProfile()
	pp.Basis = rentalDomain.BillingBasisArrears
	suite.writeStoreDelta(lease.ID, pp)

	ref := customizations.EntityRef{TenantID: suite.TenantID, Type: "lease", ID: lease.ID}
	before, err := suite.store.GetEntityOverrides(suite.Ctx, ref)
	require.NoError(suite.T(), err)
	require.NotEmpty(suite.T(), before.Overrides, "store row must exist before delete")

	require.NoError(suite.T(), suite.repo.Delete(suite.Ctx, lease.ID))

	after, err := suite.store.GetEntityOverrides(suite.Ctx, ref)
	require.NoError(suite.T(), err)
	assert.Empty(suite.T(), after.Overrides, "lease delete must remove the store override row (no orphan)")
}

func TestStoreOverrideHydrationIntegrationTestSuite(t *testing.T) {
	suite.Run(t, new(StoreOverrideHydrationIntegrationTestSuite))
}
