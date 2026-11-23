package services

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	
	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/domain"
)

// MockUserPreferencesRepository is a mock implementation
type MockUserPreferencesRepository struct {
	mock.Mock
}

func (m *MockUserPreferencesRepository) Create(ctx context.Context, preferences *userDomain.UserPreferences) error {
	args := m.Called(ctx, preferences)
	return args.Error(0)
}

func (m *MockUserPreferencesRepository) GetByUserID(ctx context.Context, userID, tenantID domain.ID) (*userDomain.UserPreferences, error) {
	args := m.Called(ctx, userID, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*userDomain.UserPreferences), args.Error(1)
}

func (m *MockUserPreferencesRepository) Update(ctx context.Context, preferences *userDomain.UserPreferences) error {
	args := m.Called(ctx, preferences)
	return args.Error(0)
}

func (m *MockUserPreferencesRepository) Delete(ctx context.Context, userID, tenantID domain.ID) error {
	args := m.Called(ctx, userID, tenantID)
	return args.Error(0)
}

func (m *MockUserPreferencesRepository) GetByTenant(ctx context.Context, tenantID domain.ID) ([]*userDomain.UserPreferences, error) {
	args := m.Called(ctx, tenantID)
	return args.Get(0).([]*userDomain.UserPreferences), args.Error(1)
}

func (m *MockUserPreferencesRepository) GetUsersByTheme(ctx context.Context, theme userDomain.Theme, tenantID domain.ID) ([]*userDomain.UserPreferences, error) {
	args := m.Called(ctx, theme, tenantID)
	return args.Get(0).([]*userDomain.UserPreferences), args.Error(1)
}

func (m *MockUserPreferencesRepository) GetUsersByLanguage(ctx context.Context, language userDomain.Language, tenantID domain.ID) ([]*userDomain.UserPreferences, error) {
	args := m.Called(ctx, language, tenantID)
	return args.Get(0).([]*userDomain.UserPreferences), args.Error(1)
}

func (m *MockUserPreferencesRepository) GetUsersWithNotificationsEnabled(ctx context.Context, tenantID domain.ID) ([]*userDomain.UserPreferences, error) {
	args := m.Called(ctx, tenantID)
	return args.Get(0).([]*userDomain.UserPreferences), args.Error(1)
}

func (m *MockUserPreferencesRepository) UpdateNotificationPreferences(ctx context.Context, userIDs []domain.ID, tenantID domain.ID, preferences map[string]bool) error {
	args := m.Called(ctx, userIDs, tenantID, preferences)
	return args.Error(0)
}

func (m *MockUserPreferencesRepository) ResetToDefaults(ctx context.Context, userID, tenantID domain.ID) error {
	args := m.Called(ctx, userID, tenantID)
	return args.Error(0)
}

func TestUserPreferencesService_CreateDefaultPreferences(t *testing.T) {
	mockRepo := new(MockUserPreferencesRepository)
	service := NewUserPreferencesService(mockRepo)
	
	userID := domain.NewID()
	tenantID := domain.NewID()
	ctx := context.Background()
	
	// Mock repository calls
	mockRepo.On("GetByUserID", ctx, userID, tenantID).Return(nil, assert.AnError)
	mockRepo.On("Create", ctx, mock.AnythingOfType("*domain.UserPreferences")).Return(nil)
	
	// Call service
	prefs, err := service.CreateDefaultPreferences(ctx, userID, tenantID)
	
	require.NoError(t, err)
	assert.NotNil(t, prefs)
	assert.Equal(t, userID, prefs.UserID)
	assert.Equal(t, tenantID, prefs.TenantID)
	assert.Equal(t, userDomain.ThemeLight, prefs.Theme)
	assert.Equal(t, userDomain.LanguageFrench, prefs.Language)
	
	mockRepo.AssertExpectations(t)
}

func TestUserPreferencesService_CreateDefaultPreferences_AlreadyExists(t *testing.T) {
	mockRepo := new(MockUserPreferencesRepository)
	service := NewUserPreferencesService(mockRepo)
	
	userID := domain.NewID()
	tenantID := domain.NewID()
	ctx := context.Background()
	
	existingPrefs := userDomain.NewUserPreferences(userID, tenantID)
	
	// Mock repository calls
	mockRepo.On("GetByUserID", ctx, userID, tenantID).Return(existingPrefs, nil)
	
	// Call service
	prefs, err := service.CreateDefaultPreferences(ctx, userID, tenantID)
	
	require.NoError(t, err)
	assert.Equal(t, existingPrefs, prefs)
	
	mockRepo.AssertExpectations(t)
}

