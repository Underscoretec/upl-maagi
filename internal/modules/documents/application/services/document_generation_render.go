package services

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"maagi/internal/modules/documents/domain"
	"maagi/internal/modules/documents/infrastructure/rendering"
	"maagi/internal/modules/files/application/interfaces"
	sharedDomain "maagi/internal/shared/domain"
)

// GetDocumentPDF retrieves a PDF from S3 storage
func (s *DocumentGenerationService) GetDocumentPDF(
	ctx context.Context,
	documentID sharedDomain.ID,
	tenantID sharedDomain.ID,
) ([]byte, error) {
	// Get document
	doc, err := s.documentRepo.FindByID(ctx, documentID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("document not found: %w", err)
	}

	if doc.PDFPath == "" {
		return nil, fmt.Errorf("document PDF not generated")
	}

	// Validate tenant access
	if err := s.storageService.ValidateTenantAccess(ctx, doc.PDFPath, tenantID.String()); err != nil {
		return nil, fmt.Errorf("access denied: %w", err)
	}

	// Download from S3
	reader, err := s.storageService.DownloadFile(ctx, doc.PDFPath)
	if err != nil {
		return nil, fmt.Errorf("failed to download PDF from S3: %w", err)
	}
	defer reader.Close()

	// Read all bytes
	pdfBytes := make([]byte, 0, doc.FileSize)
	buffer := make([]byte, 4096)
	for {
		n, err := reader.Read(buffer)
		if n > 0 {
			pdfBytes = append(pdfBytes, buffer[:n]...)
		}
		if err != nil {
			if err.Error() == "EOF" {
				break
			}
			return nil, fmt.Errorf("failed to read PDF: %w", err)
		}
	}

	s.logger.Info("PDF retrieved successfully from S3",
		sharedDomain.Field{Key: "document_id", Value: documentID.String()},
		sharedDomain.Field{Key: "size", Value: len(pdfBytes)},
	)

	return pdfBytes, nil
}

// GetDocumentPDFURL generates a pre-signed URL for PDF download
func (s *DocumentGenerationService) GetDocumentPDFURL(
	ctx context.Context,
	documentID sharedDomain.ID,
	tenantID sharedDomain.ID,
	expiresIn time.Duration,
) (string, error) {
	// Get document
	doc, err := s.documentRepo.FindByID(ctx, documentID, tenantID)
	if err != nil {
		return "", fmt.Errorf("document not found: %w", err)
	}

	if doc.PDFPath == "" {
		return "", fmt.Errorf("document PDF not generated")
	}

	// Validate tenant access
	log.Println("Validating access for document:", doc.PDFPath, "tenant:", tenantID.String())
	if err := s.storageService.ValidateTenantAccess(ctx, doc.PDFPath, tenantID.String()); err != nil {
		return "", fmt.Errorf("access denied: %w", err)
	}

	// Generate pre-signed URL
	url, err := s.storageService.GetFileURL(ctx, doc.PDFPath, expiresIn)
	if err != nil {
		return "", fmt.Errorf("failed to generate pre-signed URL: %w", err)
	}

	s.logger.Info("Pre-signed URL generated for PDF",
		sharedDomain.Field{Key: "document_id", Value: documentID.String()},
		sharedDomain.Field{Key: "expires_in", Value: expiresIn.String()},
	)

	return url, nil
}

