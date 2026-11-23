package scheduling

import (
	"encoding/json"
	"fmt"

	sharedDomain "maagi/internal/shared/domain"
)

// ScheduleCategory defines the high-level category of a schedule
type ScheduleCategory string

const (
	CategoryNotification ScheduleCategory = "notification"
	CategoryFinancial    ScheduleCategory = "financial"
	CategoryReporting    ScheduleCategory = "reporting"
	CategoryMaintenance  ScheduleCategory = "maintenance"
	CategorySystem       ScheduleCategory = "system"
)

// ScheduleDefinition represents a global schedule template that can be instantiated
// per tenant. It defines the type of schedule, its configuration options, and event handling.
//
// Examples:
// - "rent_reminder" - Sends rent payment reminders
// - "lease_expiry_notice" - Notifies about expiring leases
// - "invoice_generation" - Creates recurring invoices
type ScheduleDefinition struct {
	// Primary key
	ID sharedDomain.ID `json:"id"`

	// Schedule type (unique identifier)
	ScheduleType string `json:"schedule_type"`

	// Metadata
	Name        string `json:"name"`
	Description string `json:"description"`
	Category    string `json:"category"`

	// Event configuration
	EventType   string `json:"event_type"`   // e.g., "schedule.rent_reminder.triggered"
	EventStream string `json:"event_stream"` // e.g., "notification-events"

	// Default configuration
	DefaultCronExpression string          `json:"default_cron_expression,omitempty"` // Can be null if dynamic
	DefaultConfig         json.RawMessage `json:"default_config"`

	// Channels and features
	AvailableChannels  json.RawMessage `json:"available_channels"` // ['email', 'sms', 'whatsapp']
	ConfigurableFields json.RawMessage `json:"configurable_fields"`

	// System flags
	IsSystemSchedule bool `json:"is_system_schedule"` // true for predefined schedules
	IsActive         bool `json:"is_active"`

	// Metadata
	Tags     json.RawMessage `json:"tags"`
	Metadata json.RawMessage `json:"metadata"`

	// Audit fields
	CreatedAt sharedDomain.Timestamp `json:"created_at"`
	UpdatedAt sharedDomain.Timestamp `json:"updated_at"`
}

// FieldDefinition defines a configurable field with validation rules
type FieldDefinition struct {
	Type        string                 `json:"type"`        // "string", "integer", "array", "boolean", "date", "object"
	Description string                 `json:"description"` // Human-readable description
	Default     interface{}            `json:"default"`     // Default value
	Required    bool                   `json:"required"`    // Whether field is required
	Validation  map[string]interface{} `json:"validation"`  // Validation rules (min, max, enum, pattern, etc.)
}

// NewScheduleDefinition creates a new schedule definition
func NewScheduleDefinition(
	scheduleType, name string,
	category ScheduleCategory,
	eventType, eventStream string,
) *ScheduleDefinition {
	return &ScheduleDefinition{
		ID:                 sharedDomain.NewID(),
		ScheduleType:       scheduleType,
		Name:               name,
		Category:           string(category),
		EventType:          eventType,
		EventStream:        eventStream,
		DefaultConfig:      json.RawMessage("{}"),
		AvailableChannels:  json.RawMessage("[]"),
		ConfigurableFields: json.RawMessage("{}"),
		IsSystemSchedule:   false,
		IsActive:           true,
		Tags:               json.RawMessage("[]"),
		Metadata:           json.RawMessage("{}"),
		CreatedAt:          sharedDomain.NewTimestamp(),
		UpdatedAt:          sharedDomain.NewTimestamp(),
	}
}

// TableName returns the table name for GORM
func (ScheduleDefinition) TableName() string {
	return "messaging.schedule_definitions"
}

// ============================================================================
// Business Methods
// ============================================================================

