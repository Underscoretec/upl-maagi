package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	documentsServices "maagi/internal/modules/documents/application/services"
	documentsDomain "maagi/internal/modules/documents/domain"
	financialDomain "maagi/internal/modules/financial/domain"
	"maagi/internal/modules/owner/application/services/aggregator"
	ownerDomain "maagi/internal/modules/owner/domain"
	"maagi/internal/shared/application/persistence"
	"maagi/internal/shared/documentrender"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/outbox"
	"maagi/internal/shared/numbering"
)

// StatementPersister is the statement persist / event-flush unit-of-work the
// service depends on. Production binds the pgx *OwnerStatementTxWriter; unit tests
// inject an in-memory mock, so the service stays free of a persistence driver and
// the lifecycle tests need no database. The real pgx implementation is covered by
// the Testbed integration tests.
type StatementPersister interface {
	UpdateStatementWithEvents(ctx context.Context, statement *ownerDomain.OwnerStatement) error
	FlushEvents(ctx context.Context, statement *ownerDomain.OwnerStatement) error
	PersistSupersede(ctx context.Context, original, revision *ownerDomain.OwnerStatement) error
	UpdateDocumentPathBackground(ctx context.Context, tenantID, statementID domain.ID, documentPath string) error
}

// StatementReader is the ad-hoc statement read surface the service depends on
// (existence check, active-lease filter). Production binds the pgx
// *OwnerStatementReader; unit tests inject a mock, keeping them database-free.
type StatementReader interface {
	StatementExistsForBatchAndOwner(ctx context.Context, tenantID, batchID, ownerID domain.ID, periodStart time.Time) (bool, error)
	ActiveLeasePropertyIDs(ctx context.Context, tenantID domain.ID, propertyIDs []string) ([]string, error)
}

// OwnerStatementService handles owner statement generation and management
type OwnerStatementService struct {
	financialRepo ownerDomain.FinancialRepository
	ownerRepo     ownerDomain.OwnerRepository
	eventBus      domain.EventBus
	logger        domain.Logger
	config        StatementConfig
	outboxStore   outbox.Writer
	// stmtTxWriter owns the persist+outbox / background-RLS units-of-work for the
	// statement lifecycle, keeping the service free of a persistence driver. In
	// production this is the pgx *OwnerStatementTxWriter; unit tests inject a mock.
	stmtTxWriter StatementPersister
	// stmtReader holds the ad-hoc statement read queries (existence check,
	// active-lease filter) formerly run inline via GORM. Built in the constructor.
	stmtReader      StatementReader
	documentService *documentsServices.DocumentGenerationService // Documents Module
	// Phase 2: ledger-sourced expense totals. Both fields are nil until
	// SetLedgerIntegration is called from the bootstrap cross-module init.
	ledgerRepo       financialDomain.LedgerRepository
	ownerAccountRepo financialDomain.OwnerAccountRepository
	// Phase B: canonical aggregator for owner statement data. When non-nil,
	// populateStatementData uses it instead of GetRentalIncomesByPeriod.
	// Wired via SetAggregator from the bootstrap cross-module init.
	stmtAggregator aggregator.OwnerStatementAggregator
	// F2: per-tenant attribution mode. Optional — nil means clearance (zero-value AggregateOptions).
	// Wired via SetAttributionModeProvider from the bootstrap cross-module init.
	attributionModeProvider AttributionModeProvider
	// GAP A: owner-statement numbering. Both nil until SetNumberer is called
	// from Startup; until then GenerateStatement/Supersede fall back to
	// ownerDomain.FallbackStatementNumber (legacy, not gap-free — tests only,
	// every production write path wires this).
	numberer *OwnerStatementNumberer
	// mailer emails statement PDFs to owners. Nil until SetStatementMailer.
	mailer StatementMailer
	// renderQueue renders statement PDFs in background render jobs. Nil until
	// SetRenderQueue; then GenerateStatement renders in a goroutine as before.
	renderQueue documentrender.Queue
	// Review by exception (SetReviewRules). Nil: default rules; held-or-adjusted then always asks for review.
	reviewRules ReviewRulesReader
	attention   StatementAttentionReader
	// languageResolver gives the agency's document language (nil: French). Wired via SetTenantLanguageResolver.
	languageResolver documentsServices.TenantLanguageResolver
	// statementPDFLoader replaces statementPDF in unit tests (no document service).
	statementPDFLoader func(context.Context, *ownerDomain.OwnerStatement) ([]byte, error)
	tx                 persistence.TxManager
}

// StatementConfig holds configuration for statement operations
type StatementConfig struct {
	DefaultCurrency          string   `json:"default_currency"`
	DefaultCommissionRate    float64  `json:"default_commission_rate"`
	DefaultTaxRate           float64  `json:"default_tax_rate"`
	DefaultStatementType     string   `json:"default_statement_type"`
	StatementDueDays         int      `json:"statement_due_days"`
	EnableAutoGeneration     bool     `json:"enable_auto_generation"`
	EnableAutoDelivery       bool     `json:"enable_auto_delivery"`
	PDFTemplateID            string   `json:"pdf_template_id"`
	ExcelTemplateID          string   `json:"excel_template_id"`
	IncludePropertyDetails   bool     `json:"include_property_details"`
	IncludeExpenseBreakdown  bool     `json:"include_expense_breakdown"`
	IncludeCommissionDetails bool     `json:"include_commission_details"`
	IncludeTaxSummary        bool     `json:"include_tax_summary"`
	DefaultDeliveryMethods   []string `json:"default_delivery_methods"`
}

// NewOwnerStatementService creates a new owner statement service
func NewOwnerStatementService(
	financialRepo ownerDomain.FinancialRepository,
	ownerRepo ownerDomain.OwnerRepository,
	eventBus domain.EventBus,
	logger domain.Logger,
	stmtTxWriter StatementPersister,
	stmtReader StatementReader,
	outboxStore outbox.Writer,
	documentService *documentsServices.DocumentGenerationService, // NEW: Documents Module
) *OwnerStatementService {
	return &OwnerStatementService{
		financialRepo:   financialRepo,
		ownerRepo:       ownerRepo,
		eventBus:        eventBus,
		logger:          logger,
		outboxStore:     outboxStore,
		stmtTxWriter:    stmtTxWriter,
		stmtReader:      stmtReader,
		documentService: documentService, // NEW: Documents Module
		config: StatementConfig{
			DefaultCurrency:          "XOF",
			DefaultCommissionRate:    10.0,
			DefaultTaxRate:           0.0,
			DefaultStatementType:     string(ownerDomain.StatementTypeMonthly),
			StatementDueDays:         7,
			EnableAutoGeneration:     true,
			EnableAutoDelivery:       false,
			IncludePropertyDetails:   true,
			IncludeExpenseBreakdown:  true,
			IncludeCommissionDetails: true,
			IncludeTaxSummary:        false,
			DefaultDeliveryMethods:   []string{"email"},
		},
	}
}

