package services

import (
	"context"
	"fmt"

	"maagi/internal/shared/domain"
)

// TenantWorkflowSettingsProvider retrieves per-tenant workflow configuration.
// Implementations are supplied by the tenant module and injected at wire-up
// time, keeping the shared service layer free of any direct tenant domain
// dependency.
type TenantWorkflowSettingsProvider interface {
	// GetCountry returns the ISO country code for the tenant (e.g. "FR", "SN").
	// A blank string is returned when no country is configured.
	GetCountry(ctx context.Context, tenantID domain.ID) (string, error)

	// GetWorkflowOverrides returns the per-tenant stage toggles for a specific
	// workflow type. Returning (nil, nil) is valid and means the tenant has no
	// custom overrides for that workflow.
	GetWorkflowOverrides(ctx context.Context, tenantID domain.ID, workflowType string) (*domain.TenantWorkflowOverrides, error)

	// SaveWorkflowOverrides persists per-tenant stage toggles for a specific
	// workflow type. Passing nil removes any existing overrides.
	SaveWorkflowOverrides(ctx context.Context, tenantID domain.ID, workflowType string, overrides *domain.TenantWorkflowOverrides) error
}

// WorkflowConfigService resolves the effective workflow for a tenant by merging
// three layers of configuration:
//
//  1. Platform-level WorkflowDefinition (source of truth for all stages).
//  2. RegulatoryProfile overrides keyed by the tenant's country.
//  3. Tenant-specific overrides stored in the tenant's settings JSONB.
//
// The merge order ensures that tenant overrides always take precedence over
// regulatory profile overrides, which in turn override platform defaults.
// Required stages defined in the platform definition are never suppressed by
// any override layer.
//
// The service degrades gracefully: if the tenant's country cannot be resolved,
// or the regulatory profile is not found, those layers are silently skipped
// and the remaining layers still apply.
type WorkflowConfigService struct {
	workflowRepo   domain.WorkflowDefinitionRepository
	regulatoryRepo domain.RegulatoryProfileRepository
	tenantProvider TenantWorkflowSettingsProvider
}

// NewWorkflowConfigService creates a new WorkflowConfigService.
//
// tenantProvider may be nil. When it is nil the service operates without
// tenant-specific context — no regulatory profile lookup and no per-tenant
// overrides will be applied; ResolveWorkflow will return the raw platform
// definition with all optional stages active.
func NewWorkflowConfigService(
	workflowRepo domain.WorkflowDefinitionRepository,
	regulatoryRepo domain.RegulatoryProfileRepository,
	tenantProvider TenantWorkflowSettingsProvider,
) *WorkflowConfigService {
	return &WorkflowConfigService{
		workflowRepo:   workflowRepo,
		regulatoryRepo: regulatoryRepo,
		tenantProvider: tenantProvider,
	}
}

// ResolveWorkflow resolves the effective workflow for a tenant.
//
// Resolution chain (each layer narrows/extends the previous one):
//  1. Fetch the platform WorkflowDefinition for workflowType.
//  2. Look up the tenant's country and retrieve the matching RegulatoryProfile.
//  3. Fetch the tenant's own workflow overrides from settings.
//  4. Merge regulatory + tenant overrides: tenant values win on conflict.
//  5. Call domain.ResolveEffectiveWorkflow with the merged overrides.
//
// If the tenant provider is nil, or country/regulatory-profile lookup fails,
// those layers are skipped and the function continues with whatever context it
// has (graceful degradation). An error is only returned when the platform
// workflow definition itself cannot be found.
func (s *WorkflowConfigService) ResolveWorkflow(
	ctx context.Context,
	tenantID domain.ID,
	workflowType string,
) (*domain.EffectiveWorkflow, error) {
	// Step 1: Fetch the platform workflow definition. This is the only hard
	// requirement — without it there is nothing to resolve.
	def, err := s.workflowRepo.GetByWorkflowType(ctx, workflowType)
	if err != nil {
		return nil, fmt.Errorf("workflow definition not found for type %q: %w", workflowType, err)
	}

	// Step 2 & 3: Retrieve regulatory and tenant overrides. Both steps are
	// best-effort; failures are intentionally swallowed to enable graceful
	// degradation.
	var regulatoryOverrides *domain.TenantWorkflowOverrides
	var tenantOverrides *domain.TenantWorkflowOverrides

	if s.tenantProvider != nil {
		country, countryErr := s.tenantProvider.GetCountry(ctx, tenantID)
		if countryErr == nil && country != "" {
			profile, profileErr := s.regulatoryRepo.GetByCountry(ctx, country)
			if profileErr == nil && profile != nil {
				if wfOverride, ok := profile.Config.Workflows[workflowType]; ok {
					overrideCopy := wfOverride
					regulatoryOverrides = &overrideCopy
				}
			}
			// profileErr != nil (e.g. not found) → graceful degradation, no regulatory layer.
		}
		// countryErr != nil → graceful degradation, skip both regulatory and tenant layers.

		tenantOvr, tenantErr := s.tenantProvider.GetWorkflowOverrides(ctx, tenantID, workflowType)
		if tenantErr == nil {
			tenantOverrides = tenantOvr
		}
		// tenantErr != nil → graceful degradation, no tenant override layer.
	}

	// Step 4: Merge regulatory overrides and tenant overrides.
	// Tenant values override regulatory values for the same stage key.
	merged := mergeWorkflowOverrides(regulatoryOverrides, tenantOverrides)

	// Step 5: Apply the merged overrides to the platform definition.
	return domain.ResolveEffectiveWorkflow(def, merged), nil
}

