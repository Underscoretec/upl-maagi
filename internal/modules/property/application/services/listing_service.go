package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"maagi/internal/modules/property/application/interfaces"
	propertyDomain "maagi/internal/modules/property/domain"
	"maagi/internal/shared/domain"
)

var (
	ErrListingNotFound        = errors.New("listing not found")
	ErrListingAlreadyExists   = errors.New("listing already exists")
	ErrInvalidListingData     = errors.New("invalid listing data")
	ErrUnauthorizedListing    = errors.New("unauthorized access to listing")
	ErrListingCannotBeDeleted = errors.New("listing cannot be deleted")
)

// Helper function to convert slice to json.RawMessage
func sliceToJSON(slice []string) json.RawMessage {
	if slice == nil {
		return json.RawMessage([]byte("[]"))
	}
	data, _ := json.Marshal(slice)
	return json.RawMessage(data)
}

// Helper function to convert ViewingRules request to domain ViewingRules
func convertViewingRules(vr propertyDomain.ViewingRules) propertyDomain.ViewingRules {
	// ViewingDays is already json.RawMessage in the domain model
	// but coming from request it might be a []string
	// We need to handle this conversion properly
	return vr
}

type ListingService struct {
	propertyRepo      interfaces.PropertyRepository
	salesListingRepo  interfaces.SalesListingRepository
	rentalListingRepo interfaces.RentalListingRepository
	viewingRepo       interfaces.PropertyViewingRepository
}

// Request/Response DTOs for Sales Listings
type CreateSalesListingRequest struct {
	PropertyID        domain.ID                   `json:"property_id" binding:"required"`
	ListingType       propertyDomain.ListingType  `json:"listing_type" binding:"required"`
	Price             domain.Money                `json:"price" binding:"required"`
	Description       string                      `json:"description"`
	IsExclusive       bool                        `json:"is_exclusive"`
	CommissionRate    float64                     `json:"commission_rate"`
	MinimumOffer      *domain.Money               `json:"minimum_offer,omitempty"`
	ContactInfo       propertyDomain.ContactInfo  `json:"contact_info" binding:"required"`
	ViewingRules      propertyDomain.ViewingRules `json:"viewing_rules"`
	MarketingChannels []string                    `json:"marketing_channels"`
	FeaturedUntil     *time.Time                  `json:"featured_until,omitempty"`
	ExpiresAt         *time.Time                  `json:"expires_at,omitempty"`
}

type UpdateSalesListingRequest struct {
	Status            *propertyDomain.ListingStatus `json:"status,omitempty"`
	Price             *domain.Money                 `json:"price,omitempty"`
	Description       *string                       `json:"description,omitempty"`
	IsExclusive       *bool                         `json:"is_exclusive,omitempty"`
	CommissionRate    *float64                      `json:"commission_rate,omitempty"`
	MinimumOffer      *domain.Money                 `json:"minimum_offer,omitempty"`
	ContactInfo       *propertyDomain.ContactInfo   `json:"contact_info,omitempty"`
	ViewingRules      *propertyDomain.ViewingRules  `json:"viewing_rules,omitempty"`
	MarketingChannels []string                      `json:"marketing_channels,omitempty"`
	FeaturedUntil     *time.Time                    `json:"featured_until,omitempty"`
	ExpiresAt         *time.Time                    `json:"expires_at,omitempty"`
}

// Request/Response DTOs for Rental Listings
type CreateRentalListingRequest struct {
	PropertyID        domain.ID                   `json:"property_id" binding:"required"`
	ListingType       propertyDomain.ListingType  `json:"listing_type" binding:"required"`
	MonthlyRent       domain.Money                `json:"monthly_rent" binding:"required"`
	Description       string                      `json:"description"`
	MinLeaseTerm      int                         `json:"min_lease_term"`
	MaxLeaseTerm      int                         `json:"max_lease_term"`
	SecurityDeposit   domain.Money                `json:"security_deposit"`
	UtilitiesIncluded []string                    `json:"utilities_included"`
	PetsAllowed       bool                        `json:"pets_allowed"`
	SmokingAllowed    bool                        `json:"smoking_allowed"`
	ContactInfo       propertyDomain.ContactInfo  `json:"contact_info" binding:"required"`
	ViewingRules      propertyDomain.ViewingRules `json:"viewing_rules"`
	MarketingChannels []string                    `json:"marketing_channels"`
	FeaturedUntil     *time.Time                  `json:"featured_until,omitempty"`
	ExpiresAt         *time.Time                  `json:"expires_at,omitempty"`
}

