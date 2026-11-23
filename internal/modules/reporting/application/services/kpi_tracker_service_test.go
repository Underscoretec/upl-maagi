package services

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	propertyDomain "maagi/internal/modules/property/domain"
	reportingDomain "maagi/internal/modules/reporting/domain"
	"maagi/internal/shared/domain"
)

// ---------------------------------------------------------------------------
// Shared test doubles (MockCacheRepository is also used by dashboard/report/
// analytics service tests in this package).
// ---------------------------------------------------------------------------

type MockEventBus struct {
	mock.Mock
}

func (m *MockEventBus) Publish(ctx context.Context, event domain.DomainEvent) error {
	args := m.Called(ctx, event)
	return args.Error(0)
}

func (m *MockEventBus) Subscribe(eventType string, handler domain.EventHandler) error {
	args := m.Called(eventType, handler)
	return args.Error(0)
}

func (m *MockEventBus) Close() error {
	args := m.Called()
	return args.Error(0)
}

type MockCacheRepository struct {
	mock.Mock
	data map[string]interface{}
}

func NewMockCacheRepository() *MockCacheRepository {
	return &MockCacheRepository{
		data: make(map[string]interface{}),
	}
}

func (m *MockCacheRepository) Get(ctx context.Context, key string) (interface{}, error) {
	if val, ok := m.data[key]; ok {
		return val, nil
	}
	return nil, domain.NewDomainError("not_found", "Cache key not found")
}

func (m *MockCacheRepository) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	m.data[key] = value
	args := m.Called(ctx, key, value, ttl)
	return args.Error(0)
}

func (m *MockCacheRepository) Delete(ctx context.Context, key string) error {
	delete(m.data, key)
	args := m.Called(ctx, key)
	return args.Error(0)
}

func (m *MockCacheRepository) DeletePattern(ctx context.Context, pattern string) error {
	args := m.Called(ctx, pattern)
	return args.Error(0)
}

func (m *MockCacheRepository) GetStats(ctx context.Context) (*reportingDomain.CacheStats, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*reportingDomain.CacheStats), args.Error(1)
}

func (m *MockCacheRepository) WarmupReportCache(ctx context.Context, reportID domain.ID) error {
	args := m.Called(ctx, reportID)
	return args.Error(0)
}

func (m *MockCacheRepository) WarmupDashboardCache(ctx context.Context, dashboardID domain.ID) error {
	args := m.Called(ctx, dashboardID)
	return args.Error(0)
}

type MockUnitRepository struct {
	mock.Mock
}

func (m *MockUnitRepository) Save(ctx context.Context, unit *propertyDomain.Unit) error {
	args := m.Called(ctx, unit)
	return args.Error(0)
}

func (m *MockUnitRepository) FindByID(ctx context.Context, id domain.ID) (*propertyDomain.Unit, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*propertyDomain.Unit), args.Error(1)
}

func (m *MockUnitRepository) FindByPropertyID(ctx context.Context, propertyID domain.ID) ([]propertyDomain.Unit, error) {
	args := m.Called(ctx, propertyID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]propertyDomain.Unit), args.Error(1)
}

func (m *MockUnitRepository) FindByPropertyAndNumber(ctx context.Context, propertyID domain.ID, unitNumber string) (*propertyDomain.Unit, error) {
	args := m.Called(ctx, propertyID, unitNumber)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*propertyDomain.Unit), args.Error(1)
}

func (m *MockUnitRepository) FindAvailableByPropertyID(ctx context.Context, propertyID domain.ID) ([]propertyDomain.Unit, error) {
	args := m.Called(ctx, propertyID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]propertyDomain.Unit), args.Error(1)
}

func (m *MockUnitRepository) FindByStatus(ctx context.Context, propertyID domain.ID, status propertyDomain.UnitStatus) ([]propertyDomain.Unit, error) {
	args := m.Called(ctx, propertyID, status)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]propertyDomain.Unit), args.Error(1)
}

func (m *MockUnitRepository) FindByOwnerID(ctx context.Context, ownerID domain.ID) ([]propertyDomain.Unit, error) {
	args := m.Called(ctx, ownerID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]propertyDomain.Unit), args.Error(1)
}

func (m *MockUnitRepository) UpdateStatus(ctx context.Context, unitID domain.ID, status propertyDomain.UnitStatus, updatedBy domain.ID) error {
	args := m.Called(ctx, unitID, status, updatedBy)
	return args.Error(0)
}

