package seed

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
)

// plansFile holds the GLOBAL subscription-plan catalog: each plan with its
// enabled modules and quota limits nested under it (config.plans +
// config.plan_modules + config.plan_quotas, all global — no tenant_id). This is
// an immutable platform catalog (no runtime edit path), so the seeder SYNCs it
// (ON CONFLICT DO UPDATE), like the permission catalog.
const plansFile = "plans.json"

type planRow struct {
	Code       string          `json:"code"`
	Tier       int             `json:"tier"`
	IsActive   bool            `json:"is_active"`
	BillingRef *string         `json:"billing_ref"`
	Features   json.RawMessage `json:"features"`
	Modules    []planModuleRow `json:"modules"`
	Quotas     []planQuotaRow  `json:"quotas"`
}

type planModuleRow struct {
	ModuleCode string `json:"module_code"`
	Enabled    bool   `json:"enabled"`
}

type planQuotaRow struct {
	QuotaKey   string `json:"quota_key"`
	LimitValue *int64 `json:"limit_value"` // nullable bigint
}

// upsertPlanSQL syncs one plan row, keyed on the PK (code). The diff-guard keeps
// updated_at (the only timestamp among the three tables) from churning on a
// no-op reseed.
const upsertPlanSQL = `
INSERT INTO config.plans (code, tier, is_active, billing_ref, features)
VALUES ($1, $2, $3, $4, $5::jsonb)
ON CONFLICT (code) DO UPDATE SET
    tier        = EXCLUDED.tier,
    is_active   = EXCLUDED.is_active,
    billing_ref = EXCLUDED.billing_ref,
    features    = EXCLUDED.features,
    updated_at  = now()
WHERE config.plans.tier        IS DISTINCT FROM EXCLUDED.tier
   OR config.plans.is_active   IS DISTINCT FROM EXCLUDED.is_active
   OR config.plans.billing_ref IS DISTINCT FROM EXCLUDED.billing_ref
   OR config.plans.features    IS DISTINCT FROM EXCLUDED.features`

// Children have no timestamp column, so a plain DO UPDATE is fine.
const upsertPlanModuleSQL = `
INSERT INTO config.plan_modules (plan_code, module_code, enabled)
VALUES ($1, $2, $3)
ON CONFLICT (plan_code, module_code) DO UPDATE SET enabled = EXCLUDED.enabled`

const upsertPlanQuotaSQL = `
INSERT INTO config.plan_quotas (plan_code, quota_key, limit_value)
VALUES ($1, $2, $3)
ON CONFLICT (plan_code, quota_key) DO UPDATE SET limit_value = EXCLUDED.limit_value`

// seedPlans loads the plan catalog and upserts plans before their modules/quotas
// (FK plan_code → plans). Never deletes — a module/quota removed from the file is
// retained; disable by setting enabled=false / editing the file, not by removal.
// Returns the number of plans processed; absent file → (0, nil).
func (s *ReferenceSeeder) seedPlans(ctx context.Context) (int, error) {
	path := filepath.Join(s.dir, plansFile)
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			log.Printf("⚠️ reference seed: %s absent — skipping plan catalog", path)
			return 0, nil
		}
		return 0, fmt.Errorf("read %s: %w", path, err)
	}

	var plans []planRow
	if err := json.Unmarshal(data, &plans); err != nil {
		return 0, fmt.Errorf("parse %s: %w", path, err)
	}
	if len(plans) == 0 {
		return 0, fmt.Errorf("%s contains no plans", path)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	for _, p := range plans {
		if p.Code == "" {
			return 0, fmt.Errorf("plan row missing code: %+v", p)
		}
		features := "{}"
		if len(p.Features) > 0 {
			features = string(p.Features)
		}
		if _, err := tx.ExecContext(ctx, upsertPlanSQL, p.Code, p.Tier, p.IsActive, p.BillingRef, features); err != nil {
			return 0, fmt.Errorf("upsert plan %q: %w", p.Code, err)
		}
		for _, m := range p.Modules {
			if m.ModuleCode == "" {
				return 0, fmt.Errorf("plan %q has module row missing module_code", p.Code)
			}
			if _, err := tx.ExecContext(ctx, upsertPlanModuleSQL, p.Code, m.ModuleCode, m.Enabled); err != nil {
				return 0, fmt.Errorf("upsert plan_module %q/%q: %w", p.Code, m.ModuleCode, err)
			}
		}
		for _, q := range p.Quotas {
			if q.QuotaKey == "" {
				return 0, fmt.Errorf("plan %q has quota row missing quota_key", p.Code)
			}
			var lim any
			if q.LimitValue != nil {
				lim = *q.LimitValue
			}
			if _, err := tx.ExecContext(ctx, upsertPlanQuotaSQL, p.Code, q.QuotaKey, lim); err != nil {
				return 0, fmt.Errorf("upsert plan_quota %q/%q: %w", p.Code, q.QuotaKey, err)
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit: %w", err)
	}
	return len(plans), nil
}
