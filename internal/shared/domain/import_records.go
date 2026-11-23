package domain

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// OwnerImportRecord represents a single owner record from CSV import
type OwnerImportRecord struct {
	// Row Information
	RowNumber int `json:"row_number"`

	// Identity Information
	OwnerType   string `json:"owner_type" csv:"owner_type" validate:"required,oneof=individual company trust partnership"`
	FirstName   string `json:"first_name" csv:"first_name"`
	LastName    string `json:"last_name" csv:"last_name"`
	CompanyName string `json:"company_name" csv:"company_name"`
	ManagerName string `json:"manager_name" csv:"manager_name"`
	Email       string `json:"email" csv:"email" validate:"required,email"`
	Phone       string `json:"phone" csv:"phone"`

	// Personal Information (for individuals)
	Profession   string `json:"profession" csv:"profession"`
	Nationality  string `json:"nationality" csv:"nationality"`
	DateOfBirth  string `json:"date_of_birth" csv:"date_of_birth"` // String for CSV parsing
	PlaceOfBirth string `json:"place_of_birth" csv:"place_of_birth"`

	// Identity Documents (sensitive - will be encrypted at rest)
	NationalID     string `json:"national_id" csv:"national_id"`
	PassportNumber string `json:"passport_number" csv:"passport_number"`
	TaxID          string `json:"tax_id" csv:"tax_id"`

	// Address Information
	AddressStreet     string `json:"address_street" csv:"address_street"`
	AddressCity       string `json:"address_city" csv:"address_city"`
	AddressPostalCode string `json:"address_postal_code" csv:"address_postal_code"`
	AddressCountry    string `json:"address_country" csv:"address_country"`

	// Tax and Commission Information
	TaxManagementPreference string `json:"tax_management_preference" csv:"tax_management_preference"`
	DefaultCommissionType   string `json:"default_commission_type" csv:"default_commission_type"`
	DefaultCommissionValue  string `json:"default_commission_value" csv:"default_commission_value"` // String for CSV parsing

	// Bank Account Information (optional, single primary account)
	BankName          string `json:"bank_name" csv:"bank_name"`
	BankCode          string `json:"bank_code" csv:"bank_code"`
	AccountNumber     string `json:"account_number" csv:"account_number"`
	AccountHolderName string `json:"account_holder_name" csv:"account_holder_name"`
	IBAN              string `json:"iban" csv:"iban"`

	// Status
	Status string `json:"status" csv:"status"`
	Notes  string `json:"notes" csv:"notes"`

	// Validation Results
	ValidationErrors []ImportValidationError `json:"validation_errors"`
	IsValid          bool                    `json:"is_valid"`
}

