package services

import (
	"context"
	"errors"
	"fmt"
	"math"

	propertyDomain "maagi/internal/modules/property/domain"
	"maagi/internal/shared/domain"
)

var (
	ErrUnitNotFound           = errors.New("unit not found")
	ErrUnitAlreadyExists      = errors.New("unit with this number already exists for this property")
	ErrInvalidUnitData        = errors.New("invalid unit data")
	ErrUnauthorizedUnitAccess = errors.New("unauthorized access to unit")
	ErrPropertyNotMultiUnit   = errors.New("property is not a multi-unit property")
)

// UnitService handles business logic for unit operations
type UnitService struct {
	leaseSummaries UnitLeaseSummaryReader // nil: units carry no current_lease summary
	unitRepo       propertyDomain.UnitRepository
	propertyRepo   interface {
		FindByID(ctx context.Context, id domain.ID) (*propertyDomain.Property, error)
		Update(ctx context.Context, property *propertyDomain.Property) error
	}
}

// UnitLeaseSummaryReader reads the summary of leases (renter name, dates, amount
// due) for the units that are occupied. Consumer-owned port: the adapter lives
// in bootstrap, so the property module imports nothing from rental or financial.
// Leases it cannot summarise are left out of the result.
type UnitLeaseSummaryReader interface {
	LeaseSummaries(ctx context.Context, tenantID domain.ID, leaseIDs []domain.ID) (map[domain.ID]propertyDomain.UnitLeaseSummary, error)
}

// WithLeaseSummaries wires the current-lease summary on units.
func (s *UnitService) WithLeaseSummaries(r UnitLeaseSummaryReader) *UnitService {
	s.leaseSummaries = r
	return s
}

// attachLeaseSummaries fills CurrentLease on every unit with a CurrentLeaseID.
// Best-effort: a failing reader leaves the units as they are.
func (s *UnitService) attachLeaseSummaries(ctx context.Context, tenantID domain.ID, units []*propertyDomain.Unit) {
	if s.leaseSummaries == nil {
		return
	}
	var ids []domain.ID
	for _, u := range units {
		if u != nil && u.CurrentLeaseID != nil && !u.CurrentLeaseID.IsEmpty() {
			ids = append(ids, *u.CurrentLeaseID)
		}
	}
	if len(ids) == 0 {
		return
	}
	found, err := s.leaseSummaries.LeaseSummaries(ctx, tenantID, ids)
	if err != nil {
		return
	}
	for _, u := range units {
		if u == nil || u.CurrentLeaseID == nil {
			continue
		}
		if sum, ok := found[*u.CurrentLeaseID]; ok {
			sum := sum
			u.CurrentLease = &sum
		}
	}
}

func unitPtrs(units []propertyDomain.Unit) []*propertyDomain.Unit {
	out := make([]*propertyDomain.Unit, len(units))
	for i := range units {
		out[i] = &units[i]
	}
	return out
}

// Request/Response DTOs for Units
type CreateUnitRequest struct {
	UnitNumber  string                        `json:"unit_number" binding:"required"`
	UnitType    propertyDomain.UnitType       `json:"unit_type" binding:"required"`
	FloorNumber *int                          `json:"floor_number,omitempty"`
	TotalArea   *float64                      `json:"total_area,omitempty"`
	Bedrooms    int                           `json:"bedrooms"`
	Bathrooms   int                           `json:"bathrooms"`
	Furnishing  propertyDomain.FurnishingType `json:"furnishing,omitempty"`
	Description string                        `json:"description,omitempty"`
	OwnerID     *domain.ID                    `json:"owner_id,omitempty"` // For condo model where units have individual owners
	MarketRent  *domain.Money                 `json:"market_rent,omitempty"`
}

