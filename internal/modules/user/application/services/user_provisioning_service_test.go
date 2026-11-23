package services

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	tenantDomain "maagi/internal/modules/tenant/domain"
	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/outbox"
	"maagi/internal/shared/infrastructure/messaging/outbox/outboxtest"
	"maagi/internal/shared/repositories"
)

// fakeProvisioningTxWriter implements userProvisioningTxWriter against a real
// (SQLite) gorm handle so the service tests keep exercising the actual
// transaction + outbox persistence. It mirrors repositories.UserProvisioningTxWriter,
// which the in-package test cannot import (repositories imports this package).
type fakeProvisioningTxWriter struct {
	userRepo       repositories.UserRepository
	activationRepo ActivationCodeRepository
	membershipRepo userDomain.TenantMembershipRepository
	outboxStore    outbox.Writer
}

func newFakeProvisioningTxWriter(userRepo repositories.UserRepository, activationRepo ActivationCodeRepository, membershipRepo userDomain.TenantMembershipRepository, outboxStore outbox.Writer) *fakeProvisioningTxWriter {
	return &fakeProvisioningTxWriter{userRepo: userRepo, activationRepo: activationRepo, membershipRepo: membershipRepo, outboxStore: outboxStore}
}

// runInTx runs fn directly. It replaces the retired shared
// database.RunInTransaction (GORM); the mock repos and fake outbox these tests
// use don't enlist via context or a tx handle, so a direct call preserves the
// commit/rollback semantics the tests assert.
func (w *fakeProvisioningTxWriter) runInTx(ctx context.Context, fn func(ctx context.Context) error) error {
	return fn(ctx)
}

func (w *fakeProvisioningTxWriter) saveEvents(txCtx context.Context, events []domain.DomainEvent) error {
	for _, event := range events {
		if err := w.outboxStore.SaveEventCtx(txCtx, event); err != nil {
			return fmt.Errorf("failed to save event to outbox: %w", err)
		}
	}
	return nil
}

func (w *fakeProvisioningTxWriter) CreateUserWithActivation(ctx context.Context, user *userDomain.User, activationCode *userDomain.ActivationCode, events []domain.DomainEvent) error {
	return w.runInTx(ctx, func(txCtx context.Context) error {
		if err := w.userRepo.Create(txCtx, user); err != nil {
			return fmt.Errorf("failed to save user: %w", err)
		}
		if activationCode != nil {
			if err := w.activationRepo.Save(txCtx, activationCode); err != nil {
				return fmt.Errorf("failed to save activation code: %w", err)
			}
		}
		return w.saveEvents(txCtx, events)
	})
}

func (w *fakeProvisioningTxWriter) ActivateUser(ctx context.Context, tenantID string, user *userDomain.User, activationCode *userDomain.ActivationCode, events []domain.DomainEvent) error {
	// SQLite test handle has no RLS; a plain transaction is equivalent here.
	_ = tenantID
	return w.runInTx(ctx, func(txCtx context.Context) error {
		if err := w.userRepo.Update(txCtx, user); err != nil {
			return fmt.Errorf("error saving activated user: %w", err)
		}
		if err := w.activationRepo.Save(txCtx, activationCode); err != nil {
			return fmt.Errorf("error saving used activation code: %w", err)
		}
		return w.saveEvents(txCtx, events)
	})
}

func (w *fakeProvisioningTxWriter) CreateMembership(ctx context.Context, membership *userDomain.TenantMembership) error {
	return w.runInTx(ctx, func(txCtx context.Context) error {
		if err := w.membershipRepo.Create(txCtx, membership); err != nil {
			return fmt.Errorf("failed to create membership: %w", err)
		}
		return nil
	})
}

func (w *fakeProvisioningTxWriter) SaveActivationWithEvents(ctx context.Context, activationCode *userDomain.ActivationCode, events []domain.DomainEvent) error {
	return w.runInTx(ctx, func(txCtx context.Context) error {
		if err := w.activationRepo.Save(txCtx, activationCode); err != nil {
			return fmt.Errorf("failed to save activation code: %w", err)
		}
		return w.saveEvents(txCtx, events)
	})
}

// Mock implementations for testing

type MockUserRepositoryForProvisioning struct {
	mock.Mock
}

func (m *MockUserRepositoryForProvisioning) Create(ctx context.Context, user *userDomain.User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}

func (m *MockUserRepositoryForProvisioning) Update(ctx context.Context, user *userDomain.User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}

func (m *MockUserRepositoryForProvisioning) FindByID(ctx context.Context, id domain.ID) (*userDomain.User, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*userDomain.User), args.Error(1)
}

func (m *MockUserRepositoryForProvisioning) FindByEmail(ctx context.Context, email domain.Email, tenantID domain.ID) (*userDomain.User, error) {
	args := m.Called(ctx, email, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*userDomain.User), args.Error(1)
}

func (m *MockUserRepositoryForProvisioning) FindByTenantID(ctx context.Context, tenantID domain.ID) ([]*userDomain.User, error) {
	args := m.Called(ctx, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*userDomain.User), args.Error(1)
}

func (m *MockUserRepositoryForProvisioning) FindByEmailGlobal(ctx context.Context, email domain.Email) (*userDomain.User, error) {
	args := m.Called(ctx, email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*userDomain.User), args.Error(1)
}

func (m *MockUserRepositoryForProvisioning) FindAllByEmail(ctx context.Context, email domain.Email) ([]*userDomain.User, error) {
	args := m.Called(ctx, email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*userDomain.User), args.Error(1)
}

func (m *MockUserRepositoryForProvisioning) FindActiveUsersByRole(ctx context.Context, roleSlug string) ([]*userDomain.User, error) {
	args := m.Called(ctx, roleSlug)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*userDomain.User), args.Error(1)
}

func (m *MockUserRepositoryForProvisioning) UpdateLastLoginAt(ctx context.Context, userID domain.ID) error {
	args := m.Called(ctx, userID)
	return args.Error(0)
}

func (m *MockUserRepositoryForProvisioning) Delete(ctx context.Context, id domain.ID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockUserRepositoryForProvisioning) List(ctx context.Context, limit, offset int) ([]*userDomain.User, error) {
	args := m.Called(ctx, limit, offset)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*userDomain.User), args.Error(1)
}

func (m *MockUserRepositoryForProvisioning) Count(ctx context.Context) (int64, error) {
	args := m.Called(ctx)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockUserRepositoryForProvisioning) CountAgencyStaff(ctx context.Context, tenantID domain.ID) (int64, error) {
	return 0, nil
}

func (m *MockUserRepositoryForProvisioning) FindByIDs(ctx context.Context, ids []domain.ID) ([]*userDomain.User, error) {
	args := m.Called(ctx, ids)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*userDomain.User), args.Error(1)
}

func (m *MockUserRepositoryForProvisioning) AddRole(ctx context.Context, user *userDomain.User, role *userDomain.Role) error {
	args := m.Called(ctx, user, role)
	return args.Error(0)
}

func (m *MockUserRepositoryForProvisioning) RemoveRoleAssociation(ctx context.Context, user *userDomain.User, role *userDomain.Role) error {
	args := m.Called(ctx, user, role)
	return args.Error(0)
}

type MockRoleRepositoryForProvisioning struct {
	mock.Mock
}

func (m *MockRoleRepositoryForProvisioning) FindByID(ctx context.Context, id domain.ID) (*userDomain.Role, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*userDomain.Role), args.Error(1)
}

func (m *MockRoleRepositoryForProvisioning) FindBySlug(ctx context.Context, tenantID domain.ID, slug string) (*userDomain.Role, error) {
	args := m.Called(ctx, tenantID, slug)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*userDomain.Role), args.Error(1)
}

func (m *MockRoleRepositoryForProvisioning) FindByName(ctx context.Context, name string) (*userDomain.Role, error) {
	args := m.Called(ctx, name)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*userDomain.Role), args.Error(1)
}

func (m *MockRoleRepositoryForProvisioning) FindGlobalRoles(ctx context.Context) ([]*userDomain.Role, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*userDomain.Role), args.Error(1)
}

func (m *MockRoleRepositoryForProvisioning) FindByTenantID(ctx context.Context, tenantID domain.ID) ([]*userDomain.Role, error) {
	args := m.Called(ctx, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*userDomain.Role), args.Error(1)
}

func (m *MockRoleRepositoryForProvisioning) FindByCategory(ctx context.Context, tenantID domain.ID, category string) ([]*userDomain.Role, error) {
	args := m.Called(ctx, tenantID, category)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*userDomain.Role), args.Error(1)
}

func (m *MockRoleRepositoryForProvisioning) Create(ctx context.Context, role *userDomain.Role) error {
	args := m.Called(ctx, role)
	return args.Error(0)
}

func (m *MockRoleRepositoryForProvisioning) Update(ctx context.Context, role *userDomain.Role) error {
	args := m.Called(ctx, role)
	return args.Error(0)
}

func (m *MockRoleRepositoryForProvisioning) Delete(ctx context.Context, id domain.ID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockRoleRepositoryForProvisioning) List(ctx context.Context, limit, offset int) ([]*userDomain.Role, error) {
	args := m.Called(ctx, limit, offset)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*userDomain.Role), args.Error(1)
}

func (m *MockRoleRepositoryForProvisioning) AssignPermission(ctx context.Context, roleID domain.ID, permission userDomain.Permission) error {
	args := m.Called(ctx, roleID, permission)
	return args.Error(0)
}

func (m *MockRoleRepositoryForProvisioning) AttachPermissionByID(ctx context.Context, roleID, permissionID domain.ID) error {
	args := m.Called(ctx, roleID, permissionID)
	return args.Error(0)
}

func (m *MockRoleRepositoryForProvisioning) ListAttachedPermissionIDs(ctx context.Context, roleID domain.ID) ([]domain.ID, error) {
	args := m.Called(ctx, roleID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]domain.ID), args.Error(1)
}

func (m *MockRoleRepositoryForProvisioning) RemovePermission(ctx context.Context, roleID domain.ID, permissionID domain.ID) error {
	args := m.Called(ctx, roleID, permissionID)
	return args.Error(0)
}

func (m *MockRoleRepositoryForProvisioning) GetEffectivePermissions(ctx context.Context, roleID domain.ID) ([]string, error) {
	args := m.Called(ctx, roleID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]string), args.Error(1)
}

func (m *MockRoleRepositoryForProvisioning) ListRolePermissionsBypassRLS(ctx context.Context, roleID domain.ID) ([]userDomain.Permission, error) {
	args := m.Called(ctx, roleID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]userDomain.Permission), args.Error(1)
}

func (m *MockRoleRepositoryForProvisioning) FindSystemRoles(ctx context.Context) ([]*userDomain.Role, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*userDomain.Role), args.Error(1)
}

func (m *MockRoleRepositoryForProvisioning) GetUserCountsByRoleIDs(ctx context.Context, tenantID domain.ID, roleIDs []domain.ID) (map[domain.ID]int, error) {
	args := m.Called(ctx, tenantID, roleIDs)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(map[domain.ID]int), args.Error(1)
}

func (m *MockRoleRepositoryForProvisioning) GetPermissionCountsByRoleIDs(ctx context.Context, roleIDs []domain.ID) (map[domain.ID]int, error) {
	args := m.Called(ctx, roleIDs)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(map[domain.ID]int), args.Error(1)
}

type MockActivationCodeRepository struct {
	mock.Mock
}

