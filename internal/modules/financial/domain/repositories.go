package domain

import (
	"context"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

// PaymentRepository defines the interface for payment data access
type PaymentRepository interface {
	// Basic CRUD operations
	Create(ctx context.Context, payment *Payment) error
	GetByID(ctx context.Context, id sharedDomain.ID) (*Payment, error)
	Update(ctx context.Context, payment *Payment) error
	// UpdateCtx persists a payment enlisting in the ambient pgx tx on ctx (for
	// same-tx unit-of-work with the outbox — settle-then-post, P0-3).
	UpdateCtx(ctx context.Context, payment *Payment) error
	Delete(ctx context.Context, id sharedDomain.ID) error

	// Query operations
	GetByTenant(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]*Payment, int64, error)
	GetByExternalReference(ctx context.Context, externalRef string) (*Payment, error)
	GetByPayer(ctx context.Context, payerID, tenantID sharedDomain.ID, limit, offset int) ([]*Payment, int64, error)
	GetByPayee(ctx context.Context, payeeID, tenantID sharedDomain.ID, limit, offset int) ([]*Payment, int64, error)
	GetByStatus(ctx context.Context, status PaymentStatus, tenantID sharedDomain.ID, limit, offset int) ([]*Payment, int64, error)
	GetByDateRange(ctx context.Context, tenantID sharedDomain.ID, startDate, endDate time.Time, limit, offset int) ([]*Payment, int64, error)
	GetByProperty(ctx context.Context, propertyID, tenantID sharedDomain.ID) ([]*Payment, error)
	GetByContract(ctx context.Context, contractID, tenantID sharedDomain.ID) ([]*Payment, error)
	GetByInvoice(ctx context.Context, invoiceID, tenantID sharedDomain.ID) ([]*Payment, error)

	// Status-specific queries
	GetPendingPayments(ctx context.Context, tenantID sharedDomain.ID, limit int) ([]*Payment, error)
	GetFailedPayments(ctx context.Context, tenantID sharedDomain.ID, limit int) ([]*Payment, error)
	GetRetryablePayments(ctx context.Context, tenantID sharedDomain.ID) ([]*Payment, error)
	GetExpiredPayments(ctx context.Context, tenantID sharedDomain.ID) ([]*Payment, error)

	// Analytics queries
	GetPaymentStats(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time) (*PaymentStats, error)
	GetPaymentVolumeByPeriod(ctx context.Context, tenantID sharedDomain.ID, period string, from, to time.Time) ([]*PaymentVolume, error)
	GetCommissionPayments(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time) ([]*Payment, error)

	// Bulk operations
	BulkUpdateStatus(ctx context.Context, paymentIDs []sharedDomain.ID, status PaymentStatus, reason string) error
	BulkCancel(ctx context.Context, paymentIDs []sharedDomain.ID, reason string, cancelledBy sharedDomain.ID) error

	// Cleanup operations
	DeleteOldPayments(ctx context.Context, olderThan time.Time, limit int) (int64, error)
}

// InvoiceRepository defines the interface for invoice data access
type InvoiceRepository interface {
	// Basic CRUD operations
	Create(ctx context.Context, invoice *Invoice) error
	GetByID(ctx context.Context, id sharedDomain.ID) (*Invoice, error)
	Update(ctx context.Context, invoice *Invoice) error
	Delete(ctx context.Context, id sharedDomain.ID) error

	// Query operations
	GetByTenant(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]*Invoice, int64, error)
	GetByNumber(ctx context.Context, invoiceNumber string, tenantID sharedDomain.ID) (*Invoice, error)
	GetByClient(ctx context.Context, clientID, tenantID sharedDomain.ID, limit, offset int) ([]*Invoice, int64, error)
	// GetBySearch pages invoices whose client name OR invoice number matches the
	// (case-insensitive, substring) query — the agency Invoices list's text search.
	GetBySearch(ctx context.Context, tenantID sharedDomain.ID, query string, limit, offset int) ([]*Invoice, int64, error)
	GetByStatus(ctx context.Context, status InvoiceStatus, tenantID sharedDomain.ID, limit, offset int) ([]*Invoice, int64, error)
	GetByDateRange(ctx context.Context, tenantID sharedDomain.ID, startDate, endDate time.Time, limit, offset int) ([]*Invoice, int64, error)
	// FirstInvoiceExists reports whether a First Invoice already exists for a
	// lease + period ((lease_id, billing_role=first, period_start)) — the
	// go-forward generator's idempotency key.
	FirstInvoiceExists(ctx context.Context, leaseID sharedDomain.ID, periodStart time.Time) (bool, error)
	// RecurringInvoiceExists reports whether a recurring invoice already exists
	// for a lease + period ((lease_id, billing_role=recurring, period_start)) —
	// the rolling generator's idempotency key.
	RecurringInvoiceExists(ctx context.Context, leaseID sharedDomain.ID, periodStart time.Time) (bool, error)
	GetOverdueInvoices(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]*Invoice, int64, error)
	GetByProperty(ctx context.Context, propertyID, tenantID sharedDomain.ID) ([]*Invoice, error)
	GetByDocumentID(ctx context.Context, documentID, tenantID sharedDomain.ID) (*Invoice, error)

	// Analytics
	GetInvoiceStats(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time) (*InvoiceStats, error)
	GetOutstandingAmount(ctx context.Context, tenantID sharedDomain.ID) (sharedDomain.Money, error)
	GetRevenueByPeriod(ctx context.Context, tenantID sharedDomain.ID, period string, from, to time.Time) ([]*RevenueData, error)

	// Bulk operations
	BulkUpdateStatus(ctx context.Context, invoiceIDs []sharedDomain.ID, status InvoiceStatus) error
	BulkSend(ctx context.Context, invoiceIDs []sharedDomain.ID, sentBy sharedDomain.ID) error
}

