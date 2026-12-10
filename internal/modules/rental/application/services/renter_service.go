package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/modules/rental/infrastructure/repositories"
	tenantDomain "maagi/internal/modules/tenant/domain"
	"maagi/internal/shared/domain"
)

var (
	ErrRenterProfileNotFound           = errors.New("renter profile not found")
	ErrRenterProfileAlreadyExists      = errors.New("renter profile already exists")
	ErrInvalidRenterProfileData        = errors.New("invalid renter profile data")
	ErrUnauthorizedRenterProfileAccess = errors.New("unauthorized access to renter profile")
	ErrRenterProfileCannotBeDeleted    = errors.New("renter profile cannot be deleted")
	ErrRenterProfileAlreadyVerified    = errors.New("renter profile is already verified")
	ErrRenterProfileIncomplete         = errors.New("renter profile is incomplete")
	ErrInvalidVerificationTransition   = errors.New("invalid verification status transition")
	ErrDuplicateEmail                  = errors.New("email address already in use")
	ErrDuplicatePhone                  = errors.New("phone number already in use") // no longer returned: renters may share a phone
)

type RenterProfileService struct {
	renterRepo        rentalDomain.RenterProfileRepository
	tenantRepo        tenantDomain.TenantRepository
	renterCodeService *RenterCodeService

	// listEnrichmentRepo is optional (nil-safe): it powers the active_lease /
	// outstanding_balance / summary fields on ListRenterProfilesEnriched. When
	// not wired (e.g. service unit tests constructing the service directly),
	// ListRenterProfilesEnriched simply omits the enrichment fields.
	listEnrichmentRepo *repositories.RenterListEnrichmentRepository

	// quotaChecker enforces the tenant's subscription-plan renter count quota at
	// create. Optional / nil-safe — unset = not plan-gated.
	quotaChecker QuotaChecker
}

// QuotaChecker enforces the tenant's subscription-plan count quota. Driver-free
// port satisfied by an adapter over the shared EntitlementService (wired in
// bootstrap). Nil-safe at the call site.
type QuotaChecker interface {
	WithinQuota(ctx context.Context, tenantID domain.ID, quotaKey string, currentCount int64) (ok bool, err error)
}

// SetQuotaChecker wires the subscription-plan quota enforcer. Optional; nil-safe.
func (s *RenterProfileService) SetQuotaChecker(q QuotaChecker) {
	s.quotaChecker = q
}

