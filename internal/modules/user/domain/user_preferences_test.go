package domain

import (
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	
	"maagi/internal/shared/domain"
)

func TestNewUserPreferences(t *testing.T) {
	userID := domain.NewID()
	tenantID := domain.NewID()
	
	prefs := NewUserPreferences(userID, tenantID)
	
	assert.Equal(t, userID, prefs.UserID)
	assert.Equal(t, tenantID, prefs.TenantID)
	assert.Equal(t, ThemeLight, prefs.Theme)
	assert.Equal(t, LanguageFrench, prefs.Language)
	assert.Equal(t, "Africa/Dakar", prefs.Timezone)
	assert.Equal(t, "XOF", prefs.Currency)
	assert.True(t, prefs.EmailEnabled)
	assert.False(t, prefs.SMSEnabled)
	assert.True(t, prefs.PushEnabled)
	assert.True(t, prefs.PropertyAlerts)
	assert.True(t, prefs.MaintenanceAlerts)
	assert.True(t, prefs.FinancialAlerts)
	assert.True(t, prefs.RentalAlerts)
	assert.False(t, prefs.MarketingEmails)
	assert.True(t, prefs.SystemNotifications)
	assert.Equal(t, ProfileVisibilityTeam, prefs.ProfileVisibility)
	assert.True(t, prefs.AutoAssignLeads)
	assert.Equal(t, 10, prefs.MaxConcurrentLeads)
	assert.NotNil(t, prefs.WorkingHours.Monday)
	assert.Equal(t, "09:00", prefs.WorkingHours.Monday.StartTime)
	assert.Equal(t, "18:00", prefs.WorkingHours.Monday.EndTime)
	assert.True(t, prefs.WorkingHours.Monday.IsWorking)
}

func TestUserPreferences_UpdateNotificationPreferences(t *testing.T) {
	prefs := NewUserPreferences(domain.NewID(), domain.NewID())
	
	err := prefs.UpdateNotificationPreferences(
		false, true, false, // email, sms, push
		false, true, false, true, true, false, // alerts
	)
	
	require.NoError(t, err)
	assert.False(t, prefs.EmailEnabled)
	assert.True(t, prefs.SMSEnabled)
	assert.False(t, prefs.PushEnabled)
	assert.False(t, prefs.PropertyAlerts)
	assert.True(t, prefs.MaintenanceAlerts)
	assert.False(t, prefs.FinancialAlerts)
	assert.True(t, prefs.RentalAlerts)
	assert.True(t, prefs.MarketingEmails)
	assert.False(t, prefs.SystemNotifications)
}

func TestUserPreferences_UpdateUIPreferences(t *testing.T) {
	prefs := NewUserPreferences(domain.NewID(), domain.NewID())
	
	err := prefs.UpdateUIPreferences(
		ThemeDark, LanguageEnglish, "America/New_York",
		"MM/DD/YYYY", "12h", "USD",
	)
	
	require.NoError(t, err)
	assert.Equal(t, ThemeDark, prefs.Theme)
	assert.Equal(t, LanguageEnglish, prefs.Language)
	assert.Equal(t, "America/New_York", prefs.Timezone)
	assert.Equal(t, "MM/DD/YYYY", prefs.DateFormat)
	assert.Equal(t, "12h", prefs.TimeFormat)
	assert.Equal(t, "USD", prefs.Currency)
}

func TestUserPreferences_AddSavedSearch(t *testing.T) {
	prefs := NewUserPreferences(domain.NewID(), domain.NewID())
	
	filters := map[string]interface{}{
		"type": "house",
		"min_price": 100000,
	}
	
	err := prefs.AddSavedSearch("My Houses", "house search", filters)
	require.NoError(t, err)
	
	assert.Len(t, prefs.SavedSearches, 1)
	search := prefs.SavedSearches[0]
	assert.Equal(t, "My Houses", search.Name)
	assert.Equal(t, "house search", search.Query)
	assert.Equal(t, filters, search.Filters)
	assert.Equal(t, 0, search.UsageCount)
	assert.NotEmpty(t, search.ID)
}

func TestUserPreferences_AddSavedSearch_DuplicateName(t *testing.T) {
	prefs := NewUserPreferences(domain.NewID(), domain.NewID())
	
	err := prefs.AddSavedSearch("My Search", "query1", nil)
	require.NoError(t, err)
	
	err = prefs.AddSavedSearch("My Search", "query2", nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "search name already exists")
	assert.Len(t, prefs.SavedSearches, 1)
}

func TestUserPreferences_UseSavedSearch(t *testing.T) {
	prefs := NewUserPreferences(domain.NewID(), domain.NewID())
	
	err := prefs.AddSavedSearch("Test Search", "query", nil)
	require.NoError(t, err)
	
	searchID := prefs.SavedSearches[0].ID
	
	// Add small delay to ensure timestamps are different
	time.Sleep(1 * time.Millisecond)
	
	err = prefs.UseSavedSearch(searchID)
	require.NoError(t, err)
	
	search := prefs.SavedSearches[0]
	assert.Equal(t, 1, search.UsageCount)
	assert.NotNil(t, search.LastUsedAt)
	assert.True(t, search.LastUsedAt.After(search.CreatedAt))
}

