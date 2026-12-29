package services

import (
	"time"

	"maagi/internal/shared/domain"
)

// renter_service_requests.go — the requests that create and update a renter profile.

type CreateRenterProfileRequest struct {
	UserID *domain.ID `json:"user_id,omitempty"` // Optional: ID of the linked user account (nil for bulk imports)

	// Renter type (defaults to individual)
	RenterType string `json:"renter_type,omitempty"` // a party category (shared domain PartyCategory*); labels and old codes accepted

	// Individual renter fields (required for individual type)
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`

	// Company renter fields (required for non-individual types)
	CompanyName        string `json:"company_name,omitempty"`
	RegistrationNumber string `json:"registration_number,omitempty"`
	ContactPersonName  string `json:"contact_person_name,omitempty"`
	// LegalForm is an organisation renter's legal form code (country pack legal forms); ignored for a person.
	LegalForm string `json:"legal_form,omitempty"`
	// PostalAddress: the country pack's parts, or only the line (read with the pack's one-line reading).
	PostalAddress *domain.PostalAddress `json:"postal_address,omitempty"`
	// TaxNumber is the renter's tax number (format from the country pack); ignored for a private individual.
	TaxNumber string `json:"tax_number,omitempty"`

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
	// RenterType changes the renter's category (nil leaves it unchanged); the names the new category needs
	// (first and last name for a person, company name for an organisation) must then be present.
	RenterType *string `json:"renter_type,omitempty"`

	// Individual renter fields
	FirstName *string `json:"first_name,omitempty"`
	LastName  *string `json:"last_name,omitempty"`

	// Company renter fields
	CompanyName        *string `json:"company_name,omitempty"`
	RegistrationNumber *string `json:"registration_number,omitempty"`
	ContactPersonName  *string `json:"contact_person_name,omitempty"`
	// LegalForm: nil leaves it unchanged; "" clears it.
	LegalForm *string `json:"legal_form,omitempty"`
	// PostalAddress: nil leaves it unchanged; an empty object clears it.
	PostalAddress *domain.PostalAddress `json:"postal_address,omitempty"`
	// TaxNumber: nil leaves it unchanged; "" clears it.
	TaxNumber *string `json:"tax_number,omitempty"`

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
