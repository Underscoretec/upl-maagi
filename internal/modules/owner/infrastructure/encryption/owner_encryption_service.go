package encryption

import (
	"context"
	"fmt"

	ownerDomain "maagi/internal/modules/owner/domain"
	"maagi/internal/modules/owner/infrastructure/audit"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/encryption"
	"maagi/internal/shared/infrastructure/masking"
)

// OwnerEncryptionService handles encryption/decryption of sensitive owner data
type OwnerEncryptionService struct {
	encryptor *encryption.FieldEncryptor
	auditor   *audit.SensitiveDataAuditor
	logger    domain.Logger
}

// NewOwnerEncryptionService creates a new owner encryption service
func NewOwnerEncryptionService(
	encryptor *encryption.FieldEncryptor,
	auditor *audit.SensitiveDataAuditor,
	logger domain.Logger,
) *OwnerEncryptionService {
	return &OwnerEncryptionService{
		encryptor: encryptor,
		auditor:   auditor,
		logger:    logger,
	}
}

// EncryptFinancialAccount encrypts the sensitive fields of a financial account
func (s *OwnerEncryptionService) EncryptFinancialAccount(
	ctx context.Context,
	account *ownerDomain.OwnerFinancialAccount,
) error {
	var err error
	var keyVersion int

	// Encrypt account number
	if account.AccountNumber != "" {
		account.AccountNumberEncrypted, err = s.encryptor.EncryptToBytes(account.AccountNumber)
		if err != nil {
			return fmt.Errorf("failed to encrypt account number: %w", err)
		}
		keyVersion, _ = s.encryptor.GetCurrentKeyVersion()
	}

	// Encrypt IBAN
	if account.IBAN != "" {
		account.IBANEncrypted, err = s.encryptor.EncryptToBytes(account.IBAN)
		if err != nil {
			return fmt.Errorf("failed to encrypt IBAN: %w", err)
		}
	}

	// Encrypt SWIFT code
	if account.SwiftCode != "" {
		account.SwiftCodeEncrypted, err = s.encryptor.EncryptToBytes(account.SwiftCode)
		if err != nil {
			return fmt.Errorf("failed to encrypt SWIFT code: %w", err)
		}
	}

	// Encrypt routing number
	if account.RoutingNumber != "" {
		account.RoutingNumberEncrypted, err = s.encryptor.EncryptToBytes(account.RoutingNumber)
		if err != nil {
			return fmt.Errorf("failed to encrypt routing number: %w", err)
		}
	}

	// Set encryption metadata
	if keyVersion > 0 {
		account.EncryptionKeyVersion = &keyVersion
		account.DataEncryptionStatus = ownerDomain.EncryptionStatusEncrypted
	}

	return nil
}

// DecryptFinancialAccount decrypts the sensitive fields of a financial account
// This should only be called when the user has permission to view full data
func (s *OwnerEncryptionService) DecryptFinancialAccount(
	ctx context.Context,
	tenantID, userID domain.ID,
	account *ownerDomain.OwnerFinancialAccount,
) error {
	if !account.IsEncrypted() {
		return nil // Nothing to decrypt
	}

	var err error
	fieldsAccessed := []string{}

	// Decrypt account number
	if len(account.AccountNumberEncrypted) > 0 {
		account.AccountNumber, err = s.encryptor.DecryptFromBytes(account.AccountNumberEncrypted)
		if err != nil {
			return fmt.Errorf("failed to decrypt account number: %w", err)
		}
		fieldsAccessed = append(fieldsAccessed, "account_number")
	}

	// Decrypt IBAN
	if len(account.IBANEncrypted) > 0 {
		account.IBAN, err = s.encryptor.DecryptFromBytes(account.IBANEncrypted)
		if err != nil {
			return fmt.Errorf("failed to decrypt IBAN: %w", err)
		}
		fieldsAccessed = append(fieldsAccessed, "iban")
	}

	// Decrypt SWIFT code
	if len(account.SwiftCodeEncrypted) > 0 {
		account.SwiftCode, err = s.encryptor.DecryptFromBytes(account.SwiftCodeEncrypted)
		if err != nil {
			return fmt.Errorf("failed to decrypt SWIFT code: %w", err)
		}
		fieldsAccessed = append(fieldsAccessed, "swift_code")
	}

	// Decrypt routing number
	if len(account.RoutingNumberEncrypted) > 0 {
		account.RoutingNumber, err = s.encryptor.DecryptFromBytes(account.RoutingNumberEncrypted)
		if err != nil {
			return fmt.Errorf("failed to decrypt routing number: %w", err)
		}
		fieldsAccessed = append(fieldsAccessed, "routing_number")
	}

	// Audit the decryption access
	if s.auditor != nil && len(fieldsAccessed) > 0 {
		if err := s.auditor.LogBankAccountAccess(
			ctx,
			tenantID,
			userID,
			account.ID.String(),
			fieldsAccessed,
			audit.AccessLevelFull,
			audit.AccessActionView,
			true,
			"",
		); err != nil {
			s.logger.Warn("Failed to audit bank account decryption",
				domain.Field{Key: "error", Value: err.Error()},
				domain.Field{Key: "account_id", Value: account.ID.String()})
		}
	}

	return nil
}

