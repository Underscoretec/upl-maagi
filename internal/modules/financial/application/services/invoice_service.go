package services

import (
	"context"
	"fmt"
	"time"

	documentsServices "maagi/internal/modules/documents/application/services"
	"maagi/internal/modules/financial/domain"
	"maagi/internal/shared/application/persistence"
	"maagi/internal/shared/documentrender"
	sharedDomain "maagi/internal/shared/domain"
	sharedEvents "maagi/internal/shared/events"
	"maagi/internal/shared/infrastructure/messaging/outbox"
)

// InvoiceService provides comprehensive invoice management functionality
type InvoiceService struct {
	invoiceRepo     domain.InvoiceRepository
	documentService *documentsServices.DocumentGenerationService // NEW: Documents Module integration
	eventBus        sharedDomain.EventBus
	logger          sharedDomain.Logger
	config          InvoiceConfig
	outboxStore outbox.Writer

	// settler records a real payment when an invoice is marked paid (optional).
	settler InvoiceSettler

	// chargeReverser releases the unpaid charge of a cancelled invoice (optional).
	chargeReverser InvoiceChargeReverser

	// Ledger integration (optional, wired after construction to avoid circular deps)
	ledgerService     *LedgerService
	renterAccountRepo domain.RenterAccountRepository
	ledgerRepo        domain.LedgerRepository

	// tenantCountryReader resolves a tenant's ISO 3166-1 alpha-2 country code
	// so invoice PDFs render dates in the tenant's civil format. Optional,
	// wired after construction; nil → ISO fallback (unchanged behaviour).
	// Ports the customizations-awareness the invoice module previously owned.
	tenantCountryReader TenantCountryReader

	// numberer assigns invoice numbers from the tenant's configured numbering
	// scheme. Optional, wired after construction; nil → the placeholder set by
	// domain.NewInvoice (generateInvoiceNumber) is kept.
	numberer *InvoiceNumberer

	// renderQueue renders a user's first PDF of an invoice as a job, waited
	// for up to renderWait. Optional; nil renders in the call.
	renderQueue documentrender.InteractiveQueue
	renderWait  time.Duration

	// rentNoticeNumbers gives a rent notice its official number. Optional;
	// nil numbers notices with their invoice's number.
	rentNoticeNumbers RentNoticeNumberer

	// Driver-agnostic WRITE path (Track C — GORM-exit). Wired in prod, so
	// CreateInvoice runs the number + insert + outbox events on ONE
	// TxManager.WithinTenantTx (its own RLS context); the writer, numberer, and
	// outbox resolve that transaction from ctx. Unwired (unit tests) leaves the
	// write path unset. No longer flag-gated — the pgx write path is mandatory
	// wherever the pool is open (Phase 0 — gorm-to-sqlc-migration.md §5.5a). See
	// WithSQLCPilot.
	tx        persistence.TxManager
	pgxWriter InvoicePgxWriter
}

// InvoicePgxWriter is the CTX-ONLY port InvoiceService uses to persist an invoice
// (and its line items) — both methods resolve the active transaction from ctx
// (set by TxManager.WithinTenantTx) so the numbering reservation, the insert/
// update, and the outbox events commit (or roll back) together on ONE
// transaction — no driver type in the signature. Satisfied structurally by the
// concrete *repositories.InvoiceRepository (its ctx-only wrappers enlist via
// database.InTenantTx over the *OnTx methods). Kept out of the domain repository
// interface so pgx stays out of the domain layer, and defined here (not in
// repositories) so services never imports repositories (avoids an import cycle),
// mirroring the renter-statement pilot's StatementPgxWriter.
type InvoicePgxWriter interface {
	CreateInvoice(ctx context.Context, invoice *domain.Invoice) error
	UpdateInvoice(ctx context.Context, invoice *domain.Invoice) error
}

// WithSQLCPilot wires the driver-agnostic invoice write path (TxManager
// unit-of-work + ctx-only writer). Returns the receiver for chaining. Also needs
// the numberer (SetNumberer) so the write path can reserve the number on-tx. No
// longer flag-gated (Phase 0 — §5.5a).
func (s *InvoiceService) WithSQLCPilot(tx persistence.TxManager, writer InvoicePgxWriter) *InvoiceService {
	s.tx = tx
	s.pgxWriter = writer
	return s
}

