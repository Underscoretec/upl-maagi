package domain

import (
	"errors"
	"strings"
	"time"

	"maagi/internal/shared/domain"
)

// OwnerType represents the type of owner
type OwnerType string

// The owner type is the owner's party category (shared domain PartyCategory*): individual and
// individual_enterprise are natural persons, every other category an organisation. Trust, partnership and
// joint tenancy are kept for stored records and not offered in Côte d'Ivoire.
const (
	OwnerTypeIndividual           OwnerType = domain.PartyCategoryIndividual
	OwnerTypeIndividualEnterprise OwnerType = domain.PartyCategoryIndividualEnterprise
	OwnerTypeCompany              OwnerType = domain.PartyCategoryCompany
	OwnerTypeNonprofit            OwnerType = domain.PartyCategoryNonprofit
	OwnerTypePublicBody           OwnerType = domain.PartyCategoryPublicBody
	OwnerTypeOtherOrganization    OwnerType = domain.PartyCategoryOtherOrganization
	OwnerTypeTrust                OwnerType = domain.PartyCategoryTrust
	OwnerTypePartnership          OwnerType = domain.PartyCategoryPartnership
	OwnerTypeJointTenancy         OwnerType = domain.PartyCategoryJointTenancy // indivision, reviewed into a succession
	OwnerTypeSuccession           OwnerType = domain.PartyCategorySuccession   // estate: label + representative
)

// IsValid reports whether t is one of the owner categories.
func (t OwnerType) IsValid() bool {
	return domain.IsOwnerCategory(string(t))
}

// IsPerson reports whether the owner is a natural person (an individual or a sole proprietor), named by
// first and last name with their own title. An owner without a type is taken as a person.
func (o *Owner) IsPerson() bool {
	return o.OwnerType == "" || domain.IsNaturalPersonCategory(o.OwnerType)
}