// TransactionRepository defines the interface for transaction data access
type TransactionRepository interface {
	// Basic CRUD operations
	Create(ctx context.Context, transaction *Transaction) error
	GetByID(ctx context.Context, id sharedDomain.ID) (*Transaction, error)
	Update(ctx context.Context, transaction *Transaction) error
	Delete(ctx context.Context, id sharedDomain.ID) error

	// Query operations
	GetByTenant(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]*Transaction, int64, error)
	GetByProperty(ctx context.Context, propertyID, tenantID sharedDomain.ID, limit, offset int) ([]*Transaction, int64, error)
	GetByAgent(ctx context.Context, agentID, tenantID sharedDomain.ID, limit, offset int) ([]*Transaction, int64, error)
	GetByClient(ctx context.Context, clientID, tenantID sharedDomain.ID, limit, offset int) ([]*Transaction, int64, error)
	GetByType(ctx context.Context, transactionType string, tenantID sharedDomain.ID, limit, offset int) ([]*Transaction, int64, error)
	GetByDateRange(ctx context.Context, tenantID sharedDomain.ID, startDate, endDate time.Time, limit, offset int) ([]*Transaction, int64, error)

	// Duplicate detection

	// FindByPropertyOwnerDate returns an existing owner_disbursement transaction for the same
	// property, client (owner), and transaction_date (day-level match). Returns nil, nil when no
	// record exists. Used by the import processor to skip duplicates.
	FindByPropertyOwnerDate(ctx context.Context, propertyID, ownerID sharedDomain.ID, date time.Time, tenantID sharedDomain.ID) (*Transaction, error)

	// FindByIdempotencyKey returns an existing transaction matching the given
	// (tenantID, idempotencyKey) pair, or nil, nil when no such row exists.
	// Used by CreateTransaction to enforce at-most-once semantics on retried
	// requests (e.g. the legacy import processor re-running the same job).
	FindByIdempotencyKey(ctx context.Context, tenantID sharedDomain.ID, key string) (*Transaction, error)

	// Commission queries
	GetCommissionTransactions(ctx context.Context, agentID, tenantID sharedDomain.ID, from, to time.Time) ([]*Transaction, error)
	GetUnpaidCommissions(ctx context.Context, tenantID sharedDomain.ID) ([]*Transaction, error)

	// Analytics
	GetTransactionStats(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time) (*TransactionStats, error)
	GetAgentPerformance(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time) ([]*AgentPerformance, error)
}

// CommissionRepository defines the interface for commission data access
type CommissionRepository interface {
	// Basic CRUD operations
	Create(ctx context.Context, commission *Commission) error
	GetByID(ctx context.Context, id sharedDomain.ID) (*Commission, error)
	Update(ctx context.Context, commission *Commission) error
	Delete(ctx context.Context, id sharedDomain.ID) error

	// Ctx-only write siblings that enlist in the transaction carried by ctx (the
	// persistence.TxManager unit-of-work), so application services need no driver
	// type. Implemented by the concrete repo via database.InTenantTx.
	CreateCtx(ctx context.Context, commission *Commission) error
	UpdateCtx(ctx context.Context, commission *Commission) error

	// Query operations
	GetByTenant(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]*Commission, int64, error)
	GetByAgent(ctx context.Context, agentID, tenantID sharedDomain.ID, limit, offset int) ([]*Commission, int64, error)
	GetByTransaction(ctx context.Context, transactionID sharedDomain.ID) (*Commission, error)
	GetByStatus(ctx context.Context, status CommissionStatus, tenantID sharedDomain.ID, limit, offset int) ([]*Commission, int64, error)
	GetByDateRange(ctx context.Context, tenantID sharedDomain.ID, startDate, endDate time.Time, limit, offset int) ([]*Commission, int64, error)

	// Payment queries
	GetUnpaidCommissions(ctx context.Context, agentID, tenantID sharedDomain.ID) ([]*Commission, error)
	GetPaidCommissions(ctx context.Context, agentID, tenantID sharedDomain.ID, from, to time.Time) ([]*Commission, error)

	// Analytics
	GetCommissionStats(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time) (*CommissionStats, error)
	GetAgentCommissionSummary(ctx context.Context, agentID, tenantID sharedDomain.ID, from, to time.Time) (*AgentCommissionSummary, error)

	// Bulk operations
	BulkMarkAsPaid(ctx context.Context, commissionIDs []sharedDomain.ID, paymentID sharedDomain.ID) error
}

