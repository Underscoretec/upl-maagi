package services

import (
	"context"
	"errors"
	"fmt"
	"strings"

	ownerDomain "maagi/internal/modules/owner/domain"
	reportingServices "maagi/internal/modules/reporting/application/services"
	"maagi/internal/shared/domain"
)

// PropertyActivityReader reports how many of an owner's properties are still
// active, sourced from the property module (the authoritative owner of property
// lifecycle). It exists because the owner-local ownership flag
// (owner.property_owners.is_active) is NOT cleared when a property is
// soft-deleted — deletion only flips the property's status to Inactive in the
// property module — so counting ownership rows over-counts and would wedge
// DeleteOwner forever once an owner has ever owned a since-deleted property.
type PropertyActivityReader interface {
	CountActivePropertiesForOwner(ctx context.Context, tenantID, ownerID domain.ID) (int, error)
}

// OwnerService provides business logic for owner operations
type OwnerService struct {
	ownerRepo              ownerDomain.OwnerRepository
	ownerCodeService       *OwnerCodeService
	kpiTracker             *reportingServices.KPITrackerService
	propertyActivityReader PropertyActivityReader
	quotaChecker           QuotaChecker
	// auditRepo ownerDomain.AuditRepository // TODO: Implement when audit system is ready
}

// QuotaChecker enforces the tenant's subscription-plan owner count quota at
// create. Driver-free port satisfied by an adapter over the shared
// EntitlementService (wired in bootstrap). Optional / nil-safe — unset = not gated.
type QuotaChecker interface {
	WithinQuota(ctx context.Context, tenantID domain.ID, quotaKey string, currentCount int64) (ok bool, err error)
}

// SetQuotaChecker wires the subscription-plan quota enforcer. Optional; nil-safe.
func (s *OwnerService) SetQuotaChecker(q QuotaChecker) {
	s.quotaChecker = q
}

// SetPropertyActivityReader wires the cross-module property-liveness reader used
// by DeleteOwner. Optional — when unset, DeleteOwner falls back to counting
// owner-local ownership rows (the pre-fix behaviour).
func (s *OwnerService) SetPropertyActivityReader(r PropertyActivityReader) {
	s.propertyActivityReader = r
}

// NewOwnerService creates a new owner service
func NewOwnerService(ownerRepo ownerDomain.OwnerRepository, kpiTracker *reportingServices.KPITrackerService) *OwnerService {
	return &OwnerService{
		ownerRepo:        ownerRepo,
		ownerCodeService: NewOwnerCodeService(ownerRepo),
		kpiTracker:       kpiTracker,
	}
}

// NewOwnerServiceWithCodeService creates a new owner service with an explicit code service
func NewOwnerServiceWithCodeService(ownerRepo ownerDomain.OwnerRepository, ownerCodeService *OwnerCodeService, kpiTracker *reportingServices.KPITrackerService) *OwnerService {
	return &OwnerService{
		ownerRepo:        ownerRepo,
		ownerCodeService: ownerCodeService,
		kpiTracker:       kpiTracker,
	}
}