// SetLedgerIntegration wires the financial ledger repository and owner account
// repository into the statement service for Phase 2 expense-total calculation.
// This follows the same late-binding pattern used by InvoiceService and
// PaymentService (SetLedgerIntegration) to avoid circular bootstrap ordering.
// Until this method is called, the service falls back to the Phase 1
// owner.owner_expenses query path.
func (s *OwnerStatementService) SetLedgerIntegration(
	ledgerRepo financialDomain.LedgerRepository,
	ownerAccountRepo financialDomain.OwnerAccountRepository,
) {
	s.ledgerRepo = ledgerRepo
	s.ownerAccountRepo = ownerAccountRepo
}

// SetAggregator wires the canonical owner statement aggregator (Phase B).
// Once wired, populateStatementData delegates the rental-income computation to
// the aggregator instead of calling GetRentalIncomesByPeriod.  The aggregator
// reads directly from rental.rent_payments via the same RLS-bearing context,
// so the correct GrossRentalIncome is produced even for a freshly created
// statement that has no prior owner_rental_incomes rows.
func (s *OwnerStatementService) SetAggregator(agg aggregator.OwnerStatementAggregator) {
	s.stmtAggregator = agg
}

// SetRenderQueue makes new statements' PDFs render in background render jobs
// (documentrender.KindOwnerStatement, run by RenderStatementPDF), so a month
// generated for every owner renders a bounded number at a time.
func (s *OwnerStatementService) SetRenderQueue(q documentrender.Queue) {
	s.renderQueue = q
}

// queueStatementPDF queues the statement's PDF render. Reports whether it was
// queued; when not, the caller renders it itself.
func (s *OwnerStatementService) queueStatementPDF(ctx context.Context, statement *ownerDomain.OwnerStatement) bool {
	if s.renderQueue == nil {
		return false
	}
	err := s.renderQueue.Enqueue(ctx, documentrender.Request{
		Kind: documentrender.KindOwnerStatement, TenantID: statement.TenantID, EntityID: statement.ID,
		Label: statement.StatementNumber,
	})
	if err != nil {
		s.logger.Warn("Could not queue the statement PDF; rendering it now",
			domain.Field{Key: "statement_id", Value: statement.ID},
			domain.Field{Key: "error", Value: err.Error()})
		return false
	}
	return true
}

// RenderStatementPDF is the render task of documentrender.KindOwnerStatement:
// it renders the PDF of statement req.EntityID and records its download link.
// Errors are returned so the job retries.
func (s *OwnerStatementService) RenderStatementPDF(ctx context.Context, req documentrender.Request) error {
	statement, err := s.financialRepo.GetStatementByID(ctx, req.TenantID, req.EntityID)
	if err != nil {
		return fmt.Errorf("owner statement render: load statement %s: %w", req.EntityID, err)
	}
	return s.renderStatementPDF(ctx, statement)
}

// SetTenantLanguageResolver wires the agency's primary language, the language its finalized statements render in.
// Without it they render in French, the agencies' document language.
func (s *OwnerStatementService) SetTenantLanguageResolver(r documentsServices.TenantLanguageResolver) {
	s.languageResolver = r
}

// statementDocumentLanguage is the language a finalized statement renders in: the agency's primary language when it
// is one the statement is written in (English or French), else French. Previews carry their own explicit language.
func (s *OwnerStatementService) statementDocumentLanguage(ctx context.Context, tenantID domain.ID) string {
	if s.languageResolver != nil {
		switch lang := s.languageResolver.GetPrimaryLanguage(ctx, tenantID); lang {
		case "en", "fr":
			return lang
		}
	}
	return "fr"
}

// SetAttributionModeProvider wires the per-tenant attribution-mode lookup (F2).
// If never called, every aggregator call uses the zero-value AggregateOptions{}
// which maps to AttributionModeClearance — preserving Phase A behaviour.
func (s *OwnerStatementService) SetAttributionModeProvider(p AttributionModeProvider) {
	s.attributionModeProvider = p
}

// SetNumberer wires the owner-statement numberer and the pgx TxManager used to
// reserve its number atomically with the statement persist (GAP A — gap-free,
// tenant-configurable numbering via numbering.DocumentTypeOwnerStatement,
// replacing the module-local timestamp+random generator). Late-bound, like
// SetLedgerIntegration/SetAggregator, to avoid a bootstrap circular dependency.
// Until this is called, GenerateStatement and Supersede fall back to
// ownerDomain.FallbackStatementNumber (not gap-free) — every production write
// path wires this in Startup; only tests that don't call it keep the fallback.
func (s *OwnerStatementService) SetNumberer(numberer *OwnerStatementNumberer, tx persistence.TxManager) {
	s.numberer = numberer
	s.tx = tx
}