// RevenueRepository defines the interface for revenue tracking
type RevenueRepository interface {
	// Basic CRUD operations
	Create(ctx context.Context, revenue *Revenue) error
	GetByID(ctx context.Context, id sharedDomain.ID) (*Revenue, error)
	Update(ctx context.Context, revenue *Revenue) error
	Delete(ctx context.Context, id sharedDomain.ID) error

	// Query operations
	GetByTenant(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]*Revenue, int64, error)
	GetByPeriod(ctx context.Context, tenantID sharedDomain.ID, period string, limit, offset int) ([]*Revenue, int64, error)
	GetBySource(ctx context.Context, source string, tenantID sharedDomain.ID, limit, offset int) ([]*Revenue, int64, error)
	GetByDateRange(ctx context.Context, tenantID sharedDomain.ID, startDate, endDate time.Time) ([]*Revenue, error)

	// Analytics
	GetRevenueStats(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time) (*RevenueStats, error)
	GetRevenueByCategory(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time) ([]*CategoryRevenue, error)
	GetRevenueGrowth(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time, period string) ([]*RevenueGrowth, error)
	GetProjectedRevenue(ctx context.Context, tenantID sharedDomain.ID, months int) ([]*RevenueProjection, error)
}

// Supporting types for repository responses

type PaymentStats struct {
	TenantID        sharedDomain.ID               `json:"tenant_id"`
	Period          string                        `json:"period"`
	TotalAmount     sharedDomain.Money            `json:"total_amount"`
	TotalCount      int64                         `json:"total_count"`
	CompletedAmount sharedDomain.Money            `json:"completed_amount"`
	CompletedCount  int64                         `json:"completed_count"`
	FailedCount     int64                         `json:"failed_count"`
	PendingCount    int64                         `json:"pending_count"`
	AvgAmount       sharedDomain.Money            `json:"avg_amount"`
	ByMethod        map[string]sharedDomain.Money `json:"by_method"`
	ByType          map[string]sharedDomain.Money `json:"by_type"`
	SuccessRate     float64                       `json:"success_rate"`
}

type PaymentVolume struct {
	Period string             `json:"period"`
	Amount sharedDomain.Money `json:"amount"`
	Count  int64              `json:"count"`
}

type InvoiceStats struct {
	TenantID          sharedDomain.ID    `json:"tenant_id"`
	Period            string             `json:"period"`
	TotalInvoices     int64              `json:"total_invoices"`
	TotalAmount       sharedDomain.Money `json:"total_amount"`
	PaidAmount        sharedDomain.Money `json:"paid_amount"`
	OutstandingAmount sharedDomain.Money `json:"outstanding_amount"`
	OverdueAmount     sharedDomain.Money `json:"overdue_amount"`
	AvgPaymentTime    int                `json:"avg_payment_time_days"`
	CollectionRate    float64            `json:"collection_rate"`
}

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

type AgentPerformance struct {
	AgentID             sharedDomain.ID    `json:"agent_id"`
	AgentName           string             `json:"agent_name"`
	TransactionCount    int64              `json:"transaction_count"`
	TotalValue          sharedDomain.Money `json:"total_value"`
	TotalCommission     sharedDomain.Money `json:"total_commission"`
	AvgTransactionValue sharedDomain.Money `json:"avg_transaction_value"`
	CommissionRate      float64            `json:"commission_rate"`
}

type CommissionStats struct {
	TenantID          sharedDomain.ID    `json:"tenant_id"`
	Period            string             `json:"period"`
	TotalCommissions  sharedDomain.Money `json:"total_commissions"`
	PaidCommissions   sharedDomain.Money `json:"paid_commissions"`
	UnpaidCommissions sharedDomain.Money `json:"unpaid_commissions"`
	AvgCommissionRate float64            `json:"avg_commission_rate"`
	AgentCount        int64              `json:"agent_count"`
}

