package domain

import (
	"errors"
	"time"

	"maagi/internal/shared/domain"
)

// PropertyTaxAccountStatus represents the status of a property tax account
type PropertyTaxAccountStatus string

const (
	PropertyTaxAccountStatusActive    PropertyTaxAccountStatus = "active"
	PropertyTaxAccountStatusSuspended PropertyTaxAccountStatus = "suspended"
	PropertyTaxAccountStatusClosed    PropertyTaxAccountStatus = "closed"
)

// ManagementType represents who manages the tax account
type ManagementType string

const (
	ManagementTypeAgency ManagementType = "agency" // Managed by the agency
	ManagementTypeSelf   ManagementType = "self"   // Owner manages directly
	ManagementTypeOther  ManagementType = "other"  // Managed by another party/agency
)

// PropertyTaxAccount represents an owner-level property tax registration account
// One owner can have multiple accounts for different jurisdictions (CI, SN, etc.)
// This stores the property-tax-specific identifiers (NCC/Tax ID) per owner per jurisdiction
type PropertyTaxAccount struct {
	domain.AggregateRoot

	// Owner relationship
	OwnerID   domain.ID `json:"owner_id"`
	OwnerCode *string   `json:"owner_code,omitempty"`

	// Tax account number (encrypted at rest)
	// NCC (Numéro de Compte Contribuable) in Côte d'Ivoire or equivalent in other jurisdictions
	AccountNumberEncrypted []byte `json:"-"` // Hidden from JSON

	// Tax authority details
	TaxCenter        *string `json:"tax_center,omitempty"`      // Centre d'imposition
	AccountingPost   *string `json:"accounting_post,omitempty"` // Poste Comptable
	JurisdictionCode string  `json:"jurisdiction_code"`         // ISO country code

	// Status and dates
	Status           PropertyTaxAccountStatus `json:"status"`
	RegistrationDate *time.Time               `json:"registration_date,omitempty"`

	// Agency management
	CurrentManagementType ManagementType `json:"current_management_type"`

	// Decrypted value (not stored in DB, populated at runtime)
	AccountNumber string `json:"account_number,omitempty"` // Only populated for /full endpoint
}

// TableName returns the table name for GORM
func (PropertyTaxAccount) TableName() string {
	return "tax.property_tax_accounts"
}

// NewPropertyTaxAccount creates a new property tax account
func NewPropertyTaxAccount(
	tenantID, ownerID, createdBy domain.ID,
	jurisdictionCode string,
	ownerCode *string,
) (*PropertyTaxAccount, error) {
	if tenantID.IsEmpty() {
		return nil, errors.New("tenant ID is required for multi-tenant application")
	}
	if ownerID.IsEmpty() {
		return nil, errors.New("owner ID is required")
	}
	if jurisdictionCode == "" {
		jurisdictionCode = "CI" // Default to Côte d'Ivoire
	}

	account := &PropertyTaxAccount{
		AggregateRoot:    domain.NewAggregateRoot(domain.NewID(), tenantID, createdBy),
		OwnerID:          ownerID,
		OwnerCode:        ownerCode,
		JurisdictionCode: jurisdictionCode,
		Status:           PropertyTaxAccountStatusActive,
	}

	if err := account.Validate(); err != nil {
		return nil, err
	}

	// Add domain event
	account.AddEvent(NewPropertyTaxAccountCreatedEvent(
		account.ID, ownerID, tenantID, createdBy, jurisdictionCode,
	))

	return account, nil
}

// Validate validates the property tax account business rules
func (pta *PropertyTaxAccount) Validate() error {
	if pta.TenantID.IsEmpty() {
		return errors.New("tenant ID is required for multi-tenant application")
	}
	if pta.OwnerID.IsEmpty() {
		return errors.New("owner ID is required")
	}
	if pta.JurisdictionCode == "" {
		return errors.New("jurisdiction code is required")
	}
	if len(pta.JurisdictionCode) > 10 {
		return errors.New("jurisdiction code must be 10 characters or less")
	}

	// Validate status
	switch pta.Status {
	case PropertyTaxAccountStatusActive, PropertyTaxAccountStatusSuspended, PropertyTaxAccountStatusClosed:
		// Valid
	default:
		return errors.New("invalid status")
	}

	return nil
}

// HasAccountNumber returns true if the account has an encrypted account number
func (pta *PropertyTaxAccount) HasAccountNumber() bool {
	return len(pta.AccountNumberEncrypted) > 0
}

// GetAccountNumberLast4 returns the last 4 characters of the decrypted account number
// Returns empty string if account number is not set or not decrypted
func (pta *PropertyTaxAccount) GetAccountNumberLast4() string {
	if pta.AccountNumber == "" {
		return ""
	}
	if len(pta.AccountNumber) <= 4 {
		return pta.AccountNumber
	}
	return pta.AccountNumber[len(pta.AccountNumber)-4:]
}

