package services

import (
	"context"
	"fmt"

	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/domain"
)

// UserPreferencesService handles user preferences business logic
type UserPreferencesService struct {
	preferencesRepo userDomain.UserPreferencesRepository
}

// NewUserPreferencesService creates a new user preferences service
func NewUserPreferencesService(preferencesRepo userDomain.UserPreferencesRepository) *UserPreferencesService {
	return &UserPreferencesService{
		preferencesRepo: preferencesRepo,
	}
}

// CreateDefaultPreferences creates default preferences for a new user
func (s *UserPreferencesService) CreateDefaultPreferences(ctx context.Context, userID, tenantID domain.ID) (*userDomain.UserPreferences, error) {
	// Check if preferences already exist
	existing, err := s.preferencesRepo.GetByUserID(ctx, userID, tenantID)
	if err == nil {
		return existing, nil // Already exists
	}
	
	// Create new preferences with defaults
	preferences := userDomain.NewUserPreferences(userID, tenantID)
	
	if err := s.preferencesRepo.Create(ctx, preferences); err != nil {
		return nil, fmt.Errorf("failed to create default preferences: %w", err)
	}
	
	return preferences, nil
}

// GetPreferences retrieves user preferences
func (s *UserPreferencesService) GetPreferences(ctx context.Context, userID, tenantID domain.ID) (*userDomain.UserPreferences, error) {
	preferences, err := s.preferencesRepo.GetByUserID(ctx, userID, tenantID)
	if err != nil {
		// Create default preferences if they don't exist
		return s.CreateDefaultPreferences(ctx, userID, tenantID)
	}
	
	return preferences, nil
}

// UpdateUIPreferences updates UI preferences
func (s *UserPreferencesService) UpdateUIPreferences(
	ctx context.Context,
	userID, tenantID domain.ID,
	theme userDomain.Theme,
	language userDomain.Language,
	timezone, dateFormat, timeFormat, currency string,
) error {
	preferences, err := s.GetPreferences(ctx, userID, tenantID)
	if err != nil {
		return fmt.Errorf("failed to get preferences: %w", err)
	}
	
	if err := preferences.UpdateUIPreferences(theme, language, timezone, dateFormat, timeFormat, currency); err != nil {
		return fmt.Errorf("failed to update UI preferences: %w", err)
	}
	
	if err := s.preferencesRepo.Update(ctx, preferences); err != nil {
		return fmt.Errorf("failed to save UI preferences: %w", err)
	}
	
	return nil
}

// UpdateNotificationPreferences updates notification preferences
func (s *UserPreferencesService) UpdateNotificationPreferences(
	ctx context.Context,
	userID, tenantID domain.ID,
	emailEnabled, smsEnabled, pushEnabled bool,
	propertyAlerts, maintenanceAlerts, financialAlerts, rentalAlerts, marketingEmails, systemNotifications bool,
) error {
	preferences, err := s.GetPreferences(ctx, userID, tenantID)
	if err != nil {
		return fmt.Errorf("failed to get preferences: %w", err)
	}
	
	if err := preferences.UpdateNotificationPreferences(
		emailEnabled, smsEnabled, pushEnabled,
		propertyAlerts, maintenanceAlerts, financialAlerts, rentalAlerts, marketingEmails, systemNotifications,
	); err != nil {
		return fmt.Errorf("failed to update notification preferences: %w", err)
	}
	
	if err := s.preferencesRepo.Update(ctx, preferences); err != nil {
		return fmt.Errorf("failed to save notification preferences: %w", err)
	}
	
	return nil
}

// UpdateWorkingHours updates working hours
func (s *UserPreferencesService) UpdateWorkingHours(
	ctx context.Context,
	userID, tenantID domain.ID,
	workingHours userDomain.WorkingHours,
) error {
	preferences, err := s.GetPreferences(ctx, userID, tenantID)
	if err != nil {
		return fmt.Errorf("failed to get preferences: %w", err)
	}
	
	if err := preferences.UpdateWorkingHours(workingHours); err != nil {
		return fmt.Errorf("failed to update working hours: %w", err)
	}
	
	if err := s.preferencesRepo.Update(ctx, preferences); err != nil {
		return fmt.Errorf("failed to save working hours: %w", err)
	}
	
	return nil
}

// AddSavedSearch adds a saved search
func (s *UserPreferencesService) AddSavedSearch(
	ctx context.Context,
	userID, tenantID domain.ID,
	name, query string,
	filters map[string]interface{},
) error {
	preferences, err := s.GetPreferences(ctx, userID, tenantID)
	if err != nil {
		return fmt.Errorf("failed to get preferences: %w", err)
	}
	
	if err := preferences.AddSavedSearch(name, query, filters); err != nil {
		return fmt.Errorf("failed to add saved search: %w", err)
	}
	
	if err := s.preferencesRepo.Update(ctx, preferences); err != nil {
		return fmt.Errorf("failed to save saved search: %w", err)
	}
	
	return nil
}

// RemoveSavedSearch removes a saved search
func (s *UserPreferencesService) RemoveSavedSearch(
	ctx context.Context,
	userID, tenantID domain.ID,
	searchID string,
) error {
	preferences, err := s.GetPreferences(ctx, userID, tenantID)
	if err != nil {
		return fmt.Errorf("failed to get preferences: %w", err)
	}
	
	if err := preferences.RemoveSavedSearch(searchID); err != nil {
		return fmt.Errorf("failed to remove saved search: %w", err)
	}
	
	if err := s.preferencesRepo.Update(ctx, preferences); err != nil {
		return fmt.Errorf("failed to save changes: %w", err)
	}
	
	return nil
}

