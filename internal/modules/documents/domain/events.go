package domain

import (
	sharedDomain "maagi/internal/shared/domain"
)

// Event type constants
const (
	EventTypeDocumentCreated   = "document.created"
	EventTypeDocumentGenerated = "document.generated"
	EventTypeDocumentSent      = "document.sent"
	EventTypeDocumentArchived  = "document.archived"
	EventTypeTemplateCreated   = "template.created"
	EventTypeTemplatePublished = "template.published"
)

// DocumentCreatedEvent is emitted when a new document entity is created
type DocumentCreatedEvent struct {
	sharedDomain.BaseDomainEvent
	DocumentType string `json:"document_type"`
}

// NewDocumentCreatedEvent creates a new DocumentCreatedEvent from a Document entity
func NewDocumentCreatedEvent(doc *Document) DocumentCreatedEvent {
	event := DocumentCreatedEvent{
		BaseDomainEvent: sharedDomain.NewBaseDomainEvent(
			EventTypeDocumentCreated,
			doc.ID,
			"Document",
			doc.GeneratedBy,
			doc.TenantID,
		),
		DocumentType: string(doc.DocumentType),
	}

	event.Payload["document_type"] = string(doc.DocumentType)

	return event
}

// DocumentGeneratedEvent is emitted when a document PDF is generated
type DocumentGeneratedEvent struct {
	sharedDomain.BaseDomainEvent
	DocumentNumber string `json:"document_number"`
	DocumentType   string `json:"document_type"`
	PDFPath        string `json:"pdf_path"`
}

// NewDocumentGeneratedEvent creates a DocumentGeneratedEvent from a Document entity
// Called by the Document aggregate when marking status as Generated
func NewDocumentGeneratedEvent(doc *Document) DocumentGeneratedEvent {
	event := DocumentGeneratedEvent{
		BaseDomainEvent: sharedDomain.NewBaseDomainEvent(
			EventTypeDocumentGenerated,
			doc.ID,
			"Document",
			doc.GeneratedBy,
			doc.TenantID,
		),
		DocumentNumber: doc.DocumentNumber,
		DocumentType:   string(doc.DocumentType),
		PDFPath:        doc.PDFPath,
	}

	event.Payload["document_number"] = doc.DocumentNumber
	event.Payload["document_type"] = string(doc.DocumentType)
	event.Payload["pdf_path"] = doc.PDFPath

	return event
}

// NewDocumentGeneratedEventFromParams creates a DocumentGeneratedEvent from explicit parameters
// Called by the service layer when publishing events outside the aggregate
func NewDocumentGeneratedEventFromParams(documentID, tenantID, generatedBy sharedDomain.ID, documentNumber string, documentType DocumentType, pdfPath string) DocumentGeneratedEvent {
	event := DocumentGeneratedEvent{
		BaseDomainEvent: sharedDomain.NewBaseDomainEvent(
			EventTypeDocumentGenerated,
			documentID,
			"Document",
			generatedBy,
			tenantID,
		),
		DocumentNumber: documentNumber,
		DocumentType:   string(documentType),
		PDFPath:        pdfPath,
	}

	event.Payload["document_number"] = documentNumber
	event.Payload["document_type"] = string(documentType)
	event.Payload["pdf_path"] = pdfPath

	return event
}

// DocumentSentEvent is emitted when a document is sent to a recipient
type DocumentSentEvent struct {
	sharedDomain.BaseDomainEvent
	Recipient      string `json:"recipient"`
	DocumentNumber string `json:"document_number"`
}

// NewDocumentSentEvent creates a DocumentSentEvent from a Document entity
// Called by the Document aggregate when marking as sent
func NewDocumentSentEvent(doc *Document) DocumentSentEvent {
	event := DocumentSentEvent{
		BaseDomainEvent: sharedDomain.NewBaseDomainEvent(
			EventTypeDocumentSent,
			doc.ID,
			"Document",
			doc.GeneratedBy,
			doc.TenantID,
		),
		DocumentNumber: doc.DocumentNumber,
	}

	event.Payload["document_number"] = doc.DocumentNumber

	return event
}

