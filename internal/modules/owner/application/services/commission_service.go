package services

import (
	"context"
	"fmt"
	"time"

	ownerDomain "maagi/internal/modules/owner/domain"
	"maagi/internal/shared/application/persistence"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/outbox"
)

// CommissionService handles event-driven commission operations
type CommissionService struct {
	ownerRepo   ownerDomain.OwnerRepository
	eventBus    domain.EventBus
	logger      domain.Logger
	tx          persistence.TxManager
	outboxStore outbox.Writer
}

// NewCommissionService creates a new commission service
func NewCommissionService(
	ownerRepo ownerDomain.OwnerRepository,
	eventBus domain.EventBus,
	logger domain.Logger,
	tx persistence.TxManager,
	outboxStore outbox.Writer,
) *CommissionService {
	return &CommissionService{
		ownerRepo:   ownerRepo,
		eventBus:    eventBus,
		logger:      logger,
		tx:          tx,
		outboxStore: outboxStore,
	}
}

// CalculateCommissionRequest represents a commission calculation request
type CalculateCommissionRequest struct {
	PropertyID       domain.ID                      `json:"property_id"`
	OwnerID          domain.ID                      `json:"owner_id"`
	RentAmount       domain.Money                   `json:"rent_amount"`
	CommissionType   ownerDomain.CommissionType     `json:"commission_type"`
	ScheduleType     ownerDomain.PaymentScheduleType `json:"schedule_type"`
	CalculationDate  string                         `json:"calculation_date"`
	TenantID         domain.ID                      `json:"tenant_id"`
	RequestedBy      domain.ID                      `json:"requested_by"`
}

// CommissionCalculationResponse represents the commission calculation result
type CommissionCalculationResponse struct {
	PropertyID       domain.ID                  `json:"property_id"`
	OwnerID          domain.ID                  `json:"owner_id"`
	RentAmount       domain.Money               `json:"rent_amount"`
	CommissionAmount domain.Money               `json:"commission_amount"`
	CommissionRate   float64                    `json:"commission_rate"`
	CommissionType   ownerDomain.CommissionType `json:"commission_type"`
	NetPayoutAmount  domain.Money               `json:"net_payout_amount"`
	CalculationDate  string                     `json:"calculation_date"`
	Breakdown        CommissionBreakdown        `json:"breakdown"`
}

// CommissionBreakdown provides detailed commission calculation breakdown
type CommissionBreakdown struct {
	BaseCommissionRate    float64      `json:"base_commission_rate"`
	VolumeDiscountRate    float64      `json:"volume_discount_rate"`
	LoyaltyBonusRate      float64      `json:"loyalty_bonus_rate"`
	EffectiveRate         float64      `json:"effective_rate"`
	BaseCommissionAmount  domain.Money `json:"base_commission_amount"`
	VolumeDiscountAmount  domain.Money `json:"volume_discount_amount"`
	LoyaltyBonusAmount    domain.Money `json:"loyalty_bonus_amount"`
	TotalAdjustments      domain.Money `json:"total_adjustments"`
	FinalCommissionAmount domain.Money `json:"final_commission_amount"`
}

// CommissionConfigResponse represents the commission configuration
type CommissionConfigResponse struct {
	StandardRate        float64                    `json:"standard_rate"`
	PremiumRate         float64                    `json:"premium_rate"`
	VolumeDiscountTiers []VolumeDiscountTier       `json:"volume_discount_tiers"`
	CommissionTypes     []ownerDomain.CommissionType `json:"commission_types"`
	LastUpdated         string                     `json:"last_updated"`
	UpdatedBy           string                     `json:"updated_by"`
}

// VolumeDiscountTier represents volume-based discount tiers
type VolumeDiscountTier struct {
	MinProperties int     `json:"min_properties"`
	MaxProperties int     `json:"max_properties"`
	DiscountRate  float64 `json:"discount_rate"`
	Description   string  `json:"description"`
}

// CommissionHistoryResponse represents commission history for an owner
type CommissionHistoryResponse struct {
	OwnerID           domain.ID                `json:"owner_id"`
	TotalCommissions  domain.Money             `json:"total_commissions"`
	MonthlyCommissions []MonthlyCommissionData `json:"monthly_commissions"`
	PropertyBreakdown []PropertyCommissionData `json:"property_breakdown"`
	PeriodStart       string                   `json:"period_start"`
	PeriodEnd         string                   `json:"period_end"`
}

// MonthlyCommissionData represents monthly commission data
type MonthlyCommissionData struct {
	Month            string       `json:"month"`
	Year             int          `json:"year"`
	TotalRent        domain.Money `json:"total_rent"`
	CommissionAmount domain.Money `json:"commission_amount"`
	PropertyCount    int          `json:"property_count"`
	AverageRate      float64      `json:"average_rate"`
}

