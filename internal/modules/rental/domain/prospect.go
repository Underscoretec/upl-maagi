package domain

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"net/mail"
	"regexp"
	"strings"
	"time"

	"maagi/internal/shared/domain"
)

// PropertyIDList is a custom type for storing []domain.ID in JSONB
type PropertyIDList []domain.ID

// Value implements driver.Valuer interface for database serialization
func (p PropertyIDList) Value() (driver.Value, error) {
	if len(p) == 0 {
		return "[]", nil
	}
	// Convert []domain.ID to []string to avoid double JSON encoding
	// since domain.ID.MarshalJSON() already quotes the UUID string
	uuidStrings := make([]string, len(p))
	for i, id := range p {
		uuidStrings[i] = id.String()
	}

	data, err := json.Marshal(uuidStrings)
	if err != nil {
		return nil, err
	}
	// Return as string for PostgreSQL JSONB type
	return string(data), nil
}

// Scan implements sql.Scanner interface for database deserialization
func (p *PropertyIDList) Scan(value interface{}) error {
	if value == nil {
		*p = PropertyIDList{}
		return nil
	}

	bytes, ok := value.([]byte)
	if !ok {
		return fmt.Errorf("failed to unmarshal PropertyIDList value: %v", value)
	}

	return json.Unmarshal(bytes, p)
}

// ProspectStatusHistory is a custom type for storing []StatusTransition in JSONB
type ProspectStatusHistory []StatusTransition

// Value implements driver.Valuer interface for database serialization
func (s ProspectStatusHistory) Value() (driver.Value, error) {
	if len(s) == 0 {
		return "[]", nil
	}

	data, err := json.Marshal(s)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal ProspectStatusHistory: %w", err)
	}
	// Return as string for PostgreSQL JSONB type
	return string(data), nil
}

// Scan implements sql.Scanner interface for database deserialization
func (s *ProspectStatusHistory) Scan(value interface{}) error {
	if value == nil {
		*s = ProspectStatusHistory{}
		return nil
	}

	bytes, ok := value.([]byte)
	if !ok {
		return fmt.Errorf("failed to unmarshal ProspectStatusHistory value: %v", value)
	}

	return json.Unmarshal(bytes, s)
}

// ProspectStatus represents the lifecycle stage of a prospect
type ProspectStatus string

const (
	ProspectStatusProspect        ProspectStatus = "prospect"         // Initial interest expression
	ProspectStatusApplicant       ProspectStatus = "applicant"        // Formal application submitted
	ProspectStatusInVetting       ProspectStatus = "in_vetting"       // Currently undergoing vetting process
	ProspectStatusApproved        ProspectStatus = "approved"         // Passed all vetting checks
	ProspectStatusRenter          ProspectStatus = "renter"           // Active lease holder
	ProspectStatusFormerRenter    ProspectStatus = "former_renter"    // Lease ended
	ProspectStatusRejected        ProspectStatus = "rejected"         // Failed vetting process
	ProspectStatusVisiting        ProspectStatus = "visiting"         // Scheduled or ongoing property visit
	ProspectStatusLeaseCreated    ProspectStatus = "lease_created"    // Lease document has been created
	ProspectStatusPaymentReceived ProspectStatus = "payment_received" // Initial payment has been received
	ProspectStatusPreDelivery     ProspectStatus = "pre_delivery"     // Pre-delivery checks in progress
	ProspectStatusDelivering      ProspectStatus = "delivering"       // Keys handover in progress
	ProspectStatusKeysHandedOver  ProspectStatus = "keys_handed_over" // Keys have been handed over to renter
	ProspectStatusClosed          ProspectStatus = "closed"           // Prospect file closed without conversion
)

