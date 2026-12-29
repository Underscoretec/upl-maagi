package domain

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"

	"maagi/internal/shared/domain"
)

// RenterType is the renter's party category (shared domain PartyCategory*): individual and
// individual_enterprise are natural persons, every other category an organisation.
type RenterType string

const (
	RenterTypeIndividual           RenterType = domain.PartyCategoryIndividual
	RenterTypeIndividualEnterprise RenterType = domain.PartyCategoryIndividualEnterprise
	RenterTypeCompany              RenterType = domain.PartyCategoryCompany
	RenterTypeNonprofit            RenterType = domain.PartyCategoryNonprofit
	RenterTypePublicBody           RenterType = domain.PartyCategoryPublicBody
	RenterTypeOtherOrganization    RenterType = domain.PartyCategoryOtherOrganization
	// Replaced by nonprofit and public_body (migrated); still read so that a row written before the
	// migration scans.
	RenterTypeAssociation RenterType = "association"
	RenterTypeGovernment  RenterType = "government"
)

// IsValid checks if the renter type is valid
func (rt RenterType) IsValid() bool {
	return domain.IsRenterCategory(string(rt)) || rt == RenterTypeAssociation || rt == RenterTypeGovernment
}

// IsCompanyType returns true if the renter is an organisation (named by its company name, acting through
// a contact person); individuals and sole proprietors are natural persons.
func (rt RenterType) IsCompanyType() bool {
	return domain.IsOrganizationCategory(string(rt)) || rt == RenterTypeAssociation || rt == RenterTypeGovernment
}

// Renter represents detailed renter information for the rental system
// Simplified from RenterProfile to follow REST naming conventions
type Renter struct {
	domain.AggregateRoot

	// Integration with Prospect Workflow
	ProspectID *domain.ID `json:"prospect_id,omitempty"` // Reference to originating prospect

	// User account linking (for renter portal access)
	UserID               *domain.ID `json:"user_id,omitempty"` // Reference to user account - NULL for renters without portal access
	InvitationStatus     string     `json:"invitation_status"` // none, pending, accepted, expired, cancelled
	InvitationToken      string     `json:"-"`                 // Secure token for invitation acceptance
	InvitationSentAt     *time.Time `json:"-"`                 // When invitation was sent
	InvitationExpiresAt  *time.Time `json:"-"`                 // When invitation expires
	InvitationAcceptedAt *time.Time `json:"-"`                 // When invitation was accepted
	InvitedBy            *domain.ID `json:"-"`                 // User who sent the invitation

	// Renter Type (individual or company)
	RenterType         RenterType `json:"renter_type"`
	CompanyName        *string    `json:"company_name,omitempty"`
	RegistrationNumber *string    `json:"registration_number,omitempty"`
	ContactPersonName  *string    `json:"contact_person_name,omitempty"`
	// PostalAddress is where mail is sent (a post office box in some countries); nil when unknown.
	PostalAddress *domain.PostalAddress `json:"postal_address,omitempty"`
	// Salutation is the title code (mr, mrs, miss, dr, me, pr) of the renter when a
	// person, or of the contact person when a company. nil = none.
	Salutation *string `json:"salutation"`
	// LegalForm is an organisation renter's legal form, a code of the country pack's legal forms (sarl,
	// sas, gie, ...); nil when unknown and always nil for a natural person.
	LegalForm *string `json:"legal_form"`
	// TaxNumber is the renter's tax number (Côte d'Ivoire: the NCC), for every renter but a private
	// individual; its format comes from the country pack. Nil when unknown.
	TaxNumber *string `json:"tax_number"`

	// Personal Information (required for individual, optional for company)
	FirstName      *string    `json:"first_name,omitempty"`
	LastName       *string    `json:"last_name,omitempty"`
	FullName       string     `json:"full_name"` // Computed field - not stored in DB
	Email          string     `json:"email"`
	Phone          string     `json:"phone"`
	SecondaryPhone string     `json:"secondary_phone,omitempty"`
	PhoneNumber    string     `json:"phone_number"` // Alias for compatibility - maps to same column
	DateOfBirth    *time.Time `json:"date_of_birth,omitempty"`

	// Government ID Information (legacy plaintext fields - for backward compatibility)
	GovernmentID     string `json:"government_id"`
	GovernmentIDType string `json:"government_id_type"`

	// Encrypted Identity Fields (for sensitive ID data protection)
	PassportNumberEncrypted []byte     `json:"-"`
	NationalIDEncrypted     []byte     `json:"-"`
	IdentityKeyVersion      *int       `json:"-"`
	DataEncryptionStatus    string     `json:"-"`
	IDIssuingCountry        string     `json:"id_issuing_country,omitempty"`
	IDIssueDate             *time.Time `json:"id_issue_date,omitempty"`
	IDExpiryDate            *time.Time `json:"id_expiry_date,omitempty"`
	IDVerificationStatus    string     `json:"id_verification_status,omitempty"`
	IDVerifiedBy            *domain.ID `json:"-"`
	IDVerifiedAt            *time.Time `json:"-"`

	// Emergency Contact (individual persisted columns)
	EmergencyContactName         string `json:"-"`
	EmergencyContactPhone        string `json:"-"`
	EmergencyContactRelationship string `json:"-"`

	// Emergency Contact (computed value object, populated in AfterFind)
	EmergencyContact EmergencyContactInfo `json:"emergency_contact"` // Computed from individual fields

	// Employment Information
	EmploymentInfo      EmploymentInfo `json:"employment_info"` // Computed from individual fields
	EmploymentStatus    string         `json:"-"`
	EmployerName        string         `json:"-"`
	EmployerPhone       string         `json:"-"`
	JobTitle            string         `json:"-"`
	EmployerAddress     string         `json:"-"`
	EmploymentStartDate *time.Time     `json:"-"`
	YearsEmployed       int            `json:"-"`
	IsCurrentJob        bool           `json:"-"`
	IncomeVerified      bool           `json:"-"`

	// Financial Information
	MonthlyIncome         *domain.Money `json:"monthly_income,omitempty"` // Computed from separate columns
	MonthlyIncomeAmount   *DecimalInt64 `json:"-"`
	MonthlyIncomeCurrency string        `json:"-"`
	CreditScore           *int          `json:"credit_score,omitempty"`
	BankInfo              BankInfo      `json:"bank_info"` // Computed from individual fields
	BankName              string        `json:"-"`
	AccountType           string        `json:"-"`
	AccountExists         bool          `json:"-"`

	// Rental History
	RentalHistory []RentalHistoryEntry `json:"rental_history"` // No corresponding DB column

	// References
	References ReferenceSlice `json:"references"`

	// Documents
	Documents RenterDocuments `json:"documents"` // No corresponding DB column

	// Verification Status
	VerificationStatus VerificationStatus `json:"verification_status"`
	VerifiedAt         *time.Time         `json:"verified_at,omitempty"`        // No corresponding DB column
	VerificationNotes  *string            `json:"verification_notes,omitempty"` // No corresponding DB column

	// Preferences
	RentalPreferences RentalPreferences `json:"rental_preferences"` // No corresponding DB column

	// Background Check
	BackgroundCheckStatus   string     `json:"background_check_status"`             // No corresponding DB column
	BackgroundCheckDate     *time.Time `json:"background_check_date,omitempty"`     // No corresponding DB column
	BackgroundCheckProvider *string    `json:"background_check_provider,omitempty"` // No corresponding DB column

	// Prospect Workflow Integration
	ConvertedFromProspect bool       `json:"converted_from_prospect"`    // No corresponding DB column
	ConversionDate        *time.Time `json:"conversion_date,omitempty"`  // No corresponding DB column
	ConversionNotes       *string    `json:"conversion_notes,omitempty"` // No corresponding DB column

	// Renter Code (human-friendly identifier, similar to owner code)
	RenterCode        *string `json:"renter_code,omitempty"`
	RenterCodeVersion *int    `json:"renter_code_version,omitempty"`

	// Enhanced Status Tracking - map to database 'status' column
	Status         RenterStatus      `json:"status"`
	StatusHistory  StatusHistoryList `json:"status_history"`             // No corresponding DB column
	LastActiveDate *time.Time        `json:"last_active_date,omitempty"` // No corresponding DB column

	// Quality Score (computed field for matching algorithms)
	QualityScore   *float64   `json:"quality_score,omitempty"`    // Computed field
	ScoreUpdatedAt *time.Time `json:"score_updated_at,omitempty"` // Computed field

	// Audit fields
	CreatedBy domain.ID `json:"created_by"`
	UpdatedBy domain.ID `json:"updated_by"`
}

