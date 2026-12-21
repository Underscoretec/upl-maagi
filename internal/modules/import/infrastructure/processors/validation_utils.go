package processors

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// isValidEmail performs basic email validation
func isValidEmail(email string) bool {
	// Basic email validation
	if len(email) < 3 || len(email) > 254 {
		return false
	}
	atIndex := strings.Index(email, "@")
	if atIndex < 1 || atIndex >= len(email)-1 {
		return false
	}
	// Check for dot after @
	dotIndex := strings.LastIndex(email, ".")
	if dotIndex < atIndex+2 || dotIndex >= len(email)-1 {
		return false
	}
	return true
}

// isValidLeaseRenterPhone validates international phone format for lease import
func isValidLeaseRenterPhone(phone string) bool {
	// Remove spaces and dashes
	cleaned := strings.ReplaceAll(strings.ReplaceAll(phone, " ", ""), "-", "")

	// Count only digits
	digitCount := 0
	for _, c := range cleaned {
		if c >= '0' && c <= '9' {
			digitCount++
		}
	}

	// International format: + followed by 10-15 digits
	if strings.HasPrefix(cleaned, "+") {
		return digitCount >= 10 && digitCount <= 15
	}

	// Local format: 8-10 digits
	return digitCount >= 8 && digitCount <= 10
}

// parseAmount parses an amount string to int64.
// Handles both integer amounts (like "150000") and decimal amounts (like "150000.00").
// For XOF (no subdivisions), 150000 → 150000.
func parseAmount(s string) (int64, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, fmt.Errorf("empty amount")
	}

	// Remove common formatting
	s = strings.ReplaceAll(s, " ", "")
	s = strings.ReplaceAll(s, ",", "")
	s = strings.ReplaceAll(s, "XOF", "")
	s = strings.ReplaceAll(s, "CFA", "")
	s = strings.TrimSpace(s)

	if s == "" {
		return 0, fmt.Errorf("empty amount after cleanup")
	}

	// Check if it contains a decimal point
	if strings.Contains(s, ".") {
		f, err := strconv.ParseFloat(s, 64)
		if err != nil {
			return 0, fmt.Errorf("invalid decimal amount: %w", err)
		}
		return int64(f), nil
	}

	// Parse as integer
	amount, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid integer amount: %w", err)
	}

	return amount, nil
}

// parseDate parses a date string in various formats
// minPlausibleYear is the earliest year an imported money movement may carry;
// anything earlier is a typo in the source file.
const minPlausibleYear = 1900

func parseDate(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, fmt.Errorf("empty date")
	}

	formats := []string{
		"2006-01-02",          // YYYY-MM-DD
		"2006/01/02",          // YYYY/MM/DD
		"02/01/2006",          // DD/MM/YYYY
		"02-01-2006",          // DD-MM-YYYY
		"01/02/2006",          // MM/DD/YYYY (US format)
		"01-02-2006",          // MM-DD-YYYY
		"2006-01-02 15:04:05", // With time
	}

	for _, format := range formats {
		t, err := time.Parse(format, s)
		if err == nil {
			return t, nil
		}
	}

	return time.Time{}, fmt.Errorf("invalid date format: %s", s)
}

// parseBool parses a boolean string with a default value
func parseBool(s string, defaultVal bool) bool {
	s = strings.ToLower(strings.TrimSpace(s))
	switch s {
	case "true", "yes", "1", "t", "y":
		return true
	case "false", "no", "0", "f", "n":
		return false
	default:
		return defaultVal
	}
}
