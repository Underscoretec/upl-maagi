package services

import (
	"context"
	"fmt"
	"time"

	"maagi/internal/modules/financial/domain"
	"maagi/internal/shared/application/persistence"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/outbox"
)

// VendorServiceInterface defines the mockable surface for the VendorService.
// Handlers and integration tests depend on this interface; they must not import
// the concrete struct.
type VendorServiceInterface interface {
	Create(ctx context.Context, req CreateVendorRequest, tenantID, actorID sharedDomain.ID) (*domain.Vendor, error)
	Update(ctx context.Context, id sharedDomain.ID, req UpdateVendorRequest, tenantID, actorID sharedDomain.ID) (*domain.Vendor, error)
	GetByID(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.Vendor, error)
	List(ctx context.Context, tenantID sharedDomain.ID, filter domain.VendorFilter, page, limit int) ([]*domain.Vendor, int64, error)
	GetAccount(ctx context.Context, vendorID, tenantID sharedDomain.ID) (*domain.VendorAccount, error)
	GetExpenses(ctx context.Context, vendorID, tenantID sharedDomain.ID, page, limit int) ([]*domain.Expense, int64, error)
	// GetPayablesAgingReport returns the vendor payables aging report as of asOf.
	// Phase 11 — Reporting.
	GetPayablesAgingReport(ctx context.Context, tenantID sharedDomain.ID, asOf time.Time) (*domain.VendorAgingReport, error)
}

// CreateVendorRequest carries all data needed to create a new vendor.
type CreateVendorRequest struct {
	VendorKind   domain.VendorKind
	DisplayName  string
	LegalName    string
	BusinessType string
	TaxID        string
	Email        string
	Phone        string
	Address      sharedDomain.JSONMap
	BankDetails  *domain.VendorBankDetails
	PaymentTerms string
	Notes        string
	Metadata     sharedDomain.JSONMap
	// Currency for the auto-created VendorAccount. Defaults to XOF when empty.
	Currency string
}

// UpdateVendorRequest carries the fields that may be updated on a vendor.
// Nil pointer fields are treated as "no change".
type UpdateVendorRequest struct {
	DisplayName  *string
	LegalName    *string
	BusinessType *string
	TaxID        *string
	Email        *string
	Phone        *string
	Address      sharedDomain.JSONMap
	BankDetails  *domain.VendorBankDetails
	PaymentTerms *string
	Notes        *string
}

// VendorService implements the lifecycle operations for the Vendor aggregate.
type VendorService struct {
	vendorRepo        domain.VendorRepository
	vendorAccountRepo domain.VendorAccountRepository
	expenseRepo       domain.ExpenseRepository
	eventBus          sharedDomain.EventBus
	logger            sharedDomain.Logger
	tx                persistence.TxManager
	outboxStore       outbox.Writer
	quotaChecker      QuotaChecker
	// tenantCurrency resolves the agency's currency for a vendor created without one.
	tenantCurrency TenantCurrencyResolver
}

// WithTenantCurrency wires the agency currency resolver: a vendor (and its account)
// created without a currency takes the agency's. Returns the receiver.
func (s *VendorService) WithTenantCurrency(r TenantCurrencyResolver) *VendorService {
	s.tenantCurrency = r
	return s
}

// QuotaChecker enforces the tenant's subscription-plan vendor count quota at
// create. Driver-free port satisfied by an adapter over the shared
// EntitlementService (wired in bootstrap). Optional / nil-safe — unset = not gated.
type QuotaChecker interface {
	WithinQuota(ctx context.Context, tenantID sharedDomain.ID, quotaKey string, currentCount int64) (ok bool, err error)
}

// SetQuotaChecker wires the subscription-plan quota enforcer. Optional; nil-safe.
func (s *VendorService) SetQuotaChecker(q QuotaChecker) {
	s.quotaChecker = q
}

