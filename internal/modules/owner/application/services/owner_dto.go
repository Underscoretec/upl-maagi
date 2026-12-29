package services

import (
	ownerDomain "maagi/internal/modules/owner/domain"
	"maagi/internal/shared/domain"
	"time"
)

// CreateOwnerRequest represents the request to create an owner
type CreateOwnerRequest struct {
	FirstName      string                 `json:"first_name"`
	LastName       string                 `json:"last_name"`
	CompanyName    string                 `json:"company_name"`
	ManagerName    string                 `json:"manager_name"`
	// Salutation / ManagerSalutation are title codes (mr, mrs, miss, dr, me, pr); empty = none.
	Salutation        string `json:"salutation,omitempty"`
	ManagerSalutation string `json:"manager_salutation,omitempty"`
	// LegalForm is an organisation's legal form code (country pack legal forms); ignored for a person.
	LegalForm string `json:"legal_form,omitempty"`
	// PostalAddress is where mail is sent: the country pack's parts, or only the line (read with the
	// pack's one-line reading). Optional.
	PostalAddress *domain.PostalAddress `json:"postal_address,omitempty"`
	// DisplayName is a curated name for screens; the legal name is kept for documents. Optional.
	DisplayName string `json:"display_name,omitempty"`
	// ManagerCapacity is in which capacity the manager (the legal representative) acts: a code of the
	// country's representative_capacity list, or its label. Optional.
	ManagerCapacity string `json:"manager_capacity,omitempty"`
	// SuccessionImport is set by the imports for a succession owner: its case opens verified with its
	// representative verified (no checks for migrated estates), with the deceased when given. Not exposed.
	SuccessionImport *SuccessionOpening `json:"-"`
	// TaxpayerSubcategory is the subcategory of the owner's tax profile (Côte d'Ivoire: the kind of SCI),
	// checked by the country's tax rules.
	TaxpayerSubcategory string `json:"taxpayer_subcategory,omitempty"`
	Email          string                 `json:"email" validate:"required,email"`
	Phone          string                 `json:"phone"`
	SecondaryPhone string                 `json:"secondary_phone"`
	// OwnerType is the owner's category: a code, an old code or a label of the agency's country.
	OwnerType      string                 `json:"owner_type" validate:"required"`
	Status         string                 `json:"status" validate:"required,oneof=active inactive pending"`
	Address        *AddressRequest        `json:"address,omitempty"`
	TaxInfo        *TaxInfoRequest        `json:"tax_info,omitempty"`
	Metadata       map[string]interface{} `json:"metadata,omitempty"`
	// Identity documents (encrypted at rest)
	PassportNumber string `json:"passport_number,omitempty"`
	NationalID     string `json:"national_id,omitempty"`
	TaxID          string `json:"tax_id,omitempty"`
	// SendInvitation triggers an email invitation to the owner for portal access
	SendInvitation bool `json:"send_invitation"`
	// Email tracking for bulk imports (synthetic email generation)
	OriginalEmail    string `json:"original_email,omitempty"`
	EmailIsSynthetic bool   `json:"email_is_synthetic,omitempty"`
	// Owner code - human-readable identifier (format: P-XXXXX)
	// If not provided, will be auto-generated
	OwnerCode *string `json:"owner_code,omitempty" validate:"omitempty,max=20"`
}

// UpdateOwnerRequest represents the request to update an owner
type UpdateOwnerRequest struct {
	FirstName      *string                `json:"first_name,omitempty"`
	LastName       *string                `json:"last_name,omitempty"`
	CompanyName    *string                `json:"company_name,omitempty"`
	ManagerName    *string                `json:"manager_name,omitempty"`
	// nil leaves the value unchanged; "" clears it.
	Salutation        *string `json:"salutation,omitempty"`
	ManagerSalutation *string `json:"manager_salutation,omitempty"`
	// LegalForm: nil leaves it unchanged; "" clears it.
	LegalForm *string `json:"legal_form,omitempty"`
	// PostalAddress: nil leaves it unchanged; an empty object clears it.
	PostalAddress *domain.PostalAddress `json:"postal_address,omitempty"`
	// DisplayName: nil leaves it unchanged; "" clears it.
	DisplayName *string `json:"display_name,omitempty"`
	// ManagerCapacity: nil leaves it unchanged; "" clears it.
	ManagerCapacity *string `json:"manager_capacity,omitempty"`
	// TaxManagementPreference is who handles the owner's property tax: owner, agency or exempt.
	TaxManagementPreference *string `json:"tax_management_preference,omitempty"`
	// DefaultCommissionType (percentage, fixed or tiered) and DefaultCommissionValue are the owner's
	// default commission. nil leaves each unchanged.
	DefaultCommissionType  *string  `json:"default_commission_type,omitempty"`
	DefaultCommissionValue *float64 `json:"default_commission_value,omitempty"`
	Email          *string                `json:"email,omitempty"`
	Phone          *string                `json:"phone,omitempty"`
	SecondaryPhone *string                `json:"secondary_phone,omitempty"`
	Status         *string                `json:"status,omitempty"`
	// OwnerType changes the owner's category; nil leaves it unchanged.
	OwnerType      *string                `json:"owner_type,omitempty"`
	// TaxID is the owner's tax number, kept on its tax profile; nil leaves it unchanged, "" clears it.
	TaxID          *string                `json:"tax_id,omitempty"`
	// TaxpayerSubcategory sets the tax profile's subcategory (the kind of SCI); nil leaves it, "" clears it.
	TaxpayerSubcategory *string `json:"taxpayer_subcategory,omitempty"`
	Address        *AddressRequest        `json:"address,omitempty"`
	TaxInfo        *TaxInfoRequest        `json:"tax_info,omitempty"`
	Metadata       map[string]interface{} `json:"metadata,omitempty"`
}

