package modules

import (
	"context"

	maintenanceServices "maagi/internal/modules/maintenance/application/services"
	maintenanceDomain "maagi/internal/modules/maintenance/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// moveSettlementRepairAdapter implements the rental settlement service's repair
// creator by raising a maintenance request (which auto-creates a work order) for a
// move-out restoration line — the "create repairs" action. Keeps the rental module
// free of a maintenance import.
type moveSettlementRepairAdapter struct {
	svc *maintenanceServices.MaintenanceRequestService
}

// CreateRepair raises a general, medium-priority maintenance request for the
// property and returns the work-order id (or the request id when no work order was
// created) to link back to the settlement line.
func (a moveSettlementRepairAdapter) CreateRepair(ctx context.Context, tenantID, propertyID, requestorID sharedDomain.ID, title, description string) (sharedDomain.ID, error) {
	resp, err := a.svc.CreateMaintenanceRequest(ctx, &maintenanceServices.CreateMaintenanceRequestRequest{
		PropertyID:    propertyID,
		RequestorID:   requestorID,
		RequestorType: maintenanceDomain.RequestorTypeAgent,
		Title:         title,
		Description:   description,
		Category:      maintenanceDomain.MaintenanceCategoryGeneral,
		Priority:      maintenanceDomain.MaintenancePriorityMedium,
	}, tenantID)
	if err != nil {
		return sharedDomain.ID{}, err
	}
	if resp == nil {
		return sharedDomain.ID{}, nil
	}
	if resp.WorkOrder != nil {
		return resp.WorkOrder.ID, nil
	}
	if resp.MaintenanceRequest != nil {
		return resp.MaintenanceRequest.ID, nil
	}
	return sharedDomain.ID{}, nil
}