// PropertyCommissionData represents property-specific commission data
type PropertyCommissionData struct {
	PropertyID       domain.ID    `json:"property_id"`
	PropertyAddress  string       `json:"property_address"`
	TotalRent        domain.Money `json:"total_rent"`
	CommissionAmount domain.Money `json:"commission_amount"`
	CommissionRate   float64      `json:"commission_rate"`
	PaymentCount     int          `json:"payment_count"`
}

// CalculateCommission calculates commission and publishes events
func (s *CommissionService) CalculateCommission(ctx context.Context, req CalculateCommissionRequest) (*CommissionCalculationResponse, error) {
	s.logger.Info("Calculating commission",
		domain.Field{Key: "property_id", Value: req.PropertyID.String()},
		domain.Field{Key: "owner_id", Value: req.OwnerID.String()},
		domain.Field{Key: "rent_amount", Value: req.RentAmount})

	// Get commission rate based on type and property count
	commissionRate, err := s.getCommissionRate(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to get commission rate: %w", err)
	}

	// Calculate commission breakdown
	breakdown := s.calculateCommissionBreakdown(req.RentAmount, commissionRate, req.OwnerID)
	
	// Calculate final amounts
	commissionAmount := breakdown.FinalCommissionAmount
	netPayoutAmount := domain.Money{
		Amount:   req.RentAmount.Amount - commissionAmount.Amount,
		Currency: req.RentAmount.Currency,
	}

	response := &CommissionCalculationResponse{
		PropertyID:       req.PropertyID,
		OwnerID:          req.OwnerID,
		RentAmount:       req.RentAmount,
		CommissionAmount: commissionAmount,
		CommissionRate:   commissionRate,
		CommissionType:   req.CommissionType,
		NetPayoutAmount:  netPayoutAmount,
		CalculationDate:  req.CalculationDate,
		Breakdown:        breakdown,
	}

	// Create commission calculated event
	event := ownerDomain.NewCommissionCalculatedEvent(
		req.PropertyID, req.OwnerID, req.TenantID, req.RequestedBy,
		req.RentAmount, commissionAmount, commissionRate, req.CommissionType)

	// Save event to outbox (no database transaction needed - this is a read-only calculation)
	// However, we still want guaranteed event delivery
	if err := s.tx.WithinTenantTx(ctx, req.TenantID.String(), func(ctx context.Context) error {
		if err := s.outboxStore.SaveEventCtx(ctx, event); err != nil {
			return fmt.Errorf("failed to save event to outbox: %w", err)
		}
		return nil
	}); err != nil {
		s.logger.Error("Failed to save commission calculated event to outbox",
			domain.Field{Key: "error", Value: err},
			domain.Field{Key: "property_id", Value: req.PropertyID.String()})
		return nil, fmt.Errorf("failed to save commission event: %w", err)
	}

	s.logger.Info("Commission calculated successfully",
		domain.Field{Key: "commission_amount", Value: commissionAmount},
		domain.Field{Key: "commission_rate", Value: commissionRate})

	return response, nil
}

// GetCommissionConfig retrieves commission configuration
func (s *CommissionService) GetCommissionConfig(ctx context.Context, tenantID domain.ID) (*CommissionConfigResponse, error) {
	s.logger.Info("Retrieving commission config",
		domain.Field{Key: "tenant_id", Value: tenantID.String()})

	// Mock configuration - in real system, this would be stored in database
	config := &CommissionConfigResponse{
		StandardRate: 0.10, // 10%
		PremiumRate:  0.08, // 8%
		VolumeDiscountTiers: []VolumeDiscountTier{
			{
				MinProperties: 1,
				MaxProperties: 5,
				DiscountRate:  0.00,
				Description:   "Standard rate",
			},
			{
				MinProperties: 6,
				MaxProperties: 15,
				DiscountRate:  0.05,
				Description:   "5% volume discount",
			},
			{
				MinProperties: 16,
				MaxProperties: 999,
				DiscountRate:  0.10,
				Description:   "10% volume discount",
			},
		},
		CommissionTypes: []ownerDomain.CommissionType{
			ownerDomain.CommissionTypeFixed,
			ownerDomain.CommissionTypePercentage,
			ownerDomain.CommissionTypeTiered,
		},
		LastUpdated: time.Now().UTC().Format("2006-01-02T15:04:05Z"),
		UpdatedBy:   "System Administrator",
	}

	return config, nil
}