// IsValid validates the schedule definition
func (sd *ScheduleDefinition) IsValid() error {
	if sd.ScheduleType == "" {
		return sharedDomain.NewDomainError("invalid_schedule_type", "Schedule type cannot be empty")
	}

	if sd.Name == "" {
		return sharedDomain.NewDomainError("invalid_name", "Schedule name cannot be empty")
	}

	if !sd.IsValidCategory() {
		return sharedDomain.NewDomainError("invalid_category", fmt.Sprintf("Invalid category: %s", sd.Category))
	}

	if sd.EventType == "" {
		return sharedDomain.NewDomainError("invalid_event_type", "Event type cannot be empty")
	}

	if sd.EventStream == "" {
		return sharedDomain.NewDomainError("invalid_event_stream", "Event stream cannot be empty")
	}

	return nil
}

// IsValidCategory checks if the category is one of the allowed values
func (sd *ScheduleDefinition) IsValidCategory() bool {
	validCategories := map[string]bool{
		string(CategoryNotification): true,
		string(CategoryFinancial):    true,
		string(CategoryReporting):    true,
		string(CategoryMaintenance):  true,
		string(CategorySystem):       true,
	}

	return validCategories[sd.Category]
}

// Activate activates the schedule definition
func (sd *ScheduleDefinition) Activate() error {
	if sd.IsActive {
		return sharedDomain.NewDomainError("already_active", "Schedule definition is already active")
	}

	sd.IsActive = true
	sd.UpdatedAt = sharedDomain.NewTimestamp()
	return nil
}

// Deactivate deactivates the schedule definition
func (sd *ScheduleDefinition) Deactivate() error {
	if !sd.IsActive {
		return sharedDomain.NewDomainError("already_inactive", "Schedule definition is already inactive")
	}

	sd.IsActive = false
	sd.UpdatedAt = sharedDomain.NewTimestamp()
	return nil
}

// UpdateDescription updates the schedule description
func (sd *ScheduleDefinition) UpdateDescription(description string) {
	sd.Description = description
	sd.UpdatedAt = sharedDomain.NewTimestamp()
}

// SetDefaultCronExpression sets the default cron expression
func (sd *ScheduleDefinition) SetDefaultCronExpression(cronExpr string) error {
	// TODO: Add cron expression validation when robfig/cron/v3 is integrated
	// For now, just basic validation
	if cronExpr != "" && len(cronExpr) < 9 {
		return sharedDomain.NewDomainError("invalid_cron", "Cron expression appears to be invalid")
	}

	sd.DefaultCronExpression = cronExpr
	sd.UpdatedAt = sharedDomain.NewTimestamp()
	return nil
}

// ============================================================================
// Configuration Methods
// ============================================================================

// GetDefaultConfig returns the default configuration as a map
func (sd *ScheduleDefinition) GetDefaultConfig() (map[string]interface{}, error) {
	var config map[string]interface{}
	if len(sd.DefaultConfig) == 0 || string(sd.DefaultConfig) == "{}" {
		return make(map[string]interface{}), nil
	}

	err := json.Unmarshal(sd.DefaultConfig, &config)
	if err != nil {
		return nil, sharedDomain.NewDomainError("invalid_config", "Failed to parse default config")
	}

	return config, nil
}

// SetDefaultConfig sets the default configuration
func (sd *ScheduleDefinition) SetDefaultConfig(config map[string]interface{}) error {
	configJSON, err := json.Marshal(config)
	if err != nil {
		return sharedDomain.NewDomainError("invalid_config", "Failed to serialize config")
	}

	sd.DefaultConfig = json.RawMessage(configJSON)
	sd.UpdatedAt = sharedDomain.NewTimestamp()
	return nil
}

// GetAvailableChannels returns the list of available channels
func (sd *ScheduleDefinition) GetAvailableChannels() ([]string, error) {
	var channels []string
	if len(sd.AvailableChannels) == 0 || string(sd.AvailableChannels) == "[]" {
		return []string{}, nil
	}

	err := json.Unmarshal(sd.AvailableChannels, &channels)
	if err != nil {
		return nil, sharedDomain.NewDomainError("invalid_channels", "Failed to parse available channels")
	}

	return channels, nil
}

