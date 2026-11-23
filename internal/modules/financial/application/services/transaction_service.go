package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"maagi/internal/modules/financial/domain"
	"maagi/internal/shared/application/persistence"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/outbox"
)

// TransactionService manages transaction operations and lifecycle
type TransactionService struct {
	transactionRepo domain.TransactionRepository
	commissionRepo  domain.CommissionRepository
	paymentRepo     domain.PaymentRepository
	eventBus        sharedDomain.EventBus
	logger          sharedDomain.Logger
	config          TransactionConfig
	outboxStore outbox.Writer

	// pgxWriter is the ctx-only write port implemented by the concrete
	// TransactionRepository (transaction_pgx_writer.go). Its methods resolve the
	// caller's open pgx transaction from ctx, so this service names no driver type.
	pgxWriter TransactionPgxWriter

	// tx is the unit-of-work boundary for every write path (create, status
	// mutations). WithinTenantTx opens a tenant-scoped pgx transaction and stashes
	// it in ctx; the pgxWriter/outbox ctx methods enlist in it. Wired via
	// WithTxManager.
	tx persistence.TxManager
}

// TransactionPgxWriter is the narrow, ctx-only write port this service uses to
// persist a transaction inside the caller's unit-of-work — implemented by the
// concrete TransactionRepository (transaction_pgx_writer.go). Its methods
// resolve the pgx transaction from ctx, keeping pgx out of the domain layer AND
// out of this application service. Defined here (not in repositories) so services
// never imports repositories (avoids an import cycle), mirroring InvoicePgxWriter.
type TransactionPgxWriter interface {
	CreateTransactionCtx(ctx context.Context, t *domain.Transaction) error
	UpdateTransactionCtx(ctx context.Context, t *domain.Transaction) error
	FindByIdempotencyKeyCtx(ctx context.Context, tenantID sharedDomain.ID, key string) (*domain.Transaction, error)
}

// WithTransactionPgxWriter wires the ctx-only pgx write port. Returns the
// receiver for chaining.
func (s *TransactionService) WithTransactionPgxWriter(writer TransactionPgxWriter) *TransactionService {
	s.pgxWriter = writer
	return s
}

// WithTxManager wires the unit-of-work boundary the write paths run in. Returns
// the receiver for chaining. Required for every write path (create + status
// mutations); a nil manager makes those paths fail closed.
func (s *TransactionService) WithTxManager(tx persistence.TxManager) *TransactionService {
	s.tx = tx
	return s
}

// TransactionConfig holds configuration for transaction management
type TransactionConfig struct {
	DefaultCommissionRate float64 `json:"default_commission_rate"`
	CommissionDueDays     int     `json:"commission_due_days"`
	AutoApproveThreshold  int64   `json:"auto_approve_threshold"`
	RequireApprovalAbove  int64   `json:"require_approval_above"`
	MaxCommissionRate     float64 `json:"max_commission_rate"`
	EnableAutoCalculation bool    `json:"enable_auto_calculation"`
}

// NewTransactionService creates a new transaction service
func NewTransactionService(
	transactionRepo domain.TransactionRepository,
	commissionRepo domain.CommissionRepository,
	paymentRepo domain.PaymentRepository,
	eventBus sharedDomain.EventBus,
	logger sharedDomain.Logger,
	config TransactionConfig,
	outboxStore outbox.Writer,
) *TransactionService {
	return &TransactionService{
		transactionRepo: transactionRepo,
		commissionRepo:  commissionRepo,
		paymentRepo:     paymentRepo,
		eventBus:        eventBus,
		logger:          logger,
		config:          config,
		outboxStore:     outboxStore,
	}
}

