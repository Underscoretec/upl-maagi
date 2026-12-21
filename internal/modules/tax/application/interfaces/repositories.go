package interfaces

import (
	"context"

	taxDomain "maagi/internal/modules/tax/domain"
	"maagi/internal/shared/domain"
)

// PropertyTaxAssessmentRepository defines operations for property tax assessments
type PropertyTaxAssessmentRepository interface {
	// Basic CRUD operations
	Save(ctx context.Context, assessment *taxDomain.PropertyTaxAssessment) error
	FindByID(ctx context.Context, id domain.ID) (*taxDomain.PropertyTaxAssessment, error)
	Update(ctx context.Context, assessment *taxDomain.PropertyTaxAssessment) error
	Delete(ctx context.Context, id domain.ID) error

	// Business queries
	FindByTaxAccountID(ctx context.Context, taxAccountID domain.ID) ([]*taxDomain.PropertyTaxAssessment, error)
	FindByTaxYear(ctx context.Context, tenantID domain.ID, taxYear int) ([]*taxDomain.PropertyTaxAssessment, error)
}

// TaxPaymentRepository defines operations for tax payment persistence
type TaxPaymentRepository interface {
	// Basic CRUD operations
	Save(ctx context.Context, payment *taxDomain.TaxPayment) error
	FindByID(ctx context.Context, id domain.ID) (*taxDomain.TaxPayment, error)
	Update(ctx context.Context, payment *taxDomain.TaxPayment) error
	Delete(ctx context.Context, id domain.ID) error

	// Business queries
	FindByTaxAccountID(ctx context.Context, taxAccountID domain.ID) ([]*taxDomain.TaxPayment, error)
	FindByPaymentReference(ctx context.Context, paymentReference string) (*taxDomain.TaxPayment, error)
	FindByTaxYear(ctx context.Context, tenantID domain.ID, taxYear int) ([]*taxDomain.TaxPayment, error)
	FindByStatus(ctx context.Context, tenantID domain.ID, status taxDomain.PaymentStatus) ([]*taxDomain.TaxPayment, error)
	FindByDateRange(ctx context.Context, tenantID domain.ID, startDate, endDate string) ([]*taxDomain.TaxPayment, error)
}

// TaxInstallmentRepository defines operations for tax installment persistence
type TaxInstallmentRepository interface {
	// Basic CRUD operations
	Save(ctx context.Context, installment *taxDomain.TaxInstallment) error
	FindByID(ctx context.Context, id domain.ID) (*taxDomain.TaxInstallment, error)
	Update(ctx context.Context, installment *taxDomain.TaxInstallment) error
	Delete(ctx context.Context, id domain.ID) error

	// Business queries
	FindByTaxAccountID(ctx context.Context, taxAccountID domain.ID) ([]*taxDomain.TaxInstallment, error)
	FindByTaxYear(ctx context.Context, tenantID domain.ID, taxYear int) ([]*taxDomain.TaxInstallment, error)
	FindByStatus(ctx context.Context, tenantID domain.ID, status taxDomain.InstallmentStatus) ([]*taxDomain.TaxInstallment, error)
	FindOverdue(ctx context.Context, tenantID domain.ID) ([]*taxDomain.TaxInstallment, error)

	// FindPendingDueWithin returns all pending installments (across all tenants) whose
	// due_date falls on or before now+withinDays.  Used by the Phase 6 daily cron job.
	// It also fetches the parent TaxAccount so the service can build the event payload.
	FindPendingDueWithin(ctx context.Context, withinDays int) ([]*taxDomain.TaxInstallment, error)
	// UpdateBatch persists a batch of installment updates inside a single transaction.
	UpdateBatch(ctx context.Context, installments []*taxDomain.TaxInstallment) error
}

