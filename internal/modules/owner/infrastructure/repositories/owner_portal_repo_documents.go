package repositories

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"maagi/internal/modules/owner/domain"
	ownerdb "maagi/internal/modules/owner/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/database/pgconv"
)

// CreateLegalDocument creates a new legal document.
func (r *OwnerPortalRepository) CreateLegalDocument(ctx context.Context, document *domain.LegalDocument) error {
	if err := document.Validate(); err != nil {
		return fmt.Errorf("invalid legal document: %w", err)
	}
	now := time.Now().UTC()
	if document.CreatedAt.IsZero() {
		document.CreatedAt = now
	}
	document.UpdatedAt = now
	if document.UploadedAt.IsZero() {
		document.UploadedAt = now
	}
	return database.InTenantTx(ctx, r.pilotPool, document.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			if err := ownerdb.New(tx).CreateLegalDocument(ctx, ownerdb.CreateLegalDocumentParams{
				ID:                  pgconv.IDToPgUUID(document.ID),
				OwnerID:             pgconv.IDToPgUUID(document.OwnerID),
				PropertyID:          pgconv.IDPtrToPgUUID(document.PropertyID),
				DocumentType:        string(document.DocumentType),
				DocumentTitle:       document.DocumentTitle,
				DocumentDescription: pgconv.PgText(document.DocumentDescription),
				FileUrl:             document.FileURL,
				FileSize:            pgconv.PgInt8(document.FileSize),
				MimeType:            pgconv.PgText(document.MimeType),
				FileHash:            pgconv.PgText(document.FileHash),
				UploadedAt:          pgconv.PgTimestamptz(document.UploadedAt),
				UploadedBy:          pgconv.IDPtrToPgUUID(document.UploadedBy),
				Metadata:            jsonOrEmpty(document.Metadata, "{}"),
				Tags:                jsonOrEmpty(document.Tags, "[]"),
				CreatedAt:           pgconv.PgTimestamptz(document.CreatedAt),
				UpdatedAt:           pgconv.PgTimestamptz(document.UpdatedAt),
				TenantID:            pgconv.IDToPgUUID(document.TenantID),
				Version:             pgconv.PgInt4(1),
			}); err != nil {
				return fmt.Errorf("failed to create legal document: %w", err)
			}
			return nil
		})
}

// GetLegalDocumentByID retrieves a legal document by ID.
func (r *OwnerPortalRepository) GetLegalDocumentByID(ctx context.Context, tenantID, documentID sharedDomain.ID) (*domain.LegalDocument, error) {
	var result *domain.LegalDocument
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			row, e := ownerdb.New(tx).GetLegalDocumentByID(ctx, ownerdb.GetLegalDocumentByIDParams{
				ID: pgconv.IDToPgUUID(documentID), TenantID: pgconv.IDToPgUUID(tenantID),
			})
			if errors.Is(e, pgx.ErrNoRows) {
				return sharedDomain.NewDomainError("document_not_found", "Legal document not found")
			}
			if e != nil {
				return e
			}
			d := legalDocFromRow(row)
			result = &d
			return nil
		})
	if err != nil {
		return nil, err
	}
	return result, nil
}

// GetLegalDocumentsByOwner retrieves legal documents for an owner with filtering.
func (r *OwnerPortalRepository) GetLegalDocumentsByOwner(ctx context.Context, tenantID, ownerID sharedDomain.ID, filters domain.LegalDocumentFilters) (*domain.PaginatedLegalDocuments, error) {
	page, limit, offset := calculatePagination(filters.Page, filters.Limit)
	sortBy := filters.SortBy
	if sortBy == "" {
		sortBy = "uploaded_at"
	}
	sortDesc := filters.SortOrder != "asc"

	var propertyID pgtype.UUID
	if filters.PropertyID != nil && !filters.PropertyID.IsEmpty() {
		propertyID = pgconv.IDToPgUUID(*filters.PropertyID)
	}
	var docType pgtype.Text
	if filters.DocumentType.IsValid() {
		docType = pgconv.PgText(string(filters.DocumentType))
	}

	var total int64
	var out []domain.LegalDocument
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			q := ownerdb.New(tx)
			n, e := q.CountLegalDocumentsByOwner(ctx, ownerdb.CountLegalDocumentsByOwnerParams{
				TenantID:     pgconv.IDToPgUUID(tenantID),
				OwnerID:      pgconv.IDToPgUUID(ownerID),
				PropertyID:   propertyID,
				DocumentType: docType,
				UploadedFrom: pgconv.PgTimestamptzPtr(filters.UploadedFrom),
				UploadedTo:   pgconv.PgTimestamptzPtr(filters.UploadedTo),
			})
			if e != nil {
				return fmt.Errorf("failed to count legal documents: %w", e)
			}
			total = n
			rows, e := q.ListLegalDocumentsByOwner(ctx, ownerdb.ListLegalDocumentsByOwnerParams{
				TenantID:     pgconv.IDToPgUUID(tenantID),
				OwnerID:      pgconv.IDToPgUUID(ownerID),
				PropertyID:   propertyID,
				DocumentType: docType,
				UploadedFrom: pgconv.PgTimestamptzPtr(filters.UploadedFrom),
				UploadedTo:   pgconv.PgTimestamptzPtr(filters.UploadedTo),
				SortBy:       sortBy,
				SortDesc:     sortDesc,
				Lim:          int32(limit),
				Off:          int32(offset),
			})
			if e != nil {
				return fmt.Errorf("failed to get legal documents: %w", e)
			}
			for _, row := range rows {
				out = append(out, legalDocFromRow(ownerdb.GetLegalDocumentByIDRow(row)))
			}
			return nil
		})
	if err != nil {
		return nil, err
	}
	return buildPaginatedLegalDocuments(out, total, page, limit), nil
}

