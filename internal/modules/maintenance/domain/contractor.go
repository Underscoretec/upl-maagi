package domain

import (
	"errors"
	"time"

	"maagi/internal/shared/domain"
)

// Contractor represents a maintenance contractor
type Contractor struct {
	domain.AggregateRoot

	// Basic Information
	CompanyName    string `json:"company_name"`
	ContactName    string `json:"contact_name"`
	Email          string `json:"email"`
	Phone          string `json:"phone"`
	AlternatePhone string `json:"alternate_phone,omitempty"`

	// Address Information (stored as JSONB in database)
	Address *ContractorAddress `json:"address,omitempty"`
	Website string             `json:"website,omitempty"`

	// Business Information
	LicenseNumber string               `json:"license_number,omitempty"`
	LicenseExpiry *time.Time           `json:"license_expiry,omitempty"`
	InsuranceInfo *ContractorInsurance `json:"insurance_info,omitempty"`
	TaxID         string               `json:"tax_id,omitempty"`
	BusinessType  BusinessType         `json:"business_type"`

	// Service Information
	Specialties    []MaintenanceCategory `json:"specialties"`
	ServiceAreas   []string              `json:"service_areas,omitempty"`
	Certifications []Certification       `json:"certifications,omitempty"`

	// Availability (stored as JSONB in database)
	AvailabilitySchedule *ContractorAvailability `json:"availability_schedule,omitempty"`
	EmergencyAvailable   bool                    `json:"emergency_available"`

	// Rating and Performance (simplified to match database)
	Rating        float64          `json:"rating"`
	CompletedJobs int              `json:"completed_jobs"`
	Status        ContractorStatus `json:"status"`
	Verified      bool             `json:"verified"`
	VerifiedAt    *time.Time       `json:"verified_at,omitempty"`

	// Financial Information
	HourlyRate    *float64 `json:"hourly_rate,omitempty"`
	MinimumCharge *float64 `json:"minimum_charge,omitempty"`
	PaymentTerms  string   `json:"payment_terms,omitempty"`

	// Contract Information
	ContractStartDate *time.Time `json:"contract_start_date,omitempty"`
	ContractEndDate   *time.Time `json:"contract_end_date,omitempty"`
	PreferredVendor   bool       `json:"preferred_vendor"`

	// Communication Preferences
	PreferredContactMethod ContactMethod `json:"preferred_contact_method,omitempty"`

	// Documents and Certifications
	Documents []ContractorDocument `json:"documents,omitempty"`

	// Notes and Tags
	Notes string   `json:"notes,omitempty"`
	Tags  []string `json:"tags,omitempty"`

	// Performance Tracking (derived metrics, not stored directly)
	TotalJobsCompleted  int        `json:"total_jobs_completed"`
	AverageResponseTime *float64   `json:"average_response_time,omitempty"` // hours (calculated)
	OnTimeCompletion    *float64   `json:"on_time_completion,omitempty"`    // percentage (calculated)
	LastJobDate         *time.Time `json:"last_job_date,omitempty"`
}

// ContractorAddress represents the contractor's address
type ContractorAddress struct {
	Street    string   `json:"street"`
	City      string   `json:"city"`
	State     string   `json:"state"`
	ZipCode   string   `json:"zip_code"`
	Country   string   `json:"country"`
	Latitude  *float64 `json:"latitude,omitempty"`
	Longitude *float64 `json:"longitude,omitempty"`
}

// ContractorInsurance represents insurance information
type ContractorInsurance struct {
	HasInsurance       bool          `json:"has_insurance"`
	Provider           string        `json:"provider,omitempty"`
	PolicyNumber       string        `json:"policy_number,omitempty"`
	CoverageAmount     *domain.Money `json:"coverage_amount,omitempty"`
	ExpiryDate         *time.Time    `json:"expiry_date,omitempty"`
	LiabilityInsurance bool          `json:"liability_insurance"`
	WorkersComp        bool          `json:"workers_comp"`
}

// ContractorAvailability represents availability information
type ContractorAvailability struct {
	IsActive           bool             `json:"is_active"`
	WorkingHours       WorkingHours     `json:"working_hours"`
	EmergencyAvailable bool             `json:"emergency_available"`
	MaxConcurrentJobs  int              `json:"max_concurrent_jobs"`
	CurrentWorkload    int              `json:"current_workload"`
	BookedUntil        *time.Time       `json:"booked_until,omitempty"`
	Blackout           []BlackoutPeriod `json:"blackout"`
}

