package services

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	maintenanceDomain "maagi/internal/modules/maintenance/domain"
	"maagi/internal/shared/domain"
)

// ---------------------------------------------------------------------------
// Mock ContractorVendorSyncer
// ---------------------------------------------------------------------------

// MockContractorVendorSyncer is a testify/mock implementation of the
// ContractorVendorSyncer port. The service under test only depends on this
// narrow port (WS F) — the concrete contractor→vendor sync logic lives in the
// wiring adapter (cmd/api/bootstrap/modules/maintenance_adapters.go) and is
// covered by its own adapter test.
type MockContractorVendorSyncer struct {
	mock.Mock
}

func (m *MockContractorVendorSyncer) SyncVendorFromContractor(
	ctx context.Context,
	c *maintenanceDomain.Contractor,
	operation string,
	tenantID, actorID domain.ID,
) error {
	args := m.Called(ctx, c, operation, tenantID, actorID)
	return args.Error(0)
}

// ---------------------------------------------------------------------------
// Fixture
// ---------------------------------------------------------------------------

type vendorSyncFixture struct {
	ctx            context.Context
	tenantID       domain.ID
	actorID        domain.ID
	contractorRepo *MockContractorRepository
	vendorSync     *MockContractorVendorSyncer
	service        *ContractorService
}

func newVendorSyncFixture() *vendorSyncFixture {
	f := &vendorSyncFixture{
		ctx:            context.Background(),
		tenantID:       domain.NewID(),
		actorID:        domain.NewID(),
		contractorRepo: new(MockContractorRepository),
		vendorSync:     new(MockContractorVendorSyncer),
	}
	f.service = NewContractorService(
		f.contractorRepo,
		nil, // workOrderRepo not needed for these tests
		nil, // eventPublisher not needed for these tests
		f.vendorSync,
	)
	return f
}

// ---------------------------------------------------------------------------
// Delegation tests — verify the service invokes the port with the right
// operation after each contractor mutation is persisted.
// ---------------------------------------------------------------------------

// TestVendorSync_Create verifies CreateContractor delegates to the syncer with
// operation "create".
func TestVendorSync_Create(t *testing.T) {
	f := newVendorSyncFixture()

	contractor := createTestContractorDomain(domain.NewID(), f.tenantID, f.actorID)

	req := &CreateContractorRequest{
		CompanyName:  contractor.CompanyName,
		ContactName:  contractor.ContactName,
		Email:        contractor.Email,
		Phone:        contractor.Phone,
		BusinessType: contractor.BusinessType,
		Specialties:  contractor.Specialties,
		Address:      contractor.Address,
	}

	f.contractorRepo.On("GetByEmail", f.ctx, req.Email, f.tenantID).Return(nil, domain.ErrNotFound)
	f.contractorRepo.On("GetByPhone", f.ctx, req.Phone, f.tenantID).Return(nil, domain.ErrNotFound)
	f.contractorRepo.On("Create", f.ctx, mock.AnythingOfType("*domain.Contractor")).Return(nil)

	f.vendorSync.On("SyncVendorFromContractor",
		f.ctx,
		mock.AnythingOfType("*domain.Contractor"),
		"create",
		f.tenantID,
		mock.AnythingOfType("domain.ID"),
	).Return(nil)

	result, err := f.service.CreateContractor(f.ctx, req, f.tenantID)

	require.NoError(t, err)
	require.NotNil(t, result)

	f.contractorRepo.AssertExpectations(t)
	f.vendorSync.AssertExpectations(t)
	f.vendorSync.AssertNumberOfCalls(t, "SyncVendorFromContractor", 1)
}

// TestVendorSync_Update verifies UpdateContractor delegates with operation "update".
func TestVendorSync_Update(t *testing.T) {
	f := newVendorSyncFixture()

	contractorID := domain.NewID()
	contractor := createTestContractorDomain(contractorID, f.tenantID, f.actorID)

	f.contractorRepo.On("GetByIDWithTenant", f.ctx, contractorID, f.tenantID).Return(contractor, nil)
	f.contractorRepo.On("Update", f.ctx, mock.AnythingOfType("*domain.Contractor")).Return(nil)

	f.vendorSync.On("SyncVendorFromContractor",
		f.ctx,
		mock.AnythingOfType("*domain.Contractor"),
		"update",
		f.tenantID,
		mock.AnythingOfType("domain.ID"),
	).Return(nil)

	newName := "Updated Company Name"
	req := &UpdateContractorRequest{CompanyName: &newName}

	result, err := f.service.UpdateContractor(f.ctx, contractorID, req, f.tenantID)

	require.NoError(t, err)
	require.NotNil(t, result)

	f.contractorRepo.AssertExpectations(t)
	f.vendorSync.AssertExpectations(t)
	f.vendorSync.AssertNumberOfCalls(t, "SyncVendorFromContractor", 1)
}

// TestVendorSync_StatusChange_Blacklist verifies BlacklistContractor delegates
// with operation "status_change".
func TestVendorSync_StatusChange_Blacklist(t *testing.T) {
	f := newVendorSyncFixture()

	contractorID := domain.NewID()
	contractor := createTestContractorDomain(contractorID, f.tenantID, f.actorID)
	contractor.Status = maintenanceDomain.ContractorStatusActive

	f.contractorRepo.On("GetByIDWithTenant", f.ctx, contractorID, f.tenantID).Return(contractor, nil)
	f.contractorRepo.On("Update", f.ctx, mock.AnythingOfType("*domain.Contractor")).Return(nil)

	f.vendorSync.On("SyncVendorFromContractor",
		f.ctx,
		mock.AnythingOfType("*domain.Contractor"),
		"status_change",
		f.tenantID,
		mock.AnythingOfType("domain.ID"),
	).Return(nil)

	result, err := f.service.BlacklistContractor(f.ctx, contractorID, f.tenantID, "fraud")

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, maintenanceDomain.ContractorStatusBlacklisted, result.Status)

	f.vendorSync.AssertNumberOfCalls(t, "SyncVendorFromContractor", 1)
	f.contractorRepo.AssertExpectations(t)
	f.vendorSync.AssertExpectations(t)
}

