package events

import (
	"fmt"
	"sync"
	"time"

	"maagi/internal/shared/domain"
)

// EventTypeDefinition defines metadata for an event type
type EventTypeDefinition struct {
	EventType     string                 `json:"event_type"`     // e.g., "property.registered"
	Category      string                 `json:"category"`       // e.g., "property"
	Version       int                    `json:"version"`        // Schema version
	Description   string                 `json:"description"`    // Human-readable description
	StreamName    string                 `json:"stream_name"`    // JetStream stream name
	PayloadSchema map[string]interface{} `json:"payload_schema,omitempty"` // JSON schema
	Retention     RetentionConfig        `json:"retention"`      // Stream retention settings
	CreatedAt     time.Time              `json:"created_at"`
	UpdatedAt     time.Time              `json:"updated_at"`
}

// RetentionConfig defines retention policy for events
type RetentionConfig struct {
	MaxAge      time.Duration `json:"max_age"`       // e.g., 24 hours
	MaxMessages int64         `json:"max_messages"`  // e.g., 1,000,000
	MaxBytes    int64         `json:"max_bytes"`     // e.g., 1GB
}

// EventRegistry manages dynamic event type registration
// This registry provides a centralized place to define and discover event types
// in the MAAGI system, enabling runtime introspection and validation.
type EventRegistry struct {
	mu                sync.RWMutex
	eventTypes        map[string]*EventTypeDefinition  // eventType -> definition
	streamsByCategory map[string]string                // category -> stream name
	logger            domain.Logger
}

// NewEventRegistry creates a new event registry instance
func NewEventRegistry(logger domain.Logger) *EventRegistry {
	return &EventRegistry{
		eventTypes:        make(map[string]*EventTypeDefinition),
		streamsByCategory: make(map[string]string),
		logger:            logger,
	}
}

// RegisterEventType registers a new event type in the registry
// If an event type with the same name already exists and has a higher or equal version,
// an error is returned. Version upgrades are allowed and logged.
func (r *EventRegistry) RegisterEventType(def *EventTypeDefinition) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	// Validate required fields
	if def.EventType == "" {
		return fmt.Errorf("event_type is required")
	}
	if def.Category == "" {
		return fmt.Errorf("category is required for event type: %s", def.EventType)
	}
	if def.Version <= 0 {
		return fmt.Errorf("version must be positive for event type: %s", def.EventType)
	}

	// Check for duplicates and handle version upgrades
	if existing, exists := r.eventTypes[def.EventType]; exists {
		if existing.Version >= def.Version {
			return fmt.Errorf("event type %s already registered with version %d (attempted to register version %d)",
				def.EventType, existing.Version, def.Version)
		}
		r.logger.Info("Upgrading event type version",
			domain.Field{Key: "event_type", Value: def.EventType},
			domain.Field{Key: "old_version", Value: existing.Version},
			domain.Field{Key: "new_version", Value: def.Version})
	}

	// Auto-assign stream based on category if not specified
	if def.StreamName == "" {
		def.StreamName = r.getOrCreateStreamName(def.Category)
	} else {
		// Even if stream name is explicitly set, register the category mapping
		r.streamsByCategory[def.Category] = def.StreamName
	}

	// Set timestamps
	now := time.Now()
	if def.CreatedAt.IsZero() {
		def.CreatedAt = now
	}
	def.UpdatedAt = now

	// Apply default retention if not specified
	if def.Retention.MaxAge == 0 {
		def.Retention.MaxAge = 24 * time.Hour
	}
	if def.Retention.MaxMessages == 0 {
		def.Retention.MaxMessages = 1000000
	}
	if def.Retention.MaxBytes == 0 {
		def.Retention.MaxBytes = 1024 * 1024 * 1024 // 1GB
	}

	// Register event type
	r.eventTypes[def.EventType] = def

	r.logger.Info("Event type registered",
		domain.Field{Key: "event_type", Value: def.EventType},
		domain.Field{Key: "category", Value: def.Category},
		domain.Field{Key: "stream", Value: def.StreamName},
		domain.Field{Key: "version", Value: def.Version})

	return nil
}

