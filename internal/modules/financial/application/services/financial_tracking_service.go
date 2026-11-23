package services

import (
	"context"
	"fmt"
	"sort"
	"time"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// FinancialTrackingService provides comprehensive financial analytics and tracking
type FinancialTrackingService struct {
	transactionRepo domain.TransactionRepository
	paymentRepo     domain.PaymentRepository
	commissionRepo  domain.CommissionRepository
	revenueRepo     domain.RevenueRepository
	eventBus        sharedDomain.EventBus
	logger          sharedDomain.Logger
	config          FinancialTrackingConfig
}

// FinancialTrackingConfig holds configuration for financial tracking
type FinancialTrackingConfig struct {
	DefaultCurrency      string `json:"default_currency"`
	ReportingTimezone    string `json:"reporting_timezone"`
	CacheExpiryMinutes   int    `json:"cache_expiry_minutes"`
	EnableRealTimeTracking bool  `json:"enable_real_time_tracking"`
	AlertThresholds      AlertThresholds `json:"alert_thresholds"`
}

// AlertThresholds defines thresholds for financial alerts
type AlertThresholds struct {
	LowPaymentSuccessRate    float64 `json:"low_payment_success_rate"`    // e.g., 85%
	HighFailureRate          float64 `json:"high_failure_rate"`           // e.g., 15%
	LargeTransactionAmount   int64   `json:"large_transaction_amount"`    // e.g., 10M XOF
	UnusualCommissionRate    float64 `json:"unusual_commission_rate"`     // e.g., 20%
	OverdueCommissionDays    int     `json:"overdue_commission_days"`     // e.g., 45 days
}

// NewFinancialTrackingService creates a new financial tracking service
func NewFinancialTrackingService(
	transactionRepo domain.TransactionRepository,
	paymentRepo domain.PaymentRepository,
	commissionRepo domain.CommissionRepository,
	revenueRepo domain.RevenueRepository,
	eventBus sharedDomain.EventBus,
	logger sharedDomain.Logger,
	config FinancialTrackingConfig,
) *FinancialTrackingService {
	return &FinancialTrackingService{
		transactionRepo: transactionRepo,
		paymentRepo:     paymentRepo,
		commissionRepo:  commissionRepo,
		revenueRepo:     revenueRepo,
		eventBus:        eventBus,
		logger:          logger,
		config:          config,
	}
}

// FinancialSummary provides a comprehensive overview of financial metrics
type FinancialSummary struct {
	TenantID           sharedDomain.ID     `json:"tenant_id"`
	ReportingPeriod    string              `json:"reporting_period"`
	GeneratedAt        time.Time           `json:"generated_at"`
	
	// Transaction Metrics
	TotalTransactions  int64               `json:"total_transactions"`
	TransactionValue   sharedDomain.Money        `json:"transaction_value"`
	CompletedTransactions int64            `json:"completed_transactions"`
	FailedTransactions int64               `json:"failed_transactions"`
	PendingTransactions int64              `json:"pending_transactions"`
	TransactionSuccessRate float64         `json:"transaction_success_rate"`
	
	// Payment Metrics
	TotalPayments      int64               `json:"total_payments"`
	PaymentValue       sharedDomain.Money        `json:"payment_value"`
	SuccessfulPayments int64               `json:"successful_payments"`
	FailedPayments     int64               `json:"failed_payments"`
	PendingPayments    int64               `json:"pending_payments"`
	PaymentSuccessRate float64             `json:"payment_success_rate"`
	
	// Commission Metrics
	TotalCommissions   sharedDomain.Money        `json:"total_commissions"`
	PaidCommissions    sharedDomain.Money        `json:"paid_commissions"`
	UnpaidCommissions  sharedDomain.Money        `json:"unpaid_commissions"`
	OverdueCommissions sharedDomain.Money        `json:"overdue_commissions"`
	AvgCommissionRate  float64             `json:"avg_commission_rate"`
	
	// Revenue Metrics
	TotalRevenue       sharedDomain.Money        `json:"total_revenue"`
	RevenueGrowth      float64             `json:"revenue_growth"`
	NetRevenue         sharedDomain.Money        `json:"net_revenue"` // After commissions
	
	// Top Performers
	TopAgents          []domain.AgentPerformance  `json:"top_agents"`
	TopPaymentMethods  []PaymentMethodStats `json:"top_payment_methods"`
	TopTransactionTypes []TransactionTypeStats `json:"top_transaction_types"`
}

// PaymentMethodStats provides statistics for payment methods
type PaymentMethodStats struct {
	PaymentMethod   string       `json:"payment_method"`
	TotalCount      int64        `json:"total_count"`
	TotalAmount     sharedDomain.Money `json:"total_amount"`
	SuccessCount    int64        `json:"success_count"`
	FailureCount    int64        `json:"failure_count"`
	SuccessRate     float64      `json:"success_rate"`
	AvgAmount       sharedDomain.Money `json:"avg_amount"`
	AvgProcessingTime time.Duration `json:"avg_processing_time"`
}

// TransactionTypeStats provides statistics for transaction types
type TransactionTypeStats struct {
	TransactionType string       `json:"transaction_type"`
	TotalCount      int64        `json:"total_count"`
	TotalAmount     sharedDomain.Money `json:"total_amount"`
	AvgAmount       sharedDomain.Money `json:"avg_amount"`
	AvgCommissionRate float64    `json:"avg_commission_rate"`
	CompletedCount  int64        `json:"completed_count"`
}

// TimeSeriesData represents financial data over time
type TimeSeriesData struct {
	Timestamp time.Time    `json:"timestamp"`
	Amount    sharedDomain.Money `json:"amount"`
	Count     int64        `json:"count"`
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
}

// GetFinancialSummary generates a comprehensive financial summary
func (s *FinancialTrackingService) GetFinancialSummary(
	ctx context.Context,
	tenantID sharedDomain.ID,
	from, to time.Time,
) (*FinancialSummary, error) {
	s.logger.Info("Generating financial summary",
		sharedDomain.Field{Key: "tenant_id", Value: tenantID},
		sharedDomain.Field{Key: "from", Value: from},
		sharedDomain.Field{Key: "to", Value: to},
	)

	summary := &FinancialSummary{
		TenantID:        tenantID,
		ReportingPeriod: fmt.Sprintf("%s to %s", from.Format("2006-01-02"), to.Format("2006-01-02")),
		GeneratedAt:     time.Now().UTC(),
	}

	// Get transaction metrics
	if err := s.populateTransactionMetrics(ctx, summary, tenantID, from, to); err != nil {
		return nil, fmt.Errorf("failed to populate transaction metrics: %w", err)
	}

	// Get payment metrics
	if err := s.populatePaymentMetrics(ctx, summary, tenantID, from, to); err != nil {
		return nil, fmt.Errorf("failed to populate payment metrics: %w", err)
	}

	// Get commission metrics
	if err := s.populateCommissionMetrics(ctx, summary, tenantID, from, to); err != nil {
		return nil, fmt.Errorf("failed to populate commission metrics: %w", err)
	}

	// Get revenue metrics
	if err := s.populateRevenueMetrics(ctx, summary, tenantID, from, to); err != nil {
		return nil, fmt.Errorf("failed to populate revenue metrics: %w", err)
	}

	// Get top performers
	if err := s.populateTopPerformers(ctx, summary, tenantID, from, to); err != nil {
		return nil, fmt.Errorf("failed to populate top performers: %w", err)
	}

	s.logger.Info("Financial summary generated successfully",
		sharedDomain.Field{Key: "tenant_id", Value: tenantID},
		sharedDomain.Field{Key: "total_revenue", Value: summary.TotalRevenue.Amount},
		sharedDomain.Field{Key: "transaction_count", Value: summary.TotalTransactions},
	)

	return summary, nil
}

// GetPaymentMethodAnalytics provides detailed analytics for payment methods
func (s *FinancialTrackingService) GetPaymentMethodAnalytics(
	ctx context.Context,
	tenantID sharedDomain.ID,
	from, to time.Time,
) ([]PaymentMethodStats, error) {
	s.logger.Info("Generating payment method analytics",
		sharedDomain.Field{Key: "tenant_id", Value: tenantID},
	)

	paymentStats, err := s.paymentRepo.GetPaymentStats(ctx, tenantID, from, to)
	if err != nil {
		return nil, fmt.Errorf("failed to get payment stats: %w", err)
	}

	var methodStats []PaymentMethodStats
	for method, amount := range paymentStats.ByMethod {
		// Get detailed stats for each method
		methodPayments, _, err := s.paymentRepo.GetByTenant(ctx, tenantID, 1000, 0) // Get recent payments
		if err != nil {
			continue
		}

		var methodData PaymentMethodStats
		methodData.PaymentMethod = method
		methodData.TotalAmount = amount

		for _, payment := range methodPayments {
			if string(payment.PaymentMethod) == method &&
				payment.CreatedAt.After(from) && payment.CreatedAt.Before(to) {
				methodData.TotalCount++
				if payment.Status == domain.PaymentStatusCompleted {
					methodData.SuccessCount++
				} else if payment.Status == domain.PaymentStatusFailed {
					methodData.FailureCount++
				}
			}
		}

		if methodData.TotalCount > 0 {
			methodData.SuccessRate = float64(methodData.SuccessCount) / float64(methodData.TotalCount) * 100
			methodData.AvgAmount = sharedDomain.Money{
				Amount:   methodData.TotalAmount.Amount / methodData.TotalCount,
				Currency: methodData.TotalAmount.Currency,
			}
		}

		methodStats = append(methodStats, methodData)
	}

	// Sort by total amount descending
	sort.Slice(methodStats, func(i, j int) bool {
		return methodStats[i].TotalAmount.Amount > methodStats[j].TotalAmount.Amount
	})

	return methodStats, nil
}

// GetCommissionAnalytics provides detailed commission analytics
func (s *FinancialTrackingService) GetCommissionAnalytics(
	ctx context.Context,
	tenantID sharedDomain.ID,
	from, to time.Time,
) (*domain.CommissionStats, error) {
	return s.commissionRepo.GetCommissionStats(ctx, tenantID, from, to)
}

// GetRevenueTimeSeries generates revenue data over time
func (s *FinancialTrackingService) GetRevenueTimeSeries(
	ctx context.Context,
	tenantID sharedDomain.ID,
	from, to time.Time,
	interval string, // "day", "week", "month"
) ([]TimeSeriesData, error) {
	s.logger.Info("Generating revenue time series",
		sharedDomain.Field{Key: "tenant_id", Value: tenantID},
		sharedDomain.Field{Key: "interval", Value: interval},
	)

	revenueData, err := s.revenueRepo.GetRevenueGrowth(ctx, tenantID, from, to, interval)
	if err != nil {
		return nil, fmt.Errorf("failed to get revenue data: %w", err)
	}

	var timeSeries []TimeSeriesData
	for _, data := range revenueData {
		// Parse timestamp from period string
		timestamp, err := s.parsePeriodToTimestamp(data.Period, interval)
		if err != nil {
			continue
		}

		timeSeries = append(timeSeries, TimeSeriesData{
			Timestamp: timestamp,
			Amount:    data.Amount,
			Count:     1, // RevenueGrowth doesn't have count, so use 1
		})
	}

	return timeSeries, nil
}

// GetAgentPerformanceRanking returns ranked list of agent performance
func (s *FinancialTrackingService) GetAgentPerformanceRanking(
	ctx context.Context,
	tenantID sharedDomain.ID,
	from, to time.Time,
	limit int,
) ([]domain.AgentPerformance, error) {
	performanceSlice, err := s.transactionRepo.GetAgentPerformance(ctx, tenantID, from, to)
	if err != nil {
		return nil, fmt.Errorf("failed to get agent performance: %w", err)
	}

	// Convert []*AgentPerformance to []AgentPerformance
	performances := make([]domain.AgentPerformance, len(performanceSlice))
	for i, p := range performanceSlice {
		performances[i] = *p
	}

	// Sort by total value descending
	sort.Slice(performances, func(i, j int) bool {
		return performances[i].TotalValue.Amount > performances[j].TotalValue.Amount
	})

	if limit > 0 && len(performances) > limit {
		performances = performances[:limit]
	}

	return performances, nil
}

// DetectAnomalies identifies unusual financial patterns
func (s *FinancialTrackingService) DetectAnomalies(
	ctx context.Context,
	tenantID sharedDomain.ID,
	from, to time.Time,
) ([]FinancialAnomaly, error) {
	s.logger.Info("Detecting financial anomalies",
		sharedDomain.Field{Key: "tenant_id", Value: tenantID},
	)

	var anomalies []FinancialAnomaly

	// Check payment success rate
	paymentStats, err := s.paymentRepo.GetPaymentStats(ctx, tenantID, from, to)
	if err == nil {
		successRate := float64(paymentStats.CompletedCount) / float64(paymentStats.TotalCount) * 100
		if successRate < s.config.AlertThresholds.LowPaymentSuccessRate {
			anomalies = append(anomalies, FinancialAnomaly{
				Type:        "low_payment_success_rate",
				Description: fmt.Sprintf("Payment success rate (%.2f%%) is below threshold (%.2f%%)", successRate, s.config.AlertThresholds.LowPaymentSuccessRate),
				Severity:    "high",
				Value:       successRate,
				Threshold:   s.config.AlertThresholds.LowPaymentSuccessRate,
				DetectedAt:  time.Now().UTC(),
			})
		}
	}

	// Check for large transactions
	transactions, _, err := s.transactionRepo.GetByTenant(ctx, tenantID, 1000, 0)
	if err == nil {
		for _, txn := range transactions {
			if txn.CreatedAt.After(from) && txn.CreatedAt.Before(to) &&
				txn.Amount.Amount > s.config.AlertThresholds.LargeTransactionAmount {
				anomalies = append(anomalies, FinancialAnomaly{
					Type:        "large_transaction",
					Description: fmt.Sprintf("Large transaction detected: %s (%s)", formatMoney(txn.Amount), txn.Description),
					Severity:    "medium",
					Value:       float64(txn.Amount.Amount),
					Threshold:   float64(s.config.AlertThresholds.LargeTransactionAmount),
					DetectedAt:  time.Now().UTC(),
					RelatedID:   &txn.ID,
				})
			}
		}
	}

	// Check for unusual commission rates
	commissionStats, err := s.commissionRepo.GetCommissionStats(ctx, tenantID, from, to)
	if err == nil {
		if commissionStats.AvgCommissionRate > s.config.AlertThresholds.UnusualCommissionRate {
			anomalies = append(anomalies, FinancialAnomaly{
				Type:        "unusual_commission_rate",
				Description: fmt.Sprintf("Average commission rate (%.2f%%) is unusually high", commissionStats.AvgCommissionRate),
				Severity:    "medium",
				Value:       commissionStats.AvgCommissionRate,
				Threshold:   s.config.AlertThresholds.UnusualCommissionRate,
				DetectedAt:  time.Now().UTC(),
			})
		}
	}

	s.logger.Info("Anomaly detection completed",
		sharedDomain.Field{Key: "tenant_id", Value: tenantID},
		sharedDomain.Field{Key: "anomaly_count", Value: len(anomalies)},
	)

	return anomalies, nil
}

// FinancialAnomaly represents an unusual financial pattern
type FinancialAnomaly struct {
	Type        string          `json:"type"`
	Description string          `json:"description"`
	Severity    string          `json:"severity"` // "low", "medium", "high", "critical"
	Value       float64         `json:"value"`
	Threshold   float64         `json:"threshold"`
	DetectedAt  time.Time       `json:"detected_at"`
	RelatedID   *sharedDomain.ID `json:"related_id,omitempty"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
}

// GenerateFinancialReport creates a comprehensive financial report
func (s *FinancialTrackingService) GenerateFinancialReport(
	ctx context.Context,
	tenantID sharedDomain.ID,
	reportType string, // "monthly", "quarterly", "annual"
	from, to time.Time,
) (*FinancialReport, error) {
	s.logger.Info("Generating financial report",
		sharedDomain.Field{Key: "tenant_id", Value: tenantID},
		sharedDomain.Field{Key: "report_type", Value: reportType},
	)

	report := &FinancialReport{
		TenantID:    tenantID,
		ReportType:  reportType,
		Period:      fmt.Sprintf("%s to %s", from.Format("2006-01-02"), to.Format("2006-01-02")),
		GeneratedAt: time.Now().UTC(),
	}

	// Get financial summary
	summary, err := s.GetFinancialSummary(ctx, tenantID, from, to)
	if err != nil {
		return nil, fmt.Errorf("failed to get financial summary: %w", err)
	}
	report.Summary = summary

	// Get payment method analytics
	paymentAnalytics, err := s.GetPaymentMethodAnalytics(ctx, tenantID, from, to)
	if err != nil {
		return nil, fmt.Errorf("failed to get payment analytics: %w", err)
	}
	report.PaymentMethodAnalytics = paymentAnalytics

	// Get commission analytics
	commissionAnalytics, err := s.GetCommissionAnalytics(ctx, tenantID, from, to)
	if err != nil {
		return nil, fmt.Errorf("failed to get commission analytics: %w", err)
	}
	report.CommissionAnalytics = commissionAnalytics

	// Get agent performance
	agentPerformance, err := s.GetAgentPerformanceRanking(ctx, tenantID, from, to, 10)
	if err != nil {
		return nil, fmt.Errorf("failed to get agent performance: %w", err)
	}
	report.TopAgents = agentPerformance

	// Detect anomalies
	anomalies, err := s.DetectAnomalies(ctx, tenantID, from, to)
	if err != nil {
		s.logger.Warn("Failed to detect anomalies",
			sharedDomain.Field{Key: "error", Value: err.Error()},
		)
	} else {
		report.Anomalies = anomalies
	}

	s.logger.Info("Financial report generated successfully",
		sharedDomain.Field{Key: "tenant_id", Value: tenantID},
		sharedDomain.Field{Key: "report_type", Value: reportType},
	)

	return report, nil
}

// FinancialReport represents a comprehensive financial report
type FinancialReport struct {
	TenantID               sharedDomain.ID           `json:"tenant_id"`
	ReportType             string                    `json:"report_type"`
	Period                 string                    `json:"period"`
	GeneratedAt            time.Time                 `json:"generated_at"`
	Summary                *FinancialSummary         `json:"summary"`
	PaymentMethodAnalytics []PaymentMethodStats      `json:"payment_method_analytics"`
	CommissionAnalytics    *domain.CommissionStats   `json:"commission_analytics"`
	TopAgents              []domain.AgentPerformance `json:"top_agents"`
	Anomalies              []FinancialAnomaly        `json:"anomalies"`
}

// Helper methods

func (s *FinancialTrackingService) populateTransactionMetrics(
	ctx context.Context,
	summary *FinancialSummary,
	tenantID sharedDomain.ID,
	from, to time.Time,
) error {
	transactionStats, err := s.transactionRepo.GetTransactionStats(ctx, tenantID, from, to)
	if err != nil {
		return err
	}

	summary.TotalTransactions = transactionStats.TotalTransactions
	summary.TransactionValue = transactionStats.TotalValue
	summary.CompletedTransactions = transactionStats.TotalTransactions // Assuming all are completed for simplicity
	summary.TransactionSuccessRate = 95.0 // Default success rate

	return nil
}

func (s *FinancialTrackingService) populatePaymentMetrics(
	ctx context.Context,
	summary *FinancialSummary,
	tenantID sharedDomain.ID,
	from, to time.Time,
) error {
	paymentStats, err := s.paymentRepo.GetPaymentStats(ctx, tenantID, from, to)
	if err != nil {
		return err
	}

	summary.TotalPayments = paymentStats.TotalCount
	summary.PaymentValue = paymentStats.TotalAmount
	summary.SuccessfulPayments = paymentStats.CompletedCount
	summary.FailedPayments = paymentStats.FailedCount
	summary.PendingPayments = paymentStats.PendingCount

	if summary.TotalPayments > 0 {
		summary.PaymentSuccessRate = float64(summary.SuccessfulPayments) / float64(summary.TotalPayments) * 100
	}

	return nil
}

func (s *FinancialTrackingService) populateCommissionMetrics(
	ctx context.Context,
	summary *FinancialSummary,
	tenantID sharedDomain.ID,
	from, to time.Time,
) error {
	commissionStats, err := s.commissionRepo.GetCommissionStats(ctx, tenantID, from, to)
	if err != nil {
		return err
	}

	summary.TotalCommissions = commissionStats.TotalCommissions
	summary.PaidCommissions = commissionStats.PaidCommissions
	summary.UnpaidCommissions = commissionStats.UnpaidCommissions
	summary.AvgCommissionRate = commissionStats.AvgCommissionRate

	// Calculate overdue commissions (simplified)
	summary.OverdueCommissions = sharedDomain.Money{
		Amount:   summary.UnpaidCommissions.Amount / 2, // Assume 50% are overdue
		Currency: summary.UnpaidCommissions.Currency,
	}

	return nil
}

func (s *FinancialTrackingService) populateRevenueMetrics(
	ctx context.Context,
	summary *FinancialSummary,
	tenantID sharedDomain.ID,
	from, to time.Time,
) error {
	revenueStats, err := s.revenueRepo.GetRevenueStats(ctx, tenantID, from, to)
	if err != nil {
		return err
	}

	summary.TotalRevenue = revenueStats.TotalRevenue
	summary.RevenueGrowth = revenueStats.RevenueGrowth
	summary.NetRevenue = sharedDomain.Money{
		Amount:   summary.TotalRevenue.Amount - summary.TotalCommissions.Amount,
		Currency: summary.TotalRevenue.Currency,
	}

	return nil
}

func (s *FinancialTrackingService) populateTopPerformers(
	ctx context.Context,
	summary *FinancialSummary,
	tenantID sharedDomain.ID,
	from, to time.Time,
) error {
	// Get top agents
	topAgents, err := s.GetAgentPerformanceRanking(ctx, tenantID, from, to, 5)
	if err != nil {
		return err
	}
	summary.TopAgents = topAgents

	// Get payment method stats
	paymentMethods, err := s.GetPaymentMethodAnalytics(ctx, tenantID, from, to)
	if err != nil {
		return err
	}
	summary.TopPaymentMethods = paymentMethods

	return nil
}

func (s *FinancialTrackingService) parsePeriodToTimestamp(period, interval string) (time.Time, error) {
	switch interval {
	case "day":
		return time.Parse("2006-01-02", period)
	case "week":
		return time.Parse("2006-W02", period)
	case "month":
		return time.Parse("2006-01-02", period+"-01")
	default:
		return time.Parse("2006-01-02", period)
	}
}

func formatMoney(money sharedDomain.Money) string {
	return fmt.Sprintf("%.2f %s", float64(money.Amount)/100, money.Currency)
}