package services

import (
	"context"
	"time"

	"maagi/internal/shared/domain"
)

// ExpiredResult is a minimal projection of a report execution whose result blob
// has expired: enough to delete the blob and clear the row's pointer columns.
type ExpiredResult struct {
	ID       string
	TenantID string
	Path     string
}

// ExpiredResultStore is the driver-free port over the cross-tenant reads/writes
// the cleanup performs. The production implementation
// (repositories.PgxResultCleanupStore) runs system-context pgx queries — this is
// a system-level task, not tenant-scoped.
type ExpiredResultStore interface {
	// FindExpiredResults returns up to limit executions whose result_expires_at
	// has passed and that still reference a blob (output_path set), oldest first.
	FindExpiredResults(ctx context.Context, limit int) ([]ExpiredResult, error)
	// ClearResultPointers wipes output_path/output_url on the execution row,
	// preserving the row for audit. It runs under the execution's agency.
	ClearResultPointers(ctx context.Context, tenantID, executionID string) error
}

// purgeBatchLimit caps the number of blobs deleted per cleanup run to avoid
// long-running transactions on high-volume tenants.
const purgeBatchLimit = 1000

// cleanupDailyUTCHour is the hour (UTC) at which the daily cleanup runs.
const cleanupDailyUTCHour = 3

// ResultCleanupService purges result blobs from file storage for executions
// whose result_expires_at has passed. The database row is preserved for audit;
// only the binary blob and the two pointer columns (output_path, output_url)
// are wiped.
//
// This is a system-level task (not per-tenant). It iterates cross-tenant but
// logs tenant_id for traceability.
type ResultCleanupService struct {
	store       ExpiredResultStore
	fileStorage domain.FileStorageService
	logger      domain.Logger

	stopCh chan struct{}
	doneCh chan struct{}
}

// NewResultCleanupService constructs a ResultCleanupService.
func NewResultCleanupService(
	store ExpiredResultStore,
	fileStorage domain.FileStorageService,
	logger domain.Logger,
) *ResultCleanupService {
	return &ResultCleanupService{
		store:       store,
		fileStorage: fileStorage,
		logger:      logger,
		stopCh:      make(chan struct{}),
		doneCh:      make(chan struct{}),
	}
}

// Start launches the background cleanup goroutine.  The goroutine runs until
// ctx is cancelled or Stop is called.
func (s *ResultCleanupService) Start(ctx context.Context) {
	s.logger.Info("result cleanup service starting",
		domain.Field{Key: "daily_utc_hour", Value: cleanupDailyUTCHour},
	)
	go s.run(ctx)
}

// Stop signals the cleanup goroutine to exit and waits for it to finish.
func (s *ResultCleanupService) Stop() {
	s.logger.Info("result cleanup service stopping")
	close(s.stopCh)
	<-s.doneCh
	s.logger.Info("result cleanup service stopped")
}

// run is the main loop.  It sleeps until the next 03:00 UTC, then calls
// PurgeExpiredResults, then sleeps until the following 03:00 UTC, and so on.
func (s *ResultCleanupService) run(ctx context.Context) {
	defer close(s.doneCh)

	for {
		next := nextDailyUTC(time.Now().UTC(), cleanupDailyUTCHour)
		delay := time.Until(next)

		s.logger.Info("result cleanup service sleeping until next run",
			domain.Field{Key: "next_run_utc", Value: next.Format(time.RFC3339)},
			domain.Field{Key: "delay_minutes", Value: int(delay.Minutes())},
		)

		timer := time.NewTimer(delay)

		select {
		case <-ctx.Done():
			timer.Stop()
			s.logger.Info("result cleanup service context cancelled")
			return

		case <-s.stopCh:
			timer.Stop()
			s.logger.Info("result cleanup service stop signal received")
			return

		case <-timer.C:
			purged, err := s.PurgeExpiredResults(ctx)
			if err != nil {
				s.logger.Error("result cleanup run finished with errors",
					domain.Field{Key: "purged", Value: purged},
					domain.Field{Key: "error", Value: err.Error()},
				)
			} else {
				s.logger.Info("result cleanup run finished",
					domain.Field{Key: "purged", Value: purged},
				)
			}
		}
	}
}

// PurgeExpiredResults deletes file-storage blobs for executions whose
// result_expires_at is in the past, then clears output_path and output_url
// on the row.  The row itself stays for audit purposes.
//
// Returns the count of blobs successfully purged and any error from the last
// failed delete.  Cleanup continues past individual failures — each failure is
// logged at ERROR level.
func (s *ResultCleanupService) PurgeExpiredResults(ctx context.Context) (purged int, err error) {
	expired, findErr := s.store.FindExpiredResults(ctx, purgeBatchLimit)
	if findErr != nil {
		return 0, findErr
	}

	if len(expired) == 0 {
		s.logger.Info("result cleanup: no expired blobs found")
		return 0, nil
	}

	// If no storage backend is available, skip blob deletion but log a warning.
	// This can happen in environments where the Files module is not loaded.
	if s.fileStorage == nil {
		s.logger.Warn("result cleanup: storage backend not configured; skipping blob deletion",
			domain.Field{Key: "expired_count", Value: len(expired)},
		)
		return 0, nil
	}

	s.logger.Info("result cleanup: found expired blobs",
		domain.Field{Key: "count", Value: len(expired)},
	)

	var lastErr error

	for _, row := range expired {
		// 1. Delete the blob from file storage.
		delErr := s.fileStorage.Delete(ctx, row.Path)
		if delErr != nil {
			s.logger.Error("result cleanup: failed to delete blob",
				domain.Field{Key: "job_id", Value: row.ID},
				domain.Field{Key: "tenant_id", Value: row.TenantID},
				domain.Field{Key: "output_path", Value: row.Path},
				domain.Field{Key: "error", Value: delErr.Error()},
			)
			lastErr = delErr
			// Continue — attempt to clear remaining blobs.
			continue
		}

		// 2. Clear the pointer columns so the row no longer references the
		//    deleted blob.  The row itself remains for audit.
		updateErr := s.store.ClearResultPointers(ctx, row.TenantID, row.ID)
		if updateErr != nil {
			s.logger.Error("result cleanup: failed to clear output_path/url after delete",
				domain.Field{Key: "job_id", Value: row.ID},
				domain.Field{Key: "tenant_id", Value: row.TenantID},
				domain.Field{Key: "error", Value: updateErr.Error()},
			)
			lastErr = updateErr
			continue
		}

		purged++
		s.logger.Info("result cleanup: blob purged",
			domain.Field{Key: "job_id", Value: row.ID},
			domain.Field{Key: "tenant_id", Value: row.TenantID},
			domain.Field{Key: "output_path", Value: row.Path},
		)
	}

	return purged, lastErr
}

// nextDailyUTC returns the next occurrence of hour:00:00 UTC after now.
// If now is before hour:00:00 today, the result is today; otherwise tomorrow.
func nextDailyUTC(now time.Time, hour int) time.Time {
	candidate := time.Date(now.Year(), now.Month(), now.Day(), hour, 0, 0, 0, time.UTC)
	if candidate.After(now) {
		return candidate
	}
	return candidate.Add(24 * time.Hour)
}
