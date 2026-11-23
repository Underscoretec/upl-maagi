package domain

import (
	"context"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

// SalesListingRepository defines the interface for sales listing data operations.
type SalesListingRepository interface {
	// Create creates a new sales listing
	Create(ctx context.Context, listing *SalesListing) error

	// Update updates an existing sales listing
	Update(ctx context.Context, listing *SalesListing) error

	// FindByID retrieves a sales listing by ID
	FindByID(ctx context.Context, id, tenantID sharedDomain.ID) (*SalesListing, error)

	// FindByEngagementID retrieves all sales listings for an engagement
	FindByEngagementID(ctx context.Context, engagementID, tenantID sharedDomain.ID) ([]*SalesListing, error)

	// FindByPropertyID retrieves all sales listings for a property
	FindByPropertyID(ctx context.Context, propertyID, tenantID sharedDomain.ID) ([]*SalesListing, error)

	// FindActiveListings retrieves all active published listings
	FindActiveListings(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]*SalesListing, int64, error)

	// List retrieves sales listings with optional filters
	List(ctx context.Context, tenantID sharedDomain.ID, filters *ListingFilters, limit, offset int) ([]*SalesListing, int64, error)

	// Delete deletes a sales listing by ID
	Delete(ctx context.Context, id, tenantID sharedDomain.ID) error
}

// SalesOfferRepository defines the interface for sales offer data operations.
type SalesOfferRepository interface {
	// Create creates a new sales offer
	Create(ctx context.Context, offer *SalesOffer) error

	// Update updates an existing sales offer
	Update(ctx context.Context, offer *SalesOffer) error

	// FindByID retrieves a sales offer by ID
	FindByID(ctx context.Context, id, tenantID sharedDomain.ID) (*SalesOffer, error)

	// FindByListingID retrieves all offers for a listing
	FindByListingID(ctx context.Context, listingID, tenantID sharedDomain.ID) ([]*SalesOffer, error)

	// FindByEngagementID retrieves all offers for an engagement
	FindByEngagementID(ctx context.Context, engagementID, tenantID sharedDomain.ID) ([]*SalesOffer, error)

	// FindPendingOffers retrieves all pending offers for a listing
	FindPendingOffers(ctx context.Context, listingID, tenantID sharedDomain.ID) ([]*SalesOffer, error)

	// FindAcceptedOffer retrieves the accepted offer for a listing (if any)
	FindAcceptedOffer(ctx context.Context, listingID, tenantID sharedDomain.ID) (*SalesOffer, error)

	// List retrieves sales offers with optional filters
	List(ctx context.Context, tenantID sharedDomain.ID, filters *OfferFilters, limit, offset int) ([]*SalesOffer, int64, error)

	// Delete deletes a sales offer by ID
	Delete(ctx context.Context, id, tenantID sharedDomain.ID) error
}

// SalesViewingRepository defines the interface for sales viewing data operations.
type SalesViewingRepository interface {
	// Create creates a new sales viewing
	Create(ctx context.Context, viewing *SalesViewing) error

	// Update updates an existing sales viewing
	Update(ctx context.Context, viewing *SalesViewing) error

	// FindByID retrieves a sales viewing by ID
	FindByID(ctx context.Context, id, tenantID sharedDomain.ID) (*SalesViewing, error)

	// FindByListingID retrieves all viewings for a listing
	FindByListingID(ctx context.Context, listingID, tenantID sharedDomain.ID) ([]*SalesViewing, error)

	// FindByEngagementID retrieves all viewings for an engagement
	FindByEngagementID(ctx context.Context, engagementID, tenantID sharedDomain.ID) ([]*SalesViewing, error)

	// FindUpcomingViewings retrieves upcoming viewings for a listing
	FindUpcomingViewings(ctx context.Context, listingID, tenantID sharedDomain.ID, afterTime time.Time) ([]*SalesViewing, error)

	// FindViewingsByDateRange retrieves viewings within a date range
	FindViewingsByDateRange(ctx context.Context, tenantID sharedDomain.ID, startDate, endDate time.Time) ([]*SalesViewing, error)

	// List retrieves sales viewings with optional filters
	List(ctx context.Context, tenantID sharedDomain.ID, filters *ViewingFilters, limit, offset int) ([]*SalesViewing, int64, error)

	// Delete deletes a sales viewing by ID
	Delete(ctx context.Context, id, tenantID sharedDomain.ID) error
}