func (m *MockActivationCodeRepository) Save(ctx context.Context, activationCode *userDomain.ActivationCode) error {
	args := m.Called(ctx, activationCode)
	return args.Error(0)
}

func (m *MockActivationCodeRepository) FindByUserEmail(ctx context.Context, email domain.Email, tenantID domain.ID) (*userDomain.ActivationCode, error) {
	args := m.Called(ctx, email, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*userDomain.ActivationCode), args.Error(1)
}

func (m *MockActivationCodeRepository) FindByCodeHash(ctx context.Context, codeHash string) (*userDomain.ActivationCode, error) {
	args := m.Called(ctx, codeHash)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*userDomain.ActivationCode), args.Error(1)
}

func (m *MockActivationCodeRepository) DeleteExpired(ctx context.Context) error {
	args := m.Called(ctx)
	return args.Error(0)
}

type MockEmailService struct {
	mock.Mock
}

func (m *MockEmailService) SendActivationEmail(ctx context.Context, email, activationCode, tenantName, firstName, lastName, locale string) error {
	args := m.Called(ctx, email, activationCode, tenantName, firstName, lastName, locale)
	return args.Error(0)
}

type MockEventBusForProvisioning struct {
	mock.Mock
}

func (m *MockEventBusForProvisioning) Publish(ctx context.Context, event domain.DomainEvent) error {
	args := m.Called(ctx, event)
	return args.Error(0)
}

func (m *MockEventBusForProvisioning) PublishAll(ctx context.Context, events ...domain.DomainEvent) error {
	args := m.Called(ctx, events)
	return args.Error(0)
}

func (m *MockEventBusForProvisioning) Subscribe(eventType string, handler domain.EventHandler) error {
	args := m.Called(eventType, handler)
	return args.Error(0)
}

func (m *MockEventBusForProvisioning) Close() error {
	args := m.Called()
	return args.Error(0)
}

type MockLoggerForProvisioning struct {
	mock.Mock
}

func (m *MockLoggerForProvisioning) Debug(msg string, fields ...domain.Field) {
	m.Called(msg, fields)
}

func (m *MockLoggerForProvisioning) Info(msg string, fields ...domain.Field) {
	m.Called(msg, fields)
}

func (m *MockLoggerForProvisioning) Warn(msg string, fields ...domain.Field) {
	m.Called(msg, fields)
}

func (m *MockLoggerForProvisioning) Error(msg string, fields ...domain.Field) {
	m.Called(msg, fields)
}

func (m *MockLoggerForProvisioning) Fatal(msg string, fields ...domain.Field) {
	m.Called(msg, fields)
}

func (m *MockLoggerForProvisioning) With(fields ...domain.Field) domain.Logger {
	args := m.Called(fields)
	return args.Get(0).(domain.Logger)
}

func TestNewUserProvisioningService(t *testing.T) {
	userRepo := &MockUserRepositoryForProvisioning{}
	roleRepo := &MockRoleRepositoryForProvisioning{}
	activationRepo := &MockActivationCodeRepository{}
	emailService := &MockEmailService{}
	eventBus := &MockEventBusForProvisioning{}
	logger := &MockLoggerForProvisioning{}

	service := NewUserProvisioningService(
		userRepo,
		roleRepo,
		activationRepo,
		emailService,
		eventBus,
		logger,
		nil, // roleTemplateService
		nil, // onboardingProgressService
		nil, // txWriter
	)

	assert.NotNil(t, service)
	assert.Equal(t, userRepo, service.userRepo)
	assert.Equal(t, roleRepo, service.roleRepo)
	assert.Equal(t, activationRepo, service.activationRepo)
	assert.Equal(t, emailService, service.emailService)
	assert.Equal(t, eventBus, service.eventBus)
	assert.Equal(t, logger, service.logger)
}

func TestUserProvisioningService_ProvisionUserFromTenantCreation(t *testing.T) {
	ctx := context.Background()
	tenantID := domain.NewID()
	adminEmail := "admin@example.com"

	tests := []struct {
		name        string
		event       *tenantDomain.TenantCreatedEvent
		setupMocks  func(*MockUserRepositoryForProvisioning, *MockRoleRepositoryForProvisioning, *MockActivationCodeRepository, *MockEmailService, *MockEventBusForProvisioning, *MockLoggerForProvisioning)
		wantErr     bool
		expectedErr string
	}{
		{
			name: "successful user provisioning",
			event: &tenantDomain.TenantCreatedEvent{
				BaseDomainEvent: domain.NewBaseDomainEvent("tenant.created", tenantID, "tenant", domain.ID{}, tenantID),
				TenantName:      "Test Tenant",
				AdminEmail:      adminEmail,
				AdminFirstName:  "John",
				AdminLastName:   "Doe",
				PlanType:        "standard",
				Template:        "real-estate",
				CreatedBy:       "system",
			},
			setupMocks: func(userRepo *MockUserRepositoryForProvisioning, roleRepo *MockRoleRepositoryForProvisioning, activationRepo *MockActivationCodeRepository, emailService *MockEmailService, eventBus *MockEventBusForProvisioning, logger *MockLoggerForProvisioning) {
				// User doesn't exist
				userRepo.On("FindByEmail", ctx, mock.AnythingOfType("domain.Email"), tenantID).Return(nil, domain.NewNotFoundError("user", "not found"))

				// Role fallback: agency_owner not found, agency_admin found
				role := &userDomain.Role{
					AggregateRoot: domain.NewAggregateRoot(domain.NewID(), tenantID, domain.NewID()),
					Name:          "Agency Admin",
					Slug:          "agency_admin",
					Category:      "agency",
				}
				roleRepo.On("FindBySlug", ctx, tenantID, "agency_owner").Return(nil, domain.NewNotFoundError("role", "not found"))
				roleRepo.On("FindBySlug", ctx, tenantID, "agency_admin").Return(role, nil)

				// User save succeeds (context wrapped with tx, type is *domain.User not *userDomain.User)
				userRepo.On("Create", mock.Anything, mock.AnythingOfType("*domain.User")).Return(nil)

				// Activation code save succeeds (context wrapped with tx)
				activationRepo.On("Save", mock.Anything, mock.AnythingOfType("*domain.ActivationCode")).Return(nil)

				// Email sending succeeds
				emailService.On("SendActivationEmail", mock.Anything, adminEmail, mock.AnythingOfType("string"), "Test Tenant", "John", "Doe", "en").Return(nil)

				// Event publishing succeeds (context wrapped with tx)
				eventBus.On("PublishAll", mock.Anything, mock.Anything).Return(nil).Maybe()

				// Logger calls
				logger.On("Info", mock.AnythingOfType("string"), mock.Anything).Return().Maybe()
			},
			wantErr: false,
		},
		{
			name: "invalid admin email",
			event: &tenantDomain.TenantCreatedEvent{
				BaseDomainEvent: domain.NewBaseDomainEvent("tenant.created", tenantID, "tenant", domain.ID{}, tenantID),
				TenantName:      "Test Tenant",
				AdminEmail:      "invalid-email",
				AdminFirstName:  "John",
				AdminLastName:   "Doe",
			},
			setupMocks: func(userRepo *MockUserRepositoryForProvisioning, roleRepo *MockRoleRepositoryForProvisioning, activationRepo *MockActivationCodeRepository, emailService *MockEmailService, eventBus *MockEventBusForProvisioning, logger *MockLoggerForProvisioning) {
				logger.On("Info", mock.AnythingOfType("string"), mock.Anything).Return().Maybe()
				logger.On("Error", mock.AnythingOfType("string"), mock.Anything).Return().Maybe()
			},
			wantErr:     true,
			expectedErr: "invalid admin email",
		},
		{
			name: "user already exists - skip provisioning",
			event: &tenantDomain.TenantCreatedEvent{
				BaseDomainEvent: domain.NewBaseDomainEvent("tenant.created", tenantID, "tenant", domain.ID{}, tenantID),
				TenantName:      "Test Tenant",
				AdminEmail:      adminEmail,
				AdminFirstName:  "John",
				AdminLastName:   "Doe",
			},
			setupMocks: func(userRepo *MockUserRepositoryForProvisioning, roleRepo *MockRoleRepositoryForProvisioning, activationRepo *MockActivationCodeRepository, emailService *MockEmailService, eventBus *MockEventBusForProvisioning, logger *MockLoggerForProvisioning) {
				// User already exists
				existingUser := &userDomain.User{
					AggregateRoot: domain.NewAggregateRoot(domain.NewID(), tenantID, domain.NewID()),
					FirstName:     "John",
					LastName:      "Doe",
				}
				userRepo.On("FindByEmail", ctx, mock.AnythingOfType("domain.Email"), tenantID).Return(existingUser, nil)

				logger.On("Info", mock.AnythingOfType("string"), mock.Anything).Return().Maybe().Maybe()
			},
			wantErr: false,
		},
		{
			name: "role not found - tries fallback roles",
			event: &tenantDomain.TenantCreatedEvent{
				BaseDomainEvent: domain.NewBaseDomainEvent("tenant.created", tenantID, "tenant", domain.ID{}, tenantID),
				TenantName:      "Test Tenant",
				AdminEmail:      adminEmail,
				AdminFirstName:  "John",
				AdminLastName:   "Doe",
			},
			setupMocks: func(userRepo *MockUserRepositoryForProvisioning, roleRepo *MockRoleRepositoryForProvisioning, activationRepo *MockActivationCodeRepository, emailService *MockEmailService, eventBus *MockEventBusForProvisioning, logger *MockLoggerForProvisioning) {
				// User doesn't exist
				userRepo.On("FindByEmail", ctx, mock.AnythingOfType("domain.Email"), tenantID).Return(nil, domain.NewNotFoundError("user", "not found"))

				// Fallback roles: agency_owner and agency_admin not found, system_admin found
				roleRepo.On("FindBySlug", ctx, tenantID, "agency_owner").Return(nil, domain.NewNotFoundError("role", "not found"))
				roleRepo.On("FindBySlug", ctx, tenantID, "agency_admin").Return(nil, domain.NewNotFoundError("role", "not found"))

				fallbackRole := &userDomain.Role{
					AggregateRoot: domain.NewAggregateRoot(domain.NewID(), tenantID, domain.NewID()),
					Name:          "System Admin",
					Slug:          "system_admin",
					Category:      "system",
				}
				roleRepo.On("FindBySlug", ctx, tenantID, "system_admin").Return(fallbackRole, nil)

				// Rest of the setup
				userRepo.On("Create", mock.Anything, mock.AnythingOfType("*domain.User")).Return(nil)
				activationRepo.On("Save", mock.Anything, mock.AnythingOfType("*domain.ActivationCode")).Return(nil)
				emailService.On("SendActivationEmail", mock.Anything, adminEmail, mock.AnythingOfType("string"), "Test Tenant", "John", "Doe", "en").Return(nil)
				eventBus.On("PublishAll", mock.Anything, mock.Anything).Return(nil).Maybe()
				logger.On("Info", mock.AnythingOfType("string"), mock.Anything).Return().Maybe()
				logger.On("Warn", mock.AnythingOfType("string"), mock.Anything).Return().Maybe()
			},
			wantErr: false,
		},
		{
			name: "no suitable role found",
			event: &tenantDomain.TenantCreatedEvent{
				BaseDomainEvent: domain.NewBaseDomainEvent("tenant.created", tenantID, "tenant", domain.ID{}, tenantID),
				TenantName:      "Test Tenant",
				AdminEmail:      adminEmail,
				AdminFirstName:  "John",
				AdminLastName:   "Doe",
			},
			setupMocks: func(userRepo *MockUserRepositoryForProvisioning, roleRepo *MockRoleRepositoryForProvisioning, activationRepo *MockActivationCodeRepository, emailService *MockEmailService, eventBus *MockEventBusForProvisioning, logger *MockLoggerForProvisioning) {
				// User doesn't exist
				userRepo.On("FindByEmail", ctx, mock.AnythingOfType("domain.Email"), tenantID).Return(nil, domain.NewNotFoundError("user", "not found"))

				// All role searches fail (fallback order: agency_owner, agency_admin, system_admin, admin, administrator)
				roleNotFoundErr := domain.NewNotFoundError("role", "not found")
				roleRepo.On("FindBySlug", ctx, tenantID, "agency_owner").Return(nil, roleNotFoundErr)
				roleRepo.On("FindBySlug", ctx, tenantID, "agency_admin").Return(nil, roleNotFoundErr)
				roleRepo.On("FindBySlug", ctx, tenantID, "system_admin").Return(nil, roleNotFoundErr)
				roleRepo.On("FindBySlug", ctx, tenantID, "admin").Return(nil, roleNotFoundErr)
				roleRepo.On("FindBySlug", ctx, tenantID, "administrator").Return(nil, roleNotFoundErr)

				logger.On("Info", mock.AnythingOfType("string"), mock.Anything).Return().Maybe()
				logger.On("Warn", mock.AnythingOfType("string"), mock.Anything).Return().Maybe()
				logger.On("Error", mock.AnythingOfType("string"), mock.Anything).Return().Maybe()
			},
			wantErr:     true,
			expectedErr: "no suitable admin role found",
		},
		{
			name: "user save fails",
			event: &tenantDomain.TenantCreatedEvent{
				BaseDomainEvent: domain.NewBaseDomainEvent("tenant.created", tenantID, "tenant", domain.ID{}, tenantID),
				TenantName:      "Test Tenant",
				AdminEmail:      adminEmail,
				AdminFirstName:  "John",
				AdminLastName:   "Doe",
			},
			setupMocks: func(userRepo *MockUserRepositoryForProvisioning, roleRepo *MockRoleRepositoryForProvisioning, activationRepo *MockActivationCodeRepository, emailService *MockEmailService, eventBus *MockEventBusForProvisioning, logger *MockLoggerForProvisioning) {
				// User doesn't exist
				userRepo.On("FindByEmail", ctx, mock.AnythingOfType("domain.Email"), tenantID).Return(nil, domain.NewNotFoundError("user", "not found"))

				// Role fallback: agency_owner not found, agency_admin found
				role := &userDomain.Role{
					AggregateRoot: domain.NewAggregateRoot(domain.NewID(), tenantID, domain.NewID()),
					Name:          "Agency Admin",
					Slug:          "agency_admin",
					Category:      "agency",
				}
				roleRepo.On("FindBySlug", ctx, tenantID, "agency_owner").Return(nil, domain.NewNotFoundError("role", "not found"))
				roleRepo.On("FindBySlug", ctx, tenantID, "agency_admin").Return(role, nil)

				// User save fails
				userRepo.On("Create", mock.Anything, mock.AnythingOfType("*domain.User")).Return(errors.New("database error"))

				logger.On("Info", mock.AnythingOfType("string"), mock.Anything).Return().Maybe()
				logger.On("Error", mock.AnythingOfType("string"), mock.Anything).Return().Maybe()
			},
			wantErr:     true,
			expectedErr: "failed to save user",
		},
		{
			name: "email service fails - non-fatal",
			event: &tenantDomain.TenantCreatedEvent{
				BaseDomainEvent: domain.NewBaseDomainEvent("tenant.created", tenantID, "tenant", domain.ID{}, tenantID),
				TenantName:      "Test Tenant",
				AdminEmail:      adminEmail,
				AdminFirstName:  "John",
				AdminLastName:   "Doe",
			},
			setupMocks: func(userRepo *MockUserRepositoryForProvisioning, roleRepo *MockRoleRepositoryForProvisioning, activationRepo *MockActivationCodeRepository, emailService *MockEmailService, eventBus *MockEventBusForProvisioning, logger *MockLoggerForProvisioning) {
				// User doesn't exist
				userRepo.On("FindByEmail", ctx, mock.AnythingOfType("domain.Email"), tenantID).Return(nil, domain.NewNotFoundError("user", "not found"))

				// Role fallback: agency_owner not found, agency_admin found
				role := &userDomain.Role{
					AggregateRoot: domain.NewAggregateRoot(domain.NewID(), tenantID, domain.NewID()),
					Name:          "Agency Admin",
					Slug:          "agency_admin",
					Category:      "agency",
				}
				roleRepo.On("FindBySlug", ctx, tenantID, "agency_owner").Return(nil, domain.NewNotFoundError("role", "not found"))
				roleRepo.On("FindBySlug", ctx, tenantID, "agency_admin").Return(role, nil)

				// User and activation code save succeed
				userRepo.On("Create", mock.Anything, mock.AnythingOfType("*domain.User")).Return(nil)
				activationRepo.On("Save", mock.Anything, mock.AnythingOfType("*domain.ActivationCode")).Return(nil)

				// Email sending fails
				emailService.On("SendActivationEmail", mock.Anything, adminEmail, mock.AnythingOfType("string"), "Test Tenant", "John", "Doe", "en").Return(errors.New("email service unavailable"))

				// Event publishing succeeds
				eventBus.On("PublishAll", mock.Anything, mock.Anything).Return(nil).Maybe()

				// Logger calls - includes error for failed email
				logger.On("Info", mock.AnythingOfType("string"), mock.Anything).Return().Maybe().Maybe()
				logger.On("Error", mock.AnythingOfType("string"), mock.Anything).Return().Maybe()
			},
			wantErr: false, // Email failure should not fail the entire process
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			userRepo := &MockUserRepositoryForProvisioning{}
			roleRepo := &MockRoleRepositoryForProvisioning{}
			activationRepo := &MockActivationCodeRepository{}
			emailService := &MockEmailService{}
			eventBus := &MockEventBusForProvisioning{}
			logger := &MockLoggerForProvisioning{}

			tt.setupMocks(userRepo, roleRepo, activationRepo, emailService, eventBus, logger)

			outboxStore := outboxtest.NewFake()

			service := NewUserProvisioningService(
				userRepo,
				roleRepo,
				activationRepo,
				emailService,
				eventBus,
				logger,
				nil, // roleTemplateService
				nil, // onboardingProgressService
				newFakeProvisioningTxWriter(userRepo, activationRepo, nil, outboxStore),
			)

			err := service.ProvisionUserFromTenantCreation(ctx, tt.event)

			if tt.wantErr {
				assert.Error(t, err)
				if tt.expectedErr != "" {
					assert.Contains(t, err.Error(), tt.expectedErr)
				}
			} else {
				assert.NoError(t, err)
			}

			// Verify all expectations
			userRepo.AssertExpectations(t)
			roleRepo.AssertExpectations(t)
			activationRepo.AssertExpectations(t)
			emailService.AssertExpectations(t)
			eventBus.AssertExpectations(t)
			logger.AssertExpectations(t)
		})
	}
}