// CreateOwner creates a new owner with business rule validation
func (s *OwnerService) CreateOwner(ctx context.Context, owner *ownerDomain.Owner) error {
	// Validate domain rules
	if err := owner.Validate(); err != nil {
		return fmt.Errorf("validation failed: %w: %w", ownerDomain.ErrInvalidOwner, err)
	}

	// Enforce the tenant's subscription-plan owner cap before creating. List with
	// a minimal page returns the tenant's total; reject at/over the cap. Nil-safe.
	if s.quotaChecker != nil {
		page, err := s.ownerRepo.List(ctx, owner.TenantID, ownerDomain.OwnerFilters{Page: 1, Limit: 1})
		if err != nil {
			return fmt.Errorf("failed to count owners for quota check: %w", err)
		}
		ok, err := s.quotaChecker.WithinQuota(ctx, owner.TenantID, "owners", page.Total)
		if err != nil {
			return fmt.Errorf("failed to check owner quota: %w", err)
		}
		if !ok {
			return ownerDomain.ErrQuotaExceeded
		}
	}

	// Check for duplicate using name-based uniqueness within tenant
	// Rule: email + name combination must be unique
	// - For individuals: email + first_name + last_name
	// - For companies/joint_tenancy: email + company_name
	existing, err := s.ownerRepo.GetByEmail(ctx, owner.TenantID, owner.Email)
	if err == nil && existing != nil {
		// Check if this is a true duplicate (same email + same identifying name)
		if s.isSameOwnerIdentity(existing, owner) {
			return errors.New("owner with this email and name already exists")
		}
		// Same email but different name - allow creation (different person/entity)
	}

	// Generate owner code if not provided
	if owner.OwnerCode == nil || *owner.OwnerCode == "" {
		if s.ownerCodeService != nil {
			code, err := s.ownerCodeService.GenerateOwnerCode(ctx, owner.TenantID)
			if err != nil {
				return fmt.Errorf("failed to generate owner code: %w", err)
			}
			owner.OwnerCode = &code
			version := 1
			owner.OwnerCodeVersion = &version
		}
	} else {
		// Validate and normalize the provided code
		if s.ownerCodeService != nil {
			normalized := s.ownerCodeService.NormalizeOwnerCode(*owner.OwnerCode)
			if err := s.ownerCodeService.ValidateOwnerCode(normalized); err != nil {
				return fmt.Errorf("invalid owner code: %w", err)
			}
			// Check for duplicate code
			exists, err := s.ownerRepo.OwnerCodeExists(ctx, owner.TenantID, normalized)
			if err != nil {
				return fmt.Errorf("failed to check owner code: %w", err)
			}
			if exists {
				return errors.New("owner with this code already exists")
			}
			owner.OwnerCode = &normalized
			version := 1
			owner.OwnerCodeVersion = &version
		}
	}

	// Create the owner
	if err := s.ownerRepo.Create(ctx, owner); err != nil {
		return fmt.Errorf("failed to create owner: %w", err)
	}

	// Track KPI change for real-time dashboard updates
	if s.kpiTracker != nil {
		if err := s.kpiTracker.TrackOwnerCount(ctx, owner.TenantID, "owner_created"); err != nil {
			// Log error but don't fail the operation
			// TODO: Add proper logging when logger is available
		}
	}

	// TODO: Log audit trail when audit system is implemented
	// s.auditRepo.LogAction(ctx, &domain.AuditLog{...})

	return nil
}

// GetOwner retrieves an owner by ID
func (s *OwnerService) GetOwner(ctx context.Context, tenantID, ownerID domain.ID) (*ownerDomain.Owner, error) {
	owner, err := s.ownerRepo.GetByID(ctx, tenantID, ownerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get owner: %w", err)
	}

	return owner, nil
}

// GetOwnerByCode retrieves an owner by their owner code
func (s *OwnerService) GetOwnerByCode(ctx context.Context, tenantID domain.ID, ownerCode string) (*ownerDomain.Owner, error) {
	if ownerCode == "" {
		return nil, errors.New("owner code is required")
	}

	// Normalize the code
	if s.ownerCodeService != nil {
		ownerCode = s.ownerCodeService.NormalizeOwnerCode(ownerCode)
	}

	owner, err := s.ownerRepo.GetByOwnerCode(ctx, tenantID, ownerCode)
	if err != nil {
		return nil, fmt.Errorf("failed to get owner by code: %w", err)
	}

	return owner, nil
}

// GetOwnerByEmail retrieves an owner by their email
func (s *OwnerService) GetOwnerByEmail(ctx context.Context, tenantID domain.ID, email string) (*ownerDomain.Owner, error) {
	if email == "" {
		return nil, errors.New("email is required")
	}

	owner, err := s.ownerRepo.GetByEmail(ctx, tenantID, email)
	if err != nil {
		return nil, fmt.Errorf("failed to get owner by email: %w", err)
	}

	return owner, nil
}

// GetOwnerCodeService returns the owner code service for external use
func (s *OwnerService) GetOwnerCodeService() *OwnerCodeService {
	return s.ownerCodeService
}

// GetOwnerWithRelations retrieves an owner with related data
func (s *OwnerService) GetOwnerWithRelations(ctx context.Context, tenantID, ownerID domain.ID, includeRelations []string) (*ownerDomain.Owner, error) {
	owner, err := s.ownerRepo.GetByID(ctx, tenantID, ownerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get owner: %w", err)
	}

	// Load related data based on requested relations
	for _, relation := range includeRelations {
		switch relation {
		case "bank_accounts":
			bankAccounts, err := s.ownerRepo.GetBankAccounts(ctx, tenantID, ownerID)
			if err != nil {
				return nil, fmt.Errorf("failed to load bank accounts: %w", err)
			}
			owner.BankAccounts = bankAccounts

		case "properties":
			properties, err := s.ownerRepo.GetPropertyOwnerships(ctx, tenantID, ownerID)
			if err != nil {
				return nil, fmt.Errorf("failed to load properties: %w", err)
			}
			owner.Properties = properties

		case "documents":
			documents, err := s.ownerRepo.GetDocuments(ctx, tenantID, ownerID, "")
			if err != nil {
				return nil, fmt.Errorf("failed to load documents: %w", err)
			}
			owner.Documents = documents

		case "insurances":
			insurances, err := s.ownerRepo.GetInsurances(ctx, tenantID, ownerID)
			if err != nil {
				return nil, fmt.Errorf("failed to load insurances: %w", err)
			}
			owner.Insurances = insurances
		}
	}

	return owner, nil
}