// persistNewStatement is the single choke point every new-statement write
// goes through (GAP A): when the numberer is wired, the owner code is
// resolved (a read, done BEFORE the tx), then the {SEQ} counter reservation
// and persist run on ONE transaction via s.tx.WithinTenantTx — a failed
// persist rolls back the reservation too, so the sequence stays gap-free.
// `statement` is the newly-created aggregate whose StatementNumber this sets;
// `persist` is the caller's actual write (CreateStatement, or
// PersistSupersede for the revision path) — it must write `statement` using
// the ctx it is given so it enlists in the same transaction.
//
// Without a wired numberer (tests only — every production write path wires
// this in Startup), it falls back to the legacy, non-gap-free
// ownerDomain.FallbackStatementNumber and persists outside any special tx,
// preserving the pre-GAP-A behaviour those callers rely on.
func (s *OwnerStatementService) persistNewStatement(ctx context.Context, statement *ownerDomain.OwnerStatement, persist func(ctx context.Context) error) error {
	if s.numberer == nil || s.tx == nil {
		if statement.StatementNumber == "" {
			statement.StatementNumber = ownerDomain.FallbackStatementNumber(statement.StatementType, statement.Period)
		}
		return persist(ctx)
	}
	ownerCode := s.numberer.ResolveOwnerCode(ctx, statement.TenantID, statement.OwnerID)
	return s.tx.WithinTenantTx(ctx, statement.TenantID.String(), func(ctx context.Context) error {
		number, err := s.numberer.Next(ctx, statement.TenantID, ownerCode, numbering.DocumentRef{OwnerID: statement.OwnerID})
		if err != nil {
			return fmt.Errorf("failed to reserve owner statement number: %w", err)
		}
		statement.StatementNumber = number
		return persist(ctx)
	})
}

// ========== Request/Response DTOs ==========

// GenerateStatementRequest represents a request to generate an owner statement
type GenerateStatementRequest struct {
	OwnerID        domain.ID                           `json:"owner_id"`
	StatementType  ownerDomain.OwnerStatementType      `json:"statement_type"`
	Period         ownerDomain.StatementPeriod         `json:"period"`
	Currency       string                              `json:"currency,omitempty"`
	CommissionRate *float64                            `json:"commission_rate,omitempty"`
	TaxRate        *float64                            `json:"tax_rate,omitempty"`
	TaxManagement  ownerDomain.TaxManagementPreference `json:"tax_management,omitempty"`
	IncludeOptions StatementIncludeOptions             `json:"include_options,omitempty"`
	Notes          string                              `json:"notes,omitempty"`
	TenantID       domain.ID                           `json:"tenant_id"`
	GeneratedBy    domain.ID                           `json:"generated_by"`
	// P9: actively-managed filter flags.
	// IncludeEmpty=true (default): show active-lease properties even with no recovered rent.
	// IncludeEmpty=false: omit active-lease properties that had zero rent recovered in the period.
	// Properties with NO active lease are always excluded regardless of this flag.
	IncludeEmpty bool `json:"include_empty"`
	// PaymentBatchID links this statement to a batch payout (populated by P7).
	// When set, the remittance block is populated from the batch.
	PaymentBatchID *domain.ID `json:"payment_batch_id,omitempty"`
}

// StatementIncludeOptions defines what to include in the statement
type StatementIncludeOptions struct {
	PropertyDetails       bool `json:"property_details"`
	ExpenseBreakdown      bool `json:"expense_breakdown"`
	CommissionCalculation bool `json:"commission_calculation"`
	TaxSummary            bool `json:"tax_summary"`
	PaymentHistory        bool `json:"payment_history"`
}

// BulkGenerateStatementRequest represents a bulk statement generation request
type BulkGenerateStatementRequest struct {
	OwnerIDs        []domain.ID                    `json:"owner_ids"`
	StatementType   ownerDomain.OwnerStatementType `json:"statement_type"`
	Period          ownerDomain.StatementPeriod    `json:"period"`
	IncludeOptions  StatementIncludeOptions        `json:"include_options,omitempty"`
	DeliveryMethods []string                       `json:"delivery_methods,omitempty"`
	TenantID        domain.ID                      `json:"tenant_id"`
	GeneratedBy     domain.ID                      `json:"generated_by"`
	// P9: see GenerateStatementRequest.IncludeEmpty
	IncludeEmpty bool `json:"include_empty"`
	// PaymentBatchID — set by P7 to link auto-statements to their triggering batch
	PaymentBatchID *domain.ID `json:"payment_batch_id,omitempty"`
}

// StatementDeliveryRequest represents a request to deliver a statement
type StatementDeliveryRequest struct {
	StatementID    domain.ID `json:"statement_id"`
	DeliveryMethod string    `json:"delivery_method"` // email, whatsapp, download
	RecipientEmail string    `json:"recipient_email,omitempty"`
	RecipientPhone string    `json:"recipient_phone,omitempty"`
	Message        string    `json:"message,omitempty"`
	Format         string    `json:"format"` // pdf, excel, csv
	TenantID       domain.ID `json:"tenant_id"`
	DeliveredBy    domain.ID `json:"delivered_by"`
}

// StatementApprovalRequest represents a request to approve a statement
type StatementApprovalRequest struct {
	StatementID domain.ID `json:"statement_id"`
	Approved    bool      `json:"approved"`
	Notes       string    `json:"notes,omitempty"`
	TenantID    domain.ID `json:"tenant_id"`
	ApprovedBy  domain.ID `json:"approved_by"`
}

// GenerateStatementResponse represents the response from generating a statement
type GenerateStatementResponse struct {
	Statement      *ownerDomain.OwnerStatement `json:"statement"`
	GeneratedFiles []GeneratedFile             `json:"generated_files,omitempty"`
	DeliveryStatus DeliveryStatus              `json:"delivery_status,omitempty"`
	// ReviewReasons: why the statement is held for review; empty when it was
	// finalized (ready to send).
	ReviewReasons []ReviewReason `json:"review_reasons,omitempty"`
}

// ErrStatementNotSettled: the statement was generated and saved, but the
// review step could not finalize it or hold it for review; it stays a draft.
// GenerateStatement returns it with the response.
var ErrStatementNotSettled = errors.New("statement_not_settled")

// BulkGenerateStatementResponse represents the response from bulk generation
type BulkGenerateStatementResponse struct {
	TotalRequested int                           `json:"total_requested"`
	TotalGenerated int                           `json:"total_generated"`
	TotalFailed    int                           `json:"total_failed"`
	Statements     []*ownerDomain.OwnerStatement `json:"statements"`
	Errors         []StatementError              `json:"errors,omitempty"`
	GeneratedFiles []GeneratedFile               `json:"generated_files,omitempty"`
}

// GeneratedFile represents a generated statement file
type GeneratedFile struct {
	StatementID domain.ID `json:"statement_id"`
	Format      string    `json:"format"`
	FilePath    string    `json:"file_path"`
	FileURL     string    `json:"file_url,omitempty"`
	FileSize    int64     `json:"file_size"`
	GeneratedAt time.Time `json:"generated_at"`
}

