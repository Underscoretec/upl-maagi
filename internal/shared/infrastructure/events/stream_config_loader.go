package events

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/nats-io/nats.go/jetstream"
	"maagi/internal/shared/domain"
)

// StreamConfig represents a JetStream stream configuration
type StreamConfig struct {
	Name                   string   `json:"name"`
	Description            string   `json:"description"`
	RetentionPolicy        string   `json:"retention_policy"`
	MaxMessages            int64    `json:"max_messages"`
	MaxBytes               int64    `json:"max_bytes"`
	MaxAgeHours            int      `json:"max_age_hours"`
	Replicas               int      `json:"replicas"`
	Subjects               []string `json:"subjects"`
	DiscardPolicy          string   `json:"discard_policy,omitempty"`
	DuplicateWindowSeconds int      `json:"duplicate_window_seconds,omitempty"`
}

// EventTypeConfig represents event type metadata
type EventTypeConfig struct {
	Version          int                    `json:"version"`
	Category         string                 `json:"category"`
	Stream           string                 `json:"stream"`
	Description      string                 `json:"description"`
	PayloadSchema    map[string]interface{} `json:"payload_schema,omitempty"`
	Deprecated       bool                   `json:"deprecated,omitempty"`
	DeprecatedMsg    string                 `json:"deprecated_message,omitempty"`
	Examples         []interface{}          `json:"examples,omitempty"`
	Consumers        []string               `json:"consumers,omitempty"`
}

// EventStreamsConfig represents the complete configuration
type EventStreamsConfig struct {
	Version    string                     `json:"version"`
	Streams    []StreamConfig             `json:"streams"`
	EventTypes map[string]EventTypeConfig `json:"event_types"`
}

// StreamConfigLoader loads and validates stream configuration
type StreamConfigLoader struct {
	configPath string
	logger     domain.Logger
}

// NewStreamConfigLoader creates a new configuration loader
func NewStreamConfigLoader(configPath string, logger domain.Logger) *StreamConfigLoader {
	return &StreamConfigLoader{
		configPath: configPath,
		logger:     logger,
	}
}

// LoadConfiguration loads stream configuration from JSON file
func (l *StreamConfigLoader) LoadConfiguration() (*EventStreamsConfig, error) {
	// Read file
	data, err := os.ReadFile(l.configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file %s: %w", l.configPath, err)
	}

	// Parse JSON
	var config EventStreamsConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config JSON: %w", err)
	}

	// Validate configuration
	if err := l.validateConfiguration(&config); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	// Merge with defaults
	l.mergeWithDefaults(&config)

	l.logger.Info("Stream configuration loaded successfully",
		domain.Field{Key: "config_path", Value: l.configPath},
		domain.Field{Key: "version", Value: config.Version},
		domain.Field{Key: "streams_count", Value: len(config.Streams)},
		domain.Field{Key: "event_types_count", Value: len(config.EventTypes)})

	return &config, nil
}

