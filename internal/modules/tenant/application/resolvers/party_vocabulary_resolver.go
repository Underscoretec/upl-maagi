package resolvers

import (
	"context"

	"maagi/internal/shared/customizations"
	sharedDomain "maagi/internal/shared/domain"
)

// PartyVocabularyResolver resolves the owner and renter vocabulary of a tenant's country (categories and
// legal forms, with their labels and aliases) from its country pack's UI schemas. A country without them
// gets the platform vocabulary (codes only).
type PartyVocabularyResolver struct {
	pack countryPackUISchemaReader
}

var _ customizations.PartyVocabularyResolver = (*PartyVocabularyResolver)(nil)

// NewPartyVocabularyResolver constructs the resolver; a nil pack reader is a wiring bug.
func NewPartyVocabularyResolver(pack countryPackUISchemaReader) *PartyVocabularyResolver {
	if pack == nil {
		panic("resolvers.NewPartyVocabularyResolver: pack reader is required")
	}
	return &PartyVocabularyResolver{pack: pack}
}

// PartyVocabulary returns the vocabulary of the tenant's country.
func (r *PartyVocabularyResolver) PartyVocabulary(ctx context.Context, tenantID sharedDomain.ID) (customizations.PartyVocabulary, error) {
	schemas, err := r.pack.GetUISchemasForTenant(ctx, tenantID)
	if err != nil {
		return customizations.PartyVocabulary{}, err
	}
	return customizations.PartyVocabularyFromSchemas(schemas), nil
}
