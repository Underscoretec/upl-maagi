package services

import (
	"context"
	"fmt"

	ownerDomain "maagi/internal/modules/owner/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// OwnerGroupService handles owner group business operations
type OwnerGroupService struct {
	groupRepo ownerDomain.OwnerGroupRepository
	logger    sharedDomain.Logger
}

// NewOwnerGroupService creates a new owner group service
func NewOwnerGroupService(
	groupRepo ownerDomain.OwnerGroupRepository,
	logger sharedDomain.Logger,
) *OwnerGroupService {
	return &OwnerGroupService{
		groupRepo: groupRepo,
		logger:    logger,
	}
}

// CreateGroupRequest is the request to create an owner group
type CreateGroupRequest struct {
	TenantID    sharedDomain.ID                  `json:"-"`
	CreatedBy   sharedDomain.ID                  `json:"-"`
	Name        string                     `json:"name" binding:"required"`
	Description string                     `json:"description"`
	GroupType   ownerDomain.OwnerGroupType `json:"group_type" binding:"required"`
	Rules       sharedDomain.JSONMap          `json:"rules,omitempty"`
}

// UpdateGroupRequest is the request to update an owner group
type UpdateGroupRequest struct {
	TenantID    sharedDomain.ID `json:"-"`
	UpdatedBy   sharedDomain.ID `json:"-"`
	Name        string    `json:"name" binding:"required"`
	Description string    `json:"description"`
}

// AddMembersRequest is the request to add members to a group
type AddMembersRequest struct {
	TenantID sharedDomain.ID   `json:"-"`
	AddedBy  sharedDomain.ID   `json:"-"`
	OwnerIDs []sharedDomain.ID `json:"owner_ids" binding:"required"`
}

// CreateGroup creates a new owner group
func (s *OwnerGroupService) CreateGroup(ctx context.Context, req CreateGroupRequest) (*ownerDomain.OwnerGroup, error) {
	group, err := ownerDomain.NewOwnerGroup(req.TenantID, req.Name, req.Description, req.GroupType, req.CreatedBy)
	if err != nil {
		return nil, err
	}

	if req.Rules != nil {
		group.Rules = req.Rules
	}

	if err := s.groupRepo.Create(ctx, group); err != nil {
		s.logger.Error("Failed to create owner group", sharedDomain.Field{Key: "error", Value: err}, sharedDomain.Field{Key: "tenant_id", Value: req.TenantID})
		return nil, fmt.Errorf("failed to create owner group: %w", err)
	}

	s.logger.Info("Owner group created", sharedDomain.Field{Key: "group_id", Value: group.ID}, sharedDomain.Field{Key: "name", Value: group.Name})
	return group, nil
}

// GetGroup retrieves an owner group by ID
func (s *OwnerGroupService) GetGroup(ctx context.Context, tenantID, groupID sharedDomain.ID) (*ownerDomain.OwnerGroup, error) {
	group, err := s.groupRepo.GetByID(ctx, tenantID, groupID)
	if err != nil {
		return nil, err
	}

	// Load members
	members, err := s.groupRepo.GetMembers(ctx, groupID)
	if err != nil {
		s.logger.Warn("Failed to load group members", sharedDomain.Field{Key: "error", Value: err}, sharedDomain.Field{Key: "group_id", Value: groupID})
	} else {
		group.Members = members
	}

	return group, nil
}

// ListGroups retrieves paginated owner groups
func (s *OwnerGroupService) ListGroups(ctx context.Context, tenantID sharedDomain.ID, filters ownerDomain.OwnerGroupFilters) (*ownerDomain.PaginatedOwnerGroups, error) {
	return s.groupRepo.List(ctx, tenantID, filters)
}

// UpdateGroup updates an existing owner group
func (s *OwnerGroupService) UpdateGroup(ctx context.Context, tenantID, groupID sharedDomain.ID, req UpdateGroupRequest) (*ownerDomain.OwnerGroup, error) {
	group, err := s.groupRepo.GetByID(ctx, tenantID, groupID)
	if err != nil {
		return nil, err
	}

	if err := group.Update(req.Name, req.Description, req.UpdatedBy); err != nil {
		return nil, err
	}

	if err := s.groupRepo.Update(ctx, group); err != nil {
		return nil, fmt.Errorf("failed to update owner group: %w", err)
	}

	return group, nil
}

// ArchiveGroup soft-deletes an owner group
func (s *OwnerGroupService) ArchiveGroup(ctx context.Context, tenantID, groupID, archivedBy sharedDomain.ID) error {
	group, err := s.groupRepo.GetByID(ctx, tenantID, groupID)
	if err != nil {
		return err
	}

	if err := group.Archive(archivedBy); err != nil {
		return err
	}

	return s.groupRepo.Update(ctx, group)
}

// AddMembers adds one or more owners to a group
func (s *OwnerGroupService) AddMembers(ctx context.Context, tenantID, groupID sharedDomain.ID, req AddMembersRequest) ([]ownerDomain.OwnerGroupMember, error) {
	group, err := s.groupRepo.GetByID(ctx, tenantID, groupID)
	if err != nil {
		return nil, err
	}

	// Load existing members to check duplicates
	existingMembers, err := s.groupRepo.GetMembers(ctx, groupID)
	if err != nil {
		return nil, fmt.Errorf("failed to load existing members: %w", err)
	}
	group.Members = existingMembers

	var added []ownerDomain.OwnerGroupMember
	for _, ownerID := range req.OwnerIDs {
		member, err := group.AddMember(ownerID, req.AddedBy, ownerDomain.MembershipTypeManual)
		if err != nil {
			// Skip duplicates, log warning
			s.logger.Warn("Skipping duplicate member", sharedDomain.Field{Key: "owner_id", Value: ownerID}, sharedDomain.Field{Key: "group_id", Value: groupID})
			continue
		}

		if err := s.groupRepo.AddMember(ctx, member); err != nil {
			s.logger.Error("Failed to add member", sharedDomain.Field{Key: "error", Value: err}, sharedDomain.Field{Key: "owner_id", Value: ownerID})
			continue
		}
		added = append(added, *member)
	}

	return added, nil
}

// RemoveMember removes an owner from a group
func (s *OwnerGroupService) RemoveMember(ctx context.Context, tenantID, groupID, ownerID, removedBy sharedDomain.ID) error {
	// Verify group exists and belongs to tenant
	_, err := s.groupRepo.GetByID(ctx, tenantID, groupID)
	if err != nil {
		return err
	}

	return s.groupRepo.RemoveMember(ctx, groupID, ownerID)
}

// GetGroupsByOwner returns all groups an owner belongs to
func (s *OwnerGroupService) GetGroupsByOwner(ctx context.Context, tenantID, ownerID sharedDomain.ID) ([]ownerDomain.OwnerGroup, error) {
	return s.groupRepo.GetGroupsByOwner(ctx, tenantID, ownerID)
}
