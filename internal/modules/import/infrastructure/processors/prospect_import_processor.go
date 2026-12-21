package processors

import (
	"context"
	"fmt"
	"strings"

	importDomain "maagi/internal/modules/import/domain"
	rentalServices "maagi/internal/modules/rental/application/services"
	"maagi/internal/shared/domain"
)

// ProspectImportProcessor implements ImportProcessor for prospect imports
type ProspectImportProcessor struct {
	prospectService *rentalServices.ProspectService
}

// NewProspectImportProcessor creates a new prospect import processor
func NewProspectImportProcessor(prospectService *rentalServices.ProspectService) *ProspectImportProcessor {
	return &ProspectImportProcessor{
		prospectService: prospectService,
	}
}

// GetEntityType returns the entity type this processor handles
func (p *ProspectImportProcessor) GetEntityType() importDomain.EntityType {
	return importDomain.EntityTypeProspect
}

// GetTemplate returns the import template for prospects
func (p *ProspectImportProcessor) GetTemplate() *importDomain.ProcessorTemplate {
	return &importDomain.ProcessorTemplate{
		EntityType:  importDomain.EntityTypeProspect,
		DisplayName: "Rental Prospects",
		Description: "Import rental prospects with contact information and preferences",
		Fields: []importDomain.TemplateField{
			{
				Name:        "email",
				DisplayName: "Email",
				Required:    true,
				DataType:    "email",
				Description: "Prospect's email address",
				Example:     "john.doe@example.com",
			},
			{
				Name:        "first_name",
				DisplayName: "First Name",
				Required:    true,
				DataType:    "string",
				Description: "Prospect's first name",
				Example:     "John",
			},
			{
				Name:        "last_name",
				DisplayName: "Last Name",
				Required:    true,
				DataType:    "string",
				Description: "Prospect's last name",
				Example:     "Doe",
			},
			{
				Name:        "phone_number",
				DisplayName: "Phone Number",
				Required:    false,
				DataType:    "string",
				Description: "Prospect's phone number",
				Example:     "+1-555-0123",
			},
			{
				Name:        "prospect_salutation",
				DisplayName: "Prospect Title",
				Required:    false,
				DataType:    "string",
				Description: "Title of the prospect: M., Mme, Mlle, Dr, Me or Pr (Mr, Mrs, Miss also accepted). An unknown value is left empty with a warning.",
				Example:     "M.",
			},
			{
				Name:        "source",
				DisplayName: "Source",
				Required:    false,
				DataType:    "string",
				Description: "How the prospect found us",
				Example:     "website",
				Validation: &importDomain.FieldValidation{
					AllowedValues: []string{"website", "agent", "referral", "walk_in", "social_media", "advertisement", "unknown"},
				},
			},
			{
				Name:        "interested_properties",
				DisplayName: "Interested Properties",
				Required:    false,
				DataType:    "string",
				Description: "Comma-separated property IDs",
				Example:     "550e8400-e29b-41d4-a716-446655440001,550e8400-e29b-41d4-a716-446655440002",
			},
			{
				Name:        "tags",
				DisplayName: "Tags",
				Required:    false,
				DataType:    "string",
				Description: "Comma-separated tags",
				Example:     "urgent,high-priority",
			},
			{
				Name:        "notes",
				DisplayName: "Notes",
				Required:    false,
				DataType:    "string",
				Description: "Additional notes about the prospect",
				Example:     "Looking for 2-bedroom apartment",
			},
		},
		SampleData: []map[string]string{
			{
				"email":                 "john.doe@example.com",
				"first_name":            "John",
				"last_name":             "Doe",
				"phone_number":          "+1-555-0123",
				"prospect_salutation":   "M.",
				"source":                "website",
				"interested_properties": "",
				"tags":                  "urgent",
				"notes":                 "Looking for 2-bedroom",
			},
			{
				"email":                 "jane.smith@example.com",
				"first_name":            "Jane",
				"last_name":             "Smith",
				"phone_number":          "+1-555-0456",
				"prospect_salutation":   "Mme",
				"source":                "referral",
				"interested_properties": "",
				"tags":                  "",
				"notes":                 "",
			},
		},
		SupportedFormats: []string{"csv"},
	}
}

// ValidateRecord validates a prospect import record
func (p *ProspectImportProcessor) ValidateRecord(ctx context.Context, record map[string]string) []importDomain.ValidationError {
	var errors []importDomain.ValidationError

	// Validate required fields
	if email := strings.TrimSpace(record["email"]); email == "" {
		errors = append(errors, importDomain.ValidationError{
			Column:  "email",
			Message: "email is required",
		})
	} else if !isValidEmail(email) {
		errors = append(errors, importDomain.ValidationError{
			Column:  "email",
			Value:   email,
			Message: "invalid email format",
		})
	}

	if firstName := strings.TrimSpace(record["first_name"]); firstName == "" {
		errors = append(errors, importDomain.ValidationError{
			Column:  "first_name",
			Message: "first_name is required",
		})
	}

	if lastName := strings.TrimSpace(record["last_name"]); lastName == "" {
		errors = append(errors, importDomain.ValidationError{
			Column:  "last_name",
			Message: "last_name is required",
		})
	}

	// Validate source if provided
	if source := strings.TrimSpace(record["source"]); source != "" {
		validSources := map[string]bool{
			"website":       true,
			"agent":         true,
			"referral":      true,
			"walk_in":       true,
			"social_media":  true,
			"advertisement": true,
			"unknown":       true,
		}
		if !validSources[source] {
			errors = append(errors, importDomain.ValidationError{
				Column:  "source",
				Value:   source,
				Message: fmt.Sprintf("invalid source: %s", source),
			})
		}
	}

	return errors
}