// RenterStatus represents the current status of a renter
type RenterStatus string

const (
	RenterStatusUpcoming    RenterStatus = "upcoming"    // Linked to a lease that has not been activated yet (Active is derived on activation)
	RenterStatusActive      RenterStatus = "active"      // Currently renting
	RenterStatusInactive    RenterStatus = "inactive"    // Not currently renting but profile maintained
	RenterStatusSuspended   RenterStatus = "suspended"   // Temporarily suspended
	RenterStatusBlacklisted RenterStatus = "blacklisted" // Permanently blocked
	RenterStatusFormer      RenterStatus = "former"      // Previously rented, now inactive
)

// UpdatePersonalInfo updates basic personal information for individual renters
func (rp *Renter) UpdatePersonalInfo(
	firstName, lastName, email, phone, secondaryPhone string,
	dateOfBirth *time.Time,
	updatedBy domain.ID,
) error {

	// For natural persons (individuals and sole proprietors), first_name and last_name are required
	if !rp.RenterType.IsCompanyType() {
		if firstName == "" {
			return domain.NewDomainError("NAME_REQUIRED", "first name is required for individual renters")
		}
		if lastName == "" {
			return domain.NewDomainError("NAME_REQUIRED", "last name is required for individual renters")
		}
	}

	if !isValidEmail(email) {
		return domain.NewDomainError("INVALID_EMAIL", "invalid email format")
	}

	if !isValidPhone(phone) {
		return domain.NewDomainError("INVALID_PHONE", "invalid phone format")
	}

	if firstName != "" {
		rp.FirstName = &firstName
	}
	if lastName != "" {
		rp.LastName = &lastName
	}
	rp.FullName = rp.DisplayName()
	rp.Email = email
	rp.Phone = phone
	rp.SecondaryPhone = secondaryPhone
	rp.PhoneNumber = phone // Keep both in sync
	rp.DateOfBirth = dateOfBirth
	rp.UpdatedBy = updatedBy
	rp.UpdatedAt = time.Now()

	// Recalculate quality score
	rp.calculateQualityScore()

	return nil
}

