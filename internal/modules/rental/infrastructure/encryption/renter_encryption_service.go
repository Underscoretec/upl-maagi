package encryption

import (
	"context"
	"fmt"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/encryption"
)

// RenterEncryptionService handles encryption/decryption of sensitive renter identity data
type RenterEncryptionService struct {
	encryptor *encryption.FieldEncryptor
	logger    domain.Logger
}

// NewRenterEncryptionService creates a new renter encryption service
func NewRenterEncryptionService(
	encryptor *encryption.FieldEncryptor,
	logger domain.Logger,
) *RenterEncryptionService {
	return &RenterEncryptionService{
		encryptor: encryptor,
		logger:    logger,
	}
}

// EncryptRenterIdentity encrypts the sensitive identity fields of a renter profile
func (s *RenterEncryptionService) EncryptRenterIdentity(
	ctx context.Context,
	profile *rentalDomain.RenterProfile,
	passportNumber, nationalID string,
) error {
	var err error
	var keyVersion int

	// Encrypt passport number if provided
	if passportNumber != "" {
		profile.PassportNumberEncrypted, err = s.encryptor.EncryptToBytes(passportNumber)
		if err != nil {
			return fmt.Errorf("failed to encrypt passport number: %w", err)
		}
		keyVersion, _ = s.encryptor.GetCurrentKeyVersion()
	}

	// Encrypt national ID if provided
	if nationalID != "" {
		profile.NationalIDEncrypted, err = s.encryptor.EncryptToBytes(nationalID)
		if err != nil {
			return fmt.Errorf("failed to encrypt national ID: %w", err)
		}
		if keyVersion == 0 {
			keyVersion, _ = s.encryptor.GetCurrentKeyVersion()
		}
	}

	// Set encryption metadata
	if keyVersion > 0 {
		profile.IdentityKeyVersion = &keyVersion
		profile.DataEncryptionStatus = rentalDomain.RenterEncryptionStatusEncrypted
	}

	return nil
}

// DecryptRenterIdentity decrypts the sensitive identity fields of a renter profile
// Returns the decrypted RenterIdentityData. This should only be called when the user has permission.
func (s *RenterEncryptionService) DecryptRenterIdentity(
	ctx context.Context,
	profile *rentalDomain.RenterProfile,
) (*rentalDomain.RenterIdentityData, error) {
	identityData := profile.GetIdentityData()

	if !profile.IsIdentityEncrypted() {
		// If not encrypted, return plain values from legacy columns
		identityData.PassportNumber = ""
		identityData.NationalID = ""

		// For legacy data, the GovernmentID field might contain the ID number
		if profile.GovernmentIDType == "passport" && profile.GovernmentID != "" {
			identityData.PassportNumber = profile.GovernmentID
		} else if profile.GovernmentID != "" {
			identityData.NationalID = profile.GovernmentID
		}

		return &identityData, nil
	}

	var err error

	// Decrypt passport number
	if len(profile.PassportNumberEncrypted) > 0 {
		identityData.PassportNumber, err = s.encryptor.DecryptFromBytes(profile.PassportNumberEncrypted)
		if err != nil {
			return nil, fmt.Errorf("failed to decrypt passport number: %w", err)
		}
	}

	// Decrypt national ID
	if len(profile.NationalIDEncrypted) > 0 {
		identityData.NationalID, err = s.encryptor.DecryptFromBytes(profile.NationalIDEncrypted)
		if err != nil {
			return nil, fmt.Errorf("failed to decrypt national ID: %w", err)
		}
	}

	return &identityData, nil
}

// GetMaskedRenterIdentity returns a masked version of the renter's identity data
// This is safe for general API responses without requiring elevated permissions
func (s *RenterEncryptionService) GetMaskedRenterIdentity(
	ctx context.Context,
	profile *rentalDomain.RenterProfile,
) *rentalDomain.RenterIdentityMaskedResponse {
	identityData := profile.GetIdentityData()

	// For masked response, we don't need to decrypt - use masking functions
	response := rentalDomain.RenterIdentityMaskedResponse{
		IDType:               identityData.IDType,
		IDVerificationStatus: identityData.IDVerificationStatus,
		IDIssuingCountry:     identityData.IDIssuingCountry,
		IsExpired:            identityData.IsIDExpired(),
		IsExpiringSoon:       identityData.IsIDExpiringSoon(90),
	}

	// For masking, we need the plain values to mask them
	// If encrypted, we'll use a generic mask since we can't decrypt without authorization
	if profile.IsIdentityEncrypted() {
		// Just indicate that encrypted data exists
		if len(profile.PassportNumberEncrypted) > 0 {
			response.IDNumberMasked = "********" // 8 asterisks for encrypted data
		} else if len(profile.NationalIDEncrypted) > 0 {
			response.IDNumberMasked = "********"
		}
	} else {
		// Use legacy plain values for masking
		if profile.GovernmentID != "" {
			response.IDNumberMasked = profile.GetGovernmentIDMasked()
		}
	}

	if identityData.IDExpiryDate != nil {
		response.IDExpiryDate = identityData.IDExpiryDate.Format("2006-01-02")
	}

	return &response
}

// EncryptIdentityData encrypts a RenterIdentityData struct and returns the encrypted bytes
func (s *RenterEncryptionService) EncryptIdentityData(
	ctx context.Context,
	identityData *rentalDomain.RenterIdentityData,
) error {
	var err error
	var keyVersion int

	// Encrypt passport number if provided
	if identityData.PassportNumber != "" {
		identityData.PassportNumberEncrypted, err = s.encryptor.EncryptToBytes(identityData.PassportNumber)
		if err != nil {
			return fmt.Errorf("failed to encrypt passport number: %w", err)
		}
		keyVersion, _ = s.encryptor.GetCurrentKeyVersion()
	}

	// Encrypt national ID if provided
	if identityData.NationalID != "" {
		identityData.NationalIDEncrypted, err = s.encryptor.EncryptToBytes(identityData.NationalID)
		if err != nil {
			return fmt.Errorf("failed to encrypt national ID: %w", err)
		}
		if keyVersion == 0 {
			keyVersion, _ = s.encryptor.GetCurrentKeyVersion()
		}
	}

	// Set encryption metadata
	if keyVersion > 0 {
		identityData.IdentityKeyVersion = &keyVersion
		identityData.DataEncryptionStatus = rentalDomain.RenterEncryptionStatusEncrypted
	}

	return nil
}

// ReEncryptRenterIdentity re-encrypts identity data with a new key version
// Used during key rotation
func (s *RenterEncryptionService) ReEncryptRenterIdentity(
	ctx context.Context,
	profile *rentalDomain.RenterProfile,
) error {
	if !profile.IsIdentityEncrypted() {
		return nil // Nothing to re-encrypt
	}

	// First decrypt with current key
	identityData, err := s.DecryptRenterIdentity(ctx, profile)
	if err != nil {
		return fmt.Errorf("failed to decrypt for re-encryption: %w", err)
	}

	// Clear existing encrypted data
	profile.PassportNumberEncrypted = nil
	profile.NationalIDEncrypted = nil

	// Re-encrypt with new key
	if err := s.EncryptRenterIdentity(ctx, profile, identityData.PassportNumber, identityData.NationalID); err != nil {
		return fmt.Errorf("failed to re-encrypt identity: %w", err)
	}

	return nil
}

// IsEncryptionEnabled returns true if the encryption service is properly configured
func (s *RenterEncryptionService) IsEncryptionEnabled() bool {
	if s.encryptor == nil {
		return false
	}
	version, _ := s.encryptor.GetCurrentKeyVersion()
	return version > 0
}