type UpdateRentalListingRequest struct {
	Status            *propertyDomain.ListingStatus `json:"status,omitempty"`
	MonthlyRent       *domain.Money                 `json:"monthly_rent,omitempty"`
	Description       *string                       `json:"description,omitempty"`
	MinLeaseTerm      *int                          `json:"min_lease_term,omitempty"`
	MaxLeaseTerm      *int                          `json:"max_lease_term,omitempty"`
	SecurityDeposit   *domain.Money                 `json:"security_deposit,omitempty"`
	UtilitiesIncluded []string                      `json:"utilities_included,omitempty"`
	PetsAllowed       *bool                         `json:"pets_allowed,omitempty"`
	SmokingAllowed    *bool                         `json:"smoking_allowed,omitempty"`
	ContactInfo       *propertyDomain.ContactInfo   `json:"contact_info,omitempty"`
	ViewingRules      *propertyDomain.ViewingRules  `json:"viewing_rules,omitempty"`
	MarketingChannels []string                      `json:"marketing_channels,omitempty"`
	FeaturedUntil     *time.Time                    `json:"featured_until,omitempty"`
	ExpiresAt         *time.Time                    `json:"expires_at,omitempty"`
}

// Response DTOs
type SalesListingResponse struct {
	Listing *propertyDomain.SalesListing `json:"listing"`
}

type SalesListingsResponse struct {
	Listings []*propertyDomain.SalesListing `json:"listings"`
	Total    int64                          `json:"total"`
	Page     int                            `json:"page"`
	PageSize int                            `json:"page_size"`
}

type RentalListingResponse struct {
	Listing *propertyDomain.RentalListing `json:"listing"`
}

type RentalListingsResponse struct {
	Listings []*propertyDomain.RentalListing `json:"listings"`
	Total    int64                           `json:"total"`
	Page     int                             `json:"page"`
	PageSize int                             `json:"page_size"`
}

// Viewing Request DTOs
type CreateViewingRequest struct {
	ListingID       domain.ID                  `json:"listing_id" binding:"required"`
	ViewerName      string                     `json:"viewer_name" binding:"required"`
	ViewerPhone     domain.Phone               `json:"viewer_phone" binding:"required"`
	ViewerEmail     domain.Email               `json:"viewer_email" binding:"required"`
	ScheduledAt     time.Time                  `json:"scheduled_at" binding:"required"`
	Duration        int                        `json:"duration"` // minutes
	ViewingType     propertyDomain.ViewingType `json:"viewing_type"`
	GroupSize       int                        `json:"group_size"`
	SpecialRequests string                     `json:"special_requests"`
}

type ViewingResponse struct {
	Viewing *propertyDomain.PropertyViewing `json:"viewing"`
}

type ViewingsResponse struct {
	Viewings []*propertyDomain.PropertyViewing `json:"viewings"`
	Total    int64                             `json:"total"`
	Page     int                               `json:"page"`
	PageSize int                               `json:"page_size"`
}

func NewListingService(
	propertyRepo interfaces.PropertyRepository,
	salesListingRepo interfaces.SalesListingRepository,
	rentalListingRepo interfaces.RentalListingRepository,
	viewingRepo interfaces.PropertyViewingRepository,
) *ListingService {
	return &ListingService{
		propertyRepo:      propertyRepo,
		salesListingRepo:  salesListingRepo,
		rentalListingRepo: rentalListingRepo,
		viewingRepo:       viewingRepo,
	}
}

// Sales Listing Methods

