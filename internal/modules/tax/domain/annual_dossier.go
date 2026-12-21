package domain

import (
	"regexp"
	"strings"
	"time"

	"maagi/internal/shared/domain"
)

// annual_dossier.go — property tax redesign P0.2: the fiscal year, the yearly tax file (dossier) of one
// taxable asset for its 1 January taxpayer, the DGI notice recorded on it (the assessment) and the
// instalments the notice creates (obligations). Only an assessment creates obligations; estimates never do.

// FiscalYearStatus is the life cycle of a fiscal year.
type FiscalYearStatus string

const (
	FiscalYearOpen    FiscalYearStatus = "open"
	FiscalYearClosing FiscalYearStatus = "closing"
	FiscalYearClosed  FiscalYearStatus = "closed"
)

// FiscalYear is one tax year of a tenant in one country, with the rule set it uses.
type FiscalYear struct {
	ID          domain.ID
	TenantID    domain.ID
	CountryCode string
	Year        int
	RuleSetID   string
	Status      FiscalYearStatus
	OpenedBy    domain.ID
	OpenedAt    time.Time
	ClosedBy    *domain.ID
	ClosedAt    *time.Time
}

// NewFiscalYear opens a fiscal year with the rule set of that year.
func NewFiscalYear(tenantID domain.ID, countryCode string, year int, ruleSetID string, openedBy domain.ID) (*FiscalYear, error) {
	countryCode = strings.ToUpper(strings.TrimSpace(countryCode))
	if countryCode == "" {
		return nil, NewFiscalError(ErrCodeCountryUnknown, "country is required")
	}
	if year < 2000 || year > 2200 {
		return nil, NewFiscalError(ErrCodeInvalidFiscalYear, "fiscal year out of range")
	}
	if strings.TrimSpace(ruleSetID) == "" {
		return nil, NewFiscalError(ErrCodeRuleSetNotFound, "no rule set for the fiscal year")
	}
	return &FiscalYear{
		ID: domain.NewID(), TenantID: tenantID, CountryCode: countryCode, Year: year, RuleSetID: ruleSetID,
		Status: FiscalYearOpen, OpenedBy: openedBy, OpenedAt: time.Now().UTC(),
	}, nil
}

// DossierStatus is the life cycle of a yearly tax file.
type DossierStatus string

const (
	DossierOpen   DossierStatus = "open"
	DossierClosed DossierStatus = "closed"
)

// MutationStatus tracks the fiscal ownership transfer (mutation) after a sale (§5.6).
type MutationStatus string

const (
	MutationNotStarted MutationStatus = "not_started"
	MutationFiled      MutationStatus = "filed"
	MutationCompleted  MutationStatus = "completed"
)

// DossierOrigin says how a tax file was created.
type DossierOrigin string

const (
	DossierOriginFiscalYearOpen DossierOrigin = "fiscal_year_open"
	DossierOriginManual         DossierOrigin = "manual"
	DossierOriginImport         DossierOrigin = "import"
)

// AnnualDossier is the tax file of one taxable asset for one fiscal year. TaxpayerOwnerID is the owner on
// 1 January and never changes during the year; the current owner, the registered taxpayer and the
// funding party are kept apart and start as the 1 January taxpayer.
type AnnualDossier struct {
	ID                        domain.ID
	TenantID                  domain.ID
	FiscalYearID              domain.ID
	TaxableAssetID            domain.ID
	TaxpayerProfileID         *domain.ID
	TaxpayerOwnerID           domain.ID
	CurrentOwnerID            domain.ID
	RegisteredTaxpayerOwnerID domain.ID
	FundingPartyOwnerID       domain.ID
	MutationStatus            MutationStatus
	EngagementID              *domain.ID
	Status                    DossierStatus
	Currency                  string
	CarriedForwardArrears     int64 // minor units
	Origin                    DossierOrigin
	CreatedBy                 domain.ID
	CreatedAt                 time.Time
	UpdatedAt                 time.Time
}

