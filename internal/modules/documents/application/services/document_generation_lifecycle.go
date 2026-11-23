package services

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"time"

	"maagi/internal/modules/documents/domain"
	"maagi/internal/modules/documents/infrastructure/rendering"
	fileServices "maagi/internal/modules/files/application/services"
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
	if req.RelatedEntity != "" && req.DocumentType != domain.TypeReceipt && !req.NewVersion {
		existing, lookupErr := s.documentRepo.FindLatestByRelatedEntity(ctx, req.TenantID, req.RelatedEntity, req.DocumentType)
		if lookupErr != nil {
			s.logger.Warn("Idempotency lookup failed — proceeding with generation",
				sharedDomain.Field{Key: "related_entity", Value: req.RelatedEntity},
				sharedDomain.Field{Key: "document_type", Value: req.DocumentType},
				sharedDomain.Field{Key: "error", Value: lookupErr.Error()},
			)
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

	// 5. Prepare sequence for document number (will be applied to entity before persistence)
	year := time.Now().Year()
	entityCode := ""
	period := ""
	if entityContext != nil {
		entityCode = entityContext.EntityCode
		period = entityContext.BillingMonth
	}
	sequence, err := s.documentRepo.GetNextSequence(ctx, req.TenantID, req.DocumentType, year, entityCode, period)
	if err != nil {
		return nil, fmt.Errorf("failed to generate document number sequence: %w", err)
	}

	// 6. Render HTML
	htmlContent, err := s.renderHTML(ctx, version, req, branding)
	if err != nil {
		return nil, fmt.Errorf("failed to render HTML: %w", err)
	}

	// 7. Create document entity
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

	// 8. Assign entity context and the document number. When the assembler
	// supplied an explicit number (e.g. the renter statement's official AVIS-
	// number), use it verbatim so the Hub matches the statement record and the
	// tenant's configured scheme; otherwise fall back to the entity-aware or
	// default documents-module sequence.
	if entityContext != nil {
		doc.EntityContext = entityContext
		switch {
		case entityContext.DocumentNumber != "":
			doc.DocumentNumber = entityContext.DocumentNumber
		case entityContext.EntityCode != "":
			doc.GenerateDocumentNumberWithContext("", entityContext.EntityCode, entityContext.BillingMonth, sequence)
		default:
			doc.GenerateDocumentNumber("", sequence)
		}
	} else {
		doc.GenerateDocumentNumber("", sequence)
	}

	// 9. Generate PDF using the assigned document number for the filename
	pdfPath, pdfBytes, err := s.generatePDF(ctx, htmlContent, doc.DocumentNumber, req)
	if err != nil {
		return nil, fmt.Errorf("failed to generate PDF: %w", err)
	}
	fileSize := int64(len(pdfBytes))

	// Set content after creation
	doc.SetContent(htmlContent, pdfPath, fileSize)

	// 10. Save document and event atomically via outbox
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
			if err := s.outboxStore.SaveEventCtx(txCtx, &event); err != nil {
				return fmt.Errorf("failed to save event to outbox: %w", err)
			}
			return nil
		}); err != nil {
			return nil, err
		}
	} else {
		// Fallback: save document without outbox (backward compatibility)
		if err := s.documentRepo.Create(ctx, doc); err != nil {
			return nil, fmt.Errorf("failed to save document: %w", err)
		}
		if s.eventBus != nil {
			if err := s.eventBus.Publish(ctx, &event); err != nil {
				s.logger.Warn("Failed to publish document.generated event (non-fatal)",
					sharedDomain.Field{Key: "document_id", Value: doc.ID.String()},
					sharedDomain.Field{Key: "error", Value: err.Error()})
			}
		}
	}

	// 11. Register PDF in Files module (non-fatal, outside transaction — involves S3 I/O)
	if s.fileService != nil {
		category := MapDocumentTypeToFileCategory(req.DocumentType)
		fileEntityType := "document"
		fileEntityID := doc.ID

		// Use RelatedEntity (where the doc belongs in the UI) for file entity mapping.
		// Fall back to EntityRef when RelatedEntity is empty.
		fileRef := req.RelatedEntity
		if fileRef == "" && req.EntityRef != nil {
			fileRef = *req.EntityRef
		}
		if fileRef != "" {
			if entityRef, parseErr := ParseEntityRef(fileRef); parseErr == nil {
				fileEntityID = entityRef.EntityID
				switch entityRef.EntityType {
				case "rental_invoice", "lease":
					fileEntityType = "lease"
				case "owner_statement", "owner":
					fileEntityType = "owner"
				default:
					fileEntityType = entityRef.EntityType
				}
			}
		}

		// Build file metadata with entity context for document hub display
		var fileMetadata sharedDomain.JSONMap
		if doc.EntityContext != nil {
			fileMetadata = sharedDomain.JSONMap{
				"entity_context": map[string]interface{}{
					"entity_type":   doc.EntityContext.EntityType,
					"entity_id":     doc.EntityContext.EntityID,
					"entity_code":   doc.EntityContext.EntityCode,
					"property_name": doc.EntityContext.PropertyName,
					"person_name":   doc.EntityContext.PersonName,
					"person_type":   doc.EntityContext.PersonType,
					"lease_number":  doc.EntityContext.LeaseNumber,
					"billing_month": doc.EntityContext.BillingMonth,
				},
			}
		}

		// Idempotency check: skip upload if a file with the same document number is
		// already registered for this entity (handles API retries and double-calls).
		expectedFileName := fmt.Sprintf("%s.pdf", doc.DocumentNumber)
		alreadyRegistered := false
		existingFiles, lookupErr := s.fileService.GetFilesByEntity(ctx, fileEntityType, fileEntityID, req.TenantID)
		if lookupErr == nil {
			for _, ef := range existingFiles {
				if ef.FileName == expectedFileName || ef.OriginalName == expectedFileName {
					alreadyRegistered = true
					s.logger.Info("PDF already registered in files module, skipping duplicate",
						sharedDomain.Field{Key: "document_id", Value: doc.ID.String()},
						sharedDomain.Field{Key: "file_name", Value: expectedFileName},
					)
					break
				}
			}
		}

		if !alreadyRegistered {
			resp, regErr := s.fileService.UploadFile(ctx, fileServices.UploadFileRequest{
				FileName:    expectedFileName,
				Content:     bytes.NewReader(pdfBytes),
				ContentType: "application/pdf",
				FileSize:    fileSize,
				Category:    category,
				EntityType:  fileEntityType,
				EntityID:    &fileEntityID,
				UploadedBy:  req.GeneratedBy,
				TenantID:    req.TenantID,
				Metadata:    fileMetadata,
			})
			if regErr != nil {
				s.logger.Warn("Failed to register PDF in files module (non-fatal)",
					sharedDomain.Field{Key: "document_id", Value: doc.ID.String()},
					sharedDomain.Field{Key: "error", Value: regErr.Error()},
				)
			} else {
				s.logger.Info("PDF registered in files module",
					sharedDomain.Field{Key: "document_id", Value: doc.ID.String()},
					sharedDomain.Field{Key: "file_id", Value: resp.File.ID.String()},
					sharedDomain.Field{Key: "entity_type", Value: fileEntityType},
					sharedDomain.Field{Key: "entity_id", Value: fileEntityID.String()},
				)
			}
		}
	}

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