// ValidProspectStatuses returns all valid prospect statuses
func ValidProspectStatuses() []ProspectStatus {
	return []ProspectStatus{
		ProspectStatusProspect,
		ProspectStatusApplicant,
		ProspectStatusInVetting,
		ProspectStatusApproved,
		ProspectStatusRenter,
		ProspectStatusFormerRenter,
		ProspectStatusRejected,
		ProspectStatusVisiting,
		ProspectStatusLeaseCreated,
		ProspectStatusPaymentReceived,
		ProspectStatusPreDelivery,
		ProspectStatusDelivering,
		ProspectStatusKeysHandedOver,
		ProspectStatusClosed,
	}
}

// IsValid checks if the prospect status is valid
func (ps ProspectStatus) IsValid() bool {
	for _, status := range ValidProspectStatuses() {
		if ps == status {
			return true
		}
	}
	return false
}

// CanTransitionTo checks if transition from current status to target status is allowed
func (ps ProspectStatus) CanTransitionTo(target ProspectStatus) bool {
	// Define allowed state transitions
	transitions := map[ProspectStatus][]ProspectStatus{
		ProspectStatusProspect: {
			ProspectStatusVisiting,
			ProspectStatusApplicant,
			ProspectStatusRejected,
			ProspectStatusClosed,
		},
		ProspectStatusVisiting: {
			ProspectStatusApplicant,
			ProspectStatusRejected,
			ProspectStatusClosed,
		},
		ProspectStatusApplicant: {
			ProspectStatusInVetting,
			ProspectStatusApproved,
			ProspectStatusRejected,
			ProspectStatusClosed,
		},
		ProspectStatusInVetting: {
			ProspectStatusApproved,
			ProspectStatusRejected,
			ProspectStatusClosed,
		},
		ProspectStatusApproved: {
			ProspectStatusLeaseCreated,
			ProspectStatusRenter,
			ProspectStatusRejected,
			ProspectStatusClosed,
		},
		ProspectStatusLeaseCreated: {
			ProspectStatusPaymentReceived,
			ProspectStatusRejected,
			ProspectStatusClosed,
		},
		ProspectStatusPaymentReceived: {
			ProspectStatusPreDelivery,
			ProspectStatusRenter,
			ProspectStatusClosed,
		},
		ProspectStatusPreDelivery: {
			ProspectStatusDelivering,
			ProspectStatusClosed,
		},
		ProspectStatusDelivering: {
			ProspectStatusKeysHandedOver,
			ProspectStatusClosed,
		},
		ProspectStatusKeysHandedOver: {
			ProspectStatusRenter,
			ProspectStatusClosed,
		},
		ProspectStatusRenter: {
			ProspectStatusFormerRenter,
		},
		ProspectStatusFormerRenter: {
			ProspectStatusProspect, // Can restart as prospect for new property
		},
		ProspectStatusRejected: {
			ProspectStatusProspect, // Can restart after addressing issues
		},
		ProspectStatusClosed: {
			ProspectStatusProspect, // Can reopen as a new prospect
		},
	}

	allowedTargets, exists := transitions[ps]
	if !exists {
		return false
	}

	for _, allowed := range allowedTargets {
		if target == allowed {
			return true
		}
	}
	return false
}

// StatusTransition represents a status change in the prospect lifecycle
type StatusTransition struct {
	FromStatus   *ProspectStatus `json:"from_status"`
	ToStatus     ProspectStatus  `json:"to_status"`
	TransitionAt time.Time       `json:"transition_at"`
	TransitionBy domain.ID       `json:"transition_by"`
	Reason       string          `json:"reason,omitempty"`
	Metadata     domain.JSONMap  `json:"metadata,omitempty"`
}

// MoneyRange represents a budget range for prospects
type MoneyRange struct {
	Min      *domain.Money `json:"min,omitempty"`
	Max      *domain.Money `json:"max,omitempty"`
	Currency string        `json:"currency"`
}

