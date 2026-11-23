package services

import (
	"context"
	"fmt"
	"time"

	tenantDomain "maagi/internal/modules/tenant/domain"
	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/domain"
	sharedRepos "maagi/internal/shared/repositories"
)

// CrossTenantAccessService manages cross-tenant access grants for system administrators
type CrossTenantAccessService struct {
	accessRepo userDomain.CrossTenantAccessRepository
	userRepo   sharedRepos.UserRepository
	tenantRepo tenantDomain.TenantRepository
	eventBus   domain.EventBus
	logger     domain.Logger
}

// NewCrossTenantAccessService creates a new cross-tenant access service
func NewCrossTenantAccessService(
	accessRepo userDomain.CrossTenantAccessRepository,
	userRepo sharedRepos.UserRepository,
	tenantRepo tenantDomain.TenantRepository,
	eventBus domain.EventBus,
	logger domain.Logger,
) *CrossTenantAccessService {
	return &CrossTenantAccessService{
		accessRepo: accessRepo,
		userRepo:   userRepo,
		tenantRepo: tenantRepo,
		eventBus:   eventBus,
		logger:     logger,
	}
}

// GrantAccessRequest represents a request to grant cross-tenant access
type GrantAccessRequest struct {
	UserID         domain.ID
	TargetTenantID domain.ID
	AccessType     userDomain.CrossTenantAccessType
	ExpiresAt      *time.Time
	GrantedBy      domain.ID
	Reason         string
}

// GrantAccess grants cross-tenant access to a system administrator
func (s *CrossTenantAccessService) GrantAccess(ctx context.Context, req GrantAccessRequest) (*userDomain.CrossTenantAccess, error) {
	// Validate user exists and is a system admin
	user, err := s.userRepo.FindByID(ctx, req.UserID)
	if err != nil {
		s.logger.Error("Failed to find user for cross-tenant access grant",
			domain.Field{Key: "user_id", Value: req.UserID.String()},
			domain.Field{Key: "error", Value: err.Error()})
		return nil, fmt.Errorf("user not found: %w", err)
	}

	systemTenantID := domain.MustParseID("00000000-0000-0000-0000-000000000001")
	if user.GetTenantID() != systemTenantID {
		s.logger.Warn("Attempted to grant cross-tenant access to non-system user",
			domain.Field{Key: "user_id", Value: req.UserID.String()},
			domain.Field{Key: "user_tenant_id", Value: user.GetTenantID().String()})
		return nil, domain.NewValidationError("user", "only system administrators can receive cross-tenant access")
	}

	// Validate target tenant exists
	targetTenant, err := s.tenantRepo.FindByID(ctx, req.TargetTenantID)
	if err != nil {
		s.logger.Error("Failed to find target tenant for cross-tenant access grant",
			domain.Field{Key: "target_tenant_id", Value: req.TargetTenantID.String()},
			domain.Field{Key: "error", Value: err.Error()})
		return nil, fmt.Errorf("target tenant not found: %w", err)
	}

	if targetTenant.GetID() == systemTenantID {
		return nil, domain.NewValidationError("target_tenant", "cannot grant access to system tenant itself")
	}

	// Check if access already exists
	existingAccess, err := s.accessRepo.FindByUserAndTarget(ctx, req.UserID, req.TargetTenantID)
	if err == nil && existingAccess != nil {
		s.logger.Info("Cross-tenant access already exists, updating",
			domain.Field{Key: "access_id", Value: existingAccess.ID.String()},
			domain.Field{Key: "user_id", Value: req.UserID.String()},
			domain.Field{Key: "target_tenant_id", Value: req.TargetTenantID.String()})

		// Update existing access
		existingAccess.AccessType = req.AccessType
		existingAccess.ExpiresAt = req.ExpiresAt
		existingAccess.IsActive = true
		existingAccess.RevokedAt = nil
		existingAccess.RevokedBy = nil

		if req.Reason != "" {
			existingAccess.Metadata["update_reason"] = req.Reason
		}

		if err := s.accessRepo.Update(ctx, existingAccess); err != nil {
			return nil, fmt.Errorf("failed to update existing access: %w", err)
		}

		return existingAccess, nil
	}

	// Create new access grant
	access := userDomain.NewCrossTenantAccess(
		req.UserID,
		req.TargetTenantID,
		req.AccessType,
		req.GrantedBy,
		req.ExpiresAt,
	)

	if req.Reason != "" {
		access.Metadata["grant_reason"] = req.Reason
	}

	// Save access grant
	if err := s.accessRepo.Create(ctx, access); err != nil {
		s.logger.Error("Failed to create cross-tenant access",
			domain.Field{Key: "user_id", Value: req.UserID.String()},
			domain.Field{Key: "target_tenant_id", Value: req.TargetTenantID.String()},
			domain.Field{Key: "error", Value: err.Error()})
		return nil, fmt.Errorf("failed to create access grant: %w", err)
	}

	s.logger.Info("Cross-tenant access granted successfully",
		domain.Field{Key: "access_id", Value: access.ID.String()},
		domain.Field{Key: "user_id", Value: req.UserID.String()},
		domain.Field{Key: "target_tenant_id", Value: req.TargetTenantID.String()},
		domain.Field{Key: "access_type", Value: access.AccessType})

	return access, nil
}