func TestUserProvisioningService_ActivateUser(t *testing.T) {
	ctx := context.Background()
	tenantID := domain.NewID()
	userEmail := "test@example.com"
	activationCode := "ABCD1234"
	password := "password123"

	tests := []struct {
		name        string
		email       string
		code        string
		password    string
		setupMocks  func(*MockUserRepositoryForProvisioning, *MockRoleRepositoryForProvisioning, *MockActivationCodeRepository, *MockEmailService, *MockEventBusForProvisioning, *MockLoggerForProvisioning)
		wantErr     bool
		expectedErr string
	}{
		{
			name:     "successful user activation",
			email:    userEmail,
			code:     activationCode,
			password: password,
			setupMocks: func(userRepo *MockUserRepositoryForProvisioning, roleRepo *MockRoleRepositoryForProvisioning, activationRepo *MockActivationCodeRepository, emailService *MockEmailService, eventBus *MockEventBusForProvisioning, logger *MockLoggerForProvisioning) {
				// Activation code exists and is valid
				email, _ := domain.NewEmail(userEmail)
				storedCode, _, _ := userDomain.NewActivationCode(email, tenantID)
				storedCode.CodeHash = userDomain.HashCode(activationCode)
				activationRepo.On("FindByCodeHash", ctx, userDomain.HashCode(activationCode)).Return(storedCode, nil)

				// User exists and is pending
				user, _ := userDomain.NewUser(email, "temp123", "John", "Doe", tenantID)
				user.Status = userDomain.UserStatusPending
				userRepo.On("FindByEmail", ctx, email, tenantID).Return(user, nil)

				// Save operations succeed
				userRepo.On("Update", mock.Anything, mock.AnythingOfType("*domain.User")).Return(nil)
				activationRepo.On("Save", mock.Anything, mock.AnythingOfType("*domain.ActivationCode")).Return(nil)

				// Event publishing succeeds
				eventBus.On("PublishAll", mock.Anything, mock.Anything).Return(nil).Maybe()

				logger.On("Info", mock.AnythingOfType("string"), mock.Anything).Return().Maybe()
			},
			wantErr: false,
		},
		{
			name:     "invalid email",
			email:    "invalid-email",
			code:     activationCode,
			password: password,
			setupMocks: func(userRepo *MockUserRepositoryForProvisioning, roleRepo *MockRoleRepositoryForProvisioning, activationRepo *MockActivationCodeRepository, emailService *MockEmailService, eventBus *MockEventBusForProvisioning, logger *MockLoggerForProvisioning) {
				// No setup needed for invalid email
			},
			wantErr:     true,
			expectedErr: "invalid email",
		},
		{
			name:     "activation code not found",
			email:    userEmail,
			code:     "INVALID8",
			password: password,
			setupMocks: func(userRepo *MockUserRepositoryForProvisioning, roleRepo *MockRoleRepositoryForProvisioning, activationRepo *MockActivationCodeRepository, emailService *MockEmailService, eventBus *MockEventBusForProvisioning, logger *MockLoggerForProvisioning) {
				activationRepo.On("FindByCodeHash", ctx, userDomain.HashCode("INVALID8")).Return(nil, domain.NewNotFoundError("activation_code", "not found"))
			},
			wantErr:     true,
			expectedErr: "invalid activation code",
		},
		{
			name:     "activation code validation fails",
			email:    userEmail,
			code:     "WRONG789",
			password: password,
			setupMocks: func(userRepo *MockUserRepositoryForProvisioning, roleRepo *MockRoleRepositoryForProvisioning, activationRepo *MockActivationCodeRepository, emailService *MockEmailService, eventBus *MockEventBusForProvisioning, logger *MockLoggerForProvisioning) {
				// Return a valid activation code but with different hash
				email, _ := domain.NewEmail(userEmail)
				storedCode, _, _ := userDomain.NewActivationCode(email, tenantID)
				storedCode.CodeHash = userDomain.HashCode("CORRECT8")
				activationRepo.On("FindByCodeHash", ctx, userDomain.HashCode("WRONG789")).Return(storedCode, nil)

				// Save the updated activation code (with incremented attempt count)
				activationRepo.On("Save", mock.Anything, mock.AnythingOfType("*domain.ActivationCode")).Return(nil)
			},
			wantErr:     true,
			expectedErr: "invalid activation code",
		},
		{
			name:     "user not in pending status",
			email:    userEmail,
			code:     activationCode,
			password: password,
			setupMocks: func(userRepo *MockUserRepositoryForProvisioning, roleRepo *MockRoleRepositoryForProvisioning, activationRepo *MockActivationCodeRepository, emailService *MockEmailService, eventBus *MockEventBusForProvisioning, logger *MockLoggerForProvisioning) {
				// Activation code is valid
				email, _ := domain.NewEmail(userEmail)
				storedCode, _, _ := userDomain.NewActivationCode(email, tenantID)
				storedCode.CodeHash = userDomain.HashCode(activationCode)
				activationRepo.On("FindByCodeHash", ctx, userDomain.HashCode(activationCode)).Return(storedCode, nil)

				// User exists but is already active
				user, _ := userDomain.NewUser(email, "temp123", "John", "Doe", tenantID)
				user.Status = userDomain.UserStatusActive
				userRepo.On("FindByEmail", ctx, email, tenantID).Return(user, nil)
			},
			wantErr:     true,
			expectedErr: "user is not in pending status",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			userRepo := &MockUserRepositoryForProvisioning{}
			roleRepo := &MockRoleRepositoryForProvisioning{}
			activationRepo := &MockActivationCodeRepository{}
			emailService := &MockEmailService{}
			eventBus := &MockEventBusForProvisioning{}
			logger := &MockLoggerForProvisioning{}

			tt.setupMocks(userRepo, roleRepo, activationRepo, emailService, eventBus, logger)

			outboxStore := outboxtest.NewFake()

			service := NewUserProvisioningService(
				userRepo,
				roleRepo,
				activationRepo,
				emailService,
				eventBus,
				logger,
				nil, // roleTemplateService
				nil, // onboardingProgressService
				newFakeProvisioningTxWriter(userRepo, activationRepo, nil, outboxStore),
			)

			user, err := service.ActivateUser(ctx, tt.email, tt.code, tt.password)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, user)
				if tt.expectedErr != "" {
					assert.Contains(t, err.Error(), tt.expectedErr)
				}
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, user)
				assert.Equal(t, userDomain.UserStatusActive, user.Status)
				assert.NotNil(t, user.EmailVerifiedAt)
				assert.True(t, user.VerifyPassword(tt.password))
			}

			// Verify all expectations
			userRepo.AssertExpectations(t)
			roleRepo.AssertExpectations(t)
			activationRepo.AssertExpectations(t)
			emailService.AssertExpectations(t)
			eventBus.AssertExpectations(t)
			logger.AssertExpectations(t)
		})
	}
}

