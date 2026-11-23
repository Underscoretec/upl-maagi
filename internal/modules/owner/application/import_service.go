package application

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	ownerDomain "maagi/internal/modules/owner/domain"
	"maagi/internal/shared/domain"
)

// OwnerImportService handles importing owner records
type OwnerImportService struct {
	ownerRepository   OwnerRepository
	bankRepository    BankAccountRepository
	encryptionService IdentityEncryptionService
}

// Repository interfaces
type OwnerRepository interface {
	Save(ctx context.Context, owner *ownerDomain.Owner) error
	FindByEmail(ctx context.Context, email string, tenantID domain.ID) (*ownerDomain.Owner, error)
	Update(ctx context.Context, owner *ownerDomain.Owner) error
}

type BankAccountRepository interface {
	Save(ctx context.Context, account *ownerDomain.OwnerFinancialAccount) error
	FindByOwnerID(ctx context.Context, ownerID domain.ID) ([]*ownerDomain.OwnerFinancialAccount, error)
}

// IdentityEncryptionService interface for encrypting identity documents
type IdentityEncryptionService interface {
	EncryptOwnerIdentity(ctx context.Context, identity *ownerDomain.OwnerIdentityData) error
}

// NewOwnerImportService creates a new owner import service
func NewOwnerImportService(
	ownerRepository OwnerRepository,
	bankRepository BankAccountRepository,
) *OwnerImportService {
	return &OwnerImportService{
		ownerRepository: ownerRepository,
		bankRepository:  bankRepository,
	}
}

// NewOwnerImportServiceWithEncryption creates a new owner import service with encryption support
func NewOwnerImportServiceWithEncryption(
	ownerRepository OwnerRepository,
	bankRepository BankAccountRepository,
	encryptionService IdentityEncryptionService,
) *OwnerImportService {
	return &OwnerImportService{
		ownerRepository:   ownerRepository,
		bankRepository:    bankRepository,
		encryptionService: encryptionService,
	}
}

// SetEncryptionService sets the encryption service (for dependency injection)
func (s *OwnerImportService) SetEncryptionService(encryptionService IdentityEncryptionService) {
	s.encryptionService = encryptionService
}

// ImportOwner imports a single owner record
func (s *OwnerImportService) ImportOwner(
	ctx context.Context,
	record *domain.OwnerImportRecord,
	tenantID, userID domain.ID,
) (*domain.ImportRecordResult, error) {
	result := &domain.ImportRecordResult{
		RowNumber: record.RowNumber,
		Success:   false,
	}

	// Check if owner already exists
	existingOwner, err := s.ownerRepository.FindByEmail(ctx, record.Email, tenantID)
	if err != nil && !isNotFoundError(err) {
		result.ProcessingErrors = append(result.ProcessingErrors, domain.ProcessingError{
			Message: fmt.Sprintf("Failed to check existing owner: %s", err.Error()),
			Code:    "LOOKUP_ERROR",
		})
		return result, nil
	}

	if existingOwner != nil {
		// Handle duplicate based on strategy
		switch record.Status {
		case "skip":
			result.Action = domain.ImportActionSkipped
			result.Success = true
			result.Warnings = append(result.Warnings, "Owner already exists, skipped")
			return result, nil
		case "update":
			return s.updateExistingOwner(ctx, existingOwner, record, userID, result)
		default:
			result.ProcessingErrors = append(result.ProcessingErrors, domain.ProcessingError{
				Message: "Owner with this email already exists",
				Code:    "DUPLICATE_EMAIL",
				Field:   "email",
			})
			return result, nil
		}
	}

	// Create new owner
	return s.createNewOwner(ctx, record, tenantID, userID, result)
}

// FindOwnerByEmail finds an owner by email
func (s *OwnerImportService) FindOwnerByEmail(ctx context.Context, email string, tenantID domain.ID) (domain.ID, error) {
	owner, err := s.ownerRepository.FindByEmail(ctx, email, tenantID)
	if err != nil {
		return domain.ID{}, err
	}
	return owner.ID, nil
}

