package domain

import (
	"encoding/json"
	"fmt"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

// SalesOffer represents an offer made on a sales listing.
type SalesOffer struct {
	sharedDomain.AggregateRoot

	ListingID    sharedDomain.ID  `json:"listing_id"`
	EngagementID sharedDomain.ID  `json:"engagement_id"`
	BuyerID      *sharedDomain.ID `json:"buyer_id,omitempty"`

	// Buyer information
	BuyerName  string `json:"buyer_name"`
	BuyerPhone string `json:"buyer_phone"`
	BuyerEmail string `json:"buyer_email"`

	// Offer details - stored as JSONB
	OfferAmount json.RawMessage `json:"offer_amount"`
	Status      OfferStatus     `json:"status"`

	// Conditions and financing
	Conditions    string          `json:"conditions,omitempty"`
	CashOffer     bool            `json:"cash_offer"`
	FinancingType string          `json:"financing_type,omitempty"`
	DownPayment   json.RawMessage `json:"down_payment,omitempty"`

	// Counter offer
	CounterAmount json.RawMessage `json:"counter_amount,omitempty"`

	// Timestamps
	SubmittedAt *time.Time `json:"submitted_at"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
	RespondedAt *time.Time `json:"responded_at,omitempty"`

	// Notes
	AgentNotes string `json:"agent_notes,omitempty"`

	// Optimistic locking
	Version int `json:"version"`
}

// TableName returns the GORM table name.
func (SalesOffer) TableName() string {
	return "sales.offers"
}

// NewSalesOffer creates a new sales offer in pending status.
func NewSalesOffer(
	listingID, engagementID, tenantID, createdBy sharedDomain.ID,
	buyerName string,
	offerAmount json.RawMessage,
) (*SalesOffer, error) {
	if listingID.IsEmpty() {
		return nil, fmt.Errorf("listing ID is required")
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
	if buyerName == "" {
		return nil, fmt.Errorf("buyer name is required")
	}
	if offerAmount == nil || len(offerAmount) == 0 {
		return nil, fmt.Errorf("offer amount is required")
	}

	now := time.Now().UTC()
	offer := &SalesOffer{
		AggregateRoot: sharedDomain.NewAggregateRoot(sharedDomain.NewID(), tenantID, createdBy),
		ListingID:     listingID,
		EngagementID:  engagementID,
		BuyerName:     buyerName,
		OfferAmount:   offerAmount,
		Status:        OfferStatusPending,
		SubmittedAt:   &now,
		Version:       0,
	}

	offer.AddEvent(NewOfferSubmittedEvent(offer, createdBy))
	return offer, nil
}

// Accept transitions the offer to accepted status.
func (o *SalesOffer) Accept(userID sharedDomain.ID) error {
	if !o.Status.CanTransitionTo(OfferStatusAccepted) {
		return fmt.Errorf("cannot accept offer with status %s", o.Status)
	}

	o.Status = OfferStatusAccepted
	now := time.Now().UTC()
	o.RespondedAt = &now
	o.UpdatedBy = userID
	o.UpdatedAt = now
	o.Version++

	o.AddEvent(NewOfferAcceptedEvent(o, userID))
	return nil
}

// Reject transitions the offer to rejected status.
func (o *SalesOffer) Reject(userID sharedDomain.ID) error {
	if !o.Status.CanTransitionTo(OfferStatusRejected) {
		return fmt.Errorf("cannot reject offer with status %s", o.Status)
	}

	o.Status = OfferStatusRejected
	now := time.Now().UTC()
	o.RespondedAt = &now
	o.UpdatedBy = userID
	o.UpdatedAt = now
	o.Version++

	o.AddEvent(NewOfferRejectedEvent(o, userID))
	return nil
}

// Counter transitions the offer to countered status with a new amount.
func (o *SalesOffer) Counter(userID sharedDomain.ID, counterAmount json.RawMessage) error {
	if !o.Status.CanTransitionTo(OfferStatusCountered) {
		return fmt.Errorf("cannot counter offer with status %s", o.Status)
	}
	if counterAmount == nil || len(counterAmount) == 0 {
		return fmt.Errorf("counter amount is required")
	}

	originalAmount := o.OfferAmount
	o.Status = OfferStatusCountered
	o.CounterAmount = counterAmount
	now := time.Now().UTC()
	o.RespondedAt = &now
	o.UpdatedBy = userID
	o.UpdatedAt = now
	o.Version++

	o.AddEvent(NewOfferCounteredEvent(o, userID, originalAmount, counterAmount))
	return nil
}

// Withdraw transitions the offer to withdrawn status.
func (o *SalesOffer) Withdraw(userID sharedDomain.ID) error {
	if !o.Status.CanTransitionTo(OfferStatusWithdrawn) {
		return fmt.Errorf("cannot withdraw offer with status %s", o.Status)
	}

	o.Status = OfferStatusWithdrawn
	o.UpdatedBy = userID
	o.UpdatedAt = time.Now().UTC()
	o.Version++

	return nil
}

// IsAccepted returns true if the offer has been accepted.
func (o *SalesOffer) IsAccepted() bool {
	return o.Status == OfferStatusAccepted
}

// IsPending returns true if the offer is pending a response.
func (o *SalesOffer) IsPending() bool {
	return o.Status == OfferStatusPending
}

// IsCountered returns true if the offer has been countered.
func (o *SalesOffer) IsCountered() bool {
	return o.Status == OfferStatusCountered
}
