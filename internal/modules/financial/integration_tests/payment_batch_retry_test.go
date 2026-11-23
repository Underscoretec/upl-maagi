package integration_tests

// P6/P7 — PaymentBatchService logic tests.
//
// The SQL moved to *repositories.PaymentBatchRepository (pgx); the service is now
// driver-free and depends on a repository port. These tests script a fake repo
// and assert the SERVICE logic that used to be verified via sqlmock: retry
// counting + status transition, batch_not_found / no_failed_rows_to_retry /
// batch_not_completable error codes, GetBatchDetail row mapping, and the
// MarkBatchCompleted state guards + remittance-metadata forwarding. The repo's
// SQL is covered by its own integration test (payment_batch_repository ... _test).

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/financial/application/services"
	sharedDomain "maagi/internal/shared/domain"
)

// mockBatchLogger is a no-op logger for tests.
type mockBatchLogger struct{}

func (m *mockBatchLogger) Info(msg string, fields ...sharedDomain.Field)  {}
func (m *mockBatchLogger) Error(msg string, fields ...sharedDomain.Field) {}
func (m *mockBatchLogger) Warn(msg string, fields ...sharedDomain.Field)  {}
func (m *mockBatchLogger) Debug(msg string, fields ...sharedDomain.Field) {}
func (m *mockBatchLogger) Fatal(msg string, fields ...sharedDomain.Field) {}
func (m *mockBatchLogger) With(fields ...sharedDomain.Field) sharedDomain.Logger {
	return m
}

const (
	testBatchID  = "bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb"
	testTenantID = "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa"
	otherTenant  = "cccccccc-cccc-cccc-cccc-cccccccccccc"
)

var testTenantUID = sharedDomain.MustParseID(testTenantID)

var testNow = time.Date(2026, 5, 22, 0, 0, 0, 0, time.UTC)

// fakeBatchRepo is a scripted services.paymentBatchRepository (passed positionally
// to NewPaymentBatchService — the port is unexported but structurally satisfied).
type fakeBatchRepo struct {
	batch    *services.PaymentBatchRecord
	batchErr error

	rows         []services.PaymentBatchRowRecord
	rowsByState  []services.PaymentBatchRowRecord
	countByState int64

	// recorders
	requeueCalls       int
	lastStatus         *services.BatchStatus
	lastFailedRows     *int
	markCompletedCalls int
	lastPaymentMethod  *string
	lastExternalRef    *string
	lastStmtGenerated  int
	lastStmtDelivered  int
}

func (f *fakeBatchRepo) GetBatch(_ context.Context, _ sharedDomain.ID, _ string) (*services.PaymentBatchRecord, error) {
	if f.batchErr != nil {
		return nil, f.batchErr
	}
	return f.batch, nil
}
func (f *fakeBatchRepo) GetRows(_ context.Context, _ sharedDomain.ID, _ string) ([]services.PaymentBatchRowRecord, error) {
	return f.rows, nil
}
func (f *fakeBatchRepo) GetRowsByState(_ context.Context, _ sharedDomain.ID, _ string, _ services.BatchRowState) ([]services.PaymentBatchRowRecord, error) {
	return f.rowsByState, nil
}
func (f *fakeBatchRepo) CountRowsByState(_ context.Context, _ sharedDomain.ID, _ string, _ services.BatchRowState) (int64, error) {
	return f.countByState, nil
}
func (f *fakeBatchRepo) RequeueFailedRows(_ context.Context, _ sharedDomain.ID, _ string) (int64, error) {
	f.requeueCalls++
	return f.countByState, nil
}
func (f *fakeBatchRepo) UpdateBatchStatusAndFailedRows(_ context.Context, _ sharedDomain.ID, _ string, status services.BatchStatus, failedRows int) error {
	f.lastStatus, f.lastFailedRows = &status, &failedRows
	return nil
}
func (f *fakeBatchRepo) MarkBatchCompleted(_ context.Context, _ sharedDomain.ID, _ string, _ time.Time, paymentMethod, externalReference *string) error {
	f.markCompletedCalls++
	f.lastPaymentMethod, f.lastExternalRef = paymentMethod, externalReference
	return nil
}
func (f *fakeBatchRepo) UpdateStatementCounts(_ context.Context, _ sharedDomain.ID, _ string, generated, delivered int) error {
	f.lastStmtGenerated, f.lastStmtDelivered = generated, delivered
	return nil
}

