package services

import (
	"context"
	"fmt"
	"testing"
	"time"

	engagementDomain "maagi/internal/modules/engagement/domain"
	sharedDomain "maagi/internal/shared/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockEngagementRepository implements engagementDomain.EngagementRepository for testing.
type MockEngagementRepository struct {
	mock.Mock
}

func (m *MockEngagementRepository) Create(ctx context.Context, engagement *engagementDomain.Engagement) error {
	args := m.Called(ctx, engagement)
	return args.Error(0)
}

func (m *MockEngagementRepository) Update(ctx context.Context, engagement *engagementDomain.Engagement) error {
	args := m.Called(ctx, engagement)
	return args.Error(0)
}

func (m *MockEngagementRepository) FindByID(ctx context.Context, id, tenantID sharedDomain.ID) (*engagementDomain.Engagement, error) {
	args := m.Called(ctx, id, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*engagementDomain.Engagement), args.Error(1)
}

func (m *MockEngagementRepository) FindByPropertyID(ctx context.Context, propertyID, tenantID sharedDomain.ID) ([]*engagementDomain.Engagement, error) {
	args := m.Called(ctx, propertyID, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*engagementDomain.Engagement), args.Error(1)
}

func (m *MockEngagementRepository) FindByPropertyAndType(ctx context.Context, propertyID sharedDomain.ID, engType engagementDomain.EngagementType, tenantID sharedDomain.ID) (*engagementDomain.Engagement, error) {
	args := m.Called(ctx, propertyID, engType, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*engagementDomain.Engagement), args.Error(1)
}

func (m *MockEngagementRepository) FindActiveByPropertyAndType(ctx context.Context, propertyID sharedDomain.ID, engType engagementDomain.EngagementType, tenantID sharedDomain.ID) (*engagementDomain.Engagement, error) {
	args := m.Called(ctx, propertyID, engType, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*engagementDomain.Engagement), args.Error(1)
}

func (m *MockEngagementRepository) FindByOwnerID(ctx context.Context, ownerID, tenantID sharedDomain.ID) ([]*engagementDomain.Engagement, error) {
	args := m.Called(ctx, ownerID, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*engagementDomain.Engagement), args.Error(1)
}

func (m *MockEngagementRepository) List(ctx context.Context, tenantID sharedDomain.ID, filters *engagementDomain.EngagementListFilters, offset, limit int) ([]*engagementDomain.Engagement, int64, error) {
	args := m.Called(ctx, tenantID, filters, offset, limit)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]*engagementDomain.Engagement), args.Get(1).(int64), args.Error(2)
}

func (m *MockEngagementRepository) GetStatistics(ctx context.Context, tenantID sharedDomain.ID) (*engagementDomain.EngagementStatistics, error) {
	args := m.Called(ctx, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*engagementDomain.EngagementStatistics), args.Error(1)
}

func (m *MockEngagementRepository) LookupPropertyOwner(ctx context.Context, propertyID, tenantID sharedDomain.ID) (sharedDomain.ID, error) {
	args := m.Called(ctx, propertyID, tenantID)
	if args.Get(0) == nil {
		return sharedDomain.ID{}, args.Error(1)
	}
	return args.Get(0).(sharedDomain.ID), args.Error(1)
}

// --- Test helpers ---

func newTestIDs() (tenantID, propertyID, ownerID, userID sharedDomain.ID) {
	return sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
}

func newTestEngagement(propertyID, ownerID, tenantID, userID sharedDomain.ID, engType engagementDomain.EngagementType) *engagementDomain.Engagement {
	eng, _ := engagementDomain.NewEngagement(propertyID, ownerID, engType, tenantID, userID)
	return eng
}

// --- CreateEngagement Tests ---

func TestCreateEngagement_Success(t *testing.T) {
	repo := new(MockEngagementRepository)
	svc := NewEngagementService(repo)
	ctx := context.Background()
	tenantID, propertyID, ownerID, userID := newTestIDs()

	repo.On("FindActiveByPropertyAndType", ctx, propertyID, engagementDomain.EngagementTypeRental, tenantID).
		Return(nil, nil)
	repo.On("Create", ctx, mock.AnythingOfType("*domain.Engagement")).
		Return(nil)

	req := CreateEngagementRequest{
		PropertyID:     propertyID,
		OwnerID:        ownerID,
		EngagementType: "rental",
	}

	resp, err := svc.CreateEngagement(ctx, tenantID, userID, req)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, "rental", resp.EngagementType)
	assert.Equal(t, "draft", resp.Status)
	assert.Equal(t, propertyID, resp.PropertyID)
	assert.Equal(t, ownerID, resp.OwnerID)

	repo.AssertExpectations(t)
}