// DeliveryStatus represents the delivery status of a statement
type DeliveryStatus struct {
	Delivered      bool      `json:"delivered"`
	DeliveryMethod string    `json:"delivery_method"`
	DeliveredAt    time.Time `json:"delivered_at,omitempty"`
	Recipient      string    `json:"recipient"`
	Error          string    `json:"error,omitempty"`
}

// StatementError represents an error that occurred during statement generation
type StatementError struct {
	OwnerID domain.ID `json:"owner_id"`
	Error   string    `json:"error"`
}

// ========== Statement Generation ==========

// ========== P7 Idempotency Helpers ==========

// ========== Statement Retrieval ==========

// runAggregatorForStatement builds AggregateOptions (with per-tenant attribution
// mode) and calls the aggregator once for the statement's billing period.
func (s *OwnerStatementService) runAggregatorForStatement(
	ctx context.Context,
	stmt *ownerDomain.OwnerStatement,
) (*aggregator.OwnerStatementSnapshot, error) {
	aggPeriod := aggregator.Period{
		Start: stmt.Period.StartDate,
		End:   stmt.Period.EndDate,
	}

	opts := aggregator.AggregateOptions{}
	if s.attributionModeProvider != nil {
		mode, err := s.attributionModeProvider.GetOwnerStatementAttributionMode(ctx, stmt.TenantID)
		if err != nil {
			s.logger.Error("failed to read attribution mode in GetStatement; falling back to clearance",
				domain.Field{Key: "tenant_id", Value: stmt.TenantID.String()},
				domain.Field{Key: "error", Value: err.Error()},
			)
		} else {
			opts.AttributionMode = aggregator.AttributionMode(mode)
		}
	}

	snap, err := s.stmtAggregator.Aggregate(ctx, stmt.TenantID, stmt.OwnerID, aggPeriod, opts)
	if err != nil {
		return nil, fmt.Errorf("runAggregatorForStatement: %w", err)
	}
	return snap, nil
}

// projectIncomesFromSnapshot converts the aggregator snapshot into the
// OwnerRentalIncome slice expected by the JSON wire format.
// Field names and types are identical to the pre-F10 persisted-row path.
func projectIncomesFromSnapshot(
	snap *aggregator.OwnerStatementSnapshot,
	stmt *ownerDomain.OwnerStatement,
) []ownerDomain.OwnerRentalIncome {
	aggPeriod := aggregator.Period{Start: stmt.Period.StartDate, End: stmt.Period.EndDate}
	incomes := make([]ownerDomain.OwnerRentalIncome, 0)
	for _, propSnap := range snap.Properties {
		for _, tenant := range propSnap.Tenants {
			income := ownerDomain.OwnerRentalIncome{
				Entity:          domain.NewEntity(domain.NewID(), stmt.TenantID, stmt.CreatedBy),
				StatementID:     stmt.ID,
				PropertyID:      propSnap.PropertyID,
				PropertyAddress: propSnap.Name,
				MonthlyRent: domain.Money{
					Amount:   tenant.MonthlyRent,
					Currency: snap.Currency,
				},
				RentPeriod:   aggPeriod.Start.Format("January 2006"),
				DaysInPeriod: daysInMonth(aggPeriod.Start),
				RentReceived: domain.Money{
					Amount:   tenant.AmountRecovered,
					Currency: snap.Currency,
				},
				OutstandingAmount: domain.Money{
					Amount:   tenant.UnpaidAmount,
					Currency: snap.Currency,
				},
				RenterID:       tenant.RenterID,
				RenterName:     tenant.Name,
				CommissionType: ownerDomain.CommissionTypePercentage,
				CommissionRate: tenant.CommissionRate,
				CommissionAmount: domain.Money{
					Amount:   tenant.AgencyCommission,
					Currency: snap.Currency,
				},
			}
			incomes = append(incomes, income)
		}
	}
	return incomes
}

// projectExpensesFromSnapshot converts the aggregator snapshot into the
// OwnerExpense slice expected by the JSON wire format for GET
// /owners/:id/statements/:id. Field names, types, and ordering are identical
// to the pre-F3 owner.owner_expenses query path.
func projectExpensesFromSnapshot(
	snap *aggregator.OwnerStatementSnapshot,
	stmt *ownerDomain.OwnerStatement,
) []ownerDomain.OwnerExpense {
	expenses := make([]ownerDomain.OwnerExpense, 0, len(snap.Expenses))
	for _, expLine := range snap.Expenses {
		expenses = append(expenses, ownerDomain.OwnerExpense{
			Entity:      domain.NewEntity(expLine.ID, stmt.TenantID, stmt.CreatedBy),
			StatementID: stmt.ID,
			Category:    expLine.Category,
			ExpenseType: ownerDomain.ExpenseTypeOther,
			Description: expLine.Description,
			Amount: domain.Money{
				Amount:   expLine.Amount,
				Currency: snap.Currency,
			},
			VendorName: expLine.VendorName,
			IsApproved: true,
		})
	}
	return expenses
}

// projectRentalIncomesFromAggregator wraps runAggregatorForStatement and
// projectIncomesFromSnapshot for callers outside populateStatementData.
func (s *OwnerStatementService) projectRentalIncomesFromAggregator(
	ctx context.Context,
	stmt *ownerDomain.OwnerStatement,
) ([]ownerDomain.OwnerRentalIncome, error) {
	snap, err := s.runAggregatorForStatement(ctx, stmt)
	if err != nil {
		return nil, err
	}
	return projectIncomesFromSnapshot(snap, stmt), nil
}

// ========== Statement Status Management ==========

// ========== Statement Delivery ==========

// ========== Helper Methods ==========