// RegenerateDocument regenerates an existing document (e.g., after template update)
func (s *DocumentGenerationService) RegenerateDocument(
	ctx context.Context,
	documentID sharedDomain.ID,
	tenantID sharedDomain.ID,
) (*GenerateDocumentResponse, error) {
	// Get existing document
	existingDoc, err := s.documentRepo.FindByID(ctx, documentID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("document not found: %w", err)
	}

	// Get template
	template, err := s.templateRepo.FindByID(ctx, existingDoc.TemplateID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("template not found: %w", err)
	}

	// Get active version (prefer CurrentVersionID, fall back to latest published)
	var version *domain.TemplateVersion
	if template.CurrentVersionID != nil && !template.CurrentVersionID.IsEmpty() {
		version, err = s.versionRepo.FindByID(ctx, *template.CurrentVersionID)
	} else {
		// Fallback for legacy data without CurrentVersionID
		version, err = s.versionRepo.GetLatestPublished(ctx, template.ID)
	}
	if err != nil {
		return nil, fmt.Errorf("no published version found: %w", err)
	}

	// Get branding
	branding, err := s.brandSettingsRepo.FindByTenantID(ctx, tenantID)
	if err != nil {
		branding = domain.NewBrandSettings(tenantID)
	}

	// Resolve logo to data URI for headless Chrome rendering
	s.resolveLogoDataURI(ctx, branding)

	// Reconstruct data from existing document (this is simplified - in reality, you'd store the original data)
	data := map[string]interface{}{
		"document_number": existingDoc.DocumentNumber,
		"title":           existingDoc.Title,
		"description":     existingDoc.Description,
	}

	// Render HTML
	renderCtx := rendering.RenderContext{
		Data:     data,
		Branding: branding,
		Language: existingDoc.Language,
		Metadata: map[string]interface{}{
			"regenerated": true,
			"original_id": existingDoc.ID.String(),
		},
	}

	htmlContent, err := s.renderingService.RenderTemplateToHTML(ctx, version.HTMLTemplate, renderCtx)
	if err != nil {
		return nil, fmt.Errorf("failed to render HTML: %w", err)
	}

	// Cleanup old file records before regeneration (non-fatal)
	if s.fileService != nil {
		oldFiles, listErr := s.fileService.GetFilesByEntity(ctx, "document", existingDoc.ID, tenantID)
		if listErr == nil {
			for _, f := range oldFiles {
				if delErr := s.fileService.DeleteFile(ctx, f.ID); delErr != nil {
					continue // best-effort
				}
			}
		} else {
			s.logger.Warn("Failed to list old file records for cleanup (non-fatal)",
				sharedDomain.Field{Key: "document_id", Value: existingDoc.ID.String()},
				sharedDomain.Field{Key: "error", Value: listErr.Error()},
			)
		}
	}

	// Generate PDF — use branding page size/orientation if configured
	pdfOptions := rendering.DefaultPDFOptions()
	if branding != nil {
		if branding.PageSize != "" {
			pdfOptions.PageSize = branding.PageSize
		}
		if branding.PageOrientation != "" {
			pdfOptions.Orientation = branding.PageOrientation
		}
	}
	pdfBytes, err := s.renderingService.RenderTemplateToPDF(ctx, version.HTMLTemplate, renderCtx, pdfOptions)
	if err != nil {
		return nil, fmt.Errorf("failed to generate PDF: %w", err)
	}

	// Build PDF filename and upload to S3
	filename := s.buildPDFPath(existingDoc.DocumentNumber, tenantID)
	storagePath, err := s.savePDF(ctx, pdfBytes, filename, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to save PDF: %w", err)
	}

	fileSize := int64(len(pdfBytes))

	// Update document
	existingDoc.SetContent(htmlContent, storagePath, fileSize)

	if err := s.documentRepo.Update(ctx, existingDoc); err != nil {
		return nil, fmt.Errorf("failed to update document: %w", err)
	}

	// Register regenerated PDF in Files module (non-fatal)
	if s.fileService != nil {
		category := MapDocumentTypeToFileCategory(existingDoc.DocumentType)
		docID := existingDoc.ID
		resp, regErr := s.fileService.UploadFile(ctx, fileServices.UploadFileRequest{
			FileName:    fmt.Sprintf("%s.pdf", existingDoc.DocumentNumber),
			Content:     bytes.NewReader(pdfBytes),
			ContentType: "application/pdf",
			FileSize:    fileSize,
			Category:    category,
			EntityType:  "document",
			EntityID:    &docID,
			UploadedBy:  existingDoc.GeneratedBy,
			TenantID:    tenantID,
		})
		if regErr != nil {
			s.logger.Warn("Failed to register regenerated PDF in files module (non-fatal)",
				sharedDomain.Field{Key: "document_id", Value: existingDoc.ID.String()},
				sharedDomain.Field{Key: "error", Value: regErr.Error()},
			)
		} else {
			s.logger.Info("Regenerated PDF registered in files module",
				sharedDomain.Field{Key: "document_id", Value: existingDoc.ID.String()},
				sharedDomain.Field{Key: "file_id", Value: resp.File.ID.String()},
			)
		}
	}

	return &GenerateDocumentResponse{
		Document:    existingDoc,
		PDFPath:     storagePath,
		HTMLPreview: htmlContent,
	}, nil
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
