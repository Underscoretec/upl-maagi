package domain

import (
	"errors"
	"strings"
	"time"

	"maagi/internal/shared/domain"
)

// OwnerGroupType represents the type of owner group
type OwnerGroupType string

const (
	OwnerGroupTypeManual    OwnerGroupType = "manual"
	OwnerGroupTypeRuleBased OwnerGroupType = "rule_based"
	OwnerGroupTypeHybrid    OwnerGroupType = "hybrid"
)

// OwnerGroupStatus represents the status of an owner group
type OwnerGroupStatus string

const (
	OwnerGroupStatusActive   OwnerGroupStatus = "active"
	OwnerGroupStatusArchived OwnerGroupStatus = "archived"
)

// MembershipType represents how an owner became a member of a group
type MembershipType string

const (
	MembershipTypeManual   MembershipType = "manual"
	MembershipTypeAuto     MembershipType = "auto"
	MembershipTypeExcluded MembershipType = "excluded"
)

// OwnerGroup represents a named, reusable collection of owners
type OwnerGroup struct {
	ID          domain.ID        `json:"id"`
	TenantID    domain.ID        `json:"tenant_id"`
	Name        string           `json:"name"`
	Description string           `json:"description,omitempty"`
	GroupType   OwnerGroupType   `json:"group_type"`
	Status      OwnerGroupStatus `json:"status"`
	Rules       domain.JSONMap   `json:"rules,omitempty"`
	IsSystem    bool             `json:"is_system"`
	CreatedBy   domain.ID        `json:"created_by"`
	UpdatedBy   domain.ID        `json:"updated_by"`
	CreatedAt   time.Time        `json:"created_at"`
	UpdatedAt   time.Time        `json:"updated_at"`
	Version     int              `json:"version"`

	// Loaded separately
	Members     []OwnerGroupMember `json:"members,omitempty"`
	MemberCount int64              `json:"member_count"`

	// Domain events
	events []domain.DomainEvent
}

// TableName returns the table name for GORM
func (OwnerGroup) TableName() string {
	return "owner.owner_groups"
}

// OwnerGroupMember represents an owner's membership in a group
type OwnerGroupMember struct {
	ID             domain.ID      `json:"id"`
	GroupID        domain.ID      `json:"group_id"`
	OwnerID        domain.ID      `json:"owner_id"`
	TenantID       domain.ID      `json:"tenant_id"`
	MembershipType MembershipType `json:"membership_type"`
	AddedBy        domain.ID      `json:"added_by"`
	AddedAt        time.Time      `json:"added_at"`

	// Loaded separately for display
	OwnerName  string `json:"owner_name,omitempty"`
	// OwnerSalutation is the owner's title code; empty for a company.
	OwnerSalutation string `json:"owner_salutation,omitempty"`
	OwnerEmail string `json:"owner_email,omitempty"`
	OwnerType  string `json:"owner_type,omitempty"`
}

// TableName returns the table name for GORM
func (OwnerGroupMember) TableName() string {
	return "owner.owner_group_members"
}

// Domain validation errors
var (
	ErrOwnerGroupNameRequired   = errors.New("owner group name is required")
	ErrOwnerGroupNameTooLong    = errors.New("owner group name must be 255 characters or less")
	ErrOwnerGroupInvalidType    = errors.New("invalid owner group type")
	ErrOwnerGroupSystemDelete   = errors.New("system groups cannot be deleted")
	ErrOwnerGroupAlreadyMember  = errors.New("owner is already a member of this group")
	ErrOwnerGroupNotFound       = errors.New("owner group not found")
	ErrOwnerGroupMemberNotFound = errors.New("member not found in group")
)

// NewOwnerGroup creates a new owner group with validation
func NewOwnerGroup(tenantID domain.ID, name, description string, groupType OwnerGroupType, createdBy domain.ID) (*OwnerGroup, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, ErrOwnerGroupNameRequired
	}
	if len(name) > 255 {
		return nil, ErrOwnerGroupNameTooLong
	}
	if !isValidGroupType(groupType) {
		return nil, ErrOwnerGroupInvalidType
	}

	now := time.Now()
	group := &OwnerGroup{
		ID:          domain.NewID(),
		TenantID:    tenantID,
		Name:        name,
		Description: strings.TrimSpace(description),
		GroupType:   groupType,
		Status:      OwnerGroupStatusActive,
		IsSystem:    false,
		CreatedBy:   createdBy,
		UpdatedBy:   createdBy,
		CreatedAt:   now,
		UpdatedAt:   now,
		Version:     0,
	}

	group.AddEvent(NewOwnerGroupCreatedEvent(group.ID, tenantID, createdBy, name, groupType))
	return group, nil
}

