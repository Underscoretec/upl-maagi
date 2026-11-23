package scheduling

import (
	"encoding/json"
	"testing"

	sharedDomain "maagi/internal/shared/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ============================================================================
// Factory Method Tests
// ============================================================================

func TestNewScheduleDefinition(t *testing.T) {
	t.Run("creates valid schedule definition", func(t *testing.T) {
		sd := NewScheduleDefinition(
			"test_schedule",
			"Test Schedule",
			CategoryNotification,
			"schedule.test.triggered",
			"notification-events",
		)

		assert.NotNil(t, sd)
		assert.NotEqual(t, sharedDomain.ID{}, sd.ID)
		assert.Equal(t, "test_schedule", sd.ScheduleType)
		assert.Equal(t, "Test Schedule", sd.Name)
		assert.Equal(t, string(CategoryNotification), sd.Category)
		assert.Equal(t, "schedule.test.triggered", sd.EventType)
		assert.Equal(t, "notification-events", sd.EventStream)
		assert.False(t, sd.IsSystemSchedule)
		assert.True(t, sd.IsActive)
		assert.NotNil(t, sd.DefaultConfig)
		assert.NotNil(t, sd.AvailableChannels)
		assert.NotNil(t, sd.ConfigurableFields)
	})

	t.Run("initializes all categories correctly", func(t *testing.T) {
		categories := []ScheduleCategory{
			CategoryNotification,
			CategoryFinancial,
			CategoryReporting,
			CategoryMaintenance,
			CategorySystem,
		}

		for _, category := range categories {
			sd := NewScheduleDefinition(
				"test_"+string(category),
				"Test",
				category,
				"test.event",
				"test-stream",
			)
			assert.Equal(t, string(category), sd.Category)
		}
	})
}

// ============================================================================
// Validation Tests
// ============================================================================

func TestScheduleDefinition_IsValid(t *testing.T) {
	t.Run("valid definition passes validation", func(t *testing.T) {
		sd := NewScheduleDefinition(
			"test_schedule",
			"Test Schedule",
			CategoryNotification,
			"schedule.test.triggered",
			"notification-events",
		)

		err := sd.IsValid()
		assert.NoError(t, err)
	})

	t.Run("empty schedule type fails validation", func(t *testing.T) {
		sd := NewScheduleDefinition(
			"",
			"Test Schedule",
			CategoryNotification,
			"schedule.test.triggered",
			"notification-events",
		)

		err := sd.IsValid()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "Schedule type cannot be empty")
	})

	t.Run("empty name fails validation", func(t *testing.T) {
		sd := NewScheduleDefinition(
			"test_schedule",
			"",
			CategoryNotification,
			"schedule.test.triggered",
			"notification-events",
		)

		err := sd.IsValid()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "Schedule name cannot be empty")
	})

	t.Run("invalid category fails validation", func(t *testing.T) {
		sd := NewScheduleDefinition(
			"test_schedule",
			"Test Schedule",
			CategoryNotification,
			"schedule.test.triggered",
			"notification-events",
		)
		sd.Category = "invalid_category"

		err := sd.IsValid()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "Invalid category")
	})

	t.Run("empty event type fails validation", func(t *testing.T) {
		sd := NewScheduleDefinition(
			"test_schedule",
			"Test Schedule",
			CategoryNotification,
			"",
			"notification-events",
		)

		err := sd.IsValid()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "Event type cannot be empty")
	})

	t.Run("empty event stream fails validation", func(t *testing.T) {
		sd := NewScheduleDefinition(
			"test_schedule",
			"Test Schedule",
			CategoryNotification,
			"schedule.test.triggered",
			"",
		)

		err := sd.IsValid()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "Event stream cannot be empty")
	})
}

func TestScheduleDefinition_IsValidCategory(t *testing.T) {
	validCategories := []string{
		string(CategoryNotification),
		string(CategoryFinancial),
		string(CategoryReporting),
		string(CategoryMaintenance),
		string(CategorySystem),
	}

	t.Run("valid categories return true", func(t *testing.T) {
		for _, category := range validCategories {
			sd := &ScheduleDefinition{Category: category}
			assert.True(t, sd.IsValidCategory(), "Category %s should be valid", category)
		}
	})

	t.Run("invalid categories return false", func(t *testing.T) {
		invalidCategories := []string{
			"invalid",
			"unknown",
			"",
			"NOTIFICATION", // case-sensitive
		}

		for _, category := range invalidCategories {
			sd := &ScheduleDefinition{Category: category}
			assert.False(t, sd.IsValidCategory(), "Category %s should be invalid", category)
		}
	})
}

