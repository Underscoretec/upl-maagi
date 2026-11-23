package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	importDomain "maagi/internal/modules/import/domain"
	importdb "maagi/internal/modules/import/infrastructure/sqlc/gen"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/messaging/outbox"
)

// PostgresImportJobRepository implements ImportJobRepository on sqlc/pgx.
//
// import.import_jobs is FORCE ROW LEVEL SECURITY, so every method runs
// through database.InTenantTx: it enlists in the request's ambient tenant tx when
// present, else opens a fresh tenant-scoped tx (SET LOCAL ROLE + app.current_tenant_id),
// and binds the sqlc querier to that tx. Save() publishes its domain events on that
// SAME tx via the outbox (SaveEventCtx → the ambient pgx tx), so the job write + outbox
// rows commit atomically — the pgx equivalent of the old GORM `db.Transaction` +
// `SaveEvent(tx)`. The static CRUD is sqlc (importdb); only the three jsonb columns are
// (un)marshaled here since they carry array/map domain types. The `version` column is
// unused (domain Version is gorm:"-"), matching the prior behavior.
type PostgresImportJobRepository struct {
	pool        *pgxpool.Pool
	outboxStore *outbox.OutboxStore
}

// NewPostgresImportJobRepository creates a new import job repository over the
// RLS-subject pgx pool.
func NewPostgresImportJobRepository(pool *pgxpool.Pool, outboxStore *outbox.OutboxStore) *PostgresImportJobRepository {
	return &PostgresImportJobRepository{pool: pool, outboxStore: outboxStore}
}

func (r *PostgresImportJobRepository) role(ctx context.Context) string {
	return database.UserRoleFromContext(ctx)
}

// Create inserts a new import job. It does NOT publish events (use Save for the
// event-driven path).
func (r *PostgresImportJobRepository) Create(ctx context.Context, job *importDomain.ImportJob) error {
	if job.TenantID.IsEmpty() {
		return domain.NewValidationError("tenant_id", "tenant ID is required")
	}
	return database.InTenantTx(ctx, r.pool, job.TenantID.String(), r.role(ctx),
		func(txCtx context.Context, tx pgx.Tx) error {
			params, err := insertParams(job)
			if err != nil {
				return err
			}
			return importdb.New(tx).InsertImportJob(txCtx, params)
		})
}

// Save creates or updates an import job and publishes its domain events via the outbox
// in the SAME transaction (atomic). New vs update is decided by CreatedAt == UpdatedAt,
// as on the GORM path.
func (r *PostgresImportJobRepository) Save(ctx context.Context, job *importDomain.ImportJob) error {
	if job.TenantID.IsEmpty() {
		return domain.NewValidationError("tenant_id", "tenant ID is required")
	}
	return database.InTenantTx(ctx, r.pool, job.TenantID.String(), r.role(ctx),
		func(txCtx context.Context, tx pgx.Tx) error {
			q := importdb.New(tx)
			var err error
			if job.CreatedAt.Equal(job.UpdatedAt) {
				var params importdb.InsertImportJobParams
				if params, err = insertParams(job); err == nil {
					err = q.InsertImportJob(txCtx, params)
				}
			} else {
				var params importdb.UpdateImportJobParams
				if params, err = updateParams(job); err == nil {
					err = q.UpdateImportJob(txCtx, params)
				}
			}
			if err != nil {
				return fmt.Errorf("failed to save import job: %w", err)
			}
			// Publish domain events to the outbox on this same tx (SaveEventCtx resolves
			// the ambient pgx tx that InTenantTx stashed in txCtx).
			for _, event := range job.GetEvents() {
				if err := r.outboxStore.SaveEventCtx(txCtx, event); err != nil {
					return fmt.Errorf("failed to save event to outbox: %w", err)
				}
			}
			job.ClearEvents()
			return nil
		})
}

