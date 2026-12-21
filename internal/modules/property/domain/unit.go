package domain

import (
	"encoding/json"
	"errors"
	"time"

	"maagi/internal/shared/domain"
)

// UnitType represents the type of unit within a property
type UnitType string

const (
	// Residential unit types
	UnitTypeApartment UnitType = "apartment"
	UnitTypeStudio    UnitType = "studio"
	UnitTypePenthouse UnitType = "penthouse"
	UnitTypeLoft      UnitType = "loft"
	UnitTypeDuplex    UnitType = "duplex"

	// Commercial unit types
	UnitTypeRetail     UnitType = "retail"
	UnitTypeOffice     UnitType = "office"
	UnitTypeWarehouse  UnitType = "warehouse"
	UnitTypeCommercial UnitType = "commercial"

	// Utility/ancillary unit types
	UnitTypeParking UnitType = "parking"
	UnitTypeStorage UnitType = "storage"

	// Single-unit property types (for "Everything is a Unit" model)
	UnitTypeWholeProperty UnitType = "whole_property" // Single-family homes, villas
	UnitTypeLand          UnitType = "land"           // Land parcels
	UnitTypeLandParcel    UnitType = "land_parcel"    // Subdivided land plots
	UnitTypeParkingSpace  UnitType = "parking_space"  // Individual parking spots
	UnitTypeStorageUnit   UnitType = "storage_unit"   // Storage facility units
	UnitTypeAgricultural  UnitType = "agricultural"   // Farm/agricultural plots
)

// UnitTypeFromString converts a string to UnitType
func UnitTypeFromString(s string) UnitType {
	switch s {
	case string(UnitTypeApartment):
		return UnitTypeApartment
	case string(UnitTypeStudio):
		return UnitTypeStudio
	case string(UnitTypePenthouse):
		return UnitTypePenthouse
	case string(UnitTypeLoft):
		return UnitTypeLoft
	case string(UnitTypeDuplex):
		return UnitTypeDuplex
	case string(UnitTypeRetail):
		return UnitTypeRetail
	case string(UnitTypeOffice):
		return UnitTypeOffice
	case string(UnitTypeWarehouse):
		return UnitTypeWarehouse
	case string(UnitTypeParking):
		return UnitTypeParking
	case string(UnitTypeStorage):
		return UnitTypeStorage
	case string(UnitTypeCommercial):
		return UnitTypeCommercial
	case string(UnitTypeWholeProperty):
		return UnitTypeWholeProperty
	case string(UnitTypeLand):
		return UnitTypeLand
	case string(UnitTypeLandParcel):
		return UnitTypeLandParcel
	case string(UnitTypeParkingSpace):
		return UnitTypeParkingSpace
	case string(UnitTypeStorageUnit):
		return UnitTypeStorageUnit
	case string(UnitTypeAgricultural):
		return UnitTypeAgricultural
	default:
		return UnitTypeApartment
	}
}

// IsValidUnitType checks if a string is a valid unit type
func IsValidUnitType(s string) bool {
	validTypes := map[string]bool{
		string(UnitTypeApartment):     true,
		string(UnitTypeStudio):        true,
		string(UnitTypePenthouse):     true,
		string(UnitTypeLoft):          true,
		string(UnitTypeDuplex):        true,
		string(UnitTypeRetail):        true,
		string(UnitTypeOffice):        true,
		string(UnitTypeWarehouse):     true,
		string(UnitTypeParking):       true,
		string(UnitTypeStorage):       true,
		string(UnitTypeCommercial):    true,
		string(UnitTypeWholeProperty): true,
		string(UnitTypeLand):          true,
		string(UnitTypeLandParcel):    true,
		string(UnitTypeParkingSpace):  true,
		string(UnitTypeStorageUnit):   true,
		string(UnitTypeAgricultural):  true,
	}
	return validTypes[s]
}

