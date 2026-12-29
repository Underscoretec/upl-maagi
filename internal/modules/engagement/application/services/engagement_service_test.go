package services

import (
	"context"
	"fmt"
	"maagi/internal/shared/infrastructure/messaging/outbox/outboxtest"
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
		Return(nil, nil).Maybe()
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
		Return(nil, nil).Maybe()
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

func TestCreateEngagement_WhileAnotherIsActive(t *testing.T) {
	// A replacement can be prepared as a draft while the current engagement runs.
	repo := new(MockEngagementRepository)
	svc := NewEngagementService(repo)
	ctx := context.Background()
	tenantID, propertyID, ownerID, userID := newTestIDs()
	repo.On("Create", ctx, mock.AnythingOfType("*domain.Engagement")).Return(nil)

	resp, err := svc.CreateEngagement(ctx, tenantID, userID, CreateEngagementRequest{
		PropertyID: propertyID, OwnerID: ownerID, EngagementType: "rental",
	})
	assert.NoError(t, err)
	assert.Equal(t, "draft", resp.Status)
	repo.AssertNotCalled(t, "FindActiveByPropertyAndType", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
}

func TestCreateEngagement_RepoError(t *testing.T) {
	repo := new(MockEngagementRepository)
	svc := NewEngagementService(repo)
	ctx := context.Background()
	tenantID, propertyID, ownerID, userID := newTestIDs()

	repo.On("FindActiveByPropertyAndType", ctx, propertyID, engagementDomain.EngagementTypeRental, tenantID).
		Return(nil, nil).Maybe()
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

type recordingOwnerAccounts struct {
	calls                int
	tenant, owner, actor sharedDomain.ID
	rate                 *float64
}

func (r *recordingOwnerAccounts) EnsureOwnerAccount(_ context.Context, tenantID, ownerID, by sharedDomain.ID, rate *float64) {
	r.calls++
	r.tenant, r.owner, r.actor, r.rate = tenantID, ownerID, by, rate
}

// Activating an engagement opens the owner's ledger account; a refused activation does not.
func TestActivateEngagement_OpensTheOwnerAccount(t *testing.T) {
	repo := new(MockEngagementRepository)
	accounts := &recordingOwnerAccounts{}
	svc := NewEngagementService(repo).WithOwnerAccounts(accounts)
	ctx := context.Background()
	tenantID, propertyID, ownerID, userID := newTestIDs()
	eng := newTestEngagement(propertyID, ownerID, tenantID, userID, engagementDomain.EngagementTypeRental)
	rate := 8.5
	eng.CommissionRate = &rate
	repo.On("FindByID", ctx, eng.ID, tenantID).Return(eng, nil)
	repo.On("FindActiveByPropertyAndType", ctx, propertyID, engagementDomain.EngagementTypeRental, tenantID).Return(nil, nil)
	repo.On("Update", ctx, eng).Return(nil)

	_, err := svc.ActivateEngagement(ctx, tenantID, eng.ID, userID)
	assert.NoError(t, err)
	assert.Equal(t, 1, accounts.calls)
	assert.Equal(t, ownerID, accounts.owner)
	assert.Equal(t, tenantID, accounts.tenant)
	assert.Equal(t, userID, accounts.actor)
	if assert.NotNil(t, accounts.rate) {
		assert.Equal(t, 8.5, *accounts.rate, "the engagement's percentage rate")
	}

	// A caller that opens the account itself (the import) asks the activation not to.
	other := newTestEngagement(propertyID, ownerID, tenantID, userID, engagementDomain.EngagementTypeTax)
	repo.On("FindByID", mock.Anything, other.ID, tenantID).Return(other, nil)
	repo.On("FindActiveByPropertyAndType", mock.Anything, propertyID, engagementDomain.EngagementTypeTax, tenantID).Return(nil, nil)
	repo.On("Update", mock.Anything, other).Return(nil)
	_, err = svc.ActivateEngagement(WithoutOwnerAccountOpening(ctx), tenantID, other.ID, userID)
	assert.NoError(t, err)
	assert.Equal(t, 1, accounts.calls, "no account opening for the import")

	blocked := newTestEngagement(propertyID, ownerID, tenantID, userID, engagementDomain.EngagementTypeRental)
	svc2 := NewEngagementService(repoWithActive(ctx, blocked, eng, tenantID, propertyID)).WithOwnerAccounts(accounts)
	_, err = svc2.ActivateEngagement(ctx, tenantID, blocked.ID, userID)
	assert.Error(t, err)
	assert.Equal(t, 1, accounts.calls, "a refused activation opens nothing")
}

// repoWithActive finds eng and an active engagement of the same type on the property.
func repoWithActive(ctx context.Context, eng, active *engagementDomain.Engagement, tenantID, propertyID sharedDomain.ID) *MockEngagementRepository {
	r := new(MockEngagementRepository)
	r.On("FindByID", ctx, eng.ID, tenantID).Return(eng, nil)
	r.On("FindActiveByPropertyAndType", ctx, propertyID, engagementDomain.EngagementTypeRental, tenantID).Return(active, nil)
	return r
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

func TestCloseEngagementOn_SetsEndDate(t *testing.T) {
	repo := new(MockEngagementRepository)
	svc := NewEngagementService(repo)
	svc.now = func() time.Time { return time.Date(2026, 11, 27, 22, 0, 0, 0, time.UTC) }
	ctx := context.Background()
	tenantID, propertyID, ownerID, userID := newTestIDs()

	eng := newTestEngagement(propertyID, ownerID, tenantID, userID, engagementDomain.EngagementTypeRental)
	_ = eng.Activate(userID)
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	eng.StartDate = &start
	repo.On("FindByID", ctx, eng.ID, tenantID).Return(eng, nil)
	repo.On("Update", ctx, eng).Return(nil)

	resp, err := svc.CloseEngagementOn(ctx, tenantID, eng.ID, userID, nil)
	assert.NoError(t, err)
	assert.Equal(t, "closed", resp.Status)
	assert.Equal(t, "2026-11-27", resp.EndDate.Format("2006-01-02"))
}

func TestCloseEngagementOn_RejectsFutureDate(t *testing.T) {
	repo := new(MockEngagementRepository)
	svc := NewEngagementService(repo)
	svc.now = func() time.Time { return time.Date(2026, 11, 27, 0, 0, 0, 0, time.UTC) }
	ctx := context.Background()
	tenantID, propertyID, ownerID, userID := newTestIDs()

	eng := newTestEngagement(propertyID, ownerID, tenantID, userID, engagementDomain.EngagementTypeRental)
	_ = eng.Activate(userID)
	repo.On("FindByID", ctx, eng.ID, tenantID).Return(eng, nil)

	future := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	_, err := svc.CloseEngagementOn(ctx, tenantID, eng.ID, userID, &future)
	var de *sharedDomain.DomainError
	assert.ErrorAs(t, err, &de)
	assert.Equal(t, "ENGAGEMENT_CLOSE_DATE_IN_FUTURE", de.Type)
	repo.AssertNotCalled(t, "Update")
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

func f64(v float64) *float64 { return &v }

// TestCreateEngagement_TieredCommission stores the bands and hands them to the
// commission rule sync.
func TestCreateEngagement_TieredCommission(t *testing.T) {
	repo := new(MockEngagementRepository)
	sync := &recordingCommissionSync{}
	svc := NewEngagementService(repo).WithCommissionSync(sync)
	ctx := context.Background()
	tenantID, propertyID, ownerID, userID := newTestIDs()
	repo.On("FindActiveByPropertyAndType", ctx, propertyID, engagementDomain.EngagementTypeRental, tenantID).Return(nil, nil).Maybe()
	repo.On("Create", ctx, mock.AnythingOfType("*domain.Engagement")).Return(nil)

	tiers := []engagementDomain.CommissionBand{{UpTo: f64(500_000), Rate: 8}, {Rate: 5}}
	resp, err := svc.CreateEngagement(ctx, tenantID, userID, CreateEngagementRequest{
		PropertyID: propertyID, OwnerID: ownerID, EngagementType: "rental",
		CommissionType: "tiered", CommissionTiers: tiers, CommissionTierMode: "progressive",
	})
	assert.NoError(t, err)
	assert.Equal(t, "tiered", resp.CommissionType)
	assert.Equal(t, tiers, resp.CommissionTiers)
	if assert.Len(t, sync.calls, 1) {
		assert.Equal(t, "tiered", sync.calls[0].Type)
		assert.Equal(t, tiers, sync.calls[0].Tiers)
		assert.Equal(t, "progressive", sync.calls[0].TierMode)
	}
}

// TestCreateEngagement_CommissionValidation refuses commissions the rule engine
// can't charge, with a code the screen translates.
func TestCreateEngagement_CommissionValidation(t *testing.T) {
	cases := []struct {
		name string
		req  CreateEngagementRequest
		code string
	}{
		{"unknown type", CreateEngagementRequest{CommissionType: "flat"}, "ENGAGEMENT_COMMISSION_TYPE_INVALID"},
		{"rate over 100", CreateEngagementRequest{CommissionRate: f64(120)}, "ENGAGEMENT_COMMISSION_RATE_INVALID"},
		{"negative fixed", CreateEngagementRequest{CommissionType: "fixed", CommissionAmount: f64(-1)}, "ENGAGEMENT_COMMISSION_AMOUNT_INVALID"},
		{"tiered without bands", CreateEngagementRequest{CommissionType: "tiered"}, "ENGAGEMENT_COMMISSION_TIERS_REQUIRED"},
		{"tiered not ascending", CreateEngagementRequest{CommissionType: "tiered",
			CommissionTiers: []engagementDomain.CommissionBand{{UpTo: f64(500_000), Rate: 8}, {UpTo: f64(300_000), Rate: 6}, {Rate: 5}}}, "ENGAGEMENT_COMMISSION_TIERS_NOT_ASCENDING"},
		{"tiered last band closed", CreateEngagementRequest{CommissionType: "tiered",
			CommissionTiers: []engagementDomain.CommissionBand{{UpTo: f64(500_000), Rate: 8}}}, "ENGAGEMENT_COMMISSION_TIER_OPEN_REQUIRED"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			repo := new(MockEngagementRepository)
			svc := NewEngagementService(repo)
			ctx := context.Background()
			tenantID, propertyID, ownerID, userID := newTestIDs()
			repo.On("FindActiveByPropertyAndType", ctx, propertyID, engagementDomain.EngagementTypeRental, tenantID).Return(nil, nil).Maybe()
			c.req.PropertyID, c.req.OwnerID, c.req.EngagementType = propertyID, ownerID, "rental"

			_, err := svc.CreateEngagement(ctx, tenantID, userID, c.req)
			var de *sharedDomain.DomainError
			if assert.ErrorAs(t, err, &de) {
				assert.Equal(t, c.code, de.Type)
			}
			repo.AssertNotCalled(t, "Create", mock.Anything, mock.Anything)
		})
	}
}

// TestCreateEngagement_ZeroFixedFee accepts a fee of zero (a tax engagement the
// agency runs without charging).
func TestCreateEngagement_ZeroFixedFee(t *testing.T) {
	repo := new(MockEngagementRepository)
	sync := &recordingCommissionSync{}
	svc := NewEngagementService(repo).WithCommissionSync(sync)
	ctx := context.Background()
	tenantID, propertyID, ownerID, userID := newTestIDs()
	repo.On("FindActiveByPropertyAndType", ctx, propertyID, engagementDomain.EngagementTypeTax, tenantID).Return(nil, nil).Maybe()
	repo.On("Create", ctx, mock.AnythingOfType("*domain.Engagement")).Return(nil)

	_, err := svc.CreateEngagement(ctx, tenantID, userID, CreateEngagementRequest{
		PropertyID: propertyID, OwnerID: ownerID, EngagementType: "tax",
		CommissionType: "fixed", CommissionAmount: f64(0),
	})
	assert.NoError(t, err)
	assert.Len(t, sync.calls, 1)
}

// Each change writes the engagement's events to the outbox (once: they are cleared
// after), so the sales and financial handlers on engagement.* receive them.
func TestEngagementEvents_WrittenToTheOutbox(t *testing.T) {
	repo := new(MockEngagementRepository)
	box := outboxtest.NewFake()
	svc := NewEngagementService(repo).WithOutbox(box)
	ctx := context.Background()
	tenantID, propertyID, ownerID, userID := newTestIDs()

	repo.On("FindActiveByPropertyAndType", mock.Anything, propertyID, engagementDomain.EngagementTypeRental, tenantID).Return(nil, nil)
	repo.On("Create", mock.Anything, mock.Anything).Return(nil)
	_, err := svc.CreateEngagement(ctx, tenantID, userID, CreateEngagementRequest{PropertyID: propertyID, OwnerID: ownerID, EngagementType: "rental"})
	assert.NoError(t, err)
	assert.Equal(t, []string{"engagement.created"}, box.EventTypes())

	eng := newTestEngagement(propertyID, ownerID, tenantID, userID, engagementDomain.EngagementTypeRental)
	eng.ClearEvents()
	repo.On("FindByID", mock.Anything, eng.ID, tenantID).Return(eng, nil)
	repo.On("Update", mock.Anything, eng).Return(nil)
	box.Reset()
	_, err = svc.ActivateEngagement(ctx, tenantID, eng.ID, userID)
	assert.NoError(t, err)
	_, err = svc.PauseEngagement(ctx, tenantID, eng.ID, userID)
	assert.NoError(t, err)
	_, err = svc.CloseEngagement(ctx, tenantID, eng.ID, userID)
	assert.NoError(t, err)
	assert.Equal(t, []string{"engagement.activated", "engagement.paused", "engagement.closed"}, box.EventTypes())
	assert.Empty(t, eng.GetEvents(), "events are cleared once written")
}
