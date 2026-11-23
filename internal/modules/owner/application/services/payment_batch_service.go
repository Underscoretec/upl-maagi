package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	financialDomain "maagi/internal/modules/financial/domain"
	ownerDomain "maagi/internal/modules/owner/domain"
	ownerRepos "maagi/internal/modules/owner/infrastructure/repositories"
	"maagi/internal/shared/application/persistence"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/outbox"
)

// ErrPaymentBatchDeprecated guards PaymentBatchService's legacy batch-payout
// path (F2b-A mechanism-A neutralization). This service posts
// owner_period_payout via the Alt-B financial.transactions pipeline directly
// in persistBatchWithOwnerPayments, entirely BYPASSING
// DisbursementService.Create's clearance gate (see F2b-A/F2b-B). Its HTTP
// handler (owner/presentation/handlers.PaymentBatchHandler) is NOT
// route-registered — confirmed by grep against owner_routes.go /
// agreement_routes.go / owner_portal_routes.go — so this path is already
// dormant in production. CreatePaymentBatch and ProcessPaymentBatch below
// refuse unconditionally, regardless of caller, so this cannot start posting
// payouts if the handler is ever accidentally wired up later. The live,
// gated owner-payout path is: POST /api/v1/disbursements → ... →
// mark_deposited (see financial/application/services.DisbursementService).
var ErrPaymentBatchDeprecated = errors.New("owner payment-batch processing is deprecated; use the disbursement-based owner-payout flow (POST /api/v1/disbursements) instead")

// PaymentBatchService handles event-driven payment batch operations
type PaymentBatchService struct {
	ownerRepo     ownerDomain.OwnerRepository
	eventBus      domain.EventBus
	logger        domain.Logger
	tx            persistence.TxManager
	summaryReader *ownerRepos.PaymentBatchSummaryReader
	paymentWriter *ownerRepos.OwnerPaymentBatchWriter
	outboxStore   outbox.Writer
	// transactionService is the Alt-B write surface used by P6b to record
	// one Transaction per owner in a batch.  Injected via SetTransactionService.
	transactionService PayoutTransactionCreator // nil-safe
}

// PayoutTransactionCreator is the narrow, driver-free interface over
// TransactionService used by PaymentBatchService. CreateTransactionCtx resolves
// the caller's open pgx transaction from the context (the WithinTenantTx block
// persistBatchWithOwnerPayments runs in), so per-owner Transactions land
// atomically with the owner_payments rows. The bootstrap layer supplies an
// adapter bridging BatchCreateTransactionRequest → the financial request type.
type PayoutTransactionCreator interface {
	CreateTransactionCtx(ctx context.Context, req BatchCreateTransactionRequest, tenantID, createdBy domain.ID) (*financialDomain.Transaction, error)
}

// BatchCreateTransactionRequest is a local alias that maps to the upstream
// CreateTransactionRequest.  Using a local type avoids an import cycle between
// the owner and financial application layers; the bootstrap layer supplies a
// concrete adapter that bridges the two.
type BatchCreateTransactionRequest struct {
	TransactionType string
	Category        financialDomain.FinancialMovementCategory
	Description     string
	Amount          domain.Money
	ClientID        domain.ID
	ClientName      string
	AgentID         domain.ID
	AgentName       string
	PropertyID      domain.ID
	PropertyTitle   string
	SourceType      string
	SourceID        *domain.ID
	IdempotencyKey  string
	Notes           string
}

// NewPaymentBatchService creates a new payment batch service
func NewPaymentBatchService(
	ownerRepo ownerDomain.OwnerRepository,
	eventBus domain.EventBus,
	logger domain.Logger,
	tx persistence.TxManager,
	summaryReader *ownerRepos.PaymentBatchSummaryReader,
	paymentWriter *ownerRepos.OwnerPaymentBatchWriter,
	outboxStore outbox.Writer,
) *PaymentBatchService {
	return &PaymentBatchService{
		ownerRepo:     ownerRepo,
		eventBus:      eventBus,
		logger:        logger,
		tx:            tx,
		summaryReader: summaryReader,
		paymentWriter: paymentWriter,
		outboxStore:   outboxStore,
	}
}

