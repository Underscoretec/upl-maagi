# Import Module - Inbox/Outbox Pattern Initialization

This document provides guidance on initializing the import module with inbox/outbox pattern support.

## Required Infrastructure Components

The import module now requires the following shared infrastructure components:

1. **OutboxStore** - For reliable event publishing
2. **InboxStore** - For idempotent event consumption
3. **OutboxProcessor** - Background worker that publishes events from outbox to NATS
4. **Database** - PostgreSQL with `messaging.event_outbox` and `messaging.event_inbox` tables

## Initialization Example

```go
package main

import (
    "context"
    "log"

    "gorm.io/gorm"

    importApp "maagi/internal/modules/import/application"
    importRepos "maagi/internal/modules/import/infrastructure/repositories"
    importServices "maagi/internal/modules/import/application/services"
    importDomain "maagi/internal/modules/import/domain"
    "maagi/internal/shared/domain"
    "maagi/internal/shared/infrastructure/messaging/inbox"
    "maagi/internal/shared/infrastructure/messaging/outbox"
    "maagi/internal/shared/infrastructure/messaging/nats"
)

// InitializeImportModule initializes the import module with inbox/outbox support
func InitializeImportModule(
    db *gorm.DB,
    natsClient *nats.Client,
    logger domain.Logger,
    realtimeNotifier importApp.RealtimeNotifier,
) error {

    // 1. Create outbox store for reliable event publishing
    outboxStore := outbox.NewOutboxStore(db)

    // 2. Create inbox store for idempotent event consumption
    inboxStore := inbox.NewInboxStore(db)

    // 3. Create import job repository with outbox support
    importJobRepo := importRepos.NewPostgresImportJobRepository(db, outboxStore)

    // 4. Create processor registry and register processors
    processorRegistry := importServices.NewImportProcessorRegistry()

    // Register your processors here
    // Example:
    // prospectProcessor := processors.NewProspectImportProcessor(prospectRepo, logger)
    // processorRegistry.RegisterProcessor(importDomain.EntityTypeProspect, prospectProcessor)

    // 5. Create import orchestrator
    orchestrator := importServices.NewImportOrchestrator(
        importJobRepo,
        processorRegistry,
        nil, // eventPublisher not needed anymore - using outbox
        fileService, // your file service implementation
        logger,
    )

    // 6. Create import event handler with inbox support
    eventHandler := importApp.NewImportJobEventHandler(
        orchestrator,
        realtimeNotifier,
        inboxStore,
        logger,
    )

    // 7. Subscribe to import events on NATS
    if err := subscribeToImportEvents(natsClient, eventHandler, logger); err != nil {
        return fmt.Errorf("failed to subscribe to import events: %w", err)
    }

    // 8. Start outbox processor (background worker)
    go startOutboxProcessor(context.Background(), db, outboxStore, natsClient, logger)

    logger.Info("Import module initialized with inbox/outbox pattern")
    return nil
}

// subscribeToImportEvents subscribes to import-related NATS events
func subscribeToImportEvents(
    natsClient *nats.Client,
    handler *importApp.ImportJobEventHandler,
    logger domain.Logger,
) error {

    // Subscribe to job created events
    if err := natsClient.Subscribe(
        "events",
        "import.job.created",
        "import-job-created-consumer",
        handler.HandleJobCreatedEvent,
    ); err != nil {
        return fmt.Errorf("failed to subscribe to job created events: %w", err)
    }

    // Subscribe to status changed events
    if err := natsClient.Subscribe(
        "events",
        "import.job.status_changed",
        "import-job-status-consumer",
        handler.HandleJobStatusChangedEvent,
    ); err != nil {
        return fmt.Errorf("failed to subscribe to status changed events: %w", err)
    }

    // Subscribe to completed events
    if err := natsClient.Subscribe(
        "events",
        "import.job.completed",
        "import-job-completed-consumer",
        handler.HandleJobCompletedEvent,
    ); err != nil {
        return fmt.Errorf("failed to subscribe to completed events: %w", err)
    }

    logger.Info("Subscribed to import events on NATS")
    return nil
}

// startOutboxProcessor starts the background worker that publishes events from outbox to NATS
func startOutboxProcessor(
    ctx context.Context,
    db *gorm.DB,
    outboxStore *outbox.OutboxStore,
    natsClient *nats.Client,
    logger domain.Logger,
) {
    processor := outbox.NewProcessor(outboxStore, natsClient, logger)

    // Start processing with 5-second intervals
    processor.Start(ctx, 5*time.Second)

    logger.Info("Outbox processor started")
}
```

