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
	case DossierOriginFiscalYearOpen, DossierOriginManual, DossierOriginImport, DossierOriginDgiStatement:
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

// AssessmentLine is one line of a notice. A line entered as printed carries the authority's nature code and
// label, and optionally the base and the rate (basis points); Component is the rule set component the
// country pack maps the code to (a tax category such as irf, or penalties), empty when no component fits
// (the line is unmapped and flagged). A line recorded by component alone (before P0.2d) has no nature code.
// Amounts are in minor units.
type AssessmentLine struct {
	Component   string
	NatureCode  string
	NatureLabel string
	Base        *int64
	RateBps     *int
	Amount      int64
}

// Unmapped reports whether the line has a nature code the country pack does not map to a component.
func (l AssessmentLine) Unmapped() bool { return l.NatureCode != "" && l.Component == "" }

// Notice lines states (stored in tax.tax_notices.lines_status).
const (
	// NoticeLinesComplete: the notice's lines are entered and add up to its total.
	NoticeLinesComplete = "complete"
	// NoticeLinesToComplete: the notice was recorded by its total alone (migration of a past year); its
	// lines are still to be entered from the paper notice.
	NoticeLinesToComplete = "to_complete"
)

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

// Assessment is a DGI notice recorded on a tax file: the official amount, as lines in minor units. A notice
// recorded by its total alone has no lines and LinesStatus to_complete.
type Assessment struct {
	ID                domain.ID
	TenantID          domain.ID
	DossierID         domain.ID
	TaxpayerProfileID domain.ID
	NoticeNumber      string
	// ArticleNumber is the key the authority prints on the notice, the receipt and the account statement
	// (digits only; Côte d'Ivoire: 13 digits starting with the tax year). Empty when not entered.
	ArticleNumber string
	// AccountingPost is the post the notice is paid at (number as printed, upper case); empty when not known.
	// The post belongs to the notice: the tax file and the Pay tax grouping read it from here (P0.4f).
	AccountingPost string
	IssueDate      time.Time
	DueDate        *time.Time
	Lines          []AssessmentLine
	// Amount is the stored total (tax.tax_notices.amount); 0 means the sum of the lines.
	Amount      int64
	LinesStatus string
	// InstalmentTerms are the instalment terms printed on the notice (P0.2e): the country pack's instalment split
	// category (CI: individual, four instalments; individual_enterprise and legal_entity, two). Empty for a notice
	// recorded before P0.2e, whose instalments followed the taxpayer's category.
	InstalmentTerms string
	Currency        string
	DocumentURL  string
	Notes        string
	Source       AssessmentSource
	Verification AssessmentVerification
	Status       string
	CreatedBy    domain.ID
	CreatedAt    time.Time
}

// Total is the amount the notice asks for: its recorded total, which is the sum of its lines once they are
// entered.
func (a *Assessment) Total() int64 {
	if a.Amount > 0 {
		return a.Amount
	}
	return linesTotal(a.Lines)
}

func linesTotal(lines []AssessmentLine) int64 {
	var t int64
	for _, l := range lines {
		t += l.Amount
	}
	return t
}

// LinesToComplete reports whether the notice was recorded by its total and its lines are still missing.
func (a *Assessment) LinesToComplete() bool { return a.LinesStatus == NoticeLinesToComplete }

// Line returns the amount of a component (0 when the notice has no such line); lines sharing a component
// add up.
func (a *Assessment) Line(component string) int64 {
	var t int64
	for _, l := range a.Lines {
		if l.Component == component {
			t += l.Amount
		}
	}
	return t
}

// HasComponent reports whether a line of the notice is mapped to one of the components.
func (a *Assessment) HasComponent(components []string) bool {
	for _, l := range a.Lines {
		for _, c := range components {
			if l.Component != "" && l.Component == c {
				return true
			}
		}
	}
	return false
}

// articleSpaces strips every kind of whitespace from an article number as typed.
var articleSpaces = regexp.MustCompile(`\s+`)

// articleDigits is the loose shape of an article number once spaces are removed.
var articleDigits = regexp.MustCompile(`^[0-9]{1,30}$`)

