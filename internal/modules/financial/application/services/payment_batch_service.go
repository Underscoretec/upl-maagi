package services

// PaymentBatchService manages the lifecycle of owner-payout batches for the P6/P7
// batch-payout UX: status polling, partial retry, and auto-statement generation.
//
// Endpoints served:
//   GET  /api/v1/payment-batches/{id}            — GetBatchDetail
//   POST /api/v1/payment-batches/{id}/retry-failed — RetryFailedRows
//   POST /api/v1/payment-batches/{id}/complete     — MarkBatchCompleted (P7)
//
// Table layout (created by migration 20260522000001 + 20260522200000):
//   financial.payment_batches      — one record per batch run
//   financial.payment_batch_rows   — one record per owner per batch
//
// All queries use database.GetDB(ctx, s.db) so they run inside the request's
// RLS-bearing transaction (app_user role, tenant_id set via SET LOCAL).
//
// P7 — Auto-statement on batch completion:
//   When MarkBatchCompleted is called, the service fans out to OwnerStatementService
//   for each succeeded owner row. The auto-statement hook runs synchronously in the
//   completion path; latency is acceptable since batches are operator-triggered
//   workflows (not latency-sensitive APIs). Per-owner failures are logged but do
//   not abort the loop — succeeded counts are tracked in the batch header.

