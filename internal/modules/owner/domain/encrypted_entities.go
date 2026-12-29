package domain

import (
	"time"

	"maagi/internal/shared/domain"
)

// OwnerFinancialAccount represents a financial account linked to an owner
// Maps to owner.owner_financial_accounts table with encrypted sensitive fields
type OwnerFinancialAccount struct {
	// Core fields
	ID        domain.ID `json:"id"`
	OwnerID   domain.ID `json:"owner_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	// Account Information
	AccountName string `json:"account_name"`
	AccountType string `json:"account_type"` // bank, mobile_money, cash, other
	BankName    string `json:"bank_name,omitempty"`

	// Sensitive fields - plaintext (will be deprecated after encryption migration)
	AccountNumber string `json:"-"` // Hidden from JSON, use masked version
	IBAN          string `json:"-"`
	SwiftCode     string `json:"-"`
	RoutingNumber string `json:"-"`

	// Encrypted sensitive fields (stored as JSON in BYTEA columns)
	AccountNumberEncrypted []byte `json:"-"`
	IBANEncrypted          []byte `json:"-"`
	SwiftCodeEncrypted     []byte `json:"-"`
	RoutingNumberEncrypted []byte `json:"-"`
	EncryptionKeyVersion   *int   `json:"-"`

	// Encryption migration status
	DataEncryptionStatus string `json:"data_encryption_status,omitempty"`

	// Status Flags
	IsPrimary bool `json:"is_primary"`
	IsActive  bool `json:"is_active"`

	// Additional Information
	Currency string `json:"currency"`
	Notes    string `json:"notes,omitempty"`
	// Label helps staff recognise the account ("Main account"); optional.
	Label string `json:"label,omitempty"`
}

// TableName returns the database table name
func (OwnerFinancialAccount) TableName() string {
	return "owner.owner_financial_accounts"
}

// NewOwnerFinancialAccount creates a new owner financial account
func NewOwnerFinancialAccount(ownerID domain.ID, accountName, accountType, bankName string) *OwnerFinancialAccount {
	now := time.Now()
	return &OwnerFinancialAccount{
		ID:                   domain.NewID(),
		OwnerID:              ownerID,
		CreatedAt:            now,
		UpdatedAt:            now,
		AccountName:          accountName,
		AccountType:          accountType,
		BankName:             bankName,
		Currency:             "XOF",
		IsActive:             true,
		IsPrimary:            false,
		DataEncryptionStatus: "plaintext",
	}
}

// IsEncrypted returns true if the sensitive data is encrypted
func (a *OwnerFinancialAccount) IsEncrypted() bool {
	return a.EncryptionKeyVersion != nil && *a.EncryptionKeyVersion > 0
}

// GetAccountNumberMasked returns a masked version of the account number
func (a *OwnerFinancialAccount) GetAccountNumberMasked() string {
	return maskSensitiveString(a.AccountNumber, 4)
}

// GetIBANMasked returns a masked version of the IBAN
func (a *OwnerFinancialAccount) GetIBANMasked() string {
	return maskSensitiveString(a.IBAN, 4)
}

// GetSwiftCodeMasked returns a masked version of the SWIFT code
func (a *OwnerFinancialAccount) GetSwiftCodeMasked() string {
	// SWIFT codes are typically short, show first 4 chars
	if len(a.SwiftCode) <= 4 {
		return a.SwiftCode
	}
	return a.SwiftCode[:4] + "****"
}

// GetRoutingNumberMasked returns a masked version of the routing number
func (a *OwnerFinancialAccount) GetRoutingNumberMasked() string {
	return maskSensitiveString(a.RoutingNumber, 4)
}

// OwnerIdentityData holds the encrypted identity fields for an Owner
// These fields are stored in the owner.owners table
type OwnerIdentityData struct {
	// Plaintext fields (will be deprecated after encryption migration)
	PassportNumber string `json:"-"` // Hidden from JSON
	NationalID     string `json:"-"`
	TaxID          string `json:"-"`

	// Encrypted fields
	PassportNumberEncrypted []byte `json:"-"`
	NationalIDEncrypted     []byte `json:"-"`
	TaxIDEncrypted          []byte `json:"-"`
	IdentityKeyVersion      *int   `json:"-"`

	// Encryption migration status
	DataEncryptionStatus string `json:"data_encryption_status,omitempty"`
}

// IsIdentityEncrypted returns true if the identity data is encrypted
func (d *OwnerIdentityData) IsIdentityEncrypted() bool {
	return d.IdentityKeyVersion != nil && *d.IdentityKeyVersion > 0
}

// GetPassportNumberMasked returns a masked version of the passport number
func (d *OwnerIdentityData) GetPassportNumberMasked() string {
	return maskSensitiveString(d.PassportNumber, 4)
}

// GetNationalIDMasked returns a masked version of the national ID
func (d *OwnerIdentityData) GetNationalIDMasked() string {
	return maskSensitiveString(d.NationalID, 4)
}

// GetTaxIDMasked returns a masked version of the tax ID
func (d *OwnerIdentityData) GetTaxIDMasked() string {
	return maskSensitiveString(d.TaxID, 4)
}

// maskSensitiveString masks a string showing only the last N characters
func maskSensitiveString(value string, visibleChars int) string {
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

// EncryptionStatus constants for tracking migration progress
const (
	EncryptionStatusPlaintext = "plaintext"
	EncryptionStatusEncrypted = "encrypted"
	EncryptionStatusMigrating = "migrating"
)

// SensitiveFieldType identifies the type of sensitive field for audit purposes
type SensitiveFieldType string

const (
	SensitiveFieldAccountNumber  SensitiveFieldType = "account_number"
	SensitiveFieldIBAN           SensitiveFieldType = "iban"
	SensitiveFieldSwiftCode      SensitiveFieldType = "swift_code"
	SensitiveFieldRoutingNumber  SensitiveFieldType = "routing_number"
	SensitiveFieldPassportNumber SensitiveFieldType = "passport_number"
	SensitiveFieldNationalID     SensitiveFieldType = "national_id"
	SensitiveFieldTaxID          SensitiveFieldType = "tax_id"
)

// EncryptedOwnerFields extends Owner with encrypted identity fields
// Use this when loading owner data that requires encryption support
type EncryptedOwnerFields struct {
	// Encrypted identity fields
	PassportNumberEncrypted []byte `json:"-"`
	NationalIDEncrypted     []byte `json:"-"`
	TaxIDEncrypted          []byte `json:"-"`
	IdentityKeyVersion      *int   `json:"-"`
	DataEncryptionStatus    string `json:"-"`
}
