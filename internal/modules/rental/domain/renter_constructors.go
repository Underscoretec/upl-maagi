package domain

import (
	"fmt"
	"time"

	"maagi/internal/shared/domain"
)

// NewRenter creates a new individual renter
// userID is optional - pass nil for renters without portal access (e.g., bulk imports)
func NewRenter(
	userID *domain.ID,
	firstName, lastName, email, phone string,
	tenantOrgID domain.ID,
	createdBy domain.ID,
) (*Renter, error) {

	if firstName == "" {
		return nil, domain.NewDomainError("NAME_REQUIRED", "first name is required")
	}

	if lastName == "" {
		return nil, domain.NewDomainError("NAME_REQUIRED", "last name is required")
	}

	if !isValidEmail(email) {
		return nil, domain.NewDomainError("INVALID_EMAIL", "invalid email format")
	}

	phone = sanitizePhone(phone)
	if !isValidPhone(phone) {
		return nil, domain.NewDomainError("INVALID_PHONE", "invalid phone format")
	}

	// Determine invitation status based on whether user is linked
	invitationStatus := "none"
	if userID != nil && !userID.IsEmpty() {
		invitationStatus = "accepted" // User already linked means invitation is effectively accepted
	}

	profile := &Renter{
		AggregateRoot:         domain.NewAggregateRoot(domain.ID{}, tenantOrgID, createdBy),
		UserID:                userID,
		InvitationStatus:      invitationStatus,
		RenterType:            RenterTypeIndividual,
		FirstName:             &firstName,
		LastName:              &lastName,
		FullName:              fmt.Sprintf("%s %s", firstName, lastName),
		Email:                 email,
		Phone:                 phone,
		PhoneNumber:           phone, // Set both for compatibility
		VerificationStatus:    VerificationStatusPending,
		Status:                RenterStatusActive,
		EmergencyContact:      EmergencyContactInfo{},
		EmploymentInfo:        EmploymentInfo{},
		BankInfo:              BankInfo{},
		RentalHistory:         []RentalHistoryEntry{},
		References:            []Reference{},
		Documents:             RenterDocuments{},
		RentalPreferences:     RentalPreferences{Currency: "XOF"},
		StatusHistory:         StatusHistoryList{},
		BackgroundCheckStatus: "pending",
		ConvertedFromProspect: false,
		CreatedBy:             createdBy,
		UpdatedBy:             createdBy,
	}

	// Add initial status change
	profile.StatusHistory = StatusHistoryList{
		{
			FromStatus: "",
			ToStatus:   RenterStatusActive,
			Reason:     "Initial profile creation",
			ChangedAt:  time.Now(),
			ChangedBy:  createdBy,
		},
	}

	return profile, nil
}

// NewRenterWithUser creates a new individual renter with a linked user account
// This is a convenience wrapper for backwards compatibility
func NewRenterWithUser(
	userID domain.ID,
	firstName, lastName, email, phone string,
	tenantOrgID domain.ID,
	createdBy domain.ID,
) (*Renter, error) {
	if userID.IsEmpty() {
		return nil, fmt.Errorf("user ID is required")
	}
	return NewRenter(&userID, firstName, lastName, email, phone, tenantOrgID, createdBy)
}

// NewCompanyRenter creates a new company/legal entity renter
// userID is optional - pass nil for renters without portal access (e.g., bulk imports)
func NewCompanyRenter(
	userID *domain.ID,
	renterType RenterType,
	companyName string,
	registrationNumber, contactPersonName *string,
	email, phone string,
	tenantOrgID domain.ID,
	createdBy domain.ID,
) (*Renter, error) {

	if !renterType.IsCompanyType() {
		return nil, domain.NewDomainError("INVALID_RENTER_TYPE", "renter type must be company, association, or government")
	}

	if companyName == "" {
		return nil, domain.NewDomainError("NAME_REQUIRED", fmt.Sprintf("company name is required for %s renters", renterType))
	}

	if !isValidEmail(email) {
		return nil, domain.NewDomainError("INVALID_EMAIL", "invalid email format")
	}

	if !isValidPhone(phone) {
		return nil, domain.NewDomainError("INVALID_PHONE", "invalid phone format")
	}

	// Determine invitation status based on whether user is linked
	invitationStatus := "none"
	if userID != nil && !userID.IsEmpty() {
		invitationStatus = "accepted"
	}

	profile := &Renter{
		AggregateRoot:         domain.NewAggregateRoot(domain.ID{}, tenantOrgID, createdBy),
		UserID:                userID,
		InvitationStatus:      invitationStatus,
		RenterType:            renterType,
		CompanyName:           &companyName,
		RegistrationNumber:    registrationNumber,
		ContactPersonName:     contactPersonName,
		FullName:              companyName,
		Email:                 email,
		Phone:                 phone,
		PhoneNumber:           phone,
		VerificationStatus:    VerificationStatusPending,
		Status:                RenterStatusActive,
		EmergencyContact:      EmergencyContactInfo{},
		EmploymentInfo:        EmploymentInfo{},
		BankInfo:              BankInfo{},
		RentalHistory:         []RentalHistoryEntry{},
		References:            []Reference{},
		Documents:             RenterDocuments{},
		RentalPreferences:     RentalPreferences{Currency: "XOF"},
		StatusHistory:         StatusHistoryList{},
		BackgroundCheckStatus: "pending",
		ConvertedFromProspect: false,
		CreatedBy:             createdBy,
		UpdatedBy:             createdBy,
	}

	// Add initial status change
	profile.StatusHistory = StatusHistoryList{
		{
			FromStatus: "",
			ToStatus:   RenterStatusActive,
			Reason:     "Initial profile creation",
			ChangedAt:  time.Now(),
			ChangedBy:  createdBy,
		},
	}

	return profile, nil
}