// createNewOwner creates a new owner from import record
func (s *OwnerImportService) createNewOwner(
	ctx context.Context,
	record *domain.OwnerImportRecord,
	tenantID, userID domain.ID,
	result *domain.ImportRecordResult,
) (*domain.ImportRecordResult, error) {
	// Create owner entity
	owner := ownerDomain.NewOwner(
		tenantID,
		userID,
		record.FirstName,
		record.LastName,
		record.Email,
		record.OwnerType,
	)

	// Set additional fields
	s.populateOwnerFields(owner, record)

	// Encrypt identity documents if encryption service is available
	if err := s.encryptIdentityDocuments(ctx, owner, record, result); err != nil {
		// Error already added to result by encryptIdentityDocuments
		return result, nil
	}

	// Save owner
	if err := s.ownerRepository.Save(ctx, owner); err != nil {
		result.ProcessingErrors = append(result.ProcessingErrors, domain.ProcessingError{
			Message: fmt.Sprintf("Failed to save owner: %s", err.Error()),
			Code:    "SAVE_ERROR",
		})
		return result, nil
	}

	// Create bank account if provided
	if record.BankName != "" && record.AccountNumber != "" {
		bankAccount := s.createBankAccount(owner.ID, record, userID)
		if err := s.bankRepository.Save(ctx, bankAccount); err != nil {
			result.Warnings = append(result.Warnings, fmt.Sprintf("Owner created but bank account failed: %s", err.Error()))
		}
	}

	result.Success = true
	result.Action = domain.ImportActionCreated
	result.EntityID = &owner.ID

	return result, nil
}

// updateExistingOwner updates an existing owner
func (s *OwnerImportService) updateExistingOwner(
	ctx context.Context,
	owner *ownerDomain.Owner,
	record *domain.OwnerImportRecord,
	userID domain.ID,
	result *domain.ImportRecordResult,
) (*domain.ImportRecordResult, error) {
	// Update owner fields
	s.populateOwnerFields(owner, record)
	owner.UpdatedBy = userID
	owner.UpdatedAt = time.Now()

	// Encrypt identity documents if encryption service is available
	if err := s.encryptIdentityDocuments(ctx, owner, record, result); err != nil {
		// Error already added to result by encryptIdentityDocuments
		return result, nil
	}

	if err := s.ownerRepository.Update(ctx, owner); err != nil {
		result.ProcessingErrors = append(result.ProcessingErrors, domain.ProcessingError{
			Message: fmt.Sprintf("Failed to update owner: %s", err.Error()),
			Code:    "UPDATE_ERROR",
		})
		return result, nil
	}

	result.Success = true
	result.Action = domain.ImportActionUpdated
	result.EntityID = &owner.ID

	return result, nil
}

// populateOwnerFields populates owner fields from import record
func (s *OwnerImportService) populateOwnerFields(owner *ownerDomain.Owner, record *domain.OwnerImportRecord) {
	// Basic information
	if record.CompanyName != "" {
		owner.CompanyName = record.CompanyName
	}
	if record.ManagerName != "" {
		owner.ManagerName = record.ManagerName
	}
	if record.Phone != "" {
		owner.Phone = record.Phone
	}

	// Personal information
	if record.Profession != "" {
		owner.Profession = record.Profession
	}
	if record.Nationality != "" {
		owner.Nationality = record.Nationality
	}
	if record.PlaceOfBirth != "" {
		owner.PlaceOfBirth = record.PlaceOfBirth
	}

	// Parse date of birth
	if record.DateOfBirth != "" {
		if parsedDate, err := time.Parse("2006-01-02", record.DateOfBirth); err == nil {
			owner.DateOfBirth = &parsedDate
		}
	}

	// Identity documents (will be encrypted when saved to database)
	if record.NationalID != "" {
		owner.NationalID = record.NationalID
	}
	if record.PassportNumber != "" {
		owner.PassportNumber = record.PassportNumber
	}
	if record.TaxID != "" {
		owner.TaxID = record.TaxID
	}

	// Address information
	if record.AddressStreet != "" {
		owner.AddressStreet = record.AddressStreet
	}
	if record.AddressCity != "" {
		owner.AddressCity = record.AddressCity
	}
	if record.AddressPostalCode != "" {
		owner.AddressPostalCode = record.AddressPostalCode
	}
	if record.AddressCountry != "" {
		owner.AddressCountry = record.AddressCountry
	}

	// Tax and commission settings
	if record.TaxManagementPreference != "" {
		owner.TaxManagementPreference = record.TaxManagementPreference
	}
	if record.DefaultCommissionType != "" {
		owner.DefaultCommissionType = record.DefaultCommissionType
	}
	if record.DefaultCommissionValue != "" {
		if commissionValue, err := strconv.ParseFloat(record.DefaultCommissionValue, 64); err == nil {
			owner.DefaultCommissionValue = commissionValue
		}
	}

	// Status
	if record.Status != "" {
		owner.Status = record.Status
	}

	// Add notes to metadata
	if record.Notes != "" {
		if owner.Metadata == nil {
			owner.Metadata = make(domain.JSONMap)
		}
		owner.Metadata["import_notes"] = record.Notes
	}
}