type UpdateUnitRequest struct {
	UnitNumber  *string                        `json:"unit_number,omitempty"`
	UnitType    *propertyDomain.UnitType       `json:"unit_type,omitempty"`
	FloorNumber *int                           `json:"floor_number,omitempty"`
	TotalArea   *float64                       `json:"total_area,omitempty"`
	Bedrooms    *int                           `json:"bedrooms,omitempty"`
	Bathrooms   *int                           `json:"bathrooms,omitempty"`
	Furnishing  *propertyDomain.FurnishingType `json:"furnishing,omitempty"`
	Description *string                        `json:"description,omitempty"`
	OwnerID     *domain.ID                     `json:"owner_id,omitempty"`
	MarketRent  *domain.Money                  `json:"market_rent,omitempty"`
}

type UpdateUnitStatusRequest struct {
	Status propertyDomain.UnitStatus `json:"status" binding:"required"`
}

type UnitResponse struct {
	Unit *propertyDomain.Unit `json:"unit"`
}

type UnitsResponse struct {
	Units    []propertyDomain.Unit `json:"units"`
	Total    int64                 `json:"total"`
	Page     int                   `json:"page"`
	PageSize int                   `json:"page_size"`
}

// BulkCreateUnitsRequest represents a request to create multiple units at once
type BulkCreateUnitsRequest struct {
	Units []CreateUnitRequest `json:"units" binding:"required,min=1,max=100"`
}

// BulkCreateUnitsResponse represents the result of a bulk unit creation
type BulkCreateUnitsResponse struct {
	Created      []propertyDomain.Unit `json:"created"`
	Failed       []BulkUnitError       `json:"failed,omitempty"`
	TotalCount   int                   `json:"total_count"`
	SuccessCount int                   `json:"success_count"`
	FailedCount  int                   `json:"failed_count"`
}

// BulkUnitError represents an error for a specific unit in bulk creation
type BulkUnitError struct {
	Index      int    `json:"index"`
	UnitNumber string `json:"unit_number"`
	Error      string `json:"error"`
}

// NewUnitService creates a new unit service instance
func NewUnitService(unitRepo propertyDomain.UnitRepository, propertyRepo interface {
	FindByID(ctx context.Context, id domain.ID) (*propertyDomain.Property, error)
	Update(ctx context.Context, property *propertyDomain.Property) error
}) *UnitService {
	return &UnitService{
		unitRepo:     unitRepo,
		propertyRepo: propertyRepo,
	}
}

// CreateUnit creates a new unit for a property
func (s *UnitService) CreateUnit(ctx context.Context, propertyID domain.ID, req CreateUnitRequest, createdBy, tenantID domain.ID) (*UnitResponse, error) {
	// Verify property exists and belongs to tenant
	property, err := s.propertyRepo.FindByID(ctx, propertyID)
	if err != nil {
		return nil, ErrPropertyNotFound
	}

	if property.TenantID != tenantID {
		return nil, ErrUnauthorizedUnitAccess
	}

	// Check if unit number already exists for this property
	exists, err := s.unitRepo.ExistsByPropertyAndNumber(ctx, propertyID, req.UnitNumber)
	if err != nil {
		return nil, fmt.Errorf("failed to check unit existence: %w", err)
	}
	if exists {
		return nil, ErrUnitAlreadyExists
	}

	// Create the unit (note: NewUnit signature is tenantID, propertyID, unitNumber, unitType, createdBy)
	unit := propertyDomain.NewUnit(tenantID, propertyID, req.UnitNumber, req.UnitType, createdBy)

	// Set optional fields
	unit.FloorNumber = req.FloorNumber
	unit.TotalArea = req.TotalArea
	unit.Bedrooms = req.Bedrooms
	unit.Bathrooms = req.Bathrooms
	unit.Description = req.Description
	unit.OwnerID = req.OwnerID
	unit.MarketRent = req.MarketRent
	if req.Furnishing != "" {
		unit.Furnishing = req.Furnishing
	}

	// Validate the unit
	if err := unit.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidUnitData, err)
	}

	// Save the unit
	if err := s.unitRepo.Save(ctx, unit); err != nil {
		return nil, fmt.Errorf("failed to save unit: %w", err)
	}

	// Update property to mark as multi-unit if not already
	if !property.IsMultiUnit {
		property.IsMultiUnit = true
		totalUnits := 1
		property.TotalUnits = &totalUnits
		if err := s.propertyRepo.Update(ctx, property); err != nil {
			// Log error but don't fail - unit was created successfully
			fmt.Printf("Warning: Failed to update property multi-unit status: %v\n", err)
		}
	} else {
		// Increment total units count
		count, err := s.unitRepo.CountByPropertyID(ctx, propertyID)
		if err == nil {
			countInt := int(count)
			property.TotalUnits = &countInt
			if err := s.propertyRepo.Update(ctx, property); err != nil {
				fmt.Printf("Warning: Failed to update property total units: %v\n", err)
			}
		}
	}

	return &UnitResponse{Unit: unit}, nil
}