// WorkingHours represents working hours for each day
type WorkingHours struct {
	Monday    DaySchedule `json:"monday"`
	Tuesday   DaySchedule `json:"tuesday"`
	Wednesday DaySchedule `json:"wednesday"`
	Thursday  DaySchedule `json:"thursday"`
	Friday    DaySchedule `json:"friday"`
	Saturday  DaySchedule `json:"saturday"`
	Sunday    DaySchedule `json:"sunday"`
}

// DaySchedule represents schedule for a single day
type DaySchedule struct {
	IsWorkingDay bool   `json:"is_working_day"`
	StartTime    string `json:"start_time,omitempty"` // HH:MM format
	EndTime      string `json:"end_time,omitempty"`   // HH:MM format
}

// BlackoutPeriod represents periods when contractor is unavailable
type BlackoutPeriod struct {
	StartDate   time.Time `json:"start_date"`
	EndDate     time.Time `json:"end_date"`
	Reason      string    `json:"reason"`
	Description string    `json:"description,omitempty"`
}

// ContractorRating represents performance ratings
type ContractorRating struct {
	AverageRating        float64    `json:"average_rating"`
	TotalReviews         int        `json:"total_reviews"`
	QualityScore         float64    `json:"quality_score"`
	TimelinessScore      float64    `json:"timeliness_score"`
	CommunicationScore   float64    `json:"communication_score"`
	ProfessionalismScore float64    `json:"professionalism_score"`
	LastRatingDate       *time.Time `json:"last_rating_date,omitempty"`
}

// PaymentTerms represents payment terms and preferences
type PaymentTerms struct {
	PaymentMethod      PreferredPaymentMethod `json:"payment_method"`
	PaymentSchedule    PaymentSchedule        `json:"payment_schedule"`
	InvoiceTerms       int                    `json:"invoice_terms"` // days
	RequiresDeposit    bool                   `json:"requires_deposit"`
	DepositPercentage  *float64               `json:"deposit_percentage,omitempty"`
	AcceptsCreditCards bool                   `json:"accepts_credit_cards"`
	BankAccountInfo    BankAccountInfo        `json:"bank_account_info"`
}

// BankAccountInfo represents bank account details
type BankAccountInfo struct {
	BankName      string `json:"bank_name,omitempty"`
	AccountNumber string `json:"account_number,omitempty"`
	RoutingNumber string `json:"routing_number,omitempty"`
	IBAN          string `json:"iban,omitempty"`
	SwiftCode     string `json:"swift_code,omitempty"`
}

// NotificationPreferences represents how contractor wants to be notified
type NotificationPreferences struct {
	EmailNotifications     bool `json:"email_notifications"`
	SMSNotifications       bool `json:"sms_notifications"`
	CallNotifications      bool `json:"call_notifications"`
	NewJobNotifications    bool `json:"new_job_notifications"`
	JobUpdateNotifications bool `json:"job_update_notifications"`
	PaymentNotifications   bool `json:"payment_notifications"`
	ReminderNotifications  bool `json:"reminder_notifications"`
}

// EmergencyContact represents emergency contact information
type EmergencyContact struct {
	Name         string `json:"name,omitempty"`
	Relationship string `json:"relationship,omitempty"`
	Phone        string `json:"phone,omitempty"`
	Email        string `json:"email,omitempty"`
}

// ContractorDocument represents uploaded documents
type ContractorDocument struct {
	Type       DocumentType `json:"type"`
	Name       string       `json:"name"`
	URL        string       `json:"url"`
	UploadedAt time.Time    `json:"uploaded_at"`
	ExpiryDate *time.Time   `json:"expiry_date,omitempty"`
	IsVerified bool         `json:"is_verified"`
	VerifiedBy *domain.ID   `json:"verified_by,omitempty"`
	VerifiedAt *time.Time   `json:"verified_at,omitempty"`
}

// Certification represents professional certifications
type Certification struct {
	Name                string     `json:"name"`
	IssuingBody         string     `json:"issuing_body"`
	CertificationNumber string     `json:"certification_number,omitempty"`
	IssueDate           time.Time  `json:"issue_date"`
	ExpiryDate          *time.Time `json:"expiry_date,omitempty"`
	IsVerified          bool       `json:"is_verified"`
	DocumentURL         string     `json:"document_url,omitempty"`
}

// Enums

// ContractorStatus represents the status of a contractor
type ContractorStatus string

