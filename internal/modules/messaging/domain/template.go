package domain

import (
	"encoding/json"
	"errors"
	"regexp"
	"strings"
	"time"

	"maagi/internal/shared/domain"
)

// TemplateCategory represents the category of a message template
type TemplateCategory string

const (
	TemplateCategoryWelcome         TemplateCategory = "welcome"
	TemplateCategoryPaymentReminder TemplateCategory = "payment_reminder"
	TemplateCategoryMaintenance     TemplateCategory = "maintenance"
	TemplateCategoryLease           TemplateCategory = "lease"
	TemplateCategoryGeneral         TemplateCategory = "general"
	TemplateCategoryMarketing       TemplateCategory = "marketing"
	TemplateCategoryEmergency       TemplateCategory = "emergency"
)

// IsValid checks if the template category is valid
func (tc TemplateCategory) IsValid() bool {
	switch tc {
	case TemplateCategoryWelcome, TemplateCategoryPaymentReminder, TemplateCategoryMaintenance,
		TemplateCategoryLease, TemplateCategoryGeneral, TemplateCategoryMarketing, TemplateCategoryEmergency:
		return true
	}
	return false
}

// TemplateContentType represents the content type of a template
type TemplateContentType string

const (
	TemplateContentTypeText     TemplateContentType = "text"
	TemplateContentTypeHTML     TemplateContentType = "html"
	TemplateContentTypeMarkdown TemplateContentType = "markdown"
)

// IsValid checks if the template content type is valid
func (tct TemplateContentType) IsValid() bool {
	switch tct {
	case TemplateContentTypeText, TemplateContentTypeHTML, TemplateContentTypeMarkdown:
		return true
	}
	return false
}

// TemplateVariable represents a variable in a template
type TemplateVariable struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Required    bool   `json:"required"`
	Default     string `json:"default,omitempty"`
}

// TemplateVariables is a slice of TemplateVariable that supports GORM serialization
type TemplateVariables []TemplateVariable

// Scan implements sql.Scanner for GORM
func (tv *TemplateVariables) Scan(value interface{}) error {
	if value == nil {
		*tv = make([]TemplateVariable, 0)
		return nil
	}

	switch v := value.(type) {
	case []byte:
		return json.Unmarshal(v, tv)
	case string:
		return json.Unmarshal([]byte(v), tv)
	default:
		return errors.New("unsupported type for TemplateVariables")
	}
}

// Value implements driver.Valuer for GORM
func (tv TemplateVariables) Value() (interface{}, error) {
	if tv == nil {
		return "[]", nil
	}
	return json.Marshal(tv)
}

// Tags is a slice of strings for template tags
type Tags []string

// Scan implements sql.Scanner for GORM
func (t *Tags) Scan(value interface{}) error {
	if value == nil {
		*t = make([]string, 0)
		return nil
	}

	switch v := value.(type) {
	case []byte:
		return json.Unmarshal(v, t)
	case string:
		return json.Unmarshal([]byte(v), t)
	default:
		return errors.New("unsupported type for Tags")
	}
}

// Value implements driver.Valuer for GORM
func (t Tags) Value() (interface{}, error) {
	if t == nil {
		return "[]", nil
	}
	return json.Marshal(t)
}

// Template represents a message template (aggregate root)
type Template struct {
	// Core fields
	ID        domain.ID  `json:"id"`
	TenantID  domain.ID  `json:"tenant_id"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at,omitempty"`
	CreatedBy domain.ID  `json:"created_by"`
	UpdatedBy domain.ID  `json:"updated_by"`
	Version   int        `json:"version"`

	// Template metadata
	Name        string           `json:"name"`
	Slug        string           `json:"slug"`
	Category    TemplateCategory `json:"category"`
	Description string           `json:"description,omitempty"`

	// Template content
	Subject     string              `json:"subject,omitempty"`
	Content     string              `json:"content"`
	ContentType TemplateContentType `json:"content_type"`

	// Variables
	Variables TemplateVariables `json:"variables"`

	// Status
	IsActive   bool `json:"is_active"`
	IsSystem   bool `json:"is_system"`
	UsageCount int  `json:"usage_count"`

	// Metadata
	Tags     Tags           `json:"tags,omitempty"`
	Metadata domain.JSONMap `json:"metadata,omitempty"`

	// Domain events (in-memory only)
	events []domain.DomainEvent
}

// TableName returns the database table name
func (Template) TableName() string {
	return "messaging.message_templates"
}

