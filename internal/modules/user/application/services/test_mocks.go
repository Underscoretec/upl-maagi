package services

import (
	"context"

	"github.com/stretchr/testify/mock"

	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/domain"
)

// Common mock types used across multiple test files in the services package
// This prevents duplicate declarations

// MockUserRepository is a mock implementation of UserRepository
type MockUserRepository struct {
	mock.Mock
}

func (m *MockUserRepository) FindByID(ctx context.Context, id domain.ID) (*userDomain.User, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*userDomain.User), args.Error(1)
}

func (m *MockUserRepository) FindByEmail(ctx context.Context, email domain.Email, tenantID domain.ID) (*userDomain.User, error) {
	args := m.Called(ctx, email, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*userDomain.User), args.Error(1)
}

func (m *MockUserRepository) Create(ctx context.Context, user *userDomain.User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}

func (m *MockUserRepository) Update(ctx context.Context, user *userDomain.User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}

func (m *MockUserRepository) Delete(ctx context.Context, id domain.ID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockUserRepository) List(ctx context.Context, limit, offset int) ([]*userDomain.User, error) {
	args := m.Called(ctx, limit, offset)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*userDomain.User), args.Error(1)
}

func (m *MockUserRepository) AssignRoleToUser(ctx context.Context, userID, roleID domain.ID) error {
	args := m.Called(ctx, userID, roleID)
	return args.Error(0)
}

func (m *MockUserRepository) RemoveRoleFromUser(ctx context.Context, userID, roleID domain.ID) error {
	args := m.Called(ctx, userID, roleID)
	return args.Error(0)
}

func (m *MockUserRepository) GetUserRoles(ctx context.Context, userID domain.ID) ([]userDomain.Role, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]userDomain.Role), args.Error(1)
}

func (m *MockUserRepository) FindByTenantID(ctx context.Context, tenantID domain.ID) ([]*userDomain.User, error) {
	args := m.Called(ctx, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*userDomain.User), args.Error(1)
}

func (m *MockUserRepository) FindByDepartment(ctx context.Context, tenantID, departmentID domain.ID) ([]*userDomain.User, error) {
	args := m.Called(ctx, tenantID, departmentID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*userDomain.User), args.Error(1)
}

func (m *MockUserRepository) UpdateLastLoginAt(ctx context.Context, userID domain.ID) error {
	args := m.Called(ctx, userID)
	return args.Error(0)
}

func (m *MockUserRepository) AddRole(ctx context.Context, user *userDomain.User, role *userDomain.Role) error {
	args := m.Called(ctx, user, role)
	return args.Error(0)
}

func (m *MockUserRepository) RemoveRoleAssociation(ctx context.Context, user *userDomain.User, role *userDomain.Role) error {
	args := m.Called(ctx, user, role)
	return args.Error(0)
}

// MockRoleRepository is a mock implementation of RoleRepository
type MockRoleRepository struct {
	mock.Mock
}

func (m *MockRoleRepository) FindByID(ctx context.Context, id domain.ID) (*userDomain.Role, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*userDomain.Role), args.Error(1)
}

func (m *MockRoleRepository) FindBySlug(ctx context.Context, tenantID domain.ID, slug string) (*userDomain.Role, error) {
	args := m.Called(ctx, tenantID, slug)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*userDomain.Role), args.Error(1)
}

func (m *MockRoleRepository) FindByName(ctx context.Context, name string) (*userDomain.Role, error) {
	args := m.Called(ctx, name)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*userDomain.Role), args.Error(1)
}

func (m *MockRoleRepository) FindByTenantID(ctx context.Context, tenantID domain.ID) ([]*userDomain.Role, error) {
	args := m.Called(ctx, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*userDomain.Role), args.Error(1)
}

func (m *MockRoleRepository) Create(ctx context.Context, role *userDomain.Role) error {
	args := m.Called(ctx, role)
	return args.Error(0)
}

