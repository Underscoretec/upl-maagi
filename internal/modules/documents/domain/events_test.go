package domain

import (
	"testing"
	"time"

	sharedDomain "maagi/internal/shared/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestEventTypeConstants verifies all event type string constants
func TestEventTypeConstants(t *testing.T) {
	tests := []struct {
		name     string
		constant string
		expected string
	}{
		{"DocumentCreated", EventTypeDocumentCreated, "document.created"},
		{"DocumentGenerated", EventTypeDocumentGenerated, "document.generated"},
		{"DocumentSent", EventTypeDocumentSent, "document.sent"},
		{"DocumentArchived", EventTypeDocumentArchived, "document.archived"},
		{"TemplateCreated", EventTypeTemplateCreated, "template.created"},
		{"TemplatePublished", EventTypeTemplatePublished, "template.published"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.constant)
		})
	}
}

// TestNewDocumentCreatedEvent verifies DocumentCreatedEvent creation from Document entity
func TestNewDocumentCreatedEvent(t *testing.T) {
	// Setup test document
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	now := time.Now()
	doc := &Document{
		ID:             sharedDomain.NewID(),
		TenantID:       tenantID,
		DocumentNumber: "DOC-2026-001",
		DocumentType:   TypeInvoice,
		Status:         StatusDraft,
		GeneratedBy:    userID,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	// Create event
	event := NewDocumentCreatedEvent(doc)

	// Assertions
	assert.Equal(t, EventTypeDocumentCreated, event.GetEventType())
	assert.Equal(t, doc.ID, event.GetAggregateID())
	assert.Equal(t, "Document", event.GetAggregateType())
	assert.Equal(t, userID, event.GetUserID())
	assert.Equal(t, tenantID, event.GetTenantID())
	assert.WithinDuration(t, time.Now(), event.GetOccurredAt(), time.Second)

	// Check custom fields
	assert.Equal(t, string(TypeInvoice), event.DocumentType)

	// Check payload
	payload := event.GetPayload().(map[string]interface{})
	assert.Equal(t, string(TypeInvoice), payload["document_type"])
}

// TestNewDocumentGeneratedEvent verifies DocumentGeneratedEvent creation from Document entity
func TestNewDocumentGeneratedEvent(t *testing.T) {
	// Setup test document
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	now := time.Now()
	doc := &Document{
		ID:             sharedDomain.NewID(),
		TenantID:       tenantID,
		DocumentNumber: "INV-2026-001",
		DocumentType:   TypeInvoice,
		Status:         StatusGenerated,
		PDFPath:        "/documents/invoices/inv-2026-001.pdf",
		GeneratedBy:    userID,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	// Create event
	event := NewDocumentGeneratedEvent(doc)

	// Assertions
	assert.Equal(t, EventTypeDocumentGenerated, event.GetEventType())
	assert.Equal(t, doc.ID, event.GetAggregateID())
	assert.Equal(t, "Document", event.GetAggregateType())
	assert.Equal(t, userID, event.GetUserID())
	assert.Equal(t, tenantID, event.GetTenantID())
	assert.WithinDuration(t, time.Now(), event.GetOccurredAt(), time.Second)

	// Check custom fields
	assert.Equal(t, "INV-2026-001", event.DocumentNumber)
	assert.Equal(t, string(TypeInvoice), event.DocumentType)
	assert.Equal(t, "/documents/invoices/inv-2026-001.pdf", event.PDFPath)

	// Check payload
	payload := event.GetPayload().(map[string]interface{})
	assert.Equal(t, "INV-2026-001", payload["document_number"])
	assert.Equal(t, string(TypeInvoice), payload["document_type"])
	assert.Equal(t, "/documents/invoices/inv-2026-001.pdf", payload["pdf_path"])
}

// TestNewDocumentGeneratedEventFromParams verifies event creation from explicit parameters
func TestNewDocumentGeneratedEventFromParams(t *testing.T) {
	// Setup test parameters
	documentID := sharedDomain.NewID()
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	documentNumber := "INV-2026-002"
	documentType := TypeInvoice
	pdfPath := "/documents/invoices/inv-2026-002.pdf"

	// Create event
	event := NewDocumentGeneratedEventFromParams(documentID, tenantID, userID, documentNumber, documentType, pdfPath)

	// Assertions
	assert.Equal(t, EventTypeDocumentGenerated, event.GetEventType())
	assert.Equal(t, documentID, event.GetAggregateID())
	assert.Equal(t, "Document", event.GetAggregateType())
	assert.Equal(t, userID, event.GetUserID())
	assert.Equal(t, tenantID, event.GetTenantID())
	assert.WithinDuration(t, time.Now(), event.GetOccurredAt(), time.Second)

	// Check custom fields
	assert.Equal(t, documentNumber, event.DocumentNumber)
	assert.Equal(t, string(documentType), event.DocumentType)
	assert.Equal(t, pdfPath, event.PDFPath)

	// Check payload
	payload := event.GetPayload().(map[string]interface{})
	assert.Equal(t, documentNumber, payload["document_number"])
	assert.Equal(t, string(documentType), payload["document_type"])
	assert.Equal(t, pdfPath, payload["pdf_path"])
}

// TestNewDocumentSentEvent verifies DocumentSentEvent creation from Document entity
func TestNewDocumentSentEvent(t *testing.T) {
	// Setup test document
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	now := time.Now()
	doc := &Document{
		ID:             sharedDomain.NewID(),
		TenantID:       tenantID,
		DocumentNumber: "INV-2026-003",
		DocumentType:   TypeInvoice,
		Status:         StatusSent,
		GeneratedBy:    userID,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	// Create event
	event := NewDocumentSentEvent(doc)

	// Assertions
	assert.Equal(t, EventTypeDocumentSent, event.GetEventType())
	assert.Equal(t, doc.ID, event.GetAggregateID())
	assert.Equal(t, "Document", event.GetAggregateType())
	assert.Equal(t, userID, event.GetUserID())
	assert.Equal(t, tenantID, event.GetTenantID())
	assert.WithinDuration(t, time.Now(), event.GetOccurredAt(), time.Second)

	// Check custom fields
	assert.Equal(t, "INV-2026-003", event.DocumentNumber)

	// Check payload
	payload := event.GetPayload().(map[string]interface{})
	assert.Equal(t, "INV-2026-003", payload["document_number"])
}

// TestNewDocumentSentEventFromParams verifies event creation from explicit parameters
func TestNewDocumentSentEventFromParams(t *testing.T) {
	// Setup test parameters
	documentID := sharedDomain.NewID()
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	recipient := "owner@example.com"
	documentNumber := "INV-2026-004"

	// Create event
	event := NewDocumentSentEventFromParams(documentID, tenantID, userID, recipient, documentNumber)

	// Assertions
	assert.Equal(t, EventTypeDocumentSent, event.GetEventType())
	assert.Equal(t, documentID, event.GetAggregateID())
	assert.Equal(t, "Document", event.GetAggregateType())
	assert.Equal(t, userID, event.GetUserID())
	assert.Equal(t, tenantID, event.GetTenantID())
	assert.WithinDuration(t, time.Now(), event.GetOccurredAt(), time.Second)

	// Check custom fields
	assert.Equal(t, recipient, event.Recipient)
	assert.Equal(t, documentNumber, event.DocumentNumber)

	// Check payload
	payload := event.GetPayload().(map[string]interface{})
	assert.Equal(t, recipient, payload["recipient"])
	assert.Equal(t, documentNumber, payload["document_number"])
}

// TestNewDocumentArchivedEvent verifies DocumentArchivedEvent creation from Document entity
func TestNewDocumentArchivedEvent(t *testing.T) {
	// Setup test document
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	now := time.Now()
	doc := &Document{
		ID:             sharedDomain.NewID(),
		TenantID:       tenantID,
		DocumentNumber: "INV-2026-005",
		DocumentType:   TypeInvoice,
		Status:         StatusArchived,
		GeneratedBy:    userID,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	// Create event
	event := NewDocumentArchivedEvent(doc)

	// Assertions
	assert.Equal(t, EventTypeDocumentArchived, event.GetEventType())
	assert.Equal(t, doc.ID, event.GetAggregateID())
	assert.Equal(t, "Document", event.GetAggregateType())
	assert.Equal(t, userID, event.GetUserID())
	assert.Equal(t, tenantID, event.GetTenantID())
	assert.WithinDuration(t, time.Now(), event.GetOccurredAt(), time.Second)

	// Check custom fields
	assert.Equal(t, "INV-2026-005", event.DocumentNumber)

	// Check payload
	payload := event.GetPayload().(map[string]interface{})
	assert.Equal(t, "INV-2026-005", payload["document_number"])
}

// TestNewDocumentArchivedEventFromParams verifies event creation from explicit parameters
func TestNewDocumentArchivedEventFromParams(t *testing.T) {
	// Setup test parameters
	documentID := sharedDomain.NewID()
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	documentNumber := "INV-2026-006"

	// Create event
	event := NewDocumentArchivedEventFromParams(documentID, tenantID, userID, documentNumber)

	// Assertions
	assert.Equal(t, EventTypeDocumentArchived, event.GetEventType())
	assert.Equal(t, documentID, event.GetAggregateID())
	assert.Equal(t, "Document", event.GetAggregateType())
	assert.Equal(t, userID, event.GetUserID())
	assert.Equal(t, tenantID, event.GetTenantID())
	assert.WithinDuration(t, time.Now(), event.GetOccurredAt(), time.Second)

	// Check custom fields
	assert.Equal(t, documentNumber, event.DocumentNumber)

	// Check payload
	payload := event.GetPayload().(map[string]interface{})
	assert.Equal(t, documentNumber, payload["document_number"])
}

// TestNewTemplateCreatedEvent verifies TemplateCreatedEvent creation from Template entity
func TestNewTemplateCreatedEvent(t *testing.T) {
	// Setup test template
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	now := time.Now()
	template := &Template{
		ID:            sharedDomain.NewID(),
		TenantID:      tenantID,
		Name:          "Standard Invoice Template",
		DocumentType:  TypeInvoice,
		VersionNumber: 1,
		CreatedBy:     userID,
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	// Create event
	event := NewTemplateCreatedEvent(template)

	// Assertions
	assert.Equal(t, EventTypeTemplateCreated, event.GetEventType())
	assert.Equal(t, template.ID, event.GetAggregateID())
	assert.Equal(t, "Template", event.GetAggregateType())
	assert.Equal(t, userID, event.GetUserID())
	assert.Equal(t, tenantID, event.GetTenantID())
	assert.WithinDuration(t, time.Now(), event.GetOccurredAt(), time.Second)

	// Check custom fields
	assert.Equal(t, "Standard Invoice Template", event.TemplateName)
	assert.Equal(t, string(TypeInvoice), event.DocumentType)

	// Check payload
	payload := event.GetPayload().(map[string]interface{})
	assert.Equal(t, "Standard Invoice Template", payload["template_name"])
	assert.Equal(t, string(TypeInvoice), payload["document_type"])
}

// TestNewTemplatePublishedEvent verifies TemplatePublishedEvent creation from Template entity
func TestNewTemplatePublishedEvent(t *testing.T) {
	// Setup test template
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	publishedByID := sharedDomain.NewID()
	now := time.Now()
	template := &Template{
		ID:            sharedDomain.NewID(),
		TenantID:      tenantID,
		Name:          "Published Invoice Template",
		DocumentType:  TypeInvoice,
		VersionNumber: 2,
		CreatedBy:     userID,
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	// Create event
	event := NewTemplatePublishedEvent(template, publishedByID)

	// Assertions
	assert.Equal(t, EventTypeTemplatePublished, event.GetEventType())
	assert.Equal(t, template.ID, event.GetAggregateID())
	assert.Equal(t, "Template", event.GetAggregateType())
	assert.Equal(t, publishedByID, event.GetUserID())
	assert.Equal(t, tenantID, event.GetTenantID())
	assert.WithinDuration(t, time.Now(), event.GetOccurredAt(), time.Second)

	// Check custom fields
	assert.Equal(t, "Published Invoice Template", event.TemplateName)
	assert.Equal(t, string(TypeInvoice), event.DocumentType)
	assert.Equal(t, 2, event.VersionNumber)

	// Check payload
	payload := event.GetPayload().(map[string]interface{})
	assert.Equal(t, "Published Invoice Template", payload["template_name"])
	assert.Equal(t, string(TypeInvoice), payload["document_type"])
	assert.Equal(t, 2, payload["version_number"])
}

// TestDocumentGeneratedEvent_DualConstructors verifies both constructors produce compatible events
func TestDocumentGeneratedEvent_DualConstructors(t *testing.T) {
	// Setup shared data
	documentID := sharedDomain.NewID()
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	documentNumber := "INV-2026-007"
	documentType := TypeInvoice
	pdfPath := "/documents/invoices/inv-2026-007.pdf"

	// Create document entity
	now := time.Now()
	doc := &Document{
		ID:             documentID,
		TenantID:       tenantID,
		DocumentNumber: documentNumber,
		DocumentType:   documentType,
		PDFPath:        pdfPath,
		GeneratedBy:    userID,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	// Create events using both constructors
	eventFromEntity := NewDocumentGeneratedEvent(doc)
	eventFromParams := NewDocumentGeneratedEventFromParams(documentID, tenantID, userID, documentNumber, documentType, pdfPath)

	// Verify both have same core data (not exact equality due to timestamps and event IDs)
	assert.Equal(t, eventFromEntity.GetEventType(), eventFromParams.GetEventType())
	assert.Equal(t, eventFromEntity.GetAggregateID(), eventFromParams.GetAggregateID())
	assert.Equal(t, eventFromEntity.GetAggregateType(), eventFromParams.GetAggregateType())
	assert.Equal(t, eventFromEntity.GetTenantID(), eventFromParams.GetTenantID())
	assert.Equal(t, eventFromEntity.DocumentNumber, eventFromParams.DocumentNumber)
	assert.Equal(t, eventFromEntity.DocumentType, eventFromParams.DocumentType)
	assert.Equal(t, eventFromEntity.PDFPath, eventFromParams.PDFPath)
}

// TestDocumentEvents_PayloadIntegrity verifies payload integrity across all document events
func TestDocumentEvents_PayloadIntegrity(t *testing.T) {
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()

	tests := []struct {
		name         string
		createEvent  func() sharedDomain.DomainEvent
		expectedKeys []string
	}{
		{
			name: "DocumentCreatedEvent",
			createEvent: func() sharedDomain.DomainEvent {
				now := time.Now()
				doc := &Document{
					ID:           sharedDomain.NewID(),
					TenantID:     tenantID,
					DocumentType: TypeInvoice,
					GeneratedBy:  userID,
					CreatedAt:    now,
					UpdatedAt:    now,
				}
				event := NewDocumentCreatedEvent(doc)
				return &event
			},
			expectedKeys: []string{"document_type"},
		},
		{
			name: "DocumentGeneratedEvent",
			createEvent: func() sharedDomain.DomainEvent {
				event := NewDocumentGeneratedEventFromParams(
					sharedDomain.NewID(), tenantID, userID,
					"INV-001", TypeInvoice, "/path/to/pdf",
				)
				return &event
			},
			expectedKeys: []string{"document_number", "document_type", "pdf_path"},
		},
		{
			name: "DocumentSentEvent",
			createEvent: func() sharedDomain.DomainEvent {
				event := NewDocumentSentEventFromParams(
					sharedDomain.NewID(), tenantID, userID,
					"owner@example.com", "INV-002",
				)
				return &event
			},
			expectedKeys: []string{"recipient", "document_number"},
		},
		{
			name: "DocumentArchivedEvent",
			createEvent: func() sharedDomain.DomainEvent {
				event := NewDocumentArchivedEventFromParams(
					sharedDomain.NewID(), tenantID, userID, "INV-003",
				)
				return &event
			},
			expectedKeys: []string{"document_number"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			event := tt.createEvent()
			payload := event.GetPayload().(map[string]interface{})

			// Verify all expected keys exist in payload
			for _, key := range tt.expectedKeys {
				assert.Contains(t, payload, key, "Payload should contain key: %s", key)
				assert.NotEmpty(t, payload[key], "Payload key should not be empty: %s", key)
			}
		})
	}
}

// TestTemplateEvents_VersionTracking verifies template versioning in events
func TestTemplateEvents_VersionTracking(t *testing.T) {
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()

	// Create template with specific version
	now := time.Now()
	template := &Template{
		ID:            sharedDomain.NewID(),
		TenantID:      tenantID,
		Name:          "Versioned Template",
		DocumentType:  TypeContract,
		VersionNumber: 5,
		CreatedBy:     userID,
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	// Create published event
	publishedEvent := NewTemplatePublishedEvent(template, userID)

	// Verify version is captured
	assert.Equal(t, 5, publishedEvent.VersionNumber)

	payload := publishedEvent.GetPayload().(map[string]interface{})
	require.Contains(t, payload, "version_number")
	assert.Equal(t, 5, payload["version_number"])
}