// Request/Response DTOs
type CreateRenterProfileRequest struct {
	UserID *domain.ID `json:"user_id,omitempty"` // Optional: ID of the linked user account (nil for bulk imports)

	// Renter type (defaults to individual)
	RenterType string `json:"renter_type,omitempty"` // individual, company, association, government

	// Individual renter fields (required for individual type)
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`

	// Company renter fields (required for non-individual types)
	CompanyName        string `json:"company_name,omitempty"`
	RegistrationNumber string `json:"registration_number,omitempty"`
	ContactPersonName  string `json:"contact_person_name,omitempty"`

	// Salutation: title code (mr, mrs, miss, dr, me, pr) of the renter, or of the contact person for a company.
	Salutation string `json:"salutation,omitempty"`

	// Common fields
	Email          string     `json:"email" binding:"required,email"`
	Phone          string     `json:"phone" binding:"required"`
	SecondaryPhone string     `json:"secondary_phone,omitempty"`
	DateOfBirth    *time.Time `json:"date_of_birth,omitempty"`

	// Government ID fields
	IDType   string `json:"id_type,omitempty"`   // Government ID type (e.g. passport, national_id)
	IDNumber string `json:"id_number,omitempty"` // Government ID number

	// Employment fields
	EmployerName     string `json:"employer_name,omitempty"`     // Current employer name
	JobTitle         string `json:"job_title,omitempty"`         // Current job title
	EmploymentStatus string `json:"employment_status,omitempty"` // Employment status (e.g. employed, self_employed, unemployed)

	// Financial fields
	MonthlyIncome  int64  `json:"monthly_income,omitempty"`  // Monthly income amount (in smallest currency unit)
	IncomeCurrency string `json:"income_currency,omitempty"` // ISO 4217 currency code (e.g. XOF, USD, EUR)

	// Emergency contact fields
	EmergencyContactName         string `json:"emergency_contact_name,omitempty"`         // Emergency contact full name
	EmergencyContactPhone        string `json:"emergency_contact_phone,omitempty"`        // Emergency contact phone number
	EmergencyContactRelationship string `json:"emergency_contact_relationship,omitempty"` // Relationship to renter (e.g. spouse, parent, sibling)

	// BornUpcoming is an internal flag (not settable via the public API) set by
	// the unified New-Lease orchestrator's inline new_renter path: the renter is
	// being created for a lease that is not yet active, so it must be born
	// Upcoming rather than Active — RenterStatusEventHandler promotes it to
	// Active on rental.lease.activated. Mirrors the prospect-conversion path,
	// which already births Upcoming (see ProspectService.ConvertToRenter).
	// Standalone renter creation (POST /renters, no lease context) leaves this
	// false and keeps the pre-existing Active-on-create behaviour.
	BornUpcoming bool `json:"-"`
}

type UpdateRenterProfileRequest struct {
	// Renter type cannot be changed after creation

	// Individual renter fields
	FirstName *string `json:"first_name,omitempty"`
	LastName  *string `json:"last_name,omitempty"`

	// Company renter fields
	CompanyName        *string `json:"company_name,omitempty"`
	RegistrationNumber *string `json:"registration_number,omitempty"`
	ContactPersonName  *string `json:"contact_person_name,omitempty"`

	// Salutation: nil leaves it unchanged; "" clears it.
	Salutation *string `json:"salutation,omitempty"`

	// Common fields
	Email          *string    `json:"email,omitempty"`
	Phone          *string    `json:"phone,omitempty"`
	SecondaryPhone *string    `json:"secondary_phone,omitempty"`
	DateOfBirth    *time.Time `json:"date_of_birth,omitempty"`
}

// SalutationValid reports whether the salutation code is valid (or empty).
func (r CreateRenterProfileRequest) SalutationValid() bool {
	return domain.IsValidSalutationCode(r.Salutation)
}

// SalutationValid reports whether the provided salutation code is valid (or empty).
func (r UpdateRenterProfileRequest) SalutationValid() bool {
	return r.Salutation == nil || domain.IsValidSalutationCode(*r.Salutation)
}

type SetEmploymentInfoRequest struct {
	EmployerName    string    `json:"employer_name" binding:"required"`
	JobTitle        string    `json:"job_title" binding:"required"`
	EmploymentType  string    `json:"employment_type" binding:"required"` // full_time, part_time, contract, self_employed
	StartDate       time.Time `json:"start_date" binding:"required"`
	EmployerContact string    `json:"employer_contact"`
	EmployerAddress string    `json:"employer_address"`
	YearsEmployed   int       `json:"years_employed"`
	IsCurrentJob    bool      `json:"is_current_job"`
}

type SetFinancialInfoRequest struct {
	MonthlyIncome *domain.Money         `json:"monthly_income,omitempty"`
	CreditScore   *int                  `json:"credit_score,omitempty"`
	BankInfo      rentalDomain.BankInfo `json:"bank_info"`
}

type AddRentalHistoryRequest struct {
	PropertyAddress  string    `json:"property_address" binding:"required"`
	LandlordName     string    `json:"landlord_name" binding:"required"`
	LandlordContact  string    `json:"landlord_contact" binding:"required"`
	StartDate        time.Time `json:"start_date" binding:"required"`
	EndDate          time.Time `json:"end_date" binding:"required"`
	MonthlyRent      int64     `json:"monthly_rent" binding:"required"`
	Currency         string    `json:"currency" binding:"required"`
	ReasonForLeaving string    `json:"reason_for_leaving" binding:"required"`
	CanContact       bool      `json:"can_contact"`
}

type AddReferenceRequest struct {
	Name         string `json:"name" binding:"required"`
	Relationship string `json:"relationship" binding:"required"`
	Phone        string `json:"phone" binding:"required"`
	Email        string `json:"email,omitempty"`
	YearsKnown   int    `json:"years_known" binding:"required"`
}

type UploadDocumentRequest struct {
	DocumentType string `json:"document_type" binding:"required"` // identity, income_proof, employment_letter, etc.
	DocumentURL  string `json:"document_url" binding:"required"`
}

type VerifyRenterRequest struct {
	Notes string `json:"notes,omitempty"`
}

type RejectRenterRequest struct {
	Reason string `json:"reason" binding:"required"`
}

type SetRentalPreferencesRequest struct {
	MaxRent           int64      `json:"max_rent" binding:"required"`
	Currency          string     `json:"currency" binding:"required"`
	PreferredAreas    []string   `json:"preferred_areas"`
	PropertyTypes     []string   `json:"property_types,omitempty"`
	MinBedrooms       int        `json:"min_bedrooms"`
	MinBathrooms      int        `json:"min_bathrooms"`
	LeaseDuration     int        `json:"lease_duration,omitempty"`
	NumberOfOccupants int        `json:"number_of_occupants,omitempty"`
	PetFriendly       bool       `json:"pet_friendly"`
	PetDetails        string     `json:"pet_details,omitempty"`
	FurnishedRequired bool       `json:"furnished_required"`
	ParkingRequired   bool       `json:"parking_required"`
	PreferredMoveIn   *time.Time `json:"preferred_move_in,omitempty"`
}

type RenterProfileResponse struct {
	RenterProfile *rentalDomain.RenterProfile `json:"renter"`
}

type RenterProfilesResponse struct {
	RenterProfiles []*rentalDomain.RenterProfile `json:"renters"`
	Total          int64                         `json:"total"`
	Page           int                           `json:"page"`
	PageSize       int                           `json:"page_size"`
}

// EnrichedRenterListItem is a single GET /api/v1/renters list item: all of
// RenterProfile's fields (inlined via anonymous embedding) plus the
// list-only active_lease/outstanding_balance fields.
type EnrichedRenterListItem struct {
	*rentalDomain.RenterProfile
	// ActiveLease is the renter's most-recently-started active lease, or nil
	// if the renter currently has none.
	ActiveLease *RenterActiveLeaseView `json:"active_lease"`
	// OutstandingBalance sums the renter's positive per-lease balances across
	// all of their active leases; amount is 0 (never null) when nothing is owed.
	OutstandingBalance domain.Money `json:"outstanding_balance"`
}

// RenterActiveLeaseView is the wire shape of EnrichedRenterListItem.ActiveLease.
type RenterActiveLeaseView struct {
	LeaseID      string       `json:"lease_id"`
	PropertyName string       `json:"property_name"`
	UnitLabel    string       `json:"unit_label"`
	StartDate    time.Time    `json:"start_date"`
	EndDate      time.Time    `json:"end_date"`
	MonthlyRent  domain.Money `json:"monthly_rent"`
	// PaymentFrequency is the lease's effective billing cadence — rent is not
	// always monthly. One of: monthly | bimonthly | quarterly | quadrimonthly
	// | semi_annually | annually.
	PaymentFrequency string `json:"payment_frequency"`
	// AmountDueNextCycle = MonthlyRent × months-in-cycle for PaymentFrequency
	// (e.g. quarterly = MonthlyRent × 3) — what's actually due next, as
	// opposed to the flat monthly base rent above.
	AmountDueNextCycle domain.Money `json:"amount_due_next_cycle"`
}

// RenterListSummary is the GET /api/v1/renters response's tenant-wide
// "summary" object — computed across ALL of the tenant's renters/active
// leases, independent of the current page.
type RenterListSummary struct {
	TotalRenters           int64        `json:"total_renters"`
	ActiveRenters          int64        `json:"active_renters"`
	FormerRenters          int64        `json:"former_renters"`
	WithOutstanding        int64        `json:"with_outstanding"`
	TotalOutstanding       domain.Money `json:"total_outstanding"`
	TotalMonthlyRentActive domain.Money `json:"total_monthly_rent_active"`
}

// EnrichedRenterProfilesResponse is the literal wire contract returned by
// GET /api/v1/renters (see ListRenterProfilesEnriched / the handler): a page
// of renters (each carrying active_lease + outstanding_balance) plus a
// tenant-wide portfolio summary.
type EnrichedRenterProfilesResponse struct {
	RenterProfiles []*EnrichedRenterListItem `json:"renter_profiles"`
	Total          int64                     `json:"total"`
	Page           int                       `json:"page"`
	PageSize       int                       `json:"page_size"`
	Summary        RenterListSummary         `json:"summary"`
}

type TenantVerificationResponse struct {
	RenterProfile      *rentalDomain.RenterProfile `json:"renter"`
	IncomeQualified    bool                        `json:"income_qualified"`
	IncomeToRentRatio  float64                     `json:"income_to_rent_ratio"`
	RequiredDocuments  []string                    `json:"required_documents"`
	MissingDocuments   []string                    `json:"missing_documents"`
	YearsRentalHistory int                         `json:"years_rental_history"`
}

func NewRenterProfileService(
	renterRepo rentalDomain.RenterProfileRepository,
	tenantRepo tenantDomain.TenantRepository,
) *RenterProfileService {
	return &RenterProfileService{
		renterRepo: renterRepo,
		tenantRepo: tenantRepo,
	}
}

// getTenantCurrency returns the tenant's configured currency, falling back to "XOF".
func (s *RenterProfileService) getTenantCurrency(ctx context.Context, tenantID domain.ID) string {
	if s.tenantRepo != nil {
		if cur, err := s.tenantRepo.GetTenantCurrency(ctx, tenantID); err == nil && cur != "" {
			return cur
		}
	}
	return "XOF"
}

// SetRenterCodeService sets the renter code service for auto-generating codes
func (s *RenterProfileService) SetRenterCodeService(svc *RenterCodeService) {
	s.renterCodeService = svc
}

// SetListEnrichmentRepository wires the optional read-only repository backing
// ListRenterProfilesEnriched's active_lease/outstanding_balance/summary
// fields. Safe to leave unset.
func (s *RenterProfileService) SetListEnrichmentRepository(repo *repositories.RenterListEnrichmentRepository) {
	s.listEnrichmentRepo = repo
}

// CreateRenterProfile creates a new renter profile (individual or company)
func (s *RenterProfileService) CreateRenterProfile(ctx context.Context, req CreateRenterProfileRequest, tenantID, createdBy domain.ID) (*RenterProfileResponse, error) {
	var err error

	if !req.SalutationValid() {
		return nil, fmt.Errorf("%w: salutation", ErrInvalidRenterProfileData)
	}

	// Enforce the tenant's subscription-plan renter cap before creating. Nil-safe.
	if s.quotaChecker != nil {
		count, cErr := s.renterRepo.Count(ctx, tenantID)
		if cErr != nil {
			return nil, fmt.Errorf("failed to count renters for quota check: %w", cErr)
		}
		ok, qErr := s.quotaChecker.WithinQuota(ctx, tenantID, "renters", count)
		if qErr != nil {
			return nil, fmt.Errorf("failed to check renter quota: %w", qErr)
		}
		if !ok {
			return nil, rentalDomain.ErrRenterQuotaExceeded
		}
	}

	// Check if email is already in use (skip if email is empty - common in bulk imports)
	if req.Email != "" {
		existingByEmail, lookupErr := s.renterRepo.GetByEmail(ctx, req.Email, tenantID)
		if lookupErr == nil && existingByEmail != nil {
			return nil, ErrDuplicateEmail
		}
	}

	// A phone number may be shared (family members, a company's staff), so it
	// is not checked for uniqueness. Email stays unique.

	// Check if renter profile already exists for this user (only if user ID provided)
	if req.UserID != nil && !req.UserID.IsEmpty() {
		existingByUserID, lookupErr := s.renterRepo.GetByUserID(ctx, *req.UserID, tenantID)
		if lookupErr == nil && existingByUserID != nil {
			return nil, ErrRenterProfileAlreadyExists
		}
	}

	// Determine renter type (default to individual)
	renterType := rentalDomain.RenterType(req.RenterType)
	if renterType == "" {
		renterType = rentalDomain.RenterTypeIndividual
	}

	var profile *rentalDomain.Renter

	// Create based on renter type
	if renterType.IsCompanyType() {
		// Company renter
		var registrationNumber, contactPersonName *string
		if req.RegistrationNumber != "" {
			registrationNumber = &req.RegistrationNumber
		}
		if req.ContactPersonName != "" {
			contactPersonName = &req.ContactPersonName
		}

		profile, err = rentalDomain.NewCompanyRenter(
			req.UserID, // Can be nil for bulk imports
			renterType,
			req.CompanyName,
			registrationNumber,
			contactPersonName,
			req.Email,
			req.Phone,
			tenantID,
			createdBy,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to create company renter profile: %w", err)
		}

		// Set secondary phone if provided
		if req.SecondaryPhone != "" {
			profile.SecondaryPhone = req.SecondaryPhone
		}
	} else {
		// Individual renter
		profile, err = rentalDomain.NewRenter(
			req.UserID, // Can be nil for bulk imports
			req.FirstName,
			req.LastName,
			req.Email,
			req.Phone,
			tenantID,
			createdBy,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to create renter profile: %w", err)
		}

		// Set date of birth and secondary phone if provided
		if req.DateOfBirth != nil || req.SecondaryPhone != "" {
			if err := profile.UpdatePersonalInfo(
				req.FirstName,
				req.LastName,
				req.Email,
				req.Phone,
				req.SecondaryPhone,
				req.DateOfBirth,
				createdBy,
			); err != nil {
				return nil, fmt.Errorf("failed to set additional info: %w", err)
			}
		}
	}

	profile.Salutation = domain.SalutationPtr(req.Salutation)

	// Born Upcoming when created inline for a not-yet-active lease (unified
	// New-Lease new_renter path) — mirrors the prospect-conversion path.
	// Promotion to Active happens via RenterStatusEventHandler on
	// rental.lease.activated.
	if req.BornUpcoming {
		profile.Status = rentalDomain.RenterStatusUpcoming
		if n := len(profile.StatusHistory); n > 0 {
			profile.StatusHistory[n-1].ToStatus = rentalDomain.RenterStatusUpcoming
			profile.StatusHistory[n-1].Reason = "Created for a not-yet-active lease"
		}
	}

	// Map government ID fields
	if req.IDType != "" {
		profile.GovernmentIDType = req.IDType
	}
	if req.IDNumber != "" {
		profile.GovernmentID = req.IDNumber
	}

	// Map employment fields directly to the persisted columns via EmploymentInfo
	// (BeforeSave will sync EmploymentInfo -> individual DB columns)
	if req.EmployerName != "" {
		profile.EmploymentInfo.EmployerName = req.EmployerName
	}
	if req.JobTitle != "" {
		profile.EmploymentInfo.JobTitle = req.JobTitle
	}
	if req.EmploymentStatus != "" {
		profile.EmploymentInfo.EmploymentType = req.EmploymentStatus
	}

	// Map financial fields via MonthlyIncome value object
	// (BeforeSave will sync MonthlyIncome -> MonthlyIncomeAmount + MonthlyIncomeCurrency columns)
	if req.MonthlyIncome > 0 {
		currency := req.IncomeCurrency
		if currency == "" {
			currency = s.getTenantCurrency(ctx, tenantID)
		}
		profile.MonthlyIncome = &domain.Money{
			Amount:   req.MonthlyIncome,
			Currency: currency,
		}
	}

	// Map emergency contact fields to the individual DB columns
	if req.EmergencyContactName != "" {
		profile.EmergencyContactName = req.EmergencyContactName
	}
	if req.EmergencyContactPhone != "" {
		profile.EmergencyContactPhone = req.EmergencyContactPhone
	}
	if req.EmergencyContactRelationship != "" {
		profile.EmergencyContactRelationship = req.EmergencyContactRelationship
	}

	// Save the renter profile
	if err := s.renterRepo.Create(ctx, profile); err != nil {
		return nil, fmt.Errorf("failed to save renter profile: %w", err)
	}

	// Auto-generate renter code (non-fatal: profile is still valid without a code)
	if s.renterCodeService != nil && profile.RenterCode == nil {
		if code, codeErr := s.renterCodeService.GenerateRenterCode(ctx, tenantID); codeErr == nil {
			profile.RenterCode = &code
			_ = s.renterRepo.Update(ctx, profile) // Best-effort update
		}
	}

	return &RenterProfileResponse{RenterProfile: profile}, nil
}

// GetRenterProfile retrieves a renter profile by ID
func (s *RenterProfileService) GetRenterProfile(ctx context.Context, profileID, tenantID domain.ID) (*RenterProfileResponse, error) {
	profile, err := s.renterRepo.GetByIDWithTenant(ctx, profileID, tenantID)
	if err != nil {
		return nil, ErrRenterProfileNotFound
	}

	return &RenterProfileResponse{RenterProfile: profile}, nil
}

// GetRenterProfileEntity retrieves the raw renter profile entity by ID
// This is used by handlers that need direct entity access (e.g., for identity encryption)
func (s *RenterProfileService) GetRenterProfileEntity(ctx context.Context, profileID, tenantID domain.ID) (*rentalDomain.RenterProfile, error) {
	profile, err := s.renterRepo.GetByIDWithTenant(ctx, profileID, tenantID)
	if err != nil {
		return nil, ErrRenterProfileNotFound
	}
	return profile, nil
}

// SaveRenterProfileEntity saves a modified renter profile entity
// This is used by handlers that need to update the entity directly (e.g., after identity encryption)
func (s *RenterProfileService) SaveRenterProfileEntity(ctx context.Context, profile *rentalDomain.RenterProfile, tenantID domain.ID) error {
	// Ensure tenant ID matches
	if profile.TenantID != tenantID {
		return ErrRenterProfileNotFound
	}
	return s.renterRepo.Update(ctx, profile)
}

// GetRenterProfileByUserID retrieves a renter profile by user ID
func (s *RenterProfileService) GetRenterProfileByUserID(ctx context.Context, userID, tenantID domain.ID) (*RenterProfileResponse, error) {
	profile, err := s.renterRepo.GetByUserID(ctx, userID, tenantID)
	if err != nil {
		return nil, ErrRenterProfileNotFound
	}

	return &RenterProfileResponse{RenterProfile: profile}, nil
}

// GetRenterByCode retrieves a renter profile by renter code
func (s *RenterProfileService) GetRenterByCode(ctx context.Context, tenantID domain.ID, code string) (*rentalDomain.RenterProfile, error) {
	profile, err := s.renterRepo.GetByRenterCode(ctx, code, tenantID)
	if err != nil {
		return nil, ErrRenterProfileNotFound
	}
	return profile, nil
}

// UpdateRenterProfile updates basic renter profile information
func (s *RenterProfileService) UpdateRenterProfile(ctx context.Context, profileID domain.ID, req UpdateRenterProfileRequest, tenantID, updatedBy domain.ID) (*RenterProfileResponse, error) {
	profile, err := s.renterRepo.GetByIDWithTenant(ctx, profileID, tenantID)
	if err != nil {
		return nil, ErrRenterProfileNotFound
	}

	// Check if it's a company type renter
	if profile.RenterType.IsCompanyType() {
		// Update company-specific fields
		companyName := ""
		if profile.CompanyName != nil {
			companyName = *profile.CompanyName
		}
		if req.CompanyName != nil {
			companyName = *req.CompanyName
		}

		registrationNumber := profile.RegistrationNumber
		if req.RegistrationNumber != nil {
			registrationNumber = req.RegistrationNumber
		}

		contactPersonName := profile.ContactPersonName
		if req.ContactPersonName != nil {
			contactPersonName = req.ContactPersonName
		}

		email := profile.Email
		if req.Email != nil {
			if *req.Email != profile.Email {
				existingByEmail, err := s.renterRepo.GetByEmail(ctx, *req.Email, tenantID)
				if err == nil && existingByEmail != nil && existingByEmail.ID != profile.ID {
					return nil, ErrDuplicateEmail
				}
			}
			email = *req.Email
		}

		phone := profile.Phone
		if req.Phone != nil {
			phone = *req.Phone // may be shared with another renter
		}

		secondaryPhone := profile.SecondaryPhone
		if req.SecondaryPhone != nil {
			secondaryPhone = *req.SecondaryPhone
		}

		if err := profile.UpdateCompanyInfo(companyName, registrationNumber, contactPersonName, email, phone, secondaryPhone, updatedBy); err != nil {
			return nil, fmt.Errorf("failed to update company info: %w", err)
		}
	} else {
		// Individual renter - update personal info
		firstName := ""
		if profile.FirstName != nil {
			firstName = *profile.FirstName
		}
		if req.FirstName != nil {
			firstName = *req.FirstName
		}

		lastName := ""
		if profile.LastName != nil {
			lastName = *profile.LastName
		}
		if req.LastName != nil {
			lastName = *req.LastName
		}

		email := profile.Email
		if req.Email != nil {
			if *req.Email != profile.Email {
				existingByEmail, err := s.renterRepo.GetByEmail(ctx, *req.Email, tenantID)
				if err == nil && existingByEmail != nil && existingByEmail.ID != profile.ID {
					return nil, ErrDuplicateEmail
				}
			}
			email = *req.Email
		}

		phone := profile.Phone
		if req.Phone != nil {
			phone = *req.Phone // may be shared with another renter
		}

		secondaryPhone := profile.SecondaryPhone
		if req.SecondaryPhone != nil {
			secondaryPhone = *req.SecondaryPhone
		}

		dateOfBirth := profile.DateOfBirth
		if req.DateOfBirth != nil {
			dateOfBirth = req.DateOfBirth
		}

		if err := profile.UpdatePersonalInfo(firstName, lastName, email, phone, secondaryPhone, dateOfBirth, updatedBy); err != nil {
			return nil, fmt.Errorf("failed to update personal info: %w", err)
		}
	}

	if req.Salutation != nil {
		profile.Salutation = domain.SalutationPtr(*req.Salutation)
	}

	// Save updates
	if err := s.renterRepo.Update(ctx, profile); err != nil {
		return nil, fmt.Errorf("failed to update renter profile: %w", err)
	}

	return &RenterProfileResponse{RenterProfile: profile}, nil
}

// SetSalutation updates only the renter's salutation code (used by imports that
// re-run over existing renters). An empty code is ignored; a code equal to the
// stored one is a no-op.
func (s *RenterProfileService) SetSalutation(ctx context.Context, profileID domain.ID, salutation string, tenantID, updatedBy domain.ID) error {
	if salutation == "" {
		return nil
	}
	if !domain.IsValidSalutationCode(salutation) {
		return fmt.Errorf("%w: salutation", ErrInvalidRenterProfileData)
	}
	profile, err := s.renterRepo.GetByIDWithTenant(ctx, profileID, tenantID)
	if err != nil {
		return ErrRenterProfileNotFound
	}
	if profile.Salutation != nil && *profile.Salutation == salutation {
		return nil
	}
	profile.Salutation = &salutation
	profile.UpdatedBy = updatedBy
	if err := s.renterRepo.Update(ctx, profile); err != nil {
		return fmt.Errorf("failed to update renter salutation: %w", err)
	}
	return nil
}

// SetEmploymentInfo updates employment information
func (s *RenterProfileService) SetEmploymentInfo(ctx context.Context, profileID domain.ID, req SetEmploymentInfoRequest, tenantID, updatedBy domain.ID) (*RenterProfileResponse, error) {
	profile, err := s.renterRepo.GetByIDWithTenant(ctx, profileID, tenantID)
	if err != nil {
		return nil, ErrRenterProfileNotFound
	}

	employmentInfo := rentalDomain.EmploymentInfo{
		EmployerName:    req.EmployerName,
		JobTitle:        req.JobTitle,
		EmploymentType:  req.EmploymentType,
		StartDate:       req.StartDate,
		EmployerContact: req.EmployerContact,
		EmployerAddress: req.EmployerAddress,
		YearsEmployed:   req.YearsEmployed,
		IsCurrentJob:    req.IsCurrentJob,
	}

	if err := profile.SetEmploymentInfo(employmentInfo, updatedBy); err != nil {
		return nil, fmt.Errorf("failed to set employment info: %w", err)
	}

	// Save updates
	if err := s.renterRepo.Update(ctx, profile); err != nil {
		return nil, fmt.Errorf("failed to update renter profile: %w", err)
	}

	return &RenterProfileResponse{RenterProfile: profile}, nil
}

// SetFinancialInfo updates financial information
func (s *RenterProfileService) SetFinancialInfo(ctx context.Context, profileID domain.ID, req SetFinancialInfoRequest, tenantID, updatedBy domain.ID) (*RenterProfileResponse, error) {
	profile, err := s.renterRepo.GetByIDWithTenant(ctx, profileID, tenantID)
	if err != nil {
		return nil, ErrRenterProfileNotFound
	}

	if err := profile.SetFinancialInfo(req.MonthlyIncome, req.CreditScore, req.BankInfo, updatedBy); err != nil {
		return nil, fmt.Errorf("failed to set financial info: %w", err)
	}

	// Save updates
	if err := s.renterRepo.Update(ctx, profile); err != nil {
		return nil, fmt.Errorf("failed to update renter profile: %w", err)
	}

	return &RenterProfileResponse{RenterProfile: profile}, nil
}

// AddRentalHistory adds a rental history entry
func (s *RenterProfileService) AddRentalHistory(ctx context.Context, profileID domain.ID, req AddRentalHistoryRequest, tenantID, updatedBy domain.ID) (*RenterProfileResponse, error) {
	profile, err := s.renterRepo.GetByIDWithTenant(ctx, profileID, tenantID)
	if err != nil {
		return nil, ErrRenterProfileNotFound
	}

	entry := rentalDomain.RentalHistoryEntry{
		PropertyAddress:  req.PropertyAddress,
		LandlordName:     req.LandlordName,
		LandlordContact:  req.LandlordContact,
		StartDate:        req.StartDate,
		EndDate:          req.EndDate,
		MonthlyRent:      req.MonthlyRent,
		Currency:         req.Currency,
		ReasonForLeaving: req.ReasonForLeaving,
		CanContact:       req.CanContact,
	}

	if err := profile.AddRentalHistory(entry, updatedBy); err != nil {
		return nil, fmt.Errorf("failed to add rental history: %w", err)
	}

	// Save updates
	if err := s.renterRepo.Update(ctx, profile); err != nil {
		return nil, fmt.Errorf("failed to update renter profile: %w", err)
	}

	return &RenterProfileResponse{RenterProfile: profile}, nil
}

// AddReference adds a character reference
func (s *RenterProfileService) AddReference(ctx context.Context, profileID domain.ID, req AddReferenceRequest, tenantID, updatedBy domain.ID) (*RenterProfileResponse, error) {
	profile, err := s.renterRepo.GetByIDWithTenant(ctx, profileID, tenantID)
	if err != nil {
		return nil, ErrRenterProfileNotFound
	}

	reference := rentalDomain.Reference{
		Name:         req.Name,
		Relationship: req.Relationship,
		Phone:        req.Phone,
		Email:        req.Email,
		YearsKnown:   req.YearsKnown,
	}

	if err := profile.AddReference(reference, updatedBy); err != nil {
		return nil, fmt.Errorf("failed to add reference: %w", err)
	}

	// Save updates
	if err := s.renterRepo.Update(ctx, profile); err != nil {
		return nil, fmt.Errorf("failed to update renter profile: %w", err)
	}

	return &RenterProfileResponse{RenterProfile: profile}, nil
}

// UploadDocument uploads a document for the renter profile
func (s *RenterProfileService) UploadDocument(ctx context.Context, profileID domain.ID, req UploadDocumentRequest, tenantID, updatedBy domain.ID) (*RenterProfileResponse, error) {
	profile, err := s.renterRepo.GetByIDWithTenant(ctx, profileID, tenantID)
	if err != nil {
		return nil, ErrRenterProfileNotFound
	}

	if err := profile.UploadDocument(req.DocumentType, req.DocumentURL, updatedBy); err != nil {
		return nil, fmt.Errorf("failed to upload document: %w", err)
	}

	// Save updates
	if err := s.renterRepo.Update(ctx, profile); err != nil {
		return nil, fmt.Errorf("failed to update renter profile: %w", err)
	}

	return &RenterProfileResponse{RenterProfile: profile}, nil
}

// VerifyTenant marks a renter profile as verified
func (s *RenterProfileService) VerifyRenter(ctx context.Context, profileID domain.ID, req VerifyRenterRequest, tenantID, verifiedBy domain.ID) (*RenterProfileResponse, error) {
	profile, err := s.renterRepo.GetByIDWithTenant(ctx, profileID, tenantID)
	if err != nil {
		return nil, ErrRenterProfileNotFound
	}

	if err := profile.Verify(verifiedBy, req.Notes); err != nil {
		return nil, fmt.Errorf("failed to verify tenant: %w", err)
	}

	// Save updates
	if err := s.renterRepo.Update(ctx, profile); err != nil {
		return nil, fmt.Errorf("failed to update renter profile: %w", err)
	}

	return &RenterProfileResponse{RenterProfile: profile}, nil
}

// RejectTenant marks a renter profile as rejected
func (s *RenterProfileService) RejectRenter(ctx context.Context, profileID domain.ID, req RejectRenterRequest, tenantID, rejectedBy domain.ID) (*RenterProfileResponse, error) {
	profile, err := s.renterRepo.GetByIDWithTenant(ctx, profileID, tenantID)
	if err != nil {
		return nil, ErrRenterProfileNotFound
	}

	if err := profile.Reject(rejectedBy, req.Reason); err != nil {
		return nil, fmt.Errorf("failed to reject tenant: %w", err)
	}

	// Save updates
	if err := s.renterRepo.Update(ctx, profile); err != nil {
		return nil, fmt.Errorf("failed to update renter profile: %w", err)
	}

	return &RenterProfileResponse{RenterProfile: profile}, nil
}

// SetRentalPreferences updates rental preferences
func (s *RenterProfileService) SetRentalPreferences(ctx context.Context, profileID domain.ID, req SetRentalPreferencesRequest, tenantID, updatedBy domain.ID) (*RenterProfileResponse, error) {
	profile, err := s.renterRepo.GetByIDWithTenant(ctx, profileID, tenantID)
	if err != nil {
		return nil, ErrRenterProfileNotFound
	}

	preferences := rentalDomain.RentalPreferences{
		MaxRent:           req.MaxRent,
		Currency:          req.Currency,
		PreferredAreas:    req.PreferredAreas,
		PropertyTypes:     req.PropertyTypes,
		MinBedrooms:       req.MinBedrooms,
		MinBathrooms:      req.MinBathrooms,
		LeaseDuration:     req.LeaseDuration,
		NumberOfOccupants: req.NumberOfOccupants,
		PetFriendly:       req.PetFriendly,
		PetDetails:        req.PetDetails,
		FurnishedRequired: req.FurnishedRequired,
		ParkingRequired:   req.ParkingRequired,
		PreferredMoveIn:   req.PreferredMoveIn,
	}

	profile.RentalPreferences = preferences
	profile.UpdatedBy = updatedBy
	profile.UpdatedAt = time.Now()

	// Save updates
	if err := s.renterRepo.Update(ctx, profile); err != nil {
		return nil, fmt.Errorf("failed to update renter profile: %w", err)
	}

	return &RenterProfileResponse{RenterProfile: profile}, nil
}

// ListRenterProfiles lists renter profiles with pagination and optional filters
func (s *RenterProfileService) ListRenterProfiles(ctx context.Context, tenantID domain.ID, page, pageSize int, filters ...*rentalDomain.RenterListFilters) (*RenterProfilesResponse, error) {
	offset := (page - 1) * pageSize

	var filter *rentalDomain.RenterListFilters
	if len(filters) > 0 {
		filter = filters[0]
	}

	// Use filtered variants when filters are provided
	hasFilters := filter != nil && (filter.Search != "" || filter.Status != "" || filter.Type != "" || filter.VerificationStatus != "" || filter.IDVerificationStatus != "")

	var profiles []*rentalDomain.RenterProfile
	var total int64
	var err error

	if hasFilters {
		profiles, err = s.renterRepo.ListWithFilters(ctx, tenantID, filter, offset, pageSize)
		if err != nil {
			return nil, fmt.Errorf("failed to list renter profiles: %w", err)
		}
		total, err = s.renterRepo.CountWithFilters(ctx, tenantID, filter)
		if err != nil {
			return nil, fmt.Errorf("failed to count renter profiles: %w", err)
		}
	} else {
		profiles, err = s.renterRepo.List(ctx, tenantID, offset, pageSize)
		if err != nil {
			return nil, fmt.Errorf("failed to list renter profiles: %w", err)
		}
		total, err = s.renterRepo.Count(ctx, tenantID)
		if err != nil {
			return nil, fmt.Errorf("failed to count renter profiles: %w", err)
		}
	}

	return &RenterProfilesResponse{
		RenterProfiles: profiles,
		Total:          total,
		Page:           page,
		PageSize:       pageSize,
	}, nil
}

// ListRenterProfilesEnriched lists renter profiles (same pagination/filtering
// as ListRenterProfiles) and additionally populates, for the current page
// only, each renter's active_lease + outstanding_balance, plus a tenant-wide
// portfolio summary for KPI cards. Backs GET /api/v1/renters.
//
// The enrichment repository is optional (nil-safe): if it isn't wired
// (SetListEnrichmentRepository), the response still returns every renter with
// active_lease=nil and outstanding_balance=0, and a zero-valued summary.
func (s *RenterProfileService) ListRenterProfilesEnriched(ctx context.Context, tenantID domain.ID, page, pageSize int, filters ...*rentalDomain.RenterListFilters) (*EnrichedRenterProfilesResponse, error) {
	base, err := s.ListRenterProfiles(ctx, tenantID, page, pageSize, filters...)
	if err != nil {
		return nil, err
	}

	currency := s.getTenantCurrency(ctx, tenantID)

	balances := map[domain.ID]repositories.RenterBalanceInfo{}
	if s.listEnrichmentRepo != nil && len(base.RenterProfiles) > 0 {
		renterIDs := make([]domain.ID, len(base.RenterProfiles))
		for i, p := range base.RenterProfiles {
			renterIDs[i] = p.ID
		}
		balances, err = s.listEnrichmentRepo.GetRenterBalances(ctx, tenantID, renterIDs)
		if err != nil {
			return nil, fmt.Errorf("failed to load renter balances: %w", err)
		}
	}

	items := make([]*EnrichedRenterListItem, 0, len(base.RenterProfiles))
	for _, profile := range base.RenterProfiles {
		item := &EnrichedRenterListItem{
			RenterProfile:      profile,
			OutstandingBalance: domain.Money{Amount: 0, Currency: currency},
		}
		if info, ok := balances[profile.ID]; ok {
			item.OutstandingBalance.Amount = info.Outstanding
			if info.ActiveLease != nil {
				item.ActiveLease = &RenterActiveLeaseView{
					LeaseID:            info.ActiveLease.LeaseID.String(),
					PropertyName:       info.ActiveLease.PropertyName,
					UnitLabel:          info.ActiveLease.UnitLabel,
					StartDate:          info.ActiveLease.StartDate.UTC(),
					EndDate:            info.ActiveLease.EndDate.UTC(),
					MonthlyRent:        info.ActiveLease.MonthlyRent,
					PaymentFrequency:   string(info.ActiveLease.PaymentFrequency),
					AmountDueNextCycle: info.ActiveLease.AmountDueNextCycle,
				}
			}
		}
		items = append(items, item)
	}

	summary := RenterListSummary{
		TotalOutstanding:       domain.Money{Amount: 0, Currency: currency},
		TotalMonthlyRentActive: domain.Money{Amount: 0, Currency: currency},
	}
	if s.listEnrichmentRepo != nil {
		portfolio, err := s.listEnrichmentRepo.GetPortfolioSummary(ctx, tenantID)
		if err != nil {
			return nil, fmt.Errorf("failed to load renter portfolio summary: %w", err)
		}
		summary = RenterListSummary{
			TotalRenters:           portfolio.TotalRenters,
			ActiveRenters:          portfolio.ActiveRenters,
			FormerRenters:          portfolio.FormerRenters,
			WithOutstanding:        portfolio.WithOutstanding,
			TotalOutstanding:       domain.Money{Amount: portfolio.TotalOutstanding, Currency: currency},
			TotalMonthlyRentActive: domain.Money{Amount: portfolio.TotalMonthlyRentActive, Currency: currency},
		}
	} else {
		summary.TotalRenters = base.Total
	}

	return &EnrichedRenterProfilesResponse{
		RenterProfiles: items,
		Total:          base.Total,
		Page:           base.Page,
		PageSize:       base.PageSize,
		Summary:        summary,
	}, nil
}

// GetPendingVerification retrieves renter profiles pending verification
func (s *RenterProfileService) GetPendingVerification(ctx context.Context, tenantID domain.ID) (*RenterProfilesResponse, error) {
	profiles, err := s.renterRepo.FindPendingVerification(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get pending verification profiles: %w", err)
	}

	return &RenterProfilesResponse{
		RenterProfiles: profiles,
		Total:          int64(len(profiles)),
	}, nil
}

// GetVerifiedTenants retrieves verified renter profiles
func (s *RenterProfileService) GetVerifiedTenants(ctx context.Context, tenantID domain.ID) (*RenterProfilesResponse, error) {
	profiles, err := s.renterRepo.FindVerified(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get verified renter profiles: %w", err)
	}

	return &RenterProfilesResponse{
		RenterProfiles: profiles,
		Total:          int64(len(profiles)),
	}, nil
}

// SearchRenterProfiles searches renter profiles based on criteria
func (s *RenterProfileService) SearchRenterProfiles(ctx context.Context, criteria rentalDomain.RenterSearchCriteria) (*RenterProfilesResponse, error) {
	profiles, err := s.renterRepo.Search(ctx, criteria)
	if err != nil {
		return nil, fmt.Errorf("failed to search renter profiles: %w", err)
	}

	return &RenterProfilesResponse{
		RenterProfiles: profiles,
		Total:          int64(len(profiles)),
	}, nil
}

// SearchRenterProfilesByPhone returns the agency's renter profiles with this phone.
func (s *RenterProfileService) SearchRenterProfilesByPhone(ctx context.Context, tenantID domain.ID, phone string) (*RenterProfilesResponse, error) {
	return s.SearchRenterProfiles(ctx, rentalDomain.RenterSearchCriteria{TenantID: tenantID, Phone: &phone})
}

// SearchRenterProfilesByEmail returns the agency's renter profiles with this email.
func (s *RenterProfileService) SearchRenterProfilesByEmail(ctx context.Context, tenantID domain.ID, email string) (*RenterProfilesResponse, error) {
	return s.SearchRenterProfiles(ctx, rentalDomain.RenterSearchCriteria{TenantID: tenantID, Email: &email})
}

// VerifyTenantForLease verifies if a tenant is qualified for a specific lease
func (s *RenterProfileService) VerifyTenantForLease(ctx context.Context, profileID, tenantID domain.ID, monthlyRent domain.Money) (*TenantVerificationResponse, error) {
	profile, err := s.renterRepo.GetByIDWithTenant(ctx, profileID, tenantID)
	if err != nil {
		return nil, ErrRenterProfileNotFound
	}

	// Calculate income qualification
	incomeRatio := profile.CalculateIncomeToRentRatio(monthlyRent)
	incomeQualified := profile.MeetsIncomeRequirement(monthlyRent, 3.0) // 3x income requirement

	// Define required documents
	requiredDocuments := []string{
		"identity_document",
		"income_proof",
		"employment_letter",
		"bank_statement",
	}

	// Check missing documents
	missingDocuments := []string{}
	if profile.Documents.IdentityDocumentURL == nil {
		missingDocuments = append(missingDocuments, "identity_document")
	}
	if profile.Documents.IncomeProofURL == nil {
		missingDocuments = append(missingDocuments, "income_proof")
	}
	if profile.Documents.EmploymentLetterURL == nil {
		missingDocuments = append(missingDocuments, "employment_letter")
	}
	if profile.Documents.BankStatementURL == nil {
		missingDocuments = append(missingDocuments, "bank_statement")
	}

	return &TenantVerificationResponse{
		RenterProfile:      profile,
		IncomeQualified:    incomeQualified,
		IncomeToRentRatio:  incomeRatio,
		RequiredDocuments:  requiredDocuments,
		MissingDocuments:   missingDocuments,
		YearsRentalHistory: profile.GetYearsOfRentalHistory(),
	}, nil
}

// DeleteRenterProfile deletes a renter profile (soft delete)
func (s *RenterProfileService) DeleteRenterProfile(ctx context.Context, profileID, tenantID domain.ID) error {
	_, err := s.renterRepo.GetByIDWithTenant(ctx, profileID, tenantID)
	if err != nil {
		return ErrRenterProfileNotFound
	}

	// Check if tenant has active leases - if so, cannot delete
	// This would require checking with the lease repository
	// For now, we'll allow deletion but this should be enhanced

	return s.renterRepo.Delete(ctx, profileID)
}
