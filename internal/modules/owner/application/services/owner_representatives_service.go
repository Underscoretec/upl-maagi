package services

import (
	"context"
	"strings"
	"time"

	ownerDomain "maagi/internal/modules/owner/domain"
	"maagi/internal/shared/customizations"
	"maagi/internal/shared/domain"
)

// owner_representatives_service.go — the people who act for an owner (owner and renter onboarding redesign
// §3.4): legal representative, authorized signatory, contact, payee.

// OwnerRepresentativesService manages an owner's representatives.
type OwnerRepresentativesService struct {
	repo   ownerDomain.PartyRoleRepository
	owners *OwnerService
	// vocabulary checks a representative's capacity against the agency's country.
	vocabulary customizations.PartyVocabularyResolver
}

// WithPartyVocabulary wires the country vocabulary that checks representative capacities.
func (s *OwnerRepresentativesService) WithPartyVocabulary(r customizations.PartyVocabularyResolver) *OwnerRepresentativesService {
	s.vocabulary = r
	return s
}

// capacity maps a capacity input to one the agency's country offers.
func (s *OwnerRepresentativesService) capacity(ctx context.Context, tenantID domain.ID, raw string) (string, error) {
	v, err := customizations.ResolvePartyVocabulary(ctx, s.vocabulary, tenantID)
	if err != nil {
		return "", err
	}
	code, ok := v.RepresentativeCapacity(raw)
	if !ok {
		return "", domain.NewDomainError(ownerDomain.ErrCodeRepresentativeInvalid, "the capacity is not one of the agency's country")
	}
	return code, nil
}

// NewOwnerRepresentativesService constructs the service.
func NewOwnerRepresentativesService(repo ownerDomain.PartyRoleRepository, owners *OwnerService) *OwnerRepresentativesService {
	return &OwnerRepresentativesService{repo: repo, owners: owners}
}

// RepresentativeRequest creates a representative, or changes the fields it carries (nil leaves a field
// unchanged on an update). Dates are YYYY-MM-DD; an empty string clears one.
type RepresentativeRequest struct {
	Role          *string `json:"role,omitempty"`
	Salutation    *string `json:"salutation,omitempty"`
	FullName      *string `json:"full_name,omitempty"`
	Phone         *string `json:"phone,omitempty"`
	Email         *string `json:"email,omitempty"`
	IsPrimary     *bool   `json:"is_primary,omitempty"`
	EffectiveFrom *string `json:"effective_from,omitempty"`
	EffectiveTo   *string `json:"effective_to,omitempty"`
	Notes         *string `json:"notes,omitempty"`
	// Capacity is in which capacity the person acts (a code of the country's list, or its label).
	Capacity *string `json:"capacity,omitempty"`
	// Action verify or reject records the verification of the person's authority; empty edits the fields.
	Action string `json:"action,omitempty"`
}

// List returns the owner's representatives.
func (s *OwnerRepresentativesService) List(ctx context.Context, tenantID, ownerID domain.ID) ([]ownerDomain.PartyRole, error) {
	if _, err := s.owner(ctx, tenantID, ownerID); err != nil {
		return nil, err
	}
	return s.repo.List(ctx, tenantID, ownerID)
}

// Add records a representative for the owner.
func (s *OwnerRepresentativesService) Add(ctx context.Context, tenantID, ownerID, userID domain.ID, req RepresentativeRequest) (*ownerDomain.PartyRole, error) {
	owner, err := s.owner(ctx, tenantID, ownerID)
	if err != nil {
		return nil, err
	}
	p := &ownerDomain.PartyRole{TenantID: tenantID, OwnerID: ownerID}
	if err := apply(p, req); err != nil {
		return nil, err
	}
	if req.Capacity != nil {
		if p.Capacity, err = s.capacity(ctx, tenantID, *req.Capacity); err != nil {
			return nil, err
		}
	}
	p.Normalize()
	if err := p.Validate(owner.IsPerson()); err != nil {
		return nil, err
	}
	if err := s.repo.Create(ctx, p, userID, ownerDomain.MirrorRole(owner.IsPerson())); err != nil {
		return nil, err
	}
	return s.repo.Get(ctx, tenantID, ownerID, p.ID)
}

// Update changes a representative, or verifies or rejects its authority (Action).
func (s *OwnerRepresentativesService) Update(ctx context.Context, tenantID, ownerID, id, userID domain.ID, req RepresentativeRequest) (*ownerDomain.PartyRole, error) {
	owner, err := s.owner(ctx, tenantID, ownerID)
	if err != nil {
		return nil, err
	}
	p, err := s.repo.Get(ctx, tenantID, ownerID, id)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, domain.NewDomainError(ownerDomain.ErrCodeRepresentativeNotFound, "representative not found")
	}
	switch req.Action {
	case "":
		if err := apply(p, req); err != nil {
			return nil, err
		}
		if req.Capacity != nil {
			if p.Capacity, err = s.capacity(ctx, tenantID, *req.Capacity); err != nil {
				return nil, err
			}
		}
	case "verify":
		p.VerificationStatus = ownerDomain.RepresentativeVerified
	case "reject":
		p.VerificationStatus = ownerDomain.RepresentativeRejected
	default:
		return nil, domain.NewDomainError(ownerDomain.ErrCodeRepresentativeInvalid, "action must be verify or reject")
	}
	p.Normalize()
	if err := p.Validate(owner.IsPerson()); err != nil {
		return nil, err
	}
	if err := s.repo.Update(ctx, p, userID, ownerDomain.MirrorRole(owner.IsPerson())); err != nil {
		return nil, err
	}
	return s.repo.Get(ctx, tenantID, ownerID, id)
}

