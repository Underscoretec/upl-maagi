package validators

import (
	importDomain "maagi/internal/modules/import/domain"
)

// OwnerValidator validates owner CSV data
type OwnerValidator struct {
	BaseValidator
}

// NewOwnerValidator creates a new owner validator
func NewOwnerValidator() *OwnerValidator {
	return &OwnerValidator{}
}

// GetRequiredHeaders returns the required headers for owner import
func (v *OwnerValidator) GetRequiredHeaders() []string {
	return []string{
		"first_name",
		"last_name",
		"email",
	}
}

// GetOptionalHeaders returns the optional headers for owner import
func (v *OwnerValidator) GetOptionalHeaders() []string {
	return []string{
		"phone",
		"address",
		"city",
		"province",
		"postal_code",
		"tax_id",
		"preferred_language",
	}
}

// Validate validates an owner record
func (v *OwnerValidator) Validate(row int, record map[string]string) []importDomain.ValidationError {
	errors := make([]importDomain.ValidationError, 0)

	// Validate required fields
	if err := v.ValidateRequired(row, "first_name", record["first_name"]); err != nil {
		errors = append(errors, *err)
	} else if err := v.ValidateMaxLength(row, "first_name", record["first_name"], 100); err != nil {
		errors = append(errors, *err)
	}

	if err := v.ValidateRequired(row, "last_name", record["last_name"]); err != nil {
		errors = append(errors, *err)
	} else if err := v.ValidateMaxLength(row, "last_name", record["last_name"], 100); err != nil {
		errors = append(errors, *err)
	}

	if err := v.ValidateRequired(row, "email", record["email"]); err != nil {
		errors = append(errors, *err)
	} else if err := v.ValidateEmail(row, "email", record["email"]); err != nil {
		errors = append(errors, *err)
	}

	// Validate optional fields
	if record["phone"] != "" {
		if err := v.ValidatePhone(row, "phone", record["phone"]); err != nil {
			errors = append(errors, *err)
		}
	}

	if record["address"] != "" {
		if err := v.ValidateMaxLength(row, "address", record["address"], 255); err != nil {
			errors = append(errors, *err)
		}
	}

	if record["city"] != "" {
		if err := v.ValidateMaxLength(row, "city", record["city"], 100); err != nil {
			errors = append(errors, *err)
		}
	}

	if record["province"] != "" {
		if err := v.ValidateProvince(row, "province", record["province"]); err != nil {
			errors = append(errors, *err)
		}
	}

	if record["postal_code"] != "" {
		if err := v.ValidatePostalCode(row, "postal_code", record["postal_code"]); err != nil {
			errors = append(errors, *err)
		}
	}

	if record["tax_id"] != "" {
		if err := v.ValidateMaxLength(row, "tax_id", record["tax_id"], 50); err != nil {
			errors = append(errors, *err)
		}
	}

	if record["preferred_language"] != "" {
		if err := v.ValidateLanguage(row, "preferred_language", record["preferred_language"]); err != nil {
			errors = append(errors, *err)
		}
	}

	return errors
}