// NewAnnualDossier creates the tax file of an asset for the taxpayer of 1 January.
func NewAnnualDossier(tenantID, fiscalYearID, assetID, taxpayerOwnerID domain.ID, profileID, engagementID *domain.ID,
	currency string, arrears int64, origin DossierOrigin, createdBy domain.ID) (*AnnualDossier, error) {
	if assetID.IsZero() {
		return nil, NewFiscalError(ErrCodeAssetNotFound, "taxable asset is required")
	}
	if taxpayerOwnerID.IsZero() {
		return nil, NewFiscalError(ErrCodeDossierTaxpayerRequired, "taxpayer is required")
	}
	if arrears < 0 {
		return nil, NewFiscalError(ErrCodeInvalidAmount, "arrears cannot be negative")
	}
	switch origin {
	case DossierOriginFiscalYearOpen, DossierOriginManual, DossierOriginImport:
	default:
		return nil, NewFiscalError(ErrCodeInvalidDossierOrigin, "unknown origin")
	}
	now := time.Now().UTC()
	return &AnnualDossier{
		ID: domain.NewID(), TenantID: tenantID, FiscalYearID: fiscalYearID, TaxableAssetID: assetID,
		TaxpayerProfileID: profileID, TaxpayerOwnerID: taxpayerOwnerID, CurrentOwnerID: taxpayerOwnerID,
		RegisteredTaxpayerOwnerID: taxpayerOwnerID, FundingPartyOwnerID: taxpayerOwnerID,
		MutationStatus: MutationNotStarted, EngagementID: engagementID, Status: DossierOpen,
		Currency: strings.ToUpper(strings.TrimSpace(currency)), CarriedForwardArrears: arrears, Origin: origin,
		CreatedBy: createdBy, CreatedAt: now, UpdatedAt: now,
	}, nil
}

// AssessmentSource says where a DGI notice came from.
type AssessmentSource string

const (
	AssessmentSourceManual AssessmentSource = "manual"
	AssessmentSourceImport AssessmentSource = "import"
)

// AssessmentVerification says whether a notice was entered from the document or carried over from an import
// without one.
type AssessmentVerification string

const (
	AssessmentRecorded           AssessmentVerification = "recorded"
	AssessmentImportedUnverified AssessmentVerification = "imported_unverified"
)

// Assessment statuses (stored in tax.tax_notices.status).
const (
	AssessmentStatusRecorded  = "recorded"
	AssessmentStatusCancelled = "cancelled"
)

// PenaltiesComponent is the notice line for penalties and late charges, which every country's notices can
// carry besides the taxes of its rule set.
const PenaltiesComponent = "penalties"

// componentCode is the shape of a notice line's component code (as stored in tax.tax_notice_lines).
var componentCode = regexp.MustCompile(`^[a-z][a-z0-9_]{0,39}$`)

// AssessmentLine is one amount of a notice: a tax of the year's rule set (its category code, such as irf)
// or penalties, in minor units.
type AssessmentLine struct {
	Component string
	Amount    int64
}

// NoticeComponents returns the lines a notice of the rule set's year may carry: the rule set's tax
// categories in their order, then penalties. They are country pack data; no tax is named in code.
func NoticeComponents(rs *RuleSet) []string {
	out := []string{}
	seen := map[string]bool{}
	if rs != nil {
		for _, c := range rs.Categories {
			if c.Code != "" && !seen[c.Code] {
				seen[c.Code] = true
				out = append(out, c.Code)
			}
		}
	}
	if !seen[PenaltiesComponent] {
		out = append(out, PenaltiesComponent)
	}
	return out
}

// Assessment is a DGI notice recorded on a tax file: the official amounts per tax, as lines in minor units.
type Assessment struct {
	ID                domain.ID
	TenantID          domain.ID
	DossierID         domain.ID
	TaxpayerProfileID domain.ID
	NoticeNumber      string
	IssueDate         time.Time
	DueDate           *time.Time
	Lines             []AssessmentLine
	Currency          string
	DocumentURL       string
	Notes             string
	Source            AssessmentSource
	Verification      AssessmentVerification
	Status            string
	CreatedBy         domain.ID
	CreatedAt         time.Time
}

// Total is the amount the notice asks for: the sum of its lines.
func (a *Assessment) Total() int64 {
	var t int64
	for _, l := range a.Lines {
		t += l.Amount
	}
	return t
}

// Line returns the amount of a component (0 when the notice has no such line).
func (a *Assessment) Line(component string) int64 {
	for _, l := range a.Lines {
		if l.Component == component {
			return l.Amount
		}
	}
	return 0
}

