package modules

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/shared/domain"
	sharedInfraRepos "maagi/internal/shared/infrastructure/repositories"
)

// disbursement_gate_flag_provider.go — F2b-A per-org override reader for the
// owner-disbursement clearance gate, implementing
// financialServices.TenantGateFlagReader. A TTL-cached read of the tenant's L2
// override (config.tenant_settings["disbursements.require_funds_clearance"])
// through the canonical store port — tri-state (*bool), since this gate defaults
// OFF, not ON. CFG.5c+3c: the organizations.settings blob was dropped, so the store
// is the sole source. The nil/tri-state contract is preserved — when the key is
// absent the value is nil ("no override"), so
// DisbursementService.effectiveClearanceGateEnabled falls back to the global flag.
// (An explicit false IS a stored override — the write path never echo-suppresses
// this key, since its L0 floor is the env flag, not false.)

const disbursementGateKey = "disbursements.require_funds_clearance"

// disbursementGateCacheEntry caches the resolved tri-state value (which may
// itself be nil, meaning "no override") alongside the time it was read.
type disbursementGateCacheEntry struct {
	value *bool
	at    time.Time
}

type disbursementGateFlagProvider struct {
	store *sharedInfraRepos.PostgresTenantConfigStore
	mu    sync.RWMutex
	cache map[string]disbursementGateCacheEntry
	ttl   time.Duration
}

func newDisbursementGateFlagProvider(pool *pgxpool.Pool) *disbursementGateFlagProvider {
	return &disbursementGateFlagProvider{
		store: sharedInfraRepos.NewPostgresTenantConfigStore(pool),
		cache: make(map[string]disbursementGateCacheEntry),
		ttl:   15 * time.Second,
	}
}

// DisbursementClearanceGateEnabled reads the tenant's L2 override from the store.
// Returns (nil, nil) when the tenant has not set an override — the caller
// (DisbursementService.effectiveClearanceGateEnabled) falls back to the global
// flag in that case. Only an explicit true/false resolves to a non-nil override.
func (p *disbursementGateFlagProvider) DisbursementClearanceGateEnabled(ctx context.Context, tenantID domain.ID) (*bool, error) {
	key := tenantID.String()

	p.mu.RLock()
	if e, ok := p.cache[key]; ok && time.Since(e.at) < p.ttl {
		p.mu.RUnlock()
		return e.value, nil
	}
	p.mu.RUnlock()

	ov, err := p.store.GetTenantOverrides(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	var result *bool
	if raw, ok := ov.Get(disbursementGateKey); ok {
		var b bool
		if json.Unmarshal(raw, &b) == nil {
			result = &b
		}
	}

	p.mu.Lock()
	p.cache[key] = disbursementGateCacheEntry{value: result, at: time.Now()}
	p.mu.Unlock()
	return result, nil
}