// NewTemplate creates a new template
func NewTemplate(tenantID, createdBy domain.ID, name string, category TemplateCategory, content string) (*Template, error) {
	if tenantID.IsEmpty() {
		return nil, errors.New("tenant ID is required")
	}
	if createdBy.IsEmpty() {
		return nil, errors.New("created by user ID is required")
	}
	if name == "" {
		return nil, errors.New("name is required")
	}
	if !category.IsValid() {
		return nil, errors.New("invalid category")
	}
	if content == "" {
		return nil, errors.New("content is required")
	}

	now := time.Now().UTC()
	tpl := &Template{
		ID:          domain.NewID(),
		TenantID:    tenantID,
		CreatedAt:   now,
		UpdatedAt:   now,
		CreatedBy:   createdBy,
		UpdatedBy:   createdBy,
		Version:     1,
		Name:        name,
		Slug:        generateSlug(name),
		Category:    category,
		Content:     content,
		ContentType: TemplateContentTypeText,
		Variables:   make([]TemplateVariable, 0),
		IsActive:    true,
		IsSystem:    false,
		UsageCount:  0,
		Tags:        make([]string, 0),
		Metadata:    make(domain.JSONMap),
		events:      make([]domain.DomainEvent, 0),
	}

	// Extract variables from content
	tpl.extractVariables()

	tpl.AddEvent(NewTemplateCreatedEvent(tpl.ID, tenantID, createdBy, name, category))
	return tpl, nil
}

// generateSlug generates a URL-friendly slug from a name
func generateSlug(name string) string {
	// Convert to lowercase
	slug := strings.ToLower(name)

	// Replace spaces with hyphens
	slug = strings.ReplaceAll(slug, " ", "-")

	// Remove any character that is not alphanumeric or hyphen
	reg := regexp.MustCompile("[^a-z0-9-]")
	slug = reg.ReplaceAllString(slug, "")

	// Remove multiple consecutive hyphens
	reg = regexp.MustCompile("-+")
	slug = reg.ReplaceAllString(slug, "-")

	// Trim hyphens from start and end
	slug = strings.Trim(slug, "-")

	return slug
}

// extractVariables extracts variable placeholders from the content
func (t *Template) extractVariables() {
	// Match {{variable_name}} pattern
	reg := regexp.MustCompile(`\{\{([^}]+)\}\}`)
	matches := reg.FindAllStringSubmatch(t.Content, -1)

	seen := make(map[string]bool)
	variables := make([]TemplateVariable, 0)

	for _, match := range matches {
		if len(match) > 1 {
			varName := strings.TrimSpace(match[1])
			if !seen[varName] {
				seen[varName] = true
				variables = append(variables, TemplateVariable{
					Name:        varName,
					Description: "",
					Required:    true,
					Default:     "",
				})
			}
		}
	}

	t.Variables = variables
}

// Validate validates the template entity
func (t *Template) Validate() error {
	if t.TenantID.IsEmpty() {
		return errors.New("tenant ID is required")
	}
	if t.CreatedBy.IsEmpty() {
		return errors.New("created by user ID is required")
	}
	if t.Name == "" {
		return errors.New("name is required")
	}
	if t.Slug == "" {
		return errors.New("slug is required")
	}
	if !t.Category.IsValid() {
		return errors.New("invalid category")
	}
	if t.Content == "" {
		return errors.New("content is required")
	}
	if !t.ContentType.IsValid() {
		return errors.New("invalid content type")
	}
	return nil
}

// UpdateContent updates the template content
func (t *Template) UpdateContent(content string, userID domain.ID) error {
	if t.IsSystem {
		return errors.New("cannot modify system templates")
	}
	if content == "" {
		return errors.New("content is required")
	}

	t.Content = content
	t.UpdatedBy = userID
	t.UpdatedAt = time.Now().UTC()
	t.IncrementVersion()

	// Re-extract variables
	t.extractVariables()

	t.AddEvent(NewTemplateUpdatedEvent(t.ID, t.TenantID, userID))
	return nil
}

// UpdateName updates the template name
func (t *Template) UpdateName(name string, userID domain.ID) error {
	if t.IsSystem {
		return errors.New("cannot modify system templates")
	}
	if name == "" {
		return errors.New("name is required")
	}

	t.Name = name
	t.Slug = generateSlug(name)
	t.UpdatedBy = userID
	t.UpdatedAt = time.Now().UTC()
	t.IncrementVersion()
	return nil
}

// SetSubject sets the template subject
func (t *Template) SetSubject(subject string, userID domain.ID) {
	t.Subject = subject
	t.UpdatedBy = userID
	t.UpdatedAt = time.Now().UTC()
}