// PropertyImportRecord represents a single property record from CSV import
type PropertyImportRecord struct {
	// Row Information
	RowNumber int `json:"row_number"`

	// Basic Information
	Title          string `json:"title" csv:"title" validate:"required"`
	Description    string `json:"description" csv:"description"`
	PropertyType   string `json:"property_type" csv:"property_type" validate:"required,oneof=residential apartment house commercial land office warehouse retail"`
	PropertyStatus string `json:"property_status" csv:"property_status"`

	// Owner Reference
	OwnerEmail string `json:"owner_email" csv:"owner_email" validate:"required,email"`
	OwnerID    ID     `json:"owner_id"` // Resolved during import, not from CSV

	// Location
	AddressStreet  string `json:"address_street" csv:"address_street" validate:"required"`
	AddressCity    string `json:"address_city" csv:"address_city" validate:"required"`
	AddressRegion  string `json:"address_region" csv:"address_region"`
	AddressCountry string `json:"address_country" csv:"address_country"`
	Neighborhood   string `json:"neighborhood" csv:"neighborhood"`
	PostalCode     string `json:"postal_code" csv:"postal_code"`

	// GPS Coordinates (optional)
	Latitude  string `json:"latitude" csv:"latitude"`
	Longitude string `json:"longitude" csv:"longitude"`

	// Physical Characteristics
	TotalArea     string `json:"total_area" csv:"total_area" validate:"required"` // String for CSV parsing
	LivingArea    string `json:"living_area" csv:"living_area"`
	LandArea      string `json:"land_area" csv:"land_area"`
	Bedrooms      string `json:"bedrooms" csv:"bedrooms" validate:"required"`
	Bathrooms     string `json:"bathrooms" csv:"bathrooms" validate:"required"`
	Floors        string `json:"floors" csv:"floors"`
	ParkingSpaces string `json:"parking_spaces" csv:"parking_spaces"`
	YearBuilt     string `json:"year_built" csv:"year_built"`
	Condition     string `json:"condition" csv:"condition"`
	Furnishing    string `json:"furnishing" csv:"furnishing"`

	// Features (boolean flags as strings)
	HasGarden        string `json:"has_garden" csv:"has_garden"`
	HasPool          string `json:"has_pool" csv:"has_pool"`
	HasBalcony       string `json:"has_balcony" csv:"has_balcony"`
	HasTerrace       string `json:"has_terrace" csv:"has_terrace"`
	HasElevator      string `json:"has_elevator" csv:"has_elevator"`
	HasSecurity      string `json:"has_security" csv:"has_security"`
	HasAirCon        string `json:"has_air_conditioning" csv:"has_air_conditioning"`
	HasCentralHeat   string `json:"has_central_heating" csv:"has_central_heating"`
	HasFireplace     string `json:"has_fireplace" csv:"has_fireplace"`
	HasStorage       string `json:"has_storage" csv:"has_storage"`
	PetFriendly      string `json:"pet_friendly" csv:"pet_friendly"`
	AccessibleDesign string `json:"accessible_design" csv:"accessible_design"`

	// Utilities
	ElectricityAvailable string `json:"electricity_available" csv:"electricity_available"`
	WaterAvailable       string `json:"water_available" csv:"water_available"`
	GasAvailable         string `json:"gas_available" csv:"gas_available"`
	InternetAvailable    string `json:"internet_available" csv:"internet_available"`

	// Financial Information
	PurchasePrice    string `json:"purchase_price" csv:"purchase_price"`
	PurchaseCurrency string `json:"purchase_currency" csv:"purchase_currency"`
	CurrentValue     string `json:"current_value" csv:"current_value"`
	CurrentCurrency  string `json:"current_currency" csv:"current_currency"`

	// Legal Information
	TitleDeedNumber string `json:"title_deed_number" csv:"title_deed_number"`
	LegalOwnership  string `json:"legal_ownership" csv:"legal_ownership"`
	TaxID           string `json:"tax_id" csv:"tax_id"`

	// Additional Information
	AdditionalFeatures string `json:"additional_features" csv:"additional_features"` // Comma-separated
	Notes              string `json:"notes" csv:"notes"`

	// Validation Results
	ValidationErrors []ImportValidationError `json:"validation_errors"`
	IsValid          bool                    `json:"is_valid"`
}

// RenterImportRecord represents a single renter record from CSV import
type RenterImportRecord struct {
	// Row Information
	RowNumber int `json:"row_number"`

	// Personal Information
	FirstName   string `json:"first_name" csv:"first_name" validate:"required"`
	LastName    string `json:"last_name" csv:"last_name" validate:"required"`
	Email       string `json:"email" csv:"email" validate:"required,email"`
	Phone       string `json:"phone" csv:"phone" validate:"required"`
	DateOfBirth string `json:"date_of_birth" csv:"date_of_birth"` // String for CSV parsing

	// Government ID
	GovernmentID     string `json:"government_id" csv:"government_id"`
	GovernmentIDType string `json:"government_id_type" csv:"government_id_type"`

	// Emergency Contact
	EmergencyContactName         string `json:"emergency_contact_name" csv:"emergency_contact_name"`
	EmergencyContactRelationship string `json:"emergency_contact_relationship" csv:"emergency_contact_relationship"`
	EmergencyContactPhone        string `json:"emergency_contact_phone" csv:"emergency_contact_phone"`
	EmergencyContactEmail        string `json:"emergency_contact_email" csv:"emergency_contact_email"`

	// Employment Information
	EmployerName   string `json:"employer_name" csv:"employer_name"`
	JobTitle       string `json:"job_title" csv:"job_title"`
	EmploymentType string `json:"employment_type" csv:"employment_type"`
	MonthlyIncome  string `json:"monthly_income" csv:"monthly_income"` // String for CSV parsing
	IncomeCurrency string `json:"income_currency" csv:"income_currency"`

	// Financial Information
	CreditScore       string `json:"credit_score" csv:"credit_score"` // String for CSV parsing
	BankName          string `json:"bank_name" csv:"bank_name"`
	BankAccountNumber string `json:"bank_account_number" csv:"bank_account_number"`

	// Rental Preferences
	MaxRent           string `json:"max_rent" csv:"max_rent"` // String for CSV parsing
	RentCurrency      string `json:"rent_currency" csv:"rent_currency"`
	PreferredAreas    string `json:"preferred_areas" csv:"preferred_areas"` // Comma-separated
	MinBedrooms       string `json:"min_bedrooms" csv:"min_bedrooms"`
	MinBathrooms      string `json:"min_bathrooms" csv:"min_bathrooms"`
	PetFriendly       string `json:"pet_friendly" csv:"pet_friendly"`
	FurnishedRequired string `json:"furnished_required" csv:"furnished_required"`
	ParkingRequired   string `json:"parking_required" csv:"parking_required"`
	PreferredMoveIn   string `json:"preferred_move_in" csv:"preferred_move_in"` // String for CSV parsing

	// Status
	Status             string `json:"status" csv:"status"`
	VerificationStatus string `json:"verification_status" csv:"verification_status"`
	Notes              string `json:"notes" csv:"notes"`

	// Validation Results
	ValidationErrors []ImportValidationError `json:"validation_errors"`
	IsValid          bool                    `json:"is_valid"`
}