// Remove deletes a representative recorded by mistake (a person who stopped acting gets an end date).
func (s *OwnerRepresentativesService) Remove(ctx context.Context, tenantID, ownerID, id, userID domain.ID) error {
	owner, err := s.owner(ctx, tenantID, ownerID)
	if err != nil {
		return err
	}
	return s.repo.Delete(ctx, tenantID, ownerID, id, userID, ownerDomain.MirrorRole(owner.IsPerson()))
}

// SyncFromManager keeps the representatives in step with the owner form's manager fields (manager_name,
// manager_salutation): the primary person of the mirror role (the legal representative of an organisation,
// the contact of a natural person) takes the manager's name and title, created when missing; a new
// organisation also gets the same person as its primary contact. An empty manager name changes nothing.
//
// capacity, when not nil, sets the capacity of the mirror role's primary person (the form's manager
// capacity).
func (s *OwnerRepresentativesService) SyncFromManager(ctx context.Context, owner *ownerDomain.Owner, userID domain.ID, created bool, capacity *string) error {
	name := strings.Join(strings.Fields(owner.ManagerName), " ")
	if name == "" {
		return nil
	}
	var capacityCode *string
	if capacity != nil {
		code, err := s.capacity(ctx, owner.TenantID, *capacity)
		if err != nil {
			return err
		}
		capacityCode = &code
	}
	roles, err := s.repo.List(ctx, owner.TenantID, owner.ID)
	if err != nil {
		return err
	}
	mirror := ownerDomain.MirrorRole(owner.IsPerson())
	wanted := []string{mirror}
	if created && !owner.IsPerson() {
		wanted = append(wanted, ownerDomain.RoleContact)
	}
	for _, role := range wanted {
		var primary *ownerDomain.PartyRole
		for i := range roles {
			if roles[i].Role == role && roles[i].IsPrimary && roles[i].EffectiveTo == nil {
				primary = &roles[i]
				break
			}
		}
		if primary == nil {
			p := &ownerDomain.PartyRole{TenantID: owner.TenantID, OwnerID: owner.ID, Role: role, FullName: name, Salutation: owner.ManagerSalutation, IsPrimary: true}
			if capacityCode != nil && role == mirror {
				p.Capacity = *capacityCode
			}
			p.Normalize()
			if err := s.repo.Create(ctx, p, userID, mirror); err != nil {
				return err
			}
			continue
		}
		unchangedCapacity := capacityCode == nil || primary.Capacity == *capacityCode
		if role != mirror || (primary.FullName == name && primary.Salutation == owner.ManagerSalutation && unchangedCapacity) {
			continue
		}
		primary.FullName, primary.Salutation = name, owner.ManagerSalutation
		if capacityCode != nil {
			primary.Capacity = *capacityCode
		}
		if err := s.repo.Update(ctx, primary, userID, mirror); err != nil {
			return err
		}
	}
	return nil
}

// VerifyMirror marks the owner's primary person of the mirror role verified (an imported estate's
// representative: migrated data needs no verification step). Nothing happens when there is none.
func (s *OwnerRepresentativesService) VerifyMirror(ctx context.Context, owner *ownerDomain.Owner, userID domain.ID) error {
	roles, err := s.repo.List(ctx, owner.TenantID, owner.ID)
	if err != nil {
		return err
	}
	mirror := ownerDomain.MirrorRole(owner.IsPerson())
	for i := range roles {
		r := &roles[i]
		if r.Role == mirror && r.IsPrimary && r.EffectiveTo == nil && r.VerificationStatus != ownerDomain.RepresentativeVerified {
			r.VerificationStatus = ownerDomain.RepresentativeVerified
			return s.repo.Update(ctx, r, userID, mirror)
		}
	}
	return nil
}

func (s *OwnerRepresentativesService) owner(ctx context.Context, tenantID, ownerID domain.ID) (*ownerDomain.Owner, error) {
	o, err := s.owners.GetOwner(ctx, tenantID, ownerID)
	if err != nil {
		return nil, err
	}
	if o == nil {
		return nil, domain.NewDomainError(ownerDomain.ErrCodeRepresentativeNotFound, "owner not found")
	}
	return o, nil
}

// apply copies the request's fields onto a representative.
func apply(p *ownerDomain.PartyRole, req RepresentativeRequest) error {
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
			return domain.NewDomainError(ownerDomain.ErrCodeRepresentativeInvalid, "dates must be YYYY-MM-DD")
		}
		*d.out = &t
	}
	return nil
}
