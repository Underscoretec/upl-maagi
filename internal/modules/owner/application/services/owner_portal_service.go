package services

import (
	"context"
	"fmt"
	"io"
	"time"

	"maagi/internal/modules/owner/application/services/aggregator"
	ownerDomain "maagi/internal/modules/owner/domain"
	ownerRepos "maagi/internal/modules/owner/infrastructure/repositories"
	"maagi/internal/shared/application/persistence"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/outbox"
)

// OwnerPortalService handles owner portal operations including payment tracking,
// document management, messaging, and activity timeline
type OwnerPortalService struct {
	portalRepo  ownerDomain.OwnerPortalRepository
	eventBus    domain.EventBus
	logger      domain.Logger
	tx          persistence.TxManager
	adminReader *ownerRepos.OwnerPortalReader
	outboxStore outbox.Writer
	// Phase C: canonical aggregator for the owner-statement recovery side.
	// When non-nil, GetAnnualStatement loops the aggregator 12x for the recovery
	// columns (Properties[], Collections, etc.) and keeps the disbursement-side
	// fields (CumulativeRemitted / OutstandingBalance) sourced from the legacy
	// portal-repo path per decisions.md Q4.
	stmtAggregator aggregator.OwnerStatementAggregator
	// F2: per-tenant attribution mode. Optional — nil means clearance (zero-value AggregateOptions).
	attributionModeProvider AttributionModeProvider
}

// NewOwnerPortalService creates a new owner portal service.
//
// The canonical owner-statement aggregator (Phase C) is wired separately via
// SetAggregator from the bootstrap cross-module init, mirroring the late-binding
// pattern used by OwnerStatementService.SetAggregator. This avoids ordering
// issues where the property/rental repos aren't yet registered when this
// constructor runs.
func NewOwnerPortalService(
	portalRepo ownerDomain.OwnerPortalRepository,
	eventBus domain.EventBus,
	logger domain.Logger,
	tx persistence.TxManager,
	adminReader *ownerRepos.OwnerPortalReader,
	outboxStore outbox.Writer,
) *OwnerPortalService {
	return &OwnerPortalService{
		portalRepo:  portalRepo,
		eventBus:    eventBus,
		logger:      logger,
		tx:          tx,
		adminReader: adminReader,
		outboxStore: outboxStore,
	}
}

// SetAggregator wires the canonical owner-statement aggregator (Phase C).
// Once wired, GetAnnualStatement loops the aggregator 12x for the recovery
// columns and keeps disbursement-side fields on the legacy path (Q4).
// Until called, GetAnnualStatement falls back to the legacy portalRepo path.
func (s *OwnerPortalService) SetAggregator(agg aggregator.OwnerStatementAggregator) {
	s.stmtAggregator = agg
}

// SetAttributionModeProvider wires the per-tenant attribution-mode lookup (F2).
// If never called, GetAnnualStatement uses clearance mode for every aggregator call.
func (s *OwnerPortalService) SetAttributionModeProvider(p AttributionModeProvider) {
	s.attributionModeProvider = p
}

// ========== Payment Status Operations ==========

// GetPaymentStatusesRequest represents a request to get payment statuses
type GetPaymentStatusesRequest struct {
	OwnerID  domain.ID                        `json:"owner_id"`
	TenantID domain.ID                        `json:"tenant_id"`
	Filters  ownerDomain.PaymentStatusFilters `json:"filters"`
}

// ========== Legal Document Operations ==========

// UploadDocumentRequest represents a request to upload a legal document
type UploadDocumentRequest struct {
	OwnerID      domain.ID                     `json:"owner_id"`
	PropertyID   *domain.ID                    `json:"property_id,omitempty"`
	DocumentType ownerDomain.LegalDocumentType `json:"document_type"`
	Title        string                        `json:"title"`
	Description  string                        `json:"description,omitempty"`
	FileURL      string                        `json:"file_url"`
	FileSize     int64                         `json:"file_size"`
	MimeType     string                        `json:"mime_type"`
	FileContent  io.Reader                     `json:"-"` // For hash calculation
	TenantID     domain.ID                     `json:"tenant_id"`
	UploadedBy   domain.ID                     `json:"uploaded_by"`
}

// GetDocumentsRequest represents a request to get documents
type GetDocumentsRequest struct {
	OwnerID  domain.ID                        `json:"owner_id"`
	TenantID domain.ID                        `json:"tenant_id"`
	Filters  ownerDomain.LegalDocumentFilters `json:"filters"`
}

