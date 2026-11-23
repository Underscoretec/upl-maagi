package services

import (
	"context"
	"errors"
	"fmt"
	"strings"

	maintenanceDomain "maagi/internal/modules/maintenance/domain"
	"maagi/internal/shared/domain"
)

// renter_maintenance_service.go — renter-portal facade over MaintenanceRequestService.
//
// Security model: the renter's identity comes ONLY from the authenticated
// principal (tenantID + userID passed by the handler from the auth context).
// The renter's visibility ("own scope") is derived server-side:
//
//	requests whose requestor_id is the renter's user id OR renter profile id,
//	OR whose unit_id is the unit of one of the renter's ACTIVE or PENDING leases.
//
// It is deliberately NOT property-wide: other flats of the same building are
// never visible. Creation requires an ACTIVE lease on the property (a pending
// lease has not started, so it cannot raise repairs) and, when a unit is
// given/resolved, that unit must be the lease's unit.

var (
	// ErrRenterNotLinked — the authenticated user has no renter profile.
	ErrRenterNotLinked = errors.New("no renter profile linked to this user")
	// ErrNotYourUnit — the property/unit is not covered by the renter's active lease.
	ErrNotYourUnit = errors.New("property or unit is not covered by your active lease")
	// ErrUnitRequired — several leased units on the property; the renter must pick one.
	ErrUnitRequired = errors.New("unit_id is required: several units are leased on this property")
	// ErrRatingNotAllowed — a rating can only be given on a completed request.
	ErrRatingNotAllowed = errors.New("satisfaction rating can only be set for completed requests")
)

// Lease statuses the scope reads (string-typed: the port is rental-agnostic).
const (
	RenterLeaseStatusActive  = "active"
	RenterLeaseStatusPending = "pending"
)

// RenterIdentity is the renter profile resolved for an authenticated user.
type RenterIdentity struct {
	ProfileID domain.ID
	Name      string
	Email     string
	Phone     string
}

// RenterLeaseUnit is one lease of the renter as seen by the maintenance module.
// UnitID is nil for single-unit properties whose lease carries no unit.
type RenterLeaseUnit struct {
	LeaseID    domain.ID
	PropertyID domain.ID
	UnitID     *domain.ID
	Status     string // RenterLeaseStatusActive | RenterLeaseStatusPending
}

// RenterScope is the consumer-owned port to the rental module (implemented by an
// adapter in the bootstrap wiring layer; maintenance never imports rental).
type RenterScope interface {
	// ResolveRenter maps an authenticated user to their renter profile.
	// Returns ErrRenterNotLinked when none exists.
	ResolveRenter(ctx context.Context, tenantID, userID domain.ID) (*RenterIdentity, error)
	// LeaseUnits returns the renter's active and pending leases.
	LeaseUnits(ctx context.Context, tenantID, renterProfileID domain.ID) ([]RenterLeaseUnit, error)
}

// RenterMaintenanceService serves the renter portal's maintenance endpoints.
type RenterMaintenanceService struct {
	requests *MaintenanceRequestService
	scope    RenterScope
}

// NewRenterMaintenanceService builds the renter-scoped facade.
func NewRenterMaintenanceService(requests *MaintenanceRequestService, scope RenterScope) *RenterMaintenanceService {
	return &RenterMaintenanceService{requests: requests, scope: scope}
}

// RenterMaintenanceList is a page of the renter's own requests.
type RenterMaintenanceList struct {
	Items      []*MaintenanceRequestResponse
	Total      int
	Page       int
	Limit      int
	TotalPages int
}

// ownScope is the resolved visibility of one renter.
type ownScope struct {
	identity     *RenterIdentity
	requestorIDs []domain.ID
	unitIDs      []domain.ID
	leases       []RenterLeaseUnit
}

func (o *ownScope) owns(r *maintenanceDomain.MaintenanceRequest) bool {
	if r == nil {
		return false
	}
	for _, id := range o.requestorIDs {
		if r.RequestorID == id {
			return true
		}
	}
	if r.UnitID != nil && !r.UnitID.IsEmpty() {
		for _, id := range o.unitIDs {
			if *r.UnitID == id {
				return true
			}
		}
	}
	return false
}

