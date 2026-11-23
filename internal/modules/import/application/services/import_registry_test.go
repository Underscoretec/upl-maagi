package services

import (
	"context"
	"sync"
	"testing"

	importDomain "maagi/internal/modules/import/domain"
	"maagi/internal/shared/domain"
)

// MockImportProcessor is a mock implementation of ImportProcessor for testing
type MockImportProcessor struct {
	entityType importDomain.EntityType
	template   *importDomain.ProcessorTemplate
}

func NewMockImportProcessor(entityType importDomain.EntityType) *MockImportProcessor {
	return &MockImportProcessor{
		entityType: entityType,
		template: &importDomain.ProcessorTemplate{
			EntityType:  entityType,
			DisplayName: string(entityType),
			Fields:      []importDomain.TemplateField{},
		},
	}
}

func (m *MockImportProcessor) GetEntityType() importDomain.EntityType {
	return m.entityType
}

func (m *MockImportProcessor) GetTemplate() *importDomain.ProcessorTemplate {
	return m.template
}

func (m *MockImportProcessor) ValidateRecord(ctx context.Context, record map[string]string) []importDomain.ValidationError {
	return nil
}

func (m *MockImportProcessor) ProcessRecord(
	ctx context.Context,
	record map[string]string,
	tenantID, userID domain.ID,
	options importDomain.ProcessOptions,
) (*importDomain.ProcessResult, error) {
	return &importDomain.ProcessResult{Success: true}, nil
}

func (m *MockImportProcessor) PreProcess(ctx context.Context, job *importDomain.ImportJob) error {
	return nil
}

func (m *MockImportProcessor) PostProcess(ctx context.Context, job *importDomain.ImportJob, results *importDomain.BatchResults) error {
	return nil
}

func (m *MockImportProcessor) SupportsOperation(operation importDomain.Operation) bool {
	return true
}

func TestNewImportProcessorRegistry(t *testing.T) {
	registry := NewImportProcessorRegistry()

	if registry == nil {
		t.Fatal("NewImportProcessorRegistry returned nil")
	}

	if registry.Count() != 0 {
		t.Errorf("New registry should be empty, got %d processors", registry.Count())
	}
}

func TestImportProcessorRegistry_Register(t *testing.T) {
	tests := []struct {
		name      string
		processor importDomain.ImportProcessor
		wantErr   bool
	}{
		{
			name:      "register valid processor",
			processor: NewMockImportProcessor(importDomain.EntityTypeProspect),
			wantErr:   false,
		},
		{
			name:      "register nil processor",
			processor: nil,
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			registry := NewImportProcessorRegistry()
			err := registry.Register(tt.processor)

			if (err != nil) != tt.wantErr {
				t.Errorf("Register() error = %v, wantErr %v", err, tt.wantErr)
			}

			if !tt.wantErr && registry.Count() != 1 {
				t.Errorf("Expected 1 processor, got %d", registry.Count())
			}
		})
	}
}

func TestImportProcessorRegistry_RegisterDuplicate(t *testing.T) {
	registry := NewImportProcessorRegistry()

	processor1 := NewMockImportProcessor(importDomain.EntityTypeProspect)
	processor2 := NewMockImportProcessor(importDomain.EntityTypeProspect)

	// First registration should succeed
	err := registry.Register(processor1)
	if err != nil {
		t.Fatalf("First registration failed: %v", err)
	}

	// Second registration of same type should fail
	err = registry.Register(processor2)
	if err == nil {
		t.Error("Expected error when registering duplicate processor")
	}

	if registry.Count() != 1 {
		t.Errorf("Expected 1 processor, got %d", registry.Count())
	}
}

func TestImportProcessorRegistry_GetProcessor(t *testing.T) {
	registry := NewImportProcessorRegistry()

	prospectProcessor := NewMockImportProcessor(importDomain.EntityTypeProspect)
	ownerProcessor := NewMockImportProcessor(importDomain.EntityTypeOwner)

	registry.Register(prospectProcessor)
	registry.Register(ownerProcessor)

	tests := []struct {
		name       string
		entityType importDomain.EntityType
		wantErr    bool
	}{
		{
			name:       "get registered prospect processor",
			entityType: importDomain.EntityTypeProspect,
			wantErr:    false,
		},
		{
			name:       "get registered owner processor",
			entityType: importDomain.EntityTypeOwner,
			wantErr:    false,
		},
		{
			name:       "get unregistered processor",
			entityType: importDomain.EntityTypeProperty,
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			processor, err := registry.GetProcessor(tt.entityType)

			if (err != nil) != tt.wantErr {
				t.Errorf("GetProcessor() error = %v, wantErr %v", err, tt.wantErr)
			}

			if !tt.wantErr {
				if processor == nil {
					t.Error("Expected non-nil processor")
				}
				if processor.GetEntityType() != tt.entityType {
					t.Errorf("Expected entity type %v, got %v", tt.entityType, processor.GetEntityType())
				}
			}
		})
	}
}

