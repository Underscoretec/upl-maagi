package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/documents/domain"
	documentssqlc "maagi/internal/modules/documents/infrastructure/sqlc"
	documentsdb "maagi/internal/modules/documents/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// document_repository.go — sqlc/pgx implementation of domain.DocumentRepository.
// Part of the documents-module GORM-exit (Track C, first non-financial module).
// Every operation runs through the generated querier bound to a
// database.InTenantTx (SET LOCAL ROLE + app.current_tenant_id), so RLS enforces
// the same tenant isolation the retired GORM path got from
// TenantContextMiddleware. The fixed-shape queries are sqlc; List/Count build a
// dynamic (variable-filter + whitelisted-sort) query in raw pgx over the
// generated DocumentsDocument row.

type documentRepository struct {
	pool   *pgxpool.Pool
	logger sharedDomain.Logger
}

// NewDocumentRepository creates a new document repository over the pgx pool.
func NewDocumentRepository(pool *pgxpool.Pool, logger sharedDomain.Logger) domain.DocumentRepository {
	return &documentRepository{pool: pool, logger: logger}
}

// Create creates a new document.
func (r *documentRepository) Create(ctx context.Context, document *domain.Document) error {
	role := database.UserRoleFromContext(ctx)
	err := database.InTenantTx(ctx, r.pool, document.TenantID.String(), role,
		func(ctx context.Context, tx pgx.Tx) error {
			return documentssqlc.NewQuerier(tx).CreateDocument(ctx, documentToCreateParams(document))
		})
	if err != nil {
		return fmt.Errorf("failed to create document: %w", err)
	}
	return nil
}

// Update updates an existing document.
func (r *documentRepository) Update(ctx context.Context, document *domain.Document) error {
	role := database.UserRoleFromContext(ctx)
	var rows int64
	err := database.InTenantTx(ctx, r.pool, document.TenantID.String(), role,
		func(ctx context.Context, tx pgx.Tx) error {
			n, err := documentssqlc.NewQuerier(tx).UpdateDocument(ctx, documentToUpdateParams(document))
			rows = n
			return err
		})
	if err != nil {
		return fmt.Errorf("failed to update document: %w", err)
	}
	if rows == 0 {
		return sharedDomain.NewNotFoundError("document", document.ID.String())
	}
	return nil
}

// FindByID retrieves a document by ID.
func (r *documentRepository) FindByID(ctx context.Context, id sharedDomain.ID, tenantID sharedDomain.ID) (*domain.Document, error) {
	role := database.UserRoleFromContext(ctx)
	var doc *domain.Document
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), role,
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := documentssqlc.NewQuerier(tx).GetDocumentByID(ctx, documentsdb.GetDocumentByIDParams{
				ID:       idToPgUUID(id),
				TenantID: idToPgUUID(tenantID),
			})
			if err != nil {
				return err
			}
			doc = documentRowToDomain(row)
			return nil
		})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, sharedDomain.NewNotFoundError("document", id.String())
	}
	if err != nil {
		return nil, fmt.Errorf("failed to find document: %w", err)
	}
	return doc, nil
}

// FindByNumber retrieves a document by document number.
func (r *documentRepository) FindByNumber(ctx context.Context, documentNumber string, tenantID sharedDomain.ID) (*domain.Document, error) {
	role := database.UserRoleFromContext(ctx)
	var doc *domain.Document
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), role,
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := documentssqlc.NewQuerier(tx).GetDocumentByNumber(ctx, documentsdb.GetDocumentByNumberParams{
				DocumentNumber: documentNumber,
				TenantID:       idToPgUUID(tenantID),
			})
			if err != nil {
				return err
			}
			doc = documentRowToDomain(row)
			return nil
		})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, sharedDomain.NewNotFoundError("document", documentNumber)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to find document: %w", err)
	}
	return doc, nil
}

