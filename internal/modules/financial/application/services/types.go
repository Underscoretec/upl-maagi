package services

import (
	"time"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// InvoiceFilter represents filters for listing invoices
type InvoiceFilter struct {
	Status   string           `json:"status,omitempty"`
	ClientID *sharedDomain.ID `json:"client_id,omitempty"`
	FromDate *time.Time       `json:"from_date,omitempty"`
	ToDate   *time.Time       `json:"to_date,omitempty"`
	Type     string           `json:"type,omitempty"`
	Search   string           `json:"search,omitempty"`
}

// PaymentMethodAnalytics represents analytics for payment methods
type PaymentMethodAnalytics struct {
	Method      string             `json:"method"`
	Provider    string             `json:"provider"`
	TotalAmount sharedDomain.Money `json:"total_amount"`
	TotalCount  int64              `json:"total_count"`
	SuccessRate float64            `json:"success_rate"`
	AvgAmount   sharedDomain.Money `json:"avg_amount"`
}

// AgentPerformance represents individual agent performance data
type AgentPerformance struct {
	AgentID             sharedDomain.ID    `json:"agent_id"`
	AgentName           string             `json:"agent_name"`
	TransactionCount    int64              `json:"transaction_count"`
	TotalValue          sharedDomain.Money `json:"total_value"`
	TotalCommission     sharedDomain.Money `json:"total_commission"`
	AvgTransactionValue sharedDomain.Money `json:"avg_transaction_value"`
	CommissionRate      float64            `json:"commission_rate"`
}

// AgentPerformanceRanking represents agent performance ranking
type AgentPerformanceRanking struct {
	TenantID     sharedDomain.ID    `json:"tenant_id"`
	Period       string             `json:"period"`
	GeneratedAt  time.Time          `json:"generated_at"`
	Rankings     []AgentPerformance `json:"rankings"`
	TotalAgents  int                `json:"total_agents"`
	TopPerformer string             `json:"top_performer"`
	Currency     string             `json:"currency"`
}

// TransactionStats represents transaction statistics
type TransactionStats struct {
	TenantID            sharedDomain.ID               `json:"tenant_id"`
	Period              string                        `json:"period"`
	TotalTransactions   int64                         `json:"total_transactions"`
	TotalValue          sharedDomain.Money            `json:"total_value"`
	TotalCommissions    sharedDomain.Money            `json:"total_commissions"`
	AvgTransactionValue sharedDomain.Money            `json:"avg_transaction_value"`
	AvgCommissionRate   float64                       `json:"avg_commission_rate"`
	ByType              map[string]sharedDomain.Money `json:"by_type"`
	TopPerformers       []AgentPerformance            `json:"top_performers"`
}

// CommissionStats represents commission statistics
type CommissionStats struct {
	TenantID         sharedDomain.ID                        `json:"tenant_id"`
	Period           string                                 `json:"period"`
	TotalCommissions sharedDomain.Money                     `json:"total_commissions"`
	PaidCommissions  sharedDomain.Money                     `json:"paid_commissions"`
	DueCommissions   sharedDomain.Money                     `json:"due_commissions"`
	PendingCount     int64                                  `json:"pending_count"`
	PaidCount        int64                                  `json:"paid_count"`
	AvgCommission    sharedDomain.Money                     `json:"avg_commission"`
	ByAgent          map[sharedDomain.ID]sharedDomain.Money `json:"by_agent"`
}

// WebhookEvent represents webhook event processing result
type WebhookEvent struct {
	EventID       string               `json:"event_id"`
	PaymentID     sharedDomain.ID      `json:"payment_id"`
	TenantID      sharedDomain.ID      `json:"tenant_id"`
	EventType     string               `json:"event_type"`
	Processed     bool                 `json:"processed"`
	ProcessedAt   time.Time            `json:"processed_at"`
	Message       string               `json:"message"`
	UpdatedStatus domain.PaymentStatus `json:"updated_status,omitempty"`
}

// ProcessOverdueResult represents the result of processing overdue invoices
type ProcessOverdueResult struct {
	ProcessedCount      int               `json:"processed_count"`
	NotificationsSent   int               `json:"notifications_sent"`
	ProcessedInvoiceIDs []sharedDomain.ID `json:"processed_invoice_ids"`
	Errors              []string          `json:"errors,omitempty"`
}

// PaymentMethodAnalytics represents analytics for payment methods (already defined above)
// WebhookEvent represents webhook event processing result (already defined above)