// UpdateOwner updates an existing owner
func (s *OwnerService) UpdateOwner(ctx context.Context, owner *ownerDomain.Owner) error {
	// Validate domain rules
	if err := owner.Validate(); err != nil {
		return fmt.Errorf("validation failed: %w: %w", ownerDomain.ErrInvalidOwner, err)
	}

	// Check if owner exists
	existing, err := s.ownerRepo.GetByID(ctx, owner.TenantID, owner.ID)
	if err != nil {
		return fmt.Errorf("owner not found: %w", err)
	}

	// Check for email conflicts (if email is being changed)
	// Use name-based uniqueness: email + name combination must be unique
	if existing.Email != owner.Email {
		emailOwner, err := s.ownerRepo.GetByEmail(ctx, owner.TenantID, owner.Email)
		if err == nil && emailOwner != nil && emailOwner.ID != owner.ID {
			// Check if this would create a true duplicate (same email + same name)
			if s.isSameOwnerIdentity(emailOwner, owner) {
				return errors.New("another owner with this email and name already exists")
			}
			// Same email but different name - allow update (different person/entity)
		}
	}

	// Update the owner
	if err := s.ownerRepo.Update(ctx, owner); err != nil {
		return fmt.Errorf("failed to update owner: %w", err)
	}

	// TODO: Log audit trail when audit system is implemented

	return nil
}

// ErrOwnerHasActiveProperties is returned by DeleteOwner when the owner still
// owns active properties. Callers (HTTP) should surface it as 409 Conflict, not
// 500 — it is an expected business-rule rejection, not a server error.
var ErrOwnerHasActiveProperties = errors.New("cannot delete owner with active properties")

// DeleteOwner soft deletes an owner
func (s *OwnerService) DeleteOwner(ctx context.Context, tenantID, ownerID domain.ID) error {
	// Check if owner exists
	_, err := s.ownerRepo.GetByID(ctx, tenantID, ownerID)
	if err != nil {
		return fmt.Errorf("owner not found: %w", err)
	}

	// Business rule: cannot delete an owner that still has active properties.
	// Prefer the property module's authoritative count (a soft-deleted property
	// is status Inactive there and must not count), since the owner-local
	// ownership flag is not cleared on property deletion. Fall back to the
	// ownership-row count only when the reader is unwired.
	activeProperties := 0
	if s.propertyActivityReader != nil {
		n, err := s.propertyActivityReader.CountActivePropertiesForOwner(ctx, tenantID, ownerID)
		if err != nil {
			return fmt.Errorf("failed to check properties: %w", err)
		}
		activeProperties = n
	} else {
		properties, err := s.ownerRepo.GetPropertyOwnerships(ctx, tenantID, ownerID)
		if err != nil {
			return fmt.Errorf("failed to check properties: %w", err)
		}
		for _, prop := range properties {
			if prop.IsActive() {
				activeProperties++
			}
		}
	}

	if activeProperties > 0 {
		return fmt.Errorf("%w: %d active properties", ErrOwnerHasActiveProperties, activeProperties)
	}

	// Soft delete the owner
	if err := s.ownerRepo.Delete(ctx, tenantID, ownerID); err != nil {
		return fmt.Errorf("failed to delete owner: %w", err)
	}

	// Track KPI change for real-time dashboard updates
	if s.kpiTracker != nil {
		if err := s.kpiTracker.TrackOwnerCount(ctx, tenantID, "owner_deleted"); err != nil {
			// Log error but don't fail the operation
			// TODO: Add proper logging when logger is available
		}
	}

	// TODO: Log audit trail when audit system is implemented

	return nil
}

