package domain

import (
	"time"

	"github.com/google/uuid"
	sharedDomain "maagi/internal/shared/domain"
)

// Owner Domain Events triggered by Rental Module

// RentCollectedEvent is published when rent is collected for a property
type RentCollectedEvent struct {
	EventID          sharedDomain.ID    `json:"event_id"`
	AggregateID      sharedDomain.ID    `json:"aggregate_id"`
	EventType        string             `json:"event_type"`
	EventVersion     int                `json:"event_version"`
	OccurredAt       time.Time          `json:"occurred_at"`
	PropertyID       sharedDomain.ID    `json:"property_id"`
	OwnerID          uuid.UUID          `json:"owner_id"`
	LeaseID          sharedDomain.ID    `json:"lease_id"`
	PaymentID        sharedDomain.ID    `json:"payment_id"`
	TenantID         sharedDomain.ID    `json:"tenant_id"`
	AmountCollected  sharedDomain.Money `json:"amount_collected"`
	PaymentMethod    string             `json:"payment_method"`
	TransactionID    string             `json:"transaction_id,omitempty"`
	IsPartialPayment bool               `json:"is_partial_payment"`
	RemainingBalance sharedDomain.Money `json:"remaining_balance,omitempty"`
	CollectionDate   time.Time          `json:"collection_date"`
}

func (e RentCollectedEvent) EventName() string {
	return e.EventType
}

func (e RentCollectedEvent) GetEventID() sharedDomain.ID {
	return e.EventID
}

func (e RentCollectedEvent) GetAggregateID() sharedDomain.ID {
	return e.AggregateID
}

func (e RentCollectedEvent) GetVersion() int {
	return e.EventVersion
}

func (e RentCollectedEvent) GetOccurredAt() time.Time {
	return e.OccurredAt
}

func (e RentCollectedEvent) GetEventType() string {
	return e.EventType
}

func (e RentCollectedEvent) GetAggregateType() string {
	return "owner"
}

func (e RentCollectedEvent) GetUserID() sharedDomain.ID {
	return sharedDomain.ID{} // System event, no specific user
}

func (e RentCollectedEvent) GetTenantID() sharedDomain.ID {
	return sharedDomain.ID{} // Will be set by the event publisher
}

func (e RentCollectedEvent) GetPayload() interface{} {
	return e
}

// PropertyOccupancyChangedEvent is published when property occupancy status changes
type PropertyOccupancyChangedEvent struct {
	EventID      sharedDomain.ID  `json:"event_id"`
	AggregateID  sharedDomain.ID  `json:"aggregate_id"`
	EventType    string           `json:"event_type"`
	EventVersion int              `json:"event_version"`
	OccurredAt   time.Time        `json:"occurred_at"`
	PropertyID   sharedDomain.ID  `json:"property_id"`
	OwnerID      uuid.UUID        `json:"owner_id"`
	LeaseID      *sharedDomain.ID `json:"lease_id,omitempty"`
	TenantID     *sharedDomain.ID `json:"tenant_id,omitempty"`
	OldStatus    string           `json:"old_status"`
	NewStatus    string           `json:"new_status"`
	ChangeReason string           `json:"change_reason"`
	ChangeDate   time.Time        `json:"change_date"`
}

func (e PropertyOccupancyChangedEvent) EventName() string {
	return e.EventType
}

func (e PropertyOccupancyChangedEvent) GetEventID() sharedDomain.ID {
	return e.EventID
}

func (e PropertyOccupancyChangedEvent) GetAggregateID() sharedDomain.ID {
	return e.AggregateID
}

func (e PropertyOccupancyChangedEvent) GetVersion() int {
	return e.EventVersion
}

func (e PropertyOccupancyChangedEvent) GetOccurredAt() time.Time {
	return e.OccurredAt
}

func (e PropertyOccupancyChangedEvent) GetEventType() string {
	return e.EventType
}

func (e PropertyOccupancyChangedEvent) GetAggregateType() string {
	return "property"
}

func (e PropertyOccupancyChangedEvent) GetUserID() sharedDomain.ID {
	return sharedDomain.ID{} // System event, no specific user
}

func (e PropertyOccupancyChangedEvent) GetTenantID() sharedDomain.ID {
	return sharedDomain.ID{} // Will be set by the event publisher
}

