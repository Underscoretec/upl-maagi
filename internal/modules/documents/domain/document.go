package domain

import (
	"fmt"
	"time"

	"maagi/internal/shared/domain"
)

// Document represents a generated document (invoice, contract, etc.)
type Document struct {
	ID              domain.ID    `json:"id"`
	TenantID        domain.ID    `json:"tenant_id"`       // Multi-tenant isolation
	DocumentNumber  string       `json:"document_number"` // Human-readable number (INV-2025-001)
	DocumentType    DocumentType `json:"document_type"`
	TemplateID      domain.ID    `json:"template_id"`      // Template used for generation
	TemplateVersion int          `json:"template_version"` // Template version snapshot

	// Metadata
	Title       string `json:"title"`
	Description string `json:"description,omitempty"`
	Language    string `json:"language"` // 'en' or 'fr'

	// Content
	HTMLContent string `json:"html_content,omitempty"` // Rendered HTML
	PDFPath     string `json:"pdf_path,omitempty"`     // S3 (Garage) path to the PDF
	FileSize    int64  `json:"file_size,omitempty"`    // Bytes
	// CurrentRevision is the revision downloads serve (DocumentRevision.Revision);
	// 0 for a document issued before revisions existed.
	CurrentRevision int `json:"current_revision,omitempty"`

	// Status
	Status      DocumentStatus `json:"status"`
	GeneratedAt time.Time      `json:"generated_at"`
	SentAt      *time.Time     `json:"sent_at,omitempty"`
	ArchivedAt  *time.Time     `json:"archived_at,omitempty"`

	// Entity context for document identification and hub display
	EntityContext *DocumentEntityContext `json:"entity_context,omitempty"`

	// Relationships
	RelatedEntity string    `json:"related_entity,omitempty"` // e.g., "invoice:123", "lease:456"
	GeneratedBy   domain.ID `json:"generated_by"`             // User who triggered generation

	// Audit
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	// Domain events
	events []domain.DomainEvent `json:"-"`
}

// DocumentEntityContext provides structured metadata about the entity a document relates to.
// Populated by assemblers during document generation and stored in the database for
// efficient querying and display in the Document Hub.
type DocumentEntityContext struct {
	EntityType   string `json:"entity_type"`             // "lease", "owner", "invoice"
	EntityID     string `json:"entity_id"`               // UUID of the entity
	EntityCode   string `json:"entity_code"`             // "R-JJ99Z", "P-WXG7A" (renter/owner code)
	PropertyName string `json:"property_name,omitempty"` // "Appartement 4 pièces (Immeuble IMPALA)"
	PersonName   string `json:"person_name,omitempty"`   // "Ndzie Claudia Maria Aboudi"
	PersonType   string `json:"person_type,omitempty"`   // "renter", "owner", "client"
	LeaseNumber  string `json:"lease_number,omitempty"`  // "LSE-20260404-d83468dc"
	BillingMonth string `json:"billing_month,omitempty"` // "04-2026" (MM-YYYY)
	// DocumentNumber, when set by an assembler, is used verbatim as the document's
	// number instead of the documents-module sequence — e.g. the renter statement's
	// official AVIS- number, so the Hub matches the statement record.
	DocumentNumber string `json:"document_number,omitempty"`
}

// NewDocument creates a new document
func NewDocument(
	tenantID domain.ID,
	documentType DocumentType,
	templateID domain.ID,
	templateVersion int,
	title string,
	language string,
	relatedEntity string,
	generatedBy domain.ID,
) (*Document, error) {
	if tenantID.IsEmpty() {
		return nil, domain.NewValidationError("tenant_id", "tenant ID is required")
	}

	if !documentType.IsValid() {
		return nil, domain.NewValidationError("document_type", "invalid document type")
	}

	if templateID.IsEmpty() {
		return nil, domain.NewValidationError("template_id", "template ID is required")
	}

	if language != "en" && language != "fr" {
		return nil, domain.NewValidationError("language", "language must be 'en' or 'fr'")
	}

	now := time.Now().UTC()
	doc := &Document{
		ID:              domain.NewID(),
		TenantID:        tenantID,
		DocumentType:    documentType,
		TemplateID:      templateID,
		TemplateVersion: templateVersion,
		Title:           title,
		Language:        language,
		Status:          StatusDraft,
		RelatedEntity:   relatedEntity,
		GeneratedBy:     generatedBy,
		GeneratedAt:     now,
		CreatedAt:       now,
		UpdatedAt:       now,
		events:          make([]domain.DomainEvent, 0),
	}

	doc.AddEvent(NewDocumentCreatedEvent(doc))
	return doc, nil
}

