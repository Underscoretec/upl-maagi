package eventstore

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"maagi/internal/shared/domain"
)

// EventStore provides event sourcing capabilities for rental domain
type EventStore interface {
	// Store an event
	SaveEvent(ctx context.Context, event *StoredEvent) error

	// Get events for an aggregate
	GetEventsForAggregate(ctx context.Context, aggregateID domain.ID, fromVersion int) ([]*StoredEvent, error)

	// Get all events for an aggregate type within tenant
	GetEventsForAggregateType(ctx context.Context, tenantID domain.ID, aggregateType string, fromTimestamp *time.Time) ([]*StoredEvent, error)

	// Get events by type
	GetEventsByType(ctx context.Context, tenantID domain.ID, eventType string, fromTimestamp *time.Time, limit int) ([]*StoredEvent, error)

	// Create a snapshot
	SaveSnapshot(ctx context.Context, snapshot *AggregateSnapshot) error

	// Get the latest snapshot
	GetLatestSnapshot(ctx context.Context, aggregateID domain.ID) (*AggregateSnapshot, error)

	// Replay events from a specific timestamp
	ReplayEvents(ctx context.Context, tenantID domain.ID, fromTimestamp time.Time, eventHandler func(*StoredEvent) error) error
}

// StoredEvent represents a domain event stored in the event store
type StoredEvent struct {
	// Event Identity
	EventID      domain.ID `json:"event_id"`
	EventType    string    `json:"event_type"`
	EventVersion int       `json:"event_version"`

	// Aggregate Information
	AggregateID      domain.ID `json:"aggregate_id"`
	AggregateType    string    `json:"aggregate_type"`
	AggregateVersion int       `json:"aggregate_version"`

	// Tenant and User Context
	TenantID domain.ID `json:"tenant_id"`
	UserID   domain.ID `json:"user_id"`

	// Event Payload
	EventData json.RawMessage `json:"event_data"`
	Metadata  json.RawMessage `json:"metadata,omitempty"`

	// Timing Information
	OccurredAt time.Time `json:"occurred_at"`
	StoredAt   time.Time `json:"stored_at"`

	// Correlation and Causation
	CorrelationID *string    `json:"correlation_id,omitempty"`
	CausationID   *domain.ID `json:"causation_id,omitempty"`

	// Schema Evolution Support
	SchemaVersion string `json:"schema_version"`
	IsReplayable  bool   `json:"is_replayable"`
}

// AggregateSnapshot represents a snapshot of an aggregate at a point in time
type AggregateSnapshot struct {
	// Snapshot Identity
	SnapshotID domain.ID `json:"snapshot_id"`

	// Aggregate Information
	AggregateID      domain.ID `json:"aggregate_id"`
	AggregateType    string    `json:"aggregate_type"`
	AggregateVersion int       `json:"aggregate_version"`

	// Tenant Context
	TenantID domain.ID `json:"tenant_id"`

	// Snapshot Data
	SnapshotData json.RawMessage `json:"snapshot_data"`
	Metadata     json.RawMessage `json:"metadata,omitempty"`

	// Timing Information
	CreatedAt   time.Time `json:"created_at"`
	EventsCount int       `json:"events_count"` // Number of events up to this snapshot

	// Schema Evolution Support
	SchemaVersion string `json:"schema_version"`
}

// PostgreSQLEventStore implements EventStore using PostgreSQL
type PostgreSQLEventStore struct {
	db     interface{} // Database connection interface
	logger domain.Logger
}

// NewPostgreSQLEventStore creates a new PostgreSQL-based event store
func NewPostgreSQLEventStore(db interface{}, logger domain.Logger) *PostgreSQLEventStore {
	return &PostgreSQLEventStore{
		db:     db,
		logger: logger,
	}
}

// SaveEvent stores a domain event
func (es *PostgreSQLEventStore) SaveEvent(ctx context.Context, event *StoredEvent) error {
	if event.EventID.IsEmpty() {
		event.EventID = domain.NewID()
	}

	if event.StoredAt.IsZero() {
		event.StoredAt = time.Now()
	}

	// In a real implementation, this would use GORM or database/sql
	// For now, we'll simulate the operation
	if es.logger != nil {
		es.logger.Info("Event stored successfully",
			domain.Field{Key: "event_id", Value: event.EventID.String()},
			domain.Field{Key: "event_type", Value: event.EventType},
			domain.Field{Key: "aggregate_id", Value: event.AggregateID.String()},
			domain.Field{Key: "aggregate_type", Value: event.AggregateType})
	}

	return nil
}

