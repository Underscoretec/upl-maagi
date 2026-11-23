package dto

import (
	"time"

	"maagi/internal/modules/financial/application/services"
)

// FinancialSummaryResponse represents comprehensive financial summary
type FinancialSummaryResponse struct {
	TenantID           string                      `json:"tenant_id"`
	Period             string                      `json:"period"`
	GeneratedAt        time.Time                   `json:"generated_at"`
	TotalRevenue       int64                       `json:"total_revenue"`
	TotalPayments      int64                       `json:"total_payments"`
	TotalCommissions   int64                       `json:"total_commissions"`
	PendingPayments    int64                       `json:"pending_payments"`
	OverdueInvoices    int64                       `json:"overdue_invoices"`
	PaymentSuccessRate float64                     `json:"payment_success_rate"`
	RevenueGrowth      float64                     `json:"revenue_growth"`
	TopRevenueSource   string                      `json:"top_revenue_source"`
	TopPaymentMethod   string                      `json:"top_payment_method"`
	Currency           string                      `json:"currency"`
}

// FinancialReportResponse represents comprehensive financial report
type FinancialReportResponse struct {
	TenantID         string                      `json:"tenant_id"`
	ReportType       string                      `json:"report_type"`
	Period           string                      `json:"period"`
	GeneratedAt      time.Time                   `json:"generated_at"`
	Summary          *FinancialSummaryResponse   `json:"summary"`
	RevenueReport    *RevenueReportResponse      `json:"revenue_report,omitempty"`
	PaymentStats     *PaymentStatsResponse       `json:"payment_stats,omitempty"`
	InvoiceStats     *InvoiceStatsResponse       `json:"invoice_stats,omitempty"`
	AnomaliesDetected []FinancialAnomalyResponse `json:"anomalies_detected,omitempty"`
	Recommendations  []string                    `json:"recommendations,omitempty"`
}

// FinancialAnomalyResponse represents detected financial anomaly
type FinancialAnomalyResponse struct {
	Type        string                     `json:"type"`
	Severity    string                     `json:"severity"`
	Description string                     `json:"description"`
	Amount      int64                      `json:"amount,omitempty"`
	Currency    string                     `json:"currency,omitempty"`
	DetectedAt  time.Time                  `json:"detected_at"`
	EntityID    string                     `json:"entity_id,omitempty"`
	EntityType  string                     `json:"entity_type,omitempty"`
	Metadata    map[string]interface{}     `json:"metadata,omitempty"`
}

// AgentPerformanceResponse represents agent performance data
type AgentPerformanceResponse struct {
	AgentID             string  `json:"agent_id"`
	AgentName           string  `json:"agent_name"`
	TransactionCount    int64   `json:"transaction_count"`
	TotalValue          int64   `json:"total_value"`
	TotalCommission     int64   `json:"total_commission"`
	AvgTransactionValue int64   `json:"avg_transaction_value"`
	CommissionRate      float64 `json:"commission_rate"`
	Currency            string  `json:"currency"`
}

// AgentPerformanceRankingResponse represents agent performance ranking
type AgentPerformanceRankingResponse struct {
	TenantID      string                      `json:"tenant_id"`
	Period        string                      `json:"period"`
	GeneratedAt   time.Time                   `json:"generated_at"`
	Rankings      []AgentPerformanceResponse  `json:"rankings"`
	TotalAgents   int                         `json:"total_agents"`
	TopPerformer  string                      `json:"top_performer"`
	Currency      string                      `json:"currency"`
}

// TransactionStatsResponse represents transaction statistics
type TransactionStatsResponse struct {
	TenantID              string                      `json:"tenant_id"`
	Period                string                      `json:"period"`
	TotalTransactions     int64                       `json:"total_transactions"`
	TotalValue            int64                       `json:"total_value"`
	TotalCommissions      int64                       `json:"total_commissions"`
	AvgTransactionValue   int64                       `json:"avg_transaction_value"`
	AvgCommissionRate     float64                     `json:"avg_commission_rate"`
	ByType                map[string]int64            `json:"by_type"`
	TopPerformers         []AgentPerformanceResponse `json:"top_performers"`
	Currency              string                      `json:"currency"`
}

// CommissionStatsResponse represents commission statistics
type CommissionStatsResponse struct {
	TenantID         string           `json:"tenant_id"`
	Period           string           `json:"period"`
	TotalCommissions int64            `json:"total_commissions"`
	PaidCommissions  int64            `json:"paid_commissions"`
	DueCommissions   int64            `json:"due_commissions"`
	PendingCount     int64            `json:"pending_count"`
	PaidCount        int64            `json:"paid_count"`
	AvgCommission    int64            `json:"avg_commission"`
	ByAgent          map[string]int64 `json:"by_agent"`
	Currency         string           `json:"currency"`
}

// Helper functions to convert between service and DTO

// ToFinancialSummaryResponse converts service summary to response DTO
func ToFinancialSummaryResponse(summary *services.FinancialSummary) FinancialSummaryResponse {
	topPaymentMethod := ""
	if len(summary.TopPaymentMethods) > 0 {
		topPaymentMethod = summary.TopPaymentMethods[0].PaymentMethod
	}
	
	topRevenueSource := ""
	if len(summary.TopTransactionTypes) > 0 {
		topRevenueSource = summary.TopTransactionTypes[0].TransactionType
	}
	
	return FinancialSummaryResponse{
		TenantID:           summary.TenantID.String(),
		Period:             summary.ReportingPeriod,
		GeneratedAt:        summary.GeneratedAt,
		TotalRevenue:       summary.TotalRevenue.Amount,
		TotalPayments:      summary.PaymentValue.Amount,
		TotalCommissions:   summary.TotalCommissions.Amount,
		PendingPayments:    summary.UnpaidCommissions.Amount, // Using unpaid commissions as proxy
		OverdueInvoices:    summary.OverdueCommissions.Amount, // Using overdue commissions as proxy
		PaymentSuccessRate: summary.PaymentSuccessRate,
		RevenueGrowth:      summary.RevenueGrowth,
		TopRevenueSource:   topRevenueSource,
		TopPaymentMethod:   topPaymentMethod,
		Currency:           summary.TotalRevenue.Currency,
	}
}

