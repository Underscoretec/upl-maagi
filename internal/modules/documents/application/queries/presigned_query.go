package queries

import (
    "context"
    "fmt"
    "time"

    "maagi/internal/modules/documents/application/services"
    sharedDomain "maagi/internal/shared/domain"
)

// GetDocumentPresignedURLQuery represents a request for a presigned URL
type GetDocumentPresignedURLQuery struct {
    DocumentID sharedDomain.ID
    TenantID   sharedDomain.ID
    ExpiresIn  time.Duration
}

// GetDocumentPresignedURLHandler generates presigned URLs for documents
type GetDocumentPresignedURLHandler struct {
    documentService *services.DocumentGenerationService
    logger          sharedDomain.Logger
}

// NewGetDocumentPresignedURLHandler creates a new handler
func NewGetDocumentPresignedURLHandler(documentService *services.DocumentGenerationService, logger sharedDomain.Logger) *GetDocumentPresignedURLHandler {
    return &GetDocumentPresignedURLHandler{documentService: documentService, logger: logger}
}

// Handle executes the query and returns a presigned URL
func (h *GetDocumentPresignedURLHandler) Handle(ctx context.Context, query GetDocumentPresignedURLQuery) (string, error) {
    if query.DocumentID.IsEmpty() || query.TenantID.IsEmpty() {
        return "", fmt.Errorf("document_id and tenant_id are required")
    }

    url, err := h.documentService.GetDocumentPDFURL(ctx, query.DocumentID, query.TenantID, query.ExpiresIn)
    if err != nil {
        return "", fmt.Errorf("failed to generate presigned URL: %w", err)
    }

    return url, nil
}