func TestUserPreferencesService_GetPreferences(t *testing.T) {
	mockRepo := new(MockUserPreferencesRepository)
	service := NewUserPreferencesService(mockRepo)
	
	userID := domain.NewID()
	tenantID := domain.NewID()
	ctx := context.Background()
	
	expectedPrefs := userDomain.NewUserPreferences(userID, tenantID)
	
	// Mock repository calls
	mockRepo.On("GetByUserID", ctx, userID, tenantID).Return(expectedPrefs, nil)
	
	// Call service
	prefs, err := service.GetPreferences(ctx, userID, tenantID)
	
	require.NoError(t, err)
	assert.Equal(t, expectedPrefs, prefs)
	
	mockRepo.AssertExpectations(t)
}

func TestUserPreferencesService_GetPreferences_CreateIfNotExists(t *testing.T) {
	mockRepo := new(MockUserPreferencesRepository)
	service := NewUserPreferencesService(mockRepo)
	
	userID := domain.NewID()
	tenantID := domain.NewID()
	ctx := context.Background()
	
	// Mock repository calls - first call fails (not found), second call succeeds (create)
	mockRepo.On("GetByUserID", ctx, userID, tenantID).Return(nil, assert.AnError).Once()
	mockRepo.On("GetByUserID", ctx, userID, tenantID).Return(nil, assert.AnError).Once()
	mockRepo.On("Create", ctx, mock.AnythingOfType("*domain.UserPreferences")).Return(nil)
	
	// Call service
	prefs, err := service.GetPreferences(ctx, userID, tenantID)
	
	require.NoError(t, err)
	assert.NotNil(t, prefs)
	assert.Equal(t, userID, prefs.UserID)
	
	mockRepo.AssertExpectations(t)
}

func TestUserPreferencesService_UpdateUIPreferences(t *testing.T) {
	mockRepo := new(MockUserPreferencesRepository)
	service := NewUserPreferencesService(mockRepo)
	
	userID := domain.NewID()
	tenantID := domain.NewID()
	ctx := context.Background()
	
	prefs := userDomain.NewUserPreferences(userID, tenantID)
	
	// Mock repository calls
	mockRepo.On("GetByUserID", ctx, userID, tenantID).Return(prefs, nil)
	mockRepo.On("Update", ctx, prefs).Return(nil)
	
	// Call service
	err := service.UpdateUIPreferences(
		ctx, userID, tenantID,
		userDomain.ThemeDark, userDomain.LanguageEnglish,
		"America/New_York", "MM/DD/YYYY", "12h", "USD",
	)
	
	require.NoError(t, err)
	assert.Equal(t, userDomain.ThemeDark, prefs.Theme)
	assert.Equal(t, userDomain.LanguageEnglish, prefs.Language)
	assert.Equal(t, "America/New_York", prefs.Timezone)
	assert.Equal(t, "USD", prefs.Currency)
	
	mockRepo.AssertExpectations(t)
}

func TestUserPreferencesService_UpdateNotificationPreferences(t *testing.T) {
	mockRepo := new(MockUserPreferencesRepository)
	service := NewUserPreferencesService(mockRepo)
	
	userID := domain.NewID()
	tenantID := domain.NewID()
	ctx := context.Background()
	
	prefs := userDomain.NewUserPreferences(userID, tenantID)
	
	// Mock repository calls
	mockRepo.On("GetByUserID", ctx, userID, tenantID).Return(prefs, nil)
	mockRepo.On("Update", ctx, prefs).Return(nil)
	
	// Call service
	err := service.UpdateNotificationPreferences(
		ctx, userID, tenantID,
		false, true, false, // email, sms, push
		false, true, false, true, false, false, // alerts
	)
	
	require.NoError(t, err)
	assert.False(t, prefs.EmailEnabled)
	assert.True(t, prefs.SMSEnabled)
	assert.False(t, prefs.PushEnabled)
	assert.False(t, prefs.PropertyAlerts)
	assert.True(t, prefs.MaintenanceAlerts)
	
	mockRepo.AssertExpectations(t)
}

