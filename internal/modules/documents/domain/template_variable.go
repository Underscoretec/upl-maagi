package domain

import "maagi/internal/shared/domain"

// TemplateVariable defines a variable that can be used in templates
type TemplateVariable struct {
	ID         domain.ID
	TemplateID domain.ID
	ParentID   *domain.ID // For nested variables

	Name         string       // "invoice.number"
	DisplayName  string       // "Invoice Number"
	Type         VariableType // string, number, date, currency, array
	Description  string
	DefaultValue string
	Required     bool

	// Validation
	Pattern   string // Regex pattern for validation
	MinLength *int
	MaxLength *int
	MinValue  *float64 // For numbers
	MaxValue  *float64

	// Formatting
	Format string // Date format, currency format
}

// NewTemplateVariable creates a new template variable
func NewTemplateVariable(
	templateID domain.ID,
	name string,
	displayName string,
	varType VariableType,
	required bool,
) (*TemplateVariable, error) {
	if templateID.IsEmpty() {
		return nil, domain.NewValidationError("template_id", "template ID is required")
	}

	if name == "" {
		return nil, domain.NewValidationError("name", "variable name is required")
	}

	if displayName == "" {
		return nil, domain.NewValidationError("display_name", "display name is required")
	}

	return &TemplateVariable{
		ID:          domain.NewID(),
		TemplateID:  templateID,
		Name:        name,
		DisplayName: displayName,
		Type:        varType,
		Required:    required,
	}, nil
}

// Validate validates a value against this variable's rules
func (tv *TemplateVariable) Validate(value interface{}) error {
	if tv.Required && value == nil {
		return domain.NewValidationError(tv.Name, "value is required")
	}

	// Add more validation logic based on type, min/max, pattern, etc.
	return nil
}
