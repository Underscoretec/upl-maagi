package domain

import (
	"errors"
	"time"

	"maagi/internal/shared/domain"
)

// TaxAccount represents the aggregate root for comprehensive tax management
// Follows DDD principles with proper tenant separation and property manager access control
type TaxAccount struct {
	domain.AggregateRoot

	// Core identification with tenant separation
	PropertyID    domain.ID `json:"property_id"`
	OwnerID       domain.ID `json:"owner_id"`
	TaxIdentifier string    `json:"tax_identifier"`

	// Account management
	Status TaxAccountStatus `json:"status"`

	// Regional Configuration with multi-tenant support
	Country         string              `json:"country"`          // ISO country code
	TaxJurisdiction string              `json:"tax_jurisdiction"` // State/Region/Province
	LocalTaxCode    string              `json:"local_tax_code"`   // Local authority tax code
	PaymentSchedule PaymentScheduleType `json:"payment_schedule"`
	Currency        string              `json:"currency"` // XOF, GHS, NGN, SLE, LRD
	Language        string              `json:"language"` // en, fr, pt
	LegalSystem     LegalSystemType     `json:"legal_system"`

	// Current assessment and tax information
	CurrentAssessment domain.Money `json:"current_assessment"`
	YearlyTaxAmount   domain.Money `json:"yearly_tax_amount"`

	// GORM columns for Money fields (with tenant-aware naming)
	CurrentAssessmentAmount   int64
	CurrentAssessmentCurrency string
	YearlyTaxAmountAmount     int64
	YearlyTaxAmountCurrency   string

	// Tax periods
	CurrentTaxYear     int        `json:"current_tax_year"`
	TaxPeriodStart     time.Time  `json:"tax_period_start"`
	TaxPeriodEnd       time.Time  `json:"tax_period_end"`
	LastAssessmentDate *time.Time `json:"last_assessment_date"`
	NextPaymentDue     *time.Time `json:"next_payment_due"`

	// Compliance and management tracking
	IsCompliant     bool       `json:"is_compliant"`
	ComplianceScore float64    `json:"compliance_score"`
	LastAuditDate   *time.Time `json:"last_audit_date"`

	// Property Manager access control
	PropertyManagerID *domain.ID `json:"property_manager_id"`

	// Relationships (using proper tenant separation)
	PropertyAssessments []PropertyTaxAssessment `json:"property_assessments,omitempty"`
	TaxPayments         []TaxPayment            `json:"tax_payments,omitempty"`
	TaxDeclarations     []TaxDeclaration        `json:"tax_declarations,omitempty"`
	TaxInstallments     []TaxInstallment        `json:"tax_installments,omitempty"`
	TaxExemptions       []TaxExemption          `json:"tax_exemptions,omitempty"`
	TaxNotices          []TaxNotice             `json:"tax_notices,omitempty"`
	LegalProceedings    []TaxLegalProceeding    `json:"legal_proceedings,omitempty"`
}