func TestUserPreferencesService_AddSavedSearch(t *testing.T) {
	mockRepo := new(MockUserPreferencesRepository)
	service := NewUserPreferencesService(mockRepo)
	
	userID := domain.NewID()
	tenantID := domain.NewID()
	ctx := context.Background()
	
	prefs := userDomain.NewUserPreferences(userID, tenantID)
	filters := map[string]interface{}{
		"type": "house",
		"min_price": 100000,
	}
	
	// Mock repository calls
	mockRepo.On("GetByUserID", ctx, userID, tenantID).Return(prefs, nil)
	mockRepo.On("Update", ctx, prefs).Return(nil)
	
	// Call service
	err := service.AddSavedSearch(ctx, userID, tenantID, "My Houses", "house search", filters)
	
	require.NoError(t, err)
	assert.Len(t, prefs.SavedSearches, 1)
	assert.Equal(t, "My Houses", prefs.SavedSearches[0].Name)
	assert.Equal(t, "house search", prefs.SavedSearches[0].Query)
	
	mockRepo.AssertExpectations(t)
}

func TestUserPreferencesService_RemoveSavedSearch(t *testing.T) {
	mockRepo := new(MockUserPreferencesRepository)
	service := NewUserPreferencesService(mockRepo)
	
	userID := domain.NewID()
	tenantID := domain.NewID()
	ctx := context.Background()
	
	prefs := userDomain.NewUserPreferences(userID, tenantID)
	err := prefs.AddSavedSearch("Test Search", "query", nil)
	require.NoError(t, err)
	
	searchID := prefs.SavedSearches[0].ID
	
	// Mock repository calls
	mockRepo.On("GetByUserID", ctx, userID, tenantID).Return(prefs, nil)
	mockRepo.On("Update", ctx, prefs).Return(nil)
	
	// Call service
	err = service.RemoveSavedSearch(ctx, userID, tenantID, searchID)
	
	require.NoError(t, err)
	assert.Len(t, prefs.SavedSearches, 0)
	
	mockRepo.AssertExpectations(t)
}

func TestUserPreferencesService_UseSavedSearch(t *testing.T) {
	mockRepo := new(MockUserPreferencesRepository)
	service := NewUserPreferencesService(mockRepo)
	
	userID := domain.NewID()
	tenantID := domain.NewID()
	ctx := context.Background()
	
	prefs := userDomain.NewUserPreferences(userID, tenantID)
	err := prefs.AddSavedSearch("Test Search", "query", nil)
	require.NoError(t, err)
	
	searchID := prefs.SavedSearches[0].ID
	
	// Mock repository calls
	mockRepo.On("GetByUserID", ctx, userID, tenantID).Return(prefs, nil)
	mockRepo.On("Update", ctx, prefs).Return(nil)
	
	// Call service
	err = service.UseSavedSearch(ctx, userID, tenantID, searchID)
	
	require.NoError(t, err)
	assert.Equal(t, 1, prefs.SavedSearches[0].UsageCount)
	assert.NotNil(t, prefs.SavedSearches[0].LastUsedAt)
	
	mockRepo.AssertExpectations(t)
}

func TestUserPreferencesService_AddRecentSearch(t *testing.T) {
	mockRepo := new(MockUserPreferencesRepository)
	service := NewUserPreferencesService(mockRepo)
	
	userID := domain.NewID()
	tenantID := domain.NewID()
	ctx := context.Background()
	
	prefs := userDomain.NewUserPreferences(userID, tenantID)
	
	// Mock repository calls
	mockRepo.On("GetByUserID", ctx, userID, tenantID).Return(prefs, nil)
	mockRepo.On("Update", ctx, prefs).Return(nil)
	
	// Call service
	err := service.AddRecentSearch(ctx, userID, tenantID, "search term")
	
	require.NoError(t, err)
	assert.Contains(t, prefs.RecentSearches, "search term")
	
	mockRepo.AssertExpectations(t)
}

