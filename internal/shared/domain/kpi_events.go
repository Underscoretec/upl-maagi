package domain

import (
	"time"
)

// KPI Event Types
const (
	EventKPIOwnerCountChanged       = "kpi.owner.count_changed"
	EventKPIPropertyCountChanged    = "kpi.property.count_changed"
	EventKPIRenterCountChanged      = "kpi.renter.count_changed"
	EventKPIMaintenanceCountChanged = "kpi.maintenance.count_changed"
	EventKPIRevenueChanged          = "kpi.revenue.changed"
)

// OwnerCountChangedEvent represents a change in owner count
type OwnerCountChangedEvent struct {
	TenantID        ID        `json:"tenant_id"`
	OldCount        int       `json:"old_count"`
	NewCount        int       `json:"new_count"`
	PropertiesCount int       `json:"properties_count"`
	ChangeReason    string    `json:"change_reason"`
	CreatedAt       time.Time `json:"created_at"`
}

// NewOwnerCountChangedEvent creates a new owner count changed event
func NewOwnerCountChangedEvent(tenantID ID, oldCount, newCount, propertiesCount int, reason string) OwnerCountChangedEvent {
	return OwnerCountChangedEvent{
		TenantID:        tenantID,
		OldCount:        oldCount,
		NewCount:        newCount,
		PropertiesCount: propertiesCount,
		ChangeReason:    reason,
		CreatedAt:       time.Now(),
	}
}

// EventName returns the event name for NATS routing
func (e OwnerCountChangedEvent) EventName() string {
	return EventKPIOwnerCountChanged
}

// AggregateID returns the tenant ID as string
func (e OwnerCountChangedEvent) AggregateID() string {
	return e.TenantID.String()
}

// EventVersion returns the event schema version
func (e OwnerCountChangedEvent) EventVersion() int {
	return 1
}

// OccurredAt returns when the event occurred
func (e OwnerCountChangedEvent) OccurredAt() time.Time {
	return e.CreatedAt
}

// DomainEvent interface implementation
func (e OwnerCountChangedEvent) GetEventID() ID {
	return NewID()
}

func (e OwnerCountChangedEvent) GetEventType() string {
	return EventKPIOwnerCountChanged
}

func (e OwnerCountChangedEvent) GetAggregateID() ID {
	return e.TenantID
}

func (e OwnerCountChangedEvent) GetAggregateType() string {
	return "kpi_metric"
}

func (e OwnerCountChangedEvent) GetOccurredAt() time.Time {
	return e.CreatedAt
}

func (e OwnerCountChangedEvent) GetUserID() ID {
	return ID{} // System event
}

func (e OwnerCountChangedEvent) GetTenantID() ID {
	return e.TenantID
}

func (e OwnerCountChangedEvent) GetPayload() interface{} {
	return e
}

// PropertyCountChangedEvent represents a change in property count
type PropertyCountChangedEvent struct {
	TenantID     ID        `json:"tenant_id"`
	OldCount     int       `json:"old_count"`
	NewCount     int       `json:"new_count"`
	OwnerID      *ID       `json:"owner_id,omitempty"`
	ChangeReason string    `json:"change_reason"`
	CreatedAt    time.Time `json:"created_at"`
}

// NewPropertyCountChangedEvent creates a new property count changed event
func NewPropertyCountChangedEvent(tenantID ID, oldCount, newCount int, ownerID *ID, reason string) PropertyCountChangedEvent {
	return PropertyCountChangedEvent{
		TenantID:     tenantID,
		OldCount:     oldCount,
		NewCount:     newCount,
		OwnerID:      ownerID,
		ChangeReason: reason,
		CreatedAt:    time.Now(),
	}
}

// EventName returns the event name for NATS routing
func (e PropertyCountChangedEvent) EventName() string {
	return EventKPIPropertyCountChanged
}

// AggregateID returns the tenant ID as string
func (e PropertyCountChangedEvent) AggregateID() string {
	return e.TenantID.String()
}

