package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	tenantInterfaces "maagi/internal/modules/tenant/application/interfaces"
	tenantDomain "maagi/internal/modules/tenant/domain"
	tenantsqlc "maagi/internal/modules/tenant/infrastructure/sqlc"
	tenantdb "maagi/internal/modules/tenant/infrastructure/sqlc/gen"
	"maagi/internal/shared/customizations"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	sharedInfraRepos "maagi/internal/shared/infrastructure/repositories"
	"maagi/internal/shared/scheduling"
)

// tenant_repository.go — sqlc/pgx implementation of the tenant module's
// TenantRepository (plus the two concrete settings mutators the settings
// handler needs and the ResetTenantData purge). It replaces the retired GORM
// repository. RLS is carried exactly as before: reads/writes run under the
// request's ambient tenant/role GUCs via inCtxRLSTx, or a tenant-scoped tx for
// methods that take an explicit tenant id. See helpers_sqlc.go.
//
// Soft-delete parity: the domain Tenant carries a gorm.DeletedAt field and the
// GORM model auto-filtered deleted_at IS NULL on every read; the sqlc queries
// reproduce that filter, and Delete performs a soft delete (UPDATE deleted_at),
// matching GORM's behaviour for a model with a DeletedAt field.

// SqlcTenantRepository implements tenantDomain.TenantRepository over a pgx pool.
type SqlcTenantRepository struct {
	pool *pgxpool.Pool
	// l2Store gates the CFG.3 L2 kv store. When true, getSettings reads the tenant's
	// config.tenant_settings overrides as the SOLE source (the organizations.settings
	// blob was dropped in CFG.5c+3c), and FindByID/FindByDomain hydrate the aggregate's
	// Settings from it. Default OFF so a store-less repo (e.g. auth's read-only repo)
	// stays cheap; bootstrap flips it ON via NewSqlcTenantRepositoryWithL2Store.
	l2Store bool
	// l2Writer is the L2 kv store write port — every tenant-settings write (the generic
	// PATCH /config, the typed composite endpoints, the legacy per-field updaters, and
	// the Create/Update aggregate sync) goes through it (CFG.5c+3c: store-only, the blob
	// is gone). nil → mutations are rejected (a store-less repo is read-only).
	l2Writer customizations.TenantConfigWriter
	// l2Reader reads the store — the overlay source for getSettings and the diff base for
	// the Create/Update settings sync. nil when the store is disabled.
	l2Reader customizations.TenantConfigReader
	// l2VersionStore exposes the L2 version history/rollback (CFG.5b) that
	// ListSettingsVersions / RollbackSettings repoint onto after the legacy
	// tenant.tenant_settings_versions table was dropped (CFG.5c). nil when disabled.
	l2VersionStore *sharedInfraRepos.PostgresTenantConfigStore
}

// NewSqlcTenantRepository creates a new sqlc/pgx tenant repository (L2 store OFF —
// read-only for settings; used by auth's tenant reads and unit tests).
func NewSqlcTenantRepository(pool *pgxpool.Pool) *SqlcTenantRepository {
	return &SqlcTenantRepository{pool: pool}
}

// Compile-time assurance the sqlc repo still satisfies the domain interface.
var _ tenantDomain.TenantRepository = (*SqlcTenantRepository)(nil)

// Create inserts a new tenant.
func (r *SqlcTenantRepository) Create(ctx context.Context, tenant *tenantDomain.Tenant) error {
	now := time.Now().UTC()
	if tenant.CreatedAt.IsZero() {
		tenant.CreatedAt = now
	}
	if tenant.UpdatedAt.IsZero() {
		tenant.UpdatedAt = now
	}
	err := inCtxRLSTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		return tenantsqlc.NewQuerier(tx).InsertTenant(ctx, tenantInsertParams(tenant))
	})
	if err != nil {
		return fmt.Errorf("failed to create tenant: %w", err)
	}
	// CFG.5c+3c: the organizations.settings blob is gone — decompose the new tenant's
	// seed settings (plan features, currency, etc.) into the config.tenant_settings store
	// so resolvers/readers see them. Enlists in the ambient tenant tx (atomic with insert).
	if err := r.syncSettingsToStore(ctx, tenant.ID, tenant.Settings); err != nil {
		return fmt.Errorf("failed to persist tenant settings: %w", err)
	}
	return nil
}

// Update saves an existing tenant (full-row update, matching GORM Save).
func (r *SqlcTenantRepository) Update(ctx context.Context, tenant *tenantDomain.Tenant) error {
	tenant.UpdatedAt = time.Now().UTC()
	err := inCtxRLSTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		return tenantsqlc.NewQuerier(tx).UpdateTenant(ctx, tenantUpdateParams(tenant))
	})
	if err != nil {
		return fmt.Errorf("failed to update tenant: %w", err)
	}
	// CFG.5c+3c: the blob is gone — sync the aggregate's settings into the store so a
	// load-modify-save (onboarding features/regulatory profile, PATCH /tenants settings)
	// persists. Set-only + diff-guarded (no version when unchanged); a zero-settings
	// aggregate is a no-op so a non-settings Update never clears the store (targeted
	// clears go through the per-field updaters / PATCH /config).
	if err := r.syncSettingsToStore(ctx, tenant.ID, tenant.Settings); err != nil {
		return fmt.Errorf("failed to persist tenant settings: %w", err)
	}
	return nil
}

