package services

import (
	"context"
	"fmt"

	ownerDomain "maagi/internal/modules/owner/domain"
	"maagi/internal/shared/domain"
)

// UploadDocument uploads a new legal document for an owner
func (s *OwnerPortalService) UploadDocument(
	ctx context.Context,
	request UploadDocumentRequest,
) (*ownerDomain.LegalDocument, error) {
	s.logger.Info("Uploading legal document",
		domain.Field{Key: "tenant_id", Value: request.TenantID},
		domain.Field{Key: "owner_id", Value: request.OwnerID},
		domain.Field{Key: "document_type", Value: request.DocumentType},
	)

	// Validate request
	if err := s.validateDocumentUpload(request); err != nil {
		return nil, err
	}

	// Create domain entity
	document := ownerDomain.NewLegalDocument(
		request.OwnerID,
		request.TenantID,
		request.UploadedBy,
		request.PropertyID,
		request.DocumentType,
		request.Title,
		request.Description,
		request.FileURL,
		request.FileSize,
		request.MimeType,
	)

	// Calculate file hash if content provided
	if request.FileContent != nil {
		if err := document.SetFileHash(request.FileContent); err != nil {
			s.logger.Warn("Failed to calculate file hash",
				domain.Field{Key: "error", Value: err.Error()},
			)
		}
	}

	// Save document
	if err := s.portalRepo.CreateLegalDocument(ctx, document); err != nil {
		return nil, fmt.Errorf("failed to create document: %w", err)
	}

	// Publish event via outbox
	event := ownerDomain.NewLegalDocumentUploadedEvent(
		document.ID,
		request.OwnerID,
		request.UploadedBy,
		request.TenantID,
		request.PropertyID,
		request.DocumentType,
		request.Title,
	)

	// Save event to outbox within transaction
	err := s.tx.WithinTenantTx(ctx, request.TenantID.String(), func(ctx context.Context) error {
		return s.outboxStore.SaveEventCtx(ctx, event)
	})

	if err != nil {
		s.logger.Warn("Failed to save document uploaded event to outbox",
			domain.Field{Key: "error", Value: err.Error()},
		)
	}

	s.logger.Info("Document uploaded successfully",
		domain.Field{Key: "document_id", Value: document.ID},
	)

	return document, nil
}

// GetDocuments retrieves legal documents for an owner
func (s *OwnerPortalService) GetDocuments(
	ctx context.Context,
	request GetDocumentsRequest,
) (*ownerDomain.PaginatedLegalDocuments, error) {
	s.logger.Info("Getting legal documents",
		domain.Field{Key: "tenant_id", Value: request.TenantID},
		domain.Field{Key: "owner_id", Value: request.OwnerID},
	)

	if err := s.validateOwnerAccess(request.OwnerID, request.TenantID); err != nil {
		return nil, err
	}

	result, err := s.portalRepo.GetLegalDocumentsByOwner(ctx, request.TenantID, request.OwnerID, request.Filters)
	if err != nil {
		return nil, fmt.Errorf("failed to get documents: %w", err)
	}

	s.logger.Info("Retrieved documents successfully",
		domain.Field{Key: "total", Value: result.Total},
	)

	return result, nil
}

// SearchDocuments searches legal documents for an owner
func (s *OwnerPortalService) SearchDocuments(
	ctx context.Context,
	ownerID, tenantID domain.ID,
	searchQuery string,
) ([]ownerDomain.LegalDocument, error) {
	s.logger.Info("Searching legal documents",
		domain.Field{Key: "tenant_id", Value: tenantID},
		domain.Field{Key: "owner_id", Value: ownerID},
		domain.Field{Key: "query", Value: searchQuery},
	)

	if err := s.validateOwnerAccess(ownerID, tenantID); err != nil {
		return nil, err
	}

	documents, err := s.portalRepo.SearchLegalDocuments(ctx, tenantID, ownerID, searchQuery)
	if err != nil {
		return nil, fmt.Errorf("failed to search documents: %w", err)
	}

	s.logger.Info("Document search completed",
		domain.Field{Key: "results", Value: len(documents)},
	)

	return documents, nil
}