// PersonalInformation represents detailed personal information collected during application
type PersonalInformation struct {
	DateOfBirth      *time.Time `json:"date_of_birth,omitempty"`
	Nationality      string     `json:"nationality,omitempty"`
	IDType           string     `json:"id_type,omitempty"` // passport, national_id, driver_license
	IDNumber         string     `json:"id_number,omitempty"`
	IDExpiryDate     *time.Time `json:"id_expiry_date,omitempty"`
	MaritalStatus    string     `json:"marital_status,omitempty"` // single, married, divorced, widowed
	NumberOfChildren int        `json:"number_of_children"`
	PreviousAddress  Address    `json:"previous_address"`
	EmergencyContact Contact    `json:"emergency_contact"`
}

// EmploymentInformation represents employment details
type EmploymentInformation struct {
	EmploymentStatus string        `json:"employment_status"` // employed, self_employed, unemployed, student, retired
	EmployerName     string        `json:"employer_name,omitempty"`
	JobTitle         string        `json:"job_title,omitempty"`
	EmploymentType   string        `json:"employment_type,omitempty"` // full_time, part_time, contract
	StartDate        *time.Time    `json:"start_date,omitempty"`
	EmployerContact  Contact       `json:"employer_contact"`
	MonthlyIncome    *domain.Money `json:"monthly_income,omitempty"`
	IncomeVerified   bool          `json:"income_verified"`
	YearsEmployed    int           `json:"years_employed"`
}

// Address represents a physical address
type Address struct {
	Street     string `json:"street"`
	City       string `json:"city"`
	State      string `json:"state,omitempty"`
	Country    string `json:"country"`
	PostalCode string `json:"postal_code,omitempty"`
}

// Contact represents contact information
type Contact struct {
	Name         string `json:"name"`
	PhoneNumber  string `json:"phone_number"`
	Email        string `json:"email,omitempty"`
	Relationship string `json:"relationship,omitempty"`
}

// Document represents an uploaded document
type Document struct {
	ID         domain.ID  `json:"id"`
	Type       string     `json:"type"` // identity, income_proof, employment_letter, etc.
	URL        string     `json:"url"`
	FileName   string     `json:"file_name"`
	FileSize   int64      `json:"file_size"`
	MimeType   string     `json:"mime_type"`
	UploadedAt time.Time  `json:"uploaded_at"`
	UploadedBy domain.ID  `json:"uploaded_by"`
	Verified   bool       `json:"verified"`
	VerifiedAt *time.Time `json:"verified_at,omitempty"`
	VerifiedBy *domain.ID `json:"verified_by,omitempty"`
}