// SetTransactionService wires the Alt-B write surface so that CreatePaymentBatch
// can persist one Transaction per owner.  Call this from the bootstrap layer
// after the financial module is initialised.
func (s *PaymentBatchService) SetTransactionService(svc PayoutTransactionCreator) {
	s.transactionService = svc
}

// CreatePaymentBatchRequest represents a request to create a payment batch
type CreatePaymentBatchRequest struct {
	ScheduleType      ownerDomain.PaymentScheduleType `json:"schedule_type"`
	Month             int                             `json:"month"`
	Year              int                             `json:"year"`
	IncludeProperties []domain.ID                     `json:"include_properties"`
	ExcludeProperties []domain.ID                     `json:"exclude_properties"`
	DryRun            bool                            `json:"dry_run"`
	RequestedBy       domain.ID                       `json:"requested_by"`
	TenantID          domain.ID                       `json:"tenant_id"`
}

// PaymentBatchResponse represents the response from creating a payment batch
type PaymentBatchResponse struct {
	Batch   *PaymentBatch        `json:"batch"`
	Summary *PaymentBatchSummary `json:"summary"`
}

// PaymentBatch represents a payment batch aggregate
type PaymentBatch struct {
	domain.AggregateRoot

	BatchNumber  string                          `json:"batch_number"`
	ScheduleType ownerDomain.PaymentScheduleType `json:"schedule_type"`
	BatchDate    time.Time                       `json:"batch_date"`
	CutoffDate   time.Time                       `json:"cutoff_date"`

	// Status tracking
	Status PaymentBatchStatus `json:"status"`

	// Financial summary
	TotalAmount   domain.Money `json:"total_amount"`
	OwnerCount    int          `json:"owner_count"`
	PropertyCount int          `json:"property_count"`

	// Processing metrics
	SuccessfulPayments  int        `json:"successful_payments"`
	FailedPayments      int        `json:"failed_payments"`
	ProcessingStarted   *time.Time `json:"processing_started"`
	ProcessingCompleted *time.Time `json:"processing_completed"`

	// References
	RequestedBy domain.ID  `json:"requested_by"`
	ApprovedBy  *domain.ID `json:"approved_by"`
	ApprovedAt  *time.Time `json:"approved_at"`

	// Metadata
	Notes          string `json:"notes"`
	ProcessingLogs string `json:"processing_logs"`
}

type PaymentBatchStatus string

const (
	BatchStatusDraft      PaymentBatchStatus = "draft"
	BatchStatusReady      PaymentBatchStatus = "ready"
	BatchStatusProcessing PaymentBatchStatus = "processing"
	BatchStatusCompleted  PaymentBatchStatus = "completed"
	BatchStatusFailed     PaymentBatchStatus = "failed"
	BatchStatusCancelled  PaymentBatchStatus = "cancelled"
)

// PaymentBatchSummary provides summary information about a payment batch
type PaymentBatchSummary struct {
	TotalOwners             int            `json:"total_owners"`
	TotalProperties         int            `json:"total_properties"`
	TotalRentCollected      domain.Money   `json:"total_rent_collected"`
	TotalCommissions        domain.Money   `json:"total_commissions"`
	TotalExpenses           domain.Money   `json:"total_expenses"`
	NetPayouts              domain.Money   `json:"net_payouts"`
	PaymentsByStatus        map[string]int `json:"payments_by_status"`
	OverdueRents            int            `json:"overdue_rents"`
	MissingBankAccounts     int            `json:"missing_bank_accounts"`
	ExpensesNeedingApproval int            `json:"expenses_needing_approval"`
}

// CreatePaymentBatch creates a new payment batch using event-driven approach.
//
// DEPRECATED (F2b-A): refuses unconditionally — see ErrPaymentBatchDeprecated.
// The pre-deprecation implementation (batch aggregate construction, summary
// calculation, per-owner owner_payments + Alt-B transaction posting via
// persistBatchWithOwnerPayments) is preserved in this branch's git history;
// do not restore it without also closing the clearance-gate bypass
// documented on ErrPaymentBatchDeprecated.
func (s *PaymentBatchService) CreatePaymentBatch(ctx context.Context, req CreatePaymentBatchRequest) (*PaymentBatchResponse, error) {
	return nil, ErrPaymentBatchDeprecated
}

