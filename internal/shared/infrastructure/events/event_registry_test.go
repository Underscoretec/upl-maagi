package events

import (
	"fmt"
	"testing"
	"time"

	"maagi/internal/shared/infrastructure/logger"
)

func TestNewEventRegistry(t *testing.T) {
	testLogger := logger.NewTestDomainLogger()
	registry := NewEventRegistry(testLogger)

	if registry == nil {
		t.Fatal("NewEventRegistry should return a non-nil registry")
	}

	if registry.Count() != 0 {
		t.Errorf("New registry should be empty, got %d event types", registry.Count())
	}
}

func TestEventRegistry_RegisterEventType(t *testing.T) {
	testLogger := logger.NewTestDomainLogger()
	registry := NewEventRegistry(testLogger)

	tests := []struct {
		name    string
		def     *EventTypeDefinition
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid event type",
			def: &EventTypeDefinition{
				EventType:   "property.registered",
				Category:    "property",
				Version:     1,
				Description: "Property registered event",
			},
			wantErr: false,
		},
		{
			name: "missing event type",
			def: &EventTypeDefinition{
				Category: "property",
				Version:  1,
			},
			wantErr: true,
			errMsg:  "event_type is required",
		},
		{
			name: "missing category",
			def: &EventTypeDefinition{
				EventType: "property.registered",
				Version:   1,
			},
			wantErr: true,
			errMsg:  "category is required",
		},
		{
			name: "invalid version",
			def: &EventTypeDefinition{
				EventType: "property.registered",
				Category:  "property",
				Version:   0,
			},
			wantErr: true,
			errMsg:  "version must be positive",
		},
		{
			name: "auto-assigned stream name",
			def: &EventTypeDefinition{
				EventType:   "rental.lease.created",
				Category:    "rental",
				Version:     1,
				Description: "Lease created event",
			},
			wantErr: false,
		},
		{
			name: "explicit stream name",
			def: &EventTypeDefinition{
				EventType:   "payment.completed",
				Category:    "financial",
				Version:     1,
				StreamName:  "custom-financial-stream",
				Description: "Payment completed event",
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := registry.RegisterEventType(tt.def)

			if tt.wantErr {
				if err == nil {
					t.Errorf("RegisterEventType() expected error, got nil")
				}
				// We don't check exact error message as it may vary
			} else {
				if err != nil {
					t.Errorf("RegisterEventType() unexpected error = %v", err)
				}

				// Verify event was registered
				retrieved, err := registry.GetEventType(tt.def.EventType)
				if err != nil {
					t.Errorf("GetEventType() failed after registration: %v", err)
				}

				if retrieved.EventType != tt.def.EventType {
					t.Errorf("Retrieved event type = %v, want %v", retrieved.EventType, tt.def.EventType)
				}

				// Verify timestamps were set
				if retrieved.CreatedAt.IsZero() {
					t.Error("CreatedAt should be set")
				}
				if retrieved.UpdatedAt.IsZero() {
					t.Error("UpdatedAt should be set")
				}

				// Verify default retention was applied if not specified
				if tt.def.Retention.MaxAge == 0 && retrieved.Retention.MaxAge != 24*time.Hour {
					t.Errorf("Default MaxAge not applied, got %v", retrieved.Retention.MaxAge)
				}
			}
		})
	}
}

func TestEventRegistry_DuplicateRegistration(t *testing.T) {
	testLogger := logger.NewTestDomainLogger()
	registry := NewEventRegistry(testLogger)

	// Register first time
	def1 := &EventTypeDefinition{
		EventType:   "property.registered",
		Category:    "property",
		Version:     1,
		Description: "First registration",
	}

	err := registry.RegisterEventType(def1)
	if err != nil {
		t.Fatalf("First registration failed: %v", err)
	}

	// Try to register same event type with same version
	def2 := &EventTypeDefinition{
		EventType:   "property.registered",
		Category:    "property",
		Version:     1,
		Description: "Second registration",
	}

	err = registry.RegisterEventType(def2)
	if err == nil {
		t.Error("Expected error for duplicate registration with same version")
	}

	// Try to register with lower version
	def3 := &EventTypeDefinition{
		EventType:   "property.registered",
		Category:    "property",
		Version:     0,
		Description: "Lower version",
	}

	err = registry.RegisterEventType(def3)
	if err == nil {
		t.Error("Expected error for registration with lower version")
	}
}

