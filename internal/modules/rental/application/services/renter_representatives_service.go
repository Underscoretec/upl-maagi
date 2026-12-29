package services

import (
	"context"
	"fmt"
	"strings"
	"time"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
)

// renter_representatives_service.go — the people who act for a renter (owner and renter onboarding
// redesign §3.4): legal representative, authorized signatory, contact.

// RenterRepresentativesService manages a renter's representatives.
type RenterRepresentativesService struct {
	repo    rentalDomain.RenterPartyRoleRepository
	renters rentalDomain.RenterProfileRepository
}

// NewRenterRepresentativesService constructs the service.
func NewRenterRepresentativesService(repo rentalDomain.RenterPartyRoleRepository, renters rentalDomain.RenterProfileRepository) *RenterRepresentativesService {
	return &RenterRepresentativesService{repo: repo, renters: renters}
}

// WithRepresentatives wires the representatives the renter form's contact person feeds.
func (s *RenterProfileService) WithRepresentatives(r *RenterRepresentativesService) *RenterProfileService {
	s.representatives = r
	return s
}

// syncRepresentatives keeps the representatives in step with a saved renter's contact person.
func (s *RenterProfileService) syncRepresentatives(ctx context.Context, profile *rentalDomain.Renter, userID domain.ID, created bool) error {
	if s.representatives == nil {
		return nil
	}
	if err := s.representatives.SyncFromContactPerson(ctx, profile, userID, created); err != nil {
		return fmt.Errorf("failed to record the renter's representative: %w", err)
	}
	return nil
}

// RenterRepresentativeRequest creates a representative, or changes the fields it carries (nil leaves a field
// unchanged on an update). Dates are YYYY-MM-DD; an empty string clears one.
type RenterRepresentativeRequest struct {
	Role          *string `json:"role,omitempty"`
	Salutation    *string `json:"salutation,omitempty"`
	FullName      *string `json:"full_name,omitempty"`
	Phone         *string `json:"phone,omitempty"`
	Email         *string `json:"email,omitempty"`
	IsPrimary     *bool   `json:"is_primary,omitempty"`
	EffectiveFrom *string `json:"effective_from,omitempty"`
	EffectiveTo   *string `json:"effective_to,omitempty"`
	Notes         *string `json:"notes,omitempty"`
	// Action verify or reject records the verification of the person's authority; empty edits the fields.
	Action string `json:"action,omitempty"`
}

// List returns the renter's representatives.
func (s *RenterRepresentativesService) List(ctx context.Context, tenantID, renterID domain.ID) ([]rentalDomain.RenterPartyRole, error) {
	if _, err := s.renter(ctx, tenantID, renterID); err != nil {
		return nil, err
	}
	return s.repo.List(ctx, tenantID, renterID)
}

// Add records a representative for the renter.
func (s *RenterRepresentativesService) Add(ctx context.Context, tenantID, renterID, userID domain.ID, req RenterRepresentativeRequest) (*rentalDomain.RenterPartyRole, error) {
	renter, err := s.renter(ctx, tenantID, renterID)
	if err != nil {
		return nil, err
	}
	p := &rentalDomain.RenterPartyRole{TenantID: tenantID, RenterID: renterID}
	if err := applyRenterRepresentative(p, req); err != nil {
		return nil, err
	}
	p.Normalize()
	if err := p.Validate(renter.IsPerson()); err != nil {
		return nil, err
	}
	if err := s.repo.Create(ctx, p, userID, rentalDomain.RenterMirrorRole(renter.IsPerson())); err != nil {
		return nil, err
	}
	return s.repo.Get(ctx, tenantID, renterID, p.ID)
}

// Update changes a representative, or verifies or rejects its authority (Action).
func (s *RenterRepresentativesService) Update(ctx context.Context, tenantID, renterID, id, userID domain.ID, req RenterRepresentativeRequest) (*rentalDomain.RenterPartyRole, error) {
	renter, err := s.renter(ctx, tenantID, renterID)
	if err != nil {
		return nil, err
	}
	p, err := s.repo.Get(ctx, tenantID, renterID, id)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, domain.NewDomainError(rentalDomain.ErrCodeRenterRepresentativeNotFound, "representative not found")
	}
	switch req.Action {
	case "":
		if err := applyRenterRepresentative(p, req); err != nil {
			return nil, err
		}
	case "verify":
		p.VerificationStatus = rentalDomain.RenterRepresentativeVerified
	case "reject":
		p.VerificationStatus = rentalDomain.RenterRepresentativeRejected
	default:
		return nil, domain.NewDomainError(rentalDomain.ErrCodeRenterRepresentativeInvalid, "action must be verify or reject")
	}
	p.Normalize()
	if err := p.Validate(renter.IsPerson()); err != nil {
		return nil, err
	}
	if err := s.repo.Update(ctx, p, userID, rentalDomain.RenterMirrorRole(renter.IsPerson())); err != nil {
		return nil, err
	}
	return s.repo.Get(ctx, tenantID, renterID, id)
}