func TestCreateEngagement_WithOptionalFields(t *testing.T) {
	repo := new(MockEngagementRepository)
	svc := NewEngagementService(repo)
	ctx := context.Background()
	tenantID, propertyID, ownerID, userID := newTestIDs()

	repo.On("FindActiveByPropertyAndType", ctx, propertyID, engagementDomain.EngagementTypeTax, tenantID).
		Return(nil, nil)
	repo.On("Create", ctx, mock.AnythingOfType("*domain.Engagement")).
		Return(nil)

	now := time.Now().UTC()
	rate := 5.5
	req := CreateEngagementRequest{
		PropertyID:     propertyID,
		OwnerID:        ownerID,
		EngagementType: "tax",
		StartDate:      &now,
		CommissionRate: &rate,
		Notes:          "Tax-only management",
	}

	resp, err := svc.CreateEngagement(ctx, tenantID, userID, req)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, "tax", resp.EngagementType)
	assert.NotNil(t, resp.StartDate)
	assert.NotNil(t, resp.CommissionRate)
	assert.Equal(t, "Tax-only management", resp.Notes)

	repo.AssertExpectations(t)
}

func TestCreateEngagement_InvalidType(t *testing.T) {
	repo := new(MockEngagementRepository)
	svc := NewEngagementService(repo)
	ctx := context.Background()
	tenantID, propertyID, ownerID, userID := newTestIDs()

	req := CreateEngagementRequest{
		PropertyID:     propertyID,
		OwnerID:        ownerID,
		EngagementType: "invalid",
	}

	_, err := svc.CreateEngagement(ctx, tenantID, userID, req)
	assert.Error(t, err)
}

func TestCreateEngagement_DuplicateActive(t *testing.T) {
	repo := new(MockEngagementRepository)
	svc := NewEngagementService(repo)
	ctx := context.Background()
	tenantID, propertyID, ownerID, userID := newTestIDs()

	existing := newTestEngagement(propertyID, ownerID, tenantID, userID, engagementDomain.EngagementTypeRental)
	repo.On("FindActiveByPropertyAndType", ctx, propertyID, engagementDomain.EngagementTypeRental, tenantID).
		Return(existing, nil)

	req := CreateEngagementRequest{
		PropertyID:     propertyID,
		OwnerID:        ownerID,
		EngagementType: "rental",
	}

	_, err := svc.CreateEngagement(ctx, tenantID, userID, req)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "already exists")

	repo.AssertExpectations(t)
}

func TestCreateEngagement_RepoError(t *testing.T) {
	repo := new(MockEngagementRepository)
	svc := NewEngagementService(repo)
	ctx := context.Background()
	tenantID, propertyID, ownerID, userID := newTestIDs()

	repo.On("FindActiveByPropertyAndType", ctx, propertyID, engagementDomain.EngagementTypeRental, tenantID).
		Return(nil, nil)
	repo.On("Create", ctx, mock.AnythingOfType("*domain.Engagement")).
		Return(fmt.Errorf("db error"))

	req := CreateEngagementRequest{
		PropertyID:     propertyID,
		OwnerID:        ownerID,
		EngagementType: "rental",
	}

	_, err := svc.CreateEngagement(ctx, tenantID, userID, req)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to create engagement")

	repo.AssertExpectations(t)
}

// --- ActivateEngagement Tests ---

func TestActivateEngagement_Success(t *testing.T) {
	repo := new(MockEngagementRepository)
	svc := NewEngagementService(repo)
	ctx := context.Background()
	tenantID, propertyID, ownerID, userID := newTestIDs()

	eng := newTestEngagement(propertyID, ownerID, tenantID, userID, engagementDomain.EngagementTypeRental)
	engID := eng.ID

	repo.On("FindByID", ctx, engID, tenantID).Return(eng, nil)
	repo.On("FindActiveByPropertyAndType", ctx, propertyID, engagementDomain.EngagementTypeRental, tenantID).
		Return(nil, nil)
	repo.On("Update", ctx, eng).Return(nil)

	resp, err := svc.ActivateEngagement(ctx, tenantID, engID, userID)
	assert.NoError(t, err)
	assert.Equal(t, "active", resp.Status)

	repo.AssertExpectations(t)
}

