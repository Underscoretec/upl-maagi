package services

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	maintenanceDomain "maagi/internal/modules/maintenance/domain"
	"maagi/internal/shared/domain"
)

// MockMaintenanceRequestRepositoryWithLookup extends the base mock to also
// implement both PropertyNameLookup and UnitNumberLookup. Using a separate
// type keeps it isolated from the existing MockMaintenanceRequestRepository
// declared in maintenance_request_service_test.go.
type MockMaintenanceRequestRepositoryWithLookup struct {
	MockMaintenanceRequestRepository
}

func (m *MockMaintenanceRequestRepositoryWithLookup) GetPropertyNames(ctx context.Context, propertyIDs []domain.ID) (map[domain.ID]string, error) {
	args := m.Called(ctx, propertyIDs)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(map[domain.ID]string), args.Error(1)
}

func (m *MockMaintenanceRequestRepositoryWithLookup) GetUnitNumbers(ctx context.Context, unitIDs []domain.ID) (map[domain.ID]string, error) {
	args := m.Called(ctx, unitIDs)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(map[domain.ID]string), args.Error(1)
}

// --- helpers ---

// newTestRequest builds a minimal, valid MaintenanceRequest suitable for unit tests.
// Pass a non-nil unitID to represent a request from a multi-unit property.
func newTestRequest(t *testing.T, propertyID domain.ID, unitID *domain.ID, tenantID domain.ID) *maintenanceDomain.MaintenanceRequest {
	t.Helper()
	req, err := maintenanceDomain.NewMaintenanceRequest(
		propertyID,
		domain.NewID(), // requestorID
		maintenanceDomain.RequestorTypeTenant,
		maintenanceDomain.RequestorContactInfo{
			Email:            "tenant@example.com",
			Phone:            "771234567",
			PreferredContact: maintenanceDomain.ContactMethodEmail,
		},
		maintenanceDomain.MaintenanceCategoryPlumbing,
		maintenanceDomain.MaintenancePriorityMedium,
		"Leaking faucet",
		"The kitchen faucet has been leaking for two days",
		false,
		tenantID,
	)
	if err != nil {
		t.Fatalf("newTestRequest: %v", err)
	}
	req.UnitID = unitID
	req.RequestedAt = time.Now().Add(-time.Hour) // ensure not overdue for medium priority
	return req
}

// newServiceWithLookupRepo creates a MaintenanceRequestService backed by the
// full-capability mock (property name + unit number lookups).
func newServiceWithLookupRepo(repo *MockMaintenanceRequestRepositoryWithLookup) *MaintenanceRequestService {
	return NewMaintenanceRequestService(repo, new(MockWorkOrderRepository), nil, nil)
}

// --- tests ---

// TestEnrichWithPropertyNames_IncludesUnitNumbers verifies that when requests
// have a UnitID, enrichWithPropertyNames resolves and populates UnitNumber on
// the response.
func TestEnrichWithPropertyNames_IncludesUnitNumbers(t *testing.T) {
	ctx := context.Background()
	tenantID := domain.NewID()
	propertyID := domain.NewID()
	unitID := domain.NewID()

	mockRepo := new(MockMaintenanceRequestRepositoryWithLookup)
	svc := newServiceWithLookupRepo(mockRepo)

	request := newTestRequest(t, propertyID, &unitID, tenantID)

	propertyNames := map[domain.ID]string{propertyID: "Sunset Towers"}
	unitNumbers := map[domain.ID]string{unitID: "3B"}

	mockRepo.On("GetPropertyNames", ctx, []domain.ID{propertyID}).Return(propertyNames, nil)
	mockRepo.On("GetUnitNumbers", ctx, []domain.ID{unitID}).Return(unitNumbers, nil)

	responses, err := svc.enrichWithPropertyNames(ctx, []*maintenanceDomain.MaintenanceRequest{request})

	assert.NoError(t, err)
	assert.Len(t, responses, 1)
	assert.Equal(t, "Sunset Towers", responses[0].PropertyName)
	assert.Equal(t, "3B", responses[0].UnitNumber)

	mockRepo.AssertExpectations(t)
}

// TestEnrichWithPropertyNames_NoUnitID verifies that enrichment works correctly
// when the request has no UnitID (single-unit property): PropertyName is set but
// UnitNumber stays empty.
func TestEnrichWithPropertyNames_NoUnitID(t *testing.T) {
	ctx := context.Background()
	tenantID := domain.NewID()
	propertyID := domain.NewID()

	mockRepo := new(MockMaintenanceRequestRepositoryWithLookup)
	svc := newServiceWithLookupRepo(mockRepo)

	// No UnitID – single-unit property
	request := newTestRequest(t, propertyID, nil, tenantID)

	propertyNames := map[domain.ID]string{propertyID: "Oak Lane House"}

	mockRepo.On("GetPropertyNames", ctx, []domain.ID{propertyID}).Return(propertyNames, nil)
	// GetUnitNumbers must NOT be called because there are no unit IDs to resolve.

	responses, err := svc.enrichWithPropertyNames(ctx, []*maintenanceDomain.MaintenanceRequest{request})

	assert.NoError(t, err)
	assert.Len(t, responses, 1)
	assert.Equal(t, "Oak Lane House", responses[0].PropertyName)
	assert.Empty(t, responses[0].UnitNumber, "UnitNumber should be empty when UnitID is nil")

	mockRepo.AssertExpectations(t)
}

