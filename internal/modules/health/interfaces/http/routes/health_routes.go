package routes

import (
	"fmt"
	"log/slog"
	"os"
	"time"

	"maagi/cmd/api/bootstrap"
	healthHttp "maagi/internal/modules/health/interfaces/http"
	healthServices "maagi/internal/modules/health/application/services"
	healthRepos "maagi/internal/modules/health/infrastructure/repositories"
	"maagi/internal/shared/config"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

// SetupHealthRoutes sets up all health monitoring routes with authentication
func SetupHealthRoutes(r *gin.Engine, cfg *config.Config, authMiddleware gin.HandlerFunc, app *bootstrap.Application) {
	// Initialize logger
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	// Initialize Redis client for analytics caching
	redisAddr := fmt.Sprintf("%s:%d", cfg.Redis.Host, cfg.Redis.Port)
	redisClient := redis.NewClient(&redis.Options{
		Addr:     redisAddr,
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})

	// Initialize services without gRPC for now
	// TODO: Add gRPC support when needed
	//
	// All three health services persist via the pgx/sqlc repository: per-tenant
	// reads/writes on the RLS-fenced pilot pool (app_user), cross-tenant platform
	// reads on the migration_role SuperPgxPool (bypasses RLS). The application-layer
	// services depend only on the store ports (driver-free).
	tenantHealthStore := healthRepos.NewTenantHealthRepository(app.PilotPgxPool, app.SuperPgxPool)
	tenantHealthService := healthServices.NewTenantHealthService(
		tenantHealthStore,
		nil, // grpcHealthClient
		logger,
		false, // useGRPC
	)

	trendService := healthServices.NewHealthTrendService(
		tenantHealthStore, // same pgx repo also implements HealthTrendStore
		nil,               // grpcHealthClient
		logger,
		false, // useGRPC
	)

	// Initialize Platform Analytics Service (same pgx repo implements its store).
	analyticsService := healthServices.NewPlatformAnalyticsService(
		tenantHealthStore,
		redisClient,
		logger,
	)

	// Initialize HTTP handlers
	healthHandler := healthHttp.NewTenantHealthHandler(
		tenantHealthService,
		trendService,
		analyticsService,
	)

	// Register routes under /api/v1 with authentication
	v1 := r.Group("/api/v1")
	healthHandler.RegisterRoutes(v1, authMiddleware)

	// Register messaging metrics endpoints
	healthGroup := v1.Group("/health")
	healthGroup.Use(authMiddleware)
	{
		// Outbox metrics endpoint
		healthGroup.GET("/outbox", func(c *gin.Context) {
			// Check if outbox processor is available
			if app.OutboxProcessor == nil {
				c.JSON(500, gin.H{
					"status": "error",
					"error":  "outbox processor not initialized",
				})
				return
			}

			// Get outbox metrics
			metrics, err := app.OutboxProcessor.GetMetrics(c.Request.Context())
			if err != nil {
				c.JSON(500, gin.H{
					"status": "error",
					"error":  err.Error(),
				})
				return
			}

			// Return metrics
			c.JSON(200, gin.H{
				"status": "healthy",
				"metrics": gin.H{
					"unpublished_count": metrics.UnpublishedCount,
					"failed_count":      metrics.FailedCount,
				},
			})
		})

		// Inbox metrics endpoint
		healthGroup.GET("/inbox", func(c *gin.Context) {
			// Check if inbox store is available
			if app.InboxStore == nil {
				c.JSON(500, gin.H{
					"status": "error",
					"error":  "inbox store not initialized",
				})
				return
			}

			ctx := c.Request.Context()

			// Get total processed events
			totalProcessed, err := app.InboxStore.CountProcessed(ctx)
			if err != nil {
				c.JSON(500, gin.H{
					"status": "error",
					"error":  fmt.Sprintf("failed to get total count: %v", err),
				})
				return
			}

			// Get processed in last hour
			oneHourAgo := time.Now().Add(-1 * time.Hour)
			lastHour, err := app.InboxStore.CountProcessedSince(ctx, oneHourAgo)
			if err != nil {
				c.JSON(500, gin.H{
					"status": "error",
					"error":  fmt.Sprintf("failed to get last hour count: %v", err),
				})
				return
			}

			// Get processed in last 24 hours
			oneDayAgo := time.Now().Add(-24 * time.Hour)
			last24Hours, err := app.InboxStore.CountProcessedSince(ctx, oneDayAgo)
			if err != nil {
				c.JSON(500, gin.H{
					"status": "error",
					"error":  fmt.Sprintf("failed to get last 24h count: %v", err),
				})
				return
			}

			// Get handler statistics
			byHandler, err := app.InboxStore.GetHandlerStatistics(ctx)
			if err != nil {
				c.JSON(500, gin.H{
					"status": "error",
					"error":  fmt.Sprintf("failed to get handler stats: %v", err),
				})
				return
			}

			// Get event type statistics
			byEventType, err := app.InboxStore.GetEventTypeStatistics(ctx)
			if err != nil {
				c.JSON(500, gin.H{
					"status": "error",
					"error":  fmt.Sprintf("failed to get event type stats: %v", err),
				})
				return
			}

			// Get storage size
			storageBytes, err := app.InboxStore.GetStorageSize(ctx)
			if err != nil {
				// Log error but don't fail the request
				logger.Warn("failed to get inbox storage size", "error", err)
				storageBytes = 0
			}

			// Calculate storage in MB
			storageMB := float64(storageBytes) / (1024 * 1024)

			// Return comprehensive metrics
			c.JSON(200, gin.H{
				"success": true,
				"data": gin.H{
					"total_processed":     totalProcessed,
					"processed_last_hour": lastHour,
					"processed_last_24h":  last24Hours,
					"by_handler":          byHandler,
					"by_event_type":       byEventType,
					"storage_mb":          fmt.Sprintf("%.2f", storageMB),
				},
			})
		})
	}

	logger.Info("✅ Health monitoring routes registered successfully with authentication")
}
