package domain

import (
	"fmt"

	"maagi/internal/shared/domain"
)

// SystemTenantID is the well-known UUID for the MAAGI system administration tenant
var SystemTenantID = domain.MustParseID("00000000-0000-0000-0000-000000000001")

// ValidateUserRoleAssignment validates that a role can be assigned to a user
// based on tenant alignment and role category rules
func ValidateUserRoleAssignment(user *User, role Role) error {
	userTenantID := user.GetTenantID()
	roleTenantID := role.TenantID

	// Rule 1: System roles (category = "system", is_system = true) should only
	// be assigned to users in the system tenant
	if role.IsSystem && role.Category == "system" {
		if userTenantID != SystemTenantID {
			return domain.NewDomainError(
				"invalid_system_role_assignment",
				fmt.Sprintf(
					"system role '%s' can only be assigned to users in the system tenant (MAAGI System Administration). User belongs to tenant %s",
					role.Name,
					userTenantID.String(),
				),
			)
		}
	}

	// Rule 2: Regular tenant roles should match the user's tenant
	// (unless it's a shared template role, which we allow for flexibility)
	if !role.IsSystem || role.Category != "system" {
		if roleTenantID != userTenantID {
			// This is a warning case - allow it but could be logged
			// Some roles might be templates that can be assigned across tenants
			// We only enforce strict matching for non-system roles
			if role.Category == "agency" || role.Category == "external" || role.Category == "service" {
				// Check if this is a cross-tenant assignment for a regular role
				// Allow only if both are non-system tenants (for flexibility in role templates)
				if userTenantID != SystemTenantID && roleTenantID != SystemTenantID {
					// This might be a shared role template - allow but validate same business logic
					// The database trigger will log this as a warning
				} else {
					return domain.NewDomainError(
						"invalid_tenant_role_assignment",
						fmt.Sprintf(
							"role '%s' from tenant %s cannot be assigned to user from different tenant %s",
							role.Name,
							roleTenantID.String(),
							userTenantID.String(),
						),
					)
				}
			}
		}
	}

	// Rule 3: Platform Administrator role requires system tenant user
	if role.Slug == "platform_admin" {
		if userTenantID != SystemTenantID {
			return domain.NewDomainError(
				"invalid_platform_admin_assignment",
				fmt.Sprintf(
					"Platform Administrator role can only be assigned to users in the system tenant. User %s belongs to tenant %s",
					user.Email.String(),
					userTenantID.String(),
				),
			)
		}
	}

	return nil
}

// ValidateUserRoleRemoval validates that a role can be removed from a user
func ValidateUserRoleRemoval(user *User, roleID domain.ID) error {
	// Check if removing this role would leave the user with no roles
	if len(user.Roles) == 1 {
		for _, role := range user.Roles {
			if role.ID == roleID {
				// Allow removal but caller should handle assigning a default role
				// We don't enforce "must have at least one role" at domain level
				// This is a business rule that should be enforced at application level
				break
			}
		}
	}

	return nil
}

// IsSystemTenant checks if the given tenant ID is the system tenant
func IsSystemTenant(tenantID domain.ID) bool {
	return tenantID == SystemTenantID
}

// ValidateRoleForTenant validates that a role is appropriate for a tenant
func ValidateRoleForTenant(role Role, tenantID domain.ID) error {
	// System roles can only exist in system tenant
	if role.IsSystem && role.Category == "system" {
		if role.TenantID != SystemTenantID {
			return domain.NewDomainError(
				"invalid_system_role_tenant",
				fmt.Sprintf(
					"system role '%s' must be owned by system tenant, but is owned by tenant %s",
					role.Name,
					role.TenantID.String(),
				),
			)
		}
	}

	// Agency/external/service roles should belong to the tenant they're used in
	if role.Category != "system" && !role.IsSystem {
		if role.TenantID != tenantID && role.TenantID != SystemTenantID {
			// Warning: cross-tenant role usage for non-system roles
			// This might be okay for shared templates, but worth logging
		}
	}

	return nil
}

// GetRecommendedRoleForUser suggests appropriate roles based on user context
func GetRecommendedRoleForUser(user *User) []string {
	userTenantID := user.GetTenantID()

	if IsSystemTenant(userTenantID) {
		// System tenant users
		return []string{"platform_admin", "system_operator"}
	}

	// Regular tenant users
	return []string{"agency_admin", "agency_manager", "agent", "property_manager"}
}