// FindByID finds an import job by ID and tenant.
func (r *PostgresImportJobRepository) FindByID(ctx context.Context, id, tenantID domain.ID) (*importDomain.ImportJob, error) {
	var job *importDomain.ImportJob
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), r.role(ctx),
		func(txCtx context.Context, tx pgx.Tx) error {
			m, err := importdb.New(tx).GetImportJobByID(txCtx, importdb.GetImportJobByIDParams{
				ID: pgUUID(id), TenantID: pgUUID(tenantID),
			})
			if err != nil {
				if errors.Is(err, pgx.ErrNoRows) {
					return domain.NewNotFoundError("import_job", "import job not found")
				}
				return err
			}
			j, err := toDomain(m)
			if err != nil {
				return err
			}
			job = j
			return nil
		})
	if err != nil {
		return nil, err
	}
	return job, nil
}

// List lists import jobs for a tenant with filters.
func (r *PostgresImportJobRepository) List(ctx context.Context, tenantID domain.ID, filters importDomain.ImportJobFilters) ([]*importDomain.ImportJob, error) {
	params := importdb.ListImportJobsParams{TenantID: pgUUID(tenantID)}
	if filters.Status != nil {
		params.Status = pgText(string(*filters.Status))
	}
	if filters.Type != nil {
		params.Type = pgText(string(*filters.Type))
	}
	if filters.CreatedBy != nil {
		params.CreatedBy = pgUUID(*filters.CreatedBy)
	}
	if filters.DateFrom != nil {
		params.DateFrom = pgText(*filters.DateFrom)
	}
	if filters.DateTo != nil {
		params.DateTo = pgText(*filters.DateTo)
	}
	if filters.Limit > 0 {
		params.Lim = pgtype.Int4{Int32: int32(filters.Limit), Valid: true}
	}
	if filters.Offset > 0 {
		params.Off = int32(filters.Offset)
	}
	return r.list(ctx, tenantID, params)
}

// GetByStatus gets import jobs by status for a tenant.
func (r *PostgresImportJobRepository) GetByStatus(ctx context.Context, tenantID domain.ID, status importDomain.ImportJobStatus) ([]*importDomain.ImportJob, error) {
	return r.list(ctx, tenantID, importdb.ListImportJobsParams{TenantID: pgUUID(tenantID), Status: pgText(string(status))})
}

// GetByType gets import jobs by type for a tenant.
func (r *PostgresImportJobRepository) GetByType(ctx context.Context, tenantID domain.ID, importType importDomain.ImportJobType) ([]*importDomain.ImportJob, error) {
	return r.list(ctx, tenantID, importdb.ListImportJobsParams{TenantID: pgUUID(tenantID), Type: pgText(string(importType))})
}

// list runs the shared ListImportJobs query (narg filters) inside a tenant tx.
func (r *PostgresImportJobRepository) list(ctx context.Context, tenantID domain.ID, params importdb.ListImportJobsParams) ([]*importDomain.ImportJob, error) {
	var jobs []*importDomain.ImportJob
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), r.role(ctx),
		func(txCtx context.Context, tx pgx.Tx) error {
			rows, err := importdb.New(tx).ListImportJobs(txCtx, params)
			if err != nil {
				return err
			}
			jobs = make([]*importDomain.ImportJob, 0, len(rows))
			for _, m := range rows {
				j, err := toDomain(m)
				if err != nil {
					return err
				}
				jobs = append(jobs, j)
			}
			return nil
		})
	if err != nil {
		return nil, err
	}
	return jobs, nil
}

// Update updates an import job (no events; use Save for the event-driven path).
func (r *PostgresImportJobRepository) Update(ctx context.Context, job *importDomain.ImportJob) error {
	if job.TenantID.IsEmpty() {
		return domain.NewValidationError("tenant_id", "tenant ID is required")
	}
	return database.InTenantTx(ctx, r.pool, job.TenantID.String(), r.role(ctx),
		func(txCtx context.Context, tx pgx.Tx) error {
			params, err := updateParams(job)
			if err != nil {
				return err
			}
			return importdb.New(tx).UpdateImportJob(txCtx, params)
		})
}