// GetMaskedFinancialAccount returns a masked version of the financial account
// Safe for API responses without full data access
func (s *OwnerEncryptionService) GetMaskedFinancialAccount(
	ctx context.Context,
	tenantID, userID domain.ID,
	account *ownerDomain.OwnerFinancialAccount,
) *MaskedFinancialAccountData {
	masked := &MaskedFinancialAccountData{
		ID:          account.ID,
		OwnerID:     account.OwnerID,
		AccountName: account.AccountName,
		AccountType: account.AccountType,
		BankName:    account.BankName,
		IsPrimary:   account.IsPrimary,
		IsActive:    account.IsActive,
		Currency:    account.Currency,
		IsEncrypted: account.IsEncrypted(),
	}

	// Get masked values - use plaintext if not encrypted
	if account.AccountNumber != "" {
		masked.AccountNumberLast4 = masking.GetLast4(account.AccountNumber)
	}
	if account.IBAN != "" {
		masked.IBANLast4 = masking.GetLast4(account.IBAN)
	}
	if account.SwiftCode != "" {
		masked.SwiftCodeFirst4 = masking.GetFirst4(account.SwiftCode)
	}
	if account.RoutingNumber != "" {
		masked.RoutingNumberLast4 = masking.GetLast4(account.RoutingNumber)
	}

	// Audit the masked access
	if s.auditor != nil {
		fieldsAccessed := []string{}
		if masked.AccountNumberLast4 != "" {
			fieldsAccessed = append(fieldsAccessed, "account_number")
		}
		if masked.IBANLast4 != "" {
			fieldsAccessed = append(fieldsAccessed, "iban")
		}

		if len(fieldsAccessed) > 0 {
			if err := s.auditor.LogBankAccountAccess(
				ctx,
				tenantID,
				userID,
				account.ID.String(),
				fieldsAccessed,
				audit.AccessLevelMasked,
				audit.AccessActionView,
				true,
				"",
			); err != nil {
				s.logger.Warn("Failed to audit masked bank account access",
					domain.Field{Key: "error", Value: err.Error()},
					domain.Field{Key: "account_id", Value: account.ID.String()})
			}
		}
	}

	return masked
}

// MaskedFinancialAccountData represents masked financial account data
type MaskedFinancialAccountData struct {
	ID                  domain.ID `json:"id"`
	OwnerID             domain.ID `json:"owner_id"`
	AccountName         string    `json:"account_name"`
	AccountType         string    `json:"account_type"`
	BankName            string    `json:"bank_name,omitempty"`
	AccountNumberLast4  string    `json:"account_number_last4,omitempty"`
	IBANLast4           string    `json:"iban_last4,omitempty"`
	SwiftCodeFirst4     string    `json:"swift_code_first4,omitempty"`
	RoutingNumberLast4  string    `json:"routing_number_last4,omitempty"`
	IsPrimary           bool      `json:"is_primary"`
	IsActive            bool      `json:"is_active"`
	Currency            string    `json:"currency"`
	IsEncrypted         bool      `json:"is_encrypted"`
}

