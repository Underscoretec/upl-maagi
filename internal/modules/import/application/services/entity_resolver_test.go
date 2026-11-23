package services

import (
	"context"
	"errors"
	"testing"

	"maagi/internal/shared/domain"
)

// mockResolver is a test implementation of EntityResolver
type mockResolver struct {
	entityType string
	resolveErr error
	resolvedID domain.ID
}

func (m *mockResolver) EntityType() string {
	return m.entityType
}

func (m *mockResolver) Resolve(ctx context.Context, identifier string, tenantID domain.ID) (domain.ID, error) {
	if m.resolveErr != nil {
		return domain.ID{}, m.resolveErr
	}
	return m.resolvedID, nil
}

func TestEntityResolverRegistry_ResolveByTypedResolver(t *testing.T) {
	// Arrange
	ctx := context.Background()
	tenantID := domain.NewID()
	expectedID := domain.NewID()

	uuidFallback := &mockResolver{
		entityType: "*",
		resolveErr: errors.New("UUID parsing failed"),
	}

	typedResolver := &mockResolver{
		entityType: "owner",
		resolvedID: expectedID,
		resolveErr: nil,
	}

	registry := NewEntityResolverRegistry(uuidFallback)
	registry.Register(typedResolver)

	// Act
	resolvedID, err := registry.Resolve(ctx, "owner", "owner@example.com", tenantID)

	// Assert
	if err != nil {
		t.Errorf("expected no error, got: %v", err)
	}
	if resolvedID != expectedID {
		t.Errorf("expected resolved ID %v, got %v", expectedID, resolvedID)
	}
}

func TestEntityResolverRegistry_UUIDFallback(t *testing.T) {
	// Arrange
	ctx := context.Background()
	tenantID := domain.NewID()
	validUUID := domain.NewID()

	uuidFallback := &mockResolver{
		entityType: "*",
		resolvedID: validUUID,
		resolveErr: nil,
	}

	registry := NewEntityResolverRegistry(uuidFallback)
	// No typed resolver registered for "property"

	// Act
	resolvedID, err := registry.Resolve(ctx, "property", validUUID.String(), tenantID)

	// Assert
	if err != nil {
		t.Errorf("expected no error, got: %v", err)
	}
	if resolvedID != validUUID {
		t.Errorf("expected resolved ID %v, got %v", validUUID, resolvedID)
	}
}

func TestEntityResolverRegistry_TypedResolverFailsUUIDFallback(t *testing.T) {
	// Arrange
	ctx := context.Background()
	tenantID := domain.NewID()
	validUUID := domain.NewID()

	uuidFallback := &mockResolver{
		entityType: "*",
		resolvedID: validUUID,
		resolveErr: nil,
	}

	typedResolver := &mockResolver{
		entityType: "owner",
		resolveErr: errors.New("owner not found by email"),
	}

	registry := NewEntityResolverRegistry(uuidFallback)
	registry.Register(typedResolver)

	// Act - typed resolver fails but UUID fallback succeeds
	resolvedID, err := registry.Resolve(ctx, "owner", validUUID.String(), tenantID)

	// Assert
	if err != nil {
		t.Errorf("expected no error (UUID fallback should succeed), got: %v", err)
	}
	if resolvedID != validUUID {
		t.Errorf("expected resolved ID %v, got %v", validUUID, resolvedID)
	}
}

func TestEntityResolverRegistry_BothFail(t *testing.T) {
	// Arrange
	ctx := context.Background()
	tenantID := domain.NewID()
	invalidIdentifier := "not-a-uuid-or-email"

	uuidFallback := &mockResolver{
		entityType: "*",
		resolveErr: errors.New("not a valid UUID"),
	}

	typedResolver := &mockResolver{
		entityType: "owner",
		resolveErr: errors.New("owner not found"),
	}

	registry := NewEntityResolverRegistry(uuidFallback)
	registry.Register(typedResolver)

	// Act
	_, err := registry.Resolve(ctx, "owner", invalidIdentifier, tenantID)

	// Assert
	if err == nil {
		t.Error("expected error when both typed resolver and UUID fallback fail")
	}
}

func TestEntityResolverRegistry_NoResolverRegistered(t *testing.T) {
	// Arrange
	ctx := context.Background()
	tenantID := domain.NewID()

	uuidFallback := &mockResolver{
		entityType: "*",
		resolveErr: errors.New("not a valid UUID"),
	}

	registry := NewEntityResolverRegistry(uuidFallback)
	// No typed resolver registered for "property"

	// Act
	_, err := registry.Resolve(ctx, "property", "not-a-uuid", tenantID)

	// Assert
	if err == nil {
		t.Error("expected error when no typed resolver exists and UUID fallback fails")
	}
}

func TestEntityResolverRegistry_MultipleResolvers(t *testing.T) {
	// Arrange
	ctx := context.Background()
	tenantID := domain.NewID()
	ownerID := domain.NewID()
	renterID := domain.NewID()

	uuidFallback := &mockResolver{
		entityType: "*",
		resolveErr: errors.New("UUID parsing failed"),
	}

	ownerResolver := &mockResolver{
		entityType: "owner",
		resolvedID: ownerID,
		resolveErr: nil,
	}

	renterResolver := &mockResolver{
		entityType: "renter",
		resolvedID: renterID,
		resolveErr: nil,
	}

	registry := NewEntityResolverRegistry(uuidFallback)
	registry.Register(ownerResolver)
	registry.Register(renterResolver)

	// Act & Assert - resolve owner
	resolvedOwnerID, err := registry.Resolve(ctx, "owner", "owner@example.com", tenantID)
	if err != nil {
		t.Errorf("expected no error for owner, got: %v", err)
	}
	if resolvedOwnerID != ownerID {
		t.Errorf("expected owner ID %v, got %v", ownerID, resolvedOwnerID)
	}

	// Act & Assert - resolve renter
	resolvedRenterID, err := registry.Resolve(ctx, "renter", "renter@example.com", tenantID)
	if err != nil {
		t.Errorf("expected no error for renter, got: %v", err)
	}
	if resolvedRenterID != renterID {
		t.Errorf("expected renter ID %v, got %v", renterID, resolvedRenterID)
	}
}

func TestEntityResolverRegistry_NilUUIDFallback(t *testing.T) {
	// Arrange
	ctx := context.Background()
	tenantID := domain.NewID()

	registry := NewEntityResolverRegistry(nil) // No UUID fallback

	// Act
	_, err := registry.Resolve(ctx, "property", domain.NewID().String(), tenantID)

	// Assert
	if err == nil {
		t.Error("expected error when no resolver exists and no UUID fallback is configured")
	}
}
