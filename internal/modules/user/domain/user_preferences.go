package domain

import (
	"time"

	"maagi/internal/shared/domain"
)

// UserPreferences represents user preferences and settings
type UserPreferences struct {
	domain.Entity
	UserID domain.ID `json:"user_id"`

	// UI Preferences
	Theme      Theme    `json:"theme"`
	Language   Language `json:"language"`
	Timezone   string   `json:"timezone"`
	DateFormat string   `json:"date_format"`
	TimeFormat string   `json:"time_format"`
	Currency   string   `json:"currency"`

	// Notification Preferences
	EmailEnabled bool `json:"email_enabled"`
	SMSEnabled   bool `json:"sms_enabled"`
	PushEnabled  bool `json:"push_enabled"`

	// Email Notification Categories
	PropertyAlerts      bool `json:"property_alerts"`
	MaintenanceAlerts   bool `json:"maintenance_alerts"`
	FinancialAlerts     bool `json:"financial_alerts"`
	RentalAlerts        bool `json:"rental_alerts"`
	MarketingEmails     bool `json:"marketing_emails"`
	SystemNotifications bool `json:"system_notifications"`

	// Privacy Settings
	ProfileVisibility ProfileVisibility `json:"profile_visibility"`
	ShareAnalytics    bool              `json:"share_analytics"`
	ShareUsageData    bool              `json:"share_usage_data"`

	// Dashboard Preferences
	DefaultDashboard string                 `json:"default_dashboard"`
	DashboardLayout  map[string]interface{} `json:"dashboard_layout"`
	FavoriteReports  []string               `json:"favorite_reports"`

	// Search and Filter Preferences
	DefaultPropertyFilters map[string]interface{} `json:"default_property_filters"`
	SavedSearches          []SavedSearch          `json:"saved_searches"`
	RecentSearches         []string               `json:"recent_searches"`

	// Work Preferences (for agents)
	WorkingHours       WorkingHours `json:"working_hours"`
	AutoAssignLeads    bool         `json:"auto_assign_leads"`
	MaxConcurrentLeads int          `json:"max_concurrent_leads"`
	PreferredAreas     []string     `json:"preferred_areas"`

	// Custom Fields and Metadata
	CustomFields map[string]interface{} `json:"custom_fields"`
	Metadata     map[string]interface{} `json:"metadata"`
}

// Theme represents UI theme preference
type Theme string

const (
	ThemeLight Theme = "light"
	ThemeDark  Theme = "dark"
	ThemeAuto  Theme = "auto"
)

// Language represents language preference
type Language string

const (
	LanguageFrench  Language = "fr"
	LanguageEnglish Language = "en"
	LanguageWolof   Language = "wo"
)

// ProfileVisibility represents profile visibility setting
type ProfileVisibility string

const (
	ProfileVisibilityPublic  ProfileVisibility = "public"
	ProfileVisibilityTeam    ProfileVisibility = "team"
	ProfileVisibilityPrivate ProfileVisibility = "private"
)

// SavedSearch represents a saved search configuration
type SavedSearch struct {
	ID         string                 `json:"id"`
	Name       string                 `json:"name"`
	Query      string                 `json:"query"`
	Filters    map[string]interface{} `json:"filters"`
	CreatedAt  time.Time              `json:"created_at"`
	LastUsedAt *time.Time             `json:"last_used_at"`
	UsageCount int                    `json:"usage_count"`
}

// WorkingHours represents user's working hours
type WorkingHours struct {
	Monday    *DaySchedule `json:"monday"`
	Tuesday   *DaySchedule `json:"tuesday"`
	Wednesday *DaySchedule `json:"wednesday"`
	Thursday  *DaySchedule `json:"thursday"`
	Friday    *DaySchedule `json:"friday"`
	Saturday  *DaySchedule `json:"saturday"`
	Sunday    *DaySchedule `json:"sunday"`
	Timezone  string       `json:"timezone"`
}

// DaySchedule represents working hours for a specific day
type DaySchedule struct {
	StartTime string `json:"start_time"` // "09:00"
	EndTime   string `json:"end_time"`   // "18:00"
	IsWorking bool   `json:"is_working"`
	Break     *Break `json:"break,omitempty"`
}

// Break represents a break period within working hours
type Break struct {
	StartTime string `json:"start_time"` // "12:00"
	EndTime   string `json:"end_time"`   // "13:00"
}