// SetNumberer wires the optional tenant-configurable invoice numberer.
func (s *InvoiceService) SetNumberer(n *InvoiceNumberer) {
	s.numberer = n
}

// TenantCountryReader is the narrow port the invoice service uses to read a
// tenant's ISO 3166-1 alpha-2 country code (source of truth for civil date
// formatting on rendered invoice PDFs). Implemented by the tenant module's
// resolver; wired via SetTenantCountryReader to avoid a module dependency.
type TenantCountryReader interface {
	GetCountry(ctx context.Context, tenantID sharedDomain.ID) (string, error)
}

// SetRenderQueue wires the job queue a user's first PDF of an invoice renders
// on, and how long the request waits for it.
func (s *InvoiceService) SetRenderQueue(q documentrender.InteractiveQueue, wait time.Duration) {
	s.renderQueue = q
	s.renderWait = wait
}

// SetTenantCountryReader wires the optional country reader after construction.
func (s *InvoiceService) SetTenantCountryReader(r TenantCountryReader) {
	s.tenantCountryReader = r
}

// resolveInvoiceCountry returns the tenant's country code, or "" (→ ISO
// fallback in FormatDateForCountry) when no reader is wired or the lookup
// fails — never blocks PDF generation on a country lookup.
func (s *InvoiceService) resolveInvoiceCountry(ctx context.Context, tenantID sharedDomain.ID) string {
	if s.tenantCountryReader == nil {
		return ""
	}
	country, err := s.tenantCountryReader.GetCountry(ctx, tenantID)
	if err != nil {
		s.logger.Warn("Failed to resolve tenant country for invoice PDF; falling back to ISO date format",
			sharedDomain.Field{Key: "tenant_id", Value: tenantID.String()},
			sharedDomain.Field{Key: "error", Value: err.Error()})
		return ""
	}
	return country
}

// InvoiceConfig holds configuration for invoice operations
type InvoiceConfig struct {
	DefaultCurrency     string `json:"default_currency"`
	DefaultPaymentTerms string `json:"default_payment_terms"`
	DefaultDueDays      int    `json:"default_due_days"`
	DefaultTemplate     string `json:"default_template"`
	DefaultLanguage     string `json:"default_language"`

	// Reminder settings
	ReminderDaysBeforeDue int `json:"reminder_days_before_due"`
	OverdueReminderDays   int `json:"overdue_reminder_days"`
	MaxReminders          int `json:"max_reminders"`

	// Automation settings
	AutoMarkOverdue   bool `json:"auto_mark_overdue"`
	AutoSendReminders bool `json:"auto_send_reminders"`
	EnableAutomation  bool `json:"enable_automation"`

	// Business rules
	MaxDueDays       int   `json:"max_due_days"`
	MinInvoiceAmount int64 `json:"min_invoice_amount"`
	MaxInvoiceAmount int64 `json:"max_invoice_amount"`
}

// NewInvoiceService creates a new invoice service
func NewInvoiceService(
	invoiceRepo domain.InvoiceRepository,
	documentService *documentsServices.DocumentGenerationService, // NEW: Documents Module
	eventBus sharedDomain.EventBus,
	logger sharedDomain.Logger,
	outboxStore outbox.Writer,
) *InvoiceService {
	return &InvoiceService{
		invoiceRepo:     invoiceRepo,
		documentService: documentService,
		eventBus:        eventBus,
		logger:          logger,
		outboxStore:     outboxStore,
		config: InvoiceConfig{
			DefaultCurrency:       "XOF",
			DefaultPaymentTerms:   "Net 30",
			DefaultDueDays:        30,
			DefaultTemplate:       "standard",
			DefaultLanguage:       "en",
			ReminderDaysBeforeDue: 3,
			OverdueReminderDays:   7,
			MaxReminders:          3,
			AutoMarkOverdue:       true,
			AutoSendReminders:     true,
			EnableAutomation:      true,
			MaxDueDays:            365,
			MinInvoiceAmount:      100,
			MaxInvoiceAmount:      10000000000,
		},
	}
}

