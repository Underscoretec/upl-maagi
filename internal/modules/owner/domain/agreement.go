package domain

import (
	"encoding/json"
	"errors"
	"time"

	"maagi/internal/shared/domain"
)

// AgreementType represents the type of management agreement
type AgreementType string

const (
	AgreementTypeStandard     AgreementType = "standard"
	AgreementTypeExclusive    AgreementType = "exclusive"
	AgreementTypeNonExclusive AgreementType = "non_exclusive"
	AgreementTypeCustom       AgreementType = "custom"
)

// AgreementStatus represents the current status of the agreement
type AgreementStatus string

const (
	AgreementStatusDraft            AgreementStatus = "draft"
	AgreementStatusPendingSignature AgreementStatus = "pending_signature"
	AgreementStatusActive           AgreementStatus = "active"
	AgreementStatusExpired          AgreementStatus = "expired"
	AgreementStatusTerminated       AgreementStatus = "terminated"
	AgreementStatusCancelled        AgreementStatus = "cancelled"
)

// ManagementFeeType represents how management fees are calculated
type ManagementFeeType string

const (
	ManagementFeeTypePercentage ManagementFeeType = "percentage"
	ManagementFeeTypeFixed      ManagementFeeType = "fixed"
	ManagementFeeTypeHybrid     ManagementFeeType = "hybrid"
)

// PaymentFrequency represents how often payments are made
type PaymentFrequency string

const (
	PaymentFrequencyMonthly        PaymentFrequency = "monthly"
	PaymentFrequencyQuarterly      PaymentFrequency = "quarterly"
	PaymentFrequencyAnnually       PaymentFrequency = "annually"
	PaymentFrequencyPerTransaction PaymentFrequency = "per_transaction"
)

// PropertyScope represents the scope of properties covered by the agreement
type PropertyScope string

const (
	PropertyScopeAllCurrent PropertyScope = "all_current"
	PropertyScopeAllFuture  PropertyScope = "all_future"
	PropertyScopeSpecific   PropertyScope = "specific"
	PropertyScopePortfolio  PropertyScope = "portfolio"
)

