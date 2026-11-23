package services

import (
	"context"
	"fmt"

	tenantDomain "maagi/internal/modules/tenant/domain"
	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/domain"
)

// SystemAdminMigrationService handles migration of system admins to the system tenant
type SystemAdminMigrationService struct {
	userRepo              userDomain.UserRepository
	roleRepo              userDomain.RoleRepository
	crossTenantAccessRepo userDomain.CrossTenantAccessRepository
	tenantRepo            tenantDomain.TenantRepository
	logger                domain.Logger
}

// NewSystemAdminMigrationService creates a new system admin migration service
func NewSystemAdminMigrationService(
	userRepo userDomain.UserRepository,
	roleRepo userDomain.RoleRepository,
	crossTenantAccessRepo userDomain.CrossTenantAccessRepository,
	tenantRepo tenantDomain.TenantRepository,
	logger domain.Logger,
) *SystemAdminMigrationService {
	return &SystemAdminMigrationService{
		userRepo:              userRepo,
		roleRepo:              roleRepo,
		crossTenantAccessRepo: crossTenantAccessRepo,
		tenantRepo:            tenantRepo,
		logger:                logger,
	}
}

// MigrationResult represents the result of the migration
type MigrationResult struct {
	TotalSystemAdmins        int      `json:"total_system_admins"`
	MigratedCount            int      `json:"migrated_count"`
	SkippedCount             int      `json:"skipped_count"`
	ErrorCount               int      `json:"error_count"`
	MigratedUserIDs          []string `json:"migrated_user_ids"`
	SkippedUserIDs           []string `json:"skipped_user_ids"`
	Errors                   []string `json:"errors,omitempty"`
	CrossTenantAccessCreated int      `json:"cross_tenant_access_created"`
}

// MigrateSystemAdmins migrates all system admins to the system tenant
// and grants them cross-tenant access to their original tenants
func (s *SystemAdminMigrationService) MigrateSystemAdmins(ctx context.Context) (*MigrationResult, error) {
	systemTenantID := domain.MustParseID("00000000-0000-0000-0000-000000000001")

	s.logger.Info("Starting system admin migration to system tenant")

	// Verify system tenant exists
	systemTenant, err := s.tenantRepo.FindByID(ctx, systemTenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to find system tenant: %w", err)
	}

	// Verify this is the system tenant by checking its ID
	if systemTenant.ID != systemTenantID {
		return nil, fmt.Errorf("tenant %s is not the system tenant", systemTenantID)
	}

	s.logger.Info("System tenant verified",
		domain.Field{Key: "tenant_id", Value: systemTenantID},
		domain.Field{Key: "name", Value: systemTenant.Name})

	// Find the "System Admin" role
	systemAdminRole, err := s.findSystemAdminRole(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to find System Admin role: %w", err)
	}

	s.logger.Info("System Admin role found",
		domain.Field{Key: "role_id", Value: systemAdminRole.ID},
		domain.Field{Key: "role_name", Value: systemAdminRole.Name})

	// Find all users with System Admin role who are NOT already in the system tenant
	systemAdmins, err := s.userRepo.FindActiveUsersByRole(ctx, systemAdminRole.Slug)
	if err != nil {
		return nil, fmt.Errorf("failed to find system admin users: %w", err)
	}

	result := &MigrationResult{
		TotalSystemAdmins: len(systemAdmins),
		MigratedUserIDs:   []string{},
		SkippedUserIDs:    []string{},
		Errors:            []string{},
	}

	s.logger.Info("Found system admin users",
		domain.Field{Key: "count", Value: len(systemAdmins)})

	// Migrate each system admin
	for _, admin := range systemAdmins {
		// Skip if already in system tenant
		if admin.TenantID == systemTenantID {
			s.logger.Info("User already in system tenant, skipping",
				domain.Field{Key: "user_id", Value: admin.ID},
				domain.Field{Key: "email", Value: admin.Email})
			result.SkippedCount++
			result.SkippedUserIDs = append(result.SkippedUserIDs, admin.ID.String())
			continue
		}

		originalTenantID := admin.TenantID
		s.logger.Info("Migrating system admin",
			domain.Field{Key: "user_id", Value: admin.ID},
			domain.Field{Key: "email", Value: admin.Email},
			domain.Field{Key: "from_tenant", Value: originalTenantID},
			domain.Field{Key: "to_tenant", Value: systemTenantID})

		// Move user to system tenant
		admin.TenantID = systemTenantID

		// Update user in database
		err = s.userRepo.Update(ctx, admin)
		if err != nil {
			errMsg := fmt.Sprintf("Failed to migrate user %s (%s): %v", admin.ID, admin.Email, err)
			s.logger.Error(errMsg)
			result.ErrorCount++
			result.Errors = append(result.Errors, errMsg)
			continue
		}

		result.MigratedCount++
		result.MigratedUserIDs = append(result.MigratedUserIDs, admin.ID.String())

		// Grant cross-tenant access to original tenant
		err = s.grantCrossTenantAccess(ctx, admin.ID, originalTenantID, systemTenantID)
		if err != nil {
			errMsg := fmt.Sprintf("Failed to grant cross-tenant access for user %s to tenant %s: %v",
				admin.ID, originalTenantID, err)
			s.logger.Warn(errMsg)
			result.Errors = append(result.Errors, errMsg)
		} else {
			result.CrossTenantAccessCreated++
		}

		s.logger.Info("Successfully migrated system admin",
			domain.Field{Key: "user_id", Value: admin.ID},
			domain.Field{Key: "email", Value: admin.Email},
			domain.Field{Key: "cross_tenant_access", Value: originalTenantID})
	}

	s.logger.Info("System admin migration completed",
		domain.Field{Key: "total", Value: result.TotalSystemAdmins},
		domain.Field{Key: "migrated", Value: result.MigratedCount},
		domain.Field{Key: "skipped", Value: result.SkippedCount},
		domain.Field{Key: "errors", Value: result.ErrorCount},
		domain.Field{Key: "cross_tenant_access_created", Value: result.CrossTenantAccessCreated})

	return result, nil
}

