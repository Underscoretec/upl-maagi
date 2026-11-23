package adapters

import (
	"context"

	engagementDomain "maagi/internal/modules/engagement/domain"
	"maagi/internal/shared/domain"
)

// EngagementStatusAdapter adapts the engagement repository to the
// EngagementStatusChecker interface used by the LeaseService and
// MaintenanceRequestService. It provides a thin cross-module bridge
// so downstream modules do not depend directly on the engagement domain.
type EngagementStatusAdapter struct {
	engagementRepo engagementDomain.EngagementRepository
}

// NewEngagementStatusAdapter creates a new adapter wrapping the engagement repository.
func NewEngagementStatusAdapter(repo engagementDomain.EngagementRepository) *EngagementStatusAdapter {
	return &EngagementStatusAdapter{engagementRepo: repo}
}

// HasActiveEngagement checks if an active engagement of the given type exists
// for the property. Used by LeaseService to enforce the mandate requirement.
func (a *EngagementStatusAdapter) HasActiveEngagement(ctx context.Context, propertyID, tenantID domain.ID, engagementType string) (bool, error) {
	eng, err := a.engagementRepo.FindActiveByPropertyAndType(
		ctx, propertyID, engagementDomain.EngagementType(engagementType), tenantID,
	)
	if err != nil {
		return false, err
	}
	return eng != nil, nil
}

// GetEngagementStatus returns the engagement's status string and whether an
// engagement was found for the given property+type+tenant combination. The
// status is returned as a plain string so LeaseService does not import
// engagement domain types directly.
//
// Returns ("", false, nil) when no engagement exists.
func (a *EngagementStatusAdapter) GetEngagementStatus(ctx context.Context, propertyID, tenantID domain.ID, engagementType string) (string, bool, error) {
	eng, err := a.engagementRepo.FindByPropertyAndType(
		ctx, propertyID, engagementDomain.EngagementType(engagementType), tenantID,
	)
	if err != nil {
		return "", false, err
	}
	if eng == nil {
		return "", false, nil
	}
	return string(eng.Status), true, nil
}

// IsEngagementClosed checks if the engagement for this property/type is in a
// closed state. Used by MaintenanceRequestService to block requests when the
// rental mandate has been terminated.
func (a *EngagementStatusAdapter) IsEngagementClosed(ctx context.Context, propertyID, tenantID domain.ID, engagementType string) (bool, error) {
	eng, err := a.engagementRepo.FindByPropertyAndType(
		ctx, propertyID, engagementDomain.EngagementType(engagementType), tenantID,
	)
	if err != nil {
		return false, err
	}
	if eng == nil {
		// No engagement found — not "closed" per se, so allow the action.
		return false, nil
	}
	return eng.Status == engagementDomain.EngagementStatusClosed, nil
}