// CreateTransactionRequest represents a request to create a transaction.
//
// Category is required for all new callers — when omitted or unrecognised
// the service defaults to domain.CategoryUnknown and logs a warning so we
// can track stragglers. Callers SHOULD supply a valid category.
//
// IdempotencyKey, when non-empty, enables at-most-once semantics: a second
// call with the same (tenantID, idempotencyKey) returns the existing
// transaction without writing a new row or emitting another event.
type CreateTransactionRequest struct {
	TransactionType string `json:"transaction_type" validate:"required"`
	// Category classifies the kind of financial movement. Should be a valid
	// FinancialMovementCategory value. Empty → defaulted to CategoryUnknown + Warn.
	Category       domain.FinancialMovementCategory `json:"category,omitempty"`
	Description    string                           `json:"description" validate:"required"`
	Amount         sharedDomain.Money               `json:"amount" validate:"required"`
	// NetAmount, when non-nil, OVERRIDES the default net (NewTransaction sets
	// NetAmount = Amount; the tax branch recomputes it as Amount − Tax). Callers
	// that already know the net to settle — e.g. the owner-disbursement import,
	// where Amount is the gross collected for the period and the net is the
	// solde_à_reverser actually paid to the owner — pass it here so downstream
	// consumers (deriveOwnerPayout keys the payout off NetAmount) use the net, not
	// the gross. Nil → unchanged behaviour.
	NetAmount *sharedDomain.Money `json:"net_amount,omitempty"`
	ClientID       sharedDomain.ID                  `json:"client_id" validate:"required"`
	ClientName     string                           `json:"client_name" validate:"required"`
	AgentID        sharedDomain.ID                  `json:"agent_id" validate:"required"`
	AgentName      string                           `json:"agent_name" validate:"required"`
	PropertyID     sharedDomain.ID                  `json:"property_id" validate:"required"`
	PropertyTitle  string                           `json:"property_title" validate:"required"`
	ContractID     *sharedDomain.ID                 `json:"contract_id,omitempty"`
	InvoiceID      *sharedDomain.ID                 `json:"invoice_id,omitempty"`
	PaymentID      *sharedDomain.ID                 `json:"payment_id,omitempty"`
	CommissionRate float64                          `json:"commission_rate,omitempty"`
	TaxRate        float64                          `json:"tax_rate,omitempty"`
	// TransactionDate, when non-nil, overrides the default "now" assigned by
	// NewTransaction. Imports use this to backdate ledger entries to the
	// historical CSV date; live flows leave it nil to inherit time.Now().
	TransactionDate *time.Time             `json:"transaction_date,omitempty"`
	EffectiveDate   *time.Time             `json:"effective_date,omitempty"`
	Notes           string                 `json:"notes,omitempty"`
	Tags            []string               `json:"tags,omitempty"`
	Metadata        map[string]interface{} `json:"metadata,omitempty"`
	Source          string                 `json:"source,omitempty"`
	// SourceType + SourceID identify the originating record for traceability.
	SourceType string           `json:"source_type,omitempty"`
	SourceID   *sharedDomain.ID `json:"source_id,omitempty"`
	// IdempotencyKey guards against duplicate inserts on retry. Leave empty for
	// live one-off operations; set to e.g. "import:{job_id}:{row_idx}" for
	// bulk imports that may be re-run.
	IdempotencyKey string `json:"idempotency_key,omitempty"`
}