func (s *RenterMaintenanceService) resolveScope(ctx context.Context, tenantID, userID domain.ID) (*ownScope, error) {
	identity, err := s.scope.ResolveRenter(ctx, tenantID, userID)
	if err != nil {
		return nil, err
	}
	if identity == nil {
		return nil, ErrRenterNotLinked
	}
	leases, err := s.scope.LeaseUnits(ctx, tenantID, identity.ProfileID)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve renter leases: %w", err)
	}
	sc := &ownScope{
		identity:     identity,
		requestorIDs: []domain.ID{userID, identity.ProfileID},
		unitIDs:      make([]domain.ID, 0, len(leases)),
		leases:       leases,
	}
	for _, l := range leases {
		if l.UnitID != nil && !l.UnitID.IsEmpty() {
			sc.unitIDs = append(sc.unitIDs, *l.UnitID)
		}
	}
	return sc, nil
}

// List returns the renter's own requests, newest first.
func (s *RenterMaintenanceService) List(ctx context.Context, tenantID, userID domain.ID, statusCSV string, page, limit int) (*RenterMaintenanceList, error) {
	sc, err := s.resolveScope(ctx, tenantID, userID)
	if err != nil {
		return nil, err
	}
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	criteria := maintenanceDomain.MaintenanceRequestSearchCriteria{
		TenantID:          tenantID,
		ScopeRequestorIDs: sc.requestorIDs,
		ScopeUnitIDs:      sc.unitIDs,
		Offset:            (page - 1) * limit,
		Limit:             limit,
		SortBy:            "requested_at",
		SortOrder:         "desc",
	}
	if statusCSV != "" {
		var statuses []maintenanceDomain.MaintenanceRequestStatus
		for _, st := range strings.Split(statusCSV, ",") {
			if st = strings.TrimSpace(st); st != "" {
				statuses = append(statuses, maintenanceDomain.MaintenanceRequestStatus(st))
			}
		}
		switch len(statuses) {
		case 0:
		case 1:
			criteria.Status = &statuses[0]
		default:
			criteria.Statuses = statuses
		}
	}

	items, err := s.requests.SearchMaintenanceRequests(ctx, criteria)
	if err != nil {
		return nil, err
	}
	total, err := s.requests.SearchCountMaintenanceRequests(ctx, criteria)
	if err != nil {
		return nil, err
	}
	totalPages := (int(total) + limit - 1) / limit
	if totalPages < 1 {
		totalPages = 1
	}
	return &RenterMaintenanceList{Items: items, Total: int(total), Page: page, Limit: limit, TotalPages: totalPages}, nil
}

// getOwned loads a request and enforces own scope. A request outside the scope
// is reported as not found so its existence is never revealed.
func (s *RenterMaintenanceService) getOwned(ctx context.Context, tenantID, userID, requestID domain.ID) (*MaintenanceRequestResponse, error) {
	sc, err := s.resolveScope(ctx, tenantID, userID)
	if err != nil {
		return nil, err
	}
	resp, err := s.requests.GetMaintenanceRequest(ctx, requestID, tenantID)
	if err != nil {
		return nil, err
	}
	if resp == nil || !sc.owns(resp.MaintenanceRequest) {
		return nil, ErrMaintenanceRequestNotFound
	}
	return resp, nil
}

// Get returns one request within the renter's own scope.
func (s *RenterMaintenanceService) Get(ctx context.Context, tenantID, userID, requestID domain.ID) (*MaintenanceRequestResponse, error) {
	return s.getOwned(ctx, tenantID, userID, requestID)
}

// Cancel cancels an own request. A request that can no longer be cancelled
// yields ErrInvalidMaintenanceRequestTransition.
func (s *RenterMaintenanceService) Cancel(ctx context.Context, tenantID, userID, requestID domain.ID, reason string) (*MaintenanceRequestResponse, error) {
	resp, err := s.getOwned(ctx, tenantID, userID, requestID)
	if err != nil {
		return nil, err
	}
	if !resp.MaintenanceRequest.CanBeCancelled() {
		return nil, fmt.Errorf("%w: request is %s", ErrInvalidMaintenanceRequestTransition, resp.Status)
	}
	if strings.TrimSpace(reason) == "" {
		reason = "Cancelled by renter"
	}
	if _, err := s.requests.CancelMaintenanceRequest(ctx, requestID, reason, tenantID); err != nil {
		return nil, err
	}
	// Re-read so the response carries the property/unit enrichment.
	return s.requests.GetMaintenanceRequest(ctx, requestID, tenantID)
}

