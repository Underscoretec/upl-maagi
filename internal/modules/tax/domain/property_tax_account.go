package domain

import (
	"errors"
	"strings"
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

// TaxpayerType is the taxpayer category of a taxpayer profile: a code of the country's taxpayer categories
// (catalog entry taxpayer.categories), which select the declaration calendar, the instalment split and the
// rates of a rule set.
type TaxpayerType string

// TaxpayerTypeUnknown is a profile whose taxpayer type is not known yet (stored as NULL). It is never
// guessed: an owner type that does not map cleanly stays unknown until the agency sets it.
const TaxpayerTypeUnknown TaxpayerType = ""

// ProfileOrigin records how a taxpayer profile was created.
type ProfileOrigin string

const (
	ProfileOriginManual ProfileOrigin = "manual"
	ProfileOriginImport ProfileOrigin = "import"
)

// IsValid reports whether the origin is one of the known values.
func (o ProfileOrigin) IsValid() bool {
	return o == ProfileOriginManual || o == ProfileOriginImport
}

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

	// Taxpayer profile (property tax redesign P0.1): the account is the taxpayer profile of the owner
	// in this jurisdiction.
	TaxpayerType TaxpayerType `json:"taxpayer_type"` // empty = unknown
	TaxRegime    *string      `json:"tax_regime,omitempty"`
	// TaxpayerSubcategory is optional: it refines the category's declaration deadline (for Côte d'Ivoire,
	// the sector of a large or medium enterprise). Without it the category's own deadline applies.
	TaxpayerSubcategory string        `json:"taxpayer_subcategory,omitempty"`
	Origin              ProfileOrigin `json:"origin"`

	// Declaration fee override for this owner (nil = use the agency setting).
	DeclarationFeePolicy          *FeePolicyKind `json:"declaration_fee_policy,omitempty"`
	DeclarationFeeDiscountPercent *int           `json:"declaration_fee_discount_percent,omitempty"`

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
	if strings.TrimSpace(jurisdictionCode) == "" {
		return nil, errors.New("jurisdiction code is required")
	}

	account := &PropertyTaxAccount{
		AggregateRoot:        domain.NewAggregateRoot(domain.NewID(), tenantID, createdBy),
		OwnerID:              ownerID,
		OwnerCode:            ownerCode,
		JurisdictionCode:     jurisdictionCode,
		Status:               PropertyTaxAccountStatusActive,
		TaxpayerType:         TaxpayerTypeUnknown,
		Origin:               ProfileOriginManual,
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

	// The country's categories are checked when the profile is set (SetTaxpayerProfile); here only the
	// shape of the code.
	if pta.TaxpayerType != TaxpayerTypeUnknown && !categoryCode.MatchString(string(pta.TaxpayerType)) {
		return NewFiscalError(ErrCodeInvalidTaxpayerType, "invalid taxpayer type")
	}
	if pta.Origin != "" && !pta.Origin.IsValid() {
		return errors.New("invalid origin")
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

// NormalizeTaxpayerAccount writes a taxpayer account number the way the tax office prints it on the notice:
// digits and letter together, upper case ("1234567A"), without the spaces, dots or dashes sheets often add.
func NormalizeTaxpayerAccount(n string) string {
	return strings.ToUpper(strings.NewReplacer(" ", "", "\u00a0", "", "\u202f", "", ".", "", "-", "").Replace(strings.TrimSpace(n)))
}

// SetAccountNumber sets the plaintext account number (for encryption later), as printed on the notice.
func (pta *PropertyTaxAccount) SetAccountNumber(accountNumber string, updatedBy domain.ID) {
	pta.AccountNumber = NormalizeTaxpayerAccount(accountNumber)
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

// SetTaxpayerProfile sets the taxpayer type, regime and subcategory, checked against the country's taxpayer
// categories and the owner's type. A nil taxpayerType leaves the type unchanged; an empty regime clears it;
// a nil subcategory leaves it unchanged, and it is cleared when the new type does not have it. The
// subcategory is always optional.
func (pta *PropertyTaxAccount) SetTaxpayerProfile(categories TaxpayerCategories, ownerType string, taxpayerType *TaxpayerType, taxRegime *string, subcategory *string, updatedBy domain.ID) error {
	newType := pta.TaxpayerType
	if taxpayerType != nil {
		newType = *taxpayerType
	}
	newSub := pta.TaxpayerSubcategory
	if subcategory != nil {
		newSub = strings.TrimSpace(*subcategory)
	} else if c, ok := categories.Find(newType); !ok {
		newSub = ""
	} else if _, ok := c.Subcategory(newSub); !ok {
		newSub = "" // the old subcategory does not belong to the new type
	}
	if err := categories.ValidateProfile(newType, newSub, ownerType); err != nil {
		return err
	}
	pta.TaxpayerType, pta.TaxpayerSubcategory = newType, newSub
	if taxRegime != nil {
		if *taxRegime == "" {
			pta.TaxRegime = nil
		} else {
			regime := *taxRegime
			pta.TaxRegime = &regime
		}
	}
	pta.UpdatedBy = updatedBy
	pta.UpdatedAt = time.Now()
	return nil
}

// PrefillClassification sets the taxpayer classification the country's categories give the owner's legal
// identity (TaxpayerCategories.DefaultFor) when the profile is created. It is a starting value, not a
// claim: the agency can change it freely.
func (pta *PropertyTaxAccount) PrefillClassification(t TaxpayerType) {
	if t == TaxpayerTypeUnknown {
		return
	}
	pta.TaxpayerType = t
}

// DeclarationFeeOverride returns the owner's fee policy override, or nil to use the agency setting.
func (pta *PropertyTaxAccount) DeclarationFeeOverride() *FeePolicy {
	if pta.DeclarationFeePolicy == nil {
		return nil
	}
	p := FeePolicy{Kind: *pta.DeclarationFeePolicy}
	if pta.DeclarationFeeDiscountPercent != nil {
		p.DiscountPercent = *pta.DeclarationFeeDiscountPercent
	}
	return &p
}

// SetDeclarationFeeOverride sets (or, with a nil policy, clears) the owner's fee policy override. The
// policy must be allowed by the country's fee scale when one is given.
func (pta *PropertyTaxAccount) SetDeclarationFeeOverride(policy *FeePolicy, scale *FeeScale, updatedBy domain.ID) error {
	if policy == nil {
		pta.DeclarationFeePolicy, pta.DeclarationFeeDiscountPercent = nil, nil
	} else {
		validated, err := NewFeePolicy(policy.Kind, policy.DiscountPercent)
		if err != nil {
			return err
		}
		if !scale.Allows(validated.Kind) {
			return NewFiscalError(ErrCodeFeePolicyNotAllowed, "the country's fee scale does not allow this policy")
		}
		kind := validated.Kind
		pta.DeclarationFeePolicy = &kind
		if kind == FeePolicyDiscount {
			pct := validated.DiscountPercent
			pta.DeclarationFeeDiscountPercent = &pct
		} else {
			pta.DeclarationFeeDiscountPercent = nil
		}
	}
	pta.UpdatedBy = updatedBy
	pta.UpdatedAt = time.Now()
	return nil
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
