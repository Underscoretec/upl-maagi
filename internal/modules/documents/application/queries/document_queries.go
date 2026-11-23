package queries

import (
	"context"
	"fmt"

	"maagi/internal/modules/documents/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// GetDocumentQuery represents a query to get a single document
type GetDocumentQuery struct {
	DocumentID sharedDomain.ID
	TenantID   sharedDomain.ID
}

// GetDocumentQueryHandler handles document retrieval queries
type GetDocumentQueryHandler struct {
	documentRepo domain.DocumentRepository
	logger       sharedDomain.Logger
}

// NewGetDocumentQueryHandler creates a new handler
func NewGetDocumentQueryHandler(
	documentRepo domain.DocumentRepository,
	logger sharedDomain.Logger,
) *GetDocumentQueryHandler {
	return &GetDocumentQueryHandler{
		documentRepo: documentRepo,
		logger:       logger,
	}
}

// Handle executes the get document query
func (h *GetDocumentQueryHandler) Handle(ctx context.Context, query GetDocumentQuery) (*domain.Document, error) {
	if query.DocumentID.IsEmpty() || query.TenantID.IsEmpty() {
		return nil, fmt.Errorf("document_id and tenant_id are required")
	}

	doc, err := h.documentRepo.FindByID(ctx, query.DocumentID, query.TenantID)
	if err != nil {
		return nil, fmt.Errorf("document not found: %w", err)
	}

	return doc, nil
}

// ListDocumentsQuery represents a query to list documents with filtering
type ListDocumentsQuery struct {
	TenantID      sharedDomain.ID
	DocumentType  *domain.DocumentType
	Status        *domain.DocumentStatus
	DateFrom      *string
	DateTo        *string
	RelatedEntity *string
	SearchQuery   *string
	Limit         int
	Offset        int
	SortBy        string
	SortOrder     string
}

// ListDocumentsResult represents the result of a list documents query
type ListDocumentsResult struct {
	Documents  []*domain.Document
	TotalCount int64
	Limit      int
	Offset     int
}

// ListDocumentsQueryHandler handles document listing queries
type ListDocumentsQueryHandler struct {
	documentRepo domain.DocumentRepository
	logger       sharedDomain.Logger
}

// NewListDocumentsQueryHandler creates a new handler
func NewListDocumentsQueryHandler(
	documentRepo domain.DocumentRepository,
	logger sharedDomain.Logger,
) *ListDocumentsQueryHandler {
	return &ListDocumentsQueryHandler{
		documentRepo: documentRepo,
		logger:       logger,
	}
}

// Handle executes the list documents query
func (h *ListDocumentsQueryHandler) Handle(ctx context.Context, query ListDocumentsQuery) (*ListDocumentsResult, error) {
	if query.TenantID.IsEmpty() {
		return nil, fmt.Errorf("tenant_id is required")
	}

	// Set defaults
	if query.Limit <= 0 {
		query.Limit = 20
	}
	if query.Limit > 100 {
		query.Limit = 100
	}
	if query.SortBy == "" {
		query.SortBy = "created_at"
	}
	if query.SortOrder == "" {
		query.SortOrder = "DESC"
	}

	// Build filter
	filter := domain.DocumentFilter{
		TenantID:      query.TenantID,
		DocumentType:  query.DocumentType,
		Status:        query.Status,
		DateFrom:      query.DateFrom,
		DateTo:        query.DateTo,
		RelatedEntity: query.RelatedEntity,
		SearchQuery:   query.SearchQuery,
		Limit:         query.Limit,
		Offset:        query.Offset,
		SortBy:        query.SortBy,
		SortOrder:     query.SortOrder,
	}

	// Execute query
	documents, totalCount, err := h.documentRepo.List(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("failed to list documents: %w", err)
	}

	return &ListDocumentsResult{
		Documents:  documents,
		TotalCount: totalCount,
		Limit:      query.Limit,
		Offset:     query.Offset,
	}, nil
}

// GetDocumentByNumberQuery represents a query to get a document by its number
type GetDocumentByNumberQuery struct {
	DocumentNumber string
	TenantID       sharedDomain.ID
}

// GetDocumentByNumberQueryHandler handles document retrieval by number
type GetDocumentByNumberQueryHandler struct {
	documentRepo domain.DocumentRepository
	logger       sharedDomain.Logger
}

// NewGetDocumentByNumberQueryHandler creates a new handler
func NewGetDocumentByNumberQueryHandler(
	documentRepo domain.DocumentRepository,
	logger sharedDomain.Logger,
) *GetDocumentByNumberQueryHandler {
	return &GetDocumentByNumberQueryHandler{
		documentRepo: documentRepo,
		logger:       logger,
	}
}

// Handle executes the get document by number query
func (h *GetDocumentByNumberQueryHandler) Handle(ctx context.Context, query GetDocumentByNumberQuery) (*domain.Document, error) {
	if query.DocumentNumber == "" || query.TenantID.IsEmpty() {
		return nil, fmt.Errorf("document_number and tenant_id are required")
	}

	doc, err := h.documentRepo.FindByNumber(ctx, query.DocumentNumber, query.TenantID)
	if err != nil {
		return nil, fmt.Errorf("document not found: %w", err)
	}

	return doc, nil
}