// CreateTransaction creates a new transaction.
//
// Idempotency: if request.IdempotencyKey is non-empty and a transaction with
// the same (tenantID, idempotencyKey) already exists, that existing record is
// returned immediately — no new row is inserted and no event is emitted.
//
// Category: if request.Category is empty, the transaction is recorded with
// domain.CategoryUnknown and a Warn is logged. If a non-empty but unrecognised
// category is supplied, an error is returned and no write occurs.
func (s *TransactionService) CreateTransaction(
	ctx context.Context,
	request CreateTransactionRequest,
	tenantID sharedDomain.ID,
	createdBy sharedDomain.ID,
) (*domain.Transaction, error) {
	s.logger.Info("Creating transaction",
		sharedDomain.Field{Key: "tenant_id", Value: tenantID},
		sharedDomain.Field{Key: "transaction_type", Value: request.TransactionType},
		sharedDomain.Field{Key: "amount", Value: request.Amount.Amount},
		sharedDomain.Field{Key: "currency", Value: request.Amount.Currency},
		sharedDomain.Field{Key: "client_id", Value: request.ClientID},
		sharedDomain.Field{Key: "agent_id", Value: request.AgentID},
		sharedDomain.Field{Key: "property_id", Value: request.PropertyID},
	)

	// --- Idempotency check (pre-write, outside the write tx) ---
	if request.IdempotencyKey != "" {
		existing, err := s.transactionRepo.FindByIdempotencyKey(ctx, tenantID, request.IdempotencyKey)
		if err != nil {
			return nil, fmt.Errorf("idempotency check failed: %w", err)
		}
		if existing != nil {
			s.logger.Info("Returning existing transaction for idempotency key",
				sharedDomain.Field{Key: "idempotency_key", Value: request.IdempotencyKey},
				sharedDomain.Field{Key: "transaction_id", Value: existing.ID},
			)
			return existing, nil
		}
	}

	// --- Category validation ---
	category := request.Category
	if category == "" {
		// Backwards-compatible default: log a warning so we can track callers that
		// have not yet been updated to supply an explicit category.
		s.logger.Warn("CreateTransaction called without a Category; defaulting to 'unknown'. Update the caller to supply an explicit FinancialMovementCategory.",
			sharedDomain.Field{Key: "transaction_type", Value: request.TransactionType},
			sharedDomain.Field{Key: "tenant_id", Value: tenantID},
		)
		category = domain.CategoryUnknown
	} else if !domain.IsValidFinancialMovementCategory(string(category)) {
		return nil, sharedDomain.NewDomainError("invalid_category",
			fmt.Sprintf("invalid financial movement category %q; valid values are: %v", category, domain.ValidFinancialMovementCategories()))
	}

	// Validate remaining request fields
	if err := s.validateTransactionRequest(request); err != nil {
		return nil, err
	}

	// Create transaction domain object
	transaction := domain.NewTransaction(
		request.TransactionType,
		request.Description,
		request.Amount,
		request.ClientID,
		request.AgentID,
		request.PropertyID,
		tenantID,
		createdBy,
		request.ClientName,
		request.AgentName,
		request.PropertyTitle,
	)

	// Set category and new Alt-B fields
	transaction.Category = category
	transaction.SourceType = request.SourceType
	transaction.SourceID = request.SourceID
	// Empty key → NULL (skip persisting); non-empty → pointer to a copy.
	// Storing "" would collide with the partial unique index on the next "" insert.
	if request.IdempotencyKey != "" {
		k := request.IdempotencyKey
		transaction.IdempotencyKey = &k
	}

	// Set optional relational fields
	if request.ContractID != nil {
		transaction.ContractID = request.ContractID
	}
	if request.InvoiceID != nil {
		transaction.InvoiceID = request.InvoiceID
	}
	if request.PaymentID != nil {
		transaction.PaymentID = request.PaymentID
	}
	if request.TransactionDate != nil {
		transaction.TransactionDate = *request.TransactionDate
	}
	if request.EffectiveDate != nil {
		transaction.EffectiveDate = *request.EffectiveDate
	}
	if request.Notes != "" {
		transaction.Notes = request.Notes
	}
	if request.Tags != nil {
		transaction.Tags = request.Tags
	}
	if request.Metadata != nil {
		if jsonBytes, err := json.Marshal(request.Metadata); err == nil {
			transaction.Metadata = sharedDomain.JSONRaw(jsonBytes)
		}
	}
	if request.Source != "" {
		transaction.Source = request.Source
	}

	// Set commission rate (use provided rate or default)
	commissionRate := request.CommissionRate
	if commissionRate == 0 {
		commissionRate = s.config.DefaultCommissionRate
	}
	if commissionRate > s.config.MaxCommissionRate {
		return nil, sharedDomain.NewDomainError("commission_rate_too_high",
			fmt.Sprintf("Commission rate %.2f%% exceeds maximum of %.2f%%",
				commissionRate, s.config.MaxCommissionRate))
	}
	if err := transaction.SetCommissionRate(commissionRate); err != nil {
		return nil, err
	}
	// Compute the commission amount from rate × principal. SetCommissionRate
	// only stores the rate; without this step the projector reads
	// transaction.CommissionAmount = 0 and emits an agency ledger entry of
	// 0 XOF (Gap A in alt-b-legacy-parity.md). Mirrors the TaxAmount
	// calculation below.
	if commissionRate > 0 {
		transaction.CommissionAmount = sharedDomain.Money{
			Amount:   int64(float64(request.Amount.Amount) * commissionRate / 100),
			Currency: request.Amount.Currency,
		}
	}

	// Calculate tax if provided
	if request.TaxRate > 0 {
		transaction.TaxRate = request.TaxRate
		transaction.TaxAmount = sharedDomain.Money{
			Amount:   int64(float64(request.Amount.Amount) * request.TaxRate / 100),
			Currency: request.Amount.Currency,
		}
		// Recalculate net amount
		transaction.NetAmount = sharedDomain.Money{
			Amount:   request.Amount.Amount - transaction.TaxAmount.Amount,
			Currency: request.Amount.Currency,
		}
	}

	// Explicit net override wins over both the NewTransaction default (= Amount)
	// and the tax recompute above — see CreateTransactionRequest.NetAmount.
	if request.NetAmount != nil {
		transaction.NetAmount = *request.NetAmount
	}

	// Save transaction + emit TransactionCreatedEvent via outbox — all in one
	// tenant-scoped unit-of-work.
	//
	// The wide field-building block ABOVE is deliberately kept inline and is NOT
	// delegated to CreateTransactionCtx: that entry point builds a narrower
	// aggregate (no InvoiceID/PaymentID/TransactionDate/EffectiveDate/Tags/
	// Metadata/Source and no commission-rate default), so delegating would
	// silently drop those async-only fields — a correctness regression the import
	// Alt-B PostInstallment path (which depends on backdated TransactionDate +
	// Metadata for the projector) relies on. Only the persistence tail runs in the
	// unit-of-work: the already-fully-built aggregate is inserted via the ctx-only
	// pgx writer, and the outbox event is written on the same tx.
	err := s.tx.WithinTenantTx(ctx, tenantID.String(), func(txCtx context.Context) error {
		if err := s.pgxWriter.CreateTransactionCtx(txCtx, transaction); err != nil {
			// writer maps uq_transactions_tenant_source_idempotent → domain.ErrDuplicateSourcePosting
			return err
		}

		// Drain the aggregate's pending events (the original domain-level event
		// emitted by NewTransaction) and append the richer TransactionCreatedEvent
		// required by P3's LedgerProjector.
		transaction.ClearEvents()
		transaction.AddEvent(domain.NewTransactionCreatedEvent(transaction, createdBy))

		// Persist all events to the outbox in the same transaction
		for _, event := range transaction.GetEvents() {
			if err := s.outboxStore.SaveEventCtx(txCtx, event); err != nil {
				return fmt.Errorf("failed to save event to outbox: %w", err)
			}
		}

		return nil
	})

	if err != nil {
		s.logger.Error("Transaction creation failed",
			sharedDomain.Field{Key: "error", Value: err.Error()},
		)
		return nil, err // return as-is — preserves errors.Is(domain.ErrDuplicateSourcePosting); old code re-wrapped but no async caller uses errors.Is
	}

	s.logger.Info("Transaction created successfully",
		sharedDomain.Field{Key: "transaction_id", Value: transaction.ID},
		sharedDomain.Field{Key: "transaction_number", Value: transaction.TransactionNumber},
		sharedDomain.Field{Key: "category", Value: string(transaction.Category)},
		sharedDomain.Field{Key: "amount", Value: transaction.Amount.Amount},
	)

	return transaction, nil
}