// Prospect represents a potential renter in the prospect-to-renter lifecycle
type Prospect struct {
	domain.AggregateRoot

	// Basic Information
	Email       string `json:"email"`
	FirstName   string `json:"first_name"`
	LastName    string `json:"last_name"`
	PhoneNumber string `json:"phone_number"`
	// Salutation is the title code (mr, mrs, miss, dr, me, pr). nil = none.
	Salutation *string `json:"salutation"`

	// Engagement dimension — what the prospect is being funneled toward
	// (rental|sales|tax). Defaults to rental (the historical implicit behaviour).
	// Persisted via the sqlc/pgx prospect repository (no GORM — no gorm tag).
	// See prospect_engagement_type.go. Added in migration 20260929_add_prospect_engagement_type.
	EngagementType ProspectEngagementType `json:"engagement_type"`

	// Lifecycle Management
	Status        ProspectStatus        `json:"status"`
	StatusHistory ProspectStatusHistory `json:"status_history"`

	// Interest and Preferences
	InterestedProperties PropertyIDList `json:"interested_properties"`
	DesiredMoveDate      *time.Time     `json:"desired_move_date,omitempty"`
	BudgetRange          MoneyRange     `json:"budget_range"`

	// Source Tracking
	Source        string         `json:"source"` // website, agent, referral, walk_in
	SourceDetails domain.JSONMap `json:"source_details"`
	ReferrerID    *domain.ID     `json:"referrer_id,omitempty"`

	// Application Data (populated when becomes applicant)
	PersonalInfo   PersonalInformation   `json:"personal_info"`
	EmploymentInfo EmploymentInformation `json:"employment_info"`
	References     []Reference           `json:"references"`
	Documents      []Document            `json:"documents"`

	// Consent and Legal
	ConsentCreditCheck bool       `json:"consent_credit_check"`
	ConsentGivenAt     *time.Time `json:"consent_given_at,omitempty"`

	// Lifecycle Timestamps
	ApplicationSubmittedAt *time.Time `json:"application_submitted_at,omitempty"`
	VettingStartedAt       *time.Time `json:"vetting_started_at,omitempty"`
	ApprovedAt             *time.Time `json:"approved_at,omitempty"`
	ConvertedToRenterAt    *time.Time `json:"converted_to_renter_at,omitempty"`
	RejectedAt             *time.Time `json:"rejected_at,omitempty"`
	LeaseCreatedAt         *time.Time `json:"lease_created_at,omitempty"`
	PaymentReceivedAt      *time.Time `json:"payment_received_at,omitempty"`
	KeysHandedOverAt       *time.Time `json:"keys_handed_over_at,omitempty"`

	// Relations
	LeaseID         *domain.ID `json:"lease_id,omitempty"`
	RenterProfileID *domain.ID `json:"renter_profile_id,omitempty"`

	// Metadata and Notes
	Notes    string         `json:"notes,omitempty"`
	Tags     []string       `json:"tags"`
	Metadata domain.JSONMap `json:"metadata"`

	// Audit fields
	CreatedBy domain.ID `json:"created_by"`
	UpdatedBy domain.ID `json:"updated_by"`
}

// NewProspect creates a new prospect with basic information
func NewProspect(
	email, firstName, lastName, phoneNumber string,
	tenantID, createdBy domain.ID,
) (*Prospect, error) {

	// Validate required fields
	if email == "" {
		return nil, fmt.Errorf("email is required")
	}

	if !isValidEmailAddress(email) {
		return nil, fmt.Errorf("invalid email format")
	}

	if firstName == "" {
		return nil, fmt.Errorf("first name is required")
	}

	if lastName == "" {
		return nil, fmt.Errorf("last name is required")
	}

	if phoneNumber != "" {
		phoneNumber = sanitizePhoneNumber(phoneNumber)
		if !isValidPhoneNumber(phoneNumber) {
			return nil, fmt.Errorf("invalid phone number format")
		}
	}

	prospect := &Prospect{
		AggregateRoot:        domain.NewAggregateRoot(domain.ID{}, tenantID, createdBy),
		Email:                email,
		FirstName:            firstName,
		LastName:             lastName,
		PhoneNumber:          phoneNumber,
		EngagementType:       ProspectEngagementRental, // default; SetEngagementType overrides
		Status:               ProspectStatusProspect,
		StatusHistory:        ProspectStatusHistory{},
		InterestedProperties: PropertyIDList{},
		BudgetRange:          MoneyRange{},
		Source:               "unknown",
		SourceDetails:        domain.JSONMap{},
		PersonalInfo:         PersonalInformation{},
		EmploymentInfo:       EmploymentInformation{},
		References:           []Reference{},
		Documents:            []Document{},
		Tags:                 []string{},
		Metadata:             domain.JSONMap{},
		CreatedBy:            createdBy,
		UpdatedBy:            createdBy,
	}

	// Add creation event to status history
	prospect.StatusHistory = append(prospect.StatusHistory, StatusTransition{
		FromStatus:   nil,
		ToStatus:     ProspectStatusProspect,
		TransitionAt: time.Now(),
		TransitionBy: createdBy,
		Reason:       "prospect created",
	})

	// Add domain event
	event := ProspectCreatedEvent{
		ProspectID:    prospect.ID,
		TenantID:      tenantID,
		Email:         email,
		FirstName:     firstName,
		LastName:      lastName,
		PhoneNumber:   phoneNumber,
		Source:        "unknown",
		SourceDetails: domain.JSONMap{},
		CreatedBy:     createdBy,
		CreatedAt:     time.Now(),
	}
	prospect.AddEvent(event)

	return prospect, nil
}

