package interfaces

import (
	"context"

	"maagi/internal/shared/domain"
	taxDomain "maagi/internal/modules/tax/domain"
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