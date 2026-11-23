package services

import (
	"context"
	"fmt"
	"time"

	"maagi/internal/modules/property/application/interfaces"
	propertyDomain "maagi/internal/modules/property/domain"
	"maagi/internal/shared/domain"
)

// CurrencyResolver is the narrow port the property analytics service
// uses to resolve a tenant's default currency from its country pack.
// Satisfied by resolvers.CurrencyResolver in the tenant module or by a
// test fake.
type CurrencyResolver interface {
	Resolve(ctx context.Context, tenantID domain.ID) (string, error)
}

// PropertyAnalyticsService handles property analytics and reporting
type PropertyAnalyticsService struct {
	propertyRepo         interfaces.PropertyRepository
	salesListingRepo     interfaces.SalesListingRepository
	rentalListingRepo    interfaces.RentalListingRepository
	propertyViewingRepo  interfaces.PropertyViewingRepository
	currencyResolver     CurrencyResolver
	logger               domain.Logger
}

// NewPropertyAnalyticsService creates a new property analytics service.
// currencyResolver is required (nil → panic at construction so wiring bugs
// surface at bootstrap).
func NewPropertyAnalyticsService(
	propertyRepo interfaces.PropertyRepository,
	salesListingRepo interfaces.SalesListingRepository,
	rentalListingRepo interfaces.RentalListingRepository,
	propertyViewingRepo interfaces.PropertyViewingRepository,
	currencyResolver CurrencyResolver,
	logger domain.Logger,
) *PropertyAnalyticsService {
	if currencyResolver == nil {
		panic("services.NewPropertyAnalyticsService: currencyResolver is required")
	}
	return &PropertyAnalyticsService{
		propertyRepo:         propertyRepo,
		salesListingRepo:     salesListingRepo,
		rentalListingRepo:    rentalListingRepo,
		propertyViewingRepo:  propertyViewingRepo,
		currencyResolver:     currencyResolver,
		logger:               logger,
	}
}

// PropertyOverviewAnalytics represents overview analytics for properties
type PropertyOverviewAnalytics struct {
	TotalProperties       int64                                           `json:"total_properties"`
	ActiveProperties      int64                                           `json:"active_properties"`
	PropertiesForSale     int64                                           `json:"properties_for_sale"`
	PropertiesForRent     int64                                           `json:"properties_for_rent"`
	SoldProperties        int64                                           `json:"sold_properties"`
	RentedProperties      int64                                           `json:"rented_properties"`
	AveragePropertyValue  *domain.Money                                   `json:"average_property_value,omitempty"`
	TotalPropertyValue    *domain.Money                                   `json:"total_property_value,omitempty"`
	PropertyTypeBreakdown map[propertyDomain.PropertyType]int64           `json:"property_type_breakdown"`
	StatusBreakdown       map[propertyDomain.PropertyStatus]int64         `json:"status_breakdown"`
	CityBreakdown         map[string]int64                                `json:"city_breakdown"`
	ConditionBreakdown    map[propertyDomain.PropertyCondition]int64      `json:"condition_breakdown"`
	AverageAreaByType     map[propertyDomain.PropertyType]float64         `json:"average_area_by_type"`
	AveragePriceByType    map[propertyDomain.PropertyType]*domain.Money   `json:"average_price_by_type"`
	AverageBedroomsByType map[propertyDomain.PropertyType]float64         `json:"average_bedrooms_by_type"`
	NewPropertiesThisMonth int64                                          `json:"new_properties_this_month"`
	NewPropertiesThisWeek  int64                                          `json:"new_properties_this_week"`
}

