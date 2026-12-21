package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
)

// ---------------------------------------------------------------------------
// Mocks
// ---------------------------------------------------------------------------

// mockLeaseNumberingRepo satisfies rentalDomain.LeaseNumberingRepository.
type mockLeaseNumberingRepo struct {
	mock.Mock
}

func (m *mockLeaseNumberingRepo) GetActiveScheme(ctx context.Context, tenantID domain.ID) (*rentalDomain.LeaseNumberingScheme, error) {
	args := m.Called(ctx, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*rentalDomain.LeaseNumberingScheme), args.Error(1)
}

func (m *mockLeaseNumberingRepo) SaveScheme(ctx context.Context, scheme *rentalDomain.LeaseNumberingScheme) error {
	args := m.Called(ctx, scheme)
	return args.Error(0)
}

func (m *mockLeaseNumberingRepo) ArchiveScheme(ctx context.Context, schemeID domain.ID) error {
	args := m.Called(ctx, schemeID)
	return args.Error(0)
}

func (m *mockLeaseNumberingRepo) ListSchemeHistory(ctx context.Context, tenantID domain.ID) ([]*rentalDomain.LeaseNumberingScheme, error) {
	args := m.Called(ctx, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*rentalDomain.LeaseNumberingScheme), args.Error(1)
}

func (m *mockLeaseNumberingRepo) NextSequenceValue(ctx context.Context, tenantID domain.ID, scopeKey string) (int64, error) {
	args := m.Called(ctx, tenantID, scopeKey)
	return args.Get(0).(int64), args.Error(1)
}

func (m *mockLeaseNumberingRepo) SetSequenceValue(ctx context.Context, tenantID domain.ID, scopeKey string, value int64) error {
	args := m.Called(ctx, tenantID, scopeKey, value)
	return args.Error(0)
}

func (m *mockLeaseNumberingRepo) FindLeaseNumberConflicts(ctx context.Context, tenantID domain.ID, numbers []string) ([]string, error) {
	args := m.Called(ctx, tenantID, numbers)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]string), args.Error(1)
}

// ---------------------------------------------------------------------------
// Helper builders
// ---------------------------------------------------------------------------

func validScheme(tenantID domain.ID) *rentalDomain.LeaseNumberingScheme {
	return &rentalDomain.LeaseNumberingScheme{
		ID:            domain.NewID(),
		TenantID:      tenantID,
		Template:      "{PREFIX}-{YYYY}-{SEQ:4}",
		Prefix:        "LSE",
		SeqResetMode:  rentalDomain.SeqResetYearly,
		SeqPadding:    4,
		EffectiveFrom: time.Now(),
		CreatedBy:     domain.NewID(),
	}
}

// ---------------------------------------------------------------------------
// GetActiveScheme
// ---------------------------------------------------------------------------

func TestLeaseNumberingService_GetActiveScheme_ReturnsDBSchemeWhenExists(t *testing.T) {
	ctx := context.Background()
	tenantID := domain.NewID()

	repo := new(mockLeaseNumberingRepo)
	dbScheme := validScheme(tenantID)
	repo.On("GetActiveScheme", ctx, tenantID).Return(dbScheme, nil)

	svc := NewLeaseNumberingService(repo, nil, nil)
	result, err := svc.GetActiveScheme(ctx, tenantID)

	require.NoError(t, err)
	assert.Equal(t, dbScheme.ID, result.ID, "should return the stored scheme")
	assert.Equal(t, dbScheme.Template, result.Template)
	repo.AssertExpectations(t)
}

func TestLeaseNumberingService_GetActiveScheme_FallsBackToDefaultWhenNoneInDB(t *testing.T) {
	ctx := context.Background()
	tenantID := domain.NewID()

	repo := new(mockLeaseNumberingRepo)
	repo.On("GetActiveScheme", ctx, tenantID).Return(nil, nil) // nil, nil = not found

	svc := NewLeaseNumberingService(repo, nil, nil)
	result, err := svc.GetActiveScheme(ctx, tenantID)

	require.NoError(t, err)
	require.NotNil(t, result)
	def := rentalDomain.DefaultLeaseNumberingScheme()
	assert.Equal(t, def.Template, result.Template, "should fall back to the default template")
	repo.AssertExpectations(t)
}