// EventVersion returns the event schema version
func (e PropertyCountChangedEvent) EventVersion() int {
	return 1
}

// OccurredAt returns when the event occurred
func (e PropertyCountChangedEvent) OccurredAt() time.Time {
	return e.CreatedAt
}

// DomainEvent interface implementation
func (e PropertyCountChangedEvent) GetEventID() ID {
	return NewID()
}

func (e PropertyCountChangedEvent) GetEventType() string {
	return EventKPIPropertyCountChanged
}

func (e PropertyCountChangedEvent) GetAggregateID() ID {
	return e.TenantID
}

func (e PropertyCountChangedEvent) GetAggregateType() string {
	return "kpi_metric"
}

func (e PropertyCountChangedEvent) GetOccurredAt() time.Time {
	return e.CreatedAt
}

func (e PropertyCountChangedEvent) GetUserID() ID {
	return ID{} // System event
}

func (e PropertyCountChangedEvent) GetTenantID() ID {
	return e.TenantID
}

func (e PropertyCountChangedEvent) GetPayload() interface{} {
	return e
}

// RenterCountChangedEvent represents a change in active renter count
type RenterCountChangedEvent struct {
	TenantID     ID        `json:"tenant_id"`
	OldCount     int       `json:"old_count"`
	NewCount     int       `json:"new_count"`
	PropertyID   *ID       `json:"property_id,omitempty"`
	ChangeReason string    `json:"change_reason"`
	CreatedAt    time.Time `json:"created_at"`
}

// NewRenterCountChangedEvent creates a new renter count changed event
func NewRenterCountChangedEvent(tenantID ID, oldCount, newCount int, propertyID *ID, reason string) RenterCountChangedEvent {
	return RenterCountChangedEvent{
		TenantID:     tenantID,
		OldCount:     oldCount,
		NewCount:     newCount,
		PropertyID:   propertyID,
		ChangeReason: reason,
		CreatedAt:    time.Now(),
	}
}

// EventName returns the event name for NATS routing
func (e RenterCountChangedEvent) EventName() string {
	return EventKPIRenterCountChanged
}

// AggregateID returns the tenant ID as string
func (e RenterCountChangedEvent) AggregateID() string {
	return e.TenantID.String()
}

// EventVersion returns the event schema version
func (e RenterCountChangedEvent) EventVersion() int {
	return 1
}

// OccurredAt returns when the event occurred
func (e RenterCountChangedEvent) OccurredAt() time.Time {
	return e.CreatedAt
}

// DomainEvent interface implementation
func (e RenterCountChangedEvent) GetEventID() ID {
	return NewID()
}

func (e RenterCountChangedEvent) GetEventType() string {
	return EventKPIRenterCountChanged
}

func (e RenterCountChangedEvent) GetAggregateID() ID {
	return e.TenantID
}

func (e RenterCountChangedEvent) GetAggregateType() string {
	return "kpi_metric"
}

func (e RenterCountChangedEvent) GetOccurredAt() time.Time {
	return e.CreatedAt
}

func (e RenterCountChangedEvent) GetUserID() ID {
	return ID{} // System event
}

func (e RenterCountChangedEvent) GetTenantID() ID {
	return e.TenantID
}

func (e RenterCountChangedEvent) GetPayload() interface{} {
	return e
}

// MaintenanceCountChangedEvent represents a change in maintenance requests
type MaintenanceCountChangedEvent struct {
	TenantID     ID        `json:"tenant_id"`
	OldCount     int       `json:"old_count"`
	NewCount     int       `json:"new_count"`
	Status       string    `json:"status"` // "pending", "in_progress", "completed"
	ChangeReason string    `json:"change_reason"`
	CreatedAt    time.Time `json:"created_at"`
}

// NewMaintenanceCountChangedEvent creates a new maintenance count changed event
func NewMaintenanceCountChangedEvent(tenantID ID, oldCount, newCount int, status, reason string) MaintenanceCountChangedEvent {
	return MaintenanceCountChangedEvent{
		TenantID:     tenantID,
		OldCount:     oldCount,
		NewCount:     newCount,
		Status:       status,
		ChangeReason: reason,
		CreatedAt:    time.Now(),
	}
}

