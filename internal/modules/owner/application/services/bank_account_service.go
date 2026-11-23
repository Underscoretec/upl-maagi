package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	"maagi/internal/modules/owner/application/interfaces"
	ownerDomain "maagi/internal/modules/owner/domain"
	"maagi/internal/shared/domain"
)

// DestinationSyncer is the optional collaborator that mirrors a newly-created
// bank account into financial.payment_destination so the same record appears
// on the OwnerDetailView → Payment Destinations tab AND in the Payment Center
// disbursement modal. Owner module is intentionally agnostic about the
// implementation — main.go injects one backed by the financial module's
// PaymentDestinationService once both modules' routes are registered.
type DestinationSyncer interface {
	SyncBankAccountToDestination(
		ctx context.Context,
		account *ownerDomain.OwnerFinancialAccount,
		ownerID, tenantID, userID domain.ID,
		ownerName string,
	) error
}

// BankAccountService handles bank account operations
// Uses OwnerFinancialAccount which maps to owner.owner_financial_accounts table
type BankAccountService struct {
	repo              interfaces.BankAccountRepository
	destinationSyncer DestinationSyncer // nil-safe; see SetDestinationSyncer
	ownerLookup       func(ctx context.Context, tenantID, ownerID domain.ID) (string, error)
}

// NewBankAccountService creates a new bank account service. The SetPrimary+Create
// unit-of-work now lives in the repository (CreateWithPrimary/UpdateWithPrimary),
// so the service holds no persistence driver.
func NewBankAccountService(repo interfaces.BankAccountRepository) *BankAccountService {
	return &BankAccountService{
		repo: repo,
	}
}

// SetDestinationSyncer wires the optional mirror that creates a matching
// financial.payment_destination row whenever a bank account is created.
// Safe to call after construction (main.go does this once the financial
// module has built its PaymentDestinationService).
func (s *BankAccountService) SetDestinationSyncer(syncer DestinationSyncer) {
	s.destinationSyncer = syncer
}

// SetOwnerLookup wires the optional closure used to resolve an owner's
// display name when building the destination snapshot. Nil-safe.
func (s *BankAccountService) SetOwnerLookup(fn func(ctx context.Context, tenantID, ownerID domain.ID) (string, error)) {
	s.ownerLookup = fn
}

// CreateBankAccount creates a new bank account for an owner
func (s *BankAccountService) CreateBankAccount(ctx context.Context, req CreateBankAccountRequest, ownerID, tenantID, userID domain.ID) (*BankAccountResponse, error) {
	// Validate required fields
	if req.AccountHolderName == "" {
		return nil, errors.New("account holder name is required")
	}
	if req.BankName == "" {
		return nil, errors.New("bank name is required")
	}
	if req.AccountNumber == "" {
		return nil, errors.New("account number is required")
	}

	// Determine account type (default to "bank" if not specified)
	// Valid types: bank, mobile_money, cash, other (per database constraint)
	accountType := req.AccountType
	if accountType == "" {
		accountType = "bank"
	} else {
		// Validate account type against allowed values
		validTypes := map[string]bool{"bank": true, "mobile_money": true, "cash": true, "other": true}
		if !validTypes[accountType] {
			// Map common alternative names to valid types
			switch accountType {
			case "checking", "savings", "current":
				accountType = "bank"
			default:
				return nil, fmt.Errorf("invalid account type: %s (valid types: bank, mobile_money, cash, other)", accountType)
			}
		}
	}

	// Create owner financial account entity (maps to owner.owner_financial_accounts)
	now := time.Now()
	bankAccount := &ownerDomain.OwnerFinancialAccount{
		ID:          domain.NewID(),
		OwnerID:     ownerID,
		CreatedAt:   now,
		UpdatedAt:   now,
		AccountName: req.AccountHolderName,
		AccountType: accountType,
		BankName:    req.BankName,
		IsActive:    true,
		IsPrimary:   req.IsPrimary,
		Currency:    "XOF",
	}

	// Set optional fields
	if req.AccountNumber != "" {
		bankAccount.AccountNumber = req.AccountNumber
	}
	if req.IBAN != "" {
		bankAccount.IBAN = req.IBAN
	}
	if req.SWIFT != "" {
		bankAccount.SwiftCode = req.SWIFT
	}
	if req.BankCode != "" {
		bankAccount.RoutingNumber = req.BankCode
	}
	if req.Currency != "" {
		bankAccount.Currency = req.Currency
	}
	if req.Notes != "" {
		bankAccount.Notes = req.Notes
	}

	// Mirror into financial.payment_destination so the same record shows up on the
	// OwnerDetailView → Payment Destinations tab and in the Payment Center
	// disbursement modal. The mirror (PaymentDestinationService) commits in its own
	// tenant transaction, so it runs BEFORE the account is persisted: a mirror
	// failure aborts the whole create (no account, no destination), preserving the
	// original all-or-nothing intent. Nil-safe.
	if s.destinationSyncer != nil {
		ownerName := ""
		if s.ownerLookup != nil {
			if name, lookupErr := s.ownerLookup(ctx, tenantID, ownerID); lookupErr == nil {
				ownerName = name
			}
		}
		if syncErr := s.destinationSyncer.SyncBankAccountToDestination(ctx, bankAccount, ownerID, tenantID, userID, ownerName); syncErr != nil {
			return nil, fmt.Errorf("failed to mirror bank account to payment destination: %w", syncErr)
		}
	}

	// Persist the account atomically (SetPrimary + Create in one repository tx).
	if err := s.repo.CreateWithPrimary(ctx, bankAccount, req.IsPrimary); err != nil {
		return nil, fmt.Errorf("failed to create bank account: %w", err)
	}

	return s.toResponse(bankAccount), nil
}