// CreateTransactionCtx is the driver-free (ctx-only) entry point cluster
// services call to post a transaction inside their unit-of-work. It resolves the
// caller's open pgx transaction from ctx (via the pgxWriter's ctx methods),
// runs the idempotency probe + category/request validation + aggregate
// construction (commission/tax computation), persists via the ctx-only pgx
// writer, and saves the TransactionCreatedEvent to the outbox on the same tx.
//
// It MUST be called within a persistence.TxManager.WithinTenantTx block — the
// pgxWriter/outbox ctx methods error rather than silently open a fresh,
// non-atomic transaction.
//
// createCommissionRecord is deliberately NOT called here — it only runs from
// UpdateTransactionStatus when a transaction completes.
//
// Requires s.pgxWriter to be wired (WithTransactionPgxWriter).
func (s *TransactionService) CreateTransactionCtx(
	ctx context.Context,
	request CreateTransactionRequest,
	tenantID sharedDomain.ID,
	createdBy sharedDomain.ID,
) (*domain.Transaction, error) {
	if s.pgxWriter == nil {
		return nil, fmt.Errorf("CreateTransactionCtx: no TransactionPgxWriter wired (call WithTransactionPgxWriter first)")
	}

	// --- Idempotency check (pre-write; enlists in the caller's tx via ctx) ---
	if request.IdempotencyKey != "" {
		existing, err := s.pgxWriter.FindByIdempotencyKeyCtx(ctx, tenantID, request.IdempotencyKey)
		if err != nil {
			return nil, fmt.Errorf("idempotency check failed: %w", err)
		}
		if existing != nil {
			s.logger.Info("Returning existing transaction for idempotency key",
				sharedDomain.Field{Key: "idempotency_key", Value: request.IdempotencyKey},
				sharedDomain.Field{Key: "transaction_id", Value: existing.ID},
			)
			return existing, nil
		}
	}

	// --- Category validation ---
	category := request.Category
	if category == "" {
		s.logger.Warn("CreateTransactionCtx called without a Category; defaulting to 'unknown'.",
			sharedDomain.Field{Key: "transaction_type", Value: request.TransactionType},
			sharedDomain.Field{Key: "tenant_id", Value: tenantID},
		)
		category = domain.CategoryUnknown
	} else if !domain.IsValidFinancialMovementCategory(string(category)) {
		return nil, sharedDomain.NewDomainError("invalid_category",
			fmt.Sprintf("invalid financial movement category %q", category))
	}

	if err := s.validateTransactionRequest(request); err != nil {
		return nil, err
	}

	transaction := domain.NewTransaction(
		request.TransactionType,
		request.Description,
		request.Amount,
		request.ClientID,
		request.AgentID,
		request.PropertyID,
		tenantID,
		createdBy,
		request.ClientName,
		request.AgentName,
		request.PropertyTitle,
	)

	transaction.Category = category
	transaction.SourceType = request.SourceType
	transaction.SourceID = request.SourceID
	// Honor caller-supplied dates (parity with CreateTransaction). NewTransaction
	// defaults both to now(); imports backdate them to the historical event date so
	// the projected ledger legs carry the real occurred_at (buildPayloadFromTransaction
	// keys the event's OccurredAt off TransactionDate). Without this, every
	// synchronously-projected renter charge/payment leg was stamped with the import date.
	if request.TransactionDate != nil {
		transaction.TransactionDate = *request.TransactionDate
	}
	if request.EffectiveDate != nil {
		transaction.EffectiveDate = *request.EffectiveDate
	}
	// Empty key → NULL (skip persisting); non-empty → pointer to a copy.
	if request.IdempotencyKey != "" {
		k := request.IdempotencyKey
		transaction.IdempotencyKey = &k
	}

	if request.ContractID != nil {
		transaction.ContractID = request.ContractID
	}
	if request.Notes != "" {
		transaction.Notes = request.Notes
	}

	// Set commission rate
	commissionRate := request.CommissionRate
	if commissionRate > s.config.MaxCommissionRate {
		return nil, sharedDomain.NewDomainError("commission_rate_too_high",
			fmt.Sprintf("Commission rate %.2f%% exceeds maximum of %.2f%%",
				commissionRate, s.config.MaxCommissionRate))
	}
	if err := transaction.SetCommissionRate(commissionRate); err != nil {
		return nil, err
	}
	// Compute commission amount from rate × principal — see CreateTransaction
	// above for the same fix (Gap A in alt-b-legacy-parity.md).
	if commissionRate > 0 {
		transaction.CommissionAmount = sharedDomain.Money{
			Amount:   int64(float64(request.Amount.Amount) * commissionRate / 100),
			Currency: request.Amount.Currency,
		}
	}
	// Calculate tax if provided (parity with CreateTransaction).
	if request.TaxRate > 0 {
		transaction.TaxRate = request.TaxRate
		transaction.TaxAmount = sharedDomain.Money{
			Amount:   int64(float64(request.Amount.Amount) * request.TaxRate / 100),
			Currency: request.Amount.Currency,
		}
		transaction.NetAmount = sharedDomain.Money{
			Amount:   request.Amount.Amount - transaction.TaxAmount.Amount,
			Currency: request.Amount.Currency,
		}
	}

	// Explicit net override wins (parity with CreateTransaction) — see
	// CreateTransactionRequest.NetAmount.
	if request.NetAmount != nil {
		transaction.NetAmount = *request.NetAmount
	}

	// Stamp request metadata onto the transaction (parity with CreateTransaction,
	// line ~249). The inline-projection path (LedgerService.CreateAndProjectInline)
	// relies on this: buildPayloadFromTransaction copies tx.Metadata into the
	// derived event, which deriveOwnerPayout reads for the per-leg localised
	// descriptions (desc_owner_payment / desc_agency_payment) + period/method.
	if request.Metadata != nil {
		if jsonBytes, err := json.Marshal(request.Metadata); err == nil {
			transaction.Metadata = sharedDomain.JSONRaw(jsonBytes)
		}
	}

	if err := s.pgxWriter.CreateTransactionCtx(ctx, transaction); err != nil {
		// The writer already maps the uq_transactions_tenant_source_idempotent
		// violation onto domain.ErrDuplicateSourcePosting — propagate as-is
		// (errors.Is stays intact through the %w below for anything else).
		if errors.Is(err, domain.ErrDuplicateSourcePosting) {
			return nil, err
		}
		return nil, fmt.Errorf("failed to create transaction (pgx): %w", err)
	}

	// Emit the richer event to the outbox — same tx, so commit is atomic.
	transaction.ClearEvents()
	transaction.AddEvent(domain.NewTransactionCreatedEvent(transaction, createdBy))

	for _, event := range transaction.GetEvents() {
		if err := s.outboxStore.SaveEventCtx(ctx, event); err != nil {
			return nil, fmt.Errorf("failed to save event to outbox (pgx): %w", err)
		}
	}

	s.logger.Info("Transaction created in caller tx (pgx)",
		sharedDomain.Field{Key: "transaction_id", Value: transaction.ID},
		sharedDomain.Field{Key: "category", Value: string(transaction.Category)},
	)
	return transaction, nil
}

