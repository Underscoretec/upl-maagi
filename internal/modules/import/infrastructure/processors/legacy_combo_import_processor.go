package processors

import (
	"context"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	engagementServices "maagi/internal/modules/engagement/application/services"
	engagementDomain "maagi/internal/modules/engagement/domain"
	financialServices "maagi/internal/modules/financial/application/services"
	financialDomain "maagi/internal/modules/financial/domain"
	importDomain "maagi/internal/modules/import/domain"
	ownerServices "maagi/internal/modules/owner/application/services"
	propertyServices "maagi/internal/modules/property/application/services"
	rentalServices "maagi/internal/modules/rental/application/services"
	rentalDomain "maagi/internal/modules/rental/domain"
	taxServices "maagi/internal/modules/tax/application/services"
	"maagi/internal/shared/domain"
)

// PropertyTaxAccountService interface for creating property tax accounts
type PropertyTaxAccountService interface {
	CreateAccount(ctx context.Context, req taxServices.CreatePropertyTaxAccountRequest, userID, tenantID domain.ID) (*taxServices.PropertyTaxAccountResponse, error)
	ListByOwner(ctx context.Context, ownerID, tenantID domain.ID) ([]*taxServices.PropertyTaxAccountResponse, error)
	SetAccountNumber(ctx context.Context, accountID, tenantID, userID domain.ID, req taxServices.SetAccountNumberRequest) (*taxServices.PropertyTaxAccountResponse, error)
}

// RenterAccountService interface for creating renter financial accounts
type RenterAccountService interface {
	CreateRenterAccount(ctx context.Context, req financialServices.CreateRenterAccountRequest, tenantID, userID domain.ID) (*financialServices.RenterAccountResponse, error)
	InitiateSettlement(ctx context.Context, accountID, tenantID domain.ID, settlementDueDate time.Time) (*financialServices.RenterAccountResponse, error)
	CompleteSettlement(ctx context.Context, accountID, tenantID domain.ID) (*financialServices.RenterAccountResponse, error)
}

// OwnerAccountService interface for creating owner financial accounts
type OwnerAccountService interface {
	OpenAccount(ctx context.Context, req financialServices.CreateOwnerAccountRequest, tenantID, userID domain.ID) (*financialServices.OwnerAccountResponse, error)
	GetAccountByOwner(ctx context.Context, ownerID, tenantID domain.ID) (*financialServices.OwnerAccountResponse, error)
	// ReopenAccount transitions a closed owner account back to active.
	// Used exclusively by the PostProcess reconciliation sweep (Bug E).
	ReopenAccount(ctx context.Context, accountID, tenantID domain.ID, reason string) error
	// UpdateAccountStatus performs a general status transition (must be allowed
	// by the domain's validOwnerAccountTransitions table).
	UpdateAccountStatus(ctx context.Context, accountID, tenantID, updatedBy domain.ID, newStatus financialDomain.OwnerAccountStatus, reason string) error
}

// EngagementServiceForImport interface for creating/finding engagements during import
type EngagementServiceForImport interface {
	CreateEngagement(ctx context.Context, tenantID, userID domain.ID, req engagementServices.CreateEngagementRequest) (*engagementServices.EngagementResponse, error)
	ActivateEngagement(ctx context.Context, tenantID, engagementID, userID domain.ID) (*engagementServices.EngagementResponse, error)
	CloseEngagement(ctx context.Context, tenantID, engagementID, userID domain.ID) (*engagementServices.EngagementResponse, error)
	GetByPropertyAndType(ctx context.Context, tenantID, propertyID domain.ID, engType string) (*engagementServices.EngagementResponse, error)
}

// leaseCreatorService is the minimal interface the processor needs from the rental lease service.
// Using an interface instead of a concrete type makes it possible to inject a test double in unit tests.
type leaseCreatorService interface {
	CreateLease(ctx context.Context, req rentalServices.CreateLeaseRequest, tenantID, createdBy domain.ID) (*rentalServices.LeaseResponse, error)
	// PreviewPaymentSchedule is the pure/read-only twin of generatePaymentSchedule.
	// Called in dry-run mode to describe what payment records WOULD be created,
	// without persisting anything.
	PreviewPaymentSchedule(lease *rentalDomain.Lease, fromDate *time.Time, suppressed bool) rentalServices.PaymentSchedulePreview
	// GetLeasesByUnit returns every lease on a unit, including terminated/expired
	// ones. The importer uses it for the (renter, unit, period) dup check, which
	// must see terminal-status leases that the operational CreateLease guard skips.
	GetLeasesByUnit(ctx context.Context, unitID, tenantID domain.ID) ([]*rentalDomain.Lease, error)
}

// RowType represents the type of row based on populated fields
type RowType string