func TestLeaseNumberingService_GetActiveScheme_PropagatesRepoError(t *testing.T) {
	ctx := context.Background()
	tenantID := domain.NewID()
	dbErr := errors.New("db connection refused")

	repo := new(mockLeaseNumberingRepo)
	repo.On("GetActiveScheme", ctx, tenantID).Return(nil, dbErr)

	svc := NewLeaseNumberingService(repo, nil, nil)
	result, err := svc.GetActiveScheme(ctx, tenantID)

	assert.Nil(t, result)
	require.Error(t, err)
	assert.ErrorContains(t, err, "db connection refused")
	repo.AssertExpectations(t)
}

// ---------------------------------------------------------------------------
// UpdateScheme
// ---------------------------------------------------------------------------

func TestLeaseNumberingService_UpdateScheme_ArchivesOldAndCreatesNew(t *testing.T) {
	ctx := context.Background()
	tenantID := domain.NewID()
	userID := domain.NewID()

	existingScheme := validScheme(tenantID)

	repo := new(mockLeaseNumberingRepo)
	repo.On("GetActiveScheme", ctx, tenantID).Return(existingScheme, nil)
	repo.On("ArchiveScheme", ctx, existingScheme.ID).Return(nil)
	repo.On("SaveScheme", ctx, mock.AnythingOfType("*domain.LeaseNumberingScheme")).Return(nil)
	// SetSequenceValue called because startingNumber = 1 > 0.
	repo.On("SetSequenceValue", ctx, tenantID, mock.AnythingOfType("string"), int64(1)).Return(nil)

	// We pass a nil db because the test exercises UpdateScheme logic; the confirmed-flag
	// update will fail silently (non-fatal path) since db is nil.
	svc := NewLeaseNumberingService(repo, nil, nil)
	scheme, err := svc.UpdateScheme(
		ctx, tenantID, userID,
		"{PREFIX}-{YYYY}-{SEQ:4}", "LSE",
		rentalDomain.SeqResetYearly, 4, 1,
	)

	require.NoError(t, err)
	require.NotNil(t, scheme)
	assert.Equal(t, tenantID, scheme.TenantID)
	assert.Equal(t, "{PREFIX}-{YYYY}-{SEQ:4}", scheme.Template)
	assert.Equal(t, "LSE", scheme.Prefix)
	assert.Equal(t, rentalDomain.SeqResetYearly, scheme.SeqResetMode)
	assert.Equal(t, 4, scheme.SeqPadding)

	repo.AssertCalled(t, "ArchiveScheme", ctx, existingScheme.ID)
	repo.AssertCalled(t, "SaveScheme", ctx, mock.AnythingOfType("*domain.LeaseNumberingScheme"))
	repo.AssertCalled(t, "SetSequenceValue", ctx, tenantID, mock.AnythingOfType("string"), int64(1))
}

func TestLeaseNumberingService_UpdateScheme_NoExistingScheme(t *testing.T) {
	ctx := context.Background()
	tenantID := domain.NewID()
	userID := domain.NewID()

	repo := new(mockLeaseNumberingRepo)
	repo.On("GetActiveScheme", ctx, tenantID).Return(nil, nil)
	repo.On("SaveScheme", ctx, mock.AnythingOfType("*domain.LeaseNumberingScheme")).Return(nil)
	repo.On("SetSequenceValue", ctx, tenantID, mock.AnythingOfType("string"), int64(100)).Return(nil)

	svc := NewLeaseNumberingService(repo, nil, nil)
	scheme, err := svc.UpdateScheme(
		ctx, tenantID, userID,
		"{RAND}", "",
		rentalDomain.SeqResetNever, 4, 100,
	)

	require.NoError(t, err)
	require.NotNil(t, scheme)
	// Archive should NOT have been called because there was no existing scheme.
	repo.AssertNotCalled(t, "ArchiveScheme", mock.Anything, mock.Anything)
}