// TestEnrichWithPropertyNames_MixedUnitIDs verifies that enrichment handles a
// batch of requests where some have a UnitID and others do not. Only the
// requests with a UnitID should receive a populated UnitNumber.
func TestEnrichWithPropertyNames_MixedUnitIDs(t *testing.T) {
	ctx := context.Background()
	tenantID := domain.NewID()
	propertyID1 := domain.NewID()
	propertyID2 := domain.NewID()
	unitID := domain.NewID()

	mockRepo := new(MockMaintenanceRequestRepositoryWithLookup)
	svc := newServiceWithLookupRepo(mockRepo)

	// request1: multi-unit property (has UnitID)
	request1 := newTestRequest(t, propertyID1, &unitID, tenantID)
	// request2: single-unit property (no UnitID)
	request2 := newTestRequest(t, propertyID2, nil, tenantID)

	propertyNames := map[domain.ID]string{
		propertyID1: "Riverside Complex",
		propertyID2: "Green Meadows Villa",
	}
	unitNumbers := map[domain.ID]string{unitID: "12A"}

	mockRepo.On("GetPropertyNames", ctx, mock.MatchedBy(func(ids []domain.ID) bool {
		return len(ids) == 2
	})).Return(propertyNames, nil)
	mockRepo.On("GetUnitNumbers", ctx, []domain.ID{unitID}).Return(unitNumbers, nil)

	responses, err := svc.enrichWithPropertyNames(ctx, []*maintenanceDomain.MaintenanceRequest{request1, request2})

	assert.NoError(t, err)
	assert.Len(t, responses, 2)

	// Locate each response by property ID for stable assertions regardless of order.
	var resp1, resp2 *MaintenanceRequestResponse
	for _, r := range responses {
		if r.PropertyID == propertyID1 {
			resp1 = r
		} else {
			resp2 = r
		}
	}

	assert.NotNil(t, resp1, "response for propertyID1 not found")
	assert.Equal(t, "Riverside Complex", resp1.PropertyName)
	assert.Equal(t, "12A", resp1.UnitNumber)

	assert.NotNil(t, resp2, "response for propertyID2 not found")
	assert.Equal(t, "Green Meadows Villa", resp2.PropertyName)
	assert.Empty(t, resp2.UnitNumber, "UnitNumber should be empty when UnitID is nil")

	mockRepo.AssertExpectations(t)
}

// TestGetMaintenanceRequest_IncludesUnitNumber verifies that the
// GetMaintenanceRequest service method also enriches the single-request
// response with the resolved unit number.
func TestGetMaintenanceRequest_IncludesUnitNumber(t *testing.T) {
	ctx := context.Background()
	tenantID := domain.NewID()
	propertyID := domain.NewID()
	unitID := domain.NewID()

	mockRepo := new(MockMaintenanceRequestRepositoryWithLookup)
	svc := newServiceWithLookupRepo(mockRepo)

	request := newTestRequest(t, propertyID, &unitID, tenantID)
	requestID := request.ID

	mockRepo.On("GetByIDWithTenant", ctx, requestID, tenantID).
		Return(request, nil)
	mockRepo.On("GetPropertyNames", ctx, []domain.ID{propertyID}).
		Return(map[domain.ID]string{propertyID: "Harbor View"}, nil)
	mockRepo.On("GetUnitNumbers", ctx, []domain.ID{unitID}).
		Return(map[domain.ID]string{unitID: "5C"}, nil)

	resp, err := svc.GetMaintenanceRequest(ctx, requestID, tenantID)

	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, "Harbor View", resp.PropertyName)
	assert.Equal(t, "5C", resp.UnitNumber)

	mockRepo.AssertExpectations(t)
}

// TestSearchCriteria_UnitIDFilter verifies that when a UnitID filter is set on
// MaintenanceRequestSearchCriteria, it is correctly propagated through
// SearchMaintenanceRequests all the way to the repository Search call.
func TestSearchCriteria_UnitIDFilter(t *testing.T) {
	ctx := context.Background()
	tenantID := domain.NewID()
	propertyID := domain.NewID()
	unitID := domain.NewID()

	mockRepo := new(MockMaintenanceRequestRepositoryWithLookup)
	svc := newServiceWithLookupRepo(mockRepo)

	// Build the criteria with UnitID filter
	criteria := maintenanceDomain.MaintenanceRequestSearchCriteria{
		TenantID:   tenantID,
		PropertyID: &propertyID,
		UnitID:     &unitID,
		Limit:      10,
	}

	request := newTestRequest(t, propertyID, &unitID, tenantID)
	unitNumbers := map[domain.ID]string{unitID: "7D"}

	mockRepo.On("Search", ctx, criteria).
		Return([]*maintenanceDomain.MaintenanceRequest{request}, nil)
	mockRepo.On("GetPropertyNames", ctx, []domain.ID{propertyID}).
		Return(map[domain.ID]string{propertyID: "Elmwood Residences"}, nil)
	mockRepo.On("GetUnitNumbers", ctx, []domain.ID{unitID}).
		Return(unitNumbers, nil)

	responses, err := svc.SearchMaintenanceRequests(ctx, criteria)

	assert.NoError(t, err)
	assert.Len(t, responses, 1)

	// The UnitID filter was forwarded verbatim to the repository.
	mockRepo.AssertCalled(t, "Search", ctx, mock.MatchedBy(func(c maintenanceDomain.MaintenanceRequestSearchCriteria) bool {
		return c.UnitID != nil && *c.UnitID == unitID
	}))

	assert.Equal(t, "7D", responses[0].UnitNumber)
	assert.Equal(t, "Elmwood Residences", responses[0].PropertyName)

	mockRepo.AssertExpectations(t)
}