// FindLatestByRelatedEntity returns the most-recent non-voided document for a
// (tenant, related_entity, document_type). Returns (nil, nil) on no match.
func (r *documentRepository) FindLatestByRelatedEntity(
	ctx context.Context,
	tenantID sharedDomain.ID,
	relatedEntity string,
	documentType domain.DocumentType,
) (*domain.Document, error) {
	if relatedEntity == "" {
		return nil, nil
	}
	role := database.UserRoleFromContext(ctx)
	var doc *domain.Document
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), role,
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := documentssqlc.NewQuerier(tx).FindLatestDocumentByRelatedEntity(ctx, documentsdb.FindLatestDocumentByRelatedEntityParams{
				TenantID:      idToPgUUID(tenantID),
				RelatedEntity: pgText(relatedEntity),
				DocumentType:  string(documentType),
				Status:        pgText(string(domain.StatusVoided)),
			})
			if err != nil {
				return err
			}
			doc = documentRowToDomain(row)
			return nil
		})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to find latest document by related_entity: %w", err)
	}
	return doc, nil
}

// documentSortColumns whitelists the sort columns List accepts. sort_by/sort_order
// arrive from raw query params (user-controlled); the GORM path interpolated them
// verbatim (a latent injection surface) — this map closes that while preserving
// the accepted values. Unknown values fall back to the GORM repo default.
var documentSortColumns = map[string]string{
	"generated_at":    "generated_at",
	"created_at":      "created_at",
	"updated_at":      "updated_at",
	"sent_at":         "sent_at",
	"document_number": "document_number",
	"document_type":   "document_type",
	"status":          "status",
	"title":           "title",
}

// List retrieves documents with filtering, sorting and pagination.
func (r *documentRepository) List(ctx context.Context, filter domain.DocumentFilter) ([]*domain.Document, int64, error) {
	where, args := buildDocumentFilter(filter)

	sortCol := "generated_at"
	if col, ok := documentSortColumns[strings.ToLower(strings.TrimSpace(filter.SortBy))]; ok {
		sortCol = col
	}
	sortDir := "DESC"
	if strings.EqualFold(strings.TrimSpace(filter.SortOrder), "ASC") {
		sortDir = "ASC"
	}

	listSQL := "SELECT * FROM documents.documents " + where +
		fmt.Sprintf(" ORDER BY %s %s", sortCol, sortDir)
	if filter.Limit > 0 {
		args = append(args, filter.Limit)
		listSQL += fmt.Sprintf(" LIMIT $%d", len(args))
	}
	if filter.Offset > 0 {
		args = append(args, filter.Offset)
		listSQL += fmt.Sprintf(" OFFSET $%d", len(args))
	}
	countSQL := "SELECT COUNT(*) FROM documents.documents " + where

	role := database.UserRoleFromContext(ctx)
	var documents []*domain.Document
	var total int64
	err := database.InTenantTx(ctx, r.pool, filter.TenantID.String(), role,
		func(ctx context.Context, tx pgx.Tx) error {
			// Count uses only the WHERE args (before LIMIT/OFFSET were appended).
			countArgs := args
			if filter.Limit > 0 {
				countArgs = countArgs[:len(countArgs)-1]
			}
			if filter.Offset > 0 {
				countArgs = countArgs[:len(countArgs)-1]
			}
			if err := tx.QueryRow(ctx, countSQL, countArgs...).Scan(&total); err != nil {
				return err
			}
			rows, err := tx.Query(ctx, listSQL, args...)
			if err != nil {
				return err
			}
			models, err := pgx.CollectRows(rows, pgx.RowToStructByPos[documentsdb.DocumentsDocument])
			if err != nil {
				return err
			}
			documents = make([]*domain.Document, len(models))
			for i := range models {
				documents[i] = documentRowToDomain(models[i])
			}
			return nil
		})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list documents: %w", err)
	}
	return documents, total, nil
}

// buildDocumentFilter builds the shared WHERE clause + args for List/Count.
func buildDocumentFilter(filter domain.DocumentFilter) (string, []any) {
	args := []any{idToPgUUID(filter.TenantID)}
	where := "WHERE tenant_id = $1"
	add := func(clause string, val any) {
		args = append(args, val)
		where += fmt.Sprintf(" AND "+clause, len(args))
	}
	if filter.DocumentType != nil {
		add("document_type = $%d", string(*filter.DocumentType))
	}
	if filter.Status != nil {
		add("status = $%d", string(*filter.Status))
	}
	if filter.DateFrom != nil {
		add("generated_at >= $%d", *filter.DateFrom)
	}
	if filter.DateTo != nil {
		add("generated_at <= $%d", *filter.DateTo)
	}
	if filter.RelatedEntity != nil {
		add("related_entity = $%d", *filter.RelatedEntity)
	}
	if filter.SearchQuery != nil && *filter.SearchQuery != "" {
		pattern := "%" + *filter.SearchQuery + "%"
		args = append(args, pattern)
		where += fmt.Sprintf(" AND (document_number ILIKE $%d OR title ILIKE $%d)", len(args), len(args))
	}
	return where, args
}

