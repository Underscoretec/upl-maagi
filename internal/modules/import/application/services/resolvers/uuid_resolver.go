package resolvers

import (
	"context"
	"fmt"

	"maagi/internal/shared/domain"
)

// UUIDResolver is a fallback resolver that accepts raw UUID strings for any entity type
type UUIDResolver struct{}

func NewUUIDResolver() *UUIDResolver {
	return &UUIDResolver{}
}

func (r *UUIDResolver) EntityType() string {
	return "*" // wildcard - handles any entity type
}

func (r *UUIDResolver) Resolve(ctx context.Context, identifier string, tenantID domain.ID) (domain.ID, error) {
	id, err := domain.ParseID(identifier)
	if err != nil {
		return domain.ID{}, fmt.Errorf("identifier is not a valid UUID: %s", identifier)
	}
	return id, nil
}