// RevokeAccess revokes cross-tenant access
func (s *CrossTenantAccessService) RevokeAccess(ctx context.Context, accessID domain.ID, revokedBy domain.ID, reason string) error {
	access, err := s.accessRepo.FindByID(ctx, accessID)
	if err != nil {
		return fmt.Errorf("access grant not found: %w", err)
	}

	if err := access.Revoke(revokedBy, reason); err != nil {
		return err
	}

	if err := s.accessRepo.Update(ctx, access); err != nil {
		return fmt.Errorf("failed to update access grant: %w", err)
	}

	s.logger.Info("Cross-tenant access revoked",
		domain.Field{Key: "access_id", Value: accessID.String()},
		domain.Field{Key: "revoked_by", Value: revokedBy.String()},
		domain.Field{Key: "reason", Value: reason})

	return nil
}

// GetUserAccess returns all active access grants for a user
func (s *CrossTenantAccessService) GetUserAccess(ctx context.Context, userID domain.ID) ([]*userDomain.CrossTenantAccess, error) {
	accesses, err := s.accessRepo.FindActiveByUser(ctx, userID)
	if err != nil {
		s.logger.Error("Failed to find user access grants",
			domain.Field{Key: "user_id", Value: userID.String()},
			domain.Field{Key: "error", Value: err.Error()})
		return nil, fmt.Errorf("failed to find user access: %w", err)
	}

	return accesses, nil
}

// GetTenantAccess returns all access grants to a specific tenant
func (s *CrossTenantAccessService) GetTenantAccess(ctx context.Context, tenantID domain.ID) ([]*userDomain.CrossTenantAccess, error) {
	accesses, err := s.accessRepo.FindByTargetTenant(ctx, tenantID)
	if err != nil {
		s.logger.Error("Failed to find tenant access grants",
			domain.Field{Key: "tenant_id", Value: tenantID.String()},
			domain.Field{Key: "error", Value: err.Error()})
		return nil, fmt.Errorf("failed to find tenant access: %w", err)
	}

	return accesses, nil
}

// CheckAccess checks if a user has valid access to a tenant
func (s *CrossTenantAccessService) CheckAccess(ctx context.Context, userID domain.ID, targetTenantID domain.ID) (bool, *userDomain.CrossTenantAccess) {
	access, err := s.accessRepo.FindByUserAndTarget(ctx, userID, targetTenantID)
	if err != nil {
		return false, nil
	}

	if !access.IsValid() {
		return false, nil
	}

	return true, access
}

// CleanupExpiredAccess revokes all expired access grants
func (s *CrossTenantAccessService) CleanupExpiredAccess(ctx context.Context) (int, error) {
	count, err := s.accessRepo.RevokeExpired(ctx)
	if err != nil {
		s.logger.Error("Failed to cleanup expired access grants",
			domain.Field{Key: "error", Value: err.Error()})
		return 0, fmt.Errorf("failed to cleanup expired access: %w", err)
	}

	if count > 0 {
		s.logger.Info("Cleaned up expired cross-tenant access grants",
			domain.Field{Key: "count", Value: count})
	}

	return count, nil
}