// SalesTransactionRepository defines the interface for sales transaction data operations.
type SalesTransactionRepository interface {
	// Create creates a new sales transaction
	Create(ctx context.Context, transaction *SalesTransaction) error

	// Update updates an existing sales transaction
	Update(ctx context.Context, transaction *SalesTransaction) error

	// FindByID retrieves a sales transaction by ID
	FindByID(ctx context.Context, id, tenantID sharedDomain.ID) (*SalesTransaction, error)

	// FindByListingID retrieves the transaction for a listing
	FindByListingID(ctx context.Context, listingID, tenantID sharedDomain.ID) (*SalesTransaction, error)

	// FindByOfferID retrieves the transaction for an offer
	FindByOfferID(ctx context.Context, offerID, tenantID sharedDomain.ID) (*SalesTransaction, error)

	// FindByEngagementID retrieves all transactions for an engagement
	FindByEngagementID(ctx context.Context, engagementID, tenantID sharedDomain.ID) ([]*SalesTransaction, error)

	// FindCompletedTransactions retrieves all completed transactions
	FindCompletedTransactions(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]*SalesTransaction, int64, error)

	// List retrieves sales transactions with optional filters
	List(ctx context.Context, tenantID sharedDomain.ID, filters *TransactionFilters, limit, offset int) ([]*SalesTransaction, int64, error)

	// Delete deletes a sales transaction by ID
	Delete(ctx context.Context, id, tenantID sharedDomain.ID) error

	// GetTotalCommissions calculates total commissions for a time period
	GetTotalCommissions(ctx context.Context, tenantID sharedDomain.ID, startDate, endDate time.Time) (float64, error)
}

// ListingFilters contains optional filters for listing queries.
type ListingFilters struct {
	Status       *ListingStatus   `json:"status,omitempty"`
	PropertyID   *sharedDomain.ID `json:"property_id,omitempty"`
	EngagementID *sharedDomain.ID `json:"engagement_id,omitempty"`
	Published    *bool            `json:"published,omitempty"`
	MinPrice     *float64         `json:"min_price,omitempty"`
	MaxPrice     *float64         `json:"max_price,omitempty"`
	Bedrooms     *int             `json:"bedrooms,omitempty"`
	Bathrooms    *int             `json:"bathrooms,omitempty"`
}

// OfferFilters contains optional filters for offer queries.
type OfferFilters struct {
	Status       *OfferStatus     `json:"status,omitempty"`
	ListingID    *sharedDomain.ID `json:"listing_id,omitempty"`
	EngagementID *sharedDomain.ID `json:"engagement_id,omitempty"`
	BuyerID      *sharedDomain.ID `json:"buyer_id,omitempty"`
	MinAmount    *float64         `json:"min_amount,omitempty"`
	MaxAmount    *float64         `json:"max_amount,omitempty"`
	CashOffer    *bool            `json:"cash_offer,omitempty"`
}

// ViewingFilters contains optional filters for viewing queries.
type ViewingFilters struct {
	Status       *ViewingStatus   `json:"status,omitempty"`
	ViewingType  *ViewingType     `json:"viewing_type,omitempty"`
	ListingID    *sharedDomain.ID `json:"listing_id,omitempty"`
	EngagementID *sharedDomain.ID `json:"engagement_id,omitempty"`
	ViewerID     *sharedDomain.ID `json:"viewer_id,omitempty"`
	StartDate    *time.Time       `json:"start_date,omitempty"`
	EndDate      *time.Time       `json:"end_date,omitempty"`
}

// TransactionFilters contains optional filters for transaction queries.
type TransactionFilters struct {
	Status       *TransactionStatus `json:"status,omitempty"`
	ListingID    *sharedDomain.ID   `json:"listing_id,omitempty"`
	EngagementID *sharedDomain.ID   `json:"engagement_id,omitempty"`
	BuyerID      *sharedDomain.ID   `json:"buyer_id,omitempty"`
	SellerID     *sharedDomain.ID   `json:"seller_id,omitempty"`
	StartDate    *time.Time         `json:"start_date,omitempty"`
	EndDate      *time.Time         `json:"end_date,omitempty"`
}