// PropertyTaxAssessment represents a property tax assessment (consolidated from property module)
type PropertyTaxAssessment struct {
	domain.Entity
	TaxAccountID domain.ID `json:"tax_account_id"`
	PropertyID   domain.ID `json:"property_id"`

	// Assessment identification
	AssessmentNumber string    `json:"assessment_number"`
	TaxYear          int       `json:"tax_year"`
	TaxPeriod        TaxPeriod `json:"tax_period"`

	// Assessment details with Money type
	AssessedValue domain.Money `json:"assessed_value"`
	TaxRate       float64      `json:"tax_rate"`
	TaxAmount     domain.Money `json:"tax_amount"`

	// GORM columns for Money fields
	AssessedValueAmount   int64
	AssessedValueCurrency string
	TaxAmountAmount       int64
	TaxAmountCurrency     string

	// Tax authority information
	TaxAuthority          string  `json:"tax_authority"`
	TaxAuthorityReference *string `json:"tax_authority_reference"`
	TaxJurisdiction       *string `json:"tax_jurisdiction"`
	PropertyTaxID         *string `json:"property_tax_id"`

	// Assessment dates
	AssessmentDate time.Time  `json:"assessment_date"`
	IssuedDate     time.Time  `json:"issued_date"`
	DueDate        time.Time  `json:"due_date"`
	DelinquentDate *time.Time `json:"delinquent_date"`

	// Exemptions and adjustments
	Exemptions       map[string]interface{} `json:"exemptions"`
	ExemptionAmount  domain.Money           `json:"exemption_amount"`
	Adjustments      map[string]interface{} `json:"adjustments"`
	AdjustmentAmount domain.Money           `json:"adjustment_amount"`
	FinalTaxAmount   domain.Money           `json:"final_tax_amount"`

	// GORM columns for adjustment Money fields
	ExemptionAmountAmount    int64
	ExemptionAmountCurrency  string
	AdjustmentAmountAmount   int64
	AdjustmentAmountCurrency string
	FinalTaxAmountAmount     int64
	FinalTaxAmountCurrency   string

	// Property details snapshot
	PropertyType *string  `json:"property_type"`
	PropertyUse  *string  `json:"property_use"`  // residential, commercial, industrial
	LandArea     *float64 `json:"land_area"`     // in square meters
	BuildingArea *float64 `json:"building_area"` // in square meters

	// Payment status
	PaymentStatus TaxPaymentStatus `json:"payment_status"`
	TotalPaid     domain.Money     `json:"total_paid"`
	BalanceDue    domain.Money     `json:"balance_due"`

	// GORM columns for payment Money fields
	TotalPaidAmount    int64
	TotalPaidCurrency  string
	BalanceDueAmount   int64
	BalanceDueCurrency string

	// Owner responsibility
	OwnerID              *domain.ID `json:"owner_id"`
	OwnerSharePercentage *float64   `json:"owner_share_percentage"`

	// Appeal information
	AppealStatus    *AppealStatus `json:"appeal_status"`
	AppealDate      *time.Time    `json:"appeal_date"`
	AppealReference *string       `json:"appeal_reference"`
	AppealOutcome   *string       `json:"appeal_outcome"`

	// Documents
	AssessmentDocumentURL string   `json:"assessment_document_url"`
	ReceiptDocumentURLs   []string `json:"receipt_document_urls"`
	AppealDocumentURLs    []string `json:"appeal_document_urls"`

	// Notes and metadata
	Notes    *string                `json:"notes"`
	Metadata map[string]interface{} `json:"metadata"`

	// Relationships
	TaxAccount TaxAccount `json:"tax_account"`
}

// TableName returns the table name for GORM
func (TaxAccount) TableName() string {
	return "tax.tax_accounts"
}

// TableName returns the table name for GORM
func (PropertyTaxAssessment) TableName() string {
	return "tax.property_assessments"
}