// validateConfiguration validates the configuration
func (l *StreamConfigLoader) validateConfiguration(config *EventStreamsConfig) error {
	// Validate version
	if config.Version == "" {
		return fmt.Errorf("version is required")
	}

	// Validate streams
	if len(config.Streams) == 0 {
		return fmt.Errorf("at least one stream is required")
	}

	streamNames := make(map[string]bool)
	for i, stream := range config.Streams {
		// Check required fields
		if stream.Name == "" {
			return fmt.Errorf("stream[%d]: name is required", i)
		}
		if len(stream.Subjects) == 0 {
			return fmt.Errorf("stream[%d]: subjects are required", i)
		}

		// Check for duplicate stream names
		if streamNames[stream.Name] {
			return fmt.Errorf("duplicate stream name: %s", stream.Name)
		}
		streamNames[stream.Name] = true

		// Validate retention policy
		if stream.RetentionPolicy != "" {
			validPolicies := map[string]bool{"interest": true, "limits": true, "workqueue": true}
			if !validPolicies[stream.RetentionPolicy] {
				return fmt.Errorf("stream[%d] %s: invalid retention_policy '%s', must be one of: interest, limits, workqueue",
					i, stream.Name, stream.RetentionPolicy)
			}
		}

		// Validate discard policy
		if stream.DiscardPolicy != "" {
			validDiscards := map[string]bool{"old": true, "new": true}
			if !validDiscards[stream.DiscardPolicy] {
				return fmt.Errorf("stream[%d] %s: invalid discard_policy '%s', must be one of: old, new",
					i, stream.Name, stream.DiscardPolicy)
			}
		}

		// Validate numeric limits
		if stream.MaxMessages < 0 {
			return fmt.Errorf("stream[%d] %s: max_messages cannot be negative", i, stream.Name)
		}
		if stream.MaxBytes < 0 {
			return fmt.Errorf("stream[%d] %s: max_bytes cannot be negative", i, stream.Name)
		}
		if stream.MaxAgeHours < 0 {
			return fmt.Errorf("stream[%d] %s: max_age_hours cannot be negative", i, stream.Name)
		}
		if stream.Replicas < 0 {
			return fmt.Errorf("stream[%d] %s: replicas cannot be negative", i, stream.Name)
		}
		if stream.DuplicateWindowSeconds < 0 {
			return fmt.Errorf("stream[%d] %s: duplicate_window_seconds cannot be negative", i, stream.Name)
		}
	}

	// Validate event types reference valid streams
	for eventType, eventCfg := range config.EventTypes {
		if eventCfg.Stream == "" {
			return fmt.Errorf("event type %s: stream is required", eventType)
		}
		if !streamNames[eventCfg.Stream] {
			return fmt.Errorf("event type %s references unknown stream: %s", eventType, eventCfg.Stream)
		}
		if eventCfg.Category == "" {
			return fmt.Errorf("event type %s: category is required", eventType)
		}
		if eventCfg.Version <= 0 {
			return fmt.Errorf("event type %s: version must be positive", eventType)
		}
	}

	return nil
}

// mergeWithDefaults fills in default values for missing configuration.
// Supports NATS_STREAM_MAX_BYTES env var to override max_bytes for all streams
// (e.g., set to 104857600 for 100MB in dev via .env.local).
func (l *StreamConfigLoader) mergeWithDefaults(config *EventStreamsConfig) {
	// Check for env override on max_bytes (useful for dev environments with limited NATS storage)
	var envMaxBytes int64
	if v := os.Getenv("NATS_STREAM_MAX_BYTES"); v != "" {
		if parsed, err := strconv.ParseInt(v, 10, 64); err == nil && parsed > 0 {
			envMaxBytes = parsed
			l.logger.Info("NATS_STREAM_MAX_BYTES override applied to all streams",
				domain.Field{Key: "max_bytes", Value: envMaxBytes})
		}
	}

	for i := range config.Streams {
		stream := &config.Streams[i]

		// Default retention policy
		if stream.RetentionPolicy == "" {
			stream.RetentionPolicy = "interest"
		}

		// Default discard policy
		if stream.DiscardPolicy == "" {
			stream.DiscardPolicy = "old"
		}

		// Default limits
		if stream.MaxMessages == 0 {
			stream.MaxMessages = 1000000 // 1 million messages
		}
		if stream.MaxBytes == 0 {
			stream.MaxBytes = 512 * 1024 * 1024 // 512MB
		}
		if stream.MaxAgeHours == 0 {
			stream.MaxAgeHours = 24 // 24 hours
		}
		if stream.Replicas == 0 {
			stream.Replicas = 1 // Single replica
		}
		if stream.DuplicateWindowSeconds == 0 {
			stream.DuplicateWindowSeconds = 120 // 2 minutes
		}

		// Apply env override if set
		if envMaxBytes > 0 {
			stream.MaxBytes = envMaxBytes
		}
	}

	l.logger.Debug("Configuration defaults applied",
		domain.Field{Key: "streams_count", Value: len(config.Streams)})
}

