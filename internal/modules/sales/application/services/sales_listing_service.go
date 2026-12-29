package services

import (
	"context"
	"encoding/json"
	"fmt"
	"maagi/internal/shared/application/persistence"
	"maagi/internal/shared/infrastructure/messaging/outbox"
	"time"

	salesDomain "maagi/internal/modules/sales/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// CreateListingRequest is the request DTO for creating a listing.
type CreateListingRequest struct {
	PropertyID     sharedDomain.ID `json:"property_id" binding:"required"`
	EngagementID   sharedDomain.ID `json:"engagement_id" binding:"required"`
	Title          string          `json:"title,omitempty"`
	Description    string          `json:"description,omitempty"`
	AskingPrice    json.RawMessage `json:"asking_price,omitempty"`
	MinimumOffer   json.RawMessage `json:"minimum_offer,omitempty"`
	CommissionRate *float64        `json:"commission_rate,omitempty"`
	CommissionType string          `json:"commission_type,omitempty"`
	Bedrooms       *int            `json:"bedrooms,omitempty"`
	Bathrooms      *int            `json:"bathrooms,omitempty"`
	AreaSqm        *float64        `json:"area_sqm,omitempty"`
	YearBuilt      *int            `json:"year_built,omitempty"`
	ListingType    string          `json:"listing_type,omitempty"`
}

// UpdateListingRequest is the request DTO for updating a listing.
type UpdateListingRequest struct {
	Title          *string         `json:"title,omitempty"`
	Description    *string         `json:"description,omitempty"`
	AskingPrice    json.RawMessage `json:"asking_price,omitempty"`
	MinimumOffer   json.RawMessage `json:"minimum_offer,omitempty"`
	CommissionRate *float64        `json:"commission_rate,omitempty"`
	Bedrooms       *int            `json:"bedrooms,omitempty"`
	Bathrooms      *int            `json:"bathrooms,omitempty"`
	AreaSqm        *float64        `json:"area_sqm,omitempty"`
}

// ListingResponse is the response DTO for a single listing.
type ListingResponse struct {
	ID                sharedDomain.ID `json:"id"`
	TenantID          sharedDomain.ID `json:"tenant_id"`
	PropertyID        sharedDomain.ID `json:"property_id"`
	EngagementID      sharedDomain.ID `json:"engagement_id"`
	ListingType       string          `json:"listing_type"`
	Status            string          `json:"status"`
	Title             string          `json:"title"`
	Description       string          `json:"description"`
	AskingPrice       json.RawMessage `json:"asking_price,omitempty"`
	MinimumOffer      json.RawMessage `json:"minimum_offer,omitempty"`
	CommissionRate    float64         `json:"commission_rate"`
	CommissionType    string          `json:"commission_type"`
	Bedrooms          int             `json:"bedrooms"`
	Bathrooms         int             `json:"bathrooms"`
	AreaSqm           float64         `json:"area_sqm"`
	YearBuilt         int             `json:"year_built,omitempty"`
	Features          []string        `json:"features,omitempty"`
	Photos            []string        `json:"photos,omitempty"`
	ContactInfo       json.RawMessage `json:"contact_info,omitempty"`
	ViewingRules      json.RawMessage `json:"viewing_rules,omitempty"`
	MarketingChannels json.RawMessage `json:"marketing_channels,omitempty"`
	Published         bool            `json:"published"`
	PublishedAt       *time.Time      `json:"published_at,omitempty"`
	FeaturedUntil     *time.Time      `json:"featured_until,omitempty"`
	ViewCount         int             `json:"view_count"`
	InquiryCount      int             `json:"inquiry_count"`
	ViewingCount      int             `json:"viewing_count"`
	Version           int             `json:"version"`
	CreatedAt         time.Time       `json:"created_at"`
	UpdatedAt         time.Time       `json:"updated_at"`
	CreatedBy         sharedDomain.ID `json:"created_by"`
	UpdatedBy         sharedDomain.ID `json:"updated_by"`
}

// ListingListResponse is the response DTO for a list of listings.
type ListingListResponse struct {
	Items  []ListingResponse `json:"items"`
	Total  int64             `json:"total"`
	Offset int               `json:"offset"`
	Limit  int               `json:"limit"`
}

// SalesListingService provides application-level operations for sales listings.
type SalesListingService struct {
	listingRepo salesDomain.SalesListingRepository
	events      salesEvents // the aggregates' events go to the outbox with each save
}

// WithEvents wires the outbox the listings' domain events are written to, in
// the same transaction as each save. Returns the receiver.
func (s *SalesListingService) WithEvents(tx persistence.TxManager, w outbox.Writer) *SalesListingService {
	s.events = salesEvents{tx: tx, outbox: w}
	return s
}

// NewSalesListingService creates a new SalesListingService.
func NewSalesListingService(repo salesDomain.SalesListingRepository) *SalesListingService {
	return &SalesListingService{listingRepo: repo}
}

// CreateListing creates a new sales listing in draft status.
func (s *SalesListingService) CreateListing(ctx context.Context, tenantID sharedDomain.ID, userID sharedDomain.ID, req CreateListingRequest) (*ListingResponse, error) {
	listing, err := salesDomain.NewSalesListing(req.PropertyID, req.EngagementID, tenantID, userID)
	if err != nil {
		return nil, err
	}

	// Set optional fields
	if req.Title != "" {
		listing.Title = req.Title
	}
	if req.Description != "" {
		listing.Description = req.Description
	}
	if req.ListingType != "" {
		listing.ListingType = req.ListingType
	} else {
		listing.ListingType = "sale" // default
	}
	if req.AskingPrice != nil && len(req.AskingPrice) > 0 {
		listing.AskingPrice = req.AskingPrice
	}
	if req.MinimumOffer != nil && len(req.MinimumOffer) > 0 {
		listing.MinimumOffer = req.MinimumOffer
	}
	if req.CommissionRate != nil {
		listing.CommissionRate = *req.CommissionRate
	}
	if req.CommissionType != "" {
		listing.CommissionType = req.CommissionType
	}
	if req.Bedrooms != nil {
		listing.Bedrooms = *req.Bedrooms
	}
	if req.Bathrooms != nil {
		listing.Bathrooms = *req.Bathrooms
	}
	if req.AreaSqm != nil {
		listing.AreaSqm = *req.AreaSqm
	}
	if req.YearBuilt != nil {
		listing.YearBuilt = *req.YearBuilt
	}

	if err := s.events.save(ctx, listing, func(ctx context.Context) error { return s.listingRepo.Create(ctx, listing) }); err != nil {
		return nil, fmt.Errorf("failed to create listing: %w", err)
	}

	return toListingResponse(listing), nil
}

// GetListing returns a single listing by ID.
func (s *SalesListingService) GetListing(ctx context.Context, tenantID, listingID sharedDomain.ID) (*ListingResponse, error) {
	listing, err := s.listingRepo.FindByID(ctx, listingID, tenantID)
	if err != nil {
		return nil, err
	}
	return toListingResponse(listing), nil
}

// ListListings returns a paginated list of listings.
func (s *SalesListingService) ListListings(ctx context.Context, tenantID sharedDomain.ID, filters *salesDomain.ListingFilters, offset, limit int) (*ListingListResponse, error) {
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	listings, total, err := s.listingRepo.List(ctx, tenantID, filters, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list listings: %w", err)
	}

	items := make([]ListingResponse, len(listings))
	for i, l := range listings {
		items[i] = *toListingResponse(l)
	}

	return &ListingListResponse{
		Items:  items,
		Total:  total,
		Offset: offset,
		Limit:  limit,
	}, nil
}

// UpdateListing updates mutable fields on a listing.
func (s *SalesListingService) UpdateListing(ctx context.Context, tenantID, listingID, userID sharedDomain.ID, req UpdateListingRequest) (*ListingResponse, error) {
	listing, err := s.listingRepo.FindByID(ctx, listingID, tenantID)
	if err != nil {
		return nil, err
	}

	if req.Title != nil {
		listing.Title = *req.Title
	}
	if req.Description != nil {
		listing.Description = *req.Description
	}
	if req.AskingPrice != nil && len(req.AskingPrice) > 0 {
		listing.AskingPrice = req.AskingPrice
	}
	if req.MinimumOffer != nil && len(req.MinimumOffer) > 0 {
		listing.MinimumOffer = req.MinimumOffer
	}
	if req.CommissionRate != nil {
		listing.CommissionRate = *req.CommissionRate
	}
	if req.Bedrooms != nil {
		listing.Bedrooms = *req.Bedrooms
	}
	if req.Bathrooms != nil {
		listing.Bathrooms = *req.Bathrooms
	}
	if req.AreaSqm != nil {
		listing.AreaSqm = *req.AreaSqm
	}

	listing.UpdatedBy = userID
	listing.UpdatedAt = time.Now().UTC()

	if err := s.events.save(ctx, listing, func(ctx context.Context) error { return s.listingRepo.Update(ctx, listing) }); err != nil {
		return nil, fmt.Errorf("failed to update listing: %w", err)
	}
	return toListingResponse(listing), nil
}

// PublishListing transitions a listing from draft to active.
func (s *SalesListingService) PublishListing(ctx context.Context, tenantID, listingID, userID sharedDomain.ID) (*ListingResponse, error) {
	listing, err := s.listingRepo.FindByID(ctx, listingID, tenantID)
	if err != nil {
		return nil, err
	}

	if err := listing.Publish(userID); err != nil {
		return nil, err
	}

	if err := s.events.save(ctx, listing, func(ctx context.Context) error { return s.listingRepo.Update(ctx, listing) }); err != nil {
		return nil, fmt.Errorf("failed to update listing: %w", err)
	}
	return toListingResponse(listing), nil
}

// PauseListing transitions a listing to paused.
func (s *SalesListingService) PauseListing(ctx context.Context, tenantID, listingID, userID sharedDomain.ID) (*ListingResponse, error) {
	listing, err := s.listingRepo.FindByID(ctx, listingID, tenantID)
	if err != nil {
		return nil, err
	}

	if err := listing.Pause(userID); err != nil {
		return nil, err
	}

	if err := s.events.save(ctx, listing, func(ctx context.Context) error { return s.listingRepo.Update(ctx, listing) }); err != nil {
		return nil, fmt.Errorf("failed to update listing: %w", err)
	}
	return toListingResponse(listing), nil
}

// WithdrawListing transitions a listing to withdrawn.
func (s *SalesListingService) WithdrawListing(ctx context.Context, tenantID, listingID, userID sharedDomain.ID) (*ListingResponse, error) {
	listing, err := s.listingRepo.FindByID(ctx, listingID, tenantID)
	if err != nil {
		return nil, err
	}

	if err := listing.Withdraw(userID); err != nil {
		return nil, err
	}

	if err := s.events.save(ctx, listing, func(ctx context.Context) error { return s.listingRepo.Update(ctx, listing) }); err != nil {
		return nil, fmt.Errorf("failed to update listing: %w", err)
	}
	return toListingResponse(listing), nil
}

// MarkListingSold transitions a listing to sold with a sale price.
func (s *SalesListingService) MarkListingSold(ctx context.Context, tenantID, listingID, userID sharedDomain.ID, salePrice json.RawMessage) (*ListingResponse, error) {
	listing, err := s.listingRepo.FindByID(ctx, listingID, tenantID)
	if err != nil {
		return nil, err
	}

	if err := listing.MarkSold(userID, salePrice); err != nil {
		return nil, err
	}

	if err := s.events.save(ctx, listing, func(ctx context.Context) error { return s.listingRepo.Update(ctx, listing) }); err != nil {
		return nil, fmt.Errorf("failed to update listing: %w", err)
	}
	return toListingResponse(listing), nil
}

// ListByEngagement returns all listings for a given engagement.
func (s *SalesListingService) ListByEngagement(ctx context.Context, tenantID, engagementID sharedDomain.ID) ([]ListingResponse, error) {
	listings, err := s.listingRepo.FindByEngagementID(ctx, engagementID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to list listings by engagement: %w", err)
	}

	items := make([]ListingResponse, len(listings))
	for i, l := range listings {
		items[i] = *toListingResponse(l)
	}
	return items, nil
}

// ListByProperty returns all listings for a given property.
func (s *SalesListingService) ListByProperty(ctx context.Context, tenantID, propertyID sharedDomain.ID) ([]ListingResponse, error) {
	listings, err := s.listingRepo.FindByPropertyID(ctx, propertyID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to list listings by property: %w", err)
	}

	items := make([]ListingResponse, len(listings))
	for i, l := range listings {
		items[i] = *toListingResponse(l)
	}
	return items, nil
}

func toListingResponse(l *salesDomain.SalesListing) *ListingResponse {
	return &ListingResponse{
		ID:                l.ID,
		TenantID:          l.TenantID,
		PropertyID:        l.PropertyID,
		EngagementID:      l.EngagementID,
		ListingType:       l.ListingType,
		Status:            l.Status.String(),
		Title:             l.Title,
		Description:       l.Description,
		AskingPrice:       l.AskingPrice,
		MinimumOffer:      l.MinimumOffer,
		CommissionRate:    l.CommissionRate,
		CommissionType:    l.CommissionType,
		Bedrooms:          l.Bedrooms,
		Bathrooms:         l.Bathrooms,
		AreaSqm:           l.AreaSqm,
		YearBuilt:         l.YearBuilt,
		Features:          l.Features,
		Photos:            l.Photos,
		ContactInfo:       l.ContactInfo,
		ViewingRules:      l.ViewingRules,
		MarketingChannels: l.MarketingChannels,
		Published:         l.Published,
		PublishedAt:       l.PublishedAt,
		FeaturedUntil:     l.FeaturedUntil,
		ViewCount:         l.ViewCount,
		InquiryCount:      l.InquiryCount,
		ViewingCount:      l.ViewingCount,
		Version:           l.Version,
		CreatedAt:         l.CreatedAt,
		UpdatedAt:         l.UpdatedAt,
		CreatedBy:         l.CreatedBy,
		UpdatedBy:         l.UpdatedBy,
	}
}
