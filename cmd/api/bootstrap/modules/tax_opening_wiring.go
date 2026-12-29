package modules

import (
	"context"

	"maagi/cmd/api/bootstrap"
	importProcessors "maagi/internal/modules/import/infrastructure/processors"
	ownerServices "maagi/internal/modules/owner/application/services"
	propertyServices "maagi/internal/modules/property/application/services"
	taxServices "maagi/internal/modules/tax/application/services"
	tenantDomain "maagi/internal/modules/tenant/domain"
	taxRepositories "maagi/internal/modules/tax/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// buildTaxOpeningService builds the service the tax opening position import applies rows with (property tax
// redesign P0.4e). The import registers at startup, before the tax routes build theirs, so it gets its own set over
// the same pool. Payments written from the opening position raise no owner message.
func buildTaxOpeningService(app *bootstrap.Application, profiles *taxServices.PropertyTaxAccountService) *taxServices.TaxOpeningService {
	pool := app.PilotPgxPool
	tx := database.NewPgxTxManager(pool)
	dossierRepo := taxRepositories.NewSqlcDossierRepository(pool)
	assets := taxRepositories.NewSqlcTaxableAssetRepository(pool)
	records := taxRepositories.NewSqlcTaxPaymentRecordRepository(pool)
	allocations := taxRepositories.NewSqlcTaxPaymentAllocationRepository(pool)
	links := taxServices.NewTaxExpenseLinkService(taxRepositories.NewSqlcExpenseLinkRepository(pool), records, dossierRepo, allocations, tx)
	notices := taxServices.NewDossierService(dossierRepo, assets, profiles, nil).WithExpenseLinks(links)
	payments := taxServices.NewTaxPaymentRecordService(dossierRepo, records, allocations, tx, nil)
	return taxServices.NewTaxOpeningService(taxRepositories.NewSqlcTaxOpeningRepository(pool), dossierRepo, assets, profiles, notices, payments,
		tenantCurrencyResolver(app), tx)
}

// tenantCurrencyResolver reads the agency's configured currency (Settings → Localization).
func tenantCurrencyResolver(app *bootstrap.Application) func(ctx context.Context, tenantID sharedDomain.ID) string {
	return func(ctx context.Context, tenantID sharedDomain.ID) string {
		repo, ok := app.RepositoryRegistry.Get("tenant.tenant").(tenantDomain.TenantRepository)
		if !ok || repo == nil {
			return ""
		}
		currency, _ := repo.GetTenantCurrency(ctx, tenantID)
		return currency
	}
}

// taxOpeningLookups resolves the import's owner and property codes and the agency's country.
func taxOpeningLookups(owners *ownerServices.OwnerService, properties *propertyServices.PropertyService, country taxServices.TenantCountryResolver) importProcessors.TaxOpeningLookups {
	return importProcessors.TaxOpeningLookups{
		OwnerByCode: func(ctx context.Context, tenantID sharedDomain.ID, code string) (*sharedDomain.ID, error) {
			o, err := owners.GetOwnerByCode(ctx, tenantID, code)
			if err != nil || o == nil {
				return nil, err
			}
			return &o.ID, nil
		},
		PropertyByCode: func(ctx context.Context, _ sharedDomain.ID, code string) (*sharedDomain.ID, error) {
			if properties == nil {
				return nil, nil
			}
			res, err := properties.FindPropertyByCode(ctx, code)
			if err != nil || res == nil || res.Property == nil {
				return nil, err
			}
			return &res.Property.ID, nil
		},
		Country: func(ctx context.Context, tenantID sharedDomain.ID) string { return country(ctx, tenantID) },
	}
}
