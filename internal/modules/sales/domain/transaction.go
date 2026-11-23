package domain

import (
	"encoding/json"
	"fmt"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

// SalesTransaction represents the final sale transaction of a property.
type SalesTransaction struct {
	sharedDomain.AggregateRoot

	ListingID    sharedDomain.ID  `json:"listing_id"`
	OfferID      *sharedDomain.ID `json:"offer_id,omitempty"`
	EngagementID sharedDomain.ID  `json:"engagement_id"`

	// Financial details - stored as JSONB
	SalePrice        json.RawMessage `json:"sale_price"`
	CommissionAmount json.RawMessage `json:"commission_amount,omitempty"`
	CommissionRate   float64         `json:"commission_rate"`

	// Status
	Status TransactionStatus `json:"status"`

	// Parties
	BuyerName string           `json:"buyer_name"`
	BuyerID   *sharedDomain.ID `json:"buyer_id,omitempty"`
	SellerID  *sharedDomain.ID `json:"seller_id,omitempty"`

	// Dates
	ClosingDate *time.Time `json:"closing_date,omitempty"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`

	// Notes
	Notes string `json:"notes,omitempty"`

	// Optimistic locking
	Version int `json:"version"`
}

// TableName returns the GORM table name.
func (SalesTransaction) TableName() string {
	return "sales.transactions"
}

// NewSalesTransaction creates a new sales transaction in pending status.
func NewSalesTransaction(
	listingID, engagementID, tenantID, createdBy sharedDomain.ID,
	buyerName string,
	salePrice json.RawMessage,
	commissionRate float64,
) (*SalesTransaction, error) {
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
	if salePrice == nil || len(salePrice) == 0 {
		return nil, fmt.Errorf("sale price is required")
	}

	transaction := &SalesTransaction{
		AggregateRoot:  sharedDomain.NewAggregateRoot(sharedDomain.NewID(), tenantID, createdBy),
		ListingID:      listingID,
		EngagementID:   engagementID,
		BuyerName:      buyerName,
		SalePrice:      salePrice,
		CommissionRate: commissionRate,
		Status:         TransactionStatusPending,
		Version:        0,
	}

	return transaction, nil
}

// StartProgress transitions the transaction to in-progress status.
func (t *SalesTransaction) StartProgress(userID sharedDomain.ID) error {
	if !t.Status.CanTransitionTo(TransactionStatusInProgress) {
		return fmt.Errorf("cannot start transaction with status %s", t.Status)
	}

	t.Status = TransactionStatusInProgress
	t.UpdatedBy = userID
	t.UpdatedAt = time.Now().UTC()
	t.Version++

	return nil
}

// Complete transitions the transaction to completed status.
func (t *SalesTransaction) Complete(userID sharedDomain.ID) error {
	if !t.Status.CanTransitionTo(TransactionStatusCompleted) {
		return fmt.Errorf("cannot complete transaction with status %s", t.Status)
	}

	t.Status = TransactionStatusCompleted
	now := time.Now().UTC()
	t.CompletedAt = &now
	t.UpdatedBy = userID
	t.UpdatedAt = now
	t.Version++

	t.AddEvent(NewSaleCompletedEvent(t, userID))
	return nil
}

// Cancel transitions the transaction to cancelled status.
func (t *SalesTransaction) Cancel(userID sharedDomain.ID) error {
	if !t.Status.CanTransitionTo(TransactionStatusCancelled) {
		return fmt.Errorf("cannot cancel transaction with status %s", t.Status)
	}

	t.Status = TransactionStatusCancelled
	t.UpdatedBy = userID
	t.UpdatedAt = time.Now().UTC()
	t.Version++

	return nil
}

// SetCommissionAmount sets the calculated commission amount.
func (t *SalesTransaction) SetCommissionAmount(amount json.RawMessage) error {
	if amount == nil || len(amount) == 0 {
		return fmt.Errorf("commission amount is required")
	}

	t.CommissionAmount = amount
	t.UpdatedAt = time.Now().UTC()
	t.Version++

	return nil
}

// IsCompleted returns true if the transaction has been completed.
func (t *SalesTransaction) IsCompleted() bool {
	return t.Status == TransactionStatusCompleted
}

// IsPending returns true if the transaction is pending.
func (t *SalesTransaction) IsPending() bool {
	return t.Status == TransactionStatusPending
}

// IsInProgress returns true if the transaction is in progress.
func (t *SalesTransaction) IsInProgress() bool {
	return t.Status == TransactionStatusInProgress
}