// ============================================================================
// Lifecycle Method Tests
// ============================================================================

func TestScheduleDefinition_Activate(t *testing.T) {
	t.Run("activates inactive definition", func(t *testing.T) {
		sd := NewScheduleDefinition(
			"test_schedule",
			"Test Schedule",
			CategoryNotification,
			"schedule.test.triggered",
			"notification-events",
		)
		sd.IsActive = false
		initialUpdatedAt := sd.UpdatedAt

		err := sd.Activate()

		assert.NoError(t, err)
		assert.True(t, sd.IsActive)
		assert.NotEqual(t, initialUpdatedAt, sd.UpdatedAt)
	})

	t.Run("fails to activate already active definition", func(t *testing.T) {
		sd := NewScheduleDefinition(
			"test_schedule",
			"Test Schedule",
			CategoryNotification,
			"schedule.test.triggered",
			"notification-events",
		)
		sd.IsActive = true

		err := sd.Activate()

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "already active")
	})
}

func TestScheduleDefinition_Deactivate(t *testing.T) {
	t.Run("deactivates active definition", func(t *testing.T) {
		sd := NewScheduleDefinition(
			"test_schedule",
			"Test Schedule",
			CategoryNotification,
			"schedule.test.triggered",
			"notification-events",
		)
		sd.IsActive = true
		initialUpdatedAt := sd.UpdatedAt

		err := sd.Deactivate()

		assert.NoError(t, err)
		assert.False(t, sd.IsActive)
		assert.NotEqual(t, initialUpdatedAt, sd.UpdatedAt)
	})

	t.Run("fails to deactivate already inactive definition", func(t *testing.T) {
		sd := NewScheduleDefinition(
			"test_schedule",
			"Test Schedule",
			CategoryNotification,
			"schedule.test.triggered",
			"notification-events",
		)
		sd.IsActive = false

		err := sd.Deactivate()

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "already inactive")
	})
}

func TestScheduleDefinition_UpdateDescription(t *testing.T) {
	t.Run("updates description and timestamp", func(t *testing.T) {
		sd := NewScheduleDefinition(
			"test_schedule",
			"Test Schedule",
			CategoryNotification,
			"schedule.test.triggered",
			"notification-events",
		)
		initialUpdatedAt := sd.UpdatedAt

		newDescription := "Updated description for testing"
		sd.UpdateDescription(newDescription)

		assert.Equal(t, newDescription, sd.Description)
		assert.NotEqual(t, initialUpdatedAt, sd.UpdatedAt)
	})

	t.Run("handles empty description", func(t *testing.T) {
		sd := NewScheduleDefinition(
			"test_schedule",
			"Test Schedule",
			CategoryNotification,
			"schedule.test.triggered",
			"notification-events",
		)

		sd.UpdateDescription("")
		assert.Equal(t, "", sd.Description)
	})
}

func TestScheduleDefinition_SetDefaultCronExpression(t *testing.T) {
	t.Run("sets valid cron expression", func(t *testing.T) {
		sd := NewScheduleDefinition(
			"test_schedule",
			"Test Schedule",
			CategoryNotification,
			"schedule.test.triggered",
			"notification-events",
		)
		initialUpdatedAt := sd.UpdatedAt

		cronExpr := "0 9 * * *" // Daily at 9 AM
		err := sd.SetDefaultCronExpression(cronExpr)

		assert.NoError(t, err)
		assert.Equal(t, cronExpr, sd.DefaultCronExpression)
		assert.NotEqual(t, initialUpdatedAt, sd.UpdatedAt)
	})

	t.Run("rejects too short cron expression", func(t *testing.T) {
		sd := NewScheduleDefinition(
			"test_schedule",
			"Test Schedule",
			CategoryNotification,
			"schedule.test.triggered",
			"notification-events",
		)

		err := sd.SetDefaultCronExpression("0 9")

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "invalid")
	})

	t.Run("allows empty cron expression", func(t *testing.T) {
		sd := NewScheduleDefinition(
			"test_schedule",
			"Test Schedule",
			CategoryNotification,
			"schedule.test.triggered",
			"notification-events",
		)

		err := sd.SetDefaultCronExpression("")

		assert.NoError(t, err)
		assert.Equal(t, "", sd.DefaultCronExpression)
	})
}

