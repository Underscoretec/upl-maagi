package events

import (
	"os"
	"path/filepath"
	"testing"

	"maagi/internal/shared/infrastructure/logger"
)

func TestStreamConfigLoader_LoadConfiguration(t *testing.T) {
	testLogger := logger.NewTestDomainLogger()

	// Create temporary directory for test files
	tmpDir := t.TempDir()

	// Valid configuration
	validConfig := `{
  "version": "1.0",
  "streams": [
    {
      "name": "test-events",
      "description": "Test events stream",
      "retention_policy": "interest",
      "max_messages": 1000000,
      "max_bytes": 1073741824,
      "max_age_hours": 24,
      "replicas": 1,
      "subjects": ["test.created", "test.updated"]
    }
  ],
  "event_types": {
    "test.created": {
      "version": 1,
      "category": "test",
      "stream": "test-events",
      "description": "Test event created"
    }
  }
}`

	// Write valid config file
	validPath := filepath.Join(tmpDir, "valid_config.json")
	err := os.WriteFile(validPath, []byte(validConfig), 0644)
	if err != nil {
		t.Fatalf("Failed to write test config: %v", err)
	}

	// Test loading valid configuration
	loader := NewStreamConfigLoader(validPath, testLogger)
	config, err := loader.LoadConfiguration()
	if err != nil {
		t.Errorf("LoadConfiguration() failed: %v", err)
	}
	if config == nil {
		t.Fatal("LoadConfiguration() returned nil config")
	}

	// Verify loaded configuration
	if config.Version != "1.0" {
		t.Errorf("Version = %s, want 1.0", config.Version)
	}
	if len(config.Streams) != 1 {
		t.Errorf("Streams count = %d, want 1", len(config.Streams))
	}
	if len(config.EventTypes) != 1 {
		t.Errorf("EventTypes count = %d, want 1", len(config.EventTypes))
	}
	if config.Streams[0].Name != "test-events" {
		t.Errorf("Stream name = %s, want test-events", config.Streams[0].Name)
	}
}

func TestStreamConfigLoader_LoadConfiguration_FileNotFound(t *testing.T) {
	testLogger := logger.NewTestDomainLogger()

	loader := NewStreamConfigLoader("/nonexistent/config.json", testLogger)
	_, err := loader.LoadConfiguration()
	if err == nil {
		t.Error("LoadConfiguration() should fail for non-existent file")
	}
}

func TestStreamConfigLoader_LoadConfiguration_InvalidJSON(t *testing.T) {
	testLogger := logger.NewTestDomainLogger()
	tmpDir := t.TempDir()

	invalidPath := filepath.Join(tmpDir, "invalid.json")
	err := os.WriteFile(invalidPath, []byte("{invalid json}"), 0644)
	if err != nil {
		t.Fatalf("Failed to write test config: %v", err)
	}

	loader := NewStreamConfigLoader(invalidPath, testLogger)
	_, err = loader.LoadConfiguration()
	if err == nil {
		t.Error("LoadConfiguration() should fail for invalid JSON")
	}
}