// Rate records the renter's satisfaction on an own, completed request.
func (s *RenterMaintenanceService) Rate(ctx context.Context, tenantID, userID, requestID domain.ID, req *SetSatisfactionRatingRequest) (*MaintenanceRequestResponse, error) {
	resp, err := s.getOwned(ctx, tenantID, userID, requestID)
	if err != nil {
		return nil, err
	}
	if resp.Status != maintenanceDomain.MaintenanceRequestStatusCompleted {
		return nil, ErrRatingNotAllowed
	}
	if req.Rating < 1 || req.Rating > 5 {
		return nil, fmt.Errorf("%w: rating must be between 1 and 5", ErrInvalidRatingData)
	}
	if _, err := s.requests.SetSatisfactionRating(ctx, requestID, req, tenantID); err != nil {
		return nil, err
	}
	return s.requests.GetMaintenanceRequest(ctx, requestID, tenantID)
}

// Create files a request on behalf of the renter. requestor_id/requestor_type
// are forced from the authenticated principal; every client-supplied value for
// them (and for approval/warranty/recurrence internals) is discarded.
func (s *RenterMaintenanceService) Create(ctx context.Context, tenantID, userID domain.ID, req *CreateMaintenanceRequestRequest) (*MaintenanceRequestResponse, error) {
	if req == nil || req.PropertyID.IsEmpty() {
		return nil, fmt.Errorf("%w: property_id is required", ErrInvalidMaintenanceRequestData)
	}
	sc, err := s.resolveScope(ctx, tenantID, userID)
	if err != nil {
		return nil, err
	}

	// Active leases of this renter on the requested property.
	var onProperty []RenterLeaseUnit
	for _, l := range sc.leases {
		if l.Status == RenterLeaseStatusActive && l.PropertyID == req.PropertyID {
			onProperty = append(onProperty, l)
		}
	}
	if len(onProperty) == 0 {
		return nil, ErrNotYourUnit
	}

	if req.UnitID != nil && req.UnitID.IsEmpty() {
		req.UnitID = nil
	}
	if req.UnitID != nil {
		match := false
		for _, l := range onProperty {
			if l.UnitID != nil && *l.UnitID == *req.UnitID {
				match = true
				break
			}
		}
		if !match {
			return nil, ErrNotYourUnit
		}
	} else {
		// Resolve the unit from the lease(s) when unambiguous.
		var units []domain.ID
		seen := map[domain.ID]bool{}
		for _, l := range onProperty {
			if l.UnitID != nil && !l.UnitID.IsEmpty() && !seen[*l.UnitID] {
				seen[*l.UnitID] = true
				units = append(units, *l.UnitID)
			}
		}
		switch len(units) {
		case 0: // single-unit property: the request stays property-level
		case 1:
			u := units[0]
			req.UnitID = &u
		default:
			return nil, ErrUnitRequired
		}
	}

	// Forced identity + sanitized internals.
	req.RequestorID = userID
	req.RequestorType = maintenanceDomain.RequestorTypeTenant
	req.CostAllocation = ""
	req.IsWarrantyClaim = false
	req.OriginalWorkOrderID = nil
	req.IsRecurring = false
	req.RecurrencePattern = nil

	// Contact defaults from the renter profile.
	if strings.TrimSpace(req.ContactInfo.Name) == "" {
		req.ContactInfo.Name = sc.identity.Name
	}
	if strings.TrimSpace(req.ContactInfo.Email) == "" {
		req.ContactInfo.Email = sc.identity.Email
	}
	if strings.TrimSpace(req.ContactInfo.Phone) == "" {
		req.ContactInfo.Phone = sc.identity.Phone
	}
	if req.ContactInfo.PreferredContact == "" {
		req.ContactInfo.PreferredContact = maintenanceDomain.ContactMethodEmail
	}

	created, err := s.requests.CreateMaintenanceRequest(ctx, req, tenantID)
	if err != nil {
		return nil, err
	}
	// Re-read so the response carries stored values (requested_at, request number)
	// and the property/unit enrichment; fall back to the create response.
	if full, gerr := s.requests.GetMaintenanceRequest(ctx, created.ID, tenantID); gerr == nil && full != nil {
		full.WorkOrder = created.WorkOrder
		return full, nil
	}
	return created, nil
}