// ========== Message Operations ==========

// SendMessageRequest represents a request to send a message
type SendMessageRequest struct {
	OwnerID        domain.ID                          `json:"owner_id"`
	SenderID       domain.ID                          `json:"sender_id"`
	RecipientID    domain.ID                          `json:"recipient_id"`
	SenderType     ownerDomain.MessageParticipantType `json:"sender_type"`
	RecipientType  ownerDomain.MessageParticipantType `json:"recipient_type"`
	Topic          string                             `json:"topic"`
	MessageText    string                             `json:"message_text"`
	DeliveryMethod ownerDomain.DeliveryMethod         `json:"delivery_method"`
	ParentID       *domain.ID                         `json:"parent_id,omitempty"`
	PropertyID     *domain.ID                         `json:"property_id,omitempty"`
	TenantID       domain.ID                          `json:"tenant_id"`
}

// GetMessagesRequest represents a request to get messages
type GetMessagesRequest struct {
	OwnerID  domain.ID                  `json:"owner_id"`
	TenantID domain.ID                  `json:"tenant_id"`
	Filters  ownerDomain.MessageFilters `json:"filters"`
}

// ========== Activity Operations ==========

// CreateActivityRequest represents a request to create an activity
type CreateActivityRequest struct {
	OwnerID       domain.ID                    `json:"owner_id"`
	ActivityType  ownerDomain.ActivityType     `json:"activity_type"`
	Title         string                       `json:"title"`
	Description   string                       `json:"description"`
	Severity      ownerDomain.ActivitySeverity `json:"severity"`
	PropertyID    *domain.ID                   `json:"property_id,omitempty"`
	RelatedEntity *ActivityRelatedEntity       `json:"related_entity,omitempty"`
	TenantID      domain.ID                    `json:"tenant_id"`
	CreatedBy     domain.ID                    `json:"created_by"`
}

// ActivityRelatedEntity represents a related entity reference
type ActivityRelatedEntity struct {
	EntityType string    `json:"entity_type"`
	EntityID   domain.ID `json:"entity_id"`
}

// GetActivitiesRequest represents a request to get activities
type GetActivitiesRequest struct {
	OwnerID  domain.ID                   `json:"owner_id"`
	TenantID domain.ID                   `json:"tenant_id"`
	Filters  ownerDomain.ActivityFilters `json:"filters"`
}

// ========== Home Dashboard Operations ==========

// ========== Property Operations ==========

// GetOwnerPropertiesRequest represents a request to get owner properties
type GetOwnerPropertiesRequest struct {
	OwnerID  domain.ID                   `json:"owner_id"`
	TenantID domain.ID                   `json:"tenant_id"`
	Filters  ownerDomain.PropertyFilters `json:"filters"`
}

// ========== Financial Operations ==========

// GetOwnerFinancialSummaryRequest represents a request to get financial summary
type GetOwnerFinancialSummaryRequest struct {
	OwnerID  domain.ID                           `json:"owner_id"`
	TenantID domain.ID                           `json:"tenant_id"`
	Filters  ownerDomain.FinancialSummaryFilters `json:"filters"`
}

// GetOwnerStatementsRequest represents a request to get owner statements
type GetOwnerStatementsRequest struct {
	OwnerID  domain.ID                          `json:"owner_id"`
	TenantID domain.ID                          `json:"tenant_id"`
	Filters  ownerDomain.PortalStatementFilters `json:"filters"`
}

// ========== Agreement Operations ==========

// GetOwnerAgreementsRequest represents a request to get owner agreements
type GetOwnerAgreementsRequest struct {
	OwnerID  domain.ID                          `json:"owner_id"`
	TenantID domain.ID                          `json:"tenant_id"`
	Filters  ownerDomain.PortalAgreementFilters `json:"filters"`
}

// ========== Validation Methods ==========

func (s *OwnerPortalService) validateOwnerAccess(ownerID, tenantID domain.ID) error {
	if ownerID.IsEmpty() {
		return domain.NewDomainError("missing_owner_id", "Owner ID is required")
	}
	if tenantID.IsEmpty() {
		return domain.NewDomainError("missing_tenant_id", "Tenant ID is required")
	}
	return nil
}