// ProspectImportRecord represents a single prospect record from CSV import
type ProspectImportRecord struct {
	// Row Information
	RowNumber int `json:"row_number"`

	// Required fields
	Email     string `json:"email" csv:"email" validate:"required,email"`
	FirstName string `json:"first_name" csv:"first_name" validate:"required"`
	LastName  string `json:"last_name" csv:"last_name" validate:"required"`

	// Optional fields
	PhoneNumber           string `json:"phone_number" csv:"phone_number"`
	Source                string `json:"source" csv:"source"`                               // website, agent, referral, walk_in, social_media, advertisement, unknown
	InterestedPropertyIDs string `json:"interested_properties" csv:"interested_properties"` // Comma-separated property UUIDs
	Tags                  string `json:"tags" csv:"tags"`                                   // Comma-separated tags
	Notes                 string `json:"notes" csv:"notes"`

	// Validation Results
	ValidationErrors []ImportValidationError `json:"validation_errors"`
	IsValid          bool                    `json:"is_valid"`
}

// ImportValidationError represents a validation error for an import record
type ImportValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
	Code    string `json:"code"`
	Value   string `json:"value"`
}

// ImportRecordResult represents the result of processing an import record
type ImportRecordResult struct {
	RowNumber        int                     `json:"row_number"`
	Success          bool                    `json:"success"`
	Action           ImportAction            `json:"action"` // "created", "updated", "skipped"
	EntityID         *ID                     `json:"entity_id,omitempty"`
	ValidationErrors []ImportValidationError `json:"validation_errors,omitempty"`
	ProcessingErrors []ProcessingError       `json:"processing_errors,omitempty"`
	Warnings         []string                `json:"warnings,omitempty"`
}

// ImportAction represents the action taken during import
type ImportAction string

const (
	ImportActionCreated ImportAction = "created"
	ImportActionUpdated ImportAction = "updated"
	ImportActionSkipped ImportAction = "skipped"
	ImportActionFailed  ImportAction = "failed"
)

// ProcessingError represents an error that occurred while processing a record
type ProcessingError struct {
	Message string `json:"message"`
	Code    string `json:"code"`
	Field   string `json:"field,omitempty"`
}

// ParsedDate helper for converting string dates
type ParsedDate struct {
	Value *time.Time
	Error error
}

// ParseDateString parses a date string in common formats
func ParseDateString(dateStr string) ParsedDate {
	if dateStr == "" {
		return ParsedDate{Value: nil, Error: nil}
	}

	// Common date formats to try
	formats := []string{
		"2006-01-02",
		"02/01/2006",
		"01/02/2006",
		"2006-01-02 15:04:05",
		"02-01-2006",
		"01-02-2006",
	}

	for _, format := range formats {
		if parsed, err := time.Parse(format, dateStr); err == nil {
			return ParsedDate{Value: &parsed, Error: nil}
		}
	}

	return ParsedDate{Value: nil, Error: fmt.Errorf("unable to parse date: %s", dateStr)}
}

// ParseBoolString parses a boolean string (true/false, yes/no, 1/0)
func ParseBoolString(boolStr string) bool {
	boolStr = strings.ToLower(strings.TrimSpace(boolStr))
	return boolStr == "true" || boolStr == "yes" || boolStr == "1" || boolStr == "y"
}

// ParseFloatString parses a float string
func ParseFloatString(floatStr string) (float64, error) {
	if floatStr == "" {
		return 0, nil
	}
	// Remove common currency symbols and separators
	cleaned := strings.ReplaceAll(floatStr, ",", "")
	cleaned = strings.ReplaceAll(cleaned, " ", "")
	cleaned = strings.ReplaceAll(cleaned, "€", "")
	cleaned = strings.ReplaceAll(cleaned, "$", "")
	cleaned = strings.ReplaceAll(cleaned, "CFA", "")

	return strconv.ParseFloat(cleaned, 64)
}

// ParseIntString parses an integer string
func ParseIntString(intStr string) (int, error) {
	if intStr == "" {
		return 0, nil
	}
	return strconv.Atoi(strings.TrimSpace(intStr))
}
