package services

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"maagi/internal/modules/documents/domain"
	notificationInterfaces "maagi/internal/modules/notifications/application/interfaces"
	sharedDomain "maagi/internal/shared/domain"
)

// GenerateDocument generates a new document from a template
func (s *DocumentGenerationService) GenerateDocument(
	ctx context.Context,
	req GenerateDocumentRequest,
) (*GenerateDocumentResponse, error) {
	s.logger.Info("Generating document",
		sharedDomain.Field{Key: "tenant_id", Value: req.TenantID.String()},
		sharedDomain.Field{Key: "document_type", Value: req.DocumentType},
		sharedDomain.Field{Key: "related_entity", Value: req.RelatedEntity},
	)

	// 1. Validate request
	if err := s.validateGenerateRequest(req); err != nil {
		return nil, fmt.Errorf("invalid request: %w", err)
	}

	// 1b. Idempotency guard — when a related_entity is present, look up the most
	// recent non-voided document of the same type for that entity. If one exists,
	// return it instead of generating a duplicate.
	//
	// Why: ApproveProspect fires both the synchronous StageDocumentGenerator AND
	// the async ProspectApprovedHandler (via NATS), and both call this method
	// with identical args. Without this guard each approval produces two
	// `documents` rows with different sequence numbers (see
	// docs/proposals/bug-fixes/bug-502-followup-duplicate-proforma.md).
	//
	// Skipped when related_entity is empty (one-off manual generation with no
	// entity binding — caller is in control and explicit duplicates are fine).
	// Regeneration with new data still goes through POST /documents/:id/regenerate
	// which bypasses this method.
	//
	// Also skipped for receipts: each rent-payment legitimately needs its own
	// receipt row. The proforma dual-fire problem the guard was built for is
	// specific to ApproveProspect; receipts have no analogous dual-fire path,
	// and dedup-by-(lease|prospect)+receipt collapses every payment's receipt
	// onto the lease's first-ever receipt — silently. Discovered when partial
	// payments on a single lease all reported "receipt generated successfully"
	// in the log but only one document row was ever persisted.
	var replacing *domain.Document
	if req.RelatedEntity != "" && req.DocumentType != domain.TypeReceipt && !req.NewVersion {
		existing, lookupErr := s.documentRepo.FindLatestByRelatedEntity(ctx, req.TenantID, req.RelatedEntity, req.DocumentType)
		if lookupErr != nil {
			s.logger.Warn("Idempotency lookup failed — proceeding with generation",
				sharedDomain.Field{Key: "related_entity", Value: req.RelatedEntity},
				sharedDomain.Field{Key: "document_type", Value: req.DocumentType},
				sharedDomain.Field{Key: "error", Value: lookupErr.Error()},
			)
		} else if existing != nil && (req.ReplaceExisting || existing.PDFPath == "") {
			// Rendered again in place; a document without its PDF (its first
			// render failed, or is still under way) is rendered or joined.
			replacing = existing
		} else if existing != nil {
			s.logger.Info("Document already exists for related_entity — returning existing instead of duplicating",
				sharedDomain.Field{Key: "related_entity", Value: req.RelatedEntity},
				sharedDomain.Field{Key: "document_type", Value: req.DocumentType},
				sharedDomain.Field{Key: "existing_document_id", Value: existing.ID.String()},
				sharedDomain.Field{Key: "existing_document_number", Value: existing.DocumentNumber},
			)
			return &GenerateDocumentResponse{
				Document:    existing,
				PDFPath:     existing.PDFPath,
				HTMLPreview: existing.HTMLContent,
			}, nil
		}
	}

	// 2. Get template
	template, err := s.getTemplate(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to get template: %w", err)
	}

	// 3. Get active version (prefer CurrentVersionID, fall back to latest published)
	var version *domain.TemplateVersion
	if template.CurrentVersionID != nil && !template.CurrentVersionID.IsEmpty() {
		version, err = s.versionRepo.FindByID(ctx, *template.CurrentVersionID)
	} else {
		// Fallback for legacy data without CurrentVersionID
		version, err = s.versionRepo.GetLatestPublished(ctx, template.ID)
	}
	if err != nil {
		return nil, fmt.Errorf("no published version found for template: %w", err)
	}

	// 4. Get branding settings
	branding, err := s.getBrandingSettings(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to get branding: %w", err)
	}

	// 4.5. Entity-driven data assembly (if entity_ref provided)
	var entityContext *domain.DocumentEntityContext
	if req.EntityRef != nil && *req.EntityRef != "" {
		assembledData, err := s.assembleEntityData(ctx, *req.EntityRef, req)
		if err != nil {
			return nil, fmt.Errorf("failed to assemble entity data: %w", err)
		}

		// Extract entity context before merging (must not reach the template engine)
		if ecRaw, ok := assembledData["__entity_context"]; ok {
			if ecMap, ok := ecRaw.(map[string]interface{}); ok {
				entityContext = &domain.DocumentEntityContext{
					EntityType:     getStringOrEmpty(ecMap, "entity_type"),
					EntityID:       getStringOrEmpty(ecMap, "entity_id"),
					EntityCode:     getStringOrEmpty(ecMap, "entity_code"),
					PropertyName:   getStringOrEmpty(ecMap, "property_name"),
					PersonName:     getStringOrEmpty(ecMap, "person_name"),
					PersonType:     getStringOrEmpty(ecMap, "person_type"),
					LeaseNumber:    getStringOrEmpty(ecMap, "lease_number"),
					BillingMonth:   getStringOrEmpty(ecMap, "billing_month"),
					DocumentNumber: getStringOrEmpty(ecMap, "document_number"),
				}
			}
			delete(assembledData, "__entity_context")
		}

		// Merge assembled data with explicit data (explicit data overrides assembled)
		if req.Data == nil {
			req.Data = make(map[string]interface{})
		}
		for key, value := range assembledData {
			if _, exists := req.Data[key]; !exists {
				req.Data[key] = value
			}
		}

		s.logger.Info("Entity data assembled and merged",
			sharedDomain.Field{Key: "entity_ref", Value: *req.EntityRef},
			sharedDomain.Field{Key: "assembled_keys", Value: len(assembledData)},
			sharedDomain.Field{Key: "final_keys", Value: len(req.Data)},
		)
	}

	if replacing != nil {
		if s.rendersInJob(ctx, req) {
			return s.queueRerender(ctx, replacing, template, version, branding, req)
		}
		return s.rerenderDocument(ctx, replacing, template, version, branding, req)
	}

	// 5. The document number. An official number from the caller or the
	// assembler (a rent notice's statement number, an invoice number) follows
	// the agency's numbering scheme and is used verbatim. A rent notice never
	// takes a documents-module number: without its official one it is refused.
	officialNumber := req.DocumentNumber
	if officialNumber == "" && entityContext != nil {
		officialNumber = entityContext.DocumentNumber
	}
	if officialNumber == "" && req.DocumentType == domain.TypeRentNotice {
		return nil, domain.ErrRentNoticeUnnumbered
	}
	sequence := 0
	if officialNumber == "" {
		entityCode, period := "", ""
		if entityContext != nil {
			entityCode = entityContext.EntityCode
			period = entityContext.BillingMonth
		}
		sequence, err = s.documentRepo.GetNextSequence(ctx, req.TenantID, req.DocumentType, time.Now().Year(), entityCode, period)
		if err != nil {
			return nil, fmt.Errorf("failed to generate document number sequence: %w", err)
		}
	}

	// 6. Create document entity
	doc, err := domain.NewDocument(
		req.TenantID,
		req.DocumentType,
		template.ID,
		version.VersionNumber,
		req.Title,
		req.Language,
		req.RelatedEntity,
		req.GeneratedBy,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create document entity: %w", err)
	}

	// 7. Assign entity context and the document number: the official number
	// when there is one (so the Hub matches the statement or invoice record),
	// otherwise the entity-aware or default documents-module sequence.
	if entityContext != nil {
		doc.EntityContext = entityContext
	}
	switch {
	case officialNumber != "":
		doc.DocumentNumber = officialNumber
	case entityContext != nil && entityContext.EntityCode != "":
		doc.GenerateDocumentNumberWithContext("", entityContext.EntityCode, entityContext.BillingMonth, sequence)
	default:
		doc.GenerateDocumentNumber("", sequence)
	}

	// 8. A user's render runs as a job; the request waits a moment for it
	if s.rendersInJob(ctx, req) {
		return s.queueFirstIssue(ctx, doc, template, version, branding, req)
	}

	// Render once (HTML, then that HTML to PDF), named after the document number
	rendered, err := s.renderDocument(ctx, version, branding, req, doc.DocumentNumber)
	if err != nil {
		return nil, err
	}
	htmlContent, pdfPath, pdfBytes := rendered.html, rendered.pdfPath, rendered.pdf
	fileSize := int64(len(pdfBytes))

	// Set content after creation
	doc.SetContent(htmlContent, pdfPath, fileSize)

	// 9. The first revision records what produced the PDF
	var revision *domain.DocumentRevision
	if s.revisionRepo != nil {
		revision = newRevision(doc, 1, domain.RevisionFirstIssue, template, version, rendered, s.rendererName(), req.GeneratedBy)
		doc.CurrentRevision = revision.Revision
	}

	// 10. Save document, revision and event atomically via outbox
	event := domain.NewDocumentGeneratedEventFromParams(
		doc.ID, req.TenantID, req.GeneratedBy,
		doc.DocumentNumber, req.DocumentType, pdfPath,
	)
	event.Payload["related_entity"] = req.RelatedEntity
	event.Payload["download_url"] = fmt.Sprintf("/api/v1/documents/%s/download", doc.ID.String())

	if s.outboxStore != nil && s.tx != nil {
		if err := s.tx.WithinTenantTx(ctx, req.TenantID.String(), func(txCtx context.Context) error {
			if err := s.documentRepo.Create(txCtx, doc); err != nil {
				return fmt.Errorf("failed to save document: %w", err)
			}
			if revision != nil {
				if err := s.saveRevisions(txCtx, revision); err != nil {
					return fmt.Errorf("failed to save document revision: %w", err)
				}
			}
			if err := s.outboxStore.SaveEventCtx(txCtx, &event); err != nil {
				return fmt.Errorf("failed to save event to outbox: %w", err)
			}
			return nil
		}); err != nil {
			return nil, err
		}
	} else {
		// Fallback: save document without outbox (backward compatibility)
		if err := s.withinTenantTx(ctx, req.TenantID, func(txCtx context.Context) error {
			if err := s.documentRepo.Create(txCtx, doc); err != nil {
				return fmt.Errorf("failed to save document: %w", err)
			}
			if revision != nil {
				if err := s.saveRevisions(txCtx, revision); err != nil {
					return fmt.Errorf("failed to save document revision: %w", err)
				}
			}
			return nil
		}); err != nil {
			return nil, err
		}
		if s.eventBus != nil {
			if err := s.eventBus.Publish(ctx, &event); err != nil {
				s.logger.Warn("Failed to publish document.generated event (non-fatal)",
					sharedDomain.Field{Key: "document_id", Value: doc.ID.String()},
					sharedDomain.Field{Key: "error", Value: err.Error()})
			}
		}
	}

	// 11. Register PDF in Files module (non-fatal, outside transaction — involves S3 I/O).
	// Filed where the doc belongs in the UI, else under the entity its data came from.
	fileRef := req.RelatedEntity
	if fileRef == "" && req.EntityRef != nil {
		fileRef = *req.EntityRef
	}
	s.registerPDFFile(ctx, doc, fileRef, req.GeneratedBy, pdfBytes, false)

	s.logger.Info("Document generated successfully",
		sharedDomain.Field{Key: "document_id", Value: doc.ID.String()},
		sharedDomain.Field{Key: "document_number", Value: doc.DocumentNumber},
		sharedDomain.Field{Key: "pdf_size", Value: fileSize},
	)

	return &GenerateDocumentResponse{
		Document:    doc,
		PDFPath:     pdfPath,
		HTMLPreview: htmlContent,
	}, nil
}

