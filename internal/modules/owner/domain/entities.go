package domain

import (
	"errors"
	"time"

	"maagi/internal/shared/domain"
)

// BankAccount represents a bank account (maps to financial.bank_accounts table)
type BankAccount struct {
	// Core fields that match financial.bank_accounts exactly
	ID        domain.ID `json:"id"`
	TenantID  domain.ID `json:"tenant_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	CreatedBy domain.ID `json:"created_by"` // Note: No updated_by in financial table

	// Account Information (mapped to financial.bank_accounts columns)
	AccountName   string `json:"account_name"`   // Maps to account_name
	AccountType   string `json:"account_type"`   // Maps to account_type
	BankName      string `json:"bank_name"`      // Maps to bank_name
	AccountNumber string `json:"account_number"` // Maps to account_number

	// International Identification
	IBAN          string `json:"iban"`           // Maps to iban
	SwiftCode     string `json:"swift_code"`     // Maps to swift_code (not swift)
	RoutingNumber string `json:"routing_number"` // Maps to routing_number

	// Financial Information
	Currency       string  `json:"currency"`        // Maps to currency
	CurrentBalance float64 `json:"current_balance"` // Maps to current_balance

	// Status Flags
	IsActive  bool `json:"is_active"`  // Maps to is_active
	IsDefault bool `json:"is_default"` // Maps to is_default

	// Additional Information
	Notes    string         `json:"notes"`    // Maps to notes
	Metadata domain.JSONMap `json:"metadata"` // Maps to metadata

	// Owner relationship (not in database - managed in application)
	OwnerID domain.ID `json:"owner_id"` // Not stored in financial table, managed separately
}

// PropertyOwner represents the relationship between an owner and a property
type PropertyOwner struct {
	domain.Entity

	// Relationship
	OwnerID    domain.ID `json:"owner_id"`
	PropertyID domain.ID `json:"property_id"`

	// Ownership Details
	OwnershipType       OwnershipType `json:"ownership_type"`
	OwnershipPercentage float64       `json:"ownership_percentage"`

	// Legal Information
	AcquisitionDate  time.Time     `json:"acquisition_date"`
	AcquisitionPrice *domain.Money `json:"acquisition_price"`
	TitleDeedNumber  string        `json:"title_deed_number"`

	// Status
	IsPrimary bool `json:"is_primary"`
	Active    bool `json:"is_active"`

	// Additional Information
	Notes     string     `json:"notes"`
	Documents []Document `json:"documents"`
}

// Document represents a document associated with an owner or property
type Document struct {
	domain.Entity

	// Document Information
	DocumentType DocumentType `json:"document_type"`
	Title        string       `json:"title"`
	Description  string       `json:"description"`

	// File Information
	FileName string `json:"file_name"`
	FileSize int64  `json:"file_size"`
	MimeType string `json:"mime_type"`
	FileURL  string `json:"file_url"`
	FileHash string `json:"file_hash"`

	// Relationships
	OwnerID           *domain.ID `json:"owner_id"`
	PropertyID        *domain.ID `json:"property_id"`
	RelatedEntityType string     `json:"related_entity_type"`
	RelatedEntityID   *domain.ID `json:"related_entity_id"`

	// Status and Verification
	Status     DocumentStatus `json:"status"`
	IsVerified bool           `json:"is_verified"`
	VerifiedBy *domain.ID     `json:"verified_by"`
	VerifiedAt *time.Time     `json:"verified_at"`

	// Expiration
	ExpiresAt *time.Time `json:"expires_at"`

	// Additional Information
	Tags     []string       `json:"tags"`
	Notes    string         `json:"notes"`
	Metadata domain.JSONMap `json:"metadata"`
}

// Insurance represents an insurance policy
type Insurance struct {
	domain.Entity

	// Policy Information
	PolicyNumber  string        `json:"policy_number"`
	InsuranceType InsuranceType `json:"insurance_type"`
	PolicyName    string        `json:"policy_name"`

	// Relationships
	OwnerID    *domain.ID `json:"owner_id"`
	PropertyID *domain.ID `json:"property_id"`

	// Insurance Company
	InsuranceCompany string `json:"insurance_company"`
	AgentName        string `json:"agent_name"`
	AgentContact     string `json:"agent_contact"`

	// Coverage
	CoverageAmount   domain.Money  `json:"coverage_amount"`
	Deductible       *domain.Money `json:"deductible"`
	Premium          domain.Money  `json:"premium"`
	PremiumFrequency string        `json:"premium_frequency"`

	// Dates
	StartDate   time.Time `json:"start_date"`
	EndDate     time.Time `json:"end_date"`
	RenewalDate time.Time `json:"renewal_date"`

	// Status
	Status      InsuranceStatus `json:"status"`
	IsAutoRenew bool            `json:"is_auto_renew"`

	// Additional Information
	Coverage   []string   `json:"coverage"`
	Exclusions []string   `json:"exclusions"`
	Notes      string     `json:"notes"`
	Documents  []Document `json:"documents"`
}

// Enums
type OwnershipType string

const (
	OwnershipTypeFull           OwnershipType = "full"
	OwnershipTypeJoint          OwnershipType = "joint"
	OwnershipTypePartial        OwnershipType = "partial"
	OwnershipTypeTenantInCommon OwnershipType = "tenant_in_common"
)

type DocumentType string

const (
	DocumentTypeIdentityCard    DocumentType = "identity_card"
	DocumentTypePassport        DocumentType = "passport"
	DocumentTypeTitleDeed       DocumentType = "title_deed"
	DocumentTypeLandCertificate DocumentType = "land_certificate"
	DocumentTypeTaxDocument     DocumentType = "tax_document"
	DocumentTypeContract        DocumentType = "contract"
	DocumentTypeInvoice         DocumentType = "invoice"
	DocumentTypeReceipt         DocumentType = "receipt"
	DocumentTypeOther           DocumentType = "other"
)

type DocumentStatus string

const (
	DocumentStatusActive   DocumentStatus = "active"
	DocumentStatusExpired  DocumentStatus = "expired"
	DocumentStatusInactive DocumentStatus = "inactive"
	DocumentStatusPending  DocumentStatus = "pending"
)

type InsuranceType string

const (
	InsuranceTypeProperty  InsuranceType = "property"
	InsuranceTypeLiability InsuranceType = "liability"
	InsuranceTypeRental    InsuranceType = "rental"
	InsuranceTypeContents  InsuranceType = "contents"
	InsuranceTypeLife      InsuranceType = "life"
	InsuranceTypeHealth    InsuranceType = "health"
)

type InsuranceStatus string

const (
	InsuranceStatusActive    InsuranceStatus = "active"
	InsuranceStatusExpired   InsuranceStatus = "expired"
	InsuranceStatusCanceled  InsuranceStatus = "canceled"
	InsuranceStatusSuspended InsuranceStatus = "suspended"
)

type TaxManagementPreference string

const (
	TaxManagementOwner  TaxManagementPreference = "owner"
	TaxManagementAgency TaxManagementPreference = "agency"
	TaxManagementExempt TaxManagementPreference = "exempt"
)

type CommissionType string

const (
	CommissionTypePercentage CommissionType = "percentage"
	CommissionTypeFixed      CommissionType = "fixed"
	CommissionTypeTiered     CommissionType = "tiered"
	CommissionTypeNone       CommissionType = "none"
)

// Domain methods

// NewBankAccount creates a new bank account (maps to financial.bank_accounts)
func NewBankAccount(ownerID, tenantID, createdBy domain.ID, bankName, accountNumber, accountName string) *BankAccount {
	now := time.Now()
	return &BankAccount{
		ID:             domain.NewID(),
		TenantID:       tenantID,
		CreatedAt:      now,
		UpdatedAt:      now,
		CreatedBy:      createdBy,
		OwnerID:        ownerID, // Not stored in DB, managed separately
		AccountName:    accountName,
		AccountType:    "checking",
		BankName:       bankName,
		AccountNumber:  accountNumber,
		Currency:       "XOF",
		CurrentBalance: 0,
		IsActive:       true,
		IsDefault:      false,
		Metadata:       make(domain.JSONMap),
	}
}

// Validate validates the bank account
func (b *BankAccount) Validate() error {
	if b.BankName == "" {
		return errors.New("bank name is required")
	}
	if b.AccountName == "" {
		return errors.New("account name is required")
	}
	if b.AccountType == "" {
		return errors.New("account type is required")
	}
	// Note: OwnerID validation removed since it's not stored in financial table
	return nil
}

// NewPropertyOwner creates a new property ownership relationship
func NewPropertyOwner(ownerID, propertyID, tenantID, createdBy domain.ID, ownershipType OwnershipType, percentage float64, acquisitionDate time.Time) *PropertyOwner {
	return &PropertyOwner{
		Entity:              domain.NewEntity(domain.NewID(), tenantID, createdBy),
		OwnerID:             ownerID,
		PropertyID:          propertyID,
		OwnershipType:       ownershipType,
		OwnershipPercentage: percentage,
		AcquisitionDate:     acquisitionDate,
		Active:              true,
	}
}

// Validate validates the property ownership
func (po *PropertyOwner) Validate() error {
	if po.OwnerID.IsEmpty() {
		return errors.New("owner ID is required")
	}
	if po.PropertyID.IsEmpty() {
		return errors.New("property ID is required")
	}
	if po.OwnershipPercentage <= 0 || po.OwnershipPercentage > 100 {
		return errors.New("ownership percentage must be between 0 and 100")
	}
	return nil
}

// IsActive returns true if the property ownership is active
func (po *PropertyOwner) IsActive() bool {
	return po.Active
}

// NewDocument creates a new document
func NewDocument(documentType DocumentType, title, fileName, fileURL string, tenantID, createdBy domain.ID) *Document {
	return &Document{
		Entity:       domain.NewEntity(domain.NewID(), tenantID, createdBy),
		DocumentType: documentType,
		Title:        title,
		FileName:     fileName,
		FileURL:      fileURL,
		Status:       DocumentStatusActive,
		IsVerified:   false,
		Tags:         make([]string, 0),
		Metadata:     make(domain.JSONMap),
	}
}

// Validate validates the document
func (d *Document) Validate() error {
	if d.Title == "" {
		return errors.New("title is required")
	}
	if d.FileName == "" {
		return errors.New("file name is required")
	}
	if d.FileURL == "" {
		return errors.New("file URL is required")
	}
	return nil
}

// NewInsurance creates a new insurance policy
func NewInsurance(policyNumber string, insuranceType InsuranceType, policyName, insuranceCompany string,
	coverageAmount, premium domain.Money, startDate, endDate time.Time, tenantID, createdBy domain.ID) *Insurance {
	return &Insurance{
		Entity:           domain.NewEntity(domain.NewID(), tenantID, createdBy),
		PolicyNumber:     policyNumber,
		InsuranceType:    insuranceType,
		PolicyName:       policyName,
		InsuranceCompany: insuranceCompany,
		CoverageAmount:   coverageAmount,
		Premium:          premium,
		PremiumFrequency: "annual",
		StartDate:        startDate,
		EndDate:          endDate,
		RenewalDate:      endDate,
		Status:           InsuranceStatusActive,
		IsAutoRenew:      false,
		Coverage:         make([]string, 0),
		Exclusions:       make([]string, 0),
	}
}

// Validate validates the insurance policy
func (i *Insurance) Validate() error {
	if i.PolicyNumber == "" {
		return errors.New("policy number is required")
	}
	if i.PolicyName == "" {
		return errors.New("policy name is required")
	}
	if i.InsuranceCompany == "" {
		return errors.New("insurance company is required")
	}
	if i.StartDate.After(i.EndDate) {
		return errors.New("start date must be before end date")
	}
	return nil
}

// Table names
func (BankAccount) TableName() string {
	return "financial.bank_accounts"
}

func (PropertyOwner) TableName() string {
	return "owner.property_owners"
}

func (Document) TableName() string {
	return "owner.documents"
}

func (Insurance) TableName() string {
	return "owner.insurances"
}
