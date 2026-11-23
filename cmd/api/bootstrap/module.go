package bootstrap

import (
	"context"
	"fmt"
)

// Module represents a self-contained business module with a single initialization method
// Following the Hybrid Modular Bootstrapping pattern (Alternative 1+)
//
// Each module is responsible for:
// - Initializing its own repositories
// - Initializing its own services
// - Registering HTTP routes
// - Registering event handlers
// - Managing module-specific dependencies
//
// Example implementation:
//
//	type AuthModule struct {
//	    authService *authServices.AuthenticationService
//	}
//
//	func (m *AuthModule) Startup(ctx context.Context, app *Application) error {
//	    // 1. Initialize repositories
//	    userRepo := userRepositories.NewUserRepository(app.DB)
//	    app.RepositoryRegistry.Register("user", userRepo)
//
//	    // 2. Initialize services
//	    m.authService = authServices.NewAuthenticationService(userRepo, app.Logger)
//	    app.ServiceRegistry.Register("auth", m.authService)
//
//	    // 3. Register HTTP routes
//	    authRoutes.RegisterRoutes(app.Router, m.authService)
//
//	    // 4. Register event handlers
//	    app.EventBus.Subscribe("user.registered", m.handleUserRegistered)
//
//	    return nil
//	}
type Module interface {
	// Startup initializes the module with all its dependencies
	// This method is called during application bootstrapping
	//
	// The Application parameter provides access to:
	// - Infrastructure (DB, NATS, Redis, Logger)
	// - Registries (ServiceRegistry, RepositoryRegistry)
	// - Router for HTTP endpoints
	// - EventBus for domain events
	//
	// Returns an error if module initialization fails
	Startup(ctx context.Context, app *Application) error

	// Name returns the module name for logging and debugging
	Name() string
}

// ModuleInfo provides metadata about a registered module
type ModuleInfo struct {
	Name        string
	Description string
	Version     string
	Priority    int // Lower numbers start first
}

// ModuleRegistry manages registered modules and their lifecycle
type ModuleRegistry struct {
	modules []registeredModule
}

type registeredModule struct {
	module Module
	info   ModuleInfo
}

// NewModuleRegistry creates a new module registry
func NewModuleRegistry() *ModuleRegistry {
	return &ModuleRegistry{
		modules: make([]registeredModule, 0),
	}
}

// Register adds a module to the registry
func (r *ModuleRegistry) Register(module Module, info ModuleInfo) {
	r.modules = append(r.modules, registeredModule{
		module: module,
		info:   info,
	})
}

// StartupAll initializes all registered modules in priority order
func (r *ModuleRegistry) StartupAll(ctx context.Context, app *Application) error {
	// Sort by priority (lower numbers first)
	for i := 0; i < len(r.modules); i++ {
		for j := i + 1; j < len(r.modules); j++ {
			if r.modules[j].info.Priority < r.modules[i].info.Priority {
				r.modules[i], r.modules[j] = r.modules[j], r.modules[i]
			}
		}
	}

	// Start each module
	for _, rm := range r.modules {
		app.Logger.Info(fmt.Sprintf("Starting module: %s (priority: %d)", rm.info.Name, rm.info.Priority))

		if err := rm.module.Startup(ctx, app); err != nil {
			return fmt.Errorf("failed to start module %s: %w", rm.info.Name, err)
		}

		app.Logger.Info(fmt.Sprintf("Module started successfully: %s", rm.info.Name))
	}

	return nil
}

// GetModules returns all registered modules
func (r *ModuleRegistry) GetModules() []ModuleInfo {
	infos := make([]ModuleInfo, len(r.modules))
	for i, rm := range r.modules {
		infos[i] = rm.info
	}
	return infos
}

// GetModule returns a module by name
func (r *ModuleRegistry) GetModule(name string) Module {
	for _, rm := range r.modules {
		if rm.info.Name == name {
			return rm.module
		}
	}
	return nil
}
