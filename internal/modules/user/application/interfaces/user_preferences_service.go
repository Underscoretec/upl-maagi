package interfaces

import (
	"context"

	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/domain"
)

// UserPreferencesServiceInterface defines the interface for user preferences service
type UserPreferencesServiceInterface interface {
	GetPreferences(ctx context.Context, userID, tenantID domain.ID) (*userDomain.UserPreferences, error)
	UpdatePreferences(ctx context.Context, userID domain.ID, preferences *userDomain.UserPreferences) error
	CreateDefaultPreferences(ctx context.Context, userID, tenantID domain.ID) (*userDomain.UserPreferences, error)
	DeletePreferences(ctx context.Context, userID domain.ID) error
	
	// UI preferences methods
	UpdateUIPreferences(ctx context.Context, userID, tenantID domain.ID, theme userDomain.Theme, language userDomain.Language, timezone, dateFormat, timeFormat, currency string) error
	
	// Notification preferences methods
	UpdateNotificationPreferences(ctx context.Context, userID, tenantID domain.ID, emailEnabled, smsEnabled, pushEnabled bool, propertyAlerts, maintenanceAlerts, financialAlerts, rentalAlerts, marketingEmails, systemNotifications bool) error
	
	// Working hours methods
	UpdateWorkingHours(ctx context.Context, userID, tenantID domain.ID, workingHours interface{}) error
	IsUserWorkingNow(ctx context.Context, userID, tenantID domain.ID) (bool, error)
	
	// Saved search methods
	AddSavedSearch(ctx context.Context, userID, tenantID domain.ID, name, query string, filters map[string]interface{}) error
	RemoveSavedSearch(ctx context.Context, userID, tenantID domain.ID, searchID string) error
	UseSavedSearch(ctx context.Context, userID, tenantID domain.ID, searchID string) error
	
	// Recent search methods
	AddRecentSearch(ctx context.Context, userID, tenantID domain.ID, searchData interface{}) error
	
	// Dashboard methods
	UpdateDashboardLayout(ctx context.Context, userID, tenantID domain.ID, layoutData interface{}) error
	
	// Favorite reports methods
	AddFavoriteReport(ctx context.Context, userID, tenantID domain.ID, reportID string) error
	RemoveFavoriteReport(ctx context.Context, userID, tenantID domain.ID, reportID string) error
	
	// Bulk operations
	GetUsersByTheme(ctx context.Context, theme userDomain.Theme, tenantID domain.ID) ([]interface{}, error)
	GetUsersByLanguage(ctx context.Context, language userDomain.Language, tenantID domain.ID) ([]interface{}, error)
	BulkUpdateNotificationPreferences(ctx context.Context, userIDs []domain.ID, tenantID domain.ID, preferences map[string]bool) error
	
	// Reset methods
	ResetToDefaults(ctx context.Context, userID, tenantID domain.ID) error
}