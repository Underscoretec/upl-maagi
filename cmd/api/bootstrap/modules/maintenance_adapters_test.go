package modules

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	financialDomain "maagi/internal/modules/financial/domain"
	maintenanceDomain "maagi/internal/modules/maintenance/domain"
	"maagi/internal/shared/domain"
)

// ---------------------------------------------------------------------------
// Mock VendorRepository
// ---------------------------------------------------------------------------

// MockVendorRepository is a testify/mock implementation of
// financialDomain.VendorRepository used to exercise contractorVendorSyncAdapter.
type MockVendorRepository struct {
	mock.Mock
}

func (m *MockVendorRepository) Create(ctx context.Context, vendor *financialDomain.Vendor) error {
	args := m.Called(ctx, vendor)
	return args.Error(0)
}

func (m *MockVendorRepository) Update(ctx context.Context, vendor *financialDomain.Vendor) error {
	args := m.Called(ctx, vendor)
	return args.Error(0)
}

func (m *MockVendorRepository) GetByID(ctx context.Context, id, tenantID domain.ID) (*financialDomain.Vendor, error) {
	args := m.Called(ctx, id, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*financialDomain.Vendor), args.Error(1)
}

func (m *MockVendorRepository) List(
	ctx context.Context,
	tenantID domain.ID,
	filter financialDomain.VendorFilter,
	page, limit int,
) ([]*financialDomain.Vendor, int64, error) {
	args := m.Called(ctx, tenantID, filter, page, limit)
	if args.Get(0) == nil {
		return nil, 0, args.Error(2)
	}
	return args.Get(0).([]*financialDomain.Vendor), args.Get(1).(int64), args.Error(2)
}