// CreateInvoiceRequest represents the request to create an invoice
type CreateInvoiceRequest struct {
	ClientID    sharedDomain.ID `json:"client_id"`
	ClientName  string          `json:"client_name"`
	ClientEmail string          `json:"client_email,omitempty"`
	ClientPhone string          `json:"client_phone,omitempty"`
	Title       string          `json:"title"`
	Description string          `json:"description,omitempty"`
	Currency    string          `json:"currency,omitempty"`
	DueDate     *time.Time      `json:"due_date,omitempty"`
	Type        string          `json:"type,omitempty"` // Invoice type: rental, maintenance, utility, penalty, deposit, other

	// Related entities
	PropertyID    *sharedDomain.ID `json:"property_id,omitempty"`
	ContractID    *sharedDomain.ID `json:"contract_id,omitempty"`
	LeaseID       *sharedDomain.ID `json:"lease_id,omitempty"`
	PeriodStart   *time.Time       `json:"period_start,omitempty"`
	PeriodEnd     *time.Time       `json:"period_end,omitempty"`
	ProjectID     *sharedDomain.ID `json:"project_id,omitempty"`
	TransactionID *sharedDomain.ID `json:"transaction_id,omitempty"`

	// Invoice details
	PaymentTerms string `json:"payment_terms,omitempty"`
	Template     string `json:"template,omitempty"`
	Language     string `json:"language,omitempty"`
	Notes        string `json:"notes,omitempty"`
	Terms        string `json:"terms,omitempty"`

	// Tax settings
	TaxRate float64 `json:"tax_rate,omitempty"`
	TaxType string  `json:"tax_type,omitempty"`

	// Items
	Items []CreateInvoiceItemRequest `json:"items,omitempty"`

	// Metadata
	Tags     []string               `json:"tags,omitempty"`
	Metadata map[string]interface{} `json:"metadata,omitempty"`

	// Recurring schedule relationship
	RecurringScheduleID *sharedDomain.ID `json:"recurring_schedule_id,omitempty"`
	ScheduleOccurrence  *int             `json:"schedule_occurrence,omitempty"`

	// Automation flags
	AutoGenerate bool `json:"auto_generate,omitempty"` // Generate PDF immediately after creation
	AutoSend     bool `json:"auto_send,omitempty"`     // Send invoice via email after creation
}

// CreateInvoiceItemRequest represents an invoice item in the create request
type CreateInvoiceItemRequest struct {
	Description string             `json:"description"`
	Quantity    float64            `json:"quantity"`
	UnitPrice   sharedDomain.Money `json:"unit_price"`
	TaxRate     float64            `json:"tax_rate,omitempty"`
	Category    string             `json:"category,omitempty"`
	ProductCode string             `json:"product_code,omitempty"`
	PropertyID  *sharedDomain.ID   `json:"property_id,omitempty"`
	ServiceID   *sharedDomain.ID   `json:"service_id,omitempty"`
	Kind        domain.LineKind    `json:"kind,omitempty"`
}

// buildInvoiceCreatedEvent maps a persisted invoice to the invoice.created
// domain event. Thin wrapper kept for backward compatibility (existing tests
// call it as a method) — delegates to the package-level BuildInvoiceCreatedEvent,
// the single builder shared by every invoice-creation path.
func (s *InvoiceService) buildInvoiceCreatedEvent(invoice *domain.Invoice, autoSend bool) *sharedEvents.InvoiceCreatedEvent {
	return BuildInvoiceCreatedEvent(invoice, autoSend)
}

