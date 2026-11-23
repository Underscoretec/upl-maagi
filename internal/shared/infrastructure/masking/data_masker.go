package masking

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

// MaskingLevel represents different levels of data masking
type MaskingLevel string

const (
	// LevelFull - All characters visible (no masking)
	LevelFull MaskingLevel = "full"

	// LevelPartial - Only last N characters visible
	LevelPartial MaskingLevel = "partial"

	// LevelHidden - All characters hidden
	LevelHidden MaskingLevel = "hidden"
)

// MaskingOptions configures masking behavior
type MaskingOptions struct {
	Level           MaskingLevel
	VisibleChars    int    // Number of characters to show (from end for partial)
	MaskChar        rune   // Character to use for masking (default: *)
	PreserveLength  bool   // If true, masked output has same length as input
	MinMaskedChars  int    // Minimum number of masked characters to show
}

// DefaultOptions returns default masking options
func DefaultOptions() MaskingOptions {
	return MaskingOptions{
		Level:          LevelPartial,
		VisibleChars:   4,
		MaskChar:       '*',
		PreserveLength: false,
		MinMaskedChars: 4,
	}
}

// DataMasker provides utilities for masking sensitive data
type DataMasker struct {
	options MaskingOptions
}

// NewDataMasker creates a new DataMasker with the given options
func NewDataMasker(options MaskingOptions) *DataMasker {
	if options.MaskChar == 0 {
		options.MaskChar = '*'
	}
	if options.MinMaskedChars == 0 {
		options.MinMaskedChars = 4
	}
	return &DataMasker{options: options}
}

// Mask applies masking to a string based on the configured options
func (m *DataMasker) Mask(value string) string {
	if value == "" {
		return ""
	}

	switch m.options.Level {
	case LevelFull:
		return value
	case LevelHidden:
		return m.maskAll(value)
	case LevelPartial:
		return m.maskPartial(value)
	default:
		return m.maskPartial(value)
	}
}

// maskAll replaces all characters with the mask character
func (m *DataMasker) maskAll(value string) string {
	if m.options.PreserveLength {
		return strings.Repeat(string(m.options.MaskChar), utf8.RuneCountInString(value))
	}
	return strings.Repeat(string(m.options.MaskChar), m.options.MinMaskedChars)
}

// maskPartial shows only the last N characters
func (m *DataMasker) maskPartial(value string) string {
	runes := []rune(value)
	length := len(runes)

	if length <= m.options.VisibleChars {
		return strings.Repeat(string(m.options.MaskChar), m.options.MinMaskedChars)
	}

	visiblePart := string(runes[length-m.options.VisibleChars:])
	maskedLength := length - m.options.VisibleChars

	if !m.options.PreserveLength {
		maskedLength = m.options.MinMaskedChars
	}

	return strings.Repeat(string(m.options.MaskChar), maskedLength) + visiblePart
}

// MaskAccountNumber masks a bank account number showing only last 4 digits
func MaskAccountNumber(accountNumber string) string {
	masker := NewDataMasker(MaskingOptions{
		Level:          LevelPartial,
		VisibleChars:   4,
		MaskChar:       '*',
		PreserveLength: false,
		MinMaskedChars: 4,
	})
	return masker.Mask(accountNumber)
}

// MaskIBAN masks an IBAN showing only last 4 characters
func MaskIBAN(iban string) string {
	masker := NewDataMasker(MaskingOptions{
		Level:          LevelPartial,
		VisibleChars:   4,
		MaskChar:       '*',
		PreserveLength: false,
		MinMaskedChars: 4,
	})
	return masker.Mask(iban)
}

// MaskSwiftCode masks a SWIFT code showing only first 4 characters
func MaskSwiftCode(swiftCode string) string {
	if swiftCode == "" {
		return ""
	}
	runes := []rune(swiftCode)
	if len(runes) <= 4 {
		return swiftCode
	}
	return string(runes[:4]) + strings.Repeat("*", len(runes)-4)
}

// MaskPassportNumber masks a passport number showing only last 4 characters
func MaskPassportNumber(passportNumber string) string {
	masker := NewDataMasker(MaskingOptions{
		Level:          LevelPartial,
		VisibleChars:   4,
		MaskChar:       '*',
		PreserveLength: false,
		MinMaskedChars: 4,
	})
	return masker.Mask(passportNumber)
}

// MaskNationalID masks a national ID showing only last 4 characters
func MaskNationalID(nationalID string) string {
	masker := NewDataMasker(MaskingOptions{
		Level:          LevelPartial,
		VisibleChars:   4,
		MaskChar:       '*',
		PreserveLength: false,
		MinMaskedChars: 4,
	})
	return masker.Mask(nationalID)
}

// MaskTaxID masks a tax ID showing only last 4 characters
func MaskTaxID(taxID string) string {
	masker := NewDataMasker(MaskingOptions{
		Level:          LevelPartial,
		VisibleChars:   4,
		MaskChar:       '*',
		PreserveLength: false,
		MinMaskedChars: 4,
	})
	return masker.Mask(taxID)
}

// MaskEmail partially masks an email address
// john.doe@example.com -> j****@example.com
func MaskEmail(email string) string {
	if email == "" {
		return ""
	}

	parts := strings.Split(email, "@")
	if len(parts) != 2 {
		return email // Invalid email format, return as-is
	}

	localPart := parts[0]
	domain := parts[1]

	if len(localPart) <= 1 {
		return localPart + "****@" + domain
	}

	return string(localPart[0]) + strings.Repeat("*", 4) + "@" + domain
}

// MaskPhoneNumber masks a phone number showing only last 4 digits
func MaskPhoneNumber(phone string) string {
	if phone == "" {
		return ""
	}

	// Remove non-digit characters for counting
	digitsOnly := regexp.MustCompile(`[^0-9]`).ReplaceAllString(phone, "")

	if len(digitsOnly) <= 4 {
		return "****"
	}

	// Show only last 4 digits
	return "****" + digitsOnly[len(digitsOnly)-4:]
}

// GetLast4 returns the last 4 characters of a string, or empty if too short
func GetLast4(value string) string {
	if value == "" {
		return ""
	}
	runes := []rune(value)
	if len(runes) <= 4 {
		return ""
	}
	return string(runes[len(runes)-4:])
}

// GetFirst4 returns the first 4 characters of a string
func GetFirst4(value string) string {
	if value == "" {
		return ""
	}
	runes := []rune(value)
	if len(runes) <= 4 {
		return value
	}
	return string(runes[:4])
}

// HasValue returns true if the string is non-empty (for presence indicators)
func HasValue(value string) bool {
	return value != ""
}

// SensitiveField represents a field with masking applied
type SensitiveField struct {
	HasValue  bool   `json:"has_value"`
	Masked    string `json:"masked,omitempty"`
	Last4     string `json:"last4,omitempty"`
	First4    string `json:"first4,omitempty"`
	IsEncrypted bool `json:"is_encrypted,omitempty"`
}

// NewSensitiveField creates a masked representation of a sensitive field
func NewSensitiveField(value string, isEncrypted bool) SensitiveField {
	return SensitiveField{
		HasValue:    HasValue(value),
		Masked:      MaskAccountNumber(value),
		Last4:       GetLast4(value),
		IsEncrypted: isEncrypted,
	}
}

// NewSensitiveFieldFirst4 creates a masked representation showing first 4 chars
func NewSensitiveFieldFirst4(value string, isEncrypted bool) SensitiveField {
	return SensitiveField{
		HasValue:    HasValue(value),
		First4:      GetFirst4(value),
		IsEncrypted: isEncrypted,
	}
}
