package events

import (
	"context"
	"database/sql"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib" // registers the "pgx" sql driver
	tenantDomain "maagi/internal/modules/tenant/domain"
	userEventHandlers "maagi/internal/modules/user/application/eventhandlers"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/messaging/inbox"
	integrationTests "maagi/internal/shared/integration_tests"
)

var (
	testContainer *integrationTests.TestDBContainer
	testDB        *sql.DB
)

// setupTestDatabase initializes test database with required schemas
// inboxPgxPool opens a pgx pool over the shared testcontainer so the inbox runs
// on real pgx (NewInboxStorePgx) — the production path. setupTestDatabase
// creates the messaging schema on the same container.
func inboxPgxPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	pool, err := database.NewPilotPgxPool(context.Background(), testContainer.DSN)
	require.NoError(t, err)
	t.Cleanup(func() { pool.Close() })
	return pool
}

func setupTestDatabase(t *testing.T) *sql.DB {
	ctx := context.Background()

	var err error
	testContainer, err = integrationTests.SetupTestDatabase(ctx)
	require.NoError(t, err)

	db := seedGorm(testContainer.DSN)

	// Create required schemas
	err = dbExec(db, "CREATE SCHEMA IF NOT EXISTS messaging").Error
	require.NoError(t, err)

	// Create inbox table
	err = dbExec(db, `
		CREATE TABLE IF NOT EXISTS messaging.event_inbox (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			tenant_id UUID NOT NULL,
			message_id VARCHAR(255) NOT NULL,
			handler_name VARCHAR(255) NOT NULL,
			event_type VARCHAR(255) NOT NULL,
			payload JSONB NOT NULL,
			processed_at TIMESTAMP NOT NULL DEFAULT NOW(),
			created_at TIMESTAMP NOT NULL DEFAULT NOW(),
			CONSTRAINT event_inbox_message_id_check CHECK (LENGTH(message_id) > 0),
			CONSTRAINT event_inbox_handler_name_check CHECK (LENGTH(handler_name) > 0)
		)
	`).Error
	require.NoError(t, err)

	// Create unique index for idempotency
	err = dbExec(db, `
		CREATE UNIQUE INDEX IF NOT EXISTS idx_inbox_message_handler
		ON messaging.event_inbox(message_id, handler_name)
	`).Error
	require.NoError(t, err)

	testDB = db
	return db
}

// cleanupTestDatabase tears down test database
func cleanupTestDatabase(t *testing.T) {
	if testContainer != nil {
		ctx := context.Background()
		err := testContainer.TeardownTestDatabase(ctx)
		require.NoError(t, err)
	}
}

// mockUserProvisioningService for testing
type mockUserProvisioningService struct {
	mu                     sync.Mutex
	provisionCalled        int
	provisionedTenantIDs   []sharedDomain.ID
	provisionedAdminEmails []string
	shouldFail             bool
}

func (m *mockUserProvisioningService) ProvisionUserFromTenantCreation(ctx context.Context, event *tenantDomain.TenantCreatedEvent) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.shouldFail {
		return assert.AnError
	}

	m.provisionCalled++
	m.provisionedTenantIDs = append(m.provisionedTenantIDs, event.AggregateID)
	m.provisionedAdminEmails = append(m.provisionedAdminEmails, event.AdminEmail)
	return nil
}

// mockRoleTemplateService for testing
type mockRoleTemplateService struct {
	mu                 sync.Mutex
	provisionCalled    int
	provisionedTenants []sharedDomain.ID
	shouldFail         bool
}

func (m *mockRoleTemplateService) ProvisionRoles(ctx context.Context, tenantID sharedDomain.ID, templateType, planType string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.shouldFail {
		return assert.AnError
	}

	m.provisionCalled++
	m.provisionedTenants = append(m.provisionedTenants, tenantID)
	return nil
}

func (m *mockRoleTemplateService) CountRolesForTenant(ctx context.Context, tenantID sharedDomain.ID) (int, error) {
	return 0, nil
}

// mockLogger for testing
type mockLogger struct{}