// ============================================================================
// Configuration Method Tests
// ============================================================================

func TestScheduleDefinition_DefaultConfig(t *testing.T) {
	t.Run("gets empty default config", func(t *testing.T) {
		sd := NewScheduleDefinition(
			"test_schedule",
			"Test Schedule",
			CategoryNotification,
			"schedule.test.triggered",
			"notification-events",
		)

		config, err := sd.GetDefaultConfig()

		assert.NoError(t, err)
		assert.NotNil(t, config)
		assert.Empty(t, config)
	})

	t.Run("sets and gets default config", func(t *testing.T) {
		sd := NewScheduleDefinition(
			"test_schedule",
			"Test Schedule",
			CategoryNotification,
			"schedule.test.triggered",
			"notification-events",
		)

		testConfig := map[string]interface{}{
			"days_before": []int{7, 3, 1},
			"time":        "09:00",
			"enabled":     true,
		}

		err := sd.SetDefaultConfig(testConfig)
		require.NoError(t, err)

		retrievedConfig, err := sd.GetDefaultConfig()
		require.NoError(t, err)

		assert.Equal(t, float64(7), retrievedConfig["days_before"].([]interface{})[0])
		assert.Equal(t, "09:00", retrievedConfig["time"])
		assert.Equal(t, true, retrievedConfig["enabled"])
	})

	t.Run("handles complex nested config", func(t *testing.T) {
		sd := NewScheduleDefinition(
			"test_schedule",
			"Test Schedule",
			CategoryNotification,
			"schedule.test.triggered",
			"notification-events",
		)

		complexConfig := map[string]interface{}{
			"notification": map[string]interface{}{
				"channels": []string{"email", "sms"},
				"settings": map[string]interface{}{
					"priority": "high",
					"retry":    3,
				},
			},
		}

		err := sd.SetDefaultConfig(complexConfig)
		require.NoError(t, err)

		retrievedConfig, err := sd.GetDefaultConfig()
		require.NoError(t, err)

		notification := retrievedConfig["notification"].(map[string]interface{})
		channels := notification["channels"].([]interface{})
		assert.Equal(t, "email", channels[0])
	})
}

func TestScheduleDefinition_AvailableChannels(t *testing.T) {
	t.Run("gets empty channels list", func(t *testing.T) {
		sd := NewScheduleDefinition(
			"test_schedule",
			"Test Schedule",
			CategoryNotification,
			"schedule.test.triggered",
			"notification-events",
		)

		channels, err := sd.GetAvailableChannels()

		assert.NoError(t, err)
		assert.NotNil(t, channels)
		assert.Empty(t, channels)
	})

	t.Run("sets and gets valid channels", func(t *testing.T) {
		sd := NewScheduleDefinition(
			"test_schedule",
			"Test Schedule",
			CategoryNotification,
			"schedule.test.triggered",
			"notification-events",
		)

		validChannels := []string{"email", "sms", "whatsapp"}
		err := sd.SetAvailableChannels(validChannels)
		require.NoError(t, err)

		retrievedChannels, err := sd.GetAvailableChannels()
		require.NoError(t, err)

		assert.Equal(t, validChannels, retrievedChannels)
	})

	t.Run("rejects invalid channel", func(t *testing.T) {
		sd := NewScheduleDefinition(
			"test_schedule",
			"Test Schedule",
			CategoryNotification,
			"schedule.test.triggered",
			"notification-events",
		)

		invalidChannels := []string{"email", "invalid_channel"}
		err := sd.SetAvailableChannels(invalidChannels)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "Invalid channel")
	})

	t.Run("accepts all valid channels", func(t *testing.T) {
		sd := NewScheduleDefinition(
			"test_schedule",
			"Test Schedule",
			CategoryNotification,
			"schedule.test.triggered",
			"notification-events",
		)

		allValidChannels := []string{"email", "sms", "whatsapp", "push"}
		err := sd.SetAvailableChannels(allValidChannels)

		assert.NoError(t, err)
	})
}

