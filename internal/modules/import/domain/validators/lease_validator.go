package validators

import (
	importDomain "maagi/internal/modules/import/domain"
)

// LeaseValidator validates lease CSV data
type LeaseValidator struct {
	BaseValidator
}

// NewLeaseValidator creates a new lease validator
func NewLeaseValidator() *LeaseValidator {
	return &LeaseValidator{}
}

// GetRequiredHeaders returns the required headers for lease import
func (v *LeaseValidator) GetRequiredHeaders() []string {
	return []string{
		"property_address",
		"tenant_first_name",
		"tenant_last_name",
		"tenant_email",
		"lease_start_date",
		"lease_end_date",
		"monthly_rent",
	}
}

// GetOptionalHeaders returns the optional headers for lease import
func (v *LeaseValidator) GetOptionalHeaders() []string {
	return []string{
		"unit_number",
		"tenant_phone",
		"security_deposit",
		"payment_day",
		"lease_status",
	}
}

// Validate validates a lease record
func (v *LeaseValidator) Validate(row int, record map[string]string) []importDomain.ValidationError {
	errors := make([]importDomain.ValidationError, 0)

	// Validate required fields
	if err := v.ValidateRequired(row, "property_address", record["property_address"]); err != nil {
		errors = append(errors, *err)
	} else if err := v.ValidateMaxLength(row, "property_address", record["property_address"], 255); err != nil {
		errors = append(errors, *err)
	}

	if err := v.ValidateRequired(row, "tenant_first_name", record["tenant_first_name"]); err != nil {
		errors = append(errors, *err)
	} else if err := v.ValidateMaxLength(row, "tenant_first_name", record["tenant_first_name"], 100); err != nil {
		errors = append(errors, *err)
	}

	if err := v.ValidateRequired(row, "tenant_last_name", record["tenant_last_name"]); err != nil {
		errors = append(errors, *err)
	} else if err := v.ValidateMaxLength(row, "tenant_last_name", record["tenant_last_name"], 100); err != nil {
		errors = append(errors, *err)
	}

	if err := v.ValidateRequired(row, "tenant_email", record["tenant_email"]); err != nil {
		errors = append(errors, *err)
	} else if err := v.ValidateEmail(row, "tenant_email", record["tenant_email"]); err != nil {
		errors = append(errors, *err)
	}

	if err := v.ValidateRequired(row, "lease_start_date", record["lease_start_date"]); err != nil {
		errors = append(errors, *err)
	} else if err := v.ValidateDate(row, "lease_start_date", record["lease_start_date"]); err != nil {
		errors = append(errors, *err)
	}

	if err := v.ValidateRequired(row, "lease_end_date", record["lease_end_date"]); err != nil {
		errors = append(errors, *err)
	} else if err := v.ValidateDate(row, "lease_end_date", record["lease_end_date"]); err != nil {
		errors = append(errors, *err)
	}

	if err := v.ValidateRequired(row, "monthly_rent", record["monthly_rent"]); err != nil {
		errors = append(errors, *err)
	} else if err := v.ValidateDecimal(row, "monthly_rent", record["monthly_rent"]); err != nil {
		errors = append(errors, *err)
	}

	// Validate optional fields
	if record["unit_number"] != "" {
		if err := v.ValidateMaxLength(row, "unit_number", record["unit_number"], 50); err != nil {
			errors = append(errors, *err)
		}
	}

	if record["tenant_phone"] != "" {
		if err := v.ValidatePhone(row, "tenant_phone", record["tenant_phone"]); err != nil {
			errors = append(errors, *err)
		}
	}

	if record["security_deposit"] != "" {
		if err := v.ValidateDecimal(row, "security_deposit", record["security_deposit"]); err != nil {
			errors = append(errors, *err)
		}
	}

	if record["payment_day"] != "" {
		if err := v.ValidateInteger(row, "payment_day", record["payment_day"]); err != nil {
			errors = append(errors, *err)
		}
	}

	if record["lease_status"] != "" {
		allowedStatuses := []string{
			"draft",
			"active",
			"expired",
			"terminated",
		}
		if err := v.ValidateEnumValue(row, "lease_status", record["lease_status"], allowedStatuses); err != nil {
			errors = append(errors, *err)
		}
	}

	return errors
}