func TestEventRegistry_VersionUpgrade(t *testing.T) {
	testLogger := logger.NewTestDomainLogger()
	registry := NewEventRegistry(testLogger)

	// Register version 1
	def1 := &EventTypeDefinition{
		EventType:   "property.registered",
		Category:    "property",
		Version:     1,
		Description: "Version 1",
	}

	err := registry.RegisterEventType(def1)
	if err != nil {
		t.Fatalf("Version 1 registration failed: %v", err)
	}

	// Upgrade to version 2
	def2 := &EventTypeDefinition{
		EventType:   "property.registered",
		Category:    "property",
		Version:     2,
		Description: "Version 2",
	}

	err = registry.RegisterEventType(def2)
	if err != nil {
		t.Errorf("Version upgrade failed: %v", err)
	}

	// Verify version 2 is now registered
	retrieved, err := registry.GetEventType("property.registered")
	if err != nil {
		t.Fatalf("GetEventType failed: %v", err)
	}

	if retrieved.Version != 2 {
		t.Errorf("Version = %d, want 2", retrieved.Version)
	}

	if retrieved.Description != "Version 2" {
		t.Errorf("Description not updated after version upgrade")
	}
}

func TestEventRegistry_GetEventType(t *testing.T) {
	testLogger := logger.NewTestDomainLogger()
	registry := NewEventRegistry(testLogger)

	// Register test event
	def := &EventTypeDefinition{
		EventType:   "property.registered",
		Category:    "property",
		Version:     1,
		Description: "Test event",
	}

	_ = registry.RegisterEventType(def)

	tests := []struct {
		name      string
		eventType string
		wantErr   bool
	}{
		{
			name:      "existing event type",
			eventType: "property.registered",
			wantErr:   false,
		},
		{
			name:      "non-existent event type",
			eventType: "property.deleted",
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := registry.GetEventType(tt.eventType)

			if tt.wantErr {
				if err == nil {
					t.Error("GetEventType() expected error, got nil")
				}
			} else {
				if err != nil {
					t.Errorf("GetEventType() unexpected error = %v", err)
				}
				if got == nil {
					t.Error("GetEventType() returned nil definition")
				}
				if got.EventType != tt.eventType {
					t.Errorf("GetEventType() = %v, want %v", got.EventType, tt.eventType)
				}
			}
		})
	}
}

func TestEventRegistry_ListEventTypes(t *testing.T) {
	testLogger := logger.NewTestDomainLogger()
	registry := NewEventRegistry(testLogger)

	// Register multiple event types
	events := []EventTypeDefinition{
		{EventType: "property.registered", Category: "property", Version: 1},
		{EventType: "property.updated", Category: "property", Version: 1},
		{EventType: "rental.lease.created", Category: "rental", Version: 1},
		{EventType: "payment.completed", Category: "financial", Version: 1},
	}

	for _, e := range events {
		_ = registry.RegisterEventType(&e)
	}

	// List all event types
	allTypes := registry.ListEventTypes()

	if len(allTypes) != len(events) {
		t.Errorf("ListEventTypes() returned %d types, want %d", len(allTypes), len(events))
	}

	// Verify all events are present
	eventMap := make(map[string]bool)
	for _, e := range allTypes {
		eventMap[e.EventType] = true
	}

	for _, expected := range events {
		if !eventMap[expected.EventType] {
			t.Errorf("Event type %s not found in list", expected.EventType)
		}
	}
}