// filterActiveLeaseProperties returns only those property IDs from the ownership list that
// have at least one active lease in rental.leases. Uses an EXISTS subquery per property
// rather than a JOIN to avoid fan-out when an owner has multiple properties.
//
// SQL equivalent (executed per property ID set):
//
//	SELECT po.property_id FROM <ownerships> po
//	WHERE EXISTS (
//	  SELECT 1 FROM rental.leases l
//	  WHERE l.property_id = po.property_id
//	    AND l.status = 'active'
//	    AND l.tenant_id = $tenantID
//	)
func (s *OwnerStatementService) filterActiveLeaseProperties(
	ctx context.Context,
	ownerships []ownerDomain.PropertyOwner,
	tenantID domain.ID,
) ([]domain.ID, error) {
	if len(ownerships) == 0 {
		return nil, nil
	}

	// Collect candidate property IDs
	allIDs := make([]string, len(ownerships))
	for i, o := range ownerships {
		allIDs[i] = o.PropertyID.String()
	}

	// Which of these property IDs have at least one active lease?
	//
	// Two regressions were lurking here:
	//   (1) An earlier UNNEST-based attempt silently discarded its error
	//       (`_ = err`), and a failed first query poisoned the request's
	//       RLS-bearing transaction so every subsequent query — including
	//       the actual statement insert — failed with `current transaction
	//       is aborted`. Removed in a prior pass.
	//   (2) The "simpler" replacement used `WHERE l.property_id = ANY(?)`
	//       with a Go `[]string`. GORM expands `?` with a slice into
	//       `($1,$2,…)` (multi-arg for IN), which is invalid syntax inside
	//       `= ANY(...)`. The query then errored and poisoned the tx the
	//       same way. Switched to `IN (?)` — GORM's native idiom for
	//       slice-to-Postgres-array expansion — and wrapped the call in a
	//       savepoint so any future query mistake doesn't bring down the
	//       enclosing transaction.
	// stmtReader.ActiveLeasePropertyIDs runs on its own tenant-scoped pgx tx
	// (RunInTenantTx on the pilot pool), so no outer-tx savepoint guard is needed.
	activeIDs, err := s.stmtReader.ActiveLeasePropertyIDs(ctx, tenantID, allIDs)
	if err != nil {
		return nil, fmt.Errorf("filterActiveLeaseProperties: %w", err)
	}

	activeSet := make(map[string]bool, len(activeIDs))
	for _, id := range activeIDs {
		activeSet[id] = true
	}

	result := make([]domain.ID, 0, len(ownerships))
	for _, o := range ownerships {
		if activeSet[o.PropertyID.String()] {
			result = append(result, o.PropertyID)
		}
	}
	return result, nil
}

// populateStatementData populates the statement with rental incomes, expenses, and adjustments.
//
// Phase B: rental incomes are produced by aggregator.Aggregate() when the
// aggregator is wired. The aggregator reads rental.rent_payments directly,
// handles Paid/Partial/Overpaid correctly, and builds OwnerRentalIncome rows.
//
// F3: expenses are also produced by aggregator.Aggregate() from
// financial.expenses. The previous owner.owner_expenses legacy path and the
// Phase-2 ledger TotalExpenses override are both removed — the aggregator is
// now the single authoritative source for both income and expense line-items.
func (s *OwnerStatementService) populateStatementData(
	ctx context.Context,
	statement *ownerDomain.OwnerStatement,
	request GenerateStatementRequest,
) error {
	s.logger.Debug("Populating statement data",
		domain.Field{Key: "statement_id", Value: statement.ID},
		domain.Field{Key: "owner_id", Value: statement.OwnerID},
		domain.Field{Key: "period_start", Value: request.Period.StartDate},
		domain.Field{Key: "period_end", Value: request.Period.EndDate},
	)

	// 1+2. Build rental income and expense line-items from a single aggregator call.
	//
	// Aggregator path (preferred, production): one call produces both
	// snap.Properties[].Tenants[] (rental income rows) and snap.Expenses[]
	// (financial.expenses rows). Rental income attribution mode is read from the
	// per-tenant provider; expenses always use incurred_date as the anchor.
	//
	// Legacy path (fallback): when the aggregator is nil (unit-test environments
	// without the full dependency graph), rental incomes come from the pre-Phase-B
	// owner_rental_incomes query; TotalExpenses stays 0 (the legacy
	// owner.owner_expenses path was dead-wired and is removed in F3).
	if s.stmtAggregator != nil {
		aggPeriod := aggregator.Period{
			Start: request.Period.StartDate,
			End:   request.Period.EndDate,
		}
		aggOpts := aggregator.AggregateOptions{}
		if s.attributionModeProvider != nil {
			mode, modeErr := s.attributionModeProvider.GetOwnerStatementAttributionMode(ctx, request.TenantID)
			if modeErr != nil {
				s.logger.Error("failed to read attribution mode; falling back to clearance",
					domain.Field{Key: "tenant_id", Value: request.TenantID.String()},
					domain.Field{Key: "error", Value: modeErr.Error()},
				)
			} else {
				aggOpts.AttributionMode = aggregator.AttributionMode(mode)
			}
		}

		snap, aggErr := s.stmtAggregator.Aggregate(ctx, request.TenantID, request.OwnerID, aggPeriod, aggOpts)
		if aggErr != nil {
			// Non-fatal: fall back to legacy income path; expenses will be 0.
			s.logger.Warn("Aggregator failed — falling back to legacy rental-income query; TotalExpenses will be 0",
				domain.Field{Key: "error", Value: aggErr.Error()},
			)
			s.populateRentalIncomesLegacy(ctx, statement, request)
		} else {
			// Apply rental income rows
			for _, propSnap := range snap.Properties {
				for _, tenant := range propSnap.Tenants {
					if !request.IncludeEmpty && tenant.AmountRecovered == 0 {
						continue
					}
					income := ownerDomain.OwnerRentalIncome{
						Entity:            domain.NewEntity(domain.NewID(), request.TenantID, request.GeneratedBy),
						StatementID:       statement.ID,
						PropertyID:        propSnap.PropertyID,
						PropertyAddress:   propSnap.Name,
						PropertyReference: "",
						MonthlyRent: domain.Money{
							Amount:   tenant.MonthlyRent,
							Currency: snap.Currency,
						},
						RentPeriod:   aggPeriod.Start.Format("January 2006"),
						DaysInPeriod: daysInMonth(aggPeriod.Start),
						RentReceived: domain.Money{
							Amount:   tenant.AmountRecovered,
							Currency: snap.Currency,
						},
						OutstandingAmount: domain.Money{
							Amount:   tenant.UnpaidAmount,
							Currency: snap.Currency,
						},
						RenterID:       tenant.RenterID,
						RenterName:     tenant.Name,
						CommissionType: ownerDomain.CommissionTypePercentage,
						CommissionRate: tenant.CommissionRate,
						CommissionAmount: domain.Money{
							Amount:   tenant.AgencyCommission,
							Currency: snap.Currency,
						},
					}
					statement.AddRentalIncome(income)
				}
			}
			// Apply expense rows (F3) — aggregator fetched from financial.expenses
			for _, expLine := range snap.Expenses {
				expense := ownerDomain.OwnerExpense{
					Entity:      domain.NewEntity(expLine.ID, request.TenantID, request.GeneratedBy),
					StatementID: statement.ID,
					Category:    expLine.Category,
					ExpenseType: ownerDomain.ExpenseTypeOther,
					Description: expLine.Description,
					Amount: domain.Money{
						Amount:   expLine.Amount,
						Currency: snap.Currency,
					},
					VendorName: expLine.VendorName,
					IsApproved: true,
				}
				statement.AddExpense(expense)
			}
			s.logger.Debug("Aggregator-sourced data applied to statement",
				domain.Field{Key: "income_rows", Value: len(statement.RentalIncomes)},
				domain.Field{Key: "expense_rows", Value: len(snap.Expenses)},
				domain.Field{Key: "total_recovered", Value: snap.Totals.TotalRecovered},
				domain.Field{Key: "total_expenses", Value: snap.Totals.TotalExpenses},
			)
		}
	} else {
		s.populateRentalIncomesLegacy(ctx, statement, request)
		// TotalExpenses stays 0 — legacy path intentionally omitted in F3.
	}

	// 3. Query adjustments for the period. GetAdjustmentsByPeriod runs on its own
	// pgx tenant tx, so no outer-tx savepoint guard is needed.
	adjustments, err := s.financialRepo.GetAdjustmentsByPeriod(ctx, request.TenantID, request.OwnerID, request.Period.StartDate, request.Period.EndDate)
	if err != nil {
		s.logger.Warn("Failed to get adjustments — skipping (empty result assumed)",
			domain.Field{Key: "error", Value: err.Error()},
		)
		adjustments = nil
	}
	for _, adjustment := range adjustments {
		if !adjustment.IsApproved {
			continue
		}
		statement.AddAdjustment(adjustment)
	}
	s.logger.Debug("Added adjustments to statement",
		domain.Field{Key: "adjustment_count", Value: len(adjustments)},
	)

	// 4. P9: populate the remittance block when a payment batch ID is attached.
	//    The actual batch JOIN is deferred to P7 (auto-statement trigger). Here we
	//    only carry the PaymentBatchID forward so the template variable is available;
	//    P7 supplies full method/bank/reference/date fields.
	//    (No-op when PaymentBatchID is nil — template handles gracefully.)

	s.logger.Info("Statement data populated successfully",
		domain.Field{Key: "statement_id", Value: statement.ID},
		domain.Field{Key: "gross_rental_income", Value: statement.GrossRentalIncome.Amount},
		domain.Field{Key: "agency_commission", Value: statement.AgencyCommission.Amount},
		domain.Field{Key: "total_expenses", Value: statement.TotalExpenses.Amount},
		domain.Field{Key: "amount_due", Value: statement.AmountDue.Amount},
	)

	return nil
}

