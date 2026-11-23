package services

import (
	"context"
	"fmt"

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

	// Check for existing account for this owner in this jurisdiction
	jurisdictionCode := req.JurisdictionCode
	if jurisdictionCode == "" {
		jurisdictionCode = "CI"
	}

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

	return MapPropertyTaxAccountToResponse(account), nil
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

	return MapPropertyTaxAccountsToResponse(accounts), nil
}

// ListByTenant lists all property tax accounts for a tenant with pagination
func (s *PropertyTaxAccountService) ListByTenant(
	ctx context.Context,
	tenantID sharedDomain.ID,
	offset, limit int,
) (*PropertyTaxAccountListResponse, error) {
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	accounts, total, err := s.repo.ListByTenant(ctx, tenantID, offset, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to list property tax accounts: %w", err)
	}

	// Decrypt for last4 display
	for _, account := range accounts {
		if account.HasAccountNumber() {
			_ = s.repoImpl.DecryptAccountNumber(account)
		}
	}

	return &PropertyTaxAccountListResponse{
		Accounts: MapPropertyTaxAccountsToResponse(accounts),
		Total:    total,
		Offset:   offset,
		Limit:    limit,
		HasMore:  int64(offset+len(accounts)) < total,
	}, nil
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

	jurisdictionCode := req.JurisdictionCode
	if jurisdictionCode == "" {
		jurisdictionCode = "CI"
	}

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