func TestUserProvisioningService_ResendActivationCode(t *testing.T) {
	ctx := context.Background()
	tenantID := domain.NewID()
	userEmail := "test@example.com"

	tests := []struct {
		name        string
		email       string
		tenantID    domain.ID
		setupMocks  func(*MockUserRepositoryForProvisioning, *MockRoleRepositoryForProvisioning, *MockActivationCodeRepository, *MockEmailService, *MockEventBusForProvisioning, *MockLoggerForProvisioning)
		wantErr     bool
		expectedErr string
	}{
		{
			name:     "successful resend with existing revoked code",
			email:    userEmail,
			tenantID: tenantID,
			setupMocks: func(userRepo *MockUserRepositoryForProvisioning, roleRepo *MockRoleRepositoryForProvisioning, activationRepo *MockActivationCodeRepository, emailService *MockEmailService, eventBus *MockEventBusForProvisioning, logger *MockLoggerForProvisioning) {
				email, _ := domain.NewEmail(userEmail)

				// User exists and is pending
				user, _ := userDomain.NewUser(email, "temp123", "John", "Doe", tenantID)
				user.Status = userDomain.UserStatusPending
				user.Metadata = map[string]interface{}{"tenant_name": "Test Tenant"}
				userRepo.On("FindByEmail", ctx, email, tenantID).Return(user, nil)

				// Existing activation code exists and is usable
				existingCode, _, _ := userDomain.NewActivationCode(email, tenantID)
				activationRepo.On("FindByUserEmail", ctx, email, tenantID).Return(existingCode, nil)

				// Save the revoked code and new code
				activationRepo.On("Save", mock.Anything, mock.AnythingOfType("*domain.ActivationCode")).Return(nil).Twice()

				// Email sending succeeds
				emailService.On("SendActivationEmail", ctx, userEmail, mock.AnythingOfType("string"), "Test Tenant", "John", "Doe", "fr").Return(nil)

				// Event publishing succeeds
				eventBus.On("PublishAll", mock.Anything, mock.Anything).Return(nil).Maybe()

				logger.On("Info", mock.AnythingOfType("string"), mock.Anything).Return().Maybe()
			},
			wantErr: false,
		},
		{
			name:     "invalid email",
			email:    "invalid-email",
			tenantID: tenantID,
			setupMocks: func(userRepo *MockUserRepositoryForProvisioning, roleRepo *MockRoleRepositoryForProvisioning, activationRepo *MockActivationCodeRepository, emailService *MockEmailService, eventBus *MockEventBusForProvisioning, logger *MockLoggerForProvisioning) {
				// No setup needed
			},
			wantErr:     true,
			expectedErr: "invalid email",
		},
		{
			name:     "user not found",
			email:    userEmail,
			tenantID: tenantID,
			setupMocks: func(userRepo *MockUserRepositoryForProvisioning, roleRepo *MockRoleRepositoryForProvisioning, activationRepo *MockActivationCodeRepository, emailService *MockEmailService, eventBus *MockEventBusForProvisioning, logger *MockLoggerForProvisioning) {
				email, _ := domain.NewEmail(userEmail)
				userRepo.On("FindByEmail", ctx, email, tenantID).Return(nil, domain.NewNotFoundError("user", "not found"))
			},
			wantErr:     true,
			expectedErr: "user not found",
		},
		{
			name:     "user not in pending status",
			email:    userEmail,
			tenantID: tenantID,
			setupMocks: func(userRepo *MockUserRepositoryForProvisioning, roleRepo *MockRoleRepositoryForProvisioning, activationRepo *MockActivationCodeRepository, emailService *MockEmailService, eventBus *MockEventBusForProvisioning, logger *MockLoggerForProvisioning) {
				email, _ := domain.NewEmail(userEmail)

				// User exists but is active
				user, _ := userDomain.NewUser(email, "temp123", "John", "Doe", tenantID)
				user.Status = userDomain.UserStatusActive
				userRepo.On("FindByEmail", ctx, email, tenantID).Return(user, nil)
			},
			wantErr:     true,
			expectedErr: "user is not in pending status",
		},
		{
			name:     "successful resend without existing code",
			email:    userEmail,
			tenantID: tenantID,
			setupMocks: func(userRepo *MockUserRepositoryForProvisioning, roleRepo *MockRoleRepositoryForProvisioning, activationRepo *MockActivationCodeRepository, emailService *MockEmailService, eventBus *MockEventBusForProvisioning, logger *MockLoggerForProvisioning) {
				email, _ := domain.NewEmail(userEmail)

				// User exists and is pending
				user, _ := userDomain.NewUser(email, "temp123", "John", "Doe", tenantID)
				user.Status = userDomain.UserStatusPending
				userRepo.On("FindByEmail", ctx, email, tenantID).Return(user, nil)

				// No existing activation code
				activationRepo.On("FindByUserEmail", ctx, email, tenantID).Return(nil, domain.NewNotFoundError("activation_code", "not found"))

				// Save new activation code
				activationRepo.On("Save", mock.Anything, mock.AnythingOfType("*domain.ActivationCode")).Return(nil)

				// Email sending succeeds
				emailService.On("SendActivationEmail", ctx, userEmail, mock.AnythingOfType("string"), "Your Organization", "John", "Doe", "fr").Return(nil)

				// Event publishing succeeds
				eventBus.On("PublishAll", mock.Anything, mock.Anything).Return(nil).Maybe()

				logger.On("Info", mock.AnythingOfType("string"), mock.Anything).Return().Maybe()
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			userRepo := &MockUserRepositoryForProvisioning{}
			roleRepo := &MockRoleRepositoryForProvisioning{}
			activationRepo := &MockActivationCodeRepository{}
			emailService := &MockEmailService{}
			eventBus := &MockEventBusForProvisioning{}
			logger := &MockLoggerForProvisioning{}

			tt.setupMocks(userRepo, roleRepo, activationRepo, emailService, eventBus, logger)

			outboxStore := outboxtest.NewFake()

			service := NewUserProvisioningService(
				userRepo,
				roleRepo,
				activationRepo,
				emailService,
				eventBus,
				logger,
				nil, // roleTemplateService
				nil, // onboardingProgressService
				newFakeProvisioningTxWriter(userRepo, activationRepo, nil, outboxStore),
			)

			err := service.ResendActivationCode(ctx, tt.email, tt.tenantID)

			if tt.wantErr {
				assert.Error(t, err)
				if tt.expectedErr != "" {
					assert.Contains(t, err.Error(), tt.expectedErr)
				}
			} else {
				assert.NoError(t, err)
			}

			// Verify all expectations
			userRepo.AssertExpectations(t)
			roleRepo.AssertExpectations(t)
			activationRepo.AssertExpectations(t)
			emailService.AssertExpectations(t)
			eventBus.AssertExpectations(t)
			logger.AssertExpectations(t)
		})
	}
}

func TestUserProvisioningService_CleanupExpiredActivationCodes(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		name        string
		setupMocks  func(*MockActivationCodeRepository, *MockLoggerForProvisioning)
		wantErr     bool
		expectedErr string
	}{
		{
			name: "successful cleanup",
			setupMocks: func(activationRepo *MockActivationCodeRepository, logger *MockLoggerForProvisioning) {
				activationRepo.On("DeleteExpired", ctx).Return(nil)
				logger.On("Info", mock.AnythingOfType("string"), mock.Anything).Return().Maybe().Maybe()
			},
			wantErr: false,
		},
		{
			name: "cleanup fails",
			setupMocks: func(activationRepo *MockActivationCodeRepository, logger *MockLoggerForProvisioning) {
				activationRepo.On("DeleteExpired", ctx).Return(errors.New("database error"))
				logger.On("Info", mock.AnythingOfType("string"), mock.Anything).Return().Maybe()
				logger.On("Error", mock.AnythingOfType("string"), mock.Anything).Return().Maybe()
			},
			wantErr:     true,
			expectedErr: "failed to cleanup expired activation codes",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			userRepo := &MockUserRepositoryForProvisioning{}
			roleRepo := &MockRoleRepositoryForProvisioning{}
			activationRepo := &MockActivationCodeRepository{}
			emailService := &MockEmailService{}
			eventBus := &MockEventBusForProvisioning{}
			logger := &MockLoggerForProvisioning{}

			tt.setupMocks(activationRepo, logger)

			service := NewUserProvisioningService(
				userRepo,
				roleRepo,
				activationRepo,
				emailService,
				eventBus,
				logger,
				nil, // roleTemplateService
				nil, // onboardingProgressService
				nil, // txWriter
			)

			err := service.CleanupExpiredActivationCodes(ctx)

			if tt.wantErr {
				assert.Error(t, err)
				if tt.expectedErr != "" {
					assert.Contains(t, err.Error(), tt.expectedErr)
				}
			} else {
				assert.NoError(t, err)
			}

			activationRepo.AssertExpectations(t)
			logger.AssertExpectations(t)
		})
	}
}

