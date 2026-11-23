package repositories

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	rentalDomain "maagi/internal/modules/rental/domain"
	rentalsqlc "maagi/internal/modules/rental/infrastructure/sqlc"
	rentaldb "maagi/internal/modules/rental/infrastructure/sqlc/gen"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/messaging/outbox"
)

// VettingWorkflowRepositoryImpl is the sqlc/pgx implementation of
// VettingWorkflowRepository over the RLS-fenced pilot pool. rental.vetting_workflows
// is FORCE RLS; every method runs inside runInTenantTx. Save persists workflow +
// domain events atomically via the pgx outbox path. The domain maps a subset of the
// columns; legacy columns (background/employment/reference/credit_check_*,
// decision_*, external_provider/_reference_id, reviewer_id, income_*,
// estimated_completion) are kept at DB default; version is gorm:"-".
type VettingWorkflowRepositoryImpl struct {
	pool        *pgxpool.Pool
	outboxStore *outbox.OutboxStore
}

func NewVettingWorkflowRepository(pool *pgxpool.Pool, outboxStore *outbox.OutboxStore) rentalDomain.VettingWorkflowRepository {
	return &VettingWorkflowRepositoryImpl{pool: pool, outboxStore: outboxStore}
}

func durToInt8(d *time.Duration) pgtype.Int8 {
	if d == nil {
		return pgtype.Int8{}
	}
	return pgtype.Int8{Int64: int64(*d), Valid: true}
}

func int8ToDur(v pgtype.Int8) *time.Duration {
	if !v.Valid {
		return nil
	}
	d := time.Duration(v.Int64)
	return &d
}

func (r *VettingWorkflowRepositoryImpl) params(v *rentalDomain.VettingWorkflow) rentaldb.CreateVettingWorkflowParams {
	var reviewDecision pgtype.Text
	if v.ReviewDecision != nil {
		reviewDecision = pgText(string(*v.ReviewDecision))
	}
	return rentaldb.CreateVettingWorkflowParams{
		ID:                   idToPgUUID(v.ID),
		TenantID:             idToPgUUID(v.TenantID),
		ProspectID:           idToPgUUID(v.ProspectID),
		WorkflowName:         v.WorkflowName,
		WorkflowType:         string(v.WorkflowType),
		VettingRules:         jm(v.VettingRules),
		AutoApprove:          v.AutoApprove,
		RequiresManualReview: v.RequiresManualReview,
		Status:               leaseOrDefault(string(v.Status), "pending"),
		StartedAt:            pgTimestamptzPtr(v.StartedAt),
		CompletedAt:          pgTimestamptzPtr(v.CompletedAt),
		EstimatedDuration:    durToInt8(v.EstimatedDuration),
		ActualDuration:       durToInt8(v.ActualDuration),
		VerificationSteps:    jm(v.VerificationSteps),
		CompletedSteps:       int32(v.CompletedSteps),
		TotalSteps:           int32(v.TotalSteps),
		OverallScore:         v.OverallScore,
		ScoreBreakdown:       jm(v.ScoreBreakdown),
		PassThreshold:        v.PassThreshold,
		Results:              jm(v.Results),
		FailureReasons:       jm(v.FailureReasons),
		Warnings:             jm(v.Warnings),
		CriticalIssues:       jm(v.CriticalIssues),
		ExternalProviders:    jm(v.ExternalProviders),
		ApiCallsLog:          jm(v.ApiCallsLog),
		ManualReviewRequired: v.ManualReviewRequired,
		ReviewedAt:           pgTimestamptzPtr(v.ReviewedAt),
		ReviewedBy:           idPtrToPgUUID(v.ReviewedBy),
		ReviewNotes:          pgTextPtr(v.ReviewNotes),
		ReviewDecision:       reviewDecision,
		RetryCount:           int32(v.RetryCount),
		MaxRetries:           int32(v.MaxRetries),
		LastError:            pgTextPtr(v.LastError),
		ErrorDetails:         jm(v.ErrorDetails),
		CreatedBy:            idToPgUUID(v.CreatedBy),
		UpdatedBy:            idToPgUUID(orZeroID(v.UpdatedBy, v.CreatedBy)),
		CreatedAt:            pgTimestamptzOrNow(v.CreatedAt),
		UpdatedAt:            pgTimestamptzOrNow(v.UpdatedAt),
	}
}