// SetDescription sets the template description
func (t *Template) SetDescription(description string, userID domain.ID) {
	t.Description = description
	t.UpdatedBy = userID
	t.UpdatedAt = time.Now().UTC()
}

// SetContentType sets the content type
func (t *Template) SetContentType(contentType TemplateContentType, userID domain.ID) error {
	if !contentType.IsValid() {
		return errors.New("invalid content type")
	}
	t.ContentType = contentType
	t.UpdatedBy = userID
	t.UpdatedAt = time.Now().UTC()
	return nil
}

// AddVariable adds a variable definition to the template
func (t *Template) AddVariable(variable TemplateVariable) {
	// Check if variable already exists
	for i, v := range t.Variables {
		if v.Name == variable.Name {
			t.Variables[i] = variable
			t.UpdatedAt = time.Now().UTC()
			return
		}
	}
	t.Variables = append(t.Variables, variable)
	t.UpdatedAt = time.Now().UTC()
}

// RemoveVariable removes a variable definition
func (t *Template) RemoveVariable(name string) bool {
	for i, v := range t.Variables {
		if v.Name == name {
			t.Variables = append(t.Variables[:i], t.Variables[i+1:]...)
			t.UpdatedAt = time.Now().UTC()
			return true
		}
	}
	return false
}

// Activate activates the template
func (t *Template) Activate(userID domain.ID) {
	if !t.IsActive {
		t.IsActive = true
		t.UpdatedBy = userID
		t.UpdatedAt = time.Now().UTC()
		t.IncrementVersion()
	}
}

// Deactivate deactivates the template
func (t *Template) Deactivate(userID domain.ID) {
	if t.IsActive {
		t.IsActive = false
		t.UpdatedBy = userID
		t.UpdatedAt = time.Now().UTC()
		t.IncrementVersion()
	}
}

// IncrementUsage increments the usage count
func (t *Template) IncrementUsage() {
	t.UsageCount++
	t.UpdatedAt = time.Now().UTC()
}

// AddTag adds a tag to the template
func (t *Template) AddTag(tag string) {
	tag = strings.TrimSpace(strings.ToLower(tag))
	if tag == "" {
		return
	}

	// Check if tag already exists
	for _, existing := range t.Tags {
		if existing == tag {
			return
		}
	}

	t.Tags = append(t.Tags, tag)
	t.UpdatedAt = time.Now().UTC()
}

// RemoveTag removes a tag from the template
func (t *Template) RemoveTag(tag string) bool {
	tag = strings.TrimSpace(strings.ToLower(tag))
	for i, existing := range t.Tags {
		if existing == tag {
			t.Tags = append(t.Tags[:i], t.Tags[i+1:]...)
			t.UpdatedAt = time.Now().UTC()
			return true
		}
	}
	return false
}

// Render renders the template with the given variables
func (t *Template) Render(variables map[string]string) (string, error) {
	content := t.Content

	// Check for required variables
	for _, v := range t.Variables {
		value, exists := variables[v.Name]
		if !exists || value == "" {
			if v.Required && v.Default == "" {
				return "", errors.New("missing required variable: " + v.Name)
			}
			if v.Default != "" {
				value = v.Default
			}
		}

		// Replace {{variable_name}} with value
		placeholder := "{{" + v.Name + "}}"
		content = strings.ReplaceAll(content, placeholder, value)
	}

	return content, nil
}

// RenderSubject renders the subject with the given variables
func (t *Template) RenderSubject(variables map[string]string) string {
	if t.Subject == "" {
		return ""
	}

	subject := t.Subject
	for name, value := range variables {
		placeholder := "{{" + name + "}}"
		subject = strings.ReplaceAll(subject, placeholder, value)
	}

	return subject
}

// IncrementVersion increments the version for optimistic locking
func (t *Template) IncrementVersion() {
	t.Version++
}

// AddEvent adds a domain event
func (t *Template) AddEvent(event domain.DomainEvent) {
	t.events = append(t.events, event)
}

// GetEvents returns all domain events
func (t *Template) GetEvents() []domain.DomainEvent {
	return t.events
}

// ClearEvents clears all domain events
func (t *Template) ClearEvents() {
	t.events = make([]domain.DomainEvent, 0)
}

// TemplateFilters represents filters for querying templates
type TemplateFilters struct {
	Category *TemplateCategory
	IsActive *bool
	Search   *string
	Tags     []string
	Page     int
	Limit    int
}

// NewTemplateFilters creates a new TemplateFilters with defaults
func NewTemplateFilters() TemplateFilters {
	return TemplateFilters{
		Page:  1,
		Limit: 20,
	}
}