// populateRentalIncomesLegacy is the pre-Phase-B fallback path that reads
// owner.owner_rental_incomes rows written by prior event-handler runs.  For a
// freshly-generated statement (no prior rows) this returns nothing and
// GrossRentalIncome stays 0.  Retained for backward compatibility and unit-test
// environments that do not bootstrap the full dependency graph.
func (s *OwnerStatementService) populateRentalIncomesLegacy(
	ctx context.Context,
	statement *ownerDomain.OwnerStatement,
	request GenerateStatementRequest,
) {
	// 1. Get owner's actively-managed properties (P9: EXISTS predicate on rental.leases).
	//    Only properties with at least one active lease appear in the statement.
	allOwnerships, err := s.ownerRepo.GetPropertyOwnerships(ctx, request.TenantID, request.OwnerID)
	if err != nil {
		s.logger.Warn("Legacy path: failed to get owner properties — skipping rental incomes",
			domain.Field{Key: "error", Value: err.Error()},
		)
		return
	}

	// Filter to actively-managed properties using an EXISTS subquery.
	activePropertyIDs, err := s.filterActiveLeaseProperties(ctx, allOwnerships, request.TenantID)
	if err != nil {
		s.logger.Warn("Active-lease filter failed — using all ownerships as fallback",
			domain.Field{Key: "error", Value: err.Error()},
		)
		activePropertyIDs = make([]domain.ID, len(allOwnerships))
		for i, p := range allOwnerships {
			activePropertyIDs[i] = p.PropertyID
		}
	}

	s.logger.Debug("Legacy path: found actively-managed properties for owner",
		domain.Field{Key: "all_properties", Value: len(allOwnerships)},
		domain.Field{Key: "active_lease_properties", Value: len(activePropertyIDs)},
	)

	var rentalIncomes []ownerDomain.OwnerRentalIncome
	rentalIncomes, err = s.financialRepo.GetRentalIncomesByPeriod(
		ctx, request.TenantID, request.OwnerID,
		request.Period.StartDate, request.Period.EndDate,
	)
	if err != nil {
		s.logger.Warn("Legacy path: failed to get rental incomes — skipping (empty result assumed)",
			domain.Field{Key: "error", Value: err.Error()},
		)
		rentalIncomes = nil
	}

	// P9 IncludeEmpty=false: drop properties with zero recovered rent.
	if !request.IncludeEmpty {
		withActivity := make(map[domain.ID]bool)
		for _, inc := range rentalIncomes {
			if inc.RentReceived.Amount > 0 {
				withActivity[inc.PropertyID] = true
			}
		}
		filtered := rentalIncomes[:0]
		for _, inc := range rentalIncomes {
			if withActivity[inc.PropertyID] {
				filtered = append(filtered, inc)
			}
		}
		rentalIncomes = filtered
	}

	for _, income := range rentalIncomes {
		statement.AddRentalIncome(income)
	}
	s.logger.Debug("Legacy path: added rental incomes to statement",
		domain.Field{Key: "rental_income_count", Value: len(rentalIncomes)},
	)
}