// ProcessPaymentBatch processes a payment batch asynchronously via events.
//
// DEPRECATED (F2b-A): refuses unconditionally — see ErrPaymentBatchDeprecated.
func (s *PaymentBatchService) ProcessPaymentBatch(ctx context.Context, batchID domain.ID) error {
	return ErrPaymentBatchDeprecated
}

// Helper methods

func (s *PaymentBatchService) createBatchAggregate(req CreatePaymentBatchRequest) *PaymentBatch {
	batchID := domain.NewID()
	now := time.Now().UTC()

	batch := &PaymentBatch{
		AggregateRoot: domain.NewAggregateRoot(batchID, req.TenantID, req.RequestedBy),
		BatchNumber:   s.generateBatchNumber(req.ScheduleType, now),
		ScheduleType:  req.ScheduleType,
		BatchDate:     s.calculateBatchDate(req.ScheduleType, req.Month, req.Year),
		CutoffDate:    now.AddDate(0, 0, -1), // Previous day
		Status:        BatchStatusDraft,
		RequestedBy:   req.RequestedBy,
	}

	return batch
}

// calculateBatchSummary queries real data from the database.
//
// SQL queries used:
//
//	TotalOwners   — COUNT(DISTINCT id) FROM owner.owners WHERE tenant_id=$1 AND status='active'
//	TotalProperties — COUNT(DISTINCT rp.property_id) FROM rental.rent_payments rp
//	                  JOIN rental.leases l ON l.id = rp.lease_id
//	                  WHERE l.tenant_id=$1 AND rp.payment_date BETWEEN monthStart AND monthEnd
//	TotalRentCollected — SUM(paid_amount) FROM rental.rent_payments
//	                     WHERE (via lease join) tenant_id=$1 AND payment_date BETWEEN $start AND $end
//	TotalCommissionsOwed — SUM(commission_amount) FROM financial.commissions
//	                       WHERE tenant_id=$1 AND calculated_at BETWEEN $start AND $end
//	TotalExpenses — SUM(total_amount->>'amount') FROM financial.expenses
//	                WHERE tenant_id=$1 AND incurred_date BETWEEN $start AND $end AND status IN ('approved','paid')
//	NetOwedToOwners — TotalRentCollected − TotalCommissionsOwed − TotalExpenses
func (s *PaymentBatchService) calculateBatchSummary(ctx context.Context, req CreatePaymentBatchRequest) (*PaymentBatchSummary, error) {
	monthStart := time.Date(req.Year, time.Month(req.Month), 1, 0, 0, 0, 0, time.UTC)
	monthEnd := monthStart.AddDate(0, 1, 0).Add(-time.Nanosecond)

	invoiceModeLeases, totalOwners64, totalProperties64, totalRent, totalComm, totalExp, err := s.summaryReader.BatchSummaryTotals(ctx, req.TenantID, monthStart, monthEnd)
	if err != nil {
		return nil, fmt.Errorf("failed to read batch summary totals: %w", err)
	}

	// IF-11 G4 (fence) — TotalRentCollected/TotalProperties sum rental.rent_payments,
	// which have NO rows for invoice-mode leases. If this (currently dormant — the
	// owner PaymentBatchHandler is not route-registered) path is ever activated for
	// a tenant that has invoice-mode leases, the batch would under-count collected
	// rent and under-pay owners. Fail loud instead of silently under-paying; the
	// collected side must be re-sourced from the owner ledger / payment_allocations
	// before this batch supports invoice-mode.
	if invoiceModeLeases > 0 {
		s.logger.Error("owner payment batch not invoice-mode-aware — refusing to compute a summary that would under-pay owners",
			domain.Field{Key: "tenant_id", Value: req.TenantID.String()},
			domain.Field{Key: "invoice_mode_leases", Value: invoiceModeLeases})
		return nil, fmt.Errorf("owner payment batch does not yet support invoice-mode leases (%d found); collected rent must be re-sourced from the ledger before running payouts for this tenant", invoiceModeLeases)
	}

	totalOwners := int(totalOwners64)
	totalProperties := int(totalProperties64)

	// Net = collected − commissions − expenses
	netPayouts := totalRent - totalComm - totalExp
	if netPayouts < 0 {
		netPayouts = 0
	}

	// Derive currency from tenant's primary currency (default XOF for MAAGI demo).
	// A proper implementation would look this up from the tenant profile; we use a
	// deterministic default so that money values remain well-formed.
	currency := "XOF"

	return &PaymentBatchSummary{
		TotalOwners:     totalOwners,
		TotalProperties: totalProperties,
		TotalRentCollected: domain.Money{
			Amount:   totalRent,
			Currency: currency,
		},
		TotalCommissions: domain.Money{
			Amount:   totalComm,
			Currency: currency,
		},
		TotalExpenses: domain.Money{
			Amount:   totalExp,
			Currency: currency,
		},
		NetPayouts: domain.Money{
			Amount:   netPayouts,
			Currency: currency,
		},
		PaymentsByStatus: map[string]int{
			"PENDING":   0,
			"SCHEDULED": totalOwners,
			"COMPLETED": 0,
			"FAILED":    0,
		},
		OverdueRents:            0,
		MissingBankAccounts:     0,
		ExpensesNeedingApproval: 0,
	}, nil
}