// NewTaxAccount creates a new tax account with proper tenant separation
func NewTaxAccount(
	propertyID, ownerID, tenantID, createdBy domain.ID,
	taxIdentifier, country string,
	paymentSchedule PaymentScheduleType,
	yearlyTaxAmount domain.Money,
	taxYear int,
	propertyManagerID *domain.ID,
) (*TaxAccount, error) {
	if propertyID.IsEmpty() {
		return nil, errors.New("property ID is required")
	}
	if ownerID.IsEmpty() {
		return nil, errors.New("owner ID is required")
	}
	if tenantID.IsEmpty() {
		return nil, errors.New("tenant ID is required for multi-tenant application")
	}
	if taxIdentifier == "" {
		return nil, errors.New("tax identifier is required")
	}
	if country == "" {
		return nil, errors.New("country is required")
	}
	if yearlyTaxAmount.Amount <= 0 {
		return nil, errors.New("yearly tax amount must be positive")
	}
	if taxYear < 2020 || taxYear > time.Now().Year()+1 {
		return nil, errors.New("invalid tax year")
	}

	// Get country configuration
	config := GetCountryTaxConfig(country)
	if config == nil {
		return nil, errors.New("unsupported country")
	}

	account := &TaxAccount{
		AggregateRoot:     domain.NewAggregateRoot(domain.NewID(), tenantID, createdBy),
		PropertyID:        propertyID,
		OwnerID:           ownerID,
		TaxIdentifier:     taxIdentifier,
		Status:            TaxAccountStatusActive,
		YearlyTaxAmount:   yearlyTaxAmount,
		CurrentAssessment: yearlyTaxAmount,
		Country:           country,
		PaymentSchedule:   paymentSchedule,
		Currency:          config.Currency,
		Language:          config.Language,
		LegalSystem:       config.LegalSystem,
		CurrentTaxYear:    taxYear,
		TaxPeriodStart:    time.Date(taxYear, 1, 1, 0, 0, 0, 0, time.UTC),
		TaxPeriodEnd:      time.Date(taxYear, 12, 31, 23, 59, 59, 0, time.UTC),
		IsCompliant:       true,
		ComplianceScore:   100.0,
		PropertyManagerID: propertyManagerID,
	}

	// Set Money field columns
	account.syncMoneyFields()

	// Validate business rules
	if err := account.ValidateInvariants(); err != nil {
		return nil, err
	}

	// Publish domain event
	event := NewTaxAccountCreatedEvent(
		account.ID, propertyID, ownerID, tenantID, createdBy,
		taxIdentifier, country, paymentSchedule, yearlyTaxAmount, taxYear,
	)
	account.AddEvent(event)

	return account, nil
}

// NewPropertyTaxAssessment creates a new property tax assessment
func NewPropertyTaxAssessment(
	taxAccountID, propertyID, tenantID, createdBy domain.ID,
	assessmentNumber string,
	taxYear int,
	taxPeriod TaxPeriod,
	assessedValue domain.Money,
	taxRate float64,
	taxAuthority string,
	assessmentDate, issuedDate, dueDate time.Time,
	ownerID *domain.ID,
) (*PropertyTaxAssessment, error) {
	if taxAccountID.IsEmpty() {
		return nil, errors.New("tax account ID is required")
	}
	if propertyID.IsEmpty() {
		return nil, errors.New("property ID is required")
	}
	if tenantID.IsEmpty() {
		return nil, errors.New("tenant ID is required for multi-tenant application")
	}
	if assessmentNumber == "" {
		return nil, errors.New("assessment number is required")
	}
	if assessedValue.Amount <= 0 {
		return nil, errors.New("assessed value must be positive")
	}
	if taxRate <= 0 || taxRate > 1 {
		return nil, errors.New("tax rate must be between 0 and 1")
	}
	if taxAuthority == "" {
		return nil, errors.New("tax authority is required")
	}

	// Calculate tax amount
	taxAmount := domain.Money{
		Amount:   int64(float64(assessedValue.Amount) * taxRate),
		Currency: assessedValue.Currency,
	}

	assessment := &PropertyTaxAssessment{
		Entity:               domain.NewEntity(domain.NewID(), tenantID, createdBy),
		TaxAccountID:         taxAccountID,
		PropertyID:           propertyID,
		AssessmentNumber:     assessmentNumber,
		TaxYear:              taxYear,
		TaxPeriod:            taxPeriod,
		AssessedValue:        assessedValue,
		TaxRate:              taxRate,
		TaxAmount:            taxAmount,
		TaxAuthority:         taxAuthority,
		AssessmentDate:       assessmentDate,
		IssuedDate:           issuedDate,
		DueDate:              dueDate,
		ExemptionAmount:      domain.Money{Amount: 0, Currency: assessedValue.Currency},
		AdjustmentAmount:     domain.Money{Amount: 0, Currency: assessedValue.Currency},
		FinalTaxAmount:       taxAmount,
		PaymentStatus:        TaxPaymentStatusPending,
		TotalPaid:            domain.Money{Amount: 0, Currency: assessedValue.Currency},
		OwnerID:              ownerID,
		OwnerSharePercentage: func() *float64 { p := 100.0; return &p }(),
	}

	// Set Money field columns
	assessment.syncMoneyFields()

	// Calculate balance due
	assessment.RecalculateBalanceDue()

	return assessment, nil
}

