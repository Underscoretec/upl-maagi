package interfaces

import (
	"context"
	"time"

	taxDomain "maagi/internal/modules/tax/domain"
	"maagi/internal/shared/domain"
)

// dossier_repository.go — persistence port of property tax increment P0.2: fiscal years, yearly tax files
// (dossiers), DGI notices (assessments) and instalments (obligations).

// FiscalYearSummary is a fiscal year with the number of tax files it holds.
type FiscalYearSummary struct {
	taxDomain.FiscalYear
	DossierCount int64
}

// TaxMandate is an active tax engagement for a fiscal year: the property, its owner and, when they exist,
// the owner's taxpayer profile in the country and the taxable asset linked to the property.
type TaxMandate struct {
	EngagementID      domain.ID
	PropertyID        domain.ID
	OwnerID           domain.ID
	PropertyLabel     string
	TaxpayerProfileID *domain.ID
	TaxableAssetID    *domain.ID
}

// DossierFilter selects tax files of one fiscal year. NoticeState is "missing" (no DGI notice yet),
// "recorded" or empty. Search is accent- and case-insensitive on owner, property and asset.
type DossierFilter struct {
	FiscalYearID domain.ID
	Status       string
	OwnerID      *domain.ID
	NoticeState  string
	Search       string
	Offset       int
	Limit        int
}

// DossierParty names an owner as the screens show them.
type DossierParty struct {
	OwnerID    domain.ID
	Name       string
	Salutation string // title code of an individual owner; empty for a company
	Code       string
}

// DossierTotals are what a tax file adds up to, in minor units of its currency.
type DossierTotals struct {
	Assessed       int64 // DGI notices not cancelled
	Obligations    int64 // instalments not cancelled or waived
	Paid           int64
	CarriedForward int64 // arrears carried in from the previous year
	Credits        int64 // credits on the owner's tax (verified renter withholding)
	NoticeCount    int64
	OverdueCount   int64
	NextDueDate    *time.Time
}

// Outstanding is what is still owed: instalments not paid, less credits, plus arrears carried in.
func (t DossierTotals) Outstanding() int64 {
	out := t.Obligations - t.Paid - t.Credits
	if out < 0 {
		out = 0
	}
	return out + t.CarriedForward
}

// DossierSummary is one row of the tax file list.
type DossierSummary struct {
	ID                      domain.ID
	FiscalYearID            domain.ID
	TaxableAssetID          domain.ID
	AssetLabel              string
	AssetAuthorityReference string
	PropertyTitle           string
	PropertyCode            string
	Taxpayer                DossierParty
	TaxpayerType            string
	EngagementID            *domain.ID
	Status                  string
	MutationStatus          string
	Origin                  string
	Currency                string
	Totals                  DossierTotals
	CreatedAt               time.Time
}

// DossierProperty is a property covered by a tax file's asset.
type DossierProperty struct {
	ID    domain.ID
	Title string
	Code  string
}

// DossierDetail is a tax file with its year, asset, parties, properties, notices and instalments.
type DossierDetail struct {
	Dossier           taxDomain.AnnualDossier
	FiscalYear        int
	CountryCode       string
	RuleSetID         string
	FiscalYearStatus  string
	AssetLabel        string
	AssetKind         string
	AssetAuthorityRef string
	Taxpayer          DossierParty
	TaxpayerType      string
	Properties        []DossierProperty
	Assessments       []*taxDomain.Assessment
	Obligations       []ObligationView
	Credits           []taxDomain.TaxCredit
}

// ObligationFilter selects instalments of tax files.
type ObligationFilter struct {
	FiscalYearID *domain.ID
	DossierID    *domain.ID
	Status       string
	DueBefore    *time.Time
	Offset       int
	Limit        int
}

// ObligationView is one instalment with its tax file's owner and asset.
type ObligationView struct {
	ID             domain.ID
	DossierID      domain.ID
	AssessmentID   *domain.ID
	Number         int
	Quarter        int
	DueDate        time.Time
	Status         string
	Amount         int64
	Paid           int64
	Currency       string
	PaymentDate    *time.Time
	Source         string
	TaxableAssetID domain.ID
	AssetLabel     string
	Taxpayer       DossierParty
}

// DossierRepository stores fiscal years, tax files, DGI notices and instalments.
type DossierRepository interface {
	// GetFiscalYear returns the fiscal year of a country, or nil when it is not open.
	GetFiscalYear(ctx context.Context, tenantID domain.ID, countryCode string, year int) (*taxDomain.FiscalYear, error)
	GetFiscalYearByID(ctx context.Context, tenantID, id domain.ID) (*taxDomain.FiscalYear, error)
	ListFiscalYears(ctx context.Context, tenantID domain.ID, countryCode string) ([]FiscalYearSummary, error)
	// ListTaxMandates returns the active tax engagements of the year, deleted owners left out.
	ListTaxMandates(ctx context.Context, tenantID domain.ID, countryCode string, year int) ([]TaxMandate, error)
	// SaveYearDossiers stores the fiscal year when isNew and every tax file that does not exist yet, in one
	// transaction, and returns how many tax files it created.
	SaveYearDossiers(ctx context.Context, fy *taxDomain.FiscalYear, isNew bool, dossiers []*taxDomain.AnnualDossier) (int, error)
	ListDossiers(ctx context.Context, tenantID domain.ID, filter DossierFilter) ([]DossierSummary, int64, error)
	// GetDossier returns the tax file with its notices and instalments, or nil when not found.
	GetDossier(ctx context.Context, tenantID, id domain.ID) (*DossierDetail, error)
	// CountActiveAssessments counts the notices of a tax file that are not cancelled.
	CountActiveAssessments(ctx context.Context, tenantID, dossierID domain.ID) (int64, error)
	// RecordAssessment stores a DGI notice and the instalments it creates in one transaction.
	RecordAssessment(ctx context.Context, a *taxDomain.Assessment, taxYear int, lines []taxDomain.ObligationLine) error
	GetAssessment(ctx context.Context, tenantID, id domain.ID) (*taxDomain.Assessment, error)
	// CancelAssessment cancels a notice and its unpaid instalments in one transaction; it returns how many
	// instalments it cancelled.
	CancelAssessment(ctx context.Context, tenantID, id, by domain.ID) (int, error)
	ListObligations(ctx context.Context, tenantID domain.ID, filter ObligationFilter) ([]ObligationView, int64, error)
}