func (s *PaymentBatchService) generateBatchNumber(scheduleType ownerDomain.PaymentScheduleType, date time.Time) string {
	prefix := "BATCH"

	switch scheduleType {
	case ownerDomain.ScheduleTypeBiMonthly:
		// Determine if it's 11th or 20th cycle
		if date.Day() <= 15 {
			prefix = "BATCH-11"
		} else {
			prefix = "BATCH-20"
		}
	case ownerDomain.ScheduleTypeMonthly:
		prefix = "BATCH-MON"
	}

	return fmt.Sprintf("%s-%d%02d-%d", prefix, date.Year(), date.Month(), date.Unix()%1000)
}

func (s *PaymentBatchService) calculateBatchDate(scheduleType ownerDomain.PaymentScheduleType, month, year int) time.Time {
	switch scheduleType {
	case ownerDomain.ScheduleTypeBiMonthly:
		// Default to 11th for bi-monthly
		return time.Date(year, time.Month(month), 11, 0, 0, 0, 0, time.UTC)
	case ownerDomain.ScheduleTypeMonthly:
		// Default to 1st for monthly
		return time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC)
	default:
		return time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC)
	}
}

// persistBatchWithOwnerPayments writes, on the caller's ambient tenant
// transaction (a persistence.TxManager.WithinTenantTx block):
//  1. One owner.owner_payments row per active owner in the tenant.
//  2. One Transaction (via the Alt-B pipeline) per owner with idempotency_key =
//     "batch:<batchID>:owner:<ownerID>". If transactionService is nil the
//     Transaction step is skipped so deployments that haven't wired the financial
//     module yet still work.
//
// All writes enlist in the caller's tx (ctx-only writer + CreateTransactionCtx),
// so they commit or roll back together.
func (s *PaymentBatchService) persistBatchWithOwnerPayments(
	ctx context.Context,
	batch *PaymentBatch,
	summary *PaymentBatchSummary,
	req CreatePaymentBatchRequest,
) error {
	s.logger.Info("Persisting payment batch with owner_payments",
		domain.Field{Key: "batch_id", Value: batch.ID.String()},
		domain.Field{Key: "owner_count", Value: batch.OwnerCount})

	// Fetch all active owners for the tenant so we can create per-owner rows.
	paginatedOwners, err := s.ownerRepo.List(ctx, req.TenantID, ownerDomain.OwnerFilters{
		Status: "active",
	})
	if err != nil {
		s.logger.Warn("persistBatchWithOwnerPayments: owner list failed, skipping per-owner rows",
			domain.Field{Key: "error", Value: err.Error()})
		return nil // non-fatal — the batch event is still published
	}

	owners := paginatedOwners.Owners
	var netPerOwner int64
	if len(owners) > 0 {
		netPerOwner = summary.NetPayouts.Amount / int64(len(owners))
	}

	batchDate := time.Date(req.Year, time.Month(req.Month), 1, 0, 0, 0, 0, time.UTC)

	for _, owner := range owners {
		if err := s.paymentWriter.InsertOwnerPayment(ctx, req.TenantID, ownerRepos.OwnerPaymentRowInput{
			ID:              domain.NewID().String(),
			OwnerID:         owner.ID.String(),
			PaymentType:     "rental_income",
			Amount:          float64(netPerOwner),
			Currency:        summary.NetPayouts.Currency,
			PaymentDate:     batchDate,
			PaymentMethod:   "bank_transfer",
			ReferenceNumber: fmt.Sprintf("BATCH-%s", batch.BatchNumber),
			Description: fmt.Sprintf("Monthly payout — batch %s (%02d/%d)",
				batch.BatchNumber, req.Month, req.Year),
			Status:    "pending",
			Metadata:  fmt.Sprintf(`{"batch_id":"%s"}`, batch.ID.String()),
			CreatedBy: req.RequestedBy.String(),
		}); err != nil {
			return fmt.Errorf("owner_payments insert failed for owner %s: %w", owner.ID, err)
		}

		// Alt-B: record a Transaction for each owner so the projector materialises
		// paired ledger entries automatically.  Idempotency key prevents duplicates
		// on batch re-run.
		if s.transactionService != nil {
			idempotencyKey := fmt.Sprintf("batch:%s:owner:%s", batch.ID.String(), owner.ID.String())
			txReq := BatchCreateTransactionRequest{
				TransactionType: "owner_payout",
				Category:        financialDomain.CategoryOwnerPeriodPayout,
				Description: fmt.Sprintf("Owner period payout — batch %s (%02d/%d)",
					batch.BatchNumber, req.Month, req.Year),
				Amount: domain.Money{
					Amount:   netPerOwner, // int64
					Currency: summary.NetPayouts.Currency,
				},
				ClientID:       owner.ID,
				ClientName:     owner.GetFullName(),
				AgentID:        req.RequestedBy,
				AgentName:      "system",
				PropertyID:     req.TenantID, // no single property — use tenant as placeholder
				PropertyTitle:  "Portfolio",
				SourceType:     "payment_batch",
				SourceID:       &batch.ID,
				IdempotencyKey: idempotencyKey,
				Notes:          fmt.Sprintf("batch_number:%s", batch.BatchNumber),
			}

			if _, txErr := s.transactionService.CreateTransactionCtx(
				ctx, txReq, req.TenantID, req.RequestedBy,
			); txErr != nil {
				return fmt.Errorf("transaction creation failed for owner %s: %w", owner.ID, txErr)
			}
		}
	}

	return nil
}

