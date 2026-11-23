package domain

import (
	"time"

	"maagi/internal/shared/domain"
)

// ============================================================================
// Unit Domain Events
// These events enable cross-aggregate coordination between Unit and Lease
// ============================================================================

// UnitCreatedEvent is published when a new unit is created
type UnitCreatedEvent struct {
	UnitID     domain.ID `json:"unit_id"`
	PropertyID domain.ID `json:"property_id"`
	TenantID   domain.ID `json:"tenant_id"`
	UnitNumber string    `json:"unit_number"`
	UnitType   string    `json:"unit_type"`
	Status     string    `json:"status"`
	CreatedBy  domain.ID `json:"created_by"`
	CreatedAt  time.Time `json:"created_at"`
}

func NewUnitCreatedEvent(unitID, propertyID, tenantID domain.ID, unitNumber, unitType, status string, createdBy domain.ID) *UnitCreatedEvent {
	return &UnitCreatedEvent{
		UnitID:     unitID,
		PropertyID: propertyID,
		TenantID:   tenantID,
		UnitNumber: unitNumber,
		UnitType:   unitType,
		Status:     status,
		CreatedBy:  createdBy,
		CreatedAt:  time.Now(),
	}
}

func (e UnitCreatedEvent) EventName() string     { return "property.unit.created" }
func (e UnitCreatedEvent) AggregateID() string   { return e.UnitID.String() }
func (e UnitCreatedEvent) EventVersion() int     { return 1 }
func (e UnitCreatedEvent) OccurredAt() time.Time { return e.CreatedAt }

// DomainEvent interface implementation
func (e UnitCreatedEvent) GetEventID() domain.ID     { return domain.NewID() }
func (e UnitCreatedEvent) GetEventType() string      { return "property.unit.created" }
func (e UnitCreatedEvent) GetAggregateID() domain.ID { return e.UnitID }
func (e UnitCreatedEvent) GetAggregateType() string  { return "unit" }
func (e UnitCreatedEvent) GetOccurredAt() time.Time  { return e.CreatedAt }
func (e UnitCreatedEvent) GetUserID() domain.ID      { return e.CreatedBy }
func (e UnitCreatedEvent) GetTenantID() domain.ID    { return e.TenantID }
func (e UnitCreatedEvent) GetPayload() interface{}   { return e }

// UnitOccupiedEvent is published when a unit becomes occupied (lease activation)
type UnitOccupiedEvent struct {
	UnitID     domain.ID `json:"unit_id"`
	PropertyID domain.ID `json:"property_id"`
	TenantID   domain.ID `json:"tenant_id"`
	LeaseID    domain.ID `json:"lease_id"`
	OccupiedBy domain.ID `json:"occupied_by"`
	OccupiedAt time.Time `json:"occupied_at"`
}

func NewUnitOccupiedEvent(unitID, propertyID, tenantID, leaseID, occupiedBy domain.ID) *UnitOccupiedEvent {
	return &UnitOccupiedEvent{
		UnitID:     unitID,
		PropertyID: propertyID,
		TenantID:   tenantID,
		LeaseID:    leaseID,
		OccupiedBy: occupiedBy,
		OccupiedAt: time.Now(),
	}
}

func (e UnitOccupiedEvent) EventName() string     { return "property.unit.occupied" }
func (e UnitOccupiedEvent) AggregateID() string   { return e.UnitID.String() }
func (e UnitOccupiedEvent) EventVersion() int     { return 1 }
func (e UnitOccupiedEvent) OccurredAt() time.Time { return e.OccupiedAt }

// DomainEvent interface implementation
func (e UnitOccupiedEvent) GetEventID() domain.ID     { return domain.NewID() }
func (e UnitOccupiedEvent) GetEventType() string      { return "property.unit.occupied" }
func (e UnitOccupiedEvent) GetAggregateID() domain.ID { return e.UnitID }
func (e UnitOccupiedEvent) GetAggregateType() string  { return "unit" }
func (e UnitOccupiedEvent) GetOccurredAt() time.Time  { return e.OccupiedAt }
func (e UnitOccupiedEvent) GetUserID() domain.ID      { return e.OccupiedBy }
func (e UnitOccupiedEvent) GetTenantID() domain.ID    { return e.TenantID }
func (e UnitOccupiedEvent) GetPayload() interface{}   { return e }