// UpdateLegalDocument updates an existing legal document.
func (r *OwnerPortalRepository) UpdateLegalDocument(ctx context.Context, document *domain.LegalDocument) error {
	if err := document.Validate(); err != nil {
		return fmt.Errorf("invalid legal document: %w", err)
	}
	document.UpdatedAt = time.Now().UTC()
	return database.InTenantTx(ctx, r.pilotPool, document.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			if _, err := ownerdb.New(tx).UpdateLegalDocument(ctx, ownerdb.UpdateLegalDocumentParams{
				ID:                  pgconv.IDToPgUUID(document.ID),
				OwnerID:             pgconv.IDToPgUUID(document.OwnerID),
				PropertyID:          pgconv.IDPtrToPgUUID(document.PropertyID),
				DocumentType:        string(document.DocumentType),
				DocumentTitle:       document.DocumentTitle,
				DocumentDescription: pgconv.PgText(document.DocumentDescription),
				FileUrl:             document.FileURL,
				FileSize:            pgconv.PgInt8(document.FileSize),
				MimeType:            pgconv.PgText(document.MimeType),
				FileHash:            pgconv.PgText(document.FileHash),
				UploadedAt:          pgconv.PgTimestamptz(document.UploadedAt),
				UploadedBy:          pgconv.IDPtrToPgUUID(document.UploadedBy),
				Metadata:            jsonOrEmpty(document.Metadata, "{}"),
				Tags:                jsonOrEmpty(document.Tags, "[]"),
				UpdatedAt:           pgconv.PgTimestamptz(document.UpdatedAt),
				TenantID:            pgconv.IDToPgUUID(document.TenantID),
			}); err != nil {
				return fmt.Errorf("failed to update legal document: %w", err)
			}
			return nil
		})
}

// DeleteLegalDocument deletes a legal document by ID.
func (r *OwnerPortalRepository) DeleteLegalDocument(ctx context.Context, tenantID, documentID sharedDomain.ID) error {
	return database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			n, err := ownerdb.New(tx).DeleteLegalDocument(ctx, ownerdb.DeleteLegalDocumentParams{
				ID: pgconv.IDToPgUUID(documentID), TenantID: pgconv.IDToPgUUID(tenantID),
			})
			if err != nil {
				return fmt.Errorf("failed to delete legal document: %w", err)
			}
			if n == 0 {
				return sharedDomain.NewDomainError("document_not_found", "Legal document not found")
			}
			return nil
		})
}

// SearchLegalDocuments performs full-text search on legal documents.
func (r *OwnerPortalRepository) SearchLegalDocuments(ctx context.Context, tenantID, ownerID sharedDomain.ID, searchQuery string) ([]domain.LegalDocument, error) {
	var documents []domain.LegalDocument
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			rows, e := ownerdb.New(tx).SearchLegalDocuments(ctx, ownerdb.SearchLegalDocumentsParams{
				TenantID:       pgconv.IDToPgUUID(tenantID),
				OwnerID:        pgconv.IDToPgUUID(ownerID),
				PlaintoTsquery: searchQuery,
			})
			if e != nil {
				return e
			}
			for _, row := range rows {
				documents = append(documents, legalDocFromRow(ownerdb.GetLegalDocumentByIDRow(row)))
			}
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("failed to search legal documents: %w", err)
	}
	return documents, nil
}