import (
	"context"
	"errors"
	"fmt"
	"time"

	ownerStatementServices "maagi/internal/modules/owner/application/services"
	ownerDomain "maagi/internal/modules/owner/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// ─── Domain types ────────────────────────────────────────────────────────────

// BatchStatus mirrors the CHECK constraint on financial.payment_batches.status.
type BatchStatus string

const (
	BatchStatusPending   BatchStatus = "pending"
	BatchStatusRunning   BatchStatus = "running"
	BatchStatusCompleted BatchStatus = "completed"
	BatchStatusFailed    BatchStatus = "failed"
)

// BatchRowState mirrors the CHECK constraint on financial.payment_batch_rows.state.
type BatchRowState string

const (
	BatchRowStateQueued    BatchRowState = "queued"
	BatchRowStateRunning   BatchRowState = "running"
	BatchRowStateSucceeded BatchRowState = "succeeded"
	BatchRowStateFailed    BatchRowState = "failed"
)

// ─── Repository records + port ───────────────────────────────────────────────

// PaymentBatchRecord is the driver-free representation of a financial.payment_batches
// row returned by the repository port. (Plain data — no ORM tags; the pgx repo in
// infrastructure maps columns to these fields.)
type PaymentBatchRecord struct {
	ID                    string
	TenantID              string
	Status                BatchStatus
	TotalRows             int
	SucceededRows         int
	FailedRows            int
	CreatedBy             *string
	CreatedAt             time.Time
	UpdatedAt             time.Time
	AutoDeliverStatements bool
	CompletedAt           *time.Time
	PaymentMethod         *string
	ExternalReference     *string
	StatementsGenerated   int
	StatementsDelivered   int
}

// PaymentBatchRowRecord is the driver-free representation of a
// financial.payment_batch_rows row.
type PaymentBatchRowRecord struct {
	ID             string
	BatchID        string
	TenantID       string
	OwnerID        string
	OwnerName      string
	OwnerSalutation string
	State          BatchRowState
	AmountAmount   *int64
	AmountCurrency *string
	ErrorCode      *string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// paymentBatchRepository is the driver-free persistence port PaymentBatchService
// depends on. Implemented by *repositories.PaymentBatchRepository (pgx). All
// methods are tenant-scoped.
type paymentBatchRepository interface {
	GetBatch(ctx context.Context, tenantID sharedDomain.ID, batchID string) (*PaymentBatchRecord, error)
	GetRows(ctx context.Context, tenantID sharedDomain.ID, batchID string) ([]PaymentBatchRowRecord, error)
	GetRowsByState(ctx context.Context, tenantID sharedDomain.ID, batchID string, state BatchRowState) ([]PaymentBatchRowRecord, error)
	CountRowsByState(ctx context.Context, tenantID sharedDomain.ID, batchID string, state BatchRowState) (int64, error)
	// RequeueFailedRows resets failed rows → queued (clearing error_code) and
	// returns the number of rows affected.
	RequeueFailedRows(ctx context.Context, tenantID sharedDomain.ID, batchID string) (int64, error)
	UpdateBatchStatusAndFailedRows(ctx context.Context, tenantID sharedDomain.ID, batchID string, status BatchStatus, failedRows int) error
	MarkBatchCompleted(ctx context.Context, tenantID sharedDomain.ID, batchID string, completedAt time.Time, paymentMethod, externalReference *string) error
	UpdateStatementCounts(ctx context.Context, tenantID sharedDomain.ID, batchID string, generated, delivered int) error
}

// ErrPaymentBatchNotFound is returned by the repository when a batch does not
// exist for the tenant. The service maps it to the batch_not_found domain error.
var ErrPaymentBatchNotFound = sharedDomain.NewDomainError("batch_not_found", "Payment batch not found")

// ─── Response DTOs ────────────────────────────────────────────────────────────

// BatchRowMoney is the money shape returned in batch responses.
type BatchRowMoney struct {
	Amount   int64  `json:"amount"`
	Currency string `json:"currency"`
}

// BatchRowDetail is one row in the GetBatchDetail response.
type BatchRowDetail struct {
	OwnerID   string        `json:"owner_id"`
	OwnerName string        `json:"owner_name"`
	OwnerSalutation string  `json:"owner_salutation,omitempty"`
	State     BatchRowState `json:"state"`
	Amount    *BatchRowMoney `json:"amount,omitempty"`
	ErrorCode *string       `json:"error_code,omitempty"`
}

// PaymentBatchDetailResponse is returned by GET /api/v1/payment-batches/{id}.
type PaymentBatchDetailResponse struct {
	ID                    string           `json:"id"`
	Status                BatchStatus      `json:"status"`
	CreatedAt             string           `json:"created_at"`
	TotalRows             int              `json:"total_rows"`
	SucceededRows         int              `json:"succeeded_rows"`
	FailedRows            int              `json:"failed_rows"`
	Rows                  []BatchRowDetail `json:"rows"`
	// P7 fields
	AutoDeliverStatements bool             `json:"auto_deliver_statements"`
	CompletedAt           *string          `json:"completed_at,omitempty"`
	PaymentMethod         *string          `json:"payment_method,omitempty"`
	ExternalReference     *string          `json:"external_reference,omitempty"`
	StatementsGenerated   int              `json:"statements_generated"`
	StatementsDelivered   int              `json:"statements_delivered"`
}

// RetryFailedRowsResponse is returned by POST /api/v1/payment-batches/{id}/retry-failed.
type RetryFailedRowsResponse struct {
	RetriedCount int    `json:"retried_count"`
	BatchID      string `json:"batch_id"`
}

// ─── Service ─────────────────────────────────────────────────────────────────

// PaymentBatchService provides read + partial-retry operations for payment batches.
// P7: also drives the auto-statement hook on batch completion.
type PaymentBatchService struct {
	repo   paymentBatchRepository
	logger sharedDomain.Logger
	// statementService is injected by the bootstrap layer after both services are
	// initialised. Nil-safe: if not set, auto-statement generation is skipped.
	statementService *ownerStatementServices.OwnerStatementService
}

// NewPaymentBatchService creates a new PaymentBatchService.
func NewPaymentBatchService(repo paymentBatchRepository, logger sharedDomain.Logger) *PaymentBatchService {
	return &PaymentBatchService{repo: repo, logger: logger}
}

// SetOwnerStatementService wires the OwnerStatementService for the P7
// auto-statement hook. Call from the bootstrap layer after both services are
// initialised (Owner module starts after Financial, so the cross-module init
// function is the natural injection point).
func (s *PaymentBatchService) SetOwnerStatementService(svc *ownerStatementServices.OwnerStatementService) {
	s.statementService = svc
}

// GetBatchDetail returns the header + per-row detail for a single batch.
// Returns error code "batch_not_found" when the batch does not belong to the tenant.
func (s *PaymentBatchService) GetBatchDetail(
	ctx context.Context,
	tenantID sharedDomain.ID,
	batchID string,
) (*PaymentBatchDetailResponse, error) {
	batch, err := s.repo.GetBatch(ctx, tenantID, batchID)
	if err != nil {
		if errors.Is(err, ErrPaymentBatchNotFound) {
			return nil, ErrPaymentBatchNotFound
		}
		return nil, fmt.Errorf("GetBatchDetail: query failed: %w", err)
	}

	rows, err := s.repo.GetRows(ctx, tenantID, batchID)
	if err != nil {
		return nil, fmt.Errorf("GetBatchDetail: rows query failed: %w", err)
	}

	rowDetails := make([]BatchRowDetail, 0, len(rows))
	for _, r := range rows {
		detail := BatchRowDetail{
			OwnerID:   r.OwnerID,
			OwnerName: r.OwnerName,
			OwnerSalutation: r.OwnerSalutation,
			State:     r.State,
			ErrorCode: r.ErrorCode,
		}
		if r.AmountAmount != nil && r.AmountCurrency != nil {
			detail.Amount = &BatchRowMoney{
				Amount:   *r.AmountAmount,
				Currency: *r.AmountCurrency,
			}
		}
		rowDetails = append(rowDetails, detail)
	}

	resp := &PaymentBatchDetailResponse{
		ID:                    batch.ID,
		Status:                batch.Status,
		CreatedAt:             batch.CreatedAt.Format(time.RFC3339),
		TotalRows:             batch.TotalRows,
		SucceededRows:         batch.SucceededRows,
		FailedRows:            batch.FailedRows,
		Rows:                  rowDetails,
		AutoDeliverStatements: batch.AutoDeliverStatements,
		PaymentMethod:         batch.PaymentMethod,
		ExternalReference:     batch.ExternalReference,
		StatementsGenerated:   batch.StatementsGenerated,
		StatementsDelivered:   batch.StatementsDelivered,
	}
	if batch.CompletedAt != nil {
		s := batch.CompletedAt.Format(time.RFC3339)
		resp.CompletedAt = &s
	}
	return resp, nil
}

// RetryFailedRows re-queues only the rows in 'failed' state for the given batch.
//
// Idempotency: rows already in 'queued', 'running', or 'succeeded' states are
// untouched. Calling the method twice on the same batch is safe.
//
// Error codes:
//   - batch_not_found           — batch does not exist for this tenant
//   - no_failed_rows_to_retry   — all rows are in a terminal success state (or none failed)
func (s *PaymentBatchService) RetryFailedRows(
	ctx context.Context,
	tenantID sharedDomain.ID,
	batchID string,
) (*RetryFailedRowsResponse, error) {
	// 1. Verify the batch exists and belongs to the tenant.
	batch, err := s.repo.GetBatch(ctx, tenantID, batchID)
	if err != nil {
		if errors.Is(err, ErrPaymentBatchNotFound) {
			return nil, ErrPaymentBatchNotFound
		}
		return nil, fmt.Errorf("RetryFailedRows: batch lookup failed: %w", err)
	}

	// 2. Count failed rows.
	failedCount, err := s.repo.CountRowsByState(ctx, tenantID, batchID, BatchRowStateFailed)
	if err != nil {
		return nil, fmt.Errorf("RetryFailedRows: count failed: %w", err)
	}
	if failedCount == 0 {
		return nil, sharedDomain.NewDomainError("no_failed_rows_to_retry", "No failed rows to retry in this batch")
	}

	// 3. Reset failed rows → queued (succeeded rows untouched).
	if _, err := s.repo.RequeueFailedRows(ctx, tenantID, batchID); err != nil {
		return nil, fmt.Errorf("RetryFailedRows: update rows failed: %w", err)
	}

	// 4. Reset batch counters and set status → running.
	newFailedRows := batch.FailedRows - int(failedCount)
	if newFailedRows < 0 {
		newFailedRows = 0
	}
	if err := s.repo.UpdateBatchStatusAndFailedRows(ctx, tenantID, batchID, BatchStatusRunning, newFailedRows); err != nil {
		return nil, fmt.Errorf("RetryFailedRows: batch update failed: %w", err)
	}

	s.logger.Info("RetryFailedRows: queued failed rows for retry",
		sharedDomain.Field{Key: "batch_id", Value: batchID},
		sharedDomain.Field{Key: "retried_count", Value: failedCount},
		sharedDomain.Field{Key: "tenant_id", Value: tenantID},
	)

	return &RetryFailedRowsResponse{
		RetriedCount: int(failedCount),
		BatchID:      batchID,
	}, nil
}

// ─── P7 — MarkBatchCompleted: post-completion hook ───────────────────────────

// MarkBatchCompletedRequest carries the fields needed to complete a batch and
// trigger auto-statement generation.
type MarkBatchCompletedRequest struct {
	// PaymentMethod is the method used for this batch (e.g. "bank_transfer").
	// Threaded into statement remittance blocks.
	PaymentMethod *string `json:"payment_method,omitempty"`
	// ExternalReference is the bank/transfer reference for the whole batch.
	// Threaded into statement remittance blocks.
	ExternalReference *string `json:"external_reference,omitempty"`
}

// MarkBatchCompletedResponse summarises the statement generation outcome.
type MarkBatchCompletedResponse struct {
	BatchID             string `json:"batch_id"`
	StatementsGenerated int    `json:"statements_generated"`
	StatementsDelivered int    `json:"statements_delivered"`
	StatementsFailed    int    `json:"statements_failed"`
}

// MarkBatchCompleted transitions a batch to completed status and fans out to
// OwnerStatementService to auto-generate one statement per succeeded owner row.
//
// Design notes:
//   - Runs synchronously: batches are operator-triggered, so latency is acceptable.
//   - Per-owner failures are logged but do not abort the loop; counts are tracked.
//   - Idempotent: statement generation is skipped when (batch_id, owner_id, period)
//     already has a statement in owner.owner_statements.
//   - Auto-deliver: when batch.AutoDeliverStatements is true and a statement was
//     generated, the statement is marked sent via DeliverStatement.
//
// Error codes:
//   - batch_not_found  — batch does not exist for this tenant
//   - batch_not_completable — batch is already completed or in a non-completable state
func (s *PaymentBatchService) MarkBatchCompleted(
	ctx context.Context,
	tenantID sharedDomain.ID,
	batchID string,
	req MarkBatchCompletedRequest,
) (*MarkBatchCompletedResponse, error) {
	now := time.Now().UTC()

	// 1. Load the batch (tenant-scoped).
	batch, err := s.repo.GetBatch(ctx, tenantID, batchID)
	if err != nil {
		if errors.Is(err, ErrPaymentBatchNotFound) {
			return nil, ErrPaymentBatchNotFound
		}
		return nil, fmt.Errorf("MarkBatchCompleted: batch lookup failed: %w", err)
	}

	// Guard: only pending/running batches can be completed.
	if batch.Status == BatchStatusCompleted {
		// Already completed — return the stored counts (idempotent call).
		return &MarkBatchCompletedResponse{
			BatchID:             batchID,
			StatementsGenerated: batch.StatementsGenerated,
			StatementsDelivered: batch.StatementsDelivered,
		}, nil
	}
	if batch.Status == BatchStatusFailed {
		return nil, sharedDomain.NewDomainError("batch_not_completable", "Cannot complete a failed batch")
	}

	// 2. Transition the batch to completed. Mirror the in-memory batch so the
	//    statement-generation step below sees the just-set method/reference.
	if req.PaymentMethod != nil {
		batch.PaymentMethod = req.PaymentMethod
	}
	if req.ExternalReference != nil {
		batch.ExternalReference = req.ExternalReference
	}
	if err := s.repo.MarkBatchCompleted(ctx, tenantID, batchID, now, req.PaymentMethod, req.ExternalReference); err != nil {
		return nil, fmt.Errorf("MarkBatchCompleted: status update failed: %w", err)
	}

	s.logger.Info("MarkBatchCompleted: batch transitioned to completed",
		sharedDomain.Field{Key: "batch_id", Value: batchID},
		sharedDomain.Field{Key: "tenant_id", Value: tenantID},
	)

	// 3. Auto-statement generation (P7 hook).
	//    Skip if OwnerStatementService has not been wired (e.g., in unit tests that
	//    only test the status transition).
	if s.statementService == nil {
		s.logger.Info("MarkBatchCompleted: OwnerStatementService not wired — skipping auto-statement",
			sharedDomain.Field{Key: "batch_id", Value: batchID},
		)
		return &MarkBatchCompletedResponse{BatchID: batchID}, nil
	}

	// Fetch all succeeded rows for this batch.
	rows, err := s.repo.GetRowsByState(ctx, tenantID, batchID, BatchRowStateSucceeded)
	if err != nil {
		s.logger.Error("MarkBatchCompleted: failed to load succeeded rows — auto-statement skipped",
			sharedDomain.Field{Key: "batch_id", Value: batchID},
			sharedDomain.Field{Key: "error", Value: err.Error()},
		)
		return &MarkBatchCompletedResponse{BatchID: batchID}, nil
	}

	// Period = month containing completed_at (UTC).
	periodStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	periodEnd := periodStart.AddDate(0, 1, 0).Add(-time.Nanosecond)

	var statementsGenerated, statementsDelivered, statementsFailed int

	batchIDDomain, parseErr := sharedDomain.ParseID(batchID)
	if parseErr != nil {
		s.logger.Error("MarkBatchCompleted: cannot parse batch ID for statement generation",
			sharedDomain.Field{Key: "batch_id", Value: batchID},
			sharedDomain.Field{Key: "error", Value: parseErr.Error()},
		)
		return &MarkBatchCompletedResponse{BatchID: batchID}, nil
	}

	for _, row := range rows {
		ownerIDDomain, err := sharedDomain.ParseID(row.OwnerID)
		if err != nil {
			s.logger.Warn("MarkBatchCompleted: invalid owner_id — skipping",
				sharedDomain.Field{Key: "owner_id", Value: row.OwnerID},
				sharedDomain.Field{Key: "error", Value: err.Error()},
			)
			statementsFailed++
			continue
		}

		// Idempotency: check whether a statement for (batch_id, owner_id, period) exists.
		alreadyExists, err := s.statementService.StatementExistsForBatchAndOwner(
			ctx, tenantID, batchIDDomain, ownerIDDomain, periodStart,
		)
		if err != nil {
			s.logger.Warn("MarkBatchCompleted: idempotency check failed — attempting generation anyway",
				sharedDomain.Field{Key: "owner_id", Value: row.OwnerID},
				sharedDomain.Field{Key: "error", Value: err.Error()},
			)
		} else if alreadyExists {
			s.logger.Info("MarkBatchCompleted: statement already exists for (batch, owner, period) — skipping",
				sharedDomain.Field{Key: "batch_id", Value: batchID},
				sharedDomain.Field{Key: "owner_id", Value: row.OwnerID},
			)
			statementsGenerated++ // count it as generated (idempotent)
			continue
		}

		// Build generation request.  P9's IncludeEmpty=true is the default (full audit).
		paymentMethod := ""
		if batch.PaymentMethod != nil {
			paymentMethod = *batch.PaymentMethod
		}
		externalRef := ""
		if batch.ExternalReference != nil {
			externalRef = *batch.ExternalReference
		}
		_ = paymentMethod // threaded into statement via PaymentBatchID join (P7 remittance block note)
		_ = externalRef

		// System user ID for GeneratedBy (the batch operator created the batch —
		// we use the batch's CreatedBy field as the actor; fall back to a system
		// sentinel if CreatedBy is nil).
		var generatedBy sharedDomain.ID
		if batch.CreatedBy != nil {
			if id, idErr := sharedDomain.ParseID(*batch.CreatedBy); idErr == nil {
				generatedBy = id
			}
		}
		if generatedBy.IsEmpty() {
			generatedBy = sharedDomain.NewID() // sentinel — acceptable for system actions
		}

		genReq := ownerStatementServices.GenerateStatementRequest{
			OwnerID:       ownerIDDomain,
			StatementType: ownerDomain.OwnerStatementType("monthly"),
			Period: ownerDomain.StatementPeriod{
				StartDate: periodStart,
				EndDate:   periodEnd,
			},
			TenantID:       tenantID,
			GeneratedBy:    generatedBy,
			IncludeEmpty:   true, // full audit — include active-lease properties even if no rent
			PaymentBatchID: &batchIDDomain,
		}

		result, genErr := s.statementService.GenerateStatement(ctx, genReq)
		if genErr != nil {
			s.logger.Warn("MarkBatchCompleted: statement generation failed for owner",
				sharedDomain.Field{Key: "owner_id", Value: row.OwnerID},
				sharedDomain.Field{Key: "batch_id", Value: batchID},
				sharedDomain.Field{Key: "error", Value: genErr.Error()},
			)
			statementsFailed++
			continue
		}

		statementsGenerated++

		// Auto-deliver: when toggle is on, mark statement sent immediately.
		if batch.AutoDeliverStatements && result != nil && result.Statement != nil {
			deliverReq := ownerStatementServices.StatementDeliveryRequest{
				StatementID:    result.Statement.ID,
				DeliveryMethod: "email",
				TenantID:       tenantID,
				DeliveredBy:    generatedBy,
			}
			if _, deliverErr := s.statementService.DeliverStatement(ctx, deliverReq); deliverErr != nil {
				s.logger.Warn("MarkBatchCompleted: auto-deliver failed — statement remains draft",
					sharedDomain.Field{Key: "statement_id", Value: result.Statement.ID},
					sharedDomain.Field{Key: "error", Value: deliverErr.Error()},
				)
			} else {
				statementsDelivered++
			}
		}
	}

	// 4. Update batch header with statement counts.
	if err := s.repo.UpdateStatementCounts(ctx, tenantID, batchID, statementsGenerated, statementsDelivered); err != nil {
		// Non-fatal: counts are best-effort; the statements themselves are already created.
		s.logger.Warn("MarkBatchCompleted: failed to persist statement counts on batch",
			sharedDomain.Field{Key: "batch_id", Value: batchID},
			sharedDomain.Field{Key: "error", Value: err.Error()},
		)
	}

	s.logger.Info("MarkBatchCompleted: auto-statement hook complete",
		sharedDomain.Field{Key: "batch_id", Value: batchID},
		sharedDomain.Field{Key: "statements_generated", Value: statementsGenerated},
		sharedDomain.Field{Key: "statements_delivered", Value: statementsDelivered},
		sharedDomain.Field{Key: "statements_failed", Value: statementsFailed},
	)

	return &MarkBatchCompletedResponse{
		BatchID:             batchID,
		StatementsGenerated: statementsGenerated,
		StatementsDelivered: statementsDelivered,
		StatementsFailed:    statementsFailed,
	}, nil
}