// ProcessRecord processes a single prospect import record
func (p *ProspectImportProcessor) ProcessRecord(
	ctx context.Context,
	record map[string]string,
	tenantID, userID domain.ID,
	options importDomain.ProcessOptions,
) (*importDomain.ProcessResult, error) {
	result := &importDomain.ProcessResult{
		Success: false,
		Action:  importDomain.ImportActionFailed,
	}

	// Validate record first
	validationErrors := p.ValidateRecord(ctx, record)
	if len(validationErrors) > 0 {
		result.ValidationErrors = validationErrors
		return result, nil
	}

	// Skip processing if validate-only mode
	if options.ValidateOnly {
		result.Success = true
		result.Action = importDomain.ImportActionSkipped
		return result, nil
	}

	// Convert to create request
	createReq := p.convertToCreateRequest(record)
	// prospect_salutation: an unknown value is stored empty with a row warning.
	createReq.Salutation = importProspectSalutation(record, result)

	// Create the prospect using the service
	response, err := p.prospectService.CreateProspect(ctx, createReq, tenantID, userID)
	if err != nil {
		// Log the error for debugging
		fmt.Printf("❌ Failed to create prospect: email=%s, phone=%s, error=%v\n", record["email"], record["phone_number"], err)

		// Check if it's a duplicate error
		if options.SkipDuplicates && (strings.Contains(err.Error(), "already exists") || strings.Contains(err.Error(), "duplicate")) {
			result.Action = importDomain.ImportActionSkipped
			result.ProcessingErrors = []importDomain.ProcessingError{
				{
					Code:    importDomain.ProcessingErrorDuplicate,
					Message: fmt.Sprintf("Prospect with email %s already exists", record["email"]),
				},
			}
			return result, nil
		}

		result.ProcessingErrors = []importDomain.ProcessingError{
			{
				Code:    importDomain.ProcessingErrorDatabase,
				Message: err.Error(),
			},
		}
		return result, nil
	}

	result.Success = true
	result.Action = importDomain.ImportActionCreated
	result.EntityID = &response.Prospect.ID
	mirrorSalutationWarnings(result)

	return result, nil
}

// PreProcess is called before processing starts (optional hook)
func (p *ProspectImportProcessor) PreProcess(ctx context.Context, job *importDomain.ImportJob) error {
	// No pre-processing needed for prospects
	return nil
}

// PostProcess is called after processing completes (optional hook)
func (p *ProspectImportProcessor) PostProcess(ctx context.Context, job *importDomain.ImportJob, results *importDomain.BatchResults) error {
	// No post-processing needed for prospects
	return nil
}

// SupportsOperation checks if an operation is supported
func (p *ProspectImportProcessor) SupportsOperation(operation importDomain.Operation) bool {
	switch operation {
	case importDomain.OperationCreate, importDomain.OperationValidate:
		return true
	default:
		return false
	}
}

// convertToCreateRequest converts a CSV record to a prospect create request
func (p *ProspectImportProcessor) convertToCreateRequest(record map[string]string) rentalServices.CreateProspectRequest {
	// Default source to "unknown" if not provided
	source := strings.TrimSpace(record["source"])
	if source == "" {
		source = "unknown"
	}

	// Parse interested properties if provided (comma-separated string)
	var interestedProperties []domain.ID
	if propIDsStr := strings.TrimSpace(record["interested_properties"]); propIDsStr != "" {
		propIDStrs := strings.Split(propIDsStr, ",")
		for _, propIDStr := range propIDStrs {
			propIDStr = strings.TrimSpace(propIDStr)
			if propIDStr == "" {
				continue
			}
			id, err := domain.ParseID(propIDStr)
			if err == nil {
				interestedProperties = append(interestedProperties, id)
			}
		}
	}

	// Parse tags if provided (comma-separated string)
	var tags []string
	if tagsStr := strings.TrimSpace(record["tags"]); tagsStr != "" {
		tagStrs := strings.Split(tagsStr, ",")
		for _, tag := range tagStrs {
			tag = strings.TrimSpace(tag)
			if tag != "" {
				tags = append(tags, tag)
			}
		}
	}

	return rentalServices.CreateProspectRequest{
		Email:                strings.TrimSpace(record["email"]),
		FirstName:            strings.TrimSpace(record["first_name"]),
		LastName:             strings.TrimSpace(record["last_name"]),
		PhoneNumber:          strings.TrimSpace(record["phone_number"]),
		Source:               source,
		InterestedProperties: interestedProperties,
		Tags:                 tags,
		Notes:                strings.TrimSpace(record["notes"]),
	}
}
