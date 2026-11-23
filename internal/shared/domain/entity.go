package domain

import (
	"time"
)

// Entity represents a domain entity with identity
type Entity struct {
	ID        ID        `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	CreatedBy ID        `json:"created_by"`
	UpdatedBy ID        `json:"updated_by"`
	TenantID  ID        `json:"tenant_id"`
}

// NewEntity creates a new entity
func NewEntity(id, tenantID, createdBy ID) Entity {
	if id.IsEmpty() {
		id = NewID()
	}
	now := time.Now().UTC()
	return Entity{
		ID:        id,
		CreatedAt: now,
		UpdatedAt: now,
		CreatedBy: createdBy,
		UpdatedBy: createdBy,
		TenantID:  tenantID,
	}
}

// GetID returns the entity's ID
func (e *Entity) GetID() ID {
	return e.ID
}

// SetID sets the entity's ID
func (e *Entity) SetID(id ID) {
	e.ID = id
}

// IsNew returns true if the entity is new (not persisted)
func (e *Entity) IsNew() bool {
	return e.ID.IsEmpty()
}

// AggregateRoot represents a domain aggregate root
// Note: Version is kept for in-memory optimistic locking but is excluded
// from GORM persistence to avoid requiring a DB column named `version` in
// all tables. If you prefer to persist Version, remove the
// tag and ensure migrations create the column.
type AggregateRoot struct {
	Entity
	Version int           `json:"version"`
	events  []DomainEvent `json:"-"`
}

// NewAggregateRoot creates a new aggregate root
func NewAggregateRoot(id, tenantID, createdBy ID) AggregateRoot {
	if id.IsEmpty() {
		id = NewID()
	}
	return AggregateRoot{
		Entity:  NewEntity(id, tenantID, createdBy),
		Version: 0,
		events:  make([]DomainEvent, 0),
	}
}

// GetVersion returns the aggregate version for optimistic locking
func (a *AggregateRoot) GetVersion() int {
	return a.Version
}

// IncrementVersion increments the aggregate version
func (a *AggregateRoot) IncrementVersion() {
	a.Version++
}

// GetTenantID returns the tenant ID for multi-tenancy
func (a *AggregateRoot) GetTenantID() ID {
	return a.Entity.TenantID
}

// SetTenantID sets the tenant ID
func (a *AggregateRoot) SetTenantID(tenantID ID) {
	a.Entity.TenantID = tenantID
}

// AddEvent adds a domain event to the aggregate
func (a *AggregateRoot) AddEvent(event DomainEvent) {
	a.events = append(a.events, event)
}

// GetEvents returns all domain events
func (a *AggregateRoot) GetEvents() []DomainEvent {
	return a.events
}

// ClearEvents clears all domain events
func (a *AggregateRoot) ClearEvents() {
	a.events = nil
}

// DomainEvent represents a domain event
type DomainEvent interface {
	GetEventID() ID
	GetEventType() string
	GetAggregateID() ID
	GetAggregateType() string
	GetOccurredAt() time.Time
	GetUserID() ID
	GetTenantID() ID
	GetPayload() interface{}
}

// BaseDomainEvent provides common domain event functionality
type BaseDomainEvent struct {
	EventID       ID                     `json:"event_id"`
	EventType     string                 `json:"event_type"`
	AggregateID   ID                     `json:"aggregate_id"`
	AggregateType string                 `json:"aggregate_type"`
	OccurredAt    time.Time              `json:"occurred_at"`
	UserID        ID                     `json:"user_id"`
	TenantID      ID                     `json:"tenant_id"`
	Payload       map[string]interface{} `json:"payload"`
	Metadata      map[string]interface{} `json:"metadata"`
}

func NewBaseDomainEvent(eventType string, aggregateID ID, aggregateType string, userID ID, tenantID ID) BaseDomainEvent {
	return BaseDomainEvent{
		EventID:       NewID(),
		EventType:     eventType,
		AggregateID:   aggregateID,
		AggregateType: aggregateType,
		OccurredAt:    time.Now().UTC(),
		UserID:        userID,
		TenantID:      tenantID,
		Payload:       make(map[string]interface{}),
		Metadata:      make(map[string]interface{}),
	}
}

func (e BaseDomainEvent) GetEventID() ID {
	return e.EventID
}

func (e BaseDomainEvent) GetEventType() string {
	return e.EventType
}

func (e BaseDomainEvent) GetAggregateID() ID {
	return e.AggregateID
}

func (e BaseDomainEvent) GetAggregateType() string {
	return e.AggregateType
}

func (e BaseDomainEvent) GetOccurredAt() time.Time {
	return e.OccurredAt
}

func (e BaseDomainEvent) GetUserID() ID {
	return e.UserID
}

func (e BaseDomainEvent) GetTenantID() ID {
	return e.TenantID
}

func (e BaseDomainEvent) GetPayload() interface{} {
	return e.Payload
}

// Repository interface for domain repositories
type Repository[T any] interface {
	Save(entity *T) error
	FindByID(id ID) (*T, error)
	Delete(id ID) error
}

// Specification interface for business rules
type Specification[T any] interface {
	IsSatisfiedBy(entity T) bool
	WhyNotSatisfied(entity T) []ValidationError
}
