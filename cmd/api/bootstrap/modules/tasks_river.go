package modules

import (
	"fmt"
	"os"
	"time"

	"maagi/cmd/api/bootstrap"
	tasksServices "maagi/internal/modules/tasks/application/services"
	tasksJobs "maagi/internal/modules/tasks/infrastructure/jobs"
)

// tasks_river.go — Home Phase 4's River-scheduled, tenant-timezone-aware
// reminder/overdue sweep. Kept in its own file (and its own commit) so the
// distinct scheduling concern is easy to review/revert independently of the
// core CRUD module (tasks.go).

// wireReminderSweep builds the tenant-timezone-aware reminder/overdue sweep
// (ReminderSweepService) and registers it on the "tasks" queue of the process's
// single River client (river_jobs.go).
func (m *TasksModule) wireReminderSweep(app *bootstrap.Application) error {
	tenantModule := app.ModuleRegistry.GetModule("Tenant").(*TenantModule)
	tzReader := newTenantTimezoneAdapter(tenantModule.GetTenantRepository())

	tenantLister := newTasksTenantListerAdapter(app.PilotPgxPool)

	var notifier tasksServices.TaskNotifier
	if notificationModuleAny := app.ModuleRegistry.GetModule("Notification"); notificationModuleAny != nil {
		if notificationModule, ok := notificationModuleAny.(*NotificationModule); ok {
			notifier = newTaskNotifierAdapter(notificationModule.GetNotificationService())
		}
	}
	if notifier == nil {
		app.Logger.Warn("Tasks reminder sweep: notifications module unavailable — reminders/overdue alerts will be computed but not delivered")
	}

	sweeper := tasksServices.NewReminderSweepService(m.taskRepo, tenantLister, tzReader, notifier, app.Logger)

	sweepInterval := time.Duration(0)
	if v := os.Getenv("TASKS_SWEEP_INTERVAL"); v != "" {
		if d, perr := time.ParseDuration(v); perr == nil && d > 0 {
			sweepInterval = d
			app.Logger.Info(fmt.Sprintf("Tasks reminder sweep interval overridden to %s via TASKS_SWEEP_INTERVAL", d))
		}
	}

	host := riverJobHost(app)
	if err := host.Add("tasks", tasksJobs.TaskJobConfig(host.Workers(), sweeper, sweepInterval, riverJobsLogger())); err != nil {
		return err
	}
	app.Logger.Info("Wired tasks reminder/overdue sweep (River hourly sweep, tenant-timezone-aware)")
	return nil
}