// SetEngagementType sets the prospect's engagement dimension (rental|sales|tax),
// defaulting an empty/unknown value to rental.
func (p *Prospect) SetEngagementType(engagementType ProspectEngagementType) {
	p.EngagementType = NormalizeProspectEngagementType(engagementType)
}

// UpdateBasicInfo updates basic prospect information
func (p *Prospect) UpdateBasicInfo(
	firstName, lastName, phoneNumber string,
	updatedBy domain.ID,
) error {

	if firstName == "" {
		return fmt.Errorf("first name is required")
	}

	if lastName == "" {
		return fmt.Errorf("last name is required")
	}

	if phoneNumber != "" {
		phoneNumber = sanitizePhoneNumber(phoneNumber)
		if !isValidPhoneNumber(phoneNumber) {
			return fmt.Errorf("invalid phone number format")
		}
	}

	p.FirstName = firstName
	p.LastName = lastName
	p.PhoneNumber = phoneNumber
	p.UpdatedBy = updatedBy
	p.UpdatedAt = time.Now()

	return nil
}

// SetInterest sets the properties the prospect is interested in
func (p *Prospect) SetInterest(
	propertyIDs []domain.ID,
	desiredMoveDate *time.Time,
	budgetRange MoneyRange,
	updatedBy domain.ID,
) error {

	if budgetRange.Min != nil && budgetRange.Max != nil {
		if budgetRange.Min.Amount > budgetRange.Max.Amount {
			return fmt.Errorf("minimum budget cannot be greater than maximum budget")
		}
	}

	p.InterestedProperties = propertyIDs
	p.DesiredMoveDate = desiredMoveDate
	p.BudgetRange = budgetRange
	p.UpdatedBy = updatedBy
	p.UpdatedAt = time.Now()

	return nil
}

// SetSource sets the source information for the prospect
func (p *Prospect) SetSource(
	source string,
	sourceDetails domain.JSONMap,
	referrerID *domain.ID,
	updatedBy domain.ID,
) error {

	validSources := []string{"website", "agent", "referral", "walk_in", "social_media", "advertisement", "unknown"}
	isValidSource := false
	for _, validSource := range validSources {
		if source == validSource {
			isValidSource = true
			break
		}
	}

	if !isValidSource {
		return fmt.Errorf("invalid source: %s", source)
	}

	p.Source = source
	p.SourceDetails = sourceDetails
	p.ReferrerID = referrerID
	p.UpdatedBy = updatedBy
	p.UpdatedAt = time.Now()

	return nil
}

// SubmitApplication transitions prospect to applicant status with full application data
func (p *Prospect) SubmitApplication(
	personalInfo PersonalInformation,
	employmentInfo EmploymentInformation,
	references []Reference,
	consentCreditCheck bool,
	submittedBy domain.ID,
) error {

	if !p.Status.CanTransitionTo(ProspectStatusApplicant) {
		return fmt.Errorf("cannot transition from %s to applicant", p.Status)
	}

	// Validate required application data (client input errors -> HTTP 400 via
	// ErrApplicationValidation).
	if personalInfo.DateOfBirth == nil {
		return fmt.Errorf("%w: date of birth is required for application", ErrApplicationValidation)
	}

	if employmentInfo.EmploymentStatus == "" {
		return fmt.Errorf("%w: employment status is required for application", ErrApplicationValidation)
	}

	if len(references) == 0 {
		return fmt.Errorf("%w: at least one reference is required for application", ErrApplicationValidation)
	}

	// Update prospect data
	p.PersonalInfo = personalInfo
	p.EmploymentInfo = employmentInfo
	p.References = references
	p.ConsentCreditCheck = consentCreditCheck

	if consentCreditCheck {
		now := time.Now()
		p.ConsentGivenAt = &now
	}

	// Transition status
	if err := p.transitionStatus(ProspectStatusApplicant, "application submitted", submittedBy); err != nil {
		return err
	}

	// Add domain event
	var monthlyIncomeAmount *int64
	if employmentInfo.MonthlyIncome != nil {
		monthlyIncomeAmount = &employmentInfo.MonthlyIncome.Amount
	}

	event := ApplicationSubmittedEvent{
		ProspectID:             p.ID,
		TenantID:               p.TenantID,
		Email:                  p.Email,
		FirstName:              p.FirstName,
		LastName:               p.LastName,
		InterestedProperties:   p.InterestedProperties,
		DesiredMoveDate:        nil, // Field doesn't exist in PersonalInformation
		MonthlyIncomeAmount:    monthlyIncomeAmount,
		ConsentCreditCheck:     consentCreditCheck,
		HasRequiredDocuments:   len(p.Documents) > 0,
		ApplicationSubmittedAt: time.Now(),
		SubmittedBy:            submittedBy,
	}
	p.AddEvent(event)

	return nil
}