const (
	RowTypeOwnerOnly    RowType = "owner_only"
	RowTypePropertyOnly RowType = "property_only"
	RowTypeRenterOnly   RowType = "renter_only"
	RowTypeFullLease    RowType = "full_lease"
	RowTypeHistorical   RowType = "historical_lease"
	RowTypeUnknown      RowType = "unknown"
)

// LegacyComboImportProcessor implements ImportProcessor for legacy system combo imports
// This processor handles importing owners, properties with units, renters, and leases
// from a single denormalized CSV file with free-form legacy identifiers
type LegacyComboImportProcessor struct {
	// Service dependencies
	ownerServiceProvider      OwnerServiceProvider
	ownerService              *ownerServices.OwnerServiceFacade
	ownerRepositoryProvider   OwnerRepositoryProvider
	propertyService           *propertyServices.PropertyService
	unitService               *propertyServices.UnitService
	renterService             *rentalServices.RenterProfileService
	leaseService              leaseCreatorService
	propertyTaxAccountService PropertyTaxAccountService               // For creating tax accounts
	renterAccountService      RenterAccountService                    // For creating renter financial accounts
	ownerAccountService       OwnerAccountService                     // For creating owner financial accounts
	engagementService         EngagementServiceForImport              // For creating engagements (nil-safe)
	engagementRepo            engagementDomain.EngagementRepository   // nil-safe; used to derive owner-account status at creation time
	agencyAccountService      *financialServices.AgencyAccountService // nil-safe; used in PreProcess to self-heal agency account kinds

	// Caches for cross-referencing (legacy IDs are free-form strings)
	ownerCache        map[string]domain.ID    // legacy_owner_id → MAAGI ID
	propertyCache     map[string]domain.ID    // legacy_property_id → MAAGI ID
	unitCache         map[string]domain.ID    // legacy_property_id:unit_number → MAAGI ID
	renterCache       map[string]domain.ID    // renter_phone → MAAGI ID
	ownerAccountCache map[domain.ID]domain.ID // owner MAAGI ID → owner account ID
	engagementCache   map[string]domain.ID    // "ownerID:propertyID:type" → engagement ID
	taxAccountCache   map[domain.ID]domain.ID // owner MAAGI ID → tax account ID
	cacheMutex        sync.RWMutex

	// Renter status tracking: renterID → true if renter has at least one active lease
	renterHasActiveLease map[domain.ID]bool

	// Configuration
	syntheticEmailDomain string

	// Debug tracking
	processedCount int

	// Optional RLS-subject pgx pool for writing legacy-id metadata that bypasses
	// service-layer DTOs. Set via WithPool() after construction. When nil, metadata
	// persistence is skipped. Writes enlist in the ambient import tenant tx.
	pool *pgxpool.Pool

	// Optional consumer-owned port for authoring commission rules from the typed
	// commission cells: a lease rule per lease row, an engagement rule when all the
	// engagement's rows agree. Set via WithCommissionWriter(); nil = skip. Writes
	// enlist in the import tx.
	commissionWriter EngagementCommissionWriter

	// engagementCommissions collects each engagement's commission cells over the job;
	// PostProcess turns uniform ones into engagement rules. Guarded by cacheMutex.
	engagementCommissions map[domain.ID][]CommissionInput
}

// NewLegacyComboImportProcessor creates a new legacy combo import processor
func NewLegacyComboImportProcessor(
	ownerService *ownerServices.OwnerServiceFacade,
	propertyService *propertyServices.PropertyService,
	unitService *propertyServices.UnitService,
	renterService *rentalServices.RenterProfileService,
	leaseService *rentalServices.LeaseService,
	propertyTaxAccountService PropertyTaxAccountService,
	renterAccountService RenterAccountService,
	ownerAccountService OwnerAccountService,
) *LegacyComboImportProcessor {
	return &LegacyComboImportProcessor{
		ownerService:              ownerService,
		propertyService:           propertyService,
		unitService:               unitService,
		renterService:             renterService,
		leaseService:              leaseService,
		propertyTaxAccountService: propertyTaxAccountService,
		renterAccountService:      renterAccountService,
		ownerAccountService:       ownerAccountService,
		ownerCache:                make(map[string]domain.ID),
		propertyCache:             make(map[string]domain.ID),
		unitCache:                 make(map[string]domain.ID),
		renterCache:               make(map[string]domain.ID),
		ownerAccountCache:         make(map[domain.ID]domain.ID),
		engagementCache:           make(map[string]domain.ID),
		taxAccountCache:           make(map[domain.ID]domain.ID),
		renterHasActiveLease:      make(map[domain.ID]bool),
		syntheticEmailDomain:      "noemail.maagi.io",
	}
}

