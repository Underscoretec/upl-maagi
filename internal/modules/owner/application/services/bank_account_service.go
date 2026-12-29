package services

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"maagi/internal/modules/owner/application/interfaces"
	ownerDomain "maagi/internal/modules/owner/domain"
	"maagi/internal/shared/domain"
)

// OwnerLookup finds an owner within an agency. Row-level security hides other
// agencies' owners, so an owner of another agency is ErrOwnerNotFound.
type OwnerLookup interface {
	GetOwner(ctx context.Context, tenantID, ownerID domain.ID) (*ownerDomain.Owner, error)
}

// ErrBankAccountNotFound is returned for an unknown owner, an unknown account,
// or an account of another owner: callers learn nothing about records outside
// their agency. Handlers answer 404.
var ErrBankAccountNotFound = domain.NewDomainError("not_found", "bank account not found")

// BankAccountService handles an owner's bank and mobile money accounts. They
// are stored in the financial module's party accounts (holder_type owner),
// through interfaces.BankAccountRepository, so the Payment Center pays into
// the same records. Every operation first checks that the owner belongs to the
// caller's agency, and that the account belongs to that owner.
type BankAccountService struct {
	repo   interfaces.BankAccountRepository
	owners OwnerLookup
}

// NewBankAccountService creates a new bank account service.
func NewBankAccountService(repo interfaces.BankAccountRepository, owners OwnerLookup) *BankAccountService {
	return &BankAccountService{repo: repo, owners: owners}
}

// RequireOwner returns ErrBankAccountNotFound unless the owner exists in the
// agency. Handlers call it before reading accounts through other services.
func (s *BankAccountService) RequireOwner(ctx context.Context, tenantID, ownerID domain.ID) error {
	if s.owners == nil {
		return errors.New("bank account service: owner lookup not configured")
	}
	owner, err := s.owners.GetOwner(ctx, tenantID, ownerID)
	if errors.Is(err, ownerDomain.ErrOwnerNotFound) || (err == nil && owner == nil) {
		return ErrBankAccountNotFound
	}
	if err != nil {
		return fmt.Errorf("failed to check owner: %w", err)
	}
	return nil
}

// ownerAccount loads an account and checks it belongs to the owner.
func (s *BankAccountService) ownerAccount(ctx context.Context, tenantID, ownerID, accountID domain.ID) (*ownerDomain.OwnerFinancialAccount, error) {
	if err := s.RequireOwner(ctx, tenantID, ownerID); err != nil {
		return nil, err
	}
	account, err := s.repo.FindByID(ctx, accountID)
	if err != nil {
		return nil, err
	}
	if account == nil || account.OwnerID != ownerID {
		return nil, ErrBankAccountNotFound
	}
	return account, nil
}

// CreateBankAccount creates a new bank account for an owner
func (s *BankAccountService) CreateBankAccount(ctx context.Context, req CreateBankAccountRequest, ownerID, tenantID, userID domain.ID) (*BankAccountResponse, error) {
	if err := s.RequireOwner(ctx, tenantID, ownerID); err != nil {
		return nil, err
	}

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
	// Valid types: bank, mobile_money, cash, other
	accountType := req.AccountType
	if accountType == "" {
		accountType = "bank"
	} else {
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

	now := time.Now()
	bankAccount := &ownerDomain.OwnerFinancialAccount{
		ID:            domain.NewID(),
		OwnerID:       ownerID,
		CreatedAt:     now,
		UpdatedAt:     now,
		AccountName:   req.AccountHolderName,
		AccountType:   accountType,
		BankName:      req.BankName,
		AccountNumber: req.AccountNumber,
		IBAN:          req.IBAN,
		SwiftCode:     req.SWIFT,
		RoutingNumber: req.BankCode,
		IsActive:      true,
		IsPrimary:     req.IsPrimary,
		Currency:      "XOF",
		Notes:         req.Notes,
		Label:         strings.TrimSpace(req.Label),
	}
	if req.Currency != "" {
		bankAccount.Currency = req.Currency
	}

	// Persist the account atomically (SetPrimary + Create in one transaction).
	if err := s.repo.CreateWithPrimary(ctx, bankAccount, req.IsPrimary); err != nil {
		return nil, fmt.Errorf("failed to create bank account: %w", err)
	}

	return s.toResponse(bankAccount), nil
}

// GetBankAccountsByOwner retrieves all bank accounts for an owner
func (s *BankAccountService) GetBankAccountsByOwner(ctx context.Context, tenantID, ownerID domain.ID) ([]*BankAccountResponse, error) {
	if err := s.RequireOwner(ctx, tenantID, ownerID); err != nil {
		return nil, err
	}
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

// GetBankAccount retrieves one of an owner's bank accounts
func (s *BankAccountService) GetBankAccount(ctx context.Context, tenantID, ownerID, accountID domain.ID) (*BankAccountResponse, error) {
	account, err := s.ownerAccount(ctx, tenantID, ownerID, accountID)
	if err != nil {
		return nil, err
	}
	return s.toResponse(account), nil
}

// UpdateBankAccount updates one of an owner's bank accounts
func (s *BankAccountService) UpdateBankAccount(ctx context.Context, tenantID, ownerID, accountID domain.ID, req UpdateBankAccountRequest, userID domain.ID) (*BankAccountResponse, error) {
	account, err := s.ownerAccount(ctx, tenantID, ownerID, accountID)
	if err != nil {
		return nil, err
	}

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
	if req.BankCode != nil {
		account.RoutingNumber = *req.BankCode
	}
	if req.Currency != nil && *req.Currency != "" {
		account.Currency = *req.Currency
	}
	if req.Label != nil {
		account.Label = strings.TrimSpace(*req.Label)
	}
	if req.Notes != nil {
		account.Notes = *req.Notes
	}
	account.UpdatedAt = time.Now()

	// Persist the update atomically (SetPrimary + Update in one transaction).
	makePrimary := req.IsPrimary != nil && *req.IsPrimary
	if err := s.repo.UpdateWithPrimary(ctx, account, makePrimary); err != nil {
		return nil, fmt.Errorf("failed to update bank account: %w", err)
	}

	return s.toResponse(account), nil
}

// DeleteBankAccount soft deletes one of an owner's bank accounts
func (s *BankAccountService) DeleteBankAccount(ctx context.Context, tenantID, ownerID, accountID domain.ID) error {
	if _, err := s.ownerAccount(ctx, tenantID, ownerID, accountID); err != nil {
		return err
	}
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
		Label:             account.Label,
		CreatedAt:         account.CreatedAt,
		UpdatedAt:         account.UpdatedAt,
	}
}