// Delete deletes a document.
func (r *documentRepository) Delete(ctx context.Context, id sharedDomain.ID, tenantID sharedDomain.ID) error {
	role := database.UserRoleFromContext(ctx)
	var rows int64
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), role,
		func(ctx context.Context, tx pgx.Tx) error {
			n, err := documentssqlc.NewQuerier(tx).DeleteDocument(ctx, documentsdb.DeleteDocumentParams{
				ID:       idToPgUUID(id),
				TenantID: idToPgUUID(tenantID),
			})
			rows = n
			return err
		})
	if err != nil {
		return fmt.Errorf("failed to delete document: %w", err)
	}
	if rows == 0 {
		return sharedDomain.NewNotFoundError("document", id.String())
	}
	return nil
}

// GetNextSequence gets the next sequence number for document numbering, mirroring
// the GORM Transaction + SELECT … FOR UPDATE flow.
func (r *documentRepository) GetNextSequence(
	ctx context.Context, tenantID sharedDomain.ID, documentType domain.DocumentType, year int,
	entityCode string, period string,
) (int, error) {
	role := database.UserRoleFromContext(ctx)
	var sequence int
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), role,
		func(ctx context.Context, tx pgx.Tx) error {
			q := documentssqlc.NewQuerier(tx)
			seq, err := q.GetDocumentSequenceForUpdate(ctx, documentsdb.GetDocumentSequenceForUpdateParams{
				TenantID:     idToPgUUID(tenantID),
				DocumentType: string(documentType),
				Year:         int32(year),
				EntityCode:   entityCode,
				Period:       period,
			})
			if errors.Is(err, pgx.ErrNoRows) {
				now := time.Now().UTC()
				if err := q.InsertDocumentSequence(ctx, documentsdb.InsertDocumentSequenceParams{
					ID:           idToPgUUID(sharedDomain.NewID()),
					TenantID:     idToPgUUID(tenantID),
					DocumentType: string(documentType),
					Year:         int32(year),
					EntityCode:   entityCode,
					Period:       period,
					LastSequence: 1,
					CreatedAt:    pgTimestamp(now),
					UpdatedAt:    pgTimestamp(now),
				}); err != nil {
					return err
				}
				sequence = 1
				return nil
			}
			if err != nil {
				return err
			}
			next := int(seq.LastSequence) + 1
			if err := q.UpdateDocumentSequenceValue(ctx, documentsdb.UpdateDocumentSequenceValueParams{
				ID:           seq.ID,
				LastSequence: int32(next),
				UpdatedAt:    pgTimestamp(time.Now().UTC()),
			}); err != nil {
				return err
			}
			sequence = next
			return nil
		})
	if err != nil {
		return 0, fmt.Errorf("failed to get next sequence: %w", err)
	}
	return sequence, nil
}

// --- mapping ----------------------------------------------------------------

func documentToCreateParams(d *domain.Document) documentsdb.CreateDocumentParams {
	return documentsdb.CreateDocumentParams{
		ID:              idToPgUUID(d.ID),
		TenantID:        idToPgUUID(d.TenantID),
		DocumentNumber:  d.DocumentNumber,
		DocumentType:    string(d.DocumentType),
		TemplateID:      idToPgUUID(d.TemplateID),
		TemplateVersion: int32(d.TemplateVersion),
		Title:           pgText(d.Title),
		Description:     pgText(d.Description),
		Language:        pgText(d.Language),
		HtmlContent:     pgText(d.HTMLContent),
		PdfPath:         pgText(d.PDFPath),
		FileSizeBytes:   pgInt8(d.FileSize),
		Status:          pgText(string(d.Status)),
		GeneratedAt:     pgTimestamp(d.GeneratedAt),
		SentAt:          pgTimestampFromPtr(d.SentAt),
		ArchivedAt:      pgTimestampFromPtr(d.ArchivedAt),
		RelatedEntity:   pgText(d.RelatedEntity),
		GeneratedBy:     idToPgUUID(d.GeneratedBy),
		CreatedAt:       pgTimestamp(d.CreatedAt),
		UpdatedAt:       pgTimestamp(d.UpdatedAt),
		EntityContext:   entityContextToBytes(d.EntityContext),
	}
}