// PropertyPerformanceAnalytics represents performance analytics for properties
type PropertyPerformanceAnalytics struct {
	PropertyID          domain.ID   `json:"property_id"`
	PropertyTitle       string      `json:"property_title"`
	TotalViews          int64       `json:"total_views"`
	UniqueViews         int64       `json:"unique_views"`
	ViewsThisMonth      int64       `json:"views_this_month"`
	ViewsThisWeek       int64       `json:"views_this_week"`
	TotalInquiries      int64       `json:"total_inquiries"`
	InquiriesThisMonth  int64       `json:"inquiries_this_month"`
	TotalViewings       int64       `json:"total_viewings"`
	ViewingsThisMonth   int64       `json:"viewings_this_month"`
	CompletedViewings   int64       `json:"completed_viewings"`
	CancelledViewings   int64       `json:"cancelled_viewings"`
	ViewingConversionRate float64   `json:"viewing_conversion_rate"` // viewings/inquiries
	AvgDaysOnMarket     int         `json:"avg_days_on_market"`
	PriceChanges        int64       `json:"price_changes"`
	LastPriceChange     *time.Time  `json:"last_price_change,omitempty"`
	CurrentListingPrice *domain.Money `json:"current_listing_price,omitempty"`
	OriginalListingPrice *domain.Money `json:"original_listing_price,omitempty"`
	PriceReduction      *domain.Money `json:"price_reduction,omitempty"`
	PriceReductionPct   float64     `json:"price_reduction_percentage"`
}

// MarketAnalytics represents market analytics for a specific area or property type
type MarketAnalytics struct {
	TotalListings         int64         `json:"total_listings"`
	ActiveListings        int64         `json:"active_listings"`
	AverageListingPrice   *domain.Money `json:"average_listing_price,omitempty"`
	MedianListingPrice    *domain.Money `json:"median_listing_price,omitempty"`
	MinListingPrice       *domain.Money `json:"min_listing_price,omitempty"`
	MaxListingPrice       *domain.Money `json:"max_listing_price,omitempty"`
	AverageDaysOnMarket   float64       `json:"average_days_on_market"`
	MedianDaysOnMarket    int           `json:"median_days_on_market"`
	SoldThisMonth         int64         `json:"sold_this_month"`
	RentedThisMonth       int64         `json:"rented_this_month"`
	NewListingsThisMonth  int64         `json:"new_listings_this_month"`
	ExpiredListingsThisMonth int64      `json:"expired_listings_this_month"`
	AveragePricePerSqM    *domain.Money `json:"average_price_per_sqm,omitempty"`
	InventoryTurnover     float64       `json:"inventory_turnover"` // months of inventory
	PriceAppreciation     float64       `json:"price_appreciation"` // YoY percentage
	DemandIndicator       string        `json:"demand_indicator"` // "high", "medium", "low"
}

// PriceHistoryPoint represents a point in property price history
type PriceHistoryPoint struct {
	Date        time.Time     `json:"date"`
	Price       domain.Money  `json:"price"`
	ListingType string        `json:"listing_type"` // "sale", "rent"
	EventType   string        `json:"event_type"`   // "listed", "price_change", "sold", "rented"
}

// PropertyPriceHistory represents the price history of a property
type PropertyPriceHistory struct {
	PropertyID  domain.ID           `json:"property_id"`
	History     []PriceHistoryPoint `json:"history"`
	CurrentPrice *domain.Money      `json:"current_price,omitempty"`
	HighestPrice *domain.Money      `json:"highest_price,omitempty"`
	LowestPrice  *domain.Money      `json:"lowest_price,omitempty"`
	PriceChanges int                `json:"price_changes"`
	TrendDirection string           `json:"trend_direction"` // "up", "down", "stable"
}