func TestLeaseNumberingService_UpdateScheme_RejectsInvalidTemplate(t *testing.T) {
	ctx := context.Background()
	tenantID := domain.NewID()
	userID := domain.NewID()

	repo := new(mockLeaseNumberingRepo)
	svc := NewLeaseNumberingService(repo, nil, nil)

	// Template has no uniqueness token — must fail validation before hitting the DB.
	scheme, err := svc.UpdateScheme(
		ctx, tenantID, userID,
		"STATIC-ONLY", "LSE",
		rentalDomain.SeqResetYearly, 4, 1,
	)

	assert.Nil(t, scheme)
	require.Error(t, err)
	assert.ErrorContains(t, err, "template must contain at least one uniqueness token")
	repo.AssertNotCalled(t, "GetActiveScheme", mock.Anything, mock.Anything)
}

// ---------------------------------------------------------------------------
// GetSchemeHistory
// ---------------------------------------------------------------------------

func TestLeaseNumberingService_GetSchemeHistory_DelegatesToRepo(t *testing.T) {
	ctx := context.Background()
	tenantID := domain.NewID()

	scheme1 := validScheme(tenantID)
	now := time.Now()
	scheme1.ReplacedAt = &now // archived
	scheme2 := validScheme(tenantID)

	repo := new(mockLeaseNumberingRepo)
	repo.On("ListSchemeHistory", ctx, tenantID).Return([]*rentalDomain.LeaseNumberingScheme{scheme2, scheme1}, nil)

	svc := NewLeaseNumberingService(repo, nil, nil)
	history, err := svc.GetSchemeHistory(ctx, tenantID)

	require.NoError(t, err)
	assert.Len(t, history, 2)
	assert.Equal(t, scheme2.ID, history[0].ID, "newest scheme should be first")
	repo.AssertExpectations(t)
}

func TestLeaseNumberingService_GetSchemeHistory_ReturnsErrorOnRepoFailure(t *testing.T) {
	ctx := context.Background()
	tenantID := domain.NewID()

	repo := new(mockLeaseNumberingRepo)
	repo.On("ListSchemeHistory", ctx, tenantID).Return(nil, errors.New("query failed"))

	svc := NewLeaseNumberingService(repo, nil, nil)
	history, err := svc.GetSchemeHistory(ctx, tenantID)

	assert.Nil(t, history)
	require.Error(t, err)
	assert.ErrorContains(t, err, "query failed")
}

// ---------------------------------------------------------------------------
// PreviewScheme
// ---------------------------------------------------------------------------

func TestLeaseNumberingService_PreviewScheme_GeneratesThreeSamples(t *testing.T) {
	ctx := context.Background()
	tenantID := domain.NewID()

	repo := new(mockLeaseNumberingRepo)
	// Collision check — return no conflicts.
	repo.On("FindLeaseNumberConflicts", ctx, tenantID, mock.AnythingOfType("[]string")).
		Return([]string{}, nil)

	svc := NewLeaseNumberingService(repo, nil, nil)
	samples, conflicts, err := svc.PreviewScheme(
		ctx, tenantID,
		"{PREFIX}-{YYYY}-{SEQ:4}", "TST",
		rentalDomain.SeqResetYearly, 4, 1,
	)

	require.NoError(t, err)
	assert.Len(t, samples, 3, "must always return exactly 3 preview samples")
	assert.Empty(t, conflicts)

	yearStr := time.Now().Format("2006")
	for _, s := range samples {
		assert.Contains(t, s, "TST", "prefix token should be resolved")
		assert.Contains(t, s, yearStr, "year token should be resolved")
	}
	repo.AssertExpectations(t)
}