// IsSingleUnitType returns true if this unit type represents a whole property
// (used for auto-created units in the "Everything is a Unit" model)
func IsSingleUnitType(ut UnitType) bool {
	switch ut {
	case UnitTypeWholeProperty, UnitTypeLand, UnitTypeLandParcel, UnitTypeAgricultural:
		return true
	default:
		return false
	}
}

// UnitStatus represents the status of a unit
type UnitStatus string

const (
	UnitStatusAvailable     UnitStatus = "available"
	UnitStatusRented        UnitStatus = "rented"
	UnitStatusOwnerOccupied UnitStatus = "owner_occupied"
	UnitStatusMaintenance   UnitStatus = "maintenance"
	UnitStatusRenovation    UnitStatus = "renovation"
	UnitStatusReserved      UnitStatus = "reserved"
	UnitStatusInactive      UnitStatus = "inactive"
)

// UnitWithProperty is a read model: a unit plus its property's display label,
// used by tenant-wide unit lists (the dashboard portfolio drill-down) so a row
// shows which property it belongs to without a second lookup.
// UnitLeaseSummary is what a units table shows about the lease occupying a unit.
// Balance is the amount the renter owes now (invoices due and unpaid), in minor
// units of Currency.
type UnitLeaseSummary struct {
	LeaseID     domain.ID  `json:"lease_id"`
	LeaseNumber string     `json:"lease_number,omitempty"`
	Status      string     `json:"status,omitempty"`
	RenterID    *domain.ID `json:"renter_id,omitempty"`
	RenterName  string     `json:"renter_name,omitempty"`
	StartDate   time.Time  `json:"start_date"`
	EndDate     time.Time  `json:"end_date"`
	MoveInDate  *time.Time `json:"move_in_date,omitempty"`
	MonthlyRent int64      `json:"monthly_rent"`
	Balance     int64      `json:"balance"`
	Currency    string     `json:"currency,omitempty"`
}

type UnitWithProperty struct {
	Unit
	PropertyName string `json:"property_name"`
	PropertyCode string `json:"property_code"`
}

// UnitStatusFromString converts a string to UnitStatus
func UnitStatusFromString(s string) UnitStatus {
	switch s {
	case string(UnitStatusAvailable):
		return UnitStatusAvailable
	case string(UnitStatusRented):
		return UnitStatusRented
	case string(UnitStatusOwnerOccupied):
		return UnitStatusOwnerOccupied
	case string(UnitStatusMaintenance):
		return UnitStatusMaintenance
	case string(UnitStatusRenovation):
		return UnitStatusRenovation
	case string(UnitStatusReserved):
		return UnitStatusReserved
	case string(UnitStatusInactive):
		return UnitStatusInactive
	default:
		return UnitStatusAvailable
	}
}

// IsValidUnitStatus checks if a string is a valid unit status
func IsValidUnitStatus(s string) bool {
	validStatuses := map[string]bool{
		string(UnitStatusAvailable):     true,
		string(UnitStatusRented):        true,
		string(UnitStatusOwnerOccupied): true,
		string(UnitStatusMaintenance):   true,
		string(UnitStatusRenovation):    true,
		string(UnitStatusReserved):      true,
		string(UnitStatusInactive):      true,
	}
	return validStatuses[s]
}