// NewVendorService constructs a VendorService with all required dependencies.
// It depends on persistence.TxManager (not a *gorm.DB): the unit-of-work is
// driver-agnostic and its repositories are ctx-only.
func NewVendorService(
	vendorRepo domain.VendorRepository,
	vendorAccountRepo domain.VendorAccountRepository,
	expenseRepo domain.ExpenseRepository,
	eventBus sharedDomain.EventBus,
	logger sharedDomain.Logger,
	tx persistence.TxManager,
	outboxStore outbox.Writer,
) *VendorService {
	return &VendorService{
		vendorRepo:        vendorRepo,
		vendorAccountRepo: vendorAccountRepo,
		expenseRepo:       expenseRepo,
		eventBus:          eventBus,
		logger:            logger,
		tx:                tx,
		outboxStore:       outboxStore,
	}
}

// Create constructs a new Vendor aggregate and its matching VendorAccount (zero balance),
// persisting both atomically and publishing VendorCreatedEvent to the outbox.
//
// Contractor vendors must be created via the maintenance module's contractor endpoint
// to preserve the single-path invariant (proposal §4.4).
func (s *VendorService) Create(ctx context.Context, req CreateVendorRequest, tenantID, actorID sharedDomain.ID) (*domain.Vendor, error) {
	s.logger.Info("Creating vendor",
		sharedDomain.Field{Key: "tenant_id", Value: tenantID},
		sharedDomain.Field{Key: "actor_id", Value: actorID},
		sharedDomain.Field{Key: "vendor_kind", Value: string(req.VendorKind)},
	)

	// Enforce the single-path invariant: contractor vendors must go through
	// the maintenance/contractors endpoint to ensure the twin row is created.
	if req.VendorKind == domain.VendorKindContractor {
		return nil, sharedDomain.NewDomainError(
			"contractor_must_use_contractor_endpoint",
			"Contractors must be created via /api/v1/maintenance/contractors",
		)
	}

	if req.DisplayName == "" {
		return nil, sharedDomain.NewDomainError("invalid_display_name", "vendor display name is required")
	}

	// Enforce the tenant's subscription-plan vendor cap before creating. List
	// returns the tenant's total; reject at/over the cap. Nil-safe.
	if s.quotaChecker != nil {
		_, count, cErr := s.List(ctx, tenantID, domain.VendorFilter{}, 1, 1)
		if cErr != nil {
			return nil, fmt.Errorf("failed to count vendors for quota check: %w", cErr)
		}
		ok, qErr := s.quotaChecker.WithinQuota(ctx, tenantID, "vendors", count)
		if qErr != nil {
			return nil, fmt.Errorf("failed to check vendor quota: %w", qErr)
		}
		if !ok {
			return nil, domain.ErrVendorQuotaExceeded
		}
	}

	currency := currencyFor(ctx, s.tenantCurrency, tenantID, req.Currency)
	if currency == "" {
		currency = "XOF" // no resolver wired and no currency given
	}

	vendor, err := domain.NewVendor(tenantID, actorID, req.VendorKind, req.DisplayName)
	if err != nil {
		return nil, err
	}

	// Populate optional identity fields.
	vendor.LegalName = req.LegalName
	vendor.BusinessType = req.BusinessType
	vendor.TaxID = req.TaxID
	vendor.Email = req.Email
	vendor.Phone = req.Phone
	vendor.PaymentTerms = req.PaymentTerms
	vendor.Notes = req.Notes
	if req.Address != nil {
		vendor.Address = req.Address
	}
	vendor.BankDetails = req.BankDetails
	if req.Metadata != nil {
		vendor.Metadata = req.Metadata
	}

	// Create the matching VendorAccount with zero balance.
	vendorAccount, err := domain.NewVendorAccount(tenantID, vendor.GetID(), currency, actorID)
	if err != nil {
		return nil, fmt.Errorf("failed to build vendor account: %w", err)
	}

	// Persist vendor + account + events in one transaction. The repositories are
	// ctx-only and enlist in the tx WithinTenantTx opens; SaveEventCtx writes the
	// outbox on that same tx.
	err = s.tx.WithinTenantTx(ctx, tenantID.String(), func(txCtx context.Context) error {
		if err := s.vendorRepo.Create(txCtx, vendor); err != nil {
			return fmt.Errorf("failed to persist vendor: %w", err)
		}
		if err := s.vendorAccountRepo.Create(txCtx, vendorAccount); err != nil {
			return fmt.Errorf("failed to persist vendor account: %w", err)
		}
		for _, event := range vendor.GetEvents() {
			if err := s.outboxStore.SaveEventCtx(txCtx, event); err != nil {
				return fmt.Errorf("failed to save event to outbox: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	return vendor, nil
}

// Update applies field-level updates to an existing vendor and persists the change.
func (s *VendorService) Update(ctx context.Context, id sharedDomain.ID, req UpdateVendorRequest, tenantID, actorID sharedDomain.ID) (*domain.Vendor, error) {
	s.logger.Info("Updating vendor",
		sharedDomain.Field{Key: "vendor_id", Value: id},
		sharedDomain.Field{Key: "tenant_id", Value: tenantID},
	)

	vendor, err := s.vendorRepo.GetByID(ctx, id, tenantID)
	if err != nil {
		return nil, err
	}

	// Resolve updated fields, falling back to the current values when nil.
	displayName := vendor.DisplayName
	if req.DisplayName != nil {
		displayName = *req.DisplayName
	}
	legalName := vendor.LegalName
	if req.LegalName != nil {
		legalName = *req.LegalName
	}
	businessType := vendor.BusinessType
	if req.BusinessType != nil {
		businessType = *req.BusinessType
	}
	taxID := vendor.TaxID
	if req.TaxID != nil {
		taxID = *req.TaxID
	}
	email := vendor.Email
	if req.Email != nil {
		email = *req.Email
	}
	phone := vendor.Phone
	if req.Phone != nil {
		phone = *req.Phone
	}
	paymentTerms := vendor.PaymentTerms
	if req.PaymentTerms != nil {
		paymentTerms = *req.PaymentTerms
	}

	// UpdateIdentity validates DisplayName and buffers VendorUpdatedEvent.
	if err := vendor.UpdateIdentity(displayName, legalName, businessType, taxID, email, phone, paymentTerms); err != nil {
		return nil, err
	}

	// Apply JSONB / pointer fields that UpdateIdentity doesn't cover.
	if req.Address != nil {
		vendor.Address = req.Address
	}
	if req.BankDetails != nil {
		vendor.BankDetails = req.BankDetails
	}
	if req.Notes != nil {
		vendor.Notes = *req.Notes
	}

	err = s.tx.WithinTenantTx(ctx, tenantID.String(), func(txCtx context.Context) error {
		if err := s.vendorRepo.Update(txCtx, vendor); err != nil {
			return fmt.Errorf("failed to persist vendor update: %w", err)
		}
		for _, event := range vendor.GetEvents() {
			if err := s.outboxStore.SaveEventCtx(txCtx, event); err != nil {
				return fmt.Errorf("failed to save event to outbox: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	return vendor, nil
}

// GetByID retrieves a single vendor by ID within the tenant.
func (s *VendorService) GetByID(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.Vendor, error) {
	return s.vendorRepo.GetByID(ctx, id, tenantID)
}

// List returns a filtered, paginated list of vendors for the tenant.
func (s *VendorService) List(ctx context.Context, tenantID sharedDomain.ID, filter domain.VendorFilter, page, limit int) ([]*domain.Vendor, int64, error) {
	return s.vendorRepo.List(ctx, tenantID, filter, page, limit)
}

// GetAccount retrieves the VendorAccount for a specific vendor within the tenant.
func (s *VendorService) GetAccount(ctx context.Context, vendorID, tenantID sharedDomain.ID) (*domain.VendorAccount, error) {
	return s.vendorAccountRepo.GetByVendorID(ctx, vendorID, tenantID)
}

// GetExpenses returns paginated expenses associated with the vendor within the tenant.
func (s *VendorService) GetExpenses(ctx context.Context, vendorID, tenantID sharedDomain.ID, page, limit int) ([]*domain.Expense, int64, error) {
	return s.expenseRepo.GetByVendorID(ctx, vendorID, tenantID, page, limit)
}

// GetPayablesAgingReport returns the vendor payables aging report as of asOf.
// Phase 11 — Reporting.
func (s *VendorService) GetPayablesAgingReport(ctx context.Context, tenantID sharedDomain.ID, asOf time.Time) (*domain.VendorAgingReport, error) {
	return s.vendorAccountRepo.AgingReport(ctx, tenantID, asOf)
}