// GetCommissionHistory retrieves commission history for an owner
func (s *CommissionService) GetCommissionHistory(ctx context.Context, ownerID domain.ID, periodStart, periodEnd string) (*CommissionHistoryResponse, error) {
	s.logger.Info("Retrieving commission history",
		domain.Field{Key: "owner_id", Value: ownerID.String()},
		domain.Field{Key: "period_start", Value: periodStart},
		domain.Field{Key: "period_end", Value: periodEnd})

	// Mock data - in real system, this would query the database
	response := &CommissionHistoryResponse{
		OwnerID: ownerID,
		TotalCommissions: domain.Money{
			Amount:   2450.00,
			Currency: "EUR",
		},
		MonthlyCommissions: []MonthlyCommissionData{
			{
				Month: "2024-12",
				Year:  2024,
				TotalRent: domain.Money{
					Amount:   5000.00,
					Currency: "EUR",
				},
				CommissionAmount: domain.Money{
					Amount:   450.00,
					Currency: "EUR",
				},
				PropertyCount: 3,
				AverageRate:   0.09,
			},
			{
				Month: "2025-01",
				Year:  2025,
				TotalRent: domain.Money{
					Amount:   8000.00,
					Currency: "EUR",
				},
				CommissionAmount: domain.Money{
					Amount:   720.00,
					Currency: "EUR",
				},
				PropertyCount: 4,
				AverageRate:   0.09,
			},
		},
		PropertyBreakdown: []PropertyCommissionData{
			{
				PropertyID:      domain.NewID(),
				PropertyAddress: "123 Main St, Apartment A",
				TotalRent: domain.Money{
					Amount:   2500.00,
					Currency: "EUR",
				},
				CommissionAmount: domain.Money{
					Amount:   225.00,
					Currency: "EUR",
				},
				CommissionRate: 0.09,
				PaymentCount:   2,
			},
		},
		PeriodStart: periodStart,
		PeriodEnd:   periodEnd,
	}

	return response, nil
}

// Helper methods

func (s *CommissionService) getCommissionRate(ctx context.Context, req CalculateCommissionRequest) (float64, error) {
	// Mock implementation - in real system, this would:
	// 1. Get owner's property count
	// 2. Check commission type and configuration
	// 3. Apply volume discounts and loyalty bonuses
	// 4. Return calculated rate

	baseRate := 0.10 // 10% base rate

	switch req.CommissionType {
	case ownerDomain.CommissionTypeFixed:
		return 0.08, nil // Fixed 8% rate
	case ownerDomain.CommissionTypePercentage:
		return baseRate, nil
	case ownerDomain.CommissionTypeTiered:
		// Apply volume discount based on property count
		propertyCount := s.getOwnerPropertyCount(ctx, req.OwnerID)
		if propertyCount >= 16 {
			return baseRate * 0.90, nil // 10% discount
		} else if propertyCount >= 6 {
			return baseRate * 0.95, nil // 5% discount
		}
		return baseRate, nil
	default:
		return baseRate, nil
	}
}

func (s *CommissionService) getOwnerPropertyCount(ctx context.Context, ownerID domain.ID) int {
	// Mock implementation - would query actual property count
	return 8
}

func (s *CommissionService) calculateCommissionBreakdown(rentAmount domain.Money, rate float64, ownerID domain.ID) CommissionBreakdown {
	baseCommissionAmount := domain.Money{
		Amount:   int64(float64(rentAmount.Amount) * rate),
		Currency: rentAmount.Currency,
	}

	// Apply volume discount (mock calculation)
	volumeDiscountRate := 0.05 // 5%
	volumeDiscountAmount := domain.Money{
		Amount:   int64(float64(baseCommissionAmount.Amount) * volumeDiscountRate),
		Currency: rentAmount.Currency,
	}

	// Apply loyalty bonus (mock calculation)
	loyaltyBonusRate := 0.00 // No bonus in this case
	loyaltyBonusAmount := domain.Money{
		Amount:   0,
		Currency: rentAmount.Currency,
	}

	totalAdjustments := domain.Money{
		Amount:   volumeDiscountAmount.Amount - loyaltyBonusAmount.Amount,
		Currency: rentAmount.Currency,
	}

	finalCommissionAmount := domain.Money{
		Amount:   baseCommissionAmount.Amount - totalAdjustments.Amount,
		Currency: rentAmount.Currency,
	}

	effectiveRate := float64(finalCommissionAmount.Amount) / float64(rentAmount.Amount)

	return CommissionBreakdown{
		BaseCommissionRate:    rate,
		VolumeDiscountRate:    volumeDiscountRate,
		LoyaltyBonusRate:      loyaltyBonusRate,
		EffectiveRate:         effectiveRate,
		BaseCommissionAmount:  baseCommissionAmount,
		VolumeDiscountAmount:  volumeDiscountAmount,
		LoyaltyBonusAmount:    loyaltyBonusAmount,
		TotalAdjustments:      totalAdjustments,
		FinalCommissionAmount: finalCommissionAmount,
	}
}