// Domain methods for TaxAccount

// HasPropertyManagerAccess checks if a property manager has access to this tax account
func (ta *TaxAccount) HasPropertyManagerAccess(propertyManagerID domain.ID) bool {
	if ta.PropertyManagerID == nil {
		return false
	}
	return *ta.PropertyManagerID == propertyManagerID
}

// UpdateAssessment updates the current assessment for the tax account
func (ta *TaxAccount) UpdateAssessment(newAssessment domain.Money, assessedBy domain.ID, reason string) error {
	if newAssessment.Amount <= 0 {
		return errors.New("assessment amount must be positive")
	}

	oldAssessment := ta.CurrentAssessment
	ta.CurrentAssessment = newAssessment
	ta.YearlyTaxAmount = newAssessment
	now := time.Now()
	ta.LastAssessmentDate = &now
	ta.UpdatedAt = now
	ta.UpdatedBy = assessedBy

	// Update Money field columns
	ta.syncMoneyFields()

	// Create domain event
	event := NewTaxAssessmentUpdatedEvent(
		ta.ID, ta.TenantID, assessedBy,
		oldAssessment, newAssessment, now, reason,
	)
	ta.AddEvent(event)

	return ta.ValidateInvariants()
}

// AssignPropertyManager assigns a property manager to this tax account
func (ta *TaxAccount) AssignPropertyManager(propertyManagerID domain.ID, assignedBy domain.ID) error {
	if propertyManagerID.IsEmpty() {
		return errors.New("property manager ID is required")
	}

	ta.PropertyManagerID = &propertyManagerID
	ta.UpdatedBy = assignedBy
	ta.UpdatedAt = time.Now()

	return nil
}

// RemovePropertyManager removes the property manager from this tax account
func (ta *TaxAccount) RemovePropertyManager(removedBy domain.ID) error {
	ta.PropertyManagerID = nil
	ta.UpdatedBy = removedBy
	ta.UpdatedAt = time.Now()

	return nil
}

// ValidateInvariants validates business rules with tenant separation
func (ta *TaxAccount) ValidateInvariants() error {
	// Tenant ID must be present for multi-tenant application
	if ta.TenantID.IsEmpty() {
		return errors.New("tenant ID is required for multi-tenant application")
	}

	// Validate country-specific payment schedule
	config := GetCountryTaxConfig(ta.Country)
	if config == nil {
		return errors.New("invalid country configuration")
	}

	if !config.IsValidPaymentSchedule(ta.PaymentSchedule) {
		return errors.New("invalid payment schedule for country")
	}

	// Validate currency matches country
	if ta.Currency != config.Currency {
		return errors.New("currency mismatch with country")
	}

	// Cannot be compliant with overdue payments
	if ta.HasOverduePayments() && ta.IsCompliant {
		return errors.New("cannot be compliant with overdue payments")
	}

	// Compliance score must be between 0 and 100
	if ta.ComplianceScore < 0 || ta.ComplianceScore > 100 {
		return errors.New("compliance score must be between 0 and 100")
	}

	// Legal system must match country
	if ta.LegalSystem != config.LegalSystem {
		return errors.New("legal system mismatch with country")
	}

	// Tax year must be reasonable
	currentYear := time.Now().Year()
	if ta.CurrentTaxYear < currentYear-10 || ta.CurrentTaxYear > currentYear+1 {
		return errors.New("invalid tax year")
	}

	// Assessment and yearly amount must be positive
	if ta.CurrentAssessment.Amount <= 0 || ta.YearlyTaxAmount.Amount <= 0 {
		return errors.New("tax amounts must be positive")
	}

	return nil
}