// UpdateTransactionStatus updates the status of a transaction
func (s *TransactionService) UpdateTransactionStatus(
	ctx context.Context,
	transactionID sharedDomain.ID,
	newStatus domain.TransactionStatus,
	changedBy sharedDomain.ID,
	reason, details string,
) error {
	s.logger.Info("Updating transaction status",
		sharedDomain.Field{Key: "transaction_id", Value: transactionID},
		sharedDomain.Field{Key: "new_status", Value: string(newStatus)},
		sharedDomain.Field{Key: "reason", Value: reason},
	)

	// Get transaction
	transaction, err := s.transactionRepo.GetByID(ctx, transactionID)
	if err != nil {
		return fmt.Errorf("transaction not found: %w", err)
	}

	// Update status
	if err := transaction.UpdateStatus(newStatus, &changedBy, reason, details); err != nil {
		return err
	}

	// Update transaction and save events atomically in one tenant unit-of-work.
	err = s.tx.WithinTenantTx(ctx, transaction.TenantID.String(), func(txCtx context.Context) error {
		// Update transaction - the ctx writer enlists in this tx.
		if err := s.pgxWriter.UpdateTransactionCtx(txCtx, transaction); err != nil {
			return fmt.Errorf("failed to update transaction: %w", err)
		}

		// Handle commission creation if transaction is completed
		if newStatus == domain.TransactionStatusCompleted && transaction.CommissionRate > 0 {
			if err := s.createCommissionRecord(txCtx, transaction); err != nil {
				s.logger.Error("Failed to create commission record",
					sharedDomain.Field{Key: "transaction_id", Value: transactionID},
					sharedDomain.Field{Key: "error", Value: err.Error()},
				)
				// Don't fail the transaction update, just log the error
			}
		}

		// Save transaction events to outbox (within same transaction)
		events := transaction.GetEvents()
		for _, event := range events {
			if err := s.outboxStore.SaveEventCtx(txCtx, event); err != nil {
				return fmt.Errorf("failed to save event to outbox: %w", err)
			}
		}

		return nil
	})

	if err != nil {
		return fmt.Errorf("transaction failed: %w", err)
	}

	s.logger.Info("Transaction status updated successfully",
		sharedDomain.Field{Key: "transaction_id", Value: transactionID},
		sharedDomain.Field{Key: "old_status", Value: string(transaction.Status)},
		sharedDomain.Field{Key: "new_status", Value: string(newStatus)},
	)

	return nil
}

