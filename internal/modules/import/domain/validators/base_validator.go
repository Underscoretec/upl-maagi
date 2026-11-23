package validators

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	importDomain "maagi/internal/modules/import/domain"
)

// CSVValidator defines the interface for CSV validators
type CSVValidator interface {
	Validate(row int, record map[string]string) []importDomain.ValidationError
	GetRequiredHeaders() []string
	GetOptionalHeaders() []string
}

// BaseValidator provides common validation functions
type BaseValidator struct{}

// ValidateRequired checks if a required field is present
func (v *BaseValidator) ValidateRequired(row int, column, value string) *importDomain.ValidationError {
	if strings.TrimSpace(value) == "" {
		return &importDomain.ValidationError{
			Row:     row,
			Column:  column,
			Value:   value,
			Message: fmt.Sprintf("%s is required", column),
		}
	}
	return nil
}

// ValidateEmail validates an email address
func (v *BaseValidator) ValidateEmail(row int, column, value string) *importDomain.ValidationError {
	if value == "" {
		return nil // Use ValidateRequired for required check
	}

	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
	if !emailRegex.MatchString(value) {
		return &importDomain.ValidationError{
			Row:     row,
			Column:  column,
			Value:   value,
			Message: "Invalid email format",
		}
	}
	return nil
}

// ValidatePhone validates a phone number (Canadian format)
func (v *BaseValidator) ValidatePhone(row int, column, value string) *importDomain.ValidationError {
	if value == "" {
		return nil // Use ValidateRequired for required check
	}

	// Remove common formatting characters
	cleaned := strings.NewReplacer("-", "", " ", "", "(", "", ")", "", "+", "").Replace(value)

	// Check if it's a valid Canadian phone number (10 or 11 digits)
	if len(cleaned) != 10 && len(cleaned) != 11 {
		return &importDomain.ValidationError{
			Row:     row,
			Column:  column,
			Value:   value,
			Message: "Invalid phone number format (expected 10 or 11 digits)",
		}
	}

	// Validate all characters are digits
	for _, char := range cleaned {
		if char < '0' || char > '9' {
			return &importDomain.ValidationError{
				Row:     row,
				Column:  column,
				Value:   value,
				Message: "Phone number must contain only digits",
			}
		}
	}

	return nil
}

// ValidatePostalCode validates a Canadian postal code
func (v *BaseValidator) ValidatePostalCode(row int, column, value string) *importDomain.ValidationError {
	if value == "" {
		return nil // Use ValidateRequired for required check
	}

	// Canadian postal code format: A1A 1A1 or A1A1A1
	postalRegex := regexp.MustCompile(`^[A-Za-z]\d[A-Za-z][ -]?\d[A-Za-z]\d$`)
	if !postalRegex.MatchString(value) {
		return &importDomain.ValidationError{
			Row:     row,
			Column:  column,
			Value:   value,
			Message: "Invalid postal code format (expected: A1A 1A1)",
		}
	}
	return nil
}

// ValidateProvince validates a Canadian province code
func (v *BaseValidator) ValidateProvince(row int, column, value string) *importDomain.ValidationError {
	if value == "" {
		return nil // Use ValidateRequired for required check
	}

	validProvinces := map[string]bool{
		"AB": true, "BC": true, "MB": true, "NB": true, "NL": true,
		"NS": true, "NT": true, "NU": true, "ON": true, "PE": true,
		"QC": true, "SK": true, "YT": true,
	}

	upperValue := strings.ToUpper(strings.TrimSpace(value))
	if !validProvinces[upperValue] {
		return &importDomain.ValidationError{
			Row:     row,
			Column:  column,
			Value:   value,
			Message: "Invalid province code (must be a valid Canadian province)",
		}
	}
	return nil
}

// ValidateLanguage validates a language code
func (v *BaseValidator) ValidateLanguage(row int, column, value string) *importDomain.ValidationError {
	if value == "" {
		return nil // Use ValidateRequired for required check
	}

	lowerValue := strings.ToLower(strings.TrimSpace(value))
	if lowerValue != "en" && lowerValue != "fr" {
		return &importDomain.ValidationError{
			Row:     row,
			Column:  column,
			Value:   value,
			Message: "Invalid language code (must be 'en' or 'fr')",
		}
	}
	return nil
}

// ValidateDate validates a date in YYYY-MM-DD format
func (v *BaseValidator) ValidateDate(row int, column, value string) *importDomain.ValidationError {
	if value == "" {
		return nil // Use ValidateRequired for required check
	}

	_, err := time.Parse("2006-01-02", value)
	if err != nil {
		return &importDomain.ValidationError{
			Row:     row,
			Column:  column,
			Value:   value,
			Message: "Invalid date format (expected: YYYY-MM-DD)",
		}
	}
	return nil
}

// ValidateInteger validates an integer value
func (v *BaseValidator) ValidateInteger(row int, column, value string) *importDomain.ValidationError {
	if value == "" {
		return nil // Use ValidateRequired for required check
	}

	_, err := strconv.Atoi(value)
	if err != nil {
		return &importDomain.ValidationError{
			Row:     row,
			Column:  column,
			Value:   value,
			Message: "Invalid integer value",
		}
	}
	return nil
}

// ValidateDecimal validates a decimal value
func (v *BaseValidator) ValidateDecimal(row int, column, value string) *importDomain.ValidationError {
	if value == "" {
		return nil // Use ValidateRequired for required check
	}

	_, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return &importDomain.ValidationError{
			Row:     row,
			Column:  column,
			Value:   value,
			Message: "Invalid decimal value",
		}
	}
	return nil
}

// ValidatePositiveInteger validates a positive integer value
func (v *BaseValidator) ValidatePositiveInteger(row int, column, value string) *importDomain.ValidationError {
	if value == "" {
		return nil // Use ValidateRequired for required check
	}

	intValue, err := strconv.Atoi(value)
	if err != nil {
		return &importDomain.ValidationError{
			Row:     row,
			Column:  column,
			Value:   value,
			Message: "Invalid integer value",
		}
	}

	if intValue < 0 {
		return &importDomain.ValidationError{
			Row:     row,
			Column:  column,
			Value:   value,
			Message: "Value must be positive",
		}
	}
	return nil
}

// ValidateEnumValue validates that a value is in a list of allowed values
func (v *BaseValidator) ValidateEnumValue(row int, column, value string, allowedValues []string) *importDomain.ValidationError {
	if value == "" {
		return nil // Use ValidateRequired for required check
	}

	lowerValue := strings.ToLower(strings.TrimSpace(value))
	for _, allowed := range allowedValues {
		if strings.ToLower(allowed) == lowerValue {
			return nil
		}
	}

	return &importDomain.ValidationError{
		Row:     row,
		Column:  column,
		Value:   value,
		Message: fmt.Sprintf("Invalid value (allowed: %s)", strings.Join(allowedValues, ", ")),
	}
}

// ValidateMaxLength validates that a string doesn't exceed maximum length
func (v *BaseValidator) ValidateMaxLength(row int, column, value string, maxLength int) *importDomain.ValidationError {
	if value == "" {
		return nil // Use ValidateRequired for required check
	}

	if len(value) > maxLength {
		return &importDomain.ValidationError{
			Row:     row,
			Column:  column,
			Value:   value,
			Message: fmt.Sprintf("Value exceeds maximum length of %d characters", maxLength),
		}
	}
	return nil
}