// Remove deletes a representative recorded by mistake (a person who stopped acting gets an end date).
func (s *RenterRepresentativesService) Remove(ctx context.Context, tenantID, renterID, id, userID domain.ID) error {
	renter, err := s.renter(ctx, tenantID, renterID)
	if err != nil {
		return err
	}
	return s.repo.Delete(ctx, tenantID, renterID, id, userID, rentalDomain.RenterMirrorRole(renter.IsPerson()))
}

// SyncFromContactPerson keeps the representatives in step with the renter form's contact person
// (contact_person_name; for an organisation, salutation is that person's title): the primary person of the
// mirror role (the legal representative of an organisation, the contact of a natural person) takes the
// contact person's name (and an organisation's title), created when missing; a new organisation also gets
// the same person as its primary contact. An empty contact person changes nothing.
func (s *RenterRepresentativesService) SyncFromContactPerson(ctx context.Context, renter *rentalDomain.Renter, userID domain.ID, created bool) error {
	name := ""
	if renter.ContactPersonName != nil {
		name = strings.Join(strings.Fields(*renter.ContactPersonName), " ")
	}
	if name == "" {
		return nil
	}
	title := ""
	if !renter.IsPerson() && renter.Salutation != nil {
		title = *renter.Salutation // a person's salutation is their own, not their contact's
	}
	roles, err := s.repo.List(ctx, renter.TenantID, renter.ID)
	if err != nil {
		return err
	}
	mirror := rentalDomain.RenterMirrorRole(renter.IsPerson())
	wanted := []string{mirror}
	if created && !renter.IsPerson() {
		wanted = append(wanted, rentalDomain.RenterRoleContact)
	}
	for _, role := range wanted {
		var primary *rentalDomain.RenterPartyRole
		for i := range roles {
			if roles[i].Role == role && roles[i].IsPrimary && roles[i].EffectiveTo == nil {
				primary = &roles[i]
				break
			}
		}
		if primary == nil {
			p := &rentalDomain.RenterPartyRole{TenantID: renter.TenantID, RenterID: renter.ID, Role: role, FullName: name, Salutation: title, IsPrimary: true}
			p.Normalize()
			if err := s.repo.Create(ctx, p, userID, mirror); err != nil {
				return err
			}
			continue
		}
		if role != mirror || (primary.FullName == name && primary.Salutation == title) {
			continue
		}
		primary.FullName, primary.Salutation = name, title
		if err := s.repo.Update(ctx, primary, userID, mirror); err != nil {
			return err
		}
	}
	return nil
}

func (s *RenterRepresentativesService) renter(ctx context.Context, tenantID, renterID domain.ID) (*rentalDomain.Renter, error) {
	r, err := s.renters.GetByIDWithTenant(ctx, renterID, tenantID)
	if err != nil || r == nil {
		return nil, domain.NewDomainError(rentalDomain.ErrCodeRenterRepresentativeNotFound, "renter not found")
	}
	return r, nil
}

// applyRenterRepresentative copies the request's fields onto a representative.
func applyRenterRepresentative(p *rentalDomain.RenterPartyRole, req RenterRepresentativeRequest) error {
	if req.Role != nil {
		p.Role = *req.Role
	}
	if req.Salutation != nil {
		p.Salutation = *req.Salutation
	}
	if req.FullName != nil {
		p.FullName = *req.FullName
	}
	if req.Phone != nil {
		p.Phone = *req.Phone
	}
	if req.Email != nil {
		p.Email = *req.Email
	}
	if req.IsPrimary != nil {
		p.IsPrimary = *req.IsPrimary
	}
	if req.Notes != nil {
		p.Notes = *req.Notes
	}
	for _, d := range []struct {
		in  *string
		out **time.Time
	}{{req.EffectiveFrom, &p.EffectiveFrom}, {req.EffectiveTo, &p.EffectiveTo}} {
		if d.in == nil {
			continue
		}
		if strings.TrimSpace(*d.in) == "" {
			*d.out = nil
			continue
		}
		t, err := time.Parse("2006-01-02", strings.TrimSpace(*d.in))
		if err != nil {
			return domain.NewDomainError(rentalDomain.ErrCodeRenterRepresentativeInvalid, "dates must be YYYY-MM-DD")
		}
		*d.out = &t
	}
	return nil
}