// encryptIdentityDocuments encrypts identity documents if encryption service is available
func (s *OwnerImportService) encryptIdentityDocuments(
	ctx context.Context,
	owner *ownerDomain.Owner,
	record *domain.OwnerImportRecord,
	result *domain.ImportRecordResult,
) error {
	// Check if there are any identity documents to encrypt
	hasIdentityDocs := record.NationalID != "" || record.PassportNumber != "" || record.TaxID != ""
	if !hasIdentityDocs {
		return nil
	}

	// If no encryption service, add warning and clear plaintext fields
	if s.encryptionService == nil {
		result.Warnings = append(result.Warnings,
			"Identity documents provided but encryption service not available - documents will not be stored")
		// Clear plaintext fields since they can't be persisted without encryption
		owner.NationalID = ""
		owner.PassportNumber = ""
		owner.TaxID = ""
		return nil
	}

	// Create identity data struct for encryption
	identityData := &ownerDomain.OwnerIdentityData{
		PassportNumber: record.PassportNumber,
		NationalID:     record.NationalID,
		TaxID:          record.TaxID,
	}

	// Encrypt identity data
	if err := s.encryptionService.EncryptOwnerIdentity(ctx, identityData); err != nil {
		result.ProcessingErrors = append(result.ProcessingErrors, domain.ProcessingError{
			Message: fmt.Sprintf("Failed to encrypt identity documents: %s", err.Error()),
			Code:    "ENCRYPTION_ERROR",
		})
		return err
	}

	// Copy encrypted data to owner entity
	owner.PassportNumberEncrypted = identityData.PassportNumberEncrypted
	owner.NationalIDEncrypted = identityData.NationalIDEncrypted
	owner.TaxIDEncrypted = identityData.TaxIDEncrypted
	owner.IdentityKeyVersion = identityData.IdentityKeyVersion

	// Clear plaintext fields - only encrypted data should be persisted
	owner.PassportNumber = ""
	owner.NationalID = ""
	owner.TaxID = ""

	return nil
}

// createBankAccount creates a bank account from import record
func (s *OwnerImportService) createBankAccount(ownerID domain.ID, record *domain.OwnerImportRecord, userID domain.ID) *ownerDomain.OwnerFinancialAccount {
	now := time.Now()

	bankAccount := &ownerDomain.OwnerFinancialAccount{
		ID:            domain.NewID(),
		OwnerID:       ownerID,
		CreatedAt:     now,
		UpdatedAt:     now,
		AccountName:   record.AccountHolderName, // Map AccountHolderName to AccountName
		AccountType:   "bank",                   // Default account type
		BankName:      record.BankName,
		AccountNumber: record.AccountNumber,
		IBAN:          record.IBAN,
		SwiftCode:     record.BankCode, // Map BankCode to SwiftCode if applicable
		Currency:      "XOF",           // Default currency
		IsActive:      true,
		IsPrimary:     true, // First bank account is primary
	}

	return bankAccount
}

// Helper function to check if error is "not found"
func isNotFoundError(err error) bool {
	// This would depend on your specific error handling implementation
	// For now, we'll check if the error message contains "not found"
	return strings.Contains(strings.ToLower(err.Error()), "not found")
}