// Update updates the group's mutable fields
func (g *OwnerGroup) Update(name, description string, updatedBy domain.ID) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return ErrOwnerGroupNameRequired
	}
	if len(name) > 255 {
		return ErrOwnerGroupNameTooLong
	}

	g.Name = name
	g.Description = strings.TrimSpace(description)
	g.UpdatedBy = updatedBy
	g.UpdatedAt = time.Now()
	return nil
}

// Archive soft-deletes the group
func (g *OwnerGroup) Archive(archivedBy domain.ID) error {
	if g.IsSystem {
		return ErrOwnerGroupSystemDelete
	}
	g.Status = OwnerGroupStatusArchived
	g.UpdatedBy = archivedBy
	g.UpdatedAt = time.Now()
	return nil
}

// AddMember adds an owner to the group
func (g *OwnerGroup) AddMember(ownerID, addedBy domain.ID, membershipType MembershipType) (*OwnerGroupMember, error) {
	for _, m := range g.Members {
		if m.OwnerID == ownerID && m.MembershipType != MembershipTypeExcluded {
			return nil, ErrOwnerGroupAlreadyMember
		}
	}

	member := OwnerGroupMember{
		ID:             domain.NewID(),
		GroupID:        g.ID,
		OwnerID:        ownerID,
		TenantID:       g.TenantID,
		MembershipType: membershipType,
		AddedBy:        addedBy,
		AddedAt:        time.Now(),
	}

	g.Members = append(g.Members, member)
	g.UpdatedAt = time.Now()

	g.AddEvent(NewOwnerGroupMemberAddedEvent(g.ID, g.TenantID, addedBy, ownerID))
	return &member, nil
}

// RemoveMember removes an owner from the group
func (g *OwnerGroup) RemoveMember(ownerID, removedBy domain.ID) error {
	found := false
	for i, m := range g.Members {
		if m.OwnerID == ownerID {
			g.Members = append(g.Members[:i], g.Members[i+1:]...)
			found = true
			break
		}
	}
	if !found {
		return ErrOwnerGroupMemberNotFound
	}

	g.UpdatedAt = time.Now()
	g.AddEvent(NewOwnerGroupMemberRemovedEvent(g.ID, g.TenantID, removedBy, ownerID))
	return nil
}

// AddEvent adds a domain event
func (g *OwnerGroup) AddEvent(event domain.DomainEvent) {
	g.events = append(g.events, event)
}

// GetEvents returns pending domain events
func (g *OwnerGroup) GetEvents() []domain.DomainEvent {
	return g.events
}

// ClearEvents clears domain events after publishing
func (g *OwnerGroup) ClearEvents() {
	g.events = nil
}

func isValidGroupType(gt OwnerGroupType) bool {
	switch gt {
	case OwnerGroupTypeManual, OwnerGroupTypeRuleBased, OwnerGroupTypeHybrid:
		return true
	default:
		return false
	}
}

// OwnerGroupFilters for querying groups
type OwnerGroupFilters struct {
	Search    string           `json:"search"`
	GroupType OwnerGroupType   `json:"group_type"`
	Status    OwnerGroupStatus `json:"status"`
	SortBy    string           `json:"sort_by"`
	SortOrder string           `json:"sort_order"`
	Page      int              `json:"page"`
	Limit     int              `json:"limit"`
}

// PaginatedOwnerGroups holds paginated results
type PaginatedOwnerGroups struct {
	Groups      []OwnerGroup `json:"groups"`
	Total       int64        `json:"total"`
	Page        int          `json:"page"`
	Limit       int          `json:"limit"`
	TotalPages  int          `json:"total_pages"`
	HasNext     bool         `json:"has_next"`
	HasPrevious bool         `json:"has_previous"`
}
