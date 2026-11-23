package modules

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"maagi/cmd/api/bootstrap"
	schedsvc "maagi/internal/shared/application/services"
	sharedDomain "maagi/internal/shared/domain"
	scheddomain "maagi/internal/shared/domain/scheduling"
	"maagi/internal/shared/infrastructure/database"
	schedvo "maagi/internal/shared/scheduling"
)

// owner_statement_schedule_provisioner.go — config reorg axis F / G4 (+ G2 for the
// owner side). Ensures every active agency tenant has a `monthly_owner_statements`
// universal-scheduler schedule so the owner-statement generation (G1) actually
// fires, and seeds that schedule's cron from the owner generation-schedule knob
// (knob = default; the Échéanciers UI remains the per-tenant override).
//
// Idempotent + non-destructive: a tenant that already has the schedule is skipped
// (so an agency's UI-edited cron is preserved). Runs best-effort at startup; any
// per-tenant failure is logged and does not abort the sweep.

// ownerGenScheduleReader resolves a tenant's owner generation-schedule knob.
type ownerGenScheduleReader interface {
	GetOwnerGenerationSchedule(ctx context.Context, tenantID sharedDomain.ID) (schedvo.GenerationSchedule, error)
}

const ownerStatementScheduleType = "monthly_owner_statements"

// provisionAgencyStatuses are the tenant lifecycle states eligible for an
// owner-statement schedule (mirrors the retired Temporal reconciler's rule).
var provisionAgencyStatuses = map[string]struct{}{"active": {}, "onboarding": {}}

// ProvisionOwnerStatementSchedules creates the monthly_owner_statements schedule
// for every eligible tenant that lacks one, seeding the cron from the owner knob.
func ProvisionOwnerStatementSchedules(
	app *bootstrap.Application,
	schedulerSvc *schedsvc.UniversalSchedulerService,
	tenantScheduleRepo scheddomain.TenantScheduleRepository,
	scheduleDefRepo scheddomain.ScheduleDefinitionRepository,
) error {
	if schedulerSvc == nil || tenantScheduleRepo == nil || scheduleDefRepo == nil {
		app.Logger.Warn("owner statement provisioner: dependencies unavailable; skipping")
		return nil
	}
	knob, ok := bootstrap.GetTypedRepo[ownerGenScheduleReader](app.RepositoryRegistry, "tenant.tenant")
	if !ok {
		app.Logger.Warn("owner statement provisioner: owner generation-schedule reader unavailable; using definition default cron")
	}
	// "service" role so the repos' RunInTenantTx SET ROLEs into a privileged role
	// for the cross-tenant background writes.
	ctx := database.ContextWithUserRole(context.Background(), "service")

	defn, err := scheduleDefRepo.FindByScheduleType(ctx, ownerStatementScheduleType)
	if err != nil || defn == nil {
		app.Logger.Warn("owner statement provisioner: schedule definition not found; skipping",
			sharedDomain.Field{Key: "schedule_type", Value: ownerStatementScheduleType})
		return nil
	}

	type tenantRow struct{ id, status, ttype string }
	var tenants []tenantRow
	if lErr := database.RunInSystemTx(ctx, app.PilotPgxPool, func(ctx context.Context, tx pgx.Tx) error {
		rows, qErr := tx.Query(ctx, `
			SELECT id::text, status, tenant_type
			FROM tenant.list_tenants_for_workflow_reconciler()`)
		if qErr != nil {
			return qErr
		}
		defer rows.Close()
		for rows.Next() {
			var r tenantRow
			if sErr := rows.Scan(&r.id, &r.status, &r.ttype); sErr != nil {
				return sErr
			}
			tenants = append(tenants, r)
		}
		return rows.Err()
	}); lErr != nil {
		app.Logger.Error("owner statement provisioner: tenant enumeration failed",
			sharedDomain.Field{Key: "error", Value: lErr.Error()})
		return nil // best-effort; next startup retries
	}

	created, existed, skipped := 0, 0, 0
	for _, t := range tenants {
		if t.ttype != "agency" {
			skipped++
			continue
		}
		if _, ok := provisionAgencyStatuses[t.status]; !ok {
			skipped++
			continue
		}
		tenantID, pErr := sharedDomain.ParseID(t.id)
		if pErr != nil {
			skipped++
			continue
		}

		exists, exErr := tenantScheduleRepo.ExistsByTenantAndDefinition(ctx, tenantID, defn.ID)
		if exErr != nil {
			app.Logger.Warn("owner statement provisioner: existence check failed; skipping tenant",
				sharedDomain.Field{Key: "tenant_id", Value: t.id},
				sharedDomain.Field{Key: "error", Value: exErr.Error()})
			skipped++
			continue
		}
		if exists {
			existed++ // preserve any UI-edited schedule
			continue
		}

		// Cron: knob (absolute day) as the default; fall back to the definition
		// default for relative/invalid knob values.
		cron := defn.DefaultCronExpression
		if knob != nil {
			if sched, kErr := knob.GetOwnerGenerationSchedule(ctx, tenantID); kErr == nil {
				if c, ok := sched.ToCron(); ok {
					cron = c
				}
			}
		}

		if _, cErr := schedulerSvc.CreateSchedule(ctx, schedsvc.CreateScheduleRequest{
			TenantID:       tenantID,
			DefinitionID:   defn.ID,
			Name:           "Monthly Owner Statements",
			Description:    "Auto-provisioned from the owner generation-schedule knob (editable in Échéanciers).",
			CronExpression: cron,
			Timezone:       "UTC",
			OccurrenceType: scheddomain.OccurrenceTypeRecurring,
			CreatedBy:      sharedDomain.MustParseID(sharedDomain.SystemUserID),
			Config:         map[string]interface{}{},
		}); cErr != nil {
			app.Logger.Warn("owner statement provisioner: create failed; skipping tenant",
				sharedDomain.Field{Key: "tenant_id", Value: t.id},
				sharedDomain.Field{Key: "error", Value: cErr.Error()})
			skipped++
			continue
		}
		created++
	}

	app.Logger.Info(fmt.Sprintf("owner statement schedules provisioned: created=%d existed=%d skipped=%d", created, existed, skipped))
	return nil
}