func TestActivateEngagement_BlockedByExistingActive(t *testing.T) {
	repo := new(MockEngagementRepository)
	svc := NewEngagementService(repo)
	ctx := context.Background()
	tenantID, propertyID, ownerID, userID := newTestIDs()

	eng := newTestEngagement(propertyID, ownerID, tenantID, userID, engagementDomain.EngagementTypeRental)
	engID := eng.ID

	otherEng := newTestEngagement(propertyID, ownerID, tenantID, userID, engagementDomain.EngagementTypeRental)

	repo.On("FindByID", ctx, engID, tenantID).Return(eng, nil)
	repo.On("FindActiveByPropertyAndType", ctx, propertyID, engagementDomain.EngagementTypeRental, tenantID).
		Return(otherEng, nil)

	_, err := svc.ActivateEngagement(ctx, tenantID, engID, userID)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "already exists")

	repo.AssertExpectations(t)
}

func TestActivateEngagement_NotFound(t *testing.T) {
	repo := new(MockEngagementRepository)
	svc := NewEngagementService(repo)
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	engID := sharedDomain.NewID()
	userID := sharedDomain.NewID()

	repo.On("FindByID", ctx, engID, tenantID).Return(nil, fmt.Errorf("not found"))

	_, err := svc.ActivateEngagement(ctx, tenantID, engID, userID)
	assert.Error(t, err)
}

// --- PauseEngagement Tests ---

func TestPauseEngagement_Success(t *testing.T) {
	repo := new(MockEngagementRepository)
	svc := NewEngagementService(repo)
	ctx := context.Background()
	tenantID, propertyID, ownerID, userID := newTestIDs()

	eng := newTestEngagement(propertyID, ownerID, tenantID, userID, engagementDomain.EngagementTypeRental)
	_ = eng.Activate(userID) // must be active to pause
	engID := eng.ID

	repo.On("FindByID", ctx, engID, tenantID).Return(eng, nil)
	repo.On("Update", ctx, eng).Return(nil)

	resp, err := svc.PauseEngagement(ctx, tenantID, engID, userID)
	assert.NoError(t, err)
	assert.Equal(t, "paused", resp.Status)

	repo.AssertExpectations(t)
}

func TestPauseEngagement_InvalidTransition(t *testing.T) {
	repo := new(MockEngagementRepository)
	svc := NewEngagementService(repo)
	ctx := context.Background()
	tenantID, propertyID, ownerID, userID := newTestIDs()

	eng := newTestEngagement(propertyID, ownerID, tenantID, userID, engagementDomain.EngagementTypeRental)
	// eng is in draft - cannot pause
	engID := eng.ID

	repo.On("FindByID", ctx, engID, tenantID).Return(eng, nil)

	_, err := svc.PauseEngagement(ctx, tenantID, engID, userID)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "cannot pause")
}

// --- CloseEngagement Tests ---

func TestCloseEngagement_Success(t *testing.T) {
	repo := new(MockEngagementRepository)
	svc := NewEngagementService(repo)
	ctx := context.Background()
	tenantID, propertyID, ownerID, userID := newTestIDs()

	eng := newTestEngagement(propertyID, ownerID, tenantID, userID, engagementDomain.EngagementTypeRental)
	_ = eng.Activate(userID)
	engID := eng.ID

	repo.On("FindByID", ctx, engID, tenantID).Return(eng, nil)
	repo.On("Update", ctx, eng).Return(nil)

	resp, err := svc.CloseEngagement(ctx, tenantID, engID, userID)
	assert.NoError(t, err)
	assert.Equal(t, "closed", resp.Status)

	repo.AssertExpectations(t)
}

func TestCloseEngagement_FromClosed(t *testing.T) {
	repo := new(MockEngagementRepository)
	svc := NewEngagementService(repo)
	ctx := context.Background()
	tenantID, propertyID, ownerID, userID := newTestIDs()

	eng := newTestEngagement(propertyID, ownerID, tenantID, userID, engagementDomain.EngagementTypeRental)
	_ = eng.Activate(userID)
	_ = eng.Close(userID)
	engID := eng.ID

	repo.On("FindByID", ctx, engID, tenantID).Return(eng, nil)

	_, err := svc.CloseEngagement(ctx, tenantID, engID, userID)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "cannot close")
}

// --- GetEngagement Tests ---

func TestGetEngagement_Success(t *testing.T) {
	repo := new(MockEngagementRepository)
	svc := NewEngagementService(repo)
	ctx := context.Background()
	tenantID, propertyID, ownerID, userID := newTestIDs()

	eng := newTestEngagement(propertyID, ownerID, tenantID, userID, engagementDomain.EngagementTypeSales)
	engID := eng.ID

	repo.On("FindByID", ctx, engID, tenantID).Return(eng, nil)

	resp, err := svc.GetEngagement(ctx, tenantID, engID)
	assert.NoError(t, err)
	assert.Equal(t, engID, resp.ID)
	assert.Equal(t, "sales", resp.EngagementType)
	assert.Equal(t, "draft", resp.Status)

	repo.AssertExpectations(t)
}