// FindByID finds a tenant by ID; returns (nil, nil) when not found (matching
// the GORM ErrRecordNotFound → nil behaviour).
func (r *SqlcTenantRepository) FindByID(ctx context.Context, id domain.ID) (*tenantDomain.Tenant, error) {
	var out *tenantDomain.Tenant
	err := inCtxRLSTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		row, err := tenantsqlc.NewQuerier(tx).GetTenantByID(ctx, idToPgUUID(id))
		if err != nil {
			return err
		}
		t, mErr := tenantRowToDomain(row)
		out = t
		return mErr
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to find tenant by ID: %w", err)
	}
	if err := r.hydrateSettings(ctx, out); err != nil {
		return nil, err
	}
	return out, nil
}

// FindByDomain finds a tenant by domain; returns (nil, nil) when not found.
func (r *SqlcTenantRepository) FindByDomain(ctx context.Context, dom string) (*tenantDomain.Tenant, error) {
	var out *tenantDomain.Tenant
	err := inCtxRLSTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		row, err := tenantsqlc.NewQuerier(tx).GetTenantByDomain(ctx, pgText(dom))
		if err != nil {
			return err
		}
		t, mErr := tenantRowToDomain(row)
		out = t
		return mErr
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to find tenant by domain: %w", err)
	}
	if err := r.hydrateSettings(ctx, out); err != nil {
		return nil, err
	}
	return out, nil
}

// hydrateSettings fills the aggregate's Settings from the config.tenant_settings store
// (CFG.5c+3c: the organizations.settings blob was dropped, so the single-tenant reads
// source Settings from the L2 overlay). No-op when the store is disabled (a store-less
// repo leaves Settings zero) or the tenant is nil. MaxUsers is NOT an L2 override — it is
// plan-derived (the chosen plan's quota, authoritative via the EntitlementService); it is
// surfaced here from the subscription hint so the GET-tenant DTO contract is preserved.
func (r *SqlcTenantRepository) hydrateSettings(ctx context.Context, t *tenantDomain.Tenant) error {
	if t == nil || !r.l2Store {
		return nil
	}
	settings, err := r.getSettings(ctx, t.ID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		return fmt.Errorf("failed to hydrate settings for tenant %s: %w", t.ID, err)
	}
	settings.MaxUsers = t.Subscription.MaxUsers // display-only plan hint (not an L2 override)
	t.Settings = settings
	return nil
}

// Delete soft-deletes a tenant by ID (UPDATE deleted_at), matching the GORM
// gorm.DeletedAt behaviour.
func (r *SqlcTenantRepository) Delete(ctx context.Context, id domain.ID) error {
	var affected int64
	err := inCtxRLSTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		n, e := tenantsqlc.NewQuerier(tx).SoftDeleteTenant(ctx, idToPgUUID(id))
		affected = n
		return e
	})
	if err != nil {
		return fmt.Errorf("failed to delete tenant: %w", err)
	}
	if affected == 0 {
		return domain.NewNotFoundError("tenant", "tenant not found")
	}
	return nil
}

// FindAll finds all tenants with pagination.
func (r *SqlcTenantRepository) FindAll(ctx context.Context, limit, offset int) ([]*tenantDomain.Tenant, int64, error) {
	var tenants []*tenantDomain.Tenant
	var total int64
	err := inCtxRLSTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		q := tenantsqlc.NewQuerier(tx)
		count, err := q.CountTenants(ctx)
		if err != nil {
			return err
		}
		total = count
		rows, err := q.ListTenants(ctx, tenantdb.ListTenantsParams{Limit: int32(limit), Offset: int32(offset)})
		if err != nil {
			return err
		}
		tenants, err = tenantRowsToDomain(rows)
		return err
	})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to find tenants: %w", err)
	}
	return tenants, total, nil
}

// FindByStatus finds tenants by status with pagination.
func (r *SqlcTenantRepository) FindByStatus(ctx context.Context, status tenantDomain.TenantStatus, limit, offset int) ([]*tenantDomain.Tenant, int64, error) {
	var tenants []*tenantDomain.Tenant
	var total int64
	err := inCtxRLSTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		q := tenantsqlc.NewQuerier(tx)
		count, err := q.CountTenantsByStatus(ctx, pgText(string(status)))
		if err != nil {
			return err
		}
		total = count
		rows, err := q.ListTenantsByStatusPaged(ctx, tenantdb.ListTenantsByStatusPagedParams{
			Status: pgText(string(status)),
			Limit:  int32(limit),
			Offset: int32(offset),
		})
		if err != nil {
			return err
		}
		tenants, err = tenantRowsToDomain(rows)
		return err
	})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to find tenants by status: %w", err)
	}
	return tenants, total, nil
}

// FindActive finds all active tenants.
func (r *SqlcTenantRepository) FindActive(ctx context.Context) ([]*tenantDomain.Tenant, error) {
	var tenants []*tenantDomain.Tenant
	err := inCtxRLSTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		rows, err := tenantsqlc.NewQuerier(tx).ListTenantsByStatus(ctx, pgText(string(tenantDomain.TenantStatusActive)))
		if err != nil {
			return err
		}
		tenants, err = tenantRowsToDomain(rows)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("failed to find active tenants: %w", err)
	}
	return tenants, nil
}

// FindByOnboardingStage finds tenants by onboarding stage.
func (r *SqlcTenantRepository) FindByOnboardingStage(ctx context.Context, stage tenantDomain.OnboardingStage) ([]*tenantDomain.Tenant, error) {
	var tenants []*tenantDomain.Tenant
	err := inCtxRLSTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		rows, err := tenantsqlc.NewQuerier(tx).ListTenantsByOnboardingStage(ctx, string(stage))
		if err != nil {
			return err
		}
		tenants, err = tenantRowsToDomain(rows)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("failed to find tenants by onboarding stage: %w", err)
	}
	return tenants, nil
}