// UnitVacatedEvent is published when a unit becomes vacant (lease termination)
type UnitVacatedEvent struct {
	UnitID     domain.ID `json:"unit_id"`
	PropertyID domain.ID `json:"property_id"`
	TenantID   domain.ID `json:"tenant_id"`
	LeaseID    domain.ID `json:"lease_id"`
	VacatedBy  domain.ID `json:"vacated_by"`
	VacatedAt  time.Time `json:"vacated_at"`
}

func NewUnitVacatedEvent(unitID, propertyID, tenantID, leaseID, vacatedBy domain.ID) *UnitVacatedEvent {
	return &UnitVacatedEvent{
		UnitID:     unitID,
		PropertyID: propertyID,
		TenantID:   tenantID,
		LeaseID:    leaseID,
		VacatedBy:  vacatedBy,
		VacatedAt:  time.Now(),
	}
}

func (e UnitVacatedEvent) EventName() string     { return "property.unit.vacated" }
func (e UnitVacatedEvent) AggregateID() string   { return e.UnitID.String() }
func (e UnitVacatedEvent) EventVersion() int     { return 1 }
func (e UnitVacatedEvent) OccurredAt() time.Time { return e.VacatedAt }

// DomainEvent interface implementation
func (e UnitVacatedEvent) GetEventID() domain.ID     { return domain.NewID() }
func (e UnitVacatedEvent) GetEventType() string      { return "property.unit.vacated" }
func (e UnitVacatedEvent) GetAggregateID() domain.ID { return e.UnitID }
func (e UnitVacatedEvent) GetAggregateType() string  { return "unit" }
func (e UnitVacatedEvent) GetOccurredAt() time.Time  { return e.VacatedAt }
func (e UnitVacatedEvent) GetUserID() domain.ID      { return e.VacatedBy }
func (e UnitVacatedEvent) GetTenantID() domain.ID    { return e.TenantID }
func (e UnitVacatedEvent) GetPayload() interface{}   { return e }

// UnitStatusChangedEvent is published when a unit's status changes
type UnitStatusChangedEvent struct {
	UnitID     domain.ID  `json:"unit_id"`
	PropertyID domain.ID  `json:"property_id"`
	TenantID   domain.ID  `json:"tenant_id"`
	OldStatus  string     `json:"old_status"`
	NewStatus  string     `json:"new_status"`
	LeaseID    *domain.ID `json:"lease_id,omitempty"`
	Reason     string     `json:"reason"`
	ChangedBy  domain.ID  `json:"changed_by"`
	ChangedAt  time.Time  `json:"changed_at"`
}

func NewUnitStatusChangedEvent(unitID, propertyID, tenantID domain.ID, oldStatus, newStatus string, leaseID *domain.ID, reason string, changedBy domain.ID) *UnitStatusChangedEvent {
	return &UnitStatusChangedEvent{
		UnitID:     unitID,
		PropertyID: propertyID,
		TenantID:   tenantID,
		OldStatus:  oldStatus,
		NewStatus:  newStatus,
		LeaseID:    leaseID,
		Reason:     reason,
		ChangedBy:  changedBy,
		ChangedAt:  time.Now(),
	}
}

func (e UnitStatusChangedEvent) EventName() string     { return "property.unit.status_changed" }
func (e UnitStatusChangedEvent) AggregateID() string   { return e.UnitID.String() }
func (e UnitStatusChangedEvent) EventVersion() int     { return 1 }
func (e UnitStatusChangedEvent) OccurredAt() time.Time { return e.ChangedAt }

// DomainEvent interface implementation
func (e UnitStatusChangedEvent) GetEventID() domain.ID     { return domain.NewID() }
func (e UnitStatusChangedEvent) GetEventType() string      { return "property.unit.status_changed" }
func (e UnitStatusChangedEvent) GetAggregateID() domain.ID { return e.UnitID }
func (e UnitStatusChangedEvent) GetAggregateType() string  { return "unit" }
func (e UnitStatusChangedEvent) GetOccurredAt() time.Time  { return e.ChangedAt }
func (e UnitStatusChangedEvent) GetUserID() domain.ID      { return e.ChangedBy }
func (e UnitStatusChangedEvent) GetTenantID() domain.ID    { return e.TenantID }
func (e UnitStatusChangedEvent) GetPayload() interface{}   { return e }

