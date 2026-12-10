package services

// Tests for ResultCleanupService (Phase 5, task 5.4).
//
// The cross-tenant reads/writes live behind the ExpiredResultStore port, so
// these tests drive a fake store + a fakeStorage double — no database or
// file-storage backend is required. The store's SQL is covered at the infra
// layer.

import (
	"context"
	"errors"
	"testing"
	"time"
)

// ---------------------------------------------------------------------------
// fakeStorage — a minimal domain.FileStorageService that records Delete calls
// and can be made to fail on demand.
// ---------------------------------------------------------------------------

// fakeStorage implements domain.FileStorageService for tests.
// Only Delete, which is the only method called by ResultCleanupService,
// needs a meaningful implementation; the others return nil/zero.
type fakeStorage struct {
	// deletedPaths records the storage paths passed to Delete.
	deletedPaths []string
	// failOn is the set of paths for which Delete should return an error.
	failOn map[string]bool
}

func newFakeStorage() *fakeStorage {
	return &fakeStorage{failOn: make(map[string]bool)}
}

func (f *fakeStorage) Delete(_ context.Context, path string) error {
	if f.failOn[path] {
		return errors.New("storage delete failed")
	}
	f.deletedPaths = append(f.deletedPaths, path)
	return nil
}

// The remaining domain.FileStorageService methods are stubs — they are never
// invoked by ResultCleanupService.
func (f *fakeStorage) Upload(_ context.Context, _ string, _ []byte) (string, error) {
	return "", nil
}
func (f *fakeStorage) Download(_ context.Context, _ string) ([]byte, error) {
	return nil, nil
}
func (f *fakeStorage) GeneratePresignedURL(_ context.Context, _ string, _ int) (string, error) {
	return "", nil
}

// ---------------------------------------------------------------------------
// fakeExpiredStore — an in-memory ExpiredResultStore double.
// ---------------------------------------------------------------------------

type fakeExpiredStore struct {
	expired  []ExpiredResult
	findErr  error
	cleared  []string         // execution IDs passed to ClearResultPointers
	clearErr map[string]error // per-ID errors for ClearResultPointers
}

func (f *fakeExpiredStore) FindExpiredResults(_ context.Context, _ int) ([]ExpiredResult, error) {
	return f.expired, f.findErr
}

func (f *fakeExpiredStore) ClearResultPointers(_ context.Context, _, executionID string) error {
	if f.clearErr != nil {
		if err := f.clearErr[executionID]; err != nil {
			return err
		}
	}
	f.cleared = append(f.cleared, executionID)
	return nil
}

// newCleanupService builds a ResultCleanupService from the given store and storage.
func newCleanupService(store ExpiredResultStore, storage *fakeStorage) *ResultCleanupService {
	return NewResultCleanupService(store, storage, noopLogger{})
}

// ---------------------------------------------------------------------------
// Test: expired blob is purged; row pointers cleared
// ---------------------------------------------------------------------------

func TestPurgeExpiredResults_PurgesExpiredBlobs(t *testing.T) {
	tenantID := "aaaaaaaa-0000-0000-0000-000000000001"
	expiredID := "bbbbbbbb-0000-0000-0000-000000000001"
	expiredPath := "reports/tenant1/expired-job.csv"

	store := &fakeExpiredStore{
		expired: []ExpiredResult{{ID: expiredID, TenantID: tenantID, Path: expiredPath}},
	}
	storage := newFakeStorage()
	svc := newCleanupService(store, storage)

	purged, err := svc.PurgeExpiredResults(context.Background())
	if err != nil {
		t.Fatalf("PurgeExpiredResults returned error: %v", err)
	}
	if purged != 1 {
		t.Errorf("purged count: got %d, want 1", purged)
	}

	// Delete was called exactly once, for the expired path.
	if len(storage.deletedPaths) != 1 || storage.deletedPaths[0] != expiredPath {
		t.Errorf("deleted paths: got %v, want [%q]", storage.deletedPaths, expiredPath)
	}

	// The row pointers were cleared (row itself preserved — no delete API).
	if len(store.cleared) != 1 || store.cleared[0] != expiredID {
		t.Errorf("cleared ids: got %v, want [%q]", store.cleared, expiredID)
	}
}