// CreateSalesListing creates a new sales listing
func (s *ListingService) CreateSalesListing(ctx context.Context, req CreateSalesListingRequest, listedBy, tenantID domain.ID) (*SalesListingResponse, error) {
	// Verify property exists and user has access
	property, err := s.propertyRepo.FindByID(ctx, req.PropertyID)
	if err != nil {
		return nil, ErrListingNotFound
	}

	if property.TenantID != tenantID {
		return nil, ErrUnauthorizedListing
	}

	// Create the listing
	listing := &propertyDomain.SalesListing{
		AggregateRoot:     domain.NewAggregateRoot(domain.NewID(), tenantID, listedBy),
		PropertyID:        req.PropertyID,
		ListingType:       req.ListingType,
		Status:            propertyDomain.ListingStatusDraft,
		Price:             req.Price,
		Description:       req.Description,
		IsExclusive:       req.IsExclusive,
		ListedBy:          listedBy,
		ListedAt:          time.Now().UTC(),
		CommissionRate:    req.CommissionRate,
		MinimumOffer:      req.MinimumOffer,
		ContactInfo:       req.ContactInfo,
		ViewingRules:      req.ViewingRules,
		MarketingChannels: sliceToJSON(req.MarketingChannels),
		FeaturedUntil:     req.FeaturedUntil,
		ExpiresAt:         req.ExpiresAt,
	}

	if err := s.salesListingRepo.Create(ctx, listing); err != nil {
		return nil, fmt.Errorf("failed to save sales listing: %w", err)
	}

	return &SalesListingResponse{Listing: listing}, nil
}

// GetSalesListing retrieves a sales listing by ID
func (s *ListingService) GetSalesListing(ctx context.Context, listingID, userID, tenantID domain.ID) (*SalesListingResponse, error) {
	listing, err := s.salesListingRepo.FindByID(ctx, listingID)
	if err != nil {
		return nil, ErrListingNotFound
	}

	if listing.TenantID != tenantID {
		return nil, ErrUnauthorizedListing
	}

	return &SalesListingResponse{Listing: listing}, nil
}

// UpdateSalesListing updates an existing sales listing
func (s *ListingService) UpdateSalesListing(ctx context.Context, listingID domain.ID, req UpdateSalesListingRequest, userID, tenantID domain.ID) (*SalesListingResponse, error) {
	listing, err := s.salesListingRepo.FindByID(ctx, listingID)
	if err != nil {
		return nil, ErrListingNotFound
	}

	if listing.TenantID != tenantID {
		return nil, ErrUnauthorizedListing
	}

	// Update fields if provided
	if req.Status != nil {
		listing.Status = *req.Status
	}
	if req.Price != nil {
		listing.Price = *req.Price
	}
	if req.Description != nil {
		listing.Description = *req.Description
	}
	if req.IsExclusive != nil {
		listing.IsExclusive = *req.IsExclusive
	}
	if req.CommissionRate != nil {
		listing.CommissionRate = *req.CommissionRate
	}
	if req.MinimumOffer != nil {
		listing.MinimumOffer = req.MinimumOffer
	}
	if req.ContactInfo != nil {
		listing.ContactInfo = *req.ContactInfo
	}
	if req.ViewingRules != nil {
		listing.ViewingRules = *req.ViewingRules
	}
	if req.MarketingChannels != nil {
		listing.MarketingChannels = sliceToJSON(req.MarketingChannels)
	}
	if req.FeaturedUntil != nil {
		listing.FeaturedUntil = req.FeaturedUntil
	}
	if req.ExpiresAt != nil {
		listing.ExpiresAt = req.ExpiresAt
	}

	listing.UpdatedBy = userID
	listing.UpdatedAt = time.Now().UTC()

	if err := s.salesListingRepo.Update(ctx, listing); err != nil {
		return nil, fmt.Errorf("failed to update sales listing: %w", err)
	}

	return &SalesListingResponse{Listing: listing}, nil
}

// ListActiveSalesListings lists active sales listings
func (s *ListingService) ListActiveSalesListings(ctx context.Context, tenantID domain.ID, limit, offset int) (*SalesListingsResponse, error) {
	listings, total, err := s.salesListingRepo.FindActive(ctx, tenantID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list active sales listings: %w", err)
	}

	page := (offset / limit) + 1
	if limit == 0 {
		page = 1
	}

	return &SalesListingsResponse{
		Listings: listings,
		Total:    total,
		Page:     page,
		PageSize: limit,
	}, nil
}

