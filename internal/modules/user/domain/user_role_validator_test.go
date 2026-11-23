package domain

import (
	"testing"

	"maagi/internal/shared/domain"
)

func TestValidateUserRoleAssignment(t *testing.T) {
	// Test system tenant ID
	systemTenantID := domain.MustParseID("00000000-0000-0000-0000-000000000001")
	regularTenantID := domain.MustParseID("550e8400-e29b-41d4-a716-446655440001")

	email, _ := domain.NewEmail("test@example.com")

	tests := []struct {
		name        string
		user        *User
		role        Role
		expectError bool
		errorCode   string
	}{
		{
			name: "System role assigned to system tenant user - VALID",
			user: &User{
				AggregateRoot: domain.AggregateRoot{
					Entity: domain.Entity{
						ID:       domain.NewID(),
						TenantID: systemTenantID,
					},
				},
				Email: email,
			},
			role: Role{
				AggregateRoot: domain.AggregateRoot{
					Entity: domain.Entity{
						ID:       domain.NewID(),
						TenantID: systemTenantID,
					},
				},
				Name:     "Platform Administrator",
				Slug:     "platform_admin",
				Category: "system",
				IsSystem: true,
			},
			expectError: false,
		},
		{
			name: "System role assigned to regular tenant user - INVALID",
			user: &User{
				AggregateRoot: domain.AggregateRoot{
					Entity: domain.Entity{
						ID:       domain.NewID(),
						TenantID: regularTenantID,
					},
				},
				Email: email,
			},
			role: Role{
				AggregateRoot: domain.AggregateRoot{
					Entity: domain.Entity{
						ID:       domain.NewID(),
						TenantID: systemTenantID,
					},
				},
				Name:     "Platform Administrator",
				Slug:     "platform_admin",
				Category: "system",
				IsSystem: true,
			},
			expectError: true,
			errorCode:   "invalid_system_role_assignment",
		},
		{
			name: "Agency role assigned to same tenant user - VALID",
			user: &User{
				AggregateRoot: domain.AggregateRoot{
					Entity: domain.Entity{
						ID:       domain.NewID(),
						TenantID: regularTenantID,
					},
				},
				Email: email,
			},
			role: Role{
				AggregateRoot: domain.AggregateRoot{
					Entity: domain.Entity{
						ID:       domain.NewID(),
						TenantID: regularTenantID,
					},
				},
				Name:     "Agency Administrator",
				Slug:     "agency_admin",
				Category: "agency",
				IsSystem: false,
			},
			expectError: false,
		},
		{
			name: "Platform admin slug assigned to regular tenant - INVALID",
			user: &User{
				AggregateRoot: domain.AggregateRoot{
					Entity: domain.Entity{
						ID:       domain.NewID(),
						TenantID: regularTenantID,
					},
				},
				Email: email,
			},
			role: Role{
				AggregateRoot: domain.AggregateRoot{
					Entity: domain.Entity{
						ID:       domain.NewID(),
						TenantID: systemTenantID,
					},
				},
				Name:     "Platform Administrator",
				Slug:     "platform_admin",
				Category: "system",
				IsSystem: true,
			},
			expectError: true,
			errorCode:   "invalid_system_role_assignment", // First check fires first
		},
		{
			name: "External role assigned to same tenant user - VALID",
			user: &User{
				AggregateRoot: domain.AggregateRoot{
					Entity: domain.Entity{
						ID:       domain.NewID(),
						TenantID: regularTenantID,
					},
				},
				Email: email,
			},
			role: Role{
				AggregateRoot: domain.AggregateRoot{
					Entity: domain.Entity{
						ID:       domain.NewID(),
						TenantID: regularTenantID,
					},
				},
				Name:     "Property Owner",
				Slug:     "property_owner",
				Category: "external",
				IsSystem: false,
			},
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateUserRoleAssignment(tt.user, tt.role)

			if tt.expectError {
				if err == nil {
					t.Errorf("Expected error but got none")
					return
				}

				if domainErr, ok := err.(*domain.DomainError); ok {
					if tt.errorCode != "" && domainErr.Type != tt.errorCode {
						t.Errorf("Expected error code '%s', got '%s'", tt.errorCode, domainErr.Type)
					}
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error: %v", err)
				}
			}
		})
	}
}

func TestIsSystemTenant(t *testing.T) {
	systemTenantID := domain.MustParseID("00000000-0000-0000-0000-000000000001")
	regularTenantID := domain.MustParseID("550e8400-e29b-41d4-a716-446655440001")

	tests := []struct {
		name     string
		tenantID domain.ID
		expected bool
	}{
		{
			name:     "System tenant ID",
			tenantID: systemTenantID,
			expected: true,
		},
		{
			name:     "Regular tenant ID",
			tenantID: regularTenantID,
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IsSystemTenant(tt.tenantID)
			if result != tt.expected {
				t.Errorf("Expected %v, got %v", tt.expected, result)
			}
		})
	}
}