// GetPropertyOverviewAnalytics gets overview analytics for all properties
func (s *PropertyAnalyticsService) GetPropertyOverviewAnalytics(ctx context.Context, tenantID domain.ID) (*PropertyOverviewAnalytics, error) {
	// TODO: Implement repository methods for analytics
	// For now, return basic analytics with dummy data
	analytics := &PropertyOverviewAnalytics{
		TotalProperties:        0,
		ActiveProperties:       0,
		PropertiesForSale:      0,
		PropertiesForRent:      0,
		SoldProperties:         0,
		RentedProperties:       0,
		PropertyTypeBreakdown:  make(map[propertyDomain.PropertyType]int64),
		StatusBreakdown:        make(map[propertyDomain.PropertyStatus]int64),
		CityBreakdown:          make(map[string]int64),
		ConditionBreakdown:     make(map[propertyDomain.PropertyCondition]int64),
		AverageAreaByType:      make(map[propertyDomain.PropertyType]float64),
		AveragePriceByType:     make(map[propertyDomain.PropertyType]*domain.Money),
		AverageBedroomsByType:  make(map[propertyDomain.PropertyType]float64),
		NewPropertiesThisMonth: 0,
		NewPropertiesThisWeek:  0,
	}

	return analytics, nil

	/* TODO: Uncomment when repository methods are implemented
	// Get property value stats
	valueStats, err := s.propertyRepo.GetPropertyValueStats(ctx, tenantID)
	if err != nil {
		if s.logger != nil {
			s.logger.Warn("Failed to get property value stats",
				domain.Field{Key: "error", Value: err.Error()})
		}
	}

	// Get sales listing stats
	salesStats, err := s.salesListingRepo.GetListingStats(ctx, tenantID)
	if err != nil {
		if s.logger != nil {
			s.logger.Warn("Failed to get sales listing stats",
				domain.Field{Key: "error", Value: err.Error()})
		}
	}

	// Get rental listing stats
	rentalStats, err := s.rentalListingRepo.GetListingStats(ctx, tenantID)
	if err != nil {
		if s.logger != nil {
			s.logger.Warn("Failed to get rental listing stats",
				domain.Field{Key: "error", Value: err.Error()})
		}
	}

	// Count properties by status
	soldCount, _ := s.propertyRepo.CountByStatus(ctx, propertyDomain.PropertyStatusSold, tenantID)
	rentedCount, _ := s.propertyRepo.CountByStatus(ctx, propertyDomain.PropertyStatusRented, tenantID)
	activeCount, _ := s.propertyRepo.CountByStatus(ctx, propertyDomain.PropertyStatusAvailable, tenantID)

	*/
}

// GetPropertyPerformanceAnalytics gets performance analytics for a specific property
func (s *PropertyAnalyticsService) GetPropertyPerformanceAnalytics(ctx context.Context, propertyID, tenantID domain.ID) (*PropertyPerformanceAnalytics, error) {
	// Get property details
	property, err := s.propertyRepo.FindByID(ctx, propertyID)
	if err != nil {
		return nil, fmt.Errorf("failed to get property: %w", err)
	}

	if property.TenantID != tenantID {
		return nil, fmt.Errorf("property not found")
	}

	// TODO: Get viewing stats when repository method is implemented
	totalViewings := int64(0) // s.propertyViewingRepo.CountByProperty(ctx, propertyID)
	
	// Calculate days on market
	daysOnMarket := int(time.Since(property.CreatedAt).Hours() / 24)

	analytics := &PropertyPerformanceAnalytics{
		PropertyID:            propertyID,
		PropertyTitle:         property.Title,
		TotalViews:           0, // Would need a views tracking system
		UniqueViews:          0,
		ViewsThisMonth:       0,
		ViewsThisWeek:        0,
		TotalInquiries:       0, // Would need an inquiries tracking system
		InquiriesThisMonth:   0,
		TotalViewings:        totalViewings,
		ViewingsThisMonth:    0,
		CompletedViewings:    0,
		CancelledViewings:    0,
		ViewingConversionRate: 0.0,
		AvgDaysOnMarket:      daysOnMarket,
		PriceChanges:         0,
		LastPriceChange:      nil,
		CurrentListingPrice:  property.CurrentValue,
		OriginalListingPrice: property.PurchasePrice,
		PriceReduction:       nil,
		PriceReductionPct:    0.0,
	}

	// Calculate price reduction if applicable
	if property.PurchasePrice != nil && property.CurrentValue != nil {
		if property.CurrentValue.Amount < property.PurchasePrice.Amount {
			reduction := domain.Money{
				Amount:   property.PurchasePrice.Amount - property.CurrentValue.Amount,
				Currency: property.PurchasePrice.Currency,
			}
			analytics.PriceReduction = &reduction
			analytics.PriceReductionPct = (float64(reduction.Amount) / float64(property.PurchasePrice.Amount)) * 100
		}
	}

	if s.logger != nil {
		s.logger.Info("Generated property performance analytics",
			domain.Field{Key: "property_id", Value: propertyID.String()},
			domain.Field{Key: "days_on_market", Value: daysOnMarket})
	}

	return analytics, nil
}