// findSystemAdminRole finds any System Admin role by slug
// We just need ANY system_admin role to query for users, regardless of tenant
func (s *SystemAdminMigrationService) findSystemAdminRole(ctx context.Context) (*userDomain.Role, error) {
	// The role slug is used to find users, so we just need to return a role
	// with the correct slug. We'll use the FindActiveUsersByRole method which
	// searches by slug across all tenants.
	//
	// For now, we'll create a minimal role object with just the slug set
	// since that's all we need for FindActiveUsersByRole
	role := &userDomain.Role{
		Slug: "system_admin",
		Name: "System Admin",
	}

	return role, nil
}

// grantCrossTenantAccess creates a cross-tenant access grant
func (s *SystemAdminMigrationService) grantCrossTenantAccess(
	ctx context.Context,
	userID domain.ID,
	targetTenantID domain.ID,
	grantedBy domain.ID,
) error {
	// Check if access already exists
	existing, err := s.crossTenantAccessRepo.FindByUserAndTarget(ctx, userID, targetTenantID)
	if err == nil && existing != nil && existing.IsValid() {
		s.logger.Info("Cross-tenant access already exists",
			domain.Field{Key: "user_id", Value: userID},
			domain.Field{Key: "target_tenant", Value: targetTenantID})
		return nil
	}

	// Create new cross-tenant access with no expiration
	access := userDomain.NewCrossTenantAccess(
		userID,
		targetTenantID,
		userDomain.CrossTenantAccessFullAdmin,
		grantedBy, // System tenant itself
		nil,       // No expiration
	)

	// Save to repository
	err = s.crossTenantAccessRepo.Create(ctx, access)
	if err != nil {
		return fmt.Errorf("failed to create cross-tenant access: %w", err)
	}

	s.logger.Info("Cross-tenant access granted",
		domain.Field{Key: "user_id", Value: userID},
		domain.Field{Key: "target_tenant", Value: targetTenantID},
		domain.Field{Key: "access_id", Value: access.ID})

	return nil
}

// GetMigrationStatus returns the current migration status without performing migration
func (s *SystemAdminMigrationService) GetMigrationStatus(ctx context.Context) (*MigrationStatusResponse, error) {
	systemTenantID := domain.MustParseID("00000000-0000-0000-0000-000000000001")

	// Find system admin role
	systemAdminRole, err := s.findSystemAdminRole(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to find System Admin role: %w", err)
	}

	// Find all system admin users
	systemAdmins, err := s.userRepo.FindActiveUsersByRole(ctx, systemAdminRole.Slug)
	if err != nil {
		return nil, fmt.Errorf("failed to find system admin users: %w", err)
	}

	status := &MigrationStatusResponse{
		TotalSystemAdmins:           len(systemAdmins),
		AlreadyInSystemTenant:       0,
		NeedsMigration:              0,
		SystemAdminsInSystemTenant:  []UserSummary{},
		SystemAdminsNeedingMigration: []UserSummary{},
	}

	for _, admin := range systemAdmins {
		summary := UserSummary{
			UserID:   admin.ID.String(),
			Email:    admin.Email.String(),
			FullName: fmt.Sprintf("%s %s", admin.FirstName, admin.LastName),
			TenantID: admin.TenantID.String(),
		}

		if admin.TenantID == systemTenantID {
			status.AlreadyInSystemTenant++
			status.SystemAdminsInSystemTenant = append(status.SystemAdminsInSystemTenant, summary)
		} else {
			status.NeedsMigration++
			status.SystemAdminsNeedingMigration = append(status.SystemAdminsNeedingMigration, summary)
		}
	}

	return status, nil
}

// MigrationStatusResponse represents the current migration status
type MigrationStatusResponse struct {
	TotalSystemAdmins            int           `json:"total_system_admins"`
	AlreadyInSystemTenant        int           `json:"already_in_system_tenant"`
	NeedsMigration               int           `json:"needs_migration"`
	SystemAdminsInSystemTenant   []UserSummary `json:"system_admins_in_system_tenant"`
	SystemAdminsNeedingMigration []UserSummary `json:"system_admins_needing_migration"`
}

// UserSummary represents a user summary for migration status
type UserSummary struct {
	UserID   string `json:"user_id"`
	Email    string `json:"email"`
	FullName string `json:"full_name"`
	TenantID string `json:"tenant_id"`
}