// Approve transitions prospect to approved status
// StartVetting transitions prospect from applicant to in_vetting status
func (p *Prospect) StartVetting(startedBy domain.ID, reason string) error {
	if !p.Status.CanTransitionTo(ProspectStatusInVetting) {
		return fmt.Errorf("cannot transition from %s to in_vetting", p.Status)
	}

	if reason == "" {
		reason = "vetting process started"
	}

	return p.transitionStatus(ProspectStatusInVetting, reason, startedBy)
}

func (p *Prospect) Approve(approvedBy domain.ID, reason string) error {
	if !p.Status.CanTransitionTo(ProspectStatusApproved) {
		return fmt.Errorf("cannot transition from %s to approved", p.Status)
	}

	now := time.Now()
	p.ApprovedAt = &now

	if reason == "" {
		reason = "vetting completed successfully"
	}

	if err := p.transitionStatus(ProspectStatusApproved, reason, approvedBy); err != nil {
		return err
	}

	// Add domain event
	event := ProspectApprovedEvent{
		ProspectID:     p.ID,
		TenantID:       p.TenantID,
		Email:          p.Email,
		FirstName:      p.FirstName,
		LastName:       p.LastName,
		PhoneNumber:    p.PhoneNumber,
		ApprovalReason: reason,
		ApprovedAt:     time.Now(),
		ApprovedBy:     approvedBy,
	}
	p.AddEvent(event)

	return nil
}

// Reject transitions prospect to rejected status
func (p *Prospect) Reject(rejectedBy domain.ID, reason string) error {
	if !p.Status.CanTransitionTo(ProspectStatusRejected) {
		return fmt.Errorf("cannot transition from %s to rejected", p.Status)
	}

	if reason == "" {
		return fmt.Errorf("rejection reason is required")
	}

	now := time.Now()
	p.RejectedAt = &now

	if err := p.transitionStatus(ProspectStatusRejected, reason, rejectedBy); err != nil {
		return err
	}

	// Event publishing moved to application service layer

	return nil
}

// ConvertToRenter transitions prospect to active renter status
func (p *Prospect) ConvertToRenter(renterProfileID domain.ID, convertedBy domain.ID) error {
	if !p.Status.CanTransitionTo(ProspectStatusRenter) {
		return fmt.Errorf("cannot transition from %s to renter", p.Status)
	}

	now := time.Now()
	p.ConvertedToRenterAt = &now
	p.RenterProfileID = &renterProfileID

	if err := p.transitionStatus(ProspectStatusRenter, "converted to active renter", convertedBy); err != nil {
		return err
	}

	// Add domain event
	event := RenterActivatedEvent{
		ProspectID:        p.ID,
		RenterProfileID:   renterProfileID,
		Email:             p.Email,
		FirstName:         p.FirstName,
		LastName:          p.LastName,
		PhoneNumber:       p.PhoneNumber,
		PreferredLanguage: "en", // Default language
		ActivatedAt:       time.Now(),
		ActivatedBy:       convertedBy,
		ActivationMethod:  "direct_activation",
		AutoLoginEnabled:  false,
	}
	p.AddEvent(event)

	return nil
}