// SetAvailableChannels sets the available channels
func (sd *ScheduleDefinition) SetAvailableChannels(channels []string) error {
	// Validate channels
	validChannels := map[string]bool{
		"email":    true,
		"sms":      true,
		"whatsapp": true,
		"push":     true,
	}

	for _, channel := range channels {
		if !validChannels[channel] {
			return sharedDomain.NewDomainError("invalid_channel", fmt.Sprintf("Invalid channel: %s", channel))
		}
	}

	channelsJSON, err := json.Marshal(channels)
	if err != nil {
		return sharedDomain.NewDomainError("invalid_channels", "Failed to serialize channels")
	}

	sd.AvailableChannels = json.RawMessage(channelsJSON)
	sd.UpdatedAt = sharedDomain.NewTimestamp()
	return nil
}

// GetConfigurableFields returns the field definitions
func (sd *ScheduleDefinition) GetConfigurableFields() (map[string]FieldDefinition, error) {
	var fields map[string]FieldDefinition
	if len(sd.ConfigurableFields) == 0 || string(sd.ConfigurableFields) == "{}" {
		return make(map[string]FieldDefinition), nil
	}

	err := json.Unmarshal(sd.ConfigurableFields, &fields)
	if err != nil {
		return nil, sharedDomain.NewDomainError("invalid_fields", "Failed to parse configurable fields")
	}

	return fields, nil
}

// SetConfigurableFields sets the field definitions
func (sd *ScheduleDefinition) SetConfigurableFields(fields map[string]FieldDefinition) error {
	fieldsJSON, err := json.Marshal(fields)
	if err != nil {
		return sharedDomain.NewDomainError("invalid_fields", "Failed to serialize fields")
	}

	sd.ConfigurableFields = json.RawMessage(fieldsJSON)
	sd.UpdatedAt = sharedDomain.NewTimestamp()
	return nil
}

// ValidateConfig validates a tenant's config against this definition's rules
func (sd *ScheduleDefinition) ValidateConfig(config map[string]interface{}) error {
	fields, err := sd.GetConfigurableFields()
	if err != nil {
		return err
	}

	// Check required fields
	for fieldName, fieldDef := range fields {
		value, exists := config[fieldName]

		if fieldDef.Required && !exists {
			return sharedDomain.NewDomainError("missing_required_field",
				fmt.Sprintf("Required field '%s' is missing", fieldName))
		}

		if exists {
			// Validate field type (basic validation)
			if err := sd.validateFieldType(fieldName, value, fieldDef); err != nil {
				return err
			}
		}
	}

	return nil
}

// validateFieldType performs basic type validation
func (sd *ScheduleDefinition) validateFieldType(fieldName string, value interface{}, fieldDef FieldDefinition) error {
	switch fieldDef.Type {
	case "string":
		if _, ok := value.(string); !ok {
			return sharedDomain.NewDomainError("invalid_field_type",
				fmt.Sprintf("Field '%s' must be a string", fieldName))
		}
	case "integer":
		// JSON numbers are float64, so we check if it's a valid integer
		if num, ok := value.(float64); !ok || num != float64(int(num)) {
			return sharedDomain.NewDomainError("invalid_field_type",
				fmt.Sprintf("Field '%s' must be an integer", fieldName))
		}
	case "boolean":
		if _, ok := value.(bool); !ok {
			return sharedDomain.NewDomainError("invalid_field_type",
				fmt.Sprintf("Field '%s' must be a boolean", fieldName))
		}
	case "array":
		if _, ok := value.([]interface{}); !ok {
			return sharedDomain.NewDomainError("invalid_field_type",
				fmt.Sprintf("Field '%s' must be an array", fieldName))
		}
	case "object":
		if _, ok := value.(map[string]interface{}); !ok {
			return sharedDomain.NewDomainError("invalid_field_type",
				fmt.Sprintf("Field '%s' must be an object", fieldName))
		}
	}

	return nil
}

// ============================================================================
// Helper Functions
// ============================================================================

// ParseScheduleCategory parses a string into ScheduleCategory
func ParseScheduleCategory(category string) (ScheduleCategory, error) {
	switch category {
	case "notification":
		return CategoryNotification, nil
	case "financial":
		return CategoryFinancial, nil
	case "reporting":
		return CategoryReporting, nil
	case "maintenance":
		return CategoryMaintenance, nil
	case "system":
		return CategorySystem, nil
	default:
		return "", sharedDomain.NewDomainError("invalid_category",
			fmt.Sprintf("Invalid schedule category: %s", category))
	}
}