func vettingToDomain(m rentaldb.RentalVettingWorkflow) (*rentalDomain.VettingWorkflow, error) {
	v := &rentalDomain.VettingWorkflow{
		ProspectID:           pgUUIDToID(m.ProspectID),
		WorkflowName:         m.WorkflowName,
		WorkflowType:         rentalDomain.VettingWorkflowType(m.WorkflowType),
		AutoApprove:          m.AutoApprove,
		RequiresManualReview: m.RequiresManualReview,
		Status:               rentalDomain.VettingStatus(m.Status),
		StartedAt:            timePtrFromTz(m.StartedAt),
		CompletedAt:          timePtrFromTz(m.CompletedAt),
		EstimatedDuration:    int8ToDur(m.EstimatedDuration),
		ActualDuration:       int8ToDur(m.ActualDuration),
		CompletedSteps:       int(m.CompletedSteps),
		TotalSteps:           int(m.TotalSteps),
		OverallScore:         m.OverallScore,
		PassThreshold:        m.PassThreshold,
		ManualReviewRequired: m.ManualReviewRequired,
		ReviewedAt:           timePtrFromTz(m.ReviewedAt),
		ReviewedBy:           pgUUIDToIDPtr(m.ReviewedBy),
		ReviewNotes:          pgTextToPtr(m.ReviewNotes),
		LastError:            pgTextToPtr(m.LastError),
		RetryCount:           int(m.RetryCount),
		MaxRetries:           int(m.MaxRetries),
	}
	v.ID = pgUUIDToID(m.ID)
	v.TenantID = pgUUIDToID(m.TenantID)
	v.CreatedBy = pgUUIDToID(m.CreatedBy)
	v.UpdatedBy = pgUUIDToID(m.UpdatedBy)
	v.CreatedAt = timeFromTz(m.CreatedAt)
	v.UpdatedAt = timeFromTz(m.UpdatedAt)
	if m.ReviewDecision.Valid && m.ReviewDecision.String != "" {
		rd := rentalDomain.ReviewDecision(m.ReviewDecision.String)
		v.ReviewDecision = &rd
	}
	uj := func(b []byte, target interface{}) error {
		if len(b) == 0 {
			return nil
		}
		return json.Unmarshal(b, target)
	}
	if err := uj(m.VettingRules, &v.VettingRules); err != nil {
		return nil, fmt.Errorf("vetting_rules: %w", err)
	}
	if err := uj(m.VerificationSteps, &v.VerificationSteps); err != nil {
		return nil, fmt.Errorf("verification_steps: %w", err)
	}
	if err := uj(m.ScoreBreakdown, &v.ScoreBreakdown); err != nil {
		return nil, fmt.Errorf("score_breakdown: %w", err)
	}
	if err := uj(m.Results, &v.Results); err != nil {
		return nil, fmt.Errorf("results: %w", err)
	}
	if err := uj(m.FailureReasons, &v.FailureReasons); err != nil {
		return nil, fmt.Errorf("failure_reasons: %w", err)
	}
	if err := uj(m.Warnings, &v.Warnings); err != nil {
		return nil, fmt.Errorf("warnings: %w", err)
	}
	if err := uj(m.CriticalIssues, &v.CriticalIssues); err != nil {
		return nil, fmt.Errorf("critical_issues: %w", err)
	}
	if err := uj(m.ExternalProviders, &v.ExternalProviders); err != nil {
		return nil, fmt.Errorf("external_providers: %w", err)
	}
	if err := uj(m.ApiCallsLog, &v.ApiCallsLog); err != nil {
		return nil, fmt.Errorf("api_calls_log: %w", err)
	}
	if err := uj(m.ErrorDetails, &v.ErrorDetails); err != nil {
		return nil, fmt.Errorf("error_details: %w", err)
	}
	return v, nil
}

func (r *VettingWorkflowRepositoryImpl) Create(ctx context.Context, vetting *rentalDomain.VettingWorkflow) error {
	if vetting.TenantID.IsEmpty() {
		return fmt.Errorf("tenant_id is required")
	}
	return runInTenantTx(ctx, r.pool, vetting.TenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		return rentalsqlc.NewQuerier(tx).CreateVettingWorkflow(ctx, r.params(vetting))
	})
}

func (r *VettingWorkflowRepositoryImpl) Update(ctx context.Context, vetting *rentalDomain.VettingWorkflow) error {
	if vetting.TenantID.IsEmpty() {
		return fmt.Errorf("tenant_id is required")
	}
	return runInTenantTx(ctx, r.pool, vetting.TenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		return rentalsqlc.NewQuerier(tx).UpsertVettingWorkflow(ctx, rentaldb.UpsertVettingWorkflowParams(r.params(vetting)))
	})
}