// NewDocumentSentEventFromParams creates a DocumentSentEvent from explicit parameters
func NewDocumentSentEventFromParams(documentID, tenantID, sentBy sharedDomain.ID, recipient, documentNumber string) DocumentSentEvent {
	event := DocumentSentEvent{
		BaseDomainEvent: sharedDomain.NewBaseDomainEvent(
			EventTypeDocumentSent,
			documentID,
			"Document",
			sentBy,
			tenantID,
		),
		Recipient:      recipient,
		DocumentNumber: documentNumber,
	}

	event.Payload["recipient"] = recipient
	event.Payload["document_number"] = documentNumber

	return event
}

// DocumentArchivedEvent is emitted when a document is archived
type DocumentArchivedEvent struct {
	sharedDomain.BaseDomainEvent
	DocumentNumber string `json:"document_number"`
}

// NewDocumentArchivedEvent creates a DocumentArchivedEvent from a Document entity
func NewDocumentArchivedEvent(doc *Document) DocumentArchivedEvent {
	event := DocumentArchivedEvent{
		BaseDomainEvent: sharedDomain.NewBaseDomainEvent(
			EventTypeDocumentArchived,
			doc.ID,
			"Document",
			doc.GeneratedBy,
			doc.TenantID,
		),
		DocumentNumber: doc.DocumentNumber,
	}

	event.Payload["document_number"] = doc.DocumentNumber

	return event
}

// NewDocumentArchivedEventFromParams creates a DocumentArchivedEvent from explicit parameters
func NewDocumentArchivedEventFromParams(documentID, tenantID, archivedBy sharedDomain.ID, documentNumber string) DocumentArchivedEvent {
	event := DocumentArchivedEvent{
		BaseDomainEvent: sharedDomain.NewBaseDomainEvent(
			EventTypeDocumentArchived,
			documentID,
			"Document",
			archivedBy,
			tenantID,
		),
		DocumentNumber: documentNumber,
	}

	event.Payload["document_number"] = documentNumber

	return event
}

// TemplateCreatedEvent is emitted when a new template is created
type TemplateCreatedEvent struct {
	sharedDomain.BaseDomainEvent
	TemplateName string `json:"template_name"`
	DocumentType string `json:"document_type"`
}

// NewTemplateCreatedEvent creates a new TemplateCreatedEvent from a Template entity
func NewTemplateCreatedEvent(template *Template) TemplateCreatedEvent {
	event := TemplateCreatedEvent{
		BaseDomainEvent: sharedDomain.NewBaseDomainEvent(
			EventTypeTemplateCreated,
			template.ID,
			"Template",
			template.CreatedBy,
			template.TenantID,
		),
		TemplateName: template.Name,
		DocumentType: string(template.DocumentType),
	}

	event.Payload["template_name"] = template.Name
	event.Payload["document_type"] = string(template.DocumentType)

	return event
}

// TemplatePublishedEvent is emitted when a template version is published
type TemplatePublishedEvent struct {
	sharedDomain.BaseDomainEvent
	TemplateName  string `json:"template_name"`
	DocumentType  string `json:"document_type"`
	VersionNumber int    `json:"version_number"`
}

// NewTemplatePublishedEvent creates a TemplatePublishedEvent from a Template entity
func NewTemplatePublishedEvent(template *Template, publishedBy sharedDomain.ID) TemplatePublishedEvent {
	event := TemplatePublishedEvent{
		BaseDomainEvent: sharedDomain.NewBaseDomainEvent(
			EventTypeTemplatePublished,
			template.ID,
			"Template",
			publishedBy,
			template.TenantID,
		),
		TemplateName:  template.Name,
		DocumentType:  string(template.DocumentType),
		VersionNumber: template.VersionNumber,
	}

	event.Payload["template_name"] = template.Name
	event.Payload["document_type"] = string(template.DocumentType)
	event.Payload["version_number"] = template.VersionNumber

	return event
}