// GetUnit retrieves a unit by ID
func (s *UnitService) GetUnit(ctx context.Context, unitID, tenantID domain.ID) (*UnitResponse, error) {
	unit, err := s.unitRepo.FindByID(ctx, unitID)
	if err != nil {
		return nil, ErrUnitNotFound
	}

	// Verify tenant access
	if unit.TenantID != tenantID {
		return nil, ErrUnauthorizedUnitAccess
	}

	s.attachLeaseSummaries(ctx, tenantID, []*propertyDomain.Unit{unit})
	return &UnitResponse{Unit: unit}, nil
}

// GetUnitsByProperty retrieves all units for a property
func (s *UnitService) GetUnitsByProperty(ctx context.Context, propertyID, tenantID domain.ID) (*UnitsResponse, error) {
	// Verify property exists and belongs to tenant
	property, err := s.propertyRepo.FindByID(ctx, propertyID)
	if err != nil {
		return nil, ErrPropertyNotFound
	}

	if property.TenantID != tenantID {
		return nil, ErrUnauthorizedUnitAccess
	}

	units, err := s.unitRepo.FindByPropertyID(ctx, propertyID)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve units: %w", err)
	}
	s.attachLeaseSummaries(ctx, tenantID, unitPtrs(units))

	return &UnitsResponse{
		Units:    units,
		Total:    int64(len(units)),
		Page:     1,
		PageSize: len(units),
	}, nil
}

// GetUnitsByPropertyAndStatus retrieves a property's units filtered by status
// (e.g. available, reserved). Generalizes the former GetAvailableUnits — callers
// pass the status via the `?status=` query param on GET /properties/:id/units.
func (s *UnitService) GetUnitsByPropertyAndStatus(ctx context.Context, propertyID, tenantID domain.ID, status propertyDomain.UnitStatus) (*UnitsResponse, error) {
	// Verify property exists and belongs to tenant
	property, err := s.propertyRepo.FindByID(ctx, propertyID)
	if err != nil {
		return nil, ErrPropertyNotFound
	}

	if property.TenantID != tenantID {
		return nil, ErrUnauthorizedUnitAccess
	}

	units, err := s.unitRepo.FindByStatus(ctx, propertyID, status)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve units by status: %w", err)
	}
	s.attachLeaseSummaries(ctx, tenantID, unitPtrs(units))

	return &UnitsResponse{
		Units:    units,
		Total:    int64(len(units)),
		Page:     1,
		PageSize: len(units),
	}, nil
}

// GetUnitsByTenantAndStatus lists a page of a tenant's managed units with a
// given status (each enriched with its property label), plus the total matching
// count — backs the dashboard portfolio drill-down. page is 1-based.
func (s *UnitService) GetUnitsByTenantAndStatus(ctx context.Context, tenantID domain.ID, status propertyDomain.UnitStatus, page, pageSize int) ([]propertyDomain.UnitWithProperty, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	if pageSize > 200 {
		pageSize = 200
	}
	offset := (page - 1) * pageSize

	items, total, err := s.unitRepo.ListManagedByTenantIDAndStatusPaged(ctx, tenantID, status, pageSize, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to retrieve tenant units by status: %w", err)
	}
	ptrs := make([]*propertyDomain.Unit, len(items))
	for i := range items {
		ptrs[i] = &items[i].Unit
	}
	s.attachLeaseSummaries(ctx, tenantID, ptrs)
	return items, total, nil
}