func newBatch(status services.BatchStatus, total, succeeded, failed int) *services.PaymentBatchRecord {
	return &services.PaymentBatchRecord{
		ID: testBatchID, TenantID: testTenantID, Status: status,
		TotalRows: total, SucceededRows: succeeded, FailedRows: failed,
		CreatedAt: testNow, UpdatedAt: testNow,
	}
}

// ─── RetryFailedRows ──────────────────────────────────────────────────────────

func TestRetryFailedRows_HappyPath(t *testing.T) {
	repo := &fakeBatchRepo{batch: newBatch(services.BatchStatusRunning, 5, 3, 2), countByState: 2}
	svc := services.NewPaymentBatchService(repo, &mockBatchLogger{})

	resp, err := svc.RetryFailedRows(context.Background(), testTenantUID, testBatchID)
	require.NoError(t, err)
	assert.Equal(t, 2, resp.RetriedCount)
	assert.Equal(t, testBatchID, resp.BatchID)
	assert.Equal(t, 1, repo.requeueCalls, "failed rows must be re-queued")
	require.NotNil(t, repo.lastStatus)
	assert.Equal(t, services.BatchStatusRunning, *repo.lastStatus)
	require.NotNil(t, repo.lastFailedRows)
	assert.Equal(t, 0, *repo.lastFailedRows, "failed_rows = 2 - 2 = 0")
}

func TestRetryFailedRows_Idempotent_NoFailedRowsOnSecondCall(t *testing.T) {
	repo := &fakeBatchRepo{batch: newBatch(services.BatchStatusRunning, 5, 5, 0), countByState: 0}
	svc := services.NewPaymentBatchService(repo, &mockBatchLogger{})

	resp, err := svc.RetryFailedRows(context.Background(), testTenantUID, testBatchID)
	require.Error(t, err)
	require.Nil(t, resp)
	assertDomainError(t, err, "no_failed_rows_to_retry")
	assert.Equal(t, 0, repo.requeueCalls, "nothing to requeue")
}

func TestRetryFailedRows_TenantIsolation(t *testing.T) {
	repo := &fakeBatchRepo{batchErr: services.ErrPaymentBatchNotFound}
	svc := services.NewPaymentBatchService(repo, &mockBatchLogger{})

	resp, err := svc.RetryFailedRows(context.Background(), sharedDomain.MustParseID(otherTenant), testBatchID)
	require.Error(t, err)
	require.Nil(t, resp)
	assertDomainError(t, err, "batch_not_found")
}

func TestRetryFailedRows_NoFailedRows(t *testing.T) {
	repo := &fakeBatchRepo{batch: newBatch(services.BatchStatusCompleted, 3, 3, 0), countByState: 0}
	svc := services.NewPaymentBatchService(repo, &mockBatchLogger{})

	resp, err := svc.RetryFailedRows(context.Background(), testTenantUID, testBatchID)
	require.Error(t, err)
	require.Nil(t, resp)
	assertDomainError(t, err, "no_failed_rows_to_retry")
}

// ─── GetBatchDetail ───────────────────────────────────────────────────────────

func TestGetBatchDetail_HappyPath(t *testing.T) {
	amt := int64(100000)
	cur := "XOF"
	repo := &fakeBatchRepo{
		batch: newBatch(services.BatchStatusRunning, 3, 1, 0),
		rows: []services.PaymentBatchRowRecord{
			{ID: "r1", BatchID: testBatchID, TenantID: testTenantID, OwnerID: "o1", OwnerName: "Alice", State: services.BatchRowStateSucceeded, AmountAmount: &amt, AmountCurrency: &cur, CreatedAt: testNow, UpdatedAt: testNow},
			{ID: "r2", BatchID: testBatchID, TenantID: testTenantID, OwnerID: "o2", OwnerName: "Bob", State: services.BatchRowStateRunning, CreatedAt: testNow, UpdatedAt: testNow},
			{ID: "r3", BatchID: testBatchID, TenantID: testTenantID, OwnerID: "o3", OwnerName: "Carol", State: services.BatchRowStateQueued, CreatedAt: testNow, UpdatedAt: testNow},
		},
	}
	svc := services.NewPaymentBatchService(repo, &mockBatchLogger{})

	detail, err := svc.GetBatchDetail(context.Background(), testTenantUID, testBatchID)
	require.NoError(t, err)
	assert.Equal(t, testBatchID, detail.ID)
	assert.Equal(t, services.BatchStatusRunning, detail.Status)
	assert.Len(t, detail.Rows, 3)
	assert.Equal(t, "succeeded", string(detail.Rows[0].State))
	require.NotNil(t, detail.Rows[0].Amount)
	assert.Equal(t, int64(100000), detail.Rows[0].Amount.Amount)
	assert.Nil(t, detail.Rows[1].Amount, "row with nil amount maps to nil money")
}