func TestUserProvisioningService_createPendingUser(t *testing.T) {
	tenantID := domain.NewID()
	email, err := domain.NewEmail("test@example.com")
	require.NoError(t, err)

	tests := []struct {
		name     string
		event    *tenantDomain.TenantCreatedEvent
		role     *userDomain.Role
		validate func(*testing.T, *userDomain.User, error)
	}{
		{
			name: "successful pending user creation with english template",
			event: &tenantDomain.TenantCreatedEvent{
				BaseDomainEvent: domain.NewBaseDomainEvent("tenant.created", tenantID, "tenant", domain.ID{}, tenantID),
				TenantName:      "Test Tenant",
				AdminFirstName:  "John",
				AdminLastName:   "Doe",
				PlanType:        "standard",
				Template:        "real-estate",
				CreatedBy:       "system-admin",
			},
			role: &userDomain.Role{
				AggregateRoot: domain.NewAggregateRoot(domain.NewID(), tenantID, domain.NewID()),
				Name:          "Agency Admin",
				Slug:          "agency_admin",
				Category:      "agency",
			},
			validate: func(t *testing.T, user *userDomain.User, err error) {
				assert.NoError(t, err)
				assert.NotNil(t, user)
				assert.Equal(t, userDomain.UserStatusPending, user.Status)
				assert.Equal(t, "John", user.FirstName)
				assert.Equal(t, "Doe", user.LastName)
				assert.Equal(t, "en", user.PreferredLanguage) // English for non-francophone template
				assert.Len(t, user.Roles, 1)
				assert.Equal(t, "agency_admin", user.Roles[0].Slug)
				assert.NotNil(t, user.PrimaryRoleID)
				assert.NotNil(t, user.PrimaryRole)

				// Check metadata
				assert.True(t, user.Metadata["provisioned_from_tenant_creation"].(bool))
				assert.Equal(t, "system-admin", user.Metadata["created_by_system_admin"])
				assert.Equal(t, "standard", user.Metadata["tenant_plan_type"])
				assert.Equal(t, "real-estate", user.Metadata["tenant_template"])
			},
		},
		{
			name: "francophone template sets french language",
			event: &tenantDomain.TenantCreatedEvent{
				BaseDomainEvent: domain.NewBaseDomainEvent("tenant.created", tenantID, "tenant", domain.ID{}, tenantID),
				TenantName:      "Tenant Français",
				AdminFirstName:  "Jean",
				AdminLastName:   "Dupont",
				PlanType:        "premium",
				Template:        "senegal",
				CreatedBy:       "system-admin",
			},
			role: &userDomain.Role{
				AggregateRoot: domain.NewAggregateRoot(domain.NewID(), tenantID, domain.NewID()),
				Name:          "Administrateur Agence",
				Slug:          "agency_admin",
				Category:      "agency",
			},
			validate: func(t *testing.T, user *userDomain.User, err error) {
				assert.NoError(t, err)
				assert.NotNil(t, user)
				assert.Equal(t, "fr", user.PreferredLanguage) // French for senegal template
				assert.Equal(t, "Jean", user.FirstName)
				assert.Equal(t, "Dupont", user.LastName)
			},
		},
		{
			name: "francophone template with explicit francophone template",
			event: &tenantDomain.TenantCreatedEvent{
				BaseDomainEvent: domain.NewBaseDomainEvent("tenant.created", tenantID, "tenant", domain.ID{}, tenantID),
				TenantName:      "Tenant Français",
				AdminFirstName:  "Marie",
				AdminLastName:   "Martin",
				PlanType:        "enterprise",
				Template:        "francophone",
				CreatedBy:       "system-admin",
			},
			role: &userDomain.Role{
				AggregateRoot: domain.NewAggregateRoot(domain.NewID(), tenantID, domain.NewID()),
				Name:          "Administrateur Agence",
				Slug:          "agency_admin",
				Category:      "agency",
			},
			validate: func(t *testing.T, user *userDomain.User, err error) {
				assert.NoError(t, err)
				assert.NotNil(t, user)
				assert.Equal(t, "fr", user.PreferredLanguage) // French for francophone template
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := &UserProvisioningService{}

			user, err := service.createPendingUser(email, tt.event, tt.role)

			tt.validate(t, user, err)
		})
	}
}

func TestHashCodeExposedFunction(t *testing.T) {
	code := "ABCD1234"

	// Test that the exposed function works correctly
	hash := HashCode(code)
	expectedHash := userDomain.HashCode(code)

	assert.Equal(t, expectedHash, hash)
	assert.NotEmpty(t, hash)
	assert.Regexp(t, "^[a-f0-9]+$", hash) // Should be hex string
}

// MockRoleTemplateService is a mock for RoleTemplateServiceInterface
type MockRoleTemplateService struct {
	mock.Mock
}

func (m *MockRoleTemplateService) ProvisionRoles(ctx context.Context, tenantID domain.ID, templateType, planType string) error {
	args := m.Called(ctx, tenantID, templateType, planType)
	return args.Error(0)
}

func (m *MockRoleTemplateService) GetTenantCreatorRole(templateType, planType string) (string, error) {
	args := m.Called(templateType, planType)
	return args.String(0), args.Error(1)
}

func (m *MockRoleTemplateService) CountRolesForTenant(ctx context.Context, tenantID domain.ID) (int, error) {
	args := m.Called(ctx, tenantID)
	return args.Int(0), args.Error(1)
}

// Test findOrProvisionOwnerRole - success with expected creator role
func TestFindOrProvisionAdminRole_SuccessWithExpectedCreatorRole(t *testing.T) {
	ctx := context.Background()
	tenantID := domain.NewID()

	mockRoleRepo := new(MockRoleRepositoryForProvisioning)
	mockRoleTemplateService := new(MockRoleTemplateService)
	mockLogger := new(MockLoggerForProvisioning)

	service := &UserProvisioningService{
		roleRepo:            mockRoleRepo,
		roleTemplateService: mockRoleTemplateService,
		logger:              mockLogger,
	}

	event := tenantDomain.NewEnhancedTenantCreatedEvent(
		tenantID,
		"Test Tenant",
		"test-tenant",
		"admin@test.com",
		"Admin",
		"User",
		"starter",
		"real-estate",
		"system",
		"en",
	)

	expectedRole := &userDomain.Role{
		AggregateRoot: domain.NewAggregateRoot(domain.NewID(), tenantID, domain.NewID()),
		Slug:          "agency_admin",
		Name:          "Agency Administrator",
	}

	// Mock GetTenantCreatorRole returning "agency_admin"
	mockRoleTemplateService.On("GetTenantCreatorRole", "real-estate", "starter").Return("agency_admin", nil)

	// Mock FindBySlug returning the expected role
	mockRoleRepo.On("FindBySlug", ctx, tenantID, "agency_admin").Return(expectedRole, nil)

	// Mock logger calls
	mockLogger.On("Info", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return()

	role, err := service.findOrProvisionOwnerRole(ctx, event)

	require.NoError(t, err)
	assert.NotNil(t, role)
	assert.Equal(t, "agency_admin", role.Slug)
	mockRoleTemplateService.AssertExpectations(t)
	mockRoleRepo.AssertExpectations(t)
}

// Test findOrProvisionOwnerRole - fallback to standard roles
func TestFindOrProvisionAdminRole_FallbackToStandardRoles(t *testing.T) {
	ctx := context.Background()
	tenantID := domain.NewID()

	mockRoleRepo := new(MockRoleRepositoryForProvisioning)
	mockRoleTemplateService := new(MockRoleTemplateService)
	mockLogger := new(MockLoggerForProvisioning)

	service := &UserProvisioningService{
		roleRepo:            mockRoleRepo,
		roleTemplateService: mockRoleTemplateService,
		logger:              mockLogger,
	}

	event := tenantDomain.NewEnhancedTenantCreatedEvent(
		tenantID,
		"Test Tenant",
		"test-tenant",
		"admin@test.com",
		"Admin",
		"User",
		"starter",
		"real-estate",
		"system",
		"en",
	)

	systemAdminRole := &userDomain.Role{
		AggregateRoot: domain.NewAggregateRoot(domain.NewID(), tenantID, domain.NewID()),
		Slug:          "system_admin",
		Name:          "System Administrator",
	}

	// Mock GetTenantCreatorRole returning error (template not found)
	mockRoleTemplateService.On("GetTenantCreatorRole", "real-estate", "starter").Return("", errors.New("template not found"))

	// Mock FindBySlug returning not found for first few roles (fallback order: agency_owner, agency_admin, system_admin)
	mockRoleRepo.On("FindBySlug", ctx, tenantID, "agency_owner").Return(nil, domain.ErrNotFound)
	mockRoleRepo.On("FindBySlug", ctx, tenantID, "agency_admin").Return(nil, domain.ErrNotFound)
	mockRoleRepo.On("FindBySlug", ctx, tenantID, "system_admin").Return(systemAdminRole, nil)

	// Mock logger calls
	mockLogger.On("Info", mock.Anything, mock.Anything).Return().Maybe()
	mockLogger.On("Warn", mock.Anything, mock.Anything).Return().Maybe()
	mockLogger.On("Warn", mock.Anything, mock.Anything, mock.Anything).Return().Maybe()

	role, err := service.findOrProvisionOwnerRole(ctx, event)

	require.NoError(t, err)
	assert.NotNil(t, role)
	assert.Equal(t, "system_admin", role.Slug)
	mockRoleRepo.AssertExpectations(t)
}

// Test findOrProvisionOwnerRole - synchronous provisioning fallback
func TestFindOrProvisionAdminRole_SynchronousProvisioningFallback(t *testing.T) {
	ctx := context.Background()
	tenantID := domain.NewID()

	mockRoleRepo := new(MockRoleRepositoryForProvisioning)
	mockRoleTemplateService := new(MockRoleTemplateService)
	mockLogger := new(MockLoggerForProvisioning)

	service := &UserProvisioningService{
		roleRepo:            mockRoleRepo,
		roleTemplateService: mockRoleTemplateService,
		logger:              mockLogger,
	}

	event := tenantDomain.NewEnhancedTenantCreatedEvent(
		tenantID,
		"Test Tenant",
		"test-tenant",
		"admin@test.com",
		"Admin",
		"User",
		"starter",
		"real-estate",
		"system",
		"en",
	)

	agencyAdminRole := &userDomain.Role{
		AggregateRoot: domain.NewAggregateRoot(domain.NewID(), tenantID, domain.NewID()),
		Slug:          "agency_admin",
		Name:          "Agency Administrator",
	}

	// Mock GetTenantCreatorRole returning "agency_admin"
	mockRoleTemplateService.On("GetTenantCreatorRole", "real-estate", "starter").Return("agency_admin", nil)

	// Step 1: template creator role "agency_admin" not found
	// Step 2: fallback roles all not found (agency_owner, agency_admin, system_admin, admin, administrator)
	mockRoleRepo.On("FindBySlug", ctx, tenantID, "agency_admin").Return(nil, domain.ErrNotFound).Once()
	mockRoleRepo.On("FindBySlug", ctx, tenantID, "agency_owner").Return(nil, domain.ErrNotFound).Once()
	mockRoleRepo.On("FindBySlug", ctx, tenantID, "agency_admin").Return(nil, domain.ErrNotFound).Once()
	mockRoleRepo.On("FindBySlug", ctx, tenantID, "system_admin").Return(nil, domain.ErrNotFound).Once()
	mockRoleRepo.On("FindBySlug", ctx, tenantID, "admin").Return(nil, domain.ErrNotFound).Once()
	mockRoleRepo.On("FindBySlug", ctx, tenantID, "administrator").Return(nil, domain.ErrNotFound).Once()

	// Step 3: ProvisionRoles succeeding, then agency_admin found
	mockRoleTemplateService.On("ProvisionRoles", ctx, tenantID, "real-estate", "starter").Return(nil)
	mockRoleRepo.On("FindBySlug", ctx, tenantID, "agency_admin").Return(agencyAdminRole, nil).Once()

	// Mock logger calls
	mockLogger.On("Info", mock.Anything, mock.Anything).Return().Maybe()
	mockLogger.On("Warn", mock.Anything, mock.Anything).Return().Maybe()

	role, err := service.findOrProvisionOwnerRole(ctx, event)

	require.NoError(t, err)
	assert.NotNil(t, role)
	assert.Equal(t, "agency_admin", role.Slug)
	mockRoleTemplateService.AssertExpectations(t)
	mockRoleRepo.AssertExpectations(t)
}

// Test findOrProvisionOwnerRole - provisioning fails
func TestFindOrProvisionAdminRole_ProvisioningFails(t *testing.T) {
	ctx := context.Background()
	tenantID := domain.NewID()

	mockRoleRepo := new(MockRoleRepositoryForProvisioning)
	mockRoleTemplateService := new(MockRoleTemplateService)
	mockLogger := new(MockLoggerForProvisioning)

	service := &UserProvisioningService{
		roleRepo:            mockRoleRepo,
		roleTemplateService: mockRoleTemplateService,
		logger:              mockLogger,
	}

	event := tenantDomain.NewEnhancedTenantCreatedEvent(
		tenantID,
		"Test Tenant",
		"test-tenant",
		"admin@test.com",
		"Admin",
		"User",
		"starter",
		"real-estate",
		"system",
		"en",
	)

	// Mock GetTenantCreatorRole returning "agency_admin"
	mockRoleTemplateService.On("GetTenantCreatorRole", "real-estate", "starter").Return("agency_admin", nil)

	// All FindBySlug attempts return not found
	mockRoleRepo.On("FindBySlug", ctx, tenantID, mock.Anything).Return(nil, domain.ErrNotFound)

	// Mock ProvisionRoles failing
	mockRoleTemplateService.On("ProvisionRoles", ctx, tenantID, "real-estate", "starter").
		Return(errors.New("template file not found"))

	// Mock logger calls
	mockLogger.On("Info", mock.Anything, mock.Anything).Return()
	mockLogger.On("Warn", mock.Anything, mock.Anything).Return()
	mockLogger.On("Error", mock.Anything, mock.Anything).Return()

	role, err := service.findOrProvisionOwnerRole(ctx, event)

	require.Error(t, err)
	assert.Nil(t, role)
	assert.Contains(t, err.Error(), "failed to provision roles")
	mockRoleTemplateService.AssertExpectations(t)
}

// Test findOrProvisionOwnerRole - no roles found even after provisioning
func TestFindOrProvisionAdminRole_NoRolesAfterProvisioning(t *testing.T) {
	ctx := context.Background()
	tenantID := domain.NewID()

	mockRoleRepo := new(MockRoleRepositoryForProvisioning)
	mockRoleTemplateService := new(MockRoleTemplateService)
	mockLogger := new(MockLoggerForProvisioning)

	service := &UserProvisioningService{
		roleRepo:            mockRoleRepo,
		roleTemplateService: mockRoleTemplateService,
		logger:              mockLogger,
	}

	event := tenantDomain.NewEnhancedTenantCreatedEvent(
		tenantID,
		"Test Tenant",
		"test-tenant",
		"admin@test.com",
		"Admin",
		"User",
		"starter",
		"real-estate",
		"system",
		"en",
	)

	// Mock GetTenantCreatorRole returning "agency_admin"
	mockRoleTemplateService.On("GetTenantCreatorRole", "real-estate", "starter").Return("agency_admin", nil)

	// All FindBySlug attempts return not found (before and after provisioning)
	mockRoleRepo.On("FindBySlug", ctx, tenantID, mock.Anything).Return(nil, domain.ErrNotFound)

	// Mock ProvisionRoles succeeding
	mockRoleTemplateService.On("ProvisionRoles", ctx, tenantID, "real-estate", "starter").Return(nil)

	// Mock logger calls
	mockLogger.On("Info", mock.Anything, mock.Anything).Return()
	mockLogger.On("Warn", mock.Anything, mock.Anything).Return()
	mockLogger.On("Error", mock.Anything, mock.Anything).Return()

	role, err := service.findOrProvisionOwnerRole(ctx, event)

	require.Error(t, err)
	assert.Nil(t, role)
	assert.Contains(t, err.Error(), "no suitable admin role found after provisioning attempts")
	mockRoleTemplateService.AssertExpectations(t)
	mockRoleRepo.AssertExpectations(t)
}

// --- Mocks for membership auto-link tests ---

type MockTenantMembershipRepository struct {
	mock.Mock
}

func (m *MockTenantMembershipRepository) Create(ctx context.Context, membership *userDomain.TenantMembership) error {
	args := m.Called(ctx, membership)
	return args.Error(0)
}

func (m *MockTenantMembershipRepository) FindByUserID(ctx context.Context, userID domain.ID) ([]*userDomain.TenantMembership, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*userDomain.TenantMembership), args.Error(1)
}

