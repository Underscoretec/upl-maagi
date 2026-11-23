package bootstrap

import (
	"context"
	"fmt"
	"time"

	"maagi/internal/modules/health/infrastructure/population"
	"maagi/internal/shared/config"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/events"
	"maagi/internal/shared/infrastructure/messaging/inbox"
	"maagi/internal/shared/infrastructure/messaging/outbox"
	"maagi/internal/shared/infrastructure/telemetry"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Application represents the main application container with all infrastructure dependencies
// This is the central orchestrator for the bootstrap process
type Application struct {
	// Core infrastructure
	Config *config.Config
	Router *gin.Engine
	Logger domain.Logger

	// PilotPgxPool is the application's RLS-fenced pgx pool, connected as the app
	// login role (subject to RLS). Every tenant query on it goes through
	// database.RunInTenantTx / InTenantTx / the per-request PgxUoW. It replaced the
	// former GORM app.DB handle (pool-collapse). Close()d in Shutdown.
	PilotPgxPool *pgxpool.Pool

	// SuperPgxPool is the pgx equivalent of SuperDB: it connects with the
	// migration/superuser credentials (GetMigrationDSN) and, crucially, never
	// issues SET ROLE, so it bypasses RLS the same way SuperDB does. It serves
	// the auth-owned sqlc repos whose lookups run BEFORE any tenant/auth context
	// exists (login, session creation, password reset, audit). Close()d in
	// Shutdown BEFORE the app DB. Do NOT route tenant-scoped reads through it.
	SuperPgxPool *pgxpool.Pool

	// Health-scoring population (B2): api_call_logs is written async+batched by the
	// HealthTelemetry gin middleware; security_events inline best-effort. Both run on
	// SuperPgxPool. ApiCallLogWriter is Stop()ped in Shutdown (final flush) before the
	// pool closes.
	ApiCallLogWriter      *population.ApiCallLogWriter
	SecurityEventRecorder *population.SecurityEventRecorder

	// Observability
	Telemetry *telemetry.Telemetry

	// Event-driven architecture
	EventSystem *events.EventSystem

	// Transactional outbox pattern
	OutboxStore     *outbox.OutboxStore
	InboxStore      inbox.Store
	OutboxProcessor *outbox.OutboxProcessor

	// Inbox cleanup service
	InboxCleanupService *inbox.CleanupService

	// Registries for dependency management
	ServiceRegistry    *ServiceRegistry
	RepositoryRegistry *RepositoryRegistry
	ModuleRegistry     *ModuleRegistry

	// Application context
	ctx context.Context
}

// NewApplication creates a new Application instance with all infrastructure initialized
func NewApplication(
	ctx context.Context,
	cfg *config.Config,
	router *gin.Engine,
	logger domain.Logger,
	eventSystem *events.EventSystem,
) *Application {
	return &Application{
		Config:             cfg,
		Router:             router,
		Logger:             logger,
		EventSystem:        eventSystem,
		ServiceRegistry:    NewServiceRegistry(),
		RepositoryRegistry: NewRepositoryRegistry(),
		ModuleRegistry:     NewModuleRegistry(),
		ctx:                ctx,
	}
}

// StartupModules initializes all registered modules
func (app *Application) StartupModules() error {
	app.Logger.Info("Starting application modules...")

	if err := app.ModuleRegistry.StartupAll(app.ctx, app); err != nil {
		return fmt.Errorf("failed to startup modules: %w", err)
	}

	modules := app.ModuleRegistry.GetModules()
	app.Logger.Info(fmt.Sprintf("Successfully started %d modules", len(modules)))

	return nil
}

// GetContext returns the application context
func (app *Application) GetContext() context.Context {
	return app.ctx
}

// GetEventBus returns the event bus from the event system
func (app *Application) GetEventBus() domain.EventBus {
	if app.EventSystem == nil {
		return nil
	}
	return app.EventSystem.GetEventBus()
}

// InitializeTelemetry sets up OpenTelemetry observability (traces, metrics)
// This should be called early in the bootstrap process
func (app *Application) InitializeTelemetry() error {
	if !app.Config.OpenTelemetry.Enabled {
		app.Logger.Info("OpenTelemetry is disabled")
		return nil
	}

	app.Logger.Info("Initializing OpenTelemetry...",
		domain.Field{Key: "endpoint", Value: app.Config.OpenTelemetry.Endpoint},
		domain.Field{Key: "service_name", Value: app.Config.OpenTelemetry.ServiceName},
	)

	otel, err := telemetry.Initialize(app.ctx, &app.Config.OpenTelemetry)
	if err != nil {
		// Log warning but don't fail - telemetry is non-critical
		app.Logger.Warn(fmt.Sprintf("Failed to initialize OpenTelemetry: %v (continuing without telemetry)", err))
		return nil
	}

	app.Telemetry = otel
	if otel.IsEnabled() {
		app.Logger.Info("OpenTelemetry initialized successfully",
			domain.Field{Key: "endpoint", Value: app.Config.OpenTelemetry.Endpoint},
			domain.Field{Key: "sample_rate", Value: app.Config.OpenTelemetry.SampleRate},
		)
	}

	return nil
}

// InitializeMessaging initializes outbox and inbox stores for transactional messaging
// This should be called after database connection is established
func (app *Application) InitializeMessaging() error {
	app.Logger.Info("Initializing messaging infrastructure...")

	// Create outbox store for transactional event publishing on the RLS-bypassing
	// superuser pgx pool (SuperPgxPool). The background publisher/DLQ/cleanup run
	// without tenant context; the messaging.event_outbox table has no RLS policies.
	// This replaces the retired GORM SuperDB handle (#412). SaveEvent still accepts
	// a caller GORM tx; its no-tx fallback writes via the pool.
	if app.SuperPgxPool == nil {
		return fmt.Errorf("InitializeMessaging: SuperPgxPool is required for the outbox store")
	}
	app.OutboxStore = outbox.NewOutboxStorePgx(app.SuperPgxPool)
	app.Logger.Info("Outbox store initialized (pgx superuser pool)")

	// Create inbox store for idempotent event processing on the app login pgx pool
	// (PilotPgxPool). Every inbox op runs via database.RunInSystemTx (SET LOCAL ROLE
	// the execution role, no tenant GUC) — the pgx equivalent of the former
	// RunInSystemContext(app.DB, …) path. messaging.event_inbox has no RLS.
	if app.PilotPgxPool == nil {
		return fmt.Errorf("InitializeMessaging: PilotPgxPool is required for the inbox store")
	}
	app.InboxStore = inbox.NewInboxStorePgx(app.PilotPgxPool)
	app.Logger.Info("Inbox store initialized (pgx app pool)")

	// Create and start inbox cleanup service
	// Use default configuration: 7-day retention, daily cleanup
	cleanupConfig := inbox.DefaultCleanupConfig()

	// CleanupService uses slog.Logger - pass nil to use slog.Default()
	app.InboxCleanupService = inbox.NewCleanupService(
		app.InboxStore,
		cleanupConfig,
		nil, // Uses slog.Default()
	)

	// Start cleanup service in background
	app.InboxCleanupService.Start(app.ctx)
	app.Logger.Info("Inbox cleanup service started",
		domain.Field{Key: "retention_period", Value: cleanupConfig.RetentionPeriod.String()},
		domain.Field{Key: "cleanup_interval", Value: cleanupConfig.CleanupInterval.String()},
	)

	return nil
}

// Shutdown gracefully shuts down the application
func (app *Application) Shutdown(ctx context.Context) error {
	app.Logger.Info("Shutting down application...")

	// Stop inbox cleanup service first
	if app.InboxCleanupService != nil {
		app.Logger.Info("Stopping inbox cleanup service...")
		app.InboxCleanupService.Stop()
	}

	// Stop the shared River client (drains in-flight jobs, closes its pool). Looked up by interface so
	// bootstrap does not depend on the jobs package.
	if h, ok := app.ServiceRegistry.Get("shared.riverJobHost").(interface{ Stop(context.Context) error }); ok && h != nil {
		app.Logger.Info("Stopping background jobs...")
		stopCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
		if err := h.Stop(stopCtx); err != nil {
			app.Logger.Error(fmt.Sprintf("Failed to stop background jobs: %v", err))
		}
		cancel()
	}

	// Stop outbox processor (to ensure no new events are being processed)
	if app.OutboxProcessor != nil {
		app.Logger.Info("Stopping outbox processor...")
		if err := app.OutboxProcessor.Stop(ctx); err != nil {
			app.Logger.Error(fmt.Sprintf("Failed to stop outbox processor: %v", err))
		}
	}

	// Close event system
	if app.EventSystem != nil && app.EventSystem.GetEventBus() != nil {
		app.Logger.Info("Closing event bus...")
		if err := app.EventSystem.GetEventBus().Close(); err != nil {
			app.Logger.Error(fmt.Sprintf("Failed to close event bus: %v", err))
		}
	}

	// Close the application's RLS pgx pool (the former app.DB; pool-collapse).
	if app.PilotPgxPool != nil {
		app.Logger.Info("Closing application pgx pool...")
		app.PilotPgxPool.Close()
	}

	// Flush buffered api_call_logs before the pool it writes on closes.
	if app.ApiCallLogWriter != nil {
		app.Logger.Info("Flushing API-call-log writer...")
		app.ApiCallLogWriter.Stop()
	}

	// Close the auth superuser pgx pool (bypasses RLS; pre-auth reads).
	if app.SuperPgxPool != nil {
		app.Logger.Info("Closing auth superuser pgx pool...")
		app.SuperPgxPool.Close()
	}

	// Shutdown telemetry (flush remaining spans/metrics)
	if app.Telemetry != nil && app.Telemetry.IsEnabled() {
		app.Logger.Info("Shutting down OpenTelemetry...")
		shutdownCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
		if err := app.Telemetry.Shutdown(shutdownCtx); err != nil {
			app.Logger.Error(fmt.Sprintf("Failed to shutdown telemetry: %v", err))
		}
	}

	app.Logger.Info("Application shutdown complete")
	return nil
}

// GetService is a helper method to retrieve a registered service with type safety
func GetService[T any](app *Application, name string) (T, error) {
	service, ok := GetTyped[T](app.ServiceRegistry, name)
	if !ok {
		var zero T
		return zero, fmt.Errorf("service %s not found or incorrect type", name)
	}
	return service, nil
}

// GetRepository is a helper method to retrieve a registered repository with type safety
func GetRepository[T any](app *Application, name string) (T, error) {
	repo, ok := GetTypedRepo[T](app.RepositoryRegistry, name)
	if !ok {
		var zero T
		return zero, fmt.Errorf("repository %s not found or incorrect type", name)
	}
	return repo, nil
}

// MustGetService retrieves a service and panics if not found
// Useful during bootstrapping when a missing service should halt startup
func MustGetService[T any](app *Application, name string) T {
	service, err := GetService[T](app, name)
	if err != nil {
		panic(err)
	}
	return service
}

// MustGetRepository retrieves a repository and panics if not found
// Useful during bootstrapping when a missing repository should halt startup
func MustGetRepository[T any](app *Application, name string) T {
	repo, err := GetRepository[T](app, name)
	if err != nil {
		panic(err)
	}
	return repo
}