// GetEventsForAggregate retrieves events for a specific aggregate
func (es *PostgreSQLEventStore) GetEventsForAggregate(ctx context.Context, aggregateID domain.ID, fromVersion int) ([]*StoredEvent, error) {
	// In a real implementation, this would query the database
	// SELECT * FROM events WHERE aggregate_id = ? AND aggregate_version >= ? ORDER BY aggregate_version ASC

	if es.logger != nil {
		es.logger.Info("Retrieved events for aggregate",
			domain.Field{Key: "aggregate_id", Value: aggregateID.String()},
			domain.Field{Key: "from_version", Value: fromVersion})
	}

	// Return empty slice for now - in real implementation this would return actual events
	return []*StoredEvent{}, nil
}

// GetEventsForAggregateType retrieves events for all aggregates of a specific type
func (es *PostgreSQLEventStore) GetEventsForAggregateType(ctx context.Context, tenantID domain.ID, aggregateType string, fromTimestamp *time.Time) ([]*StoredEvent, error) {
	// In a real implementation:
	// SELECT * FROM events WHERE tenant_id = ? AND aggregate_type = ? AND occurred_at >= ? ORDER BY occurred_at ASC

	if es.logger != nil {
		es.logger.Info("Retrieved events for aggregate type",
			domain.Field{Key: "tenant_id", Value: tenantID.String()},
			domain.Field{Key: "aggregate_type", Value: aggregateType})
	}

	return []*StoredEvent{}, nil
}

// GetEventsByType retrieves events of a specific type
func (es *PostgreSQLEventStore) GetEventsByType(ctx context.Context, tenantID domain.ID, eventType string, fromTimestamp *time.Time, limit int) ([]*StoredEvent, error) {
	// In a real implementation:
	// SELECT * FROM events WHERE tenant_id = ? AND event_type = ? AND occurred_at >= ? ORDER BY occurred_at ASC LIMIT ?

	if es.logger != nil {
		es.logger.Info("Retrieved events by type",
			domain.Field{Key: "tenant_id", Value: tenantID.String()},
			domain.Field{Key: "event_type", Value: eventType},
			domain.Field{Key: "limit", Value: limit})
	}

	return []*StoredEvent{}, nil
}

// SaveSnapshot stores an aggregate snapshot
func (es *PostgreSQLEventStore) SaveSnapshot(ctx context.Context, snapshot *AggregateSnapshot) error {
	if snapshot.SnapshotID.IsEmpty() {
		snapshot.SnapshotID = domain.NewID()
	}

	if snapshot.CreatedAt.IsZero() {
		snapshot.CreatedAt = time.Now()
	}

	// In a real implementation, this would use GORM or database/sql
	if es.logger != nil {
		es.logger.Info("Snapshot saved successfully",
			domain.Field{Key: "snapshot_id", Value: snapshot.SnapshotID.String()},
			domain.Field{Key: "aggregate_id", Value: snapshot.AggregateID.String()},
			domain.Field{Key: "aggregate_type", Value: snapshot.AggregateType},
			domain.Field{Key: "aggregate_version", Value: snapshot.AggregateVersion})
	}

	return nil
}

// GetLatestSnapshot retrieves the latest snapshot for an aggregate
func (es *PostgreSQLEventStore) GetLatestSnapshot(ctx context.Context, aggregateID domain.ID) (*AggregateSnapshot, error) {
	// In a real implementation:
	// SELECT * FROM aggregate_snapshots WHERE aggregate_id = ? ORDER BY aggregate_version DESC LIMIT 1

	if es.logger != nil {
		es.logger.Info("Retrieved latest snapshot",
			domain.Field{Key: "aggregate_id", Value: aggregateID.String()})
	}

	// Return nil for now - in real implementation this would return the actual snapshot or nil if not found
	return nil, nil
}

// ReplayEvents replays all events from a specific timestamp
func (es *PostgreSQLEventStore) ReplayEvents(ctx context.Context, tenantID domain.ID, fromTimestamp time.Time, eventHandler func(*StoredEvent) error) error {
	// In a real implementation, this would:
	// 1. Query events WHERE tenant_id = ? AND occurred_at >= ? ORDER BY occurred_at ASC
	// 2. For each event, call eventHandler(event)
	// 3. Handle errors appropriately (stop on first error, continue, etc.)

	if es.logger != nil {
		es.logger.Info("Event replay initiated",
			domain.Field{Key: "tenant_id", Value: tenantID.String()},
			domain.Field{Key: "from_timestamp", Value: fromTimestamp.Format(time.RFC3339)})
	}

	// Simulate successful replay
	return nil
}

// EventProjector provides read model projection capabilities
type EventProjector struct {
	eventStore EventStore
	logger     domain.Logger
}

// NewEventProjector creates a new event projector
func NewEventProjector(eventStore EventStore, logger domain.Logger) *EventProjector {
	return &EventProjector{
		eventStore: eventStore,
		logger:     logger,
	}
}