func (m *MockTenantMembershipRepository) FindByUserAndTenant(ctx context.Context, userID, tenantID domain.ID) (*userDomain.TenantMembership, error) {
	args := m.Called(ctx, userID, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*userDomain.TenantMembership), args.Error(1)
}

func (m *MockTenantMembershipRepository) FindActiveByEmail(ctx context.Context, email string) ([]*userDomain.TenantMembership, error) {
	args := m.Called(ctx, email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*userDomain.TenantMembership), args.Error(1)
}

func (m *MockTenantMembershipRepository) UpdateStatus(ctx context.Context, id domain.ID, status string) error {
	args := m.Called(ctx, id, status)
	return args.Error(0)
}

type MockMembershipNotificationService struct {
	mock.Mock
}

func (m *MockMembershipNotificationService) SendMembershipNotification(ctx context.Context, email, firstName, organizationName, locale string) error {
	args := m.Called(ctx, email, firstName, organizationName, locale)
	return args.Error(0)
}

// buildTestServiceWithMembership creates a UserProvisioningService wired with membership dependencies.
func buildTestServiceWithMembership(
	t *testing.T,
	userRepo *MockUserRepositoryForProvisioning,
	roleRepo *MockRoleRepositoryForProvisioning,
	activationRepo *MockActivationCodeRepository,
	emailService *MockEmailService,
	eventBus *MockEventBusForProvisioning,
	logger *MockLoggerForProvisioning,
	membershipRepo *MockTenantMembershipRepository,
	membershipNotif *MockMembershipNotificationService,
) *UserProvisioningService {
	outboxStore := outboxtest.NewFake()

	svc := NewUserProvisioningService(
		userRepo,
		roleRepo,
		activationRepo,
		emailService,
		eventBus,
		logger,
		nil, // roleTemplateService
		nil, // onboardingProgressService
		newFakeProvisioningTxWriter(userRepo, activationRepo, membershipRepo, outboxStore),
	)
	svc.SetMembershipRepo(membershipRepo)
	if membershipNotif != nil {
		svc.SetMembershipNotificationService(membershipNotif)
	}
	return svc
}

// TestProvisionUserFromTenantCreation_ExistingActiveUser_CreatesMembership verifies
// that when FindByEmailGlobal returns an active user, a membership is created instead
// of a duplicate user record.
func TestProvisionUserFromTenantCreation_ExistingActiveUser_CreatesMembership(t *testing.T) {
	ctx := context.Background()
	tenantID := domain.NewID()
	existingTenantID := domain.NewID()
	adminEmail := "existing@example.com"

	userRepo := &MockUserRepositoryForProvisioning{}
	roleRepo := &MockRoleRepositoryForProvisioning{}
	activationRepo := &MockActivationCodeRepository{}
	emailService := &MockEmailService{}
	eventBus := &MockEventBusForProvisioning{}
	logger := &MockLoggerForProvisioning{}
	membershipRepo := &MockTenantMembershipRepository{}
	membershipNotif := &MockMembershipNotificationService{}

	// FindByEmailGlobal returns an active user (exists in another tenant)
	email, _ := domain.NewEmail(adminEmail)
	activeUser, _ := userDomain.NewUser(email, "password123", "Jane", "Smith", existingTenantID)
	activeUser.Status = userDomain.UserStatusActive
	userRepo.On("FindByEmailGlobal", mock.Anything, mock.AnythingOfType("domain.Email")).Return(activeUser, nil)

	// findOrProvisionOwnerRole: agency_owner not found, agency_admin found
	role := &userDomain.Role{
		AggregateRoot: domain.NewAggregateRoot(domain.NewID(), tenantID, domain.NewID()),
		Name:          "Agency Admin",
		Slug:          "agency_admin",
		Category:      "agency",
	}
	roleRepo.On("FindBySlug", mock.Anything, tenantID, "agency_owner").Return(nil, domain.NewNotFoundError("role", "not found"))
	roleRepo.On("FindBySlug", mock.Anything, tenantID, "agency_admin").Return(role, nil)

	// membershipRepo.Create is called once inside a transaction
	membershipRepo.On("Create", mock.Anything, mock.AnythingOfType("*domain.TenantMembership")).Return(nil)

	// Notification email is sent (non-fatal path)
	membershipNotif.On("SendMembershipNotification", mock.Anything, adminEmail, "Jane", "Test Tenant", mock.AnythingOfType("string")).Return(nil)

	// Logger calls (Info only — no errors expected)
	logger.On("Info", mock.AnythingOfType("string"), mock.Anything).Return().Maybe()

	event := &tenantDomain.TenantCreatedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent("tenant.created", tenantID, "tenant", domain.ID{}, tenantID),
		TenantName:      "Test Tenant",
		AdminEmail:      adminEmail,
		AdminFirstName:  "Jane",
		AdminLastName:   "Smith",
		PlanType:        "standard",
		Template:        "real-estate",
		CreatedBy:       "system",
	}

	svc := buildTestServiceWithMembership(t, userRepo, roleRepo, activationRepo, emailService, eventBus, logger, membershipRepo, membershipNotif)
	err := svc.ProvisionUserFromTenantCreation(ctx, event)

	require.NoError(t, err)

	// userRepo.Create must NOT have been called
	userRepo.AssertNotCalled(t, "Create", mock.Anything, mock.Anything)

	// membershipRepo.Create MUST have been called exactly once
	membershipRepo.AssertCalled(t, "Create", mock.Anything, mock.AnythingOfType("*domain.TenantMembership"))

	// activation email must NOT have been sent
	emailService.AssertNotCalled(t, "SendActivationEmail", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything)

	logger.AssertExpectations(t)
	membershipRepo.AssertExpectations(t)
	membershipNotif.AssertExpectations(t)
}