func (s *OwnerPortalService) validateDocumentUpload(request UploadDocumentRequest) error {
	if err := s.validateOwnerAccess(request.OwnerID, request.TenantID); err != nil {
		return err
	}
	if request.UploadedBy.IsEmpty() {
		return domain.NewDomainError("missing_uploaded_by", "Uploaded by user ID is required")
	}
	if request.Title == "" {
		return domain.NewDomainError("missing_title", "Document title is required")
	}
	if request.FileURL == "" {
		return domain.NewDomainError("missing_file_url", "File URL is required")
	}
	if request.FileSize <= 0 {
		return domain.NewDomainError("invalid_file_size", "File size must be positive")
	}
	if !request.DocumentType.IsValid() {
		return domain.NewDomainError("invalid_document_type", "Invalid document type")
	}
	return nil
}

func (s *OwnerPortalService) validateMessageRequest(request SendMessageRequest) error {
	if err := s.validateOwnerAccess(request.OwnerID, request.TenantID); err != nil {
		return err
	}
	if request.SenderID.IsEmpty() {
		return domain.NewDomainError("missing_sender_id", "Sender ID is required")
	}
	if request.RecipientID.IsEmpty() {
		return domain.NewDomainError("missing_recipient_id", "Recipient ID is required")
	}
	if request.MessageText == "" {
		return domain.NewDomainError("missing_message_text", "Message text is required")
	}
	if !request.SenderType.IsValid() {
		return domain.NewDomainError("invalid_sender_type", "Invalid sender type")
	}
	if !request.RecipientType.IsValid() {
		return domain.NewDomainError("invalid_recipient_type", "Invalid recipient type")
	}
	return nil
}

func (s *OwnerPortalService) validateActivityRequest(request CreateActivityRequest) error {
	if err := s.validateOwnerAccess(request.OwnerID, request.TenantID); err != nil {
		return err
	}
	if request.CreatedBy.IsEmpty() {
		return domain.NewDomainError("missing_created_by", "Created by user ID is required")
	}
	if request.Description == "" {
		return domain.NewDomainError("missing_description", "Activity description is required")
	}
	if !request.ActivityType.IsValid() {
		return domain.NewDomainError("invalid_activity_type", "Invalid activity type")
	}
	if !request.Severity.IsValid() {
		return domain.NewDomainError("invalid_severity", "Invalid severity level")
	}
	return nil
}

// ========== Engagement Operations ==========

// ========== Analytics Operations ==========

// ========== Maintenance Operations ==========

// ========== F4 Phase 2 — Live Statement Preview ==========

// StatementPreviewMoneyDTO is the wire representation of a monetary value in the preview response.
type StatementPreviewMoneyDTO struct {
	Amount   int64  `json:"amount"`
	Currency string `json:"currency"`
}

// StatementPreviewTenantDTO is one renter row within a property block.
type StatementPreviewTenantDTO struct {
	TenantID        string                   `json:"tenant_id"`
	Name            string                   `json:"name"`
	Salutation      string                   `json:"salutation,omitempty"` // the renter's title code; none for a company
	MonthlyRent     StatementPreviewMoneyDTO `json:"monthly_rent"`
	AmountRecovered StatementPreviewMoneyDTO `json:"amount_recovered"`
	Arrears         StatementPreviewMoneyDTO `json:"arrears"`
}

// StatementPreviewPropertyDTO groups tenants under a property.
type StatementPreviewPropertyDTO struct {
	PropertyID string                      `json:"property_id"`
	Name       string                      `json:"name"`
	Tenants    []StatementPreviewTenantDTO `json:"tenants"`
	// Totals for the property: rent collected, commission, expenses for it, net.
	RentCollected StatementPreviewMoneyDTO `json:"rent_collected"`
	Commission    StatementPreviewMoneyDTO `json:"commission"`
	Expenses      StatementPreviewMoneyDTO `json:"expenses"`
	Net           StatementPreviewMoneyDTO `json:"net"`
}

// StatementPreviewExpenseDTO is one expense line in the preview.
type StatementPreviewExpenseDTO struct {
	ID           string                   `json:"id"`
	PropertyID   string                   `json:"property_id,omitempty"` // empty: an owner-level expense
	VendorName   string                   `json:"vendor_name"`
	Description  string                   `json:"description"`
	Category     string                   `json:"category"`
	IncurredDate string                   `json:"incurred_date"`
	Amount       StatementPreviewMoneyDTO `json:"amount"`
}

// StatementPreviewScheduledRecoveryDTO is one pending-clearance line.
type StatementPreviewScheduledRecoveryDTO struct {
	Label  string                   `json:"label"`
	Amount StatementPreviewMoneyDTO `json:"amount"`
}