// Delete deletes an import job by ID and tenant.
func (r *PostgresImportJobRepository) Delete(ctx context.Context, id, tenantID domain.ID) error {
	return database.InTenantTx(ctx, r.pool, tenantID.String(), r.role(ctx),
		func(txCtx context.Context, tx pgx.Tx) error {
			n, err := importdb.New(tx).DeleteImportJob(txCtx, importdb.DeleteImportJobParams{
				ID: pgUUID(id), TenantID: pgUUID(tenantID),
			})
			if err != nil {
				return err
			}
			if n == 0 {
				return domain.NewNotFoundError("import_job", "import job not found")
			}
			return nil
		})
}

// Count counts import jobs for a tenant.
func (r *PostgresImportJobRepository) Count(ctx context.Context, tenantID domain.ID) (int64, error) {
	var count int64
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), r.role(ctx),
		func(txCtx context.Context, tx pgx.Tx) error {
			n, err := importdb.New(tx).CountImportJobs(txCtx, pgUUID(tenantID))
			count = n
			return err
		})
	return count, err
}

// --- conversions -----------------------------------------------------------------

func insertParams(job *importDomain.ImportJob) (importdb.InsertImportJobParams, error) {
	ve, ed, opts, err := marshalJSON(job)
	if err != nil {
		return importdb.InsertImportJobParams{}, err
	}
	return importdb.InsertImportJobParams{
		ID:                pgUUID(job.ID),
		TenantID:          pgUUID(job.TenantID),
		Type:              string(job.Type),
		FileName:          job.FileName,
		TotalRecords:      int32(job.TotalRecords),
		ProcessedRecords:  int32(job.ProcessedRecords),
		SuccessfulRecords: int32(job.SuccessfulRecords),
		FailedRecords:     int32(job.FailedRecords),
		SkippedRecords:    int32(job.SkippedRecords),
		Status:            string(job.Status),
		ValidationErrors:  ve,
		ErrorDetails:      ed,
		StartedAt:         pgTS(job.StartedAt),
		CompletedAt:       pgTS(job.CompletedAt),
		Options:           opts,
		CreatedAt:         pgTSv(job.CreatedAt),
		UpdatedAt:         pgTSv(job.UpdatedAt),
		CreatedBy:         pgUUID(job.CreatedBy),
		UpdatedBy:         pgUUID(job.UpdatedBy),
	}, nil
}

func updateParams(job *importDomain.ImportJob) (importdb.UpdateImportJobParams, error) {
	ve, ed, opts, err := marshalJSON(job)
	if err != nil {
		return importdb.UpdateImportJobParams{}, err
	}
	return importdb.UpdateImportJobParams{
		ID:                pgUUID(job.ID),
		TenantID:          pgUUID(job.TenantID),
		Type:              string(job.Type),
		FileName:          job.FileName,
		TotalRecords:      int32(job.TotalRecords),
		ProcessedRecords:  int32(job.ProcessedRecords),
		SuccessfulRecords: int32(job.SuccessfulRecords),
		FailedRecords:     int32(job.FailedRecords),
		SkippedRecords:    int32(job.SkippedRecords),
		Status:            string(job.Status),
		ValidationErrors:  ve,
		ErrorDetails:      ed,
		StartedAt:         pgTS(job.StartedAt),
		CompletedAt:       pgTS(job.CompletedAt),
		Options:           opts,
		UpdatedBy:         pgUUID(job.UpdatedBy),
	}, nil
}