func TestEventRegistry_ListEventTypesByCategory(t *testing.T) {
	testLogger := logger.NewTestDomainLogger()
	registry := NewEventRegistry(testLogger)

	// Register events in different categories
	events := []EventTypeDefinition{
		{EventType: "property.registered", Category: "property", Version: 1},
		{EventType: "property.updated", Category: "property", Version: 1},
		{EventType: "rental.lease.created", Category: "rental", Version: 1},
		{EventType: "payment.completed", Category: "financial", Version: 1},
	}

	for _, e := range events {
		_ = registry.RegisterEventType(&e)
	}

	tests := []struct {
		name          string
		category      string
		expectedCount int
	}{
		{
			name:          "property category",
			category:      "property",
			expectedCount: 2,
		},
		{
			name:          "rental category",
			category:      "rental",
			expectedCount: 1,
		},
		{
			name:          "financial category",
			category:      "financial",
			expectedCount: 1,
		},
		{
			name:          "non-existent category",
			category:      "nonexistent",
			expectedCount: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			types := registry.ListEventTypesByCategory(tt.category)

			if len(types) != tt.expectedCount {
				t.Errorf("ListEventTypesByCategory(%s) returned %d types, want %d",
					tt.category, len(types), tt.expectedCount)
			}

			// Verify all returned types belong to the category
			for _, eventType := range types {
				if eventType.Category != tt.category {
					t.Errorf("Event type %s has category %s, want %s",
						eventType.EventType, eventType.Category, tt.category)
				}
			}
		})
	}
}

func TestEventRegistry_ListEventTypesByVersion(t *testing.T) {
	testLogger := logger.NewTestDomainLogger()
	registry := NewEventRegistry(testLogger)

	// Register events with different versions
	events := []EventTypeDefinition{
		{EventType: "property.registered", Category: "property", Version: 1},
		{EventType: "property.updated", Category: "property", Version: 1},
		{EventType: "rental.lease.created", Category: "rental", Version: 2},
		{EventType: "payment.completed", Category: "financial", Version: 2},
	}

	for _, e := range events {
		_ = registry.RegisterEventType(&e)
	}

	tests := []struct {
		name          string
		version       int
		expectedCount int
	}{
		{
			name:          "version 1",
			version:       1,
			expectedCount: 2,
		},
		{
			name:          "version 2",
			version:       2,
			expectedCount: 2,
		},
		{
			name:          "non-existent version",
			version:       3,
			expectedCount: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			types := registry.ListEventTypesByVersion(tt.version)

			if len(types) != tt.expectedCount {
				t.Errorf("ListEventTypesByVersion(%d) returned %d types, want %d",
					tt.version, len(types), tt.expectedCount)
			}
		})
	}
}

func TestEventRegistry_GetCategories(t *testing.T) {
	testLogger := logger.NewTestDomainLogger()
	registry := NewEventRegistry(testLogger)

	// Register events in different categories
	events := []EventTypeDefinition{
		{EventType: "property.registered", Category: "property", Version: 1},
		{EventType: "rental.lease.created", Category: "rental", Version: 1},
		{EventType: "payment.completed", Category: "financial", Version: 1},
	}

	for _, e := range events {
		_ = registry.RegisterEventType(&e)
	}

	categories := registry.GetCategories()

	if len(categories) != 3 {
		t.Errorf("GetCategories() returned %d categories, want 3", len(categories))
	}

	// Verify all categories are present
	categoryMap := make(map[string]bool)
	for _, cat := range categories {
		categoryMap[cat] = true
	}

	expectedCategories := []string{"property", "rental", "financial"}
	for _, expected := range expectedCategories {
		if !categoryMap[expected] {
			t.Errorf("Category %s not found in list", expected)
		}
	}
}

func TestEventRegistry_GetStreamNameForCategory(t *testing.T) {
	testLogger := logger.NewTestDomainLogger()
	registry := NewEventRegistry(testLogger)

	// Register event to create category mapping
	def := &EventTypeDefinition{
		EventType: "property.registered",
		Category:  "property",
		Version:   1,
	}

	_ = registry.RegisterEventType(def)

	tests := []struct {
		name       string
		category   string
		wantStream string
		wantExists bool
	}{
		{
			name:       "existing category",
			category:   "property",
			wantStream: "property-events",
			wantExists: true,
		},
		{
			name:       "non-existent category",
			category:   "nonexistent",
			wantStream: "",
			wantExists: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stream, exists := registry.GetStreamNameForCategory(tt.category)

			if exists != tt.wantExists {
				t.Errorf("GetStreamNameForCategory(%s) exists = %v, want %v",
					tt.category, exists, tt.wantExists)
			}

			if exists && stream != tt.wantStream {
				t.Errorf("GetStreamNameForCategory(%s) stream = %v, want %v",
					tt.category, stream, tt.wantStream)
			}
		})
	}
}