// Domain methods for PropertyTaxAssessment

// ApplyExemption applies a tax exemption to the assessment
func (pta *PropertyTaxAssessment) ApplyExemption(exemptionType string, exemptionAmount *domain.Money, exemptionPercentage *float64) error {
	if exemptionAmount == nil && exemptionPercentage == nil {
		return errors.New("either exemption amount or percentage must be provided")
	}

	var exemptionValue domain.Money
	if exemptionAmount != nil {
		exemptionValue = *exemptionAmount
	} else {
		exemptionValue = domain.Money{
			Amount:   int64(float64(pta.TaxAmount.Amount) * (*exemptionPercentage / 100)),
			Currency: pta.TaxAmount.Currency,
		}
	}

	// Store exemption details
	if pta.Exemptions == nil {
		pta.Exemptions = make(map[string]interface{})
	}
	pta.Exemptions[exemptionType] = map[string]interface{}{
		"amount":     exemptionValue.Amount,
		"percentage": exemptionPercentage,
		"applied_at": time.Now(),
	}

	// Update exemption amount
	pta.ExemptionAmount = domain.Money{
		Amount:   pta.ExemptionAmount.Amount + exemptionValue.Amount,
		Currency: pta.ExemptionAmount.Currency,
	}

	// Recalculate final tax amount
	pta.RecalculateBalanceDue()
	pta.syncMoneyFields()

	return nil
}

// RecordPayment records a payment against this assessment
func (pta *PropertyTaxAssessment) RecordPayment(paymentAmount int64, paymentID domain.ID) error {
	if paymentAmount <= 0 {
		return errors.New("payment amount must be positive")
	}

	// Update total paid
	pta.TotalPaid = domain.Money{
		Amount:   pta.TotalPaid.Amount + paymentAmount,
		Currency: pta.TotalPaid.Currency,
	}

	// Recalculate balance due and update status
	pta.RecalculateBalanceDue()
	pta.UpdatePaymentStatus()
	pta.syncMoneyFields()

	return nil
}

// RecalculateBalanceDue recalculates the balance due after exemptions and payments
func (pta *PropertyTaxAssessment) RecalculateBalanceDue() {
	// Calculate final tax amount (tax amount - exemptions + adjustments)
	finalAmount := pta.TaxAmount.Amount - pta.ExemptionAmount.Amount + pta.AdjustmentAmount.Amount
	if finalAmount < 0 {
		finalAmount = 0
	}

	pta.FinalTaxAmount = domain.Money{
		Amount:   finalAmount,
		Currency: pta.TaxAmount.Currency,
	}

	// Calculate balance due (final amount - total paid)
	balanceDue := finalAmount - pta.TotalPaid.Amount
	if balanceDue < 0 {
		balanceDue = 0
	}

	pta.BalanceDue = domain.Money{
		Amount:   balanceDue,
		Currency: pta.TaxAmount.Currency,
	}
}

// UpdatePaymentStatus updates the payment status based on balance due
func (pta *PropertyTaxAssessment) UpdatePaymentStatus() {
	if pta.BalanceDue.Amount == 0 {
		pta.PaymentStatus = TaxPaymentStatusPaid
	} else if pta.TotalPaid.Amount > 0 {
		pta.PaymentStatus = TaxPaymentStatusPartial
	} else if time.Now().After(pta.DueDate) {
		pta.PaymentStatus = TaxPaymentStatusOverdue
	} else {
		pta.PaymentStatus = TaxPaymentStatusPending
	}
}