// GenerateDocumentNumber generates a unique document number
func (d *Document) GenerateDocumentNumber(prefix string, sequence int) {
	d.DocumentNumber = formatDocumentNumber(prefix, d.DocumentType, sequence, d.GeneratedAt)
	d.UpdatedAt = time.Now().UTC()
}

// SetContent sets the HTML and PDF content
func (d *Document) SetContent(htmlContent string, pdfPath string, fileSize int64) error {
	if htmlContent == "" {
		return domain.NewValidationError("html_content", "HTML content is required")
	}

	if pdfPath == "" {
		return domain.NewValidationError("pdf_path", "PDF path is required")
	}

	d.HTMLContent = htmlContent
	d.PDFPath = pdfPath
	d.FileSize = fileSize
	// A new render doesn't undo what happened to the document: one already
	// sent, archived or voided keeps that status.
	if d.Status != StatusSent && d.Status != StatusArchived && d.Status != StatusVoided {
		d.Status = StatusGenerated
	}
	d.UpdatedAt = time.Now().UTC()

	d.AddEvent(NewDocumentGeneratedEvent(d))
	return nil
}

// MarkAsSent marks the document as sent
func (d *Document) MarkAsSent() error {
	if d.Status != StatusGenerated {
		return domain.NewBusinessLogicError("document_status", "document must be in generated status to be sent")
	}

	now := time.Now().UTC()
	d.Status = StatusSent
	d.SentAt = &now
	d.UpdatedAt = now

	d.AddEvent(NewDocumentSentEvent(d))
	return nil
}

// Void marks the document as voided (e.g., when replaced by a regenerated version).
// Voided documents remain in the database for audit trail.
func (d *Document) Void(reason string) error {
	if d.Status == StatusVoided {
		return domain.NewBusinessLogicError("document_status", "document is already voided")
	}
	if d.Status != StatusGenerated && d.Status != StatusSent {
		return domain.NewBusinessLogicError("document_status", "only generated or sent documents can be voided")
	}

	d.Status = StatusVoided
	d.Description = reason // Store void reason in description
	d.UpdatedAt = time.Now().UTC()

	return nil
}

// Archive archives the document
func (d *Document) Archive() error {
	if d.Status == StatusArchived {
		return domain.NewBusinessLogicError("document_status", "document is already archived")
	}

	now := time.Now().UTC()
	d.Status = StatusArchived
	d.ArchivedAt = &now
	d.UpdatedAt = now

	d.AddEvent(NewDocumentArchivedEvent(d))
	return nil
}

// AddEvent adds a domain event
func (d *Document) AddEvent(event domain.DomainEvent) {
	d.events = append(d.events, event)
}

// Events returns all domain events
func (d *Document) Events() []domain.DomainEvent {
	return d.events
}

// ClearEvents clears all domain events
func (d *Document) ClearEvents() {
	d.events = make([]domain.DomainEvent, 0)
}

// defaultPrefixForType returns the document number prefix for a given document type.
func defaultPrefixForType(docType DocumentType) string {
	switch docType {
	case TypeInvoice:
		return "INV"
	case TypeStatement, TypeTaxStatement:
		return "STMT"
	case TypeLease:
		return "LEASE"
	case TypeContract:
		return "CONT"
	case TypeReceipt:
		return "REC"
	case TypeLetter:
		return "LTR"
	case TypeNotice:
		return "NOT"
	case TypeReport:
		return "RPT"
	case TypeWorkOrder:
		return "WO"
	case TypeInspection:
		return "INSP"
	case TypeProposalInvoice:
		return "PROP"
	case TypeRenterStatement:
		return "AVIS"
	case TypeRentNotice:
		return "AVIS"
	case TypeRenterAccountStatement:
		return "REL"
	case TypeMoveConditionReport:
		return "EDL"
	case TypeMoveOutSettlement:
		return "STC"
	default:
		return "DOC"
	}
}

