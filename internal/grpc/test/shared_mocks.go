package test

import (
	"context"
	"time"

	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/domain"
)

// MockUserRepository implements userDomain.UserRepository for testing
type MockUserRepository struct {
	users map[string]*userDomain.User
}

func NewMockUserRepository() *MockUserRepository {
	return &MockUserRepository{
		users: make(map[string]*userDomain.User),
	}
}

func (m *MockUserRepository) FindByID(ctx context.Context, id domain.ID) (*userDomain.User, error) {
	if user, exists := m.users[id.String()]; exists {
		return user, nil
	}
	return nil, domain.NewDomainError("not_found", "user not found")
}

func (m *MockUserRepository) FindByEmail(ctx context.Context, email domain.Email, tenantID domain.ID) (*userDomain.User, error) {
	for _, user := range m.users {
		if user.GetEmail() == email && user.GetTenantID() == tenantID {
			return user, nil
		}
	}
	return nil, domain.NewDomainError("not_found", "user not found")
}

func (m *MockUserRepository) FindByEmailGlobal(ctx context.Context, email domain.Email) (*userDomain.User, error) {
	for _, user := range m.users {
		if user.GetEmail() == email {
			return user, nil
		}
	}
	return nil, domain.NewDomainError("not_found", "user not found")
}

func (m *MockUserRepository) FindAllByEmail(ctx context.Context, email domain.Email) ([]*userDomain.User, error) {
	return nil, nil
}

func (m *MockUserRepository) FindByTenantID(ctx context.Context, tenantID domain.ID) ([]*userDomain.User, error) {
	var result []*userDomain.User
	for _, user := range m.users {
		if user.GetTenantID() == tenantID {
			result = append(result, user)
		}
	}
	return result, nil
}

func (m *MockUserRepository) List(ctx context.Context, limit, offset int) ([]*userDomain.User, error) {
	var result []*userDomain.User
	count := 0
	for _, user := range m.users {
		if count >= offset {
			result = append(result, user)
			if len(result) >= limit {
				break
			}
		}
		count++
	}
	return result, nil
}

func (m *MockUserRepository) Count(ctx context.Context) (int64, error) {
	return int64(len(m.users)), nil
}

func (m *MockUserRepository) FindActiveUsersByRole(ctx context.Context, roleSlug string) ([]*userDomain.User, error) {
	var result []*userDomain.User
	for _, user := range m.users {
		if user.Status == userDomain.UserStatusActive && user.HasRole(roleSlug) {
			result = append(result, user)
		}
	}
	return result, nil
}

func (m *MockUserRepository) UpdateLastLoginAt(ctx context.Context, userID domain.ID) error {
	if user, exists := m.users[userID.String()]; exists {
		now := time.Now()
		user.LastLoginAt = &now
		return nil
	}
	return domain.NewDomainError("not_found", "user not found")
}

func (m *MockUserRepository) Create(ctx context.Context, user *userDomain.User) error {
	m.users[user.GetID().String()] = user
	return nil
}

func (m *MockUserRepository) Update(ctx context.Context, user *userDomain.User) error {
	if _, exists := m.users[user.GetID().String()]; exists {
		m.users[user.GetID().String()] = user
		return nil
	}
	return domain.NewDomainError("not_found", "user not found")
}

func (m *MockUserRepository) Delete(ctx context.Context, id domain.ID) error {
	if _, exists := m.users[id.String()]; exists {
		delete(m.users, id.String())
		return nil
	}
	return domain.NewDomainError("not_found", "user not found")
}

func (m *MockUserRepository) FindByIDs(ctx context.Context, ids []domain.ID) ([]*userDomain.User, error) {
	var result []*userDomain.User
	for _, id := range ids {
		if user, exists := m.users[id.String()]; exists {
			result = append(result, user)
		}
	}
	return result, nil
}

func (m *MockUserRepository) AddRole(ctx context.Context, user *userDomain.User, role *userDomain.Role) error {
	user.Roles = append(user.Roles, *role)
	return nil
}

func (m *MockUserRepository) RemoveRoleAssociation(ctx context.Context, user *userDomain.User, role *userDomain.Role) error {
	for i, r := range user.Roles {
		if r.ID == role.ID {
			user.Roles = append(user.Roles[:i], user.Roles[i+1:]...)
			break
		}
	}
	return nil
}

// MockRoleRepository implements userDomain.RoleRepository for testing
type MockRoleRepository struct {
	roles map[string]*userDomain.Role
}

func NewMockRoleRepository() *MockRoleRepository {
	return &MockRoleRepository{
		roles: make(map[string]*userDomain.Role),
	}
}

func (m *MockRoleRepository) FindByID(ctx context.Context, id domain.ID) (*userDomain.Role, error) {
	if role, exists := m.roles[id.String()]; exists {
		return role, nil
	}
	return nil, domain.NewDomainError("not_found", "role not found")
}

func (m *MockRoleRepository) FindByName(ctx context.Context, name string) (*userDomain.Role, error) {
	for _, role := range m.roles {
		if role.Name == name {
			return role, nil
		}
	}
	return nil, domain.NewDomainError("not_found", "role not found")
}

func (m *MockRoleRepository) FindBySlug(ctx context.Context, tenantID domain.ID, slug string) (*userDomain.Role, error) {
	for _, role := range m.roles {
		if role.Slug == slug && role.GetTenantID() == tenantID {
			return role, nil
		}
	}
	return nil, domain.NewDomainError("not_found", "role not found")
}

func (m *MockRoleRepository) List(ctx context.Context, tenantID domain.ID) ([]*userDomain.Role, error) {
	var result []*userDomain.Role
	for _, role := range m.roles {
		if role.GetTenantID() == tenantID {
			result = append(result, role)
		}
	}
	return result, nil
}

func (m *MockRoleRepository) Create(ctx context.Context, role *userDomain.Role) error {
	m.roles[role.GetID().String()] = role
	return nil
}

func (m *MockRoleRepository) Update(ctx context.Context, role *userDomain.Role) error {
	if _, exists := m.roles[role.GetID().String()]; exists {
		m.roles[role.GetID().String()] = role
		return nil
	}
	return domain.NewDomainError("not_found", "role not found")
}

func (m *MockRoleRepository) Delete(ctx context.Context, id domain.ID) error {
	if _, exists := m.roles[id.String()]; exists {
		delete(m.roles, id.String())
		return nil
	}
	return domain.NewDomainError("not_found", "role not found")
}