// validateGenerateRequest validates a statement generation request
func (s *OwnerStatementService) validateGenerateRequest(request GenerateStatementRequest) error {
	if request.OwnerID.IsEmpty() {
		return domain.NewDomainError("missing_owner_id", "Owner ID is required")
	}

	if request.TenantID.IsEmpty() {
		return domain.NewDomainError("missing_tenant_id", "Tenant ID is required")
	}

	if request.GeneratedBy.IsEmpty() {
		return domain.NewDomainError("missing_generated_by", "Generated by user ID is required")
	}

	if request.StatementType == "" {
		return domain.NewDomainError("missing_statement_type", "Statement type is required")
	}

	if request.Period.StartDate.After(request.Period.EndDate) {
		return domain.NewDomainError("invalid_period", "Period start date must be before end date")
	}

	return nil
}

// publishStatementEvents publishes domain events for a statement
func (s *OwnerStatementService) publishStatementEvents(ctx context.Context, statement *ownerDomain.OwnerStatement) error {
	// Flush + clear the statement's pending events atomically (tx boundary lives
	// in the infra writer, keeping this service driver-free).
	return s.stmtTxWriter.FlushEvents(ctx, statement)
}

// generateStatementPDF renders the statement's PDF and logs a failure. Used
// when no render queue is wired (or queuing failed); errors are not returned.
func (s *OwnerStatementService) generateStatementPDF(ctx context.Context, statement *ownerDomain.OwnerStatement) {
	if err := s.renderStatementPDF(ctx, statement); err != nil {
		s.logger.Error("Failed to generate statement PDF via Documents Module",
			domain.Field{Key: "statement_id", Value: statement.ID},
			domain.Field{Key: "error", Value: err.Error()},
		)
	}
}

// renderStatementPDF generates the statement's PDF via the Documents module and
// stores its download link on the statement.
func (s *OwnerStatementService) renderStatementPDF(ctx context.Context, statement *ownerDomain.OwnerStatement) error {
	if s.documentService == nil {
		return fmt.Errorf("owner statement render: documents module not wired")
	}
	s.logger.Info("Generating PDF for owner statement via Documents Module",
		domain.Field{Key: "statement_id", Value: statement.ID},
		domain.Field{Key: "statement_number", Value: statement.StatementNumber},
	)

	// Use EntityRef to let the assembler build full template data (properties, leases, tenants)
	entityRef := fmt.Sprintf("owner:%s", statement.OwnerID.String())
	periodOption := statement.Period.MonthKey()

	// Generate document via Documents Module using entity-driven assembly
	doc, err := s.documentService.GenerateDocument(ctx, documentsServices.GenerateDocumentRequest{
		TenantID:     statement.TenantID,
		DocumentType: documentsDomain.TypeStatement,
		Title:        fmt.Sprintf("Owner Statement - %s", statement.StatementNumber),
		Description:  fmt.Sprintf("Financial statement for %s", statement.OwnerName),
		Language:     s.statementDocumentLanguage(ctx, statement.TenantID),
		Data: map[string]interface{}{
			"period": periodOption,
		},
		EntityRef:     &entityRef,
		RelatedEntity: fmt.Sprintf("owner_statement:%s", statement.ID.String()),
		GeneratedBy:   statement.CreatedBy,
	})
	if err != nil {
		return fmt.Errorf("owner statement render: %w", err)
	}

	// Store the download API URL so the frontend can download the PDF directly
	downloadURL := fmt.Sprintf("/api/v1/documents/%s/download", doc.Document.ID.String())
	s.updateStatementWithPDFInfo(ctx, statement.TenantID, statement.ID, downloadURL)

	s.logger.Info("Statement PDF generated successfully",
		domain.Field{Key: "statement_id", Value: statement.ID},
		domain.Field{Key: "document_id", Value: doc.Document.ID},
		domain.Field{Key: "download_url", Value: downloadURL},
	)
	return nil
}

// buildStatementTemplateData builds template data for statement PDF generation.
// The output format matches the OwnerStatementAssembler's AssembleData() so that
// the same PDF template renders correctly from both code paths.
func (s *OwnerStatementService) buildStatementTemplateData(statement *ownerDomain.OwnerStatement, owner *ownerDomain.Owner) map[string]interface{} {
	// Format period as full date range (matching assembler output)
	periodLabel := fmt.Sprintf("%s au %s",
		statement.Period.StartDate.Format("02/01/2006"),
		statement.Period.EndDate.Format("02/01/2006"),
	)

	statementDate := statement.Period.EndDate.Format("02/01/2006")

	// Owner code
	ownerCode := "N/A"
	if owner.OwnerCode != nil && *owner.OwnerCode != "" {
		ownerCode = *owner.OwnerCode
	}

	// Property count from rental incomes (unique properties)
	propertyCount := countUniqueProperties(statement.RentalIncomes)

	// Currency
	currency := statement.AmountDue.Currency
	if currency == "" {
		currency = "XOF"
	}

	return map[string]interface{}{
		// Top-level fields expected by the PDF template
		"period":        periodLabel,
		"startDate":     statement.Period.StartDate.Format("02/01/2006"),
		"endDate":       statement.Period.EndDate.Format("02/01/2006"),
		"statementDate": statementDate,
		"currency":      currency,

		// Statement metadata
		"statementNumber": statement.StatementNumber,
		"statementType":   string(statement.StatementType),
		"status":          string(statement.Status),
		"issuedDate":      statement.IssuedDate.Format("02/01/2006"),
		"dueDate":         statement.DueDate.Format("02/01/2006"),

		// Owner information (matching assembler structure)
		"owner": map[string]interface{}{
			"name":          statement.OwnerName,
			"code":          ownerCode,
			"phone":         domain.MaskPhone(owner.Phone),
			"email":         domain.MaskEmail(statement.OwnerEmail),
			"propertyCount": propertyCount,
		},

		// Financial summary
		"totalRentsCollected": statement.GrossRentalIncome.Amount,
		"totalExpenses":       statement.TotalExpenses.Amount,
		"totalCommission":     statement.AgencyCommission.Amount,
		"balanceToRemit":      statement.NetAmount.Amount,
		"previousBalance":     int64(0),
		"totalDeposits":       int64(0),

		// Line items
		"rentalIncomes": s.formatRentalIncomesForTemplate(statement.RentalIncomes),
		"expenses":      s.formatExpensesForTemplate(statement.Expenses),
		"adjustments":   s.formatAdjustmentsForTemplate(statement.Adjustments),

		// Build recap from rental incomes (group by property)
		"recap": s.buildRecapFromRentalIncomes(statement.RentalIncomes),

		// Tax management
		"taxManagement": string(statement.TaxManagement),

		// Notes
		"notes": statement.Notes,
	}
}