// GetMaskedAccountNumber returns a masked version of the account number
// Shows only last 4 characters: ****1234
func (pta *PropertyTaxAccount) GetMaskedAccountNumber() string {
	if pta.AccountNumber == "" {
		return ""
	}
	last4 := pta.GetAccountNumberLast4()
	if last4 == "" {
		return ""
	}
	return "****" + last4
}

// SetAccountNumber sets the plaintext account number (for encryption later)
func (pta *PropertyTaxAccount) SetAccountNumber(accountNumber string, updatedBy domain.ID) {
	pta.AccountNumber = accountNumber
	pta.UpdatedBy = updatedBy
	pta.UpdatedAt = time.Now()
}

// ClearAccountNumber removes the account number
func (pta *PropertyTaxAccount) ClearAccountNumber(updatedBy domain.ID) {
	pta.AccountNumber = ""
	pta.AccountNumberEncrypted = nil
	pta.UpdatedBy = updatedBy
	pta.UpdatedAt = time.Now()
}

// SetTaxAuthority sets the tax authority details
func (pta *PropertyTaxAccount) SetTaxAuthority(taxCenter, accountingPost *string, updatedBy domain.ID) {
	pta.TaxCenter = taxCenter
	pta.AccountingPost = accountingPost
	pta.UpdatedBy = updatedBy
	pta.UpdatedAt = time.Now()
}

// Activate activates the property tax account
func (pta *PropertyTaxAccount) Activate(updatedBy domain.ID) error {
	if pta.Status == PropertyTaxAccountStatusActive {
		return errors.New("account is already active")
	}

	pta.Status = PropertyTaxAccountStatusActive
	pta.UpdatedBy = updatedBy
	pta.UpdatedAt = time.Now()

	return nil
}

// Suspend suspends the property tax account
func (pta *PropertyTaxAccount) Suspend(updatedBy domain.ID) error {
	if pta.Status == PropertyTaxAccountStatusSuspended {
		return errors.New("account is already suspended")
	}
	if pta.Status == PropertyTaxAccountStatusClosed {
		return errors.New("cannot suspend a closed account")
	}

	pta.Status = PropertyTaxAccountStatusSuspended
	pta.UpdatedBy = updatedBy
	pta.UpdatedAt = time.Now()

	return nil
}

// Close closes the property tax account
func (pta *PropertyTaxAccount) Close(updatedBy domain.ID) error {
	if pta.Status == PropertyTaxAccountStatusClosed {
		return errors.New("account is already closed")
	}

	pta.Status = PropertyTaxAccountStatusClosed
	pta.UpdatedBy = updatedBy
	pta.UpdatedAt = time.Now()

	return nil
}

// Update updates the property tax account fields
func (pta *PropertyTaxAccount) Update(
	jurisdictionCode string,
	registrationDate *time.Time,
	currentManagementType *ManagementType,
	updatedBy domain.ID,
) error {
	if jurisdictionCode != "" {
		if len(jurisdictionCode) > 10 {
			return errors.New("jurisdiction code must be 10 characters or less")
		}
		pta.JurisdictionCode = jurisdictionCode
	}

	pta.RegistrationDate = registrationDate
	if currentManagementType != nil {
		pta.CurrentManagementType = *currentManagementType
	}
	pta.UpdatedBy = updatedBy
	pta.UpdatedAt = time.Now()

	// Add domain event
	pta.AddEvent(NewPropertyTaxAccountUpdatedEvent(
		pta.ID, pta.OwnerID, pta.TenantID, updatedBy,
	))

	return pta.Validate()
}

// IsActive returns true if the account is active
func (pta *PropertyTaxAccount) IsActive() bool {
	return pta.Status == PropertyTaxAccountStatusActive
}

// IsSuspended returns true if the account is suspended
func (pta *PropertyTaxAccount) IsSuspended() bool {
	return pta.Status == PropertyTaxAccountStatusSuspended
}

// IsClosed returns true if the account is closed
func (pta *PropertyTaxAccount) IsClosed() bool {
	return pta.Status == PropertyTaxAccountStatusClosed
}

// GetJurisdictionName returns a human-readable name for the jurisdiction
func (pta *PropertyTaxAccount) GetJurisdictionName() string {
	switch pta.JurisdictionCode {
	case "CI":
		return "Côte d'Ivoire"
	case "SN":
		return "Senegal"
	case "BF":
		return "Burkina Faso"
	case "ML":
		return "Mali"
	case "GH":
		return "Ghana"
	case "NG":
		return "Nigeria"
	case "TG":
		return "Togo"
	case "BJ":
		return "Benin"
	default:
		return pta.JurisdictionCode
	}
}