func TestScheduleDefinition_ConfigurableFields(t *testing.T) {
	t.Run("gets empty fields", func(t *testing.T) {
		sd := NewScheduleDefinition(
			"test_schedule",
			"Test Schedule",
			CategoryNotification,
			"schedule.test.triggered",
			"notification-events",
		)

		fields, err := sd.GetConfigurableFields()

		assert.NoError(t, err)
		assert.NotNil(t, fields)
		assert.Empty(t, fields)
	})

	t.Run("sets and gets field definitions", func(t *testing.T) {
		sd := NewScheduleDefinition(
			"test_schedule",
			"Test Schedule",
			CategoryNotification,
			"schedule.test.triggered",
			"notification-events",
		)

		fieldDefs := map[string]FieldDefinition{
			"days_before": {
				Type:        "array",
				Description: "Days before due date",
				Default:     []int{7, 3, 1},
				Required:    true,
				Validation: map[string]interface{}{
					"min": 1,
					"max": 30,
				},
			},
			"time": {
				Type:        "string",
				Description: "Time of day",
				Default:     "09:00",
				Required:    false,
				Validation: map[string]interface{}{
					"pattern": "^([0-1][0-9]|2[0-3]):[0-5][0-9]$",
				},
			},
		}

		err := sd.SetConfigurableFields(fieldDefs)
		require.NoError(t, err)

		retrievedFields, err := sd.GetConfigurableFields()
		require.NoError(t, err)

		assert.Len(t, retrievedFields, 2)
		assert.Equal(t, "array", retrievedFields["days_before"].Type)
		assert.Equal(t, "Days before due date", retrievedFields["days_before"].Description)
		assert.True(t, retrievedFields["days_before"].Required)
		assert.False(t, retrievedFields["time"].Required)
	})
}

// ============================================================================
// Config Validation Tests
// ============================================================================

func TestScheduleDefinition_ValidateConfig(t *testing.T) {
	setupDefinitionWithFields := func() *ScheduleDefinition {
		sd := NewScheduleDefinition(
			"test_schedule",
			"Test Schedule",
			CategoryNotification,
			"schedule.test.triggered",
			"notification-events",
		)

		fieldDefs := map[string]FieldDefinition{
			"days_before": {
				Type:        "array",
				Description: "Days before due date",
				Required:    true,
			},
			"time": {
				Type:        "string",
				Description: "Time of day",
				Required:    false,
			},
			"count": {
				Type:        "integer",
				Description: "Count of items",
				Required:    true,
			},
			"enabled": {
				Type:        "boolean",
				Description: "Feature enabled",
				Required:    false,
			},
			"settings": {
				Type:        "object",
				Description: "Additional settings",
				Required:    false,
			},
		}

		_ = sd.SetConfigurableFields(fieldDefs)
		return sd
	}

	t.Run("valid config passes validation", func(t *testing.T) {
		sd := setupDefinitionWithFields()

		config := map[string]interface{}{
			"days_before": []interface{}{7, 3, 1},
			"time":        "09:00",
			"count":       float64(5),
			"enabled":     true,
			"settings": map[string]interface{}{
				"priority": "high",
			},
		}

		err := sd.ValidateConfig(config)
		assert.NoError(t, err)
	})

	t.Run("missing required field fails validation", func(t *testing.T) {
		sd := setupDefinitionWithFields()

		config := map[string]interface{}{
			"time": "09:00",
			// Missing required "days_before" and "count"
		}

		err := sd.ValidateConfig(config)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "Required field")
	})

	t.Run("validates string type", func(t *testing.T) {
		sd := setupDefinitionWithFields()

		config := map[string]interface{}{
			"days_before": []interface{}{7},
			"count":       float64(5),
			"time":        123, // Wrong type - should be string
		}

		err := sd.ValidateConfig(config)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "must be a string")
	})

	t.Run("validates integer type", func(t *testing.T) {
		sd := setupDefinitionWithFields()

		config := map[string]interface{}{
			"days_before": []interface{}{7},
			"count":       "not a number", // Wrong type
		}

		err := sd.ValidateConfig(config)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "must be an integer")
	})

	t.Run("validates boolean type", func(t *testing.T) {
		sd := setupDefinitionWithFields()

		config := map[string]interface{}{
			"days_before": []interface{}{7},
			"count":       float64(5),
			"enabled":     "yes", // Wrong type
		}

		err := sd.ValidateConfig(config)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "must be a boolean")
	})

	t.Run("validates array type", func(t *testing.T) {
		sd := setupDefinitionWithFields()

		config := map[string]interface{}{
			"days_before": "not an array", // Wrong type
			"count":       float64(5),
		}

		err := sd.ValidateConfig(config)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "must be an array")
	})

	t.Run("validates object type", func(t *testing.T) {
		sd := setupDefinitionWithFields()

		config := map[string]interface{}{
			"days_before": []interface{}{7},
			"count":       float64(5),
			"settings":    "not an object", // Wrong type
		}

		err := sd.ValidateConfig(config)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "must be an object")
	})

	t.Run("allows optional fields to be missing", func(t *testing.T) {
		sd := setupDefinitionWithFields()

		config := map[string]interface{}{
			"days_before": []interface{}{7, 3, 1},
			"count":       float64(10),
			// Optional fields "time", "enabled", "settings" are missing - should be OK
		}

		err := sd.ValidateConfig(config)
		assert.NoError(t, err)
	})
}