// BuildInvoiceCreatedEvent maps a persisted invoice to the invoice.created
// domain event. This is the single builder shared by every invoice-creation
// path — InvoiceService.CreateInvoice (HTTP + recurring) and the
// lease-activation FirstInvoiceGenerator — so they can't drift. Rendering is
// event-driven (the financial InvoicePDFEventHandler consumes it), so
// AutoGeneratePDF defaults to true. Property / contract / recurring-schedule
// references are propagated when present.
func BuildInvoiceCreatedEvent(invoice *domain.Invoice, autoSend bool) *sharedEvents.InvoiceCreatedEvent {
	evt := sharedEvents.NewInvoiceCreatedEvent(
		invoice.ID,
		invoice.InvoiceNumber,
		invoice.TenantID,
		invoice.ClientID,
		invoice.ClientName,
		invoice.ClientEmail,
		invoice.TotalAmount.Amount,
		invoice.Currency,
		invoice.DueDate,
		string(invoice.Type),
		true, // AutoGeneratePDF — rendering is event-driven for every invoice
		autoSend,
		invoice.CreatedBy,
	)
	if invoice.PropertyID != nil {
		evt.WithProperty(*invoice.PropertyID)
	}
	if invoice.ContractID != nil {
		evt.WithContract(*invoice.ContractID)
	}
	if invoice.RecurringScheduleID != nil {
		occurrence := 0
		if invoice.ScheduleOccurrence != nil {
			occurrence = *invoice.ScheduleOccurrence
		}
		evt.WithRecurringSchedule(*invoice.RecurringScheduleID, occurrence)
	}
	return evt
}

// BuildImportedInvoiceCreatedEvent mirrors BuildInvoiceCreatedEvent but disables
// PDF auto-generation. A bulk legacy-invoice import must emit invoice.created so
// the renter-AR ledger charge posts (the ledger handler ignores AutoGeneratePDF),
// but it must NOT trigger a PDF render per row — thousands of imported invoices
// would flood the document pipeline. Avis d'Échéance / Factures for imported
// invoices render on demand.
func BuildImportedInvoiceCreatedEvent(invoice *domain.Invoice) *sharedEvents.InvoiceCreatedEvent {
	evt := BuildInvoiceCreatedEvent(invoice, false)
	evt.AutoGeneratePDF = false
	return evt
}

// Helper methods

func (s *InvoiceService) validateCreateRequest(request CreateInvoiceRequest) error {
	if request.ClientID == (sharedDomain.ID{}) {
		return sharedDomain.NewDomainError("missing_client_id", "Client ID is required")
	}
	if request.ClientName == "" {
		return sharedDomain.NewDomainError("missing_client_name", "Client name is required")
	}
	if request.Title == "" {
		return sharedDomain.NewDomainError("missing_title", "Invoice title is required")
	}

	// Validate due date
	if request.DueDate != nil {
		if request.DueDate.Before(time.Now().UTC()) {
			return sharedDomain.NewDomainError("invalid_due_date", "Due date cannot be in the past")
		}

		maxDueDate := time.Now().UTC().AddDate(0, 0, s.config.MaxDueDays)
		if request.DueDate.After(maxDueDate) {
			return sharedDomain.NewDomainError("due_date_too_far", fmt.Sprintf("Due date cannot be more than %d days in the future", s.config.MaxDueDays))
		}
	}

	// Validate currency
	if request.Currency != "" && len(request.Currency) != 3 {
		return sharedDomain.NewDomainError("invalid_currency", "Currency must be a 3-letter ISO code")
	}

	// Validate tax rate
	if request.TaxRate < 0 || request.TaxRate > 100 {
		return sharedDomain.NewDomainError("invalid_tax_rate", "Tax rate must be between 0 and 100")
	}

	// Validate items
	for i, item := range request.Items {
		if item.Description == "" {
			return sharedDomain.NewDomainError("missing_item_description", fmt.Sprintf("Item %d is missing description", i+1))
		}
		if item.Quantity <= 0 {
			return sharedDomain.NewDomainError("invalid_item_quantity", fmt.Sprintf("Item %d quantity must be greater than 0", i+1))
		}
		if item.UnitPrice.Amount <= 0 {
			return sharedDomain.NewDomainError("invalid_item_price", fmt.Sprintf("Item %d unit price must be greater than 0", i+1))
		}
		if item.TaxRate < 0 || item.TaxRate > 100 {
			return sharedDomain.NewDomainError("invalid_item_tax_rate", fmt.Sprintf("Item %d tax rate must be between 0 and 100", i+1))
		}
	}

	return nil
}