// SearchTenants searches for tenants by name or domain.
func (r *SqlcTenantRepository) SearchTenants(ctx context.Context, query string, limit, offset int) ([]*tenantDomain.Tenant, int64, error) {
	var tenants []*tenantDomain.Tenant
	var total int64
	like := "%" + strings.ToLower(query) + "%"
	err := inCtxRLSTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		q := tenantsqlc.NewQuerier(tx)
		count, err := q.CountSearchTenants(ctx, like)
		if err != nil {
			return err
		}
		total = count
		rows, err := q.SearchTenants(ctx, tenantdb.SearchTenantsParams{
			Name:   like,
			Limit:  int32(limit),
			Offset: int32(offset),
		})
		if err != nil {
			return err
		}
		tenants, err = tenantRowsToDomain(rows)
		return err
	})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to search tenants: %w", err)
	}
	return tenants, total, nil
}

// ExistsByDomain checks if a tenant exists with the given (non-inactive) domain.
func (r *SqlcTenantRepository) ExistsByDomain(ctx context.Context, dom string) (bool, error) {
	if dom == "" {
		return false, nil
	}
	var count int64
	err := inCtxRLSTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		n, e := tenantsqlc.NewQuerier(tx).CountTenantsByDomainActive(ctx, pgText(dom))
		count = n
		return e
	})
	if err != nil {
		return false, fmt.Errorf("failed to check domain existence: %w", err)
	}
	return count > 0, nil
}

// ExistsByDomainExcludingID checks if a tenant exists with the given domain,
// excluding a specific ID.
func (r *SqlcTenantRepository) ExistsByDomainExcludingID(ctx context.Context, domainName string, excludeID domain.ID) (bool, error) {
	if domainName == "" {
		return false, nil
	}
	var count int64
	err := inCtxRLSTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		n, e := tenantsqlc.NewQuerier(tx).CountTenantsByDomainActiveExcludingID(ctx, tenantdb.CountTenantsByDomainActiveExcludingIDParams{
			Domain: pgText(domainName),
			ID:     idToPgUUID(excludeID),
		})
		count = n
		return e
	})
	if err != nil {
		return false, fmt.Errorf("failed to check domain existence: %w", err)
	}
	return count > 0, nil
}

// CountByStatus counts tenants by status.
func (r *SqlcTenantRepository) CountByStatus(ctx context.Context, status tenantDomain.TenantStatus) (int64, error) {
	var count int64
	err := inCtxRLSTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		n, e := tenantsqlc.NewQuerier(tx).CountTenantsByStatus(ctx, pgText(string(status)))
		count = n
		return e
	})
	if err != nil {
		return 0, fmt.Errorf("failed to count tenants by status: %w", err)
	}
	return count, nil
}

// CountTotal counts total tenants.
func (r *SqlcTenantRepository) CountTotal(ctx context.Context) (int64, error) {
	var count int64
	err := inCtxRLSTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		n, e := tenantsqlc.NewQuerier(tx).CountTenants(ctx)
		count = n
		return e
	})
	if err != nil {
		return 0, fmt.Errorf("failed to count total tenants: %w", err)
	}
	return count, nil
}

// GetOwnerStatementAttributionMode returns the per-tenant attribution mode,
// defaulting to "clearance" when unset or on a missing tenant.
//
// Config reorg axis A1 (reference migration): resolution now routes through the
// generic customizations.Resolve[T] contract instead of a bespoke L0/L2 branch.
//   - L0 Initial = DefaultOwnerStatementAttributionMode ("clearance").
//   - L2 = the tenant's settings.accounting.owner_statement_attribution_mode
//     (a missing tenant or an empty/unset value contributes nil → falls through
//     to L0, preserving the prior behaviour exactly).
//   - L1 (country pack) and L3 (entity) are reserved — add a LayerFunc when a
//     requirement lands; no caller change needed.
//
// Behaviour is identical to the former hand-rolled version (see the parity test).
func (r *SqlcTenantRepository) GetOwnerStatementAttributionMode(ctx context.Context, tenantID domain.ID) (string, error) {
	return customizations.Resolve[string](ctx, customizations.Spec[string]{
		Name:    "statements.owner.attribution_basis",
		Initial: tenantDomain.DefaultOwnerStatementAttributionMode,
		Layers: []customizations.LayerFunc[string]{
			// L2 — tenant override.
			func(ctx context.Context) (*string, error) {
				settings, err := r.getSettings(ctx, tenantID)
				if errors.Is(err, pgx.ErrNoRows) {
					return nil, nil // no tenant row → no opinion → L0 floor
				}
				if err != nil {
					return nil, fmt.Errorf("failed to get owner_statement_attribution_mode for tenant %s: %w", tenantID, err)
				}
				if settings.Accounting.OwnerStatementAttributionMode == "" {
					return nil, nil // unset → no opinion → L0 floor
				}
				m := settings.Accounting.OwnerStatementAttributionMode
				return &m, nil
			},
		},
		Merge: func(_ string, override string) string { return override }, // later non-nil layer wins
	})
}