// ManagementAgreement represents a management agreement between owner and agency
type ManagementAgreement struct {
	// Core domain fields
	ID        domain.ID `json:"id"`
	TenantID  domain.ID `json:"tenant_id"`
	CreatedBy domain.ID `json:"created_by"`
	UpdatedBy domain.ID `json:"updated_by"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Version   int       `json:"version"`

	// Agreement parties
	OwnerID  domain.ID `json:"owner_id"`
	AgencyID domain.ID `json:"agency_id"`

	// Agreement identification
	AgreementNumber string        `json:"agreement_number"`
	AgreementType   AgreementType `json:"agreement_type"`

	// Property scope
	PropertyIDs   []domain.ID   `json:"property_ids"`
	PropertyScope PropertyScope `json:"property_scope"`

	// Agreement terms
	StartDate         time.Time  `json:"start_date"`
	EndDate           *time.Time `json:"end_date,omitempty"`
	DurationMonths    *int       `json:"duration_months,omitempty"`
	AutoRenewal       bool       `json:"auto_renewal"`
	RenewalNoticeDays int        `json:"renewal_notice_days"`

	// Financial terms
	ManagementFeeType        ManagementFeeType `json:"management_fee_type"`
	ManagementFeePercentage  *float64          `json:"management_fee_percentage,omitempty"`
	ManagementFeeFixedAmount *float64          `json:"management_fee_fixed_amount,omitempty"`
	ManagementFeeCurrency    string            `json:"management_fee_currency"`

	// Commission structure
	LettingCommissionPercentage *float64 `json:"letting_commission_percentage,omitempty"`
	RenewalCommissionPercentage *float64 `json:"renewal_commission_percentage,omitempty"`
	SaleCommissionPercentage    *float64 `json:"sale_commission_percentage,omitempty"`

	// Service inclusions - stored as JSONB
	ServicesIncluded  domain.JSONMap `json:"services_included"`
	ServiceExclusions domain.JSONMap `json:"service_exclusions"`

	// Payment terms
	PaymentFrequency PaymentFrequency `json:"payment_frequency"`
	PaymentDueDays   int              `json:"payment_due_days"`
	LatePaymentFee   *float64         `json:"late_payment_fee,omitempty"`

	// Termination terms
	TerminationNoticeDays int      `json:"termination_notice_days"`
	EarlyTerminationFee   *float64 `json:"early_termination_fee,omitempty"`
	TerminationConditions string   `json:"termination_conditions,omitempty"`

	// Legal and compliance
	GoverningLaw         string         `json:"governing_law"`
	DisputeResolution    string         `json:"dispute_resolution"`
	RegulatoryCompliance domain.JSONMap `json:"regulatory_compliance"`

	// Agreement status
	Status           AgreementStatus `json:"status"`
	SignedByOwnerAt  *time.Time      `json:"signed_by_owner_at,omitempty"`
	SignedByAgencyAt *time.Time      `json:"signed_by_agency_at,omitempty"`
	EffectiveDate    *time.Time      `json:"effective_date,omitempty"`

	// Documents and signatures
	TemplateID         *domain.ID     `json:"template_id,omitempty"`
	DocumentURL        string         `json:"document_url,omitempty"`
	OwnerSignatureURL  string         `json:"owner_signature_url,omitempty"`
	AgencySignatureURL string         `json:"agency_signature_url,omitempty"`
	WitnessSignatures  domain.JSONMap `json:"witness_signatures"`

	// Tracking and audit
	ParentAgreementID     *domain.ID `json:"parent_agreement_id,omitempty"`
	SupersedesAgreementID *domain.ID `json:"supersedes_agreement_id,omitempty"`

	// Notes and metadata
	Notes        string         `json:"notes,omitempty"`
	SpecialTerms string         `json:"special_terms,omitempty"`
	Metadata     domain.JSONMap `json:"metadata"`

	// Soft delete
	DeletedAt *time.Time `json:"deleted_at,omitempty"`

	// Related entities (loaded separately)
	Owner      *Owner               `json:"owner,omitempty"`
	Amendments []AgreementAmendment `json:"amendments,omitempty"`
	Template   *AgreementTemplate   `json:"template,omitempty"`
	Metrics    []AgreementMetrics   `json:"metrics,omitempty"`

	// Domain events (in-memory only)
	events []domain.DomainEvent
}

// TableName returns the database table name
func (ManagementAgreement) TableName() string {
	return "owner.management_agreements"
}

// NewManagementAgreement creates a new management agreement
func NewManagementAgreement(
	tenantID, ownerID, agencyID, createdBy domain.ID,
	agreementNumber string,
	agreementType AgreementType,
	startDate time.Time,
) *ManagementAgreement {
	now := time.Now()
	agreement := &ManagementAgreement{
		ID:                    domain.NewID(),
		TenantID:              tenantID,
		OwnerID:               ownerID,
		AgencyID:              agencyID,
		CreatedBy:             createdBy,
		UpdatedBy:             createdBy,
		CreatedAt:             now,
		UpdatedAt:             now,
		Version:               0,
		AgreementNumber:       agreementNumber,
		AgreementType:         agreementType,
		StartDate:             startDate,
		PropertyScope:         PropertyScopeSpecific,
		ManagementFeeType:     ManagementFeeTypePercentage,
		ManagementFeeCurrency: "XOF",
		PaymentFrequency:      PaymentFrequencyMonthly,
		PaymentDueDays:        30,
		RenewalNoticeDays:     30,
		TerminationNoticeDays: 90,
		GoverningLaw:          "Senegal",
		DisputeResolution:     "arbitration",
		Status:                AgreementStatusDraft,
		ServicesIncluded:      make(domain.JSONMap),
		ServiceExclusions:     make(domain.JSONMap),
		RegulatoryCompliance:  make(domain.JSONMap),
		WitnessSignatures:     make(domain.JSONMap),
		Metadata:              make(domain.JSONMap),
		PropertyIDs:           make([]domain.ID, 0),
		events:                make([]domain.DomainEvent, 0),
	}

	// Add domain event
	agreement.AddEvent(NewAgreementCreatedEvent(agreement.ID, agreement.TenantID, createdBy, agreement))

	return agreement
}

// AddEvent adds a domain event
func (a *ManagementAgreement) AddEvent(event domain.DomainEvent) {
	a.events = append(a.events, event)
}

// GetEvents returns the domain events
func (a *ManagementAgreement) GetEvents() []domain.DomainEvent {
	return a.events
}

// ClearEvents clears all domain events
func (a *ManagementAgreement) ClearEvents() {
	a.events = make([]domain.DomainEvent, 0)
}

// IncrementVersion increments the version number for optimistic locking
func (a *ManagementAgreement) IncrementVersion() {
	a.Version++
}

// Validate validates the agreement entity
func (a *ManagementAgreement) Validate() error {
	if a.AgreementNumber == "" {
		return errors.New("agreement number is required")
	}

	if a.OwnerID.IsEmpty() {
		return errors.New("owner ID is required")
	}

	if a.AgencyID.IsEmpty() {
		return errors.New("agency ID is required")
	}

	if a.StartDate.IsZero() {
		return errors.New("start date is required")
	}

	// Validate fee structure
	switch a.ManagementFeeType {
	case ManagementFeeTypePercentage:
		if a.ManagementFeePercentage == nil {
			return errors.New("management fee percentage is required for percentage fee type")
		}
		if *a.ManagementFeePercentage < 0 || *a.ManagementFeePercentage > 100 {
			return errors.New("management fee percentage must be between 0 and 100")
		}
	case ManagementFeeTypeFixed:
		if a.ManagementFeeFixedAmount == nil {
			return errors.New("management fee fixed amount is required for fixed fee type")
		}
		if *a.ManagementFeeFixedAmount < 0 {
			return errors.New("management fee fixed amount must be non-negative")
		}
	case ManagementFeeTypeHybrid:
		if a.ManagementFeePercentage == nil || a.ManagementFeeFixedAmount == nil {
			return errors.New("both percentage and fixed amount are required for hybrid fee type")
		}
	}

	// Validate dates
	if a.EndDate != nil && a.EndDate.Before(a.StartDate) {
		return errors.New("end date must be after start date")
	}

	return nil
}

// IsActive returns true if the agreement is currently active
func (a *ManagementAgreement) IsActive() bool {
	return a.Status == AgreementStatusActive
}

// IsExpired returns true if the agreement has expired
func (a *ManagementAgreement) IsExpired() bool {
	if a.EndDate == nil {
		return false
	}
	return a.Status == AgreementStatusExpired || time.Now().After(*a.EndDate)
}

// CanTerminate returns true if the agreement can be terminated
func (a *ManagementAgreement) CanTerminate() bool {
	return a.Status == AgreementStatusActive || a.Status == AgreementStatusPendingSignature
}

// IsFullySigned returns true if both parties have signed
func (a *ManagementAgreement) IsFullySigned() bool {
	return a.SignedByOwnerAt != nil && a.SignedByAgencyAt != nil
}

// SignByOwner records the owner's signature
func (a *ManagementAgreement) SignByOwner(userID domain.ID, signatureURL string) error {
	if a.SignedByOwnerAt != nil {
		return errors.New("agreement already signed by owner")
	}

	now := time.Now()
	a.SignedByOwnerAt = &now
	a.OwnerSignatureURL = signatureURL
	a.UpdatedBy = userID
	a.UpdatedAt = now
	a.IncrementVersion()

	// Check if both parties have signed
	if a.IsFullySigned() && a.Status == AgreementStatusPendingSignature {
		a.Activate(userID)
	}

	a.AddEvent(NewAgreementSignedByOwnerEvent(a.ID, a.TenantID, userID, a.OwnerID))

	return nil
}

// SignByAgency records the agency's signature
func (a *ManagementAgreement) SignByAgency(userID domain.ID, signatureURL string) error {
	if a.SignedByAgencyAt != nil {
		return errors.New("agreement already signed by agency")
	}

	now := time.Now()
	a.SignedByAgencyAt = &now
	a.AgencySignatureURL = signatureURL
	a.UpdatedBy = userID
	a.UpdatedAt = now
	a.IncrementVersion()

	// Check if both parties have signed
	if a.IsFullySigned() && a.Status == AgreementStatusPendingSignature {
		a.Activate(userID)
	}

	a.AddEvent(NewAgreementSignedByAgencyEvent(a.ID, a.TenantID, userID, a.AgencyID))

	return nil
}

// SubmitForSignature changes status to pending signature
func (a *ManagementAgreement) SubmitForSignature(userID domain.ID) error {
	if a.Status != AgreementStatusDraft {
		return errors.New("only draft agreements can be submitted for signature")
	}

	if err := a.Validate(); err != nil {
		return errors.New("agreement validation failed: " + err.Error())
	}

	a.Status = AgreementStatusPendingSignature
	a.UpdatedBy = userID
	a.UpdatedAt = time.Now()
	a.IncrementVersion()

	a.AddEvent(NewAgreementSubmittedForSignatureEvent(a.ID, a.TenantID, userID))

	return nil
}

// Activate activates the agreement
func (a *ManagementAgreement) Activate(userID domain.ID) error {
	if !a.IsFullySigned() {
		return errors.New("agreement must be signed by both parties before activation")
	}

	now := time.Now()
	a.Status = AgreementStatusActive
	a.EffectiveDate = &now
	a.UpdatedBy = userID
	a.UpdatedAt = now
	a.IncrementVersion()

	a.AddEvent(NewAgreementActivatedEvent(a.ID, a.TenantID, userID))

	return nil
}

// Terminate terminates the agreement
func (a *ManagementAgreement) Terminate(userID domain.ID, reason string) error {
	if !a.CanTerminate() {
		return errors.New("agreement cannot be terminated in current status")
	}

	a.Status = AgreementStatusTerminated
	a.UpdatedBy = userID
	a.UpdatedAt = time.Now()
	a.IncrementVersion()

	// Add termination reason to metadata
	if a.Metadata == nil {
		a.Metadata = make(domain.JSONMap)
	}
	a.Metadata["termination_reason"] = reason
	a.Metadata["termination_date"] = time.Now()

	a.AddEvent(NewAgreementTerminatedEvent(a.ID, a.TenantID, userID, reason))

	return nil
}

// Expire marks the agreement as expired
func (a *ManagementAgreement) Expire(userID domain.ID) error {
	if a.Status != AgreementStatusActive {
		return errors.New("only active agreements can be marked as expired")
	}

	a.Status = AgreementStatusExpired
	a.UpdatedBy = userID
	a.UpdatedAt = time.Now()
	a.IncrementVersion()

	a.AddEvent(NewAgreementExpiredEvent(a.ID, a.TenantID, userID))

	return nil
}

// SetFinancialTerms updates the financial terms of the agreement
func (a *ManagementAgreement) SetFinancialTerms(
	feeType ManagementFeeType,
	percentage *float64,
	fixedAmount *float64,
	currency string,
	userID domain.ID,
) error {
	if a.Status == AgreementStatusActive {
		return errors.New("cannot modify financial terms of active agreement - create an amendment instead")
	}

	a.ManagementFeeType = feeType
	a.ManagementFeePercentage = percentage
	a.ManagementFeeFixedAmount = fixedAmount
	a.ManagementFeeCurrency = currency
	a.UpdatedBy = userID
	a.UpdatedAt = time.Now()
	a.IncrementVersion()

	return nil
}

// SetCommissionRates updates commission rates
func (a *ManagementAgreement) SetCommissionRates(
	letting, renewal, sale *float64,
	userID domain.ID,
) error {
	if a.Status == AgreementStatusActive {
		return errors.New("cannot modify commission rates of active agreement - create an amendment instead")
	}

	a.LettingCommissionPercentage = letting
	a.RenewalCommissionPercentage = renewal
	a.SaleCommissionPercentage = sale
	a.UpdatedBy = userID
	a.UpdatedAt = time.Now()
	a.IncrementVersion()

	return nil
}

// AddPropertyToScope adds a property to the agreement scope
func (a *ManagementAgreement) AddPropertyToScope(propertyID domain.ID, userID domain.ID) error {
	// Check if property is already in scope
	for _, id := range a.PropertyIDs {
		if id == propertyID {
			return errors.New("property is already included in agreement scope")
		}
	}

	a.PropertyIDs = append(a.PropertyIDs, propertyID)
	a.UpdatedBy = userID
	a.UpdatedAt = time.Now()
	a.IncrementVersion()

	a.AddEvent(NewPropertyAddedToAgreementEvent(a.ID, a.TenantID, userID, propertyID))

	return nil
}

// RemovePropertyFromScope removes a property from the agreement scope
func (a *ManagementAgreement) RemovePropertyFromScope(propertyID domain.ID, userID domain.ID) error {
	for i, id := range a.PropertyIDs {
		if id == propertyID {
			// Remove property from slice
			a.PropertyIDs = append(a.PropertyIDs[:i], a.PropertyIDs[i+1:]...)
			a.UpdatedBy = userID
			a.UpdatedAt = time.Now()
			a.IncrementVersion()

			a.AddEvent(NewPropertyRemovedFromAgreementEvent(a.ID, a.TenantID, userID, propertyID))
			return nil
		}
	}

	return errors.New("property not found in agreement scope")
}

// CalculateManagementFee calculates the management fee based on the rental amount
func (a *ManagementAgreement) CalculateManagementFee(rentalAmount float64) float64 {
	switch a.ManagementFeeType {
	case ManagementFeeTypePercentage:
		if a.ManagementFeePercentage != nil {
			return rentalAmount * (*a.ManagementFeePercentage / 100)
		}
	case ManagementFeeTypeFixed:
		if a.ManagementFeeFixedAmount != nil {
			return *a.ManagementFeeFixedAmount
		}
	case ManagementFeeTypeHybrid:
		fee := 0.0
		if a.ManagementFeePercentage != nil {
			fee += rentalAmount * (*a.ManagementFeePercentage / 100)
		}
		if a.ManagementFeeFixedAmount != nil {
			fee += *a.ManagementFeeFixedAmount
		}
		return fee
	}
	return 0.0
}

// GetDaysUntilExpiry returns the number of days until the agreement expires
func (a *ManagementAgreement) GetDaysUntilExpiry() *int {
	if a.EndDate == nil {
		return nil
	}

	days := int(time.Until(*a.EndDate).Hours() / 24)
	return &days
}

// RequiresRenewal returns true if the agreement needs renewal soon
func (a *ManagementAgreement) RequiresRenewal() bool {
	if a.EndDate == nil || a.Status != AgreementStatusActive {
		return false
	}

	daysUntil := a.GetDaysUntilExpiry()
	if daysUntil == nil {
		return false
	}

	return *daysUntil <= a.RenewalNoticeDays
}

// AgreementAmendment represents an amendment to a management agreement
type AgreementAmendment struct {
	ID          domain.ID `json:"id"`
	AgreementID domain.ID `json:"agreement_id"`

	// Amendment details
	AmendmentNumber int    `json:"amendment_number"`
	AmendmentType   string `json:"amendment_type"`

	// Change description
	Title       string          `json:"title"`
	Description string          `json:"description"`
	ChangesJSON json.RawMessage `json:"changes_json"`

	// Effective dates
	EffectiveDate   time.Time  `json:"effective_date"`
	NoticeGivenDate *time.Time `json:"notice_given_date,omitempty"`

	// Approval and signatures
	Status             string `json:"status"`
	ApprovedByOwner    bool   `json:"approved_by_owner"`
	ApprovedByAgency   bool   `json:"approved_by_agency"`
	OwnerSignatureURL  string `json:"owner_signature_url,omitempty"`
	AgencySignatureURL string `json:"agency_signature_url,omitempty"`

	// Reference to amendment document
	DocumentURL string `json:"document_url,omitempty"`

	// Audit
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	CreatedBy domain.ID `json:"created_by"`
}

// TableName returns the database table name
func (AgreementAmendment) TableName() string {
	return "owner.agreement_amendments"
}

// AgreementTemplate represents a template for creating agreements
type AgreementTemplate struct {
	ID       domain.ID `json:"id"`
	TenantID domain.ID `json:"tenant_id"`

	// Template identification
	Name         string        `json:"name"`
	Description  string        `json:"description,omitempty"`
	TemplateType AgreementType `json:"template_type"`
	Version      string        `json:"version"`

	// Template content
	TemplateContent string         `json:"template_content"`
	Variables       domain.JSONMap `json:"variables"`
	DefaultTerms    domain.JSONMap `json:"default_terms"`

	// Template settings
	IsActive       bool           `json:"is_active"`
	IsDefault      bool           `json:"is_default"`
	RequiredFields domain.JSONMap `json:"required_fields"`

	// Legal compliance
	LastLegalReview *time.Time `json:"last_legal_review,omitempty"`
	ReviewedBy      string     `json:"reviewed_by,omitempty"`
	ComplianceNotes string     `json:"compliance_notes,omitempty"`

	// Audit
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	CreatedBy domain.ID  `json:"created_by"`
	DeletedAt *time.Time `json:"deleted_at,omitempty"`
}

// TableName returns the database table name
func (AgreementTemplate) TableName() string {
	return "owner.agreement_templates"
}

// AgreementNotification represents a notification related to an agreement
type AgreementNotification struct {
	ID          domain.ID `json:"id"`
	AgreementID domain.ID `json:"agreement_id"`

	// Notification details
	NotificationType string `json:"notification_type"`
	Title            string `json:"title"`
	Message          string `json:"message"`

	// Recipients
	RecipientType  string `json:"recipient_type"`
	OwnerNotified  bool   `json:"owner_notified"`
	AgencyNotified bool   `json:"agency_notified"`

	// Timing
	ScheduledFor    time.Time  `json:"scheduled_for"`
	SentAt          *time.Time `json:"sent_at,omitempty"`
	DaysBeforeEvent int        `json:"days_before_event"`

	// Status
	Status           string `json:"status"`
	DeliveryAttempts int    `json:"delivery_attempts"`

	// Related event
	RelatedDate *time.Time `json:"related_date,omitempty"`

	// Audit
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName returns the database table name
func (AgreementNotification) TableName() string {
	return "owner.agreement_notifications"
}

// AgreementMetrics represents performance metrics for an agreement
type AgreementMetrics struct {
	ID          domain.ID `json:"id"`
	AgreementID domain.ID `json:"agreement_id"`

	// Metric period
	PeriodStart time.Time `json:"period_start"`
	PeriodEnd   time.Time `json:"period_end"`
	MetricType  string    `json:"metric_type"`

	// Financial metrics
	TotalRevenue         float64 `json:"total_revenue"`
	ManagementFeesEarned float64 `json:"management_fees_earned"`
	CommissionEarned     float64 `json:"commission_earned"`
	ExpensesIncurred     float64 `json:"expenses_incurred"`
	NetIncome            float64 `json:"net_income"`

	// Operational metrics
	PropertiesManaged   int     `json:"properties_managed"`
	TenantsManaged      int     `json:"tenants_managed"`
	MaintenanceRequests int     `json:"maintenance_requests"`
	VacancyDays         int     `json:"vacancy_days"`
	OccupancyRate       float64 `json:"occupancy_rate"`

	// Performance indicators
	OwnerSatisfactionScore   *int     `json:"owner_satisfaction_score,omitempty"`
	ResponseTimeHours        *float64 `json:"response_time_hours,omitempty"`
	IssueResolutionTimeHours *float64 `json:"issue_resolution_time_hours,omitempty"`

	// Additional metrics
	MetricsData domain.JSONMap `json:"metrics_data"`

	// Audit
	CalculatedAt time.Time  `json:"calculated_at"`
	CalculatedBy *domain.ID `json:"calculated_by,omitempty"`
}

// TableName returns the database table name
func (AgreementMetrics) TableName() string {
	return "owner.agreement_metrics"
}
