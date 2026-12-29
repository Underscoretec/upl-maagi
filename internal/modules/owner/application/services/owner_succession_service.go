package services

import (
	"context"
	"strings"
	"time"

	ownerDomain "maagi/internal/modules/owner/domain"
	"maagi/internal/shared/domain"
)

// owner_succession_service.go — the succession of a deceased owner (owner and renter onboarding redesign
// §3.5): report a death (opens a case and changes nothing else), record the deceased and the heirs, verify
// or dispute the case, and say whether payouts to the owner are held.

// OwnerSuccessionService manages succession cases.
type OwnerSuccessionService struct {
	repo   ownerDomain.SuccessionCaseRepository
	roles  ownerDomain.PartyRoleRepository
	owners *OwnerService
	now    func() time.Time
}

// NewOwnerSuccessionService constructs the service.
func NewOwnerSuccessionService(repo ownerDomain.SuccessionCaseRepository, roles ownerDomain.PartyRoleRepository, owners *OwnerService) *OwnerSuccessionService {
	return &OwnerSuccessionService{repo: repo, roles: roles, owners: owners, now: time.Now}
}

// SuccessionRequest opens a case or changes the fields it carries (nil leaves a field unchanged). Dates
// are YYYY-MM-DD; an empty date of death clears it, a number of heirs of 0 clears it.
type SuccessionRequest struct {
	DeceasedSalutation *string `json:"deceased_salutation,omitempty"`
	DeceasedName       *string `json:"deceased_name,omitempty"`
	DeathDate          *string `json:"death_date,omitempty"`
	ReportedOn         *string `json:"reported_on,omitempty"`
	HeirCount          *int    `json:"heir_count,omitempty"`
	Notes              *string `json:"notes,omitempty"`
	// Action verify, dispute or reopen changes the status (PATCH); empty edits the fields.
	Action string `json:"action,omitempty"`
}

// SuccessionView is an owner's case with the state of its payouts.
type SuccessionView struct {
	Case *ownerDomain.SuccessionCase `json:"case"`
	// PayoutHeld is true when payouts to the owner are held; PayoutHoldReason says why
	// (succession_not_verified, representative_not_verified).
	PayoutHeld       bool   `json:"payout_held"`
	PayoutHoldReason string `json:"payout_hold_reason,omitempty"`
}

// HeldPayee is an owner whose payouts are held, with the reason.
type HeldPayee struct {
	OwnerID domain.ID `json:"owner_id"`
	Label   string    `json:"label"`
	Reason  string    `json:"reason"`
}

// Get returns the owner's case (nil when none) and the state of its payouts.
func (s *OwnerSuccessionService) Get(ctx context.Context, tenantID, ownerID domain.ID) (*SuccessionView, error) {
	owner, err := s.owner(ctx, tenantID, ownerID)
	if err != nil {
		return nil, err
	}
	c, err := s.repo.Get(ctx, tenantID, ownerID)
	if err != nil {
		return nil, err
	}
	reason, err := s.holdReason(ctx, owner, c)
	if err != nil {
		return nil, err
	}
	return &SuccessionView{Case: c, PayoutHeld: reason != "", PayoutHoldReason: reason}, nil
}

// Save opens the owner's case (reporting the death; nothing else about the owner changes) or changes its
// fields.
func (s *OwnerSuccessionService) Save(ctx context.Context, tenantID, ownerID, userID domain.ID, req SuccessionRequest) (*SuccessionView, error) {
	if _, err := s.owner(ctx, tenantID, ownerID); err != nil {
		return nil, err
	}
	c, err := s.repo.Get(ctx, tenantID, ownerID)
	if err != nil {
		return nil, err
	}
	opened := c == nil
	if opened {
		c = &ownerDomain.SuccessionCase{TenantID: tenantID, OwnerID: ownerID}
	}
	if err := applySuccession(c, req); err != nil {
		return nil, err
	}
	c.Normalize(s.now())
	if err := c.Validate(); err != nil {
		return nil, err
	}
	var events []domain.DomainEvent
	if opened {
		c.ID = domain.NewID()
		events = append(events, ownerDomain.NewSuccessionEvent(ownerDomain.EventSuccessionOpened, c, userID, ""))
	}
	if err := s.repo.Save(ctx, c, userID, events...); err != nil {
		return nil, err
	}
	return s.Get(ctx, tenantID, ownerID)
}

// ChangeStatus verifies, disputes or reopens the owner's case (action verify, dispute or reopen).
func (s *OwnerSuccessionService) ChangeStatus(ctx context.Context, tenantID, ownerID, userID domain.ID, action string) (*SuccessionView, error) {
	status, ok := map[string]string{"verify": ownerDomain.SuccessionVerified, "dispute": ownerDomain.SuccessionDisputed, "reopen": ownerDomain.SuccessionPending}[action]
	if !ok {
		return nil, domain.NewDomainError(ownerDomain.ErrCodeSuccessionInvalid, "action must be verify, dispute or reopen")
	}
	if _, err := s.owner(ctx, tenantID, ownerID); err != nil {
		return nil, err
	}
	c, err := s.repo.Get(ctx, tenantID, ownerID)
	if err != nil {
		return nil, err
	}
	if c == nil {
		return nil, domain.NewDomainError(ownerDomain.ErrCodeSuccessionNotFound, "no succession case for this owner")
	}
	if c.Status != status {
		previous := c.Status
		now := s.now().UTC()
		c.Status, c.StatusChangedAt = status, &now
		event := ownerDomain.NewSuccessionEvent(ownerDomain.EventSuccessionStatusChanged, c, userID, previous)
		if err := s.repo.Save(ctx, c, userID, event); err != nil {
			return nil, err
		}
	}
	return s.Get(ctx, tenantID, ownerID)
}