// GetPaymentBatches retrieves payment batches with optional filtering
func (s *PaymentBatchService) GetPaymentBatches(ctx context.Context, tenantID domain.ID, filters map[string]interface{}) ([]*PaymentBatch, error) {
	// Mock implementation - would use repository in real system
	mockBatch := &PaymentBatch{
		AggregateRoot: domain.NewAggregateRoot(domain.NewID(), tenantID, domain.NewID()),
		BatchNumber:   "BATCH-11-202501-123",
		ScheduleType:  ownerDomain.ScheduleTypeBiMonthly,
		BatchDate:     time.Date(2025, 1, 11, 0, 0, 0, 0, time.UTC),
		Status:        BatchStatusReady,
		TotalAmount:   domain.Money{Amount: 12500.00, Currency: "EUR"},
		OwnerCount:    5,
		PropertyCount: 8,
	}

	return []*PaymentBatch{mockBatch}, nil
}

// GetPaymentBatch retrieves a specific payment batch
func (s *PaymentBatchService) GetPaymentBatch(ctx context.Context, batchID domain.ID) (*PaymentBatch, error) {
	s.logger.Info("Retrieving payment batch",
		domain.Field{Key: "batch_id", Value: batchID.String()})

	// Mock implementation
	batch := &PaymentBatch{
		AggregateRoot: domain.NewAggregateRoot(batchID, domain.NewID(), domain.NewID()),
		BatchNumber:   "BATCH-11-202501-123",
		ScheduleType:  ownerDomain.ScheduleTypeBiMonthly,
		BatchDate:     time.Date(2025, 1, 11, 0, 0, 0, 0, time.UTC),
		Status:        BatchStatusReady,
		TotalAmount:   domain.Money{Amount: 12500.00, Currency: "EUR"},
		OwnerCount:    5,
		PropertyCount: 8,
	}

	return batch, nil
}
