//go:build integration

// Package ocr holds testcontainer-backed integration tests for the sqlc/pgx OCR
// cache + job store. Own package (like sqlc_pilot / scheduling) to avoid an
// import cycle with the ocr package. ocr.ocr_cache / ocr.ocr_jobs are FORCE-RLS
// tenant-scoped, so every op runs inside RunInTenantTx — the tests seed the
// tenant into the context via database.ContextWithTenant.
package ocr

import (
	"context"
	"log"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	ocr "maagi/internal/shared/infrastructure/ocr"
	sit "maagi/internal/shared/integration_tests"
)

var testbed *sit.Testbed

func TestMain(m *testing.M) {
	tb, err := sit.NewTestbed(context.Background())
	if err != nil {
		log.Fatalf("ocr integration: %v", err)
	}
	testbed = tb
	code := m.Run()
	tb.Close()
	os.Exit(code)
}

func newStores(t *testing.T) (ocr.OCRJobStore, ocr.OCRCache) {
	t.Helper()
	id := testbed.CloneMigrated(t)
	pool, err := database.NewPilotPgxPool(context.Background(), id.DSN)
	require.NoError(t, err, "open pgx pool over migrated clone")
	t.Cleanup(pool.Close)
	return ocr.NewJobStore(pool), ocr.NewCache(pool, 365)
}

func tenantCtx(tenantID sharedDomain.ID) context.Context {
	return database.ContextWithTenant(context.Background(), tenantID.String())
}

func sampleResult() *ocr.OCRResult {
	return &ocr.OCRResult{
		DocumentType: ocr.DocumentTypeReceipt,
		RawText:      "TOTAL 12000 XOF",
		Pages:        1,
		Language:     "fr",
	}
}

func TestOCRCache_StoreLookupIdempotent(t *testing.T) {
	_, cache := newStores(t)
	tenantID := sharedDomain.NewID()
	fileID := sharedDomain.NewID()
	ctx := tenantCtx(tenantID)

	// Miss before store.
	_, hit, err := cache.Lookup(ctx, fileID, ocr.DocumentTypeReceipt)
	require.NoError(t, err)
	assert.False(t, hit, "empty cache must miss")

	// Store, then hit.
	require.NoError(t, cache.Store(ctx, tenantID, fileID, ocr.DocumentTypeReceipt, sampleResult()))
	got, hit, err := cache.Lookup(ctx, fileID, ocr.DocumentTypeReceipt)
	require.NoError(t, err)
	require.True(t, hit, "must hit after store")
	assert.Equal(t, "TOTAL 12000 XOF", got.RawText)
	assert.Equal(t, ocr.DocumentTypeReceipt, got.DocumentType)

	// Second store for the same (tenant, file_hash, doc_type) is an idempotent
	// no-op (ON CONFLICT DO NOTHING) — must not error.
	require.NoError(t, cache.Store(ctx, tenantID, fileID, ocr.DocumentTypeReceipt, sampleResult()))

	// A different document type is a distinct cache key → miss.
	_, hit, err = cache.Lookup(ctx, fileID, ocr.DocumentTypeCheck)
	require.NoError(t, err)
	assert.False(t, hit)
}

func TestOCRJob_Lifecycle(t *testing.T) {
	jobStore, _ := newStores(t)
	tenantID := sharedDomain.NewID()
	ctx := tenantCtx(tenantID)

	job := &ocr.OCRJob{
		ID:        sharedDomain.NewID(),
		TenantID:  tenantID,
		Status:    ocr.JobStatusPending,
		Provider:  "selfhosted_http",
		CreatedAt: time.Now().UTC(),
	}
	req := ocr.SubmitRequest{
		TenantID:     tenantID,
		FileID:       sharedDomain.NewID(),
		DocumentType: ocr.DocumentTypeReceipt,
		Language:     "fr",
		Metadata:     map[string]string{"expense_id": "e1"},
		CreatedBy:    sharedDomain.NewID(),
	}
	require.NoError(t, jobStore.Create(ctx, job, req))

	// GetByID → pending, progress 0.
	got, err := jobStore.GetByID(ctx, job.ID)
	require.NoError(t, err)
	assert.Equal(t, ocr.JobStatusPending, got.Status)
	assert.Equal(t, 0, got.Progress)
	assert.Equal(t, tenantID, got.TenantID)

	// UpdateStatus → processing (+ provider preserved when "").
	require.NoError(t, jobStore.UpdateStatus(ctx, job.ID, ocr.JobStatusProcessing, 10, "", ""))
	got, err = jobStore.GetByID(ctx, job.ID)
	require.NoError(t, err)
	assert.Equal(t, ocr.JobStatusProcessing, got.Status)
	assert.Equal(t, 10, got.Progress)
	assert.Equal(t, "selfhosted_http", got.Provider, "empty provider arg must keep the existing value")

	// Complete → completed + result + finished_at.
	finishedAt := time.Now().UTC()
	require.NoError(t, jobStore.Complete(ctx, job.ID, sampleResult(), finishedAt))
	got, err = jobStore.GetByID(ctx, job.ID)
	require.NoError(t, err)
	assert.Equal(t, ocr.JobStatusCompleted, got.Status)
	assert.Equal(t, 100, got.Progress)
	require.NotNil(t, got.Result)
	assert.Equal(t, "TOTAL 12000 XOF", got.Result.RawText)
	require.NotNil(t, got.FinishedAt)
}

func TestOCRJob_GetByID_NotFound(t *testing.T) {
	jobStore, _ := newStores(t)
	ctx := tenantCtx(sharedDomain.NewID())
	_, err := jobStore.GetByID(ctx, sharedDomain.NewID())
	require.Error(t, err)
}