// StatementPreviewTotalsDTO groups the four headline numbers.
type StatementPreviewTotalsDTO struct {
	GrossRentalIncome StatementPreviewMoneyDTO `json:"gross_rental_income"`
	AgencyCommission  StatementPreviewMoneyDTO `json:"agency_commission"`
	TotalExpenses     StatementPreviewMoneyDTO `json:"total_expenses"`
	NetAmount         StatementPreviewMoneyDTO `json:"net_amount"`
}

// StatementPreviewPeriodDTO describes the billing window.
type StatementPreviewPeriodDTO struct {
	Start string `json:"start"`
	End   string `json:"end"`
	Label string `json:"label"`
}

// StatementPreview is the full read-only preview response.
type StatementPreview struct {
	Period            StatementPreviewPeriodDTO              `json:"period"`
	Currency          string                                 `json:"currency"`
	IsPreview         bool                                   `json:"is_preview"`
	Totals            StatementPreviewTotalsDTO              `json:"totals"`
	Properties        []StatementPreviewPropertyDTO          `json:"properties"`
	Expenses          []StatementPreviewExpenseDTO           `json:"expenses"`
	ScheduledRecovery []StatementPreviewScheduledRecoveryDTO `json:"scheduled_recovery"`
	// PropertyTax is the Property tax section (the tax reserve over the period and the tax payments in it); absent
	// when the owner has no reserve activity and paid no tax in the period. It never changes the totals.
	PropertyTax *StatementPreviewPropertyTaxDTO `json:"property_tax,omitempty"`
}

// StatementPreviewPropertyTaxDTO is the preview's Property tax section.
type StatementPreviewPropertyTaxDTO struct {
	Reserve  StatementPreviewTaxReserveDTO   `json:"reserve"`
	Payments []StatementPreviewTaxPaymentDTO `json:"payments"`
}

// StatementPreviewTaxReserveDTO is the owner's tax reserve over the period: opening + set_aside - paid - released = closing.
type StatementPreviewTaxReserveDTO struct {
	Opening  StatementPreviewMoneyDTO `json:"opening"`
	SetAside StatementPreviewMoneyDTO `json:"set_aside"`
	Paid     StatementPreviewMoneyDTO `json:"paid"`
	Released StatementPreviewMoneyDTO `json:"released"`
	Closing  StatementPreviewMoneyDTO `json:"closing"`
}

// StatementPreviewTaxPaymentDTO is one tax payment of the period; paid_by is agency (from the reserve) or owner.
type StatementPreviewTaxPaymentDTO struct {
	Date             string                   `json:"date"`
	PaidBy           string                   `json:"paid_by"`
	FiscalYear       int                      `json:"fiscal_year"`
	InstalmentNumber int                      `json:"instalment_number"`
	InstalmentCount  int                      `json:"instalment_count"`
	Property         string                   `json:"property"`
	Amount           StatementPreviewMoneyDTO `json:"amount"`
	ReceiptStatus    string                   `json:"receipt_status"`
	ReceiptNumber    string                   `json:"receipt_number,omitempty"`
}

// buildEmptyPreview returns a well-shaped preview with all zeros when there is nothing to aggregate.
func buildEmptyPreview(period aggregator.Period, currency string) *StatementPreview {
	zero := StatementPreviewMoneyDTO{Amount: 0, Currency: currency}
	return &StatementPreview{
		Period: StatementPreviewPeriodDTO{
			Start: period.Start.Format(time.RFC3339),
			End:   period.End.Format(time.RFC3339),
			Label: period.Label,
		},
		Currency:  currency,
		IsPreview: true,
		Totals: StatementPreviewTotalsDTO{
			GrossRentalIncome: zero,
			AgencyCommission:  zero,
			TotalExpenses:     zero,
			NetAmount:         zero,
		},
		Properties:        []StatementPreviewPropertyDTO{},
		Expenses:          []StatementPreviewExpenseDTO{},
		ScheduledRecovery: []StatementPreviewScheduledRecoveryDTO{},
	}
}

