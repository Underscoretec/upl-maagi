package modules

import (
	"context"
	"fmt"
	"os"

	"maagi/cmd/api/bootstrap"
	taxServices "maagi/internal/modules/tax/application/services"
	taxJobs "maagi/internal/modules/tax/infrastructure/jobs"
	tenantDomain "maagi/internal/modules/tenant/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// owner_tax_report_wiring.go — the owner's tax report (property tax redesign P0.5c). The tax routes build the report
// service from the tax records; its printer is the statement service (built once the documents module is up), its
// messages the owner tax notice service, both resolved per call. The daily schedule sends through the same service.

// lazyTaxReportRenderer prints reports through the tax statement service, resolved per call.
type lazyTaxReportRenderer struct{ m *TaxModule }

var _ taxServices.OwnerTaxReportRenderer = lazyTaxReportRenderer{}

func (r lazyTaxReportRenderer) statements() (*taxServices.TaxStatementService, error) {
	if r.m.statementService == nil {
		return nil, fmt.Errorf("tax report: document generation is not ready")
	}
	return r.m.statementService, nil
}

func (r lazyTaxReportRenderer) RenderTaxReport(ctx context.Context, req taxServices.OwnerTaxReportRender) (*taxServices.GenerateOwnerStatementResponse, error) {
	s, err := r.statements()
	if err != nil {
		return nil, err
	}
	return s.RenderTaxReport(ctx, req)
}

func (r lazyTaxReportRenderer) TaxReportPDFURL(ctx context.Context, tenantID, documentID sharedDomain.ID) (string, error) {
	s, err := r.statements()
	if err != nil {
		return "", err
	}
	return s.TaxReportPDFURL(ctx, tenantID, documentID)
}

func (r lazyTaxReportRenderer) TaxReportPDF(ctx context.Context, tenantID, documentID sharedDomain.ID) ([]byte, error) {
	s, err := r.statements()
	if err != nil {
		return nil, err
	}
	return s.TaxReportPDF(ctx, tenantID, documentID)
}

// lazyOwnerReportBuilder lets the statement endpoint print the owner's tax report once the routes built it.
type lazyOwnerReportBuilder struct{ m *TaxModule }

func (b lazyOwnerReportBuilder) Build(ctx context.Context, tenantID, ownerID sharedDomain.ID, year int) (*taxServices.OwnerTaxReport, error) {
	if b.m.ownerReports == nil {
		return nil, fmt.Errorf("tax report: the report service is not ready")
	}
	return b.m.ownerReports.Build(ctx, tenantID, ownerID, year)
}

// lazyAgencyLanguage reads the agency's name and language, the tenant repository resolved per call.
type lazyAgencyLanguage struct{ app *bootstrap.Application }

func (a lazyAgencyLanguage) AgencyNameAndLanguage(ctx context.Context, tenantID sharedDomain.ID) (string, string, error) {
	repo, ok := a.app.RepositoryRegistry.Get("tenant.tenant").(tenantDomain.TenantRepository)
	if !ok || repo == nil {
		return "", "fr", fmt.Errorf("tenant repository unavailable")
	}
	return payoutNoticeAgency{tenants: NewTenantLanguageAdapter(repo)}.AgencyNameAndLanguage(ctx, tenantID)
}

// ownerTaxReportOption wires the report into the tax routes.
func (m *TaxModule) ownerTaxReportOption(app *bootstrap.Application) (taxServices.OwnerTaxReportRenderer, taxServices.OwnerTaxReportNotifier,
	taxServices.OwnerTaxNoticeAgency, taxServices.TenantCountryResolver, func(*taxServices.OwnerTaxReportService)) {
	return lazyTaxReportRenderer{m: m}, m.documentRequestNotifier(app), lazyAgencyLanguage{app: app}, tenantCountryResolver(app),
		func(s *taxServices.OwnerTaxReportService) {
			m.ownerReports = s.WithNotifier(m.documentRequestNotifier(app), app.Logger)
		}
}

// registerOwnerTaxReports registers the daily schedule on the River host.
func (m *TaxModule) registerOwnerTaxReports(app *bootstrap.Application) error {
	host := riverJobHost(app)
	cfg, err := taxJobs.OwnerTaxReportJobConfig(host.Workers(), func() taxJobs.OwnerTaxReportScheduler {
		if m.ownerReports == nil {
			return nil
		}
		return m.ownerReports
	}, &tasksTenantListerAdapter{pool: app.PilotPgxPool}, os.Getenv("TAX_OWNER_REPORT_CRON"), riverJobsLogger())
	if err != nil {
		return err
	}
	return host.Add("tax-owner-reports", cfg)
}