func documentToUpdateParams(d *domain.Document) documentsdb.UpdateDocumentParams {
	return documentsdb.UpdateDocumentParams{
		ID:              idToPgUUID(d.ID),
		TenantID:        idToPgUUID(d.TenantID),
		DocumentNumber:  d.DocumentNumber,
		DocumentType:    string(d.DocumentType),
		TemplateID:      idToPgUUID(d.TemplateID),
		TemplateVersion: int32(d.TemplateVersion),
		Title:           pgText(d.Title),
		Description:     pgText(d.Description),
		Language:        pgText(d.Language),
		HtmlContent:     pgText(d.HTMLContent),
		PdfPath:         pgText(d.PDFPath),
		FileSizeBytes:   pgInt8(d.FileSize),
		Status:          pgText(string(d.Status)),
		GeneratedAt:     pgTimestamp(d.GeneratedAt),
		SentAt:          pgTimestampFromPtr(d.SentAt),
		ArchivedAt:      pgTimestampFromPtr(d.ArchivedAt),
		RelatedEntity:   pgText(d.RelatedEntity),
		GeneratedBy:     idToPgUUID(d.GeneratedBy),
		UpdatedAt:       pgTimestamp(d.UpdatedAt),
		EntityContext:   entityContextToBytes(d.EntityContext),
	}
}

func documentRowToDomain(row documentsdb.DocumentsDocument) *domain.Document {
	return &domain.Document{
		ID:              pgUUIDToID(row.ID),
		TenantID:        pgUUIDToID(row.TenantID),
		DocumentNumber:  row.DocumentNumber,
		DocumentType:    domain.DocumentType(row.DocumentType),
		TemplateID:      pgUUIDToID(row.TemplateID),
		TemplateVersion: int(row.TemplateVersion),
		Title:           textVal(row.Title),
		Description:     textVal(row.Description),
		Language:        textVal(row.Language),
		HTMLContent:     textVal(row.HtmlContent),
		PDFPath:         textVal(row.PdfPath),
		FileSize:        int8ToInt64(row.FileSizeBytes),
		Status:          domain.DocumentStatus(textVal(row.Status)),
		GeneratedAt:     tsToTime(row.GeneratedAt),
		SentAt:          tsToTimePtr(row.SentAt),
		ArchivedAt:      tsToTimePtr(row.ArchivedAt),
		EntityContext:   entityContextFromBytes(row.EntityContext),
		RelatedEntity:   textVal(row.RelatedEntity),
		GeneratedBy:     pgUUIDToID(row.GeneratedBy),
		CreatedAt:       tsToTime(row.CreatedAt),
		UpdatedAt:       tsToTime(row.UpdatedAt),
	}
}

// entityContextToBytes serializes *DocumentEntityContext to jsonb bytes,
// preserving GORM's serializer:json NULL semantics (nil pointer ⇒ SQL NULL).
func entityContextToBytes(ec *domain.DocumentEntityContext) []byte {
	if ec == nil {
		return nil
	}
	b, err := json.Marshal(ec)
	if err != nil {
		return nil
	}
	return b
}

// entityContextFromBytes decodes a nullable entity_context jsonb column into a
// *DocumentEntityContext (NULL/empty/"null" ⇒ nil, matching the GORM read).
func entityContextFromBytes(raw []byte) *domain.DocumentEntityContext {
	if len(raw) == 0 || string(raw) == "null" {
		return nil
	}
	var ec domain.DocumentEntityContext
	if err := json.Unmarshal(raw, &ec); err != nil {
		return nil
	}
	return &ec
}
