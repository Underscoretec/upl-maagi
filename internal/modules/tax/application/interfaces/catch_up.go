package interfaces

import (
	"context"

	taxDomain "maagi/internal/modules/tax/domain"
	"maagi/internal/shared/domain"
)

// catch_up.go — the reads and writes behind the catch-up schedule and arrears payment plans (property tax redesign
// P0.4g).

// DossierArrears is what a tax file's taxpayer still owes on the same asset for past years, read live.
type DossierArrears struct {
	DossierID domain.ID
	ProfileID *domain.ID
	OwnerID   domain.ID
	Arrears   int64
}

// DossierCatchUpTotals are a tax file's own figures: its fiscal year, what its instalments still owe with credits
// applied, and what payments being prepared hold.
type DossierCatchUpTotals struct {
	FiscalYear int
	Remaining  int64
	Drafts     int64
}

// AssetKey is a taxpayer's asset.
type AssetKey struct {
	OwnerID domain.ID
	AssetID domain.ID
}

// CatchUpRepository reads the catch-up's facts and stores arrears payment plans.
type CatchUpRepository interface {
	Totals(ctx context.Context, tenantID domain.ID, dossierIDs []domain.ID) (map[domain.ID]DossierCatchUpTotals, error)
	// LatestForAssets returns, for each taxpayer's asset of the given tax files, its latest tax file up to maxYear.
	LatestForAssets(ctx context.Context, tenantID domain.ID, dossierIDs []domain.ID, maxYear int) (map[AssetKey]domain.ID, error)
	DueDates(ctx context.Context, tenantID domain.ID, dossierIDs []domain.ID) (map[domain.ID][]taxDomain.CatchUpDue, error)
	Arrears(ctx context.Context, tenantID domain.ID, dossierIDs []domain.ID) (map[domain.ID]DossierArrears, error)
	// ProfileDossiers returns the tax files of a fiscal year of the taxpayer profiles, by profile.
	ProfileDossiers(ctx context.Context, tenantID domain.ID, year int, profileIDs []domain.ID) (map[domain.ID][]domain.ID, error)
	ProfileOwner(ctx context.Context, tenantID, profileID domain.ID) (*domain.ID, error)
	// OwnerYearDossiers returns the owner's tax files of a fiscal year whose asset covers one of the properties.
	OwnerYearDossiers(ctx context.Context, tenantID, ownerID domain.ID, year int, propertyIDs []domain.ID) ([]domain.ID, error)
	InsertPlan(ctx context.Context, p *taxDomain.ArrearsPlan) error
	GetPlan(ctx context.Context, tenantID, id domain.ID) (*taxDomain.ArrearsPlan, error)
	ListPlans(ctx context.Context, tenantID domain.ID, profileID, ownerID *domain.ID) ([]taxDomain.ArrearsPlan, error)
	UpdatePlan(ctx context.Context, p *taxDomain.ArrearsPlan) error
}