// --- GetByPropertyAndType Tests ---

func TestGetByPropertyAndType_Success(t *testing.T) {
	repo := new(MockEngagementRepository)
	svc := NewEngagementService(repo)
	ctx := context.Background()
	tenantID, propertyID, ownerID, userID := newTestIDs()

	eng := newTestEngagement(propertyID, ownerID, tenantID, userID, engagementDomain.EngagementTypeRental)

	repo.On("FindByPropertyAndType", ctx, propertyID, engagementDomain.EngagementTypeRental, tenantID).
		Return(eng, nil)

	resp, err := svc.GetByPropertyAndType(ctx, tenantID, propertyID, "rental")
	assert.NoError(t, err)
	assert.Equal(t, "rental", resp.EngagementType)

	repo.AssertExpectations(t)
}

func TestGetByPropertyAndType_NotFound(t *testing.T) {
	repo := new(MockEngagementRepository)
	svc := NewEngagementService(repo)
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()

	repo.On("FindByPropertyAndType", ctx, propertyID, engagementDomain.EngagementTypeRental, tenantID).
		Return(nil, nil)

	_, err := svc.GetByPropertyAndType(ctx, tenantID, propertyID, "rental")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not found")
}

// --- ListEngagements Tests ---

func TestListEngagements_Success(t *testing.T) {
	repo := new(MockEngagementRepository)
	svc := NewEngagementService(repo)
	ctx := context.Background()
	tenantID, propertyID, ownerID, userID := newTestIDs()

	eng1 := newTestEngagement(propertyID, ownerID, tenantID, userID, engagementDomain.EngagementTypeRental)
	eng2 := newTestEngagement(propertyID, ownerID, tenantID, userID, engagementDomain.EngagementTypeTax)

	repo.On("List", ctx, tenantID, (*engagementDomain.EngagementListFilters)(nil), 0, 20).
		Return([]*engagementDomain.Engagement{eng1, eng2}, int64(2), nil)

	resp, err := svc.ListEngagements(ctx, tenantID, nil, 0, 0)
	assert.NoError(t, err)
	assert.Equal(t, int64(2), resp.Total)
	assert.Len(t, resp.Engagements, 2)
	assert.Equal(t, 20, resp.Limit) // default limit

	repo.AssertExpectations(t)
}

func TestListEngagements_LimitClamped(t *testing.T) {
	repo := new(MockEngagementRepository)
	svc := NewEngagementService(repo)
	ctx := context.Background()
	tenantID := sharedDomain.NewID()

	repo.On("List", ctx, tenantID, (*engagementDomain.EngagementListFilters)(nil), 0, 100).
		Return([]*engagementDomain.Engagement{}, int64(0), nil)

	resp, err := svc.ListEngagements(ctx, tenantID, nil, 0, 200)
	assert.NoError(t, err)
	assert.Equal(t, 100, resp.Limit) // clamped to 100

	repo.AssertExpectations(t)
}

// --- ListByProperty Tests ---

func TestListByProperty_Success(t *testing.T) {
	repo := new(MockEngagementRepository)
	svc := NewEngagementService(repo)
	ctx := context.Background()
	tenantID, propertyID, ownerID, userID := newTestIDs()

	eng := newTestEngagement(propertyID, ownerID, tenantID, userID, engagementDomain.EngagementTypeRental)

	repo.On("FindByPropertyID", ctx, propertyID, tenantID).
		Return([]*engagementDomain.Engagement{eng}, nil)

	items, err := svc.ListByProperty(ctx, tenantID, propertyID)
	assert.NoError(t, err)
	assert.Len(t, items, 1)
	assert.Equal(t, propertyID, items[0].PropertyID)

	repo.AssertExpectations(t)
}

// --- ListByOwner Tests ---

func TestListByOwner_Success(t *testing.T) {
	repo := new(MockEngagementRepository)
	svc := NewEngagementService(repo)
	ctx := context.Background()
	tenantID, propertyID, ownerID, userID := newTestIDs()

	eng := newTestEngagement(propertyID, ownerID, tenantID, userID, engagementDomain.EngagementTypeTax)

	repo.On("FindByOwnerID", ctx, ownerID, tenantID).
		Return([]*engagementDomain.Engagement{eng}, nil)

	items, err := svc.ListByOwner(ctx, tenantID, ownerID)
	assert.NoError(t, err)
	assert.Len(t, items, 1)
	assert.Equal(t, ownerID, items[0].OwnerID)

	repo.AssertExpectations(t)
}