// UpdateOwnerStatementAttributionMode persists the per-tenant attribution mode.
func (r *SqlcTenantRepository) UpdateOwnerStatementAttributionMode(ctx context.Context, tenantID domain.ID, mode string) error {
	return r.mutateSettings(ctx, tenantID, "statements.owner.attribution_basis", func(s *tenantDomain.TenantSettings) {
		s.Accounting.OwnerStatementAttributionMode = mode
	})
}

// GetRenterGenerationSchedule resolves the tenant's renter invoice/statement
// generation schedule (config reorg axis F).
//   - L0 Initial = DefaultRenterGenerationSchedule (absolute, day 25 — decision D4).
//   - L2 = the tenant's settings.generation.renter_generation_schedule, iff
//     explicitly set (a missing tenant or an unset/zero value contributes nil →
//     L0 floor). The legacy lead_time_days is NOT auto-promoted here (see the
//     design doc's flip-now consequence); it stays a PaymentProfile knob until
//     retired.
//   - L1 (country pack) / L3 (entity) reserved.
func (r *SqlcTenantRepository) GetRenterGenerationSchedule(ctx context.Context, tenantID domain.ID) (scheduling.GenerationSchedule, error) {
	return r.resolveGenerationSchedule(ctx, tenantID, "renter_generation_schedule",
		scheduling.DefaultRenterGenerationSchedule(),
		func(g tenantDomain.GenerationSettings) *scheduling.GenerationSchedule {
			return g.RenterGenerationSchedule
		})
}

// GetOwnerGenerationSchedule resolves the tenant's owner-statement generation
// schedule (config reorg axis F).
//   - L0 Initial = DefaultOwnerGenerationSchedule (absolute, day 28 — decision D2).
//   - L2 = the tenant's settings.generation.owner_generation_schedule, iff
//     explicitly set. The legacy statement_day_of_month is NOT auto-promoted.
//   - L1 / L3 reserved.
func (r *SqlcTenantRepository) GetOwnerGenerationSchedule(ctx context.Context, tenantID domain.ID) (scheduling.GenerationSchedule, error) {
	return r.resolveGenerationSchedule(ctx, tenantID, "owner_generation_schedule",
		scheduling.DefaultOwnerGenerationSchedule(),
		func(g tenantDomain.GenerationSettings) *scheduling.GenerationSchedule {
			return g.OwnerGenerationSchedule
		})
}

// resolveGenerationSchedule is the shared L0+L2 resolution body for the two
// generation-schedule knobs (DRY — both getters differ only in their L0 default
// and which settings field they read).
func (r *SqlcTenantRepository) resolveGenerationSchedule(
	ctx context.Context,
	tenantID domain.ID,
	name string,
	initial scheduling.GenerationSchedule,
	pick func(tenantDomain.GenerationSettings) *scheduling.GenerationSchedule,
) (scheduling.GenerationSchedule, error) {
	return customizations.Resolve[scheduling.GenerationSchedule](ctx, customizations.Spec[scheduling.GenerationSchedule]{
		Name:    name,
		Initial: initial,
		Layers: []customizations.LayerFunc[scheduling.GenerationSchedule]{
			// L2 — explicit tenant override only.
			func(ctx context.Context) (*scheduling.GenerationSchedule, error) {
				settings, err := r.getSettings(ctx, tenantID)
				if errors.Is(err, pgx.ErrNoRows) {
					return nil, nil // no tenant row → L0 floor
				}
				if err != nil {
					return nil, fmt.Errorf("failed to get %s for tenant %s: %w", name, tenantID, err)
				}
				sched := pick(settings.Generation)
				if sched == nil || sched.IsZero() {
					return nil, nil // unset → L0 floor
				}
				v := *sched
				return &v, nil
			},
		},
		Merge: func(_ scheduling.GenerationSchedule, override scheduling.GenerationSchedule) scheduling.GenerationSchedule {
			return override // later non-nil layer wins (cohesive value)
		},
	})
}

// UpdateRenterGenerationSchedule persists (or clears, when sched is nil) the
// tenant's renter generation schedule. A non-nil schedule is validated first.
func (r *SqlcTenantRepository) UpdateRenterGenerationSchedule(ctx context.Context, tenantID domain.ID, sched *scheduling.GenerationSchedule) error {
	if sched != nil {
		if err := sched.Valid(); err != nil {
			return err
		}
	}
	return r.mutateSettings(ctx, tenantID, "renter_generation_schedule", func(s *tenantDomain.TenantSettings) {
		s.Generation.RenterGenerationSchedule = sched
	})
}

// UpdateOwnerGenerationSchedule persists (or clears, when sched is nil) the
// tenant's owner generation schedule. A non-nil schedule is validated first.
func (r *SqlcTenantRepository) UpdateOwnerGenerationSchedule(ctx context.Context, tenantID domain.ID, sched *scheduling.GenerationSchedule) error {
	if sched != nil {
		if err := sched.Valid(); err != nil {
			return err
		}
	}
	return r.mutateSettings(ctx, tenantID, "owner_generation_schedule", func(s *tenantDomain.TenantSettings) {
		s.Generation.OwnerGenerationSchedule = sched
	})
}

