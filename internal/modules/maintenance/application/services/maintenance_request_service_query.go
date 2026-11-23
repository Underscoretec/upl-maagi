package services

import (
	"context"
	"errors"
	"fmt"

	maintenanceDomain "maagi/internal/modules/maintenance/domain"
	"maagi/internal/shared/domain"
)

// GetMaintenanceRequest retrieves a maintenance request by ID
func (s *MaintenanceRequestService) GetMaintenanceRequest(ctx context.Context, requestID, tenantID domain.ID) (*MaintenanceRequestResponse, error) {
	request, err := s.requestRepo.GetByIDWithTenant(ctx, requestID, tenantID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil, ErrMaintenanceRequestNotFound
		}
		return nil, fmt.Errorf("failed to get maintenance request: %w", err)
	}

	resp := s.toResponse(request)

	// Enrich with property name if the repository supports it
	if lookup, ok := s.requestRepo.(PropertyNameLookup); ok {
		if names, err := lookup.GetPropertyNames(ctx, []domain.ID{request.PropertyID}); err == nil {
			if name, ok := names[request.PropertyID]; ok {
				resp.PropertyName = name
			}
		}
	}

	// Enrich with unit number if the repository supports it
	if request.UnitID != nil && !request.UnitID.IsEmpty() {
		if lookup, ok := s.requestRepo.(UnitNumberLookup); ok {
			if numbers, err := lookup.GetUnitNumbers(ctx, []domain.ID{*request.UnitID}); err == nil {
				if number, ok := numbers[*request.UnitID]; ok {
					resp.UnitNumber = number
				}
			}
		}
	}

	return resp, nil
}

// GetAvailableTransitions returns the valid transitions for a request's current status.
//
// When a WorkflowConfigService is configured (via WithWorkflowConfigService), the method
// resolves the tenant's effective workflow and uses it to compute the available transitions:
//   - Forward transition: the next active stage in the pipeline mapped to its action.
//   - Universal transitions (reject, cancel, put_on_hold): available from any non-terminal state.
//   - Suspendable state (on_hold): yields resume + cancel.
//   - Follow-up loop (follow_up): module-specific special case, always yields start_work + complete.
//
// When workflowService is nil (or resolving the workflow fails), the method falls back to the
// legacy hardcoded switch below, preserving full backward compatibility.
func (s *MaintenanceRequestService) GetAvailableTransitions(
	ctx context.Context,
	status maintenanceDomain.MaintenanceRequestStatus,
	tenantID domain.ID,
) []TransitionAction {
	// --- Config-driven path ---
	if s.workflowService != nil {
		workflow, err := s.workflowService.ResolveWorkflow(ctx, tenantID, "maintenance_request")
		if err == nil && workflow != nil {
			return s.computeConfigDrivenTransitions(status, workflow)
		}
		// Graceful degradation: workflow resolution failed — fall through to hardcoded switch.
	}

	// --- Legacy hardcoded fallback (backward compatibility) ---
	return s.hardcodedTransitions(status)
}

// ListMaintenanceRequests retrieves maintenance requests with pagination
func (s *MaintenanceRequestService) ListMaintenanceRequests(ctx context.Context, tenantID domain.ID, offset, limit int) ([]*MaintenanceRequestResponse, error) {
	requests, err := s.requestRepo.List(ctx, tenantID, offset, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to list maintenance requests: %w", err)
	}

	// Enrich responses with property names
	return s.enrichWithPropertyNames(ctx, requests)
}

// CountMaintenanceRequests returns the total count of maintenance requests for a tenant
func (s *MaintenanceRequestService) CountMaintenanceRequests(ctx context.Context, tenantID domain.ID) (int64, error) {
	count, err := s.requestRepo.Count(ctx, tenantID)
	if err != nil {
		return 0, fmt.Errorf("failed to count maintenance requests: %w", err)
	}
	return count, nil
}

// SearchMaintenanceRequests searches for maintenance requests based on criteria
func (s *MaintenanceRequestService) SearchMaintenanceRequests(ctx context.Context, criteria maintenanceDomain.MaintenanceRequestSearchCriteria) ([]*MaintenanceRequestResponse, error) {
	requests, err := s.requestRepo.Search(ctx, criteria)
	if err != nil {
		return nil, fmt.Errorf("failed to search maintenance requests: %w", err)
	}

	// Enrich responses with property names
	return s.enrichWithPropertyNames(ctx, requests)
}

// SearchCountMaintenanceRequests returns the total count of maintenance requests matching the criteria (ignoring pagination)
func (s *MaintenanceRequestService) SearchCountMaintenanceRequests(ctx context.Context, criteria maintenanceDomain.MaintenanceRequestSearchCriteria) (int64, error) {
	count, err := s.requestRepo.SearchCount(ctx, criteria)
	if err != nil {
		return 0, fmt.Errorf("failed to count maintenance requests with criteria: %w", err)
	}
	return count, nil
}

// GetOverdueMaintenanceRequests retrieves overdue maintenance requests
func (s *MaintenanceRequestService) GetOverdueMaintenanceRequests(ctx context.Context, tenantID domain.ID) ([]*MaintenanceRequestResponse, error) {
	requests, err := s.requestRepo.FindOverdueRequests(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get overdue maintenance requests: %w", err)
	}

	// Enrich responses with property names
	return s.enrichWithPropertyNames(ctx, requests)
}

// GetEmergencyMaintenanceRequests retrieves emergency maintenance requests
func (s *MaintenanceRequestService) GetEmergencyMaintenanceRequests(ctx context.Context, tenantID domain.ID) ([]*MaintenanceRequestResponse, error) {
	requests, err := s.requestRepo.FindEmergencyRequests(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get emergency maintenance requests: %w", err)
	}

	// Enrich responses with property names
	return s.enrichWithPropertyNames(ctx, requests)
}