// rerenderDocument renders an existing document again from the request's data
// (GenerateDocumentRequest.ReplaceExisting): it keeps the document and its
// number and records the render as a new revision, which becomes the current
// one. Earlier revisions and their PDFs stay. The PDF registered in the files
// module under the same name is replaced by the new one.
func (s *DocumentGenerationService) rerenderDocument(
	ctx context.Context,
	doc *domain.Document,
	template *domain.Template,
	version *domain.TemplateVersion,
	branding *domain.BrandSettings,
	req GenerateDocumentRequest,
) (*GenerateDocumentResponse, error) {
	earlier, number, err := s.revisionsForRerender(ctx, doc)
	if err != nil {
		return nil, fmt.Errorf("failed to read document revisions: %w", err)
	}
	rendered, err := s.renderDocument(ctx, version, branding, req, doc.DocumentNumber)
	if err != nil {
		return nil, err
	}
	htmlContent, pdfPath, pdfBytes := rendered.html, rendered.pdfPath, rendered.pdf
	if err := doc.SetContent(htmlContent, pdfPath, int64(len(pdfBytes))); err != nil {
		return nil, err
	}
	doc.TemplateID = template.ID
	doc.TemplateVersion = version.VersionNumber
	revs := earlier
	if s.revisionRepo != nil {
		rev := newRevision(doc, number, domain.RevisionRegenerate, template, version, rendered, s.rendererName(), req.GeneratedBy)
		revs = append(revs, rev)
		doc.CurrentRevision = rev.Revision
	}
	if err := s.withinTenantTx(ctx, doc.TenantID, func(txCtx context.Context) error {
		if err := s.documentRepo.Update(txCtx, doc); err != nil {
			return fmt.Errorf("failed to save document: %w", err)
		}
		if err := s.saveRevisions(txCtx, revs...); err != nil {
			return fmt.Errorf("failed to save document revision: %w", err)
		}
		return nil
	}); err != nil {
		return nil, err
	}

	// The PDF registered under the same name is replaced by the new one.
	s.registerPDFFile(ctx, doc, req.RelatedEntity, req.GeneratedBy, pdfBytes, true)

	s.logger.Info("Document rendered again",
		sharedDomain.Field{Key: "document_id", Value: doc.ID.String()},
		sharedDomain.Field{Key: "document_number", Value: doc.DocumentNumber},
		sharedDomain.Field{Key: "revision", Value: doc.CurrentRevision},
		sharedDomain.Field{Key: "template_version", Value: version.VersionNumber})
	return &GenerateDocumentResponse{Document: doc, PDFPath: pdfPath, HTMLPreview: htmlContent}, nil
}