func (s *InvoiceService) linkInvoiceToTransaction(ctx context.Context, invoiceID, transactionID sharedDomain.ID) error {
	// This would link the invoice to the transaction in the transaction's metadata
	// For now, we'll just log this - in a full implementation, this would update the transaction
	s.logger.Info("Linking invoice to transaction",
		sharedDomain.Field{Key: "invoice_id", Value: invoiceID},
		sharedDomain.Field{Key: "transaction_id", Value: transactionID},
	)
	return nil
}

// SetLedgerIntegration wires ledger dependencies after construction to avoid circular deps.
func (s *InvoiceService) SetLedgerIntegration(
	ledgerService *LedgerService,
	renterAccountRepo domain.RenterAccountRepository,
	ledgerRepo domain.LedgerRepository,
) {
	s.ledgerService = ledgerService
	s.renterAccountRepo = renterAccountRepo
	s.ledgerRepo = ledgerRepo
}

// autoPostChargeForInvoice posts a charge to the renter's ledger account when an invoice is sent.
// Runs as a non-blocking goroutine — failures are logged but do not affect the invoice send.
func (s *InvoiceService) autoPostChargeForInvoice(invoice *domain.Invoice, tenantID, userID sharedDomain.ID) {
	ctx := context.Background()

	if s.ledgerService == nil || s.renterAccountRepo == nil || s.ledgerRepo == nil {
		return // ledger integration not wired
	}

	// Idempotency: skip if already posted for this invoice
	exists, err := s.ledgerRepo.ExistsBySource(ctx, "invoice", invoice.ID, tenantID)
	if err != nil {
		s.logger.Warn("Failed to check ledger idempotency for invoice",
			sharedDomain.Field{Key: "invoice_id", Value: invoice.ID},
			sharedDomain.Field{Key: "error", Value: err.Error()},
		)
		return
	}
	if exists {
		return
	}

	// Look up renter account by lease ID
	if invoice.ContractID == nil || invoice.ContractID.IsEmpty() {
		return // no lease linked, skip
	}
	renterAccount, err := s.renterAccountRepo.GetByLeaseID(ctx, *invoice.ContractID, tenantID)
	if err != nil || renterAccount == nil {
		s.logger.Info("No renter account for invoice lease, skipping auto-charge",
			sharedDomain.Field{Key: "contract_id", Value: invoice.ContractID},
		)
		return
	}

	// The renter-AR charge uses the dedicated renter_charge movement category so
	// the projector persists a single renter audit entry (#1168). The former
	// per-invoice-type mapping ("rent"/"maintenance"/…) returned invalid ledger
	// categories that fell through to manual_adjustment and were dropped.
	category := string(domain.CategoryRenterCharge)

	invoiceID := invoice.ID
	_, postErr := s.ledgerService.PostChargeToRenter(ctx, PostChargeToRenterRequest{
		AccountID:   renterAccount.GetID(),
		Amount:      invoice.TotalAmount,
		Category:    category,
		Description: fmt.Sprintf("Invoice #%s", invoice.InvoiceNumber),
		OccurredAt:  time.Now().UTC(),
		SourceType:  "invoice",
		SourceID:    &invoiceID,
		PropertyID:  invoice.PropertyID,
	}, tenantID, userID)
	if postErr != nil {
		s.logger.Warn("Failed to auto-post charge for invoice",
			sharedDomain.Field{Key: "invoice_id", Value: invoice.ID},
			sharedDomain.Field{Key: "error", Value: postErr.Error()},
		)
		return
	}

	s.logger.Info("Auto-posted charge for invoice",
		sharedDomain.Field{Key: "invoice_id", Value: invoice.ID},
		sharedDomain.Field{Key: "renter_account_id", Value: renterAccount.GetID()},
	)
}

func (s *InvoiceService) publishStatusChangeEvent(ctx context.Context, invoice *domain.Invoice, status domain.InvoiceStatus, changedBy sharedDomain.ID) error {
	// Publish appropriate domain events based on status
	// This would integrate with the existing event system
	s.logger.Debug("Publishing invoice status change event",
		sharedDomain.Field{Key: "invoice_id", Value: invoice.ID},
		sharedDomain.Field{Key: "status", Value: status},
		sharedDomain.Field{Key: "changed_by", Value: changedBy},
	)
	return nil
}