// GetPrimaryLanguage resolves the tenant's primary language (config reorg axis A1).
// Precedence mirrors the former direct reads: Localization.PrimaryLanguage, then
// Settings.PrimaryLanguage, then "" — behaviour-neutral. Centralizing it here is the
// single read path callers use instead of poking the struct.
func (r *SqlcTenantRepository) GetPrimaryLanguage(ctx context.Context, tenantID domain.ID) (string, error) {
	return customizations.Resolve[string](ctx, customizations.Spec[string]{
		Name:    "primary_language",
		Initial: "",
		Layers: []customizations.LayerFunc[string]{
			func(ctx context.Context) (*string, error) {
				t, err := r.FindByID(ctx, tenantID)
				if errors.Is(err, pgx.ErrNoRows) {
					return nil, nil
				}
				if err != nil {
					return nil, fmt.Errorf("failed to get primary_language for tenant %s: %w", tenantID, err)
				}
				if t != nil && t.Localization.PrimaryLanguage != "" {
					v := t.Localization.PrimaryLanguage
					return &v, nil
				}
				// Settings (L2) fallback — overlay-aware (CFG.3b-4): an L2-store
				// primary_language wins, so this still resolves once the blob is gone (3c).
				settings, err := r.GetSettings(ctx, tenantID)
				if err != nil {
					return nil, fmt.Errorf("failed to get primary_language for tenant %s: %w", tenantID, err)
				}
				if settings.PrimaryLanguage != "" {
					v := settings.PrimaryLanguage
					return &v, nil
				}
				return nil, nil
			},
		},
		Merge: func(_ string, override string) string { return override },
	})
}

// GetTenantCurrency resolves the tenant's currency (config reorg axis A1).
// Precedence mirrors the former direct read: Settings.Currency, Localization.Currency,
// then "XOF" — behaviour-neutral.
func (r *SqlcTenantRepository) GetTenantCurrency(ctx context.Context, tenantID domain.ID) (string, error) {
	return customizations.Resolve[string](ctx, customizations.Spec[string]{
		Name:    "localization.default_currency",
		Initial: "XOF",
		Layers: []customizations.LayerFunc[string]{
			func(ctx context.Context) (*string, error) {
				// Settings (L2) has priority — overlay-aware (CFG.3b-4): an L2-store
				// currency wins, so this resolves once the blob is gone (3c).
				settings, err := r.GetSettings(ctx, tenantID)
				if err != nil {
					return nil, fmt.Errorf("failed to get currency for tenant %s: %w", tenantID, err)
				}
				if settings.Currency != "" {
					v := settings.Currency
					return &v, nil
				}
				t, err := r.FindByID(ctx, tenantID)
				if errors.Is(err, pgx.ErrNoRows) {
					return nil, nil
				}
				if err != nil {
					return nil, fmt.Errorf("failed to get currency for tenant %s: %w", tenantID, err)
				}
				if t != nil && t.Localization.Currency != "" {
					v := t.Localization.Currency
					return &v, nil
				}
				return nil, nil
			},
		},
		Merge: func(_ string, override string) string { return override },
	})
}

// GetRegulatoryProfile resolves the tenant's regulatory-profile region key
// (config reorg axis A1). Returns "" when unset — behaviour-neutral.
func (r *SqlcTenantRepository) GetRegulatoryProfile(ctx context.Context, tenantID domain.ID) (string, error) {
	return customizations.Resolve[string](ctx, customizations.Spec[string]{
		Name:    "regulatory_profile",
		Initial: "",
		Layers: []customizations.LayerFunc[string]{
			func(ctx context.Context) (*string, error) {
				// Overlay-aware (CFG.3b-4): the L2-store regulatory_profile wins, so this
				// resolves from the store once the blob is gone (3c). Behaviour-neutral
				// now (dual-write keeps blob==store; overlay-off reads the blob).
				settings, err := r.GetSettings(ctx, tenantID)
				if err != nil {
					return nil, fmt.Errorf("failed to get regulatory_profile for tenant %s: %w", tenantID, err)
				}
				if settings.RegulatoryProfile == "" {
					return nil, nil
				}
				v := settings.RegulatoryProfile
				return &v, nil
			},
		},
		Merge: func(_ string, override string) string { return override },
	})
}

// GetRenterPaymentPolicy resolves the effective renter pay-toward-account policy
// (config reorg axis A1). Both default ON (nil pointer → true), and a missing
// tenant resolves to (true, true) — behaviour-neutral with the former direct reads.
func (r *SqlcTenantRepository) GetRenterPaymentPolicy(ctx context.Context, tenantID domain.ID) (allowPartial, allowOverpay bool, err error) {
	// Overlay-aware (CFG.3b-4): the L2-store policy wins, so this resolves from the
	// store once the blob is gone (3c). GetSettings returns the zero value (both nil →
	// true) for a missing tenant, matching the former (true, true) default.
	settings, e := r.GetSettings(ctx, tenantID)
	if e != nil {
		return true, true, fmt.Errorf("failed to get renter_payment policy for tenant %s: %w", tenantID, e)
	}
	return settings.AllowPartialPayments(), settings.AllowOverpayment(), nil
}

// GetCountry returns the tenant's ISO 3166-1 alpha-2 country code, or "" when
// the column has not been populated yet.
func (r *SqlcTenantRepository) GetCountry(ctx context.Context, tenantID domain.ID) (string, error) {
	role := database.UserRoleFromContext(ctx)
	var country string
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), role, func(ctx context.Context, tx pgx.Tx) error {
		c, e := tenantsqlc.NewQuerier(tx).GetTenantCountry(ctx, idToPgUUID(tenantID))
		if e != nil {
			return e
		}
		country = textVal(c)
		return nil
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("failed to get country for tenant %s: %w", tenantID, err)
	}
	return country, nil
}

