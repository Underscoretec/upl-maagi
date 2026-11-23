package repositories

import (
	"context"

	"maagi/internal/modules/owner/application/interfaces"
	ownerDomain "maagi/internal/modules/owner/domain"
	"maagi/internal/shared/domain"
)

// OwnerRepositoryAdapter adapts the interfaces.OwnerRepository to domain.OwnerRepository
type OwnerRepositoryAdapter struct {
	repo interfaces.OwnerRepository
}

// NewOwnerRepositoryAdapter creates a new adapter
func NewOwnerRepositoryAdapter(repo interfaces.OwnerRepository) ownerDomain.OwnerRepository {
	return &OwnerRepositoryAdapter{
		repo: repo,
	}
}

// Create creates a new owner
func (a *OwnerRepositoryAdapter) Create(ctx context.Context, owner *ownerDomain.Owner) error {
	// Convert API owner types to database owner types
	dbOwner := *owner
	dbOwner.OwnerType = a.apiToDbOwnerType(owner.OwnerType)
	return a.repo.Create(ctx, &dbOwner)
}

// apiToDbOwnerType converts API owner type to database owner type
func (a *OwnerRepositoryAdapter) apiToDbOwnerType(apiType string) string {
	// Pass through directly since database constraint accepts these values
	return apiType
}

// dbToApiOwnerType converts database owner type to API owner type
func (a *OwnerRepositoryAdapter) dbToApiOwnerType(dbType string) string {
	// Pass through directly since database and API use same values
	return dbType
}

// GetByID retrieves an owner by ID
func (a *OwnerRepositoryAdapter) GetByID(ctx context.Context, tenantID, ownerID domain.ID) (*ownerDomain.Owner, error) {
	owner, err := a.repo.FindByID(ctx, ownerID)
	if err != nil {
		return nil, err
	}
	if owner != nil {
		owner.OwnerType = a.dbToApiOwnerType(owner.OwnerType)
	}
	return owner, nil
}

// GetByEmail retrieves an owner by email
func (a *OwnerRepositoryAdapter) GetByEmail(ctx context.Context, tenantID domain.ID, email string) (*ownerDomain.Owner, error) {
	owner, err := a.repo.FindByEmail(ctx, email, tenantID)
	if err != nil {
		return nil, err
	}
	if owner != nil {
		owner.OwnerType = a.dbToApiOwnerType(owner.OwnerType)
	}
	return owner, nil
}

// GetByUserID retrieves an owner by their linked user account ID
func (a *OwnerRepositoryAdapter) GetByUserID(ctx context.Context, tenantID, userID domain.ID) (*ownerDomain.Owner, error) {
	owner, err := a.repo.FindByUserID(ctx, userID, tenantID)
	if err != nil {
		return nil, err
	}
	if owner != nil {
		owner.OwnerType = a.dbToApiOwnerType(owner.OwnerType)
	}
	return owner, nil
}

// GetByPhone retrieves an owner by phone number
// Note: The underlying interface doesn't support phone lookup, returns nil
// Use the main ownerRepository implementation for this functionality
func (a *OwnerRepositoryAdapter) GetByPhone(ctx context.Context, tenantID domain.ID, phone string) (*ownerDomain.Owner, error) {
	// TODO: Add FindByPhone to interfaces.OwnerRepository when needed
	return nil, nil
}

// GetByEmailOrOriginalEmail retrieves an owner by email or original_email
// Note: The underlying interface doesn't support original_email lookup, falls back to email lookup
func (a *OwnerRepositoryAdapter) GetByEmailOrOriginalEmail(ctx context.Context, tenantID domain.ID, email string) (*ownerDomain.Owner, error) {
	// Fall back to standard email lookup - original_email lookup not supported in this adapter
	return a.GetByEmail(ctx, tenantID, email)
}

// GetByOwnerCode retrieves an owner by owner code
// Note: The underlying interface doesn't support owner_code lookup, returns nil
// Use the main ownerRepository implementation for this functionality
func (a *OwnerRepositoryAdapter) GetByOwnerCode(ctx context.Context, tenantID domain.ID, ownerCode string) (*ownerDomain.Owner, error) {
	// TODO: Add FindByOwnerCode to interfaces.OwnerRepository when needed
	return nil, nil
}