// CompleteTransaction marks a transaction as completed
func (s *TransactionService) CompleteTransaction(
	ctx context.Context,
	transactionID sharedDomain.ID,
	completedBy sharedDomain.ID,
	notes string,
) error {
	return s.UpdateTransactionStatus(
		ctx,
		transactionID,
		domain.TransactionStatusCompleted,
		completedBy,
		"Transaction completed",
		notes,
	)
}

// CancelTransaction cancels a transaction
func (s *TransactionService) CancelTransaction(
	ctx context.Context,
	transactionID sharedDomain.ID,
	cancelledBy sharedDomain.ID,
	reason string,
) error {
	transaction, err := s.transactionRepo.GetByID(ctx, transactionID)
	if err != nil {
		return fmt.Errorf("transaction not found: %w", err)
	}

	if err := transaction.Cancel(reason, cancelledBy); err != nil {
		return err
	}

	// Update transaction and save events atomically in one tenant unit-of-work.
	err = s.tx.WithinTenantTx(ctx, transaction.TenantID.String(), func(txCtx context.Context) error {
		// Update transaction - the ctx writer enlists in this tx.
		if err := s.pgxWriter.UpdateTransactionCtx(txCtx, transaction); err != nil {
			return fmt.Errorf("failed to cancel transaction: %w", err)
		}

		// Save transaction events to outbox (within same transaction)
		events := transaction.GetEvents()
		for _, event := range events {
			if err := s.outboxStore.SaveEventCtx(txCtx, event); err != nil {
				return fmt.Errorf("failed to save event to outbox: %w", err)
			}
		}

		return nil
	})

	if err != nil {
		return fmt.Errorf("transaction failed: %w", err)
	}

	return nil
}

