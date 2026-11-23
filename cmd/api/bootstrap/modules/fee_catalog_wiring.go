package modules

import (
	"context"

	rentalServices "maagi/internal/modules/rental/application/services"
	tenantDomain "maagi/internal/modules/tenant/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// feeCatalogResolverPort is the narrow slice of
// tenantResolvers.FeeCatalogResolver the rental module needs: the merged
// (platform → country-pack → tenant-override) fee catalog for a tenant.
// Declared locally (same pattern as first_invoice_wiring.go's feeCatalogReader)
// so this file doesn't need to import the tenant resolvers package just for
// the interface type.
type feeCatalogResolverPort interface {
	Resolve(ctx context.Context, tenantID sharedDomain.ID) ([]tenantDomain.CatalogFee, error)
}

// feeCatalogReaderAdapter implements rentalServices.FeeCatalogReader by
// mapping tenantDomain.CatalogFee onto the module-neutral
// rentalServices.FeeCatalogEntry shape (Phase 7 — lease-activation-flow design
// §9). Keeps the rental module free of a tenant-domain import.
type feeCatalogReaderAdapter struct {
	resolver feeCatalogResolverPort
}

func (a feeCatalogReaderAdapter) Resolve(ctx context.Context, tenantID sharedDomain.ID) ([]rentalServices.FeeCatalogEntry, error) {
	catalog, err := a.resolver.Resolve(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	out := make([]rentalServices.FeeCatalogEntry, 0, len(catalog))
	for _, cf := range catalog {
		out = append(out, rentalServices.FeeCatalogEntry{
			Code:          cf.Code,
			Translations:  cf.Translations,
			DefaultAmount: cf.DefaultAmount,
			Currency:      cf.Currency,
			DefaultKind:   cf.DefaultKind,
		})
	}
	return out, nil
}
