package domain

import (
	"encoding/json"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

// ListingCreatedEvent is published when a new sales listing is created.
type ListingCreatedEvent struct {
	ListingID    sharedDomain.ID `json:"listing_id"`
	PropertyID   sharedDomain.ID `json:"property_id"`
	EngagementID sharedDomain.ID `json:"engagement_id"`
	TenantID     sharedDomain.ID `json:"tenant_id"`
	Status       string          `json:"status"`
	CreatedBy    sharedDomain.ID `json:"created_by"`
	CreatedAt    time.Time       `json:"created_at"`
}

func NewListingCreatedEvent(listing *SalesListing, userID sharedDomain.ID) ListingCreatedEvent {
	return ListingCreatedEvent{
		ListingID:    listing.ID,
		PropertyID:   listing.PropertyID,
		EngagementID: listing.EngagementID,
		TenantID:     listing.TenantID,
		Status:       listing.Status.String(),
		CreatedBy:    userID,
		CreatedAt:    time.Now().UTC(),
	}
}

func (e ListingCreatedEvent) GetEventID() sharedDomain.ID     { return sharedDomain.NewID() }
func (e ListingCreatedEvent) GetEventType() string            { return "sales.listing.created" }
func (e ListingCreatedEvent) GetAggregateID() sharedDomain.ID { return e.ListingID }
func (e ListingCreatedEvent) GetAggregateType() string        { return "listing" }
func (e ListingCreatedEvent) GetOccurredAt() time.Time        { return e.CreatedAt }
func (e ListingCreatedEvent) GetUserID() sharedDomain.ID      { return e.CreatedBy }
func (e ListingCreatedEvent) GetTenantID() sharedDomain.ID    { return e.TenantID }
func (e ListingCreatedEvent) GetPayload() interface{}         { return e }

// ListingPublishedEvent is published when a listing is published.
type ListingPublishedEvent struct {
	ListingID    sharedDomain.ID `json:"listing_id"`
	PropertyID   sharedDomain.ID `json:"property_id"`
	EngagementID sharedDomain.ID `json:"engagement_id"`
	TenantID     sharedDomain.ID `json:"tenant_id"`
	AskingPrice  json.RawMessage `json:"asking_price"`
	PublishedBy  sharedDomain.ID `json:"published_by"`
	PublishedAt  time.Time       `json:"published_at"`
}

func NewListingPublishedEvent(listing *SalesListing, userID sharedDomain.ID) ListingPublishedEvent {
	return ListingPublishedEvent{
		ListingID:    listing.ID,
		PropertyID:   listing.PropertyID,
		EngagementID: listing.EngagementID,
		TenantID:     listing.TenantID,
		AskingPrice:  listing.AskingPrice,
		PublishedBy:  userID,
		PublishedAt:  time.Now().UTC(),
	}
}

func (e ListingPublishedEvent) GetEventID() sharedDomain.ID     { return sharedDomain.NewID() }
func (e ListingPublishedEvent) GetEventType() string            { return "sales.listing.published" }
func (e ListingPublishedEvent) GetAggregateID() sharedDomain.ID { return e.ListingID }
func (e ListingPublishedEvent) GetAggregateType() string        { return "listing" }
func (e ListingPublishedEvent) GetOccurredAt() time.Time        { return e.PublishedAt }
func (e ListingPublishedEvent) GetUserID() sharedDomain.ID      { return e.PublishedBy }
func (e ListingPublishedEvent) GetTenantID() sharedDomain.ID    { return e.TenantID }
func (e ListingPublishedEvent) GetPayload() interface{}         { return e }

// ListingPausedEvent is published when a listing is paused.
type ListingPausedEvent struct {
	ListingID    sharedDomain.ID `json:"listing_id"`
	PropertyID   sharedDomain.ID `json:"property_id"`
	EngagementID sharedDomain.ID `json:"engagement_id"`
	TenantID     sharedDomain.ID `json:"tenant_id"`
	PausedBy     sharedDomain.ID `json:"paused_by"`
	PausedAt     time.Time       `json:"paused_at"`
}

func NewListingPausedEvent(listing *SalesListing, userID sharedDomain.ID) ListingPausedEvent {
	return ListingPausedEvent{
		ListingID:    listing.ID,
		PropertyID:   listing.PropertyID,
		EngagementID: listing.EngagementID,
		TenantID:     listing.TenantID,
		PausedBy:     userID,
		PausedAt:     time.Now().UTC(),
	}
}

func (e ListingPausedEvent) GetEventID() sharedDomain.ID     { return sharedDomain.NewID() }
func (e ListingPausedEvent) GetEventType() string            { return "sales.listing.paused" }
func (e ListingPausedEvent) GetAggregateID() sharedDomain.ID { return e.ListingID }
func (e ListingPausedEvent) GetAggregateType() string        { return "listing" }
func (e ListingPausedEvent) GetOccurredAt() time.Time        { return e.PausedAt }
func (e ListingPausedEvent) GetUserID() sharedDomain.ID      { return e.PausedBy }
func (e ListingPausedEvent) GetTenantID() sharedDomain.ID    { return e.TenantID }
func (e ListingPausedEvent) GetPayload() interface{}         { return e }

// ListingWithdrawnEvent is published when a listing is withdrawn.
type ListingWithdrawnEvent struct {
	ListingID    sharedDomain.ID `json:"listing_id"`
	PropertyID   sharedDomain.ID `json:"property_id"`
	EngagementID sharedDomain.ID `json:"engagement_id"`
	TenantID     sharedDomain.ID `json:"tenant_id"`
	WithdrawnBy  sharedDomain.ID `json:"withdrawn_by"`
	WithdrawnAt  time.Time       `json:"withdrawn_at"`
}

func NewListingWithdrawnEvent(listing *SalesListing, userID sharedDomain.ID) ListingWithdrawnEvent {
	return ListingWithdrawnEvent{
		ListingID:    listing.ID,
		PropertyID:   listing.PropertyID,
		EngagementID: listing.EngagementID,
		TenantID:     listing.TenantID,
		WithdrawnBy:  userID,
		WithdrawnAt:  time.Now().UTC(),
	}
}

func (e ListingWithdrawnEvent) GetEventID() sharedDomain.ID     { return sharedDomain.NewID() }
func (e ListingWithdrawnEvent) GetEventType() string            { return "sales.listing.withdrawn" }
func (e ListingWithdrawnEvent) GetAggregateID() sharedDomain.ID { return e.ListingID }
func (e ListingWithdrawnEvent) GetAggregateType() string        { return "listing" }
func (e ListingWithdrawnEvent) GetOccurredAt() time.Time        { return e.WithdrawnAt }
func (e ListingWithdrawnEvent) GetUserID() sharedDomain.ID      { return e.WithdrawnBy }
func (e ListingWithdrawnEvent) GetTenantID() sharedDomain.ID    { return e.TenantID }
func (e ListingWithdrawnEvent) GetPayload() interface{}         { return e }

// ListingSoldEvent is published when a listing is marked as sold.
type ListingSoldEvent struct {
	ListingID      sharedDomain.ID `json:"listing_id"`
	PropertyID     sharedDomain.ID `json:"property_id"`
	EngagementID   sharedDomain.ID `json:"engagement_id"`
	TenantID       sharedDomain.ID `json:"tenant_id"`
	SalePrice      json.RawMessage `json:"sale_price"`
	CommissionRate float64         `json:"commission_rate"`
	SoldBy         sharedDomain.ID `json:"sold_by"`
	SoldAt         time.Time       `json:"sold_at"`
}

func NewListingSoldEvent(listing *SalesListing, userID sharedDomain.ID, salePrice json.RawMessage) ListingSoldEvent {
	return ListingSoldEvent{
		ListingID:      listing.ID,
		PropertyID:     listing.PropertyID,
		EngagementID:   listing.EngagementID,
		TenantID:       listing.TenantID,
		SalePrice:      salePrice,
		CommissionRate: listing.CommissionRate,
		SoldBy:         userID,
		SoldAt:         time.Now().UTC(),
	}
}

func (e ListingSoldEvent) GetEventID() sharedDomain.ID     { return sharedDomain.NewID() }
func (e ListingSoldEvent) GetEventType() string            { return "sales.listing.sold" }
func (e ListingSoldEvent) GetAggregateID() sharedDomain.ID { return e.ListingID }
func (e ListingSoldEvent) GetAggregateType() string        { return "listing" }
func (e ListingSoldEvent) GetOccurredAt() time.Time        { return e.SoldAt }
func (e ListingSoldEvent) GetUserID() sharedDomain.ID      { return e.SoldBy }
func (e ListingSoldEvent) GetTenantID() sharedDomain.ID    { return e.TenantID }
func (e ListingSoldEvent) GetPayload() interface{}         { return e }

// ViewingScheduledEvent is published when a viewing is scheduled.
type ViewingScheduledEvent struct {
	ViewingID    sharedDomain.ID `json:"viewing_id"`
	ListingID    sharedDomain.ID `json:"listing_id"`
	EngagementID sharedDomain.ID `json:"engagement_id"`
	TenantID     sharedDomain.ID `json:"tenant_id"`
	ViewerName   string          `json:"viewer_name"`
	ScheduledAt  time.Time       `json:"scheduled_at"`
	ScheduledBy  sharedDomain.ID `json:"scheduled_by"`
	EventTime    time.Time       `json:"event_time"`
}

func NewViewingScheduledEvent(viewing *SalesViewing, userID sharedDomain.ID) ViewingScheduledEvent {
	return ViewingScheduledEvent{
		ViewingID:    viewing.ID,
		ListingID:    viewing.ListingID,
		EngagementID: viewing.EngagementID,
		TenantID:     viewing.TenantID,
		ViewerName:   viewing.ViewerName,
		ScheduledAt:  viewing.ScheduledAt,
		ScheduledBy:  userID,
		EventTime:    time.Now().UTC(),
	}
}

func (e ViewingScheduledEvent) GetEventID() sharedDomain.ID     { return sharedDomain.NewID() }
func (e ViewingScheduledEvent) GetEventType() string            { return "sales.viewing.scheduled" }
func (e ViewingScheduledEvent) GetAggregateID() sharedDomain.ID { return e.ViewingID }
func (e ViewingScheduledEvent) GetAggregateType() string        { return "viewing" }
func (e ViewingScheduledEvent) GetOccurredAt() time.Time        { return e.EventTime }
func (e ViewingScheduledEvent) GetUserID() sharedDomain.ID      { return e.ScheduledBy }
func (e ViewingScheduledEvent) GetTenantID() sharedDomain.ID    { return e.TenantID }
func (e ViewingScheduledEvent) GetPayload() interface{}         { return e }

// ViewingCompletedEvent is published when a viewing is completed.
type ViewingCompletedEvent struct {
	ViewingID    sharedDomain.ID `json:"viewing_id"`
	ListingID    sharedDomain.ID `json:"listing_id"`
	EngagementID sharedDomain.ID `json:"engagement_id"`
	TenantID     sharedDomain.ID `json:"tenant_id"`
	Rating       *int            `json:"rating,omitempty"`
	CompletedBy  sharedDomain.ID `json:"completed_by"`
	CompletedAt  time.Time       `json:"completed_at"`
}

func NewViewingCompletedEvent(viewing *SalesViewing, userID sharedDomain.ID) ViewingCompletedEvent {
	return ViewingCompletedEvent{
		ViewingID:    viewing.ID,
		ListingID:    viewing.ListingID,
		EngagementID: viewing.EngagementID,
		TenantID:     viewing.TenantID,
		Rating:       viewing.Rating,
		CompletedBy:  userID,
		CompletedAt:  time.Now().UTC(),
	}
}

func (e ViewingCompletedEvent) GetEventID() sharedDomain.ID     { return sharedDomain.NewID() }
func (e ViewingCompletedEvent) GetEventType() string            { return "sales.viewing.completed" }
func (e ViewingCompletedEvent) GetAggregateID() sharedDomain.ID { return e.ViewingID }
func (e ViewingCompletedEvent) GetAggregateType() string        { return "viewing" }
func (e ViewingCompletedEvent) GetOccurredAt() time.Time        { return e.CompletedAt }
func (e ViewingCompletedEvent) GetUserID() sharedDomain.ID      { return e.CompletedBy }
func (e ViewingCompletedEvent) GetTenantID() sharedDomain.ID    { return e.TenantID }
func (e ViewingCompletedEvent) GetPayload() interface{}         { return e }

// ViewingCancelledEvent is published when a viewing is cancelled.
type ViewingCancelledEvent struct {
	ViewingID    sharedDomain.ID `json:"viewing_id"`
	ListingID    sharedDomain.ID `json:"listing_id"`
	EngagementID sharedDomain.ID `json:"engagement_id"`
	TenantID     sharedDomain.ID `json:"tenant_id"`
	CancelledBy  sharedDomain.ID `json:"cancelled_by"`
	CancelledAt  time.Time       `json:"cancelled_at"`
}

func NewViewingCancelledEvent(viewing *SalesViewing, userID sharedDomain.ID) ViewingCancelledEvent {
	return ViewingCancelledEvent{
		ViewingID:    viewing.ID,
		ListingID:    viewing.ListingID,
		EngagementID: viewing.EngagementID,
		TenantID:     viewing.TenantID,
		CancelledBy:  userID,
		CancelledAt:  time.Now().UTC(),
	}
}

func (e ViewingCancelledEvent) GetEventID() sharedDomain.ID     { return sharedDomain.NewID() }
func (e ViewingCancelledEvent) GetEventType() string            { return "sales.viewing.cancelled" }
func (e ViewingCancelledEvent) GetAggregateID() sharedDomain.ID { return e.ViewingID }
func (e ViewingCancelledEvent) GetAggregateType() string        { return "viewing" }
func (e ViewingCancelledEvent) GetOccurredAt() time.Time        { return e.CancelledAt }
func (e ViewingCancelledEvent) GetUserID() sharedDomain.ID      { return e.CancelledBy }
func (e ViewingCancelledEvent) GetTenantID() sharedDomain.ID    { return e.TenantID }
func (e ViewingCancelledEvent) GetPayload() interface{}         { return e }

// OfferSubmittedEvent is published when an offer is submitted.
type OfferSubmittedEvent struct {
	OfferID      sharedDomain.ID `json:"offer_id"`
	ListingID    sharedDomain.ID `json:"listing_id"`
	EngagementID sharedDomain.ID `json:"engagement_id"`
	TenantID     sharedDomain.ID `json:"tenant_id"`
	BuyerName    string          `json:"buyer_name"`
	OfferAmount  json.RawMessage `json:"offer_amount"`
	SubmittedBy  sharedDomain.ID `json:"submitted_by"`
	SubmittedAt  time.Time       `json:"submitted_at"`
}

func NewOfferSubmittedEvent(offer *SalesOffer, userID sharedDomain.ID) OfferSubmittedEvent {
	return OfferSubmittedEvent{
		OfferID:      offer.ID,
		ListingID:    offer.ListingID,
		EngagementID: offer.EngagementID,
		TenantID:     offer.TenantID,
		BuyerName:    offer.BuyerName,
		OfferAmount:  offer.OfferAmount,
		SubmittedBy:  userID,
		SubmittedAt:  time.Now().UTC(),
	}
}

func (e OfferSubmittedEvent) GetEventID() sharedDomain.ID     { return sharedDomain.NewID() }
func (e OfferSubmittedEvent) GetEventType() string            { return "sales.offer.submitted" }
func (e OfferSubmittedEvent) GetAggregateID() sharedDomain.ID { return e.OfferID }
func (e OfferSubmittedEvent) GetAggregateType() string        { return "offer" }
func (e OfferSubmittedEvent) GetOccurredAt() time.Time        { return e.SubmittedAt }
func (e OfferSubmittedEvent) GetUserID() sharedDomain.ID      { return e.SubmittedBy }
func (e OfferSubmittedEvent) GetTenantID() sharedDomain.ID    { return e.TenantID }
func (e OfferSubmittedEvent) GetPayload() interface{}         { return e }

// OfferAcceptedEvent is published when an offer is accepted.
type OfferAcceptedEvent struct {
	OfferID      sharedDomain.ID `json:"offer_id"`
	ListingID    sharedDomain.ID `json:"listing_id"`
	EngagementID sharedDomain.ID `json:"engagement_id"`
	TenantID     sharedDomain.ID `json:"tenant_id"`
	OfferAmount  json.RawMessage `json:"offer_amount"`
	AcceptedBy   sharedDomain.ID `json:"accepted_by"`
	AcceptedAt   time.Time       `json:"accepted_at"`
}

func NewOfferAcceptedEvent(offer *SalesOffer, userID sharedDomain.ID) OfferAcceptedEvent {
	return OfferAcceptedEvent{
		OfferID:      offer.ID,
		ListingID:    offer.ListingID,
		EngagementID: offer.EngagementID,
		TenantID:     offer.TenantID,
		OfferAmount:  offer.OfferAmount,
		AcceptedBy:   userID,
		AcceptedAt:   time.Now().UTC(),
	}
}

func (e OfferAcceptedEvent) GetEventID() sharedDomain.ID     { return sharedDomain.NewID() }
func (e OfferAcceptedEvent) GetEventType() string            { return "sales.offer.accepted" }
func (e OfferAcceptedEvent) GetAggregateID() sharedDomain.ID { return e.OfferID }
func (e OfferAcceptedEvent) GetAggregateType() string        { return "offer" }
func (e OfferAcceptedEvent) GetOccurredAt() time.Time        { return e.AcceptedAt }
func (e OfferAcceptedEvent) GetUserID() sharedDomain.ID      { return e.AcceptedBy }
func (e OfferAcceptedEvent) GetTenantID() sharedDomain.ID    { return e.TenantID }
func (e OfferAcceptedEvent) GetPayload() interface{}         { return e }

// OfferRejectedEvent is published when an offer is rejected.
type OfferRejectedEvent struct {
	OfferID      sharedDomain.ID `json:"offer_id"`
	ListingID    sharedDomain.ID `json:"listing_id"`
	EngagementID sharedDomain.ID `json:"engagement_id"`
	TenantID     sharedDomain.ID `json:"tenant_id"`
	RejectedBy   sharedDomain.ID `json:"rejected_by"`
	RejectedAt   time.Time       `json:"rejected_at"`
}

func NewOfferRejectedEvent(offer *SalesOffer, userID sharedDomain.ID) OfferRejectedEvent {
	return OfferRejectedEvent{
		OfferID:      offer.ID,
		ListingID:    offer.ListingID,
		EngagementID: offer.EngagementID,
		TenantID:     offer.TenantID,
		RejectedBy:   userID,
		RejectedAt:   time.Now().UTC(),
	}
}

func (e OfferRejectedEvent) GetEventID() sharedDomain.ID     { return sharedDomain.NewID() }
func (e OfferRejectedEvent) GetEventType() string            { return "sales.offer.rejected" }
func (e OfferRejectedEvent) GetAggregateID() sharedDomain.ID { return e.OfferID }
func (e OfferRejectedEvent) GetAggregateType() string        { return "offer" }
func (e OfferRejectedEvent) GetOccurredAt() time.Time        { return e.RejectedAt }
func (e OfferRejectedEvent) GetUserID() sharedDomain.ID      { return e.RejectedBy }
func (e OfferRejectedEvent) GetTenantID() sharedDomain.ID    { return e.TenantID }
func (e OfferRejectedEvent) GetPayload() interface{}         { return e }

// OfferCounteredEvent is published when an offer is countered.
type OfferCounteredEvent struct {
	OfferID        sharedDomain.ID `json:"offer_id"`
	ListingID      sharedDomain.ID `json:"listing_id"`
	EngagementID   sharedDomain.ID `json:"engagement_id"`
	TenantID       sharedDomain.ID `json:"tenant_id"`
	OriginalAmount json.RawMessage `json:"original_amount"`
	CounterAmount  json.RawMessage `json:"counter_amount"`
	CounteredBy    sharedDomain.ID `json:"countered_by"`
	CounteredAt    time.Time       `json:"countered_at"`
}

func NewOfferCounteredEvent(
	offer *SalesOffer,
	userID sharedDomain.ID,
	originalAmount, counterAmount json.RawMessage,
) OfferCounteredEvent {
	return OfferCounteredEvent{
		OfferID:        offer.ID,
		ListingID:      offer.ListingID,
		EngagementID:   offer.EngagementID,
		TenantID:       offer.TenantID,
		OriginalAmount: originalAmount,
		CounterAmount:  counterAmount,
		CounteredBy:    userID,
		CounteredAt:    time.Now().UTC(),
	}
}

func (e OfferCounteredEvent) GetEventID() sharedDomain.ID     { return sharedDomain.NewID() }
func (e OfferCounteredEvent) GetEventType() string            { return "sales.offer.countered" }
func (e OfferCounteredEvent) GetAggregateID() sharedDomain.ID { return e.OfferID }
func (e OfferCounteredEvent) GetAggregateType() string        { return "offer" }
func (e OfferCounteredEvent) GetOccurredAt() time.Time        { return e.CounteredAt }
func (e OfferCounteredEvent) GetUserID() sharedDomain.ID      { return e.CounteredBy }
func (e OfferCounteredEvent) GetTenantID() sharedDomain.ID    { return e.TenantID }
func (e OfferCounteredEvent) GetPayload() interface{}         { return e }

// SaleCompletedEvent is published when a sale transaction is completed.
type SaleCompletedEvent struct {
	TransactionID    sharedDomain.ID `json:"transaction_id"`
	ListingID        sharedDomain.ID `json:"listing_id"`
	EngagementID     sharedDomain.ID `json:"engagement_id"`
	TenantID         sharedDomain.ID `json:"tenant_id"`
	SalePrice        json.RawMessage `json:"sale_price"`
	CommissionAmount json.RawMessage `json:"commission_amount"`
	CompletedBy      sharedDomain.ID `json:"completed_by"`
	CompletedAt      time.Time       `json:"completed_at"`
}

func NewSaleCompletedEvent(transaction *SalesTransaction, userID sharedDomain.ID) SaleCompletedEvent {
	return SaleCompletedEvent{
		TransactionID:    transaction.ID,
		ListingID:        transaction.ListingID,
		EngagementID:     transaction.EngagementID,
		TenantID:         transaction.TenantID,
		SalePrice:        transaction.SalePrice,
		CommissionAmount: transaction.CommissionAmount,
		CompletedBy:      userID,
		CompletedAt:      time.Now().UTC(),
	}
}

func (e SaleCompletedEvent) GetEventID() sharedDomain.ID     { return sharedDomain.NewID() }
func (e SaleCompletedEvent) GetEventType() string            { return "sales.transaction.completed" }
func (e SaleCompletedEvent) GetAggregateID() sharedDomain.ID { return e.TransactionID }
func (e SaleCompletedEvent) GetAggregateType() string        { return "transaction" }
func (e SaleCompletedEvent) GetOccurredAt() time.Time        { return e.CompletedAt }
func (e SaleCompletedEvent) GetUserID() sharedDomain.ID      { return e.CompletedBy }
func (e SaleCompletedEvent) GetTenantID() sharedDomain.ID    { return e.TenantID }
func (e SaleCompletedEvent) GetPayload() interface{}         { return e }