// RegenerateDocument renders a document again with its current template and
// branding, from the data its latest revision recorded, as a new revision.
// With a job queue wired the render runs as a job the call waits a moment for
// (see GenerateDocumentRequest.RenderInJob). A document issued before
// revisions existed has no recorded data and returns
// domain.ErrRegenerateNeedsInput.
func (s *DocumentGenerationService) RegenerateDocument(
	ctx context.Context,
	documentID sharedDomain.ID,
	tenantID sharedDomain.ID,
) (*GenerateDocumentResponse, error) {
	existingDoc, err := s.documentRepo.FindByID(ctx, documentID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("document not found: %w", err)
	}

	var input renderInput
	if s.revisionRepo != nil {
		latest, err := s.revisionRepo.Latest(ctx, tenantID, documentID)
		if err != nil {
			return nil, fmt.Errorf("failed to read document revisions: %w", err)
		}
		if latest != nil && len(latest.RenderInput) > 0 {
			if err := json.Unmarshal(latest.RenderInput, &input); err != nil {
				return nil, fmt.Errorf("failed to read the recorded render input: %w", err)
			}
		}
	}
	if input.Data == nil {
		return nil, domain.ErrRegenerateNeedsInput
	}

	template, err := s.templateRepo.FindByID(ctx, existingDoc.TemplateID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("template not found: %w", err)
	}
	var version *domain.TemplateVersion
	if template.CurrentVersionID != nil && !template.CurrentVersionID.IsEmpty() {
		version, err = s.versionRepo.FindByID(ctx, *template.CurrentVersionID)
	} else {
		version, err = s.versionRepo.GetLatestPublished(ctx, template.ID)
	}
	if err != nil {
		return nil, fmt.Errorf("no published version found: %w", err)
	}

	branding, err := s.brandSettingsRepo.FindByTenantID(ctx, tenantID)
	if err != nil {
		branding = domain.NewBrandSettings(tenantID)
	}

	language := input.Language
	if language == "" {
		language = existingDoc.Language
	}
	req := GenerateDocumentRequest{
		TenantID:      tenantID,
		DocumentType:  existingDoc.DocumentType,
		Title:         existingDoc.Title,
		Description:   existingDoc.Description,
		Language:      language,
		Data:          input.Data,
		RelatedEntity: existingDoc.RelatedEntity,
		GeneratedBy:   existingDoc.GeneratedBy,
		RenderInJob:   true,
	}
	if s.rendersInJob(ctx, req) {
		return s.queueRerender(ctx, existingDoc, template, version, branding, req)
	}
	return s.rerenderDocument(ctx, existingDoc, template, version, branding, req)
}