func (m *MockUnitRepository) Delete(ctx context.Context, id domain.ID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockUnitRepository) CountByPropertyID(ctx context.Context, propertyID domain.ID) (int64, error) {
	args := m.Called(ctx, propertyID)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockUnitRepository) CountAvailableByPropertyID(ctx context.Context, propertyID domain.ID) (int64, error) {
	args := m.Called(ctx, propertyID)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockUnitRepository) CountByPropertyIDAndStatus(ctx context.Context, propertyID domain.ID, status propertyDomain.UnitStatus) (int64, error) {
	args := m.Called(ctx, propertyID, status)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockUnitRepository) ExistsByPropertyAndNumber(ctx context.Context, propertyID domain.ID, unitNumber string) (bool, error) {
	args := m.Called(ctx, propertyID, unitNumber)
	return args.Bool(0), args.Error(1)
}

func (m *MockUnitRepository) CountByTenantID(ctx context.Context, tenantID domain.ID) (int64, error) {
	args := m.Called(ctx, tenantID)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockUnitRepository) CountByTenantIDAndStatus(ctx context.Context, tenantID domain.ID, status propertyDomain.UnitStatus) (int64, error) {
	args := m.Called(ctx, tenantID, status)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockUnitRepository) CountManagedByTenantID(ctx context.Context, tenantID domain.ID) (int64, error) {
	args := m.Called(ctx, tenantID)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockUnitRepository) CountManagedByTenantIDAndStatus(ctx context.Context, tenantID domain.ID, status propertyDomain.UnitStatus) (int64, error) {
	args := m.Called(ctx, tenantID, status)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockUnitRepository) ListManagedByTenantIDAndStatusPaged(ctx context.Context, tenantID domain.ID, status propertyDomain.UnitStatus, limit, offset int) ([]propertyDomain.UnitWithProperty, int64, error) {
	args := m.Called(ctx, tenantID, status, limit, offset)
	var items []propertyDomain.UnitWithProperty
	if v := args.Get(0); v != nil {
		items = v.([]propertyDomain.UnitWithProperty)
	}
	return items, args.Get(1).(int64), args.Error(2)
}

// ---------------------------------------------------------------------------
// fakeKPIReader — in-memory KPIReader double.
// ---------------------------------------------------------------------------

type fakeKPIReader struct {
	owners          int64
	properties      int64
	renters         int64
	maintenance     map[string]int64
	revenueAmount   int64
	revenueCurrency string
	dashboard       *KPIDashboardCounts
	overview        *OverviewCounts

	// leaseRentAmount/leaseRentCurrency back SumActiveLeaseRentForPeriod
	// (Fix 2, finance-control-center-and-clearance.md's ExpectedIncome).
	leaseRentAmount   int64
	leaseRentCurrency string
}

func (f *fakeKPIReader) CountOwnersExcludingDeleted(_ context.Context, _ domain.ID) (int64, error) {
	return f.owners, nil
}
func (f *fakeKPIReader) CountProperties(_ context.Context, _ domain.ID, _ *domain.ID) (int64, error) {
	return f.properties, nil
}
func (f *fakeKPIReader) CountActiveRenters(_ context.Context, _ domain.ID, _ *domain.ID) (int64, error) {
	return f.renters, nil
}
func (f *fakeKPIReader) CountMaintenanceByStatus(_ context.Context, _ domain.ID, status string) (int64, error) {
	return f.maintenance[status], nil
}
func (f *fakeKPIReader) SumPaidRevenueForMonth(_ context.Context, _ domain.ID, _ string) (int64, string, error) {
	cur := f.revenueCurrency
	if cur == "" {
		cur = "XOF"
	}
	return f.revenueAmount, cur, nil
}
func (f *fakeKPIReader) SumActiveLeaseRentForPeriod(_ context.Context, _ domain.ID, _, _ time.Time) (int64, string, error) {
	cur := f.leaseRentCurrency
	if cur == "" {
		cur = "XOF"
	}
	return f.leaseRentAmount, cur, nil
}
func (f *fakeKPIReader) DashboardCounts(_ context.Context, _ domain.ID) (*KPIDashboardCounts, error) {
	if f.dashboard != nil {
		return f.dashboard, nil
	}
	return &KPIDashboardCounts{RevenueCurrency: "XOF"}, nil
}
func (f *fakeKPIReader) OverviewCounts(_ context.Context, _ domain.ID) (*OverviewCounts, error) {
	if f.overview != nil {
		return f.overview, nil
	}
	return &OverviewCounts{}, nil
}

