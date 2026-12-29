package services

import (
	"context"
	"encoding/json"
	"fmt"
	"maagi/internal/shared/application/persistence"
	"maagi/internal/shared/infrastructure/messaging/outbox"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"

	financialServices "maagi/internal/modules/financial/application/services"
	financialDomain "maagi/internal/modules/financial/domain"
	salesDomain "maagi/internal/modules/sales/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// salesOfferAltBTotal counts AcceptOffer calls routed through TransactionService
// (Alt-B path). Labels: tenant (first 8 chars of tenant UUID), success (true/false).
var salesOfferAltBTotal = promauto.NewCounterVec(
	prometheus.CounterOpts{
		Name: "sales_offer_alt_b_transactions_total",
		Help: "Total AcceptOffer calls routed through TransactionService.CreateTransaction (Alt-B path).",
	},
	[]string{"tenant", "success"},
)

// SubmitOfferRequest is the request DTO for submitting an offer.
type SubmitOfferRequest struct {
	ListingID     sharedDomain.ID `json:"listing_id" binding:"required"`
	EngagementID  sharedDomain.ID `json:"engagement_id" binding:"required"`
	BuyerName     string          `json:"buyer_name" binding:"required"`
	BuyerPhone    string          `json:"buyer_phone,omitempty"`
	BuyerEmail    string          `json:"buyer_email,omitempty"`
	OfferAmount   json.RawMessage `json:"offer_amount" binding:"required"`
	Conditions    string          `json:"conditions,omitempty"`
	CashOffer     bool            `json:"cash_offer,omitempty"`
	FinancingType string          `json:"financing_type,omitempty"`
	DownPayment   json.RawMessage `json:"down_payment,omitempty"`
	ExpiresAt     *time.Time      `json:"expires_at,omitempty"`
	AgentNotes    string          `json:"agent_notes,omitempty"`
}

// CounterOfferRequest is the request DTO for countering an offer.
type CounterOfferRequest struct {
	CounterAmount json.RawMessage `json:"counter_amount" binding:"required"`
}

// OfferResponse is the response DTO for a single offer.
type OfferResponse struct {
	ID            sharedDomain.ID  `json:"id"`
	TenantID      sharedDomain.ID  `json:"tenant_id"`
	ListingID     sharedDomain.ID  `json:"listing_id"`
	EngagementID  sharedDomain.ID  `json:"engagement_id"`
	BuyerID       *sharedDomain.ID `json:"buyer_id,omitempty"`
	BuyerName     string           `json:"buyer_name"`
	BuyerPhone    string           `json:"buyer_phone,omitempty"`
	BuyerEmail    string           `json:"buyer_email,omitempty"`
	OfferAmount   json.RawMessage  `json:"offer_amount"`
	Status        string           `json:"status"`
	Conditions    string           `json:"conditions,omitempty"`
	CashOffer     bool             `json:"cash_offer"`
	FinancingType string           `json:"financing_type,omitempty"`
	DownPayment   json.RawMessage  `json:"down_payment,omitempty"`
	CounterAmount json.RawMessage  `json:"counter_amount,omitempty"`
	SubmittedAt   *time.Time       `json:"submitted_at,omitempty"`
	ExpiresAt     *time.Time       `json:"expires_at,omitempty"`
	RespondedAt   *time.Time       `json:"responded_at,omitempty"`
	AgentNotes    string           `json:"agent_notes,omitempty"`
	Version       int              `json:"version"`
	CreatedAt     time.Time        `json:"created_at"`
	UpdatedAt     time.Time        `json:"updated_at"`
	CreatedBy     sharedDomain.ID  `json:"created_by"`
	UpdatedBy     sharedDomain.ID  `json:"updated_by"`
}

// SalesOfferService provides application-level operations for sales offers.
type SalesOfferService struct {
	offerRepo          salesDomain.SalesOfferRepository
	listingRepo        salesDomain.SalesListingRepository
	transactionService *financialServices.TransactionService // required; AcceptOffer fails loud if nil
	commissionResolver *financialServices.CommissionResolver // optional: the sales engagement's commission
	logger             sharedDomain.Logger

	// altBOverrideForTest is set only in unit tests (same package) to intercept the
	// transaction routing without requiring a real TransactionService + database.
	// In production this field is always nil.
	altBOverrideForTest func(ctx context.Context, req financialServices.CreateTransactionRequest, tenantID sharedDomain.ID) error
	events              salesEvents // the aggregates' events go to the outbox with each save
}

// WithEvents wires the outbox the offers' domain events are written to, in
// the same transaction as each save. Returns the receiver.
func (s *SalesOfferService) WithEvents(tx persistence.TxManager, w outbox.Writer) *SalesOfferService {
	s.events = salesEvents{tx: tx, outbox: w}
	return s
}

// WithCommissionResolver lets an accepted offer charge its sales engagement's
// commission (percentage, fixed or tiered on the sale price). Without it, or
// when the engagement has no commission of its own, the listing's rate applies.
func (s *SalesOfferService) WithCommissionResolver(r *financialServices.CommissionResolver) *SalesOfferService {
	s.commissionResolver = r
	return s
}

// commissionRate is the commission rate (percent of the sale price) the sale is
// charged at: the sales engagement's own commission rule when it has one, else
// the listing's rate. A fixed or tiered rule is expressed as the rate it comes to
// on this price, so the transaction posts it like any rate.
func (s *SalesOfferService) commissionRate(ctx context.Context, tenantID sharedDomain.ID, listing *salesDomain.SalesListing, price sharedDomain.Money) float64 {
	if s.commissionResolver == nil || listing.EngagementID.IsEmpty() || price.Amount <= 0 {
		return listing.CommissionRate
	}
	engagementID := listing.EngagementID
	rule, err := s.commissionResolver.Resolve(ctx, tenantID,
		financialDomain.CommissionScopeChain{EngagementID: &engagementID},
		financialDomain.CommissionKindManagement, time.Now().UTC())
	if err != nil {
		s.logWarn("AcceptOffer: sales engagement commission lookup failed — using the listing rate",
			sharedDomain.Field{Key: "engagement_id", Value: engagementID.String()},
			sharedDomain.Field{Key: "error", Value: err.Error()})
		return listing.CommissionRate
	}
	// Only the engagement's own rule: the agency default is a rental rate.
	if rule == nil || rule.Scope != financialDomain.CommissionScopeEngagement {
		return listing.CommissionRate
	}
	commission := rule.Compute(price.Amount, price.Amount)
	return float64(commission) / float64(price.Amount) * 100
}

// NewSalesOfferService creates a new SalesOfferService.
func NewSalesOfferService(
	offerRepo salesDomain.SalesOfferRepository,
	listingRepo salesDomain.SalesListingRepository,
) *SalesOfferService {
	return &SalesOfferService{
		offerRepo:   offerRepo,
		listingRepo: listingRepo,
	}
}

// WithTransactionService injects the financial TransactionService into the
// SalesOfferService. Call this in the bootstrap after both modules are
// initialised. It is a no-op when s is nil.
func (s *SalesOfferService) WithTransactionService(svc *financialServices.TransactionService) {
	if s == nil {
		return
	}
	s.transactionService = svc
}

// WithLogger injects a logger. Falls back to no-op when not set.
func (s *SalesOfferService) WithLogger(l sharedDomain.Logger) {
	if s == nil {
		return
	}
	s.logger = l
}

// logWarn emits a warning if a logger has been injected; silently no-ops otherwise.
func (s *SalesOfferService) logWarn(msg string, fields ...sharedDomain.Field) {
	if s.logger != nil {
		s.logger.Warn(msg, fields...)
	}
}

// SubmitOffer creates a new offer on a listing.
func (s *SalesOfferService) SubmitOffer(
	ctx context.Context,
	tenantID, userID, engagementID sharedDomain.ID,
	req SubmitOfferRequest,
) (*OfferResponse, error) {
	// Validate listing exists
	listing, err := s.listingRepo.FindByID(ctx, req.ListingID, tenantID)
	if err != nil {
		return nil, err
	}

	// Validate listing is active
	if !listing.IsActive() {
		return nil, fmt.Errorf("listing is not active")
	}

	// Create offer
	offer, err := salesDomain.NewSalesOffer(
		req.ListingID,
		engagementID,
		tenantID,
		userID,
		req.BuyerName,
		req.OfferAmount,
	)
	if err != nil {
		return nil, err
	}

	// Set optional fields
	if req.BuyerPhone != "" {
		offer.BuyerPhone = req.BuyerPhone
	}
	if req.BuyerEmail != "" {
		offer.BuyerEmail = req.BuyerEmail
	}
	if req.Conditions != "" {
		offer.Conditions = req.Conditions
	}
	offer.CashOffer = req.CashOffer
	if req.FinancingType != "" {
		offer.FinancingType = req.FinancingType
	}
	if req.DownPayment != nil && len(req.DownPayment) > 0 {
		offer.DownPayment = req.DownPayment
	}
	if req.ExpiresAt != nil {
		offer.ExpiresAt = req.ExpiresAt
	}
	if req.AgentNotes != "" {
		offer.AgentNotes = req.AgentNotes
	}

	// Save offer
	if err := s.events.save(ctx, offer, func(ctx context.Context) error { return s.offerRepo.Create(ctx, offer) }); err != nil {
		return nil, fmt.Errorf("failed to create offer: %w", err)
	}

	// Increment listing inquiry count
	listing.IncrementInquiryCount()
	if err := s.events.save(ctx, listing, func(ctx context.Context) error { return s.listingRepo.Update(ctx, listing) }); err != nil {
		return nil, fmt.Errorf("failed to update listing inquiry count: %w", err)
	}

	return toOfferResponse(offer), nil
}

// GetOffer returns a single offer by ID.
func (s *SalesOfferService) GetOffer(ctx context.Context, tenantID, offerID sharedDomain.ID) (*OfferResponse, error) {
	offer, err := s.offerRepo.FindByID(ctx, offerID, tenantID)
	if err != nil {
		return nil, err
	}
	return toOfferResponse(offer), nil
}

// AcceptOffer accepts an offer and creates a sales transaction.
//
// The financial transaction is created via TransactionService.CreateTransaction
// with Category=sales_commission (the only path), causing the LedgerProjector (P3)
// to materialise the paired LedgerEntries automatically. AcceptOffer fails loud
// when no TransactionService has been injected.
func (s *SalesOfferService) AcceptOffer(
	ctx context.Context,
	tenantID, offerID, userID sharedDomain.ID,
) (*OfferResponse, error) {
	// Find and accept the offer
	offer, err := s.offerRepo.FindByID(ctx, offerID, tenantID)
	if err != nil {
		return nil, err
	}

	if err := offer.Accept(userID); err != nil {
		return nil, err
	}

	if err := s.events.save(ctx, offer, func(ctx context.Context) error { return s.offerRepo.Update(ctx, offer) }); err != nil {
		return nil, fmt.Errorf("failed to update offer: %w", err)
	}

	// Mark listing as sold
	listing, err := s.listingRepo.FindByID(ctx, offer.ListingID, tenantID)
	if err != nil {
		return nil, err
	}

	if err := listing.MarkSold(userID, offer.OfferAmount); err != nil {
		return nil, err
	}

	if err := s.events.save(ctx, listing, func(ctx context.Context) error { return s.listingRepo.Update(ctx, listing) }); err != nil {
		return nil, fmt.Errorf("failed to update listing: %w", err)
	}

	// Auto-reject other pending offers
	pendingOffers, err := s.offerRepo.FindPendingOffers(ctx, offer.ListingID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to find pending offers: %w", err)
	}

	for _, o := range pendingOffers {
		if o.ID != offer.ID {
			if err := o.Reject(userID); err != nil {
				// Log error but continue
				continue
			}
			if err := s.events.save(ctx, o, func(ctx context.Context) error { return s.offerRepo.Update(ctx, o) }); err != nil {
				// Log error but continue
				continue
			}
		}
	}

	// --- Transaction creation via TransactionService (Alt-B, the only path) ---
	tenantPrefix := tenantID.String()
	if len(tenantPrefix) > 8 {
		tenantPrefix = tenantPrefix[:8]
	}

	// Fail loud if the ledger pipeline is not wired — never silently skip the
	// commission transaction. (altBOverrideForTest substitutes it in unit tests.)
	if s.transactionService == nil && s.altBOverrideForTest == nil {
		s.logWarn("AcceptOffer: TransactionService is not wired — cannot post sales commission",
			sharedDomain.Field{Key: "tenant_id", Value: tenantID},
			sharedDomain.Field{Key: "offer_id", Value: offerID},
		)
		return nil, fmt.Errorf("sales offer ledger pipeline is not wired (transaction service is nil)")
	}

	if err = s.createTransactionViaService(ctx, offer, listing, tenantID, userID); err != nil {
		salesOfferAltBTotal.WithLabelValues(tenantPrefix, "false").Inc()
		return nil, err
	}
	salesOfferAltBTotal.WithLabelValues(tenantPrefix, "true").Inc()

	return toOfferResponse(offer), nil
}

// createTransactionViaService is the Alt-B path: creates the financial transaction
// through TransactionService.CreateTransaction with Category=sales_commission.
// The LedgerProjector will materialise the paired ledger entries asynchronously.
//
// In unit tests (same package), altBOverrideForTest is used instead of the real
// TransactionService so tests can run without a database.
func (s *SalesOfferService) createTransactionViaService(
	ctx context.Context,
	offer *salesDomain.SalesOffer,
	listing *salesDomain.SalesListing,
	tenantID, userID sharedDomain.ID,
) error {
	amount, err := moneyFromRawMessage(offer.OfferAmount)
	if err != nil {
		return fmt.Errorf("failed to parse offer amount: %w", err)
	}

	// Resolve client (buyer) ID — use zero ID when no buyer account is linked yet.
	clientID := sharedDomain.ID{}
	if offer.BuyerID != nil {
		clientID = *offer.BuyerID
	}

	offerIDCopy := offer.ID
	req := financialServices.CreateTransactionRequest{
		TransactionType: "sales_commission",
		Category:        financialDomain.CategorySalesCommission,
		Description:     fmt.Sprintf("Sales commission — offer accepted for listing %s", offer.ListingID),
		Amount:          amount,
		ClientID:        clientID,
		ClientName:      offer.BuyerName,
		AgentID:         userID,
		AgentName:       "Sales Agent",
		PropertyID:      listing.PropertyID,
		PropertyTitle:   listing.Title,
		CommissionRate:  s.commissionRate(ctx, tenantID, listing, amount),
		SourceType:      "sales_offer",
		SourceID:        &offerIDCopy,
		// No IdempotencyKey — offer acceptance is an explicit manual action;
		// double-click protection is handled at the HTTP layer by the offer
		// status machine (already-accepted returns an error on the second call).
	}

	// Unit-test hook: allows same-package tests to intercept the call without a DB.
	if s.altBOverrideForTest != nil {
		return s.altBOverrideForTest(ctx, req, tenantID)
	}

	_, err = s.transactionService.CreateTransaction(ctx, req, tenantID, userID)
	if err != nil {
		return fmt.Errorf("failed to create sales commission transaction: %w", err)
	}
	return nil
}

// moneyFromRawMessage unmarshals a JSONB-stored Money value from its raw JSON form.
// The stored shape is {"amount": <int64>, "currency": "<ISO4217>"}.
func moneyFromRawMessage(raw json.RawMessage) (sharedDomain.Money, error) {
	var m sharedDomain.Money
	if len(raw) == 0 {
		return m, fmt.Errorf("offer amount is empty")
	}
	if err := json.Unmarshal(raw, &m); err != nil {
		return m, fmt.Errorf("offer amount is not a valid money value: %w", err)
	}
	return m, nil
}

// RejectOffer rejects an offer.
func (s *SalesOfferService) RejectOffer(
	ctx context.Context,
	tenantID, offerID, userID sharedDomain.ID,
) (*OfferResponse, error) {
	offer, err := s.offerRepo.FindByID(ctx, offerID, tenantID)
	if err != nil {
		return nil, err
	}

	if err := offer.Reject(userID); err != nil {
		return nil, err
	}

	if err := s.events.save(ctx, offer, func(ctx context.Context) error { return s.offerRepo.Update(ctx, offer) }); err != nil {
		return nil, fmt.Errorf("failed to update offer: %w", err)
	}

	return toOfferResponse(offer), nil
}

// CounterOffer creates a counter offer.
func (s *SalesOfferService) CounterOffer(
	ctx context.Context,
	tenantID, offerID, userID sharedDomain.ID,
	req CounterOfferRequest,
) (*OfferResponse, error) {
	offer, err := s.offerRepo.FindByID(ctx, offerID, tenantID)
	if err != nil {
		return nil, err
	}

	if err := offer.Counter(userID, req.CounterAmount); err != nil {
		return nil, err
	}

	if err := s.events.save(ctx, offer, func(ctx context.Context) error { return s.offerRepo.Update(ctx, offer) }); err != nil {
		return nil, fmt.Errorf("failed to update offer: %w", err)
	}

	return toOfferResponse(offer), nil
}

// WithdrawOffer withdraws an offer.
func (s *SalesOfferService) WithdrawOffer(
	ctx context.Context,
	tenantID, offerID, userID sharedDomain.ID,
) (*OfferResponse, error) {
	offer, err := s.offerRepo.FindByID(ctx, offerID, tenantID)
	if err != nil {
		return nil, err
	}

	if err := offer.Withdraw(userID); err != nil {
		return nil, err
	}

	if err := s.events.save(ctx, offer, func(ctx context.Context) error { return s.offerRepo.Update(ctx, offer) }); err != nil {
		return nil, fmt.Errorf("failed to update offer: %w", err)
	}

	return toOfferResponse(offer), nil
}

// ListByEngagement returns all offers for a given engagement.
func (s *SalesOfferService) ListByEngagement(
	ctx context.Context,
	tenantID, engagementID sharedDomain.ID,
) ([]OfferResponse, error) {
	offers, err := s.offerRepo.FindByEngagementID(ctx, engagementID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to list offers by engagement: %w", err)
	}

	items := make([]OfferResponse, len(offers))
	for i, o := range offers {
		items[i] = *toOfferResponse(o)
	}
	return items, nil
}

// ListByListing returns all offers for a given listing.
func (s *SalesOfferService) ListByListing(
	ctx context.Context,
	tenantID, listingID sharedDomain.ID,
) ([]OfferResponse, error) {
	offers, err := s.offerRepo.FindByListingID(ctx, listingID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to list offers by listing: %w", err)
	}

	items := make([]OfferResponse, len(offers))
	for i, o := range offers {
		items[i] = *toOfferResponse(o)
	}
	return items, nil
}

func toOfferResponse(o *salesDomain.SalesOffer) *OfferResponse {
	return &OfferResponse{
		ID:            o.ID,
		TenantID:      o.TenantID,
		ListingID:     o.ListingID,
		EngagementID:  o.EngagementID,
		BuyerID:       o.BuyerID,
		BuyerName:     o.BuyerName,
		BuyerPhone:    o.BuyerPhone,
		BuyerEmail:    o.BuyerEmail,
		OfferAmount:   o.OfferAmount,
		Status:        o.Status.String(),
		Conditions:    o.Conditions,
		CashOffer:     o.CashOffer,
		FinancingType: o.FinancingType,
		DownPayment:   o.DownPayment,
		CounterAmount: o.CounterAmount,
		SubmittedAt:   o.SubmittedAt,
		ExpiresAt:     o.ExpiresAt,
		RespondedAt:   o.RespondedAt,
		AgentNotes:    o.AgentNotes,
		Version:       o.Version,
		CreatedAt:     o.CreatedAt,
		UpdatedAt:     o.UpdatedAt,
		CreatedBy:     o.CreatedBy,
		UpdatedBy:     o.UpdatedBy,
	}
}