// UpdateCompanyInfo updates company-specific information
func (rp *Renter) UpdateCompanyInfo(
	companyName string,
	registrationNumber, contactPersonName *string,
	email, phone, secondaryPhone string,
	updatedBy domain.ID,
) error {

	if !rp.RenterType.IsCompanyType() {
		return domain.NewDomainError("INVALID_RENTER_TYPE", "cannot update company info for individual renters")
	}

	if companyName == "" {
		return domain.NewDomainError("NAME_REQUIRED", "company name is required")
	}

	if !isValidEmail(email) {
		return domain.NewDomainError("INVALID_EMAIL", "invalid email format")
	}

	if !isValidPhone(phone) {
		return domain.NewDomainError("INVALID_PHONE", "invalid phone format")
	}

	rp.CompanyName = &companyName
	rp.RegistrationNumber = registrationNumber
	rp.ContactPersonName = contactPersonName
	rp.FullName = companyName
	rp.Email = email
	rp.Phone = phone
	rp.SecondaryPhone = secondaryPhone
	rp.PhoneNumber = phone
	rp.UpdatedBy = updatedBy
	rp.UpdatedAt = time.Now()

	// Recalculate quality score
	rp.calculateQualityScore()

	return nil
}

// ChangeStatus changes the renter's status with proper tracking
func (rp *Renter) ChangeStatus(
	newStatus RenterStatus,
	reason string,
	changedBy domain.ID,
	notes *string,
) error {

	if reason == "" {
		return fmt.Errorf("reason for status change is required")
	}

	if rp.Status == newStatus {
		return fmt.Errorf("renter is already in %s status", newStatus)
	}

	// Validate status transition
	if !rp.isValidStatusTransition(rp.Status, newStatus) {
		return fmt.Errorf("invalid status transition from %s to %s", rp.Status, newStatus)
	}

	oldStatus := rp.Status

	// Create status change record
	statusChange := StatusChange{
		FromStatus: oldStatus,
		ToStatus:   newStatus,
		Reason:     reason,
		ChangedAt:  time.Now(),
		ChangedBy:  changedBy,
		Notes:      notes,
	}

	// Update status
	rp.Status = newStatus
	rp.StatusHistory = append(rp.StatusHistory, statusChange)
	rp.UpdatedBy = changedBy
	rp.UpdatedAt = statusChange.ChangedAt

	// Update last active date for active status
	if newStatus == RenterStatusActive {
		rp.LastActiveDate = &statusChange.ChangedAt
	}

	return nil
}

// SetEmploymentInfo updates employment information
func (rp *Renter) SetEmploymentInfo(employmentInfo EmploymentInfo, updatedBy domain.ID) error {
	if employmentInfo.EmployerName == "" {
		return fmt.Errorf("employer name is required")
	}

	if employmentInfo.JobTitle == "" {
		return fmt.Errorf("job title is required")
	}

	rp.EmploymentInfo = employmentInfo
	rp.UpdatedBy = updatedBy
	rp.UpdatedAt = time.Now()

	// Recalculate quality score
	rp.calculateQualityScore()

	return nil
}

// SetFinancialInfo updates financial information
func (rp *Renter) SetFinancialInfo(
	monthlyIncome *domain.Money,
	creditScore *int,
	bankInfo BankInfo,
	updatedBy domain.ID,
) error {

	if monthlyIncome != nil && monthlyIncome.Amount <= 0 {
		return fmt.Errorf("monthly income must be positive")
	}

	if creditScore != nil && (*creditScore < 300 || *creditScore > 850) {
		return fmt.Errorf("credit score must be between 300 and 850")
	}

	rp.MonthlyIncome = monthlyIncome
	rp.CreditScore = creditScore
	rp.BankInfo = bankInfo
	rp.UpdatedBy = updatedBy
	rp.UpdatedAt = time.Now()

	// Recalculate quality score
	rp.calculateQualityScore()

	return nil
}

// AddRentalHistory adds a rental history entry
func (rp *Renter) AddRentalHistory(entry RentalHistoryEntry, updatedBy domain.ID) error {
	if entry.PropertyAddress == "" {
		return fmt.Errorf("property address is required")
	}

	if entry.LandlordName == "" {
		return fmt.Errorf("landlord name is required")
	}

	if entry.StartDate.After(entry.EndDate) {
		return fmt.Errorf("start date must be before end date")
	}

	rp.RentalHistory = append(rp.RentalHistory, entry)
	rp.UpdatedBy = updatedBy
	rp.UpdatedAt = time.Now()

	// Recalculate quality score
	rp.calculateQualityScore()

	return nil
}

// AddReference adds a character reference
func (rp *Renter) AddReference(reference Reference, updatedBy domain.ID) error {
	if reference.Name == "" {
		return fmt.Errorf("reference name is required")
	}

	if reference.Phone == "" {
		return fmt.Errorf("reference phone is required")
	}

	rp.References = append(rp.References, reference)
	rp.UpdatedBy = updatedBy
	rp.UpdatedAt = time.Now()

	return nil
}