const (
	ContractorStatusActive      ContractorStatus = "active"
	ContractorStatusInactive    ContractorStatus = "inactive"
	ContractorStatusSuspended   ContractorStatus = "suspended"
	ContractorStatusBlacklisted ContractorStatus = "blacklisted"
	ContractorStatusPending     ContractorStatus = "pending" // awaiting approval
	ContractorStatusRejected    ContractorStatus = "rejected"
)

// BusinessType represents the type of business
type BusinessType string

const (
	BusinessTypeSoleProprietorship BusinessType = "sole_proprietorship"
	BusinessTypePartnership        BusinessType = "partnership"
	BusinessTypeCorporation        BusinessType = "corporation"
	BusinessTypeLLC                BusinessType = "llc"
	BusinessTypeIndividual         BusinessType = "individual"
)

// ContactMethod represents preferred contact method
type ContactMethod string

const (
	ContactMethodEmail ContactMethod = "email"
	ContactMethodPhone ContactMethod = "phone"
	ContactMethodSMS   ContactMethod = "sms"
)

// PreferredPaymentMethod represents payment method preferences
type PreferredPaymentMethod string

const (
	PaymentMethodBankTransfer PreferredPaymentMethod = "bank_transfer"
	PaymentMethodCreditCard   PreferredPaymentMethod = "credit_card"
	PaymentMethodCash         PreferredPaymentMethod = "cash"
	PaymentMethodCheck        PreferredPaymentMethod = "check"
	PaymentMethodMobileMoney  PreferredPaymentMethod = "mobile_money"
)

// PaymentSchedule represents when payment is expected
type PaymentSchedule string

const (
	PaymentScheduleOnCompletion PaymentSchedule = "on_completion"
	PaymentScheduleNet15        PaymentSchedule = "net_15"
	PaymentScheduleNet30        PaymentSchedule = "net_30"
	PaymentScheduleUpfront      PaymentSchedule = "upfront"
	PaymentScheduleProgress     PaymentSchedule = "progress" // milestone-based
)

// DocumentType represents types of contractor documents
type DocumentType string

const (
	DocumentTypeLicense       DocumentType = "license"
	DocumentTypeInsurance     DocumentType = "insurance"
	DocumentTypeCertification DocumentType = "certification"
	DocumentTypeContract      DocumentType = "contract"
	DocumentTypeW9            DocumentType = "w9"
	DocumentTypePortfolio     DocumentType = "portfolio"
	DocumentTypeReference     DocumentType = "reference"
	DocumentTypeOther         DocumentType = "other"
)

// Domain methods

// TableName returns the table name for GORM
func (Contractor) TableName() string {
	return "maintenance.contractors"
}

// NewContractor creates a new contractor
func NewContractor(
	companyName string,
	email string,
	phone string,
	addressStr string,
	specialties []MaintenanceCategory,
	certifications []Certification,
	insurance ContractorInsurance,
	availability ContractorAvailability,
	tenantID domain.ID,
	createdBy domain.ID,
) (*Contractor, error) {
	// Validation
	if companyName == "" {
		return nil, errors.New("company name is required")
	}
	if email == "" {
		return nil, errors.New("email is required")
	}
	if phone == "" {
		return nil, errors.New("phone is required")
	}
	if len(specialties) == 0 {
		return nil, errors.New("at least one specialty is required")
	}

	// Parse address string (simple implementation)
	address := &ContractorAddress{
		Street:  addressStr,
		City:    "Dakar", // Default city
		Country: "Senegal",
	}

	// Create aggregate root
	aggregateRoot := domain.NewAggregateRoot(domain.NewID(), tenantID, createdBy)

	contractor := &Contractor{
		AggregateRoot:        aggregateRoot,
		CompanyName:          companyName,
		ContactName:          companyName, // Default contact name to company name
		Email:                email,
		Phone:                phone,
		Address:              address,
		BusinessType:         BusinessTypeIndividual,
		Specialties:          specialties,
		ServiceAreas:         []string{"Dakar", "Thies"}, // Default service areas
		AvailabilitySchedule: &availability,
		InsuranceInfo:        &insurance,
		Rating:               0.0,
		Status:               ContractorStatusActive,
		PaymentTerms:         "Net 30, Bank Transfer",
		PreferredVendor:      false,
		EmergencyAvailable:   availability.EmergencyAvailable,
	}

	// Add certifications if provided
	if len(certifications) > 0 {
		contractor.Certifications = certifications
	}

	return contractor, nil
}