// AddDocument adds a document to the prospect's application
func (p *Prospect) AddDocument(doc Document, addedBy domain.ID) error {
	if doc.Type == "" {
		return fmt.Errorf("document type is required")
	}

	if doc.URL == "" {
		return fmt.Errorf("document URL is required")
	}

	doc.ID = domain.NewID()
	doc.UploadedAt = time.Now()
	doc.UploadedBy = addedBy

	p.Documents = append(p.Documents, doc)
	p.UpdatedBy = addedBy
	p.UpdatedAt = time.Now()

	// Event publishing moved to application service layer

	return nil
}

// VerifyDocument marks a document as verified
func (p *Prospect) VerifyDocument(documentID domain.ID, verifiedBy domain.ID) error {
	for i, doc := range p.Documents {
		if doc.ID == documentID {
			p.Documents[i].Verified = true
			now := time.Now()
			p.Documents[i].VerifiedAt = &now
			p.Documents[i].VerifiedBy = &verifiedBy
			p.UpdatedBy = verifiedBy
			p.UpdatedAt = time.Now()

			// Event publishing moved to application service layer

			return nil
		}
	}

	return fmt.Errorf("document not found")
}

// GetFullName returns the prospect's full name
func (p *Prospect) GetFullName() string {
	return fmt.Sprintf("%s %s", p.FirstName, p.LastName)
}

// IsApplicationComplete checks if all required information is provided for application
func (p *Prospect) IsApplicationComplete() bool {
	// Check basic info
	if p.FirstName == "" || p.LastName == "" || p.Email == "" {
		return false
	}

	// Check personal info
	if p.PersonalInfo.DateOfBirth == nil {
		return false
	}

	// Check employment info
	if p.EmploymentInfo.EmploymentStatus == "" {
		return false
	}

	// Check references (at least one)
	if len(p.References) == 0 {
		return false
	}

	// Check consent
	if !p.ConsentCreditCheck {
		return false
	}

	return true
}

// HasRequiredDocuments checks if minimum required documents are uploaded
func (p *Prospect) HasRequiredDocuments() bool {
	requiredTypes := []string{"identity", "income_proof"}
	foundTypes := make(map[string]bool)

	for _, doc := range p.Documents {
		foundTypes[doc.Type] = true
	}

	for _, requiredType := range requiredTypes {
		if !foundTypes[requiredType] {
			return false
		}
	}

	return true
}

// AdvanceStatus transitions the prospect to the given status. It is the public
// counterpart of the private transitionStatus helper and is used by the
// application layer when the workflow config service has already validated that
// the target status is reachable from the current one.
func (p *Prospect) AdvanceStatus(newStatus ProspectStatus, reason string, transitionBy domain.ID) error {
	return p.transitionStatus(newStatus, reason, transitionBy)
}

// GetCurrentStatusDuration returns how long the prospect has been in current status
func (p *Prospect) GetCurrentStatusDuration() time.Duration {
	if len(p.StatusHistory) == 0 {
		return time.Since(p.CreatedAt)
	}

	lastTransition := p.StatusHistory[len(p.StatusHistory)-1]
	return time.Since(lastTransition.TransitionAt)
}

