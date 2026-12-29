package domain

import (
	"context"
	"strings"
	"time"

	"maagi/internal/shared/domain"
)

// party_role.go — the people who act for an owner (owner and renter onboarding redesign §3.4): a legal
// representative ("SCI X, représentée par ..."), an authorized signatory, a contact who receives the
// communications and a payee. One per person and role; one active primary per role. The owner's
// manager_name / manager_salutation mirror the primary legal representative (the primary contact for a
// natural person), so documents and lists keep naming the owner the same way.

// Representative roles.
const (
	RoleLegalRepresentative = "legal_representative"
	RoleAuthorizedSignatory = "authorized_signatory"
	RoleContact             = "contact"
	RolePayee               = "payee"
)

// Representative verification statuses.
const (
	RepresentativeUnverified = "unverified"
	RepresentativeVerified   = "verified"
	RepresentativeRejected   = "rejected"
)

// Error codes of representatives (the frontend localizes them).
const (
	ErrCodeRepresentativeInvalid       = "owner.representative.invalid"
	ErrCodeRepresentativeRoleForPerson = "owner.representative.role_not_for_person"
	ErrCodeRepresentativeNotFound      = "owner.representative.not_found"
)

// PartyRole is one person acting for an owner in one role.
type PartyRole struct {
	ID                 domain.ID  `json:"id"`
	TenantID           domain.ID  `json:"tenant_id"`
	OwnerID            domain.ID  `json:"owner_id"`
	Role               string     `json:"role"`
	Salutation         string     `json:"salutation,omitempty"`
	FullName           string     `json:"full_name"`
	Phone              string     `json:"phone,omitempty"`
	Email              string     `json:"email,omitempty"`
	IsPrimary          bool       `json:"is_primary"`
	EffectiveFrom      *time.Time `json:"effective_from,omitempty"`
	EffectiveTo        *time.Time `json:"effective_to,omitempty"`
	VerificationStatus string     `json:"verification_status"`
	EvidenceFileID     *domain.ID `json:"evidence_file_id,omitempty"`
	Notes              string     `json:"notes,omitempty"`
	// Capacity is in which capacity the person acts (a code of the country pack's representative_capacity
	// list: gérant, président...); empty when not recorded.
	Capacity  string    `json:"capacity,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// IsValidRepresentativeRole reports whether role is one of the representative roles.
func IsValidRepresentativeRole(role string) bool {
	switch role {
	case RoleLegalRepresentative, RoleAuthorizedSignatory, RoleContact, RolePayee:
		return true
	}
	return false
}

// MirrorRole is the role whose primary person the owner's manager_name mirrors: the legal representative
// of an organisation, the contact of a natural person.
func MirrorRole(ownerIsPerson bool) string {
	if ownerIsPerson {
		return RoleContact
	}
	return RoleLegalRepresentative
}

// Normalize trims the free text fields and defaults the verification status.
func (r *PartyRole) Normalize() {
	r.Role = strings.TrimSpace(r.Role)
	r.Salutation = strings.TrimSpace(r.Salutation)
	r.FullName = strings.Join(strings.Fields(r.FullName), " ")
	r.Phone = strings.TrimSpace(r.Phone)
	r.Email = strings.TrimSpace(r.Email)
	r.Notes = strings.TrimSpace(r.Notes)
	r.Capacity = strings.TrimSpace(r.Capacity)
	if r.VerificationStatus == "" {
		r.VerificationStatus = RepresentativeUnverified
	}
}

// Validate checks a representative for an owner that is (or not) a natural person: a known role (a natural
// person has no legal representative), a name, a known title, dates in order, a known verification status.
func (r *PartyRole) Validate(ownerIsPerson bool) error {
	invalid := func(msg string) error { return domain.NewDomainError(ErrCodeRepresentativeInvalid, msg) }
	if !IsValidRepresentativeRole(r.Role) {
		return invalid("role must be legal_representative, authorized_signatory, contact or payee")
	}
	if ownerIsPerson && r.Role == RoleLegalRepresentative {
		return domain.NewDomainError(ErrCodeRepresentativeRoleForPerson, "a natural person has no legal representative")
	}
	if r.FullName == "" {
		return invalid("the representative's name is required")
	}
	if !domain.IsValidSalutationCode(r.Salutation) {
		return domain.NewDomainError(domain.ErrCodeInvalidSalutation, "unknown title")
	}
	if r.EffectiveFrom != nil && r.EffectiveTo != nil && r.EffectiveTo.Before(*r.EffectiveFrom) {
		return invalid("the end date cannot be before the start date")
	}
	switch r.VerificationStatus {
	case RepresentativeUnverified, RepresentativeVerified, RepresentativeRejected:
	default:
		return invalid("verification status must be unverified, verified or rejected")
	}
	return nil
}

// Active reports whether the role is in force on a day (no end date, or ending on or after it).
func (r *PartyRole) Active(on time.Time) bool {
	day := time.Date(on.Year(), on.Month(), on.Day(), 0, 0, 0, 0, time.UTC)
	return r.EffectiveTo == nil || !r.EffectiveTo.Before(day)
}

// PartyRoleRepository stores representatives. Create, Update and Delete keep the owner's manager mirror
// (manager_name, manager_salutation) in step with the primary person of mirrorRole, in the same
// transaction; a new primary makes the role's other active primary step down.
type PartyRoleRepository interface {
	List(ctx context.Context, tenantID, ownerID domain.ID) ([]PartyRole, error)
	Get(ctx context.Context, tenantID, ownerID, id domain.ID) (*PartyRole, error)
	Create(ctx context.Context, r *PartyRole, userID domain.ID, mirrorRole string) error
	Update(ctx context.Context, r *PartyRole, userID domain.ID, mirrorRole string) error
	Delete(ctx context.Context, tenantID, ownerID, id, userID domain.ID, mirrorRole string) error
}