// UploadDocument adds a document URL to the renter profile
func (rp *Renter) UploadDocument(documentType, url string, updatedBy domain.ID) error {
	if url == "" {
		return fmt.Errorf("document URL is required")
	}

	switch documentType {
	case "identity":
		rp.Documents.IdentityDocumentURL = &url
	case "income_proof":
		rp.Documents.IncomeProofURL = &url
	case "employment_letter":
		rp.Documents.EmploymentLetterURL = &url
	case "bank_statement":
		rp.Documents.BankStatementURL = &url
	case "rental_history":
		rp.Documents.RentalHistoryURL = &url
	case "credit_report":
		rp.Documents.CreditReportURL = &url
	default:
		rp.Documents.AdditionalDocuments = append(rp.Documents.AdditionalDocuments, url)
	}

	rp.UpdatedBy = updatedBy
	rp.UpdatedAt = time.Now()

	return nil
}

// Verify marks the renter profile as verified
func (rp *Renter) Verify(verifiedBy domain.ID, notes string) error {
	if rp.VerificationStatus == VerificationStatusVerified {
		return fmt.Errorf("renter profile is already verified")
	}

	rp.VerificationStatus = VerificationStatusVerified
	now := time.Now()
	rp.VerifiedAt = &now

	if notes != "" {
		rp.VerificationNotes = &notes
	}

	rp.UpdatedBy = verifiedBy
	rp.UpdatedAt = now

	// Recalculate quality score
	rp.calculateQualityScore()

	return nil
}

// Reject marks the renter profile as rejected
func (rp *Renter) Reject(rejectedBy domain.ID, reason string) error {
	if reason == "" {
		return fmt.Errorf("rejection reason is required")
	}

	rp.VerificationStatus = VerificationStatusRejected
	rp.VerificationNotes = &reason
	rp.UpdatedBy = rejectedBy
	rp.UpdatedAt = time.Now()

	return nil
}

// IsVerified checks if the renter profile is verified
func (rp *Renter) IsVerified() bool {
	return rp.VerificationStatus == VerificationStatusVerified
}

// IsActive checks if the renter is currently active
func (rp *Renter) IsActive() bool {
	return rp.Status == RenterStatusActive
}

// HasLinkedUser checks if the renter has a real user account linked
func (rp *Renter) HasLinkedUser() bool {
	return rp.UserID != nil && !rp.UserID.IsEmpty()
}

// LinkUserAccount links a user account to this renter profile
// This is used when a renter accepts a portal invitation
func (rp *Renter) LinkUserAccount(userID domain.ID) error {
	if rp.HasLinkedUser() {
		return fmt.Errorf("renter already has a linked user account")
	}

	if userID.IsEmpty() {
		return fmt.Errorf("user ID cannot be empty")
	}

	rp.UserID = &userID
	rp.InvitationStatus = "accepted"
	now := time.Now()
	rp.InvitationAcceptedAt = &now

	return nil
}

// SendInvitation marks the renter as having a pending invitation
func (rp *Renter) SendInvitation(token string, expiresAt time.Time, sentBy domain.ID) error {
	if rp.HasLinkedUser() {
		return fmt.Errorf("renter already has a linked user account")
	}

	if rp.InvitationStatus == "pending" {
		return fmt.Errorf("renter already has a pending invitation")
	}

	if token == "" {
		return fmt.Errorf("invitation token is required")
	}

	now := time.Now()
	rp.InvitationToken = token
	rp.InvitationStatus = "pending"
	rp.InvitationSentAt = &now
	rp.InvitationExpiresAt = &expiresAt
	rp.InvitedBy = &sentBy

	return nil
}

// CancelInvitation cancels a pending invitation
func (rp *Renter) CancelInvitation() error {
	if rp.InvitationStatus != "pending" {
		return fmt.Errorf("no pending invitation to cancel")
	}

	rp.InvitationStatus = "cancelled"
	rp.InvitationToken = ""

	return nil
}

// ExpireInvitation marks the invitation as expired
func (rp *Renter) ExpireInvitation() {
	if rp.InvitationStatus == "pending" {
		rp.InvitationStatus = "expired"
		rp.InvitationToken = ""
	}
}

// IsInvitationExpired checks if the invitation has expired
func (rp *Renter) IsInvitationExpired() bool {
	if rp.InvitationExpiresAt == nil {
		return false
	}
	return time.Now().After(*rp.InvitationExpiresAt)
}

// CanReceiveInvitation checks if the renter can receive a new invitation
func (rp *Renter) CanReceiveInvitation() bool {
	// Cannot invite if already linked
	if rp.HasLinkedUser() {
		return false
	}
	// Can invite if no invitation or invitation is cancelled/expired
	return rp.InvitationStatus == "none" || rp.InvitationStatus == "cancelled" || rp.InvitationStatus == "expired"
}

// IsIdentityEncrypted returns true if the identity data is encrypted
func (rp *Renter) IsIdentityEncrypted() bool {
	return rp.IdentityKeyVersion != nil && *rp.IdentityKeyVersion > 0
}