// Owner represents a property owner - matches existing database schema with version
type Owner struct {
	// Core domain fields - matching AggregateRoot structure with version
	ID        domain.ID `json:"id"`
	TenantID  domain.ID `json:"tenant_id"`
	CreatedBy domain.ID `json:"created_by"`
	UpdatedBy domain.ID `json:"updated_by"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Version   int       `json:"version"`

	// Identity Information - matching database schema
	FirstName   string `json:"first_name"`
	LastName    string `json:"last_name"`
	CompanyName string `json:"company_name,omitempty"`
	ManagerName string `json:"manager_name,omitempty"`
	// Salutation is the owner's title code when a person; ManagerSalutation is the
	// manager / representative's (see shared domain.ParseSalutation). Empty = none.
	Salutation string `json:"salutation,omitempty"`
	// LegalForm is an organisation's legal form, a code of the country pack's legal forms (sarl, sas,
	// sci, ...); empty when unknown and always empty for a natural person.
	LegalForm string `json:"legal_form,omitempty"`
	// PostalAddress is where mail is sent (a post office box in some countries); nil when unknown.
	PostalAddress *domain.PostalAddress `json:"postal_address,omitempty"`
	// DisplayName is the agency's curated name for screens ("Dosso" for "AYANTS DROIT Dosso"); the legal
	// name stays as recorded. Empty when not set.
	DisplayName string `json:"display_name,omitempty"`
	// PrimaryContact is filled by the owner directory list (nil elsewhere).
	PrimaryContact    *PrimaryContact `json:"primary_contact,omitempty"`
	ManagerSalutation string          `json:"manager_salutation,omitempty"`
	Email             string          `json:"email"`
	Phone             string          `json:"phone"`
	SecondaryPhone    string          `json:"secondary_phone,omitempty"`
	// Email tracking for bulk imports
	OriginalEmail    string `json:"original_email,omitempty"`
	EmailIsSynthetic bool   `json:"email_is_synthetic"`

	// Owner Code - human-readable identifier for imports
	// Format: P-XXXXX (language-neutral: P = Proprietor/Propriétaire/Propietario)
	OwnerCode        *string `json:"owner_code,omitempty"`
	OwnerCodeVersion *int    `json:"owner_code_version,omitempty"`

	OwnerType            string `json:"owner_type"`
	Status               string `json:"status"`
	VerificationStatus   string `json:"verification_status"`
	IDVerificationStatus string `json:"id_verification_status"`

	// User account linking (for owner portal access)
	UserID           *domain.ID `json:"user_id,omitempty"`
	InvitationStatus string     `json:"invitation_status"`
	Profession       string     `json:"profession,omitempty"`
	Nationality      string     `json:"nationality,omitempty"`
	DateOfBirth      *time.Time `json:"date_of_birth,omitempty"`
	PlaceOfBirth     string     `json:"place_of_birth,omitempty"`

	// Identity Documents (sensitive - encrypted at rest)
	// Plaintext versions - IN-MEMORY ONLY for processing, NOT persisted to database
	// These fields hold decrypted values temporarily during encryption/decryption
	PassportNumber string `json:"-"`
	NationalID     string `json:"-"`
	TaxID          string `json:"-"`
	// Encrypted versions (stored as BYTEA columns in database)
	PassportNumberEncrypted []byte `json:"-"`
	NationalIDEncrypted     []byte `json:"-"`
	TaxIDEncrypted          []byte `json:"-"`
	IdentityKeyVersion      *int   `json:"-"`

	// Address Information - direct columns in owners table
	AddressStreet     string `json:"address_street,omitempty"`
	AddressCity       string `json:"address_city,omitempty"`
	AddressPostalCode string `json:"address_postal_code,omitempty"`
	AddressCountry    string `json:"address_country,omitempty"`

	// Tax and Commission Information
	// Valid values: 'owner', 'agency', 'exempt'
	TaxManagementPreference string  `json:"tax_management_preference"`
	DefaultCommissionType   string  `json:"default_commission_type"`
	DefaultCommissionValue  float64 `json:"default_commission_value"`

	// Metadata
	Metadata domain.JSONMap `json:"metadata,omitempty"`

	// Related data (loaded separately)
	BankAccounts    []BankAccount   `json:"bank_accounts,omitempty"`
	Properties      []PropertyOwner `json:"properties,omitempty"`
	Documents       []Document      `json:"documents,omitempty"`
	Insurances      []Insurance     `json:"insurances,omitempty"`
	PropertiesCount int64           `json:"properties_count,omitempty"`

	// Domain events (in-memory only)
	events []domain.DomainEvent
}

// Note: Address and tax info are stored as individual columns in the owners table
// No separate structs needed since they're flattened in the database schema

// NewOwner creates a new owner
func NewOwner(tenantID, createdBy domain.ID, firstName, lastName, email string, ownerType string) *Owner {
	now := time.Now()
	owner := &Owner{
		ID:                   domain.NewID(),
		TenantID:             tenantID,
		CreatedBy:            createdBy,
		UpdatedBy:            createdBy,
		CreatedAt:            now,
		UpdatedAt:            now,
		FirstName:            firstName,
		LastName:             lastName,
		Email:                email,
		OwnerType:            ownerType,
		Status:               "active",
		VerificationStatus:   "pending",
		IDVerificationStatus: "pending",
		Metadata:             make(domain.JSONMap),
		events:               make([]domain.DomainEvent, 0),
	}

	// Add domain event
	owner.AddEvent(NewOwnerCreatedEvent(owner.ID, owner.TenantID, createdBy, owner))

	return owner
}

// TableName returns the database table name
func (Owner) TableName() string {
	return "owner.owners"
}

// AddEvent adds a domain event
func (o *Owner) AddEvent(event domain.DomainEvent) {
	o.events = append(o.events, event)
}

// GetEvents returns the domain events
func (o *Owner) GetEvents() []domain.DomainEvent {
	return o.events
}

// ClearEvents clears all domain events
func (o *Owner) ClearEvents() {
	o.events = make([]domain.DomainEvent, 0)
}

// IncrementVersion increments the version number for optimistic locking
func (o *Owner) IncrementVersion() {
	o.Version++
}

// Validate validates the owner entity
func (o *Owner) Validate() error {
	// For natural persons (individuals and sole proprietors), first_name and last_name are required
	if domain.IsNaturalPersonCategory(o.OwnerType) {
		if o.FirstName == "" {
			return domain.NewDomainError("NAME_REQUIRED", "first name is required for individuals")
		}
		if o.LastName == "" {
			return domain.NewDomainError("NAME_REQUIRED", "last name is required for individuals")
		}
	}

	// For organisations (company, nonprofit, public body, ...), company_name is required
	if domain.IsOrganizationCategory(o.OwnerType) {
		if o.CompanyName == "" {
			return domain.NewDomainError("NAME_REQUIRED", "company name is required for non-individual owners")
		}
		// Manager name is required for joint_tenancy (primary contact/representative)
		if (o.OwnerType == string(OwnerTypeJointTenancy) || o.OwnerType == string(OwnerTypeSuccession)) && o.ManagerName == "" {
			return domain.NewDomainError("MANAGER_NAME_REQUIRED", "manager name (representative) is required for a joint tenancy or a succession")
		}
	}

	if o.Email == "" {
		return domain.NewDomainError("EMAIL_REQUIRED", "email is required")
	}
	if o.LegalForm != "" && (!domain.IsOrganizationCategory(o.OwnerType) || !domain.IsValidLegalFormCode(o.LegalForm)) {
		return errors.New("legal form must be a legal form code, for an organisation only")
	}

	// Validate owner type against the owner categories (the database CHECK accepts the same codes)
	if !domain.IsOwnerCategory(o.OwnerType) {
		return domain.NewDomainError("INVALID_OWNER_TYPE", "owner type must be one of: "+strings.Join(domain.OwnerCategories, ", "))
	}
	return nil
}

// GetFullName returns the display name of the owner — CompanyName for an
// organisation, and "FirstName LastName" for a natural person (individual or
// sole proprietor). Falls back to whichever field is populated when the
// expected one is empty, so callers always get something usable rather than a
// bare space.
func (o *Owner) GetFullName() string {
	if !o.IsPerson() && o.CompanyName != "" {
		return o.CompanyName
	}
	name := strings.TrimSpace(o.FirstName + " " + o.LastName)
	if name != "" {
		return name
	}
	return o.CompanyName
}

// GetPassportNumberMasked returns the masked passport number (last 4 chars visible)
func (o *Owner) GetPassportNumberMasked() string {
	return maskString(o.PassportNumber, 4)
}

// GetNationalIDMasked returns the masked national ID (last 4 chars visible)
func (o *Owner) GetNationalIDMasked() string {
	return maskString(o.NationalID, 4)
}

// GetTaxIDMasked returns the masked tax ID (last 4 chars visible)
func (o *Owner) GetTaxIDMasked() string {
	return maskString(o.TaxID, 4)
}

// HasIdentityDocuments returns true if any identity document is present
// Checks both plaintext (in-memory) and encrypted (database) fields
func (o *Owner) HasIdentityDocuments() bool {
	// Check plaintext fields first (populated after decryption)
	if o.PassportNumber != "" || o.NationalID != "" || o.TaxID != "" {
		return true
	}
	// Fallback: check encrypted fields (data exists but not yet decrypted)
	return o.HasEncryptedIdentity()
}

// maskString masks all but the last N characters of a string
func maskString(s string, visibleChars int) string {
	if s == "" {
		return ""
	}
	if len(s) <= visibleChars {
		return "****"
	}
	masked := ""
	for i := 0; i < len(s)-visibleChars; i++ {
		masked += "*"
	}
	return masked + s[len(s)-visibleChars:]
}

// IsActive returns true if the owner is active
func (o *Owner) IsActive() bool {
	return o.Status == "active"
}

// IsVerified returns true if the owner is verified
func (o *Owner) IsVerified() bool {
	return o.VerificationStatus == "verified"
}

// CanReceivePayments returns true if the owner can receive payments
func (o *Owner) CanReceivePayments() bool {
	return o.IsActive() && o.IsVerified()
}

// Activate activates the owner
func (o *Owner) Activate(userID domain.ID) {
	if o.Status != "active" {
		o.Status = "active"
		o.UpdatedBy = userID
		o.UpdatedAt = time.Now()
		o.IncrementVersion()
		o.AddEvent(NewOwnerStatusChangedEvent(o.ID, o.TenantID, userID, "active"))
	}
}

// Deactivate deactivates the owner
func (o *Owner) Deactivate(userID domain.ID) {
	if o.Status != "inactive" {
		o.Status = "inactive"
		o.UpdatedBy = userID
		o.UpdatedAt = time.Now()
		o.IncrementVersion()
		o.AddEvent(NewOwnerStatusChangedEvent(o.ID, o.TenantID, userID, "inactive"))
	}
}

// Verify marks the owner as verified
func (o *Owner) Verify(userID domain.ID) {
	if o.VerificationStatus != "verified" {
		o.VerificationStatus = "verified"
		o.UpdatedBy = userID
		o.UpdatedAt = time.Now()
		o.IncrementVersion()
		o.AddEvent(NewOwnerVerifiedEvent(o.ID, o.TenantID, userID))
	}
}

// Reject marks the owner's profile verification as rejected
func (o *Owner) Reject(userID domain.ID) {
	if o.VerificationStatus != "rejected" {
		o.VerificationStatus = "rejected"
		o.UpdatedBy = userID
		o.UpdatedAt = time.Now()
		o.IncrementVersion()
		o.AddEvent(NewOwnerRejectedEvent(o.ID, o.TenantID, userID))
	}
}

// VerifyIdentity marks the owner's government ID as verified
func (o *Owner) VerifyIdentity(userID domain.ID) {
	if o.IDVerificationStatus != "verified" {
		o.IDVerificationStatus = "verified"
		o.UpdatedBy = userID
		o.UpdatedAt = time.Now()
		o.IncrementVersion()
		o.AddEvent(NewOwnerIdentityVerifiedEvent(o.ID, o.TenantID, userID))
	}
}

// RejectIdentity marks the owner's government ID as rejected
func (o *Owner) RejectIdentity(userID domain.ID) {
	if o.IDVerificationStatus != "rejected" {
		o.IDVerificationStatus = "rejected"
		o.UpdatedBy = userID
		o.UpdatedAt = time.Now()
		o.IncrementVersion()
		o.AddEvent(NewOwnerIdentityRejectedEvent(o.ID, o.TenantID, userID))
	}
}

// UpdateContactInfo updates the owner's contact information
func (o *Owner) UpdateContactInfo(email, phone, secondaryPhone string, userID domain.ID) error {
	if email == "" {
		return errors.New("email cannot be empty")
	}

	if o.Email != email || o.Phone != phone || o.SecondaryPhone != secondaryPhone {
		oldEmail := o.Email
		o.Email = email
		o.Phone = phone
		o.SecondaryPhone = secondaryPhone
		o.UpdatedBy = userID
		o.UpdatedAt = time.Now()
		o.IncrementVersion()

		o.AddEvent(NewOwnerContactUpdatedEvent(o.ID, o.TenantID, userID, oldEmail, email))
	}

	return nil
}

// SetAddress sets the owner's address
func (o *Owner) SetAddress(street, city, postalCode, country string, userID domain.ID) {
	o.AddressStreet = street
	o.AddressCity = city
	o.AddressPostalCode = postalCode
	o.AddressCountry = country
	o.UpdatedBy = userID
	o.UpdatedAt = time.Now()
	o.IncrementVersion()
}

// GetPrimaryBankAccount returns the primary/default bank account for the owner
func (o *Owner) GetPrimaryBankAccount() *BankAccount {
	for _, account := range o.BankAccounts {
		if account.IsDefault {
			return &account
		}
	}
	return nil
}

// MarkInvitationPending marks the owner as having a pending invitation
func (o *Owner) MarkInvitationPending() {
	o.InvitationStatus = "pending"
	o.UpdatedAt = time.Now()
}

// LinkToUser links this owner to a user account when invitation is accepted
func (o *Owner) LinkToUser(userID domain.ID) {
	o.UserID = &userID
	o.InvitationStatus = "accepted"
	o.Status = "active"
	o.UpdatedAt = time.Now()
	o.IncrementVersion()
}

// HasLinkedUser returns true if this owner has a linked user account
func (o *Owner) HasLinkedUser() bool {
	return o.UserID != nil && !o.UserID.IsEmpty()
}

// IsInvitationPending returns true if this owner has a pending invitation
func (o *Owner) IsInvitationPending() bool {
	return o.InvitationStatus == "pending"
}

// MarkInvitationExpired marks the invitation as expired
func (o *Owner) MarkInvitationExpired() {
	if o.InvitationStatus == "pending" {
		o.InvitationStatus = "expired"
		o.UpdatedAt = time.Now()
	}
}

// HasEncryptedIdentity returns true if this owner has any encrypted identity documents
func (o *Owner) HasEncryptedIdentity() bool {
	// Check key version first (preferred indicator)
	if o.IdentityKeyVersion != nil && *o.IdentityKeyVersion > 0 {
		return true
	}
	// Fallback: check if any encrypted data exists (handles legacy data without key version)
	return len(o.PassportNumberEncrypted) > 0 || len(o.NationalIDEncrypted) > 0 || len(o.TaxIDEncrypted) > 0
}