// ---------------------------------------------------------------------------
// Test: Delete failure → cleanup continues; count reflects partial success
// ---------------------------------------------------------------------------

func TestPurgeExpiredResults_LogsAndContinuesOnDeleteFailure(t *testing.T) {
	tenantID := "aaaaaaaa-0000-0000-0000-000000000001"
	firstID := "dddddddd-0000-0000-0000-000000000001"
	secondID := "eeeeeeee-0000-0000-0000-000000000001"
	firstPath := "reports/tenant1/first.csv"
	secondPath := "reports/tenant1/second.csv"

	store := &fakeExpiredStore{
		expired: []ExpiredResult{
			{ID: firstID, TenantID: tenantID, Path: firstPath},
			{ID: secondID, TenantID: tenantID, Path: secondPath},
		},
	}
	storage := newFakeStorage()
	storage.failOn[firstPath] = true // first blob delete fails
	svc := newCleanupService(store, storage)

	purged, err := svc.PurgeExpiredResults(context.Background())
	if err == nil {
		t.Fatal("expected non-nil error when Delete fails on first row")
	}
	if purged != 1 {
		t.Errorf("purged count: got %d, want 1", purged)
	}

	// Only the second blob was successfully deleted, and only its row was cleared —
	// the first row is skipped (delete failed before the pointer clear).
	if len(storage.deletedPaths) != 1 || storage.deletedPaths[0] != secondPath {
		t.Errorf("deleted paths: got %v, want [%q]", storage.deletedPaths, secondPath)
	}
	if len(store.cleared) != 1 || store.cleared[0] != secondID {
		t.Errorf("cleared ids: got %v, want [%q]", store.cleared, secondID)
	}
}

// ---------------------------------------------------------------------------
// Test: no-op when nothing is expired
// ---------------------------------------------------------------------------

func TestPurgeExpiredResults_NoOpWhenNothingExpired(t *testing.T) {
	store := &fakeExpiredStore{expired: nil}
	storage := newFakeStorage()
	svc := newCleanupService(store, storage)

	purged, err := svc.PurgeExpiredResults(context.Background())
	if err != nil {
		t.Fatalf("PurgeExpiredResults returned unexpected error: %v", err)
	}
	if purged != 0 {
		t.Errorf("purged count: got %d, want 0", purged)
	}
	if len(storage.deletedPaths) != 0 {
		t.Errorf("Delete was called %d times; want 0", len(storage.deletedPaths))
	}
}

// ---------------------------------------------------------------------------
// Test: nextDailyUTC helper
// ---------------------------------------------------------------------------

func TestNextDailyUTC(t *testing.T) {
	cases := []struct {
		name     string
		now      time.Time
		hour     int
		wantDate string // date portion of the expected result (YYYY-MM-DD)
	}{
		{
			name:     "before target hour today",
			now:      time.Date(2026, 5, 8, 1, 0, 0, 0, time.UTC),
			hour:     3,
			wantDate: "2026-05-08",
		},
		{
			name:     "exactly at target hour (not yet past)",
			now:      time.Date(2026, 5, 8, 2, 59, 59, 0, time.UTC),
			hour:     3,
			wantDate: "2026-05-08",
		},
		{
			name:     "after target hour today → tomorrow",
			now:      time.Date(2026, 5, 8, 4, 0, 0, 0, time.UTC),
			hour:     3,
			wantDate: "2026-05-09",
		},
		{
			name:     "exactly at target hour boundary",
			now:      time.Date(2026, 5, 8, 3, 0, 0, 0, time.UTC),
			hour:     3,
			wantDate: "2026-05-09",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := nextDailyUTC(tc.now, tc.hour)
			gotDate := got.Format("2006-01-02")
			if gotDate != tc.wantDate {
				t.Errorf("date: got %q, want %q (full: %s)", gotDate, tc.wantDate, got.Format(time.RFC3339))
			}
			if got.Hour() != tc.hour {
				t.Errorf("hour: got %d, want %d", got.Hour(), tc.hour)
			}
			if got.Minute() != 0 || got.Second() != 0 {
				t.Errorf("minute/second: got %d:%d, want 0:0", got.Minute(), got.Second())
			}
		})
	}
}