// EncryptOwnerIdentity encrypts the identity fields for an owner
func (s *OwnerEncryptionService) EncryptOwnerIdentity(
	ctx context.Context,
	identity *ownerDomain.OwnerIdentityData,
) error {
	var err error
	hasEncryptedData := false

	// Encrypt passport number
	if identity.PassportNumber != "" {
		identity.PassportNumberEncrypted, err = s.encryptor.EncryptToBytes(identity.PassportNumber)
		if err != nil {
			return fmt.Errorf("failed to encrypt passport number: %w", err)
		}
		hasEncryptedData = true
	}

	// Encrypt national ID
	if identity.NationalID != "" {
		identity.NationalIDEncrypted, err = s.encryptor.EncryptToBytes(identity.NationalID)
		if err != nil {
			return fmt.Errorf("failed to encrypt national ID: %w", err)
		}
		hasEncryptedData = true
	}

	// Encrypt tax ID
	if identity.TaxID != "" {
		identity.TaxIDEncrypted, err = s.encryptor.EncryptToBytes(identity.TaxID)
		if err != nil {
			return fmt.Errorf("failed to encrypt tax ID: %w", err)
		}
		hasEncryptedData = true
	}

	// Set encryption metadata if any field was encrypted
	if hasEncryptedData {
		keyVersion, _ := s.encryptor.GetCurrentKeyVersion()
		if keyVersion > 0 {
			identity.IdentityKeyVersion = &keyVersion
			identity.DataEncryptionStatus = ownerDomain.EncryptionStatusEncrypted
		}
	}

	return nil
}

// DecryptOwnerIdentity decrypts the identity fields for an owner
// This should only be called when the user has permission to view identity documents
func (s *OwnerEncryptionService) DecryptOwnerIdentity(
	ctx context.Context,
	tenantID, userID, ownerID domain.ID,
	identity *ownerDomain.OwnerIdentityData,
) error {
	if !identity.IsIdentityEncrypted() {
		return nil // Nothing to decrypt
	}

	var err error
	fieldsAccessed := []string{}

	// Decrypt passport number
	if len(identity.PassportNumberEncrypted) > 0 {
		identity.PassportNumber, err = s.encryptor.DecryptFromBytes(identity.PassportNumberEncrypted)
		if err != nil {
			return fmt.Errorf("failed to decrypt passport number: %w", err)
		}
		fieldsAccessed = append(fieldsAccessed, "passport_number")
	}

	// Decrypt national ID
	if len(identity.NationalIDEncrypted) > 0 {
		identity.NationalID, err = s.encryptor.DecryptFromBytes(identity.NationalIDEncrypted)
		if err != nil {
			return fmt.Errorf("failed to decrypt national ID: %w", err)
		}
		fieldsAccessed = append(fieldsAccessed, "national_id")
	}

	// Decrypt tax ID
	if len(identity.TaxIDEncrypted) > 0 {
		identity.TaxID, err = s.encryptor.DecryptFromBytes(identity.TaxIDEncrypted)
		if err != nil {
			return fmt.Errorf("failed to decrypt tax ID: %w", err)
		}
		fieldsAccessed = append(fieldsAccessed, "tax_id")
	}

	// Audit the decryption access
	if s.auditor != nil && len(fieldsAccessed) > 0 {
		if err := s.auditor.LogOwnerProfileAccess(
			ctx,
			tenantID,
			userID,
			ownerID.String(),
			fieldsAccessed,
			audit.AccessLevelFull,
			audit.AccessActionView,
			true,
			"",
		); err != nil {
			s.logger.Warn("Failed to audit owner identity decryption",
				domain.Field{Key: "error", Value: err.Error()},
				domain.Field{Key: "owner_id", Value: ownerID.String()})
		}
	}

	return nil
}