// IsValid validates the contractor
func (c *Contractor) IsValid() error {
	if c.CompanyName == "" {
		return errors.New("company name is required")
	}
	if c.ContactName == "" {
		return errors.New("contact name is required")
	}
	if c.Email == "" {
		return errors.New("email is required")
	}
	if c.Phone == "" {
		return errors.New("phone number is required")
	}
	if len(c.Specialties) == 0 {
		return errors.New("at least one specialty is required")
	}

	// Validate specialties
	for _, specialty := range c.Specialties {
		if !IsValidMaintenanceCategory(specialty) {
			return errors.New("invalid specialty: " + string(specialty))
		}
	}

	return nil
}

// IsActive checks if the contractor is active
func (c *Contractor) IsActive() bool {
	isAvailable := true
	if c.AvailabilitySchedule != nil {
		isAvailable = c.AvailabilitySchedule.IsActive
	}
	return c.Status == ContractorStatusActive && isAvailable
}

// CanAcceptJobs checks if contractor can accept new jobs
func (c *Contractor) CanAcceptJobs() bool {
	if !c.IsActive() {
		return false
	}

	if c.AvailabilitySchedule == nil {
		return true // No schedule restrictions
	}

	// Check current workload
	if c.AvailabilitySchedule.CurrentWorkload >= c.AvailabilitySchedule.MaxConcurrentJobs {
		return false
	}

	// Check if booked until a future date
	if c.AvailabilitySchedule.BookedUntil != nil && c.AvailabilitySchedule.BookedUntil.After(time.Now()) {
		return false
	}

	return true
}

// HasSpecialty checks if contractor has a specific specialty
func (c *Contractor) HasSpecialty(category MaintenanceCategory) bool {
	for _, specialty := range c.Specialties {
		if specialty == category {
			return true
		}
	}
	return false
}

// IsAvailableForEmergency checks if contractor is available for emergency work
func (c *Contractor) IsAvailableForEmergency() bool {
	return c.IsActive() && c.EmergencyAvailable
}

// UpdateRating updates the contractor's rating with a new review
func (c *Contractor) UpdateRating(qualityRating, timelinessRating, communicationRating, professionalismRating float64) {
	// Calculate overall average from the four ratings
	newRating := (qualityRating + timelinessRating + communicationRating + professionalismRating) / 4

	// Update the contractor's average rating (simple average for now)
	// In a production system, this might use a weighted average based on number of reviews
	c.Rating = newRating
}

// IncrementWorkload increases current workload
func (c *Contractor) IncrementWorkload() {
	if c.AvailabilitySchedule != nil {
		c.AvailabilitySchedule.CurrentWorkload++
	}
}

// DecrementWorkload decreases current workload
func (c *Contractor) DecrementWorkload() {
	if c.AvailabilitySchedule != nil && c.AvailabilitySchedule.CurrentWorkload > 0 {
		c.AvailabilitySchedule.CurrentWorkload--
	}
}

// UpdateLastJobDate updates the last job completion date
func (c *Contractor) UpdateLastJobDate() {
	now := time.Now()
	c.LastJobDate = &now
	c.TotalJobsCompleted++
}

// IsInsuranceExpired checks if insurance is expired
func (c *Contractor) IsInsuranceExpired() bool {
	if c.InsuranceInfo == nil || !c.InsuranceInfo.HasInsurance || c.InsuranceInfo.ExpiryDate == nil {
		return false
	}
	return c.InsuranceInfo.ExpiryDate.Before(time.Now())
}

// IsInsuranceExpiringSoon checks if insurance expires within 30 days
func (c *Contractor) IsInsuranceExpiringSoon() bool {
	if c.InsuranceInfo == nil || !c.InsuranceInfo.HasInsurance || c.InsuranceInfo.ExpiryDate == nil {
		return false
	}
	return c.InsuranceInfo.ExpiryDate.Before(time.Now().AddDate(0, 0, 30))
}

// GetExpiredCertifications returns certifications that have expired
func (c *Contractor) GetExpiredCertifications() []Certification {
	var expired []Certification
	now := time.Now()

	for _, cert := range c.Certifications {
		if cert.ExpiryDate != nil && cert.ExpiryDate.Before(now) {
			expired = append(expired, cert)
		}
	}

	return expired
}