// --- UpdateEngagement Tests ---

func TestUpdateEngagement_Success(t *testing.T) {
	repo := new(MockEngagementRepository)
	svc := NewEngagementService(repo)
	ctx := context.Background()
	tenantID, propertyID, ownerID, userID := newTestIDs()

	eng := newTestEngagement(propertyID, ownerID, tenantID, userID, engagementDomain.EngagementTypeRental)
	engID := eng.ID

	repo.On("FindByID", ctx, engID, tenantID).Return(eng, nil)
	repo.On("Update", ctx, eng).Return(nil)

	now := time.Now().UTC()
	rate := 3.25
	notes := "Updated notes"
	req := UpdateEngagementRequest{
		StartDate:      &now,
		CommissionRate: &rate,
		Notes:          &notes,
	}

	resp, err := svc.UpdateEngagement(ctx, tenantID, engID, userID, req)
	assert.NoError(t, err)
	assert.NotNil(t, resp.StartDate)
	assert.NotNil(t, resp.CommissionRate)
	assert.Equal(t, "Updated notes", resp.Notes)

	repo.AssertExpectations(t)
}

func TestUpdateEngagement_NotFound(t *testing.T) {
	repo := new(MockEngagementRepository)
	svc := NewEngagementService(repo)
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	engID := sharedDomain.NewID()
	userID := sharedDomain.NewID()

	repo.On("FindByID", ctx, engID, tenantID).Return(nil, fmt.Errorf("not found"))

	notes := "test"
	_, err := svc.UpdateEngagement(ctx, tenantID, engID, userID, UpdateEngagementRequest{Notes: &notes})
	assert.Error(t, err)
}

// recordingCommissionSync captures what the engagement asks to be written as its rule.
type recordingCommissionSync struct {
	calls []EngagementCommission
	err   error
}

func (r *recordingCommissionSync) SetEngagementCommission(_ context.Context, _, _ sharedDomain.ID, c EngagementCommission) error {
	r.calls = append(r.calls, c)
	return r.err
}

// Changing the commission on the engagement page writes the rule payments use,
// with the change date; other edits don't touch it.
func TestUpdateEngagement_CommissionWritesRule(t *testing.T) {
	ctx := context.Background()
	tenantID, propertyID, ownerID, userID := newTestIDs()
	eng := newTestEngagement(propertyID, ownerID, tenantID, userID, engagementDomain.EngagementTypeRental)

	repo := new(MockEngagementRepository)
	repo.On("FindByID", ctx, eng.ID, tenantID).Return(eng, nil)
	repo.On("Update", ctx, eng).Return(nil)
	sync := &recordingCommissionSync{}
	svc := NewEngagementService(repo).WithCommissionSync(sync)

	rate := 8.0
	from := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	_, err := svc.UpdateEngagement(ctx, tenantID, eng.ID, userID, UpdateEngagementRequest{CommissionRate: &rate, CommissionEffectiveFrom: &from})
	assert.NoError(t, err)
	if assert.Len(t, sync.calls, 1) {
		assert.Equal(t, 8.0, *sync.calls[0].Rate)
		assert.Equal(t, from, *sync.calls[0].EffectiveFrom)
	}

	notes := "no commission change"
	_, err = svc.UpdateEngagement(ctx, tenantID, eng.ID, userID, UpdateEngagementRequest{Notes: &notes})
	assert.NoError(t, err)
	assert.Len(t, sync.calls, 1, "a non-commission edit writes no rule")
}

// If the rule can't be written, the engagement isn't updated either, so the page
// never shows a rate that isn't charged.
func TestUpdateEngagement_CommissionSyncFailureLeavesEngagement(t *testing.T) {
	ctx := context.Background()
	tenantID, propertyID, ownerID, userID := newTestIDs()
	eng := newTestEngagement(propertyID, ownerID, tenantID, userID, engagementDomain.EngagementTypeRental)

	repo := new(MockEngagementRepository)
	repo.On("FindByID", ctx, eng.ID, tenantID).Return(eng, nil)
	svc := NewEngagementService(repo).WithCommissionSync(&recordingCommissionSync{err: fmt.Errorf("db down")})

	rate := 8.0
	_, err := svc.UpdateEngagement(ctx, tenantID, eng.ID, userID, UpdateEngagementRequest{CommissionRate: &rate})
	assert.Error(t, err)
	repo.AssertNotCalled(t, "Update", mock.Anything, mock.Anything)
}
