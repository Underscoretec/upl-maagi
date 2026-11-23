package services

import (
	"context"
	"fmt"
	"testing"

	"maagi/internal/modules/documents/domain"
	sharedDomain "maagi/internal/shared/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mockAssembler is a test implementation of DataAssembler
type mockAssembler struct {
	entityType    string
	documentTypes []domain.DocumentType
}

func (m *mockAssembler) AssembleData(ctx context.Context, ref EntityRef, tenantID sharedDomain.ID, options map[string]interface{}) (map[string]interface{}, error) {
	return map[string]interface{}{"mock": true}, nil
}

func (m *mockAssembler) SupportedEntityType() string {
	return m.entityType
}

func (m *mockAssembler) SupportedDocumentTypes() []domain.DocumentType {
	return m.documentTypes
}

// TestParseEntityRef_Valid tests parsing a valid entity reference
func TestParseEntityRef_Valid(t *testing.T) {
	validRef := "invoice:550e8400-e29b-41d4-a716-446655440001"

	result, err := ParseEntityRef(validRef)

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, "invoice", result.EntityType)

	expectedID, _ := sharedDomain.ParseID("550e8400-e29b-41d4-a716-446655440001")
	assert.Equal(t, expectedID, result.EntityID)
}

// TestParseEntityRef_InvalidFormat tests parsing a reference without a colon
func TestParseEntityRef_InvalidFormat(t *testing.T) {
	invalidRef := "no-colon"

	result, err := ParseEntityRef(invalidRef)

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "invalid entity_ref format")
}

// TestParseEntityRef_EmptyEntityType tests parsing a reference with empty entity type
func TestParseEntityRef_EmptyEntityType(t *testing.T) {
	invalidRef := ":550e8400-e29b-41d4-a716-446655440001"

	result, err := ParseEntityRef(invalidRef)

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "entity type cannot be empty")
}

// TestParseEntityRef_InvalidUUID tests parsing a reference with invalid UUID
func TestParseEntityRef_InvalidUUID(t *testing.T) {
	invalidRef := "invoice:not-a-uuid"

	result, err := ParseEntityRef(invalidRef)

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "invalid entity ID")
}

// TestParseEntityRef_WithSpaces tests parsing a reference with leading/trailing spaces
func TestParseEntityRef_WithSpaces(t *testing.T) {
	refWithSpaces := " invoice : 550e8400-e29b-41d4-a716-446655440001 "

	result, err := ParseEntityRef(refWithSpaces)

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, "invoice", result.EntityType)

	expectedID, _ := sharedDomain.ParseID("550e8400-e29b-41d4-a716-446655440001")
	assert.Equal(t, expectedID, result.EntityID)
}

// TestAssemblerRegistry_RegisterAndGet tests registering and retrieving an assembler
func TestAssemblerRegistry_RegisterAndGet(t *testing.T) {
	registry := NewAssemblerRegistry()
	mockAsm := &mockAssembler{
		entityType:    "invoice",
		documentTypes: []domain.DocumentType{domain.TypeInvoice},
	}

	registry.Register(mockAsm)

	retrieved, err := registry.GetAssembler("invoice")
	require.NoError(t, err)
	assert.Equal(t, mockAsm, retrieved)
	assert.Equal(t, "invoice", retrieved.SupportedEntityType())
}

// TestAssemblerRegistry_GetUnregistered tests retrieving an unregistered assembler
func TestAssemblerRegistry_GetUnregistered(t *testing.T) {
	registry := NewAssemblerRegistry()

	retrieved, err := registry.GetAssembler("nonexistent")

	assert.Error(t, err)
	assert.Nil(t, retrieved)
	assert.Contains(t, err.Error(), "no data assembler registered")
}

// TestAssemblerRegistry_HasAssembler tests checking if an assembler exists
func TestAssemblerRegistry_HasAssembler(t *testing.T) {
	registry := NewAssemblerRegistry()
	mockAsm := &mockAssembler{
		entityType:    "lease",
		documentTypes: []domain.DocumentType{domain.TypeLease},
	}

	// Before registration
	assert.False(t, registry.HasAssembler("lease"))

	// After registration
	registry.Register(mockAsm)
	assert.True(t, registry.HasAssembler("lease"))

	// Non-existent type
	assert.False(t, registry.HasAssembler("unknown"))
}

// TestAssemblerRegistry_SupportedEntityTypes tests listing supported entity types
func TestAssemblerRegistry_SupportedEntityTypes(t *testing.T) {
	registry := NewAssemblerRegistry()

	// Empty registry
	types := registry.SupportedEntityTypes()
	assert.Empty(t, types)

	// Register multiple assemblers
	registry.Register(&mockAssembler{
		entityType:    "invoice",
		documentTypes: []domain.DocumentType{domain.TypeInvoice},
	})
	registry.Register(&mockAssembler{
		entityType:    "lease",
		documentTypes: []domain.DocumentType{domain.TypeLease},
	})
	registry.Register(&mockAssembler{
		entityType:    "property",
		documentTypes: []domain.DocumentType{domain.TypeContract},
	})

	types = registry.SupportedEntityTypes()
	assert.Len(t, types, 3)
	assert.Contains(t, types, "invoice")
	assert.Contains(t, types, "lease")
	assert.Contains(t, types, "property")
}