func TestImportProcessorRegistry_HasProcessor(t *testing.T) {
	registry := NewImportProcessorRegistry()

	processor := NewMockImportProcessor(importDomain.EntityTypeProspect)
	registry.Register(processor)

	tests := []struct {
		name       string
		entityType importDomain.EntityType
		want       bool
	}{
		{
			name:       "has registered processor",
			entityType: importDomain.EntityTypeProspect,
			want:       true,
		},
		{
			name:       "does not have unregistered processor",
			entityType: importDomain.EntityTypeOwner,
			want:       false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := registry.HasProcessor(tt.entityType)
			if got != tt.want {
				t.Errorf("HasProcessor() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestImportProcessorRegistry_Unregister(t *testing.T) {
	registry := NewImportProcessorRegistry()

	processor := NewMockImportProcessor(importDomain.EntityTypeProspect)
	registry.Register(processor)

	// Unregister existing processor
	err := registry.Unregister(importDomain.EntityTypeProspect)
	if err != nil {
		t.Errorf("Unregister() error = %v", err)
	}

	if registry.HasProcessor(importDomain.EntityTypeProspect) {
		t.Error("Processor should be unregistered")
	}

	// Unregister non-existent processor
	err = registry.Unregister(importDomain.EntityTypeOwner)
	if err == nil {
		t.Error("Expected error when unregistering non-existent processor")
	}
}

func TestImportProcessorRegistry_ListEntityTypes(t *testing.T) {
	registry := NewImportProcessorRegistry()

	types := []importDomain.EntityType{
		importDomain.EntityTypeProspect,
		importDomain.EntityTypeOwner,
		importDomain.EntityTypeProperty,
	}

	for _, entityType := range types {
		processor := NewMockImportProcessor(entityType)
		registry.Register(processor)
	}

	listedTypes := registry.ListEntityTypes()

	if len(listedTypes) != len(types) {
		t.Errorf("Expected %d types, got %d", len(types), len(listedTypes))
	}

	typeMap := make(map[importDomain.EntityType]bool)
	for _, t := range listedTypes {
		typeMap[t] = true
	}

	for _, expectedType := range types {
		if !typeMap[expectedType] {
			t.Errorf("Expected type %v not found in listed types", expectedType)
		}
	}
}

func TestImportProcessorRegistry_GetAllProcessors(t *testing.T) {
	registry := NewImportProcessorRegistry()

	types := []importDomain.EntityType{
		importDomain.EntityTypeProspect,
		importDomain.EntityTypeOwner,
	}

	for _, entityType := range types {
		processor := NewMockImportProcessor(entityType)
		registry.Register(processor)
	}

	processors := registry.GetAllProcessors()

	if len(processors) != len(types) {
		t.Errorf("Expected %d processors, got %d", len(types), len(processors))
	}

	for entityType, processor := range processors {
		if processor.GetEntityType() != entityType {
			t.Errorf("Processor entity type mismatch: key=%v, processor=%v", entityType, processor.GetEntityType())
		}
	}
}

func TestImportProcessorRegistry_Clear(t *testing.T) {
	registry := NewImportProcessorRegistry()

	// Add multiple processors
	types := []importDomain.EntityType{
		importDomain.EntityTypeProspect,
		importDomain.EntityTypeOwner,
		importDomain.EntityTypeProperty,
	}

	for _, entityType := range types {
		processor := NewMockImportProcessor(entityType)
		registry.Register(processor)
	}

	if registry.Count() != len(types) {
		t.Errorf("Expected %d processors before clear, got %d", len(types), registry.Count())
	}

	// Clear all processors
	registry.Clear()

	if registry.Count() != 0 {
		t.Errorf("Expected 0 processors after clear, got %d", registry.Count())
	}
}

func TestImportProcessorRegistry_GetTemplate(t *testing.T) {
	registry := NewImportProcessorRegistry()

	processor := NewMockImportProcessor(importDomain.EntityTypeProspect)
	registry.Register(processor)

	template, err := registry.GetTemplate(importDomain.EntityTypeProspect)
	if err != nil {
		t.Fatalf("GetTemplate() error = %v", err)
	}

	if template == nil {
		t.Fatal("Expected non-nil template")
	}

	if template.EntityType != importDomain.EntityTypeProspect {
		t.Errorf("Expected entity type %v, got %v", importDomain.EntityTypeProspect, template.EntityType)
	}
}

func TestImportProcessorRegistry_GetAllTemplates(t *testing.T) {
	registry := NewImportProcessorRegistry()

	types := []importDomain.EntityType{
		importDomain.EntityTypeProspect,
		importDomain.EntityTypeOwner,
	}

	for _, entityType := range types {
		processor := NewMockImportProcessor(entityType)
		registry.Register(processor)
	}

	templates := registry.GetAllTemplates()

	if len(templates) != len(types) {
		t.Errorf("Expected %d templates, got %d", len(types), len(templates))
	}

	for entityType, template := range templates {
		if template.EntityType != entityType {
			t.Errorf("Template entity type mismatch: key=%v, template=%v", entityType, template.EntityType)
		}
	}
}

func TestImportProcessorRegistry_ConcurrentAccess(t *testing.T) {
	registry := NewImportProcessorRegistry()

	var wg sync.WaitGroup
	concurrency := 100

	// Concurrent registrations
	wg.Add(concurrency)
	for i := 0; i < concurrency; i++ {
		go func(index int) {
			defer wg.Done()

			var entityType importDomain.EntityType
			switch index % 4 {
			case 0:
				entityType = importDomain.EntityTypeProspect
			case 1:
				entityType = importDomain.EntityTypeOwner
			case 2:
				entityType = importDomain.EntityTypeProperty
			case 3:
				entityType = importDomain.EntityTypeRenter
			}

			processor := NewMockImportProcessor(entityType)
			registry.Register(processor) // May fail due to duplicates, which is expected
		}(i)
	}
	wg.Wait()

	// Verify registry integrity
	if registry.Count() != 4 {
		t.Errorf("Expected 4 unique processors, got %d", registry.Count())
	}

	// Concurrent reads
	wg.Add(concurrency)
	for i := 0; i < concurrency; i++ {
		go func() {
			defer wg.Done()
			registry.ListEntityTypes()
			registry.GetAllProcessors()
		}()
	}
	wg.Wait()
}