// GetExpiringSoonCertifications returns certifications expiring within 60 days
func (c *Contractor) GetExpiringSoonCertifications() []Certification {
	var expiring []Certification
	futureDate := time.Now().AddDate(0, 0, 60)

	for _, cert := range c.Certifications {
		if cert.ExpiryDate != nil && cert.ExpiryDate.Before(futureDate) && cert.ExpiryDate.After(time.Now()) {
			expiring = append(expiring, cert)
		}
	}

	return expiring
}

// Activate activates the contractor
func (c *Contractor) Activate() error {
	if c.Status == ContractorStatusBlacklisted {
		return errors.New("blacklisted contractors cannot be activated")
	}

	c.Status = ContractorStatusActive
	if c.AvailabilitySchedule != nil {
		c.AvailabilitySchedule.IsActive = true
	}

	return nil
}

// Deactivate deactivates the contractor
func (c *Contractor) Deactivate(reason string) {
	c.Status = ContractorStatusInactive
	if c.AvailabilitySchedule != nil {
		c.AvailabilitySchedule.IsActive = false
	}
	if reason != "" {
		c.Notes += "\nDeactivated: " + reason + " (" + time.Now().Format("2006-01-02 15:04:05") + ")"
	}
}

// Suspend suspends the contractor
func (c *Contractor) Suspend(reason string) {
	c.Status = ContractorStatusSuspended
	if c.AvailabilitySchedule != nil {
		c.AvailabilitySchedule.IsActive = false
	}
	if reason != "" {
		c.Notes += "\nSuspended: " + reason + " (" + time.Now().Format("2006-01-02 15:04:05") + ")"
	}
}

// Blacklist blacklists the contractor
func (c *Contractor) Blacklist(reason string) {
	c.Status = ContractorStatusBlacklisted
	if c.AvailabilitySchedule != nil {
		c.AvailabilitySchedule.IsActive = false
	}
	if reason != "" {
		c.Notes += "\nBlacklisted: " + reason + " (" + time.Now().Format("2006-01-02 15:04:05") + ")"
	}
}

// IsWorkingDay checks if contractor works on a specific day
func (c *Contractor) IsWorkingDay(dayOfWeek time.Weekday) bool {
	if c.AvailabilitySchedule == nil {
		return true // Assume available if no schedule specified
	}

	switch dayOfWeek {
	case time.Monday:
		return c.AvailabilitySchedule.WorkingHours.Monday.IsWorkingDay
	case time.Tuesday:
		return c.AvailabilitySchedule.WorkingHours.Tuesday.IsWorkingDay
	case time.Wednesday:
		return c.AvailabilitySchedule.WorkingHours.Wednesday.IsWorkingDay
	case time.Thursday:
		return c.AvailabilitySchedule.WorkingHours.Thursday.IsWorkingDay
	case time.Friday:
		return c.AvailabilitySchedule.WorkingHours.Friday.IsWorkingDay
	case time.Saturday:
		return c.AvailabilitySchedule.WorkingHours.Saturday.IsWorkingDay
	case time.Sunday:
		return c.AvailabilitySchedule.WorkingHours.Sunday.IsWorkingDay
	default:
		return false
	}
}

// IsAvailableOnDate checks if contractor is available on a specific date
func (c *Contractor) IsAvailableOnDate(date time.Time) bool {
	if !c.CanAcceptJobs() {
		return false
	}

	// Check if it's a working day
	if !c.IsWorkingDay(date.Weekday()) {
		return false
	}

	// Check blackout periods
	if c.AvailabilitySchedule != nil {
		for _, blackout := range c.AvailabilitySchedule.Blackout {
			if date.After(blackout.StartDate) && date.Before(blackout.EndDate) {
				return false
			}
		}
	}

	return true
}

// Helper functions

// IsValidContractorStatus checks if the status is valid
func IsValidContractorStatus(status ContractorStatus) bool {
	validStatuses := []ContractorStatus{
		ContractorStatusActive,
		ContractorStatusInactive,
		ContractorStatusSuspended,
		ContractorStatusBlacklisted,
		ContractorStatusPending,
		ContractorStatusRejected,
	}

	for _, validStatus := range validStatuses {
		if status == validStatus {
			return true
		}
	}
	return false
}

// IsValidBusinessType checks if the business type is valid
func IsValidBusinessType(businessType BusinessType) bool {
	validTypes := []BusinessType{
		BusinessTypeSoleProprietorship,
		BusinessTypePartnership,
		BusinessTypeCorporation,
		BusinessTypeLLC,
		BusinessTypeIndividual,
	}

	for _, validType := range validTypes {
		if businessType == validType {
			return true
		}
	}
	return false
}