func (m *MockRoleRepository) Update(ctx context.Context, role *userDomain.Role) error {
	args := m.Called(ctx, role)
	return args.Error(0)
}

func (m *MockRoleRepository) Delete(ctx context.Context, id domain.ID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockRoleRepository) AssignPermission(ctx context.Context, roleID domain.ID, permission userDomain.Permission) error {
	args := m.Called(ctx, roleID, permission)
	return args.Error(0)
}

func (m *MockRoleRepository) AttachPermissionByID(ctx context.Context, roleID, permissionID domain.ID) error {
	args := m.Called(ctx, roleID, permissionID)
	return args.Error(0)
}

func (m *MockRoleRepository) ListAttachedPermissionIDs(ctx context.Context, roleID domain.ID) ([]domain.ID, error) {
	args := m.Called(ctx, roleID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]domain.ID), args.Error(1)
}

func (m *MockRoleRepository) RemovePermission(ctx context.Context, roleID, permissionID domain.ID) error {
	args := m.Called(ctx, roleID, permissionID)
	return args.Error(0)
}

func (m *MockRoleRepository) GetRolePermissions(ctx context.Context, roleID domain.ID) ([]userDomain.Permission, error) {
	args := m.Called(ctx, roleID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]userDomain.Permission), args.Error(1)
}

func (m *MockUserRepository) Count(ctx context.Context) (int64, error) {
	args := m.Called(ctx)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockUserRepository) CountAgencyStaff(ctx context.Context, tenantID domain.ID) (int64, error) {
	args := m.Called(ctx, tenantID)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockUserRepository) FindActiveUsersByRole(ctx context.Context, roleSlug string) ([]*userDomain.User, error) {
	args := m.Called(ctx, roleSlug)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*userDomain.User), args.Error(1)
}

func (m *MockUserRepository) FindByIDs(ctx context.Context, ids []domain.ID) ([]*userDomain.User, error) {
	args := m.Called(ctx, ids)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*userDomain.User), args.Error(1)
}

func (m *MockUserRepository) FindByEmailGlobal(ctx context.Context, email domain.Email) (*userDomain.User, error) {
	args := m.Called(ctx, email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*userDomain.User), args.Error(1)
}

func (m *MockUserRepository) FindAllByEmail(ctx context.Context, email domain.Email) ([]*userDomain.User, error) {
	args := m.Called(ctx, email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*userDomain.User), args.Error(1)
}

func (m *MockRoleRepository) FindByCategory(ctx context.Context, tenantID domain.ID, category string) ([]*userDomain.Role, error) {
	args := m.Called(ctx, tenantID, category)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*userDomain.Role), args.Error(1)
}

func (m *MockRoleRepository) GetEffectivePermissions(ctx context.Context, roleID domain.ID) ([]string, error) {
	args := m.Called(ctx, roleID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]string), args.Error(1)
}

func (m *MockRoleRepository) ListRolePermissionsBypassRLS(ctx context.Context, roleID domain.ID) ([]userDomain.Permission, error) {
	args := m.Called(ctx, roleID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]userDomain.Permission), args.Error(1)
}

func (m *MockRoleRepository) FindSystemRoles(ctx context.Context) ([]*userDomain.Role, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*userDomain.Role), args.Error(1)
}

func (m *MockRoleRepository) GetUserCountsByRoleIDs(ctx context.Context, tenantID domain.ID, roleIDs []domain.ID) (map[domain.ID]int, error) {
	args := m.Called(ctx, tenantID, roleIDs)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(map[domain.ID]int), args.Error(1)
}

func (m *MockRoleRepository) GetPermissionCountsByRoleIDs(ctx context.Context, roleIDs []domain.ID) (map[domain.ID]int, error) {
	args := m.Called(ctx, roleIDs)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(map[domain.ID]int), args.Error(1)
}

func (m *MockRoleRepository) List(ctx context.Context, limit, offset int) ([]*userDomain.Role, error) {
	args := m.Called(ctx, limit, offset)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*userDomain.Role), args.Error(1)
}