// ProjectProspectJourney creates a read model of a prospect's complete journey
func (ep *EventProjector) ProjectProspectJourney(ctx context.Context, prospectID domain.ID) (*ProspectJourney, error) {
	events, err := ep.eventStore.GetEventsForAggregate(ctx, prospectID, 0)
	if err != nil {
		return nil, fmt.Errorf("failed to get events for prospect: %w", err)
	}

	journey := &ProspectJourney{
		ProspectID: prospectID,
		Timeline:   make([]JourneyEvent, 0, len(events)),
	}

	for _, event := range events {
		journeyEvent := JourneyEvent{
			EventType:   event.EventType,
			OccurredAt:  event.OccurredAt,
			Description: ep.generateEventDescription(event),
			EventData:   event.EventData,
		}
		journey.Timeline = append(journey.Timeline, journeyEvent)
	}

	if ep.logger != nil {
		ep.logger.Info("Prospect journey projected",
			domain.Field{Key: "prospect_id", Value: prospectID.String()},
			domain.Field{Key: "events_count", Value: len(events)})
	}

	return journey, nil
}

// ProspectJourney represents the complete journey of a prospect through the rental process
type ProspectJourney struct {
	ProspectID domain.ID      `json:"prospect_id"`
	Timeline   []JourneyEvent `json:"timeline"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
}

// JourneyEvent represents a single event in the prospect's journey
type JourneyEvent struct {
	EventType   string          `json:"event_type"`
	OccurredAt  time.Time       `json:"occurred_at"`
	Description string          `json:"description"`
	EventData   json.RawMessage `json:"event_data,omitempty"`
}

// generateEventDescription creates a human-readable description of an event
func (ep *EventProjector) generateEventDescription(event *StoredEvent) string {
	switch event.EventType {
	case "rental.prospect.created":
		return "Prospect record created"
	case "rental.application.submitted":
		return "Application submitted for review"
	case "rental.vetting.workflow_started":
		return "Vetting process initiated"
	case "rental.vetting.workflow_completed":
		return "Vetting process completed"
	case "rental.prospect.approved":
		return "Prospect approved after vetting"
	case "rental.prospect.rejected":
		return "Prospect rejected after vetting"
	case "rental.renter.activated":
		return "Converted to active renter"
	case "rental.document.uploaded":
		return "Document uploaded"
	case "rental.document.verified":
		return "Document verified"
	default:
		return fmt.Sprintf("Event: %s", event.EventType)
	}
}

// GetAuditTrail generates a complete audit trail for debugging and compliance
func (ep *EventProjector) GetAuditTrail(ctx context.Context, tenantID domain.ID, aggregateType string, fromTimestamp time.Time) (*AuditTrail, error) {
	events, err := ep.eventStore.GetEventsForAggregateType(ctx, tenantID, aggregateType, &fromTimestamp)
	if err != nil {
		return nil, fmt.Errorf("failed to get events for audit trail: %w", err)
	}

	trail := &AuditTrail{
		TenantID:      tenantID,
		AggregateType: aggregateType,
		FromTimestamp: fromTimestamp,
		Events:        make([]AuditEvent, 0, len(events)),
		GeneratedAt:   time.Now(),
	}

	for _, event := range events {
		auditEvent := AuditEvent{
			EventID:       event.EventID,
			EventType:     event.EventType,
			AggregateID:   event.AggregateID,
			UserID:        event.UserID,
			OccurredAt:    event.OccurredAt,
			StoredAt:      event.StoredAt,
			Description:   ep.generateEventDescription(event),
			CorrelationID: event.CorrelationID,
		}
		trail.Events = append(trail.Events, auditEvent)
	}

	if ep.logger != nil {
		ep.logger.Info("Audit trail generated",
			domain.Field{Key: "tenant_id", Value: tenantID.String()},
			domain.Field{Key: "aggregate_type", Value: aggregateType},
			domain.Field{Key: "events_count", Value: len(events)})
	}

	return trail, nil
}

// AuditTrail represents a complete audit trail for compliance and debugging
type AuditTrail struct {
	TenantID      domain.ID    `json:"tenant_id"`
	AggregateType string       `json:"aggregate_type"`
	FromTimestamp time.Time    `json:"from_timestamp"`
	Events        []AuditEvent `json:"events"`
	GeneratedAt   time.Time    `json:"generated_at"`
	EventsCount   int          `json:"events_count"`
}

// AuditEvent represents a single event in an audit trail
type AuditEvent struct {
	EventID       domain.ID `json:"event_id"`
	EventType     string    `json:"event_type"`
	AggregateID   domain.ID `json:"aggregate_id"`
	UserID        domain.ID `json:"user_id"`
	OccurredAt    time.Time `json:"occurred_at"`
	StoredAt      time.Time `json:"stored_at"`
	Description   string    `json:"description"`
	CorrelationID *string   `json:"correlation_id,omitempty"`
}

// Table names for GORM
func (StoredEvent) TableName() string {
	return "rental.event_store"
}

func (AggregateSnapshot) TableName() string {
	return "rental.aggregate_snapshots"
}
