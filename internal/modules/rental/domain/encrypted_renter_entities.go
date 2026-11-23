package domain

import (
	"time"

	"maagi/internal/shared/domain"
)

// RenterIdentityData holds the encrypted identity fields for a Renter
// These fields are stored in the rental.renter_profiles table
type RenterIdentityData struct {
	// Plaintext fields (will be deprecated after encryption migration)
	// The renter_profiles table already has id_number and id_type columns
	PassportNumber string `json:"-"` // Hidden from JSON - stored as passport_number_encrypted
	NationalID     string `json:"-"` // Hidden from JSON - stored as national_id_encrypted

	// Encrypted fields (stored as JSON in BYTEA columns)
	PassportNumberEncrypted []byte `json:"-"`
	NationalIDEncrypted     []byte `json:"-"`
	IdentityKeyVersion      *int   `json:"-"`

	// Encryption migration status
	DataEncryptionStatus string `json:"data_encryption_status,omitempty"`

	// Identity document details (non-sensitive metadata)
	IDType           string     `json:"id_type,omitempty"`            // passport, national_id, driver_license
	IDExpiryDate     *time.Time `json:"id_expiry_date,omitempty"`     // From existing column
	IDIssuingCountry string     `json:"id_issuing_country,omitempty"` // ISO 3166-1 alpha-3
	IDIssueDate      *time.Time `json:"id_issue_date,omitempty"`      // When the ID was issued

	// Verification tracking
	IDVerificationStatus string     `json:"id_verification_status,omitempty"`
	IDVerifiedBy         *domain.ID `json:"id_verified_by,omitempty"`
	IDVerifiedAt         *time.Time `json:"id_verified_at,omitempty"`
}

// IDVerificationStatus constants
const (
	IDVerificationStatusPending  = "pending"
	IDVerificationStatusVerified = "verified"
	IDVerificationStatusRejected = "rejected"
	IDVerificationStatusExpired  = "expired"
)

// IsIdentityEncrypted returns true if the identity data is encrypted
func (d *RenterIdentityData) IsIdentityEncrypted() bool {
	return d.IdentityKeyVersion != nil && *d.IdentityKeyVersion > 0
}

// GetPassportNumberMasked returns a masked version of the passport number
func (d *RenterIdentityData) GetPassportNumberMasked() string {
	return maskRenterSensitiveString(d.PassportNumber, 4)
}

// GetNationalIDMasked returns a masked version of the national ID
func (d *RenterIdentityData) GetNationalIDMasked() string {
	return maskRenterSensitiveString(d.NationalID, 4)
}

// IsIDExpired checks if the identity document has expired
func (d *RenterIdentityData) IsIDExpired() bool {
	if d.IDExpiryDate == nil {
		return false
	}
	return d.IDExpiryDate.Before(time.Now())
}

// IsIDExpiringSoon checks if the identity document expires within the specified days
func (d *RenterIdentityData) IsIDExpiringSoon(daysAhead int) bool {
	if d.IDExpiryDate == nil {
		return false
	}
	warningDate := time.Now().AddDate(0, 0, daysAhead)
	return d.IDExpiryDate.Before(warningDate)
}

// CanVerify checks if the identity can be verified (has required data)
func (d *RenterIdentityData) CanVerify() bool {
	hasID := (d.PassportNumberEncrypted != nil && len(d.PassportNumberEncrypted) > 0) ||
		(d.NationalIDEncrypted != nil && len(d.NationalIDEncrypted) > 0) ||
		d.PassportNumber != "" ||
		d.NationalID != ""

	return hasID && d.IDType != ""
}

// maskRenterSensitiveString masks a string showing only the last N characters
func maskRenterSensitiveString(value string, visibleChars int) string {
	if value == "" {
		return ""
	}
	if len(value) <= visibleChars {
		return "****"
	}
	masked := ""
	for i := 0; i < len(value)-visibleChars; i++ {
		masked += "*"
	}
	return masked + value[len(value)-visibleChars:]
}

// RenterEncryptionStatus constants for tracking migration progress
const (
	RenterEncryptionStatusPlaintext = "plaintext"
	RenterEncryptionStatusEncrypted = "encrypted"
	RenterEncryptionStatusMigrating = "migrating"
)

// RenterSensitiveFieldType identifies the type of sensitive field for audit purposes
type RenterSensitiveFieldType string

const (
	RenterSensitiveFieldPassportNumber RenterSensitiveFieldType = "passport_number"
	RenterSensitiveFieldNationalID     RenterSensitiveFieldType = "national_id"
)