// marshalJSON renders the three jsonb columns (parity with GORM serializer:json for the
// slices + domain.JSONMap for options; nil/empty → "null"/"[]").
func marshalJSON(job *importDomain.ImportJob) (validationErrors, errorDetails, options []byte, err error) {
	if validationErrors, err = json.Marshal(job.ValidationErrors); err != nil {
		return nil, nil, nil, fmt.Errorf("marshal validation_errors: %w", err)
	}
	if errorDetails, err = json.Marshal(job.ErrorDetails); err != nil {
		return nil, nil, nil, fmt.Errorf("marshal error_details: %w", err)
	}
	if options, err = json.Marshal(job.Options); err != nil {
		return nil, nil, nil, fmt.Errorf("marshal options: %w", err)
	}
	return validationErrors, errorDetails, options, nil
}

func toDomain(m importdb.ImportImportJob) (*importDomain.ImportJob, error) {
	id, err := idFromPg(m.ID)
	if err != nil {
		return nil, fmt.Errorf("parse import job id: %w", err)
	}
	tenantID, err := idFromPg(m.TenantID)
	if err != nil {
		return nil, fmt.Errorf("parse import job tenant_id: %w", err)
	}
	createdBy, err := idFromPg(m.CreatedBy)
	if err != nil {
		return nil, fmt.Errorf("parse import job created_by: %w", err)
	}
	updatedBy, err := idFromPg(m.UpdatedBy)
	if err != nil {
		return nil, fmt.Errorf("parse import job updated_by: %w", err)
	}

	job := &importDomain.ImportJob{
		Type:              importDomain.ImportJobType(m.Type),
		FileName:          m.FileName,
		TotalRecords:      int(m.TotalRecords),
		ProcessedRecords:  int(m.ProcessedRecords),
		SuccessfulRecords: int(m.SuccessfulRecords),
		FailedRecords:     int(m.FailedRecords),
		SkippedRecords:    int(m.SkippedRecords),
		Status:            importDomain.ImportJobStatus(m.Status),
		StartedAt:         tsPtr(m.StartedAt),
		CompletedAt:       tsPtr(m.CompletedAt),
	}
	job.ID = id
	job.TenantID = tenantID
	job.CreatedBy = createdBy
	job.UpdatedBy = updatedBy
	job.CreatedAt = m.CreatedAt.Time
	job.UpdatedAt = m.UpdatedAt.Time

	if len(m.ValidationErrors) > 0 {
		if err := json.Unmarshal(m.ValidationErrors, &job.ValidationErrors); err != nil {
			return nil, fmt.Errorf("unmarshal validation_errors: %w", err)
		}
	}
	if len(m.ErrorDetails) > 0 {
		if err := json.Unmarshal(m.ErrorDetails, &job.ErrorDetails); err != nil {
			return nil, fmt.Errorf("unmarshal error_details: %w", err)
		}
	}
	if len(m.Options) > 0 {
		if err := json.Unmarshal(m.Options, &job.Options); err != nil {
			return nil, fmt.Errorf("unmarshal options: %w", err)
		}
	}
	return job, nil
}

// --- pgtype helpers --------------------------------------------------------------

func pgUUID(id domain.ID) pgtype.UUID {
	var u pgtype.UUID
	if id.IsEmpty() {
		return u
	}
	_ = u.Scan(id.String())
	return u
}

func idFromPg(u pgtype.UUID) (domain.ID, error) {
	if !u.Valid {
		return domain.ID{}, nil
	}
	v, err := u.Value()
	if err != nil {
		return domain.ID{}, err
	}
	s, _ := v.(string)
	return domain.ParseID(s)
}

func pgText(s string) pgtype.Text { return pgtype.Text{String: s, Valid: true} }

func pgTS(t *time.Time) pgtype.Timestamp {
	if t == nil {
		return pgtype.Timestamp{}
	}
	return pgtype.Timestamp{Time: *t, Valid: true}
}

func pgTSv(t time.Time) pgtype.Timestamp { return pgtype.Timestamp{Time: t, Valid: true} }

func tsPtr(ts pgtype.Timestamp) *time.Time {
	if !ts.Valid {
		return nil
	}
	t := ts.Time
	return &t
}
