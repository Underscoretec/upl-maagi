# Outbox Pattern Transactional Consistency - Implementation Plan

## Overview

This document provides a detailed implementation plan to fix the transactional consistency issue in MAAGI's outbox pattern implementation. The current implementation does not guarantee atomicity between entity persistence and event publishing.

**Related Documentation**: See `/docs/architecture/OUTBOX_TRANSACTIONAL_CONSISTENCY.md` for detailed analysis.

## Goals

1. Ensure entity saves and outbox events occur in the same database transaction
2. Maintain backward compatibility with existing code
3. Provide clear, testable patterns for future development
4. Minimize disruption to existing functionality

## Implementation Phases

### Phase 1: Infrastructure Setup (Day 1)

#### 1.1 Create Transaction Context Utilities

**File**: `internal/shared/infrastructure/database/transaction_context.go`

```go
package database

import (
    "context"
    "gorm.io/gorm"
)

// Transaction context key type for type safety
type txContextKey struct{}

// WithTx adds a GORM transaction to the context
func WithTx(ctx context.Context, tx *gorm.DB) context.Context {
    return context.WithValue(ctx, txContextKey{}, tx)
}

// TxFromContext retrieves transaction from context
// Returns nil if no transaction is present
func TxFromContext(ctx context.Context) *gorm.DB {
    tx, _ := ctx.Value(txContextKey{}).(*gorm.DB)
    return tx
}

// GetDB returns the transaction from context if present,
// otherwise returns the default database connection
func GetDB(ctx context.Context, defaultDB *gorm.DB) *gorm.DB {
    if tx := TxFromContext(ctx); tx != nil {
        return tx
    }
    return defaultDB
}

// RunInTransaction executes fn within a transaction
// If ctx already contains a transaction, uses that transaction
// Otherwise creates a new transaction
func RunInTransaction(ctx context.Context, db *gorm.DB, fn func(ctx context.Context, tx *gorm.DB) error) error {
    if tx := TxFromContext(ctx); tx != nil {
        // Already in a transaction, just run the function
        return fn(ctx, tx)
    }

    // Start new transaction
    return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
        txCtx := WithTx(ctx, tx)
        return fn(txCtx, tx)
    })
}
```

**File**: `internal/shared/infrastructure/database/transaction_context_test.go`

```go
package database

import (
    "context"
    "testing"

    "github.com/stretchr/testify/assert"
    "gorm.io/driver/sqlite"
    "gorm.io/gorm"
)

func TestWithTxAndTxFromContext(t *testing.T) {
    db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
    assert.NoError(t, err)

    ctx := context.Background()

    // No transaction in context
    assert.Nil(t, TxFromContext(ctx))

    // Add transaction to context
    tx := db.Begin()
    txCtx := WithTx(ctx, tx)

    // Should retrieve transaction
    retrieved := TxFromContext(txCtx)
    assert.NotNil(t, retrieved)
    assert.Equal(t, tx, retrieved)

    tx.Rollback()
}

func TestGetDB(t *testing.T) {
    db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
    assert.NoError(t, err)

    ctx := context.Background()

    // Without transaction, returns default db
    result := GetDB(ctx, db)
    assert.Equal(t, db, result)

    // With transaction, returns tx
    tx := db.Begin()
    txCtx := WithTx(ctx, tx)
    result = GetDB(txCtx, db)
    assert.Equal(t, tx, result)

    tx.Rollback()
}

func TestRunInTransaction_NewTransaction(t *testing.T) {
    db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
    assert.NoError(t, err)

    ctx := context.Background()
    executed := false

    err = RunInTransaction(ctx, db, func(ctx context.Context, tx *gorm.DB) error {
        executed = true
        assert.NotNil(t, TxFromContext(ctx))
        return nil
    })

    assert.NoError(t, err)
    assert.True(t, executed)
}

func TestRunInTransaction_ExistingTransaction(t *testing.T) {
    db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
    assert.NoError(t, err)

    existingTx := db.Begin()
    ctx := WithTx(context.Background(), existingTx)

    var receivedTx *gorm.DB
    err = RunInTransaction(ctx, db, func(ctx context.Context, tx *gorm.DB) error {
        receivedTx = tx
        return nil
    })

    assert.NoError(t, err)
    assert.Equal(t, existingTx, receivedTx) // Should use existing tx

    existingTx.Rollback()
}
```

#### 1.2 Create Transactional Repository Interface

**File**: `internal/shared/infrastructure/repositories/transactional.go`