// UseSavedSearch updates usage statistics for a saved search
func (s *UserPreferencesService) UseSavedSearch(
	ctx context.Context,
	userID, tenantID domain.ID,
	searchID string,
) error {
	preferences, err := s.GetPreferences(ctx, userID, tenantID)
	if err != nil {
		return fmt.Errorf("failed to get preferences: %w", err)
	}
	
	if err := preferences.UseSavedSearch(searchID); err != nil {
		return fmt.Errorf("failed to update saved search usage: %w", err)
	}
	
	if err := s.preferencesRepo.Update(ctx, preferences); err != nil {
		return fmt.Errorf("failed to save usage update: %w", err)
	}
	
	return nil
}

// AddRecentSearch adds a recent search term
func (s *UserPreferencesService) AddRecentSearch(
	ctx context.Context,
	userID, tenantID domain.ID,
	searchTerm string,
) error {
	preferences, err := s.GetPreferences(ctx, userID, tenantID)
	if err != nil {
		return fmt.Errorf("failed to get preferences: %w", err)
	}
	
	preferences.AddRecentSearch(searchTerm)
	
	if err := s.preferencesRepo.Update(ctx, preferences); err != nil {
		return fmt.Errorf("failed to save recent search: %w", err)
	}
	
	return nil
}

// UpdateDashboardLayout updates dashboard layout
func (s *UserPreferencesService) UpdateDashboardLayout(
	ctx context.Context,
	userID, tenantID domain.ID,
	layout map[string]interface{},
) error {
	preferences, err := s.GetPreferences(ctx, userID, tenantID)
	if err != nil {
		return fmt.Errorf("failed to get preferences: %w", err)
	}
	
	preferences.UpdateDashboardLayout(layout)
	
	if err := s.preferencesRepo.Update(ctx, preferences); err != nil {
		return fmt.Errorf("failed to save dashboard layout: %w", err)
	}
	
	return nil
}

// AddFavoriteReport adds a report to favorites
func (s *UserPreferencesService) AddFavoriteReport(
	ctx context.Context,
	userID, tenantID domain.ID,
	reportID string,
) error {
	preferences, err := s.GetPreferences(ctx, userID, tenantID)
	if err != nil {
		return fmt.Errorf("failed to get preferences: %w", err)
	}
	
	if err := preferences.AddFavoriteReport(reportID); err != nil {
		return fmt.Errorf("failed to add favorite report: %w", err)
	}
	
	if err := s.preferencesRepo.Update(ctx, preferences); err != nil {
		return fmt.Errorf("failed to save favorite report: %w", err)
	}
	
	return nil
}

// RemoveFavoriteReport removes a report from favorites
func (s *UserPreferencesService) RemoveFavoriteReport(
	ctx context.Context,
	userID, tenantID domain.ID,
	reportID string,
) error {
	preferences, err := s.GetPreferences(ctx, userID, tenantID)
	if err != nil {
		return fmt.Errorf("failed to get preferences: %w", err)
	}
	
	preferences.RemoveFavoriteReport(reportID)
	
	if err := s.preferencesRepo.Update(ctx, preferences); err != nil {
		return fmt.Errorf("failed to save changes: %w", err)
	}
	
	return nil
}

// GetUsersByTheme retrieves users by theme preference
func (s *UserPreferencesService) GetUsersByTheme(ctx context.Context, theme userDomain.Theme, tenantID domain.ID) ([]*userDomain.UserPreferences, error) {
	return s.preferencesRepo.GetUsersByTheme(ctx, theme, tenantID)
}

// GetUsersByLanguage retrieves users by language preference
func (s *UserPreferencesService) GetUsersByLanguage(ctx context.Context, language userDomain.Language, tenantID domain.ID) ([]*userDomain.UserPreferences, error) {
	return s.preferencesRepo.GetUsersByLanguage(ctx, language, tenantID)
}

// GetUsersWithNotificationsEnabled retrieves users with notifications enabled
func (s *UserPreferencesService) GetUsersWithNotificationsEnabled(ctx context.Context, tenantID domain.ID) ([]*userDomain.UserPreferences, error) {
	return s.preferencesRepo.GetUsersWithNotificationsEnabled(ctx, tenantID)
}

// BulkUpdateNotificationPreferences updates notification preferences for multiple users
func (s *UserPreferencesService) BulkUpdateNotificationPreferences(
	ctx context.Context,
	userIDs []domain.ID,
	tenantID domain.ID,
	preferences map[string]bool,
) error {
	return s.preferencesRepo.UpdateNotificationPreferences(ctx, userIDs, tenantID, preferences)
}

// ResetToDefaults resets user preferences to defaults
func (s *UserPreferencesService) ResetToDefaults(ctx context.Context, userID, tenantID domain.ID) error {
	return s.preferencesRepo.ResetToDefaults(ctx, userID, tenantID)
}

// IsUserWorkingNow checks if user is currently working based on their schedule
func (s *UserPreferencesService) IsUserWorkingNow(ctx context.Context, userID, tenantID domain.ID) (bool, error) {
	preferences, err := s.GetPreferences(ctx, userID, tenantID)
	if err != nil {
		return false, fmt.Errorf("failed to get preferences: %w", err)
	}
	
	now := userDomain.GetCurrentTimeInTimezone(preferences.Timezone)
	return preferences.IsWorkingDay(now.Weekday()), nil
}

// GetWorkingHoursForToday gets working hours for today
func (s *UserPreferencesService) GetWorkingHoursForToday(ctx context.Context, userID, tenantID domain.ID) (*userDomain.DaySchedule, error) {
	preferences, err := s.GetPreferences(ctx, userID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get preferences: %w", err)
	}
	
	now := userDomain.GetCurrentTimeInTimezone(preferences.Timezone)
	return preferences.GetWorkingHours(now.Weekday()), nil
}