// GetUnitsByOwner retrieves all units owned by a specific owner (for condo model)
func (s *UnitService) GetUnitsByOwner(ctx context.Context, ownerID, tenantID domain.ID) (*UnitsResponse, error) {
	units, err := s.unitRepo.FindByOwnerID(ctx, ownerID)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve units by owner: %w", err)
	}

	// Filter by tenant
	var filteredUnits []propertyDomain.Unit
	for _, unit := range units {
		if unit.TenantID == tenantID {
			filteredUnits = append(filteredUnits, unit)
		}
	}

	return &UnitsResponse{
		Units:    filteredUnits,
		Total:    int64(len(filteredUnits)),
		Page:     1,
		PageSize: len(filteredUnits),
	}, nil
}

// UpdateUnit updates an existing unit
func (s *UnitService) UpdateUnit(ctx context.Context, unitID domain.ID, req UpdateUnitRequest, updatedBy, tenantID domain.ID) (*UnitResponse, error) {
	unit, err := s.unitRepo.FindByID(ctx, unitID)
	if err != nil {
		return nil, ErrUnitNotFound
	}

	// Verify tenant access
	if unit.TenantID != tenantID {
		return nil, ErrUnauthorizedUnitAccess
	}

	// Check if unit number change would create a duplicate
	if req.UnitNumber != nil && *req.UnitNumber != unit.UnitNumber {
		exists, err := s.unitRepo.ExistsByPropertyAndNumber(ctx, unit.PropertyID, *req.UnitNumber)
		if err != nil {
			return nil, fmt.Errorf("failed to check unit existence: %w", err)
		}
		if exists {
			return nil, ErrUnitAlreadyExists
		}
		unit.UnitNumber = *req.UnitNumber
	}

	// Update fields if provided
	if req.UnitType != nil {
		unit.UnitType = *req.UnitType
	}
	if req.FloorNumber != nil {
		unit.FloorNumber = req.FloorNumber
	}
	if req.TotalArea != nil {
		unit.TotalArea = req.TotalArea
	}
	if req.Bedrooms != nil {
		unit.Bedrooms = *req.Bedrooms
	}
	if req.Bathrooms != nil {
		unit.Bathrooms = *req.Bathrooms
	}
	if req.Furnishing != nil {
		unit.Furnishing = *req.Furnishing
	}
	if req.Description != nil {
		unit.Description = *req.Description
	}
	if req.OwnerID != nil {
		unit.OwnerID = req.OwnerID
	}
	if req.MarketRent != nil {
		unit.MarketRent = req.MarketRent
	}

	// Update metadata
	unit.UpdatedBy = &updatedBy

	// Validate
	if err := unit.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidUnitData, err)
	}

	// Save
	if err := s.unitRepo.Save(ctx, unit); err != nil {
		return nil, fmt.Errorf("failed to update unit: %w", err)
	}

	return &UnitResponse{Unit: unit}, nil
}

// UpdateUnitStatus updates the status of a unit
func (s *UnitService) UpdateUnitStatus(ctx context.Context, unitID domain.ID, status propertyDomain.UnitStatus, updatedBy, tenantID domain.ID) (*UnitResponse, error) {
	unit, err := s.unitRepo.FindByID(ctx, unitID)
	if err != nil {
		return nil, ErrUnitNotFound
	}

	// Verify tenant access
	if unit.TenantID != tenantID {
		return nil, ErrUnauthorizedUnitAccess
	}

	// Update status using repository method
	if err := s.unitRepo.UpdateStatus(ctx, unitID, status, updatedBy); err != nil {
		return nil, fmt.Errorf("failed to update unit status: %w", err)
	}

	// Fetch updated unit
	unit, err = s.unitRepo.FindByID(ctx, unitID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch updated unit: %w", err)
	}

	return &UnitResponse{Unit: unit}, nil
}