func TestEventRegistry_IsEventTypeRegistered(t *testing.T) {
	testLogger := logger.NewTestDomainLogger()
	registry := NewEventRegistry(testLogger)

	// Register test event
	def := &EventTypeDefinition{
		EventType: "property.registered",
		Category:  "property",
		Version:   1,
	}

	_ = registry.RegisterEventType(def)

	tests := []struct {
		name       string
		eventType  string
		wantExists bool
	}{
		{
			name:       "registered event",
			eventType:  "property.registered",
			wantExists: true,
		},
		{
			name:       "unregistered event",
			eventType:  "property.deleted",
			wantExists: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			exists := registry.IsEventTypeRegistered(tt.eventType)

			if exists != tt.wantExists {
				t.Errorf("IsEventTypeRegistered(%s) = %v, want %v",
					tt.eventType, exists, tt.wantExists)
			}
		})
	}
}

func TestEventRegistry_GetStats(t *testing.T) {
	testLogger := logger.NewTestDomainLogger()
	registry := NewEventRegistry(testLogger)

	// Register multiple events
	events := []EventTypeDefinition{
		{EventType: "property.registered", Category: "property", Version: 1},
		{EventType: "property.updated", Category: "property", Version: 1},
		{EventType: "rental.lease.created", Category: "rental", Version: 2},
		{EventType: "payment.completed", Category: "financial", Version: 2},
	}

	for _, e := range events {
		_ = registry.RegisterEventType(&e)
	}

	stats := registry.GetStats()

	// Verify total counts
	if stats["total_event_types"].(int) != 4 {
		t.Errorf("total_event_types = %v, want 4", stats["total_event_types"])
	}

	if stats["total_categories"].(int) != 3 {
		t.Errorf("total_categories = %v, want 3", stats["total_categories"])
	}

	// Verify events by category
	eventsByCategory := stats["events_by_category"].(map[string]int)
	if eventsByCategory["property"] != 2 {
		t.Errorf("property category count = %v, want 2", eventsByCategory["property"])
	}

	// Verify events by version
	eventsByVersion := stats["events_by_version"].(map[int]int)
	if eventsByVersion[1] != 2 {
		t.Errorf("version 1 count = %v, want 2", eventsByVersion[1])
	}
	if eventsByVersion[2] != 2 {
		t.Errorf("version 2 count = %v, want 2", eventsByVersion[2])
	}
}

func TestEventRegistry_Clear(t *testing.T) {
	testLogger := logger.NewTestDomainLogger()
	registry := NewEventRegistry(testLogger)

	// Register test events
	def := &EventTypeDefinition{
		EventType: "property.registered",
		Category:  "property",
		Version:   1,
	}

	_ = registry.RegisterEventType(def)

	if registry.Count() == 0 {
		t.Error("Registry should have events before clear")
	}

	// Clear registry
	registry.Clear()

	if registry.Count() != 0 {
		t.Errorf("Registry should be empty after clear, got %d events", registry.Count())
	}

	// Verify categories are also cleared
	categories := registry.GetCategories()
	if len(categories) != 0 {
		t.Errorf("Categories should be empty after clear, got %d", len(categories))
	}
}

func TestEventRegistry_Count(t *testing.T) {
	testLogger := logger.NewTestDomainLogger()
	registry := NewEventRegistry(testLogger)

	if registry.Count() != 0 {
		t.Error("New registry should have count of 0")
	}

	// Register events with unique names
	for i := 0; i < 5; i++ {
		def := &EventTypeDefinition{
			EventType: fmt.Sprintf("test.event.%d", i),
			Category:  "test",
			Version:   1,
		}
		_ = registry.RegisterEventType(def)
	}

	if registry.Count() != 5 {
		t.Errorf("Count() = %d, want 5", registry.Count())
	}
}