// TestProvisionUserFromTenantCreation_NewUser_CreatesUser verifies that when
// FindByEmailGlobal returns an error (user not found), the normal provisioning flow runs.
func TestProvisionUserFromTenantCreation_NewUser_CreatesUser(t *testing.T) {
	ctx := context.Background()
	tenantID := domain.NewID()
	adminEmail := "new@example.com"

	userRepo := &MockUserRepositoryForProvisioning{}
	roleRepo := &MockRoleRepositoryForProvisioning{}
	activationRepo := &MockActivationCodeRepository{}
	emailService := &MockEmailService{}
	eventBus := &MockEventBusForProvisioning{}
	logger := &MockLoggerForProvisioning{}
	membershipRepo := &MockTenantMembershipRepository{}

	// FindByEmailGlobal returns not-found — user does not exist globally
	userRepo.On("FindByEmailGlobal", mock.Anything, mock.AnythingOfType("domain.Email")).Return(nil, domain.ErrNotFound)

	// FindByEmail (tenant-scoped) also returns not found
	userRepo.On("FindByEmail", mock.Anything, mock.AnythingOfType("domain.Email"), tenantID).Return(nil, domain.NewNotFoundError("user", "not found"))

	// Role lookup: agency_admin found
	role := &userDomain.Role{
		AggregateRoot: domain.NewAggregateRoot(domain.NewID(), tenantID, domain.NewID()),
		Name:          "Agency Admin",
		Slug:          "agency_admin",
		Category:      "agency",
	}
	roleRepo.On("FindBySlug", mock.Anything, tenantID, "agency_owner").Return(nil, domain.NewNotFoundError("role", "not found"))
	roleRepo.On("FindBySlug", mock.Anything, tenantID, "agency_admin").Return(role, nil)

	// Normal provisioning: user.Create and activationRepo.Save are called
	userRepo.On("Create", mock.Anything, mock.AnythingOfType("*domain.User")).Return(nil)
	activationRepo.On("Save", mock.Anything, mock.AnythingOfType("*domain.ActivationCode")).Return(nil)

	// Activation email sent
	emailService.On("SendActivationEmail", mock.Anything, adminEmail, mock.AnythingOfType("string"), "New Tenant", "New", "User", "en").Return(nil)

	// A new user now also gets a home-tenant membership (single source of truth).
	membershipRepo.On("Create", mock.Anything, mock.AnythingOfType("*domain.TenantMembership")).Return(nil)

	logger.On("Info", mock.AnythingOfType("string"), mock.Anything).Return().Maybe()

	event := &tenantDomain.TenantCreatedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent("tenant.created", tenantID, "tenant", domain.ID{}, tenantID),
		TenantName:      "New Tenant",
		AdminEmail:      adminEmail,
		AdminFirstName:  "New",
		AdminLastName:   "User",
		PlanType:        "standard",
		Template:        "real-estate",
		CreatedBy:       "system",
	}

	svc := buildTestServiceWithMembership(t, userRepo, roleRepo, activationRepo, emailService, eventBus, logger, membershipRepo, nil)
	err := svc.ProvisionUserFromTenantCreation(ctx, event)

	require.NoError(t, err)

	// Normal user creation flow should have run
	userRepo.AssertCalled(t, "Create", mock.Anything, mock.AnythingOfType("*domain.User"))

	// A new user now also gets a home-tenant membership (single source of truth).
	membershipRepo.AssertCalled(t, "Create", mock.Anything, mock.AnythingOfType("*domain.TenantMembership"))

	userRepo.AssertExpectations(t)
	roleRepo.AssertExpectations(t)
	activationRepo.AssertExpectations(t)
	emailService.AssertExpectations(t)
}

// TestProvisionUserFromTenantCreation_ExistingPendingUser_CreatesUser verifies that
// when FindByEmailGlobal returns a pending (not yet active) user, the normal provisioning
// flow runs — auto-link only applies to fully active accounts.
func TestProvisionUserFromTenantCreation_ExistingPendingUser_CreatesUser(t *testing.T) {
	ctx := context.Background()
	tenantID := domain.NewID()
	existingTenantID := domain.NewID()
	adminEmail := "pending@example.com"

	userRepo := &MockUserRepositoryForProvisioning{}
	roleRepo := &MockRoleRepositoryForProvisioning{}
	activationRepo := &MockActivationCodeRepository{}
	emailService := &MockEmailService{}
	eventBus := &MockEventBusForProvisioning{}
	logger := &MockLoggerForProvisioning{}
	membershipRepo := &MockTenantMembershipRepository{}

	// FindByEmailGlobal returns a PENDING user — should NOT trigger auto-link
	email, _ := domain.NewEmail(adminEmail)
	pendingUser, _ := userDomain.NewUser(email, "temp123", "Pending", "Person", existingTenantID)
	pendingUser.Status = userDomain.UserStatusPending
	userRepo.On("FindByEmailGlobal", mock.Anything, mock.AnythingOfType("domain.Email")).Return(pendingUser, nil)

	// After failing the active check, the normal flow proceeds via FindByEmail
	userRepo.On("FindByEmail", mock.Anything, mock.AnythingOfType("domain.Email"), tenantID).Return(nil, domain.NewNotFoundError("user", "not found"))

	// Role lookup
	role := &userDomain.Role{
		AggregateRoot: domain.NewAggregateRoot(domain.NewID(), tenantID, domain.NewID()),
		Name:          "Agency Admin",
		Slug:          "agency_admin",
		Category:      "agency",
	}
	roleRepo.On("FindBySlug", mock.Anything, tenantID, "agency_owner").Return(nil, domain.NewNotFoundError("role", "not found"))
	roleRepo.On("FindBySlug", mock.Anything, tenantID, "agency_admin").Return(role, nil)

	// Normal provisioning path
	userRepo.On("Create", mock.Anything, mock.AnythingOfType("*domain.User")).Return(nil)
	activationRepo.On("Save", mock.Anything, mock.AnythingOfType("*domain.ActivationCode")).Return(nil)
	emailService.On("SendActivationEmail", mock.Anything, adminEmail, mock.AnythingOfType("string"), "Pending Tenant", "Pending", "Person", "en").Return(nil)

	// A new user now also gets a home-tenant membership (single source of truth).
	membershipRepo.On("Create", mock.Anything, mock.AnythingOfType("*domain.TenantMembership")).Return(nil)

	logger.On("Info", mock.AnythingOfType("string"), mock.Anything).Return().Maybe()

	event := &tenantDomain.TenantCreatedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent("tenant.created", tenantID, "tenant", domain.ID{}, tenantID),
		TenantName:      "Pending Tenant",
		AdminEmail:      adminEmail,
		AdminFirstName:  "Pending",
		AdminLastName:   "Person",
		PlanType:        "standard",
		Template:        "real-estate",
		CreatedBy:       "system",
	}

	svc := buildTestServiceWithMembership(t, userRepo, roleRepo, activationRepo, emailService, eventBus, logger, membershipRepo, nil)
	err := svc.ProvisionUserFromTenantCreation(ctx, event)

	require.NoError(t, err)

	// A new user record should have been created
	userRepo.AssertCalled(t, "Create", mock.Anything, mock.AnythingOfType("*domain.User"))

	// A new user now also gets a home-tenant membership (single source of truth).
	membershipRepo.AssertCalled(t, "Create", mock.Anything, mock.AnythingOfType("*domain.TenantMembership"))

	userRepo.AssertExpectations(t)
	roleRepo.AssertExpectations(t)
	activationRepo.AssertExpectations(t)
	emailService.AssertExpectations(t)
}

// ---------------------------------------------------------------------------
// MockOwnerUserLinker
// ---------------------------------------------------------------------------

type MockOwnerUserLinker struct {
	mock.Mock
}

func (m *MockOwnerUserLinker) LinkUserByEmail(ctx context.Context, tenantID, userID domain.ID, email string) error {
	args := m.Called(ctx, tenantID, userID, email)
	return args.Error(0)
}

// buildTestServiceWithLinker is like buildTestServiceWithMembership but also
// wires an OwnerUserLinker so the backfill path can be tested.
func buildTestServiceWithLinker(
	t *testing.T,
	userRepo *MockUserRepositoryForProvisioning,
	roleRepo *MockRoleRepositoryForProvisioning,
	activationRepo *MockActivationCodeRepository,
	emailService *MockEmailService,
	eventBus *MockEventBusForProvisioning,
	logger *MockLoggerForProvisioning,
	membershipRepo *MockTenantMembershipRepository,
	linker *MockOwnerUserLinker,
) *UserProvisioningService {
	svc := buildTestServiceWithMembership(t, userRepo, roleRepo, activationRepo, emailService, eventBus, logger, membershipRepo, nil)
	if linker != nil {
		svc.SetOwnerUserLinker(linker)
	}
	return svc
}

// TestAddTenantMembership_CallsLinkerWithCorrectArgs verifies that when the auto-link
// path fires (existing active user), the OwnerUserLinker is called with the right
// tenantID, userID, and email.
func TestAddTenantMembership_CallsLinkerWithCorrectArgs(t *testing.T) {
	ctx := context.Background()
	tenantID := domain.NewID()
	existingTenantID := domain.NewID()
	adminEmail := "linker@example.com"

	userRepo := &MockUserRepositoryForProvisioning{}
	roleRepo := &MockRoleRepositoryForProvisioning{}
	activationRepo := &MockActivationCodeRepository{}
	emailService := &MockEmailService{}
	eventBus := &MockEventBusForProvisioning{}
	logger := &MockLoggerForProvisioning{}
	membershipRepo := &MockTenantMembershipRepository{}
	linker := &MockOwnerUserLinker{}

	em, _ := domain.NewEmail(adminEmail)
	activeUser, _ := userDomain.NewUser(em, "password123", "Alice", "Portal", existingTenantID)
	activeUser.Status = userDomain.UserStatusActive

	userRepo.On("FindByEmailGlobal", mock.Anything, mock.AnythingOfType("domain.Email")).Return(activeUser, nil)

	role := &userDomain.Role{
		AggregateRoot: domain.NewAggregateRoot(domain.NewID(), tenantID, domain.NewID()),
		Name:          "Agency Admin",
		Slug:          "agency_admin",
		Category:      "agency",
	}
	roleRepo.On("FindBySlug", mock.Anything, tenantID, "agency_owner").Return(nil, domain.NewNotFoundError("role", "not found"))
	roleRepo.On("FindBySlug", mock.Anything, tenantID, "agency_admin").Return(role, nil)

	membershipRepo.On("Create", mock.Anything, mock.AnythingOfType("*domain.TenantMembership")).Return(nil)

	// Linker must be called with the new tenant's ID, the existing user's ID, and the user's email.
	linker.On("LinkUserByEmail", mock.Anything, tenantID, activeUser.GetID(), adminEmail).Return(nil)

	logger.On("Info", mock.AnythingOfType("string"), mock.Anything).Return().Maybe()

	event := &tenantDomain.TenantCreatedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent("tenant.created", tenantID, "tenant", domain.ID{}, tenantID),
		TenantName:      "Portal Tenant",
		AdminEmail:      adminEmail,
		AdminFirstName:  "Alice",
		AdminLastName:   "Portal",
		PlanType:        "standard",
		Template:        "real-estate",
		CreatedBy:       "system",
	}

	svc := buildTestServiceWithLinker(t, userRepo, roleRepo, activationRepo, emailService, eventBus, logger, membershipRepo, linker)
	err := svc.ProvisionUserFromTenantCreation(ctx, event)

	require.NoError(t, err)
	membershipRepo.AssertCalled(t, "Create", mock.Anything, mock.AnythingOfType("*domain.TenantMembership"))
	linker.AssertCalled(t, "LinkUserByEmail", mock.Anything, tenantID, activeUser.GetID(), adminEmail)
	linker.AssertExpectations(t)
}

