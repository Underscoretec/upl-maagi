package services

import (
	"context"
	"fmt"
	"time"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
)

// AddLeaseParty adds a new party to a lease
func (s *LeaseService) AddLeaseParty(ctx context.Context, leaseID domain.ID, req AddLeasePartyRequest, tenantID, createdBy domain.ID) (*LeasePartyResponse, error) {
	// Get the lease
	lease, err := s.leaseRepo.GetByID(ctx, leaseID)
	if err != nil {
		return nil, ErrLeaseNotFound
	}

	// Verify tenant access
	if lease.TenantID != tenantID {
		return nil, ErrUnauthorizedLeaseAccess
	}

	// Validate role using the method on PartyRole
	if !req.Role.IsValid() {
		return nil, ErrInvalidPartyRole
	}

	// Check if renter is already a party
	if lease.HasParty(req.RenterID) {
		return nil, ErrLeasePartyAlreadyExists
	}

	// Create the party
	party, err := rentalDomain.NewLeaseParty(tenantID, leaseID, req.RenterID, createdBy, req.Role)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidLeaseData, err)
	}
	party.ResponsibleShare = req.ResponsibleShare
	party.Notes = req.Notes

	// Validate the party
	if err := party.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidLeaseData, err)
	}

	// Add to lease
	lease.Parties = append(lease.Parties, *party)

	// Sync RenterID when primary renter is assigned via party system
	if req.Role == rentalDomain.PartyRolePrimaryRenter {
		lease.RenterID = &req.RenterID
	}

	// Save lease (with updated parties)
	if err := s.leaseRepo.Update(ctx, lease); err != nil {
		return nil, fmt.Errorf("failed to save lease with new party: %w", err)
	}

	// Record party history event (best-effort, don't fail the operation)
	if s.partyEventRepo != nil {
		evt := rentalDomain.NewPartyAddedEvent(tenantID, leaseID, party.ID, req.RenterID, createdBy, string(req.Role))
		_ = s.partyEventRepo.Create(ctx, evt)
	}

	return &LeasePartyResponse{Party: party}, nil
}

// GetLeaseParties retrieves all parties for a lease
func (s *LeaseService) GetLeaseParties(ctx context.Context, leaseID, tenantID domain.ID) (*LeasePartiesResponse, error) {
	// Get the lease
	lease, err := s.leaseRepo.GetByID(ctx, leaseID)
	if err != nil {
		return nil, ErrLeaseNotFound
	}

	// Verify tenant access
	if lease.TenantID != tenantID {
		return nil, ErrUnauthorizedLeaseAccess
	}

	parties := lease.GetActiveParties()

	// Enrich parties with renter name and code
	for i := range parties {
		if parties[i].RenterID.IsEmpty() {
			continue
		}
		renter, err := s.renterRepo.GetByIDWithTenant(ctx, parties[i].RenterID, tenantID)
		if err != nil {
			continue
		}
		name := renter.DisplayName()
		parties[i].RenterName = &name
		parties[i].RenterCode = renter.RenterCode
		if renter.RenterType == rentalDomain.RenterTypeIndividual || renter.RenterType == "" {
			if renter.Salutation != nil && *renter.Salutation != "" {
				parties[i].RenterSalutation = renter.Salutation
			}
		}
	}

	return &LeasePartiesResponse{
		Parties: parties,
		Total:   len(parties),
	}, nil
}