func TestLeaseNumberingService_PreviewScheme_ReportsCollisions(t *testing.T) {
	ctx := context.Background()
	tenantID := domain.NewID()

	// conflictingRepo handles FindLeaseNumberConflicts by returning the first sample as a conflict.
	repoConflict := &conflictingRepo{tenantID: tenantID}

	svc := NewLeaseNumberingService(repoConflict, nil, nil)
	samples, conflicts, err := svc.PreviewScheme(
		ctx, tenantID,
		"{RAND}", "",
		rentalDomain.SeqResetNever, 4, 1,
	)

	require.NoError(t, err)
	assert.Len(t, samples, 3)
	assert.Len(t, conflicts, 1, "first sample should be reported as conflict")
	assert.Equal(t, samples[0], conflicts[0])
}

func TestLeaseNumberingService_PreviewScheme_RejectsInvalidTemplate(t *testing.T) {
	ctx := context.Background()
	tenantID := domain.NewID()

	repo := new(mockLeaseNumberingRepo)
	svc := NewLeaseNumberingService(repo, nil, nil)

	_, _, err := svc.PreviewScheme(
		ctx, tenantID,
		"NO-UNIQUENESS", "X",
		rentalDomain.SeqResetYearly, 4, 1,
	)

	require.Error(t, err)
	assert.ErrorContains(t, err, "template must contain at least one uniqueness token")
	repo.AssertNotCalled(t, "FindLeaseNumberConflicts", mock.Anything, mock.Anything, mock.Anything)
}

// conflictingRepo returns the first generated number as a conflict, using the real
// previewSequenceRepo counter so we can deterministically capture the first sample.
type conflictingRepo struct {
	captured []string
	tenantID domain.ID
}

func (r *conflictingRepo) GetActiveScheme(_ context.Context, _ domain.ID) (*rentalDomain.LeaseNumberingScheme, error) {
	panic("unexpected call")
}
func (r *conflictingRepo) SaveScheme(_ context.Context, _ *rentalDomain.LeaseNumberingScheme) error {
	panic("unexpected call")
}
func (r *conflictingRepo) ArchiveScheme(_ context.Context, _ domain.ID) error {
	panic("unexpected call")
}
func (r *conflictingRepo) ListSchemeHistory(_ context.Context, _ domain.ID) ([]*rentalDomain.LeaseNumberingScheme, error) {
	panic("unexpected call")
}
func (r *conflictingRepo) NextSequenceValue(_ context.Context, _ domain.ID, _ string) (int64, error) {
	panic("unexpected: {RAND} template should not call NextSequenceValue")
}
func (r *conflictingRepo) SetSequenceValue(_ context.Context, _ domain.ID, _ string, _ int64) error {
	panic("unexpected call")
}
func (r *conflictingRepo) FindLeaseNumberConflicts(_ context.Context, _ domain.ID, numbers []string) ([]string, error) {
	if len(numbers) == 0 {
		return nil, nil
	}
	// Report the first number as a conflict.
	return []string{numbers[0]}, nil
}

// ---------------------------------------------------------------------------
// ConfirmScheme / IsSchemeConfirmed — these interact with a real *gorm.DB which
// is not available in unit tests. We verify the service wires correctly and that
// the error is propagated when db is nil.
// ---------------------------------------------------------------------------

func TestLeaseNumberingService_ConfirmScheme_ReturnsErrorWhenDBNil(t *testing.T) {
	ctx := context.Background()
	tenantID := domain.NewID()

	repo := new(mockLeaseNumberingRepo)
	svc := NewLeaseNumberingService(repo, nil, nil) // nil db

	err := svc.ConfirmScheme(ctx, tenantID)

	// Expect an error because the db is nil (GORM panics or returns nil-pointer error).
	// We just verify the method propagates an error rather than silently succeeding.
	assert.Error(t, err, "should return an error when db is nil")
}

func TestLeaseNumberingService_IsSchemeConfirmed_ReturnsErrorWhenDBNil(t *testing.T) {
	ctx := context.Background()
	tenantID := domain.NewID()

	repo := new(mockLeaseNumberingRepo)
	svc := NewLeaseNumberingService(repo, nil, nil) // nil db

	confirmed, err := svc.IsSchemeConfirmed(ctx, tenantID)

	assert.False(t, confirmed)
	assert.Error(t, err, "should return an error when db is nil")
}