```go
package repositories

import (
    "context"
    "gorm.io/gorm"
)

// TransactionalRepository defines the interface for repositories
// that support transactional operations
type TransactionalRepository interface {
    // WithTx returns a new repository instance that uses the given transaction
    WithTx(tx *gorm.DB) TransactionalRepository
}

// BaseTransactionalRepository provides common transaction-aware functionality
type BaseTransactionalRepository struct {
    db *gorm.DB
}

// NewBaseTransactionalRepository creates a new base repository
func NewBaseTransactionalRepository(db *gorm.DB) *BaseTransactionalRepository {
    return &BaseTransactionalRepository{db: db}
}

// DB returns the database connection, checking context for transaction first
func (r *BaseTransactionalRepository) DB(ctx context.Context) *gorm.DB {
    return database.GetDB(ctx, r.db).WithContext(ctx)
}

// RawDB returns the raw database connection without context check
func (r *BaseTransactionalRepository) RawDB() *gorm.DB {
    return r.db
}

// SetDB sets the database connection (used by WithTx)
func (r *BaseTransactionalRepository) SetDB(db *gorm.DB) {
    r.db = db
}
```

### Phase 2: Update Critical Repositories (Day 1-2)

#### 2.1 Update TeamInvitationRepository

**File**: `internal/modules/user/application/services/team_invitation_repository.go` (interface update)

Add `CreateTx` to the interface:

```go
// TeamInvitationRepository interface for team invitation persistence
type TeamInvitationRepository interface {
    Create(ctx context.Context, invitation *userDomain.TeamInvitation) error
    CreateTx(ctx context.Context, tx *gorm.DB, invitation *userDomain.TeamInvitation) error  // NEW
    FindByID(ctx context.Context, id, tenantID domain.ID) (*userDomain.TeamInvitation, error)
    FindByToken(ctx context.Context, token string) (*userDomain.TeamInvitation, error)
    FindByEmailAndTenant(ctx context.Context, email domain.Email, tenantID domain.ID) ([]*userDomain.TeamInvitation, error)
    List(ctx context.Context, tenantID domain.ID, filters InvitationFilters) ([]*userDomain.TeamInvitation, error)
    Update(ctx context.Context, invitation *userDomain.TeamInvitation) error
    Delete(ctx context.Context, id, tenantID domain.ID) error
    DeleteExpired(ctx context.Context) error
}
```

**File**: `internal/modules/user/infrastructure/repositories/team_invitation_repository.go` (implementation)

```go
// CreateTx creates a new team invitation within a transaction
func (r *PostgresTeamInvitationRepository) CreateTx(ctx context.Context, tx *gorm.DB, invitation *userDomain.TeamInvitation) error {
    // SECURITY: Validate tenant_id is set before saving
    if invitation.TenantID.IsEmpty() {
        return domain.NewValidationError("tenant_id", "tenant ID is required")
    }

    return tx.WithContext(ctx).Create(invitation).Error
}

// Create creates a new team invitation (backward compatible)
func (r *PostgresTeamInvitationRepository) Create(ctx context.Context, invitation *userDomain.TeamInvitation) error {
    // Check context for transaction first
    if tx := database.TxFromContext(ctx); tx != nil {
        return r.CreateTx(ctx, tx, invitation)
    }

    // SECURITY: Validate tenant_id is set before saving
    if invitation.TenantID.IsEmpty() {
        return domain.NewValidationError("tenant_id", "tenant ID is required")
    }

    return r.db.WithContext(ctx).Create(invitation).Error
}
```

#### 2.2 Update UserRepository

**File**: `internal/modules/user/infrastructure/repositories/user_repository.go`

```go
// CreateTx creates a new user within a transaction
func (r *UserRepositoryImpl) CreateTx(ctx context.Context, tx *gorm.DB, user *userDomain.User) error {
    return tx.WithContext(ctx).Create(user).Error
}

// Create creates a new user (backward compatible - checks context for tx)
func (r *UserRepositoryImpl) Create(ctx context.Context, user *userDomain.User) error {
    if tx := database.TxFromContext(ctx); tx != nil {
        return r.CreateTx(ctx, tx, user)
    }
    return r.db.WithContext(ctx).Create(user).Error
}
```

#### 2.3 Update TenantRepository

**File**: `internal/modules/tenant/infrastructure/repositories/tenant_repository.go`

