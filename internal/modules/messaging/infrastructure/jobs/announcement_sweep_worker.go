// Package jobs wires the messaging module's announcement scheduler onto River
// (github.com/riverqueue/river) — the same in-process, Postgres-backed job-queue
// runtime the financial invoice generator and tasks reminder sweep use (see
// internal/modules/financial/infrastructure/jobs/river_runtime.go). This replaces
// the module's old robfig/cron + GORM RunInSystemContext scheduler. Messaging owns
// its "messaging" queue on the process's single River client (JobHost).
package jobs

import (
	"context"
	"log/slog"
	"time"

	"github.com/riverqueue/river"

	messagingServices "maagi/internal/modules/messaging/application/services"
)

// messagingQueue is a dedicated River queue so financial's/tasks' clients never
// dequeue a messaging job they have no worker for (and vice versa).
const messagingQueue = "messaging"

const (
	// defaultPublishInterval mirrors the old "every minute" scheduled-publish cron.
	defaultPublishInterval = time.Minute
	// defaultExpireInterval mirrors the old "every 5 minutes" expiration cron.
	defaultExpireInterval = 5 * time.Minute
)

// PublishScheduledAnnouncementsJobArgs triggers one publish-due-scheduled pass
// across all tenants.
type PublishScheduledAnnouncementsJobArgs struct{}

// Kind implements river.JobArgs.
func (PublishScheduledAnnouncementsJobArgs) Kind() string { return "messaging_publish_scheduled" }

// ExpireAnnouncementsJobArgs triggers one expire-published-past-expiry pass across
// all tenants.
type ExpireAnnouncementsJobArgs struct{}

// Kind implements river.JobArgs.
func (ExpireAnnouncementsJobArgs) Kind() string { return "messaging_expire_announcements" }

// publishWorker runs one ProcessScheduledAnnouncements pass. Thin River adapter —
// the cross-tenant SECDEF read + per-tenant writes live in the River-free service
// + repository.
type publishWorker struct {
	river.WorkerDefaults[PublishScheduledAnnouncementsJobArgs]
	svc    *messagingServices.AnnouncementService
	logger *slog.Logger
}

func (w *publishWorker) Work(ctx context.Context, _ *river.Job[PublishScheduledAnnouncementsJobArgs]) error {
	n, err := w.svc.ProcessScheduledAnnouncements(ctx)
	if w.logger != nil && (n > 0 || err != nil) {
		w.logger.Info("messaging: scheduled-announcement publish pass", "published", n, "error", err)
	}
	return err
}

// expireWorker runs one ProcessExpiredAnnouncements pass.
type expireWorker struct {
	river.WorkerDefaults[ExpireAnnouncementsJobArgs]
	svc    *messagingServices.AnnouncementService
	logger *slog.Logger
}

func (w *expireWorker) Work(ctx context.Context, _ *river.Job[ExpireAnnouncementsJobArgs]) error {
	n, err := w.svc.ProcessExpiredAnnouncements(ctx)
	if w.logger != nil && (n > 0 || err != nil) {
		w.logger.Info("messaging: announcement expiration pass", "expired", n, "error", err)
	}
	return err
}

// AnnouncementJobConfig builds the River config for the messaging scheduler: the
// publish + expire workers plus their periodic runs (<=0 intervals use the 1m/5m
// defaults). Pass the result to jobs.NewRiverRuntime (financial's shared helper).
func AnnouncementJobConfig(workers *river.Workers, svc *messagingServices.AnnouncementService, publishInterval, expireInterval time.Duration, logger *slog.Logger) *river.Config {
	if publishInterval <= 0 {
		publishInterval = defaultPublishInterval
	}
	if expireInterval <= 0 {
		expireInterval = defaultExpireInterval
	}
	if workers == nil { // standalone (tests); the process registers into the shared JobHost
		workers = river.NewWorkers()
	}
	river.AddWorker(workers, &publishWorker{svc: svc, logger: logger})
	river.AddWorker(workers, &expireWorker{svc: svc, logger: logger})

	return &river.Config{
		Schema:  "jobs",
		Logger:  logger,
		Queues:  map[string]river.QueueConfig{messagingQueue: {MaxWorkers: 1}},
		Workers: workers,
		PeriodicJobs: []*river.PeriodicJob{
			river.NewPeriodicJob(
				river.PeriodicInterval(publishInterval),
				func() (river.JobArgs, *river.InsertOpts) {
					return PublishScheduledAnnouncementsJobArgs{}, &river.InsertOpts{Queue: messagingQueue}
				},
				&river.PeriodicJobOpts{RunOnStart: true},
			),
			river.NewPeriodicJob(
				river.PeriodicInterval(expireInterval),
				func() (river.JobArgs, *river.InsertOpts) {
					return ExpireAnnouncementsJobArgs{}, &river.InsertOpts{Queue: messagingQueue}
				},
				&river.PeriodicJobOpts{RunOnStart: true},
			),
		},
	}
}