func (m *mockLogger) Info(msg string, fields ...sharedDomain.Field)  {}
func (m *mockLogger) Error(msg string, fields ...sharedDomain.Field) {}
func (m *mockLogger) Warn(msg string, fields ...sharedDomain.Field)  {}
func (m *mockLogger) Debug(msg string, fields ...sharedDomain.Field) {}
func (m *mockLogger) Fatal(msg string, fields ...sharedDomain.Field) {}
func (m *mockLogger) With(fields ...sharedDomain.Field) sharedDomain.Logger {
	return m
}

// TestTenantCreatedHandler_Idempotency tests idempotency for TenantCreated user provisioning
func TestTenantCreatedHandler_Idempotency(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	setupTestDatabase(t)
	defer cleanupTestDatabase(t)

	// Setup dependencies
	ctx := context.Background()
	inboxStore := inbox.NewInboxStorePgx(inboxPgxPool(t))
	logger := &mockLogger{}
	mockService := &mockUserProvisioningService{}

	// Create handler
	handler := NewTenantCreatedHandler(mockService, logger, inboxStore, nil)

	t.Run("TenantCreated - Idempotency", func(t *testing.T) {
		// Create test event
		event := createTestTenantCreatedEvent()

		// Process event first time
		err := handler.Handle(ctx, event)
		require.NoError(t, err)

		// Verify inbox record created
		count, err := inboxStore.CountProcessedByHandler(ctx, "TenantCreatedHandler.Handle")
		require.NoError(t, err)
		assert.Equal(t, int64(1), count, "First processing should create inbox record")

		// Verify service called once
		assert.Equal(t, 1, mockService.provisionCalled, "Service should be called once")
		assert.Len(t, mockService.provisionedTenantIDs, 1, "Should provision one tenant")
		assert.Equal(t, "admin@test.com", mockService.provisionedAdminEmails[0])

		// Process same event again (simulating NATS redelivery)
		err = handler.Handle(ctx, event)
		require.NoError(t, err)

		// Verify inbox count unchanged
		count, err = inboxStore.CountProcessedByHandler(ctx, "TenantCreatedHandler.Handle")
		require.NoError(t, err)
		assert.Equal(t, int64(1), count, "Second processing should not create new inbox record")

		// Verify service NOT called again
		assert.Equal(t, 1, mockService.provisionCalled, "Service should still only be called once (idempotent)")
		assert.Len(t, mockService.provisionedTenantIDs, 1, "Should still have only one provisioned tenant")
	})

	t.Run("TenantCreated - Concurrent Processing", func(t *testing.T) {
		// Create new handler and mock service for concurrent test
		concurrentMockService := &mockUserProvisioningService{}
		concurrentHandler := NewTenantCreatedHandler(concurrentMockService, logger, inboxStore, nil)

		event := createTestTenantCreatedEvent()
		// Change event ID to avoid conflict with previous test
		event.EventID = sharedDomain.NewID()
		event.AggregateID = sharedDomain.NewID()

		// Process event concurrently (simulating duplicate delivery)
		var wg sync.WaitGroup
		errorsChan := make(chan error, 5)

		for i := 0; i < 5; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				if err := concurrentHandler.Handle(ctx, event); err != nil {
					errorsChan <- err
				}
			}()
		}

		wg.Wait()
		close(errorsChan)

		// Check for errors
		var errors []error
		for err := range errorsChan {
			errors = append(errors, err)
		}
		assert.Empty(t, errors, "Concurrent processing should not produce errors")

		// Verify exactly one inbox record created for this event
		count, err := inboxStore.CountProcessedByHandler(ctx, "TenantCreatedHandler.Handle")
		require.NoError(t, err)
		assert.Equal(t, int64(2), count, "Should have 2 inbox records total (1 from previous test + 1 from this test)")

		// Verify service called exactly once
		assert.Equal(t, 1, concurrentMockService.provisionCalled, "Service should be called exactly once despite concurrent processing")
	})
}