// ToJetStreamConfig converts StreamConfig to JetStream StreamConfig
func (sc *StreamConfig) ToJetStreamConfig() jetstream.StreamConfig {
	return jetstream.StreamConfig{
		Name:        sc.Name,
		Description: sc.Description,
		Subjects:    sc.Subjects,
		Retention:   parseRetentionPolicy(sc.RetentionPolicy),
		Discard:     parseDiscardPolicy(sc.DiscardPolicy),
		MaxMsgs:     sc.MaxMessages,
		MaxBytes:    sc.MaxBytes,
		MaxAge:      time.Duration(sc.MaxAgeHours) * time.Hour,
		Duplicates:  time.Duration(sc.DuplicateWindowSeconds) * time.Second,
		Replicas:    sc.Replicas,
	}
}

// parseRetentionPolicy converts string to JetStream RetentionPolicy
func parseRetentionPolicy(policy string) jetstream.RetentionPolicy {
	switch policy {
	case "interest":
		return jetstream.InterestPolicy
	case "limits":
		return jetstream.LimitsPolicy
	case "workqueue":
		return jetstream.WorkQueuePolicy
	default:
		return jetstream.InterestPolicy
	}
}

// parseDiscardPolicy converts string to JetStream DiscardPolicy
func parseDiscardPolicy(policy string) jetstream.DiscardPolicy {
	switch policy {
	case "new":
		return jetstream.DiscardNew
	case "old":
		return jetstream.DiscardOld
	default:
		return jetstream.DiscardOld
	}
}

// GetStreamByName finds a stream configuration by name
func (c *EventStreamsConfig) GetStreamByName(name string) (*StreamConfig, bool) {
	for i := range c.Streams {
		if c.Streams[i].Name == name {
			return &c.Streams[i], true
		}
	}
	return nil, false
}

// GetEventTypesByStream returns all event types for a specific stream
func (c *EventStreamsConfig) GetEventTypesByStream(streamName string) []string {
	var eventTypes []string
	for eventType, config := range c.EventTypes {
		if config.Stream == streamName {
			eventTypes = append(eventTypes, eventType)
		}
	}
	return eventTypes
}

// GetEventTypesByCategory returns all event types for a specific category
func (c *EventStreamsConfig) GetEventTypesByCategory(category string) []string {
	var eventTypes []string
	for eventType, config := range c.EventTypes {
		if config.Category == category {
			eventTypes = append(eventTypes, eventType)
		}
	}
	return eventTypes
}

// GetCategories returns all unique categories from event types
func (c *EventStreamsConfig) GetCategories() []string {
	categories := make(map[string]bool)
	for _, config := range c.EventTypes {
		categories[config.Category] = true
	}

	result := make([]string, 0, len(categories))
	for category := range categories {
		result = append(result, category)
	}
	return result
}

// GetStats returns configuration statistics
func (c *EventStreamsConfig) GetStats() map[string]interface{} {
	// Count events by stream
	eventsByStream := make(map[string]int)
	eventsByCategory := make(map[string]int)
	deprecatedCount := 0

	for _, config := range c.EventTypes {
		eventsByStream[config.Stream]++
		eventsByCategory[config.Category]++
		if config.Deprecated {
			deprecatedCount++
		}
	}

	return map[string]interface{}{
		"version":            c.Version,
		"total_streams":      len(c.Streams),
		"total_event_types":  len(c.EventTypes),
		"total_categories":   len(c.GetCategories()),
		"deprecated_events":  deprecatedCount,
		"events_by_stream":   eventsByStream,
		"events_by_category": eventsByCategory,
		"categories":         c.GetCategories(),
	}
}
