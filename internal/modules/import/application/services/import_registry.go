package services

import (
	"fmt"
	"sync"

	importDomain "maagi/internal/modules/import/domain"
)

// ImportProcessorRegistry manages the registration and retrieval of import processors
// It provides a thread-safe way to register processors for different entity types
type ImportProcessorRegistry struct {
	processors map[importDomain.EntityType]importDomain.ImportProcessor
	mu         sync.RWMutex
}

// NewImportProcessorRegistry creates a new processor registry
func NewImportProcessorRegistry() *ImportProcessorRegistry {
	return &ImportProcessorRegistry{
		processors: make(map[importDomain.EntityType]importDomain.ImportProcessor),
	}
}

// Register registers a processor for a specific entity type
// Returns an error if a processor is already registered for that type
func (r *ImportProcessorRegistry) Register(processor importDomain.ImportProcessor) error {
	if processor == nil {
		return fmt.Errorf("processor cannot be nil")
	}

	entityType := processor.GetEntityType()
	if !entityType.IsValid() {
		return fmt.Errorf("invalid entity type: %s", entityType)
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.processors[entityType]; exists {
		return fmt.Errorf("processor already registered for entity type: %s", entityType)
	}

	r.processors[entityType] = processor
	return nil
}

// Unregister removes a processor for a specific entity type
func (r *ImportProcessorRegistry) Unregister(entityType importDomain.EntityType) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.processors[entityType]; !exists {
		return fmt.Errorf("no processor registered for entity type: %s", entityType)
	}

	delete(r.processors, entityType)
	return nil
}

// entityTypeAliases maps retired entity types to the processor that now
// imports the same file. renter_payments wrote rental.rent_payments (retired);
// the same CSV is imported against invoices by renter_payments_invoice.
var entityTypeAliases = map[importDomain.EntityType]importDomain.EntityType{
	importDomain.EntityTypeRenterPayments: importDomain.EntityTypeRenterPaymentsInvoice,
}

// canonicalEntityType resolves an alias to the entity type it imports as.
func canonicalEntityType(t importDomain.EntityType) importDomain.EntityType {
	if c, ok := entityTypeAliases[t]; ok {
		return c
	}
	return t
}

// GetProcessor retrieves a processor for a specific entity type
// Returns an error if no processor is registered for that type
func (r *ImportProcessorRegistry) GetProcessor(entityType importDomain.EntityType) (importDomain.ImportProcessor, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	processor, exists := r.processors[canonicalEntityType(entityType)]
	if !exists {
		return nil, fmt.Errorf("no processor registered for entity type: %s", entityType)
	}

	return processor, nil
}

// HasProcessor checks if a processor is registered for a given entity type
func (r *ImportProcessorRegistry) HasProcessor(entityType importDomain.EntityType) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()

	_, exists := r.processors[canonicalEntityType(entityType)]
	return exists
}

// ListEntityTypes returns all registered entity types
func (r *ImportProcessorRegistry) ListEntityTypes() []importDomain.EntityType {
	r.mu.RLock()
	defer r.mu.RUnlock()

	types := make([]importDomain.EntityType, 0, len(r.processors))
	for entityType := range r.processors {
		types = append(types, entityType)
	}
	return types
}

// GetAllProcessors returns all registered processors
// Returns a copy of the processors map to avoid external modification
func (r *ImportProcessorRegistry) GetAllProcessors() map[importDomain.EntityType]importDomain.ImportProcessor {
	r.mu.RLock()
	defer r.mu.RUnlock()

	processors := make(map[importDomain.EntityType]importDomain.ImportProcessor, len(r.processors))
	for entityType, processor := range r.processors {
		processors[entityType] = processor
	}
	return processors
}

// Count returns the number of registered processors
func (r *ImportProcessorRegistry) Count() int {
	r.mu.RLock()
	defer r.mu.RUnlock()

	return len(r.processors)
}

// Clear removes all registered processors
// Useful for testing
func (r *ImportProcessorRegistry) Clear() {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.processors = make(map[importDomain.EntityType]importDomain.ImportProcessor)
}

// GetTemplate retrieves the import template for a specific entity type
func (r *ImportProcessorRegistry) GetTemplate(entityType importDomain.EntityType) (*importDomain.ProcessorTemplate, error) {
	processor, err := r.GetProcessor(entityType)
	if err != nil {
		return nil, err
	}

	return processor.GetTemplate(), nil
}

// GetAllTemplates returns templates for all registered entity types
func (r *ImportProcessorRegistry) GetAllTemplates() map[importDomain.EntityType]*importDomain.ProcessorTemplate {
	r.mu.RLock()
	defer r.mu.RUnlock()

	templates := make(map[importDomain.EntityType]*importDomain.ProcessorTemplate, len(r.processors))
	for entityType, processor := range r.processors {
		templates[entityType] = processor.GetTemplate()
	}
	return templates
}
