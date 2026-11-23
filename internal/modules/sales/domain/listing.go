package domain

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/lib/pq"
	sharedDomain "maagi/internal/shared/domain"
)

// SalesListing is the aggregate root representing a property listing for sale.
type SalesListing struct {
	sharedDomain.AggregateRoot

	PropertyID   sharedDomain.ID `json:"property_id"`
	EngagementID sharedDomain.ID `json:"engagement_id"`
	ListingType  string          `json:"listing_type"`
	Status       ListingStatus   `json:"status"`
	Title        string          `json:"title"`
	Description  string          `json:"description"`

	// Pricing - stored as JSONB
	AskingPrice  json.RawMessage `json:"asking_price"`
	MinimumOffer json.RawMessage `json:"minimum_offer,omitempty"`

	// Commission
	CommissionRate float64 `json:"commission_rate"`
	CommissionType string  `json:"commission_type"`

	// Property details
	Bedrooms  int     `json:"bedrooms"`
	Bathrooms int     `json:"bathrooms"`
	AreaSqm   float64 `json:"area_sqm"`
	YearBuilt int     `json:"year_built,omitempty"`

	// Media and marketing
	Features          pq.StringArray  `json:"features,omitempty"`
	Photos            pq.StringArray  `json:"photos,omitempty"`
	ContactInfo       json.RawMessage `json:"contact_info,omitempty"`
	ViewingRules      json.RawMessage `json:"viewing_rules,omitempty"`
	MarketingChannels json.RawMessage `json:"marketing_channels,omitempty"`

	// Publishing
	Published     bool       `json:"published"`
	PublishedAt   *time.Time `json:"published_at,omitempty"`
	FeaturedUntil *time.Time `json:"featured_until,omitempty"`

	// Metrics
	ViewCount    int `json:"view_count"`
	InquiryCount int `json:"inquiry_count"`
	ViewingCount int `json:"viewing_count"`

	// Optimistic locking
	Version int `json:"version"`
}

// TableName returns the GORM table name.
func (SalesListing) TableName() string {
	return "sales.listings"
}

// NewSalesListing creates a new sales listing in draft status.
func NewSalesListing(
	propertyID, engagementID, tenantID, createdBy sharedDomain.ID,
) (*SalesListing, error) {
	if propertyID.IsEmpty() {
		return nil, fmt.Errorf("property ID is required")
	}
	if engagementID.IsEmpty() {
		return nil, fmt.Errorf("engagement ID is required")
	}
	if tenantID.IsEmpty() {
		return nil, fmt.Errorf("tenant ID is required")
	}
	if createdBy.IsEmpty() {
		return nil, fmt.Errorf("created by user ID is required")
	}

	listing := &SalesListing{
		AggregateRoot: sharedDomain.NewAggregateRoot(sharedDomain.NewID(), tenantID, createdBy),
		PropertyID:    propertyID,
		EngagementID:  engagementID,
		Status:        ListingStatusDraft,
		Published:     false,
		ViewCount:     0,
		InquiryCount:  0,
		ViewingCount:  0,
		Version:       0,
	}

	listing.AddEvent(NewListingCreatedEvent(listing, createdBy))
	return listing, nil
}

// Publish transitions the listing from draft to active and marks it as published.
func (l *SalesListing) Publish(userID sharedDomain.ID) error {
	if !l.Status.CanTransitionTo(ListingStatusActive) {
		return fmt.Errorf("cannot publish listing with status %s", l.Status)
	}
	if l.AskingPrice == nil || len(l.AskingPrice) == 0 {
		return fmt.Errorf("asking price is required to publish listing")
	}
	if l.Title == "" {
		return fmt.Errorf("title is required to publish listing")
	}

	l.Status = ListingStatusActive
	l.Published = true
	now := time.Now().UTC()
	l.PublishedAt = &now
	l.UpdatedBy = userID
	l.UpdatedAt = now
	l.Version++

	l.AddEvent(NewListingPublishedEvent(l, userID))
	return nil
}

// Pause transitions the listing from active to paused.
func (l *SalesListing) Pause(userID sharedDomain.ID) error {
	if !l.Status.CanTransitionTo(ListingStatusPaused) {
		return fmt.Errorf("cannot pause listing with status %s", l.Status)
	}

	l.Status = ListingStatusPaused
	l.UpdatedBy = userID
	l.UpdatedAt = time.Now().UTC()
	l.Version++

	l.AddEvent(NewListingPausedEvent(l, userID))
	return nil
}

// Withdraw transitions the listing to withdrawn (terminal state).
func (l *SalesListing) Withdraw(userID sharedDomain.ID) error {
	if !l.Status.CanTransitionTo(ListingStatusWithdrawn) {
		return fmt.Errorf("cannot withdraw listing with status %s", l.Status)
	}

	l.Status = ListingStatusWithdrawn
	l.Published = false
	l.UpdatedBy = userID
	l.UpdatedAt = time.Now().UTC()
	l.Version++

	l.AddEvent(NewListingWithdrawnEvent(l, userID))
	return nil
}

// MarkSold transitions the listing to sold (terminal state).
func (l *SalesListing) MarkSold(userID sharedDomain.ID, salePrice json.RawMessage) error {
	if !l.Status.CanTransitionTo(ListingStatusSold) {
		return fmt.Errorf("cannot mark listing as sold with status %s", l.Status)
	}

	l.Status = ListingStatusSold
	l.Published = false
	l.UpdatedBy = userID
	l.UpdatedAt = time.Now().UTC()
	l.Version++

	l.AddEvent(NewListingSoldEvent(l, userID, salePrice))
	return nil
}

// UpdateDetails updates the listing details.
func (l *SalesListing) UpdateDetails(
	userID sharedDomain.ID,
	title, description string,
	bedrooms, bathrooms int,
	areaSqm float64,
) error {
	if title == "" {
		return fmt.Errorf("title is required")
	}

	l.Title = title
	l.Description = description
	l.Bedrooms = bedrooms
	l.Bathrooms = bathrooms
	l.AreaSqm = areaSqm
	l.UpdatedBy = userID
	l.UpdatedAt = time.Now().UTC()
	l.Version++

	return nil
}

// SetAskingPrice sets or updates the asking price.
func (l *SalesListing) SetAskingPrice(userID sharedDomain.ID, askingPrice json.RawMessage) error {
	if askingPrice == nil || len(askingPrice) == 0 {
		return fmt.Errorf("asking price is required")
	}

	l.AskingPrice = askingPrice
	l.UpdatedBy = userID
	l.UpdatedAt = time.Now().UTC()
	l.Version++

	return nil
}

// IncrementViewCount increments the view counter.
func (l *SalesListing) IncrementViewCount() {
	l.ViewCount++
	l.UpdatedAt = time.Now().UTC()
}

// IncrementInquiryCount increments the inquiry counter.
func (l *SalesListing) IncrementInquiryCount() {
	l.InquiryCount++
	l.UpdatedAt = time.Now().UTC()
}

// IncrementViewingCount increments the viewing counter.
func (l *SalesListing) IncrementViewingCount() {
	l.ViewingCount++
	l.UpdatedAt = time.Now().UTC()
}

// IsActive returns true if the listing is currently active and published.
func (l *SalesListing) IsActive() bool {
	return l.Status == ListingStatusActive && l.Published
}

// IsSold returns true if the listing has been sold.
func (l *SalesListing) IsSold() bool {
	return l.Status == ListingStatusSold
}
