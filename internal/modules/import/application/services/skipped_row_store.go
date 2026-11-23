package services

import (
	"context"

	importDomain "maagi/internal/modules/import/domain"
	"maagi/internal/shared/domain"
)

// SkippedRowStore persists and retrieves per-row skip detail for import jobs. The
// concrete implementation (repositories.ImportSkippedRowStore) owns the
// persistence driver, keeping the orchestrator/handler free of one. Writes are
// best-effort metadata alongside the (GORM-owned) import job — deliberately NOT
// transactional with the job update, since a skip record is diagnostic, not
// business state.
type SkippedRowStore interface {
	// SaveSkippedRows persists the given skipped rows for a job. Idempotency is
	// the caller's concern (called once at finalize).
	SaveSkippedRows(ctx context.Context, tenantID, jobID domain.ID, rows []importDomain.SkippedRow) error
	// ListSkippedRows returns a job's skipped rows ordered by row number.
	ListSkippedRows(ctx context.Context, tenantID, jobID domain.ID) ([]importDomain.SkippedRow, error)
}