// GetEventType retrieves event type definition by name
// Returns an error if the event type is not registered
func (r *EventRegistry) GetEventType(eventType string) (*EventTypeDefinition, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	def, exists := r.eventTypes[eventType]
	if !exists {
		return nil, fmt.Errorf("event type %s not registered", eventType)
	}

	return def, nil
}

// ListEventTypes returns all registered event types
// The returned slice is a snapshot and can be safely modified by the caller
func (r *EventRegistry) ListEventTypes() []*EventTypeDefinition {
	r.mu.RLock()
	defer r.mu.RUnlock()

	types := make([]*EventTypeDefinition, 0, len(r.eventTypes))
	for _, def := range r.eventTypes {
		types = append(types, def)
	}

	return types
}

// ListEventTypesByCategory returns event types for a specific category
func (r *EventRegistry) ListEventTypesByCategory(category string) []*EventTypeDefinition {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var types []*EventTypeDefinition
	for _, def := range r.eventTypes {
		if def.Category == category {
			types = append(types, def)
		}
	}

	return types
}

// ListEventTypesByVersion returns event types matching a specific version
func (r *EventRegistry) ListEventTypesByVersion(version int) []*EventTypeDefinition {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var types []*EventTypeDefinition
	for _, def := range r.eventTypes {
		if def.Version == version {
			types = append(types, def)
		}
	}

	return types
}

// GetCategories returns all registered categories
func (r *EventRegistry) GetCategories() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	categories := make([]string, 0, len(r.streamsByCategory))
	for category := range r.streamsByCategory {
		categories = append(categories, category)
	}

	return categories
}

// GetStreamNameForCategory returns the stream name for a given category
func (r *EventRegistry) GetStreamNameForCategory(category string) (string, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	stream, exists := r.streamsByCategory[category]
	return stream, exists
}

// IsEventTypeRegistered checks if an event type is registered
func (r *EventRegistry) IsEventTypeRegistered(eventType string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()

	_, exists := r.eventTypes[eventType]
	return exists
}

// GetStats returns registry statistics for monitoring and debugging
func (r *EventRegistry) GetStats() map[string]interface{} {
	r.mu.RLock()
	defer r.mu.RUnlock()

	// Count events by category
	eventsByCategory := make(map[string]int)
	eventsByVersion := make(map[int]int)
	for _, def := range r.eventTypes {
		eventsByCategory[def.Category]++
		eventsByVersion[def.Version]++
	}

	return map[string]interface{}{
		"total_event_types":  len(r.eventTypes),
		"total_categories":   len(r.streamsByCategory),
		"categories":         r.GetCategories(),
		"events_by_category": eventsByCategory,
		"events_by_version":  eventsByVersion,
	}
}

// getOrCreateStreamName gets or creates stream name for category
// This is called with lock already held
func (r *EventRegistry) getOrCreateStreamName(category string) string {
	if stream, exists := r.streamsByCategory[category]; exists {
		return stream
	}

	streamName := category + "-events"
	r.streamsByCategory[category] = streamName

	r.logger.Debug("Created stream mapping for category",
		domain.Field{Key: "category", Value: category},
		domain.Field{Key: "stream", Value: streamName})

	return streamName
}

// Clear removes all registered event types (useful for testing)
func (r *EventRegistry) Clear() {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.eventTypes = make(map[string]*EventTypeDefinition)
	r.streamsByCategory = make(map[string]string)

	r.logger.Debug("Event registry cleared")
}

// Count returns the total number of registered event types
func (r *EventRegistry) Count() int {
	r.mu.RLock()
	defer r.mu.RUnlock()

	return len(r.eventTypes)
}