// TestVendorSync_StatusChange_Suspend verifies SuspendContractor delegates with
// operation "status_change".
func TestVendorSync_StatusChange_Suspend(t *testing.T) {
	f := newVendorSyncFixture()

	contractorID := domain.NewID()
	contractor := createTestContractorDomain(contractorID, f.tenantID, f.actorID)
	contractor.Status = maintenanceDomain.ContractorStatusActive

	f.contractorRepo.On("GetByIDWithTenant", f.ctx, contractorID, f.tenantID).Return(contractor, nil)
	f.contractorRepo.On("Update", f.ctx, mock.AnythingOfType("*domain.Contractor")).Return(nil)

	f.vendorSync.On("SyncVendorFromContractor",
		f.ctx,
		mock.AnythingOfType("*domain.Contractor"),
		"status_change",
		f.tenantID,
		mock.AnythingOfType("domain.ID"),
	).Return(nil)

	result, err := f.service.SuspendContractor(f.ctx, contractorID, f.tenantID, "policy violation")

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, maintenanceDomain.ContractorStatusSuspended, result.Status)

	f.vendorSync.AssertNumberOfCalls(t, "SyncVendorFromContractor", 1)
	f.contractorRepo.AssertExpectations(t)
	f.vendorSync.AssertExpectations(t)
}

// TestVendorSync_StatusChange_Activate verifies ActivateContractor delegates
// with operation "status_change".
func TestVendorSync_StatusChange_Activate(t *testing.T) {
	f := newVendorSyncFixture()

	contractorID := domain.NewID()
	contractor := createTestContractorDomain(contractorID, f.tenantID, f.actorID)
	contractor.Status = maintenanceDomain.ContractorStatusSuspended // start suspended

	f.contractorRepo.On("GetByIDWithTenant", f.ctx, contractorID, f.tenantID).Return(contractor, nil)
	f.contractorRepo.On("Update", f.ctx, mock.AnythingOfType("*domain.Contractor")).Return(nil)

	f.vendorSync.On("SyncVendorFromContractor",
		f.ctx,
		mock.AnythingOfType("*domain.Contractor"),
		"status_change",
		f.tenantID,
		mock.AnythingOfType("domain.ID"),
	).Return(nil)

	result, err := f.service.ActivateContractor(f.ctx, contractorID, f.tenantID)

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, maintenanceDomain.ContractorStatusActive, result.Status)

	f.vendorSync.AssertNumberOfCalls(t, "SyncVendorFromContractor", 1)
	f.contractorRepo.AssertExpectations(t)
	f.vendorSync.AssertExpectations(t)
}

// TestVendorSync_SyncerError verifies that when the syncer returns an error, the
// contractor operation itself returns an error so callers can detect the failure.
func TestVendorSync_SyncerError(t *testing.T) {
	f := newVendorSyncFixture()

	contractor := createTestContractorDomain(domain.NewID(), f.tenantID, f.actorID)

	req := &CreateContractorRequest{
		CompanyName:  contractor.CompanyName,
		ContactName:  contractor.ContactName,
		Email:        contractor.Email,
		Phone:        contractor.Phone,
		BusinessType: contractor.BusinessType,
		Specialties:  contractor.Specialties,
		Address:      contractor.Address,
	}

	f.contractorRepo.On("GetByEmail", f.ctx, req.Email, f.tenantID).Return(nil, domain.ErrNotFound)
	f.contractorRepo.On("GetByPhone", f.ctx, req.Phone, f.tenantID).Return(nil, domain.ErrNotFound)
	f.contractorRepo.On("Create", f.ctx, mock.AnythingOfType("*domain.Contractor")).Return(nil)

	syncErr := errors.New("financial DB unavailable")
	f.vendorSync.On("SyncVendorFromContractor",
		f.ctx,
		mock.AnythingOfType("*domain.Contractor"),
		"create",
		f.tenantID,
		mock.AnythingOfType("domain.ID"),
	).Return(syncErr)

	result, err := f.service.CreateContractor(f.ctx, req, f.tenantID)

	require.Error(t, err)
	assert.Nil(t, result)

	f.contractorRepo.AssertExpectations(t)
	f.vendorSync.AssertExpectations(t)
}

// TestVendorSync_TenantMismatch verifies syncVendorFromContractor rejects a
// contractor whose tenant does not match the passed tenantID, without invoking
// the port.
func TestVendorSync_TenantMismatch(t *testing.T) {
	f := newVendorSyncFixture()

	differentTenant := domain.NewID()
	contractor := createTestContractorDomain(domain.NewID(), differentTenant, f.actorID)

	err := f.service.syncVendorFromContractor(f.ctx, contractor, "create", f.tenantID, f.actorID)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "does not match expected tenant")

	f.vendorSync.AssertNumberOfCalls(t, "SyncVendorFromContractor", 0)
}

// TestVendorSync_NilSyncer verifies the sync is a no-op when no syncer is wired.
func TestVendorSync_NilSyncer(t *testing.T) {
	contractorRepo := new(MockContractorRepository)
	service := NewContractorService(contractorRepo, nil, nil, nil)

	tenantID := domain.NewID()
	actorID := domain.NewID()
	contractor := createTestContractorDomain(domain.NewID(), tenantID, actorID)

	err := service.syncVendorFromContractor(context.Background(), contractor, "create", tenantID, actorID)
	require.NoError(t, err)
}
