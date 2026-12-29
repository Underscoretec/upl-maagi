package services

import (
	"time"

	"maagi/internal/shared/domain"
)

// RedactedBankAccountResponse represents a bank account response with sensitive data masked
// Use this for standard API responses where full data access is not required
type RedactedBankAccountResponse struct {
	ID                 domain.ID `json:"id"`
	OwnerID            domain.ID `json:"owner_id"`
	BankName           string    `json:"bank_name"`
	BankCode           string    `json:"bank_code,omitempty"`
	AccountNumberLast4 string    `json:"account_number_last4"` // Only last 4 digits visible
	AccountHolderName  string    `json:"account_holder_name"`
	AccountType        string    `json:"account_type"`
	IBANLast4          string    `json:"iban_last4,omitempty"` // Only last 4 characters visible
	IsActive           bool      `json:"is_active"`
	IsPrimary          bool      `json:"is_primary"`
	IsVerified         bool      `json:"is_verified"`
	Currency           string    `json:"currency"`
	Notes              string    `json:"notes,omitempty"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
	IsEncrypted        bool      `json:"is_encrypted"` // Indicates if data is encrypted at rest
}

// FullBankAccountResponse represents a bank account response with full unmasked data
// Only use this when the user has explicit permission to view full financial data
// Access to this response type should be audited
type FullBankAccountResponse struct {
	ID                domain.ID `json:"id"`
	OwnerID           domain.ID `json:"owner_id"`
	BankName          string    `json:"bank_name"`
	BankCode          string    `json:"bank_code,omitempty"`
	AccountNumber     string    `json:"account_number"`
	AccountHolderName string    `json:"account_holder_name"`
	AccountType       string    `json:"account_type"`
	IBAN              string    `json:"iban,omitempty"`
	SwiftCode         string    `json:"swift_code,omitempty"`
	RoutingNumber     string    `json:"routing_number,omitempty"`
	IsActive          bool      `json:"is_active"`
	IsPrimary         bool      `json:"is_primary"`
	IsVerified        bool      `json:"is_verified"`
	Currency          string    `json:"currency"`
	Notes             string    `json:"notes,omitempty"`
	Label             string    `json:"label,omitempty"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

// RedactedOwnerIdentityResponse represents owner identity data with sensitive fields masked
type RedactedOwnerIdentityResponse struct {
	OwnerID             domain.ID `json:"owner_id"`
	HasPassportNumber   bool      `json:"has_passport_number"`
	PassportNumberLast4 string    `json:"passport_number_last4,omitempty"` // Only last 4 chars
	HasNationalID       bool      `json:"has_national_id"`
	NationalIDLast4     string    `json:"national_id_last4,omitempty"` // Only last 4 chars
	HasTaxID            bool      `json:"has_tax_id"`
	TaxIDLast4          string    `json:"tax_id_last4,omitempty"` // Only last 4 chars
	IsEncrypted         bool      `json:"is_encrypted"`           // Indicates if data is encrypted at rest
}

// FullOwnerIdentityResponse represents owner identity data with full unmasked data
// Only use this when the user has explicit permission to view identity documents
// Access to this response type should be audited
type FullOwnerIdentityResponse struct {
	OwnerID        domain.ID `json:"owner_id"`
	PassportNumber string    `json:"passport_number,omitempty"`
	NationalID     string    `json:"national_id,omitempty"`
	TaxID          string    `json:"tax_id,omitempty"`
}

// RedactedTaxInfoResponse represents tax information with sensitive data masked
type RedactedTaxInfoResponse struct {
	TaxIDLast4 string   `json:"tax_id_last4,omitempty"` // Only last 4 characters visible
	HasTaxID   bool     `json:"has_tax_id"`
	TaxType    string   `json:"tax_type"`
	TaxRate    *float64 `json:"tax_rate,omitempty"`
}

// FullTaxInfoResponse represents tax information with full unmasked data
type FullTaxInfoResponse struct {
	TaxID   string   `json:"tax_id"`
	TaxType string   `json:"tax_type"`
	TaxRate *float64 `json:"tax_rate,omitempty"`
}

// RedactedOwnerResponse represents an owner with sensitive fields masked
type RedactedOwnerResponse struct {
	ID                domain.ID             `json:"id"`
	CreatedAt         time.Time             `json:"created_at"`
	UpdatedAt         time.Time             `json:"updated_at"`
	CreatedBy         domain.ID             `json:"created_by"`
	UpdatedBy         domain.ID             `json:"updated_by"`
	TenantID          domain.ID             `json:"tenant_id"`
	Version           int                   `json:"version"`
	FirstName         string                `json:"first_name"`
	LastName          string                `json:"last_name"`
	CompanyName       string                `json:"company_name,omitempty"`
	ManagerName       string                `json:"manager_name,omitempty"`
	Salutation        *string               `json:"salutation"`
	ManagerSalutation *string               `json:"manager_salutation"`
	LegalForm         string                `json:"legal_form"`
	PostalAddress     *domain.PostalAddress `json:"postal_address,omitempty"`
	DisplayName       string                `json:"display_name,omitempty"`
	// TaxManagementPreference (owner, agency, exempt) and the default commission.
	TaxManagementPreference string                   `json:"tax_management_preference,omitempty"`
	DefaultCommissionType   string                   `json:"default_commission_type,omitempty"`
	DefaultCommissionValue  float64                  `json:"default_commission_value"`
	Email                   string                   `json:"email"`
	Phone                   string                   `json:"phone"`
	SecondaryPhone          string                   `json:"secondary_phone,omitempty"`
	OwnerType               string                   `json:"owner_type"`
	OwnerCode               *string                  `json:"owner_code,omitempty"`
	Status                  string                   `json:"status"`
	VerificationStatus      string                   `json:"verification_status"`
	// IDVerificationStatus is the state of the owner's identity check, as on the list.
	IDVerificationStatus    string                   `json:"id_verification_status"`
	InvitationStatus        string                   `json:"invitation_status"`
	HasLinkedUser           bool                     `json:"has_linked_user"`
	PropertiesCount         int64                    `json:"properties_count"`
	Address                 *AddressResponse         `json:"address,omitempty"`
	TaxInfo                 *RedactedTaxInfoResponse `json:"tax_info,omitempty"` // Masked tax info
	Metadata                map[string]interface{}   `json:"metadata,omitempty"`
	// Identity documents (masked values)
	PassportNumberMasked string `json:"passport_number,omitempty"`
	NationalIDMasked     string `json:"national_id,omitempty"`
	TaxIDMasked          string `json:"tax_id,omitempty"`
	HasIdentityDocs      bool   `json:"has_identity_docs"`
}

// SensitiveDataAccessRequest represents a request to access full sensitive data
// This request should be audited and requires appropriate permissions
type SensitiveDataAccessRequest struct {
	ResourceType  string   `json:"resource_type"` // "bank_account", "owner_identity"
	ResourceID    string   `json:"resource_id"`
	FieldsToView  []string `json:"fields_to_view"` // Specific fields requested
	Justification string   `json:"justification"`  // Reason for accessing full data
}

// SensitiveDataAccessResponse wraps the full data response with audit metadata
type SensitiveDataAccessResponse struct {
	AccessGranted bool      `json:"access_granted"`
	AccessTime    time.Time `json:"access_time"`
	ExpiresAt     time.Time `json:"expires_at"` // When this access session expires
	AuditEventID  string    `json:"audit_event_id"`
	Data          any       `json:"data,omitempty"` // The actual sensitive data
	DenialReason  string    `json:"denial_reason,omitempty"`
}

// OwnerFinancialAccountResponse represents a financial account from owner.owner_financial_accounts
type OwnerFinancialAccountResponse struct {
	ID                 domain.ID `json:"id"`
	OwnerID            domain.ID `json:"owner_id"`
	AccountName        string    `json:"account_name"`
	AccountType        string    `json:"account_type"` // bank, mobile_money, cash, other
	BankName           string    `json:"bank_name,omitempty"`
	AccountNumberLast4 string    `json:"account_number_last4,omitempty"`
	IBANLast4          string    `json:"iban_last4,omitempty"`
	SwiftCodePartial   string    `json:"swift_code_partial,omitempty"` // First 4 chars
	RoutingNumberLast4 string    `json:"routing_number_last4,omitempty"`
	IsPrimary          bool      `json:"is_primary"`
	IsActive           bool      `json:"is_active"`
	Currency           string    `json:"currency"`
	Notes              string    `json:"notes,omitempty"`
	IsEncrypted        bool      `json:"is_encrypted"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
	// Label helps staff recognise the account; not sensitive.
	Label string `json:"label,omitempty"`
}

// DataMaskingLevel represents different levels of data masking
type DataMaskingLevel string

const (
	// MaskingLevelFull - All sensitive data is visible (requires audit)
	MaskingLevelFull DataMaskingLevel = "full"

	// MaskingLevelPartial - Last 4 characters visible
	MaskingLevelPartial DataMaskingLevel = "partial"

	// MaskingLevelHidden - No characters visible, only presence indicator
	MaskingLevelHidden DataMaskingLevel = "hidden"

	// MaskingLevelNone - Field is completely omitted from response
	MaskingLevelNone DataMaskingLevel = "none"
)

// MaskingConfig defines masking rules for different user roles
type MaskingConfig struct {
	Level         DataMaskingLevel `json:"level"`
	VisibleChars  int              `json:"visible_chars"`
	RequiresAudit bool             `json:"requires_audit"`
	AllowedRoles  []string         `json:"allowed_roles"`
}

// DefaultMaskingConfigs provides default masking configurations by data classification
var DefaultMaskingConfigs = map[string]MaskingConfig{
	"CRITICAL": {
		Level:         MaskingLevelPartial,
		VisibleChars:  4,
		RequiresAudit: true,
		AllowedRoles:  []string{"platform_admin", "agency_admin", "finance_manager"},
	},
	"HIGH": {
		Level:         MaskingLevelPartial,
		VisibleChars:  4,
		RequiresAudit: true,
		AllowedRoles:  []string{"platform_admin", "agency_admin", "finance_manager", "agency_manager"},
	},
	"MEDIUM": {
		Level:         MaskingLevelFull,
		VisibleChars:  0,
		RequiresAudit: false,
		AllowedRoles:  []string{}, // All authenticated users
	},
	"LOW": {
		Level:         MaskingLevelFull,
		VisibleChars:  0,
		RequiresAudit: false,
		AllowedRoles:  []string{}, // All authenticated users
	},
}
