package modules

import (
	"context"
	"fmt"
	"time"

	"maagi/cmd/api/bootstrap"
	searchDomain "maagi/internal/modules/search/domain"
	searchRepos "maagi/internal/modules/search/infrastructure/repositories"
	searchServices "maagi/internal/modules/search/application/services"
	searchHandlers "maagi/internal/modules/search/presentation/handlers"
	searchRoutes "maagi/internal/modules/search/presentation/routes"
)

// SearchModule handles search functionality initialization
// Following the Hybrid Modular Bootstrapping pattern (Alternative 1+)
//
// Responsibilities:
// - Initialize search repositories (search, cache)
// - Create search service
// - Register HTTP routes for search endpoints
type SearchModule struct {
	// Repositories
	searchRepo      searchDomain.SearchRepository
	searchCacheRepo searchDomain.SearchCacheRepository

	// Services
	searchService *searchServices.SearchService

	// Handlers
	searchHandler *searchHandlers.SearchHandler
}

// NewSearchModule creates a new search module
func NewSearchModule() *SearchModule {
	return &SearchModule{}
}

// Name returns the module name for logging
func (m *SearchModule) Name() string {
	return "Search"
}

// Startup initializes the search module with all dependencies
//
// Initialization flow:
// 1. Create repositories (search, cache)
// 2. Register repositories in RepositoryRegistry
// 3. Create search service
// 4. Create search handler
// 5. Register services in ServiceRegistry
//
// NOTE: Search routes are deferred to helper method for now
func (m *SearchModule) Startup(ctx context.Context, app *bootstrap.Application) error {
	app.Logger.Info("Starting Search module...")

	// === Phase 1: Initialize Repositories ===
	app.Logger.Info("Initializing search repositories...")

	m.searchRepo = searchRepos.NewPostgreSQLSearchRepository(app.PilotPgxPool, app.Logger)
	// TODO: Replace with actual cache implementation (currently using mock)
	// m.searchCacheRepo = searchRepos.NewRedisCacheRepository(redisClient)
	m.searchCacheRepo = &mockSearchCacheRepository{} // Temporary mock

	// Register repositories in registry
	app.RepositoryRegistry.MustRegister("search.search", m.searchRepo)
	app.RepositoryRegistry.MustRegister("search.cache", m.searchCacheRepo)

	app.Logger.Info("Search repositories registered successfully")

	// === Phase 2: Initialize Services ===
	app.Logger.Info("Initializing search service...")

	m.searchService = searchServices.NewSearchService(
		m.searchRepo,
		m.searchCacheRepo,
		app.Logger,
	)

	// Register service
	app.ServiceRegistry.MustRegister("search.searchService", m.searchService)

	app.Logger.Info("Search service registered successfully")

	// === Phase 3: Initialize Handler ===
	m.searchHandler = searchHandlers.NewSearchHandler(m.searchService, app.Logger)

	// === Phase 4: HTTP Routes (Deferred) ===
	// NOTE: Route registration deferred to helper method

	// === Phase 5: Event Handlers (Placeholder) ===
	// NOTE: Search module may subscribe to domain events for indexing:
	// - PropertyCreated -> index property
	// - PropertyUpdated -> update index
	// - PropertyDeleted -> remove from index

	app.Logger.Info("Search module started successfully")
	app.Logger.Info(fmt.Sprintf("  - Repositories: 2 (search, cache)"))
	app.Logger.Info(fmt.Sprintf("  - Services: 1 (searchService)"))

	return nil
}

// RegisterRoutes sets up search routes
func (m *SearchModule) RegisterRoutes(app *bootstrap.Application) error {
	app.Logger.Info("Registering search HTTP routes...")

	searchRoutes.RegisterSearchRoutes(app.Router.Group("/api/v1"), m.searchHandler)

	app.Logger.Info("Search routes registered successfully")
	return nil
}

// GetSearchService returns the search service for use by other modules
func (m *SearchModule) GetSearchService() *searchServices.SearchService {
	return m.searchService
}

// mockSearchCacheRepository is a temporary mock implementation
// TODO: Replace with actual Redis cache repository
type mockSearchCacheRepository struct{}

func (m *mockSearchCacheRepository) GetCachedSearch(ctx context.Context, cacheKey string) (*searchDomain.SearchResult, error) {
	return nil, nil
}

func (m *mockSearchCacheRepository) SetCachedSearch(ctx context.Context, cacheKey string, result *searchDomain.SearchResult, ttl time.Duration) error {
	return nil
}

func (m *mockSearchCacheRepository) InvalidateSearchCache(ctx context.Context, pattern string) error {
	return nil
}

func (m *mockSearchCacheRepository) GetCacheStats(ctx context.Context) (*searchDomain.CacheStats, error) {
	return &searchDomain.CacheStats{}, nil
}

func (m *mockSearchCacheRepository) WarmupCache(ctx context.Context, popularQueries []searchDomain.SearchQuery) error {
	return nil
}
