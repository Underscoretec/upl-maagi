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
	ownerDomain "maagi/internal/modules/owner/domain"
	propertyDomain "maagi/internal/modules/property/domain"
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

	err = dbExec(db, "CREATE SCHEMA IF NOT EXISTS owner").Error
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

	// Create property_owners table for testing
	err = dbExec(db, `
		CREATE TABLE IF NOT EXISTS owner.property_owners (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			tenant_id UUID NOT NULL,
			owner_id UUID NOT NULL,
			property_id UUID NOT NULL,
			ownership_type VARCHAR(50) NOT NULL,
			ownership_percentage DECIMAL(5,2) NOT NULL,
			acquisition_date TIMESTAMP NOT NULL,
			is_primary BOOLEAN NOT NULL DEFAULT false,
			active BOOLEAN NOT NULL DEFAULT true,
			created_at TIMESTAMP NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
			created_by UUID
		)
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

// mockPropertyOwnerRepository is a mock implementation for testing
type mockPropertyOwnerRepository struct {
	mu            sync.Mutex
	createCalled  int
	createdOwners []*ownerDomain.PropertyOwner
	shouldFail    bool
}

func (m *mockPropertyOwnerRepository) Create(ctx context.Context, owner *ownerDomain.PropertyOwner) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.shouldFail {
		return assert.AnError
	}

	m.createCalled++
	m.createdOwners = append(m.createdOwners, owner)
	return nil
}

func (m *mockPropertyOwnerRepository) FindByID(ctx context.Context, id sharedDomain.ID) (*ownerDomain.PropertyOwner, error) {
	return nil, nil
}

func (m *mockPropertyOwnerRepository) FindByProperty(ctx context.Context, propertyID sharedDomain.ID) ([]*ownerDomain.PropertyOwner, error) {
	return nil, nil
}

func (m *mockPropertyOwnerRepository) FindByOwner(ctx context.Context, ownerID sharedDomain.ID) ([]*ownerDomain.PropertyOwner, error) {
	return nil, nil
}

func (m *mockPropertyOwnerRepository) FindByPropertyAndOwner(ctx context.Context, propertyID, ownerID sharedDomain.ID) (*ownerDomain.PropertyOwner, error) {
	return nil, nil
}

func (m *mockPropertyOwnerRepository) Update(ctx context.Context, owner *ownerDomain.PropertyOwner) error {
	return nil
}

func (m *mockPropertyOwnerRepository) Delete(ctx context.Context, id sharedDomain.ID) error {
	return nil
}

func (m *mockPropertyOwnerRepository) GetTotalOwnershipPercentage(ctx context.Context, propertyID sharedDomain.ID) (float64, error) {
	return 0.0, nil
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

// TestPropertyRegisteredHandler_Idempotency tests idempotency for PropertyRegistered event
func TestPropertyRegisteredHandler_Idempotency(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	setupTestDatabase(t)
	defer cleanupTestDatabase(t)

	// Setup dependencies
	ctx := context.Background()
	inboxStore := inbox.NewInboxStorePgx(inboxPgxPool(t))
	logger := &mockLogger{}
	mockRepo := &mockPropertyOwnerRepository{}

	// Create handler
	handler := NewPropertyRegisteredHandler(logger, mockRepo, inboxStore)

	t.Run("PropertyRegistered - Idempotency", func(t *testing.T) {
		// Create test event
		event := createTestPropertyRegisteredEvent()

		// Process event first time
		err := handler.Handle(ctx, event)
		require.NoError(t, err)

		// Verify inbox record created
		count, err := inboxStore.CountProcessedByHandler(ctx, "PropertyRegisteredHandler.Handle")
		require.NoError(t, err)
		assert.Equal(t, int64(1), count, "First processing should create inbox record")

		// Verify repository called once
		assert.Equal(t, 1, mockRepo.createCalled, "Repository should be called once")
		assert.Len(t, mockRepo.createdOwners, 1, "Should create one ownership record")

		// Process same event again (simulating NATS redelivery)
		err = handler.Handle(ctx, event)
		require.NoError(t, err)

		// Verify inbox count unchanged
		count, err = inboxStore.CountProcessedByHandler(ctx, "PropertyRegisteredHandler.Handle")
		require.NoError(t, err)
		assert.Equal(t, int64(1), count, "Second processing should not create new inbox record")

		// Verify repository NOT called again
		assert.Equal(t, 1, mockRepo.createCalled, "Repository should still only be called once (idempotent)")
		assert.Len(t, mockRepo.createdOwners, 1, "Should still have only one ownership record")
	})

	t.Run("PropertyRegistered - Concurrent Processing", func(t *testing.T) {
		// Create new handler and mock repo for concurrent test
		concurrentMockRepo := &mockPropertyOwnerRepository{}
		concurrentHandler := NewPropertyRegisteredHandler(logger, concurrentMockRepo, inboxStore)

		event := createTestPropertyRegisteredEvent()
		// Change event ID to avoid conflict with previous test
		event.EventID = sharedDomain.NewID()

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

		// Verify exactly one inbox record created
		count, err := inboxStore.CountProcessedByHandler(ctx, "PropertyRegisteredHandler.Handle")
		require.NoError(t, err)
		assert.Equal(t, int64(2), count, "Should have 2 inbox records total (1 from previous test + 1 from this test)")

		// Verify repository called exactly once
		assert.Equal(t, 1, concurrentMockRepo.createCalled, "Repository should be called exactly once despite concurrent processing")
	})
}

// createTestPropertyRegisteredEvent creates a test PropertyRegistered event
func createTestPropertyRegisteredEvent() *propertyDomain.PropertyRegisteredEvent {
	tenantID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()

	return &propertyDomain.PropertyRegisteredEvent{
		BaseDomainEvent: sharedDomain.NewBaseDomainEvent(
			"PropertyRegistered",
			propertyID,
			"Property",
			ownerID,
			tenantID,
		),
		PropertyID:   propertyID,
		Title:        "Test Property",
		PropertyType: propertyDomain.PropertyTypeApartment,
		OwnerID:      ownerID,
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
