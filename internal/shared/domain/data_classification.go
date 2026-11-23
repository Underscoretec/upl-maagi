package domain

// DataClassification represents the sensitivity level of data
type DataClassification string

const (
	// ClassificationCritical - Data that could cause severe harm if exposed
	// Examples: Passport numbers, National ID numbers, Full bank account details
	// Controls: Encryption + Audit + MFA + Limited access
	ClassificationCritical DataClassification = "CRITICAL"

	// ClassificationHigh - Sensitive personal or financial data
	// Examples: Tax IDs, Date of birth, Bank statements
	// Controls: Encryption + Audit + Role-based access
	ClassificationHigh DataClassification = "HIGH"

	// ClassificationMedium - Personal data with limited sensitivity
	// Examples: Email, Phone, Address
	// Controls: Access control + Audit on modification
	ClassificationMedium DataClassification = "MEDIUM"

	// ClassificationLow - Non-sensitive business data
	// Examples: Property descriptions, Listing details
	// Controls: Standard access controls
	ClassificationLow DataClassification = "LOW"
)

// String returns the string representation of the classification
func (c DataClassification) String() string {
	return string(c)
}

// IsValid checks if the classification is a valid value
func (c DataClassification) IsValid() bool {
	switch c {
	case ClassificationCritical, ClassificationHigh, ClassificationMedium, ClassificationLow:
		return true
	default:
		return false
	}
}

// RequiresEncryption returns true if the classification requires encryption at rest
func (c DataClassification) RequiresEncryption() bool {
	return c == ClassificationCritical || c == ClassificationHigh
}

// RequiresAudit returns true if the classification requires audit logging on access
func (c DataClassification) RequiresAudit() bool {
	return c == ClassificationCritical || c == ClassificationHigh
}

// RequiresMFA returns true if the classification requires MFA for access
func (c DataClassification) RequiresMFA() bool {
	return c == ClassificationCritical
}

// SensitiveFieldClassification maps field names to their data classification
var SensitiveFieldClassification = map[string]DataClassification{
	// Critical - requires encryption + full audit
	"passport_number":   ClassificationCritical,
	"national_id":       ClassificationCritical,
	"account_number":    ClassificationCritical,
	"iban":              ClassificationCritical,
	"swift_code":        ClassificationCritical,
	"routing_number":    ClassificationCritical,
	"id_document_image": ClassificationCritical,

	// High - requires encryption
	"tax_id":         ClassificationHigh,
	"date_of_birth":  ClassificationHigh,
	"place_of_birth": ClassificationHigh,
	"bank_statement": ClassificationHigh,

	// Medium - access controlled
	"email":        ClassificationMedium,
	"phone_number": ClassificationMedium,
	"address":      ClassificationMedium,

	// Low - standard protection
	"first_name":  ClassificationLow,
	"last_name":   ClassificationLow,
	"nationality": ClassificationLow,
}

// GetFieldClassification returns the classification for a given field name
// Returns ClassificationLow if the field is not found in the registry
func GetFieldClassification(fieldName string) DataClassification {
	if classification, ok := SensitiveFieldClassification[fieldName]; ok {
		return classification
	}
	return ClassificationLow
}

// IsSensitiveField returns true if the field requires special handling
func IsSensitiveField(fieldName string) bool {
	classification := GetFieldClassification(fieldName)
	return classification == ClassificationCritical || classification == ClassificationHigh
}