// GetTransaction retrieves a transaction by ID
func (s *TransactionService) GetTransaction(ctx context.Context, transactionID sharedDomain.ID) (*domain.Transaction, error) {
	return s.transactionRepo.GetByID(ctx, transactionID)
}

// ListTransactions lists transactions for a tenant
func (s *TransactionService) ListTransactions(
	ctx context.Context,
	tenantID sharedDomain.ID,
	limit, offset int,
) ([]*domain.Transaction, int64, error) {
	return s.transactionRepo.GetByTenant(ctx, tenantID, limit, offset)
}

// ListTransactionsByProperty lists transactions for a specific property
func (s *TransactionService) ListTransactionsByProperty(
	ctx context.Context,
	propertyID, tenantID sharedDomain.ID,
	limit, offset int,
) ([]*domain.Transaction, int64, error) {
	return s.transactionRepo.GetByProperty(ctx, propertyID, tenantID, limit, offset)
}

// ListTransactionsByAgent lists transactions for a specific agent
func (s *TransactionService) ListTransactionsByAgent(
	ctx context.Context,
	agentID, tenantID sharedDomain.ID,
	limit, offset int,
) ([]*domain.Transaction, int64, error) {
	return s.transactionRepo.GetByAgent(ctx, agentID, tenantID, limit, offset)
}

// ListTransactionsByClient lists transactions for a specific client
func (s *TransactionService) ListTransactionsByClient(
	ctx context.Context,
	clientID, tenantID sharedDomain.ID,
	limit, offset int,
) ([]*domain.Transaction, int64, error) {
	return s.transactionRepo.GetByClient(ctx, clientID, tenantID, limit, offset)
}

// GetTransactionStats retrieves transaction statistics
func (s *TransactionService) GetTransactionStats(
	ctx context.Context,
	tenantID sharedDomain.ID,
	from, to time.Time,
) (*domain.TransactionStats, error) {
	return s.transactionRepo.GetTransactionStats(ctx, tenantID, from, to)
}

// ApproveCommission approves a commission for a transaction
func (s *TransactionService) ApproveCommission(
	ctx context.Context,
	transactionID sharedDomain.ID,
	approvedBy sharedDomain.ID,
) error {
	transaction, err := s.transactionRepo.GetByID(ctx, transactionID)
	if err != nil {
		return fmt.Errorf("transaction not found: %w", err)
	}

	if err := transaction.ApproveCommission(approvedBy); err != nil {
		return err
	}

	if err := s.transactionRepo.Update(ctx, transaction); err != nil {
		return fmt.Errorf("failed to approve commission: %w", err)
	}

	s.logger.Info("Commission approved",
		sharedDomain.Field{Key: "transaction_id", Value: transactionID},
		sharedDomain.Field{Key: "approved_by", Value: approvedBy},
	)

	return nil
}