func (r *VettingWorkflowRepositoryImpl) Save(ctx context.Context, vetting *rentalDomain.VettingWorkflow) error {
	if vetting.TenantID.IsEmpty() {
		return fmt.Errorf("tenant_id is required")
	}
	return runInTenantTx(ctx, r.pool, vetting.TenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		if err := rentalsqlc.NewQuerier(tx).UpsertVettingWorkflow(ctx, rentaldb.UpsertVettingWorkflowParams(r.params(vetting))); err != nil {
			return fmt.Errorf("failed to save vetting workflow: %w", err)
		}
		for _, event := range vetting.GetEvents() {
			if err := r.outboxStore.SaveEventCtx(ctx, event); err != nil {
				return fmt.Errorf("failed to save event to outbox: %w", err)
			}
		}
		vetting.ClearEvents()
		return nil
	})
}

func (r *VettingWorkflowRepositoryImpl) UpdateStepStatus(ctx context.Context, id domain.ID, stepName, status string, data map[string]interface{}) error {
	return runInTenantTx(ctx, r.pool, database.TenantFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		q := rentalsqlc.NewQuerier(tx)
		rows, err := q.GetVettingWorkflowByID(ctx, idToPgUUID(id))
		if err != nil {
			return err
		}
		if len(rows) == 0 {
			return fmt.Errorf("failed to retrieve vetting workflow: not found")
		}
		vetting, err := vettingToDomain(rows[0])
		if err != nil {
			return err
		}
		stepUpdated := false
		for i := range vetting.VerificationSteps {
			if vetting.VerificationSteps[i].StepName == stepName {
				vetting.VerificationSteps[i].Status = rentalDomain.VerificationStepStatus(status)
				if data != nil {
					if vetting.VerificationSteps[i].Result == nil {
						vetting.VerificationSteps[i].Result = make(map[string]interface{})
					}
					for k, val := range data {
						vetting.VerificationSteps[i].Result[k] = val
					}
				}
				if status == string(rentalDomain.StepStatusCompleted) || status == string(rentalDomain.StepStatusFailed) {
					now := time.Now()
					vetting.VerificationSteps[i].CompletedAt = &now
					if vetting.VerificationSteps[i].StartedAt != nil {
						dur := now.Sub(*vetting.VerificationSteps[i].StartedAt)
						vetting.VerificationSteps[i].Duration = &dur
					}
				}
				if status == string(rentalDomain.StepStatusInProgress) && vetting.VerificationSteps[i].StartedAt == nil {
					now := time.Now()
					vetting.VerificationSteps[i].StartedAt = &now
				}
				stepUpdated = true
				break
			}
		}
		if !stepUpdated {
			return fmt.Errorf("step '%s' not found in vetting workflow", stepName)
		}
		completedCount := 0
		for _, step := range vetting.VerificationSteps {
			if step.Status == rentalDomain.StepStatusCompleted {
				completedCount++
			}
		}
		vetting.CompletedSteps = completedCount
		return q.UpdateVettingSteps(ctx, rentaldb.UpdateVettingStepsParams{
			ID:                idToPgUUID(id),
			VerificationSteps: jm(vetting.VerificationSteps),
			CompletedSteps:    int32(completedCount),
			UpdatedAt:         pgTimestamptz(time.Now()),
		})
	})
}

func (r *VettingWorkflowRepositoryImpl) one(ctx context.Context, tenant string, fn func(*rentaldb.Queries) ([]rentaldb.RentalVettingWorkflow, error)) (*rentalDomain.VettingWorkflow, error) {
	var out *rentalDomain.VettingWorkflow
	err := runInTenantTx(ctx, r.pool, tenant, func(ctx context.Context, tx pgx.Tx) error {
		rows, e := fn(rentalsqlc.NewQuerier(tx))
		if e != nil {
			return e
		}
		if len(rows) == 0 {
			return nil
		}
		v, e := vettingToDomain(rows[0])
		if e != nil {
			return e
		}
		out = v
		return nil
	})
	if err != nil {
		return nil, err
	}
	if out == nil {
		return nil, domain.NewNotFoundError("VettingWorkflow", "")
	}
	return out, nil
}

func (r *VettingWorkflowRepositoryImpl) many(ctx context.Context, tenant string, fn func(*rentaldb.Queries) ([]rentaldb.RentalVettingWorkflow, error)) ([]*rentalDomain.VettingWorkflow, error) {
	var out []*rentalDomain.VettingWorkflow
	err := runInTenantTx(ctx, r.pool, tenant, func(ctx context.Context, tx pgx.Tx) error {
		rows, e := fn(rentalsqlc.NewQuerier(tx))
		if e != nil {
			return e
		}
		for i := range rows {
			v, e := vettingToDomain(rows[i])
			if e != nil {
				return e
			}
			out = append(out, v)
		}
		return nil
	})
	return out, err
}