// UpdateLeaseParty updates a party on a lease
func (s *LeaseService) UpdateLeaseParty(ctx context.Context, leaseID, partyID domain.ID, req UpdateLeasePartyRequest, tenantID, updatedBy domain.ID) (*LeasePartyResponse, error) {
	// Get the lease
	lease, err := s.leaseRepo.GetByID(ctx, leaseID)
	if err != nil {
		return nil, ErrLeaseNotFound
	}

	// Verify tenant access
	if lease.TenantID != tenantID {
		return nil, ErrUnauthorizedLeaseAccess
	}

	// Find the party
	var foundParty *rentalDomain.LeaseParty
	var partyIndex int
	for i := range lease.Parties {
		if lease.Parties[i].ID == partyID {
			foundParty = &lease.Parties[i]
			partyIndex = i
			break
		}
	}

	if foundParty == nil {
		return nil, ErrLeasePartyNotFound
	}

	// Track old role for RenterID sync
	oldRole := foundParty.Role

	// Apply updates
	if req.Role != nil {
		if !req.Role.IsValid() {
			return nil, ErrInvalidPartyRole
		}
		foundParty.Role = *req.Role
	}
	if req.ResponsibleShare != nil {
		foundParty.ResponsibleShare = req.ResponsibleShare
	}
	if req.Notes != nil {
		foundParty.Notes = *req.Notes
	}
	if req.HasSigned != nil {
		foundParty.HasSigned = *req.HasSigned
		if *req.HasSigned {
			now := time.Now()
			foundParty.SignedAt = &now
		}
	}
	if req.SignatureURL != nil {
		foundParty.SignatureURL = *req.SignatureURL
	}

	foundParty.UpdatedBy = &updatedBy

	// Validate
	if err := foundParty.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidLeaseData, err)
	}

	// Update in slice
	lease.Parties[partyIndex] = *foundParty

	// Sync RenterID when party role changes to/from primary_renter
	if req.Role != nil {
		wasPrimary := oldRole == rentalDomain.PartyRolePrimaryRenter
		isPrimary := *req.Role == rentalDomain.PartyRolePrimaryRenter

		if !wasPrimary && isPrimary {
			// Promoted to primary renter
			lease.RenterID = &foundParty.RenterID
		} else if wasPrimary && !isPrimary {
			// Demoted from primary renter — find new primary or clear
			if newPrimary := lease.GetPrimaryRenter(); newPrimary != nil {
				lease.RenterID = &newPrimary.RenterID
			} else {
				lease.RenterID = nil
			}
		}
	}

	// Save
	if err := s.leaseRepo.Update(ctx, lease); err != nil {
		return nil, fmt.Errorf("failed to save lease with updated party: %w", err)
	}

	// Record party history events (best-effort)
	if s.partyEventRepo != nil {
		if req.Role != nil && string(oldRole) != string(*req.Role) {
			evt := rentalDomain.NewPartyRoleChangedEvent(tenantID, leaseID, partyID, foundParty.RenterID, updatedBy, string(oldRole), string(*req.Role))
			_ = s.partyEventRepo.Create(ctx, evt)
		}
		if req.HasSigned != nil && *req.HasSigned {
			evt := rentalDomain.NewPartySignedEvent(tenantID, leaseID, partyID, foundParty.RenterID, updatedBy)
			_ = s.partyEventRepo.Create(ctx, evt)
		}
	}

	return &LeasePartyResponse{Party: foundParty}, nil
}

// RemoveLeaseParty removes a party from a lease
func (s *LeaseService) RemoveLeaseParty(ctx context.Context, leaseID, partyID, tenantID, removedBy domain.ID, reason string) error {
	// Get the lease
	lease, err := s.leaseRepo.GetByID(ctx, leaseID)
	if err != nil {
		return ErrLeaseNotFound
	}

	// Verify tenant access
	if lease.TenantID != tenantID {
		return ErrUnauthorizedLeaseAccess
	}

	// Find and deactivate the party
	var partyIndex int
	var found bool
	for i := range lease.Parties {
		if lease.Parties[i].ID == partyID {
			now := time.Now()
			lease.Parties[i].IsActive = false
			lease.Parties[i].LeftAt = &now
			lease.Parties[i].LeaveReason = reason
			lease.Parties[i].UpdatedBy = &removedBy
			lease.Parties[i].UpdatedAt = now
			partyIndex = i
			found = true
			break
		}
	}

	if !found {
		return ErrLeasePartyNotFound
	}

	// Clear RenterID if the removed party was the primary renter
	removedParty := lease.Parties[partyIndex]
	if removedParty.Role == rentalDomain.PartyRolePrimaryRenter {
		lease.RenterID = nil
		if err := s.leaseRepo.Update(ctx, lease); err != nil {
			return fmt.Errorf("failed to clear lease renter_id after primary renter removal: %w", err)
		}
	}

	// Persist the party row so GET /parties returns only active parties
	if err := s.leaseRepo.UpdateLeaseParty(ctx, &lease.Parties[partyIndex]); err != nil {
		return fmt.Errorf("failed to save party after remove: %w", err)
	}

	// Record party removal event (best-effort)
	if s.partyEventRepo != nil {
		evt := rentalDomain.NewPartyRemovedEvent(tenantID, leaseID, partyID, removedParty.RenterID, removedBy, string(removedParty.Role), reason)
		_ = s.partyEventRepo.Create(ctx, evt)
	}

	return nil
}