// OwnerCodeExists checks if an owner code already exists for a tenant
// Note: The underlying interface doesn't support this lookup, returns false
// Use the main ownerRepository implementation for this functionality
func (a *OwnerRepositoryAdapter) OwnerCodeExists(ctx context.Context, tenantID domain.ID, ownerCode string) (bool, error) {
	// TODO: Add OwnerCodeExists to interfaces.OwnerRepository when needed
	return false, nil
}

// Update updates an owner
func (a *OwnerRepositoryAdapter) Update(ctx context.Context, owner *ownerDomain.Owner) error {
	// Convert API owner types to database owner types
	dbOwner := *owner
	dbOwner.OwnerType = a.apiToDbOwnerType(owner.OwnerType)
	return a.repo.Update(ctx, &dbOwner)
}

// Delete deletes an owner
func (a *OwnerRepositoryAdapter) Delete(ctx context.Context, tenantID, ownerID domain.ID) error {
	return a.repo.Delete(ctx, ownerID)
}

// List retrieves a paginated list of owners
func (a *OwnerRepositoryAdapter) List(ctx context.Context, tenantID domain.ID, filters ownerDomain.OwnerFilters) (*ownerDomain.PaginatedOwners, error) {
	// Convert filters to search criteria
	criteria := interfaces.OwnerSearchCriteria{
		TenantID: tenantID,
		Query:    filters.Search,
		Limit:    filters.Limit,
		Offset:   (filters.Page - 1) * filters.Limit,
	}

	if filters.Status != "" {
		criteria.Status = &filters.Status
	}
	if filters.VerificationStatus != "" {
		criteria.VerificationStatus = &filters.VerificationStatus
	}
	if filters.IDVerificationStatus != "" {
		criteria.IDVerificationStatus = &filters.IDVerificationStatus
	}
	if filters.OwnerType != "" {
		ownerType := ownerDomain.OwnerType(filters.OwnerType)
		criteria.OwnerType = &ownerType
	}

	owners, total, err := a.repo.Search(ctx, criteria)
	if err != nil {
		return nil, err
	}

	// Convert to domain pagination result
	domainOwners := make([]ownerDomain.Owner, len(owners))
	for i, owner := range owners {
		domainOwner := *owner
		domainOwner.OwnerType = a.dbToApiOwnerType(owner.OwnerType)
		domainOwners[i] = domainOwner
	}

	totalPages := int(total) / filters.Limit
	if int(total)%filters.Limit > 0 {
		totalPages++
	}

	return &ownerDomain.PaginatedOwners{
		Owners:      domainOwners,
		Total:       total,
		Page:        filters.Page,
		Limit:       filters.Limit,
		TotalPages:  totalPages,
		HasNext:     filters.Page < totalPages,
		HasPrevious: filters.Page > 1,
	}, nil
}

// CreateBankAccount creates a new bank account for an owner
func (a *OwnerRepositoryAdapter) CreateBankAccount(ctx context.Context, bankAccount *ownerDomain.BankAccount) error {
	// TODO: Implement based on available interface methods
	return nil
}

// UpdateBankAccount updates a bank account
func (a *OwnerRepositoryAdapter) UpdateBankAccount(ctx context.Context, bankAccount *ownerDomain.BankAccount) error {
	// TODO: Implement based on available interface methods
	return nil
}

// DeleteBankAccount deletes a bank account
func (a *OwnerRepositoryAdapter) DeleteBankAccount(ctx context.Context, tenantID, accountID domain.ID) error {
	// TODO: Implement based on available interface methods
	return nil
}

// GetBankAccounts retrieves all bank accounts for an owner
func (a *OwnerRepositoryAdapter) GetBankAccounts(ctx context.Context, tenantID, ownerID domain.ID) ([]ownerDomain.BankAccount, error) {
	// TODO: Implement based on available interface methods
	return nil, nil
}

// SetPrimaryBankAccount sets a bank account as primary
func (a *OwnerRepositoryAdapter) SetPrimaryBankAccount(ctx context.Context, tenantID, ownerID, accountID domain.ID) error {
	// TODO: Implement based on available interface methods
	return nil
}

// CreatePropertyOwnership creates a new property ownership relationship
func (a *OwnerRepositoryAdapter) CreatePropertyOwnership(ctx context.Context, propertyOwner *ownerDomain.PropertyOwner) error {
	// TODO: Implement based on available interface methods
	return nil
}