// PreviewDocumentHTML renders the document HTML for preview only — it does NOT
// persist a Document, generate a PDF, assign a sequence number, or emit events.
// It reuses the same template resolution, branding, and HTML rendering as
// GenerateDocument, so the preview matches the eventual persisted document.
// Used for invoice / proforma previews where an ephemeral HTML render is enough.
func (s *DocumentGenerationService) PreviewDocumentHTML(ctx context.Context, req GenerateDocumentRequest) (string, error) {
	if err := s.validateGenerateRequest(req); err != nil {
		return "", fmt.Errorf("invalid request: %w", err)
	}

	template, err := s.getTemplate(ctx, req)
	if err != nil {
		return "", fmt.Errorf("failed to get template: %w", err)
	}

	var version *domain.TemplateVersion
	if template.CurrentVersionID != nil && !template.CurrentVersionID.IsEmpty() {
		version, err = s.versionRepo.FindByID(ctx, *template.CurrentVersionID)
	} else {
		version, err = s.versionRepo.GetLatestPublished(ctx, template.ID)
	}
	if err != nil {
		return "", fmt.Errorf("no published version found for template: %w", err)
	}

	branding, err := s.getBrandingSettings(ctx, req)
	if err != nil {
		return "", fmt.Errorf("failed to get branding: %w", err)
	}

	// Entity-driven data assembly (symmetric with GenerateDocument): when an
	// entity_ref is provided, populate the template data from the registered
	// assembler so the preview matches what generation would produce. Without
	// this, a preview must pre-build every template key by hand (the invoice
	// preview did, which is why the Avis d'Échéance rendered all-zero).
	if req.EntityRef != nil && *req.EntityRef != "" {
		assembledData, aerr := s.assembleEntityData(ctx, *req.EntityRef, req)
		if aerr != nil {
			return "", fmt.Errorf("failed to assemble entity data: %w", aerr)
		}
		delete(assembledData, "__entity_context") // preview never numbers/persists a document
		if req.Data == nil {
			req.Data = make(map[string]interface{})
		}
		for key, value := range assembledData {
			if _, exists := req.Data[key]; !exists {
				req.Data[key] = value
			}
		}
	}

	return s.renderHTML(ctx, version, req, branding)
}

func (s *DocumentGenerationService) renderHTML(
	ctx context.Context,
	version *domain.TemplateVersion,
	req GenerateDocumentRequest,
	branding *domain.BrandSettings,
) (string, error) {
	// Resolve logo to a data URI so headless Chrome can render it without
	// needing HTTP access to the storage backend.
	s.resolveLogoDataURI(ctx, branding)

	renderCtx := rendering.RenderContext{
		Data:     req.Data,
		Branding: branding,
		Language: req.Language,
		Metadata: map[string]interface{}{
			"generated_at":   time.Now().Format(time.RFC3339),
			"document_type":  req.DocumentType,
			"related_entity": req.RelatedEntity,
		},
	}

	return s.renderingService.RenderTemplateToHTML(ctx, version.HTMLTemplate, renderCtx)
}

// resolveLogoDataURI replaces the logo URL/storage path with an inline base64
// data URI so that headless Chrome can render the image without requiring
// network access to the storage backend (which may deny anonymous requests).
func (s *DocumentGenerationService) resolveLogoDataURI(ctx context.Context, branding *domain.BrandSettings) {
	if branding == nil {
		return
	}
	branding.LogoURL = s.resolveImageToDataURI(ctx, branding.LogoURL, "logo")
	branding.StampURL = s.resolveImageToDataURI(ctx, branding.StampURL, "stamp")
}