// SearchSalesListings searches sales listings based on criteria
func (s *ListingService) SearchSalesListings(ctx context.Context, criteria propertyDomain.ListingSearchCriteria) (*SalesListingsResponse, error) {
	listings, total, err := s.salesListingRepo.SearchListings(ctx, criteria)
	if err != nil {
		return nil, fmt.Errorf("failed to search sales listings: %w", err)
	}

	page := (criteria.Offset / criteria.Limit) + 1
	if criteria.Limit == 0 {
		page = 1
	}

	return &SalesListingsResponse{
		Listings: listings,
		Total:    total,
		Page:     page,
		PageSize: criteria.Limit,
	}, nil
}

// Rental Listing Methods

// CreateRentalListing creates a new rental listing
func (s *ListingService) CreateRentalListing(ctx context.Context, req CreateRentalListingRequest, listedBy, tenantID domain.ID) (*RentalListingResponse, error) {
	// Verify property exists and user has access
	property, err := s.propertyRepo.FindByID(ctx, req.PropertyID)
	if err != nil {
		return nil, ErrListingNotFound
	}

	if property.TenantID != tenantID {
		return nil, ErrUnauthorizedListing
	}

	// Create the listing
	listing := &propertyDomain.RentalListing{
		AggregateRoot:     domain.NewAggregateRoot(domain.NewID(), tenantID, listedBy),
		PropertyID:        req.PropertyID,
		ListingType:       req.ListingType,
		Status:            propertyDomain.ListingStatusDraft,
		MonthlyRent:       req.MonthlyRent,
		Description:       req.Description,
		MinLeaseTerm:      req.MinLeaseTerm,
		MaxLeaseTerm:      req.MaxLeaseTerm,
		SecurityDeposit:   req.SecurityDeposit,
		UtilitiesIncluded: sliceToJSON(req.UtilitiesIncluded),
		PetsAllowed:       req.PetsAllowed,
		SmokingAllowed:    req.SmokingAllowed,
		ListedBy:          listedBy,
		ListedAt:          time.Now().UTC(),
		ContactInfo:       req.ContactInfo,
		ViewingRules:      req.ViewingRules,
		MarketingChannels: sliceToJSON(req.MarketingChannels),
		FeaturedUntil:     req.FeaturedUntil,
		ExpiresAt:         req.ExpiresAt,
	}

	if err := s.rentalListingRepo.Create(ctx, listing); err != nil {
		return nil, fmt.Errorf("failed to save rental listing: %w", err)
	}

	return &RentalListingResponse{Listing: listing}, nil
}

// GetRentalListing retrieves a rental listing by ID
func (s *ListingService) GetRentalListing(ctx context.Context, listingID, userID, tenantID domain.ID) (*RentalListingResponse, error) {
	listing, err := s.rentalListingRepo.FindByID(ctx, listingID)
	if err != nil {
		return nil, ErrListingNotFound
	}

	if listing.TenantID != tenantID {
		return nil, ErrUnauthorizedListing
	}

	return &RentalListingResponse{Listing: listing}, nil
}

// UpdateRentalListing updates an existing rental listing
func (s *ListingService) UpdateRentalListing(ctx context.Context, listingID domain.ID, req UpdateRentalListingRequest, userID, tenantID domain.ID) (*RentalListingResponse, error) {
	listing, err := s.rentalListingRepo.FindByID(ctx, listingID)
	if err != nil {
		return nil, ErrListingNotFound
	}

	if listing.TenantID != tenantID {
		return nil, ErrUnauthorizedListing
	}

	// Update fields if provided
	if req.Status != nil {
		listing.Status = *req.Status
	}
	if req.MonthlyRent != nil {
		listing.MonthlyRent = *req.MonthlyRent
	}
	if req.Description != nil {
		listing.Description = *req.Description
	}
	if req.MinLeaseTerm != nil {
		listing.MinLeaseTerm = *req.MinLeaseTerm
	}
	if req.MaxLeaseTerm != nil {
		listing.MaxLeaseTerm = *req.MaxLeaseTerm
	}
	if req.SecurityDeposit != nil {
		listing.SecurityDeposit = *req.SecurityDeposit
	}
	if req.UtilitiesIncluded != nil {
		listing.UtilitiesIncluded = sliceToJSON(req.UtilitiesIncluded)
	}
	if req.PetsAllowed != nil {
		listing.PetsAllowed = *req.PetsAllowed
	}
	if req.SmokingAllowed != nil {
		listing.SmokingAllowed = *req.SmokingAllowed
	}
	if req.ContactInfo != nil {
		listing.ContactInfo = *req.ContactInfo
	}
	if req.ViewingRules != nil {
		listing.ViewingRules = *req.ViewingRules
	}
	if req.MarketingChannels != nil {
		listing.MarketingChannels = sliceToJSON(req.MarketingChannels)
	}
	if req.FeaturedUntil != nil {
		listing.FeaturedUntil = req.FeaturedUntil
	}
	if req.ExpiresAt != nil {
		listing.ExpiresAt = req.ExpiresAt
	}

	listing.UpdatedBy = userID
	listing.UpdatedAt = time.Now().UTC()

	if err := s.rentalListingRepo.Update(ctx, listing); err != nil {
		return nil, fmt.Errorf("failed to update rental listing: %w", err)
	}

	return &RentalListingResponse{Listing: listing}, nil
}