// UnitUpdatedEvent is published when unit details are updated
type UnitUpdatedEvent struct {
	UnitID     domain.ID              `json:"unit_id"`
	PropertyID domain.ID              `json:"property_id"`
	TenantID   domain.ID              `json:"tenant_id"`
	Changes    map[string]interface{} `json:"changes"`
	UpdatedBy  domain.ID              `json:"updated_by"`
	UpdatedAt  time.Time              `json:"updated_at"`
}

func NewUnitUpdatedEvent(unitID, propertyID, tenantID domain.ID, changes map[string]interface{}, updatedBy domain.ID) *UnitUpdatedEvent {
	return &UnitUpdatedEvent{
		UnitID:     unitID,
		PropertyID: propertyID,
		TenantID:   tenantID,
		Changes:    changes,
		UpdatedBy:  updatedBy,
		UpdatedAt:  time.Now(),
	}
}

func (e UnitUpdatedEvent) EventName() string     { return "property.unit.updated" }
func (e UnitUpdatedEvent) AggregateID() string   { return e.UnitID.String() }
func (e UnitUpdatedEvent) EventVersion() int     { return 1 }
func (e UnitUpdatedEvent) OccurredAt() time.Time { return e.UpdatedAt }

// DomainEvent interface implementation
func (e UnitUpdatedEvent) GetEventID() domain.ID     { return domain.NewID() }
func (e UnitUpdatedEvent) GetEventType() string      { return "property.unit.updated" }
func (e UnitUpdatedEvent) GetAggregateID() domain.ID { return e.UnitID }
func (e UnitUpdatedEvent) GetAggregateType() string  { return "unit" }
func (e UnitUpdatedEvent) GetOccurredAt() time.Time  { return e.UpdatedAt }
func (e UnitUpdatedEvent) GetUserID() domain.ID      { return e.UpdatedBy }
func (e UnitUpdatedEvent) GetTenantID() domain.ID    { return e.TenantID }
func (e UnitUpdatedEvent) GetPayload() interface{}   { return e }

// UnitDeletedEvent is published when a unit is deleted
type UnitDeletedEvent struct {
	UnitID     domain.ID `json:"unit_id"`
	PropertyID domain.ID `json:"property_id"`
	TenantID   domain.ID `json:"tenant_id"`
	UnitNumber string    `json:"unit_number"`
	DeletedBy  domain.ID `json:"deleted_by"`
	DeletedAt  time.Time `json:"deleted_at"`
}

func NewUnitDeletedEvent(unitID, propertyID, tenantID domain.ID, unitNumber string, deletedBy domain.ID) *UnitDeletedEvent {
	return &UnitDeletedEvent{
		UnitID:     unitID,
		PropertyID: propertyID,
		TenantID:   tenantID,
		UnitNumber: unitNumber,
		DeletedBy:  deletedBy,
		DeletedAt:  time.Now(),
	}
}

func (e UnitDeletedEvent) EventName() string     { return "property.unit.deleted" }
func (e UnitDeletedEvent) AggregateID() string   { return e.UnitID.String() }
func (e UnitDeletedEvent) EventVersion() int     { return 1 }
func (e UnitDeletedEvent) OccurredAt() time.Time { return e.DeletedAt }

// DomainEvent interface implementation
func (e UnitDeletedEvent) GetEventID() domain.ID     { return domain.NewID() }
func (e UnitDeletedEvent) GetEventType() string      { return "property.unit.deleted" }
func (e UnitDeletedEvent) GetAggregateID() domain.ID { return e.UnitID }
func (e UnitDeletedEvent) GetAggregateType() string  { return "unit" }
func (e UnitDeletedEvent) GetOccurredAt() time.Time  { return e.DeletedAt }
func (e UnitDeletedEvent) GetUserID() domain.ID      { return e.DeletedBy }
func (e UnitDeletedEvent) GetTenantID() domain.ID    { return e.TenantID }
func (e UnitDeletedEvent) GetPayload() interface{}   { return e }
