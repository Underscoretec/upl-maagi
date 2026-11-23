package modules

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	userServices "maagi/internal/modules/user/application/services"
	userRepos "maagi/internal/modules/user/infrastructure/repositories"
	"maagi/internal/shared/domain"
)

// role_permissions_self_heal.go — repairs agencies whose roles were provisioned
// without permissions (the attach bug fixed in RoleTemplateService.ProvisionRoles:
// the attaches ran outside the provisioning transaction and all failed). Runs
// once at startup: for each active, non-system agency where none of its roles
// has a permission, it re-runs the same provisioning, which only inserts what
// is missing. A no-op once every agency is healthy.

// agencyRolesTemplate is the role template every agency is provisioned from
// (configs/roles/real-estate-<plan>.yaml).
const agencyRolesTemplate = "real-estate"

func healRolesWithoutPermissions(ctx context.Context, superPool, pool *pgxpool.Pool, roles *userServices.RoleTemplateService, logger domain.Logger) {
	if superPool == nil || pool == nil || roles == nil {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()

	rows, err := superPool.Query(ctx, `
		SELECT o.id::text, o.name, o.plan_code
		FROM tenant.organizations o
		WHERE o.deleted_at IS NULL AND NOT o.is_system_tenant
		  AND EXISTS (SELECT 1 FROM identity.roles r WHERE r.tenant_id = o.id)
		  AND NOT EXISTS (SELECT 1 FROM identity.roles r
		                  JOIN identity.role_permissions rp ON rp.role_id = r.id
		                  WHERE r.tenant_id = o.id)`)
	if err != nil {
		logger.Error("Role permission self-heal: could not list agencies", domain.Field{Key: "error", Value: err.Error()})
		return
	}
	type agency struct{ id, name, plan string }
	var broken []agency
	for rows.Next() {
		var a agency
		if err := rows.Scan(&a.id, &a.name, &a.plan); err == nil {
			broken = append(broken, a)
		}
	}
	rows.Close()

	runner := userRepos.NewBackgroundRLSRunner(pool)
	for _, a := range broken {
		tenantID, err := domain.ParseID(a.id)
		if err != nil {
			continue
		}
		err = runner.RunInBackgroundRLS(ctx, a.id, func(rlsCtx context.Context) error {
			return roles.ProvisionRoles(rlsCtx, tenantID, agencyRolesTemplate, a.plan)
		})
		if err != nil {
			logger.Error("Role permission self-heal: agency not repaired",
				domain.Field{Key: "tenant_id", Value: a.id}, domain.Field{Key: "agency", Value: a.name},
				domain.Field{Key: "error", Value: err.Error()})
			continue
		}
		logger.Warn("Role permission self-heal: agency roles had no permissions; permissions restored",
			domain.Field{Key: "tenant_id", Value: a.id}, domain.Field{Key: "agency", Value: a.name},
			domain.Field{Key: "plan", Value: a.plan})
	}
}