```go
// CreateTx creates a new tenant within a transaction
func (r *GormTenantRepository) CreateTx(ctx context.Context, tx *gorm.DB, tenant *tenantDomain.Tenant) error {
    return tx.WithContext(ctx).Create(tenant).Error
}

// Create creates a new tenant (backward compatible - checks context for tx)
func (r *GormTenantRepository) Create(ctx context.Context, tenant *tenantDomain.Tenant) error {
    if tx := database.TxFromContext(ctx); tx != nil {
        return r.CreateTx(ctx, tx, tenant)
    }
    return r.db.WithContext(ctx).Create(tenant).Error
}
```

### Phase 3: Update Services (Day 2)

#### 3.1 Update TeamInvitationService

**File**: `internal/modules/user/application/services/team_invitation_service.go`

Update `CreateInvitation` method to use proper transaction:

```go
// CreateInvitation creates a new team invitation with proper transactional consistency
func (s *TeamInvitationService) CreateInvitation(ctx context.Context, req CreateInvitationRequest) (*userDomain.TeamInvitation, error) {
    s.logger.Info("Creating team invitation",
        domain.Field{Key: "email", Value: req.Email},
        domain.Field{Key: "role", Value: req.Role},
        domain.Field{Key: "tenant_id", Value: req.TenantID.String()})

    // Validation (unchanged)
    email, err := domain.NewEmail(req.Email)
    if err != nil {
        return nil, fmt.Errorf("invalid email: %w", err)
    }
    // ... other validation ...

    // Create invitation entity
    invitation, err := userDomain.NewTeamInvitation(email, role.Slug, req.InvitedBy, req.TenantID)
    if err != nil {
        return nil, fmt.Errorf("failed to create invitation: %w", err)
    }

    invitationURL := fmt.Sprintf("%s/invitations/accept?token=%s", s.baseURL, invitation.Token)
    inviterName := s.getInviterName(ctx, req.InvitedBy)

    // Use AppendTx pattern: save invitation and event in same transaction
    if s.eventPublisher != nil && s.db != nil {
        tx := s.db.Begin()
        if tx.Error != nil {
            return nil, fmt.Errorf("failed to begin transaction: %w", tx.Error)
        }
        defer func() {
            if r := recover(); r != nil {
                tx.Rollback()
                panic(r)
            }
        }()

        // Save invitation within transaction
        if err := s.invitationRepo.CreateTx(ctx, tx, invitation); err != nil {
            tx.Rollback()
            s.logger.Error("Failed to save invitation",
                domain.Field{Key: "email", Value: req.Email},
                domain.Field{Key: "error", Value: err.Error()})
            return nil, fmt.Errorf("failed to save invitation: %w", err)
        }

        // Create and publish event to outbox (within same transaction)
        event := userDomain.NewTeamInvitationCreatedEvent(
            invitation.ID,
            req.Email,
            invitation.Role,
            invitation.Token,
            req.InvitedBy,
            inviterName,
            req.TenantID,
            "Your Organization",
            invitationURL,
            invitation.ExpiresAt,
        )

        if err := s.eventPublisher.PublishTeamInvitationCreated(ctx, tx, event); err != nil {
            tx.Rollback()
            s.logger.Error("Failed to publish invitation event",
                domain.Field{Key: "email", Value: req.Email},
                domain.Field{Key: "error", Value: err.Error()})
            return nil, fmt.Errorf("failed to publish invitation event: %w", err)
        }

        // Commit transaction - both invitation AND event saved atomically
        if err := tx.Commit().Error; err != nil {
            s.logger.Error("Failed to commit transaction",
                domain.Field{Key: "email", Value: req.Email},
                domain.Field{Key: "error", Value: err.Error()})
            return nil, fmt.Errorf("failed to commit transaction: %w", err)
        }

        s.logger.Info("Team invitation created with transactional outbox pattern",
            domain.Field{Key: "invitation_id", Value: invitation.ID.String()},
            domain.Field{Key: "email", Value: req.Email})

        return invitation, nil
    }

    // Fallback: Direct save without outbox (legacy compatibility)
    return s.createInvitationLegacy(ctx, invitation, req, invitationURL, inviterName)
}
```

#### 3.2 Update TenantService (Reference Implementation)

Apply similar pattern to `TenantService.CreateTenant()`:

```go
// CreateTenant creates a new tenant with transactional consistency
func (s *TenantService) CreateTenant(ctx context.Context, req TenantRequest) (*TenantDTO, error) {
    // ... validation and entity creation ...

    tx := s.db.Begin()
    if tx.Error != nil {
        return nil, fmt.Errorf("failed to begin transaction: %w", tx.Error)
    }
    defer func() {
        if r := recover(); r != nil {
            tx.Rollback()
            panic(r)
        }
    }()

    // Save tenant within transaction
    if err := s.tenantRepo.CreateTx(ctx, tx, tenant); err != nil {
        tx.Rollback()
        return nil, fmt.Errorf("failed to save tenant: %w", err)
    }

    // Publish events to outbox within same transaction
    if err := s.publishTenantEventsTx(ctx, tx, tenant); err != nil {
        tx.Rollback()
        return nil, err
    }

    if err := tx.Commit().Error; err != nil {
        return nil, fmt.Errorf("failed to commit transaction: %w", err)
    }

    return s.tenantToDTO(tenant), nil
}
```