// EncryptedRenterFields extends RenterProfile with encrypted identity fields
// Use this when loading renter data that requires encryption support
type EncryptedRenterFields struct {
	// Encrypted identity fields
	PassportNumberEncrypted []byte `json:"-"`
	NationalIDEncrypted     []byte `json:"-"`
	IdentityKeyVersion      *int   `json:"-"`
	DataEncryptionStatus    string `json:"-"`

	// Additional identity metadata
	IDIssuingCountry     string     `json:"-"`
	IDIssueDate          *time.Time `json:"-"`
	IDVerificationStatus string     `json:"-"`
	IDVerifiedBy         *domain.ID `json:"-"`
	IDVerifiedAt         *time.Time `json:"-"`
}

// RenterIdentityMaskedResponse is the DTO for returning masked identity data
type RenterIdentityMaskedResponse struct {
	IDType               string `json:"id_type,omitempty"`
	IDNumberMasked       string `json:"id_number_masked,omitempty"`
	IDExpiryDate         string `json:"id_expiry_date,omitempty"`
	IDIssuingCountry     string `json:"id_issuing_country,omitempty"`
	IDVerificationStatus string `json:"id_verification_status,omitempty"`
	IsExpired            bool   `json:"is_expired,omitempty"`
	IsExpiringSoon       bool   `json:"is_expiring_soon,omitempty"` // Within 90 days
}

// RenterIdentityFullResponse is the DTO for returning full identity data (authorized users only)
type RenterIdentityFullResponse struct {
	IDType               string `json:"id_type,omitempty"`
	PassportNumber       string `json:"passport_number,omitempty"`
	NationalID           string `json:"national_id,omitempty"`
	IDNumber             string `json:"id_number,omitempty"` // Legacy field - maps to either passport or national ID
	IDExpiryDate         string `json:"id_expiry_date,omitempty"`
	IDIssueDate          string `json:"id_issue_date,omitempty"`
	IDIssuingCountry     string `json:"id_issuing_country,omitempty"`
	IDVerificationStatus string `json:"id_verification_status,omitempty"`
	IDVerifiedBy         string `json:"id_verified_by,omitempty"`
	IDVerifiedAt         string `json:"id_verified_at,omitempty"`
	IsExpired            bool   `json:"is_expired"`
	DataEncryptionStatus string `json:"data_encryption_status,omitempty"`
}

// ToMaskedResponse converts RenterIdentityData to a masked response
func (d *RenterIdentityData) ToMaskedResponse() RenterIdentityMaskedResponse {
	response := RenterIdentityMaskedResponse{
		IDType:               d.IDType,
		IDVerificationStatus: d.IDVerificationStatus,
		IsExpired:            d.IsIDExpired(),
		IsExpiringSoon:       d.IsIDExpiringSoon(90),
		IDIssuingCountry:     d.IDIssuingCountry,
	}

	// Determine which ID to mask based on type
	switch d.IDType {
	case "passport":
		response.IDNumberMasked = d.GetPassportNumberMasked()
	case "national_id", "driver_license":
		response.IDNumberMasked = d.GetNationalIDMasked()
	default:
		// If no type specified, try to mask whatever is available
		if d.PassportNumber != "" {
			response.IDNumberMasked = d.GetPassportNumberMasked()
		} else if d.NationalID != "" {
			response.IDNumberMasked = d.GetNationalIDMasked()
		}
	}

	if d.IDExpiryDate != nil {
		response.IDExpiryDate = d.IDExpiryDate.Format("2006-01-02")
	}

	return response
}

// ToFullResponse converts RenterIdentityData to a full response (for authorized users)
func (d *RenterIdentityData) ToFullResponse() RenterIdentityFullResponse {
	response := RenterIdentityFullResponse{
		IDType:               d.IDType,
		PassportNumber:       d.PassportNumber,
		NationalID:           d.NationalID,
		IDVerificationStatus: d.IDVerificationStatus,
		IsExpired:            d.IsIDExpired(),
		DataEncryptionStatus: d.DataEncryptionStatus,
		IDIssuingCountry:     d.IDIssuingCountry,
	}

	// Set legacy ID number field
	if d.PassportNumber != "" {
		response.IDNumber = d.PassportNumber
	} else if d.NationalID != "" {
		response.IDNumber = d.NationalID
	}

	if d.IDExpiryDate != nil {
		response.IDExpiryDate = d.IDExpiryDate.Format("2006-01-02")
	}

	if d.IDIssueDate != nil {
		response.IDIssueDate = d.IDIssueDate.Format("2006-01-02")
	}

	if d.IDVerifiedBy != nil {
		response.IDVerifiedBy = d.IDVerifiedBy.String()
	}

	if d.IDVerifiedAt != nil {
		response.IDVerifiedAt = d.IDVerifiedAt.Format(time.RFC3339)
	}

	return response
}
