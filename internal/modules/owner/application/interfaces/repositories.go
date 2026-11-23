package interfaces

import (
	"context"

	ownerDomain "maagi/internal/modules/owner/domain"
	"maagi/internal/shared/domain"
)

// OwnerRepository defines the interface for owner persistence
type OwnerRepository interface {
	// Basic CRUD operations
	FindByID(ctx context.Context, id domain.ID) (*ownerDomain.Owner, error)
	FindByUserID(ctx context.Context, userID, tenantID domain.ID) (*ownerDomain.Owner, error)
	FindByTenant(ctx context.Context, tenantID domain.ID, limit, offset int) ([]*ownerDomain.Owner, int64, error)
	FindByEmail(ctx context.Context, email string, tenantID domain.ID) (*ownerDomain.Owner, error)
	Create(ctx context.Context, owner *ownerDomain.Owner) error
	Update(ctx context.Context, owner *ownerDomain.Owner) error
	Delete(ctx context.Context, id domain.ID) error

	// Search and filtering
	Search(ctx context.Context, criteria OwnerSearchCriteria) ([]*ownerDomain.Owner, int64, error)
	FindByStatus(ctx context.Context, status string, tenantID domain.ID, limit, offset int) ([]*ownerDomain.Owner, int64, error)
	FindByVerificationStatus(ctx context.Context, status string, tenantID domain.ID, limit, offset int) ([]*ownerDomain.Owner, int64, error)

	// Property relationships
	FindByProperty(ctx context.Context, propertyID domain.ID) ([]*ownerDomain.Owner, error)
	CountProperties(ctx context.Context, ownerID domain.ID) (int64, error)
}

// BankAccountRepository defines the interface for bank account persistence
// Uses OwnerFinancialAccount which maps to owner.owner_financial_accounts table
type BankAccountRepository interface {
	FindByID(ctx context.Context, id domain.ID) (*ownerDomain.OwnerFinancialAccount, error)
	FindByOwner(ctx context.Context, ownerID domain.ID) ([]*ownerDomain.OwnerFinancialAccount, error)
	FindPrimaryByOwner(ctx context.Context, ownerID domain.ID) (*ownerDomain.OwnerFinancialAccount, error)
	Create(ctx context.Context, account *ownerDomain.OwnerFinancialAccount) error
	Update(ctx context.Context, account *ownerDomain.OwnerFinancialAccount) error
	Delete(ctx context.Context, id domain.ID) error
	SetPrimary(ctx context.Context, ownerID, accountID domain.ID) error

	// CreateWithPrimary persists a new account atomically: when makePrimary is
	// true it unsets any existing primary for the owner and creates the account as
	// primary, in a single transaction owned by the repository. This keeps the
	// application service free of a persistence driver — the SetPrimary+Create
	// unit-of-work lives in infrastructure.
	CreateWithPrimary(ctx context.Context, account *ownerDomain.OwnerFinancialAccount, makePrimary bool) error
	// UpdateWithPrimary is the update twin of CreateWithPrimary.
	UpdateWithPrimary(ctx context.Context, account *ownerDomain.OwnerFinancialAccount, makePrimary bool) error
}

// PropertyOwnerRepository defines the interface for property-owner relationship persistence
type PropertyOwnerRepository interface {
	FindByID(ctx context.Context, id domain.ID) (*ownerDomain.PropertyOwner, error)
	FindByProperty(ctx context.Context, propertyID domain.ID) ([]*ownerDomain.PropertyOwner, error)
	FindByOwner(ctx context.Context, ownerID domain.ID) ([]*ownerDomain.PropertyOwner, error)
	FindByPropertyAndOwner(ctx context.Context, propertyID, ownerID domain.ID) (*ownerDomain.PropertyOwner, error)
	Create(ctx context.Context, po *ownerDomain.PropertyOwner) error
	Update(ctx context.Context, po *ownerDomain.PropertyOwner) error
	Delete(ctx context.Context, id domain.ID) error
	GetTotalOwnershipPercentage(ctx context.Context, propertyID domain.ID) (float64, error)
}

// OwnerSearchCriteria defines search parameters for owners
type OwnerSearchCriteria struct {
	TenantID             domain.ID
	Query                string
	OwnerType            *ownerDomain.OwnerType
	Status               *string
	VerificationStatus   *string
	IDVerificationStatus *string
	HasBankAccount       *bool
	HasProperties        *bool
	Limit                int
	Offset               int
}