func TestValidateRoleForTenant(t *testing.T) {
	systemTenantID := domain.MustParseID("00000000-0000-0000-0000-000000000001")
	regularTenantID := domain.MustParseID("550e8400-e29b-41d4-a716-446655440001")

	tests := []struct {
		name        string
		role        Role
		tenantID    domain.ID
		expectError bool
	}{
		{
			name: "System role in system tenant - VALID",
			role: Role{
				AggregateRoot: domain.AggregateRoot{
					Entity: domain.Entity{
						ID:       domain.NewID(),
						TenantID: systemTenantID,
					},
				},
				Name:     "Platform Administrator",
				Slug:     "platform_admin",
				Category: "system",
				IsSystem: true,
			},
			tenantID:    systemTenantID,
			expectError: false,
		},
		{
			name: "System role in regular tenant - INVALID",
			role: Role{
				AggregateRoot: domain.AggregateRoot{
					Entity: domain.Entity{
						ID:       domain.NewID(),
						TenantID: regularTenantID,
					},
				},
				Name:         "Platform Administrator",
				Slug:         "platform_admin",
				Category:     "system",
				IsSystem: true,
			},
			tenantID:    regularTenantID,
			expectError: true,
		},
		{
			name: "Agency role in same tenant - VALID",
			role: Role{
				AggregateRoot: domain.AggregateRoot{
					Entity: domain.Entity{
						ID:       domain.NewID(),
						TenantID: regularTenantID,
					},
				},
				Name:         "Agency Admin",
				Slug:         "agency_admin",
				Category:     "agency",
				IsSystem: false,
			},
			tenantID:    regularTenantID,
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateRoleForTenant(tt.role, tt.tenantID)

			if tt.expectError && err == nil {
				t.Error("Expected error but got none")
			}

			if !tt.expectError && err != nil {
				t.Errorf("Unexpected error: %v", err)
			}
		})
	}
}

func TestGetRecommendedRoleForUser(t *testing.T) {
	systemTenantID := domain.MustParseID("00000000-0000-0000-0000-000000000001")
	regularTenantID := domain.MustParseID("550e8400-e29b-41d4-a716-446655440001")

	email, _ := domain.NewEmail("test@example.com")

	tests := []struct {
		name     string
		user     *User
		expected []string
	}{
		{
			name: "System tenant user recommendations",
			user: &User{
				AggregateRoot: domain.AggregateRoot{
					Entity: domain.Entity{
						ID:       domain.NewID(),
						TenantID: systemTenantID,
					},
				},
				Email: email,
			},
			expected: []string{"platform_admin", "system_operator"},
		},
		{
			name: "Regular tenant user recommendations",
			user: &User{
				AggregateRoot: domain.AggregateRoot{
					Entity: domain.Entity{
						ID:       domain.NewID(),
						TenantID: regularTenantID,
					},
				},
				Email: email,
			},
			expected: []string{"agency_admin", "agency_manager", "agent", "property_manager"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := GetRecommendedRoleForUser(tt.user)

			if len(result) != len(tt.expected) {
				t.Errorf("Expected %d recommendations, got %d", len(tt.expected), len(result))
				return
			}

			for i, expected := range tt.expected {
				if result[i] != expected {
					t.Errorf("At index %d: expected %s, got %s", i, expected, result[i])
				}
			}
		})
	}
}

func TestUser_AddRole_WithValidation(t *testing.T) {
	systemTenantID := domain.MustParseID("00000000-0000-0000-0000-000000000001")
	regularTenantID := domain.MustParseID("550e8400-e29b-41d4-a716-446655440001")

	email, _ := domain.NewEmail("test@example.com")

	t.Run("Adding system role to regular tenant user fails", func(t *testing.T) {
		user := &User{
			AggregateRoot: domain.AggregateRoot{
				Entity: domain.Entity{
					ID:       domain.NewID(),
					TenantID: regularTenantID,
				},
			},
			Email: email,
			Roles: []Role{},
		}

		platformAdminRole := Role{
			AggregateRoot: domain.AggregateRoot{
				Entity: domain.Entity{
					ID:       domain.NewID(),
					TenantID: systemTenantID,
				},
			},
			Name:         "Platform Administrator",
			Slug:         "platform_admin",
			Category:     "system",
			IsSystem: true,
		}

		err := user.AddRole(platformAdminRole)
		if err == nil {
			t.Error("Expected error when adding system role to regular tenant user")
		}
	})

	t.Run("Adding agency role to same tenant user succeeds", func(t *testing.T) {
		user := &User{
			AggregateRoot: domain.AggregateRoot{
				Entity: domain.Entity{
					ID:       domain.NewID(),
					TenantID: regularTenantID,
				},
			},
			Email: email,
			Roles: []Role{},
		}

		agencyAdminRole := Role{
			AggregateRoot: domain.AggregateRoot{
				Entity: domain.Entity{
					ID:       domain.NewID(),
					TenantID: regularTenantID,
				},
			},
			Name:         "Agency Administrator",
			Slug:         "agency_admin",
			Category:     "agency",
			IsSystem: false,
		}

		err := user.AddRole(agencyAdminRole)
		if err != nil {
			t.Errorf("Unexpected error when adding agency role to same tenant user: %v", err)
		}

		if len(user.Roles) != 1 {
			t.Errorf("Expected 1 role, got %d", len(user.Roles))
		}
	})

	t.Run("Adding system role to system tenant user succeeds", func(t *testing.T) {
		user := &User{
			AggregateRoot: domain.AggregateRoot{
				Entity: domain.Entity{
					ID:       domain.NewID(),
					TenantID: systemTenantID,
				},
			},
			Email: email,
			Roles: []Role{},
		}

		platformAdminRole := Role{
			AggregateRoot: domain.AggregateRoot{
				Entity: domain.Entity{
					ID:       domain.NewID(),
					TenantID: systemTenantID,
				},
			},
			Name:         "Platform Administrator",
			Slug:         "platform_admin",
			Category:     "system",
			IsSystem: true,
		}

		err := user.AddRole(platformAdminRole)
		if err != nil {
			t.Errorf("Unexpected error when adding system role to system tenant user: %v", err)
		}

		if len(user.Roles) != 1 {
			t.Errorf("Expected 1 role, got %d", len(user.Roles))
		}
	})
}