// GetLeaseDefaults returns the tenant-level LeaseDefaults sub-object.
func (r *SqlcTenantRepository) GetLeaseDefaults(ctx context.Context, tenantID domain.ID) (tenantDomain.LeaseDefaults, error) {
	settings, err := r.getSettings(ctx, tenantID)
	if errors.Is(err, pgx.ErrNoRows) {
		return tenantDomain.LeaseDefaults{}, nil
	}
	if err != nil {
		return tenantDomain.LeaseDefaults{}, fmt.Errorf("failed to get lease_defaults for tenant %s: %w", tenantID, err)
	}
	return settings.LeaseDefaults, nil
}

// UpdateLeaseDefaults persists the tenant-level LeaseDefaults sub-object.
func (r *SqlcTenantRepository) UpdateLeaseDefaults(ctx context.Context, tenantID domain.ID, defaults tenantDomain.LeaseDefaults) error {
	return r.mutateSettings(ctx, tenantID, "lease_defaults", func(s *tenantDomain.TenantSettings) {
		s.LeaseDefaults = defaults
	})
}

// GetRenterDocumentCulture returns the tenant's L2 override for the renter
// document-culture knob (Gap B — notice_first | invoice_first), or ""
// (no error) when the tenant has no explicit override. Mirrors
// GetLeaseDefaults. Not part of the broad domain.TenantRepository interface
// (and so doesn't touch any of its mocks) — RenterDocumentCultureResolver
// consumes this concrete method directly via its own narrow local port,
// mirroring LeaseDefaultsReader / countryPackTaxLineReader.
func (r *SqlcTenantRepository) GetRenterDocumentCulture(ctx context.Context, tenantID domain.ID) (customizations.RenterDocumentCulture, error) {
	settings, err := r.getSettings(ctx, tenantID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("failed to get renter_document_culture for tenant %s: %w", tenantID, err)
	}
	return settings.RenterDocumentCulture, nil
}

// Move-in/move-out L2 config accessors (inspection template + charge schedule /
// barème) live in tenant_repository_move_config.go.

// UpdateTemporalEnabled flips the Temporal.io pilot kill switch for the tenant.
// CFG.3c-prep: dual-writes the blob + config.tenant_settings["workflows.temporal.enabled"].
// suppressEcho=true — the L0 floor is the registry default (true), so an explicit true re-inherits
// (no store row) and only an opt-out (false) is persisted; the COALESCE overlay reader resolves it
// after the blob drop (3c).
func (r *SqlcTenantRepository) UpdateTemporalEnabled(ctx context.Context, tenantID domain.ID, enabled bool) error {
	return r.mutateAndDualWriteComposite(ctx, tenantID, "temporal_enabled", "workflows.temporal.enabled", enabled, true)
}

// UpdatePaymentMethodCatalog writes the tenant's L2 payment-method-catalog override.
func (r *SqlcTenantRepository) UpdatePaymentMethodCatalog(ctx context.Context, tenantID domain.ID, catalog []customizations.PaymentMethodDef) error {
	// CFG.3 composite #4: dual-write blob + config.tenant_settings["payments.methods.available"].
	// suppressEcho=false — an empty override is stored; the resolver treats it as inherit
	// (l2FromTenantOverride skips len 0), so it resolves at the window and after the blob drop (3c).
	return r.mutateAndDualWriteComposite(ctx, tenantID, "payment_method_catalog", "payments.methods.available", catalog, false)
}

// UpdateRenterPaymentPolicy writes the tenant's renter pay-toward-account policy
// override (allow_partial_payments / allow_overpayment). Both default ON; the
// agency opts out by setting a flag false.
func (r *SqlcTenantRepository) UpdateRenterPaymentPolicy(ctx context.Context, tenantID domain.ID, policy tenantDomain.RenterPaymentPolicy) error {
	return r.mutateSettings(ctx, tenantID, "renter_payment", func(s *tenantDomain.TenantSettings) {
		s.RenterPayment = policy
	})
}

