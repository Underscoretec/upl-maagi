package services

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"strings"

	ownerDomain "maagi/internal/modules/owner/domain"
	"maagi/internal/shared/domain"
)

// OwnerCodePrefix is the language-neutral prefix for owner codes
// P = Proprietor (EN) / Propriétaire (FR) / Propietario (ES)
const OwnerCodePrefix = "P-"

// OwnerCodeService handles generation and validation of owner codes
type OwnerCodeService struct {
	ownerRepo ownerDomain.OwnerRepository
	// Charset excludes confusing characters: 0, 1, I, L, O
	charset string
}

// NewOwnerCodeService creates a new owner code service
func NewOwnerCodeService(ownerRepo ownerDomain.OwnerRepository) *OwnerCodeService {
	return &OwnerCodeService{
		ownerRepo: ownerRepo,
		charset:   "ABCDEFGHJKMNPQRSTUVWXYZ23456789",
	}
}

// GenerateOwnerCode generates a unique owner code for the given tenant
// Format: P-XXXXX (7 characters total)
// Retries up to 5 times if collision detected
func (s *OwnerCodeService) GenerateOwnerCode(ctx context.Context, tenantID domain.ID) (string, error) {
	const maxRetries = 5
	const suffixLength = 5

	for attempt := 0; attempt < maxRetries; attempt++ {
		suffix, err := s.generateRandomSuffix(suffixLength)
		if err != nil {
			return "", fmt.Errorf("failed to generate random suffix: %w", err)
		}

		code := OwnerCodePrefix + suffix

		// Check for collision
		exists, err := s.ownerRepo.OwnerCodeExists(ctx, tenantID, code)
		if err != nil {
			return "", fmt.Errorf("failed to check code existence: %w", err)
		}

		if !exists {
			return code, nil
		}
	}

	// If all retries exhausted, generate a longer fallback code
	fallbackSuffix, err := s.generateRandomSuffix(8)
	if err != nil {
		return "", fmt.Errorf("failed to generate fallback suffix: %w", err)
	}
	return OwnerCodePrefix + fallbackSuffix, nil
}

// generateRandomSuffix generates a random alphanumeric suffix
func (s *OwnerCodeService) generateRandomSuffix(length int) (string, error) {
	result := make([]byte, length)
	charsetLen := big.NewInt(int64(len(s.charset)))

	for i := 0; i < length; i++ {
		idx, err := rand.Int(rand.Reader, charsetLen)
		if err != nil {
			return "", err
		}
		result[i] = s.charset[idx.Int64()]
	}

	return string(result), nil
}

// ValidateOwnerCode validates the format of an owner code
// Returns nil if valid, error otherwise
func (s *OwnerCodeService) ValidateOwnerCode(code string) error {
	if code == "" {
		return errors.New("owner code cannot be empty")
	}

	// Normalize to uppercase
	code = strings.ToUpper(code)

	// Check minimum length (P-X = 3 chars minimum)
	if len(code) < 3 {
		return errors.New("owner code too short")
	}

	// Check maximum length
	if len(code) > 20 {
		return errors.New("owner code too long (max 20 characters)")
	}

	// Check prefix
	if !strings.HasPrefix(code, OwnerCodePrefix) {
		return fmt.Errorf("owner code must start with '%s'", OwnerCodePrefix)
	}

	// Check suffix contains only valid characters
	suffix := code[len(OwnerCodePrefix):]
	for _, char := range suffix {
		if !strings.ContainsRune(s.charset, char) {
			return fmt.Errorf("owner code contains invalid character: %c", char)
		}
	}

	return nil
}

// NormalizeOwnerCode normalizes an owner code to uppercase
func (s *OwnerCodeService) NormalizeOwnerCode(code string) string {
	return strings.ToUpper(strings.TrimSpace(code))
}

// IsValidOwnerCodeFormat checks if a string looks like an owner code
// Used for quick format detection without full validation
func (s *OwnerCodeService) IsValidOwnerCodeFormat(code string) bool {
	code = strings.ToUpper(strings.TrimSpace(code))
	return strings.HasPrefix(code, OwnerCodePrefix) && len(code) >= 3
}
