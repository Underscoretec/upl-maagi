package services

import (
	"context"
	"fmt"
	"strings"
	"time"

	"maagi/internal/modules/tax/application/interfaces"
	"maagi/internal/modules/tax/domain"
	"maagi/internal/modules/tax/infrastructure/repositories"
	"maagi/internal/shared/application/persistence"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/outbox"
)

// PropertyTaxAccountService provides operations for property tax account management.
// Persistence-driver-agnostic: it depends on the ctx-only repository interface and
// the persistence.TxManager unit-of-work port (no *gorm.DB / pgx.Tx), matching the
// documents + tenant module template.
type PropertyTaxAccountService struct {
	repo        interfaces.PropertyTaxAccountRepository
	repoImpl    *repositories.SqlcPropertyTaxAccountRepository // For DecryptAccountNumber
	eventBus    sharedDomain.EventBus
	tx          persistence.TxManager
	outboxStore *outbox.OutboxStore
	owners      interfaces.DeclarationFeeReader // optional: derives the taxpayer type from the owner's type
	// tenantCountry gives an account created without a jurisdiction the agency's country.
	tenantCountry TenantCountryResolver
}

// TenantCountryResolver returns the tenant's ISO country code ("" when it is not set).
type TenantCountryResolver func(ctx context.Context, tenantID sharedDomain.ID) string

// tenantCurrency returns the currency of the agency's country from its pack ("" when the country or its
// currency is unknown: no other country's currency is assumed).
func tenantCurrency(ctx context.Context, r TenantCountryResolver, tenantID sharedDomain.ID) string {
	if r == nil {
		return ""
	}
	cur, _ := domain.CountryCurrency(r(ctx, tenantID))
	return cur
}

// SetTenantCountry supplies the lookup that gives an account created without a jurisdiction the agency's
// country. Without it, such an account is refused (tax.country_unknown).
func (s *PropertyTaxAccountService) SetTenantCountry(r TenantCountryResolver) {
	s.tenantCountry = r
}

// SetOwnerTypeReader supplies the reader that derives a new profile's taxpayer type from the owner's
// type. Without it the type of a new profile stays unknown unless the request gives one.
func (s *PropertyTaxAccountService) SetOwnerTypeReader(r interfaces.DeclarationFeeReader) {
	s.owners = r
}

// addOwnerNames puts each owner's name, title and type on the responses so screens name owners with
// their title without loading every owner. A failed lookup leaves the names out; it never fails the read.
func (s *PropertyTaxAccountService) addOwnerNames(ctx context.Context, tenantID sharedDomain.ID, accounts []*PropertyTaxAccountResponse) {
	if s.owners == nil || len(accounts) == 0 {
		return
	}
	ids := make([]sharedDomain.ID, 0, len(accounts))
	for _, a := range accounts {
		ids = append(ids, a.OwnerID)
	}
	names, err := s.owners.OwnerNames(ctx, tenantID, ids)
	if err != nil {
		return
	}
	for _, a := range accounts {
		if n, ok := names[a.OwnerID]; ok {
			a.OwnerName, a.OwnerSalutation, a.OwnerType = n.Name, n.Salutation, n.OwnerType
		}
	}
}

// ownerType returns the owner's type ("" when it cannot be read: an unknown legal identity never blocks).
func (s *PropertyTaxAccountService) ownerType(ctx context.Context, tenantID, ownerID sharedDomain.ID) string {
	if s.owners == nil {
		return ""
	}
	ownerType, err := s.owners.OwnerType(ctx, tenantID, ownerID)
	if err != nil {
		return ""
	}
	return ownerType
}

// setTaxpayerProfile applies the taxpayer fields of a request, checked against the taxpayer categories of
// the account's country in force today and the owner's legal identity (a legal entity cannot have a
// category the pack reserves for natural persons).
func (s *PropertyTaxAccountService) setTaxpayerProfile(ctx context.Context, tenantID sharedDomain.ID, account *domain.PropertyTaxAccount,
	taxpayerType *domain.TaxpayerType, regime, subcategory *string, userID sharedDomain.ID) error {
	if taxpayerType == nil && regime == nil && subcategory == nil {
		return nil
	}
	cats := domain.TaxpayerCategoriesFor(account.JurisdictionCode, time.Now())
	if err := s.checkSubcategoryLegalForm(ctx, tenantID, cats, account, taxpayerType, subcategory); err != nil {
		return err
	}
	return account.SetTaxpayerProfile(cats, s.ownerType(ctx, tenantID, account.OwnerID), taxpayerType, regime, subcategory, userID)
}