// NewUserPreferences creates new user preferences with defaults
func NewUserPreferences(userID, tenantID domain.ID) *UserPreferences {
	return &UserPreferences{
		Entity:                 domain.NewEntity(domain.NewID(), tenantID, userID),
		UserID:                 userID,
		Theme:                  ThemeLight,
		Language:               LanguageFrench,
		Timezone:               "Africa/Dakar",
		DateFormat:             "DD/MM/YYYY",
		TimeFormat:             "24h",
		Currency:               "XOF",
		EmailEnabled:           true,
		SMSEnabled:             false,
		PushEnabled:            true,
		PropertyAlerts:         true,
		MaintenanceAlerts:      true,
		FinancialAlerts:        true,
		RentalAlerts:           true,
		MarketingEmails:        false,
		SystemNotifications:    true,
		ProfileVisibility:      ProfileVisibilityTeam,
		ShareAnalytics:         true,
		ShareUsageData:         true,
		DefaultDashboard:       "overview",
		DashboardLayout:        make(map[string]interface{}),
		FavoriteReports:        make([]string, 0),
		DefaultPropertyFilters: make(map[string]interface{}),
		SavedSearches:          make([]SavedSearch, 0),
		RecentSearches:         make([]string, 0),
		AutoAssignLeads:        true,
		MaxConcurrentLeads:     10,
		PreferredAreas:         make([]string, 0),
		CustomFields:           make(map[string]interface{}),
		Metadata:               make(map[string]interface{}),
		WorkingHours: WorkingHours{
			Monday:    &DaySchedule{StartTime: "09:00", EndTime: "18:00", IsWorking: true},
			Tuesday:   &DaySchedule{StartTime: "09:00", EndTime: "18:00", IsWorking: true},
			Wednesday: &DaySchedule{StartTime: "09:00", EndTime: "18:00", IsWorking: true},
			Thursday:  &DaySchedule{StartTime: "09:00", EndTime: "18:00", IsWorking: true},
			Friday:    &DaySchedule{StartTime: "09:00", EndTime: "18:00", IsWorking: true},
			Saturday:  &DaySchedule{StartTime: "09:00", EndTime: "13:00", IsWorking: false},
			Sunday:    &DaySchedule{IsWorking: false},
			Timezone:  "Africa/Dakar",
		},
	}
}

// UpdateNotificationPreferences updates notification preferences
func (p *UserPreferences) UpdateNotificationPreferences(
	emailEnabled, smsEnabled, pushEnabled bool,
	propertyAlerts, maintenanceAlerts, financialAlerts, rentalAlerts, marketingEmails, systemNotifications bool,
) error {
	p.EmailEnabled = emailEnabled
	p.SMSEnabled = smsEnabled
	p.PushEnabled = pushEnabled
	p.PropertyAlerts = propertyAlerts
	p.MaintenanceAlerts = maintenanceAlerts
	p.FinancialAlerts = financialAlerts
	p.RentalAlerts = rentalAlerts
	p.MarketingEmails = marketingEmails
	p.SystemNotifications = systemNotifications

	p.UpdatedAt = time.Now().UTC()
	return nil
}

// UpdateUIPreferences updates UI preferences
func (p *UserPreferences) UpdateUIPreferences(theme Theme, language Language, timezone, dateFormat, timeFormat, currency string) error {
	p.Theme = theme
	p.Language = language
	p.Timezone = timezone
	p.DateFormat = dateFormat
	p.TimeFormat = timeFormat
	p.Currency = currency

	p.UpdatedAt = time.Now().UTC()
	return nil
}

// UpdateWorkingHours updates working hours
func (p *UserPreferences) UpdateWorkingHours(workingHours WorkingHours) error {
	p.WorkingHours = workingHours
	p.UpdatedAt = time.Now().UTC()
	return nil
}

// AddSavedSearch adds a new saved search
func (p *UserPreferences) AddSavedSearch(name, query string, filters map[string]interface{}) error {
	if name == "" {
		return domain.NewValidationError("name", "search name is required")
	}

	// Check for duplicate names
	for _, search := range p.SavedSearches {
		if search.Name == name {
			return domain.NewValidationError("name", "search name already exists")
		}
	}

	search := SavedSearch{
		ID:         domain.NewID().String(),
		Name:       name,
		Query:      query,
		Filters:    filters,
		CreatedAt:  time.Now().UTC(),
		UsageCount: 0,
	}

	p.SavedSearches = append(p.SavedSearches, search)
	p.UpdatedAt = time.Now().UTC()

	return nil
}

// RemoveSavedSearch removes a saved search by ID
func (p *UserPreferences) RemoveSavedSearch(searchID string) error {
	for i, search := range p.SavedSearches {
		if search.ID == searchID {
			p.SavedSearches = append(p.SavedSearches[:i], p.SavedSearches[i+1:]...)
			p.UpdatedAt = time.Now().UTC()
			return nil
		}
	}
	return domain.NewDomainError("search_not_found", "saved search not found")
}

