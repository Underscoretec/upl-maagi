package domain

import (
	"errors"
	"time"

	"maagi/internal/shared/domain"
)

// PartyRole represents the role of a party in a lease agreement
type PartyRole string

const (
	PartyRolePrimaryRenter   PartyRole = "primary_renter"   // Main responsible party
	PartyRoleCoRenter        PartyRole = "co_renter"        // Joint tenant with equal responsibility
	PartyRoleOccupant        PartyRole = "occupant"         // Lives there but not on lease financially
	PartyRoleGuarantor       PartyRole = "guarantor"        // Financial guarantor
	PartyRoleCosigner        PartyRole = "cosigner"         // Co-signs but doesn't live there
	PartyRoleAuthorizedAgent PartyRole = "authorized_agent" // Can act on behalf of primary
)

// IsValid checks if the party role is valid
func (pr PartyRole) IsValid() bool {
	switch pr {
	case PartyRolePrimaryRenter, PartyRoleCoRenter, PartyRoleOccupant,
		PartyRoleGuarantor, PartyRoleCosigner, PartyRoleAuthorizedAgent:
		return true
	default:
		return false
	}
}

// IsFinanciallyResponsible returns true if the role has financial responsibility
func (pr PartyRole) IsFinanciallyResponsible() bool {
	return pr == PartyRolePrimaryRenter || pr == PartyRoleCoRenter ||
		pr == PartyRoleGuarantor || pr == PartyRoleCosigner
}

// CanOccupy returns true if the role allows the party to live in the unit
func (pr PartyRole) CanOccupy() bool {
	return pr == PartyRolePrimaryRenter || pr == PartyRoleCoRenter || pr == PartyRoleOccupant
}

// LeaseParty represents a party associated with a lease agreement
// This enables multi-party leases (roommates, guarantors, etc.)
type LeaseParty struct {
	ID        domain.ID `json:"id"`
	TenantID  domain.ID `json:"tenant_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	// Relationships
	LeaseID  domain.ID `json:"lease_id"`
	RenterID domain.ID `json:"renter_id"` // FK to Renter entity

	// Renter relationship (loaded separately to avoid N+1 queries)
	Renter *Renter `json:"renter,omitempty"`

	// Party Details
	Role             PartyRole `json:"role"`
	ResponsibleShare *int      `json:"responsible_share,omitempty"` // Percentage of rent responsibility (0-100)

	// Status
	IsActive    bool       `json:"is_active"`
	JoinedAt    time.Time  `json:"joined_at"`
	LeftAt      *time.Time `json:"left_at,omitempty"`
	LeaveReason string     `json:"leave_reason,omitempty"`

	// Signing
	HasSigned    bool       `json:"has_signed"`
	SignedAt     *time.Time `json:"signed_at,omitempty"`
	SignatureURL string     `json:"signature_url,omitempty"`

	// Audit
	CreatedBy domain.ID  `json:"created_by"`
	UpdatedBy *domain.ID `json:"updated_by,omitempty"`

	// Notes
	Notes string `json:"notes,omitempty"`

	// Enriched fields (populated via service layer, not persisted)
	RenterName *string `json:"renter_name,omitempty"`
	RenterCode *string `json:"renter_code,omitempty"`
	// RenterSalutation is the renter's title code; none for a company.
	RenterSalutation *string `json:"renter_salutation,omitempty"`
}

// TableName returns the database table name
func (LeaseParty) TableName() string {
	return "rental.lease_parties"
}

// NewLeaseParty creates a new lease party
func NewLeaseParty(
	tenantID, leaseID, renterID, createdBy domain.ID,
	role PartyRole,
) (*LeaseParty, error) {
	if leaseID.IsEmpty() {
		return nil, errors.New("lease_id is required")
	}
	if renterID.IsEmpty() {
		return nil, errors.New("renter_id is required")
	}
	if !role.IsValid() {
		return nil, errors.New("invalid party role")
	}

	now := time.Now()
	return &LeaseParty{
		ID:        domain.NewID(),
		TenantID:  tenantID,
		LeaseID:   leaseID,
		RenterID:  renterID,
		Role:      role,
		IsActive:  true,
		JoinedAt:  now,
		CreatedAt: now,
		UpdatedAt: now,
		CreatedBy: createdBy,
	}, nil
}

// Validate validates the lease party
func (lp *LeaseParty) Validate() error {
	if lp.LeaseID.IsEmpty() {
		return errors.New("lease_id is required")
	}
	if lp.RenterID.IsEmpty() {
		return errors.New("renter_id is required")
	}
	if !lp.Role.IsValid() {
		return errors.New("invalid role")
	}
	if lp.ResponsibleShare != nil && (*lp.ResponsibleShare < 0 || *lp.ResponsibleShare > 100) {
		return errors.New("responsible_share must be between 0 and 100")
	}
	return nil
}

// UpdateRole updates the party's role
func (lp *LeaseParty) UpdateRole(role PartyRole, updatedBy domain.ID) error {
	if !role.IsValid() {
		return errors.New("invalid party role")
	}
	lp.Role = role
	lp.UpdatedBy = &updatedBy
	lp.UpdatedAt = time.Now()
	return nil
}

// SetResponsibleShare sets the party's share of rent responsibility
func (lp *LeaseParty) SetResponsibleShare(share int, updatedBy domain.ID) error {
	if share < 0 || share > 100 {
		return errors.New("responsible_share must be between 0 and 100")
	}
	lp.ResponsibleShare = &share
	lp.UpdatedBy = &updatedBy
	lp.UpdatedAt = time.Now()
	return nil
}

// Sign marks the party as having signed the lease
func (lp *LeaseParty) Sign(signatureURL string, signedBy domain.ID) error {
	if lp.HasSigned {
		return errors.New("party has already signed")
	}
	now := time.Now()
	lp.HasSigned = true
	lp.SignedAt = &now
	lp.SignatureURL = signatureURL
	lp.UpdatedBy = &signedBy
	lp.UpdatedAt = now
	return nil
}

// Leave marks the party as having left the lease
func (lp *LeaseParty) Leave(reason string, updatedBy domain.ID) error {
	if !lp.IsActive {
		return errors.New("party has already left")
	}
	now := time.Now()
	lp.IsActive = false
	lp.LeftAt = &now
	lp.LeaveReason = reason
	lp.UpdatedBy = &updatedBy
	lp.UpdatedAt = now
	return nil
}

// IsPrimaryRenter returns true if this party is the primary renter
func (lp *LeaseParty) IsPrimaryRenter() bool {
	return lp.Role == PartyRolePrimaryRenter
}

// IsFinanciallyResponsible returns true if the party has financial responsibility
func (lp *LeaseParty) IsFinanciallyResponsible() bool {
	return lp.Role.IsFinanciallyResponsible()
}

// CanOccupy returns true if the party can live in the unit
func (lp *LeaseParty) CanOccupy() bool {
	return lp.Role.CanOccupy()
}