func (m *MockRoleRepository) FindGlobalRoles(ctx context.Context) ([]*userDomain.Role, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*userDomain.Role), args.Error(1)
}

// MockPermissionRepository is a mock implementation of PermissionRepository
type MockPermissionRepository struct {
	mock.Mock
}

func (m *MockPermissionRepository) FindBySlug(ctx context.Context, slug string) (*userDomain.Permission, error) {
	args := m.Called(ctx, slug)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*userDomain.Permission), args.Error(1)
}

func (m *MockPermissionRepository) FindBySlugBypassRLS(ctx context.Context, slug string) (*userDomain.Permission, error) {
	args := m.Called(ctx, slug)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*userDomain.Permission), args.Error(1)
}

func (m *MockPermissionRepository) FindByID(ctx context.Context, id domain.ID) (*userDomain.Permission, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*userDomain.Permission), args.Error(1)
}

func (m *MockPermissionRepository) Create(ctx context.Context, permission *userDomain.Permission) error {
	args := m.Called(ctx, permission)
	return args.Error(0)
}

func (m *MockPermissionRepository) Update(ctx context.Context, permission *userDomain.Permission) error {
	args := m.Called(ctx, permission)
	return args.Error(0)
}

func (m *MockPermissionRepository) Delete(ctx context.Context, id domain.ID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockPermissionRepository) List(ctx context.Context, limit, offset int) ([]*userDomain.Permission, error) {
	args := m.Called(ctx, limit, offset)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*userDomain.Permission), args.Error(1)
}

func (m *MockPermissionRepository) FindByCategory(ctx context.Context, category string) ([]*userDomain.Permission, error) {
	args := m.Called(ctx, category)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*userDomain.Permission), args.Error(1)
}

// MockEventBus is a mock implementation of EventBus
type MockEventBus struct {
	mock.Mock
}

func (m *MockEventBus) Publish(ctx context.Context, event domain.DomainEvent) error {
	args := m.Called(ctx, event)
	return args.Error(0)
}

func (m *MockEventBus) Subscribe(eventType string, handler domain.EventHandler) error {
	args := m.Called(eventType, handler)
	return args.Error(0)
}

func (m *MockEventBus) Close() error {
	args := m.Called()
	return args.Error(0)
}

// MockLogger is a mock implementation of Logger
type MockLogger struct {
	mock.Mock
}

func (m *MockLogger) Debug(msg string, fields ...domain.Field) {
	args := make([]interface{}, len(fields)+1)
	args[0] = msg
	for i, field := range fields {
		args[i+1] = field
	}
	m.Called(args...)
}

func (m *MockLogger) Info(msg string, fields ...domain.Field) {
	args := make([]interface{}, len(fields)+1)
	args[0] = msg
	for i, field := range fields {
		args[i+1] = field
	}
	m.Called(args...)
}

func (m *MockLogger) Warn(msg string, fields ...domain.Field) {
	args := make([]interface{}, len(fields)+1)
	args[0] = msg
	for i, field := range fields {
		args[i+1] = field
	}
	m.Called(args...)
}

func (m *MockLogger) Error(msg string, fields ...domain.Field) {
	args := make([]interface{}, len(fields)+1)
	args[0] = msg
	for i, field := range fields {
		args[i+1] = field
	}
	m.Called(args...)
}

func (m *MockLogger) Fatal(msg string, fields ...domain.Field) {
	args := make([]interface{}, len(fields)+1)
	args[0] = msg
	for i, field := range fields {
		args[i+1] = field
	}
	m.Called(args...)
}

func (m *MockLogger) With(fields ...domain.Field) domain.Logger {
	args := make([]interface{}, len(fields))
	for i, field := range fields {
		args[i] = field
	}
	retArgs := m.Called(args...)
	if retArgs.Get(0) == nil {
		return m
	}
	return retArgs.Get(0).(domain.Logger)
}