// GetBankAccountsByOwner retrieves all bank accounts for an owner
func (s *BankAccountService) GetBankAccountsByOwner(ctx context.Context, ownerID domain.ID) ([]*BankAccountResponse, error) {
	accounts, err := s.repo.FindByOwner(ctx, ownerID)
	if err != nil {
		return nil, err
	}

	responses := make([]*BankAccountResponse, len(accounts))
	for i, account := range accounts {
		responses[i] = s.toResponse(account)
	}

	return responses, nil
}

// GetBankAccount retrieves a bank account by ID
func (s *BankAccountService) GetBankAccount(ctx context.Context, accountID domain.ID) (*BankAccountResponse, error) {
	account, err := s.repo.FindByID(ctx, accountID)
	if err != nil {
		return nil, err
	}
	if account == nil {
		return nil, errors.New("bank account not found")
	}

	return s.toResponse(account), nil
}

// UpdateBankAccount updates an existing bank account
func (s *BankAccountService) UpdateBankAccount(ctx context.Context, accountID domain.ID, req UpdateBankAccountRequest, userID domain.ID) (*BankAccountResponse, error) {
	account, err := s.repo.FindByID(ctx, accountID)
	if err != nil {
		return nil, err
	}
	if account == nil {
		return nil, errors.New("bank account not found")
	}

	// Update fields
	if req.BankName != nil {
		account.BankName = *req.BankName
	}
	if req.AccountNumber != nil {
		account.AccountNumber = *req.AccountNumber
	}
	if req.AccountHolderName != nil {
		account.AccountName = *req.AccountHolderName
	}
	if req.IBAN != nil {
		account.IBAN = *req.IBAN
	}
	if req.SWIFT != nil {
		account.SwiftCode = *req.SWIFT
	}
	if req.Notes != nil {
		account.Notes = *req.Notes
	}

	// Update timestamp
	account.UpdatedAt = time.Now()

	// Persist the update atomically (SetPrimary + Update in one repository tx).
	makePrimary := req.IsPrimary != nil && *req.IsPrimary
	if err := s.repo.UpdateWithPrimary(ctx, account, makePrimary); err != nil {
		return nil, fmt.Errorf("failed to update bank account: %w", err)
	}

	return s.toResponse(account), nil
}

// DeleteBankAccount soft deletes a bank account
func (s *BankAccountService) DeleteBankAccount(ctx context.Context, accountID domain.ID) error {
	return s.repo.Delete(ctx, accountID)
}

// Helper method to convert domain entity to response DTO
func (s *BankAccountService) toResponse(account *ownerDomain.OwnerFinancialAccount) *BankAccountResponse {
	return &BankAccountResponse{
		ID:                account.ID,
		OwnerID:           account.OwnerID,
		BankName:          account.BankName,
		BankCode:          account.RoutingNumber,
		AccountNumber:     account.GetAccountNumberMasked(), // Use masked version for security
		AccountHolderName: account.AccountName,
		AccountType:       account.AccountType,
		IBAN:              account.GetIBANMasked(), // Use masked version for security
		SWIFT:             account.GetSwiftCodeMasked(),
		IsActive:          account.IsActive,
		IsPrimary:         account.IsPrimary,
		IsVerified:        false, // Not implemented yet
		Currency:          account.Currency,
		Notes:             account.Notes,
		CreatedAt:         account.CreatedAt,
		UpdatedAt:         account.UpdatedAt,
	}
}