// DeleteUnit deletes a unit
func (s *UnitService) DeleteUnit(ctx context.Context, unitID, deletedBy, tenantID domain.ID) error {
	unit, err := s.unitRepo.FindByID(ctx, unitID)
	if err != nil {
		return ErrUnitNotFound
	}

	// Verify tenant access
	if unit.TenantID != tenantID {
		return ErrUnauthorizedUnitAccess
	}

	// Check if unit is rented - cannot delete rented units
	if unit.Status == propertyDomain.UnitStatusRented {
		return errors.New("cannot delete a rented unit")
	}

	propertyID := unit.PropertyID

	// Delete the unit
	if err := s.unitRepo.Delete(ctx, unitID); err != nil {
		return fmt.Errorf("failed to delete unit: %w", err)
	}

	// Update property's total units count
	count, err := s.unitRepo.CountByPropertyID(ctx, propertyID)
	if err == nil {
		property, propErr := s.propertyRepo.FindByID(ctx, propertyID)
		if propErr == nil {
			countInt := int(count)
			property.TotalUnits = &countInt
			if count == 0 {
				property.IsMultiUnit = false
			}
			if err := s.propertyRepo.Update(ctx, property); err != nil {
				fmt.Printf("Warning: Failed to update property total units: %v\n", err)
			}
		}
	}

	return nil
}

// GetUnitByPropertyAndNumber retrieves a unit by property ID and unit number
func (s *UnitService) GetUnitByPropertyAndNumber(ctx context.Context, propertyID domain.ID, unitNumber string, tenantID domain.ID) (*UnitResponse, error) {
	// Verify property exists and belongs to tenant
	property, err := s.propertyRepo.FindByID(ctx, propertyID)
	if err != nil {
		return nil, ErrPropertyNotFound
	}

	if property.TenantID != tenantID {
		return nil, ErrUnauthorizedUnitAccess
	}

	unit, err := s.unitRepo.FindByPropertyAndNumber(ctx, propertyID, unitNumber)
	if err != nil {
		return nil, ErrUnitNotFound
	}

	return &UnitResponse{Unit: unit}, nil
}

// CreateBulkUnits creates multiple units for a property in a single operation
func (s *UnitService) CreateBulkUnits(ctx context.Context, propertyID domain.ID, req BulkCreateUnitsRequest, createdBy, tenantID domain.ID) (*BulkCreateUnitsResponse, error) {
	// Verify property exists and belongs to tenant
	property, err := s.propertyRepo.FindByID(ctx, propertyID)
	if err != nil {
		return nil, ErrPropertyNotFound
	}

	if property.TenantID != tenantID {
		return nil, ErrUnauthorizedUnitAccess
	}

	response := &BulkCreateUnitsResponse{
		Created:    []propertyDomain.Unit{},
		Failed:     []BulkUnitError{},
		TotalCount: len(req.Units),
	}

	// Process each unit
	for i, unitReq := range req.Units {
		// Check if unit number already exists for this property
		exists, err := s.unitRepo.ExistsByPropertyAndNumber(ctx, propertyID, unitReq.UnitNumber)
		if err != nil {
			response.Failed = append(response.Failed, BulkUnitError{
				Index:      i,
				UnitNumber: unitReq.UnitNumber,
				Error:      fmt.Sprintf("failed to check unit existence: %v", err),
			})
			continue
		}
		if exists {
			response.Failed = append(response.Failed, BulkUnitError{
				Index:      i,
				UnitNumber: unitReq.UnitNumber,
				Error:      "unit with this number already exists for this property",
			})
			continue
		}

		// Create the unit
		unit := propertyDomain.NewUnit(tenantID, propertyID, unitReq.UnitNumber, unitReq.UnitType, createdBy)

		// Set optional fields
		unit.FloorNumber = unitReq.FloorNumber
		unit.TotalArea = unitReq.TotalArea
		unit.Bedrooms = unitReq.Bedrooms
		unit.Bathrooms = unitReq.Bathrooms
		unit.Description = unitReq.Description
		unit.OwnerID = unitReq.OwnerID
		unit.MarketRent = unitReq.MarketRent
		if unitReq.Furnishing != "" {
			unit.Furnishing = unitReq.Furnishing
		}

		// Validate the unit
		if err := unit.Validate(); err != nil {
			response.Failed = append(response.Failed, BulkUnitError{
				Index:      i,
				UnitNumber: unitReq.UnitNumber,
				Error:      fmt.Sprintf("invalid unit data: %v", err),
			})
			continue
		}

		// Save the unit
		if err := s.unitRepo.Save(ctx, unit); err != nil {
			response.Failed = append(response.Failed, BulkUnitError{
				Index:      i,
				UnitNumber: unitReq.UnitNumber,
				Error:      fmt.Sprintf("failed to save unit: %v", err),
			})
			continue
		}

		response.Created = append(response.Created, *unit)
	}

	response.SuccessCount = len(response.Created)
	response.FailedCount = len(response.Failed)

	// Update property to mark as multi-unit if units were created
	if response.SuccessCount > 0 {
		property.IsMultiUnit = true
		count, err := s.unitRepo.CountByPropertyID(ctx, propertyID)
		if err == nil {
			countInt := int(count)
			property.TotalUnits = &countInt
		}
		if err := s.propertyRepo.Update(ctx, property); err != nil {
			fmt.Printf("Warning: Failed to update property multi-unit status: %v\n", err)
		}
	}

	return response, nil
}