// UpdatePropertyOwnership updates a property ownership relationship
func (a *OwnerRepositoryAdapter) UpdatePropertyOwnership(ctx context.Context, propertyOwner *ownerDomain.PropertyOwner) error {
	// TODO: Implement based on available interface methods
	return nil
}

// DeletePropertyOwnership deletes a property ownership relationship
func (a *OwnerRepositoryAdapter) DeletePropertyOwnership(ctx context.Context, tenantID, propertyOwnershipID domain.ID) error {
	// TODO: Implement based on available interface methods
	return nil
}

// GetPropertyOwnerships retrieves all property ownerships for an owner
func (a *OwnerRepositoryAdapter) GetPropertyOwnerships(ctx context.Context, tenantID, ownerID domain.ID) ([]ownerDomain.PropertyOwner, error) {
	// TODO: Implement based on available interface methods
	return nil, nil
}

// GetOwnersByProperty retrieves all owners for a specific property
func (a *OwnerRepositoryAdapter) GetOwnersByProperty(ctx context.Context, tenantID, propertyID domain.ID) ([]ownerDomain.Owner, error) {
	owners, err := a.repo.FindByProperty(ctx, propertyID)
	if err != nil {
		return nil, err
	}

	domainOwners := make([]ownerDomain.Owner, len(owners))
	for i, owner := range owners {
		domainOwners[i] = *owner
	}

	return domainOwners, nil
}

// CreateInsurance creates a new insurance policy
func (a *OwnerRepositoryAdapter) CreateInsurance(ctx context.Context, insurance *ownerDomain.Insurance) error {
	// TODO: Implement based on available interface methods
	return nil
}

// UpdateInsurance updates an insurance policy
func (a *OwnerRepositoryAdapter) UpdateInsurance(ctx context.Context, insurance *ownerDomain.Insurance) error {
	// TODO: Implement based on available interface methods
	return nil
}

// DeleteInsurance deletes an insurance policy
func (a *OwnerRepositoryAdapter) DeleteInsurance(ctx context.Context, tenantID, insuranceID domain.ID) error {
	// TODO: Implement based on available interface methods
	return nil
}

// GetInsurances retrieves all insurance policies for an owner
func (a *OwnerRepositoryAdapter) GetInsurances(ctx context.Context, tenantID, ownerID domain.ID) ([]ownerDomain.Insurance, error) {
	// TODO: Implement based on available interface methods
	return nil, nil
}

// GetExpiringInsurances retrieves insurance policies expiring within the specified days
func (a *OwnerRepositoryAdapter) GetExpiringInsurances(ctx context.Context, tenantID domain.ID, days int) ([]ownerDomain.Insurance, error) {
	// TODO: Implement based on available interface methods
	return nil, nil
}

// CreateDocument creates a new document
func (a *OwnerRepositoryAdapter) CreateDocument(ctx context.Context, document *ownerDomain.Document) error {
	// TODO: Implement based on available interface methods
	return nil
}

// UpdateDocument updates a document
func (a *OwnerRepositoryAdapter) UpdateDocument(ctx context.Context, document *ownerDomain.Document) error {
	// TODO: Implement based on available interface methods
	return nil
}

// DeleteDocument deletes a document
func (a *OwnerRepositoryAdapter) DeleteDocument(ctx context.Context, tenantID, documentID domain.ID) error {
	// TODO: Implement based on available interface methods
	return nil
}

// GetDocuments retrieves documents for an owner
func (a *OwnerRepositoryAdapter) GetDocuments(ctx context.Context, tenantID, ownerID domain.ID, documentType string) ([]ownerDomain.Document, error) {
	// TODO: Implement based on available interface methods
	return nil, nil
}

// GetExpiringDocuments retrieves documents expiring within the specified days
func (a *OwnerRepositoryAdapter) GetExpiringDocuments(ctx context.Context, tenantID domain.ID, days int) ([]ownerDomain.Document, error) {
	// TODO: Implement based on available interface methods
	return nil, nil
}

// LinkUserByEmail is not supported by the underlying legacy interface — this adapter
// is only used in contexts where the backfill path is unreachable.
func (a *OwnerRepositoryAdapter) LinkUserByEmail(ctx context.Context, tenantID, userID domain.ID, email string) (int, error) {
	return 0, nil
}
