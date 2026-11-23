package domain

import (
	"time"

	"maagi/internal/shared/domain"
)

// TemplateVersion represents a specific version of a template
type TemplateVersion struct {
	ID            domain.ID `json:"id"`
	TemplateID    domain.ID `json:"template_id"`
	VersionNumber int       `json:"version_number"`

	// Content
	HTMLTemplate   string `json:"html_template"` // Handlebars template
	CSSContent     string `json:"css_content,omitempty"` // Custom CSS
	HeaderTemplate string `json:"header_template,omitempty"` // Header HTML
	FooterTemplate string `json:"footer_template,omitempty"` // Footer HTML

	// Metadata
	ChangeLog string `json:"change_log,omitempty"` // What changed in this version

	// Status
	Status VersionStatus `json:"status"` // draft, published, archived

	// Audit
	PublishedAt *time.Time `json:"published_at,omitempty"`
	PublishedBy domain.ID  `json:"published_by,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	CreatedBy   domain.ID  `json:"created_by"`
}

// NewTemplateVersion creates a new template version
func NewTemplateVersion(
	templateID domain.ID,
	versionNumber int,
	htmlTemplate string,
	createdBy domain.ID,
) (*TemplateVersion, error) {
	if templateID.IsEmpty() {
		return nil, domain.NewValidationError("template_id", "template ID is required")
	}

	if htmlTemplate == "" {
		return nil, domain.NewValidationError("html_template", "HTML template is required")
	}

	if versionNumber < 1 {
		return nil, domain.NewValidationError("version_number", "version number must be positive")
	}

	version := &TemplateVersion{
		ID:            domain.NewID(),
		TemplateID:    templateID,
		VersionNumber: versionNumber,
		HTMLTemplate:  htmlTemplate,
		Status:        VersionDraft,
		CreatedAt:     time.Now().UTC(),
		CreatedBy:     createdBy,
	}

	return version, nil
}

// Publish publishes the template version.
// This is idempotent — calling Publish on an already-published version is a no-op.
func (tv *TemplateVersion) Publish(publishedBy domain.ID) error {
	if tv.Status == VersionPublished {
		return nil // Already published — idempotent
	}

	now := time.Now().UTC()
	tv.Status = VersionPublished
	tv.PublishedAt = &now
	tv.PublishedBy = publishedBy
	return nil
}

// Archive archives the template version
func (tv *TemplateVersion) Archive() error {
	if tv.Status == VersionArchived {
		return domain.NewBusinessLogicError("version_status", "version is already archived")
	}

	tv.Status = VersionArchived
	return nil
}

// UpdateContent updates the template version content
func (tv *TemplateVersion) UpdateContent(htmlTemplate, cssContent, headerTemplate, footerTemplate, changeLog string) error {
	if tv.Status == VersionPublished {
		return domain.NewBusinessLogicError("version_update", "published versions cannot be updated")
	}

	if htmlTemplate != "" {
		tv.HTMLTemplate = htmlTemplate
	}
	tv.CSSContent = cssContent
	tv.HeaderTemplate = headerTemplate
	tv.FooterTemplate = footerTemplate
	tv.ChangeLog = changeLog

	return nil
}

// ValidationError represents a template validation error
type ValidationError struct {
	Line    int
	Column  int
	Message string
}

// SecurityIssue represents a template security issue
type SecurityIssue struct {
	Severity string // "critical", "high", "medium", "low"
	Message  string
	Line     int
}