// TaxDeclarationRepository defines operations for tax declaration persistence
type TaxDeclarationRepository interface {
	// Basic CRUD operations
	Save(ctx context.Context, declaration *taxDomain.TaxDeclaration) error
	FindByID(ctx context.Context, id domain.ID) (*taxDomain.TaxDeclaration, error)
	Update(ctx context.Context, declaration *taxDomain.TaxDeclaration) error
	Delete(ctx context.Context, id domain.ID) error

	// Business queries
	FindByTaxAccountID(ctx context.Context, taxAccountID domain.ID) ([]*taxDomain.TaxDeclaration, error)
	FindByDeclarationNumber(ctx context.Context, declarationNumber string) (*taxDomain.TaxDeclaration, error)
	FindByFilingReference(ctx context.Context, filingReference string) (*taxDomain.TaxDeclaration, error)
	FindByTaxYear(ctx context.Context, tenantID domain.ID, taxYear int) ([]*taxDomain.TaxDeclaration, error)
	FindByStatus(ctx context.Context, tenantID domain.ID, status taxDomain.DeclarationStatus) ([]*taxDomain.TaxDeclaration, error)
	FindByType(ctx context.Context, tenantID domain.ID, declarationType taxDomain.DeclarationType) ([]*taxDomain.TaxDeclaration, error)
}

// TaxNoticeRepository defines operations for tax notice persistence
type TaxNoticeRepository interface {
	// Basic CRUD operations
	Save(ctx context.Context, notice *taxDomain.TaxNotice) error
	FindByID(ctx context.Context, id domain.ID) (*taxDomain.TaxNotice, error)
	Update(ctx context.Context, notice *taxDomain.TaxNotice) error
	Delete(ctx context.Context, id domain.ID) error

	// Business queries
	FindByTaxAccountID(ctx context.Context, taxAccountID domain.ID) ([]*taxDomain.TaxNotice, error)
	FindByNoticeNumber(ctx context.Context, noticeNumber string) (*taxDomain.TaxNotice, error)
	FindByType(ctx context.Context, tenantID domain.ID, noticeType taxDomain.TaxNoticeType) ([]*taxDomain.TaxNotice, error)
	FindByStatus(ctx context.Context, tenantID domain.ID, status taxDomain.NoticeStatus) ([]*taxDomain.TaxNotice, error)
	FindPendingResponse(ctx context.Context, tenantID domain.ID) ([]*taxDomain.TaxNotice, error)
}

// PropertyTaxAccountRepository defines operations for property tax account persistence
type PropertyTaxAccountRepository interface {
	// Basic CRUD operations
	Create(ctx context.Context, account *taxDomain.PropertyTaxAccount) error
	GetByID(ctx context.Context, tenantID, id domain.ID) (*taxDomain.PropertyTaxAccount, error)
	Update(ctx context.Context, account *taxDomain.PropertyTaxAccount) error
	Delete(ctx context.Context, tenantID, id domain.ID) error

	// Business queries with tenant isolation
	GetByOwnerAndJurisdiction(ctx context.Context, tenantID, ownerID domain.ID, jurisdictionCode string) (*taxDomain.PropertyTaxAccount, error)
	GetByOwnerCode(ctx context.Context, tenantID domain.ID, ownerCode string) (*taxDomain.PropertyTaxAccount, error)
	ListByOwner(ctx context.Context, tenantID, ownerID domain.ID) ([]*taxDomain.PropertyTaxAccount, error)
	ListByTenant(ctx context.Context, tenantID domain.ID, offset, limit int) ([]*taxDomain.PropertyTaxAccount, int64, error)
	ListByStatus(ctx context.Context, tenantID domain.ID, status taxDomain.PropertyTaxAccountStatus) ([]*taxDomain.PropertyTaxAccount, error)
	ListByJurisdiction(ctx context.Context, tenantID domain.ID, jurisdictionCode string) ([]*taxDomain.PropertyTaxAccount, error)

	// Encryption helpers (handled by repository implementation)
	// Account number encryption/decryption is handled internally
}

// PropertyFiscalProfileRepository persists effective-dated property fiscal profiles. Rows are never
// updated in place: a change closes the open row (Close) and adds a new one (Create).
type PropertyFiscalProfileRepository interface {
	Create(ctx context.Context, profile *taxDomain.PropertyFiscalProfile) error
	GetByID(ctx context.Context, tenantID, id domain.ID) (*taxDomain.PropertyFiscalProfile, error)
	// GetOpen returns the current (open) version for a property or unit, or nil when there is none.
	GetOpen(ctx context.Context, tenantID, propertyID domain.ID, unitID *domain.ID) (*taxDomain.PropertyFiscalProfile, error)
	// ListByProperty returns every version of a property (units included), newest first.
	ListByProperty(ctx context.Context, tenantID, propertyID domain.ID) ([]*taxDomain.PropertyFiscalProfile, error)
	// Close persists the end date set on a version by SupersedeWith.
	Close(ctx context.Context, profile *taxDomain.PropertyFiscalProfile) error
}

