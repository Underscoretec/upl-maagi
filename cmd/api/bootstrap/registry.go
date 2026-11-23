package bootstrap

import (
	"fmt"
	"sync"
)

// ServiceRegistry manages application services with thread-safe operations
// Services can be registered by name and retrieved across modules
type ServiceRegistry struct {
	services map[string]interface{}
	mu       sync.RWMutex
}

// NewServiceRegistry creates a new service registry
func NewServiceRegistry() *ServiceRegistry {
	return &ServiceRegistry{
		services: make(map[string]interface{}),
	}
}

// Register adds a service to the registry
// Returns an error if a service with the same name already exists
func (r *ServiceRegistry) Register(name string, service interface{}) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.services[name]; exists {
		return fmt.Errorf("service %s already registered", name)
	}

	r.services[name] = service
	return nil
}

// MustRegister adds a service to the registry and panics on error
// Useful during bootstrapping when registration failure should halt startup
func (r *ServiceRegistry) MustRegister(name string, service interface{}) {
	if err := r.Register(name, service); err != nil {
		panic(err)
	}
}

// Get retrieves a service by name
// Returns nil if the service is not found
func (r *ServiceRegistry) Get(name string) interface{} {
	r.mu.RLock()
	defer r.mu.RUnlock()

	return r.services[name]
}

// GetTyped retrieves a service by name with type assertion
// Returns the service and true if found and type matches, nil and false otherwise
func GetTyped[T any](r *ServiceRegistry, name string) (T, bool) {
	service := r.Get(name)
	if service == nil {
		var zero T
		return zero, false
	}

	typed, ok := service.(T)
	return typed, ok
}

// Has checks if a service is registered
func (r *ServiceRegistry) Has(name string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()

	_, exists := r.services[name]
	return exists
}

// List returns all registered service names
func (r *ServiceRegistry) List() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	names := make([]string, 0, len(r.services))
	for name := range r.services {
		names = append(names, name)
	}
	return names
}

// Count returns the number of registered services
func (r *ServiceRegistry) Count() int {
	r.mu.RLock()
	defer r.mu.RUnlock()

	return len(r.services)
}

// RepositoryRegistry manages data repositories with thread-safe operations
// Repositories can be registered by name and retrieved across modules
type RepositoryRegistry struct {
	repositories map[string]interface{}
	mu           sync.RWMutex
}

// NewRepositoryRegistry creates a new repository registry
func NewRepositoryRegistry() *RepositoryRegistry {
	return &RepositoryRegistry{
		repositories: make(map[string]interface{}),
	}
}

// Register adds a repository to the registry
// Returns an error if a repository with the same name already exists
func (r *RepositoryRegistry) Register(name string, repository interface{}) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.repositories[name]; exists {
		return fmt.Errorf("repository %s already registered", name)
	}

	r.repositories[name] = repository
	return nil
}

// MustRegister adds a repository to the registry and panics on error
// Useful during bootstrapping when registration failure should halt startup
func (r *RepositoryRegistry) MustRegister(name string, repository interface{}) {
	if err := r.Register(name, repository); err != nil {
		panic(err)
	}
}

// Get retrieves a repository by name
// Returns nil if the repository is not found
func (r *RepositoryRegistry) Get(name string) interface{} {
	r.mu.RLock()
	defer r.mu.RUnlock()

	return r.repositories[name]
}

// GetTyped retrieves a repository by name with type assertion
// Returns the repository and true if found and type matches, nil and false otherwise
func GetTypedRepo[T any](r *RepositoryRegistry, name string) (T, bool) {
	repo := r.Get(name)
	if repo == nil {
		var zero T
		return zero, false
	}

	typed, ok := repo.(T)
	return typed, ok
}

// Has checks if a repository is registered
func (r *RepositoryRegistry) Has(name string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()

	_, exists := r.repositories[name]
	return exists
}

// List returns all registered repository names
func (r *RepositoryRegistry) List() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	names := make([]string, 0, len(r.repositories))
	for name := range r.repositories {
		names = append(names, name)
	}
	return names
}

// Count returns the number of registered repositories
func (r *RepositoryRegistry) Count() int {
	r.mu.RLock()
	defer r.mu.RUnlock()

	return len(r.repositories)
}
