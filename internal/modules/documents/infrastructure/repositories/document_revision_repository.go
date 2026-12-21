package repositories

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/documents/domain"
	documentssqlc "maagi/internal/modules/documents/infrastructure/sqlc"
	documentsdb "maagi/internal/modules/documents/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// document_revision_repository.go — sqlc/pgx implementation of
// domain.DocumentRevisionRepository. FORCE RLS + tenant_isolation scope every
// row; InTenantTx enlists in the caller's transaction when ctx carries one, so
// a revision is written atomically with its document.

type documentRevisionRepository struct {
	pool *pgxpool.Pool
}

// NewDocumentRevisionRepository creates the document revision repository.
func NewDocumentRevisionRepository(pool *pgxpool.Pool) domain.DocumentRevisionRepository {
	return &documentRevisionRepository{pool: pool}
}

func (r *documentRevisionRepository) inTenant(ctx context.Context, tenantID sharedDomain.ID, fn func(ctx context.Context, q *documentsdb.Queries) error) error {
	return database.InTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error { return fn(ctx, documentssqlc.NewQuerier(tx)) })
}

// Create records a revision.
func (r *documentRevisionRepository) Create(ctx context.Context, rev *domain.DocumentRevision) error {
	err := r.inTenant(ctx, rev.TenantID, func(ctx context.Context, q *documentsdb.Queries) error {
		return q.CreateDocumentRevision(ctx, documentsdb.CreateDocumentRevisionParams{
			ID:                idToPgUUID(rev.ID),
			TenantID:          idToPgUUID(rev.TenantID),
			DocumentID:        idToPgUUID(rev.DocumentID),
			Revision:          int32(rev.Revision),
			Status:            string(rev.Status),
			Reason:            string(rev.Reason),
			TemplateID:        idPtrToPgUUID(rev.TemplateID),
			TemplateVersionID: idPtrToPgUUID(rev.TemplateVersionID),
			TemplateVersion:   int32(rev.TemplateVersion),
			Engine:            string(rev.Engine),
			Renderer:          rev.Renderer,
			BrandingHash:      rev.BrandingHash,
			RenderInput:       []byte(rev.RenderInput),
			PdfPath:           rev.PDFPath,
			PdfSha256:         rev.PDFSHA256,
			PdfSize:           rev.PDFSize,
			FailureCode:       rev.FailureCode,
			CreatedBy:         idPtrToPgUUID(rev.CreatedBy),
			CreatedAt:         pgTimestamptz(rev.CreatedAt),
			UpdatedAt:         pgTimestamptz(rev.UpdatedAt),
		})
	})
	if err != nil {
		return fmt.Errorf("create document revision: %w", err)
	}
	return nil
}

// ListByDocument returns the document's revisions, newest first.
func (r *documentRevisionRepository) ListByDocument(ctx context.Context, tenantID, documentID sharedDomain.ID) ([]*domain.DocumentRevision, error) {
	var out []*domain.DocumentRevision
	err := r.inTenant(ctx, tenantID, func(ctx context.Context, q *documentsdb.Queries) error {
		rows, err := q.ListDocumentRevisions(ctx, documentsdb.ListDocumentRevisionsParams{
			TenantID: idToPgUUID(tenantID), DocumentID: idToPgUUID(documentID),
		})
		if err != nil {
			return err
		}
		out = make([]*domain.DocumentRevision, 0, len(rows))
		for _, row := range rows {
			out = append(out, documentRevisionFromRow(row))
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("list document revisions: %w", err)
	}
	return out, nil
}

// Latest returns the newest revision, or nil when the document has none.
func (r *documentRevisionRepository) Latest(ctx context.Context, tenantID, documentID sharedDomain.ID) (*domain.DocumentRevision, error) {
	var out *domain.DocumentRevision
	err := r.inTenant(ctx, tenantID, func(ctx context.Context, q *documentsdb.Queries) error {
		row, err := q.GetLatestDocumentRevision(ctx, documentsdb.GetLatestDocumentRevisionParams{
			TenantID: idToPgUUID(tenantID), DocumentID: idToPgUUID(documentID),
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		out = documentRevisionFromRow(row)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("latest document revision: %w", err)
	}
	return out, nil
}

// Get returns one revision, or nil when the tenant has no such revision.
func (r *documentRevisionRepository) Get(ctx context.Context, tenantID, revisionID sharedDomain.ID) (*domain.DocumentRevision, error) {
	var out *domain.DocumentRevision
	err := r.inTenant(ctx, tenantID, func(ctx context.Context, q *documentsdb.Queries) error {
		row, err := q.GetDocumentRevision(ctx, documentsdb.GetDocumentRevisionParams{
			TenantID: idToPgUUID(tenantID), ID: idToPgUUID(revisionID),
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		out = documentRevisionFromRow(row)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("get document revision: %w", err)
	}
	return out, nil
}

// Finish records how a rendering revision ended. It reports false when the
// revision was no longer rendering (a job that ran again after it finished).
func (r *documentRevisionRepository) Finish(ctx context.Context, rev *domain.DocumentRevision) (bool, error) {
	var changed int64
	err := r.inTenant(ctx, rev.TenantID, func(ctx context.Context, q *documentsdb.Queries) error {
		n, err := q.FinishDocumentRevision(ctx, documentsdb.FinishDocumentRevisionParams{
			TenantID:     idToPgUUID(rev.TenantID),
			ID:           idToPgUUID(rev.ID),
			Status:       string(rev.Status),
			Renderer:     rev.Renderer,
			BrandingHash: rev.BrandingHash,
			PdfPath:      rev.PDFPath,
			PdfSha256:    rev.PDFSHA256,
			PdfSize:      rev.PDFSize,
			FailureCode:  rev.FailureCode,
			UpdatedAt:    pgTimestamptz(rev.UpdatedAt),
		})
		changed = n
		return err
	})
	if err != nil {
		return false, fmt.Errorf("finish document revision: %w", err)
	}
	return changed > 0, nil
}

func documentRevisionFromRow(row documentsdb.DocumentsDocumentRevision) *domain.DocumentRevision {
	return &domain.DocumentRevision{
		ID:                pgUUIDToID(row.ID),
		TenantID:          pgUUIDToID(row.TenantID),
		DocumentID:        pgUUIDToID(row.DocumentID),
		Revision:          int(row.Revision),
		Status:            domain.RevisionStatus(row.Status),
		Reason:            domain.RevisionReason(row.Reason),
		TemplateID:        pgUUIDToIDPtr(row.TemplateID),
		TemplateVersionID: pgUUIDToIDPtr(row.TemplateVersionID),
		TemplateVersion:   int(row.TemplateVersion),
		Engine:            domain.TemplateEngine(row.Engine),
		Renderer:          row.Renderer,
		BrandingHash:      row.BrandingHash,
		RenderInput:       row.RenderInput,
		PDFPath:           row.PdfPath,
		PDFSHA256:         row.PdfSha256,
		PDFSize:           row.PdfSize,
		FailureCode:       row.FailureCode,
		CreatedBy:         pgUUIDToIDPtr(row.CreatedBy),
		CreatedAt:         row.CreatedAt.Time,
		UpdatedAt:         row.UpdatedAt.Time,
	}
}