### Phase 4: Testing (Day 2-3)

#### 4.1 Unit Tests for Transaction Context

Already covered in Phase 1.

#### 4.2 Integration Tests for Transactional Consistency

**File**: `internal/modules/user/infrastructure/repositories/team_invitation_repository_integration_test.go`

```go
package repositories

import (
    "context"
    "testing"

    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/suite"
    "gorm.io/gorm"

    userDomain "maagi/internal/modules/user/domain"
    "maagi/internal/shared/domain"
    "maagi/internal/shared/infrastructure/database"
    "maagi/internal/shared/infrastructure/testutils"
)

type TeamInvitationRepositoryIntegrationTestSuite struct {
    testutils.UserIntegrationTestSuite
    repository *PostgresTeamInvitationRepository
}

func (suite *TeamInvitationRepositoryIntegrationTestSuite) SetupSuite() {
    suite.UserIntegrationTestSuite.SetupSuite(suite.T())
    suite.repository = NewPostgresTeamInvitationRepository(suite.TestDB.DB)
}

func (suite *TeamInvitationRepositoryIntegrationTestSuite) TestCreateTx_Success() {
    ctx := context.Background()
    invitation := suite.createTestInvitation()

    tx := suite.TestDB.DB.Begin()
    defer tx.Rollback()

    err := suite.repository.CreateTx(ctx, tx, invitation)
    assert.NoError(suite.T(), err)

    // Commit to verify save
    err = tx.Commit().Error
    assert.NoError(suite.T(), err)

    // Verify invitation exists
    found, err := suite.repository.FindByID(ctx, invitation.ID, invitation.TenantID)
    assert.NoError(suite.T(), err)
    assert.Equal(suite.T(), invitation.ID, found.ID)
}

func (suite *TeamInvitationRepositoryIntegrationTestSuite) TestCreateTx_Rollback() {
    ctx := context.Background()
    invitation := suite.createTestInvitation()

    tx := suite.TestDB.DB.Begin()

    err := suite.repository.CreateTx(ctx, tx, invitation)
    assert.NoError(suite.T(), err)

    // Rollback instead of commit
    tx.Rollback()

    // Verify invitation does NOT exist
    _, err = suite.repository.FindByID(ctx, invitation.ID, invitation.TenantID)
    assert.Error(suite.T(), err) // Should not find
}

func (suite *TeamInvitationRepositoryIntegrationTestSuite) TestCreate_WithContextTransaction() {
    invitation := suite.createTestInvitation()

    tx := suite.TestDB.DB.Begin()
    ctx := database.WithTx(context.Background(), tx)
    defer tx.Rollback()

    // Create using context-based transaction
    err := suite.repository.Create(ctx, invitation)
    assert.NoError(suite.T(), err)

    // Commit
    err = tx.Commit().Error
    assert.NoError(suite.T(), err)

    // Verify exists
    found, err := suite.repository.FindByID(context.Background(), invitation.ID, invitation.TenantID)
    assert.NoError(suite.T(), err)
    assert.Equal(suite.T(), invitation.ID, found.ID)
}

func (suite *TeamInvitationRepositoryIntegrationTestSuite) createTestInvitation() *userDomain.TeamInvitation {
    email, _ := domain.NewEmail("test-invite@example.com")
    invitation, _ := userDomain.NewTeamInvitation(email, "agency_manager", suite.UserID, suite.TenantID)
    return invitation
}

func TestTeamInvitationRepositoryIntegrationTestSuite(t *testing.T) {
    suite.Run(t, new(TeamInvitationRepositoryIntegrationTestSuite))
}
```

#### 4.3 Service Integration Test for Transactional Outbox

**File**: `internal/modules/user/application/services/team_invitation_service_integration_test.go`