// ExistsBySlug reports whether a (non-soft-deleted) tenant already uses slug.
// Used by the registration validation service; runs under the ambient RLS
// posture via inCtxRLSTx, matching the retired GORM app.DB read.
func (r *SqlcTenantRepository) ExistsBySlug(ctx context.Context, slug string) (bool, error) {
	var count int64
	err := inCtxRLSTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		n, e := tenantsqlc.NewQuerier(tx).CountTenantsBySlug(ctx, slug)
		count = n
		return e
	})
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// GetStatusByID returns a tenant's status, scoped by setting the tenant GUC to
// the requested id so tenant_isolation resolves it without platform-admin role —
// the pgx equivalent of the retired middleware SuperDB pluck. Returns "" (no
// error) when the tenant does not exist, matching the GORM Pluck behaviour.
func (r *SqlcTenantRepository) GetStatusByID(ctx context.Context, tenantID string) (string, error) {
	if tenantID == "" {
		return "", nil
	}
	id, err := domain.ParseID(tenantID)
	if err != nil {
		return "", err
	}
	var status string
	err = database.RunInTenantTx(ctx, r.pool, tenantID, "", func(ctx context.Context, tx pgx.Tx) error {
		s, e := tenantsqlc.NewQuerier(tx).GetTenantStatusByID(ctx, idToPgUUID(id))
		if e != nil {
			return e
		}
		status = textVal(s)
		return nil
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return status, nil
}

// GetNameByID returns a tenant's name, scoped by setting the tenant GUC to the
// requested id so tenant_isolation resolves it without platform-admin role — the
// pgx replacement for the login-time SuperDB name pluck (login runs before any
// tenant context is set). Returns "" (no error) when the tenant does not exist,
// matching the retired GORM Pluck behaviour.
func (r *SqlcTenantRepository) GetNameByID(ctx context.Context, tenantID string) (string, error) {
	if tenantID == "" {
		return "", nil
	}
	id, err := domain.ParseID(tenantID)
	if err != nil {
		return "", err
	}
	var name string
	err = database.RunInTenantTx(ctx, r.pool, tenantID, "", func(ctx context.Context, tx pgx.Tx) error {
		n, e := tenantsqlc.NewQuerier(tx).GetTenantNameByID(ctx, idToPgUUID(id))
		if e != nil {
			return e
		}
		name = n
		return nil
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return name, nil
}

// DeleteTenantUsers deletes the identity.users rows for a tenant,
// enlisting in the caller's ambient tx (via ctx) so it is atomic with the
// tenant soft-delete. Returns the number of rows deleted.
func (r *SqlcTenantRepository) DeleteTenantUsers(ctx context.Context, tenantID string) (int64, error) {
	exec := database.PgxExecutorFromContext(ctx, r.pool)
	tag, err := exec.Exec(ctx, "DELETE FROM identity.users WHERE tenant_id = $1", tenantID)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

// ResetTenantData deletes all rows belonging to tenantID across the supplied
// tables (children-before-parents order) inside a single tenant-scoped tx, with
// per-table SAVEPOINT isolation so a missing table or missing tenant_id column
// is skipped rather than aborting the purge. It returns the per-table deleted
// row counts. A zero-rows result while a sentinel table still holds data is a
// fatal error (the RLS context regressed) — the tx rolls back.
func (r *SqlcTenantRepository) ResetTenantData(ctx context.Context, tenantID string, tables []tenantInterfaces.ResetTable) (map[string]int64, error) {
	rowsDeleted := make(map[string]int64)
	// system_admin role + the target tenant GUC reproduce the RLS context the
	// old raw-sql path set explicitly, so every cross-schema DELETE sees the
	// correct tenant.
	err := database.RunInTenantTx(ctx, r.pool, tenantID, "system_admin", func(ctx context.Context, tx pgx.Tx) error {
		for i, t := range tables {
			key := t.Schema + "." + t.Table
			sp := fmt.Sprintf("sp_reset_%d", i)
			ident := pgx.Identifier{t.Schema, t.Table}.Sanitize()

			if _, err := tx.Exec(ctx, "SAVEPOINT "+sp); err != nil {
				return fmt.Errorf("SAVEPOINT %s: %w", sp, err)
			}
			stmt := "DELETE FROM " + ident + " WHERE tenant_id = $1"
			if t.KeepWhere != "" {
				stmt += " AND NOT (" + t.KeepWhere + ")"
			}
			tag, execErr := tx.Exec(ctx, stmt, tenantID)
			if execErr != nil {
				if _, rbErr := tx.Exec(ctx, "ROLLBACK TO SAVEPOINT "+sp); rbErr != nil {
					return fmt.Errorf("rollback to %s after error on %s: %w", sp, key, rbErr)
				}
				continue
			}
			if _, err := tx.Exec(ctx, "RELEASE SAVEPOINT "+sp); err != nil {
				return fmt.Errorf("RELEASE SAVEPOINT %s: %w", sp, err)
			}
			if n := tag.RowsAffected(); n > 0 {
				rowsDeleted[key] = n
			}
		}

		// Sentinel guard: if nothing was deleted but the tenant provably has
		// data, the RLS context is broken — fail loudly and roll back.
		if len(rowsDeleted) == 0 {
			var sentinelCount int
			if err := tx.QueryRow(ctx,
				"SELECT COUNT(*) FROM financial.ledger_entries WHERE tenant_id = $1", tenantID,
			).Scan(&sentinelCount); err == nil && sentinelCount > 0 {
				return fmt.Errorf("purge_no_rows_affected: reset executed but zero rows deleted while tenant has existing data — RLS context may be broken")
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return rowsDeleted, nil
}

// --- mapping ----------------------------------------------------------------

func tenantInsertParams(t *tenantDomain.Tenant) tenantdb.InsertTenantParams {
	return tenantdb.InsertTenantParams{
		ID:              idToPgUUID(t.ID),
		TenantID:        idToPgUUID(t.TenantID),
		Name:            t.Name,
		Slug:            t.Slug,
		Domain:          pgTextFromPtr(t.Domain),
		Country:         pgTextFromPtr(t.Country),
		AgencyType:      pgText(string(t.AgencyType)),
		AdminUserID:     idPtrToPgUUID(t.AdminUserID),
		Status:          pgText(string(t.Status)),
		Subscription:    mustJSONB(t.Subscription),
		OnboardingState: mustJSONB(t.OnboardingState),
		CompanyInfo:     mustJSONB(t.CompanyInfo),
		BillingInfo:     mustJSONB(t.BillingInfo),
		PaymentMethods:  mustJSONB(t.PaymentMethods),
		Localization:    mustJSONB(t.Localization),
		Branding:        brandingJSONB(t.Branding),
		Integrations:    mustJSONB(t.Integrations),
		PlanCode:        planCodeOrDefault(t.Subscription.PlanID),
		CreatedAt:       pgTimestamptz(t.CreatedAt),
		UpdatedAt:       pgTimestamptz(t.UpdatedAt),
		CreatedBy:       idToPgUUID(t.CreatedBy),
		UpdatedBy:       idToPgUUID(t.UpdatedBy),
		DeletedAt:       deletedAtToTz(t.DeletedAt),
	}
}

// planCodeOrDefault maps a tenant's subscription plan id to the organizations
// plan_code column, defaulting to the starter plan when unset. This keeps the
// tenant's EntitlementService plan binding (config.plans) in sync with its
// subscription instead of silently falling back to the column DEFAULT.
func planCodeOrDefault(planID string) string {
	if planID == "" {
		return string(tenantDomain.SubscriptionPlanStarter)
	}
	return planID
}

func tenantUpdateParams(t *tenantDomain.Tenant) tenantdb.UpdateTenantParams {
	return tenantdb.UpdateTenantParams{
		ID:              idToPgUUID(t.ID),
		Name:            t.Name,
		Slug:            t.Slug,
		Domain:          pgTextFromPtr(t.Domain),
		Country:         pgTextFromPtr(t.Country),
		AgencyType:      pgText(string(t.AgencyType)),
		AdminUserID:     idPtrToPgUUID(t.AdminUserID),
		Status:          pgText(string(t.Status)),
		Subscription:    mustJSONB(t.Subscription),
		OnboardingState: mustJSONB(t.OnboardingState),
		CompanyInfo:     mustJSONB(t.CompanyInfo),
		BillingInfo:     mustJSONB(t.BillingInfo),
		PaymentMethods:  mustJSONB(t.PaymentMethods),
		Localization:    mustJSONB(t.Localization),
		Branding:        brandingJSONB(t.Branding),
		Integrations:    mustJSONB(t.Integrations),
		PlanCode:        planCodeOrDefault(t.Subscription.PlanID),
		UpdatedAt:       pgTimestamptz(t.UpdatedAt),
		UpdatedBy:       idToPgUUID(t.UpdatedBy),
		DeletedAt:       deletedAtToTz(t.DeletedAt),
	}
}

func tenantRowsToDomain(rows []tenantdb.TenantOrganization) ([]*tenantDomain.Tenant, error) {
	out := make([]*tenantDomain.Tenant, 0, len(rows))
	for i := range rows {
		t, err := tenantRowToDomain(rows[i])
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, nil
}

func tenantRowToDomain(row tenantdb.TenantOrganization) (*tenantDomain.Tenant, error) {
	t := &tenantDomain.Tenant{
		Name:        row.Name,
		Slug:        row.Slug,
		Domain:      textPtr(row.Domain),
		Country:     textPtr(row.Country),
		AgencyType:  tenantDomain.AgencyType(textVal(row.AgencyType)),
		AdminUserID: pgUUIDToIDPtr(row.AdminUserID),
		Status:      tenantDomain.TenantStatus(textVal(row.Status)),
		DeletedAt:   deletedAtFromTz(row.DeletedAt),
	}
	t.ID = pgUUIDToID(row.ID)
	t.TenantID = pgUUIDToID(row.TenantID)
	t.CreatedBy = pgUUIDToID(row.CreatedBy)
	t.UpdatedBy = pgUUIDToID(row.UpdatedBy)
	t.CreatedAt = tstzToTime(row.CreatedAt)
	t.UpdatedAt = tstzToTime(row.UpdatedAt)

	if err := unmarshalJSONB(row.Subscription, &t.Subscription); err != nil {
		return nil, err
	}
	if err := unmarshalJSONB(row.OnboardingState, &t.OnboardingState); err != nil {
		return nil, err
	}
	// CFG.5c+3c: organizations.settings is dropped — the aggregate's Settings is hydrated
	// from the config.tenant_settings store by hydrateSettings (single-tenant reads), not
	// from the row.
	if err := unmarshalJSONB(row.CompanyInfo, &t.CompanyInfo); err != nil {
		return nil, err
	}
	if err := unmarshalJSONB(row.BillingInfo, &t.BillingInfo); err != nil {
		return nil, err
	}
	if err := unmarshalJSONB(row.PaymentMethods, &t.PaymentMethods); err != nil {
		return nil, err
	}
	if err := unmarshalJSONB(row.Localization, &t.Localization); err != nil {
		return nil, err
	}
	if err := unmarshalJSONB(row.Integrations, &t.Integrations); err != nil {
		return nil, err
	}
	if len(row.Branding) > 0 && string(row.Branding) != "null" {
		var b tenantDomain.Branding
		if err := json.Unmarshal(row.Branding, &b); err != nil {
			return nil, err
		}
		t.Branding = &b
	}
	return t, nil
}

// mustJSONB marshals a JSONB-backed value, returning an empty JSON object on the
// (practically impossible) marshal error so the NOT-NULL-shaped columns never
// receive a NULL — matching GORM's Value() behaviour for struct/slice fields.
func mustJSONB(v interface{}) []byte {
	b, err := json.Marshal(v)
	if err != nil {
		return []byte("{}")
	}
	return b
}

// brandingJSONB marshals the nullable *Branding field: a nil pointer maps to
// SQL NULL, matching the GORM `type:jsonb` pointer semantics.
func brandingJSONB(b *tenantDomain.Branding) []byte {
	if b == nil {
		return nil
	}
	out, err := json.Marshal(b)
	if err != nil {
		return nil
	}
	return out
}

// unmarshalJSONB decodes a JSONB column into dst; NULL/empty is a no-op (leaving
// the zero value), matching GORM's Scan(nil).
func unmarshalJSONB(raw []byte, dst interface{}) error {
	if len(raw) == 0 || string(raw) == "null" {
		return nil
	}
	return json.Unmarshal(raw, dst)
}