// Unit represents a rentable unit within a multi-unit property
// Unit is promoted to Aggregate Root to enable event publishing and cross-aggregate coordination
type Unit struct {
	// Core fields from Entity pattern
	ID        domain.ID `json:"id"`
	TenantID  domain.ID `json:"tenant_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Version   int       `json:"version"`

	// Relationship to property
	PropertyID domain.ID `json:"property_id"`

	// Unit identification
	UnitNumber string   `json:"unit_number"`
	UnitType   UnitType `json:"unit_type"`

	// Physical characteristics
	FloorNumber *int     `json:"floor_number,omitempty"`
	TotalArea   *float64 `json:"total_area,omitempty"`
	Bedrooms    int      `json:"bedrooms"`
	Bathrooms   int      `json:"bathrooms"`

	// Status
	Status UnitStatus `json:"status"`

	// CurrentLeaseID names the lease currently occupying the unit. NULL
	// when vacant. MarkOccupied sets it; Vacate / CancelReservation
	// clear it. Added in migration 20260607230730_add_unit_current_lease_id.sql.
	// Lets MarkOccupied tell "same lease re-claiming" (idempotent) from
	// "different lease conflicting" (real error).
	CurrentLeaseID *domain.ID `json:"current_lease_id,omitempty"`

	// CurrentLease summarises the lease in CurrentLeaseID (renter, dates, amount
	// due). Filled on read by the unit service when a reader is wired; never stored.
	CurrentLease *UnitLeaseSummary `json:"current_lease,omitempty"`

	// For condo unit-level ownership (optional)
	OwnerID *domain.ID `json:"owner_id,omitempty"`

	// Additional details
	Furnishing  FurnishingType  `json:"furnishing"`
	MarketRent  *domain.Money   `json:"market_rent,omitempty"`
	Features    json.RawMessage `json:"features,omitempty"`
	Description string          `json:"description,omitempty"`

	// Audit
	CreatedBy domain.ID  `json:"created_by"`
	UpdatedBy *domain.ID `json:"updated_by,omitempty"`

	// Domain events (Aggregate Root capability)
	events []domain.DomainEvent `json:"-"`
}

// TableName returns the database table name
func (Unit) TableName() string {
	return "property.units"
}

// NewUnit creates a new unit
func NewUnit(
	tenantID domain.ID,
	propertyID domain.ID,
	unitNumber string,
	unitType UnitType,
	createdBy domain.ID,
) *Unit {
	now := time.Now()
	return &Unit{
		ID:         domain.NewID(),
		TenantID:   tenantID,
		PropertyID: propertyID,
		UnitNumber: unitNumber,
		UnitType:   unitType,
		Status:     UnitStatusAvailable,
		Furnishing: FurnishingUnfurnished,
		Features:   json.RawMessage("{}"),
		CreatedAt:  now,
		UpdatedAt:  now,
		CreatedBy:  createdBy,
		Version:    0,
	}
}

// Validate validates the unit entity
func (u *Unit) Validate() error {
	if u.TenantID.IsEmpty() {
		return errors.New("tenant_id is required")
	}
	if u.PropertyID.IsEmpty() {
		return errors.New("property_id is required")
	}
	if u.UnitNumber == "" {
		return errors.New("unit_number is required")
	}
	if !IsValidUnitType(string(u.UnitType)) {
		return errors.New("invalid unit_type")
	}
	if !IsValidUnitStatus(string(u.Status)) {
		return errors.New("invalid status")
	}
	if u.Bedrooms < 0 {
		return errors.New("bedrooms cannot be negative")
	}
	if u.Bathrooms < 0 {
		return errors.New("bathrooms cannot be negative")
	}
	if u.TotalArea != nil && *u.TotalArea < 0 {
		return errors.New("total_area cannot be negative")
	}
	return nil
}

// SetStatus updates the unit status
func (u *Unit) SetStatus(status UnitStatus, updatedBy domain.ID) error {
	if !IsValidUnitStatus(string(status)) {
		return errors.New("invalid status")
	}
	u.Status = status
	u.UpdatedBy = &updatedBy
	u.UpdatedAt = time.Now()
	u.Version++
	return nil
}

// MarkAsRented marks the unit as rented
func (u *Unit) MarkAsRented(updatedBy domain.ID) error {
	return u.SetStatus(UnitStatusRented, updatedBy)
}

// MarkAsAvailable marks the unit as available
func (u *Unit) MarkAsAvailable(updatedBy domain.ID) error {
	return u.SetStatus(UnitStatusAvailable, updatedBy)
}

// MarkAsOwnerOccupied marks the unit as owner occupied
func (u *Unit) MarkAsOwnerOccupied(updatedBy domain.ID) error {
	return u.SetStatus(UnitStatusOwnerOccupied, updatedBy)
}

// MarkUnderMaintenance marks the unit as under maintenance
func (u *Unit) MarkUnderMaintenance(updatedBy domain.ID) error {
	return u.SetStatus(UnitStatusMaintenance, updatedBy)
}

// IsAvailable returns true if the unit is available for rent
func (u *Unit) IsAvailable() bool {
	return u.Status == UnitStatusAvailable
}

// IsRented returns true if the unit is currently rented
func (u *Unit) IsRented() bool {
	return u.Status == UnitStatusRented
}

// HasUnitOwner returns true if the unit has its own owner (condo model)
func (u *Unit) HasUnitOwner() bool {
	return u.OwnerID != nil && !u.OwnerID.IsEmpty()
}

// SetOwner sets the unit owner (for condo model)
func (u *Unit) SetOwner(ownerID domain.ID, updatedBy domain.ID) {
	u.OwnerID = &ownerID
	u.UpdatedBy = &updatedBy
	u.UpdatedAt = time.Now()
	u.Version++
}

// Update updates the unit details
func (u *Unit) Update(
	unitNumber string,
	unitType UnitType,
	floorNumber *int,
	totalArea *float64,
	bedrooms int,
	bathrooms int,
	furnishing FurnishingType,
	description string,
	updatedBy domain.ID,
) error {
	if unitNumber == "" {
		return errors.New("unit_number is required")
	}
	if !IsValidUnitType(string(unitType)) {
		return errors.New("invalid unit_type")
	}

	u.UnitNumber = unitNumber
	u.UnitType = unitType
	u.FloorNumber = floorNumber
	u.TotalArea = totalArea
	u.Bedrooms = bedrooms
	u.Bathrooms = bathrooms
	u.Furnishing = furnishing
	u.Description = description
	u.UpdatedBy = &updatedBy
	u.UpdatedAt = time.Now()
	u.Version++

	return nil
}

// IncrementVersion increments the version for optimistic locking
func (u *Unit) IncrementVersion() {
	u.Version++
}

// ============================================================================
// Aggregate Root Event Methods
// ============================================================================

// AddEvent adds a domain event to the unit's event collection
func (u *Unit) AddEvent(event domain.DomainEvent) {
	if u.events == nil {
		u.events = make([]domain.DomainEvent, 0)
	}
	u.events = append(u.events, event)
}

// GetEvents returns all domain events collected by this unit
func (u *Unit) GetEvents() []domain.DomainEvent {
	return u.events
}

// ClearEvents clears all domain events from the unit
func (u *Unit) ClearEvents() {
	u.events = make([]domain.DomainEvent, 0)
}

// ============================================================================
// Guard Methods with State Validation
// ============================================================================

// MarkOccupied marks the unit as occupied by a specific lease.
//
// Truly idempotent for the same lease — re-activation paths can call this
// without a release-then-occupy dance. Rejects when a DIFFERENT lease is
// already in residence (real conflict). Uses CurrentLeaseID (added in
// migration 20260607230730) to tell the two cases apart.
func (u *Unit) MarkOccupied(leaseID domain.ID, updatedBy domain.ID) error {
	if u.Status == UnitStatusRented {
		// Same lease re-claiming → no-op. Different lease → conflict.
		if u.CurrentLeaseID != nil && *u.CurrentLeaseID == leaseID {
			return nil
		}
		if u.CurrentLeaseID != nil {
			return errors.New("cannot mark unit as occupied: already occupied by lease " + u.CurrentLeaseID.String())
		}
		// Rented but CurrentLeaseID is NULL — stale row from before the F8
		// backfill. Adopt this lease as the occupier rather than erroring.
		u.CurrentLeaseID = &leaseID
		u.UpdatedBy = &updatedBy
		u.UpdatedAt = time.Now()
		u.Version++
		return nil
	}

	// Guard: only available or reserved units can transition into rented.
	// Maintenance / unavailable / etc. must go through their proper
	// release-then-occupy flow.
	if u.Status != UnitStatusAvailable && u.Status != UnitStatusReserved {
		return errors.New("cannot mark unit as occupied: current status is " + string(u.Status))
	}

	oldStatus := u.Status
	u.Status = UnitStatusRented
	u.CurrentLeaseID = &leaseID
	u.UpdatedBy = &updatedBy
	u.UpdatedAt = time.Now()
	u.Version++

	// Add domain event for cross-aggregate coordination
	u.AddEvent(NewUnitOccupiedEvent(u.ID, u.PropertyID, u.TenantID, leaseID, updatedBy))
	u.AddEvent(NewUnitStatusChangedEvent(u.ID, u.PropertyID, u.TenantID, string(oldStatus), string(u.Status), &leaseID, "Lease activated", updatedBy))

	return nil
}

// Vacate marks the unit as available after lease termination
// This is a guard method that validates the state transition
func (u *Unit) Vacate(leaseID domain.ID, updatedBy domain.ID) error {
	// Guard: Only rented units can be vacated
	if u.Status != UnitStatusRented {
		return errors.New("cannot vacate unit: current status is " + string(u.Status))
	}

	oldStatus := u.Status
	u.Status = UnitStatusAvailable
	u.CurrentLeaseID = nil
	u.UpdatedBy = &updatedBy
	u.UpdatedAt = time.Now()
	u.Version++

	// Add domain event for cross-aggregate coordination
	u.AddEvent(NewUnitVacatedEvent(u.ID, u.PropertyID, u.TenantID, leaseID, updatedBy))
	u.AddEvent(NewUnitStatusChangedEvent(u.ID, u.PropertyID, u.TenantID, string(oldStatus), string(u.Status), &leaseID, "Lease terminated", updatedBy))

	return nil
}

// Reserve marks the unit as reserved (e.g., for a pending lease)
// This is a guard method that validates the state transition
func (u *Unit) Reserve(leaseID domain.ID, updatedBy domain.ID) error {
	// Guard: Only available units can be reserved
	if u.Status != UnitStatusAvailable {
		return errors.New("cannot reserve unit: current status is " + string(u.Status))
	}

	oldStatus := u.Status
	u.Status = UnitStatusReserved
	u.CurrentLeaseID = &leaseID
	u.UpdatedBy = &updatedBy
	u.UpdatedAt = time.Now()
	u.Version++

	// Add domain event
	u.AddEvent(NewUnitStatusChangedEvent(u.ID, u.PropertyID, u.TenantID, string(oldStatus), string(u.Status), &leaseID, "Reserved for lease", updatedBy))

	return nil
}

// CancelReservation cancels a reservation and makes the unit available again
func (u *Unit) CancelReservation(leaseID domain.ID, updatedBy domain.ID) error {
	// Guard: Only reserved units can have reservations cancelled
	if u.Status != UnitStatusReserved {
		return errors.New("cannot cancel reservation: current status is " + string(u.Status))
	}

	oldStatus := u.Status
	u.Status = UnitStatusAvailable
	u.CurrentLeaseID = nil
	u.UpdatedBy = &updatedBy
	u.UpdatedAt = time.Now()
	u.Version++

	// Add domain event
	u.AddEvent(NewUnitStatusChangedEvent(u.ID, u.PropertyID, u.TenantID, string(oldStatus), string(u.Status), &leaseID, "Reservation cancelled", updatedBy))

	return nil
}

// IsReserved returns true if the unit is currently reserved
func (u *Unit) IsReserved() bool {
	return u.Status == UnitStatusReserved
}

// CanBeOccupied returns true if the unit can be occupied (available or reserved)
func (u *Unit) CanBeOccupied() bool {
	return u.Status == UnitStatusAvailable || u.Status == UnitStatusReserved
}