// UseSavedSearch increments usage count and updates last used time
func (p *UserPreferences) UseSavedSearch(searchID string) error {
	for i, search := range p.SavedSearches {
		if search.ID == searchID {
			now := time.Now().UTC()
			p.SavedSearches[i].LastUsedAt = &now
			p.SavedSearches[i].UsageCount++
			p.UpdatedAt = time.Now().UTC()
			return nil
		}
	}
	return domain.NewDomainError("search_not_found", "saved search not found")
}

// AddRecentSearch adds a recent search term
func (p *UserPreferences) AddRecentSearch(searchTerm string) {
	if searchTerm == "" {
		return
	}

	// Remove if already exists
	for i, term := range p.RecentSearches {
		if term == searchTerm {
			p.RecentSearches = append(p.RecentSearches[:i], p.RecentSearches[i+1:]...)
			break
		}
	}

	// Add to beginning
	p.RecentSearches = append([]string{searchTerm}, p.RecentSearches...)

	// Keep only last 20
	if len(p.RecentSearches) > 20 {
		p.RecentSearches = p.RecentSearches[:20]
	}

	p.UpdatedAt = time.Now().UTC()
}

// UpdateDashboardLayout updates dashboard layout configuration
func (p *UserPreferences) UpdateDashboardLayout(layout map[string]interface{}) {
	p.DashboardLayout = layout
	p.UpdatedAt = time.Now().UTC()
}

// AddFavoriteReport adds a report to favorites
func (p *UserPreferences) AddFavoriteReport(reportID string) error {
	if reportID == "" {
		return domain.NewValidationError("report_id", "report ID is required")
	}

	// Check if already exists
	for _, id := range p.FavoriteReports {
		if id == reportID {
			return nil // Already exists, no error
		}
	}

	p.FavoriteReports = append(p.FavoriteReports, reportID)
	p.UpdatedAt = time.Now().UTC()

	return nil
}

// RemoveFavoriteReport removes a report from favorites
func (p *UserPreferences) RemoveFavoriteReport(reportID string) {
	for i, id := range p.FavoriteReports {
		if id == reportID {
			p.FavoriteReports = append(p.FavoriteReports[:i], p.FavoriteReports[i+1:]...)
			p.UpdatedAt = time.Now().UTC()
			break
		}
	}
}

// IsWorkingDay checks if user is working on a specific day
func (p *UserPreferences) IsWorkingDay(weekday time.Weekday) bool {
	switch weekday {
	case time.Monday:
		return p.WorkingHours.Monday != nil && p.WorkingHours.Monday.IsWorking
	case time.Tuesday:
		return p.WorkingHours.Tuesday != nil && p.WorkingHours.Tuesday.IsWorking
	case time.Wednesday:
		return p.WorkingHours.Wednesday != nil && p.WorkingHours.Wednesday.IsWorking
	case time.Thursday:
		return p.WorkingHours.Thursday != nil && p.WorkingHours.Thursday.IsWorking
	case time.Friday:
		return p.WorkingHours.Friday != nil && p.WorkingHours.Friday.IsWorking
	case time.Saturday:
		return p.WorkingHours.Saturday != nil && p.WorkingHours.Saturday.IsWorking
	case time.Sunday:
		return p.WorkingHours.Sunday != nil && p.WorkingHours.Sunday.IsWorking
	default:
		return false
	}
}

// GetWorkingHours returns working hours for a specific day
func (p *UserPreferences) GetWorkingHours(weekday time.Weekday) *DaySchedule {
	switch weekday {
	case time.Monday:
		return p.WorkingHours.Monday
	case time.Tuesday:
		return p.WorkingHours.Tuesday
	case time.Wednesday:
		return p.WorkingHours.Wednesday
	case time.Thursday:
		return p.WorkingHours.Thursday
	case time.Friday:
		return p.WorkingHours.Friday
	case time.Saturday:
		return p.WorkingHours.Saturday
	case time.Sunday:
		return p.WorkingHours.Sunday
	default:
		return nil
	}
}

// GetCurrentTimeInTimezone gets current time in specified timezone
func GetCurrentTimeInTimezone(timezone string) time.Time {
	location, err := time.LoadLocation(timezone)
	if err != nil {
		// Default to UTC if timezone is invalid
		location = time.UTC
	}
	return time.Now().In(location)
}

// TableName returns the table name for GORM
func (UserPreferences) TableName() string {
	return "identity.user_preferences"
}