// IsIDVerified returns true if the identity document has been verified
func (rp *Renter) IsIDVerified() bool {
	return rp.IDVerificationStatus == IDVerificationStatusVerified
}

// IsIDExpired checks if the identity document has expired
func (rp *Renter) IsIDExpired() bool {
	if rp.IDExpiryDate == nil {
		return false
	}
	return rp.IDExpiryDate.Before(time.Now())
}

// IsIDExpiringSoon checks if the identity document expires within the specified days
func (rp *Renter) IsIDExpiringSoon(daysAhead int) bool {
	if rp.IDExpiryDate == nil {
		return false
	}
	warningDate := time.Now().AddDate(0, 0, daysAhead)
	return rp.IDExpiryDate.Before(warningDate)
}

// GetIdentityData returns the RenterIdentityData embedded in the profile
func (rp *Renter) GetIdentityData() RenterIdentityData {
	return RenterIdentityData{
		PassportNumber:          "", // Decrypted values will be set by service layer
		NationalID:              "",
		PassportNumberEncrypted: rp.PassportNumberEncrypted,
		NationalIDEncrypted:     rp.NationalIDEncrypted,
		IdentityKeyVersion:      rp.IdentityKeyVersion,
		DataEncryptionStatus:    rp.DataEncryptionStatus,
		IDType:                  rp.GovernmentIDType,
		IDExpiryDate:            rp.IDExpiryDate,
		IDIssuingCountry:        rp.IDIssuingCountry,
		IDIssueDate:             rp.IDIssueDate,
		IDVerificationStatus:    rp.IDVerificationStatus,
		IDVerifiedBy:            rp.IDVerifiedBy,
		IDVerifiedAt:            rp.IDVerifiedAt,
	}
}

// SetIdentityData sets the identity data on the profile
func (rp *Renter) SetIdentityData(data RenterIdentityData, updatedBy domain.ID) {
	rp.PassportNumberEncrypted = data.PassportNumberEncrypted
	rp.NationalIDEncrypted = data.NationalIDEncrypted
	rp.IdentityKeyVersion = data.IdentityKeyVersion
	rp.DataEncryptionStatus = data.DataEncryptionStatus
	rp.GovernmentIDType = data.IDType
	rp.IDExpiryDate = data.IDExpiryDate
	rp.IDIssuingCountry = data.IDIssuingCountry
	rp.IDIssueDate = data.IDIssueDate
	rp.IDVerificationStatus = data.IDVerificationStatus
	rp.IDVerifiedBy = data.IDVerifiedBy
	rp.IDVerifiedAt = data.IDVerifiedAt
	rp.UpdatedBy = updatedBy
	rp.UpdatedAt = time.Now()
}

// VerifyIdentity marks the identity as verified by an authorized user
func (rp *Renter) VerifyIdentity(verifiedBy domain.ID) error {
	if rp.IDVerificationStatus == IDVerificationStatusVerified {
		return fmt.Errorf("identity is already verified")
	}

	// Check if ID has expired
	if rp.IsIDExpired() {
		return fmt.Errorf("cannot verify expired identity document")
	}

	now := time.Now()
	rp.IDVerificationStatus = IDVerificationStatusVerified
	rp.IDVerifiedBy = &verifiedBy
	rp.IDVerifiedAt = &now
	rp.UpdatedBy = verifiedBy
	rp.UpdatedAt = now

	return nil
}

// RejectIdentity marks the identity as rejected
func (rp *Renter) RejectIdentity(rejectedBy domain.ID, reason string) error {
	if reason == "" {
		return fmt.Errorf("rejection reason is required")
	}

	now := time.Now()
	rp.IDVerificationStatus = IDVerificationStatusRejected
	rp.IDVerifiedBy = &rejectedBy
	rp.IDVerifiedAt = &now
	rp.UpdatedBy = rejectedBy
	rp.UpdatedAt = now

	return nil
}

// ExpireIdentity marks the identity as expired
func (rp *Renter) ExpireIdentity() {
	rp.IDVerificationStatus = IDVerificationStatusExpired
	rp.UpdatedAt = time.Now()
}

// GetGovernmentIDMasked returns a masked version of the government ID
func (rp *Renter) GetGovernmentIDMasked() string {
	if rp.GovernmentID == "" {
		return ""
	}
	return maskRenterSensitiveString(rp.GovernmentID, 4)
}

// IsComplete checks if all required information is provided
func (rp *Renter) IsComplete() bool {
	// Check basic contact info
	if rp.Email == "" || rp.Phone == "" {
		return false
	}

	// Check type-specific required fields
	if rp.RenterType.IsCompanyType() {
		// Company renters need company name
		if rp.CompanyName == nil || *rp.CompanyName == "" {
			return false
		}
	} else {
		// Individual renters need first and last name
		if rp.FirstName == nil || *rp.FirstName == "" || rp.LastName == nil || *rp.LastName == "" {
			return false
		}
		// Employment info only required for individuals
		if rp.EmploymentInfo.EmployerName == "" || rp.EmploymentInfo.JobTitle == "" {
			return false
		}
		// Financial info only required for individuals
		if rp.MonthlyIncome == nil || rp.MonthlyIncome.Amount <= 0 {
			return false
		}
	}

	// Check required documents
	if rp.Documents.IdentityDocumentURL == nil || rp.Documents.IncomeProofURL == nil {
		return false
	}

	// Check references (at least one)
	if len(rp.References) == 0 {
		return false
	}

	return true
}

