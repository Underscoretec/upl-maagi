package services

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"

	"maagi/internal/modules/documents/domain"
	fileServices "maagi/internal/modules/files/application/services"
	sharedDomain "maagi/internal/shared/domain"
)

// registerPDFFile registers a document's PDF in the files module, so it shows
// in the documents hub, under "<number>.pdf" on the entity fileRef names
// ("type:id"; the document itself when empty). replace swaps a PDF already
// registered under that name for this one; otherwise one already there is
// kept (an API retry or a double call). Non-fatal: failures are logged.
func (s *DocumentGenerationService) registerPDFFile(
	ctx context.Context,
	doc *domain.Document,
	fileRef string,
	uploadedBy sharedDomain.ID,
	pdf []byte,
	replace bool,
) {
	if s.fileService == nil {
		return
	}
	entityType, entityID := "document", doc.ID
	if fileRef != "" {
		if ref, err := ParseEntityRef(fileRef); err == nil {
			entityID = ref.EntityID
			switch ref.EntityType {
			case "rental_invoice", "lease":
				entityType = "lease"
			case "owner_statement", "owner":
				entityType = "owner"
			default:
				entityType = ref.EntityType
			}
		}
	}

	// Entity context for the documents hub display
	var metadata sharedDomain.JSONMap
	if ec := doc.EntityContext; ec != nil {
		metadata = sharedDomain.JSONMap{"entity_context": map[string]interface{}{
			"entity_type": ec.EntityType, "entity_id": ec.EntityID, "entity_code": ec.EntityCode,
			"property_name": ec.PropertyName, "person_name": ec.PersonName, "person_type": ec.PersonType,
			"lease_number": ec.LeaseNumber, "billing_month": ec.BillingMonth,
		}}
	}

	fileName := fmt.Sprintf("%s.pdf", doc.DocumentNumber)
	if existing, err := s.fileService.GetFilesByEntity(ctx, entityType, entityID, doc.TenantID); err == nil {
		for _, f := range existing {
			if f.FileName != fileName && f.OriginalName != fileName {
				continue
			}
			if !replace {
				s.logger.Info("PDF already registered in files module, skipping duplicate",
					sharedDomain.Field{Key: "document_id", Value: doc.ID.String()},
					sharedDomain.Field{Key: "file_name", Value: fileName})
				return
			}
			_ = s.fileService.DeleteFile(ctx, f.ID) // best-effort; the new upload follows
		}
	}

	resp, err := s.fileService.UploadFile(ctx, fileServices.UploadFileRequest{
		FileName:    fileName,
		Content:     bytes.NewReader(pdf),
		ContentType: "application/pdf",
		FileSize:    int64(len(pdf)),
		Category:    MapDocumentTypeToFileCategory(doc.DocumentType),
		EntityType:  entityType,
		EntityID:    &entityID,
		UploadedBy:  uploadedBy,
		TenantID:    doc.TenantID,
		Metadata:    metadata,
		// A generated document is what the Documents Hub is for.
		InDocumentsHub: true,
	})
	if err != nil {
		s.logger.Warn("Failed to register PDF in files module (non-fatal)",
			sharedDomain.Field{Key: "document_id", Value: doc.ID.String()},
			sharedDomain.Field{Key: "error", Value: err.Error()})
		return
	}
	s.logger.Info("PDF registered in files module",
		sharedDomain.Field{Key: "document_id", Value: doc.ID.String()},
		sharedDomain.Field{Key: "file_id", Value: resp.File.ID.String()},
		sharedDomain.Field{Key: "entity_type", Value: entityType},
		sharedDomain.Field{Key: "entity_id", Value: entityID.String()})
}

// fileRefOf is the entity a document's PDF is filed under: where it belongs in
// the UI (its related entity), else the entity its data came from.
func fileRefOf(doc *domain.Document) string {
	if doc.RelatedEntity != "" {
		return doc.RelatedEntity
	}
	if ec := doc.EntityContext; ec != nil && ec.EntityType != "" && ec.EntityID != "" {
		return ec.EntityType + ":" + ec.EntityID
	}
	return ""
}

// pdfSHA256 is the hex SHA-256 of a PDF, recorded on its revision.
func pdfSHA256(pdf []byte) string {
	sum := sha256.Sum256(pdf)
	return hex.EncodeToString(sum[:])
}