func (e PropertyOccupancyChangedEvent) GetPayload() interface{} {
	return e
}

// LeaseExpiredEvent is published when a lease expires
type LeaseExpiredEvent struct {
	EventID         sharedDomain.ID    `json:"event_id"`
	AggregateID     sharedDomain.ID    `json:"aggregate_id"`
	EventType       string             `json:"event_type"`
	EventVersion    int                `json:"event_version"`
	OccurredAt      time.Time          `json:"occurred_at"`
	PropertyID      sharedDomain.ID    `json:"property_id"`
	OwnerID         uuid.UUID          `json:"owner_id"`
	LeaseID         sharedDomain.ID    `json:"lease_id"`
	TenantID        sharedDomain.ID    `json:"tenant_id"`
	ExpirationDate  time.Time          `json:"expiration_date"`
	FinalRent       sharedDomain.Money `json:"final_rent"`
	SecurityDeposit sharedDomain.Money `json:"security_deposit"`
	PendingCharges  sharedDomain.Money `json:"pending_charges"`
}

func (e LeaseExpiredEvent) EventName() string {
	return e.EventType
}

func (e LeaseExpiredEvent) GetEventID() sharedDomain.ID {
	return e.EventID
}

func (e LeaseExpiredEvent) GetAggregateID() sharedDomain.ID {
	return e.AggregateID
}

func (e LeaseExpiredEvent) GetVersion() int {
	return e.EventVersion
}

func (e LeaseExpiredEvent) GetOccurredAt() time.Time {
	return e.OccurredAt
}

func (e LeaseExpiredEvent) GetEventType() string {
	return e.EventType
}

func (e LeaseExpiredEvent) GetAggregateType() string {
	return "lease"
}

func (e LeaseExpiredEvent) GetUserID() sharedDomain.ID {
	return sharedDomain.ID{} // System event, no specific user
}

func (e LeaseExpiredEvent) GetTenantID() sharedDomain.ID {
	return sharedDomain.ID{} // Will be set by the event publisher
}

func (e LeaseExpiredEvent) GetPayload() interface{} {
	return e
}

// MaintenanceExpenseEvent is published when maintenance expenses affect owner finances
type MaintenanceExpenseEvent struct {
	EventID         sharedDomain.ID    `json:"event_id"`
	AggregateID     sharedDomain.ID    `json:"aggregate_id"`
	EventType       string             `json:"event_type"`
	EventVersion    int                `json:"event_version"`
	OccurredAt      time.Time          `json:"occurred_at"`
	PropertyID      sharedDomain.ID    `json:"property_id"`
	OwnerID         uuid.UUID          `json:"owner_id"`
	MaintenanceID   sharedDomain.ID    `json:"maintenance_id"`
	ExpenseType     string             `json:"expense_type"`
	Amount          sharedDomain.Money `json:"amount"`
	Description     string             `json:"description"`
	VendorName      string             `json:"vendor_name,omitempty"`
	InvoiceRef      string             `json:"invoice_ref,omitempty"`
	IsEmergency     bool               `json:"is_emergency"`
	IsOwnerApproved bool               `json:"is_owner_approved"`
	CompletionDate  time.Time          `json:"completion_date"`
}

func (e MaintenanceExpenseEvent) EventName() string {
	return e.EventType
}

func (e MaintenanceExpenseEvent) GetEventID() sharedDomain.ID {
	return e.EventID
}

func (e MaintenanceExpenseEvent) GetAggregateID() sharedDomain.ID {
	return e.AggregateID
}

func (e MaintenanceExpenseEvent) GetVersion() int {
	return e.EventVersion
}

func (e MaintenanceExpenseEvent) GetOccurredAt() time.Time {
	return e.OccurredAt
}

func (e MaintenanceExpenseEvent) GetEventType() string {
	return e.EventType
}

func (e MaintenanceExpenseEvent) GetAggregateType() string {
	return "maintenance"
}

func (e MaintenanceExpenseEvent) GetUserID() sharedDomain.ID {
	return sharedDomain.ID{} // System event, no specific user
}

func (e MaintenanceExpenseEvent) GetTenantID() sharedDomain.ID {
	return sharedDomain.ID{} // Will be set by the event publisher
}

func (e MaintenanceExpenseEvent) GetPayload() interface{} {
	return e
}