// GetUnitStatistics returns statistics for units of a property
func (s *UnitService) GetUnitStatistics(ctx context.Context, propertyID, tenantID domain.ID) (map[string]interface{}, error) {
	// Verify property exists and belongs to tenant
	property, err := s.propertyRepo.FindByID(ctx, propertyID)
	if err != nil {
		return nil, ErrPropertyNotFound
	}

	if property.TenantID != tenantID {
		return nil, ErrUnauthorizedUnitAccess
	}

	totalCount, err := s.unitRepo.CountByPropertyID(ctx, propertyID)
	if err != nil {
		return nil, fmt.Errorf("failed to count units: %w", err)
	}

	// Count each status: a unit under maintenance or reserved is not rented.
	counts := make(map[propertyDomain.UnitStatus]int64, 7)
	for _, status := range []propertyDomain.UnitStatus{
		propertyDomain.UnitStatusAvailable, propertyDomain.UnitStatusRented,
		propertyDomain.UnitStatusOwnerOccupied, propertyDomain.UnitStatusMaintenance,
		propertyDomain.UnitStatusRenovation, propertyDomain.UnitStatusReserved,
		propertyDomain.UnitStatusInactive,
	} {
		n, err := s.unitRepo.CountByPropertyIDAndStatus(ctx, propertyID, status)
		if err != nil {
			return nil, fmt.Errorf("failed to count %s units: %w", status, err)
		}
		counts[status] = n
	}

	// Occupancy = rented units out of the units the agency can let: inactive and
	// owner-occupied units are not lettable. A number (percent), not a string.
	lettable := totalCount - counts[propertyDomain.UnitStatusInactive] - counts[propertyDomain.UnitStatusOwnerOccupied]
	occupancyRate := float64(0)
	if lettable > 0 {
		occupancyRate = math.Round(float64(counts[propertyDomain.UnitStatusRented])/float64(lettable)*1000) / 10
	}

	return map[string]interface{}{
		"property_id":          propertyID.String(),
		"total_units":          totalCount,
		"available_units":      counts[propertyDomain.UnitStatusAvailable],
		"rented_units":         counts[propertyDomain.UnitStatusRented],
		"owner_occupied_units": counts[propertyDomain.UnitStatusOwnerOccupied],
		"maintenance_units":    counts[propertyDomain.UnitStatusMaintenance],
		"renovation_units":     counts[propertyDomain.UnitStatusRenovation],
		"reserved_units":       counts[propertyDomain.UnitStatusReserved],
		"inactive_units":       counts[propertyDomain.UnitStatusInactive],
		"occupancy_rate":       occupancyRate,
	}, nil
}