// CalculateIncomeToRentRatio calculates the ratio of income to proposed rent
func (rp *Renter) CalculateIncomeToRentRatio(monthlyRent domain.Money) float64 {
	if rp.MonthlyIncome == nil || rp.MonthlyIncome.Amount == 0 {
		return 0
	}

	return float64(rp.MonthlyIncome.Amount) / float64(monthlyRent.Amount)
}

// MeetsIncomeRequirement checks if renter meets minimum income requirement (typically 3x rent)
func (rp *Renter) MeetsIncomeRequirement(monthlyRent domain.Money, multiplier float64) bool {
	if multiplier <= 0 {
		multiplier = 3.0 // Default 3x requirement
	}

	ratio := rp.CalculateIncomeToRentRatio(monthlyRent)
	return ratio >= multiplier
}

// DisplayName returns the appropriate display name based on renter type
func (rp *Renter) DisplayName() string {
	if rp.RenterType.IsCompanyType() {
		if rp.CompanyName != nil {
			return *rp.CompanyName
		}
		return ""
	}
	// Individual renter
	firstName := ""
	lastName := ""
	if rp.FirstName != nil {
		firstName = *rp.FirstName
	}
	if rp.LastName != nil {
		lastName = *rp.LastName
	}
	return fmt.Sprintf("%s %s", firstName, lastName)
}

// GetFullName returns the renter's full name (alias for DisplayName)
func (rp *Renter) GetFullName() string {
	return rp.DisplayName()
}

// IsIndividual returns true if this renter is a natural person (an individual or a sole proprietor)
func (rp *Renter) IsIndividual() bool {
	return !rp.RenterType.IsCompanyType()
}

// IsCompany returns true if this is a company/legal entity renter
func (rp *Renter) IsCompany() bool {
	return rp.RenterType.IsCompanyType()
}

// GetYearsOfRentalHistory returns total years of rental experience
func (rp *Renter) GetYearsOfRentalHistory() int {
	if len(rp.RentalHistory) == 0 {
		return 0
	}

	var totalYears int
	for _, entry := range rp.RentalHistory {
		years := int(entry.EndDate.Sub(entry.StartDate).Hours() / (24 * 365))
		totalYears += years
	}

	return totalYears
}

// GetQualityScore returns the calculated quality score
func (rp *Renter) GetQualityScore() float64 {
	if rp.QualityScore == nil {
		rp.calculateQualityScore()
	}

	if rp.QualityScore == nil {
		return 0.0
	}

	return *rp.QualityScore
}

// Private methods

// calculateQualityScore computes a quality score based on various factors
func (rp *Renter) calculateQualityScore() {
	score := 0.0
	maxScore := 100.0

	// Basic information completeness (20 points)
	hasBasicInfo := rp.Email != "" && rp.Phone != ""
	if rp.RenterType.IsCompanyType() {
		hasBasicInfo = hasBasicInfo && rp.CompanyName != nil && *rp.CompanyName != ""
	} else {
		hasBasicInfo = hasBasicInfo && rp.FirstName != nil && *rp.FirstName != "" && rp.LastName != nil && *rp.LastName != ""
	}
	if hasBasicInfo {
		score += 20
	}

	// Verification status (20 points)
	if rp.IsVerified() {
		score += 20
	}

	// Employment information (15 points) - only for individuals
	if !rp.RenterType.IsCompanyType() {
		if rp.EmploymentInfo.EmployerName != "" && rp.EmploymentInfo.JobTitle != "" {
			score += 15
		}
	} else {
		// Companies get these points automatically
		score += 15
	}

	// Financial information (15 points) - only for individuals
	if !rp.RenterType.IsCompanyType() {
		if rp.MonthlyIncome != nil && rp.MonthlyIncome.Amount > 0 {
			score += 10
			if rp.CreditScore != nil && *rp.CreditScore >= 650 {
				score += 5
			}
		}
	} else {
		// Companies get these points if they have registration number
		if rp.RegistrationNumber != nil && *rp.RegistrationNumber != "" {
			score += 15
		} else {
			score += 10 // Partial credit for companies without registration
		}
	}

	// Document completeness (15 points)
	docCount := 0
	if rp.Documents.IdentityDocumentURL != nil {
		docCount++
	}
	if rp.Documents.IncomeProofURL != nil {
		docCount++
	}
	if rp.Documents.EmploymentLetterURL != nil {
		docCount++
	}
	score += float64(docCount) * 5

	// Rental history (10 points)
	if len(rp.RentalHistory) > 0 {
		score += 10
	}

	// References (5 points)
	if len(rp.References) > 0 {
		score += 5
	}

	// Normalize to 0-100 scale
	finalScore := (score / maxScore) * 100

	rp.QualityScore = &finalScore
	now := time.Now()
	rp.ScoreUpdatedAt = &now
}