// projectSnapshotToPreview maps OwnerStatementSnapshot onto the wire DTO.
func projectSnapshotToPreview(snap *aggregator.OwnerStatementSnapshot, period aggregator.Period, currency string) *StatementPreview {
	money := func(amount int64) StatementPreviewMoneyDTO {
		return StatementPreviewMoneyDTO{Amount: amount, Currency: currency}
	}

	net := snap.Totals.TotalRecovered - snap.Totals.TotalCommission - snap.Totals.TotalExpenses

	expensesByProperty := map[string]int64{}
	for _, e := range snap.Expenses {
		if e.PropertyID != nil {
			expensesByProperty[e.PropertyID.String()] += e.Amount
		}
	}

	props := make([]StatementPreviewPropertyDTO, 0, len(snap.Properties))
	for _, p := range snap.Properties {
		tenants := make([]StatementPreviewTenantDTO, 0, len(p.Tenants))
		for _, t := range p.Tenants {
			tenants = append(tenants, StatementPreviewTenantDTO{
				TenantID:        "",
				Name:            t.Name,
				Salutation:      t.Salutation,
				MonthlyRent:     money(t.MonthlyRent),
				AmountRecovered: money(t.AmountRecovered),
				Arrears:         money(t.Arrears),
			})
		}
		propExpenses := expensesByProperty[p.PropertyID.String()]
		props = append(props, StatementPreviewPropertyDTO{
			PropertyID:    p.PropertyID.String(),
			Name:          p.Name,
			Tenants:       tenants,
			RentCollected: money(p.TotalRecovered),
			Commission:    money(p.TotalCommission),
			Expenses:      money(propExpenses),
			Net:           money(p.TotalRecovered - p.TotalCommission - propExpenses),
		})
	}

	expenses := make([]StatementPreviewExpenseDTO, 0, len(snap.Expenses))
	for _, e := range snap.Expenses {
		propertyID := ""
		if e.PropertyID != nil {
			propertyID = e.PropertyID.String()
		}
		expenses = append(expenses, StatementPreviewExpenseDTO{
			ID:           e.ID.String(),
			PropertyID:   propertyID,
			VendorName:   e.VendorName,
			Description:  e.Description,
			Category:     e.Category,
			IncurredDate: e.Date,
			Amount:       money(e.Amount),
		})
	}

	scheduled := make([]StatementPreviewScheduledRecoveryDTO, 0, len(snap.ScheduledRecovery))
	for _, sr := range snap.ScheduledRecovery {
		label := sr.TenantName
		if sr.PaymentMethod != "" {
			label = sr.TenantName + " — " + sr.PaymentMethod
		}
		scheduled = append(scheduled, StatementPreviewScheduledRecoveryDTO{
			Label:  label,
			Amount: StatementPreviewMoneyDTO{Amount: sr.Amount, Currency: sr.Currency},
		})
	}

	return &StatementPreview{
		Period: StatementPreviewPeriodDTO{
			Start: period.Start.Format(time.RFC3339),
			End:   period.End.Format(time.RFC3339),
			Label: period.Label,
		},
		Currency:    currency,
		IsPreview:   true,
		PropertyTax: previewPropertyTax(snap.PropertyTax, money),
		Totals: StatementPreviewTotalsDTO{
			GrossRentalIncome: money(snap.Totals.TotalRecovered),
			AgencyCommission:  money(snap.Totals.TotalCommission),
			TotalExpenses:     money(snap.Totals.TotalExpenses),
			NetAmount:         money(net),
		},
		Properties:        props,
		Expenses:          expenses,
		ScheduledRecovery: scheduled,
	}
}

// previewPropertyTax maps the snapshot's Property tax section onto the preview; nil when there is none.
func previewPropertyTax(section *aggregator.PropertyTaxSection, money func(int64) StatementPreviewMoneyDTO) *StatementPreviewPropertyTaxDTO {
	if section.Empty() {
		return nil
	}
	r := section.Reserve
	out := &StatementPreviewPropertyTaxDTO{
		Reserve: StatementPreviewTaxReserveDTO{
			Opening: money(r.Opening), SetAside: money(r.SetAside), Paid: money(r.Paid), Released: money(r.Released), Closing: money(r.Closing),
		},
		Payments: make([]StatementPreviewTaxPaymentDTO, 0, len(section.Payments)),
	}
	for _, p := range section.Payments {
		out.Payments = append(out.Payments, StatementPreviewTaxPaymentDTO{
			Date: p.Date, PaidBy: p.PaidBy, FiscalYear: p.FiscalYear, InstalmentNumber: p.InstalmentNumber, InstalmentCount: p.InstalmentCount,
			Property: p.PropertyLabel, Amount: money(p.Amount), ReceiptStatus: p.ReceiptStatus, ReceiptNumber: p.ReceiptNumber,
		})
	}
	return out
}

// ========== Annual Statement Operations ==========