func (m *MockVendorRepository) GetByKind(ctx context.Context, kind financialDomain.VendorKind, tenantID domain.ID) ([]*financialDomain.Vendor, error) {
	args := m.Called(ctx, kind, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*financialDomain.Vendor), args.Error(1)
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

func newTestContractor(id, tenantID, actorID domain.ID, status maintenanceDomain.ContractorStatus) *maintenanceDomain.Contractor {
	c := &maintenanceDomain.Contractor{
		CompanyName:  "Test Plumbing Services",
		ContactName:  "Jane Plumber",
		Email:        "testplumbing@example.com",
		Phone:        "771234567",
		BusinessType: maintenanceDomain.BusinessType("company"),
		TaxID:        "TAX-123",
		PaymentTerms: "net_30",
		Status:       status,
		Notes:        "test contractor",
		Address: &maintenanceDomain.ContractorAddress{
			Street:  "123 Main Street",
			City:    "Dakar",
			State:   "Dakar",
			ZipCode: "00000",
			Country: "Senegal",
		},
	}
	c.AggregateRoot = domain.NewAggregateRoot(id, tenantID, actorID)
	return c
}

func newActiveVendorForContractor(c *maintenanceDomain.Contractor, tenantID, actorID domain.ID) *financialDomain.Vendor {
	return &financialDomain.Vendor{
		AggregateRoot: domain.NewAggregateRoot(c.ID, tenantID, actorID),
		VendorKind:    financialDomain.VendorKindContractor,
		DisplayName:   c.CompanyName,
		LegalName:     c.CompanyName,
		Status:        financialDomain.VendorStatusActive,
		Metadata:      make(domain.JSONMap),
		Address:       make(domain.JSONMap),
	}
}

func newSuspendedVendorForContractor(c *maintenanceDomain.Contractor, tenantID, actorID domain.ID) *financialDomain.Vendor {
	v := newActiveVendorForContractor(c, tenantID, actorID)
	v.Status = financialDomain.VendorStatusSuspended
	return v
}

// ---------------------------------------------------------------------------
// SyncVendorFromContractor — create
// ---------------------------------------------------------------------------

// TestContractorVendorSyncAdapter_Create verifies "create" writes a vendor whose
// kind is contractor and whose display name mirrors the contractor.
func TestContractorVendorSyncAdapter_Create(t *testing.T) {
	ctx := context.Background()
	tenantID := domain.NewID()
	actorID := domain.NewID()
	contractor := newTestContractor(domain.NewID(), tenantID, actorID, maintenanceDomain.ContractorStatusActive)

	vendorRepo := new(MockVendorRepository)
	vendorRepo.On("Create", ctx, mock.MatchedBy(func(v *financialDomain.Vendor) bool {
		return v.VendorKind == financialDomain.VendorKindContractor &&
			v.DisplayName == contractor.CompanyName &&
			v.ID == contractor.ID
	})).Return(nil)

	adapter := newContractorVendorSyncAdapter(vendorRepo)
	err := adapter.SyncVendorFromContractor(ctx, contractor, "create", tenantID, actorID)

	require.NoError(t, err)
	vendorRepo.AssertExpectations(t)
	vendorRepo.AssertNumberOfCalls(t, "Create", 1)
}

// ---------------------------------------------------------------------------
// SyncVendorFromContractor — update
// ---------------------------------------------------------------------------

// TestContractorVendorSyncAdapter_Update_ExistingVendor verifies "update" loads
// the vendor then updates its identity fields.
func TestContractorVendorSyncAdapter_Update_ExistingVendor(t *testing.T) {
	ctx := context.Background()
	tenantID := domain.NewID()
	actorID := domain.NewID()
	contractorID := domain.NewID()
	contractor := newTestContractor(contractorID, tenantID, actorID, maintenanceDomain.ContractorStatusActive)

	existingVendor := newActiveVendorForContractor(contractor, tenantID, actorID)

	vendorRepo := new(MockVendorRepository)
	vendorRepo.On("GetByID", ctx, contractorID, tenantID).Return(existingVendor, nil)
	vendorRepo.On("Update", ctx, mock.MatchedBy(func(v *financialDomain.Vendor) bool {
		return v.DisplayName == contractor.CompanyName
	})).Return(nil)

	adapter := newContractorVendorSyncAdapter(vendorRepo)
	err := adapter.SyncVendorFromContractor(ctx, contractor, "update", tenantID, actorID)

	require.NoError(t, err)
	vendorRepo.AssertNumberOfCalls(t, "Update", 1)
	vendorRepo.AssertNumberOfCalls(t, "Create", 0)
	vendorRepo.AssertExpectations(t)
}

// TestContractorVendorSyncAdapter_Update_VendorMissing verifies the legacy
// backfill path: when GetByID returns ErrNotFound, Create is called instead.
func TestContractorVendorSyncAdapter_Update_VendorMissing(t *testing.T) {
	ctx := context.Background()
	tenantID := domain.NewID()
	actorID := domain.NewID()
	contractorID := domain.NewID()
	contractor := newTestContractor(contractorID, tenantID, actorID, maintenanceDomain.ContractorStatusActive)

	vendorRepo := new(MockVendorRepository)
	vendorRepo.On("GetByID", ctx, contractorID, tenantID).Return(nil, domain.ErrNotFound)
	vendorRepo.On("Create", ctx, mock.MatchedBy(func(v *financialDomain.Vendor) bool {
		return v.VendorKind == financialDomain.VendorKindContractor
	})).Return(nil)

	adapter := newContractorVendorSyncAdapter(vendorRepo)
	err := adapter.SyncVendorFromContractor(ctx, contractor, "update", tenantID, actorID)

	require.NoError(t, err)
	vendorRepo.AssertNumberOfCalls(t, "Create", 1)
	vendorRepo.AssertNumberOfCalls(t, "Update", 0)
	vendorRepo.AssertExpectations(t)
}

// ---------------------------------------------------------------------------
// SyncVendorFromContractor — status_change
// ---------------------------------------------------------------------------

// TestContractorVendorSyncAdapter_StatusChange_Blacklist verifies a blacklisted
// contractor closes the vendor.
func TestContractorVendorSyncAdapter_StatusChange_Blacklist(t *testing.T) {
	ctx := context.Background()
	tenantID := domain.NewID()
	actorID := domain.NewID()
	contractorID := domain.NewID()
	contractor := newTestContractor(contractorID, tenantID, actorID, maintenanceDomain.ContractorStatusBlacklisted)

	existingVendor := newActiveVendorForContractor(contractor, tenantID, actorID)

	vendorRepo := new(MockVendorRepository)
	vendorRepo.On("GetByID", ctx, contractorID, tenantID).Return(existingVendor, nil)
	vendorRepo.On("Update", ctx, mock.MatchedBy(func(v *financialDomain.Vendor) bool {
		return v.Status == financialDomain.VendorStatusClosed
	})).Return(nil)

	adapter := newContractorVendorSyncAdapter(vendorRepo)
	err := adapter.SyncVendorFromContractor(ctx, contractor, "status_change", tenantID, actorID)

	require.NoError(t, err)
	assert.Equal(t, financialDomain.VendorStatusClosed, existingVendor.Status)
	vendorRepo.AssertNumberOfCalls(t, "Update", 1)
	vendorRepo.AssertExpectations(t)
}

// TestContractorVendorSyncAdapter_StatusChange_Suspend verifies a suspended
// contractor suspends the vendor.
func TestContractorVendorSyncAdapter_StatusChange_Suspend(t *testing.T) {
	ctx := context.Background()
	tenantID := domain.NewID()
	actorID := domain.NewID()
	contractorID := domain.NewID()
	contractor := newTestContractor(contractorID, tenantID, actorID, maintenanceDomain.ContractorStatusSuspended)

	existingVendor := newActiveVendorForContractor(contractor, tenantID, actorID)

	vendorRepo := new(MockVendorRepository)
	vendorRepo.On("GetByID", ctx, contractorID, tenantID).Return(existingVendor, nil)
	vendorRepo.On("Update", ctx, mock.MatchedBy(func(v *financialDomain.Vendor) bool {
		return v.Status == financialDomain.VendorStatusSuspended
	})).Return(nil)

	adapter := newContractorVendorSyncAdapter(vendorRepo)
	err := adapter.SyncVendorFromContractor(ctx, contractor, "status_change", tenantID, actorID)

	require.NoError(t, err)
	assert.Equal(t, financialDomain.VendorStatusSuspended, existingVendor.Status)
	vendorRepo.AssertNumberOfCalls(t, "Update", 1)
	vendorRepo.AssertExpectations(t)
}

// TestContractorVendorSyncAdapter_StatusChange_Activate verifies an activated
// contractor reactivates a suspended vendor.
func TestContractorVendorSyncAdapter_StatusChange_Activate(t *testing.T) {
	ctx := context.Background()
	tenantID := domain.NewID()
	actorID := domain.NewID()
	contractorID := domain.NewID()
	contractor := newTestContractor(contractorID, tenantID, actorID, maintenanceDomain.ContractorStatusActive)

	existingVendor := newSuspendedVendorForContractor(contractor, tenantID, actorID)

	vendorRepo := new(MockVendorRepository)
	vendorRepo.On("GetByID", ctx, contractorID, tenantID).Return(existingVendor, nil)
	vendorRepo.On("Update", ctx, mock.MatchedBy(func(v *financialDomain.Vendor) bool {
		return v.Status == financialDomain.VendorStatusActive
	})).Return(nil)

	adapter := newContractorVendorSyncAdapter(vendorRepo)
	err := adapter.SyncVendorFromContractor(ctx, contractor, "status_change", tenantID, actorID)

	require.NoError(t, err)
	assert.Equal(t, financialDomain.VendorStatusActive, existingVendor.Status)
	vendorRepo.AssertNumberOfCalls(t, "Update", 1)
	vendorRepo.AssertExpectations(t)
}

// TestContractorVendorSyncAdapter_StatusChange_NoOp verifies a status_change that
// resolves to the vendor's current status skips the (invalid) domain transition.
func TestContractorVendorSyncAdapter_StatusChange_NoOp(t *testing.T) {
	ctx := context.Background()
	tenantID := domain.NewID()
	actorID := domain.NewID()
	contractorID := domain.NewID()
	contractor := newTestContractor(contractorID, tenantID, actorID, maintenanceDomain.ContractorStatusActive)

	existingVendor := newActiveVendorForContractor(contractor, tenantID, actorID) // already active

	vendorRepo := new(MockVendorRepository)
	vendorRepo.On("GetByID", ctx, contractorID, tenantID).Return(existingVendor, nil)

	adapter := newContractorVendorSyncAdapter(vendorRepo)
	err := adapter.SyncVendorFromContractor(ctx, contractor, "status_change", tenantID, actorID)

	require.NoError(t, err)
	vendorRepo.AssertNumberOfCalls(t, "Update", 0)
	vendorRepo.AssertExpectations(t)
}

// ---------------------------------------------------------------------------
// SyncVendorFromContractor — unknown operation
// ---------------------------------------------------------------------------

func TestContractorVendorSyncAdapter_UnknownOperation(t *testing.T) {
	ctx := context.Background()
	tenantID := domain.NewID()
	actorID := domain.NewID()
	contractor := newTestContractor(domain.NewID(), tenantID, actorID, maintenanceDomain.ContractorStatusActive)

	vendorRepo := new(MockVendorRepository)
	adapter := newContractorVendorSyncAdapter(vendorRepo)

	err := adapter.SyncVendorFromContractor(ctx, contractor, "bogus", tenantID, actorID)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "unknown sync operation")
	vendorRepo.AssertNotCalled(t, "Create")
	vendorRepo.AssertNotCalled(t, "Update")
	vendorRepo.AssertNotCalled(t, "GetByID")
}

// ---------------------------------------------------------------------------
// mapContractorStatus
// ---------------------------------------------------------------------------

func TestMapContractorStatus(t *testing.T) {
	cases := []struct {
		input maintenanceDomain.ContractorStatus
		want  financialDomain.VendorStatus
	}{
		{maintenanceDomain.ContractorStatusActive, financialDomain.VendorStatusActive},
		{maintenanceDomain.ContractorStatusBlacklisted, financialDomain.VendorStatusClosed},
		{maintenanceDomain.ContractorStatusInactive, financialDomain.VendorStatusSuspended},
		{maintenanceDomain.ContractorStatusSuspended, financialDomain.VendorStatusSuspended},
		{maintenanceDomain.ContractorStatusPending, financialDomain.VendorStatusSuspended},
		{maintenanceDomain.ContractorStatusRejected, financialDomain.VendorStatusSuspended},
	}

	for _, tc := range cases {
		t.Run(string(tc.input), func(t *testing.T) {
			got := mapContractorStatus(tc.input)
			assert.Equal(t, tc.want, got)
		})
	}
}
