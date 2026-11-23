package domain

import (
	"maagi/internal/shared/domain"
)

// RenterProfile is an alias for Renter for backward compatibility
// Deprecated: Use Renter instead
type RenterProfile = Renter

// NewRenterProfile is a backward compatibility wrapper for NewRenter
// Deprecated: Use NewRenter instead
func NewRenterProfile(
	userID domain.ID,
	firstName, lastName, email, phone string,
	tenantOrgID domain.ID,
	createdBy domain.ID,
) (*Renter, error) {
	return NewRenterWithUser(userID, firstName, lastName, email, phone, tenantOrgID, createdBy)
}

// NewRenterProfileFromProspect is a backward compatibility wrapper for NewRenterFromProspect
// Deprecated: Use NewRenterFromProspect instead
func NewRenterProfileFromProspect(
	prospect *Prospect,
	userID domain.ID,
	createdBy domain.ID,
	conversionNotes string,
) (*Renter, error) {
	return NewRenterFromProspect(prospect, userID, createdBy, conversionNotes)
}