// ListOwners retrieves a paginated list of owners
// OwnerSummary counts the agency's whole owner portfolio.
func (s *OwnerService) OwnerSummary(ctx context.Context, tenantID domain.ID) (*ownerDomain.OwnerSummary, error) {
	repo, ok := s.ownerRepo.(ownerDomain.OwnerDirectoryRepository)
	if !ok {
		return nil, fmt.Errorf("owner portfolio counts are not available")
	}
	return repo.Summary(ctx, tenantID)
}

func (s *OwnerService) ListOwners(ctx context.Context, tenantID domain.ID, filters ownerDomain.OwnerFilters) (*ownerDomain.PaginatedOwners, error) {
	// Set default values for pagination
	if filters.Page <= 0 {
		filters.Page = 1
	}
	if filters.Limit <= 0 {
		filters.Limit = 20
	}
	if filters.Limit > 500 {
		filters.Limit = 500 // Max limit for performance
	}

	// Set default sorting
	if filters.SortBy == "" {
		filters.SortBy = "created_at"
		filters.SortOrder = "desc"
	}
	if filters.SortOrder == "" {
		filters.SortOrder = "asc"
	}

	result, err := s.ownerRepo.List(ctx, tenantID, filters)
	if err != nil {
		return nil, fmt.Errorf("failed to list owners: %w", err)
	}

	return result, nil
}

// CreateBankAccount creates a new bank account for an owner
func (s *OwnerService) CreateBankAccount(ctx context.Context, bankAccount *ownerDomain.BankAccount) error {
	// Validate domain rules
	if err := bankAccount.Validate(); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	// Check if owner exists
	_, err := s.ownerRepo.GetByID(ctx, bankAccount.TenantID, bankAccount.OwnerID)
	if err != nil {
		return fmt.Errorf("owner not found: %w", err)
	}

	// Create the bank account
	if err := s.ownerRepo.CreateBankAccount(ctx, bankAccount); err != nil {
		return fmt.Errorf("failed to create bank account: %w", err)
	}

	// If this is set as default, ensure it's the only default account
	if bankAccount.IsDefault {
		if err := s.ownerRepo.SetPrimaryBankAccount(ctx, bankAccount.TenantID, bankAccount.OwnerID, bankAccount.ID); err != nil {
			return fmt.Errorf("failed to set as default: %w", err)
		}
	}

	return nil
}

// GetBankAccounts retrieves all bank accounts for an owner
func (s *OwnerService) GetBankAccounts(ctx context.Context, tenantID, ownerID domain.ID) ([]ownerDomain.BankAccount, error) {
	// Check if owner exists
	_, err := s.ownerRepo.GetByID(ctx, tenantID, ownerID)
	if err != nil {
		return nil, fmt.Errorf("owner not found: %w", err)
	}

	accounts, err := s.ownerRepo.GetBankAccounts(ctx, tenantID, ownerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get bank accounts: %w", err)
	}

	return accounts, nil
}

// SetPrimaryBankAccount sets a bank account as primary
func (s *OwnerService) SetPrimaryBankAccount(ctx context.Context, tenantID, ownerID, accountID domain.ID) error {
	// Check if owner exists
	_, err := s.ownerRepo.GetByID(ctx, tenantID, ownerID)
	if err != nil {
		return fmt.Errorf("owner not found: %w", err)
	}

	// Get bank accounts to verify the account exists
	accounts, err := s.ownerRepo.GetBankAccounts(ctx, tenantID, ownerID)
	if err != nil {
		return fmt.Errorf("failed to get bank accounts: %w", err)
	}

	// Verify account exists and belongs to owner
	found := false
	for _, account := range accounts {
		if account.ID == accountID {
			found = true
			break
		}
	}

	if !found {
		return errors.New("bank account not found or does not belong to owner")
	}

	// Set as primary
	if err := s.ownerRepo.SetPrimaryBankAccount(ctx, tenantID, ownerID, accountID); err != nil {
		return fmt.Errorf("failed to set primary bank account: %w", err)
	}

	return nil
}

// CreatePropertyOwnership creates a new property ownership relationship
func (s *OwnerService) CreatePropertyOwnership(ctx context.Context, propertyOwner *ownerDomain.PropertyOwner) error {
	// Validate domain rules
	if err := propertyOwner.Validate(); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	// Create the property ownership
	if err := s.ownerRepo.CreatePropertyOwnership(ctx, propertyOwner); err != nil {
		return fmt.Errorf("failed to create property ownership: %w", err)
	}

	return nil
}