// ListActiveRentalListings lists active rental listings
func (s *ListingService) ListActiveRentalListings(ctx context.Context, tenantID domain.ID, limit, offset int) (*RentalListingsResponse, error) {
	listings, total, err := s.rentalListingRepo.FindActive(ctx, tenantID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list active rental listings: %w", err)
	}

	page := (offset / limit) + 1
	if limit == 0 {
		page = 1
	}

	return &RentalListingsResponse{
		Listings: listings,
		Total:    total,
		Page:     page,
		PageSize: limit,
	}, nil
}

// SearchRentalListings searches rental listings based on criteria
func (s *ListingService) SearchRentalListings(ctx context.Context, criteria propertyDomain.ListingSearchCriteria) (*RentalListingsResponse, error) {
	listings, total, err := s.rentalListingRepo.SearchListings(ctx, criteria)
	if err != nil {
		return nil, fmt.Errorf("failed to search rental listings: %w", err)
	}

	page := (criteria.Offset / criteria.Limit) + 1
	if criteria.Limit == 0 {
		page = 1
	}

	return &RentalListingsResponse{
		Listings: listings,
		Total:    total,
		Page:     page,
		PageSize: criteria.Limit,
	}, nil
}

// Property Viewing Methods

// ScheduleViewing schedules a property viewing
func (s *ListingService) ScheduleViewing(ctx context.Context, req CreateViewingRequest, scheduledBy, tenantID domain.ID) (*ViewingResponse, error) {
	// Check for conflicts
	conflicts, err := s.viewingRepo.FindConflicts(ctx, req.ListingID, req.ScheduledAt.Format(time.RFC3339), req.ScheduledAt.Add(time.Duration(req.Duration)*time.Minute).Format(time.RFC3339))
	if err != nil {
		return nil, fmt.Errorf("failed to check viewing conflicts: %w", err)
	}

	if len(conflicts) > 0 {
		return nil, errors.New("viewing time conflicts with existing booking")
	}

	// Create viewing
	viewing := &propertyDomain.PropertyViewing{
		Entity:          domain.NewEntity(domain.NewID(), tenantID, scheduledBy),
		ListingID:       req.ListingID,
		ViewerID:        scheduledBy,
		ScheduledAt:     req.ScheduledAt,
		Duration:        req.Duration,
		Status:          propertyDomain.ViewingStatusScheduled,
		ViewingType:     req.ViewingType,
		ViewerName:      req.ViewerName,
		ViewerPhone:     req.ViewerPhone,
		ViewerEmail:     req.ViewerEmail,
		GroupSize:       req.GroupSize,
		RequestedAt:     time.Now().UTC(),
		SpecialRequests: req.SpecialRequests,
	}

	if req.Duration == 0 {
		viewing.Duration = 30 // default 30 minutes
	}
	if viewing.ViewingType == "" {
		viewing.ViewingType = propertyDomain.ViewingTypeInPerson
	}
	if viewing.GroupSize == 0 {
		viewing.GroupSize = 1
	}

	if err := s.viewingRepo.Create(ctx, viewing); err != nil {
		return nil, fmt.Errorf("failed to create viewing: %w", err)
	}

	return &ViewingResponse{Viewing: viewing}, nil
}

// GetViewing retrieves a viewing by ID
func (s *ListingService) GetViewing(ctx context.Context, viewingID, userID, tenantID domain.ID) (*ViewingResponse, error) {
	viewing, err := s.viewingRepo.FindByID(ctx, viewingID)
	if err != nil {
		return nil, errors.New("viewing not found")
	}

	if viewing.TenantID != tenantID {
		return nil, ErrUnauthorizedListing
	}

	return &ViewingResponse{Viewing: viewing}, nil
}

