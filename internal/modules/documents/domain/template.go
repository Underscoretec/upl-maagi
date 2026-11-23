package domain

import (
	"time"

	"maagi/internal/shared/domain"
)

// Template represents a document template with versioning
type Template struct {
	ID           domain.ID      `json:"id"`
	TenantID     domain.ID      `json:"tenant_id,omitempty"` // NULL for system templates
	DocumentType DocumentType   `json:"document_type"`

	// Metadata
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Category    string `json:"category"` // "default", "luxury", "budget"
	Variant     string `json:"variant"`  // "default", "stamped" — for smart template selection
	IsDefault   bool   `json:"is_default"`
	IsActive    bool   `json:"is_active"`

	// Template Content
	// Stored on the templates table for fast access and to satisfy NOT NULL constraints
	HTMLTemplate     string     `json:"html_template"`
	CSSContent       string     `json:"css_content,omitempty"`
	CurrentVersionID *domain.ID `json:"current_version_id,omitempty"`
	VersionNumber    int        `json:"version_number"`

	// Customization
	IsSystemTemplate  bool       `json:"is_system_template"` // Read-only system template
	BasedOnTemplateID *domain.ID `json:"based_on_template_id,omitempty"` // If cloned from another template

	// i18n
	SupportedLanguages []string `json:"supported_languages"`

	// Audit
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	CreatedBy domain.ID `json:"created_by"`
	UpdatedBy domain.ID `json:"updated_by"`

	// Domain events
	events []domain.DomainEvent `json:"-"`
}

// NewTemplate creates a new template
func NewTemplate(
	tenantID domain.ID,
	documentType DocumentType,
	name string,
	description string,
	isSystemTemplate bool,
	createdBy domain.ID,
) (*Template, error) {
	if tenantID.IsEmpty() {
		return nil, domain.NewValidationError("tenant_id", "tenant ID is required")
	}

	if !documentType.IsValid() {
		return nil, domain.NewValidationError("document_type", "invalid document type")
	}

	if name == "" {
		return nil, domain.NewValidationError("name", "template name is required")
	}

	now := time.Now().UTC()
	template := &Template{
		ID:                 domain.NewID(),
		TenantID:           tenantID,
		DocumentType:       documentType,
		Name:               name,
		Description:        description,
		Category:           "default",
		Variant:            "default",
		IsDefault:          false,
		IsActive:           true,
		VersionNumber:      0,
		IsSystemTemplate:   isSystemTemplate,
		SupportedLanguages: []string{"en", "fr"},
		CreatedAt:          now,
		UpdatedAt:          now,
		CreatedBy:          createdBy,
		UpdatedBy:          createdBy,
		events:             make([]domain.DomainEvent, 0),
	}

	template.AddEvent(NewTemplateCreatedEvent(template))
	return template, nil
}

// SetActiveVersion sets the active version for this template.
// Unlike the old PublishVersion, this assigns the actual version number
// rather than incrementing a counter.
func (t *Template) SetActiveVersion(versionID domain.ID, versionNumber int, userID domain.ID) error {
	if versionID.IsEmpty() {
		return domain.NewValidationError("version_id", "version ID is required")
	}
	if versionNumber < 1 {
		return domain.NewValidationError("version_number", "version number must be positive")
	}

	t.CurrentVersionID = &versionID
	t.VersionNumber = versionNumber
	t.UpdatedAt = time.Now().UTC()
	t.UpdatedBy = userID

	t.AddEvent(NewTemplatePublishedEvent(t, userID))
	return nil
}

// SetAsDefault marks this template as the default for its document type
func (t *Template) SetAsDefault() {
	t.IsDefault = true
	t.UpdatedAt = time.Now().UTC()
}

// Deactivate deactivates the template
func (t *Template) Deactivate() error {
	if !t.IsActive {
		return domain.NewBusinessLogicError("template_status", "template is already inactive")
	}

	t.IsActive = false
	t.UpdatedAt = time.Now().UTC()
	return nil
}

// Activate activates the template
func (t *Template) Activate() error {
	if t.IsActive {
		return domain.NewBusinessLogicError("template_status", "template is already active")
	}

	t.IsActive = true
	t.UpdatedAt = time.Now().UTC()
	return nil
}

// Update updates template metadata
func (t *Template) Update(name, description, category string, updatedBy domain.ID) error {
	if t.IsSystemTemplate {
		return domain.NewBusinessLogicError("template_update", "system templates cannot be updated")
	}

	if name != "" {
		t.Name = name
	}
	if description != "" {
		t.Description = description
	}
	if category != "" {
		t.Category = category
	}

	t.UpdatedAt = time.Now().UTC()
	t.UpdatedBy = updatedBy
	return nil
}

// AddEvent adds a domain event
func (t *Template) AddEvent(event domain.DomainEvent) {
	t.events = append(t.events, event)
}

// Events returns all domain events
func (t *Template) Events() []domain.DomainEvent {
	return t.events
}

// ClearEvents clears all domain events
func (t *Template) ClearEvents() {
	t.events = make([]domain.DomainEvent, 0)
}