// SendDocument marks a document as sent
func (s *DocumentGenerationService) SendDocument(
	ctx context.Context,
	documentID sharedDomain.ID,
	tenantID sharedDomain.ID,
	recipient string,
	sentBy sharedDomain.ID,
) error {
	if s.emailService == nil {
		return fmt.Errorf("email service not configured")
	}

	recipient = strings.TrimSpace(recipient)
	if recipient == "" {
		return fmt.Errorf("recipient is required")
	}
	if err := sharedDomain.ValidateEmail(recipient); err != nil {
		return fmt.Errorf("invalid recipient email: %w", err)
	}

	doc, err := s.documentRepo.FindByID(ctx, documentID, tenantID)
	if err != nil {
		return fmt.Errorf("document not found: %w", err)
	}
	if doc.PDFPath == "" {
		return fmt.Errorf("document PDF not generated")
	}

	// Validate tenant access and generate a pre-signed URL for the PDF.
	if err := s.storageService.ValidateTenantAccess(ctx, doc.PDFPath, tenantID.String()); err != nil {
		return fmt.Errorf("access denied: %w", err)
	}
	url, err := s.storageService.GetFileURL(ctx, doc.PDFPath, 24*time.Hour)
	if err != nil {
		return fmt.Errorf("failed to generate document URL: %w", err)
	}

	subject := fmt.Sprintf("%s (%s)", doc.Title, doc.DocumentNumber)
	if strings.TrimSpace(doc.Title) == "" {
		subject = fmt.Sprintf("Document %s", doc.DocumentNumber)
	}

	body := fmt.Sprintf(
		"Your document %s is ready.\n\nDownload: %s\n\nIf you were not expecting this email, you can ignore it.",
		doc.DocumentNumber,
		url,
	)

	_, err = s.emailService.SendEmail(ctx, notificationInterfaces.EmailRequest{
		To:      recipient,
		Subject: subject,
		Body:    body,
		IsHTML:  false,
		Headers: map[string]string{
			"X-MAAGI-Tenant-ID":   tenantID.String(),
			"X-MAAGI-Document-ID": documentID.String(),
		},
	})
	if err != nil {
		return fmt.Errorf("failed to send email: %w", err)
	}

	if err := doc.MarkAsSent(); err != nil {
		return fmt.Errorf("failed to mark document as sent: %w", err)
	}

	sentEvent := domain.NewDocumentSentEventFromParams(documentID, tenantID, sentBy, recipient, doc.DocumentNumber)

	if s.outboxStore != nil && s.tx != nil {
		if err := s.tx.WithinTenantTx(ctx, tenantID.String(), func(txCtx context.Context) error {
			if err := s.documentRepo.Update(txCtx, doc); err != nil {
				return fmt.Errorf("failed to update document: %w", err)
			}
			if err := s.outboxStore.SaveEventCtx(txCtx, &sentEvent); err != nil {
				return fmt.Errorf("failed to save event to outbox: %w", err)
			}
			return nil
		}); err != nil {
			return err
		}
	} else {
		if err := s.documentRepo.Update(ctx, doc); err != nil {
			return fmt.Errorf("failed to update document: %w", err)
		}
		if s.eventBus != nil {
			if err := s.eventBus.Publish(ctx, &sentEvent); err != nil {
				s.logger.Warn("Failed to publish document.sent event (non-fatal)",
					sharedDomain.Field{Key: "document_id", Value: documentID.String()},
					sharedDomain.Field{Key: "error", Value: err.Error()})
			}
		}
	}

	s.logger.Info("Document marked as sent",
		sharedDomain.Field{Key: "document_id", Value: documentID.String()},
		sharedDomain.Field{Key: "recipient", Value: recipient},
	)

	return nil
}