// FileAppeal files an appeal for this assessment
func (pta *PropertyTaxAssessment) FileAppeal(appealReference string, appealOutcome *string) error {
	if appealReference == "" {
		return errors.New("appeal reference is required")
	}

	status := AppealStatusPending
	pta.AppealStatus = &status
	now := time.Now()
	pta.AppealDate = &now
	pta.AppealReference = &appealReference
	pta.AppealOutcome = appealOutcome

	return nil
}

// Helper methods

// syncMoneyFields syncs the Money type fields with GORM columns
func (ta *TaxAccount) syncMoneyFields() {
	ta.CurrentAssessmentAmount = ta.CurrentAssessment.Amount
	ta.CurrentAssessmentCurrency = ta.CurrentAssessment.Currency
	ta.YearlyTaxAmountAmount = ta.YearlyTaxAmount.Amount
	ta.YearlyTaxAmountCurrency = ta.YearlyTaxAmount.Currency
}

// syncMoneyFields syncs the Money type fields with GORM columns
func (pta *PropertyTaxAssessment) syncMoneyFields() {
	pta.AssessedValueAmount = pta.AssessedValue.Amount
	pta.AssessedValueCurrency = pta.AssessedValue.Currency
	pta.TaxAmountAmount = pta.TaxAmount.Amount
	pta.TaxAmountCurrency = pta.TaxAmount.Currency
	pta.ExemptionAmountAmount = pta.ExemptionAmount.Amount
	pta.ExemptionAmountCurrency = pta.ExemptionAmount.Currency
	pta.AdjustmentAmountAmount = pta.AdjustmentAmount.Amount
	pta.AdjustmentAmountCurrency = pta.AdjustmentAmount.Currency
	pta.FinalTaxAmountAmount = pta.FinalTaxAmount.Amount
	pta.FinalTaxAmountCurrency = pta.FinalTaxAmount.Currency
	pta.TotalPaidAmount = pta.TotalPaid.Amount
	pta.TotalPaidCurrency = pta.TotalPaid.Currency
	pta.BalanceDueAmount = pta.BalanceDue.Amount
	pta.BalanceDueCurrency = pta.BalanceDue.Currency
}

// loadMoneyFields loads the Money type fields from GORM columns
func (ta *TaxAccount) LoadMoneyFields() {
	ta.CurrentAssessment = domain.Money{
		Amount:   ta.CurrentAssessmentAmount,
		Currency: ta.CurrentAssessmentCurrency,
	}
	ta.YearlyTaxAmount = domain.Money{
		Amount:   ta.YearlyTaxAmountAmount,
		Currency: ta.YearlyTaxAmountCurrency,
	}
}

// loadMoneyFields loads the Money type fields from GORM columns
func (pta *PropertyTaxAssessment) LoadMoneyFields() {
	pta.AssessedValue = domain.Money{
		Amount:   pta.AssessedValueAmount,
		Currency: pta.AssessedValueCurrency,
	}
	pta.TaxAmount = domain.Money{
		Amount:   pta.TaxAmountAmount,
		Currency: pta.TaxAmountCurrency,
	}
	pta.ExemptionAmount = domain.Money{
		Amount:   pta.ExemptionAmountAmount,
		Currency: pta.ExemptionAmountCurrency,
	}
	pta.AdjustmentAmount = domain.Money{
		Amount:   pta.AdjustmentAmountAmount,
		Currency: pta.AdjustmentAmountCurrency,
	}
	pta.FinalTaxAmount = domain.Money{
		Amount:   pta.FinalTaxAmountAmount,
		Currency: pta.FinalTaxAmountCurrency,
	}
	pta.TotalPaid = domain.Money{
		Amount:   pta.TotalPaidAmount,
		Currency: pta.TotalPaidCurrency,
	}
	pta.BalanceDue = domain.Money{
		Amount:   pta.BalanceDueAmount,
		Currency: pta.BalanceDueCurrency,
	}
}

