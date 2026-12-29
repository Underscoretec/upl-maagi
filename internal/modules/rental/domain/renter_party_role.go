package domain

import (
	"context"
	"strings"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

// renter_party_role.go — the people who act for a renter (owner and renter onboarding redesign §3.4): a
// legal representative ("Société X, représentée par ..."), an authorized signatory who signs the lease and
// its amendments, and a contact who receives the communications. One per person and role; one active
// primary per role. The renter's contact_person_name mirrors the primary legal representative (the primary
// contact for a natural person) and, for an organisation, its salutation the representative's title, so
// documents keep naming the renter the same way.

// Renter representative roles.
const (
	RenterRoleLegalRepresentative = "legal_representative"
	RenterRoleAuthorizedSignatory = "authorized_signatory"
	RenterRoleContact             = "contact"
)

// Renter representative verification statuses.
const (
	RenterRepresentativeUnverified = "unverified"
	RenterRepresentativeVerified   = "verified"
	RenterRepresentativeRejected   = "rejected"
)

// Error codes of renter representatives (the frontend localizes them).
const (
	ErrCodeRenterRepresentativeInvalid       = "rental.renter.representative.invalid"
	ErrCodeRenterRepresentativeRoleForPerson = "rental.renter.representative.role_not_for_person"
	ErrCodeRenterRepresentativeNotFound      = "rental.renter.representative.not_found"
)

// RenterPartyRole is one person acting for a renter in one role.
type RenterPartyRole struct {
	ID                 sharedDomain.ID  `json:"id"`
	TenantID           sharedDomain.ID  `json:"tenant_id"`
	RenterID           sharedDomain.ID  `json:"renter_id"`
	Role               string           `json:"role"`
	Salutation         string           `json:"salutation,omitempty"`
	FullName           string           `json:"full_name"`
	Phone              string           `json:"phone,omitempty"`
	Email              string           `json:"email,omitempty"`
	IsPrimary          bool             `json:"is_primary"`
	EffectiveFrom      *time.Time       `json:"effective_from,omitempty"`
	EffectiveTo        *time.Time       `json:"effective_to,omitempty"`
	VerificationStatus string           `json:"verification_status"`
	EvidenceFileID     *sharedDomain.ID `json:"evidence_file_id,omitempty"`
	Notes              string           `json:"notes,omitempty"`
	CreatedAt          time.Time        `json:"created_at"`
	UpdatedAt          time.Time        `json:"updated_at"`
}

// IsValidRenterRepresentativeRole reports whether role is one of the renter representative roles.
func IsValidRenterRepresentativeRole(role string) bool {
	switch role {
	case RenterRoleLegalRepresentative, RenterRoleAuthorizedSignatory, RenterRoleContact:
		return true
	}
	return false
}

// RenterMirrorRole is the role whose primary person the renter's contact_person_name mirrors: the legal
// representative of an organisation, the contact of a natural person.
func RenterMirrorRole(renterIsPerson bool) string {
	if renterIsPerson {
		return RenterRoleContact
	}
	return RenterRoleLegalRepresentative
}

// Normalize trims the free text fields and defaults the verification status.
func (r *RenterPartyRole) Normalize() {
	r.Role = strings.TrimSpace(r.Role)
	r.Salutation = strings.TrimSpace(r.Salutation)
	r.FullName = strings.Join(strings.Fields(r.FullName), " ")
	r.Phone = strings.TrimSpace(r.Phone)
	r.Email = strings.TrimSpace(r.Email)
	r.Notes = strings.TrimSpace(r.Notes)
	if r.VerificationStatus == "" {
		r.VerificationStatus = RenterRepresentativeUnverified
	}
}

// Validate checks a representative for a renter that is (or not) a natural person: a known role (a natural
// person has no legal representative), a name, a known title, dates in order, a known verification status.
func (r *RenterPartyRole) Validate(renterIsPerson bool) error {
	invalid := func(msg string) error { return sharedDomain.NewDomainError(ErrCodeRenterRepresentativeInvalid, msg) }
	if !IsValidRenterRepresentativeRole(r.Role) {
		return invalid("role must be legal_representative, authorized_signatory or contact")
	}
	if renterIsPerson && r.Role == RenterRoleLegalRepresentative {
		return sharedDomain.NewDomainError(ErrCodeRenterRepresentativeRoleForPerson, "a natural person has no legal representative")
	}
	if r.FullName == "" {
		return invalid("the representative's name is required")
	}
	if !sharedDomain.IsValidSalutationCode(r.Salutation) {
		return sharedDomain.NewDomainError(sharedDomain.ErrCodeInvalidSalutation, "unknown title")
	}
	if r.EffectiveFrom != nil && r.EffectiveTo != nil && r.EffectiveTo.Before(*r.EffectiveFrom) {
		return invalid("the end date cannot be before the start date")
	}
	switch r.VerificationStatus {
	case RenterRepresentativeUnverified, RenterRepresentativeVerified, RenterRepresentativeRejected:
	default:
		return invalid("verification status must be unverified, verified or rejected")
	}
	return nil
}

// IsPerson reports whether the renter is a natural person (an individual or an individual enterprise),
// who has no legal representative.
func (rp *Renter) IsPerson() bool {
	return !rp.RenterType.IsCompanyType()
}

// RenterPartyRoleRepository stores renter representatives. Create, Update and Delete keep the renter's
// contact mirror (contact_person_name, and for an organisation salutation) in step with the primary person
// of mirrorRole, in the same transaction; a new primary makes the role's other active primary step down.
type RenterPartyRoleRepository interface {
	List(ctx context.Context, tenantID, renterID sharedDomain.ID) ([]RenterPartyRole, error)
	Get(ctx context.Context, tenantID, renterID, id sharedDomain.ID) (*RenterPartyRole, error)
	Create(ctx context.Context, r *RenterPartyRole, userID sharedDomain.ID, mirrorRole string) error
	Update(ctx context.Context, r *RenterPartyRole, userID sharedDomain.ID, mirrorRole string) error
	Delete(ctx context.Context, tenantID, renterID, id, userID sharedDomain.ID, mirrorRole string) error
}
