package events

import (
	"context"
	"database/sql"
	"encoding/json"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib" // registers the "pgx" sql driver
	ownerDomain "maagi/internal/modules/owner/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/messaging/inbox"
	"maagi/internal/shared/infrastructure/messaging/outbox/outboxtest"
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

	// Create outbox table for testing (matches production schema)
	err = dbExec(db, `
		CREATE TABLE IF NOT EXISTS messaging.event_outbox (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			tenant_id UUID NOT NULL,
			aggregate_type VARCHAR(255) NOT NULL,
			aggregate_id UUID NOT NULL,
			event_type VARCHAR(255) NOT NULL,
			event_version INT NOT NULL DEFAULT 1,
			payload JSONB NOT NULL,
			metadata JSONB DEFAULT '{}',
			created_at TIMESTAMP NOT NULL DEFAULT NOW(),
			published_at TIMESTAMP NULL,
			published_attempts INT NOT NULL DEFAULT 0,
			last_error TEXT NULL,
			status VARCHAR(32) NOT NULL DEFAULT 'pending',
			dead_lettered_at TIMESTAMP NULL,
			discard_reason TEXT NULL,
			discarded_by UUID NULL,
			discarded_at TIMESTAMP NULL,
			CONSTRAINT event_outbox_version_check CHECK (event_version > 0),
			CONSTRAINT event_outbox_attempts_check CHECK (published_attempts >= 0)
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

// TestFinancialHandlers_Idempotency tests idempotency for financial event handlers
func TestFinancialHandlers_Idempotency(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	setupTestDatabase(t)
	defer cleanupTestDatabase(t)

	// Setup dependencies
	ctx := context.Background()
	inboxStore := inbox.NewInboxStorePgx(inboxPgxPool(t))
	outboxStore := outboxtest.NewFake()
	logger := &mockLogger{}

	// Create handler (using nil for services not called during these tests)
	handler := NewFinancialEventHandler(
		nil, // statementService - not called in idempotency tests
		nil, // payoutService - not called in idempotency tests
		nil, // integrationService - not called in idempotency tests
		&mockEventBus{},
		nil, // realtimeHub - tested separately with tracking
		logger,

		outboxStore,
		inboxStore,
	)

	t.Run("HandleStatementIssued - Idempotency", func(t *testing.T) {
		// Create test event
		event := createTestStatementIssuedEvent()

		// Process event first time
		err := handler.HandleStatementIssued(ctx, event)
		require.NoError(t, err)

		// Verify inbox record created
		count, err := inboxStore.CountProcessedByHandler(ctx, "FinancialEventHandler.HandleStatementIssued")
		require.NoError(t, err)
		assert.Equal(t, int64(1), count, "First processing should create inbox record")

		// Verify outbox record created (notification event)
		outboxCount, err := countOutboxEvents(outboxStore, event.TenantID.String())
		require.NoError(t, err)
		assert.Greater(t, outboxCount, int64(0), "Outbox should contain notification event")

		// Process same event again (simulating NATS redelivery)
		err = handler.HandleStatementIssued(ctx, event)
		require.NoError(t, err)

		// Verify inbox record still shows only 1 processing
		count, err = inboxStore.CountProcessedByHandler(ctx, "FinancialEventHandler.HandleStatementIssued")
		require.NoError(t, err)
		assert.Equal(t, int64(1), count, "Duplicate processing should not create another inbox record")

		// Verify no duplicate outbox events created
		newOutboxCount, err := countOutboxEvents(outboxStore, event.TenantID.String())
		require.NoError(t, err)
		assert.Equal(t, outboxCount, newOutboxCount, "Duplicate processing should not create more outbox events")
	})

	t.Run("HandleStatementPaid - Idempotency", func(t *testing.T) {
		event := createTestStatementPaidEvent()

		// First processing
		err := handler.HandleStatementPaid(ctx, event)
		require.NoError(t, err)

		// Verify inbox record
		count, err := inboxStore.CountProcessedByHandler(ctx, "FinancialEventHandler.HandleStatementPaid")
		require.NoError(t, err)
		assert.Equal(t, int64(1), count)

		// Duplicate processing
		err = handler.HandleStatementPaid(ctx, event)
		require.NoError(t, err)

		// Verify still only 1 inbox record
		count, err = inboxStore.CountProcessedByHandler(ctx, "FinancialEventHandler.HandleStatementPaid")
		require.NoError(t, err)
		assert.Equal(t, int64(1), count)
	})

	t.Run("HandleExpenseRecorded - Idempotency", func(t *testing.T) {
		event := createTestExpenseRecordedEvent()

		// First processing
		err := handler.HandleExpenseRecorded(ctx, event)
		require.NoError(t, err)

		// Verify inbox record
		count, err := inboxStore.CountProcessedByHandler(ctx, "FinancialEventHandler.HandleExpenseRecorded")
		require.NoError(t, err)
		assert.Equal(t, int64(1), count)

		// Duplicate processing
		err = handler.HandleExpenseRecorded(ctx, event)
		require.NoError(t, err)

		// Verify still only 1 inbox record
		count, err = inboxStore.CountProcessedByHandler(ctx, "FinancialEventHandler.HandleExpenseRecorded")
		require.NoError(t, err)
		assert.Equal(t, int64(1), count)
	})

	t.Run("HandleBalanceUpdated - Idempotency", func(t *testing.T) {
		event := createTestBalanceUpdatedEvent()

		// First processing
		err := handler.HandleBalanceUpdated(ctx, event)
		require.NoError(t, err)

		// Verify inbox record
		count, err := inboxStore.CountProcessedByHandler(ctx, "FinancialEventHandler.HandleBalanceUpdated")
		require.NoError(t, err)
		assert.Equal(t, int64(1), count)

		// Duplicate processing
		err = handler.HandleBalanceUpdated(ctx, event)
		require.NoError(t, err)

		// Verify still only 1 inbox record
		count, err = inboxStore.CountProcessedByHandler(ctx, "FinancialEventHandler.HandleBalanceUpdated")
		require.NoError(t, err)
		assert.Equal(t, int64(1), count)
	})
}

// countOutboxEvents counts the events recorded in the in-memory outbox fake for
// a tenant. Idempotency is enforced upstream (the handler's inbox dedup), so a
// reprocessed duplicate never reaches SaveEventCtx and the count stays flat.
func countOutboxEvents(store *outboxtest.Fake, tenantID string) (int64, error) {
	var count int64
	for _, e := range store.Events() {
		if e.GetTenantID().String() == tenantID {
			count++
		}
	}
	return count, nil
}

// TestPaymentHandlers_Idempotency tests idempotency for payment event handlers
func TestPaymentHandlers_Idempotency(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	setupTestDatabase(t)
	defer cleanupTestDatabase(t)

	ctx := context.Background()
	inboxStore := inbox.NewInboxStorePgx(inboxPgxPool(t))
	outboxStore := outboxtest.NewFake()
	logger := &mockLogger{}

	handler := NewPaymentEventHandler(
		nil, // ownerService - not called in idempotency tests
		&mockEventBus{},
		nil, // realtimeHub
		logger,

		outboxStore,
		inboxStore,
	)

	t.Run("HandlePaymentBatchCreated - Idempotency", func(t *testing.T) {
		event := createTestPaymentBatchCreatedEvent()

		// First processing
		err := handler.HandlePaymentBatchCreated(ctx, event)
		require.NoError(t, err)

		count, err := inboxStore.CountProcessedByHandler(ctx, "PaymentEventHandler.HandlePaymentBatchCreated")
		require.NoError(t, err)
		assert.Equal(t, int64(1), count)

		// Duplicate processing
		err = handler.HandlePaymentBatchCreated(ctx, event)
		require.NoError(t, err)

		// Verify still only 1 processing
		count, err = inboxStore.CountProcessedByHandler(ctx, "PaymentEventHandler.HandlePaymentBatchCreated")
		require.NoError(t, err)
		assert.Equal(t, int64(1), count)
	})

	t.Run("HandlePaymentBatchProcessed - Idempotency", func(t *testing.T) {
		event := createTestPaymentBatchProcessedEvent()

		// First processing
		err := handler.HandlePaymentBatchProcessed(ctx, event)
		require.NoError(t, err)

		count, err := inboxStore.CountProcessedByHandler(ctx, "PaymentEventHandler.HandlePaymentBatchProcessed")
		require.NoError(t, err)
		assert.Equal(t, int64(1), count)

		// Duplicate processing
		err = handler.HandlePaymentBatchProcessed(ctx, event)
		require.NoError(t, err)

		// Verify still only 1 processing
		count, err = inboxStore.CountProcessedByHandler(ctx, "PaymentEventHandler.HandlePaymentBatchProcessed")
		require.NoError(t, err)
		assert.Equal(t, int64(1), count)
	})

	t.Run("HandleCommissionCalculated - Idempotency", func(t *testing.T) {
		event := createTestCommissionCalculatedEvent()

		// First processing
		err := handler.HandleCommissionCalculated(ctx, event)
		require.NoError(t, err)

		count, err := inboxStore.CountProcessedByHandler(ctx, "PaymentEventHandler.HandleCommissionCalculated")
		require.NoError(t, err)
		assert.Equal(t, int64(1), count)

		// Duplicate processing
		err = handler.HandleCommissionCalculated(ctx, event)
		require.NoError(t, err)

		// Verify still only 1 processing
		count, err = inboxStore.CountProcessedByHandler(ctx, "PaymentEventHandler.HandleCommissionCalculated")
		require.NoError(t, err)
		assert.Equal(t, int64(1), count)
	})
}

// TestConcurrentProcessing tests race conditions with concurrent event processing
func TestConcurrentProcessing(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	setupTestDatabase(t)
	defer cleanupTestDatabase(t)

	ctx := context.Background()
	inboxStore := inbox.NewInboxStorePgx(inboxPgxPool(t))
	outboxStore := outboxtest.NewFake()
	logger := &mockLogger{}

	handler := NewFinancialEventHandler(
		nil, // statementService
		nil, // payoutService
		nil, // integrationService
		&mockEventBus{},
		nil, // realtimeHub
		logger,

		outboxStore,
		inboxStore,
	)

	t.Run("Concurrent Processing - Same Event", func(t *testing.T) {
		event := createTestStatementIssuedEvent()

		// Process same event concurrently from 10 goroutines
		var wg sync.WaitGroup
		errorsChan := make(chan error, 10)

		for i := 0; i < 10; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				err := handler.HandleStatementIssued(ctx, event)
				errorsChan <- err
			}()
		}

		wg.Wait()
		close(errorsChan)

		// All should either succeed or get "event processed concurrently" error
		errorCount := 0
		for err := range errorsChan {
			if err != nil {
				errorCount++
			}
		}

		// Some goroutines may get "event processed concurrently" error due to race condition
		// This is expected and safe - the transaction will rollback for those

		// Verify only 1 inbox record exists
		count, err := inboxStore.CountProcessedByHandler(ctx, "FinancialEventHandler.HandleStatementIssued")
		require.NoError(t, err)
		assert.Equal(t, int64(1), count, "Only one processing should be recorded despite concurrent attempts")

		// Verify only 1 outbox event was created
		outboxCount, err := countOutboxEvents(outboxStore, event.TenantID.String())
		require.NoError(t, err)
		assert.LessOrEqual(t, outboxCount, int64(1), "At most one outbox event should be created")
	})
}

// TestErrorHandling tests error scenarios
func TestErrorHandling(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	setupTestDatabase(t)
	defer cleanupTestDatabase(t)

	ctx := context.Background()
	inboxStore := inbox.NewInboxStorePgx(inboxPgxPool(t))
	outboxStore := outboxtest.NewFake()
	logger := &mockLogger{}

	t.Run("Payload Marshaling - Valid Event", func(t *testing.T) {
		handler := NewFinancialEventHandler(
			nil, // statementService
			nil, // payoutService
			nil, // integrationService
			&mockEventBus{},
			nil, // realtimeHub
			logger,

			outboxStore,
			inboxStore,
		)

		event := createTestStatementIssuedEvent()

		// Should succeed with valid event
		err := handler.HandleStatementIssued(ctx, event)
		require.NoError(t, err)

		// Verify payload stored correctly
		events, err := inboxStore.GetProcessedEvents(ctx, "FinancialEventHandler.HandleStatementIssued", 1)
		require.NoError(t, err)
		require.Len(t, events, 1)
		assert.NotNil(t, events[0].Payload)

		// Verify payload can be unmarshaled
		var payload map[string]interface{}
		err = json.Unmarshal(events[0].Payload, &payload)
		require.NoError(t, err)
		assert.Contains(t, payload, "owner_id")
	})

	t.Run("Multiple Events - Different Messages", func(t *testing.T) {
		// Create handler
		handler := NewFinancialEventHandler(
			nil,
			nil,
			nil,
			&mockEventBus{},
			nil,
			logger,

			outboxStore,
			inboxStore,
		)

		// Get initial count (there may be records from previous tests)
		initialCount, err := inboxStore.CountProcessedByHandler(ctx, "FinancialEventHandler.HandleStatementIssued")
		require.NoError(t, err)

		// Process 3 different events (different event IDs)
		for i := 0; i < 3; i++ {
			event := createTestStatementIssuedEvent() // Each call creates unique event ID
			err := handler.HandleStatementIssued(ctx, event)
			require.NoError(t, err)
		}

		// Verify 3 NEW inbox records were created (difference from initial count)
		finalCount, err := inboxStore.CountProcessedByHandler(ctx, "FinancialEventHandler.HandleStatementIssued")
		require.NoError(t, err)
		assert.Equal(t, initialCount+3, finalCount, "Each unique event should create an inbox record")
	})
}

// Test helper functions to create test events

func createTestStatementIssuedEvent() ownerDomain.OwnerStatementIssuedEvent {
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	statementID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()

	return ownerDomain.NewOwnerStatementIssuedEvent(
		statementID,
		ownerID,
		tenantID,
		userID,
		"STMT-2025-001",
		ownerDomain.StatementTypeMonthly,
		ownerDomain.StatementPeriod{
			StartDate: time.Now().AddDate(0, -1, 0),
			EndDate:   time.Now(),
		},
		sharedDomain.Money{Amount: 5000.00, Currency: "USD"},
		sharedDomain.Money{Amount: 500.00, Currency: "USD"},
		sharedDomain.Money{Amount: 450.00, Currency: "USD"},
		sharedDomain.Money{Amount: 4050.00, Currency: "USD"},
		sharedDomain.Money{Amount: 4050.00, Currency: "USD"},
		time.Now(),
		time.Now().AddDate(0, 0, 30),
	)
}

func createTestStatementPaidEvent() ownerDomain.OwnerStatementPaidEvent {
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	statementID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	paymentID := sharedDomain.NewID()

	return ownerDomain.NewOwnerStatementPaidEvent(
		statementID,
		ownerID,
		paymentID,
		tenantID,
		userID,
		"STMT-2025-001",
		"bank_transfer",
		"REF-123456",
		sharedDomain.Money{Amount: 4050.00, Currency: "USD"},
		time.Now(),
	)
}

func createTestExpenseRecordedEvent() ownerDomain.ExpenseRecordedEvent {
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	expenseID := sharedDomain.NewID()
	statementID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()

	return ownerDomain.NewExpenseRecordedEvent(
		expenseID,
		statementID,
		ownerID,
		tenantID,
		userID,
		&propertyID,
		ownerDomain.ExpenseTypeMaintenance,
		sharedDomain.Money{Amount: 200.00, Currency: "USD"},
		"Plumbing repair",
		false,
	)
}

func createTestBalanceUpdatedEvent() ownerDomain.OwnerBalanceUpdatedEvent {
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()

	return ownerDomain.NewOwnerBalanceUpdatedEvent(
		ownerID,
		tenantID,
		userID,
		1000.00,
		1500.00,
		"rental_income_received",
	)
}

func createTestPaymentBatchCreatedEvent() ownerDomain.PaymentBatchCreatedEvent {
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	batchID := sharedDomain.NewID()

	return ownerDomain.NewPaymentBatchCreatedEvent(
		batchID,
		tenantID,
		userID,
		ownerDomain.ScheduleTypeMonthly,
		sharedDomain.Money{Amount: 50000.00, Currency: "USD"},
		25,
		10,
		"2025-11-08",
	)
}

func createTestPaymentBatchProcessedEvent() ownerDomain.PaymentBatchProcessedEvent {
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	batchID := sharedDomain.NewID()

	return ownerDomain.NewPaymentBatchProcessedEvent(
		batchID,
		tenantID,
		userID,
		23,
		2,
		25,
		5000,
	)
}

func createTestCommissionCalculatedEvent() ownerDomain.CommissionCalculatedEvent {
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()

	return ownerDomain.NewCommissionCalculatedEvent(
		propertyID,
		ownerID,
		tenantID,
		userID,
		sharedDomain.Money{Amount: 2000.00, Currency: "USD"},
		sharedDomain.Money{Amount: 200.00, Currency: "USD"},
		10.0,
		ownerDomain.CommissionTypePercentage,
	)
}

// Mock implementations for testing

type mockLogger struct{}

func (m *mockLogger) Info(msg string, fields ...sharedDomain.Field)  {}
func (m *mockLogger) Warn(msg string, fields ...sharedDomain.Field)  {}
func (m *mockLogger) Error(msg string, fields ...sharedDomain.Field) {}
func (m *mockLogger) Debug(msg string, fields ...sharedDomain.Field) {}
func (m *mockLogger) Fatal(msg string, fields ...sharedDomain.Field) {}
func (m *mockLogger) With(fields ...sharedDomain.Field) sharedDomain.Logger {
	return m
}

type mockEventBus struct{}

func (m *mockEventBus) Publish(ctx context.Context, event sharedDomain.DomainEvent) error {
	return nil
}

func (m *mockEventBus) Subscribe(eventType string, handler sharedDomain.EventHandler) error {
	return nil
}

func (m *mockEventBus) Close() error {
	return nil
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