// isValidStatusTransition validates status transitions
func (rp *Renter) isValidStatusTransition(from, to RenterStatus) bool {
	// Define valid transitions
	validTransitions := map[RenterStatus][]RenterStatus{
		// Upcoming: renter linked to a not-yet-activated lease. Activation derives
		// Active; a lease cancelled/terminated before activation derives Former.
		RenterStatusUpcoming:    {RenterStatusActive, RenterStatusFormer, RenterStatusInactive},
		RenterStatusActive:      {RenterStatusInactive, RenterStatusSuspended, RenterStatusBlacklisted, RenterStatusFormer},
		RenterStatusInactive:    {RenterStatusActive, RenterStatusSuspended, RenterStatusBlacklisted, RenterStatusFormer},
		RenterStatusSuspended:   {RenterStatusActive, RenterStatusInactive, RenterStatusBlacklisted},
		RenterStatusBlacklisted: {},                                         // No transitions allowed from blacklisted
		RenterStatusFormer:      {RenterStatusActive, RenterStatusInactive}, // Can reactivate former renters
	}

	allowedTransitions, exists := validTransitions[from]
	if !exists {
		return false
	}

	for _, allowed := range allowedTransitions {
		if allowed == to {
			return true
		}
	}

	return false
}

// Conversion helper functions
func convertEmergencyContact(contact interface{}) EmergencyContactInfo {
	// This would need proper type conversion based on actual prospect structure
	return EmergencyContactInfo{}
}

func convertEmploymentInfo(employment interface{}) EmploymentInfo {
	// This would need proper type conversion based on actual prospect structure
	return EmploymentInfo{}
}

func convertBankInfo(bank interface{}) BankInfo {
	// This would need proper type conversion based on actual prospect structure
	return BankInfo{}
}

func convertRentalHistory(history interface{}) []RentalHistoryEntry {
	// This would need proper type conversion based on actual prospect structure
	return []RentalHistoryEntry{}
}

func convertReferences(refs []Reference) []Reference {
	// Direct conversion as types match
	return refs
}

func convertDocuments(docs interface{}) RenterDocuments {
	// This would need proper type conversion based on actual prospect structure
	return RenterDocuments{}
}

func convertRentalPreferences(budgetRange interface{}, moveDate *time.Time) RentalPreferences {
	prefs := RentalPreferences{
		Currency:        "XOF",
		PreferredMoveIn: moveDate,
	}
	// Would need to extract max rent from budget range
	return prefs
}

// Helper functions
func timePtr(t time.Time) *time.Time {
	return &t
}

func stringPtr(s string) *string {
	return &s
}

// Private validation helpers (reused from tenant_profile)
func isValidEmail(email string) bool {
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	return emailRegex.MatchString(email)
}

// sanitizePhone strips formatting characters, keeping only digits and leading '+'.
func sanitizePhone(phone string) string {
	return strings.Map(func(r rune) rune {
		if r == '+' || (r >= '0' && r <= '9') {
			return r
		}
		return -1
	}, phone)
}

func isValidPhone(phone string) bool {
	cleaned := sanitizePhone(phone)
	// International phone number validation
	// Accepts:
	// - International format: +XXX followed by 8-12 digits (e.g., +221771234567, +2250708837777)
	// - Local format: 8-10 digits (e.g., 771234567)
	phoneRegex := regexp.MustCompile(`^\+[0-9]{10,15}$|^[0-9]{8,10}$`)
	return phoneRegex.MatchString(cleaned)
}

// Helper function for JSON scanning
func scanJSONValue(value interface{}, dest interface{}) error {
	if value == nil {
		return nil
	}

	switch s := value.(type) {
	case string:
		return json.Unmarshal([]byte(s), dest)
	case []byte:
		return json.Unmarshal(s, dest)
	default:
		return fmt.Errorf("cannot scan %T into JSON field", value)
	}
}

// Table name for GORM
func (Renter) TableName() string {
	return "rental.renters"
}

// SyncToColumns flattens the aggregate's value objects (MonthlyIncome,
// EmploymentInfo, BankInfo, EmergencyContact) into their individual persisted
// columns and keeps FullName/PhoneNumber in sync. It must be called before every
// insert/update by the persistence layer. (Formerly the GORM BeforeSave hook;
// now invoked explicitly by the pgx writer.)
func (rp *Renter) SyncToColumns() error {
	// Synchronize MonthlyIncome to database columns
	if rp.MonthlyIncome != nil {
		amount := DecimalInt64(rp.MonthlyIncome.Amount)
		rp.MonthlyIncomeAmount = &amount
		if rp.MonthlyIncome.Currency != "" {
			rp.MonthlyIncomeCurrency = rp.MonthlyIncome.Currency
		} else {
			rp.MonthlyIncomeCurrency = "XOF" // Default currency
		}
	} else {
		rp.MonthlyIncomeAmount = nil
		rp.MonthlyIncomeCurrency = "XOF"
	}

	// Synchronize EmploymentInfo to database columns
	rp.EmploymentStatus = rp.EmploymentInfo.EmploymentType
	rp.EmployerName = rp.EmploymentInfo.EmployerName
	rp.EmployerPhone = rp.EmploymentInfo.EmployerContact
	rp.JobTitle = rp.EmploymentInfo.JobTitle
	rp.EmployerAddress = rp.EmploymentInfo.EmployerAddress
	rp.YearsEmployed = rp.EmploymentInfo.YearsEmployed
	rp.IsCurrentJob = rp.EmploymentInfo.IsCurrentJob
	if !rp.EmploymentInfo.StartDate.IsZero() {
		rp.EmploymentStartDate = &rp.EmploymentInfo.StartDate
	}

	// Synchronize BankInfo to database columns
	rp.BankName = rp.BankInfo.BankName
	rp.AccountType = rp.BankInfo.AccountType
	rp.AccountExists = rp.BankInfo.AccountExists

	// Synchronize EmergencyContact to individual database columns
	// Only overwrite columns when the value object has non-empty values, so that
	// direct assignments to the individual fields (e.g. from CreateRenterProfile)
	// are not silently cleared.
	if rp.EmergencyContact.Name != "" {
		rp.EmergencyContactName = rp.EmergencyContact.Name
	}
	if rp.EmergencyContact.Phone != "" {
		rp.EmergencyContactPhone = rp.EmergencyContact.Phone
	}
	if rp.EmergencyContact.Relationship != "" {
		rp.EmergencyContactRelationship = rp.EmergencyContact.Relationship
	}

	// Ensure FullName and PhoneNumber are in sync
	rp.FullName = rp.DisplayName()
	rp.PhoneNumber = rp.Phone

	return nil
}