// VoidDocument voids a document, storing the reason for audit trail
func (s *DocumentGenerationService) VoidDocument(
	ctx context.Context,
	documentID sharedDomain.ID,
	tenantID sharedDomain.ID,
	voidedBy sharedDomain.ID,
	reason string,
) error {
	doc, err := s.documentRepo.FindByID(ctx, documentID, tenantID)
	if err != nil {
		return fmt.Errorf("document not found: %w", err)
	}

	if err := doc.Void(reason); err != nil {
		return fmt.Errorf("failed to void document: %w", err)
	}

	if s.outboxStore != nil && s.tx != nil {
		if err := s.tx.WithinTenantTx(ctx, tenantID.String(), func(txCtx context.Context) error {
			if err := s.documentRepo.Update(txCtx, doc); err != nil {
				return fmt.Errorf("failed to update document: %w", err)
			}
			return nil
		}); err != nil {
			return err
		}
	} else {
		if err := s.documentRepo.Update(ctx, doc); err != nil {
			return fmt.Errorf("failed to update document: %w", err)
		}
	}

	s.logger.Info("Document voided",
		sharedDomain.Field{Key: "document_id", Value: documentID.String()},
		sharedDomain.Field{Key: "voided_by", Value: voidedBy.String()},
		sharedDomain.Field{Key: "reason", Value: reason},
	)

	return nil
}

