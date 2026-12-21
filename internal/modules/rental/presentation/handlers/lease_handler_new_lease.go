package handlers

import (
	"context"
	"fmt"

	"maagi/internal/modules/rental/application/services"
	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
)

// createLeaseFromProspect is the approved-prospect branch of the unified New Lease
// flow (POST /leases with prospect_id). It reuses the prospect's existing draft
// lease when it has one, or creates a fresh draft lease from the request when it
// does not, then converts the prospect (creating the renter, born Upcoming, and
// linking it to that lease at ready-to-activate — activation stays a separate
// step). Returns the resulting lease so POST /leases responds with a LeaseResponse
// regardless of party context.
func (h *LeaseHandler) createLeaseFromProspect(ctx context.Context, req services.CreateLeaseRequest, tenantID, userID domain.ID) (*services.LeaseResponse, error) {
	if h.prospectService == nil {
		return nil, fmt.Errorf("prospect conversion is not available")
	}

	presp, err := h.prospectService.GetProspectByID(ctx, *req.ProspectID, tenantID)
	if err != nil {
		return nil, err
	}

	leaseID := presp.Prospect.LeaseID

	// Create a fresh draft lease only if the prospect has none (reuse otherwise).
	if leaseID == nil {
		leaseReq := req
		leaseReq.NewRenter = nil
		leaseReq.ProspectID = nil
		leaseReq.RenterID = nil
		leaseReq.Status = rentalDomain.LeaseStatusDraft
		// The draft has no renter yet: withholding is set once the prospect is converted.
		leaseReq.RentWithholding = nil
		lr, cErr := h.leaseService.CreateLease(ctx, leaseReq, tenantID, userID)
		if cErr != nil {
			return nil, fmt.Errorf("create lease for prospect: %w", cErr)
		}
		leaseID = &lr.Lease.ID
	}

	var propertyID domain.ID
	if req.PropertyID != nil {
		propertyID = *req.PropertyID
	}
	convReq := services.ConvertToRenterRequest{
		LeaseID:     leaseID, // reuse or the freshly-created lease; ConvertToRenter links this
		PropertyID:  propertyID,
		MoveInDate:  req.StartDate,
		ConvertedBy: userID,
	}
	if _, cErr := h.prospectService.ConvertToRenter(ctx, *req.ProspectID, tenantID, convReq); cErr != nil {
		return nil, cErr
	}

	if req.RentWithholding != nil && req.RentWithholding.From != nil {
		if _, wErr := h.leaseService.PatchLease(ctx, *leaseID, services.PatchLeaseRequest{RentWithholding: req.RentWithholding}, tenantID, userID); wErr != nil {
			return nil, wErr
		}
	}
	return h.leaseService.GetLease(ctx, *leaseID, tenantID)
}