// GetMaskedOwnerIdentity returns masked identity data
func (s *OwnerEncryptionService) GetMaskedOwnerIdentity(
	ctx context.Context,
	tenantID, userID, ownerID domain.ID,
	identity *ownerDomain.OwnerIdentityData,
) *MaskedOwnerIdentityData {
	masked := &MaskedOwnerIdentityData{
		OwnerID:     ownerID,
		IsEncrypted: identity.IsIdentityEncrypted(),
	}

	// Get masked values
	if identity.PassportNumber != "" {
		masked.HasPassportNumber = true
		masked.PassportNumberLast4 = masking.GetLast4(identity.PassportNumber)
	}
	if identity.NationalID != "" {
		masked.HasNationalID = true
		masked.NationalIDLast4 = masking.GetLast4(identity.NationalID)
	}
	if identity.TaxID != "" {
		masked.HasTaxID = true
		masked.TaxIDLast4 = masking.GetLast4(identity.TaxID)
	}

	// Audit the masked access
	if s.auditor != nil {
		fieldsAccessed := []string{}
		if masked.HasPassportNumber {
			fieldsAccessed = append(fieldsAccessed, "passport_number")
		}
		if masked.HasNationalID {
			fieldsAccessed = append(fieldsAccessed, "national_id")
		}
		if masked.HasTaxID {
			fieldsAccessed = append(fieldsAccessed, "tax_id")
		}

		if len(fieldsAccessed) > 0 {
			if err := s.auditor.LogOwnerProfileAccess(
				ctx,
				tenantID,
				userID,
				ownerID.String(),
				fieldsAccessed,
				audit.AccessLevelMasked,
				audit.AccessActionView,
				true,
				"",
			); err != nil {
				s.logger.Warn("Failed to audit masked owner identity access",
					domain.Field{Key: "error", Value: err.Error()},
					domain.Field{Key: "owner_id", Value: ownerID.String()})
			}
		}
	}

	return masked
}

// MaskedOwnerIdentityData represents masked owner identity data
type MaskedOwnerIdentityData struct {
	OwnerID             domain.ID `json:"owner_id"`
	HasPassportNumber   bool      `json:"has_passport_number"`
	PassportNumberLast4 string    `json:"passport_number_last4,omitempty"`
	HasNationalID       bool      `json:"has_national_id"`
	NationalIDLast4     string    `json:"national_id_last4,omitempty"`
	HasTaxID            bool      `json:"has_tax_id"`
	TaxIDLast4          string    `json:"tax_id_last4,omitempty"`
	IsEncrypted         bool      `json:"is_encrypted"`
}

// ReEncryptFinancialAccount re-encrypts a financial account with the current key
// Used during key rotation
func (s *OwnerEncryptionService) ReEncryptFinancialAccount(
	ctx context.Context,
	account *ownerDomain.OwnerFinancialAccount,
) error {
	// First decrypt with old key
	if len(account.AccountNumberEncrypted) > 0 {
		decrypted, err := s.encryptor.DecryptFromBytes(account.AccountNumberEncrypted)
		if err != nil {
			return fmt.Errorf("failed to decrypt account number for re-encryption: %w", err)
		}
		account.AccountNumber = decrypted
	}

	if len(account.IBANEncrypted) > 0 {
		decrypted, err := s.encryptor.DecryptFromBytes(account.IBANEncrypted)
		if err != nil {
			return fmt.Errorf("failed to decrypt IBAN for re-encryption: %w", err)
		}
		account.IBAN = decrypted
	}

	if len(account.SwiftCodeEncrypted) > 0 {
		decrypted, err := s.encryptor.DecryptFromBytes(account.SwiftCodeEncrypted)
		if err != nil {
			return fmt.Errorf("failed to decrypt SWIFT code for re-encryption: %w", err)
		}
		account.SwiftCode = decrypted
	}

	if len(account.RoutingNumberEncrypted) > 0 {
		decrypted, err := s.encryptor.DecryptFromBytes(account.RoutingNumberEncrypted)
		if err != nil {
			return fmt.Errorf("failed to decrypt routing number for re-encryption: %w", err)
		}
		account.RoutingNumber = decrypted
	}

	// Clear old encrypted data
	account.AccountNumberEncrypted = nil
	account.IBANEncrypted = nil
	account.SwiftCodeEncrypted = nil
	account.RoutingNumberEncrypted = nil
	account.EncryptionKeyVersion = nil

	// Re-encrypt with current key
	return s.EncryptFinancialAccount(ctx, account)
}