// ---------------------------------------------------------------------------
// Track* tests — verify event-on-change + cache-update semantics.
// ---------------------------------------------------------------------------

func TestKPITrackerService_TrackOwnerCount(t *testing.T) {
	mockEventBus := new(MockEventBus)
	mockCache := NewMockCacheRepository()
	mockCache.On("Set", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(nil)

	reader := &fakeKPIReader{owners: 2, properties: 3}
	service := NewKPITrackerService(reader, mockEventBus, mockCache, &MockUnitRepository{})

	tenantID := domain.NewID()
	ctx := context.Background()

	// Cache empty → old=0, new=2 → event published.
	mockEventBus.On("Publish", mock.Anything, mock.MatchedBy(func(event domain.DomainEvent) bool {
		e, ok := event.(domain.OwnerCountChangedEvent)
		return ok && e.TenantID == tenantID && e.OldCount == 0 && e.NewCount == 2 && e.ChangeReason == "test"
	})).Return(nil).Once()

	require.NoError(t, service.TrackOwnerCount(ctx, tenantID, "test"))
	mockEventBus.AssertExpectations(t)

	// Track again — count unchanged (cache now 2) → no further publish.
	require.NoError(t, service.TrackOwnerCount(ctx, tenantID, "test"))
	mockEventBus.AssertNumberOfCalls(t, "Publish", 1)
}

func TestKPITrackerService_TrackPropertyCount(t *testing.T) {
	mockEventBus := new(MockEventBus)
	mockCache := NewMockCacheRepository()
	mockCache.On("Set", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(nil)

	reader := &fakeKPIReader{properties: 5}
	service := NewKPITrackerService(reader, mockEventBus, mockCache, &MockUnitRepository{})

	tenantID := domain.NewID()
	ctx := context.Background()

	mockEventBus.On("Publish", mock.Anything, mock.MatchedBy(func(event domain.DomainEvent) bool {
		e, ok := event.(domain.PropertyCountChangedEvent)
		return ok && e.TenantID == tenantID && e.OldCount == 0 && e.NewCount == 5
	})).Return(nil).Once()

	require.NoError(t, service.TrackPropertyCount(ctx, tenantID, nil, "test"))
	mockEventBus.AssertExpectations(t)
}

func TestKPITrackerService_TrackRenterCount(t *testing.T) {
	mockEventBus := new(MockEventBus)
	mockCache := NewMockCacheRepository()
	mockCache.On("Set", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(nil)

	reader := &fakeKPIReader{renters: 4}
	service := NewKPITrackerService(reader, mockEventBus, mockCache, &MockUnitRepository{})

	tenantID := domain.NewID()
	ctx := context.Background()

	mockEventBus.On("Publish", mock.Anything, mock.MatchedBy(func(event domain.DomainEvent) bool {
		e, ok := event.(domain.RenterCountChangedEvent)
		return ok && e.TenantID == tenantID && e.NewCount == 4
	})).Return(nil).Once()

	require.NoError(t, service.TrackRenterCount(ctx, tenantID, nil, "test"))
	mockEventBus.AssertExpectations(t)
}

func TestKPITrackerService_TrackMaintenanceCount(t *testing.T) {
	mockEventBus := new(MockEventBus)
	mockCache := NewMockCacheRepository()
	mockCache.On("Set", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(nil)

	reader := &fakeKPIReader{maintenance: map[string]int64{"submitted": 7}}
	service := NewKPITrackerService(reader, mockEventBus, mockCache, &MockUnitRepository{})

	tenantID := domain.NewID()
	ctx := context.Background()

	mockEventBus.On("Publish", mock.Anything, mock.MatchedBy(func(event domain.DomainEvent) bool {
		e, ok := event.(domain.MaintenanceCountChangedEvent)
		return ok && e.TenantID == tenantID && e.NewCount == 7 && e.Status == "submitted"
	})).Return(nil).Once()

	require.NoError(t, service.TrackMaintenanceCount(ctx, tenantID, "submitted", "test"))
	mockEventBus.AssertExpectations(t)
}

func TestKPITrackerService_TrackRevenue(t *testing.T) {
	mockEventBus := new(MockEventBus)
	mockCache := NewMockCacheRepository()
	mockCache.On("Set", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(nil)

	reader := &fakeKPIReader{revenueAmount: 150000, revenueCurrency: "XOF"}
	service := NewKPITrackerService(reader, mockEventBus, mockCache, &MockUnitRepository{})

	tenantID := domain.NewID()
	ctx := context.Background()
	month := "2025-03"

	mockEventBus.On("Publish", mock.Anything, mock.MatchedBy(func(event domain.DomainEvent) bool {
		e, ok := event.(domain.RevenueChangedEvent)
		return ok && e.TenantID == tenantID && e.Month == month &&
			e.OldRevenue.Amount == 0 && e.NewRevenue.Amount == 150000 && e.NewRevenue.Currency == "XOF"
	})).Return(nil).Once()

	require.NoError(t, service.TrackRevenue(ctx, tenantID, month, nil, "test"))
	mockEventBus.AssertExpectations(t)
}

func TestKPITrackerService_TrackAllKPIs(t *testing.T) {
	mockEventBus := new(MockEventBus)
	mockCache := NewMockCacheRepository()
	mockCache.On("Set", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(nil)

	reader := &fakeKPIReader{
		owners:          2,
		properties:      3,
		renters:         4,
		maintenance:     map[string]int64{"submitted": 1, "in_progress": 2, "completed": 3},
		revenueAmount:   150000,
		revenueCurrency: "XOF",
	}
	service := NewKPITrackerService(reader, mockEventBus, mockCache, &MockUnitRepository{})

	tenantID := domain.NewID()
	ctx := context.Background()

	mockEventBus.On("Publish", mock.Anything, mock.Anything).Return(nil)

	require.NoError(t, service.TrackAllKPIs(ctx, tenantID))

	// owner + property + renter + 3 maintenance statuses + revenue = at least 5.
	assert.GreaterOrEqual(t, len(mockEventBus.Calls), 5)
}

func TestKPITrackerService_NoCacheUpdate_WhenCountUnchanged(t *testing.T) {
	mockEventBus := new(MockEventBus)
	mockCache := NewMockCacheRepository()

	tenantID := domain.NewID()
	// Pre-populate cache with the current count.
	mockCache.data["kpi:owners:"+tenantID.String()] = 2

	reader := &fakeKPIReader{owners: 2, properties: 3}
	service := NewKPITrackerService(reader, mockEventBus, mockCache, &MockUnitRepository{})
	ctx := context.Background()

	// Count unchanged (cache 2, reader 2) → no publish.
	require.NoError(t, service.TrackOwnerCount(ctx, tenantID, "test"))
	mockEventBus.AssertNotCalled(t, "Publish")
}

func TestKPITrackerService_GetKPIDashboard(t *testing.T) {
	mockEventBus := new(MockEventBus)
	mockCache := NewMockCacheRepository()

	reader := &fakeKPIReader{dashboard: &KPIDashboardCounts{
		OwnerCount:            5,
		ActiveOwnerCount:      4,
		InactiveOwnerCount:    1,
		ManagedPropertyCount:  10,
		PropertiesWithLeases:  7,
		RenterCount:           7,
		MaintenancePending:    2,
		MaintenanceInProgress: 3,
		MaintenanceCompleted:  1,
		RevenueAmount:         250000,
		RevenueCurrency:       "XOF",
		ArrearsCount:          2,
		LeaseCount:            6,
	}}
	service := NewKPITrackerService(reader, mockEventBus, mockCache, nil)

	resp, err := service.GetKPIDashboard(context.Background(), domain.NewID())
	require.NoError(t, err)
	assert.Equal(t, 5, resp.OwnerCount)
	assert.Equal(t, 10, resp.PropertyCount)
	assert.Equal(t, 3, resp.PropertiesVacant) // managed - withLeases
	assert.Equal(t, 7, resp.RenterCount)
	assert.Equal(t, 2, resp.MaintenanceCount["submitted"])
	assert.Equal(t, 3, resp.MaintenanceCount["in_progress"])
	assert.Equal(t, 1, resp.MaintenanceCount["completed"])
	assert.Equal(t, int64(250000), resp.Revenue.Amount)
	assert.Equal(t, 2, resp.ArrearsCount)
	assert.Equal(t, 6, resp.LeaseCount)
}