// ============================================================================
// Helper Function Tests
// ============================================================================

func TestParseScheduleCategory(t *testing.T) {
	t.Run("parses valid categories", func(t *testing.T) {
		testCases := []struct {
			input    string
			expected ScheduleCategory
		}{
			{"notification", CategoryNotification},
			{"financial", CategoryFinancial},
			{"reporting", CategoryReporting},
			{"maintenance", CategoryMaintenance},
			{"system", CategorySystem},
		}

		for _, tc := range testCases {
			category, err := ParseScheduleCategory(tc.input)
			assert.NoError(t, err)
			assert.Equal(t, tc.expected, category)
		}
	})

	t.Run("rejects invalid categories", func(t *testing.T) {
		invalidCategories := []string{
			"invalid",
			"unknown",
			"",
			"NOTIFICATION", // case-sensitive
		}

		for _, input := range invalidCategories {
			_, err := ParseScheduleCategory(input)
			assert.Error(t, err)
			assert.Contains(t, err.Error(), "Invalid schedule category")
		}
	})
}

// ============================================================================
// GORM Table Name Test
// ============================================================================

func TestScheduleDefinition_TableName(t *testing.T) {
	t.Run("returns correct table name", func(t *testing.T) {
		sd := ScheduleDefinition{}
		tableName := sd.TableName()
		assert.Equal(t, "messaging.schedule_definitions", tableName)
	})
}

// ============================================================================
// Edge Cases and Integration Tests
// ============================================================================

func TestScheduleDefinition_JSONBHandling(t *testing.T) {
	t.Run("handles malformed JSONB gracefully", func(t *testing.T) {
		sd := &ScheduleDefinition{
			DefaultConfig: json.RawMessage("invalid json"),
		}

		_, err := sd.GetDefaultConfig()
		assert.Error(t, err)
	})

	t.Run("handles empty JSONB", func(t *testing.T) {
		sd := &ScheduleDefinition{
			DefaultConfig: json.RawMessage("{}"),
		}

		config, err := sd.GetDefaultConfig()
		assert.NoError(t, err)
		assert.Empty(t, config)
	})

	t.Run("handles null JSONB", func(t *testing.T) {
		sd := &ScheduleDefinition{
			DefaultConfig: json.RawMessage(""),
		}

		config, err := sd.GetDefaultConfig()
		assert.NoError(t, err)
		assert.Empty(t, config)
	})
}

func TestScheduleDefinition_CompleteLifecycle(t *testing.T) {
	t.Run("complete schedule definition lifecycle", func(t *testing.T) {
		// Create
		sd := NewScheduleDefinition(
			"rent_reminder",
			"Rent Payment Reminders",
			CategoryNotification,
			"schedule.rent_reminder.triggered",
			"notification-events",
		)

		// Set configuration
		err := sd.SetDefaultCronExpression("0 9 * * *")
		require.NoError(t, err)

		channels := []string{"email", "sms"}
		err = sd.SetAvailableChannels(channels)
		require.NoError(t, err)

		fieldDefs := map[string]FieldDefinition{
			"days_before": {
				Type:        "array",
				Description: "Days before due date",
				Required:    true,
			},
		}
		err = sd.SetConfigurableFields(fieldDefs)
		require.NoError(t, err)

		// Validate
		err = sd.IsValid()
		assert.NoError(t, err)

		// Deactivate
		err = sd.Deactivate()
		assert.NoError(t, err)
		assert.False(t, sd.IsActive)

		// Reactivate
		err = sd.Activate()
		assert.NoError(t, err)
		assert.True(t, sd.IsActive)

		// Validate config
		config := map[string]interface{}{
			"days_before": []interface{}{7, 3, 1},
		}
		err = sd.ValidateConfig(config)
		assert.NoError(t, err)
	})
}