func TestUserPreferencesService_UpdateWorkingHours(t *testing.T) {
	mockRepo := new(MockUserPreferencesRepository)
	service := NewUserPreferencesService(mockRepo)
	
	userID := domain.NewID()
	tenantID := domain.NewID()
	ctx := context.Background()
	
	prefs := userDomain.NewUserPreferences(userID, tenantID)
	
	newWorkingHours := userDomain.WorkingHours{
		Monday:   &userDomain.DaySchedule{StartTime: "08:00", EndTime: "17:00", IsWorking: true},
		Tuesday:  &userDomain.DaySchedule{StartTime: "08:00", EndTime: "17:00", IsWorking: true},
		Timezone: "Europe/Paris",
	}
	
	// Mock repository calls
	mockRepo.On("GetByUserID", ctx, userID, tenantID).Return(prefs, nil)
	mockRepo.On("Update", ctx, prefs).Return(nil)
	
	// Call service
	err := service.UpdateWorkingHours(ctx, userID, tenantID, newWorkingHours)
	
	require.NoError(t, err)
	assert.Equal(t, "08:00", prefs.WorkingHours.Monday.StartTime)
	assert.Equal(t, "Europe/Paris", prefs.WorkingHours.Timezone)
	
	mockRepo.AssertExpectations(t)
}

func TestUserPreferencesService_AddFavoriteReport(t *testing.T) {
	mockRepo := new(MockUserPreferencesRepository)
	service := NewUserPreferencesService(mockRepo)
	
	userID := domain.NewID()
	tenantID := domain.NewID()
	ctx := context.Background()
	
	prefs := userDomain.NewUserPreferences(userID, tenantID)
	
	// Mock repository calls
	mockRepo.On("GetByUserID", ctx, userID, tenantID).Return(prefs, nil)
	mockRepo.On("Update", ctx, prefs).Return(nil)
	
	// Call service
	err := service.AddFavoriteReport(ctx, userID, tenantID, "report-123")
	
	require.NoError(t, err)
	assert.Contains(t, prefs.FavoriteReports, "report-123")
	
	mockRepo.AssertExpectations(t)
}

func TestUserPreferencesService_RemoveFavoriteReport(t *testing.T) {
	mockRepo := new(MockUserPreferencesRepository)
	service := NewUserPreferencesService(mockRepo)
	
	userID := domain.NewID()
	tenantID := domain.NewID()
	ctx := context.Background()
	
	prefs := userDomain.NewUserPreferences(userID, tenantID)
	err := prefs.AddFavoriteReport("report-123")
	require.NoError(t, err)
	
	// Mock repository calls
	mockRepo.On("GetByUserID", ctx, userID, tenantID).Return(prefs, nil)
	mockRepo.On("Update", ctx, prefs).Return(nil)
	
	// Call service
	err = service.RemoveFavoriteReport(ctx, userID, tenantID, "report-123")
	
	require.NoError(t, err)
	assert.NotContains(t, prefs.FavoriteReports, "report-123")
	
	mockRepo.AssertExpectations(t)
}

func TestUserPreferencesService_BulkUpdateNotificationPreferences(t *testing.T) {
	mockRepo := new(MockUserPreferencesRepository)
	service := NewUserPreferencesService(mockRepo)
	
	userIDs := []domain.ID{domain.NewID(), domain.NewID()}
	tenantID := domain.NewID()
	ctx := context.Background()
	
	preferences := map[string]bool{
		"email_enabled": false,
		"sms_enabled":   true,
	}
	
	// Mock repository calls
	mockRepo.On("UpdateNotificationPreferences", ctx, userIDs, tenantID, preferences).Return(nil)
	
	// Call service
	err := service.BulkUpdateNotificationPreferences(ctx, userIDs, tenantID, preferences)
	
	require.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestUserPreferencesService_ResetToDefaults(t *testing.T) {
	mockRepo := new(MockUserPreferencesRepository)
	service := NewUserPreferencesService(mockRepo)
	
	userID := domain.NewID()
	tenantID := domain.NewID()
	ctx := context.Background()
	
	// Mock repository calls
	mockRepo.On("ResetToDefaults", ctx, userID, tenantID).Return(nil)
	
	// Call service
	err := service.ResetToDefaults(ctx, userID, tenantID)
	
	require.NoError(t, err)
	mockRepo.AssertExpectations(t)
}