// NormalizeArticleNumber removes the spaces of an article number as typed or printed ("2026 000 123 456 7")
// and checks it is made of digits. The exact length is the authority's business and is not enforced.
func NormalizeArticleNumber(raw string) (string, error) {
	v := articleSpaces.ReplaceAllString(raw, "")
	if v == "" {
		return "", nil
	}
	if !articleDigits.MatchString(v) {
		return "", NewFiscalError(ErrCodeInvalidArticleNumber, "the article number must be digits")
	}
	return v, nil
}

// normalizeNoticeLines checks and normalises notice lines: each has a nature code or a component (a line
// with a nature code needs its label), amounts, bases and rates are not negative, a component recorded
// without a nature code appears once, and zero amounts are dropped. Which components are allowed is the
// rule set's business, checked by the caller that has it.
func normalizeNoticeLines(lines []AssessmentLine) ([]AssessmentLine, error) {
	kept := []AssessmentLine{}
	seen := map[string]bool{}
	for _, l := range lines {
		code := strings.ToLower(strings.TrimSpace(l.Component))
		nature := NormalizeNatureCode(l.NatureCode)
		label := strings.TrimSpace(l.NatureLabel)
		switch {
		case code == "" && nature == "":
			return nil, NewFiscalError(ErrCodeNoticeLineIdentity, "a line needs a nature code or a component")
		case nature != "" && !ValidNatureCode(nature):
			return nil, NewFiscalError(ErrCodeInvalidNatureCode, "invalid nature code")
		case nature != "" && label == "":
			return nil, NewFiscalError(ErrCodeNatureLabelRequired, "a line with a nature code needs its label")
		case len([]rune(label)) > 200:
			return nil, NewFiscalError(ErrCodeNatureLabelRequired, "the nature label is too long")
		case code != "" && !componentCode.MatchString(code):
			return nil, NewFiscalError(ErrCodeUnknownComponent, "invalid component")
		}
		if nature == "" {
			if seen[code] {
				return nil, NewFiscalError(ErrCodeDuplicateComponent, "a component appears twice")
			}
			seen[code] = true
			label = ""
		}
		if l.Amount < 0 || (l.Base != nil && *l.Base < 0) || (l.RateBps != nil && (*l.RateBps < 0 || *l.RateBps > 100000)) {
			return nil, NewFiscalError(ErrCodeInvalidAmount, "amounts, bases and rates cannot be negative")
		}
		if l.Amount == 0 {
			continue
		}
		kept = append(kept, AssessmentLine{Component: code, NatureCode: nature, NatureLabel: label, Base: l.Base, RateBps: l.RateBps, Amount: l.Amount})
	}
	return kept, nil
}

// NoticeInput is a DGI notice to record. Either Lines (the total is their sum; Total, when given, must equal
// it) or TotalOnly with Total and no lines (the notice is flagged to_complete).
type NoticeInput struct {
	TenantID, DossierID, ProfileID domain.ID
	NoticeNumber, ArticleNumber    string
	AccountingPost                 string
	IssueDate                      time.Time
	DueDate                        *time.Time
	Lines                          []AssessmentLine
	TotalOnly                      bool
	Total                          int64
	Currency, DocumentURL, Notes   string
	Source                         AssessmentSource
	CreatedBy                      domain.ID
}