func (r *VettingWorkflowRepositoryImpl) GetByID(ctx context.Context, id domain.ID) (*rentalDomain.VettingWorkflow, error) {
	return r.one(ctx, database.TenantFromContext(ctx), func(q *rentaldb.Queries) ([]rentaldb.RentalVettingWorkflow, error) {
		return q.GetVettingWorkflowByID(ctx, idToPgUUID(id))
	})
}

func (r *VettingWorkflowRepositoryImpl) GetByIDWithTenant(ctx context.Context, id, tenantID domain.ID) (*rentalDomain.VettingWorkflow, error) {
	return r.one(ctx, tenantID.String(), func(q *rentaldb.Queries) ([]rentaldb.RentalVettingWorkflow, error) {
		return q.GetVettingWorkflowByIDTenant(ctx, rentaldb.GetVettingWorkflowByIDTenantParams{ID: idToPgUUID(id), TenantID: idToPgUUID(tenantID)})
	})
}

func (r *VettingWorkflowRepositoryImpl) GetByProspectID(ctx context.Context, prospectID, tenantID domain.ID) (*rentalDomain.VettingWorkflow, error) {
	return r.one(ctx, tenantID.String(), func(q *rentaldb.Queries) ([]rentaldb.RentalVettingWorkflow, error) {
		return q.GetVettingWorkflowByProspect(ctx, rentaldb.GetVettingWorkflowByProspectParams{ProspectID: idToPgUUID(prospectID), TenantID: idToPgUUID(tenantID)})
	})
}

func (r *VettingWorkflowRepositoryImpl) FindByProspectID(ctx context.Context, prospectID, tenantID domain.ID) ([]*rentalDomain.VettingWorkflow, error) {
	return r.many(ctx, tenantID.String(), func(q *rentaldb.Queries) ([]rentaldb.RentalVettingWorkflow, error) {
		return q.FindVettingWorkflowsByProspect(ctx, rentaldb.FindVettingWorkflowsByProspectParams{ProspectID: idToPgUUID(prospectID), TenantID: idToPgUUID(tenantID)})
	})
}

func (r *VettingWorkflowRepositoryImpl) FindByStatus(ctx context.Context, status string, tenantID domain.ID) ([]*rentalDomain.VettingWorkflow, error) {
	return r.many(ctx, tenantID.String(), func(q *rentaldb.Queries) ([]rentaldb.RentalVettingWorkflow, error) {
		return q.FindVettingWorkflowsByStatus(ctx, rentaldb.FindVettingWorkflowsByStatusParams{Status: status, TenantID: idToPgUUID(tenantID)})
	})
}

func (r *VettingWorkflowRepositoryImpl) FindPendingVetting(ctx context.Context, tenantID domain.ID) ([]*rentalDomain.VettingWorkflow, error) {
	statuses := []string{string(rentalDomain.VettingStatusPending), string(rentalDomain.VettingStatusInProgress)}
	return r.many(ctx, tenantID.String(), func(q *rentaldb.Queries) ([]rentaldb.RentalVettingWorkflow, error) {
		return q.FindVettingWorkflowsByStatusIn(ctx, rentaldb.FindVettingWorkflowsByStatusInParams{Column1: statuses, TenantID: idToPgUUID(tenantID)})
	})
}

func (r *VettingWorkflowRepositoryImpl) FindCompletedVetting(ctx context.Context, tenantID domain.ID) ([]*rentalDomain.VettingWorkflow, error) {
	statuses := []string{string(rentalDomain.VettingStatusCompleted), string(rentalDomain.VettingStatusFailed)}
	return r.many(ctx, tenantID.String(), func(q *rentaldb.Queries) ([]rentaldb.RentalVettingWorkflow, error) {
		return q.FindCompletedVettingWorkflows(ctx, rentaldb.FindCompletedVettingWorkflowsParams{Column1: statuses, TenantID: idToPgUUID(tenantID)})
	})
}

func (r *VettingWorkflowRepositoryImpl) List(ctx context.Context, tenantID domain.ID, offset, limit int) ([]*rentalDomain.VettingWorkflow, error) {
	lim := int32(limit)
	if limit <= 0 {
		lim = 2147483647
	}
	return r.many(ctx, tenantID.String(), func(q *rentaldb.Queries) ([]rentaldb.RentalVettingWorkflow, error) {
		return q.ListVettingWorkflows(ctx, rentaldb.ListVettingWorkflowsParams{TenantID: idToPgUUID(tenantID), Limit: lim, Offset: int32(offset)})
	})
}

func (r *VettingWorkflowRepositoryImpl) Count(ctx context.Context, tenantID domain.ID) (int64, error) {
	var n int64
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		v, e := rentalsqlc.NewQuerier(tx).CountVettingWorkflows(ctx, idToPgUUID(tenantID))
		n = v
		return e
	})
	return n, err
}
