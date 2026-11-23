package adapters

import (
	"context"
	"fmt"

	propertyDomain "maagi/internal/modules/property/domain"
	rentalServices "maagi/internal/modules/rental/application/services"
	"maagi/internal/shared/domain"
)

// PropertyHeaderReaderAdapter bridges the rental
// RenterAccountStatementService's PropertyHeaderReader port
// (build-order step 2 — Renter Account Statement) to the property module's
// PropertyRepository, so that service stays free of a property domain
// import (adapters are the sanctioned cross-module wrapping seam — see
// internal/architecture/cross_module_coupling_test.go).
type PropertyHeaderReaderAdapter struct {
	repo propertyDomain.PropertyRepository
}

// NewPropertyHeaderReaderAdapter wraps a property repository.
func NewPropertyHeaderReaderAdapter(repo propertyDomain.PropertyRepository) *PropertyHeaderReaderAdapter {
	return &PropertyHeaderReaderAdapter{repo: repo}
}

// PropertyHeader fetches the property and projects it into the small header
// shape the statement service needs. Returns nil, nil when the property does
// not exist, mirroring the "not found is not an error" read convention used
// across this module's statement adapters.
func (a *PropertyHeaderReaderAdapter) PropertyHeader(ctx context.Context, propertyID domain.ID) (*rentalServices.PropertyHeader, error) {
	property, err := a.repo.FindByID(ctx, propertyID)
	if err != nil {
		if domain.IsNotFoundError(err) {
			return nil, nil
		}
		return nil, err
	}
	if property == nil {
		return nil, nil
	}
	return &rentalServices.PropertyHeader{
		Location: propertyLocationLabel(property),
		Type:     string(property.PropertyType),
	}, nil
}

// propertyLocationLabel mirrors the owner-statement site-name convention
// (Title + Neighborhood, falling back to Title + City).
func propertyLocationLabel(property *propertyDomain.Property) string {
	if property.Neighborhood != "" {
		return fmt.Sprintf("%s - %s", property.Title, property.Neighborhood)
	}
	if property.Address.City != "" {
		return fmt.Sprintf("%s - %s", property.Title, property.Address.City)
	}
	return property.Title
}