// MarkCommissionPaid marks a commission as paid
func (s *TransactionService) MarkCommissionPaid(
	ctx context.Context,
	transactionID sharedDomain.ID,
	paymentID sharedDomain.ID,
) error {
	transaction, err := s.transactionRepo.GetByID(ctx, transactionID)
	if err != nil {
		return fmt.Errorf("transaction not found: %w", err)
	}

	if err := transaction.MarkCommissionPaid(paymentID); err != nil {
		return err
	}

	if err := s.transactionRepo.Update(ctx, transaction); err != nil {
		return fmt.Errorf("failed to mark commission as paid: %w", err)
	}

	s.logger.Info("Commission marked as paid",
		sharedDomain.Field{Key: "transaction_id", Value: transactionID},
		sharedDomain.Field{Key: "payment_id", Value: paymentID},
	)

	return nil
}

// GetUnpaidCommissions retrieves transactions with unpaid commissions
func (s *TransactionService) GetUnpaidCommissions(
	ctx context.Context,
	tenantID sharedDomain.ID,
) ([]*domain.Transaction, error) {
	return s.transactionRepo.GetUnpaidCommissions(ctx, tenantID)
}

// ProcessDueCommissions processes commissions that are due for payment
func (s *TransactionService) ProcessDueCommissions(ctx context.Context, tenantID sharedDomain.ID) error {
	s.logger.Info("Processing due commissions", sharedDomain.Field{Key: "tenant_id", Value: tenantID})

	unpaidCommissions, err := s.transactionRepo.GetUnpaidCommissions(ctx, tenantID)
	if err != nil {
		return fmt.Errorf("failed to get unpaid commissions: %w", err)
	}

	dueCount := 0
	for _, transaction := range unpaidCommissions {
		if transaction.IsCommissionDue() {
			// Auto-approve commissions below threshold
			if transaction.CommissionAmount.Amount <= s.config.AutoApproveThreshold {
				if err := transaction.ApproveCommission(sharedDomain.ID{}); err == nil {
					if err := s.transactionRepo.Update(ctx, transaction); err != nil {
						s.logger.Error("Failed to auto-approve commission",
							sharedDomain.Field{Key: "transaction_id", Value: transaction.ID},
							sharedDomain.Field{Key: "error", Value: err.Error()},
						)
					} else {
						dueCount++
					}
				}
			} else {
				dueCount++
			}
		}
	}

	s.logger.Info("Processed due commissions",
		sharedDomain.Field{Key: "due_count", Value: dueCount},
		sharedDomain.Field{Key: "total_unpaid", Value: len(unpaidCommissions)},
	)

	return nil
}

// Helper methods

func (s *TransactionService) validateTransactionRequest(request CreateTransactionRequest) error {
	if request.Amount.Amount <= 0 {
		return sharedDomain.NewDomainError("invalid_amount", "Transaction amount must be greater than zero")
	}

	if request.CommissionRate < 0 || request.CommissionRate > s.config.MaxCommissionRate {
		return sharedDomain.NewDomainError("invalid_commission_rate",
			fmt.Sprintf("Commission rate must be between 0 and %.2f%%", s.config.MaxCommissionRate))
	}

	if request.TaxRate < 0 || request.TaxRate > 100 {
		return sharedDomain.NewDomainError("invalid_tax_rate", "Tax rate must be between 0 and 100%")
	}

	return nil
}

func (s *TransactionService) createCommissionRecord(ctx context.Context, transaction *domain.Transaction) error {
	if transaction.CommissionRate <= 0 {
		return nil // No commission to create
	}

	commission := domain.NewCommission(
		transaction.ID,
		transaction.AgentID,
		transaction.TenantID,
		transaction.AgentName,
		transaction.Amount,
		transaction.CommissionRate,
	)

	// CreateCtx enlists in the caller's unit-of-work (the WithinTenantTx that
	// UpdateTransactionStatus opened), so the commission and the completed
	// transaction commit atomically.
	if err := s.commissionRepo.CreateCtx(ctx, commission); err != nil {
		return fmt.Errorf("failed to create commission record: %w", err)
	}

	s.logger.Info("Commission record created",
		sharedDomain.Field{Key: "commission_id", Value: commission.ID},
		sharedDomain.Field{Key: "transaction_id", Value: transaction.ID},
		sharedDomain.Field{Key: "amount", Value: commission.CommissionAmount.Amount},
	)

	return nil
}