// HasOverduePayments checks if there are any overdue payments
func (ta *TaxAccount) HasOverduePayments() bool {
	now := time.Now()
	for _, installment := range ta.TaxInstallments {
		if installment.Status == InstallmentStatusOverdue ||
			(installment.Status == InstallmentStatusPending && installment.DueDate.Before(now)) {
			return true
		}
	}

	// Check property assessments for overdue status
	for _, assessment := range ta.PropertyAssessments {
		if assessment.PaymentStatus == TaxPaymentStatusOverdue ||
			assessment.PaymentStatus == TaxPaymentStatusDelinquent {
			return true
		}
	}

	return false
}

// Type definitions for the consolidated tax system

// TaxAccountStatus represents the status of a tax account
type TaxAccountStatus string

const (
	TaxAccountStatusActive    TaxAccountStatus = "active"
	TaxAccountStatusSuspended TaxAccountStatus = "suspended"
	TaxAccountStatusClosed    TaxAccountStatus = "closed"
	TaxAccountStatusDisputed  TaxAccountStatus = "disputed"
)

// PaymentScheduleType represents different payment schedules
type PaymentScheduleType string

const (
	PaymentScheduleQuarterly PaymentScheduleType = "quarterly"
	PaymentScheduleBiannual  PaymentScheduleType = "biannual"
	PaymentScheduleAnnual    PaymentScheduleType = "annual"
	PaymentScheduleMonthly   PaymentScheduleType = "monthly"
)

// LegalSystemType represents different legal systems
type LegalSystemType string

const (
	LegalSystemCommonLaw LegalSystemType = "common_law" // Nigeria, Ghana, Sierra Leone, Liberia
	LegalSystemCivilLaw  LegalSystemType = "civil_law"  // Senegal, Côte d'Ivoire, Burkina Faso, Mali
	LegalSystemMixed     LegalSystemType = "mixed"      // Some countries have hybrid systems
)

// TaxPeriod represents different tax periods
type TaxPeriod string

const (
	TaxPeriodAnnual    TaxPeriod = "annual"
	TaxPeriodQuarterly TaxPeriod = "quarterly"
	TaxPeriodMonthly   TaxPeriod = "monthly"
	TaxPeriodBiannual  TaxPeriod = "biannual"
)

// TaxPaymentStatus represents the status of tax payments
type TaxPaymentStatus string

const (
	TaxPaymentStatusPending    TaxPaymentStatus = "pending"
	TaxPaymentStatusPaid       TaxPaymentStatus = "paid"
	TaxPaymentStatusPartial    TaxPaymentStatus = "partial"
	TaxPaymentStatusOverdue    TaxPaymentStatus = "overdue"
	TaxPaymentStatusDelinquent TaxPaymentStatus = "delinquent"
	TaxPaymentStatusCancelled  TaxPaymentStatus = "cancelled"
)

// AppealStatus represents the status of tax appeals
type AppealStatus string

const (
	AppealStatusPending   AppealStatus = "pending"
	AppealStatusApproved  AppealStatus = "approved"
	AppealStatusRejected  AppealStatus = "rejected"
	AppealStatusWithdrawn AppealStatus = "withdrawn"
)

// TaxExemption represents tax exemptions applied to properties
type TaxExemption struct {
	domain.Entity
	TaxAccountID      domain.ID          `json:"tax_account_id"`
	ExemptionType     TaxExemptionType   `json:"exemption_type"`
	ExemptionReason   string             `json:"exemption_reason"`
	ExemptionAmount   domain.Money       `json:"exemption_amount"`
	ExemptionRate     *float64           `json:"exemption_rate"`
	StartDate         time.Time          `json:"start_date"`
	EndDate           *time.Time         `json:"end_date"`
	Status            TaxExemptionStatus `json:"status"`
	DocumentReference *string            `json:"document_reference"`

	// GORM columns for Money fields
	ExemptionAmountAmount   int64
	ExemptionAmountCurrency string
}

