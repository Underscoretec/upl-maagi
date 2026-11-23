package bootstrap

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"maagi/internal/shared/config"
	"maagi/internal/shared/infrastructure/events"
	grpcServer "maagi/internal/grpc/server"
	"maagi/internal/shared/domain"

	"github.com/gin-gonic/gin"
)

// StartServers starts HTTP and gRPC servers with graceful shutdown handling
func StartServers(
	cfg *config.Config,
	router *gin.Engine,
	eventSystem *events.EventSystem,
	logger domain.Logger,
	app *Application,
	grpcSrv *grpcServer.GRPCServer,
) {
	log.Printf("🚀 Server starting on %s", cfg.GetServerAddress())
	log.Printf("📊 Environment: %s", cfg.Server.Env)
	log.Printf("🗄️  Database: %s:%d/%s", cfg.Database.Host, cfg.Database.Port, cfg.Database.Name)

	// A server that cannot start (typically its port is taken by another API
	// process) must stop this process: otherwise it keeps running its background
	// workers (job queue, event consumers) unseen, possibly on older code.
	serverErr := make(chan error, 2)

	// Start gRPC server if provided
	if grpcSrv != nil && cfg.FeatureFlags.GRPCServerEnabled {
		go func() {
			if err := grpcSrv.Start(); err != nil {
				serverErr <- fmt.Errorf("gRPC server: %w", err)
			}
		}()
		log.Printf("🔌 gRPC server started on port %d", cfg.GRPC.Port)
	} else {
		log.Println("🔌 gRPC server disabled via feature flags")
	}

	// Setup graceful shutdown
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Start HTTP server in a goroutine
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		if err := router.Run(cfg.GetServerAddress()); err != nil {
			serverErr <- fmt.Errorf("HTTP server: %w", err)
		}
	}()

	// Wait for an interrupt signal, or a server that failed to start.
	var startErr error
	select {
	case <-ctx.Done():
	case startErr = <-serverErr:
		log.Printf("❌ %v — stopping", startErr)
	}
	log.Println("🛑 Shutting down servers...")

	// Give outstanding requests 30 seconds to complete
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Shutdown gRPC server gracefully
	if grpcSrv != nil {
		go func() {
			grpcSrv.Stop(shutdownCtx)
			log.Println("✅ gRPC server shutdown complete")
		}()
	}

	// Shutdown application
	if err := app.Shutdown(shutdownCtx); err != nil {
		log.Printf("Error during application shutdown: %v", err)
	}

	// Wait for servers to shutdown or timeout
	select {
	case <-shutdownCtx.Done():
		log.Println("⏰ Shutdown timeout reached")
	default:
		log.Println("✅ HTTP server shutdown complete")
	}
	if startErr != nil {
		os.Exit(1)
	}
}

// InitializeEventSystem creates the NATS-based event system
func InitializeEventSystem(cfg *config.Config, logger domain.Logger) (*events.EventSystem, error) {
	// Get default config and override NATS URL
	eventConfig := events.DefaultEventBusConfig()
	eventConfig.NATS.URL = cfg.NATS.URL

	eventSystem, err := events.NewEventSystem(eventConfig, logger)
	if err != nil {
		return nil, fmt.Errorf("failed to create event system: %w", err)
	}

	return eventSystem, nil
}
