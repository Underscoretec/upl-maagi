package interfaces

import (
	"context"

	"maagi/internal/shared/domain"
)

// OpeningAsset is a taxable asset that covers a property (P0.4e opening position).
type OpeningAsset struct {
	ID                 domain.ID
	Kind               string
	AuthorityReference string
}

// ArticleDossier is a tax file whose notice carries an article number.
type ArticleDossier struct {
	DossierID    domain.ID
	OwnerID      domain.ID
	FiscalYearID domain.ID
}

// OpeningFigures is what the opening position sets on a tax file; nil keeps what the file holds.
type OpeningFigures struct {
	CarriedForward *int64
	Estimated      *int64
	PreviousYear   *int64
	InternalNote   *string
}

// TaxOpeningRepository reads and writes what the opening position import needs. Every method joins the caller's
// transaction.
type TaxOpeningRepository interface {
	AssetsForProperty(ctx context.Context, tenantID, propertyID domain.ID) ([]OpeningAsset, error)
	DossierForAsset(ctx context.Context, tenantID, ownerID, assetID, fiscalYearID domain.ID) (*domain.ID, error)
	DossiersByArticle(ctx context.Context, tenantID domain.ID, article string) ([]ArticleDossier, error)
	OwnerProperties(ctx context.Context, tenantID, ownerID domain.ID) ([]domain.ID, error)
	SetOpening(ctx context.Context, tenantID, dossierID domain.ID, f OpeningFigures, by domain.ID) error
	ImportPenalties(ctx context.Context, tenantID, dossierID domain.ID) (int64, error)
	// PropertyTitle is the property's title (its code when it has none).
	PropertyTitle(ctx context.Context, tenantID, propertyID domain.ID) (string, error)
}