func TestGetBatchDetail_TenantIsolation(t *testing.T) {
	repo := &fakeBatchRepo{batchErr: services.ErrPaymentBatchNotFound}
	svc := services.NewPaymentBatchService(repo, &mockBatchLogger{})

	detail, err := svc.GetBatchDetail(context.Background(), sharedDomain.MustParseID(otherTenant), testBatchID)
	require.Error(t, err)
	require.Nil(t, detail)
	assertDomainError(t, err, "batch_not_found")
}

// ─── MarkBatchCompleted ───────────────────────────────────────────────────────

func TestMarkBatchCompleted_NoStatementService(t *testing.T) {
	repo := &fakeBatchRepo{batch: newBatch(services.BatchStatusRunning, 3, 3, 0)}
	svc := services.NewPaymentBatchService(repo, &mockBatchLogger{})
	// statementService intentionally not wired.

	resp, err := svc.MarkBatchCompleted(context.Background(), testTenantUID, testBatchID, services.MarkBatchCompletedRequest{})
	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.Equal(t, testBatchID, resp.BatchID)
	assert.Equal(t, 0, resp.StatementsGenerated)
	assert.Equal(t, 0, resp.StatementsDelivered)
	assert.Equal(t, 1, repo.markCompletedCalls, "batch must be transitioned to completed")
}

func TestMarkBatchCompleted_AlreadyCompleted(t *testing.T) {
	b := newBatch(services.BatchStatusCompleted, 3, 3, 0)
	b.StatementsGenerated = 3
	repo := &fakeBatchRepo{batch: b}
	svc := services.NewPaymentBatchService(repo, &mockBatchLogger{})

	resp, err := svc.MarkBatchCompleted(context.Background(), testTenantUID, testBatchID, services.MarkBatchCompletedRequest{})
	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.Equal(t, 3, resp.StatementsGenerated, "idempotent: return stored count")
	assert.Equal(t, 0, repo.markCompletedCalls, "already-completed batch must NOT be re-transitioned")
}

func TestMarkBatchCompleted_BatchNotFound(t *testing.T) {
	repo := &fakeBatchRepo{batchErr: services.ErrPaymentBatchNotFound}
	svc := services.NewPaymentBatchService(repo, &mockBatchLogger{})

	resp, err := svc.MarkBatchCompleted(context.Background(), sharedDomain.MustParseID(otherTenant), testBatchID, services.MarkBatchCompletedRequest{})
	require.Error(t, err)
	require.Nil(t, resp)
	assertDomainError(t, err, "batch_not_found")
}

func TestMarkBatchCompleted_FailedBatchRejected(t *testing.T) {
	repo := &fakeBatchRepo{batch: newBatch(services.BatchStatusFailed, 3, 1, 2)}
	svc := services.NewPaymentBatchService(repo, &mockBatchLogger{})

	resp, err := svc.MarkBatchCompleted(context.Background(), testTenantUID, testBatchID, services.MarkBatchCompletedRequest{})
	require.Error(t, err)
	require.Nil(t, resp)
	assertDomainError(t, err, "batch_not_completable")
	assert.Equal(t, 0, repo.markCompletedCalls)
}

func TestMarkBatchCompleted_RemittanceMetadata(t *testing.T) {
	repo := &fakeBatchRepo{batch: newBatch(services.BatchStatusRunning, 2, 2, 0)}
	svc := services.NewPaymentBatchService(repo, &mockBatchLogger{})

	method := "bank_transfer"
	ref := "TRF-2026-001"
	resp, err := svc.MarkBatchCompleted(context.Background(), testTenantUID, testBatchID, services.MarkBatchCompletedRequest{
		PaymentMethod:     &method,
		ExternalReference: &ref,
	})
	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.Equal(t, 0, resp.StatementsGenerated) // statement service not wired
	require.NotNil(t, repo.lastPaymentMethod)
	assert.Equal(t, "bank_transfer", *repo.lastPaymentMethod, "payment_method forwarded to repo")
	require.NotNil(t, repo.lastExternalRef)
	assert.Equal(t, "TRF-2026-001", *repo.lastExternalRef)
}

func assertDomainError(t *testing.T, err error, wantType string) {
	t.Helper()
	var domErr *sharedDomain.DomainError
	require.True(t, errors.As(err, &domErr), "expected DomainError, got %T: %v", err, err)
	assert.Equal(t, wantType, domErr.Type)
}