// TaxExemptionType represents types of tax exemptions
type TaxExemptionType string

const (
	TaxExemptionTypeAge        TaxExemptionType = "age_exemption" // Senior citizen exemption
	TaxExemptionTypeDisability TaxExemptionType = "disability"    // Disability exemption
	TaxExemptionTypeVeteran    TaxExemptionType = "veteran"       // Military veteran exemption
	TaxExemptionTypeCharity    TaxExemptionType = "charitable"    // Charitable organization
	TaxExemptionTypeEducation  TaxExemptionType = "educational"   // Educational institution
	TaxExemptionTypeReligious  TaxExemptionType = "religious"     // Religious organization
	TaxExemptionTypeHistoric   TaxExemptionType = "historic"      // Historic property
	TaxExemptionTypeLowIncome  TaxExemptionType = "low_income"    // Low income exemption
	TaxExemptionTypeGovernment TaxExemptionType = "government"    // Government property
)

// TaxExemptionStatus represents the status of tax exemptions
type TaxExemptionStatus string

const (
	TaxExemptionStatusActive    TaxExemptionStatus = "active"
	TaxExemptionStatusExpired   TaxExemptionStatus = "expired"
	TaxExemptionStatusRevoked   TaxExemptionStatus = "revoked"
	TaxExemptionStatusSuspended TaxExemptionStatus = "suspended"
)

// TableName for TaxExemption
func (TaxExemption) TableName() string {
	return "tax.tax_exemptions"
}

// Analytics and reporting DTOs
type ComplianceStats struct {
	TotalAccounts     int64   `json:"total_accounts"`
	CompliantAccounts int64   `json:"compliant_accounts"`
	ComplianceRate    float64 `json:"compliance_rate"`
	AverageScore      float64 `json:"average_score"`
	OverdueAccounts   int64   `json:"overdue_accounts"`
	ActiveProceedings int64   `json:"active_proceedings"`
}

type CountryRevenue struct {
	Country      string       `json:"country"`
	CountryName  string       `json:"country_name"`
	Currency     string       `json:"currency"`
	TotalRevenue domain.Money `json:"total_revenue"`
	AccountCount int64        `json:"account_count"`
}

type PaymentSummary struct {
	TaxYear         int          `json:"tax_year"`
	TotalPayments   int64        `json:"total_payments"`
	TotalAmount     domain.Money `json:"total_amount"`
	PenaltyAmount   domain.Money `json:"penalty_amount"`
	LatePayments    int64        `json:"late_payments"`
	LatePaymentRate float64      `json:"late_payment_rate"`
}

type RevenueSummary struct {
	StartDate      time.Time    `json:"start_date"`
	EndDate        time.Time    `json:"end_date"`
	TotalRevenue   domain.Money `json:"total_revenue"`
	PaymentCount   int64        `json:"payment_count"`
	AveragePayment domain.Money `json:"average_payment"`
	PenaltyRevenue domain.Money `json:"penalty_revenue"`
}

type DeclarationStats struct {
	TaxYear              int     `json:"tax_year"`
	TotalDeclarations    int64   `json:"total_declarations"`
	PendingDeclarations  int64   `json:"pending_declarations"`
	AcceptedDeclarations int64   `json:"accepted_declarations"`
	RejectedDeclarations int64   `json:"rejected_declarations"`
	OverdueDeclarations  int64   `json:"overdue_declarations"`
	CompletionRate       float64 `json:"completion_rate"`
	OnTimeFilingRate     float64 `json:"on_time_filing_rate"`
}

type LegalProceedingStats struct {
	ActiveProceedings   int64        `json:"active_proceedings"`
	ResolvedProceedings int64        `json:"resolved_proceedings"`
	TotalOutstanding    domain.Money `json:"total_outstanding"`
	AverageDuration     float64      `json:"average_duration_days"`
	ResolutionRate      float64      `json:"resolution_rate"`
}
