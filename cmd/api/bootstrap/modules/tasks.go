// Package modules — TasksModule bootstraps the Home Phase 4 `tasks` module:
// editable work items (owner-decision/collection/move-in-out/dispute/rental/
// general) powering "My Work". The River-scheduled, tenant-timezone-aware
// reminder/overdue sweep is wired separately in tasks_river.go.
//
// Priority 12 (after Rental=11, before Search=13): Tasks must start after
// Tenant(0)/Auth(1)/User(2)/Reporting(3)/Notification(4) so it can wire
// TenantTimezoneReader (tenant), TaskNotifier (notifications), and
// reportingServices.TasksReader (into the already-started KPITrackerService)
// — the same "dependent module wires its own port into reporting's Startup"
// pattern as maintenance.go / property.go (Phase 3 precedent).
package modules

import (
	"context"
	"fmt"

	"maagi/cmd/api/bootstrap"
	reportingServices "maagi/internal/modules/reporting/application/services"
	tasksServices "maagi/internal/modules/tasks/application/services"
	tasksDomain "maagi/internal/modules/tasks/domain"
	tasksRepositories "maagi/internal/modules/tasks/infrastructure/repositories"
	tasksHttp "maagi/internal/modules/tasks/interfaces/http"
)

// TasksModule wires the tasks module's repository, service, HTTP routes, and
// (see tasks_river.go) the River reminder/overdue sweep.
type TasksModule struct {
	taskRepo    tasksDomain.TaskRepository
	taskService *tasksServices.TaskService
}

// NewTasksModule creates a new tasks module.
func NewTasksModule() *TasksModule {
	return &TasksModule{}
}

// Name returns the module name for logging.
func (m *TasksModule) Name() string {
	return "Tasks"
}

// Startup initializes the tasks module.
func (m *TasksModule) Startup(ctx context.Context, app *bootstrap.Application) error {
	app.Logger.Info("Starting Tasks module...")

	// === Repository + service ===
	m.taskRepo = tasksRepositories.NewTaskRepository(app.PilotPgxPool, app.Logger)
	app.RepositoryRegistry.MustRegister("tasks.task", m.taskRepo)

	m.taskService = tasksServices.NewTaskService(m.taskRepo, app.Logger)
	app.ServiceRegistry.MustRegister("tasks.taskService", m.taskService)

	// === HTTP routes ===
	authModule := app.ModuleRegistry.GetModule("Auth").(*AuthModule)
	authMw := authModule.GetAuthMiddleware()

	taskHandler := tasksHttp.NewTaskHandler(m.taskService)
	router := tasksHttp.NewRouter(taskHandler, app.Logger)
	router.RegisterRoutes(app.Router, authMw)

	// === My Work integration (Phase 3 -> Phase 4) ===
	// Tasks starts after Reporting (priority 3), so wire the TasksReader port
	// here — same pattern as AssignedCaseReader in maintenance.go.
	reportingModule := app.ModuleRegistry.GetModule("Reporting").(*ReportingModule)
	kpiTracker := reportingModule.GetKPITrackerService().(*reportingServices.KPITrackerService)
	kpiTracker.SetTasksReader(newTasksReaderAdapter(m.taskService))
	kpiTracker.SetWorkItemTasksReader(newWorkItemTasksReader(m.taskService))
	app.Logger.Info("  - My Work wired with tasks reader")

	// === River reminder/overdue sweep (tenant-timezone-aware) — tasks_river.go ===
	if err := m.wireReminderSweep(app); err != nil {
		// Non-fatal: the module (CRUD + My Work) is fully usable without the
		// sweep; a missing sweep just means reminders/overdue alerts don't fire.
		app.Logger.Warn(fmt.Sprintf("Tasks reminder sweep not started: %v", err))
	}

	app.Logger.Info("Tasks module started successfully")
	return nil
}

// GetTaskRepository returns the task repository for cross-module use.
func (m *TasksModule) GetTaskRepository() tasksDomain.TaskRepository {
	return m.taskRepo
}

// GetTaskService returns the task service for cross-module use.
func (m *TasksModule) GetTaskService() *tasksServices.TaskService {
	return m.taskService
}