// WithEngagementService sets the engagement service on the processor (nil-safe pattern).
func (p *LegacyComboImportProcessor) WithEngagementService(svc EngagementServiceForImport) *LegacyComboImportProcessor {
	p.engagementService = svc
	return p
}

// WithEngagementRepo sets the engagement repository on the processor so that
// owner-account creation can look up existing engagements and set the initial
// account status to "closed" when no active engagement exists at import time.
// Nil-safe: when not wired the account defaults to "active" (original behaviour).
func (p *LegacyComboImportProcessor) WithEngagementRepo(repo engagementDomain.EngagementRepository) *LegacyComboImportProcessor {
	p.engagementRepo = repo
	return p
}

// WithAgencyAccountService wires the agency account service so that PreProcess can
// idempotently ensure both agency account kinds (commission_revenue + cash) exist before
// processing starts. Nil-safe: when not set the self-heal step is silently skipped.
func (p *LegacyComboImportProcessor) WithAgencyAccountService(svc *financialServices.AgencyAccountService) *LegacyComboImportProcessor {
	p.agencyAccountService = svc
	return p
}

// WithPool wires the RLS-subject pgx pool into the processor so that legacy IDs can be
// persisted to entity metadata columns that are not yet exposed by service-layer DTOs.
// When nil (default), metadata persistence via direct writes is skipped silently.
func (p *LegacyComboImportProcessor) WithPool(pool *pgxpool.Pool) *LegacyComboImportProcessor {
	p.pool = pool
	return p
}

// WithCommissionWriter wires the engagement-commission authoring port (nil-safe).
func (p *LegacyComboImportProcessor) WithCommissionWriter(w EngagementCommissionWriter) *LegacyComboImportProcessor {
	p.commissionWriter = w
	return p
}

// ---------------------------------------------------------------------------
// Dry-run helpers
// ---------------------------------------------------------------------------

// markWouldCreate lazily initialises result.WouldCreate and records that a new
// entity of the given type WOULD be created with the given synthetic ID and
// optional summary fields. Keyed by entityType; overwrites any previous entry
// for the same type (callers deduplicate before calling when needed).
func markWouldCreate(r *importDomain.ProcessResult, entityType string, id domain.ID, summary map[string]interface{}) {
	if r.WouldCreate == nil {
		r.WouldCreate = make(map[string]interface{})
	}
	entry := map[string]interface{}{
		"action": "would_create",
		"id":     id.String(),
	}
	for k, v := range summary {
		entry[k] = v
	}
	r.WouldCreate[entityType] = entry
}

// markWouldUseExisting lazily initialises result.WouldCreate and records that
// an existing entity of the given type WOULD be reused (not created).
func markWouldUseExisting(r *importDomain.ProcessResult, entityType string, id domain.ID) {
	if r.WouldCreate == nil {
		r.WouldCreate = make(map[string]interface{})
	}
	r.WouldCreate[entityType] = map[string]interface{}{
		"action": "would_use_existing",
		"id":     id.String(),
	}
}

// NewLegacyComboImportProcessorWithProviders creates a processor with service providers
func NewLegacyComboImportProcessorWithProviders(
	ownerServiceProvider OwnerServiceProvider,
	ownerRepositoryProvider OwnerRepositoryProvider,
	propertyService *propertyServices.PropertyService,
	unitService *propertyServices.UnitService,
	renterService *rentalServices.RenterProfileService,
	leaseService *rentalServices.LeaseService,
) *LegacyComboImportProcessor {
	return &LegacyComboImportProcessor{
		ownerServiceProvider:    ownerServiceProvider,
		ownerRepositoryProvider: ownerRepositoryProvider,
		propertyService:         propertyService,
		unitService:             unitService,
		renterService:           renterService,
		leaseService:            leaseService,
		ownerCache:              make(map[string]domain.ID),
		propertyCache:           make(map[string]domain.ID),
		unitCache:               make(map[string]domain.ID),
		renterCache:             make(map[string]domain.ID),
		ownerAccountCache:       make(map[domain.ID]domain.ID),
		engagementCache:         make(map[string]domain.ID),
		taxAccountCache:         make(map[domain.ID]domain.ID),
		renterHasActiveLease:    make(map[domain.ID]bool),
		syntheticEmailDomain:    "noemail.maagi.io",
	}
}

// parseEngagementTypes parses the engagement_type column into a set of types.
// Returns nil if the column is empty (caller should fall back to auto-derivation).
func parseEngagementTypes(record map[string]string) map[string]bool {
	raw := strings.TrimSpace(record["engagement_type"])
	if raw == "" {
		return nil
	}
	types := make(map[string]bool)
	for _, part := range strings.Split(raw, "|") {
		t := strings.TrimSpace(part)
		if t != "" {
			types[t] = true
		}
	}
	if len(types) == 0 {
		return nil
	}
	return types
}