// ConfirmViewing confirms a scheduled viewing
func (s *ListingService) ConfirmViewing(ctx context.Context, viewingID, userID, tenantID domain.ID) (*ViewingResponse, error) {
	viewing, err := s.viewingRepo.FindByID(ctx, viewingID)
	if err != nil {
		return nil, errors.New("viewing not found")
	}

	if viewing.TenantID != tenantID {
		return nil, ErrUnauthorizedListing
	}

	viewing.Status = propertyDomain.ViewingStatusConfirmed
	now := time.Now().UTC()
	viewing.ConfirmedAt = &now
	viewing.UpdatedBy = userID
	viewing.UpdatedAt = now

	if err := s.viewingRepo.Update(ctx, viewing); err != nil {
		return nil, fmt.Errorf("failed to confirm viewing: %w", err)
	}

	return &ViewingResponse{Viewing: viewing}, nil
}

// CompleteViewing marks a viewing as completed
func (s *ListingService) CompleteViewing(ctx context.Context, viewingID domain.ID, rating *int, feedback string, userID, tenantID domain.ID) (*ViewingResponse, error) {
	viewing, err := s.viewingRepo.FindByID(ctx, viewingID)
	if err != nil {
		return nil, errors.New("viewing not found")
	}

	if viewing.TenantID != tenantID {
		return nil, ErrUnauthorizedListing
	}

	viewing.Status = propertyDomain.ViewingStatusCompleted
	now := time.Now().UTC()
	viewing.CompletedAt = &now
	viewing.Rating = rating
	viewing.Feedback = feedback
	viewing.UpdatedBy = userID
	viewing.UpdatedAt = now

	if err := s.viewingRepo.Update(ctx, viewing); err != nil {
		return nil, fmt.Errorf("failed to complete viewing: %w", err)
	}

	return &ViewingResponse{Viewing: viewing}, nil
}

// CancelViewing cancels a scheduled viewing
func (s *ListingService) CancelViewing(ctx context.Context, viewingID domain.ID, reason string, userID, tenantID domain.ID) (*ViewingResponse, error) {
	viewing, err := s.viewingRepo.FindByID(ctx, viewingID)
	if err != nil {
		return nil, errors.New("viewing not found")
	}

	if viewing.TenantID != tenantID {
		return nil, ErrUnauthorizedListing
	}

	viewing.Status = propertyDomain.ViewingStatusCancelled
	now := time.Now().UTC()
	viewing.CancelledAt = &now
	viewing.CancellationReason = reason
	viewing.UpdatedBy = userID
	viewing.UpdatedAt = now

	if err := s.viewingRepo.Update(ctx, viewing); err != nil {
		return nil, fmt.Errorf("failed to cancel viewing: %w", err)
	}

	return &ViewingResponse{Viewing: viewing}, nil
}

// ListViewingsByListing lists viewings for a specific listing
func (s *ListingService) ListViewingsByListing(ctx context.Context, listingID, tenantID domain.ID, limit, offset int) (*ViewingsResponse, error) {
	viewings, err := s.viewingRepo.FindByListing(ctx, listingID)
	if err != nil {
		return nil, fmt.Errorf("failed to list viewings: %w", err)
	}

	// Filter by tenant and apply pagination
	var filteredViewings []*propertyDomain.PropertyViewing
	for _, viewing := range viewings {
		if viewing.TenantID == tenantID {
			filteredViewings = append(filteredViewings, viewing)
		}
	}

	total := int64(len(filteredViewings))

	// Apply pagination
	start := offset
	end := offset + limit
	if start > len(filteredViewings) {
		start = len(filteredViewings)
	}
	if end > len(filteredViewings) {
		end = len(filteredViewings)
	}
	if limit == 0 {
		start = 0
		end = len(filteredViewings)
	}

	paginatedViewings := filteredViewings[start:end]

	page := (offset / limit) + 1
	if limit == 0 {
		page = 1
	}

	return &ViewingsResponse{
		Viewings: paginatedViewings,
		Total:    total,
		Page:     page,
		PageSize: limit,
	}, nil
}