// TestRoleProvisioningHandler_Idempotency tests idempotency for role provisioning
func TestRoleProvisioningHandler_Idempotency(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	setupTestDatabase(t)
	defer cleanupTestDatabase(t)

	// Setup dependencies
	ctx := context.Background()
	inboxStore := inbox.NewInboxStorePgx(inboxPgxPool(t))
	logger := &mockLogger{}
	mockService := &mockRoleTemplateService{}

	// Create handler
	handler := userEventHandlers.NewRoleProvisioningHandler(mockService, logger, inboxStore, nil)

	t.Run("RoleProvisioning - Idempotency", func(t *testing.T) {
		// Create test event
		event := createTestTenantCreatedEvent()

		// Process event first time
		err := handler.Handle(ctx, event)
		require.NoError(t, err)

		// Verify inbox record created
		count, err := inboxStore.CountProcessedByHandler(ctx, "RoleProvisioningHandler.Handle")
		require.NoError(t, err)
		assert.Equal(t, int64(1), count, "First processing should create inbox record")

		// Verify service called once
		assert.Equal(t, 1, mockService.provisionCalled, "Service should be called once")
		assert.Len(t, mockService.provisionedTenants, 1, "Should provision roles for one tenant")

		// Process same event again (simulating NATS redelivery)
		err = handler.Handle(ctx, event)
		require.NoError(t, err)

		// Verify inbox count unchanged
		count, err = inboxStore.CountProcessedByHandler(ctx, "RoleProvisioningHandler.Handle")
		require.NoError(t, err)
		assert.Equal(t, int64(1), count, "Second processing should not create new inbox record")

		// Verify service NOT called again
		assert.Equal(t, 1, mockService.provisionCalled, "Service should still only be called once (idempotent)")
		assert.Len(t, mockService.provisionedTenants, 1, "Should still have only one provisioned tenant")
	})

	t.Run("RoleProvisioning - Concurrent Processing", func(t *testing.T) {
		// Create new handler and mock service for concurrent test
		concurrentMockService := &mockRoleTemplateService{}
		concurrentHandler := userEventHandlers.NewRoleProvisioningHandler(concurrentMockService, logger, inboxStore, nil)

		event := createTestTenantCreatedEvent()
		// Change event ID to avoid conflict with previous test
		event.EventID = sharedDomain.NewID()
		event.AggregateID = sharedDomain.NewID()

		// Process event concurrently (simulating duplicate delivery)
		var wg sync.WaitGroup
		errorsChan := make(chan error, 5)

		for i := 0; i < 5; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				if err := concurrentHandler.Handle(ctx, event); err != nil {
					errorsChan <- err
				}
			}()
		}

		wg.Wait()
		close(errorsChan)

		// Check for errors
		var errors []error
		for err := range errorsChan {
			errors = append(errors, err)
		}
		assert.Empty(t, errors, "Concurrent processing should not produce errors")

		// Verify exactly one inbox record created for this event
		count, err := inboxStore.CountProcessedByHandler(ctx, "RoleProvisioningHandler.Handle")
		require.NoError(t, err)
		assert.Equal(t, int64(2), count, "Should have 2 inbox records total (1 from previous test + 1 from this test)")

		// Verify service called exactly once
		assert.Equal(t, 1, concurrentMockService.provisionCalled, "Service should be called exactly once despite concurrent processing")
	})
}

// createTestTenantCreatedEvent creates a test TenantCreated event
func createTestTenantCreatedEvent() *tenantDomain.TenantCreatedEvent {
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()

	return &tenantDomain.TenantCreatedEvent{
		BaseDomainEvent: sharedDomain.NewBaseDomainEvent(
			"tenant.created",
			tenantID,
			"Tenant",
			userID,
			tenantID,
		),
		TenantName: "Test Company",
		AdminEmail: "admin@test.com",
		PlanType:   "starter",
		Template:   "real-estate",
	}
}

// seedGorm opens a local GORM handle over the clone DSN for seeding fixtures (the
// shared testbed is GORM-free; these tests keep GORM's ?-style raw Exec seeding
// pending a later sweep).
type execResult struct{ Error error }

func dbExec(db *sql.DB, query string, args ...any) execResult {
	_, err := db.Exec(query, args...)
	return execResult{Error: err}
}

func seedGorm(dsn string) *sql.DB {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		panic("open seed gorm: " + err.Error())
	}
	return db
}