// HydrateFromColumns reconstructs the aggregate's computed value objects
// (MonthlyIncome, EmploymentInfo, BankInfo, EmergencyContact) and computed
// fields (FullName/PhoneNumber, default RenterType) from the individual
// persisted columns. It must be called after every read by the persistence
// layer. (Formerly the GORM AfterFind hook; now invoked explicitly by the pgx
// reader.)
func (rp *Renter) HydrateFromColumns() error {
	// Reconstruct MonthlyIncome from database columns
	if rp.MonthlyIncomeAmount != nil && *rp.MonthlyIncomeAmount != 0 {
		rp.MonthlyIncome = &domain.Money{
			Amount:   rp.MonthlyIncomeAmount.Int64(),
			Currency: rp.MonthlyIncomeCurrency,
		}
	}

	// Reconstruct EmploymentInfo from database columns
	rp.EmploymentInfo.EmploymentType = rp.EmploymentStatus
	rp.EmploymentInfo.EmployerName = rp.EmployerName
	rp.EmploymentInfo.EmployerContact = rp.EmployerPhone
	rp.EmploymentInfo.JobTitle = rp.JobTitle
	rp.EmploymentInfo.EmployerAddress = rp.EmployerAddress
	rp.EmploymentInfo.YearsEmployed = rp.YearsEmployed
	rp.EmploymentInfo.IsCurrentJob = rp.IsCurrentJob
	if rp.EmploymentStartDate != nil {
		rp.EmploymentInfo.StartDate = *rp.EmploymentStartDate
	}

	// Reconstruct BankInfo from database columns
	rp.BankInfo.BankName = rp.BankName
	rp.BankInfo.AccountType = rp.AccountType
	rp.BankInfo.AccountExists = rp.AccountExists

	// Reconstruct EmergencyContact from individual database columns
	rp.EmergencyContact.Name = rp.EmergencyContactName
	rp.EmergencyContact.Phone = rp.EmergencyContactPhone
	rp.EmergencyContact.Relationship = rp.EmergencyContactRelationship

	// Ensure computed fields are populated
	rp.FullName = rp.DisplayName()
	rp.PhoneNumber = rp.Phone

	// Default renter type if not set
	if rp.RenterType == "" {
		rp.RenterType = RenterTypeIndividual
	}

	return nil
}

// Validation for RenterStatus
func (rs RenterStatus) IsValid() bool {
	switch rs {
	case RenterStatusUpcoming, RenterStatusActive, RenterStatusInactive, RenterStatusSuspended,
		RenterStatusBlacklisted, RenterStatusFormer:
		return true
	}
	return false
}

func (rs RenterStatus) String() string {
	return string(rs)
}

// Database interface implementations for RenterStatus
func (rs *RenterStatus) Scan(value interface{}) error {
	if value == nil {
		*rs = RenterStatusActive
		return nil
	}

	switch s := value.(type) {
	case string:
		*rs = RenterStatus(s)
	case []byte:
		*rs = RenterStatus(s)
	default:
		return fmt.Errorf("cannot scan %T into RenterStatus", value)
	}

	if !rs.IsValid() {
		return fmt.Errorf("invalid RenterStatus: %s", string(*rs))
	}

	return nil
}

func (rs RenterStatus) Value() (driver.Value, error) {
	return string(rs), nil
}

// Database interface implementations for RenterType
func (rt *RenterType) Scan(value interface{}) error {
	if value == nil {
		*rt = RenterTypeIndividual
		return nil
	}

	switch s := value.(type) {
	case string:
		*rt = RenterType(s)
	case []byte:
		*rt = RenterType(s)
	default:
		return fmt.Errorf("cannot scan %T into RenterType", value)
	}

	if !rt.IsValid() {
		return fmt.Errorf("invalid RenterType: %s", string(*rt))
	}

	return nil
}

func (rt RenterType) Value() (driver.Value, error) {
	return string(rt), nil
}