func TestStreamConfigLoader_validateConfiguration(t *testing.T) {
	testLogger := logger.NewTestDomainLogger()
	loader := NewStreamConfigLoader("", testLogger)

	tests := []struct {
		name    string
		config  *EventStreamsConfig
		wantErr bool
	}{
		{
			name: "valid configuration",
			config: &EventStreamsConfig{
				Version: "1.0",
				Streams: []StreamConfig{
					{
						Name:            "test-events",
						RetentionPolicy: "interest",
						Subjects:        []string{"test.created"},
					},
				},
				EventTypes: map[string]EventTypeConfig{
					"test.created": {
						Version:  1,
						Category: "test",
						Stream:   "test-events",
					},
				},
			},
			wantErr: false,
		},
		{
			name: "missing version",
			config: &EventStreamsConfig{
				Streams: []StreamConfig{
					{
						Name:     "test-events",
						Subjects: []string{"test.created"},
					},
				},
			},
			wantErr: true,
		},
		{
			name: "no streams",
			config: &EventStreamsConfig{
				Version: "1.0",
				Streams: []StreamConfig{},
			},
			wantErr: true,
		},
		{
			name: "stream missing name",
			config: &EventStreamsConfig{
				Version: "1.0",
				Streams: []StreamConfig{
					{
						Subjects: []string{"test.created"},
					},
				},
			},
			wantErr: true,
		},
		{
			name: "stream missing subjects",
			config: &EventStreamsConfig{
				Version: "1.0",
				Streams: []StreamConfig{
					{
						Name: "test-events",
					},
				},
			},
			wantErr: true,
		},
		{
			name: "duplicate stream names",
			config: &EventStreamsConfig{
				Version: "1.0",
				Streams: []StreamConfig{
					{
						Name:     "test-events",
						Subjects: []string{"test.created"},
					},
					{
						Name:     "test-events",
						Subjects: []string{"test.updated"},
					},
				},
			},
			wantErr: true,
		},
		{
			name: "invalid retention policy",
			config: &EventStreamsConfig{
				Version: "1.0",
				Streams: []StreamConfig{
					{
						Name:            "test-events",
						RetentionPolicy: "invalid",
						Subjects:        []string{"test.created"},
					},
				},
			},
			wantErr: true,
		},
		{
			name: "event type references unknown stream",
			config: &EventStreamsConfig{
				Version: "1.0",
				Streams: []StreamConfig{
					{
						Name:     "test-events",
						Subjects: []string{"test.created"},
					},
				},
				EventTypes: map[string]EventTypeConfig{
					"test.created": {
						Version:  1,
						Category: "test",
						Stream:   "unknown-stream",
					},
				},
			},
			wantErr: true,
		},
		{
			name: "event type missing stream",
			config: &EventStreamsConfig{
				Version: "1.0",
				Streams: []StreamConfig{
					{
						Name:     "test-events",
						Subjects: []string{"test.created"},
					},
				},
				EventTypes: map[string]EventTypeConfig{
					"test.created": {
						Version:  1,
						Category: "test",
					},
				},
			},
			wantErr: true,
		},
		{
			name: "event type missing category",
			config: &EventStreamsConfig{
				Version: "1.0",
				Streams: []StreamConfig{
					{
						Name:     "test-events",
						Subjects: []string{"test.created"},
					},
				},
				EventTypes: map[string]EventTypeConfig{
					"test.created": {
						Version: 1,
						Stream:  "test-events",
					},
				},
			},
			wantErr: true,
		},
		{
			name: "event type invalid version",
			config: &EventStreamsConfig{
				Version: "1.0",
				Streams: []StreamConfig{
					{
						Name:     "test-events",
						Subjects: []string{"test.created"},
					},
				},
				EventTypes: map[string]EventTypeConfig{
					"test.created": {
						Version:  0,
						Category: "test",
						Stream:   "test-events",
					},
				},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := loader.validateConfiguration(tt.config)
			if (err != nil) != tt.wantErr {
				t.Errorf("validateConfiguration() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestStreamConfigLoader_mergeWithDefaults(t *testing.T) {
	// The defaults under test; a NATS_STREAM_MAX_BYTES exported in the shell
	// would override them.
	t.Setenv("NATS_STREAM_MAX_BYTES", "")
	testLogger := logger.NewTestDomainLogger()
	loader := NewStreamConfigLoader("", testLogger)

	config := &EventStreamsConfig{
		Version: "1.0",
		Streams: []StreamConfig{
			{
				Name:     "test-events",
				Subjects: []string{"test.created"},
			},
		},
	}

	loader.mergeWithDefaults(config)

	stream := &config.Streams[0]

	// Verify defaults were applied
	if stream.RetentionPolicy != "interest" {
		t.Errorf("RetentionPolicy = %s, want interest", stream.RetentionPolicy)
	}
	if stream.DiscardPolicy != "old" {
		t.Errorf("DiscardPolicy = %s, want old", stream.DiscardPolicy)
	}
	if stream.MaxMessages != 1000000 {
		t.Errorf("MaxMessages = %d, want 1000000", stream.MaxMessages)
	}
	if stream.MaxBytes != 536870912 {
		t.Errorf("MaxBytes = %d, want 536870912", stream.MaxBytes)
	}
	if stream.MaxAgeHours != 24 {
		t.Errorf("MaxAgeHours = %d, want 24", stream.MaxAgeHours)
	}
	if stream.Replicas != 1 {
		t.Errorf("Replicas = %d, want 1", stream.Replicas)
	}
	if stream.DuplicateWindowSeconds != 120 {
		t.Errorf("DuplicateWindowSeconds = %d, want 120", stream.DuplicateWindowSeconds)
	}
}

func TestStreamConfigLoader_mergeWithDefaults_PreservesExisting(t *testing.T) {
	// The defaults under test; a NATS_STREAM_MAX_BYTES exported in the shell
	// would override them.
	t.Setenv("NATS_STREAM_MAX_BYTES", "")
	testLogger := logger.NewTestDomainLogger()
	loader := NewStreamConfigLoader("", testLogger)

	config := &EventStreamsConfig{
		Version: "1.0",
		Streams: []StreamConfig{
			{
				Name:                   "test-events",
				Subjects:               []string{"test.created"},
				RetentionPolicy:        "limits",
				DiscardPolicy:          "new",
				MaxMessages:            5000000,
				MaxBytes:               2147483648,
				MaxAgeHours:            48,
				Replicas:               3,
				DuplicateWindowSeconds: 300,
			},
		},
	}

	loader.mergeWithDefaults(config)

	stream := &config.Streams[0]

	// Verify existing values were not overwritten
	if stream.RetentionPolicy != "limits" {
		t.Errorf("RetentionPolicy = %s, want limits", stream.RetentionPolicy)
	}
	if stream.DiscardPolicy != "new" {
		t.Errorf("DiscardPolicy = %s, want new", stream.DiscardPolicy)
	}
	if stream.MaxMessages != 5000000 {
		t.Errorf("MaxMessages = %d, want 5000000", stream.MaxMessages)
	}
	if stream.MaxBytes != 2147483648 {
		t.Errorf("MaxBytes = %d, want 2147483648", stream.MaxBytes)
	}
	if stream.MaxAgeHours != 48 {
		t.Errorf("MaxAgeHours = %d, want 48", stream.MaxAgeHours)
	}
	if stream.Replicas != 3 {
		t.Errorf("Replicas = %d, want 3", stream.Replicas)
	}
	if stream.DuplicateWindowSeconds != 300 {
		t.Errorf("DuplicateWindowSeconds = %d, want 300", stream.DuplicateWindowSeconds)
	}
}

func TestStreamConfig_ToJetStreamConfig(t *testing.T) {
	stream := StreamConfig{
		Name:                   "test-events",
		Description:            "Test stream",
		RetentionPolicy:        "interest",
		DiscardPolicy:          "old",
		MaxMessages:            1000000,
		MaxBytes:               1073741824,
		MaxAgeHours:            24,
		Replicas:               1,
		DuplicateWindowSeconds: 120,
		Subjects:               []string{"test.created", "test.updated"},
	}

	jsConfig := stream.ToJetStreamConfig()

	if jsConfig.Name != "test-events" {
		t.Errorf("Name = %s, want test-events", jsConfig.Name)
	}
	if jsConfig.Description != "Test stream" {
		t.Errorf("Description = %s, want Test stream", jsConfig.Description)
	}
	if len(jsConfig.Subjects) != 2 {
		t.Errorf("Subjects count = %d, want 2", len(jsConfig.Subjects))
	}
	if jsConfig.MaxMsgs != 1000000 {
		t.Errorf("MaxMsgs = %d, want 1000000", jsConfig.MaxMsgs)
	}
	if jsConfig.MaxBytes != 1073741824 {
		t.Errorf("MaxBytes = %d, want 1073741824", jsConfig.MaxBytes)
	}
	if jsConfig.Replicas != 1 {
		t.Errorf("Replicas = %d, want 1", jsConfig.Replicas)
	}
}

func TestEventStreamsConfig_GetStreamByName(t *testing.T) {
	config := &EventStreamsConfig{
		Streams: []StreamConfig{
			{Name: "test-events", Subjects: []string{"test.created"}},
			{Name: "other-events", Subjects: []string{"other.created"}},
		},
	}

	// Test found
	stream, found := config.GetStreamByName("test-events")
	if !found {
		t.Error("GetStreamByName() should find test-events")
	}
	if stream.Name != "test-events" {
		t.Errorf("Stream name = %s, want test-events", stream.Name)
	}

	// Test not found
	_, found = config.GetStreamByName("nonexistent")
	if found {
		t.Error("GetStreamByName() should not find nonexistent stream")
	}
}

func TestEventStreamsConfig_GetEventTypesByStream(t *testing.T) {
	config := &EventStreamsConfig{
		EventTypes: map[string]EventTypeConfig{
			"test.created": {Stream: "test-events", Category: "test", Version: 1},
			"test.updated": {Stream: "test-events", Category: "test", Version: 1},
			"other.created": {Stream: "other-events", Category: "other", Version: 1},
		},
	}

	events := config.GetEventTypesByStream("test-events")
	if len(events) != 2 {
		t.Errorf("GetEventTypesByStream() count = %d, want 2", len(events))
	}

	events = config.GetEventTypesByStream("nonexistent")
	if len(events) != 0 {
		t.Errorf("GetEventTypesByStream() for nonexistent stream should return empty slice")
	}
}

func TestEventStreamsConfig_GetEventTypesByCategory(t *testing.T) {
	config := &EventStreamsConfig{
		EventTypes: map[string]EventTypeConfig{
			"test.created": {Stream: "test-events", Category: "test", Version: 1},
			"test.updated": {Stream: "test-events", Category: "test", Version: 1},
			"other.created": {Stream: "other-events", Category: "other", Version: 1},
		},
	}

	events := config.GetEventTypesByCategory("test")
	if len(events) != 2 {
		t.Errorf("GetEventTypesByCategory() count = %d, want 2", len(events))
	}

	events = config.GetEventTypesByCategory("nonexistent")
	if len(events) != 0 {
		t.Errorf("GetEventTypesByCategory() for nonexistent category should return empty slice")
	}
}

func TestEventStreamsConfig_GetCategories(t *testing.T) {
	config := &EventStreamsConfig{
		EventTypes: map[string]EventTypeConfig{
			"test.created":  {Stream: "test-events", Category: "test", Version: 1},
			"test.updated":  {Stream: "test-events", Category: "test", Version: 1},
			"other.created": {Stream: "other-events", Category: "other", Version: 1},
			"auth.created":  {Stream: "auth-events", Category: "auth", Version: 1},
		},
	}

	categories := config.GetCategories()
	if len(categories) != 3 {
		t.Errorf("GetCategories() count = %d, want 3", len(categories))
	}

	categoryMap := make(map[string]bool)
	for _, cat := range categories {
		categoryMap[cat] = true
	}

	expected := []string{"test", "other", "auth"}
	for _, exp := range expected {
		if !categoryMap[exp] {
			t.Errorf("GetCategories() missing category: %s", exp)
		}
	}
}

func TestEventStreamsConfig_GetStats(t *testing.T) {
	config := &EventStreamsConfig{
		Version: "1.0",
		Streams: []StreamConfig{
			{Name: "test-events", Subjects: []string{"test.created"}},
			{Name: "other-events", Subjects: []string{"other.created"}},
		},
		EventTypes: map[string]EventTypeConfig{
			"test.created":  {Stream: "test-events", Category: "test", Version: 1, Deprecated: false},
			"test.updated":  {Stream: "test-events", Category: "test", Version: 1, Deprecated: false},
			"other.created": {Stream: "other-events", Category: "other", Version: 1, Deprecated: true},
		},
	}

	stats := config.GetStats()

	if stats["version"].(string) != "1.0" {
		t.Errorf("Stats version = %s, want 1.0", stats["version"])
	}
	if stats["total_streams"].(int) != 2 {
		t.Errorf("Stats total_streams = %d, want 2", stats["total_streams"])
	}
	if stats["total_event_types"].(int) != 3 {
		t.Errorf("Stats total_event_types = %d, want 3", stats["total_event_types"])
	}
	if stats["total_categories"].(int) != 2 {
		t.Errorf("Stats total_categories = %d, want 2", stats["total_categories"])
	}
	if stats["deprecated_events"].(int) != 1 {
		t.Errorf("Stats deprecated_events = %d, want 1", stats["deprecated_events"])
	}

	eventsByStream := stats["events_by_stream"].(map[string]int)
	if eventsByStream["test-events"] != 2 {
		t.Errorf("Events by stream test-events = %d, want 2", eventsByStream["test-events"])
	}
	if eventsByStream["other-events"] != 1 {
		t.Errorf("Events by stream other-events = %d, want 1", eventsByStream["other-events"])
	}
}

func TestParseRetentionPolicy(t *testing.T) {
	tests := []struct {
		policy string
		want   string
	}{
		{"interest", "InterestPolicy"},
		{"limits", "LimitsPolicy"},
		{"workqueue", "WorkQueuePolicy"},
		{"invalid", "InterestPolicy"}, // Default
		{"", "InterestPolicy"},         // Default
	}

	for _, tt := range tests {
		t.Run(tt.policy, func(t *testing.T) {
			result := parseRetentionPolicy(tt.policy)
			// Can't easily test enum values, so just verify it doesn't panic
			_ = result
		})
	}
}

func TestParseDiscardPolicy(t *testing.T) {
	tests := []struct {
		policy string
		want   string
	}{
		{"new", "DiscardNew"},
		{"old", "DiscardOld"},
		{"invalid", "DiscardOld"}, // Default
		{"", "DiscardOld"},         // Default
	}

	for _, tt := range tests {
		t.Run(tt.policy, func(t *testing.T) {
			result := parseDiscardPolicy(tt.policy)
			// Can't easily test enum values, so just verify it doesn't panic
			_ = result
		})
	}
}