// resolveImageToDataURI downloads an image from storage and returns it as a
// base64 data URI. If the value is already a data URI or empty, it's returned
// as-is. This ensures headless Chrome can render images without network access.
func (s *DocumentGenerationService) resolveImageToDataURI(ctx context.Context, imageURL string, label string) string {
	if imageURL == "" {
		return ""
	}
	// Already a data URI — nothing to resolve
	if strings.HasPrefix(imageURL, "data:") {
		return imageURL
	}

	storagePath := imageURL

	// If the stored value is an HTTP(S) URL (legacy), try to derive a storage
	// path so we can download via the authenticated storage service. The URL
	// format from Garage/S3 is http(s)://host:port/<bucket>/<key>. We look
	// for the bucket name in the URL and reconstruct the s3:// path.
	if strings.HasPrefix(storagePath, "http://") || strings.HasPrefix(storagePath, "https://") {
		if idx := strings.Index(storagePath, "/"+s.storageBucket+"/"); idx != -1 {
			storagePath = "s3:/" + storagePath[idx:]
		} else {
			s.logger.Warn(label+" URL is an HTTP URL but bucket not found, cannot resolve",
				sharedDomain.Field{Key: "url", Value: imageURL},
				sharedDomain.Field{Key: "bucket", Value: s.storageBucket},
			)
			return imageURL
		}
	}

	// Download via the authenticated storage service
	reader, err := s.storageService.DownloadFile(ctx, storagePath)
	if err != nil {
		s.logger.Warn("Failed to download "+label+" for embedding, leaving URL as-is",
			sharedDomain.Field{Key: "url", Value: imageURL},
			sharedDomain.Field{Key: "storage_path", Value: storagePath},
			sharedDomain.Field{Key: "error", Value: err.Error()},
		)
		return imageURL
	}
	defer reader.Close()

	data, err := io.ReadAll(reader)
	if err != nil {
		s.logger.Warn("Failed to read "+label+" bytes",
			sharedDomain.Field{Key: "error", Value: err.Error()},
		)
		return imageURL
	}

	contentType := http.DetectContentType(data)
	return fmt.Sprintf("data:%s;base64,%s", contentType, base64.StdEncoding.EncodeToString(data))
}

func (s *DocumentGenerationService) generatePDF(
	ctx context.Context,
	htmlContent string,
	documentNumber string,
	req GenerateDocumentRequest,
) (string, []byte, error) {
	// Build render context for PDF generation
	renderCtx := rendering.RenderContext{
		Data:     req.Data,
		Language: req.Language,
		Metadata: map[string]interface{}{
			"document_number": documentNumber,
		},
	}

	// Get branding for PDF and resolve logo to inline data URI
	branding, err := s.getBrandingSettings(ctx, req)
	if err == nil {
		s.resolveLogoDataURI(ctx, branding)
		renderCtx.Branding = branding
	}

	// Get template version for PDF generation
	template, err := s.getTemplate(ctx, req)
	if err != nil {
		return "", nil, err
	}

	var version *domain.TemplateVersion
	if template.CurrentVersionID != nil && !template.CurrentVersionID.IsEmpty() {
		version, err = s.versionRepo.FindByID(ctx, *template.CurrentVersionID)
	} else {
		// Fallback for legacy data without CurrentVersionID
		version, err = s.versionRepo.GetLatestPublished(ctx, template.ID)
	}
	if err != nil {
		return "", nil, err
	}

	// Generate PDF — use branding page size/orientation if configured
	pdfOptions := rendering.DefaultPDFOptions()
	if renderCtx.Branding != nil {
		if renderCtx.Branding.PageSize != "" {
			pdfOptions.PageSize = renderCtx.Branding.PageSize
		}
		if renderCtx.Branding.PageOrientation != "" {
			pdfOptions.Orientation = renderCtx.Branding.PageOrientation
		}
	}
	pdfBytes, err := s.renderingService.RenderTemplateToPDF(ctx, version.HTMLTemplate, renderCtx, pdfOptions)
	if err != nil {
		return "", nil, err
	}

	// Build PDF filename
	filename := s.buildPDFPath(documentNumber, req.TenantID)

	// Upload PDF to S3
	storagePath, err := s.savePDF(ctx, pdfBytes, filename, req.TenantID)
	if err != nil {
		return "", nil, err
	}

	return storagePath, pdfBytes, nil
}

func (s *DocumentGenerationService) buildPDFPath(documentNumber string, tenantID sharedDomain.ID) string {
	// Return just the filename - S3 storage will handle path structure
	return fmt.Sprintf("%s.pdf", documentNumber)
}