// TestAddTenantMembership_LinkerErrorIsNonFatal verifies that a linker failure does
// not cause the parent addTenantMembership to return an error (membership was already
// persisted; the backfill is a best-effort side-effect).
func TestAddTenantMembership_LinkerErrorIsNonFatal(t *testing.T) {
	ctx := context.Background()
	tenantID := domain.NewID()
	existingTenantID := domain.NewID()
	adminEmail := "linker-error@example.com"

	userRepo := &MockUserRepositoryForProvisioning{}
	roleRepo := &MockRoleRepositoryForProvisioning{}
	activationRepo := &MockActivationCodeRepository{}
	emailService := &MockEmailService{}
	eventBus := &MockEventBusForProvisioning{}
	logger := &MockLoggerForProvisioning{}
	membershipRepo := &MockTenantMembershipRepository{}
	linker := &MockOwnerUserLinker{}

	em, _ := domain.NewEmail(adminEmail)
	activeUser, _ := userDomain.NewUser(em, "password123", "Bob", "Broken", existingTenantID)
	activeUser.Status = userDomain.UserStatusActive

	userRepo.On("FindByEmailGlobal", mock.Anything, mock.AnythingOfType("domain.Email")).Return(activeUser, nil)

	role := &userDomain.Role{
		AggregateRoot: domain.NewAggregateRoot(domain.NewID(), tenantID, domain.NewID()),
		Slug:          "agency_admin",
	}
	roleRepo.On("FindBySlug", mock.Anything, tenantID, "agency_owner").Return(nil, domain.NewNotFoundError("role", "not found"))
	roleRepo.On("FindBySlug", mock.Anything, tenantID, "agency_admin").Return(role, nil)

	membershipRepo.On("Create", mock.Anything, mock.AnythingOfType("*domain.TenantMembership")).Return(nil)

	// Linker returns an error — must not propagate.
	linker.On("LinkUserByEmail", mock.Anything, tenantID, activeUser.GetID(), adminEmail).Return(errors.New("db error"))

	logger.On("Info", mock.AnythingOfType("string"), mock.Anything).Return().Maybe()
	logger.On("Error", mock.AnythingOfType("string"), mock.Anything).Return().Maybe()

	event := &tenantDomain.TenantCreatedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent("tenant.created", tenantID, "tenant", domain.ID{}, tenantID),
		TenantName:      "Error Tenant",
		AdminEmail:      adminEmail,
		AdminFirstName:  "Bob",
		AdminLastName:   "Broken",
		PlanType:        "standard",
		Template:        "real-estate",
		CreatedBy:       "system",
	}

	svc := buildTestServiceWithLinker(t, userRepo, roleRepo, activationRepo, emailService, eventBus, logger, membershipRepo, linker)
	err := svc.ProvisionUserFromTenantCreation(ctx, event)

	// Must succeed despite the linker error.
	require.NoError(t, err)
	membershipRepo.AssertCalled(t, "Create", mock.Anything, mock.AnythingOfType("*domain.TenantMembership"))
	linker.AssertExpectations(t)
}

type recordingTenantActivator struct {
	calls []domain.ID
	err   error
}

func (r *recordingTenantActivator) ActivateIfOnboarding(_ context.Context, tenantID domain.ID) (bool, error) {
	r.calls = append(r.calls, tenantID)
	return r.err == nil, r.err
}

// The owner activating their account moves the agency out of onboarding; a
// failure to do so is logged and never undoes the owner's activation.
func TestUserProvisioningService_ActivateUser_ActivatesTheAgency(t *testing.T) {
	for _, activatorErr := range []error{nil, errors.New("tenant store down")} {
		ctx := context.Background()
		tenantID := domain.NewID()
		email, _ := domain.NewEmail("owner@example.com")

		userRepo := &MockUserRepositoryForProvisioning{}
		activationRepo := &MockActivationCodeRepository{}
		logger := &MockLoggerForProvisioning{}
		storedCode, _, _ := userDomain.NewActivationCode(email, tenantID)
		storedCode.CodeHash = userDomain.HashCode("ABCD1234")
		activationRepo.On("FindByCodeHash", ctx, userDomain.HashCode("ABCD1234")).Return(storedCode, nil)
		user, _ := userDomain.NewUser(email, "temp123", "Awa", "Kone", tenantID)
		user.Status = userDomain.UserStatusPending
		userRepo.On("FindByEmail", ctx, email, tenantID).Return(user, nil)
		userRepo.On("Update", mock.Anything, mock.Anything).Return(nil)
		activationRepo.On("Save", mock.Anything, mock.Anything).Return(nil)
		logger.On("Info", mock.Anything, mock.Anything).Return().Maybe()
		logger.On("Error", mock.Anything, mock.Anything).Return().Maybe()

		service := NewUserProvisioningService(userRepo, &MockRoleRepositoryForProvisioning{}, activationRepo, &MockEmailService{},
			&MockEventBusForProvisioning{}, logger, nil, nil, newFakeProvisioningTxWriter(userRepo, activationRepo, nil, outboxtest.NewFake()))
		activator := &recordingTenantActivator{err: activatorErr}
		service.SetTenantActivator(activator)

		got, err := service.ActivateUser(ctx, "owner@example.com", "ABCD1234", "password123")
		require.NoError(t, err, "the owner's activation stands even if the agency could not be activated")
		assert.Equal(t, userDomain.UserStatusActive, got.Status)
		require.Len(t, activator.calls, 1)
		assert.Equal(t, tenantID, activator.calls[0])
		if activatorErr != nil {
			logger.AssertCalled(t, "Error", "Failed to activate the agency after its owner got access", mock.Anything)
		}
	}
}

// A wizard signup's owner is auto-approved, so the agency is activated at
// provisioning; an admin-created agency waits for its owner to activate.
func TestProvisionUserFromTenantCreation_WizardSignupActivatesTheAgency(t *testing.T) {
	for _, createdBy := range []string{"wizard:corr-123", "system_admin"} {
		ctx := context.Background()
		tenantID := domain.NewID()
		userRepo := &MockUserRepositoryForProvisioning{}
		roleRepo := &MockRoleRepositoryForProvisioning{}
		activationRepo := &MockActivationCodeRepository{}
		emailService := &MockEmailService{}
		logger := &MockLoggerForProvisioning{}
		membershipRepo := &MockTenantMembershipRepository{}

		userRepo.On("FindByEmailGlobal", mock.Anything, mock.Anything).Return(nil, domain.ErrNotFound)
		userRepo.On("FindByEmail", mock.Anything, mock.Anything, tenantID).Return(nil, domain.NewNotFoundError("user", "not found"))
		role := &userDomain.Role{AggregateRoot: domain.NewAggregateRoot(domain.NewID(), tenantID, domain.NewID()), Name: "Agency Admin", Slug: "agency_admin", Category: "agency"}
		roleRepo.On("FindBySlug", mock.Anything, tenantID, "agency_owner").Return(nil, domain.NewNotFoundError("role", "not found"))
		roleRepo.On("FindBySlug", mock.Anything, tenantID, "agency_admin").Return(role, nil)
		userRepo.On("Create", mock.Anything, mock.Anything).Return(nil)
		activationRepo.On("Save", mock.Anything, mock.Anything).Return(nil).Maybe()
		emailService.On("SendActivationEmail", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(nil).Maybe()
		membershipRepo.On("Create", mock.Anything, mock.Anything).Return(nil)
		logger.On("Info", mock.Anything, mock.Anything).Return().Maybe()
		logger.On("Warn", mock.Anything, mock.Anything).Return().Maybe()

		event := &tenantDomain.TenantCreatedEvent{
			BaseDomainEvent: domain.NewBaseDomainEvent("tenant.created", tenantID, "tenant", domain.ID{}, tenantID),
			TenantName:      "Agence Plateau", AdminEmail: "owner@example.com", AdminFirstName: "Awa", AdminLastName: "Kone",
			PlanType: "standard", Template: "real-estate", CreatedBy: createdBy,
		}
		svc := buildTestServiceWithMembership(t, userRepo, roleRepo, activationRepo, emailService, &MockEventBusForProvisioning{}, logger, membershipRepo, nil)
		activator := &recordingTenantActivator{}
		svc.SetTenantActivator(activator)

		require.NoError(t, svc.ProvisionUserFromTenantCreation(ctx, event), createdBy)
		if createdBy == "system_admin" {
			assert.Empty(t, activator.calls, "an admin-created agency waits for its owner's activation")
			continue
		}
		require.Len(t, activator.calls, 1, "a wizard signup activates its agency")
		assert.Equal(t, tenantID, activator.calls[0])
	}
}

// The public resend form has only an email: the pending account is found
// across agencies and the code is reissued for that account's agency.
func TestUserProvisioningService_ResendActivationCodeByEmail(t *testing.T) {
	ctx := context.Background()
	tenantID := domain.NewID()
	email, _ := domain.NewEmail("owner@example.com")

	userRepo := &MockUserRepositoryForProvisioning{}
	activationRepo := &MockActivationCodeRepository{}
	emailService := &MockEmailService{}
	logger := &MockLoggerForProvisioning{}
	user, _ := userDomain.NewUser(email, "temp123", "Awa", "Kone", tenantID)
	user.Status = userDomain.UserStatusPending
	userRepo.On("FindByEmailGlobal", mock.Anything, email).Return(user, nil)
	userRepo.On("FindByEmail", mock.Anything, email, tenantID).Return(user, nil)
	activationRepo.On("FindByUserEmail", mock.Anything, email, tenantID).Return(nil, domain.NewNotFoundError("activation_code", "none"))
	activationRepo.On("Save", mock.Anything, mock.Anything).Return(nil)
	emailService.On("SendActivationEmail", mock.Anything, "owner@example.com", mock.Anything, mock.Anything, "Awa", "Kone", mock.Anything).Return(nil)
	logger.On("Info", mock.Anything, mock.Anything).Return().Maybe()

	svc := NewUserProvisioningService(userRepo, &MockRoleRepositoryForProvisioning{}, activationRepo, emailService,
		&MockEventBusForProvisioning{}, logger, nil, nil, newFakeProvisioningTxWriter(userRepo, activationRepo, nil, outboxtest.NewFake()))
	require.NoError(t, svc.ResendActivationCodeByEmail(ctx, "owner@example.com"))
	emailService.AssertExpectations(t)

	unknown := &MockUserRepositoryForProvisioning{}
	unknown.On("FindByEmailGlobal", mock.Anything, mock.Anything).Return(nil, domain.ErrNotFound)
	svc2 := NewUserProvisioningService(unknown, &MockRoleRepositoryForProvisioning{}, &MockActivationCodeRepository{}, &MockEmailService{},
		&MockEventBusForProvisioning{}, logger, nil, nil, newFakeProvisioningTxWriter(unknown, &MockActivationCodeRepository{}, nil, outboxtest.NewFake()))
	var vErr *domain.ValidationError
	require.ErrorAs(t, svc2.ResendActivationCodeByEmail(ctx, "nobody@example.com"), &vErr)
}