// GetWorkflowDefinition returns the raw platform-level WorkflowDefinition for
// the given workflowType without applying any tenant or regulatory overrides.
// Use this when you need to inspect or display the canonical stage list.
func (s *WorkflowConfigService) GetWorkflowDefinition(
	ctx context.Context,
	workflowType string,
) (*domain.WorkflowDefinition, error) {
	def, err := s.workflowRepo.GetByWorkflowType(ctx, workflowType)
	if err != nil {
		return nil, fmt.Errorf("workflow definition not found for type %q: %w", workflowType, err)
	}
	return def, nil
}

// SaveOverrides persists per-tenant stage overrides via the tenant settings
// provider. Returns an error if the provider is nil.
func (s *WorkflowConfigService) SaveOverrides(
	ctx context.Context,
	tenantID domain.ID,
	workflowType string,
	overrides *domain.TenantWorkflowOverrides,
) error {
	if s.tenantProvider == nil {
		return fmt.Errorf("tenant workflow settings provider is not configured")
	}
	return s.tenantProvider.SaveWorkflowOverrides(ctx, tenantID, workflowType, overrides)
}

// ============================================================================
// Internal helpers
// ============================================================================

// mergeWorkflowOverrides produces a single TenantWorkflowOverrides that
// combines the base (regulatory) layer with the overlay (tenant) layer.
//
// Merge rules:
//   - If both layers are nil, the result is nil (no overrides at all).
//   - Stage entries from the overlay always win over the base.
//   - Stage entries present only in the base are preserved.
//   - Stage entries present only in the overlay are included.
func mergeWorkflowOverrides(
	base *domain.TenantWorkflowOverrides,
	overlay *domain.TenantWorkflowOverrides,
) *domain.TenantWorkflowOverrides {
	if base == nil && overlay == nil {
		return nil
	}

	merged := &domain.TenantWorkflowOverrides{
		EnabledStages: make(map[string]bool),
	}

	// Copy base layer first.
	if base != nil {
		for k, v := range base.EnabledStages {
			merged.EnabledStages[k] = v
		}
		if base.DocumentOutputOverrides != nil {
			merged.DocumentOutputOverrides = make(map[string][]domain.DocumentOutput)
			for k, v := range base.DocumentOutputOverrides {
				merged.DocumentOutputOverrides[k] = v
			}
		}
	}

	// Overlay layer wins on conflict.
	if overlay != nil {
		for k, v := range overlay.EnabledStages {
			merged.EnabledStages[k] = v
		}
		if overlay.DocumentOutputOverrides != nil {
			if merged.DocumentOutputOverrides == nil {
				merged.DocumentOutputOverrides = make(map[string][]domain.DocumentOutput)
			}
			for k, v := range overlay.DocumentOutputOverrides {
				merged.DocumentOutputOverrides[k] = v
			}
		}
	}

	return merged
}
