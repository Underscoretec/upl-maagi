package ocr

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	ocrdb "maagi/internal/shared/infrastructure/ocr/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// OCRJobStore persists and retrieves OCR jobs.
type OCRJobStore interface {
	Create(ctx context.Context, job *OCRJob, req SubmitRequest) error
	GetByID(ctx context.Context, jobID sharedDomain.ID) (*OCRJob, error)
	UpdateStatus(ctx context.Context, jobID sharedDomain.ID, status JobStatus, progress int, errMsg, provider string) error
	Complete(ctx context.Context, jobID sharedDomain.ID, result *OCRResult, finishedAt time.Time) error
}

// PgxJobStore implements OCRJobStore backed by PostgreSQL via sqlc/pgx over the
// shared pilot pool. ocr.ocr_jobs has FORCE row-level security, so every query
// runs inside database.RunInTenantTx (sets the tenant GUC). Create carries the
// tenant explicitly (req.TenantID); the id-only ops (GetByID/UpdateStatus/
// Complete) derive it from the context — the async worker seeds the job's tenant
// into its context (see Service.process).
type PgxJobStore struct {
	pilotPool *pgxpool.Pool
}

// NewJobStore creates a sqlc/pgx-backed OCRJobStore.
func NewJobStore(pilotPool *pgxpool.Pool) OCRJobStore {
	return &PgxJobStore{pilotPool: pilotPool}
}

// Create inserts a new job row with status=pending.
func (s *PgxJobStore) Create(ctx context.Context, job *OCRJob, req SubmitRequest) error {
	metaJSON, _ := json.Marshal(req.Metadata)
	if len(metaJSON) == 0 {
		metaJSON = []byte("{}")
	}
	if err := database.RunInTenantTx(ctx, s.pilotPool, req.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return ocrdb.New(tx).CreateOcrJob(ctx, ocrdb.CreateOcrJobParams{
				ID:           idToPgUUID(job.ID),
				TenantID:     idToPgUUID(req.TenantID),
				FileID:       idToPgUUID(req.FileID),
				DocumentType: string(req.DocumentType),
				Status:       string(JobStatusPending),
				Provider:     pgText(job.Provider),
				Language:     pgText(req.Language),
				Metadata:     metaJSON,
				CreatedAt:    pgTimestamptzFromTime(job.CreatedAt),
				CreatedBy:    idToPgUUID(req.CreatedBy),
			})
		}); err != nil {
		return fmt.Errorf("job_store: create failed: %w", err)
	}
	return nil
}

// GetByID retrieves a job by its UUID (tenant from context, RLS-scoped).
func (s *PgxJobStore) GetByID(ctx context.Context, jobID sharedDomain.ID) (*OCRJob, error) {
	var row ocrdb.OcrOcrJob
	found := false
	err := database.RunInTenantTx(ctx, s.pilotPool, database.TenantFromContext(ctx), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			r, err := ocrdb.New(tx).GetOcrJobByID(ctx, idToPgUUID(jobID))
			if errors.Is(err, pgx.ErrNoRows) {
				return nil
			}
			if err != nil {
				return err
			}
			row = r
			found = true
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("job_store: get failed: %w", err)
	}
	if !found {
		return nil, sharedDomain.NewDomainError("ocr_job_not_found", fmt.Sprintf("OCR job %s not found", jobID))
	}
	return rowToJob(row)
}

// UpdateStatus sets the status, optional error, and provider (progress is derived
// from status). Tenant from context (RLS-scoped).
func (s *PgxJobStore) UpdateStatus(
	ctx context.Context,
	jobID sharedDomain.ID,
	status JobStatus,
	_ int, // progress — stored implicitly via status for Phase 10
	errMsg, provider string,
) error {
	if err := database.RunInTenantTx(ctx, s.pilotPool, database.TenantFromContext(ctx), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			_, err := ocrdb.New(tx).UpdateOcrJobStatus(ctx, ocrdb.UpdateOcrJobStatusParams{
				ID:      idToPgUUID(jobID),
				Status:  string(status),
				Error:   pgText(errMsg),
				Column4: provider, // COALESCE(NULLIF($4,''), provider) — keeps existing when ""
			})
			return err
		}); err != nil {
		return fmt.Errorf("job_store: update status failed: %w", err)
	}
	return nil
}

// Complete marks the job completed, writes the result JSON, and records finish time.
func (s *PgxJobStore) Complete(ctx context.Context, jobID sharedDomain.ID, result *OCRResult, finishedAt time.Time) error {
	resultJSON, err := json.Marshal(result)
	if err != nil {
		return fmt.Errorf("job_store: marshal result failed: %w", err)
	}
	if err := database.RunInTenantTx(ctx, s.pilotPool, database.TenantFromContext(ctx), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			_, err := ocrdb.New(tx).CompleteOcrJob(ctx, ocrdb.CompleteOcrJobParams{
				ID:         idToPgUUID(jobID),
				ResultJson: resultJSON,
				FinishedAt: pgTimestamptzFromTime(finishedAt),
			})
			return err
		}); err != nil {
		return fmt.Errorf("job_store: complete failed: %w", err)
	}
	return nil
}

func rowToJob(rec ocrdb.OcrOcrJob) (*OCRJob, error) {
	job := &OCRJob{
		ID:        pgUUIDToID(rec.ID),
		TenantID:  pgUUIDToID(rec.TenantID),
		Status:    JobStatus(rec.Status),
		Provider:  pgTextValue(rec.Provider),
		LatencyMS: int(rec.LatencyMs.Int32),
		Error:     pgTextValue(rec.Error),
	}
	if rec.CreatedAt.Valid {
		job.CreatedAt = rec.CreatedAt.Time
	}
	job.FinishedAt = timePtrFromPg(rec.FinishedAt)

	if len(rec.ResultJson) > 0 {
		var result OCRResult
		if err := json.Unmarshal(rec.ResultJson, &result); err == nil {
			job.Result = &result
		}
	}

	// Derive progress from status (mirrors the GORM recordToJob).
	switch job.Status {
	case JobStatusPending:
		job.Progress = 0
	case JobStatusProcessing:
		job.Progress = 10
	case JobStatusCompleted:
		job.Progress = 100
	}
	return job, nil
}