// SalutationsValid reports whether the salutation codes are valid (or empty).
func (r CreateOwnerRequest) SalutationsValid() bool {
	return domain.IsValidSalutationCode(r.Salutation) && domain.IsValidSalutationCode(r.ManagerSalutation)
}

// SalutationsValid reports whether the provided salutation codes are valid (or empty).
func (r UpdateOwnerRequest) SalutationsValid() bool {
	return (r.Salutation == nil || domain.IsValidSalutationCode(*r.Salutation)) &&
		(r.ManagerSalutation == nil || domain.IsValidSalutationCode(*r.ManagerSalutation))
}

// AddressRequest represents address information
type AddressRequest struct {
	Street     string `json:"street"`
	City       string `json:"city"`
	Region     string `json:"region"`
	PostalCode string `json:"postal_code"`
	Country    string `json:"country"`
}

// TaxInfoRequest represents tax information
type TaxInfoRequest struct {
	TaxID   string   `json:"tax_id"`
	TaxType string   `json:"tax_type"`
	TaxRate *float64 `json:"tax_rate,omitempty"`
}

// OwnerResponse represents an owner response
// Used by /full endpoint - includes both masked and full identity document values
type OwnerResponse struct {
	ID                 domain.ID              `json:"id"`
	CreatedAt          time.Time              `json:"created_at"`
	UpdatedAt          time.Time              `json:"updated_at"`
	CreatedBy          domain.ID              `json:"created_by"`
	UpdatedBy          domain.ID              `json:"updated_by"`
	TenantID           domain.ID              `json:"tenant_id"`
	Version            int                    `json:"version"`
	FirstName          string                 `json:"first_name"`
	LastName           string                 `json:"last_name"`
	CompanyName        string                 `json:"company_name,omitempty"`
	ManagerName        string                 `json:"manager_name,omitempty"`
	Salutation         *string                `json:"salutation"`
	ManagerSalutation  *string                `json:"manager_salutation"`
	LegalForm          string                 `json:"legal_form"`
	PostalAddress      *domain.PostalAddress  `json:"postal_address,omitempty"`
	DisplayName        string                 `json:"display_name,omitempty"`
	// TaxManagementPreference (owner, agency, exempt) and the default commission.
	TaxManagementPreference string  `json:"tax_management_preference,omitempty"`
	DefaultCommissionType   string  `json:"default_commission_type,omitempty"`
	DefaultCommissionValue  float64 `json:"default_commission_value"`
	Email              string                 `json:"email"`
	Phone              string                 `json:"phone"`
	SecondaryPhone     string                 `json:"secondary_phone,omitempty"`
	OwnerType          string                 `json:"owner_type"`
	OwnerCode          *string                `json:"owner_code,omitempty"`
	Status               string                 `json:"status"`
	VerificationStatus   string                 `json:"verification_status"`
	IDVerificationStatus string                 `json:"id_verification_status"`
	InvitationStatus     string                 `json:"invitation_status"`
	// InvitationError says why a portal invitation asked for on create could not
	// be sent (InvitationStatus is then "failed"). Set on create only.
	InvitationError string `json:"invitation_error,omitempty"`
	HasLinkedUser      bool                   `json:"has_linked_user"`
	PropertiesCount    int64                  `json:"properties_count"`
	// PrimaryContact is set by the owner directory list.
	PrimaryContact *ownerDomain.PrimaryContact `json:"primary_contact,omitempty"`
	// Set by the owner directory list (its optional columns): the owner's active engagement types
	// (rental, tax, sales), its tax profile state (complete, incomplete, missing) and whether it has a payout
	// account. Absent elsewhere.
	EngagementTypes  []string `json:"engagement_types,omitempty"`
	TaxProfileState  string   `json:"tax_profile_state,omitempty"`
	HasPayoutAccount *bool    `json:"has_payout_account,omitempty"`
	Address            *AddressResponse       `json:"address,omitempty"`
	TaxInfo            *TaxInfoResponse       `json:"tax_info,omitempty"`
	Metadata           map[string]interface{} `json:"metadata,omitempty"`
	// Identity documents - full values (for /full endpoint with permission)
	PassportNumber  string `json:"passport_number,omitempty"`
	NationalID      string `json:"national_id,omitempty"`
	TaxID           string `json:"tax_id,omitempty"`
	HasIdentityDocs bool   `json:"has_identity_docs"`
	// Masked versions (used internally, mapped to same JSON keys for regular endpoint)
	PassportNumberMasked string `json:"-"`
	NationalIDMasked     string `json:"-"`
	TaxIDMasked          string `json:"-"`
}