// NewCompanyRenterWithUser creates a new company renter with a linked user account
// This is a convenience wrapper for backwards compatibility
func NewCompanyRenterWithUser(
	userID domain.ID,
	renterType RenterType,
	companyName string,
	registrationNumber, contactPersonName *string,
	email, phone string,
	tenantOrgID domain.ID,
	createdBy domain.ID,
) (*Renter, error) {
	if userID.IsEmpty() {
		return nil, fmt.Errorf("user ID is required")
	}
	return NewCompanyRenter(&userID, renterType, companyName, registrationNumber, contactPersonName, email, phone, tenantOrgID, createdBy)
}

// NewRenterFromProspect creates a new renter from an approved prospect
func NewRenterFromProspect(
	prospect *Prospect,
	userID domain.ID,
	createdBy domain.ID,
	conversionNotes string,
) (*Renter, error) {

	if prospect.Status != ProspectStatusApproved {
		return nil, fmt.Errorf("can only convert approved prospects to renters")
	}

	// Convert userID to pointer - prospects always have a user account
	var userIDPtr *domain.ID
	invitationStatus := "none"
	if !userID.IsEmpty() {
		userIDPtr = &userID
		invitationStatus = "accepted" // User already linked
	}

	firstName := prospect.FirstName
	lastName := prospect.LastName
	profile := &Renter{
		AggregateRoot:         domain.NewAggregateRoot(domain.ID{}, prospect.TenantID, createdBy),
		ProspectID:            &prospect.ID,
		UserID:                userIDPtr,
		InvitationStatus:      invitationStatus,
		RenterType:            RenterTypeIndividual,
		Salutation:            prospect.Salutation,
		FirstName:             &firstName,
		LastName:              &lastName,
		FullName:              fmt.Sprintf("%s %s", prospect.FirstName, prospect.LastName),
		Email:                 prospect.Email,
		Phone:                 prospect.PhoneNumber,
		PhoneNumber:           prospect.PhoneNumber,
		DateOfBirth:           prospect.PersonalInfo.DateOfBirth,
		EmergencyContact:      convertEmergencyContact(prospect.PersonalInfo.EmergencyContact),
		EmploymentInfo:        convertEmploymentInfo(prospect.EmploymentInfo),
		MonthlyIncome:         prospect.EmploymentInfo.MonthlyIncome,
		BankInfo:              BankInfo{},             // Initialize empty bank info
		RentalHistory:         []RentalHistoryEntry{}, // Initialize empty rental history
		References:            convertReferences(prospect.References),
		Documents:             convertDocuments(prospect.Documents),
		RentalPreferences:     convertRentalPreferences(prospect.BudgetRange, prospect.DesiredMoveDate),
		VerificationStatus:    VerificationStatusVerified, // Auto-verify from approved prospect
		Status:                RenterStatusActive,
		ConvertedFromProspect: true,
		ConversionDate:        timePtr(time.Now()),
		ConversionNotes:       stringPtr(conversionNotes),
		BackgroundCheckStatus: "passed", // Assume passed from prospect approval
		CreatedBy:             createdBy,
		UpdatedBy:             createdBy,
	}

	// Set verification timestamp
	now := time.Now()
	profile.VerifiedAt = &now

	// Add initial status change
	profile.StatusHistory = StatusHistoryList{
		{
			FromStatus: "",
			ToStatus:   RenterStatusActive,
			Reason:     "Converted from approved prospect",
			ChangedAt:  now,
			ChangedBy:  createdBy,
			Notes:      stringPtr(fmt.Sprintf("Converted from prospect %s", prospect.ID.String())),
		},
	}

	// Calculate initial quality score
	profile.calculateQualityScore()

	return profile, nil
}
