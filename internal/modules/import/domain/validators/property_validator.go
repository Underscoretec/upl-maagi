package validators

import (
	importDomain "maagi/internal/modules/import/domain"
)

// PropertyValidator validates property CSV data
type PropertyValidator struct {
	BaseValidator
}

// NewPropertyValidator creates a new property validator
func NewPropertyValidator() *PropertyValidator {
	return &PropertyValidator{}
}

// GetRequiredHeaders returns the required headers for property import
func (v *PropertyValidator) GetRequiredHeaders() []string {
	return []string{
		"name",
		"property_type",
		"address",
		"city",
		"province",
		"postal_code",
	}
}

// GetOptionalHeaders returns the optional headers for property import
func (v *PropertyValidator) GetOptionalHeaders() []string {
	return []string{
		"bedrooms",
		"bathrooms",
		"square_feet",
		"purchase_price",
		"purchase_date",
		"owner_email",
	}
}

// Validate validates a property record
func (v *PropertyValidator) Validate(row int, record map[string]string) []importDomain.ValidationError {
	errors := make([]importDomain.ValidationError, 0)

	// Validate required fields
	if err := v.ValidateRequired(row, "name", record["name"]); err != nil {
		errors = append(errors, *err)
	} else if err := v.ValidateMaxLength(row, "name", record["name"], 255); err != nil {
		errors = append(errors, *err)
	}

	if err := v.ValidateRequired(row, "property_type", record["property_type"]); err != nil {
		errors = append(errors, *err)
	} else {
		allowedTypes := []string{
			"single_family",
			"multi_family",
			"condo",
			"townhouse",
			"commercial",
			"land",
			"other",
		}
		if err := v.ValidateEnumValue(row, "property_type", record["property_type"], allowedTypes); err != nil {
			errors = append(errors, *err)
		}
	}

	if err := v.ValidateRequired(row, "address", record["address"]); err != nil {
		errors = append(errors, *err)
	} else if err := v.ValidateMaxLength(row, "address", record["address"], 255); err != nil {
		errors = append(errors, *err)
	}

	if err := v.ValidateRequired(row, "city", record["city"]); err != nil {
		errors = append(errors, *err)
	} else if err := v.ValidateMaxLength(row, "city", record["city"], 100); err != nil {
		errors = append(errors, *err)
	}

	if err := v.ValidateRequired(row, "province", record["province"]); err != nil {
		errors = append(errors, *err)
	} else if err := v.ValidateProvince(row, "province", record["province"]); err != nil {
		errors = append(errors, *err)
	}

	if err := v.ValidateRequired(row, "postal_code", record["postal_code"]); err != nil {
		errors = append(errors, *err)
	} else if err := v.ValidatePostalCode(row, "postal_code", record["postal_code"]); err != nil {
		errors = append(errors, *err)
	}

	// Validate optional fields
	if record["bedrooms"] != "" {
		if err := v.ValidatePositiveInteger(row, "bedrooms", record["bedrooms"]); err != nil {
			errors = append(errors, *err)
		}
	}

	if record["bathrooms"] != "" {
		if err := v.ValidatePositiveInteger(row, "bathrooms", record["bathrooms"]); err != nil {
			errors = append(errors, *err)
		}
	}

	if record["square_feet"] != "" {
		if err := v.ValidatePositiveInteger(row, "square_feet", record["square_feet"]); err != nil {
			errors = append(errors, *err)
		}
	}

	if record["purchase_price"] != "" {
		if err := v.ValidateDecimal(row, "purchase_price", record["purchase_price"]); err != nil {
			errors = append(errors, *err)
		}
	}

	if record["purchase_date"] != "" {
		if err := v.ValidateDate(row, "purchase_date", record["purchase_date"]); err != nil {
			errors = append(errors, *err)
		}
	}

	if record["owner_email"] != "" {
		if err := v.ValidateEmail(row, "owner_email", record["owner_email"]); err != nil {
			errors = append(errors, *err)
		}
	}

	return errors
}