func (s *DocumentGenerationService) savePDF(ctx context.Context, pdfBytes []byte, filename string, tenantID sharedDomain.ID) (string, error) {
	// Upload PDF to S3 storage
	uploadReq := interfaces.UploadRequest{
		BucketName:  s.storageBucket,
		FileName:    filename,
		Content:     bytes.NewReader(pdfBytes),
		ContentType: "application/pdf",
		FileSize:    int64(len(pdfBytes)),
		Metadata: map[string]string{
			"tenant_id":   tenantID.String(),
			"uploaded_by": "system",
			"category":    "documents",
		},
		ACL: "private", // Documents are private by default
	}

	result, err := s.storageService.UploadFile(ctx, uploadReq)
	if err != nil {
		return "", fmt.Errorf("failed to upload PDF to S3: %w", err)
	}

	s.logger.Info("PDF uploaded successfully to S3",
		sharedDomain.Field{Key: "storage_path", Value: result.StoragePath},
		sharedDomain.Field{Key: "size", Value: len(pdfBytes)},
		sharedDomain.Field{Key: "bucket", Value: s.storageBucket},
	)

	return result.StoragePath, nil
}

// assembleEntityData uses the assembler registry to fetch and transform entity data
func (s *DocumentGenerationService) assembleEntityData(
	ctx context.Context,
	entityRefStr string,
	req GenerateDocumentRequest,
) (map[string]interface{}, error) {
	// Check if assembler registry is configured
	if s.assemblerRegistry == nil {
		return nil, fmt.Errorf("assembler registry not configured")
	}

	// Parse entity reference
	entityRef, err := ParseEntityRef(entityRefStr)
	if err != nil {
		return nil, fmt.Errorf("invalid entity_ref: %w", err)
	}

	// Get assembler for entity type
	assembler, err := s.assemblerRegistry.GetAssembler(entityRef.EntityType)
	if err != nil {
		return nil, fmt.Errorf("no assembler for entity type '%s': %w", entityRef.EntityType, err)
	}

	// Validate that assembler supports the requested document type
	supportedTypes := assembler.SupportedDocumentTypes()
	isSupported := false
	for _, dt := range supportedTypes {
		if dt == req.DocumentType {
			isSupported = true
			break
		}
	}
	if !isSupported {
		return nil, fmt.Errorf("assembler for '%s' does not support document type '%s'", entityRef.EntityType, req.DocumentType)
	}

	// Assemble data from entity
	// Pass request Data as options to the assembler (e.g., billingMonth, paymentID)
	options := make(map[string]interface{})
	for k, v := range req.Data {
		options[k] = v
	}
	if req.Language != "" {
		options["language"] = req.Language
	} else if s.tenantLanguage != nil {
		// Fall back to the tenant's primary language so receipts/invoices
		// pick up the agency's locale rather than always defaulting to fr.
		// Bug #473 follow-up.
		if lang := s.tenantLanguage.GetPrimaryLanguage(ctx, req.TenantID); lang != "" {
			options["language"] = lang
		}
	}
	if !req.GeneratedBy.IsEmpty() {
		options["generatedByID"] = req.GeneratedBy.String()
	}

	data, err := assembler.AssembleData(ctx, *entityRef, req.TenantID, options)
	if err != nil {
		return nil, fmt.Errorf("failed to assemble data: %w", err)
	}

	return data, nil
}

// SupportsEntityDocument reports whether an entity-driven generation for entityRef ("type:id") can
// produce docType. It answers false only when an assembler IS registered for the entity type and does
// not list docType; with no registry, an unparsable ref or no assembler for the type it answers true and
// leaves the error to GenerateDocument.
func (s *DocumentGenerationService) SupportsEntityDocument(entityRef string, docType domain.DocumentType) bool {
	if s == nil || s.assemblerRegistry == nil {
		return true
	}
	ref, err := ParseEntityRef(entityRef)
	if err != nil || !s.assemblerRegistry.HasAssembler(ref.EntityType) {
		return true
	}
	return s.assemblerRegistry.Supports(ref.EntityType, docType)
}