// transitionStatus handles status transitions with proper validation and audit
func (p *Prospect) transitionStatus(newStatus ProspectStatus, reason string, transitionBy domain.ID) error {
	if !p.Status.CanTransitionTo(newStatus) {
		return fmt.Errorf("invalid status transition from %s to %s", p.Status, newStatus)
	}

	// Record the transition
	transition := StatusTransition{
		FromStatus:   &p.Status,
		ToStatus:     newStatus,
		TransitionAt: time.Now(),
		TransitionBy: transitionBy,
		Reason:       reason,
	}

	p.StatusHistory = append(p.StatusHistory, transition)
	p.Status = newStatus
	p.UpdatedBy = transitionBy
	p.UpdatedAt = time.Now()

	// Set appropriate timestamp fields
	now := time.Now()
	switch newStatus {
	case ProspectStatusApplicant:
		p.ApplicationSubmittedAt = &now
	case ProspectStatusInVetting:
		if p.VettingStartedAt == nil {
			p.VettingStartedAt = &now
		}
	case ProspectStatusApproved:
		if p.ApprovedAt == nil {
			p.ApprovedAt = &now
		}
	case ProspectStatusRenter:
		if p.ConvertedToRenterAt == nil {
			p.ConvertedToRenterAt = &now
		}
	case ProspectStatusRejected:
		if p.RejectedAt == nil {
			p.RejectedAt = &now
		}
	case ProspectStatusLeaseCreated:
		if p.LeaseCreatedAt == nil {
			p.LeaseCreatedAt = &now
		}
	case ProspectStatusPaymentReceived:
		if p.PaymentReceivedAt == nil {
			p.PaymentReceivedAt = &now
		}
	case ProspectStatusKeysHandedOver:
		if p.KeysHandedOverAt == nil {
			p.KeysHandedOverAt = &now
		}
	}

	return nil
}

// Private validation helpers
func isValidEmailAddress(email string) bool {
	_, err := mail.ParseAddress(email)
	return err == nil
}

// sanitizePhoneNumber strips formatting characters, keeping only digits and leading '+'.
func sanitizePhoneNumber(phone string) string {
	return strings.Map(func(r rune) rune {
		if r == '+' || (r >= '0' && r <= '9') {
			return r
		}
		return -1
	}, phone)
}

func isValidPhoneNumber(phone string) bool {
	cleaned := sanitizePhoneNumber(phone)
	// International phone number validation (permissive)
	// Supports:
	// - Senegalese: +221XXXXXXXXX or 221XXXXXXXXX
	// - Ivory Coast: +225XXXXXXXXXX or 225XXXXXXXXXX
	// - Other African countries: +XXX...
	// - International: +X... (1-15 digits after country code)
	// - Local: 9+ digits without country code
	phoneRegex := regexp.MustCompile(`^(\+?[1-9][0-9]{0,3})?[0-9]{7,15}$`)
	return phoneRegex.MatchString(cleaned)
}

// Database interface implementations for GORM
func (ps ProspectStatus) Value() (driver.Value, error) {
	return string(ps), nil
}

func (ps *ProspectStatus) Scan(value interface{}) error {
	if value == nil {
		*ps = ProspectStatusProspect
		return nil
	}

	switch s := value.(type) {
	case string:
		*ps = ProspectStatus(s)
	case []byte:
		*ps = ProspectStatus(s)
	default:
		return fmt.Errorf("cannot scan %T into ProspectStatus", value)
	}

	if !ps.IsValid() {
		return fmt.Errorf("invalid prospect status: %s", *ps)
	}

	return nil
}

// JSONB field implementations
func (mr *MoneyRange) Scan(value interface{}) error {
	return scanJSONValue(value, mr)
}

func (mr MoneyRange) Value() (driver.Value, error) {
	return json.Marshal(mr)
}

func (pi *PersonalInformation) Scan(value interface{}) error {
	return scanJSONValue(value, pi)
}

func (pi PersonalInformation) Value() (driver.Value, error) {
	return json.Marshal(pi)
}

func (ei *EmploymentInformation) Scan(value interface{}) error {
	return scanJSONValue(value, ei)
}

func (ei EmploymentInformation) Value() (driver.Value, error) {
	return json.Marshal(ei)
}

// Table name for GORM
func (Prospect) TableName() string {
	return "rental.prospects"
}