```go
package services

import (
    "context"
    "testing"

    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/suite"

    "maagi/internal/shared/infrastructure/testutils"
)

type TeamInvitationServiceIntegrationTestSuite struct {
    testutils.UserIntegrationTestSuite
    service *TeamInvitationService
}

func (suite *TeamInvitationServiceIntegrationTestSuite) SetupSuite() {
    suite.UserIntegrationTestSuite.SetupSuite(suite.T())
    // Setup service with real dependencies
}

func (suite *TeamInvitationServiceIntegrationTestSuite) TestCreateInvitation_TransactionalConsistency() {
    ctx := context.Background()

    req := CreateInvitationRequest{
        Email:     "transactional-test@example.com",
        Role:      "agency_manager",
        InvitedBy: suite.UserID,
        TenantID:  suite.TenantID,
    }

    invitation, err := suite.service.CreateInvitation(ctx, req)
    assert.NoError(suite.T(), err)
    assert.NotNil(suite.T(), invitation)

    // Verify invitation exists in database
    found, err := suite.invitationRepo.FindByID(ctx, invitation.ID, suite.TenantID)
    assert.NoError(suite.T(), err)
    assert.Equal(suite.T(), invitation.ID, found.ID)

    // Verify event exists in outbox
    // (Query outbox table directly to verify event was saved)
    var outboxCount int64
    suite.TestDB.DB.Table("messaging.event_outbox").
        Where("aggregate_id = ?", invitation.ID.String()).
        Count(&outboxCount)
    assert.Equal(suite.T(), int64(1), outboxCount)
}

func (suite *TeamInvitationServiceIntegrationTestSuite) TestCreateInvitation_RollbackOnOutboxFailure() {
    // This test requires mocking the outbox store to simulate failure
    // After implementing, verify that invitation is NOT saved when outbox fails
}

func TestTeamInvitationServiceIntegrationTestSuite(t *testing.T) {
    suite.Run(t, new(TeamInvitationServiceIntegrationTestSuite))
}
```

## File Changes Summary

### New Files
| File | Description |
|------|-------------|
| `internal/shared/infrastructure/database/transaction_context.go` | Transaction context utilities |
| `internal/shared/infrastructure/database/transaction_context_test.go` | Unit tests |
| `internal/shared/infrastructure/repositories/transactional.go` | Base transactional repository |
| `internal/modules/user/infrastructure/repositories/team_invitation_repository_integration_test.go` | Integration tests |
| `internal/modules/user/application/services/team_invitation_service_integration_test.go` | Service integration tests |

### Modified Files
| File | Changes |
|------|---------|
| `internal/modules/user/application/services/team_invitation_service.go` | Add interface `CreateTx` method |
| `internal/modules/user/infrastructure/repositories/team_invitation_repository.go` | Add `CreateTx` implementation, update `Create` |
| `internal/modules/user/infrastructure/repositories/user_repository.go` | Add `CreateTx` implementation, update `Create` |
| `internal/modules/tenant/infrastructure/repositories/tenant_repository.go` | Add `CreateTx` implementation, update `Create` |
| `internal/modules/user/application/services/team_invitation_service.go` | Update to use AppendTx pattern |
| `internal/modules/tenant/application/services/tenant_service.go` | Update to use AppendTx pattern |
| `internal/modules/user/application/services/user_service.go` | Update to use AppendTx pattern |

## Testing Strategy

### Unit Tests
- Transaction context utilities
- Repository `CreateTx` methods (mocked db)
- Service transaction handling

### Integration Tests
- Repository `CreateTx` with real database
- Verify rollback behavior
- Verify context-based transaction propagation
- End-to-end transactional consistency

### Manual Testing
1. Create invitation via frontend
2. Verify invitation saved in database
3. Verify event in outbox table
4. Verify email sent via event handler

## Rollback Plan

If issues are discovered:

1. **Context-based fallback**: The `Create` methods check for context transaction but fall back to direct save
2. **Feature flag**: Can add feature flag to toggle between old and new behavior
3. **Gradual rollout**: Apply changes one service at a time

## Timeline

| Day | Tasks |
|-----|-------|
| Day 1 | Phase 1 (Infrastructure) + Phase 2 (Repositories) |
| Day 2 | Phase 3 (Services) + Phase 4 (Unit Tests) |
| Day 3 | Phase 4 (Integration Tests) + Manual Testing + Code Review |

## Success Criteria

1. All unit tests pass
2. All integration tests pass
3. Existing functionality unchanged (backward compatibility)
4. New invitations have both entity and event in database
5. Rollback scenarios properly clean up (no orphaned data)

## Next Steps After Implementation

1. Apply same pattern to remaining services:
   - `UserProvisioningService`
   - `OnboardingService`
   - `RegistrationService`
   - Financial module services

2. Create code generation tool for `CreateTx` methods
3. Add linter rule to enforce AppendTx pattern
4. Update developer documentation
