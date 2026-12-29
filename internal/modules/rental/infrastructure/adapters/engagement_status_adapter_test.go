package adapters

import (
	"context"
	"errors"
	"testing"

	engagementDomain "maagi/internal/modules/engagement/domain"
	"maagi/internal/shared/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mockEngagementRepo is a minimal mock of the EngagementRepository interface
// for testing the EngagementStatusAdapter.
type mockEngagementRepo struct {
	findActiveResult *engagementDomain.Engagement
	findActiveErr    error
	findByResult     *engagementDomain.Engagement
	findByErr        error
}

func (m *mockEngagementRepo) FindActiveByPropertyAndType(
	ctx context.Context,
	propertyID domain.ID,
	engagementType engagementDomain.EngagementType,
	tenantID domain.ID,
) (*engagementDomain.Engagement, error) {
	return m.findActiveResult, m.findActiveErr
}

func (m *mockEngagementRepo) FindByPropertyAndType(
	ctx context.Context,
	propertyID domain.ID,
	engagementType engagementDomain.EngagementType,
	tenantID domain.ID,
) (*engagementDomain.Engagement, error) {
	return m.findByResult, m.findByErr
}

// Stubs for the remaining EngagementRepository interface methods.
func (m *mockEngagementRepo) Create(ctx context.Context, e *engagementDomain.Engagement) error {
	return nil
}
func (m *mockEngagementRepo) Update(ctx context.Context, e *engagementDomain.Engagement) error {
	return nil
}
func (m *mockEngagementRepo) FindByID(ctx context.Context, id, tenantID domain.ID) (*engagementDomain.Engagement, error) {
	return nil, nil
}
func (m *mockEngagementRepo) FindByPropertyID(ctx context.Context, propertyID, tenantID domain.ID) ([]*engagementDomain.Engagement, error) {
	return nil, nil
}
func (m *mockEngagementRepo) FindByOwnerID(ctx context.Context, ownerID, tenantID domain.ID) ([]*engagementDomain.Engagement, error) {
	return nil, nil
}
func (m *mockEngagementRepo) List(ctx context.Context, tenantID domain.ID, filters *engagementDomain.EngagementListFilters, offset, limit int) ([]*engagementDomain.Engagement, int64, error) {
	return nil, 0, nil
}
func (m *mockEngagementRepo) GetStatistics(ctx context.Context, tenantID domain.ID) (*engagementDomain.EngagementStatistics, error) {
	return nil, nil
}
func (m *mockEngagementRepo) LookupPropertyOwner(ctx context.Context, propertyID, tenantID domain.ID) (domain.ID, error) {
	return domain.ID{}, nil
}

// --- HasActiveEngagement Tests ---

func TestEngagementStatusAdapter_HasActiveEngagement_True(t *testing.T) {
	engagement := &engagementDomain.Engagement{
		Status: engagementDomain.EngagementStatusActive,
	}

	repo := &mockEngagementRepo{findActiveResult: engagement}
	adapter := NewEngagementStatusAdapter(repo)

	propertyID := domain.NewID()
	tenantID := domain.NewID()

	hasActive, err := adapter.HasActiveEngagement(context.Background(), propertyID, tenantID, "rental")
	require.NoError(t, err)
	assert.True(t, hasActive)
}

func TestEngagementStatusAdapter_HasActiveEngagement_False(t *testing.T) {
	repo := &mockEngagementRepo{findActiveResult: nil}
	adapter := NewEngagementStatusAdapter(repo)

	propertyID := domain.NewID()
	tenantID := domain.NewID()

	hasActive, err := adapter.HasActiveEngagement(context.Background(), propertyID, tenantID, "rental")
	require.NoError(t, err)
	assert.False(t, hasActive)
}

func TestEngagementStatusAdapter_HasActiveEngagement_Error(t *testing.T) {
	expectedErr := errors.New("database connection failed")
	repo := &mockEngagementRepo{findActiveErr: expectedErr}
	adapter := NewEngagementStatusAdapter(repo)

	propertyID := domain.NewID()
	tenantID := domain.NewID()

	hasActive, err := adapter.HasActiveEngagement(context.Background(), propertyID, tenantID, "rental")
	assert.Error(t, err)
	assert.False(t, hasActive)
	assert.Equal(t, expectedErr, err)
}

// --- IsEngagementClosed Tests ---

func TestEngagementStatusAdapter_IsEngagementClosed_True(t *testing.T) {
	engagement := &engagementDomain.Engagement{
		Status: engagementDomain.EngagementStatusClosed,
	}

	repo := &mockEngagementRepo{findByResult: engagement}
	adapter := NewEngagementStatusAdapter(repo)

	propertyID := domain.NewID()
	tenantID := domain.NewID()

	isClosed, err := adapter.IsEngagementClosed(context.Background(), propertyID, tenantID, "rental")
	require.NoError(t, err)
	assert.True(t, isClosed)
}

func TestEngagementStatusAdapter_IsEngagementClosed_False_Active(t *testing.T) {
	engagement := &engagementDomain.Engagement{
		Status: engagementDomain.EngagementStatusActive,
	}

	repo := &mockEngagementRepo{findByResult: engagement}
	adapter := NewEngagementStatusAdapter(repo)

	propertyID := domain.NewID()
	tenantID := domain.NewID()

	isClosed, err := adapter.IsEngagementClosed(context.Background(), propertyID, tenantID, "rental")
	require.NoError(t, err)
	assert.False(t, isClosed)
}

func TestEngagementStatusAdapter_IsEngagementClosed_False_Paused(t *testing.T) {
	engagement := &engagementDomain.Engagement{
		Status: engagementDomain.EngagementStatusPaused,
	}

	repo := &mockEngagementRepo{findByResult: engagement}
	adapter := NewEngagementStatusAdapter(repo)

	propertyID := domain.NewID()
	tenantID := domain.NewID()

	isClosed, err := adapter.IsEngagementClosed(context.Background(), propertyID, tenantID, "rental")
	require.NoError(t, err)
	assert.False(t, isClosed)
}

func TestEngagementStatusAdapter_IsEngagementClosed_NoEngagementFound(t *testing.T) {
	// When no engagement exists, IsEngagementClosed returns false (fail-open).
	repo := &mockEngagementRepo{findByResult: nil}
	adapter := NewEngagementStatusAdapter(repo)

	propertyID := domain.NewID()
	tenantID := domain.NewID()

	isClosed, err := adapter.IsEngagementClosed(context.Background(), propertyID, tenantID, "rental")
	require.NoError(t, err)
	assert.False(t, isClosed, "No engagement found should return false, not closed")
}

func TestEngagementStatusAdapter_IsEngagementClosed_Error(t *testing.T) {
	expectedErr := errors.New("repository error")
	repo := &mockEngagementRepo{findByErr: expectedErr}
	adapter := NewEngagementStatusAdapter(repo)

	propertyID := domain.NewID()
	tenantID := domain.NewID()

	isClosed, err := adapter.IsEngagementClosed(context.Background(), propertyID, tenantID, "rental")
	assert.Error(t, err)
	assert.False(t, isClosed)
	assert.Equal(t, expectedErr, err)
}

// --- Engagement Type Tests ---

func TestEngagementStatusAdapter_HasActiveEngagement_EngagementTypes(t *testing.T) {
	// Verify the adapter passes engagement type correctly
	tests := []string{"rental", "sales", "tax"}

	for _, engType := range tests {
		t.Run(engType, func(t *testing.T) {
			engagement := &engagementDomain.Engagement{
				Status: engagementDomain.EngagementStatusActive,
			}

			repo := &mockEngagementRepo{findActiveResult: engagement}
			adapter := NewEngagementStatusAdapter(repo)

			hasActive, err := adapter.HasActiveEngagement(
				context.Background(),
				domain.NewID(),
				domain.NewID(),
				engType,
			)
			require.NoError(t, err)
			assert.True(t, hasActive)
		})
	}
}

// A property that has a closed engagement and an active one is "active": the closed
// one must not decide the lease rules.
func TestEngagementStatusAdapter_ActiveWinsOverClosed(t *testing.T) {
	active := &engagementDomain.Engagement{Status: engagementDomain.EngagementStatusActive}
	closed := &engagementDomain.Engagement{Status: engagementDomain.EngagementStatusClosed}
	repo := &mockEngagementRepo{findActiveResult: active, findByResult: closed}
	adapter := NewEngagementStatusAdapter(repo)

	status, found, err := adapter.GetEngagementStatus(context.Background(), domain.NewID(), domain.NewID(), "rental")
	require.NoError(t, err)
	assert.True(t, found)
	assert.Equal(t, "active", status)

	isClosed, err := adapter.IsEngagementClosed(context.Background(), domain.NewID(), domain.NewID(), "rental")
	require.NoError(t, err)
	assert.False(t, isClosed)

	id, err := adapter.EngagementID(context.Background(), domain.NewID(), domain.NewID(), "rental")
	require.NoError(t, err)
	require.NotNil(t, id)
	assert.Equal(t, active.GetID(), *id)
}