// SuccessionOpening is how a case opens: Verified for an imported estate (no evidence or verification step
// for migrated data, so its payouts are not held), with the deceased when known.
type SuccessionOpening struct {
	Verified     bool
	DeceasedName string
	DeathDate    *time.Time
}

// EnsureCase opens a case for a succession owner that has none (an owner created as, or changed into, a
// succession): pending, or verified for an import. Other owners are left alone.
func (s *OwnerSuccessionService) EnsureCase(ctx context.Context, owner *ownerDomain.Owner, userID domain.ID, opening SuccessionOpening) error {
	if owner.OwnerType != string(ownerDomain.OwnerTypeSuccession) {
		return nil
	}
	c, err := s.repo.Get(ctx, owner.TenantID, owner.ID)
	if err != nil || c != nil {
		return err
	}
	c = &ownerDomain.SuccessionCase{ID: domain.NewID(), TenantID: owner.TenantID, OwnerID: owner.ID,
		DeceasedName: opening.DeceasedName, DeathDate: opening.DeathDate}
	if opening.Verified {
		now := s.now().UTC()
		c.Status, c.StatusChangedAt = ownerDomain.SuccessionVerified, &now
	}
	c.Normalize(s.now())
	if c.DeathDate != nil && c.DeathDate.After(c.ReportedOn) {
		c.DeathDate = nil // an imported date after today is dropped rather than failing the import
	}
	return s.repo.Save(ctx, c, userID, ownerDomain.NewSuccessionEvent(ownerDomain.EventSuccessionOpened, c, userID, ""))
}

// PayoutHoldReason says why payouts to the owner are held ("" when they may be paid): a succession owner
// is paid once its case is verified and its primary legal representative is verified.
func (s *OwnerSuccessionService) PayoutHoldReason(ctx context.Context, tenantID, ownerID domain.ID) (string, error) {
	owner, err := s.owners.GetOwner(ctx, tenantID, ownerID)
	if err != nil || owner == nil {
		return "", nil // not an owner of this agency (another kind of payee): never held here
	}
	if owner.OwnerType != string(ownerDomain.OwnerTypeSuccession) {
		return "", nil
	}
	c, err := s.repo.Get(ctx, tenantID, ownerID)
	if err != nil {
		return "", err
	}
	return s.holdReason(ctx, owner, c)
}

// HeldPayees lists the tenant's owners whose payouts are held.
func (s *OwnerSuccessionService) HeldPayees(ctx context.Context, tenantID domain.ID) ([]HeldPayee, error) {
	owners, err := s.repo.ListSuccessionOwners(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	out := []HeldPayee{}
	for _, o := range owners {
		reason, err := s.PayoutHoldReason(ctx, tenantID, o.OwnerID)
		if err != nil {
			return nil, err
		}
		if reason != "" {
			out = append(out, HeldPayee{OwnerID: o.OwnerID, Label: o.Label, Reason: reason})
		}
	}
	return out, nil
}

func (s *OwnerSuccessionService) holdReason(ctx context.Context, owner *ownerDomain.Owner, c *ownerDomain.SuccessionCase) (string, error) {
	if owner.OwnerType != string(ownerDomain.OwnerTypeSuccession) {
		return "", nil
	}
	roles, err := s.roles.List(ctx, owner.TenantID, owner.ID)
	if err != nil {
		return "", err
	}
	repVerified := false
	for _, r := range roles {
		if r.Role == ownerDomain.RoleLegalRepresentative && r.IsPrimary && r.EffectiveTo == nil {
			repVerified = r.VerificationStatus == ownerDomain.RepresentativeVerified
			break
		}
	}
	return ownerDomain.PayoutHoldReason(owner.OwnerType, c, repVerified), nil
}

func (s *OwnerSuccessionService) owner(ctx context.Context, tenantID, ownerID domain.ID) (*ownerDomain.Owner, error) {
	o, err := s.owners.GetOwner(ctx, tenantID, ownerID)
	if err != nil || o == nil {
		return nil, domain.NewDomainError(ownerDomain.ErrCodeSuccessionNotFound, "owner not found")
	}
	return o, nil
}

// applySuccession copies the request's fields onto a case.
func applySuccession(c *ownerDomain.SuccessionCase, req SuccessionRequest) error {
	if req.DeceasedSalutation != nil {
		c.DeceasedSalutation = *req.DeceasedSalutation
	}
	if req.DeceasedName != nil {
		c.DeceasedName = *req.DeceasedName
	}
	if req.HeirCount != nil {
		c.HeirCount = req.HeirCount
		if *req.HeirCount == 0 {
			c.HeirCount = nil // 0 clears it
		}
	}
	if req.Notes != nil {
		c.Notes = *req.Notes
	}
	parse := func(v string) (*time.Time, error) {
		if strings.TrimSpace(v) == "" {
			return nil, nil
		}
		t, err := time.Parse("2006-01-02", strings.TrimSpace(v))
		if err != nil {
			return nil, domain.NewDomainError(ownerDomain.ErrCodeSuccessionInvalid, "dates must be YYYY-MM-DD")
		}
		return &t, nil
	}
	if req.DeathDate != nil {
		t, err := parse(*req.DeathDate)
		if err != nil {
			return err
		}
		c.DeathDate = t
	}
	if req.ReportedOn != nil {
		t, err := parse(*req.ReportedOn)
		if err != nil {
			return err
		}
		if t != nil {
			c.ReportedOn = *t
		}
	}
	return nil
}