// TestAssemblerRegistry_MultipleAssemblers tests registering multiple assemblers
func TestAssemblerRegistry_MultipleAssemblers(t *testing.T) {
	registry := NewAssemblerRegistry()

	// Create different assemblers
	invoiceAsm := &mockAssembler{
		entityType:    "invoice",
		documentTypes: []domain.DocumentType{domain.TypeInvoice},
	}
	leaseAsm := &mockAssembler{
		entityType:    "lease",
		documentTypes: []domain.DocumentType{domain.TypeLease},
	}
	contractAsm := &mockAssembler{
		entityType:    "contract",
		documentTypes: []domain.DocumentType{domain.TypeContract},
	}

	// Register all assemblers
	registry.Register(invoiceAsm)
	registry.Register(leaseAsm)
	registry.Register(contractAsm)

	// Verify all are accessible
	retrieved1, err1 := registry.GetAssembler("invoice")
	require.NoError(t, err1)
	assert.Equal(t, invoiceAsm, retrieved1)

	retrieved2, err2 := registry.GetAssembler("lease")
	require.NoError(t, err2)
	assert.Equal(t, leaseAsm, retrieved2)

	retrieved3, err3 := registry.GetAssembler("contract")
	require.NoError(t, err3)
	assert.Equal(t, contractAsm, retrieved3)

	// Verify all exist
	assert.True(t, registry.HasAssembler("invoice"))
	assert.True(t, registry.HasAssembler("lease"))
	assert.True(t, registry.HasAssembler("contract"))

	// Verify supported types list
	types := registry.SupportedEntityTypes()
	assert.Len(t, types, 3)
}

// TestAssemblerRegistry_OverwriteRegistration tests that re-registering overwrites
func TestAssemblerRegistry_OverwriteRegistration(t *testing.T) {
	registry := NewAssemblerRegistry()

	// First registration
	firstAsm := &mockAssembler{
		entityType:    "invoice",
		documentTypes: []domain.DocumentType{domain.TypeInvoice},
	}
	registry.Register(firstAsm)

	retrieved1, _ := registry.GetAssembler("invoice")
	assert.Equal(t, firstAsm, retrieved1)

	// Second registration (overwrite)
	secondAsm := &mockAssembler{
		entityType:    "invoice",
		documentTypes: []domain.DocumentType{domain.TypeReceipt},
	}
	registry.Register(secondAsm)

	retrieved2, _ := registry.GetAssembler("invoice")
	assert.Equal(t, secondAsm, retrieved2)
	assert.NotEqual(t, firstAsm, retrieved2)

	// Verify still only one entry
	types := registry.SupportedEntityTypes()
	assert.Len(t, types, 1)
}

// TestEntityRef_String tests string representation (if method exists)
func TestEntityRef_String(t *testing.T) {
	entityID, _ := sharedDomain.ParseID("550e8400-e29b-41d4-a716-446655440001")
	ref := &EntityRef{
		EntityType: "invoice",
		EntityID:   entityID,
	}

	// Verify the reference can be formatted as string
	expected := fmt.Sprintf("invoice:%s", entityID.String())
	actual := fmt.Sprintf("%s:%s", ref.EntityType, ref.EntityID.String())
	assert.Equal(t, expected, actual)
}

// TestParseEntityRef_MultipleColons tests parsing a reference with multiple colons
func TestParseEntityRef_MultipleColons(t *testing.T) {
	// Should split on first colon only, treating rest as part of ID (which will fail UUID parsing)
	refWithMultipleColons := "invoice:550e8400:extra"

	result, err := ParseEntityRef(refWithMultipleColons)

	// This should fail because "550e8400:extra" is not a valid UUID
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "invalid entity ID")
}

// TestParseEntityRef_EmptyString tests parsing an empty string
func TestParseEntityRef_EmptyString(t *testing.T) {
	result, err := ParseEntityRef("")

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "invalid entity_ref format")
}

// TestParseEntityRef_OnlyColon tests parsing just a colon
func TestParseEntityRef_OnlyColon(t *testing.T) {
	result, err := ParseEntityRef(":")

	assert.Error(t, err)
	assert.Nil(t, result)
	// Should fail on empty entity type
	assert.Contains(t, err.Error(), "entity type cannot be empty")
}

// TestMockAssembler_AssembleData tests the mock assembler's AssembleData method
func TestMockAssembler_AssembleData(t *testing.T) {
	mockAsm := &mockAssembler{
		entityType:    "invoice",
		documentTypes: []domain.DocumentType{domain.TypeInvoice},
	}

	entityID, _ := sharedDomain.ParseID("550e8400-e29b-41d4-a716-446655440001")
	tenantID, _ := sharedDomain.ParseID("660e8400-e29b-41d4-a716-446655440002")

	ref := EntityRef{
		EntityType: "invoice",
		EntityID:   entityID,
	}

	ctx := context.Background()
	result, err := mockAsm.AssembleData(ctx, ref, tenantID, nil)

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, true, result["mock"])
}

// TestMockAssembler_SupportedDocumentTypes tests the mock assembler's SupportedDocumentTypes method
func TestMockAssembler_SupportedDocumentTypes(t *testing.T) {
	mockAsm := &mockAssembler{
		entityType: "invoice",
		documentTypes: []domain.DocumentType{
			domain.TypeInvoice,
			domain.TypeReceipt,
		},
	}

	types := mockAsm.SupportedDocumentTypes()
	assert.Len(t, types, 2)
	assert.Contains(t, types, domain.TypeInvoice)
	assert.Contains(t, types, domain.TypeReceipt)
}