// populateRecoveryFromAggregator overwrites the recovery-side and expense-side
// fields of the annual statement using 12 calls to the canonical owner-statement
// aggregator (one per calendar month).
//
// JSON shape invariant: every field name, type and zero-value semantic of
// AnnualOwnerStatement must remain identical to the legacy path. The frontend
// (`StatementsView.vue`) consumes this struct verbatim — any divergence breaks
// the UI.
//
// Fields populated here (F3 additions in parentheses):
//   - Properties[], Collections, BalanceToRemit — recovery side
//   - Expenses[], ExpenseTotals — (F3) aggregated from financial.expenses
//
// Disbursement-side fields preserved from the legacy fetch:
//   - CumulativeRemitted, OutstandingBalance (Q4)
//   - KPIs (recomputed below from the refreshed Collections)
//   - Owner header, Year, GeneratedAt, Currency (already populated by legacy)
//
// Note on ArrearsRecovered: the aggregator folds arrears into the per-payment
// amountRecovered tally; the legacy ArrearsRecovered list is retained (Q4).
func (s *OwnerPortalService) populateRecoveryFromAggregator(
	ctx context.Context,
	statement *ownerDomain.AnnualOwnerStatement,
	tenantID, ownerID domain.ID,
	year int,
) error {
	// Per-property accumulators keyed by PropertyID.
	type tenantBucket struct {
		months  [12]float64 // monthly recovered (XOF major units)
		rent    float64     // first non-zero monthly rent encountered
		deposit float64     // deposit (best-effort — aggregator doesn't surface this; keep legacy value if any)
		arrears float64     // prior-year arrears (best-effort — aggregator surfaces Arrears, but it's period-bounded)
		salutation string   // renter's title code; empty for a company
	}
	type propertyBucket struct {
		propertyID   domain.ID
		propertyName string
		tenantOrder  []string // preserve insertion order
		tenants      map[string]*tenantBucket
	}

	propertyOrder := []domain.ID{}
	propertyBuckets := map[domain.ID]*propertyBucket{}

	var grandCollections ownerDomain.MonthlyTotals

	// F3: expense accumulators keyed by category for ExpenseTotals and Expenses[].
	// Expense deduplication: an expense ID may appear in multiple monthly calls
	// when incurred_date is the same date and the period windows overlap at
	// month boundaries. Use a seen-set on the expense ID to deduplicate.
	expenseSeenIDs := map[string]struct{}{}
	expenseCategoryMonths := map[string][12]float64{}
	expenseCategoryDetails := map[string][]ownerDomain.ExpenseDetail{}
	expenseCategoryOrder := []string{}
	var grandExpenseTotals ownerDomain.MonthlyTotals

	// Read the attribution mode once — avoids N×12 DB round trips for the same setting.
	annualOpts := aggregator.AggregateOptions{SkipPropertyTax: true}
	if s.attributionModeProvider != nil {
		mode, modeErr := s.attributionModeProvider.GetOwnerStatementAttributionMode(ctx, tenantID)
		if modeErr != nil {
			s.logger.Error("failed to read attribution mode; falling back to clearance",
				domain.Field{Key: "tenant_id", Value: tenantID.String()},
				domain.Field{Key: "error", Value: modeErr.Error()},
			)
		} else {
			annualOpts.AttributionMode = aggregator.AttributionMode(mode)
		}
	}

	// Obtain the 12 monthly snapshots in a SINGLE pass when the aggregator
	// supports it (production path) — this eliminates the 12× owner/property/
	// lease/renter fan-out that made this endpoint slow. Test mocks that only
	// implement Aggregate fall back to the per-month loop below.
	var yearSnaps []*aggregator.OwnerStatementSnapshot
	if annual, ok := s.stmtAggregator.(aggregator.AnnualOwnerStatementAggregator); ok {
		ys, aerr := annual.AggregateYear(ctx, tenantID, ownerID, year, annualOpts)
		if aerr != nil {
			return fmt.Errorf("aggregate year %d: %w", year, aerr)
		}
		yearSnaps = ys
	}

	// Expected annual rent (sum of per-tenant RentDue across the 12 months) —
	// the denominator for the recovery-rate / net-yield KPIs. Sourced from the
	// aggregator, which supplies expected rent for invoice- and schedule-mode
	// leases alike, so the ratios are correct where the legacy rent_payments-
	// derived denominator was 0 for invoice-mode tenants.
	var grandExpectedRent float64

	// Loop the 12 calendar months.
	for m := time.Month(1); m <= time.Month(12); m++ {
		monthIdx := int(m) - 1

		var snap *aggregator.OwnerStatementSnapshot
		if yearSnaps != nil {
			snap = yearSnaps[monthIdx]
		} else {
			start := time.Date(year, m, 1, 0, 0, 0, 0, time.UTC)
			end := start.AddDate(0, 1, 0).Add(-time.Second)
			period := aggregator.Period{
				Start: start,
				End:   end,
				Label: aggregator.FormatFrenchMonthYear(start),
			}
			s2, aerr := s.stmtAggregator.Aggregate(ctx, tenantID, ownerID, period, annualOpts)
			if aerr != nil {
				return fmt.Errorf("aggregate month %02d/%d: %w", int(m), year, aerr)
			}
			snap = s2
		}

		for _, propSnap := range snap.Properties {
			pb, ok := propertyBuckets[propSnap.PropertyID]
			if !ok {
				pb = &propertyBucket{
					propertyID:   propSnap.PropertyID,
					propertyName: propSnap.Name,
					tenants:      map[string]*tenantBucket{},
				}
				propertyBuckets[propSnap.PropertyID] = pb
				propertyOrder = append(propertyOrder, propSnap.PropertyID)
			}

			for _, tenant := range propSnap.Tenants {
				tb, ok := pb.tenants[tenant.Name]
				if !ok {
					tb = &tenantBucket{salutation: tenant.Salutation}
					pb.tenants[tenant.Name] = tb
					pb.tenantOrder = append(pb.tenantOrder, tenant.Name)
				}

				recovered := float64(tenant.AmountRecovered)
				tb.months[monthIdx] += recovered
				grandCollections.Months[monthIdx] += recovered
				grandCollections.Total += recovered

				// Expected rent for the recovery-rate/net-yield denominator.
				grandExpectedRent += float64(tenant.RentDue)

				// First non-zero monthly rent wins (deterministic over the loop).
				if tb.rent == 0 && tenant.MonthlyRent > 0 {
					tb.rent = float64(tenant.MonthlyRent)
				}
				// Arrears: take the largest pre-period balance observed (January
				// produces the most pre-year carry-forward). This mirrors the
				// legacy "prior-year arrears" semantic.
				if monthIdx == 0 && float64(tenant.Arrears) > tb.arrears {
					tb.arrears = float64(tenant.Arrears)
				}
			}
		}

		// F3: accumulate expenses from financial.expenses into category buckets.
		// incurred_date determines month membership — the period filter in the
		// aggregator ensures each expense appears in exactly one monthly snapshot.
		for _, expLine := range snap.Expenses {
			idStr := expLine.ID.String()
			if _, seen := expenseSeenIDs[idStr]; seen {
				continue
			}
			expenseSeenIDs[idStr] = struct{}{}

			cat := expLine.Category
			if cat == "" {
				cat = "other"
			}
			months := expenseCategoryMonths[cat]
			months[monthIdx] += float64(expLine.Amount)
			expenseCategoryMonths[cat] = months
			grandExpenseTotals.Months[monthIdx] += float64(expLine.Amount)
			grandExpenseTotals.Total += float64(expLine.Amount)

			expenseCategoryDetails[cat] = append(expenseCategoryDetails[cat], ownerDomain.ExpenseDetail{
				Date:        expLine.Date,
				Description: expLine.Description,
				Amount:      float64(expLine.Amount),
			})
			alreadySeen := false
			for _, c := range expenseCategoryOrder {
				if c == cat {
					alreadySeen = true
					break
				}
			}
			if !alreadySeen {
				expenseCategoryOrder = append(expenseCategoryOrder, cat)
			}
		}
	}

	// Preserve legacy deposit values when re-projecting tenant rows. The
	// aggregator does not currently surface a SecurityDeposit field on
	// TenantSnapshot, so we map by (propertyID, tenantName) onto the legacy
	// statement's tenant rows before overwriting.
	legacyDeposits := map[string]float64{}
	for _, lp := range statement.Properties {
		for _, lt := range lp.Tenants {
			legacyDeposits[lp.PropertyID.String()+"|"+lt.TenantName] = lt.Deposit
		}
	}

	// Project buckets into PropertyStatement / TenantRow.
	allProperties := make([]ownerDomain.PropertyStatement, 0, len(propertyOrder))
	totalTenants := 0
	delinquentTenants := 0

	for _, pid := range propertyOrder {
		pb := propertyBuckets[pid]
		var propSubtotal ownerDomain.MonthlyTotals
		tenantRows := make([]ownerDomain.TenantRow, 0, len(pb.tenantOrder))

		for _, name := range pb.tenantOrder {
			tb := pb.tenants[name]
			depKey := pb.propertyID.String() + "|" + name
			deposit := legacyDeposits[depKey] // 0 when no legacy match

			var rowTotal float64
			var monthPtrs [12]*float64
			for i := 0; i < 12; i++ {
				v := tb.months[i]
				if v > 0 {
					cv := v
					monthPtrs[i] = &cv
				}
				rowTotal += v
				propSubtotal.Months[i] += v
			}
			propSubtotal.Total += rowTotal

			tenantRows = append(tenantRows, ownerDomain.TenantRow{
				TenantName:       name,
				TenantSalutation: tb.salutation,
				MonthlyRent: tb.rent,
				Deposit:     deposit,
				Arrears:     tb.arrears,
				Months:      monthPtrs,
				Total:       rowTotal,
				IsVacant:    tb.rent == 0,
			})
			totalTenants++
			if tb.arrears > 0 {
				delinquentTenants++
			}
		}

		allProperties = append(allProperties, ownerDomain.PropertyStatement{
			PropertyID:   pb.propertyID,
			PropertyName: pb.propertyName,
			Tenants:      tenantRows,
			Subtotal:     propSubtotal,
		})
	}

	// Overwrite recovery-side fields.
	statement.Properties = allProperties
	statement.Collections = grandCollections

	// F3: overwrite expense-side fields with aggregator-sourced data.
	expenseCategories := make([]ownerDomain.ExpenseCategory, 0, len(expenseCategoryOrder))
	for _, cat := range expenseCategoryOrder {
		months := expenseCategoryMonths[cat]
		var catTotal float64
		for i := 0; i < 12; i++ {
			catTotal += months[i]
		}
		expenseCategories = append(expenseCategories, ownerDomain.ExpenseCategory{
			Label:   cat,
			Months:  months,
			Total:   catTotal,
			Details: expenseCategoryDetails[cat],
		})
	}
	statement.Expenses = expenseCategories
	statement.ExpenseTotals = grandExpenseTotals

	// Recompute BalanceToRemit = Collections - ExpenseTotals using refreshed values.
	var balanceToRemit ownerDomain.MonthlyTotals
	for i := 0; i < 12; i++ {
		balanceToRemit.Months[i] = grandCollections.Months[i] - grandExpenseTotals.Months[i]
		balanceToRemit.Total += balanceToRemit.Months[i]
	}
	statement.BalanceToRemit = balanceToRemit

	// OutstandingBalance is a derivative of BalanceToRemit.Total - CumulativeRemitted.
	// CumulativeRemitted stays on the legacy path (Q4), so we only recompute the
	// outstanding side using the refreshed BalanceToRemit total.
	statement.OutstandingBalance = balanceToRemit.Total - statement.CumulativeRemitted

	// Refresh KPIs that depend on Collections. BestMonth, DelinquentTenants,
	// TotalTenants, OccupancyRate all derive from the recovery side.
	bestMonth := 1
	bestVal := grandCollections.Months[0]
	for i := 1; i < 12; i++ {
		if grandCollections.Months[i] > bestVal {
			bestVal = grandCollections.Months[i]
			bestMonth = i + 1
		}
	}
	statement.KPIs.BestMonth = bestMonth
	statement.KPIs.TotalTenants = totalTenants
	statement.KPIs.DelinquentTenants = delinquentTenants

	occupancyRate := float64(0)
	if totalTenants > 0 {
		occupiedCount := 0
		for _, ps := range allProperties {
			for _, tr := range ps.Tenants {
				if !tr.IsVacant {
					occupiedCount++
				}
			}
		}
		occupancyRate = float64(occupiedCount) / float64(totalTenants) * 100
	}
	statement.KPIs.OccupancyRate = occupancyRate

	// Recovery-rate / net-yield from the aggregator-sourced expected rent
	// (grandExpectedRent = Σ per-tenant RentDue across the 12 months). This
	// supersedes the legacy denominator, which was derived from rental.rent_payments
	// and therefore 0 for invoice-mode tenants (collections live in financial.*),
	// making both ratios read 0 % despite real collections. When there is no
	// expected rent at all (e.g. a schedule-mode owner with no materialized
	// schedule), leave the legacy values untouched rather than divide by zero.
	if grandExpectedRent > 0 {
		statement.KPIs.RecoveryRate = grandCollections.Total / grandExpectedRent * 100
		statement.KPIs.NetYield = (grandCollections.Total - grandExpenseTotals.Total) / grandExpectedRent * 100
	}

	return nil
}
