package infrastructure

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	tenantDomain "maagi/internal/modules/tenant/domain"
	"maagi/internal/shared/customizations"
	"maagi/internal/shared/domain"
	sharedInfraRepos "maagi/internal/shared/infrastructure/repositories"
)

// workflowStageOverridesKey is the canonical L2 key the Settings.Workflows map is homed to.
const workflowStageOverridesKey = "workflows.stage_overrides"

// regulatoryProfileKey is the canonical L2 key for the tenant's regulatory-profile region.
const regulatoryProfileKey = "compliance.regulatory_profile"

// TenantWorkflowSettingsProvider implements services.TenantWorkflowSettingsProvider over the
// config.tenant_settings L2 store. CFG.5c+3c: the organizations.settings blob was dropped, so
// the per-tenant workflow stage overrides (and the regulatory-profile region GetCountry reads)
// are sourced SOLELY from the store.
type TenantWorkflowSettingsProvider struct {
	store customizations.TenantConfigStore
}

// NewTenantWorkflowSettingsProvider creates a new TenantWorkflowSettingsProvider.
func NewTenantWorkflowSettingsProvider(pool *pgxpool.Pool) *TenantWorkflowSettingsProvider {
	return &TenantWorkflowSettingsProvider{
		store: sharedInfraRepos.NewPostgresTenantConfigStore(pool),
	}
}

// loadSettings reads the tenant's L2 overrides from the store and projects the two fields this
// provider needs (Workflows + RegulatoryProfile). Empty (zero) when the tenant has no overrides.
func (p *TenantWorkflowSettingsProvider) loadSettings(ctx context.Context, tenantID domain.ID) (tenantDomain.TenantSettings, error) {
	var settings tenantDomain.TenantSettings
	if p.store == nil {
		return settings, nil
	}
	ov, err := p.store.GetTenantOverrides(ctx, tenantID)
	if err != nil {
		return settings, err
	}
	if raw, ok := ov.Get(workflowStageOverridesKey); ok && len(raw) > 0 {
		var wf map[string]domain.TenantWorkflowOverrides
		if json.Unmarshal(raw, &wf) == nil {
			settings.Workflows = wf
		}
	}
	if raw, ok := ov.Get(regulatoryProfileKey); ok && len(raw) > 0 {
		var rp string
		if json.Unmarshal(raw, &rp) == nil {
			settings.RegulatoryProfile = rp
		}
	}
	return settings, nil
}

// GetCountry returns the ISO country code for the tenant, sourced from the
// regulatory profile setting. Returns "" when no country is configured.
func (p *TenantWorkflowSettingsProvider) GetCountry(ctx context.Context, tenantID domain.ID) (string, error) {
	settings, err := p.loadSettings(ctx, tenantID)
	if err != nil {
		return "", fmt.Errorf("failed to fetch tenant %s: %w", tenantID, err)
	}
	return settings.RegulatoryProfile, nil
}

// GetWorkflowOverrides returns the per-tenant stage toggles for a specific
// workflow type. Returns (nil, nil) when the tenant has no custom overrides.
func (p *TenantWorkflowSettingsProvider) GetWorkflowOverrides(ctx context.Context, tenantID domain.ID, workflowType string) (*domain.TenantWorkflowOverrides, error) {
	settings, err := p.loadSettings(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch tenant %s: %w", tenantID, err)
	}
	if settings.Workflows == nil {
		return nil, nil
	}
	overrides, ok := settings.Workflows[workflowType]
	if !ok {
		return nil, nil
	}
	return &overrides, nil
}

// SaveWorkflowOverrides persists per-tenant stage toggles for a specific workflow type into the
// tenant's config.tenant_settings["workflows.stage_overrides"] map (load-mutate-write the full
// map; an empty map clears the key → re-inherit). CFG.5c+3c: store-only.
func (p *TenantWorkflowSettingsProvider) SaveWorkflowOverrides(ctx context.Context, tenantID domain.ID, workflowType string, overrides *domain.TenantWorkflowOverrides) error {
	if p.store == nil {
		return fmt.Errorf("workflow settings write requires the L2 store (tenant %s)", tenantID)
	}
	current, err := p.loadSettings(ctx, tenantID)
	if err != nil {
		return fmt.Errorf("failed to fetch tenant %s: %w", tenantID, err)
	}
	wf := current.Workflows
	if wf == nil {
		wf = make(map[string]domain.TenantWorkflowOverrides)
	}
	if overrides == nil {
		delete(wf, workflowType)
	} else {
		wf[workflowType] = *overrides
	}
	wfVal := json.RawMessage("null") // empty → clear the store key (re-inherit)
	if len(wf) > 0 {
		b, mErr := json.Marshal(wf)
		if mErr != nil {
			return fmt.Errorf("marshal workflow overrides for tenant %s: %w", tenantID, mErr)
		}
		wfVal = b
	}
	if err := p.store.ApplyTenantOverrides(ctx, tenantID, nil, "workflow_stage_overrides", []customizations.ConfigKnobWrite{
		{Key: workflowStageOverridesKey, Value: wfVal},
	}); err != nil {
		return fmt.Errorf("failed to save workflow overrides for tenant %s: %w", tenantID, err)
	}
	return nil
}
