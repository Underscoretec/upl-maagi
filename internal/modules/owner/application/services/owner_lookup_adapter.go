package services

import (
	"context"
	"fmt"
	"strings"

	ownerDomain "maagi/internal/modules/owner/domain"
	"maagi/internal/shared/domain"
)

// OwnerLookupAdapter provides owner lookup functionality for cross-module integration
// It implements the OwnerLookupService interface defined in the user module
type OwnerLookupAdapter struct {
	ownerRepo ownerDomain.OwnerRepository
}

// NewOwnerLookupAdapter creates a new owner lookup adapter
func NewOwnerLookupAdapter(ownerRepo ownerDomain.OwnerRepository) *OwnerLookupAdapter {
	return &OwnerLookupAdapter{
		ownerRepo: ownerRepo,
	}
}

// GetOwnerNameByID retrieves the owner's name information by ID
// For individual owners, returns firstName and lastName directly
// For companies/joint tenancies, splits the managerName into firstName and lastName
// Returns ownerType to allow the caller to understand the entity context
func (a *OwnerLookupAdapter) GetOwnerNameByID(ctx context.Context, tenantID, ownerID domain.ID) (firstName, lastName, ownerType string, err error) {
	owner, err := a.ownerRepo.GetByID(ctx, tenantID, ownerID)
	if err != nil {
		return "", "", "", fmt.Errorf("failed to get owner: %w", err)
	}

	ownerType = owner.OwnerType

	switch owner.OwnerType {
	case string(ownerDomain.OwnerTypeIndividual):
		// Individual owner: use first_name and last_name directly
		firstName = owner.FirstName
		lastName = owner.LastName

	case string(ownerDomain.OwnerTypeCompany),
		string(ownerDomain.OwnerTypeJointTenancy),
		string(ownerDomain.OwnerTypeTrust),
		string(ownerDomain.OwnerTypePartnership):
		// Non-individual owner: use manager_name, split into first/last
		if owner.ManagerName != "" {
			firstName, lastName = splitName(owner.ManagerName)
		}

	default:
		// Unknown owner type: try to use available fields
		if owner.FirstName != "" || owner.LastName != "" {
			firstName = owner.FirstName
			lastName = owner.LastName
		} else if owner.ManagerName != "" {
			firstName, lastName = splitName(owner.ManagerName)
		}
	}

	return firstName, lastName, ownerType, nil
}

// splitName splits a full name into first and last name
// Handles common cases like "John Doe", "Jean-Pierre Martin", etc.
func splitName(fullName string) (firstName, lastName string) {
	fullName = strings.TrimSpace(fullName)
	if fullName == "" {
		return "", ""
	}

	parts := strings.Fields(fullName)
	if len(parts) == 0 {
		return "", ""
	}

	if len(parts) == 1 {
		// Single name - put it in firstName
		return parts[0], ""
	}

	// Last part is the last name, everything before is the first name
	lastName = parts[len(parts)-1]
	firstName = strings.Join(parts[:len(parts)-1], " ")

	return firstName, lastName
}
