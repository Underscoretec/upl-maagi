package utils

import (
	"fmt"
	"net/mail"
	"regexp"
	"strconv"
	"strings"
	"time"

	"maagi/internal/shared/domain"
)

// ImportValidator provides validation utilities for import records
type ImportValidator struct {
	emailRegex *regexp.Regexp
	phoneRegex *regexp.Regexp
}

// NewImportValidator creates a new import validator
func NewImportValidator() *ImportValidator {
	return &ImportValidator{
		emailRegex: regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`),
		phoneRegex: regexp.MustCompile(`^[\+]?[1-9][\d]{0,15}$`),
	}
}

// ValidateOwnerRecord validates an owner import record
func (v *ImportValidator) ValidateOwnerRecord(record *domain.OwnerImportRecord) []domain.ImportValidationError {
	var errors []domain.ImportValidationError

	// Required fields validation
	if record.OwnerType == "" {
		errors = append(errors, domain.ImportValidationError{
			Field:   "owner_type",
			Message: "Owner type is required",
			Code:    "REQUIRED_FIELD",
			Value:   record.OwnerType,
		})
	} else if !v.isValidOwnerType(record.OwnerType) {
		errors = append(errors, domain.ImportValidationError{
			Field:   "owner_type",
			Message: "Invalid owner type. Must be 'individual', 'company', 'trust', or 'partnership'",
			Code:    "INVALID_VALUE",
			Value:   record.OwnerType,
		})
	}

	// Email validation
	if record.Email == "" {
		errors = append(errors, domain.ImportValidationError{
			Field:   "email",
			Message: "Email is required",
			Code:    "REQUIRED_FIELD",
			Value:   record.Email,
		})
	} else if !v.isValidEmail(record.Email) {
		errors = append(errors, domain.ImportValidationError{
			Field:   "email",
			Message: "Invalid email format",
			Code:    "INVALID_EMAIL",
			Value:   record.Email,
		})
	}

	// Name validation based on owner type
	if record.OwnerType == "individual" {
		if record.FirstName == "" {
			errors = append(errors, domain.ImportValidationError{
				Field:   "first_name",
				Message: "First name is required for individual owners",
				Code:    "REQUIRED_FIELD",
				Value:   record.FirstName,
			})
		}
		if record.LastName == "" {
			errors = append(errors, domain.ImportValidationError{
				Field:   "last_name",
				Message: "Last name is required for individual owners",
				Code:    "REQUIRED_FIELD",
				Value:   record.LastName,
			})
		}
	} else if record.OwnerType == "company" || record.OwnerType == "trust" || record.OwnerType == "partnership" {
		if record.CompanyName == "" {
			errors = append(errors, domain.ImportValidationError{
				Field:   "company_name",
				Message: "Company name is required for non-individual owners",
				Code:    "REQUIRED_FIELD",
				Value:   record.CompanyName,
			})
		}
	}

	// Date of birth validation
	if record.DateOfBirth != "" {
		if _, err := time.Parse("2006-01-02", record.DateOfBirth); err != nil {
			errors = append(errors, domain.ImportValidationError{
				Field:   "date_of_birth",
				Message: "Invalid date format. Use YYYY-MM-DD",
				Code:    "INVALID_DATE",
				Value:   record.DateOfBirth,
			})
		}
	}

	// Phone validation
	if record.Phone != "" && !v.isValidPhone(record.Phone) {
		errors = append(errors, domain.ImportValidationError{
			Field:   "phone",
			Message: "Invalid phone number format",
			Code:    "INVALID_PHONE",
			Value:   record.Phone,
		})
	}

	// Commission value validation
	if record.DefaultCommissionValue != "" {
		if _, err := strconv.ParseFloat(record.DefaultCommissionValue, 64); err != nil {
			errors = append(errors, domain.ImportValidationError{
				Field:   "default_commission_value",
				Message: "Invalid commission value format",
				Code:    "INVALID_NUMBER",
				Value:   record.DefaultCommissionValue,
			})
		}
	}

	record.ValidationErrors = errors
	record.IsValid = len(errors) == 0
	return errors
}

// ValidatePropertyRecord validates a property import record
func (v *ImportValidator) ValidatePropertyRecord(record *domain.PropertyImportRecord) []domain.ImportValidationError {
	var errors []domain.ImportValidationError

	// Required fields validation
	if record.Title == "" {
		errors = append(errors, domain.ImportValidationError{
			Field:   "title",
			Message: "Property title is required",
			Code:    "REQUIRED_FIELD",
			Value:   record.Title,
		})
	}

	if record.PropertyType == "" {
		errors = append(errors, domain.ImportValidationError{
			Field:   "property_type",
			Message: "Property type is required",
			Code:    "REQUIRED_FIELD",
			Value:   record.PropertyType,
		})
	} else if !v.isValidPropertyType(record.PropertyType) {
		errors = append(errors, domain.ImportValidationError{
			Field:   "property_type",
			Message: "Invalid property type",
			Code:    "INVALID_VALUE",
			Value:   record.PropertyType,
		})
	}

	if record.OwnerEmail == "" {
		errors = append(errors, domain.ImportValidationError{
			Field:   "owner_email",
			Message: "Owner email is required",
			Code:    "REQUIRED_FIELD",
			Value:   record.OwnerEmail,
		})
	} else if !v.isValidEmail(record.OwnerEmail) {
		errors = append(errors, domain.ImportValidationError{
			Field:   "owner_email",
			Message: "Invalid owner email format",
			Code:    "INVALID_EMAIL",
			Value:   record.OwnerEmail,
		})
	}

	if record.AddressStreet == "" {
		errors = append(errors, domain.ImportValidationError{
			Field:   "address_street",
			Message: "Street address is required",
			Code:    "REQUIRED_FIELD",
			Value:   record.AddressStreet,
		})
	}

	if record.AddressCity == "" {
		errors = append(errors, domain.ImportValidationError{
			Field:   "address_city",
			Message: "City is required",
			Code:    "REQUIRED_FIELD",
			Value:   record.AddressCity,
		})
	}

	// Numeric field validation
	if record.TotalArea == "" {
		errors = append(errors, domain.ImportValidationError{
			Field:   "total_area",
			Message: "Total area is required",
			Code:    "REQUIRED_FIELD",
			Value:   record.TotalArea,
		})
	} else if _, err := strconv.ParseFloat(record.TotalArea, 64); err != nil {
		errors = append(errors, domain.ImportValidationError{
			Field:   "total_area",
			Message: "Invalid total area format",
			Code:    "INVALID_NUMBER",
			Value:   record.TotalArea,
		})
	}

	if record.Bedrooms == "" {
		errors = append(errors, domain.ImportValidationError{
			Field:   "bedrooms",
			Message: "Number of bedrooms is required",
			Code:    "REQUIRED_FIELD",
			Value:   record.Bedrooms,
		})
	} else if _, err := strconv.Atoi(record.Bedrooms); err != nil {
		errors = append(errors, domain.ImportValidationError{
			Field:   "bedrooms",
			Message: "Invalid bedrooms count format",
			Code:    "INVALID_NUMBER",
			Value:   record.Bedrooms,
		})
	}

	if record.Bathrooms == "" {
		errors = append(errors, domain.ImportValidationError{
			Field:   "bathrooms",
			Message: "Number of bathrooms is required",
			Code:    "REQUIRED_FIELD",
			Value:   record.Bathrooms,
		})
	} else if _, err := strconv.Atoi(record.Bathrooms); err != nil {
		errors = append(errors, domain.ImportValidationError{
			Field:   "bathrooms",
			Message: "Invalid bathrooms count format",
			Code:    "INVALID_NUMBER",
			Value:   record.Bathrooms,
		})
	}

	// GPS coordinates validation
	if record.Latitude != "" {
		if lat, err := strconv.ParseFloat(record.Latitude, 64); err != nil {
			errors = append(errors, domain.ImportValidationError{
				Field:   "latitude",
				Message: "Invalid latitude format",
				Code:    "INVALID_NUMBER",
				Value:   record.Latitude,
			})
		} else if lat < -90 || lat > 90 {
			errors = append(errors, domain.ImportValidationError{
				Field:   "latitude",
				Message: "Latitude must be between -90 and 90",
				Code:    "INVALID_RANGE",
				Value:   record.Latitude,
			})
		}
	}

	if record.Longitude != "" {
		if lng, err := strconv.ParseFloat(record.Longitude, 64); err != nil {
			errors = append(errors, domain.ImportValidationError{
				Field:   "longitude",
				Message: "Invalid longitude format",
				Code:    "INVALID_NUMBER",
				Value:   record.Longitude,
			})
		} else if lng < -180 || lng > 180 {
			errors = append(errors, domain.ImportValidationError{
				Field:   "longitude",
				Message: "Longitude must be between -180 and 180",
				Code:    "INVALID_RANGE",
				Value:   record.Longitude,
			})
		}
	}

	record.ValidationErrors = errors
	record.IsValid = len(errors) == 0
	return errors
}

// ValidateRenterRecord validates a renter import record
func (v *ImportValidator) ValidateRenterRecord(record *domain.RenterImportRecord) []domain.ImportValidationError {
	var errors []domain.ImportValidationError

	// Required fields validation
	if record.FirstName == "" {
		errors = append(errors, domain.ImportValidationError{
			Field:   "first_name",
			Message: "First name is required",
			Code:    "REQUIRED_FIELD",
			Value:   record.FirstName,
		})
	}

	if record.LastName == "" {
		errors = append(errors, domain.ImportValidationError{
			Field:   "last_name",
			Message: "Last name is required",
			Code:    "REQUIRED_FIELD",
			Value:   record.LastName,
		})
	}

	if record.Email == "" {
		errors = append(errors, domain.ImportValidationError{
			Field:   "email",
			Message: "Email is required",
			Code:    "REQUIRED_FIELD",
			Value:   record.Email,
		})
	} else if !v.isValidEmail(record.Email) {
		errors = append(errors, domain.ImportValidationError{
			Field:   "email",
			Message: "Invalid email format",
			Code:    "INVALID_EMAIL",
			Value:   record.Email,
		})
	}

	if record.Phone == "" {
		errors = append(errors, domain.ImportValidationError{
			Field:   "phone",
			Message: "Phone number is required",
			Code:    "REQUIRED_FIELD",
			Value:   record.Phone,
		})
	} else if !v.isValidPhone(record.Phone) {
		errors = append(errors, domain.ImportValidationError{
			Field:   "phone",
			Message: "Invalid phone number format",
			Code:    "INVALID_PHONE",
			Value:   record.Phone,
		})
	}

	// Date of birth validation
	if record.DateOfBirth != "" {
		if _, err := time.Parse("2006-01-02", record.DateOfBirth); err != nil {
			errors = append(errors, domain.ImportValidationError{
				Field:   "date_of_birth",
				Message: "Invalid date format. Use YYYY-MM-DD",
				Code:    "INVALID_DATE",
				Value:   record.DateOfBirth,
			})
		}
	}

	// Emergency contact email validation
	if record.EmergencyContactEmail != "" && !v.isValidEmail(record.EmergencyContactEmail) {
		errors = append(errors, domain.ImportValidationError{
			Field:   "emergency_contact_email",
			Message: "Invalid emergency contact email format",
			Code:    "INVALID_EMAIL",
			Value:   record.EmergencyContactEmail,
		})
	}

	// Financial validations
	if record.MonthlyIncome != "" {
		if _, err := strconv.ParseFloat(record.MonthlyIncome, 64); err != nil {
			errors = append(errors, domain.ImportValidationError{
				Field:   "monthly_income",
				Message: "Invalid monthly income format",
				Code:    "INVALID_NUMBER",
				Value:   record.MonthlyIncome,
			})
		}
	}

	if record.CreditScore != "" {
		if score, err := strconv.Atoi(record.CreditScore); err != nil {
			errors = append(errors, domain.ImportValidationError{
				Field:   "credit_score",
				Message: "Invalid credit score format",
				Code:    "INVALID_NUMBER",
				Value:   record.CreditScore,
			})
		} else if score < 300 || score > 850 {
			errors = append(errors, domain.ImportValidationError{
				Field:   "credit_score",
				Message: "Credit score must be between 300 and 850",
				Code:    "INVALID_RANGE",
				Value:   record.CreditScore,
			})
		}
	}

	if record.MaxRent != "" {
		if _, err := strconv.ParseFloat(record.MaxRent, 64); err != nil {
			errors = append(errors, domain.ImportValidationError{
				Field:   "max_rent",
				Message: "Invalid max rent format",
				Code:    "INVALID_NUMBER",
				Value:   record.MaxRent,
			})
		}
	}

	// Preferred move-in date validation
	if record.PreferredMoveIn != "" {
		if _, err := time.Parse("2006-01-02", record.PreferredMoveIn); err != nil {
			errors = append(errors, domain.ImportValidationError{
				Field:   "preferred_move_in",
				Message: "Invalid date format. Use YYYY-MM-DD",
				Code:    "INVALID_DATE",
				Value:   record.PreferredMoveIn,
			})
		}
	}

	record.ValidationErrors = errors
	record.IsValid = len(errors) == 0
	return errors
}

// ValidateProspectRecord validates a prospect import record
func (v *ImportValidator) ValidateProspectRecord(record *domain.ProspectImportRecord) []domain.ImportValidationError {
	var errors []domain.ImportValidationError

	// Required fields validation
	if record.Email == "" {
		errors = append(errors, domain.ImportValidationError{
			Field:   "email",
			Message: "Email is required",
			Code:    "REQUIRED_FIELD",
			Value:   record.Email,
		})
	} else if !v.isValidEmail(record.Email) {
		errors = append(errors, domain.ImportValidationError{
			Field:   "email",
			Message: "Invalid email format",
			Code:    "INVALID_FORMAT",
			Value:   record.Email,
		})
	}

	if record.FirstName == "" {
		errors = append(errors, domain.ImportValidationError{
			Field:   "first_name",
			Message: "First name is required",
			Code:    "REQUIRED_FIELD",
			Value:   record.FirstName,
		})
	}

	if record.LastName == "" {
		errors = append(errors, domain.ImportValidationError{
			Field:   "last_name",
			Message: "Last name is required",
			Code:    "REQUIRED_FIELD",
			Value:   record.LastName,
		})
	}

	// Optional phone validation if provided
	if record.PhoneNumber != "" && !v.isValidPhone(record.PhoneNumber) {
		errors = append(errors, domain.ImportValidationError{
			Field:   "phone_number",
			Message: "Invalid phone number format",
			Code:    "INVALID_FORMAT",
			Value:   record.PhoneNumber,
		})
	}

	// Validate source if provided
	if record.Source != "" && !v.isValidProspectSource(record.Source) {
		errors = append(errors, domain.ImportValidationError{
			Field:   "source",
			Message: "Invalid source. Must be one of: website, agent, referral, walk_in, social_media, advertisement, unknown",
			Code:    "INVALID_VALUE",
			Value:   record.Source,
		})
	}

	record.ValidationErrors = errors
	record.IsValid = len(errors) == 0
	return errors
}

// Helper validation methods

func (v *ImportValidator) isValidEmail(email string) bool {
	_, err := mail.ParseAddress(email)
	return err == nil
}

func (v *ImportValidator) isValidPhone(phone string) bool {
	// Remove common formatting characters
	cleaned := strings.ReplaceAll(phone, " ", "")
	cleaned = strings.ReplaceAll(cleaned, "-", "")
	cleaned = strings.ReplaceAll(cleaned, "(", "")
	cleaned = strings.ReplaceAll(cleaned, ")", "")

	return v.phoneRegex.MatchString(cleaned)
}

func (v *ImportValidator) isValidOwnerType(ownerType string) bool {
	validTypes := []string{"individual", "company", "trust", "partnership"}
	for _, validType := range validTypes {
		if strings.ToLower(ownerType) == validType {
			return true
		}
	}
	return false
}

func (v *ImportValidator) isValidPropertyType(propertyType string) bool {
	validTypes := []string{
		"house", "apartment", "condo", "commercial", "land",
		"warehouse", "office", "retail", "mixed_use",
	}
	for _, validType := range validTypes {
		if strings.ToLower(propertyType) == validType {
			return true
		}
	}
	return false
}

func (v *ImportValidator) isValidProspectSource(source string) bool {
	validSources := []string{
		"website", "agent", "referral", "walk_in",
		"social_media", "advertisement", "unknown",
	}
	for _, validSource := range validSources {
		if strings.ToLower(source) == validSource {
			return true
		}
	}
	return false
}

// ConvertToStandardFormat converts import records to a standard format for processing
func (v *ImportValidator) ConvertToStandardFormat(record interface{}) (map[string]interface{}, error) {
	switch r := record.(type) {
	case *domain.OwnerImportRecord:
		return v.convertOwnerRecord(r), nil
	case *domain.PropertyImportRecord:
		return v.convertPropertyRecord(r), nil
	case *domain.RenterImportRecord:
		return v.convertRenterRecord(r), nil
	default:
		return nil, fmt.Errorf("unsupported record type: %T", record)
	}
}

func (v *ImportValidator) convertOwnerRecord(record *domain.OwnerImportRecord) map[string]interface{} {
	result := map[string]interface{}{
		"owner_type": strings.ToLower(record.OwnerType),
		"email":      strings.ToLower(strings.TrimSpace(record.Email)),
		"status":     "active",
	}

	if record.FirstName != "" {
		result["first_name"] = strings.TrimSpace(record.FirstName)
	}
	if record.LastName != "" {
		result["last_name"] = strings.TrimSpace(record.LastName)
	}
	if record.CompanyName != "" {
		result["company_name"] = strings.TrimSpace(record.CompanyName)
	}
	if record.Phone != "" {
		result["phone"] = strings.TrimSpace(record.Phone)
	}

	return result
}

func (v *ImportValidator) convertPropertyRecord(record *domain.PropertyImportRecord) map[string]interface{} {
	result := map[string]interface{}{
		"title":         strings.TrimSpace(record.Title),
		"property_type": strings.ToLower(record.PropertyType),
		"owner_email":   strings.ToLower(strings.TrimSpace(record.OwnerEmail)),
	}

	if record.Description != "" {
		result["description"] = strings.TrimSpace(record.Description)
	}

	return result
}

func (v *ImportValidator) convertRenterRecord(record *domain.RenterImportRecord) map[string]interface{} {
	result := map[string]interface{}{
		"first_name": strings.TrimSpace(record.FirstName),
		"last_name":  strings.TrimSpace(record.LastName),
		"email":      strings.ToLower(strings.TrimSpace(record.Email)),
		"phone":      strings.TrimSpace(record.Phone),
	}

	if record.DateOfBirth != "" {
		if parsedDate, err := time.Parse("2006-01-02", record.DateOfBirth); err == nil {
			result["date_of_birth"] = parsedDate
		}
	}

	return result
}
