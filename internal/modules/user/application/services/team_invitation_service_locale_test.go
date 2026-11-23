package services

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"maagi/internal/shared/domain"
)

// MockTenantLanguageLookup is a mock for TenantLanguageLookup
type MockTenantLanguageLookup struct {
	mock.Mock
}

func (m *MockTenantLanguageLookup) GetPrimaryLanguage(ctx context.Context, tenantID domain.ID) (string, error) {
	args := m.Called(ctx, tenantID)
	return args.String(0), args.Error(1)
}

func (m *MockTenantLanguageLookup) GetTenantName(ctx context.Context, tenantID domain.ID) (string, error) {
	args := m.Called(ctx, tenantID)
	return args.String(0), args.Error(1)
}

// MockLocaleLogger is a minimal mock logger for locale tests
type MockLocaleLogger struct {
	mock.Mock
}

func (m *MockLocaleLogger) Info(msg string, fields ...domain.Field)  {}
func (m *MockLocaleLogger) Error(msg string, fields ...domain.Field) {}
func (m *MockLocaleLogger) Warn(msg string, fields ...domain.Field)  {}
func (m *MockLocaleLogger) Debug(msg string, fields ...domain.Field) {}
func (m *MockLocaleLogger) Fatal(msg string, fields ...domain.Field) {}
func (m *MockLocaleLogger) With(fields ...domain.Field) domain.Logger { return m }

func TestResolveLocale_ExplicitLocaleReturnsImmediately(t *testing.T) {
	service := &TeamInvitationService{
		logger: &MockLocaleLogger{},
	}

	tenantID := domain.NewID()
	result := service.resolveLocale(context.Background(), "fr", tenantID)

	assert.Equal(t, "fr", result, "explicit locale should be returned as-is")
}

func TestResolveLocale_FallsBackToTenantLanguage(t *testing.T) {
	ctx := context.Background()
	tenantID := domain.NewID()

	mockLookup := new(MockTenantLanguageLookup)
	mockLookup.On("GetPrimaryLanguage", ctx, tenantID).Return("fr", nil)

	service := &TeamInvitationService{
		tenantLookup: mockLookup,
		logger:       &MockLocaleLogger{},
	}

	result := service.resolveLocale(ctx, "", tenantID)

	assert.Equal(t, "fr", result, "should fall back to tenant primary language")
	mockLookup.AssertExpectations(t)
}

func TestResolveLocale_ReturnsEmptyWhenNoLookupAvailable(t *testing.T) {
	service := &TeamInvitationService{
		tenantLookup: nil,
		logger:       &MockLocaleLogger{},
	}

	tenantID := domain.NewID()
	result := service.resolveLocale(context.Background(), "", tenantID)

	assert.Equal(t, "", result, "should return empty when no tenant lookup is available")
}

func TestResolveLocale_ReturnsEmptyWhenTenantLookupFails(t *testing.T) {
	ctx := context.Background()
	tenantID := domain.NewID()

	mockLookup := new(MockTenantLanguageLookup)
	mockLookup.On("GetPrimaryLanguage", ctx, tenantID).Return("", errors.New("tenant not found"))

	service := &TeamInvitationService{
		tenantLookup: mockLookup,
		logger:       &MockLocaleLogger{},
	}

	result := service.resolveLocale(ctx, "", tenantID)

	assert.Equal(t, "", result, "should return empty when tenant lookup fails")
	mockLookup.AssertExpectations(t)
}

func TestResolveLocale_ReturnsEmptyWhenTenantHasNoLanguage(t *testing.T) {
	ctx := context.Background()
	tenantID := domain.NewID()

	mockLookup := new(MockTenantLanguageLookup)
	mockLookup.On("GetPrimaryLanguage", ctx, tenantID).Return("", nil)

	service := &TeamInvitationService{
		tenantLookup: mockLookup,
		logger:       &MockLocaleLogger{},
	}

	result := service.resolveLocale(ctx, "", tenantID)

	assert.Equal(t, "", result, "should return empty when tenant has no language set")
	mockLookup.AssertExpectations(t)
}

func TestResolveLocale_SkipsTenantLookupWhenTenantIDEmpty(t *testing.T) {
	ctx := context.Background()
	emptyTenantID := domain.ID{} // empty ID

	mockLookup := new(MockTenantLanguageLookup)
	// Should NOT be called

	service := &TeamInvitationService{
		tenantLookup: mockLookup,
		logger:       &MockLocaleLogger{},
	}

	result := service.resolveLocale(ctx, "", emptyTenantID)

	assert.Equal(t, "", result)
	mockLookup.AssertNotCalled(t, "GetPrimaryLanguage", mock.Anything, mock.Anything)
}

func TestResolveLocale_ExplicitLocaleSkipsTenantLookup(t *testing.T) {
	ctx := context.Background()
	tenantID := domain.NewID()

	mockLookup := new(MockTenantLanguageLookup)
	// Should NOT be called when explicit locale is provided

	service := &TeamInvitationService{
		tenantLookup: mockLookup,
		logger:       &MockLocaleLogger{},
	}

	result := service.resolveLocale(ctx, "en", tenantID)

	assert.Equal(t, "en", result)
	mockLookup.AssertNotCalled(t, "GetPrimaryLanguage", mock.Anything, mock.Anything)
}

// --- resolveTenantName tests ---

func TestResolveTenantName_ReturnsTenantName(t *testing.T) {
	ctx := context.Background()
	tenantID := domain.NewID()

	mockLookup := new(MockTenantLanguageLookup)
	mockLookup.On("GetTenantName", ctx, tenantID).Return("MAAGI Demo Company", nil)

	service := &TeamInvitationService{
		tenantLookup: mockLookup,
		logger:       &MockLocaleLogger{},
	}

	result := service.resolveTenantName(ctx, tenantID)

	assert.Equal(t, "MAAGI Demo Company", result)
	mockLookup.AssertExpectations(t)
}

func TestResolveTenantName_FallsBackWhenLookupFails(t *testing.T) {
	ctx := context.Background()
	tenantID := domain.NewID()

	mockLookup := new(MockTenantLanguageLookup)
	mockLookup.On("GetTenantName", ctx, tenantID).Return("", errors.New("not found"))

	service := &TeamInvitationService{
		tenantLookup: mockLookup,
		logger:       &MockLocaleLogger{},
	}

	result := service.resolveTenantName(ctx, tenantID)

	assert.Equal(t, "Your Organization", result)
}

func TestResolveTenantName_FallsBackWhenNoLookup(t *testing.T) {
	service := &TeamInvitationService{
		tenantLookup: nil,
		logger:       &MockLocaleLogger{},
	}

	result := service.resolveTenantName(context.Background(), domain.NewID())

	assert.Equal(t, "Your Organization", result)
}