// countUniqueProperties counts unique property IDs in rental incomes.
func countUniqueProperties(incomes []ownerDomain.OwnerRentalIncome) int {
	seen := make(map[string]bool)
	for _, income := range incomes {
		seen[income.PropertyID.String()] = true
	}
	return len(seen)
}

// buildRecapFromRentalIncomes groups rental incomes by property for the recap table.
func (s *OwnerStatementService) buildRecapFromRentalIncomes(incomes []ownerDomain.OwnerRentalIncome) []map[string]interface{} {
	type siteRecap struct {
		name           string
		monthlyRents   int64
		rentsRecovered int64
		totalUnpaid    int64
	}

	siteMap := make(map[string]*siteRecap)
	order := make([]string, 0)

	for _, income := range incomes {
		key := income.PropertyID.String()
		site, exists := siteMap[key]
		if !exists {
			site = &siteRecap{name: income.PropertyAddress}
			siteMap[key] = site
			order = append(order, key)
		}
		site.monthlyRents += income.MonthlyRent.Amount
		site.rentsRecovered += income.RentReceived.Amount
		site.totalUnpaid += income.OutstandingAmount.Amount
	}

	recap := make([]map[string]interface{}, 0, len(order))
	for _, key := range order {
		site := siteMap[key]
		recap = append(recap, map[string]interface{}{
			"site":           site.name,
			"monthlyRents":   site.monthlyRents,
			"rentsRecovered": site.rentsRecovered,
			"deposit":        int64(0),
			"totalCollected": site.rentsRecovered,
			"totalUnpaid":    site.totalUnpaid,
		})
	}
	return recap
}

// formatRentalIncomesForTemplate formats rental incomes for template rendering
func (s *OwnerStatementService) formatRentalIncomesForTemplate(incomes []ownerDomain.OwnerRentalIncome) []map[string]interface{} {
	result := make([]map[string]interface{}, len(incomes))
	for i, income := range incomes {
		result[i] = map[string]interface{}{
			"propertyAddress":   income.PropertyAddress,
			"propertyReference": income.PropertyReference,
			"monthlyRent":       income.MonthlyRent.Amount,
			"rentReceived":      income.RentReceived.Amount,
			"currency":          income.RentReceived.Currency,
			"paidDate":          formatDatePtr(income.PaidDate),
			"renterName":        income.RenterName,
			"commissionRate":    income.CommissionRate,
			"commissionAmount":  income.CommissionAmount.Amount,
			"outstandingAmount": income.OutstandingAmount.Amount,
		}
	}
	return result
}

// formatExpensesForTemplate formats expenses for template rendering
func (s *OwnerStatementService) formatExpensesForTemplate(expenses []ownerDomain.OwnerExpense) []map[string]interface{} {
	result := make([]map[string]interface{}, len(expenses))
	for i, expense := range expenses {
		result[i] = map[string]interface{}{
			"propertyAddress":  expense.PropertyAddress,
			"category":         expense.Category,
			"description":      expense.Description,
			"amount":           expense.Amount.Amount,
			"currency":         expense.Amount.Currency,
			"invoiceReference": expense.InvoiceReference,
			"invoiceDate":      formatDatePtr(expense.InvoiceDate),
			"vendorName":       expense.VendorName,
		}
	}
	return result
}

// formatAdjustmentsForTemplate formats adjustments for template rendering
func (s *OwnerStatementService) formatAdjustmentsForTemplate(adjustments []ownerDomain.OwnerAdjustment) []map[string]interface{} {
	result := make([]map[string]interface{}, len(adjustments))
	for i, adj := range adjustments {
		result[i] = map[string]interface{}{
			"type":        string(adj.AdjustmentType),
			"description": adj.Description,
			"amount":      adj.Amount.Amount,
			"currency":    adj.Amount.Currency,
			"isCredit":    adj.IsCredit,
		}
	}
	return result
}

// formatDatePtr formats a pointer to time.Time, returns empty string if nil
func formatDatePtr(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.Format("2006-01-02")
}

// extractDocumentIDFromPath parses a document ID from a path of the form
// /api/v1/documents/{uuid}/download.
func extractDocumentIDFromPath(path string) (domain.ID, error) {
	// Expected format: /api/v1/documents/<uuid>/download
	const prefix = "/api/v1/documents/"
	const suffix = "/download"

	if len(path) <= len(prefix)+len(suffix) {
		return domain.ID{}, fmt.Errorf("path too short")
	}

	trimmed := path
	if idx := len(prefix); len(trimmed) > idx && trimmed[:idx] == prefix {
		trimmed = trimmed[idx:]
	} else {
		return domain.ID{}, fmt.Errorf("unexpected path format: %s", path)
	}

	if idx := len(trimmed) - len(suffix); idx > 0 && trimmed[idx:] == suffix {
		trimmed = trimmed[:idx]
	} else {
		return domain.ID{}, fmt.Errorf("unexpected path format: %s", path)
	}

	return domain.ParseID(trimmed)
}

// updateStatementWithPDFInfo updates the statement with PDF file path
func (s *OwnerStatementService) updateStatementWithPDFInfo(ctx context.Context, tenantID, statementID domain.ID, pdfPath string) {
	// Runs from the async PDF goroutine; the writer establishes its own
	// tenant-scoped RLS transaction for this write.
	if err := s.stmtTxWriter.UpdateDocumentPathBackground(ctx, tenantID, statementID, pdfPath); err != nil {
		s.logger.Error("Failed to update statement with PDF path",
			domain.Field{Key: "statement_id", Value: statementID},
			domain.Field{Key: "pdf_path", Value: pdfPath},
			domain.Field{Key: "error", Value: err.Error()},
		)
		return
	}

	s.logger.Info("Statement PDF path saved",
		domain.Field{Key: "statement_id", Value: statementID},
		domain.Field{Key: "pdf_path", Value: pdfPath},
	)
}
