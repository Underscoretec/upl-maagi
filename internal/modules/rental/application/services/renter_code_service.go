package services

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"strings"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
)

// RenterCodePrefix is the language-neutral prefix for renter codes
// R = Renter (EN) / Résident (FR) / Residente (ES)
const RenterCodePrefix = "R-"

// RenterCodeService handles generation and validation of renter codes
type RenterCodeService struct {
	renterRepo rentalDomain.RenterProfileRepository
	// Charset excludes confusing characters: 0, 1, I, L, O
	charset string
}

// NewRenterCodeService creates a new renter code service
func NewRenterCodeService(renterRepo rentalDomain.RenterProfileRepository) *RenterCodeService {
	return &RenterCodeService{
		renterRepo: renterRepo,
		charset:    "ABCDEFGHJKMNPQRSTUVWXYZ23456789",
	}
}

// GenerateRenterCode generates a unique renter code for the given tenant
// Format: R-XXXXX (7 characters total)
// Retries up to 5 times if collision detected
func (s *RenterCodeService) GenerateRenterCode(ctx context.Context, tenantID domain.ID) (string, error) {
	const maxRetries = 5
	const suffixLength = 5

	for attempt := 0; attempt < maxRetries; attempt++ {
		suffix, err := s.generateRandomSuffix(suffixLength)
		if err != nil {
			return "", fmt.Errorf("failed to generate random suffix: %w", err)
		}

		code := RenterCodePrefix + suffix

		// Check for collision
		exists, err := s.renterRepo.RenterCodeExists(ctx, tenantID, code)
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
	return RenterCodePrefix + fallbackSuffix, nil
}

// generateRandomSuffix generates a random alphanumeric suffix
func (s *RenterCodeService) generateRandomSuffix(length int) (string, error) {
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

// ValidateRenterCode validates the format of a renter code
// Returns nil if valid, error otherwise
func (s *RenterCodeService) ValidateRenterCode(code string) error {
	if code == "" {
		return errors.New("renter code cannot be empty")
	}

	// Normalize to uppercase
	code = strings.ToUpper(code)

	// Check minimum length (R-X = 3 chars minimum)
	if len(code) < 3 {
		return errors.New("renter code too short")
	}

	// Check maximum length
	if len(code) > 20 {
		return errors.New("renter code too long (max 20 characters)")
	}

	// Check prefix
	if !strings.HasPrefix(code, RenterCodePrefix) {
		return fmt.Errorf("renter code must start with '%s'", RenterCodePrefix)
	}

	// Check suffix contains only valid characters
	suffix := code[len(RenterCodePrefix):]
	for _, char := range suffix {
		if !strings.ContainsRune(s.charset, char) {
			return fmt.Errorf("renter code contains invalid character: %c", char)
		}
	}

	return nil
}

// NormalizeRenterCode normalizes a renter code to uppercase
func (s *RenterCodeService) NormalizeRenterCode(code string) string {
	return strings.ToUpper(strings.TrimSpace(code))
}

// IsValidRenterCodeFormat checks if a string looks like a renter code
// Used for quick format detection without full validation
func (s *RenterCodeService) IsValidRenterCodeFormat(code string) bool {
	code = strings.ToUpper(strings.TrimSpace(code))
	return strings.HasPrefix(code, RenterCodePrefix) && len(code) >= 3
}