// ToFinancialReportResponse converts service report to response DTO
func ToFinancialReportResponse(report *services.FinancialReport) FinancialReportResponse {
	response := FinancialReportResponse{
		TenantID:    report.TenantID.String(),
		ReportType:  report.ReportType,
		Period:      report.Period,
		GeneratedAt: report.GeneratedAt,
		Recommendations: []string{}, // Default empty recommendations
	}

	// Convert summary
	if report.Summary != nil {
		summary := ToFinancialSummaryResponse(report.Summary)
		response.Summary = &summary
	}

	// Convert anomalies
	if len(report.Anomalies) > 0 {
		response.AnomaliesDetected = make([]FinancialAnomalyResponse, len(report.Anomalies))
		for i, anomaly := range report.Anomalies {
			response.AnomaliesDetected[i] = ToFinancialAnomalyResponse(&anomaly)
		}
	}

	return response
}

// ToFinancialAnomalyResponse converts service anomaly to response DTO
func ToFinancialAnomalyResponse(anomaly *services.FinancialAnomaly) FinancialAnomalyResponse {
	response := FinancialAnomalyResponse{
		Type:        anomaly.Type,
		Severity:    anomaly.Severity,
		Description: anomaly.Description,
		DetectedAt:  anomaly.DetectedAt,
		Metadata:    anomaly.Metadata,
	}

	// Use Value field for Amount (converted to int64)
	response.Amount = int64(anomaly.Value * 100) // Assuming Value is in major currency units
	response.Currency = "XOF" // Default currency

	if anomaly.RelatedID != nil {
		response.EntityID = anomaly.RelatedID.String()
	}

	response.EntityType = "unknown" // Default entity type

	return response
}

// ToAgentPerformanceResponse converts service performance to response DTO
func ToAgentPerformanceResponse(performance *services.AgentPerformance) AgentPerformanceResponse {
	return AgentPerformanceResponse{
		AgentID:             performance.AgentID.String(),
		AgentName:           performance.AgentName,
		TransactionCount:    performance.TransactionCount,
		TotalValue:          performance.TotalValue.Amount,
		TotalCommission:     performance.TotalCommission.Amount,
		AvgTransactionValue: performance.AvgTransactionValue.Amount,
		CommissionRate:      performance.CommissionRate,
		Currency:            performance.TotalValue.Currency,
	}
}

// ToAgentPerformanceRankingResponse converts service ranking to response DTO
func ToAgentPerformanceRankingResponse(ranking *services.AgentPerformanceRanking) AgentPerformanceRankingResponse {
	response := AgentPerformanceRankingResponse{
		TenantID:     ranking.TenantID.String(),
		Period:       ranking.Period,
		GeneratedAt:  ranking.GeneratedAt,
		TotalAgents:  ranking.TotalAgents,
		TopPerformer: ranking.TopPerformer,
		Currency:     ranking.Currency,
	}

	// Convert rankings
	response.Rankings = make([]AgentPerformanceResponse, len(ranking.Rankings))
	for i, perf := range ranking.Rankings {
		response.Rankings[i] = ToAgentPerformanceResponse(&perf)
	}

	return response
}

// ToTransactionStatsResponse converts service stats to response DTO
func ToTransactionStatsResponse(stats *services.TransactionStats) TransactionStatsResponse {
	response := TransactionStatsResponse{
		TenantID:            stats.TenantID.String(),
		Period:              stats.Period,
		TotalTransactions:   stats.TotalTransactions,
		TotalValue:          stats.TotalValue.Amount,
		TotalCommissions:    stats.TotalCommissions.Amount,
		AvgTransactionValue: stats.AvgTransactionValue.Amount,
		AvgCommissionRate:   stats.AvgCommissionRate,
		Currency:            stats.TotalValue.Currency,
		ByType:              make(map[string]int64),
	}

	// Convert type breakdown
	for transactionType, amount := range stats.ByType {
		response.ByType[transactionType] = amount.Amount
	}

	// Convert top performers
	response.TopPerformers = make([]AgentPerformanceResponse, len(stats.TopPerformers))
	for i, performer := range stats.TopPerformers {
		response.TopPerformers[i] = ToAgentPerformanceResponse(&performer)
	}

	return response
}

// ToCommissionStatsResponse converts service commission stats to response DTO
func ToCommissionStatsResponse(stats *services.CommissionStats) CommissionStatsResponse {
	response := CommissionStatsResponse{
		TenantID:         stats.TenantID.String(),
		Period:           stats.Period,
		TotalCommissions: stats.TotalCommissions.Amount,
		PaidCommissions:  stats.PaidCommissions.Amount,
		DueCommissions:   stats.DueCommissions.Amount,
		PendingCount:     stats.PendingCount,
		PaidCount:        stats.PaidCount,
		AvgCommission:    stats.AvgCommission.Amount,
		Currency:         stats.TotalCommissions.Currency,
		ByAgent:          make(map[string]int64),
	}

	// Convert agent breakdown
	for agentID, amount := range stats.ByAgent {
		response.ByAgent[agentID.String()] = amount.Amount
	}

	return response
}