package dto

import (
	"fmt"
	"time"

	"maagi/internal/modules/notifications/domain"
)

// NotificationPreferencesResponse represents notification preferences in API responses
type NotificationPreferencesResponse struct {
	UserID    string `json:"user_id"`
	TenantID  string `json:"tenant_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	// Channel preferences
	EmailEnabled   bool `json:"email_enabled"`
	SMSEnabled     bool `json:"sms_enabled"`
	InAppEnabled   bool `json:"in_app_enabled"`
	PushEnabled    bool `json:"push_enabled"`

	// Type preferences
	PropertyAlerts      bool `json:"property_alerts"`
	ListingUpdates      bool `json:"listing_updates"`
	ViewingReminders    bool `json:"viewing_reminders"`
	PaymentReminders    bool `json:"payment_reminders"`
	MaintenanceRequests bool `json:"maintenance_requests"`
	SystemAlerts        bool `json:"system_alerts"`

	// Frequency preferences
	ImmediateDelivery bool `json:"immediate_delivery"`
	DailyDigest       bool `json:"daily_digest"`
	WeeklyDigest      bool `json:"weekly_digest"`

	// Time preferences
	QuietHoursEnabled bool    `json:"quiet_hours_enabled"`
	QuietHoursStart   *string `json:"quiet_hours_start,omitempty"`
	QuietHoursEnd     *string `json:"quiet_hours_end,omitempty"`
	Timezone          string  `json:"timezone"`
}

// UpdateNotificationPreferencesRequest represents a request to update notification preferences
type UpdateNotificationPreferencesRequest struct {
	// Channel preferences
	EmailEnabled   *bool `json:"email_enabled,omitempty"`
	SMSEnabled     *bool `json:"sms_enabled,omitempty"`
	InAppEnabled   *bool `json:"in_app_enabled,omitempty"`
	PushEnabled    *bool `json:"push_enabled,omitempty"`

	// Type preferences
	PropertyAlerts      *bool `json:"property_alerts,omitempty"`
	ListingUpdates      *bool `json:"listing_updates,omitempty"`
	ViewingReminders    *bool `json:"viewing_reminders,omitempty"`
	PaymentReminders    *bool `json:"payment_reminders,omitempty"`
	MaintenanceRequests *bool `json:"maintenance_requests,omitempty"`
	SystemAlerts        *bool `json:"system_alerts,omitempty"`

	// Frequency preferences
	ImmediateDelivery *bool `json:"immediate_delivery,omitempty"`
	DailyDigest       *bool `json:"daily_digest,omitempty"`
	WeeklyDigest      *bool `json:"weekly_digest,omitempty"`

	// Time preferences
	QuietHoursEnabled *bool   `json:"quiet_hours_enabled,omitempty"`
	QuietHoursStart   *string `json:"quiet_hours_start,omitempty"` // HH:MM format
	QuietHoursEnd     *string `json:"quiet_hours_end,omitempty"`   // HH:MM format
	Timezone          *string `json:"timezone,omitempty"`
}

// UpdateChannelPreferencesRequest represents a request to update channel preferences only
type UpdateChannelPreferencesRequest struct {
	EmailEnabled *bool `json:"email_enabled,omitempty"`
	SMSEnabled   *bool `json:"sms_enabled,omitempty"`
	InAppEnabled *bool `json:"in_app_enabled,omitempty"`
	PushEnabled  *bool `json:"push_enabled,omitempty"`
}

// UpdateTypePreferencesRequest represents a request to update notification type preferences only
type UpdateTypePreferencesRequest struct {
	PropertyAlerts      *bool `json:"property_alerts,omitempty"`
	ListingUpdates      *bool `json:"listing_updates,omitempty"`
	ViewingReminders    *bool `json:"viewing_reminders,omitempty"`
	PaymentReminders    *bool `json:"payment_reminders,omitempty"`
	MaintenanceRequests *bool `json:"maintenance_requests,omitempty"`
	SystemAlerts        *bool `json:"system_alerts,omitempty"`
}

// QuietHoursRequest represents a request to update quiet hours settings
type QuietHoursRequest struct {
	Enabled   bool    `json:"enabled"`
	StartTime *string `json:"start_time,omitempty"` // HH:MM format
	EndTime   *string `json:"end_time,omitempty"`   // HH:MM format
	Timezone  *string `json:"timezone,omitempty"`
}

// NotificationPreferencesSummary represents a summary of user preferences
type NotificationPreferencesSummary struct {
	UserID           string   `json:"user_id"`
	EnabledChannels  []string `json:"enabled_channels"`
	EnabledTypes     []string `json:"enabled_types"`
	HasQuietHours    bool     `json:"has_quiet_hours"`
	PreferredChannel string   `json:"preferred_channel"`
	TotalEnabled     int      `json:"total_enabled"`
}

// Conversion functions

// FromNotificationPreferences converts domain preferences to DTO
func FromNotificationPreferences(prefs *domain.NotificationPreferences) NotificationPreferencesResponse {
	return NotificationPreferencesResponse{
		UserID:    prefs.UserID.String(),
		TenantID:  prefs.TenantID.String(),
		CreatedAt: prefs.CreatedAt,
		UpdatedAt: prefs.UpdatedAt,

		// Channel preferences
		EmailEnabled:   prefs.EmailEnabled,
		SMSEnabled:     prefs.SMSEnabled,
		InAppEnabled:   prefs.InAppEnabled,
		PushEnabled:    prefs.PushEnabled,

		// Type preferences
		PropertyAlerts:      prefs.PropertyAlerts,
		ListingUpdates:      prefs.ListingUpdates,
		ViewingReminders:    prefs.ViewingReminders,
		PaymentReminders:    prefs.PaymentReminders,
		MaintenanceRequests: prefs.MaintenanceRequests,
		SystemAlerts:        prefs.SystemAlerts,

		// Frequency preferences
		ImmediateDelivery: prefs.ImmediateDelivery,
		DailyDigest:       prefs.DailyDigest,
		WeeklyDigest:      prefs.WeeklyDigest,

		// Time preferences
		QuietHoursEnabled: prefs.QuietHoursEnabled,
		QuietHoursStart:   prefs.QuietHoursStart,
		QuietHoursEnd:     prefs.QuietHoursEnd,
		Timezone:          prefs.Timezone,
	}
}

// ToNotificationPreferencesSummary converts domain preferences to summary DTO
func ToNotificationPreferencesSummary(prefs *domain.NotificationPreferences) NotificationPreferencesSummary {
	summary := NotificationPreferencesSummary{
		UserID:          prefs.UserID.String(),
		EnabledChannels: make([]string, 0),
		EnabledTypes:    make([]string, 0),
		HasQuietHours:   prefs.QuietHoursEnabled,
		TotalEnabled:    0,
	}

	// Count enabled channels
	if prefs.EmailEnabled {
		summary.EnabledChannels = append(summary.EnabledChannels, "email")
		if summary.PreferredChannel == "" {
			summary.PreferredChannel = "email"
		}
	}
	if prefs.SMSEnabled {
		summary.EnabledChannels = append(summary.EnabledChannels, "sms")
		if summary.PreferredChannel == "" {
			summary.PreferredChannel = "sms"
		}
	}
	if prefs.InAppEnabled {
		summary.EnabledChannels = append(summary.EnabledChannels, "in_app")
		if summary.PreferredChannel == "" {
			summary.PreferredChannel = "in_app"
		}
	}
	if prefs.PushEnabled {
		summary.EnabledChannels = append(summary.EnabledChannels, "push")
		if summary.PreferredChannel == "" {
			summary.PreferredChannel = "push"
		}
	}

	// Count enabled types
	if prefs.PropertyAlerts {
		summary.EnabledTypes = append(summary.EnabledTypes, "property_alerts")
		summary.TotalEnabled++
	}
	if prefs.ListingUpdates {
		summary.EnabledTypes = append(summary.EnabledTypes, "listing_updates")
		summary.TotalEnabled++
	}
	if prefs.ViewingReminders {
		summary.EnabledTypes = append(summary.EnabledTypes, "viewing_reminders")
		summary.TotalEnabled++
	}
	if prefs.PaymentReminders {
		summary.EnabledTypes = append(summary.EnabledTypes, "payment_reminders")
		summary.TotalEnabled++
	}
	if prefs.MaintenanceRequests {
		summary.EnabledTypes = append(summary.EnabledTypes, "maintenance_requests")
		summary.TotalEnabled++
	}
	if prefs.SystemAlerts {
		summary.EnabledTypes = append(summary.EnabledTypes, "system_alerts")
		summary.TotalEnabled++
	}

	return summary
}

// ValidateUpdateRequest validates the update preferences request
func (req *UpdateNotificationPreferencesRequest) Validate() error {
	// Validate quiet hours format if provided
	if req.QuietHoursStart != nil {
		if err := validateTimeFormat(*req.QuietHoursStart); err != nil {
			return err
		}
	}
	if req.QuietHoursEnd != nil {
		if err := validateTimeFormat(*req.QuietHoursEnd); err != nil {
			return err
		}
	}

	// Validate timezone if provided
	if req.Timezone != nil {
		if err := validateTimezone(*req.Timezone); err != nil {
			return err
		}
	}

	return nil
}

// ValidateChannelRequest validates the channel preferences request
func (req *UpdateChannelPreferencesRequest) Validate() error {
	// At least one channel should remain enabled if all are being disabled
	if req.EmailEnabled != nil && !*req.EmailEnabled &&
		req.SMSEnabled != nil && !*req.SMSEnabled &&
		req.InAppEnabled != nil && !*req.InAppEnabled &&
		req.PushEnabled != nil && !*req.PushEnabled {
		return &ValidationError{
			Field:   "channels",
			Message: "At least one notification channel must remain enabled",
		}
	}

	return nil
}

// Helper validation functions

func validateTimeFormat(timeStr string) error {
	// Validate HH:MM format
	if len(timeStr) != 5 || timeStr[2] != ':' {
		return &ValidationError{
			Field:   "time_format",
			Message: "Time must be in HH:MM format",
		}
	}

	// Parse hours and minutes
	var hour, minute int
	if _, err := fmt.Sscanf(timeStr, "%02d:%02d", &hour, &minute); err != nil {
		return &ValidationError{
			Field:   "time_format",
			Message: "Invalid time format",
		}
	}

	// Validate ranges
	if hour < 0 || hour > 23 {
		return &ValidationError{
			Field:   "hour",
			Message: "Hour must be between 00 and 23",
		}
	}
	if minute < 0 || minute > 59 {
		return &ValidationError{
			Field:   "minute",
			Message: "Minute must be between 00 and 59",
		}
	}

	return nil
}

func validateTimezone(timezone string) error {
	// Basic timezone validation
	validTimezones := map[string]bool{
		"UTC":            true,
		"Africa/Dakar":   true,
		"Africa/Abidjan": true,
		"Africa/Bamako":  true,
		"Africa/Conakry": true,
		"GMT":            true,
	}

	if !validTimezones[timezone] {
		return &ValidationError{
			Field:   "timezone",
			Message: "Invalid timezone. Supported timezones: UTC, Africa/Dakar, Africa/Abidjan, Africa/Bamako, Africa/Conakry, GMT",
		}
	}

	return nil
}

// ValidationError represents a validation error
type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation error for field '%s': %s", e.Field, e.Message)
}