func TestUserPreferences_RemoveSavedSearch(t *testing.T) {
	prefs := NewUserPreferences(domain.NewID(), domain.NewID())
	
	err := prefs.AddSavedSearch("Test Search", "query", nil)
	require.NoError(t, err)
	
	searchID := prefs.SavedSearches[0].ID
	
	err = prefs.RemoveSavedSearch(searchID)
	require.NoError(t, err)
	assert.Len(t, prefs.SavedSearches, 0)
}

func TestUserPreferences_AddRecentSearch(t *testing.T) {
	prefs := NewUserPreferences(domain.NewID(), domain.NewID())
	
	prefs.AddRecentSearch("search 1")
	prefs.AddRecentSearch("search 2")
	prefs.AddRecentSearch("search 1") // Duplicate
	
	assert.Len(t, prefs.RecentSearches, 2)
	assert.Equal(t, "search 1", prefs.RecentSearches[0]) // Most recent first
	assert.Equal(t, "search 2", prefs.RecentSearches[1])
}

func TestUserPreferences_AddRecentSearch_MaxLimit(t *testing.T) {
	prefs := NewUserPreferences(domain.NewID(), domain.NewID())
	
	// Add 25 searches (limit is 20)
	for i := 1; i <= 25; i++ {
		prefs.AddRecentSearch(fmt.Sprintf("search %d", i))
	}
	
	assert.Len(t, prefs.RecentSearches, 20)
	assert.Equal(t, "search 25", prefs.RecentSearches[0])
	assert.Equal(t, "search 6", prefs.RecentSearches[19])
}

func TestUserPreferences_AddFavoriteReport(t *testing.T) {
	prefs := NewUserPreferences(domain.NewID(), domain.NewID())
	
	err := prefs.AddFavoriteReport("report-1")
	require.NoError(t, err)
	assert.Contains(t, prefs.FavoriteReports, "report-1")
	
	// Adding same report again should not duplicate
	err = prefs.AddFavoriteReport("report-1")
	require.NoError(t, err)
	assert.Len(t, prefs.FavoriteReports, 1)
}

func TestUserPreferences_RemoveFavoriteReport(t *testing.T) {
	prefs := NewUserPreferences(domain.NewID(), domain.NewID())
	
	err := prefs.AddFavoriteReport("report-1")
	require.NoError(t, err)
	
	prefs.RemoveFavoriteReport("report-1")
	assert.NotContains(t, prefs.FavoriteReports, "report-1")
}

func TestUserPreferences_IsWorkingDay(t *testing.T) {
	prefs := NewUserPreferences(domain.NewID(), domain.NewID())
	
	assert.True(t, prefs.IsWorkingDay(time.Monday))
	assert.True(t, prefs.IsWorkingDay(time.Tuesday))
	assert.True(t, prefs.IsWorkingDay(time.Wednesday))
	assert.True(t, prefs.IsWorkingDay(time.Thursday))
	assert.True(t, prefs.IsWorkingDay(time.Friday))
	assert.False(t, prefs.IsWorkingDay(time.Saturday)) // Set to non-working in defaults
	assert.False(t, prefs.IsWorkingDay(time.Sunday))
}

func TestUserPreferences_GetWorkingHours(t *testing.T) {
	prefs := NewUserPreferences(domain.NewID(), domain.NewID())
	
	mondayHours := prefs.GetWorkingHours(time.Monday)
	require.NotNil(t, mondayHours)
	assert.Equal(t, "09:00", mondayHours.StartTime)
	assert.Equal(t, "18:00", mondayHours.EndTime)
	assert.True(t, mondayHours.IsWorking)
	
	sundayHours := prefs.GetWorkingHours(time.Sunday)
	require.NotNil(t, sundayHours)
	assert.False(t, sundayHours.IsWorking)
}

func TestUserPreferences_UpdateWorkingHours(t *testing.T) {
	prefs := NewUserPreferences(domain.NewID(), domain.NewID())
	
	newWorkingHours := WorkingHours{
		Monday:   &DaySchedule{StartTime: "08:00", EndTime: "17:00", IsWorking: true},
		Tuesday:  &DaySchedule{StartTime: "08:00", EndTime: "17:00", IsWorking: true},
		Saturday: &DaySchedule{StartTime: "09:00", EndTime: "13:00", IsWorking: true},
		Sunday:   &DaySchedule{IsWorking: false},
		Timezone: "Europe/Paris",
	}
	
	err := prefs.UpdateWorkingHours(newWorkingHours)
	require.NoError(t, err)
	
	assert.Equal(t, "08:00", prefs.WorkingHours.Monday.StartTime)
	assert.Equal(t, "17:00", prefs.WorkingHours.Monday.EndTime)
	assert.True(t, prefs.WorkingHours.Saturday.IsWorking)
	assert.Equal(t, "Europe/Paris", prefs.WorkingHours.Timezone)
}

func TestUserPreferences_UpdateDashboardLayout(t *testing.T) {
	prefs := NewUserPreferences(domain.NewID(), domain.NewID())
	
	layout := map[string]interface{}{
		"widgets": []string{"widget1", "widget2"},
		"layout":  "2-column",
	}
	
	prefs.UpdateDashboardLayout(layout)
	
	assert.Equal(t, layout, prefs.DashboardLayout)
}

// Test validation errors
func TestUserPreferences_Validation(t *testing.T) {
	prefs := NewUserPreferences(domain.NewID(), domain.NewID())
	
	// Test empty search name
	err := prefs.AddSavedSearch("", "query", nil)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "search name is required")
	
	// Test empty report ID
	err = prefs.AddFavoriteReport("")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "report ID is required")
}