## Database Schema Requirements

Ensure your database has the following tables created:

```sql
-- Outbox table for reliable event publishing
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
    last_error TEXT NULL
);

CREATE INDEX IF NOT EXISTS idx_outbox_unpublished
    ON messaging.event_outbox (created_at)
    WHERE published_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_outbox_tenant
    ON messaging.event_outbox (tenant_id);

-- Inbox table for idempotent event consumption
CREATE TABLE IF NOT EXISTS messaging.event_inbox (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    message_id VARCHAR(255) NOT NULL,
    handler_name VARCHAR(255) NOT NULL,
    event_type VARCHAR(255) NOT NULL,
    payload JSONB NOT NULL,
    processed_at TIMESTAMP NOT NULL DEFAULT NOW(),
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    CONSTRAINT idx_inbox_message_handler UNIQUE (message_id, handler_name)
);

CREATE INDEX IF NOT EXISTS idx_inbox_tenant
    ON messaging.event_inbox (tenant_id);

CREATE INDEX IF NOT EXISTS idx_inbox_processed_at
    ON messaging.event_inbox (processed_at);
```

## Migration Steps

If you're updating an existing deployment:

1. **Add database tables** - Run the SQL schema above to create inbox/outbox tables
2. **Update repository initialization** - Pass `outboxStore` to `NewPostgresImportJobRepository`
3. **Update event handler initialization** - Pass `inboxStore` to `NewImportJobEventHandler`
4. **Start outbox processor** - Ensure the background worker is running
5. **Deploy changes** - Deploy the updated code
6. **Verify events** - Check that events are flowing through the outbox to NATS

## Event Flow

### Publishing Events (Outbox Pattern)

1. **Domain Logic** → `ImportJob.StartProcessing()` adds event to aggregate
2. **Repository** → `jobRepo.Save(ctx, job)` saves job + events to outbox in transaction
3. **Outbox Processor** → Background worker reads outbox and publishes to NATS
4. **NATS** → Events are delivered to subscribers

### Consuming Events (Inbox Pattern)

1. **NATS** → Event delivered to subscriber
2. **Event Handler** → `handler.HandleJobCreatedEvent(ctx, eventData)`
3. **Inbox Check** → `inboxStore.ProcessIdempotent()` checks if already processed
4. **Handler Logic** → If not processed, execute handler and mark as processed
5. **Database** → Handler result + inbox entry saved in transaction

## Benefits

- **Reliability**: Events are persisted before publishing, ensuring no event loss
- **Idempotency**: Events are processed exactly once, even with retries/redeliveries
- **Transactional Consistency**: Database changes and events are committed together
- **Observability**: Event publishing attempts/failures are tracked in outbox table
- **Decoupling**: Modules don't need direct NATS dependency for publishing

## Monitoring

Monitor the following metrics:

1. **Unpublished Events**: `SELECT COUNT(*) FROM messaging.event_outbox WHERE published_at IS NULL`
2. **Failed Events**: `SELECT COUNT(*) FROM messaging.event_outbox WHERE published_attempts >= 5`
3. **Processing Rate**: Track events processed per minute
4. **Inbox Size**: Monitor growth of inbox table for cleanup scheduling

## Cleanup

Periodically clean up old processed events:

```go
// Clean up published outbox events older than 7 days
outboxStore.CleanupPublishedEvents(ctx, 7*24*time.Hour)

// Clean up processed inbox events older than 30 days
inboxStore.CleanupProcessedEvents(ctx, 30*24*time.Hour)
```

## Troubleshooting

### Events not being published

1. Check if outbox processor is running
2. Query outbox table for unpublished events
3. Check outbox processor logs for errors
4. Verify NATS connection is healthy

### Duplicate event processing

1. Verify inbox store is configured correctly
2. Check unique constraint on inbox table
3. Ensure message IDs are unique across events
4. Check handler names match exactly

### Performance issues

1. Add indexes on outbox/inbox tables for tenant_id
2. Tune outbox processor batch size and interval
3. Monitor database query performance
4. Consider archiving old events to separate table
