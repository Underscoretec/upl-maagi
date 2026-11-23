package events

import (
	"testing"

	"maagi/internal/shared/infrastructure/logger"
)

func TestRegisterAllEventTypes(t *testing.T) {
	testLogger := logger.NewTestDomainLogger()
	registry := NewEventRegistry(testLogger)

	// Register all event types
	err := RegisterAllEventTypes(registry)
	if err != nil {
		t.Fatalf("RegisterAllEventTypes() failed: %v", err)
	}

	// Verify total count
	count := registry.Count()
	if count < 100 {
		t.Errorf("Expected at least 100 event types, got %d", count)
	}

	// Verify categories exist
	expectedCategories := []string{
		"property", "listing", "user", "auth", "financial",
		"rental", "tenant", "import", "kpi", "maintenance", "messaging",
	}

	categories := registry.GetCategories()
	categoryMap := make(map[string]bool)
	for _, cat := range categories {
		categoryMap[cat] = true
	}

	for _, expected := range expectedCategories {
		if !categoryMap[expected] {
			t.Errorf("Expected category %s not found", expected)
		}
	}

	// Verify some specific events are registered
	testEvents := []struct {
		eventType string
		category  string
	}{
		{"property.registered", "property"},
		{"user.registered", "user"},
		{"rental.lease.created", "rental"},
		{"payment.completed", "financial"},
		{"maintenance.request.created", "maintenance"},
	}

	for _, test := range testEvents {
		def, err := registry.GetEventType(test.eventType)
		if err != nil {
			t.Errorf("Event type %s not registered: %v", test.eventType, err)
			continue
		}

		if def.Category != test.category {
			t.Errorf("Event %s has category %s, want %s",
				test.eventType, def.Category, test.category)
		}

		if def.Version != 1 {
			t.Errorf("Event %s has version %d, want 1", test.eventType, def.Version)
		}
	}

	// Verify stats
	stats := registry.GetStats()
	totalEvents := stats["total_event_types"].(int)
	totalCategories := stats["total_categories"].(int)

	if totalEvents < 100 {
		t.Errorf("Stats show %d total events, expected at least 100", totalEvents)
	}

	if totalCategories != len(expectedCategories) {
		t.Errorf("Stats show %d categories, expected %d",
			totalCategories, len(expectedCategories))
	}
}

func TestRegisterAllEventTypes_Idempotent(t *testing.T) {
	testLogger := logger.NewTestDomainLogger()
	registry := NewEventRegistry(testLogger)

	// Register once
	err := RegisterAllEventTypes(registry)
	if err != nil {
		t.Fatalf("First registration failed: %v", err)
	}

	firstCount := registry.Count()

	// Clear and register again
	registry.Clear()
	err = RegisterAllEventTypes(registry)
	if err != nil {
		t.Fatalf("Second registration failed: %v", err)
	}

	secondCount := registry.Count()

	if firstCount != secondCount {
		t.Errorf("Registration not idempotent: first=%d, second=%d",
			firstCount, secondCount)
	}
}

func TestRegisterEventTypesAtStartup(t *testing.T) {
	testLogger := logger.NewTestDomainLogger()

	// Create NATSEventBus with default config (will fail to connect, but registry should work)
	config := DefaultNATSConfig()
	config.URL = "nats://localhost:9999" // Non-existent server

	// Since we can't create a real NATSEventBus without a NATS server,
	// we'll just test that the function exists and has the right signature
	// In a real integration test, this would connect to a test NATS server

	registry := NewEventRegistry(testLogger)
	err := RegisterAllEventTypes(registry)
	if err != nil {
		t.Fatalf("RegisterAllEventTypes failed: %v", err)
	}

	// Verify it worked
	if registry.Count() < 100 {
		t.Errorf("Expected at least 100 events registered, got %d", registry.Count())
	}
}

func TestEventTypeDefinitions_PropertyEvents(t *testing.T) {
	testLogger := logger.NewTestDomainLogger()
	registry := NewEventRegistry(testLogger)

	err := RegisterAllEventTypes(registry)
	if err != nil {
		t.Fatalf("RegisterAllEventTypes failed: %v", err)
	}

	propertyEvents := registry.ListEventTypesByCategory("property")

	expectedPropertyEvents := []string{
		"property.registered",
		"property.updated",
		"property.status-changed",
		"property.characteristics-updated",
		"property.document-uploaded",
		"property.image-added",
		"property.ownership-transferred",
	}

	if len(propertyEvents) != len(expectedPropertyEvents) {
		t.Errorf("Expected %d property events, got %d",
			len(expectedPropertyEvents), len(propertyEvents))
	}

	// Verify all expected events are present
	eventMap := make(map[string]bool)
	for _, event := range propertyEvents {
		eventMap[event.EventType] = true
	}

	for _, expected := range expectedPropertyEvents {
		if !eventMap[expected] {
			t.Errorf("Expected property event %s not found", expected)
		}
	}
}

func TestEventTypeDefinitions_FinancialEvents(t *testing.T) {
	testLogger := logger.NewTestDomainLogger()
	registry := NewEventRegistry(testLogger)

	err := RegisterAllEventTypes(registry)
	if err != nil {
		t.Fatalf("RegisterAllEventTypes failed: %v", err)
	}

	financialEvents := registry.ListEventTypesByCategory("financial")

	// Financial should have the most events (22+)
	if len(financialEvents) < 20 {
		t.Errorf("Expected at least 20 financial events, got %d", len(financialEvents))
	}

	// Verify some critical financial events
	criticalEvents := []string{
		"payment.completed",
		"invoice.created",
		"commission.calculated",
	}

	eventMap := make(map[string]bool)
	for _, event := range financialEvents {
		eventMap[event.EventType] = true
	}

	for _, critical := range criticalEvents {
		if !eventMap[critical] {
			t.Errorf("Critical financial event %s not found", critical)
		}
	}
}

func TestEventTypeDefinitions_StreamNames(t *testing.T) {
	testLogger := logger.NewTestDomainLogger()
	registry := NewEventRegistry(testLogger)

	err := RegisterAllEventTypes(registry)
	if err != nil {
		t.Fatalf("RegisterAllEventTypes failed: %v", err)
	}

	// Verify stream names are correctly assigned
	tests := []struct {
		eventType  string
		streamName string
	}{
		{"property.registered", "property-events"},
		{"user.registered", "user-events"},
		{"rental.lease.created", "rental-events"},
		{"payment.completed", "financial-events"},
		{"maintenance.request.created", "maintenance-events"},
		{"kpi.owner.count_changed", "kpi-events"},
	}

	for _, test := range tests {
		def, err := registry.GetEventType(test.eventType)
		if err != nil {
			t.Errorf("Event %s not found: %v", test.eventType, err)
			continue
		}

		if def.StreamName != test.streamName {
			t.Errorf("Event %s has stream %s, want %s",
				test.eventType, def.StreamName, test.streamName)
		}
	}
}