// EventName returns the event name for NATS routing
func (e MaintenanceCountChangedEvent) EventName() string {
	return EventKPIMaintenanceCountChanged
}

// AggregateID returns the tenant ID as string
func (e MaintenanceCountChangedEvent) AggregateID() string {
	return e.TenantID.String()
}

// EventVersion returns the event schema version
func (e MaintenanceCountChangedEvent) EventVersion() int {
	return 1
}

// OccurredAt returns when the event occurred
func (e MaintenanceCountChangedEvent) OccurredAt() time.Time {
	return e.CreatedAt
}

// DomainEvent interface implementation
func (e MaintenanceCountChangedEvent) GetEventID() ID {
	return NewID()
}

func (e MaintenanceCountChangedEvent) GetEventType() string {
	return EventKPIMaintenanceCountChanged
}

func (e MaintenanceCountChangedEvent) GetAggregateID() ID {
	return e.TenantID
}

func (e MaintenanceCountChangedEvent) GetAggregateType() string {
	return "kpi_metric"
}

func (e MaintenanceCountChangedEvent) GetOccurredAt() time.Time {
	return e.CreatedAt
}

func (e MaintenanceCountChangedEvent) GetUserID() ID {
	return ID{} // System event
}

func (e MaintenanceCountChangedEvent) GetTenantID() ID {
	return e.TenantID
}

func (e MaintenanceCountChangedEvent) GetPayload() interface{} {
	return e
}

// RevenueChangedEvent represents a change in monthly revenue
type RevenueChangedEvent struct {
	TenantID     ID        `json:"tenant_id"`
	OldRevenue   Money     `json:"old_revenue"`
	NewRevenue   Money     `json:"new_revenue"`
	Month        string    `json:"month"` // "2025-03"
	InvoiceID    *ID       `json:"invoice_id,omitempty"`
	ChangeReason string    `json:"change_reason"`
	CreatedAt    time.Time `json:"created_at"`
}

// NewRevenueChangedEvent creates a new revenue changed event
func NewRevenueChangedEvent(tenantID ID, oldRevenue, newRevenue Money, month string, invoiceID *ID, reason string) RevenueChangedEvent {
	return RevenueChangedEvent{
		TenantID:     tenantID,
		OldRevenue:   oldRevenue,
		NewRevenue:   newRevenue,
		Month:        month,
		InvoiceID:    invoiceID,
		ChangeReason: reason,
		CreatedAt:    time.Now(),
	}
}

// EventName returns the event name for NATS routing
func (e RevenueChangedEvent) EventName() string {
	return EventKPIRevenueChanged
}

// AggregateID returns the tenant ID as string
func (e RevenueChangedEvent) AggregateID() string {
	return e.TenantID.String()
}

// EventVersion returns the event schema version
func (e RevenueChangedEvent) EventVersion() int {
	return 1
}

// OccurredAt returns when the event occurred
func (e RevenueChangedEvent) OccurredAt() time.Time {
	return e.CreatedAt
}

// DomainEvent interface implementation
func (e RevenueChangedEvent) GetEventID() ID {
	return NewID()
}

func (e RevenueChangedEvent) GetEventType() string {
	return EventKPIRevenueChanged
}

func (e RevenueChangedEvent) GetAggregateID() ID {
	return e.TenantID
}

func (e RevenueChangedEvent) GetAggregateType() string {
	return "kpi_metric"
}

func (e RevenueChangedEvent) GetOccurredAt() time.Time {
	return e.CreatedAt
}

func (e RevenueChangedEvent) GetUserID() ID {
	return ID{} // System event
}

func (e RevenueChangedEvent) GetTenantID() ID {
	return e.TenantID
}

func (e RevenueChangedEvent) GetPayload() interface{} {
	return e
}
