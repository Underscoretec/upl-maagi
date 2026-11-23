package domain

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// GenerateUniqueCode generates a unique code with prefix and timestamp
func GenerateUniqueCode(prefix string, timestamp int64) string {
	// Generate random suffix
	randomBytes := make([]byte, 4)
	rand.Read(randomBytes)
	suffix := hex.EncodeToString(randomBytes)
	
	return fmt.Sprintf("%s_%d_%s", prefix, timestamp, strings.ToUpper(suffix))
}

// FormatCurrency formats a monetary amount with currency symbol
func FormatCurrency(amount float64, symbol string, separator string) string {
	// Format with 2 decimal places
	amountStr := fmt.Sprintf("%.2f", amount)
	
	// Add thousand separators if needed
	parts := strings.Split(amountStr, ".")
	integerPart := parts[0]
	decimalPart := "00"
	if len(parts) > 1 {
		decimalPart = parts[1]
	}
	
	// Add thousand separators
	if len(integerPart) > 3 {
		var result []string
		for i, char := range integerPart {
			if i > 0 && (len(integerPart)-i)%3 == 0 {
				result = append(result, " ")
			}
			result = append(result, string(char))
		}
		integerPart = strings.Join(result, "")
	}
	
	formatted := integerPart + "." + decimalPart
	
	// Add symbol based on separator
	if separator == "" {
		return symbol + formatted
	} else {
		return formatted + separator + symbol
	}
}

// BaseEntity represents a basic domain entity (simplified version)
type BaseEntity struct {
	Entity
}

// NewBaseEntity creates a new base entity
func NewBaseEntity(id, tenantID, createdBy ID) BaseEntity {
	return BaseEntity{
		Entity: NewEntity(id, tenantID, createdBy),
	}
}

// ValidateRequired checks if a required field is not empty
func ValidateRequired(value string, fieldName string) error {
	if strings.TrimSpace(value) == "" {
		return NewDomainError("required_field_missing", fmt.Sprintf("%s is required", fieldName))
	}
	return nil
}

// ValidateEmail validates an email address format
func ValidateEmail(email string) error {
	if email == "" {
		return nil // Allow empty emails unless specifically required
	}
	
	// Basic email validation
	if !strings.Contains(email, "@") || !strings.Contains(email, ".") {
		return NewDomainError("invalid_email", "Invalid email format")
	}
	
	return nil
}

// ValidatePhoneNumber validates a phone number format (basic)
func ValidatePhoneNumber(phone string) error {
	if phone == "" {
		return nil // Allow empty phones unless specifically required
	}
	
	// Remove common formatting characters
	cleaned := strings.ReplaceAll(phone, " ", "")
	cleaned = strings.ReplaceAll(cleaned, "-", "")
	cleaned = strings.ReplaceAll(cleaned, "(", "")
	cleaned = strings.ReplaceAll(cleaned, ")", "")
	
	// Basic validation: should start with + and have at least 10 digits
	if !strings.HasPrefix(cleaned, "+") {
		return NewDomainError("invalid_phone", "Phone number must start with country code (+)")
	}
	
	// Remove the + and check if remaining are digits
	digits := cleaned[1:]
	if len(digits) < 10 {
		return NewDomainError("invalid_phone", "Phone number too short")
	}
	
	for _, char := range digits {
		if char < '0' || char > '9' {
			return NewDomainError("invalid_phone", "Phone number must contain only digits after country code")
		}
	}
	
	return nil
}

// ParseTimestamp parses a timestamp string to time.Time
func ParseTimestamp(timestamp string) (time.Time, error) {
	// Try common timestamp formats
	formats := []string{
		time.RFC3339,
		"2006-01-02T15:04:05Z",
		"2006-01-02 15:04:05",
		"2006-01-02",
	}
	
	for _, format := range formats {
		if t, err := time.Parse(format, timestamp); err == nil {
			return t, nil
		}
	}
	
	// Try parsing as Unix timestamp
	if unix, err := strconv.ParseInt(timestamp, 10, 64); err == nil {
		return time.Unix(unix, 0), nil
	}
	
	return time.Time{}, fmt.Errorf("unable to parse timestamp: %s", timestamp)
}

// GenerateReferenceNumber generates a reference number with checksum
func GenerateReferenceNumber(prefix string) string {
	timestamp := time.Now().Unix()
	randomBytes := make([]byte, 2)
	rand.Read(randomBytes)
	
	base := fmt.Sprintf("%s%d%s", prefix, timestamp, hex.EncodeToString(randomBytes))
	
	// Simple checksum
	var sum int
	for _, char := range base {
		sum += int(char)
	}
	checksum := sum % 100
	
	return fmt.Sprintf("%s%02d", base, checksum)
}

// TruncateString truncates a string to specified length
func TruncateString(s string, maxLength int) string {
	if len(s) <= maxLength {
		return s
	}
	
	if maxLength <= 3 {
		return s[:maxLength]
	}
	
	return s[:maxLength-3] + "..."
}

// SafeDivide performs division with zero check
func SafeDivide(numerator, denominator float64) float64 {
	if denominator == 0 {
		return 0
	}
	return numerator / denominator
}

// CalculatePercentage calculates percentage safely
func CalculatePercentage(part, total float64) float64 {
	if total == 0 {
		return 0
	}
	return (part / total) * 100
}