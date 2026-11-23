package modules

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"strings"

	"maagi/cmd/api/bootstrap"
	financialJobs "maagi/internal/modules/financial/infrastructure/jobs"
)

// riverJobHostKey is the ServiceRegistry key of the process's single River client host.
const riverJobHostKey = "shared.riverJobHost"

// riverJobHost returns the process's single River job host, creating it on first use. Modules register
// their workers, queues and periodic jobs into it during Startup; StartRiverJobs starts it once. One
// client per process: River runs periodic jobs only on its elected leader (one per schema), so one
// client per module left every non-leading module's periodic jobs unscheduled.
func riverJobHost(app *bootstrap.Application) *financialJobs.JobHost {
	if h, ok := bootstrap.GetTyped[*financialJobs.JobHost](app.ServiceRegistry, riverJobHostKey); ok && h != nil {
		return h
	}
	h := financialJobs.NewJobHost(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo})))
	app.ServiceRegistry.MustRegister(riverJobHostKey, h)
	return h
}

// riverJobsLogger is the slog logger handed to job workers (River's own logger is the host's).
func riverJobsLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))
}

// StartRiverJobs opens the single River pool and starts the shared client with every module's jobs.
// Called from main.go's startSchedulers, after every module's Startup.
func StartRiverJobs(app *bootstrap.Application) error {
	host := riverJobHost(app)
	if len(host.Queues()) == 0 {
		app.Logger.Info("River: no background jobs registered")
		return nil
	}
	pool, err := financialJobs.NewHostPool(context.Background(), app.Config.GetAppDatabaseDSN(), app.Config.GetDynamicDBProvider())
	if err != nil {
		return fmt.Errorf("river pool: %w", err)
	}
	if err := host.Start(context.Background(), pool); err != nil {
		return fmt.Errorf("start river client: %w", err)
	}
	app.Logger.Info(fmt.Sprintf("River client started: queues [%s], %d periodic jobs",
		strings.Join(host.Queues(), ", "), host.PeriodicJobCount()))
	return nil
}