// OwnersResponse represents a paginated list of owners
type OwnersResponse struct {
	Owners   []OwnerResponse `json:"owners"`
	Total    int64           `json:"total"`
	Page     int             `json:"page"`
	PageSize int             `json:"page_size"`
}

// AddressResponse represents address information in responses
type AddressResponse struct {
	Street     string `json:"street"`
	City       string `json:"city"`
	Region     string `json:"region"`
	PostalCode string `json:"postal_code"`
	Country    string `json:"country"`
}

// TaxInfoResponse represents tax information in responses
type TaxInfoResponse struct {
	TaxID   string   `json:"tax_id"`
	TaxType string   `json:"tax_type"`
	TaxRate *float64 `json:"tax_rate,omitempty"`
}

// Bank Account DTOs

// CreateBankAccountRequest represents the request to create a bank account
type CreateBankAccountRequest struct {
	AccountHolderName string `json:"account_holder_name" validate:"required"`
	BankName          string `json:"bank_name" validate:"required"`
	AccountNumber     string `json:"account_number" validate:"required"`
	BankCode          string `json:"bank_code,omitempty"`
	IBAN              string `json:"iban,omitempty"`
	SWIFT             string `json:"swift,omitempty"`
	AccountType       string `json:"account_type,omitempty"`
	Currency          string `json:"currency,omitempty"`
	IsPrimary         bool   `json:"is_primary"`
	Notes             string `json:"notes,omitempty"`
	// Label helps staff recognise the account ("Main account"); optional.
	Label string `json:"label,omitempty"`
}

// UpdateBankAccountRequest represents the request to update a bank account
type UpdateBankAccountRequest struct {
	AccountHolderName *string `json:"account_holder_name,omitempty"`
	BankName          *string `json:"bank_name,omitempty"`
	AccountNumber     *string `json:"account_number,omitempty"`
	BankCode          *string `json:"bank_code,omitempty"`
	IBAN              *string `json:"iban,omitempty"`
	SWIFT             *string `json:"swift,omitempty"`
	AccountType       *string `json:"account_type,omitempty"`
	Currency          *string `json:"currency,omitempty"`
	IsPrimary         *bool   `json:"is_primary,omitempty"`
	Notes             *string `json:"notes,omitempty"`
	Label             *string `json:"label,omitempty"`
}

// BulkStatusUpdateRequest represents the request to update status for multiple owners
type BulkStatusUpdateRequest struct {
	OwnerIDs []string `json:"owner_ids" validate:"required,min=1,max=100"`
	Status   string   `json:"status" validate:"required,oneof=active inactive"`
	Reason   string   `json:"reason,omitempty"`
}

// BulkStatusUpdateResult represents the result of a single owner status update
type BulkStatusUpdateResult struct {
	OwnerID string `json:"owner_id"`
	Status  string `json:"status"` // "success" or "failed"
	Error   string `json:"error,omitempty"`
}

// BulkStatusUpdateResponse represents the response for bulk status update
type BulkStatusUpdateResponse struct {
	Processed int                      `json:"processed"`
	Failed    int                      `json:"failed"`
	Results   []BulkStatusUpdateResult `json:"results"`
}

// BankAccountResponse represents a bank account response
type BankAccountResponse struct {
	ID                domain.ID `json:"id"`
	OwnerID           domain.ID `json:"owner_id"`
	BankName          string    `json:"bank_name"`
	BankCode          string    `json:"bank_code,omitempty"`
	AccountNumber     string    `json:"account_number"`
	AccountHolderName string    `json:"account_holder_name"`
	AccountType       string    `json:"account_type"`
	IBAN              string    `json:"iban,omitempty"`
	SWIFT             string    `json:"swift,omitempty"`
	IsActive          bool      `json:"is_active"`
	IsPrimary         bool      `json:"is_primary"`
	IsVerified        bool      `json:"is_verified"`
	Currency          string    `json:"currency"`
	Notes             string    `json:"notes,omitempty"`
	Label             string    `json:"label,omitempty"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}