// ArchiveDocument archives a document
func (s *DocumentGenerationService) ArchiveDocument(
	ctx context.Context,
	documentID sharedDomain.ID,
	tenantID sharedDomain.ID,
	archivedBy sharedDomain.ID,
) error {
	doc, err := s.documentRepo.FindByID(ctx, documentID, tenantID)
	if err != nil {
		return fmt.Errorf("document not found: %w", err)
	}

	if err := doc.Archive(); err != nil {
		return fmt.Errorf("failed to archive document: %w", err)
	}

	archiveEvent := domain.NewDocumentArchivedEventFromParams(documentID, tenantID, archivedBy, doc.DocumentNumber)

	if s.outboxStore != nil && s.tx != nil {
		if err := s.tx.WithinTenantTx(ctx, tenantID.String(), func(txCtx context.Context) error {
			if err := s.documentRepo.Update(txCtx, doc); err != nil {
				return fmt.Errorf("failed to update document: %w", err)
			}
			if err := s.outboxStore.SaveEventCtx(txCtx, &archiveEvent); err != nil {
				return fmt.Errorf("failed to save event to outbox: %w", err)
			}
			return nil
		}); err != nil {
			return err
		}
	} else {
		if err := s.documentRepo.Update(ctx, doc); err != nil {
			return fmt.Errorf("failed to update document: %w", err)
		}
		if s.eventBus != nil {
			if err := s.eventBus.Publish(ctx, &archiveEvent); err != nil {
				s.logger.Warn("Failed to publish document.archived event (non-fatal)",
					sharedDomain.Field{Key: "document_id", Value: documentID.String()},
					sharedDomain.Field{Key: "error", Value: err.Error()})
			}
		}
	}

	s.logger.Info("Document archived",
		sharedDomain.Field{Key: "document_id", Value: documentID.String()},
	)

	return nil
}
