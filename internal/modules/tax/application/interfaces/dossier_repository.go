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

// YearFileCoverage is a property under an active tax engagement for the year, and whether its owner already has
// the year's tax file for it.
type YearFileCoverage struct {
	EngagementID    domain.ID
	PropertyID      domain.ID
	OwnerID         domain.ID
	PropertyLabel   string
	PropertyCode    string
	OwnerName       string
	OwnerSalutation string
	HasFile         bool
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
	Credits        int64 // credits applied to the owner's tax (verified renter withholding)
	// CreditsHeld are credits not applied: the file's notice has no line mapped to the components they
	// reduce (a notice recorded by its total, or lines the country pack does not map). The agency resolves
	// them; they do not reduce what is outstanding.
	CreditsHeld  int64
	NoticeCount  int64
	OverdueCount int64
	// LinesToComplete counts the notices recorded by their total whose lines are still to enter.
	LinesToComplete int64
	NextDueDate     *time.Time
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
	// ProfileAccountingPost is the post the taxpayer profile names (upper case): the default for a new notice and
	// the post of a file without notice.
	ProfileAccountingPost string
	// OwnerNote is the agency's note for the owner on the tax file (P0.5a).
	OwnerNote string
	// EstimatedTotal is the amount communicated to the owner before the notice, PreviousYearTotal last year's tax
	// when last year has no tax file, InternalNote the agency's internal note (P0.4e opening position).
	EstimatedTotal     *int64
	PreviousYearTotal  *int64
	InternalNote       string
	OwnerNoteUpdatedAt *time.Time
	Properties         []DossierProperty
	Assessments        []*taxDomain.Assessment
	Obligations        []ObligationView
	Credits            []taxDomain.TaxCredit
}

// ObligationFilter selects instalments of tax files.
type ObligationFilter struct {
	FiscalYearID *domain.ID
	DossierID    *domain.ID
	Status       string
	DueBefore    *time.Time
	OwnerID      *domain.ID
	// AccountingPost keeps the instalments of notices at that post (case-insensitive; the taxpayer profile's post
	// for a file without notice).
	AccountingPost string
	// Payable keeps the instalments still to pay of every fiscal year (FiscalYearID is then ignored by the
	// service), past years first, then by due date.
	Payable bool
	Offset  int
	Limit   int
}

// ObligationView is one instalment with its tax file's owner and asset.
type ObligationView struct {
	ID           domain.ID
	DossierID    domain.ID
	AssessmentID *domain.ID
	Number       int
	Quarter      int
	DueDate      time.Time
	Status       string
	Amount       int64
	Paid         int64
	Currency     string
	PaymentDate  *time.Time
	Source       string
	// Kind is instalment, or penalty for a penalty a DGI account statement added (P0.4f).
	Kind           string
	TaxableAssetID domain.ID
	AssetLabel     string
	Taxpayer       DossierParty
	FiscalYear     int
	// AccountingPost is the post of the tax file's notice, else the one the taxpayer profile names (upper case,
	// trimmed), not yet checked against the country pack.
	AccountingPost string
	// Allocated is what payments to the tax authority not yet sent hold on the instalment.
	Allocated int64
}

// NewObligation is an instalment added to a tax file outside a notice's schedule: the penalty a DGI account
// statement shows (P0.4f). It has no notice.
type NewObligation struct {
	ID        domain.ID
	TenantID  domain.ID
	ProfileID domain.ID
	DossierID domain.ID
	// Kind is taxDomain.InstalmentKindPenalty; Source taxDomain.ObligationSourceDgiStatement.
	Kind      string
	Source    string
	Number    int
	TaxYear   int
	DueDate   time.Time
	Amount    int64
	Currency  string
	CreatedBy domain.ID
	CreatedAt time.Time
}

// DossierRepository stores fiscal years, tax files, DGI notices and instalments.
type DossierRepository interface {
	// GetFiscalYear returns the fiscal year of a country, or nil when it is not open.
	GetFiscalYear(ctx context.Context, tenantID domain.ID, countryCode string, year int) (*taxDomain.FiscalYear, error)
	GetFiscalYearByID(ctx context.Context, tenantID, id domain.ID) (*taxDomain.FiscalYear, error)
	ListFiscalYears(ctx context.Context, tenantID domain.ID, countryCode string) ([]FiscalYearSummary, error)
	// ListTaxMandates returns the active tax engagements of the year, deleted owners left out.
	ListTaxMandates(ctx context.Context, tenantID domain.ID, countryCode string, year int) ([]TaxMandate, error)
	// ListYearFileCoverage returns the properties under an active tax engagement for the year with whether each
	// has its tax file in the fiscal year.
	ListYearFileCoverage(ctx context.Context, tenantID, fiscalYearID domain.ID, year int) ([]YearFileCoverage, error)
	// SaveYearDossiers stores the fiscal year when isNew and every tax file that does not exist yet, in one
	// transaction, and returns how many tax files it created.
	SaveYearDossiers(ctx context.Context, fy *taxDomain.FiscalYear, isNew bool, dossiers []*taxDomain.AnnualDossier) (int, error)
	ListDossiers(ctx context.Context, tenantID domain.ID, filter DossierFilter) ([]DossierSummary, int64, error)
	// GetDossier returns the tax file with its notices and instalments, or nil when not found.
	GetDossier(ctx context.Context, tenantID, id domain.ID) (*DossierDetail, error)
	// SetOwnerNote stores the note for the owner on a tax file.
	SetOwnerNote(ctx context.Context, tenantID, id domain.ID, note string, by domain.ID, at time.Time) error
	// CountActiveAssessments counts the notices of a tax file that are not cancelled.
	CountActiveAssessments(ctx context.Context, tenantID, dossierID domain.ID) (int64, error)
	// RecordAssessment stores a DGI notice and the instalments it creates in one transaction.
	RecordAssessment(ctx context.Context, a *taxDomain.Assessment, taxYear int, lines []taxDomain.ObligationLine) error
	GetAssessment(ctx context.Context, tenantID, id domain.ID) (*taxDomain.Assessment, error)
	// CancelAssessment cancels a notice and its unpaid instalments in one transaction; it returns how many
	// instalments it cancelled.
	CancelAssessment(ctx context.Context, tenantID, id, by domain.ID) (int, error)
	// CompleteAssessmentLines stores the lines of a notice recorded by its total and marks it complete (and
	// its article number when set), in one transaction.
	CompleteAssessmentLines(ctx context.Context, a *taxDomain.Assessment, by domain.ID) error
	ListObligations(ctx context.Context, tenantID domain.ID, filter ObligationFilter) ([]ObligationView, int64, error)
	// AddObligation stores one instalment on a tax file outside a notice's schedule.
	AddObligation(ctx context.Context, o NewObligation) error
	// SetNoticeAccountingPost sets the accounting post of a notice that is not cancelled; false when there is none.
	SetNoticeAccountingPost(ctx context.Context, tenantID, id domain.ID, post string, by domain.ID) (bool, error)
	// RescheduleAssessment sets the instalment terms of a notice that is not cancelled and replaces its instalments
	// with lines, in one transaction (P0.2e). Refused with tax.assessment.instalments_in_use when something already
	// pays one of them, tax.assessment.not_found when the notice is cancelled or missing.
	RescheduleAssessment(ctx context.Context, tenantID, id domain.ID, terms string, taxYear int, lines []taxDomain.ObligationLine, by domain.ID) error
}
