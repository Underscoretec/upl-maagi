package modules

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	financialJobs "maagi/internal/modules/financial/infrastructure/jobs"
	messagingJobs "maagi/internal/modules/messaging/infrastructure/jobs"
	rentalJobs "maagi/internal/modules/rental/infrastructure/jobs"
	taxJobs "maagi/internal/modules/tax/infrastructure/jobs"
	tasksJobs "maagi/internal/modules/tasks/infrastructure/jobs"
	"maagi/internal/shared/infrastructure/scheduler/riverjobs"
)

// Every module's background jobs register into the one River client: no queue or job kind may collide
// (river.AddWorker panics on a duplicate kind), and River must accept the merged config.
func TestRiverJobHost_AllModulesRegisterIntoOneClient(t *testing.T) {
	h := financialJobs.NewJobHost(nil)
	w := h.Workers()
	sweepCfg, err := financialJobs.FinancialSweepJobConfig(w, nil, nil, nil, "", 0, time.Minute, nil)
	if err != nil {
		t.Fatal(err)
	}
	taxCfg, err := taxJobs.TaxInstallmentJobConfig(w, nil, "", 0, nil)
	if err != nil {
		t.Fatal(err)
	}
	for module, cfg := range map[string]*river.Config{
		"financial.invoices": financialJobs.InvoiceJobConfig(w, nil, nil, 0, nil),
		"financial.sweeps":   sweepCfg,
		"messaging":          messagingJobs.AnnouncementJobConfig(w, nil, 0, 0, nil),
		"tasks":              tasksJobs.TaskJobConfig(w, nil, 0, nil),
		"entitlement":        riverjobs.StorageReconcileJobConfig(w, nil, 0, nil),
		"scheduling":         riverjobs.ScheduleDispatcherConfig(w, nil, nil, 0, nil),
		"tax":                taxCfg,
		"rental":             rentalJobs.ProformaExpiryJobConfig(w, nil, 0, nil),
	} {
		if err := h.Add(module, cfg); err != nil {
			t.Fatalf("%s: %v", module, err)
		}
	}
	if got := len(h.Queues()); got < 7 {
		t.Fatalf("expected the modules' queues on one client, got %v", h.Queues())
	}
	// pgxpool connects lazily: an unused address is enough for River to validate the config.
	pool, err := pgxpool.New(context.Background(), "postgres://river@127.0.0.1:1/none")
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if _, err := river.NewClient(riverpgxv5.New(pool), h.Config()); err != nil {
		t.Fatalf("River rejects the merged config: %v", err)
	}
}