// GetMarketAnalytics gets market analytics for a specific area or criteria
func (s *PropertyAnalyticsService) GetMarketAnalytics(ctx context.Context, criteria propertyDomain.PropertySearchCriteria) (*MarketAnalytics, error) {
	// Get properties matching criteria
	properties, total, err := s.propertyRepo.SearchProperties(ctx, criteria)
	if err != nil {
		return nil, fmt.Errorf("failed to search properties for market analytics: %w", err)
	}

	if total == 0 {
		return &MarketAnalytics{
			DemandIndicator: "low",
		}, nil
	}

	// Calculate analytics
	var totalPrice int64
	var totalArea float64
	var totalDaysOnMarket int
	var validPrices int
	var validAreas int
	prices := make([]int64, 0)

	for _, property := range properties {
		if property.CurrentValue != nil {
			totalPrice += property.CurrentValue.Amount
			prices = append(prices, property.CurrentValue.Amount)
			validPrices++
		}
		if property.Characteristics.TotalArea > 0 {
			totalArea += property.Characteristics.TotalArea
			validAreas++
		}
		daysOnMarket := int(time.Since(property.CreatedAt).Hours() / 24)
		totalDaysOnMarket += daysOnMarket
	}

	analytics := &MarketAnalytics{
		TotalListings:     total,
		ActiveListings:    total, // Simplified - all results are active
		NewListingsThisMonth: s.countNewPropertiesThisMonth(ctx, criteria.TenantID),
		DemandIndicator:   s.calculateDemandIndicator(total, int64(validPrices)),
	}

	// Resolve the tenant's default currency once — reused for every Money
	// value in this analytics response so we don't ship mixed-currency
	// aggregates on a single call.
	currency, err := s.currencyResolver.Resolve(ctx, criteria.TenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve default currency: %w", err)
	}

	if validPrices > 0 {
		avgPrice := totalPrice / int64(validPrices)
		analytics.AverageListingPrice = &domain.Money{Amount: avgPrice, Currency: currency}

		// Calculate median price
		medianPrice := s.calculateMedianPrice(prices)
		analytics.MedianListingPrice = &domain.Money{Amount: medianPrice, Currency: currency}

		// Min and max prices
		minPrice, maxPrice := s.getMinMaxPrices(prices)
		analytics.MinListingPrice = &domain.Money{Amount: minPrice, Currency: currency}
		analytics.MaxListingPrice = &domain.Money{Amount: maxPrice, Currency: currency}

		// Price per square meter
		if validAreas > 0 {
			avgArea := totalArea / float64(validAreas)
			if avgArea > 0 {
				pricePerSqM := int64(float64(avgPrice) / avgArea)
				analytics.AveragePricePerSqM = &domain.Money{Amount: pricePerSqM, Currency: currency}
			}
		}
	}

	if total > 0 {
		analytics.AverageDaysOnMarket = float64(totalDaysOnMarket) / float64(total)
	}

	if s.logger != nil {
		s.logger.Info("Generated market analytics",
			domain.Field{Key: "total_properties", Value: total},
			domain.Field{Key: "demand_indicator", Value: analytics.DemandIndicator})
	}

	return analytics, nil
}