// GetPropertyOwnerships retrieves all property ownerships for an owner
func (s *OwnerService) GetPropertyOwnerships(ctx context.Context, tenantID, ownerID domain.ID) ([]ownerDomain.PropertyOwner, error) {
	ownerships, err := s.ownerRepo.GetPropertyOwnerships(ctx, tenantID, ownerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get property ownerships: %w", err)
	}

	return ownerships, nil
}

// GetOwnersByProperty retrieves all owners for a specific property
func (s *OwnerService) GetOwnersByProperty(ctx context.Context, tenantID, propertyID domain.ID) ([]ownerDomain.Owner, error) {
	owners, err := s.ownerRepo.GetOwnersByProperty(ctx, tenantID, propertyID)
	if err != nil {
		return nil, fmt.Errorf("failed to get owners by property: %w", err)
	}

	return owners, nil
}

// CreateDocument creates a new document for an owner
func (s *OwnerService) CreateDocument(ctx context.Context, document *ownerDomain.Document) error {
	// Validate domain rules
	if err := document.Validate(); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	// Create the document
	if err := s.ownerRepo.CreateDocument(ctx, document); err != nil {
		return fmt.Errorf("failed to create document: %w", err)
	}

	return nil
}

// GetDocuments retrieves documents for an owner
func (s *OwnerService) GetDocuments(ctx context.Context, tenantID, ownerID domain.ID, documentType string) ([]ownerDomain.Document, error) {
	documents, err := s.ownerRepo.GetDocuments(ctx, tenantID, ownerID, documentType)
	if err != nil {
		return nil, fmt.Errorf("failed to get documents: %w", err)
	}

	return documents, nil
}

// GetExpiringDocuments retrieves documents expiring within the specified days
func (s *OwnerService) GetExpiringDocuments(ctx context.Context, tenantID domain.ID, days int) ([]ownerDomain.Document, error) {
	documents, err := s.ownerRepo.GetExpiringDocuments(ctx, tenantID, days)
	if err != nil {
		return nil, fmt.Errorf("failed to get expiring documents: %w", err)
	}

	return documents, nil
}

// GetExpiringInsurances retrieves insurance policies expiring within the specified days
func (s *OwnerService) GetExpiringInsurances(ctx context.Context, tenantID domain.ID, days int) ([]ownerDomain.Insurance, error) {
	insurances, err := s.ownerRepo.GetExpiringInsurances(ctx, tenantID, days)
	if err != nil {
		return nil, fmt.Errorf("failed to get expiring insurances: %w", err)
	}

	return insurances, nil
}

// ValidateOwnerBankAccountSetup ensures owner has proper bank account setup for payments
func (s *OwnerService) ValidateOwnerBankAccountSetup(ctx context.Context, tenantID, ownerID domain.ID) error {
	owner, err := s.ownerRepo.GetByID(ctx, tenantID, ownerID)
	if err != nil {
		return fmt.Errorf("owner not found: %w", err)
	}

	// Check if owner can receive payments
	if !owner.CanReceivePayments() {
		bankAccounts, _ := s.ownerRepo.GetBankAccounts(ctx, tenantID, ownerID)

		if len(bankAccounts) == 0 {
			return errors.New("owner has no bank accounts configured")
		}

		if owner.Status != "active" {
			return fmt.Errorf("owner status is '%s', must be 'active' to receive payments", owner.Status)
		}

		if owner.VerificationStatus != "verified" {
			return fmt.Errorf("owner verification status is '%s', must be 'verified' to receive payments", owner.VerificationStatus)
		}

		primaryAccount := owner.GetPrimaryBankAccount()
		if primaryAccount == nil {
			return errors.New("owner has no active primary bank account")
		}
	}

	return nil
}

// isSameOwnerIdentity checks if two owners have the same identity based on name
// For individual owners: first_name + last_name must match
// For an organisation: company_name must match
func (s *OwnerService) isSameOwnerIdentity(existing, new *ownerDomain.Owner) bool {
	// Normalize strings for comparison (case-insensitive, trimmed)
	normalizeStr := func(str string) string {
		return strings.ToLower(strings.TrimSpace(str))
	}

	// Determine if the new owner is individual or non-individual
	isIndividual := new.IsPerson()

	if isIndividual {
		// For individual owners: match on first_name + last_name
		return normalizeStr(existing.FirstName) == normalizeStr(new.FirstName) &&
			normalizeStr(existing.LastName) == normalizeStr(new.LastName)
	}

	// For an organisation: match on company_name
	return normalizeStr(existing.CompanyName) == normalizeStr(new.CompanyName)
}