type AgentCommissionSummary struct {
	AgentID          sharedDomain.ID    `json:"agent_id"`
	AgentName        string             `json:"agent_name"`
	Period           string             `json:"period"`
	TotalEarned      sharedDomain.Money `json:"total_earned"`
	TotalPaid        sharedDomain.Money `json:"total_paid"`
	Outstanding      sharedDomain.Money `json:"outstanding"`
	TransactionCount int64              `json:"transaction_count"`
	AvgCommission    sharedDomain.Money `json:"avg_commission"`
	LastPaymentDate  *time.Time         `json:"last_payment_date"`
}

type RevenueStats struct {
	TenantID       sharedDomain.ID               `json:"tenant_id"`
	Period         string                        `json:"period"`
	TotalRevenue   sharedDomain.Money            `json:"total_revenue"`
	RevenueGrowth  float64                       `json:"revenue_growth"`
	ByCategory     map[string]sharedDomain.Money `json:"by_category"`
	BySource       map[string]sharedDomain.Money `json:"by_source"`
	MonthlyRevenue []MonthlyRevenue              `json:"monthly_revenue"`
}

type RevenueData struct {
	Period string             `json:"period"`
	Amount sharedDomain.Money `json:"amount"`
	Count  int64              `json:"count"`
}

type CategoryRevenue struct {
	Category string             `json:"category"`
	Amount   sharedDomain.Money `json:"amount"`
	Count    int64              `json:"count"`
}

type RevenueGrowth struct {
	Period     string             `json:"period"`
	Amount     sharedDomain.Money `json:"amount"`
	GrowthRate float64            `json:"growth_rate"`
	PrevAmount sharedDomain.Money `json:"prev_amount"`
}

type RevenueProjection struct {
	Month           string             `json:"month"`
	ProjectedAmount sharedDomain.Money `json:"projected_amount"`
	Confidence      float64            `json:"confidence"`
	Factors         []string           `json:"factors"`
}

type MonthlyRevenue struct {
	Month  string             `json:"month"`
	Amount sharedDomain.Money `json:"amount"`
	Count  int64              `json:"count"`
}

// ScheduleStats represents statistics for recurring invoice schedules
type ScheduleStats struct {
	TotalSchedules     int64 `json:"total_schedules"`
	ActiveSchedules    int64 `json:"active_schedules"`
	PausedSchedules    int64 `json:"paused_schedules"`
	CompletedSchedules int64 `json:"completed_schedules"`
	CancelledSchedules int64 `json:"cancelled_schedules"`
	TotalGenerated     int64 `json:"total_generated"`
	FailedGenerations  int64 `json:"failed_generations"`
	UpcomingThisWeek   int64 `json:"upcoming_this_week"`
	UpcomingThisMonth  int64 `json:"upcoming_this_month"`
}

// RecurringInvoiceScheduleRepository defines the interface for recurring invoice schedule data access
type RecurringInvoiceScheduleRepository interface {
	// Basic CRUD operations
	Create(ctx context.Context, schedule *RecurringInvoiceSchedule) error
	GetByID(ctx context.Context, id sharedDomain.ID) (*RecurringInvoiceSchedule, error)
	Update(ctx context.Context, schedule *RecurringInvoiceSchedule) error
	Delete(ctx context.Context, id sharedDomain.ID) error

	// Query operations
	GetByTenant(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]*RecurringInvoiceSchedule, int64, error)
	GetByClient(ctx context.Context, clientID, tenantID sharedDomain.ID, limit, offset int) ([]*RecurringInvoiceSchedule, int64, error)
	GetByStatus(ctx context.Context, status RecurringScheduleStatus, tenantID sharedDomain.ID, limit, offset int) ([]*RecurringInvoiceSchedule, int64, error)
	GetByProperty(ctx context.Context, propertyID, tenantID sharedDomain.ID) ([]*RecurringInvoiceSchedule, error)

	// Schedule management
	GetActiveSchedules(ctx context.Context, tenantID sharedDomain.ID) ([]*RecurringInvoiceSchedule, error)
	GetSchedulesDueForGeneration(ctx context.Context, tenantID sharedDomain.ID, beforeTime time.Time) ([]*RecurringInvoiceSchedule, error)
	GetSchedulesByFrequency(ctx context.Context, frequency RecurringScheduleFrequency, tenantID sharedDomain.ID) ([]*RecurringInvoiceSchedule, error)

	// Analytics
	GetScheduleStats(ctx context.Context, tenantID sharedDomain.ID) (*ScheduleStats, error)
	GetUpcomingGenerations(ctx context.Context, tenantID sharedDomain.ID, daysAhead int) ([]*RecurringInvoiceSchedule, error)

	// Bulk operations
	BulkUpdateStatus(ctx context.Context, scheduleIDs []sharedDomain.ID, status RecurringScheduleStatus) error
	BulkPause(ctx context.Context, scheduleIDs []sharedDomain.ID) error
	BulkResume(ctx context.Context, scheduleIDs []sharedDomain.ID) error
}