// NewNotice records a DGI notice on a tax file.
func NewNotice(in NoticeInput) (*Assessment, error) {
	noticeNumber := strings.TrimSpace(in.NoticeNumber)
	if noticeNumber == "" {
		return nil, NewFiscalError(ErrCodeNoticeNumberRequired, "notice number is required")
	}
	if in.IssueDate.IsZero() {
		return nil, NewFiscalError(ErrCodeNoticeDateRequired, "issue date is required")
	}
	if in.ProfileID.IsZero() {
		return nil, NewFiscalError(ErrCodeDossierTaxpayerRequired, "the tax file has no taxpayer profile")
	}
	article, err := NormalizeArticleNumber(in.ArticleNumber)
	if err != nil {
		return nil, err
	}
	var kept []AssessmentLine
	var total int64
	status := NoticeLinesComplete
	if in.TotalOnly {
		if len(in.Lines) > 0 {
			return nil, NewFiscalError(ErrCodeTotalOnlyWithLines, "a notice recorded by its total has no lines")
		}
		if in.Total <= 0 {
			return nil, NewFiscalError(ErrCodeInvalidAmount, "the total must be positive")
		}
		kept, total, status = []AssessmentLine{}, in.Total, NoticeLinesToComplete
	} else {
		if kept, err = normalizeNoticeLines(in.Lines); err != nil {
			return nil, err
		}
		total = linesTotal(kept)
		if total == 0 {
			return nil, NewFiscalError(ErrCodeInvalidAmount, "at least one amount must be positive")
		}
		if in.Total != 0 && in.Total != total {
			return nil, NewFiscalError(ErrCodeNoticeTotalMismatch, "the lines do not add up to the total")
		}
	}
	currency := strings.ToUpper(strings.TrimSpace(in.Currency))
	if currency == "" {
		return nil, NewFiscalError(ErrCodeFeeCurrencyMismatch, "currency is required")
	}
	verification := AssessmentRecorded
	switch in.Source {
	case AssessmentSourceManual:
	case AssessmentSourceImport:
		verification = AssessmentImportedUnverified
	default:
		return nil, NewFiscalError(ErrCodeInvalidAssessmentSource, "unknown source")
	}
	return &Assessment{
		ID: domain.NewID(), TenantID: in.TenantID, DossierID: in.DossierID, TaxpayerProfileID: in.ProfileID,
		NoticeNumber: noticeNumber, ArticleNumber: article, AccountingPost: NormalizeAccountingPost(in.AccountingPost), IssueDate: in.IssueDate, DueDate: in.DueDate, Lines: kept,
		Amount: total, LinesStatus: status, Currency: currency, DocumentURL: strings.TrimSpace(in.DocumentURL),
		Notes: strings.TrimSpace(in.Notes), Source: in.Source, Verification: verification, Status: AssessmentStatusRecorded,
		CreatedBy: in.CreatedBy, CreatedAt: time.Now().UTC(),
	}, nil
}

// NewAssessment records a DGI notice by its lines (see NewNotice).
func NewAssessment(tenantID, dossierID, profileID domain.ID, noticeNumber string, issueDate time.Time, dueDate *time.Time,
	lines []AssessmentLine, currency, documentURL, notes string, source AssessmentSource, createdBy domain.ID) (*Assessment, error) {
	return NewNotice(NoticeInput{
		TenantID: tenantID, DossierID: dossierID, ProfileID: profileID, NoticeNumber: noticeNumber, IssueDate: issueDate,
		DueDate: dueDate, Lines: lines, Currency: currency, DocumentURL: documentURL, Notes: notes, Source: source, CreatedBy: createdBy,
	})
}

// CompleteLines enters the lines of a notice recorded by its total. The lines must add up to the recorded
// total: the instalments were created from it, so a different total is a correction (cancel the notice and
// record it again), never a silent change. The article number is set when given.
func (a *Assessment) CompleteLines(lines []AssessmentLine, articleNumber string) error {
	if a.Status == AssessmentStatusCancelled {
		return NewFiscalError(ErrCodeAssessmentNotFound, "the notice is cancelled")
	}
	if !a.LinesToComplete() {
		return NewFiscalError(ErrCodeNoticeLinesComplete, "the notice's lines are already entered")
	}
	kept, err := normalizeNoticeLines(lines)
	if err != nil {
		return err
	}
	if len(kept) == 0 {
		return NewFiscalError(ErrCodeInvalidAmount, "at least one amount must be positive")
	}
	if linesTotal(kept) != a.Total() {
		return NewFiscalError(ErrCodeNoticeTotalMismatch, "the lines do not add up to the recorded total")
	}
	if strings.TrimSpace(articleNumber) != "" {
		article, err := NormalizeArticleNumber(articleNumber)
		if err != nil {
			return err
		}
		a.ArticleNumber = article
	}
	a.Lines, a.LinesStatus = kept, NoticeLinesComplete
	return nil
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