// Helper function to format document numbers
func formatDocumentNumber(prefix string, docType DocumentType, sequence int, date time.Time) string {
	if prefix == "" {
		prefix = defaultPrefixForType(docType)
	}

	return formatNumber(prefix, date.Year(), sequence)
}

func formatNumber(prefix string, year, sequence int) string {
	return fmt.Sprintf("%s-%03d-%d", prefix, sequence, year)
}

// GenerateDocumentNumberWithContext generates a document number with entity context.
// Monthly documents:   INV-R-JJ99Z-04-2026-001
// Non-periodic docs:   LEASE-R-JJ99Z-001
// Work orders:         WO-S3KS6-APT2B-001
// Fallback (no entity code): INV-001-2026
//
// The billingMonth parameter must be in "MM-YYYY" format when provided.
func (d *Document) GenerateDocumentNumberWithContext(prefix, entityCode, billingMonth string, sequence int) {
	// Derive prefix from document type if not provided
	if prefix == "" {
		prefix = defaultPrefixForType(d.DocumentType)
	}

	if entityCode == "" {
		// Fallback to legacy format: PREFIX-SEQ-YEAR
		d.DocumentNumber = fmt.Sprintf("%s-%03d-%d", prefix, sequence, d.GeneratedAt.Year())
	} else if billingMonth != "" {
		// Monthly format: PREFIX-ENTITY-MM-YYYY-SEQ
		d.DocumentNumber = fmt.Sprintf("%s-%s-%s-%03d", prefix, entityCode, billingMonth, sequence)
	} else {
		// Non-periodic: PREFIX-ENTITY-SEQ
		d.DocumentNumber = fmt.Sprintf("%s-%s-%03d", prefix, entityCode, sequence)
	}
	d.UpdatedAt = time.Now().UTC()
}

func formatString(format string, args ...interface{}) string {
	result := ""
	for i, arg := range args {
		if i == 0 {
			result = format
		}
		switch v := arg.(type) {
		case string:
			result = replaceFirst(result, "%s", v)
		case int:
			if containsSubstring(result, "%05d") {
				result = replaceFirst(result, "%05d", padLeft(intToString(v), 5, '0'))
			} else if containsSubstring(result, "%04d") {
				result = replaceFirst(result, "%04d", padLeft(intToString(v), 4, '0'))
			} else {
				result = replaceFirst(result, "%d", intToString(v))
			}
		}
	}
	return result
}

func intToString(i int) string {
	if i == 0 {
		return "0"
	}
	negative := i < 0
	if negative {
		i = -i
	}
	result := ""
	for i > 0 {
		result = string(rune('0'+(i%10))) + result
		i /= 10
	}
	if negative {
		result = "-" + result
	}
	return result
}

func padLeft(s string, length int, pad rune) string {
	if len(s) >= length {
		return s
	}
	padding := ""
	for i := 0; i < length-len(s); i++ {
		padding += string(pad)
	}
	return padding + s
}

func replaceFirst(s, old, new string) string {
	index := indexOfSubstring(s, old)
	if index == -1 {
		return s
	}
	return s[:index] + new + s[index+len(old):]
}

func indexOfSubstring(s, substr string) int {
	if len(substr) == 0 {
		return 0
	}
	for i := 0; i <= len(s)-len(substr); i++ {
		match := true
		for j := 0; j < len(substr); j++ {
			if s[i+j] != substr[j] {
				match = false
				break
			}
		}
		if match {
			return i
		}
	}
	return -1
}

func containsSubstring(s, substr string) bool {
	return indexOfSubstring(s, substr) != -1
}
