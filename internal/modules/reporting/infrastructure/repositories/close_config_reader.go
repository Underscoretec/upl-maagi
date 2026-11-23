package repositories

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	reportingServices "maagi/internal/modules/reporting/application/services"
	sharedDomain "maagi/internal/shared/domain"
	sharedInfraRepos "maagi/internal/shared/infrastructure/repositories"
)

// close_config_reader.go — Financial Control Center, Fix 3 per-agency
// month-end-close override reader (reportingServices.CloseConfigReader).
// CFG.5c+3c: reads the tenant's L2 override (config.tenant_settings
// ["accounting.period_close.policy"], {enabled, task_keys}) through the canonical
// store port, TTL-cached (15s) — the organizations.settings blob was dropped, so the
// store is the sole source.
//
// Reporting-owned: this depends only on the SHARED config store (not the tenant
// module) — the same reasoning control_center_month_end_close.go gives for
// PeriodCloseStore being wired in reporting_routes.go rather than the tenant module.

// rawCloseConfig mirrors tenantDomain.ControlCenterCloseConfig's JSON shape
// without importing the tenant module's domain package — a LOCAL DTO.
type rawCloseConfig struct {
	Enabled  *bool    `json:"enabled"`
	TaskKeys []string `json:"task_keys"`
}

type closeConfigCacheEntry struct {
	value reportingServices.ControlCenterCloseConfig
	at    time.Time
}

// PgxCloseConfigReader implements reportingServices.CloseConfigReader.
type PgxCloseConfigReader struct {
	store *sharedInfraRepos.PostgresTenantConfigStore
	mu    sync.RWMutex
	cache map[string]closeConfigCacheEntry
	ttl   time.Duration
}

// NewPgxCloseConfigReader builds the reader over the RLS-fenced pool.
func NewPgxCloseConfigReader(pool *pgxpool.Pool) *PgxCloseConfigReader {
	return &PgxCloseConfigReader{
		store: sharedInfraRepos.NewPostgresTenantConfigStore(pool),
		cache: make(map[string]closeConfigCacheEntry),
		ttl:   15 * time.Second,
	}
}

// GetCloseConfig reads the tenant's L2 "accounting.period_close.policy" override and
// resolves it to the default-applied ControlCenterCloseConfig: enabled defaults true,
// TaskKeys defaults empty ("all standard tasks") when the key is absent/null.
func (r *PgxCloseConfigReader) GetCloseConfig(ctx context.Context, tenantID sharedDomain.ID) (reportingServices.ControlCenterCloseConfig, error) {
	key := tenantID.String()

	r.mu.RLock()
	if e, ok := r.cache[key]; ok && time.Since(e.at) < r.ttl {
		r.mu.RUnlock()
		return e.value, nil
	}
	r.mu.RUnlock()

	result := reportingServices.ControlCenterCloseConfig{Enabled: true}
	ov, err := r.store.GetTenantOverrides(ctx, tenantID)
	if err != nil {
		return reportingServices.ControlCenterCloseConfig{}, err
	}
	if raw, ok := ov.Get("accounting.period_close.policy"); ok && len(raw) > 0 {
		var cfg rawCloseConfig
		if jsonErr := json.Unmarshal(raw, &cfg); jsonErr != nil {
			return reportingServices.ControlCenterCloseConfig{}, jsonErr
		}
		if cfg.Enabled != nil {
			result.Enabled = *cfg.Enabled
		}
		result.TaskKeys = cfg.TaskKeys
	}

	r.mu.Lock()
	r.cache[key] = closeConfigCacheEntry{value: result, at: time.Now()}
	r.mu.Unlock()
	return result, nil
}