// VacancyPeriodEvent is published when a property enters/exits vacancy
type VacancyPeriodEvent struct {
	EventID         sharedDomain.ID  `json:"event_id"`
	AggregateID     sharedDomain.ID  `json:"aggregate_id"`
	EventType       string           `json:"event_type"`
	EventVersion    int              `json:"event_version"`
	OccurredAt      time.Time        `json:"occurred_at"`
	PropertyID      sharedDomain.ID  `json:"property_id"`
	OwnerID         uuid.UUID        `json:"owner_id"`
	VacancyStart    *time.Time       `json:"vacancy_start,omitempty"`
	VacancyEnd      *time.Time       `json:"vacancy_end,omitempty"`
	VacancyDuration int              `json:"vacancy_duration_days"`
	LastLeaseID     *sharedDomain.ID `json:"last_lease_id,omitempty"`
	NextLeaseID     *sharedDomain.ID `json:"next_lease_id,omitempty"`
	Reason          string           `json:"reason"`
}

func (e VacancyPeriodEvent) EventName() string {
	return e.EventType
}

func (e VacancyPeriodEvent) GetEventID() sharedDomain.ID {
	return e.EventID
}

func (e VacancyPeriodEvent) GetAggregateID() sharedDomain.ID {
	return e.AggregateID
}

func (e VacancyPeriodEvent) GetVersion() int {
	return e.EventVersion
}

func (e VacancyPeriodEvent) GetOccurredAt() time.Time {
	return e.OccurredAt
}

func (e VacancyPeriodEvent) GetEventType() string {
	return e.EventType
}

func (e VacancyPeriodEvent) GetAggregateType() string {
	return "property"
}

func (e VacancyPeriodEvent) GetUserID() sharedDomain.ID {
	return sharedDomain.ID{} // System event, no specific user
}

func (e VacancyPeriodEvent) GetTenantID() sharedDomain.ID {
	return sharedDomain.ID{} // Will be set by the event publisher
}

func (e VacancyPeriodEvent) GetPayload() interface{} {
	return e
}

// Event Factory Functions

// NewRentCollectedEvent creates a new rent collected event
func NewRentCollectedEvent(propertyID sharedDomain.ID, ownerID uuid.UUID, amountCollected sharedDomain.Money) *RentCollectedEvent {
	return &RentCollectedEvent{
		EventID:         sharedDomain.NewID(),
		AggregateID:     sharedDomain.IDFromUUID(ownerID),
		EventType:       "owner.rent.collected",
		EventVersion:    1,
		OccurredAt:      time.Now().UTC(),
		PropertyID:      propertyID,
		OwnerID:         ownerID,
		AmountCollected: amountCollected,
		CollectionDate:  time.Now().UTC(),
	}
}

// NewPropertyOccupancyChangedEvent creates a new property occupancy changed event
func NewPropertyOccupancyChangedEvent(propertyID sharedDomain.ID, ownerID uuid.UUID, oldStatus, newStatus, reason string) *PropertyOccupancyChangedEvent {
	return &PropertyOccupancyChangedEvent{
		EventID:      sharedDomain.NewID(),
		AggregateID:  propertyID,
		EventType:    "owner.property.occupancy_changed",
		EventVersion: 1,
		OccurredAt:   time.Now().UTC(),
		PropertyID:   propertyID,
		OwnerID:      ownerID,
		OldStatus:    oldStatus,
		NewStatus:    newStatus,
		ChangeReason: reason,
		ChangeDate:   time.Now().UTC(),
	}
}

// NewMaintenanceExpenseEvent creates a new maintenance expense event
func NewMaintenanceExpenseEvent(propertyID sharedDomain.ID, ownerID uuid.UUID, expenseType string, amount sharedDomain.Money, description string) *MaintenanceExpenseEvent {
	return &MaintenanceExpenseEvent{
		EventID:        sharedDomain.NewID(),
		AggregateID:    sharedDomain.IDFromUUID(ownerID),
		EventType:      "owner.maintenance.expense",
		EventVersion:   1,
		OccurredAt:     time.Now().UTC(),
		PropertyID:     propertyID,
		OwnerID:        ownerID,
		MaintenanceID:  sharedDomain.NewID(),
		ExpenseType:    expenseType,
		Amount:         amount,
		Description:    description,
		CompletionDate: time.Now().UTC(),
	}
}