// GetPropertyPriceHistory gets the price history for a property
func (s *PropertyAnalyticsService) GetPropertyPriceHistory(ctx context.Context, propertyID, tenantID domain.ID) (*PropertyPriceHistory, error) {
	// Get property details
	property, err := s.propertyRepo.FindByID(ctx, propertyID)
	if err != nil {
		return nil, fmt.Errorf("failed to get property: %w", err)
	}

	if property.TenantID != tenantID {
		return nil, fmt.Errorf("property not found: %s", propertyID.String())
	}

	// Build price history (simplified implementation)
	history := []PriceHistoryPoint{}
	
	// Add purchase price as initial point
	if property.PurchasePrice != nil {
		history = append(history, PriceHistoryPoint{
			Date:        property.CreatedAt,
			Price:       *property.PurchasePrice,
			ListingType: "purchase",
			EventType:   "purchased",
		})
	}

	// Add current value as most recent point
	if property.CurrentValue != nil {
		history = append(history, PriceHistoryPoint{
			Date:        property.UpdatedAt,
			Price:       *property.CurrentValue,
			ListingType: "current",
			EventType:   "valuation_updated",
		})
	}

	priceHistory := &PropertyPriceHistory{
		PropertyID:   propertyID,
		History:      history,
		CurrentPrice: property.CurrentValue,
		PriceChanges: len(history) - 1,
		TrendDirection: "stable",
	}

	// Calculate highest and lowest prices
	if len(history) > 0 {
		prices := make([]int64, len(history))
		for i, point := range history {
			prices[i] = point.Price.Amount
		}
		currency, err := s.currencyResolver.Resolve(ctx, tenantID)
		if err != nil {
			return nil, fmt.Errorf("failed to resolve default currency: %w", err)
		}
		min, max := s.getMinMaxPrices(prices)
		priceHistory.HighestPrice = &domain.Money{Amount: max, Currency: currency}
		priceHistory.LowestPrice = &domain.Money{Amount: min, Currency: currency}

		// Determine trend
		if len(history) >= 2 {
			firstPrice := history[0].Price.Amount
			lastPrice := history[len(history)-1].Price.Amount
			if lastPrice > firstPrice {
				priceHistory.TrendDirection = "up"
			} else if lastPrice < firstPrice {
				priceHistory.TrendDirection = "down"
			}
		}
	}

	return priceHistory, nil
}

// Helper methods

func (s *PropertyAnalyticsService) countNewPropertiesThisMonth(ctx context.Context, tenantID domain.ID) int64 {
	// Simplified implementation - would need proper date filtering in repository
	return 0
}

func (s *PropertyAnalyticsService) countNewPropertiesThisWeek(ctx context.Context, tenantID domain.ID) int64 {
	// Simplified implementation - would need proper date filtering in repository
	return 0
}

func (s *PropertyAnalyticsService) calculateDemandIndicator(totalListings int64, validPrices int64) string {
	if totalListings == 0 {
		return "low"
	}
	
	priceDataRatio := float64(validPrices) / float64(totalListings)
	
	if priceDataRatio > 0.8 && totalListings > 10 {
		return "high"
	} else if priceDataRatio > 0.5 {
		return "medium"
	}
	return "low"
}

func (s *PropertyAnalyticsService) calculateMedianPrice(prices []int64) int64 {
	if len(prices) == 0 {
		return 0
	}
	
	// Sort prices (simple bubble sort for small datasets)
	for i := 0; i < len(prices); i++ {
		for j := 0; j < len(prices)-1-i; j++ {
			if prices[j] > prices[j+1] {
				prices[j], prices[j+1] = prices[j+1], prices[j]
			}
		}
	}
	
	n := len(prices)
	if n%2 == 0 {
		return (prices[n/2-1] + prices[n/2]) / 2
	}
	return prices[n/2]
}

func (s *PropertyAnalyticsService) getMinMaxPrices(prices []int64) (int64, int64) {
	if len(prices) == 0 {
		return 0, 0
	}
	
	min, max := prices[0], prices[0]
	for _, price := range prices[1:] {
		if price < min {
			min = price
		}
		if price > max {
			max = price
		}
	}
	return min, max
}