// TaxableAssetFilter narrows a taxable asset listing.
type TaxableAssetFilter struct {
	Status     *taxDomain.TaxableAssetStatus
	PropertyID *domain.ID
}

// TaxableAssetRepository persists taxable assets and their property links.
type TaxableAssetRepository interface {
	Create(ctx context.Context, asset *taxDomain.TaxableAsset) error
	// GetByID returns the asset with its property links loaded.
	GetByID(ctx context.Context, tenantID, id domain.ID) (*taxDomain.TaxableAsset, error)
	// List returns a page of assets (links loaded) and the total count.
	List(ctx context.Context, tenantID domain.ID, filter TaxableAssetFilter, offset, limit int) ([]*taxDomain.TaxableAsset, int64, error)
	Update(ctx context.Context, asset *taxDomain.TaxableAsset) error
	Delete(ctx context.Context, tenantID, id domain.ID) error

	AddProperty(ctx context.Context, link *taxDomain.TaxableAssetProperty) error
	RemoveProperty(ctx context.Context, tenantID, assetID, linkID domain.ID) error
}

// PropertyRentalValue is one property's annual rental value for a fiscal year, with its owner and the
// owner's declaration fee override (nil = use the agency setting).
type PropertyRentalValue struct {
	PropertyID        domain.ID
	PropertyTitle     string
	PropertyCode      string
	OwnerID           domain.ID
	OwnerName         string
	OwnerSalutation   string // the title code of an individual owner; empty for a company
	OwnerCode         string
	OwnerStatus       string // active, inactive or suspended
	MatchesSearch     bool   // the search text is in the owner's name or code or the property's title or code
	TaxpayerType      taxDomain.TaxpayerType
	OwnerOverride     *taxDomain.FeePolicy
	AnnualRentalValue int64 // minor units
}

// OwnerName is an owner's name as screens show it, with the title code of an individual owner (empty for
// a company) and the owner's type.
type OwnerName struct {
	Name       string
	Salutation string
	OwnerType  string
}

// DeclarationFeeReader reads what the declaration fee features need from other modules' data.
type DeclarationFeeReader interface {
	// OwnerType returns the owner's type ("" when not found).
	OwnerType(ctx context.Context, tenantID, ownerID domain.ID) (string, error)
	// OwnerNames returns the names of the given owners, keyed by owner ID (missing owners are left out).
	OwnerNames(ctx context.Context, tenantID domain.ID, ownerIDs []domain.ID) (map[domain.ID]OwnerName, error)
	// PropertyOwnerID returns the property's owner (the zero ID when not found).
	PropertyOwnerID(ctx context.Context, tenantID, propertyID domain.ID) (domain.ID, error)
	// ListRentalValues returns every property with rent in the year (one query), deleted owners left out.
	// Each row says whether it matches search; an empty search matches every row.
	ListRentalValues(ctx context.Context, tenantID domain.ID, year int, currency, jurisdictionCode, search string) ([]PropertyRentalValue, error)
}

// TaxLegalProceedingRepository defines operations for tax legal proceeding persistence
type TaxLegalProceedingRepository interface {
	// Basic CRUD operations
	Save(ctx context.Context, proceeding *taxDomain.TaxLegalProceeding) error
	FindByID(ctx context.Context, id domain.ID) (*taxDomain.TaxLegalProceeding, error)
	Update(ctx context.Context, proceeding *taxDomain.TaxLegalProceeding) error
	Delete(ctx context.Context, id domain.ID) error

	// Business queries
	FindByTaxAccountID(ctx context.Context, taxAccountID domain.ID) ([]*taxDomain.TaxLegalProceeding, error)
	FindByCaseNumber(ctx context.Context, caseNumber string) (*taxDomain.TaxLegalProceeding, error)
	FindByStatus(ctx context.Context, tenantID domain.ID, status string) ([]*taxDomain.TaxLegalProceeding, error)
	FindByType(ctx context.Context, tenantID domain.ID, proceedingType string) ([]*taxDomain.TaxLegalProceeding, error)
	FindActive(ctx context.Context, tenantID domain.ID) ([]*taxDomain.TaxLegalProceeding, error)
}
