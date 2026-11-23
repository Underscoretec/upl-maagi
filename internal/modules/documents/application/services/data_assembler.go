package services

import (
	"context"
	"fmt"
	"strings"

	"maagi/internal/modules/documents/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// EntityRef represents a reference to a business entity for data assembly
type EntityRef struct {
	EntityType string
	EntityID   sharedDomain.ID
}

// ParseEntityRef parses an entity reference string in the format "type:uuid"
func ParseEntityRef(ref string) (*EntityRef, error) {
	parts := strings.SplitN(ref, ":", 2)
	if len(parts) != 2 {
		return nil, fmt.Errorf("invalid entity_ref format, expected 'type:uuid', got: %s", ref)
	}

	entityType := strings.TrimSpace(parts[0])
	if entityType == "" {
		return nil, fmt.Errorf("entity type cannot be empty")
	}

	entityID, err := sharedDomain.ParseID(strings.TrimSpace(parts[1]))
	if err != nil {
		return nil, fmt.Errorf("invalid entity ID: %w", err)
	}

	return &EntityRef{
		EntityType: entityType,
		EntityID:   entityID,
	}, nil
}

// DataAssembler assembles template data from a business entity
type DataAssembler interface {
	// AssembleData fetches entity data and transforms it into template variables
	AssembleData(ctx context.Context, ref EntityRef, tenantID sharedDomain.ID, options map[string]interface{}) (map[string]interface{}, error)

	// SupportedEntityType returns the entity type this assembler handles
	SupportedEntityType() string

	// SupportedDocumentTypes returns which document types this assembler can generate data for
	SupportedDocumentTypes() []domain.DocumentType
}

// AssemblerRegistry manages data assemblers for different entity types
type AssemblerRegistry struct {
	assemblers map[string]DataAssembler
}

// NewAssemblerRegistry creates a new assembler registry
func NewAssemblerRegistry() *AssemblerRegistry {
	return &AssemblerRegistry{
		assemblers: make(map[string]DataAssembler),
	}
}

// Register adds a data assembler to the registry
func (r *AssemblerRegistry) Register(assembler DataAssembler) {
	r.assemblers[assembler.SupportedEntityType()] = assembler
}

// GetAssembler returns the assembler for a given entity type
func (r *AssemblerRegistry) GetAssembler(entityType string) (DataAssembler, error) {
	assembler, ok := r.assemblers[entityType]
	if !ok {
		return nil, fmt.Errorf("no data assembler registered for entity type: %s", entityType)
	}
	return assembler, nil
}

// HasAssembler checks if an assembler exists for the given entity type
func (r *AssemblerRegistry) HasAssembler(entityType string) bool {
	_, ok := r.assemblers[entityType]
	return ok
}

// SupportedEntityTypes returns all registered entity types
func (r *AssemblerRegistry) SupportedEntityTypes() []string {
	types := make([]string, 0, len(r.assemblers))
	for t := range r.assemblers {
		types = append(types, t)
	}
	return types
}

// Supports reports whether the assembler registered for entityType produces docType. An unknown entity
// type reports false.
func (r *AssemblerRegistry) Supports(entityType string, docType domain.DocumentType) bool {
	a, ok := r.assemblers[entityType]
	if !ok {
		return false
	}
	for _, dt := range a.SupportedDocumentTypes() {
		if dt == docType {
			return true
		}
	}
	return false
}