// checkSubcategoryLegalForm refuses a subcategory the pack limits to other legal forms than the owner's
// (an SCI kind needs an owner whose legal form is sci). Without an owner reader nothing is checked.
func (s *PropertyTaxAccountService) checkSubcategoryLegalForm(ctx context.Context, tenantID sharedDomain.ID, cats domain.TaxpayerCategories,
	account *domain.PropertyTaxAccount, taxpayerType *domain.TaxpayerType, subcategory *string) error {
	if s.owners == nil || subcategory == nil || *subcategory == "" {
		return nil
	}
	category := account.TaxpayerType
	if taxpayerType != nil {
		category = *taxpayerType
	}
	c, ok := cats.Find(category)
	if !ok {
		return nil
	}
	sub, ok := c.Subcategory(*subcategory)
	if !ok || len(sub.LegalForms) == 0 {
		return nil
	}
	legalForm, err := s.owners.OwnerLegalForm(ctx, tenantID, account.OwnerID)
	if err != nil {
		return err
	}
	if !sub.AllowsLegalForm(legalForm) {
		return domain.NewFiscalError(domain.ErrCodeSubcategoryLegalForm, "this subcategory is for owners whose legal form is "+strings.Join(sub.LegalForms, ", "))
	}
	return nil
}

// feeScaleFor returns the fee scale of the country's newest rule set that has one (nil when none).
func feeScaleFor(countryCode string) *domain.FeeScale {
	for _, rs := range domain.GetCountryRuleSets(countryCode) {
		if rs.FeeScale != nil {
			return rs.FeeScale
		}
	}
	return nil
}

// applyFeeOverride sets or clears the owner's fee policy override from a request ("inherit" or empty
// clears it).
func applyFeeOverride(account *domain.PropertyTaxAccount, policy *string, percent *int, userID sharedDomain.ID) error {
	if policy == nil && percent == nil {
		return nil
	}
	if policy == nil || *policy == "" || *policy == "inherit" {
		if policy == nil {
			return domain.NewFiscalError(domain.ErrCodeInvalidFeePolicy, "a discount percent needs a policy")
		}
		return account.SetDeclarationFeeOverride(nil, nil, userID)
	}
	pct := 0
	if percent != nil {
		pct = *percent
	}
	p := domain.FeePolicy{Kind: domain.FeePolicyKind(*policy), DiscountPercent: pct}
	return account.SetDeclarationFeeOverride(&p, feeScaleFor(account.JurisdictionCode), userID)
}

// NewPropertyTaxAccountService creates a new property tax account service. The
// sqlc/pgx repository and the pgx-backed TxManager are supplied by the bootstrap
// (both over the dedicated RLS-fenced pilot pool).
func NewPropertyTaxAccountService(
	repo *repositories.SqlcPropertyTaxAccountRepository,
	tx persistence.TxManager,
	eventBus sharedDomain.EventBus,
	outboxStore *outbox.OutboxStore,
) *PropertyTaxAccountService {
	return &PropertyTaxAccountService{
		repo:        repo,
		repoImpl:    repo,
		eventBus:    eventBus,
		tx:          tx,
		outboxStore: outboxStore,
	}
}

