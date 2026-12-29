package modules

import (
	"context"
	"fmt"

	"maagi/cmd/api/bootstrap"
	tasksServices "maagi/internal/modules/tasks/application/services"
	tasksDomain "maagi/internal/modules/tasks/domain"
	taxServices "maagi/internal/modules/tax/application/services"
	taxJobs "maagi/internal/modules/tax/infrastructure/jobs"
	taxRepositories "maagi/internal/modules/tax/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// tax_task_wiring.go — tax tasks (property tax redesign P0.5a). The tax module computes, from its records, the tasks
// it wants open; this adapter hands them to the tasks module, which opens, refreshes and closes its "tax" tasks. The
// sync runs in the background on the process's River host, after each tax write and nightly.

// taxTaskSinkAdapter writes tax tasks through the tasks module, resolved per call (module start order).
type taxTaskSinkAdapter struct{ app *bootstrap.Application }

var _ taxServices.TaxTaskSink = taxTaskSinkAdapter{}

func (a taxTaskSinkAdapter) SyncTaxTasks(ctx context.Context, tenantID sharedDomain.ID, wanted []taxServices.TaxTaskSpec) error {
	svc, ok := bootstrap.GetTyped[*tasksServices.TaskService](a.app.ServiceRegistry, "tasks.taskService")
	if !ok || svc == nil {
		return fmt.Errorf("tax tasks: the tasks service is unavailable")
	}
	specs := make([]tasksDomain.SourcedTaskSpec, 0, len(wanted))
	for _, w := range wanted {
		specs = append(specs, tasksDomain.SourcedTaskSpec{
			Key: w.Key, Category: tasksDomain.TaskCategoryTax, Title: w.Title, Params: w.Params,
			Priority: tasksDomain.TaskPriority(w.Priority), RelatedEntityType: w.RelatedEntityType,
			RelatedEntityID: w.RelatedEntityID, DueAt: w.DueAt,
		})
	}
	_, err := svc.SyncSourcedTasks(ctx, tenantID, taxServices.TaxTaskSource, specs)
	return err
}

// taxTaskSyncQueue is the request of a tax task sync on the River host, built once.
func (m *TaxModule) taxTaskSyncQueue(app *bootstrap.Application) *taxJobs.RiverTaxTaskSyncQueue {
	if m.taxTaskQueue == nil {
		m.taxTaskQueue = taxJobs.NewRiverTaxTaskSyncQueue(riverJobHost(app).Client, riverJobsLogger())
	}
	return m.taxTaskQueue
}

// registerTaxTaskSync registers the sync job (on request and nightly) on the River host.
func (m *TaxModule) registerTaxTaskSync(app *bootstrap.Application, cronExpr string) error {
	host := riverJobHost(app)
	svc := taxServices.NewTaxTaskService(taxRepositories.NewSqlcTaxTaskRecordRepository(app.PilotPgxPool), taxTaskSinkAdapter{app: app}).
		WithDocuments(taxRepositories.NewSqlcTaxDocumentRepository(app.PilotPgxPool)).
		WithOwnerReminders(taxServices.NewTaxDocumentService(taxRepositories.NewSqlcTaxDocumentRepository(app.PilotPgxPool), nil,
			database.NewPgxTxManager(app.PilotPgxPool)).WithOwnerRequests(m.documentRequestNotifier(app), app.Logger))
	cfg, err := taxJobs.TaxTaskSyncJobConfig(host.Workers(), svc, &tasksTenantListerAdapter{pool: app.PilotPgxPool}, cronExpr, riverJobsLogger())
	if err != nil {
		return err
	}
	return host.Add("tax-tasks", cfg)
}