// NewAssessment records a DGI notice on a tax file. Lines with a zero amount are dropped; a component may
// appear once; at least one amount must be positive. Which components are allowed is the rule set's
// business (NoticeComponents), checked by the caller that has it.
func NewAssessment(tenantID, dossierID, profileID domain.ID, noticeNumber string, issueDate time.Time, dueDate *time.Time,
	lines []AssessmentLine, currency, documentURL, notes string, source AssessmentSource, createdBy domain.ID) (*Assessment, error) {
	noticeNumber = strings.TrimSpace(noticeNumber)
	if noticeNumber == "" {
		return nil, NewFiscalError(ErrCodeNoticeNumberRequired, "notice number is required")
	}
	if issueDate.IsZero() {
		return nil, NewFiscalError(ErrCodeNoticeDateRequired, "issue date is required")
	}
	if profileID.IsZero() {
		return nil, NewFiscalError(ErrCodeDossierTaxpayerRequired, "the tax file has no taxpayer profile")
	}
	kept := []AssessmentLine{}
	seen := map[string]bool{}
	var total int64
	for _, l := range lines {
		code := strings.ToLower(strings.TrimSpace(l.Component))
		if !componentCode.MatchString(code) {
			return nil, NewFiscalError(ErrCodeUnknownComponent, "invalid component")
		}
		if seen[code] {
			return nil, NewFiscalError(ErrCodeDuplicateComponent, "a component appears twice")
		}
		seen[code] = true
		if l.Amount < 0 {
			return nil, NewFiscalError(ErrCodeInvalidAmount, "amounts cannot be negative")
		}
		if l.Amount == 0 {
			continue
		}
		total += l.Amount
		kept = append(kept, AssessmentLine{Component: code, Amount: l.Amount})
	}
	if total == 0 {
		return nil, NewFiscalError(ErrCodeInvalidAmount, "at least one amount must be positive")
	}
	currency = strings.ToUpper(strings.TrimSpace(currency))
	if currency == "" {
		return nil, NewFiscalError(ErrCodeFeeCurrencyMismatch, "currency is required")
	}
	verification := AssessmentRecorded
	switch source {
	case AssessmentSourceManual:
	case AssessmentSourceImport:
		verification = AssessmentImportedUnverified
	default:
		return nil, NewFiscalError(ErrCodeInvalidAssessmentSource, "unknown source")
	}
	return &Assessment{
		ID: domain.NewID(), TenantID: tenantID, DossierID: dossierID, TaxpayerProfileID: profileID,
		NoticeNumber: noticeNumber, IssueDate: issueDate, DueDate: dueDate, Lines: kept, Currency: currency, DocumentURL: strings.TrimSpace(documentURL), Notes: strings.TrimSpace(notes),
		Source: source, Verification: verification, Status: AssessmentStatusRecorded, CreatedBy: createdBy,
		CreatedAt: time.Now().UTC(),
	}, nil
}

// ObligationLine is one instalment a notice creates.
type ObligationLine struct {
	Number  int
	DueDate time.Time
	Amount  int64 // minor units
	Quarter int
}

// ScheduleObligations splits a notice total into the instalments of a split. Each instalment is its
// percentage of the total, rounded down to the minor unit; the last takes the remainder so the lines add
// up to the total exactly.
func ScheduleObligations(total int64, split InstalmentSplit) ([]ObligationLine, error) {
	if total <= 0 {
		return nil, NewFiscalError(ErrCodeInvalidAmount, "total must be positive")
	}
	if len(split.Percentages) == 0 || len(split.Percentages) != len(split.Dates) {
		return nil, NewFiscalError(ErrCodeInvalidCalendar, "the instalment split has no dates")
	}
	lines := make([]ObligationLine, len(split.Percentages))
	var allocated int64
	for i, pct := range split.Percentages {
		due, err := time.Parse(isoDate, split.Dates[i])
		if err != nil {
			return nil, NewFiscalError(ErrCodeInvalidCalendar, "instalment date must be YYYY-MM-DD")
		}
		amount := total * int64(pct) / 100
		if i == len(split.Percentages)-1 {
			amount = total - allocated
		}
		allocated += amount
		lines[i] = ObligationLine{Number: i + 1, DueDate: due, Amount: amount, Quarter: (int(due.Month())-1)/3 + 1}
	}
	return lines, nil
}