// CreateAccount creates a new property tax account
func (s *PropertyTaxAccountService) CreateAccount(
	ctx context.Context,
	req CreatePropertyTaxAccountRequest,
	userID, tenantID sharedDomain.ID,
) (*PropertyTaxAccountResponse, error) {
	if tenantID.IsEmpty() {
		return nil, fmt.Errorf("tenant ID is required for multi-tenant operation")
	}

	// The account is in the requested country, else the agency's; nothing defaults to another country.
	jurisdictionCode := strings.ToUpper(strings.TrimSpace(req.JurisdictionCode))
	if jurisdictionCode == "" && s.tenantCountry != nil {
		jurisdictionCode = strings.ToUpper(s.tenantCountry(ctx, tenantID))
	}
	if jurisdictionCode == "" {
		return nil, domain.NewFiscalError(domain.ErrCodeCountryUnknown, "the agency's country is not set")
	}

	// Check for existing account for this owner in this jurisdiction

	existing, _ := s.repo.GetByOwnerAndJurisdiction(ctx, tenantID, req.OwnerID, jurisdictionCode)
	if existing != nil {
		return nil, fmt.Errorf("property tax account already exists for this owner in jurisdiction %s", jurisdictionCode)
	}

	// Create new account
	account, err := domain.NewPropertyTaxAccount(tenantID, req.OwnerID, userID, jurisdictionCode, req.OwnerCode)
	if err != nil {
		return nil, fmt.Errorf("failed to create property tax account: %w", err)
	}

	// Set optional fields
	if req.RegistrationDate != nil {
		account.RegistrationDate = req.RegistrationDate
	}
	if req.CurrentManagementType != nil {
		account.CurrentManagementType = *req.CurrentManagementType
	}

	if req.TaxpayerType == nil && s.owners != nil {
		// The classification is pre-filled from the owner's legal identity, as the country's categories
		// say; the agency can change it.
		if ot, oerr := s.owners.OwnerType(ctx, tenantID, req.OwnerID); oerr == nil {
			account.PrefillClassification(domain.TaxpayerCategoriesFor(account.JurisdictionCode, time.Now()).DefaultFor(ot))
		}
	}
	if err := s.setTaxpayerProfile(ctx, tenantID, account, req.TaxpayerType, req.TaxRegime, req.TaxpayerSubcategory, userID); err != nil {
		return nil, err
	}
	if err := applyFeeOverride(account, req.DeclarationFeePolicy, req.DeclarationFeeDiscountPercent, userID); err != nil {
		return nil, err
	}
	if req.Origin != "" {
		account.Origin = req.Origin
	}

	// Set account number if provided (will be encrypted by repository)
	if req.AccountNumber != nil && *req.AccountNumber != "" {
		account.SetAccountNumber(*req.AccountNumber, userID)
	}

	// Save in transaction with events
	err = s.tx.WithinTenantTx(ctx, tenantID.String(), func(ctx context.Context) error {
		if err := s.repo.Create(ctx, account); err != nil {
			return err
		}

		// Save domain events to outbox
		if s.outboxStore != nil {
			for _, event := range account.GetEvents() {
				if err := s.outboxStore.SaveEventCtx(ctx, event); err != nil {
					return fmt.Errorf("failed to save event to outbox: %w", err)
				}
			}
		}
		account.ClearEvents()

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("transaction failed: %w", err)
	}

	return MapPropertyTaxAccountToResponse(account), nil
}

// GetAccount retrieves a property tax account by ID (masked response)
func (s *PropertyTaxAccountService) GetAccount(
	ctx context.Context,
	accountID, tenantID sharedDomain.ID,
) (*PropertyTaxAccountResponse, error) {
	account, err := s.repo.GetByID(ctx, tenantID, accountID)
	if err != nil {
		return nil, fmt.Errorf("failed to get property tax account: %w", err)
	}

	// Need to decrypt to get last 4 for masking
	if account.HasAccountNumber() {
		if err := s.repoImpl.DecryptAccountNumber(account); err != nil {
			// Log error but don't fail - just won't show last4
			account.AccountNumber = ""
		}
	}

	resp := MapPropertyTaxAccountToResponse(account)
	s.addOwnerNames(ctx, tenantID, []*PropertyTaxAccountResponse{resp})
	return resp, nil
}

// GetAccountFull retrieves a property tax account with full unmasked data
// This should only be called when the user has permission and access is audited
func (s *PropertyTaxAccountService) GetAccountFull(
	ctx context.Context,
	accountID, tenantID, accessedBy sharedDomain.ID,
	accessReason string,
) (*PropertyTaxAccountFullResponse, error) {
	account, err := s.repo.GetByID(ctx, tenantID, accountID)
	if err != nil {
		return nil, fmt.Errorf("failed to get property tax account: %w", err)
	}

	// Decrypt account number for full response
	if account.HasAccountNumber() {
		if err := s.repoImpl.DecryptAccountNumber(account); err != nil {
			return nil, fmt.Errorf("failed to decrypt account number: %w", err)
		}
	}

	// Create audit event for sensitive data access
	event := domain.NewPropertyTaxAccountNumberAccessedEvent(
		account.ID, account.OwnerID, tenantID, accessedBy, accessReason,
	)

	// Save audit event
	if s.outboxStore != nil {
		if err := s.tx.WithinTenantTx(ctx, tenantID.String(), func(ctx context.Context) error {
			return s.outboxStore.SaveEventCtx(ctx, event)
		}); err != nil {
			// Log but don't fail the request
			fmt.Printf("warning: failed to save audit event: %v\n", err)
		}
	}

	return MapPropertyTaxAccountToFullResponse(account), nil
}

// UpdateAccount updates a property tax account
func (s *PropertyTaxAccountService) UpdateAccount(
	ctx context.Context,
	accountID, tenantID, userID sharedDomain.ID,
	req UpdatePropertyTaxAccountRequest,
) (*PropertyTaxAccountResponse, error) {
	account, err := s.repo.GetByID(ctx, tenantID, accountID)
	if err != nil {
		return nil, fmt.Errorf("failed to get property tax account: %w", err)
	}

	jurisdictionCode := ""
	if req.JurisdictionCode != nil {
		jurisdictionCode = *req.JurisdictionCode
	}

	if err := account.Update(jurisdictionCode, req.RegistrationDate, req.CurrentManagementType, userID); err != nil {
		return nil, fmt.Errorf("failed to update property tax account: %w", err)
	}
	if err := s.setTaxpayerProfile(ctx, tenantID, account, req.TaxpayerType, req.TaxRegime, req.TaxpayerSubcategory, userID); err != nil {
		return nil, err
	}
	if err := applyFeeOverride(account, req.DeclarationFeePolicy, req.DeclarationFeeDiscountPercent, userID); err != nil {
		return nil, err
	}

	// Save in transaction with events
	err = s.tx.WithinTenantTx(ctx, tenantID.String(), func(ctx context.Context) error {
		if err := s.repo.Update(ctx, account); err != nil {
			return err
		}

		// Save domain events to outbox
		if s.outboxStore != nil {
			for _, event := range account.GetEvents() {
				if err := s.outboxStore.SaveEventCtx(ctx, event); err != nil {
					return fmt.Errorf("failed to save event to outbox: %w", err)
				}
			}
		}
		account.ClearEvents()

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("transaction failed: %w", err)
	}

	// Get updated account for response with last4
	return s.GetAccount(ctx, accountID, tenantID)
}

// SetAccountNumber sets or updates the account number (encrypted)
func (s *PropertyTaxAccountService) SetAccountNumber(
	ctx context.Context,
	accountID, tenantID, userID sharedDomain.ID,
	req SetAccountNumberRequest,
) (*PropertyTaxAccountResponse, error) {
	account, err := s.repo.GetByID(ctx, tenantID, accountID)
	if err != nil {
		return nil, fmt.Errorf("failed to get property tax account: %w", err)
	}

	account.SetAccountNumber(req.AccountNumber, userID)

	if err := s.repo.Update(ctx, account); err != nil {
		return nil, fmt.Errorf("failed to update account number: %w", err)
	}

	// Get updated account for response with last4
	return s.GetAccount(ctx, accountID, tenantID)
}

// ownerProfileInAgencyCountry returns the owner's tax profile in the agency's country, creating it (category
// pre-filled from the owner) when create is true and it is missing; nil when missing and create is false.
func (s *PropertyTaxAccountService) ownerProfileInAgencyCountry(ctx context.Context, tenantID, userID, ownerID sharedDomain.ID, create bool) (*domain.PropertyTaxAccount, error) {
	jurisdiction := ""
	if s.tenantCountry != nil {
		jurisdiction = strings.ToUpper(s.tenantCountry(ctx, tenantID))
	}
	if jurisdiction == "" {
		return nil, domain.NewFiscalError(domain.ErrCodeCountryUnknown, "the agency's country is not set")
	}
	existing, err := s.repo.GetByOwnerAndJurisdiction(ctx, tenantID, ownerID, jurisdiction)
	if err != nil {
		return nil, fmt.Errorf("find the owner's tax profile: %w", err)
	}
	if existing != nil || !create {
		return existing, nil
	}
	if _, err := s.CreateAccount(ctx, CreatePropertyTaxAccountRequest{OwnerID: ownerID, JurisdictionCode: jurisdiction}, userID, tenantID); err != nil {
		return nil, err
	}
	return s.repo.GetByOwnerAndJurisdiction(ctx, tenantID, ownerID, jurisdiction)
}

// SetOwnerTaxSubcategory sets the taxpayer subcategory of the owner's tax profile in the agency's country
// (Côte d'Ivoire: the kind of SCI), creating the profile when missing; the country's rules check it (the
// category's subcategories, the legal forms a subcategory needs). The subcategory is a code or one of its
// labels (imports). An empty subcategory clears it.
func (s *PropertyTaxAccountService) SetOwnerTaxSubcategory(ctx context.Context, tenantID, userID, ownerID sharedDomain.ID, subcategory string) error {
	account, err := s.ownerProfileInAgencyCountry(ctx, tenantID, userID, ownerID, subcategory != "")
	if err != nil || account == nil {
		return err
	}
	if code := domain.TaxpayerCategoriesFor(account.JurisdictionCode, time.Now()).SubcategoryCode(subcategory); code != "" {
		subcategory = code
	}
	if err := s.setTaxpayerProfile(ctx, tenantID, account, nil, nil, &subcategory, userID); err != nil {
		return err
	}
	if err := s.repo.Update(ctx, account); err != nil {
		return fmt.Errorf("update the owner's taxpayer subcategory: %w", err)
	}
	return nil
}

// SetOwnerTaxNumber writes an owner's tax number to its tax profile in the agency's country, the owner's
// only tax identity (owner and renter onboarding redesign §3.3): the profile is created when the owner has
// none there (category pre-filled from the owner), else its number is replaced. An empty number clears it.
func (s *PropertyTaxAccountService) SetOwnerTaxNumber(ctx context.Context, tenantID, userID, ownerID sharedDomain.ID, taxNumber string) error {
	jurisdiction := ""
	if s.tenantCountry != nil {
		jurisdiction = strings.ToUpper(s.tenantCountry(ctx, tenantID))
	}
	if jurisdiction == "" {
		return domain.NewFiscalError(domain.ErrCodeCountryUnknown, "the agency's country is not set")
	}
	existing, err := s.repo.GetByOwnerAndJurisdiction(ctx, tenantID, ownerID, jurisdiction)
	if err != nil {
		return fmt.Errorf("find the owner's tax profile: %w", err)
	}
	if existing == nil {
		if taxNumber == "" {
			return nil
		}
		number := taxNumber
		_, err := s.CreateAccount(ctx, CreatePropertyTaxAccountRequest{OwnerID: ownerID, JurisdictionCode: jurisdiction, AccountNumber: &number}, userID, tenantID)
		return err
	}
	if taxNumber == "" {
		existing.ClearAccountNumber(userID)
	} else {
		existing.SetAccountNumber(taxNumber, userID)
	}
	if err := s.repo.Update(ctx, existing); err != nil {
		return fmt.Errorf("update the owner's tax number: %w", err)
	}
	return nil
}

// ListByOwner lists all property tax accounts for an owner
func (s *PropertyTaxAccountService) ListByOwner(
	ctx context.Context,
	ownerID, tenantID sharedDomain.ID,
) ([]*PropertyTaxAccountResponse, error) {
	accounts, err := s.repo.ListByOwner(ctx, tenantID, ownerID)
	if err != nil {
		return nil, fmt.Errorf("failed to list property tax accounts: %w", err)
	}

	// Decrypt for last4 display
	for _, account := range accounts {
		if account.HasAccountNumber() {
			_ = s.repoImpl.DecryptAccountNumber(account)
		}
	}

	resp := MapPropertyTaxAccountsToResponse(accounts)
	s.addOwnerNames(ctx, tenantID, resp)
	return resp, nil
}

// ListByTenant lists all property tax accounts for a tenant with pagination
func (s *PropertyTaxAccountService) ListByTenant(
	ctx context.Context,
	tenantID sharedDomain.ID,
	search string,
	offset, limit int,
) (*PropertyTaxAccountListResponse, error) {
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	accounts, total, err := s.repo.ListByTenant(ctx, tenantID, search, offset, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to list property tax accounts: %w", err)
	}

	// Decrypt for last4 display
	for _, account := range accounts {
		if account.HasAccountNumber() {
			_ = s.repoImpl.DecryptAccountNumber(account)
		}
	}

	resp := MapPropertyTaxAccountsToResponse(accounts)
	s.addOwnerNames(ctx, tenantID, resp)
	return &PropertyTaxAccountListResponse{
		Accounts: resp,
		Total:    total,
		Offset:   offset,
		Limit:    limit,
		HasMore:  int64(offset+len(accounts)) < total,
	}, nil
}

// EnsureTaxpayerProfile returns the owner's taxpayer profile in the country, creating it when there is
// none (the classification is pre-filled from the owner, as for any new profile).
func (s *PropertyTaxAccountService) EnsureTaxpayerProfile(ctx context.Context, tenantID, ownerID sharedDomain.ID, countryCode string, userID sharedDomain.ID) (sharedDomain.ID, error) {
	existing, err := s.repo.GetByOwnerAndJurisdiction(ctx, tenantID, ownerID, countryCode)
	if err != nil {
		return sharedDomain.ID{}, err
	}
	if existing != nil {
		return existing.ID, nil
	}
	created, err := s.CreateAccount(ctx, CreatePropertyTaxAccountRequest{OwnerID: ownerID, JurisdictionCode: countryCode}, userID, tenantID)
	if err != nil {
		return sharedDomain.ID{}, err
	}
	return created.ID, nil
}

// GetOrCreateByOwnerCode looks up or creates a property tax account by owner code
// Used by import processor for linking tax data to owners
func (s *PropertyTaxAccountService) GetOrCreateByOwnerCode(
	ctx context.Context,
	req LookupOrCreateRequest,
	userID, tenantID sharedDomain.ID,
) (*PropertyTaxAccountResponse, bool, error) {
	// Try to find existing account by owner code
	existing, err := s.repo.GetByOwnerCode(ctx, tenantID, req.OwnerCode)
	if err != nil {
		return nil, false, fmt.Errorf("failed to lookup property tax account: %w", err)
	}

	if existing != nil {
		// Found existing - decrypt for last4 display
		if existing.HasAccountNumber() {
			_ = s.repoImpl.DecryptAccountNumber(existing)
		}
		return MapPropertyTaxAccountToResponse(existing), false, nil
	}

	// Not found - need to create
	if req.OwnerID == nil || req.OwnerID.IsEmpty() {
		return nil, false, fmt.Errorf("owner_id is required when creating a new property tax account")
	}

	// An empty jurisdiction is the agency's country (CreateAccount resolves it).
	jurisdictionCode := req.JurisdictionCode

	// Default to agency-managed for imports
	var managementType *domain.ManagementType
	if req.CurrentManagementType != nil {
		managementType = req.CurrentManagementType
	} else {
		agencyManaged := domain.ManagementTypeAgency
		managementType = &agencyManaged
	}

	ownerCode := req.OwnerCode
	createReq := CreatePropertyTaxAccountRequest{
		OwnerID:               *req.OwnerID,
		OwnerCode:             &ownerCode,
		JurisdictionCode:      jurisdictionCode,
		CurrentManagementType: managementType,
		Origin:                domain.ProfileOriginImport,
	}

	response, err := s.CreateAccount(ctx, createReq, userID, tenantID)
	if err != nil {
		return nil, false, err
	}

	return response, true, nil
}

// DeleteAccount deletes a property tax account
func (s *PropertyTaxAccountService) DeleteAccount(
	ctx context.Context,
	accountID, tenantID sharedDomain.ID,
) error {
	return s.repo.Delete(ctx, tenantID, accountID)
}

// SuspendAccount suspends a property tax account
func (s *PropertyTaxAccountService) SuspendAccount(
	ctx context.Context,
	accountID, tenantID, userID sharedDomain.ID,
) (*PropertyTaxAccountResponse, error) {
	account, err := s.repo.GetByID(ctx, tenantID, accountID)
	if err != nil {
		return nil, fmt.Errorf("failed to get property tax account: %w", err)
	}

	if err := account.Suspend(userID); err != nil {
		return nil, err
	}

	if err := s.repo.Update(ctx, account); err != nil {
		return nil, fmt.Errorf("failed to suspend property tax account: %w", err)
	}

	return s.GetAccount(ctx, accountID, tenantID)
}

// ActivateAccount activates a property tax account
func (s *PropertyTaxAccountService) ActivateAccount(
	ctx context.Context,
	accountID, tenantID, userID sharedDomain.ID,
) (*PropertyTaxAccountResponse, error) {
	account, err := s.repo.GetByID(ctx, tenantID, accountID)
	if err != nil {
		return nil, fmt.Errorf("failed to get property tax account: %w", err)
	}

	if err := account.Activate(userID); err != nil {
		return nil, err
	}

	if err := s.repo.Update(ctx, account); err != nil {
		return nil, fmt.Errorf("failed to activate property tax account: %w", err)
	}

	return s.GetAccount(ctx, accountID, tenantID)
}

// CloseAccount closes a property tax account
func (s *PropertyTaxAccountService) CloseAccount(
	ctx context.Context,
	accountID, tenantID, userID sharedDomain.ID,
) (*PropertyTaxAccountResponse, error) {
	account, err := s.repo.GetByID(ctx, tenantID, accountID)
	if err != nil {
		return nil, fmt.Errorf("failed to get property tax account: %w", err)
	}

	if err := account.Close(userID); err != nil {
		return nil, err
	}

	if err := s.repo.Update(ctx, account); err != nil {
		return nil, fmt.Errorf("failed to close property tax account: %w", err)
	}

	return s.GetAccount(ctx, accountID, tenantID)
}
