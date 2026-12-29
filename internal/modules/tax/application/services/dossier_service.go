package services

import (
	"context"
	"strings"
	"time"

	"maagi/internal/modules/tax/application/interfaces"
	"maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// dossier_service.go — property tax increment P0.2: opening a fiscal year (a tax file per active tax
// engagement, with the taxpayer profile and the taxable asset it needs), the tax files, the DGI notices
// recorded on them and the instalments a notice creates from the country calendar.

// TaxpayerProfiles finds or creates an owner's taxpayer profile in a country.
type TaxpayerProfiles interface {
	EnsureTaxpayerProfile(ctx context.Context, tenantID, ownerID sharedDomain.ID, countryCode string, userID sharedDomain.ID) (sharedDomain.ID, error)
}

// DossierService runs fiscal years, tax files, DGI notices and instalments.
type DossierService struct {
	repo     interfaces.DossierRepository
	assets   interfaces.TaxableAssetRepository
	profiles TaxpayerProfiles
	ruleSets RuleSetSource
	// currencyOf returns a country's currency (the pack's, by default).
	currencyOf func(countryCode string) (string, bool)
	// allocations and reserves add the payment funding of instalments (P0.4b); nil leaves it at zero.
	allocations interfaces.TaxPaymentAllocationRepository
	reserves    OwnerReserveReader
	// payments records payments outside the Payment Center and lists them on the tax file (P0.4f); nil leaves them out.
	payments *TaxPaymentRecordService
	// catchUp adds the catch-up schedule to the tax file and Pay tax's pre-fill (P0.4g); nil leaves them out.
	catchUp      *CatchUpService
	expenseLinks expenseLinkApplier
}

// WithCatchUp adds the catch-up schedule: the tax file shows it and its arrears read live, and Pay tax pre-fills the
// next catch-up amount (P0.4g).
// expenseLinkApplier applies what property tax expenses linked to a tax file still wait with (P0.4e).
type expenseLinkApplier interface {
	ApplyPending(ctx context.Context, tenantID, dossierID, userID sharedDomain.ID) error
}

// WithExpenseLinks applies linked property tax expenses to the instalments a notice creates (P0.4e).
func (s *DossierService) WithExpenseLinks(a expenseLinkApplier) *DossierService {
	s.expenseLinks = a
	return s
}

func (s *DossierService) WithCatchUp(c *CatchUpService) *DossierService {
	s.catchUp = c
	return s
}

// DossierCatchUpResponse is a tax file's catch-up: the schedule, with the past years' arrears read live and the part
// an agreed payment plan covers (which follows the plan's dates instead).
type DossierCatchUpResponse struct {
	domain.CatchUpSchedule
	ArrearsTotal   int64  `json:"arrears_total"`
	ArrearsCovered int64  `json:"arrears_covered"`
	Currency       string `json:"currency"`
}

// NewDossierService builds the service. ruleSets defaults to the domain registry when nil.
func NewDossierService(repo interfaces.DossierRepository, assets interfaces.TaxableAssetRepository, profiles TaxpayerProfiles, ruleSets RuleSetSource) *DossierService {
	if ruleSets == nil {
		ruleSets = RegistryRuleSets{}
	}
	return &DossierService{repo: repo, assets: assets, profiles: profiles, ruleSets: ruleSets, currencyOf: domain.CountryCurrency}
}

// WithCurrencies replaces where country currencies come from (tests).
func (s *DossierService) WithCurrencies(fn func(countryCode string) (string, bool)) *DossierService {
	s.currencyOf = fn
	return s
}

// --- responses -------------------------------------------------------------------------------------

// FiscalYearResponse is a fiscal year as the API returns it.
type FiscalYearResponse struct {
	ID              sharedDomain.ID         `json:"id"`
	CountryCode     string                  `json:"country_code"`
	FiscalYear      int                     `json:"fiscal_year"`
	RuleSetID       string                  `json:"rule_set_id"`
	Status          domain.FiscalYearStatus `json:"status"`
	OpenedAt        time.Time               `json:"opened_at"`
	ClosedAt        *time.Time              `json:"closed_at,omitempty"`
	DossierCount    int64                   `json:"dossier_count"`
	UnverifiedRates bool                    `json:"unverified_rates"`
	// EligibleProperties counts the properties under an active tax engagement for the year (one per owner and
	// property); MissingFiles lists those without the year's tax file. Opening the year again creates them.
	EligibleProperties int              `json:"eligible_properties"`
	MissingFiles       []MissingTaxFile `json:"missing_files"`
}

// MissingTaxFile is an eligible property whose owner has no tax file for it in the year.
type MissingTaxFile struct {
	PropertyID   sharedDomain.ID      `json:"property_id"`
	PropertyName string               `json:"property_name"`
	PropertyCode string               `json:"property_code,omitempty"`
	Owner        DossierPartyResponse `json:"owner"`
}

// OpenFiscalYearSkip is a tax engagement that got no tax file, with the reason as an error code.
type OpenFiscalYearSkip struct {
	EngagementID sharedDomain.ID `json:"engagement_id"`
	PropertyID   sharedDomain.ID `json:"property_id"`
	OwnerID      sharedDomain.ID `json:"owner_id"`
	Reason       string          `json:"reason"`
}

// OpenFiscalYearResponse says what opening (or refreshing) a fiscal year did.
type OpenFiscalYearResponse struct {
	FiscalYear      FiscalYearResponse   `json:"fiscal_year"`
	Created         bool                 `json:"created"`
	DossiersCreated int                  `json:"dossiers_created"`
	ProfilesCreated int                  `json:"profiles_created"`
	AssetsCreated   int                  `json:"assets_created"`
	Skipped         []OpenFiscalYearSkip `json:"skipped"`
}

// DossierPartyResponse names an owner.
type DossierPartyResponse struct {
	OwnerID    sharedDomain.ID `json:"owner_id"`
	Name       string          `json:"name"`
	Salutation string          `json:"salutation"`
	Code       string          `json:"code,omitempty"`
}

// DossierTotalsResponse is what a tax file adds up to.
type DossierTotalsResponse struct {
	Assessed       sharedDomain.Money `json:"assessed"`
	Obligations    sharedDomain.Money `json:"obligations"`
	Paid           sharedDomain.Money `json:"paid"`
	CarriedForward sharedDomain.Money `json:"carried_forward"`
	Credits        sharedDomain.Money `json:"credits"`
	// CreditsHeld are credits not applied because the notice has no line mapped to what they reduce.
	CreditsHeld  sharedDomain.Money `json:"credits_held"`
	Outstanding  sharedDomain.Money `json:"outstanding"`
	NoticeCount  int64              `json:"notice_count"`
	OverdueCount int64              `json:"overdue_count"`
	// LinesToCompleteCount counts notices recorded by their total whose lines are still to enter.
	LinesToCompleteCount int64      `json:"lines_to_complete_count"`
	NextDueDate          *time.Time `json:"next_due_date,omitempty"`
}

func totalsResponse(t interfaces.DossierTotals, currency string) DossierTotalsResponse {
	m := func(v int64) sharedDomain.Money { return sharedDomain.Money{Amount: v, Currency: currency} }
	return DossierTotalsResponse{
		Assessed: m(t.Assessed), Obligations: m(t.Obligations), Paid: m(t.Paid), CarriedForward: m(t.CarriedForward), Credits: m(t.Credits),
		CreditsHeld: m(t.CreditsHeld), Outstanding: m(t.Outstanding()), NoticeCount: t.NoticeCount, OverdueCount: t.OverdueCount,
		LinesToCompleteCount: t.LinesToComplete, NextDueDate: t.NextDueDate,
	}
}

// DossierAssetResponse is the taxable asset of a tax file.
type DossierAssetResponse struct {
	ID                 sharedDomain.ID `json:"id"`
	Label              string          `json:"label"`
	Kind               string          `json:"kind,omitempty"`
	AuthorityReference string          `json:"authority_reference"`
}

// DossierPropertyResponse is a property the asset covers.
type DossierPropertyResponse struct {
	ID    sharedDomain.ID `json:"id"`
	Title string          `json:"title"`
	Code  string          `json:"code,omitempty"`
}

// DossierResponse is one tax file in a list.
type DossierResponse struct {
	ID             sharedDomain.ID          `json:"id"`
	FiscalYearID   sharedDomain.ID          `json:"fiscal_year_id"`
	Asset          DossierAssetResponse     `json:"taxable_asset"`
	Property       *DossierPropertyResponse `json:"property,omitempty"`
	Taxpayer       DossierPartyResponse     `json:"taxpayer"`
	TaxpayerType   string                   `json:"taxpayer_type,omitempty"`
	EngagementID   *sharedDomain.ID         `json:"engagement_id,omitempty"`
	Status         string                   `json:"status"`
	MutationStatus string                   `json:"mutation_status"`
	Origin         string                   `json:"origin"`
	Currency       string                   `json:"currency"`
	Totals         DossierTotalsResponse    `json:"totals"`
	CreatedAt      time.Time                `json:"created_at"`
}

// NoticeResponse is a DGI notice recorded on a tax file.
type NoticeResponse struct {
	ID            sharedDomain.ID `json:"id"`
	DossierID     sharedDomain.ID `json:"dossier_id"`
	NoticeNumber  string          `json:"notice_number"`
	ArticleNumber string          `json:"article_number,omitempty"`
	// AccountingPost is the post the notice is paid at; it belongs to the notice (P0.4f).
	AccountingPost string `json:"accounting_post"`
	// LinesStatus is complete, or to_complete for a notice recorded by its total alone.
	LinesStatus string `json:"lines_status"`
	// InstalmentTerms are the instalment terms printed on the notice (P0.2e), one of the tax file's
	// instalment_terms_options; empty for a notice recorded before P0.2e.
	InstalmentTerms string `json:"instalment_terms"`
	// UnmappedLines counts lines whose nature code the country pack does not map to a component.
	UnmappedLines int                           `json:"unmapped_lines"`
	Status        string                        `json:"status"`
	IssueDate     time.Time                     `json:"issue_date"`
	DueDate       *time.Time                    `json:"due_date,omitempty"`
	Lines         []NoticeLineResponse          `json:"lines"`
	Total         sharedDomain.Money            `json:"total"`
	DocumentURL   string                        `json:"document_url,omitempty"`
	Notes         string                        `json:"notes,omitempty"`
	Source        domain.AssessmentSource       `json:"source"`
	Verification  domain.AssessmentVerification `json:"verification"`
	CreatedAt     time.Time                     `json:"created_at"`
}

// NoticeLineResponse is one line of a notice. A line entered as printed has the authority's nature code and
// label, and the base and rate when entered; component is the tax of the year (rule set category) or
// penalties the pack maps it to, empty when unmapped (flagged for the agency).
type NoticeLineResponse struct {
	Component   string              `json:"component,omitempty"`
	NatureCode  string              `json:"nature_code,omitempty"`
	NatureLabel string              `json:"nature_label,omitempty"`
	Base        *sharedDomain.Money `json:"base,omitempty"`
	RateBps     *int                `json:"rate_bps,omitempty"`
	Amount      sharedDomain.Money  `json:"amount"`
	Unmapped    bool                `json:"unmapped"`
}

// NatureCodeResponse is a nature code of the authority the year's pack knows, with the component it maps
// to (empty when none fits).
type NatureCodeResponse struct {
	Code      string            `json:"code"`
	Label     string            `json:"label"`
	Labels    map[string]string `json:"labels,omitempty"`
	Component string            `json:"component,omitempty"`
}

// NoticeComponentResponse is a line a notice of the year may carry, with the country pack's label (empty for
// penalties, which the screens label themselves).
type NoticeComponentResponse struct {
	Code  string `json:"code"`
	Label string `json:"label,omitempty"`
	// Labels is the tax's full name per language from the country pack (empty for penalties).
	Labels map[string]string `json:"labels,omitempty"`
}

func noticeResponse(a *domain.Assessment) NoticeResponse {
	lines := make([]NoticeLineResponse, 0, len(a.Lines))
	unmapped := 0
	for _, l := range a.Lines {
		lr := NoticeLineResponse{Component: l.Component, NatureCode: l.NatureCode, NatureLabel: l.NatureLabel, RateBps: l.RateBps,
			Amount: sharedDomain.Money{Amount: l.Amount, Currency: a.Currency}, Unmapped: l.Unmapped()}
		if l.Base != nil {
			lr.Base = &sharedDomain.Money{Amount: *l.Base, Currency: a.Currency}
		}
		if lr.Unmapped {
			unmapped++
		}
		lines = append(lines, lr)
	}
	status := a.LinesStatus
	if status == "" {
		status = domain.NoticeLinesComplete
	}
	return NoticeResponse{
		ID: a.ID, DossierID: a.DossierID, NoticeNumber: a.NoticeNumber, ArticleNumber: a.ArticleNumber, AccountingPost: a.AccountingPost, LinesStatus: status,
		UnmappedLines: unmapped, Status: a.Status, IssueDate: a.IssueDate, InstalmentTerms: a.InstalmentTerms,
		DueDate: a.DueDate, Lines: lines, Total: sharedDomain.Money{Amount: a.Total(), Currency: a.Currency},
		DocumentURL: a.DocumentURL, Notes: a.Notes, Source: a.Source, Verification: a.Verification, CreatedAt: a.CreatedAt,
	}
}

// noticeComponents lists the lines a notice of the rule set's year may carry, with their pack labels.
func noticeComponents(rs *domain.RuleSet) []NoticeComponentResponse {
	byCode := map[string]domain.RuleCategory{}
	if rs != nil {
		for _, c := range rs.Categories {
			byCode[c.Code] = c
		}
	}
	out := []NoticeComponentResponse{}
	for _, code := range domain.NoticeComponents(rs) {
		c := byCode[code]
		out = append(out, NoticeComponentResponse{Code: code, Label: c.Label, Labels: c.Labels})
	}
	return out
}

// natureCodes lists the nature codes the year's pack knows.
func natureCodes(rs *domain.RuleSet) []NatureCodeResponse {
	out := []NatureCodeResponse{}
	if rs == nil {
		return out
	}
	for _, c := range rs.NatureCodes {
		out = append(out, NatureCodeResponse{Code: c.Code, Label: c.Label, Labels: c.Labels, Component: c.Component})
	}
	return out
}

// ObligationResponse is one instalment.
type ObligationResponse struct {
	ID          sharedDomain.ID      `json:"id"`
	DossierID   sharedDomain.ID      `json:"dossier_id"`
	NoticeID    *sharedDomain.ID     `json:"notice_id,omitempty"`
	Number      int                  `json:"number"`
	Quarter     int                  `json:"quarter,omitempty"`
	DueDate     time.Time            `json:"due_date"`
	Status      string               `json:"status"`
	Amount      sharedDomain.Money   `json:"amount"`
	Paid        sharedDomain.Money   `json:"paid"`
	Outstanding sharedDomain.Money   `json:"outstanding"`
	PaymentDate *time.Time           `json:"payment_date,omitempty"`
	Source      string               `json:"source,omitempty"`
	AssetLabel  string               `json:"asset_label"`
	Taxpayer    DossierPartyResponse `json:"taxpayer"`
	FiscalYear  int                  `json:"fiscal_year"`
	// AccountingPost is the country pack's accounting post the taxpayer pays at; empty for the authority itself.
	AccountingPost string `json:"accounting_post"`
	// Allocated is held by payments to the tax authority not yet sent; Payable is what is left to allocate.
	Allocated sharedDomain.Money `json:"allocated"`
	Payable   sharedDomain.Money `json:"payable"`
	// The owner's tax reserve, its part held by payments not yet sent, and the proposed split of this row (P0.4b).
	ReserveAvailable    sharedDomain.Money `json:"reserve_available"`
	ReserveCommitted    sharedDomain.Money `json:"reserve_committed"`
	ProposedFromReserve sharedDomain.Money `json:"proposed_from_reserve"`
	Shortfall           sharedDomain.Money `json:"shortfall"`
	// CatchUp is what Pay tax pre-fills on this instalment when its asset is behind (P0.4g): the next catch-up amount
	// shared over the asset's instalments, oldest due first. Absent when the asset is on schedule.
	CatchUp *sharedDomain.Money `json:"catch_up,omitempty"`
}

func obligationResponse(o interfaces.ObligationView) ObligationResponse {
	m := func(v int64) sharedDomain.Money { return sharedDomain.Money{Amount: v, Currency: o.Currency} }
	out := o.Amount - o.Paid
	if out < 0 || o.Status == "cancelled" || o.Status == "waived" {
		out = 0
	}
	return ObligationResponse{
		ID: o.ID, DossierID: o.DossierID, NoticeID: o.AssessmentID, Number: o.Number, Quarter: o.Quarter, DueDate: o.DueDate,
		Status: o.Status, Amount: m(o.Amount), Paid: m(o.Paid), Outstanding: m(out), PaymentDate: o.PaymentDate,
		Source: o.Source, AssetLabel: o.AssetLabel,
		Taxpayer:   DossierPartyResponse{OwnerID: o.Taxpayer.OwnerID, Name: o.Taxpayer.Name, Salutation: o.Taxpayer.Salutation},
		FiscalYear: o.FiscalYear, AccountingPost: o.AccountingPost, Allocated: m(o.Allocated), Payable: m(payableOf(out, o.Allocated)),
		ReserveAvailable: m(0), ReserveCommitted: m(0), ProposedFromReserve: m(0), Shortfall: m(0),
	}
}

// DossierDetailResponse is a tax file with its parties, properties, notices and instalments.
type DossierDetailResponse struct {
	DossierResponse
	FiscalYear         int                       `json:"fiscal_year"`
	CountryCode        string                    `json:"country_code"`
	RuleSetID          string                    `json:"rule_set_id"`
	FiscalYearStatus   string                    `json:"fiscal_year_status"`
	CurrentOwnerID     sharedDomain.ID           `json:"current_owner_id"`
	RegisteredTaxpayer sharedDomain.ID           `json:"registered_taxpayer_owner_id"`
	FundingParty       sharedDomain.ID           `json:"funding_party_owner_id"`
	TaxpayerProfileID  *sharedDomain.ID          `json:"taxpayer_profile_id,omitempty"`
	Properties         []DossierPropertyResponse `json:"properties"`
	Notices            []NoticeResponse          `json:"notices"`
	// Components are the lines a notice of this year may carry (the year's taxes, then penalties).
	Components []NoticeComponentResponse `json:"components"`
	// NatureCodes are the authority's notice line codes the year's pack knows (pre-fill the nature and
	// show the component a code maps to).
	NatureCodes []NatureCodeResponse `json:"nature_codes"`
	Obligations []ObligationResponse `json:"obligations"`
	// Credits reduce what remains to pay (a verified renter withholding proof gives one).
	Credits []DossierCreditResponse `json:"credits"`
	// AccountingPost is the post of the file's notice, else the taxpayer profile's (P0.4f).
	AccountingPost string `json:"accounting_post"`
	// Payments are the payments to the tax authority allocated to the file's instalments, newest first (P0.4b).
	Payments []TaxPaymentAllocationResponse `json:"payments"`
	// OutsidePayments are the payments written outside the Payment Center: by the owner, from a DGI account
	// statement, the migration's paid to date (P0.4f).
	OutsidePayments []OutsidePaymentResponse `json:"outside_payments"`
	// OwnerNote is the agency's note for the owner (P0.5a), shown with the reasons a payment is late.
	OwnerNote          string     `json:"owner_note"`
	OwnerNoteUpdatedAt *time.Time `json:"owner_note_updated_at,omitempty"`
	// EstimatedTotal is the amount communicated to the owner before the notice; PreviousYearTotal last year's tax
	// when last year has no tax file; InternalNote the agency's internal note, never shown to the owner (P0.4e).
	EstimatedTotal    *int64 `json:"estimated_total,omitempty"`
	PreviousYearTotal *int64 `json:"previous_year_total,omitempty"`
	InternalNote      string `json:"internal_note"`
	// CatchUp is what to pay at each coming due date to catch up (P0.4g); absent when not computed.
	CatchUp *DossierCatchUpResponse `json:"catch_up,omitempty"`
	// InstalmentTermsOptions are the instalment terms a notice of the year may print (P0.2e, country pack), and
	// DefaultInstalmentTerms the ones the taxpayer's category gives (empty when the category is unknown).
	InstalmentTermsOptions []InstalmentTermsOption `json:"instalment_terms_options"`
	DefaultInstalmentTerms string                  `json:"default_instalment_terms"`
}

// DossierCreditResponse is a credit on the tax file.
type DossierCreditResponse struct {
	ID         sharedDomain.ID    `json:"id"`
	Source     string             `json:"source"`
	SourceID   sharedDomain.ID    `json:"source_id"`
	Amount     sharedDomain.Money `json:"amount"`
	Components []string           `json:"components"`
	// Held: the credit is not applied, because the tax file's notice has no line mapped to its components
	// (recorded by its total, or lines the pack does not map). The agency resolves it.
	Held        bool      `json:"held"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
}

// --- fiscal years ----------------------------------------------------------------------------------

func (s *DossierService) ruleSetForYear(countryCode string, year int) (*domain.RuleSet, error) {
	for _, rs := range s.ruleSets.List(countryCode) {
		if rs.FiscalYear == year {
			rs := rs
			return &rs, nil
		}
	}
	return nil, domain.NewFiscalError(domain.ErrCodeRuleSetNotFound, "no rule set for the fiscal year")
}

func (s *DossierService) fiscalYearResponse(fy domain.FiscalYear, count int64) FiscalYearResponse {
	unverified := true
	if rs, ok := s.ruleSets.Get(fy.CountryCode, fy.RuleSetID); ok {
		unverified = rs.ShowsUnverifiedLabel()
	}
	return FiscalYearResponse{
		ID: fy.ID, CountryCode: fy.CountryCode, FiscalYear: fy.Year, RuleSetID: fy.RuleSetID, Status: fy.Status,
		OpenedAt: fy.OpenedAt, ClosedAt: fy.ClosedAt, DossierCount: count, UnverifiedRates: unverified,
		MissingFiles: []MissingTaxFile{},
	}
}

// OpenFiscalYear opens the fiscal year of the tenant's country with that year's rule set, or refreshes an
// open one: every active tax engagement gets a tax file for its owner (the taxpayer of 1 January) and the
// property's taxable asset. A missing taxpayer profile is created (classification pre-filled from the
// owner) and a property without an asset gets a parcel named after it. What the same taxpayer still owed
// on the asset at the end of the previous year is carried forward. Opening again adds only what is missing.
func (s *DossierService) OpenFiscalYear(ctx context.Context, tenantID sharedDomain.ID, countryCode string, year int, userID sharedDomain.ID) (*OpenFiscalYearResponse, error) {
	countryCode = strings.ToUpper(strings.TrimSpace(countryCode))
	if countryCode == "" {
		return nil, domain.NewFiscalError(domain.ErrCodeCountryUnknown, "tenant country is not set")
	}
	rs, err := s.ruleSetForYear(countryCode, year)
	if err != nil {
		return nil, err
	}
	// Tax files are in the country's currency, from its pack; there is no fallback.
	currency, ok := s.currencyOf(countryCode)
	if !ok {
		return nil, domain.NewFiscalError(domain.ErrCodeCountryCurrencyUnknown, "the country pack has no currency")
	}
	fy, err := s.repo.GetFiscalYear(ctx, tenantID, countryCode, year)
	if err != nil {
		return nil, err
	}
	isNew := fy == nil
	if isNew {
		if fy, err = domain.NewFiscalYear(tenantID, countryCode, year, rs.ID, userID); err != nil {
			return nil, err
		}
	} else if fy.Status == domain.FiscalYearClosed {
		return nil, domain.NewFiscalError(domain.ErrCodeFiscalYearClosed, "the fiscal year is closed")
	}
	mandates, err := s.repo.ListTaxMandates(ctx, tenantID, countryCode, year)
	if err != nil {
		return nil, err
	}
	res := &OpenFiscalYearResponse{Created: isNew, Skipped: []OpenFiscalYearSkip{}}
	assetByProperty := map[sharedDomain.ID]sharedDomain.ID{}
	profileByOwner := map[sharedDomain.ID]sharedDomain.ID{}
	var dossiers []*domain.AnnualDossier
	for _, m := range mandates {
		skip := func(code string) {
			res.Skipped = append(res.Skipped, OpenFiscalYearSkip{EngagementID: m.EngagementID, PropertyID: m.PropertyID, OwnerID: m.OwnerID, Reason: code})
		}
		profileID, ok := profileByOwner[m.OwnerID]
		if !ok && m.TaxpayerProfileID != nil {
			profileID, ok = *m.TaxpayerProfileID, true
		}
		if !ok {
			if s.profiles == nil {
				skip(domain.ErrCodeDossierTaxpayerRequired)
				continue
			}
			id, perr := s.profiles.EnsureTaxpayerProfile(ctx, tenantID, m.OwnerID, countryCode, userID)
			if perr != nil {
				skip(domain.ErrCodeDossierTaxpayerRequired)
				continue
			}
			profileID = id
			res.ProfilesCreated++
		}
		profileByOwner[m.OwnerID] = profileID

		assetID, ok := assetByProperty[m.PropertyID]
		if !ok && m.TaxableAssetID != nil {
			assetID, ok = *m.TaxableAssetID, true
		}
		if !ok {
			id, aerr := s.createParcel(ctx, tenantID, m, userID)
			if aerr != nil {
				skip(domain.ErrCodeAssetNotFound)
				continue
			}
			assetID = id
			res.AssetsCreated++
		}
		assetByProperty[m.PropertyID] = assetID

		engagement := m.EngagementID
		d, derr := domain.NewAnnualDossier(tenantID, fy.ID, assetID, m.OwnerID, &profileID, &engagement, currency, 0,
			domain.DossierOriginFiscalYearOpen, userID)
		if derr != nil {
			skip(fiscalErrorCode(derr))
			continue
		}
		dossiers = append(dossiers, d)
	}
	created, err := s.repo.SaveYearDossiers(ctx, fy, isNew, dossiers)
	if err != nil {
		return nil, err
	}
	res.DossiersCreated = created
	years, err := s.repo.ListFiscalYears(ctx, tenantID, countryCode)
	if err != nil {
		return nil, err
	}
	var count int64
	for _, y := range years {
		if y.ID == fy.ID {
			count = y.DossierCount
		}
	}
	res.FiscalYear = s.fiscalYearResponse(*fy, count)
	return res, nil
}

func (s *DossierService) createParcel(ctx context.Context, tenantID sharedDomain.ID, m interfaces.TaxMandate, userID sharedDomain.ID) (sharedDomain.ID, error) {
	label := strings.TrimSpace(m.PropertyLabel)
	if label == "" {
		label = m.PropertyID.String()
	}
	asset, err := domain.NewTaxableAsset(tenantID, domain.TaxableAssetKindParcel, label, "", userID)
	if err != nil {
		return sharedDomain.ID{}, err
	}
	if err := s.assets.Create(ctx, asset); err != nil {
		return sharedDomain.ID{}, err
	}
	link, err := domain.NewTaxableAssetProperty(tenantID, asset.ID, m.PropertyID, nil, userID)
	if err != nil {
		return sharedDomain.ID{}, err
	}
	if err := s.assets.AddProperty(ctx, link); err != nil {
		return sharedDomain.ID{}, err
	}
	return asset.ID, nil
}

func fiscalErrorCode(err error) string {
	if fe, ok := err.(*domain.FiscalError); ok {
		return fe.Code
	}
	return "tax.internal_error"
}

// addCoverage fills the eligible properties of an open year and those still without a tax file. An owner with
// several engagements on the same property counts once.
func (s *DossierService) addCoverage(ctx context.Context, tenantID sharedDomain.ID, r *FiscalYearResponse) error {
	rows, err := s.repo.ListYearFileCoverage(ctx, tenantID, r.ID, r.FiscalYear)
	if err != nil {
		return err
	}
	seen := map[string]bool{}
	for _, c := range rows {
		key := c.OwnerID.String() + "/" + c.PropertyID.String()
		if seen[key] {
			continue
		}
		seen[key] = true
		r.EligibleProperties++
		if !c.HasFile {
			r.MissingFiles = append(r.MissingFiles, MissingTaxFile{
				PropertyID: c.PropertyID, PropertyName: c.PropertyLabel, PropertyCode: c.PropertyCode,
				Owner: DossierPartyResponse{OwnerID: c.OwnerID, Name: c.OwnerName, Salutation: c.OwnerSalutation},
			})
		}
	}
	return nil
}

// ListFiscalYears returns the country's fiscal years, newest first.
func (s *DossierService) ListFiscalYears(ctx context.Context, tenantID sharedDomain.ID, countryCode string) ([]FiscalYearResponse, error) {
	if countryCode == "" {
		return nil, domain.NewFiscalError(domain.ErrCodeCountryUnknown, "tenant country is not set")
	}
	years, err := s.repo.ListFiscalYears(ctx, tenantID, strings.ToUpper(countryCode))
	if err != nil {
		return nil, err
	}
	out := make([]FiscalYearResponse, 0, len(years))
	for _, y := range years {
		r := s.fiscalYearResponse(y.FiscalYear, y.DossierCount)
		if y.FiscalYear.Status != domain.FiscalYearClosed {
			if err := s.addCoverage(ctx, tenantID, &r); err != nil {
				return nil, err
			}
		}
		out = append(out, r)
	}
	return out, nil
}

// --- tax files -------------------------------------------------------------------------------------

// DossierListQuery filters the tax files of a fiscal year.
type DossierListQuery struct {
	FiscalYear  int
	Status      string
	OwnerID     *sharedDomain.ID
	NoticeState string
	Search      string
	Offset      int
	Limit       int
}

func dossierResponse(d interfaces.DossierSummary) DossierResponse {
	var prop *DossierPropertyResponse
	if d.PropertyTitle != "" || d.PropertyCode != "" {
		prop = &DossierPropertyResponse{Title: d.PropertyTitle, Code: d.PropertyCode}
	}
	return DossierResponse{
		ID: d.ID, FiscalYearID: d.FiscalYearID,
		Asset:        DossierAssetResponse{ID: d.TaxableAssetID, Label: d.AssetLabel, AuthorityReference: d.AssetAuthorityReference},
		Property:     prop,
		Taxpayer:     DossierPartyResponse{OwnerID: d.Taxpayer.OwnerID, Name: d.Taxpayer.Name, Salutation: d.Taxpayer.Salutation, Code: d.Taxpayer.Code},
		TaxpayerType: d.TaxpayerType, EngagementID: d.EngagementID, Status: d.Status, MutationStatus: d.MutationStatus,
		Origin: d.Origin, Currency: d.Currency, Totals: totalsResponse(d.Totals, d.Currency), CreatedAt: d.CreatedAt,
	}
}

// ListDossiers returns a page of the tax files of a fiscal year (none when the year is not open).
func (s *DossierService) ListDossiers(ctx context.Context, tenantID sharedDomain.ID, countryCode string, q DossierListQuery) ([]DossierResponse, int64, error) {
	if countryCode == "" {
		return nil, 0, domain.NewFiscalError(domain.ErrCodeCountryUnknown, "tenant country is not set")
	}
	fy, err := s.repo.GetFiscalYear(ctx, tenantID, strings.ToUpper(countryCode), q.FiscalYear)
	if err != nil {
		return nil, 0, err
	}
	if fy == nil {
		return []DossierResponse{}, 0, nil
	}
	rows, total, err := s.repo.ListDossiers(ctx, tenantID, interfaces.DossierFilter{
		FiscalYearID: fy.ID, Status: q.Status, OwnerID: q.OwnerID, NoticeState: q.NoticeState,
		Search: strings.TrimSpace(q.Search), Offset: q.Offset, Limit: q.Limit,
	})
	if err != nil {
		return nil, 0, err
	}
	out := make([]DossierResponse, 0, len(rows))
	for _, r := range rows {
		out = append(out, dossierResponse(r))
	}
	return out, total, nil
}

// GetDossier returns a tax file with its notices and instalments.
func (s *DossierService) GetDossier(ctx context.Context, tenantID, id sharedDomain.ID) (*DossierDetailResponse, error) {
	d, err := s.repo.GetDossier(ctx, tenantID, id)
	if err != nil {
		return nil, err
	}
	if d == nil {
		return nil, domain.NewFiscalError(domain.ErrCodeDossierNotFound, "tax file not found")
	}
	out := detailResponse(d)
	rs, _ := s.ruleSets.Get(d.CountryCode, d.RuleSetID)
	out.Components = noticeComponents(rs)
	out.NatureCodes = natureCodes(rs)
	out.InstalmentTermsOptions = instalmentTermsOptions(rs)
	out.DefaultInstalmentTerms = defaultInstalmentTerms(rs, d.TaxpayerType)
	if err := s.addPaymentFunding(ctx, tenantID, d.CountryCode, out.Obligations); err != nil {
		return nil, err
	}
	if s.catchUp != nil {
		res, err := s.catchUp.ForDossiers(ctx, tenantID, []sharedDomain.ID{id})
		if err != nil {
			return nil, err
		}
		if r, ok := res[id]; ok {
			out.CatchUp = &DossierCatchUpResponse{CatchUpSchedule: r.Schedule, ArrearsTotal: r.Arrears, ArrearsCovered: r.ArrearsCovered, Currency: d.Dossier.Currency}
			// The arrears carried in are read live: a payment towards past years lowers them.
			out.Totals.Outstanding.Amount += r.Arrears - out.Totals.CarriedForward.Amount
			out.Totals.CarriedForward.Amount = r.Arrears
		}
	}
	if s.allocations != nil {
		payments, err := listAllocationResponses(ctx, s.allocations, tenantID, id)
		if err != nil {
			return nil, err
		}
		out.Payments = payments
	}
	if s.payments != nil {
		outside, err := s.payments.ListForDossier(ctx, tenantID, id)
		if err != nil {
			return nil, err
		}
		out.OutsidePayments = outside
	}
	return out, nil
}

// MaxOwnerNoteLength bounds the note for the owner on a tax file.
const MaxOwnerNoteLength = 2000

// SetOwnerNote sets the agency's note for the owner on a tax file (empty clears it).
func (s *DossierService) SetOwnerNote(ctx context.Context, tenantID, id sharedDomain.ID, note string, userID sharedDomain.ID) (*DossierDetailResponse, error) {
	note = strings.TrimSpace(note)
	if len([]rune(note)) > MaxOwnerNoteLength {
		return nil, domain.NewFiscalError(domain.ErrCodeOwnerNoteTooLong, "the note is too long")
	}
	if err := s.repo.SetOwnerNote(ctx, tenantID, id, note, userID, time.Now().UTC()); err != nil {
		return nil, err
	}
	return s.GetDossier(ctx, tenantID, id)
}

// creditHeld reports whether a credit cannot be applied to the tax file: it reduces given components and
// the file has a notice, but no line of its notices not cancelled is mapped to one of them (a notice
// recorded by its total, or lines the pack does not map). A credit is never moved onto another tax.
func creditHeld(c domain.TaxCredit, notices []*domain.Assessment) bool {
	if len(c.Components) == 0 {
		return false
	}
	active := false
	for _, a := range notices {
		if a.Status == domain.AssessmentStatusCancelled {
			continue
		}
		active = true
		if a.HasComponent(c.Components) {
			return false
		}
	}
	return active
}

func detailResponse(d *interfaces.DossierDetail) *DossierDetailResponse {
	totals := interfaces.DossierTotals{CarriedForward: d.Dossier.CarriedForwardArrears}
	for _, c := range d.Credits {
		if creditHeld(c, d.Assessments) {
			totals.CreditsHeld += c.Amount
		} else {
			totals.Credits += c.Amount
		}
	}
	for _, a := range d.Assessments {
		if a.Status != domain.AssessmentStatusCancelled {
			totals.Assessed += a.Total()
			totals.NoticeCount++
			if a.LinesToComplete() {
				totals.LinesToComplete++
			}
		}
	}
	for _, o := range d.Obligations {
		if o.Status == "cancelled" || o.Status == "waived" {
			continue
		}
		totals.Obligations += o.Amount
		totals.Paid += o.Paid
		if o.Status == "overdue" {
			totals.OverdueCount++
		}
		if o.Status != "paid" && (totals.NextDueDate == nil || o.DueDate.Before(*totals.NextDueDate)) {
			due := o.DueDate
			totals.NextDueDate = &due
		}
	}
	summary := interfaces.DossierSummary{
		ID: d.Dossier.ID, FiscalYearID: d.Dossier.FiscalYearID, TaxableAssetID: d.Dossier.TaxableAssetID,
		AssetLabel: d.AssetLabel, AssetAuthorityReference: d.AssetAuthorityRef, Taxpayer: d.Taxpayer, TaxpayerType: d.TaxpayerType,
		EngagementID: d.Dossier.EngagementID, Status: string(d.Dossier.Status), MutationStatus: string(d.Dossier.MutationStatus),
		Origin: string(d.Dossier.Origin), Currency: d.Dossier.Currency, Totals: totals, CreatedAt: d.Dossier.CreatedAt,
	}
	if len(d.Properties) > 0 {
		summary.PropertyTitle, summary.PropertyCode = d.Properties[0].Title, d.Properties[0].Code
	}
	out := &DossierDetailResponse{
		DossierResponse: dossierResponse(summary), FiscalYear: d.FiscalYear, CountryCode: d.CountryCode, RuleSetID: d.RuleSetID,
		FiscalYearStatus: d.FiscalYearStatus, CurrentOwnerID: d.Dossier.CurrentOwnerID, RegisteredTaxpayer: d.Dossier.RegisteredTaxpayerOwnerID,
		FundingParty: d.Dossier.FundingPartyOwnerID, TaxpayerProfileID: d.Dossier.TaxpayerProfileID,
		Properties: []DossierPropertyResponse{}, Notices: []NoticeResponse{}, Obligations: []ObligationResponse{},
		Components: []NoticeComponentResponse{}, NatureCodes: []NatureCodeResponse{}, Credits: []DossierCreditResponse{},
		Payments: []TaxPaymentAllocationResponse{}, OutsidePayments: []OutsidePaymentResponse{}, AccountingPost: d.ProfileAccountingPost,
		OwnerNote: d.OwnerNote, OwnerNoteUpdatedAt: d.OwnerNoteUpdatedAt,
		EstimatedTotal: d.EstimatedTotal, PreviousYearTotal: d.PreviousYearTotal, InternalNote: d.InternalNote,
	}
	if n := activeNotice(d); n != nil && n.AccountingPost != "" {
		out.AccountingPost = n.AccountingPost
	}
	for _, c := range d.Credits {
		comps := c.Components
		if comps == nil {
			comps = []string{}
		}
		out.Credits = append(out.Credits, DossierCreditResponse{ID: c.ID, Source: c.Source, SourceID: c.SourceID,
			Amount: sharedDomain.Money{Amount: c.Amount, Currency: c.Currency}, Components: comps, Held: creditHeld(c, d.Assessments),
			Description: c.Description, CreatedAt: c.CreatedAt})
	}
	out.Asset.Kind = d.AssetKind
	for _, p := range d.Properties {
		out.Properties = append(out.Properties, DossierPropertyResponse{ID: p.ID, Title: p.Title, Code: p.Code})
	}
	for _, a := range d.Assessments {
		out.Notices = append(out.Notices, noticeResponse(a))
	}
	for _, o := range d.Obligations {
		out.Obligations = append(out.Obligations, obligationResponse(o))
	}
	return out
}

// --- DGI notices -----------------------------------------------------------------------------------

// RecordNoticeRequest records a DGI notice on a tax file, as printed: one line per nature code. Amounts
// are in minor units of the currency (the tax file's currency when empty). A notice recorded by its total
// alone (total_only, during migration) has total and no lines, and is flagged until its lines are entered.
type RecordNoticeRequest struct {
	DossierID    sharedDomain.ID `json:"dossier_id" validate:"required"`
	NoticeNumber string          `json:"notice_number" validate:"required,max=100"`
	// ArticleNumber is the key the authority prints (spaces are removed; digits only).
	ArticleNumber string            `json:"article_number" validate:"omitempty,max=40"`
	IssueDate     time.Time         `json:"issue_date" validate:"required"`
	DueDate       *time.Time        `json:"due_date,omitempty"`
	Lines         []NoticeLineInput `json:"lines" validate:"max=50,dive"`
	// AccountingPost is the post the notice is paid at; the taxpayer profile's post when empty.
	AccountingPost string `json:"accounting_post" validate:"omitempty,max=64"`
	// InstalmentTerms are the instalment terms printed on the notice (P0.2e), one of the tax file's
	// instalment_terms_options; the taxpayer's category's when empty.
	InstalmentTerms string `json:"instalment_terms" validate:"omitempty,max=40"`
	// TotalOnly records the notice by its total alone; Total is then required. Otherwise Total, when given,
	// must equal the sum of the lines.
	TotalOnly   bool   `json:"total_only"`
	Total       int64  `json:"total" validate:"gte=0"`
	Currency    string `json:"currency" validate:"omitempty,len=3"`
	DocumentURL string `json:"document_url" validate:"omitempty,max=2000"`
	Notes       string `json:"notes" validate:"omitempty,max=2000"`
}

// NoticeLineInput is one line of a notice. A line as printed has nature_code and nature_label (the label
// defaults to the pack's for a code it knows), and optionally base and rate_bps; its component comes from
// the pack's mapping of the code unless component is given. A line without a nature code names its
// component (a tax of the year's rule set, see components on the tax file, or penalties). Amounts in minor
// units.
type NoticeLineInput struct {
	NatureCode  string `json:"nature_code" validate:"omitempty,max=10"`
	NatureLabel string `json:"nature_label" validate:"omitempty,max=200"`
	Base        *int64 `json:"base,omitempty" validate:"omitempty,gte=0"`
	RateBps     *int   `json:"rate_bps,omitempty" validate:"omitempty,gte=0,lte=100000"`
	Component   string `json:"component" validate:"omitempty,max=40"`
	Amount      int64  `json:"amount" validate:"gte=0"`
}

// CompleteNoticeLinesRequest enters the lines of a notice recorded by its total.
type CompleteNoticeLinesRequest struct {
	Lines         []NoticeLineInput
	ArticleNumber string
}

// noticeLines maps request lines through the year's rules: a given component must be a component of the
// year; a nature code takes the component the pack maps it to (none when the pack does not know it or maps
// it to no component of the year: the line is kept and flagged) and, when no label is given, the label the
// pack has for it.
func noticeLines(rs *domain.RuleSet, in []NoticeLineInput) ([]domain.AssessmentLine, error) {
	allowed := map[string]bool{}
	for _, c := range domain.NoticeComponents(rs) {
		allowed[c] = true
	}
	out := make([]domain.AssessmentLine, 0, len(in))
	for _, l := range in {
		code := strings.ToLower(strings.TrimSpace(l.Component))
		nature := domain.NormalizeNatureCode(l.NatureCode)
		label := strings.TrimSpace(l.NatureLabel)
		if code != "" && !allowed[code] {
			return nil, domain.NewFiscalError(domain.ErrCodeUnknownComponent, "the year's rules have no such tax")
		}
		if nature != "" {
			if known, ok := rs.NatureCodeLookup(nature); ok {
				if code == "" && allowed[known.Component] {
					code = known.Component
				}
				if label == "" {
					label = known.Label
				}
			}
		}
		out = append(out, domain.AssessmentLine{Component: code, NatureCode: nature, NatureLabel: label, Base: l.Base, RateBps: l.RateBps, Amount: l.Amount})
	}
	return out, nil
}

// RecordNoticeResponse is the recorded notice, the instalments it created and any warning codes (for
// example tax.obligations.taxpayer_type_required when the taxpayer type is unknown, so no instalments
// could be scheduled).
type RecordNoticeResponse struct {
	Notice      NoticeResponse       `json:"notice"`
	Obligations []ObligationResponse `json:"obligations"`
	Warnings    []string             `json:"warnings"`
}

// RecordNotice records a DGI notice on an open tax file and creates its instalments from the country
// calendar of the tax file's year: four for an individual, two for an individual enterprise or a legal
// entity. A tax file holds one notice at a time; a correction cancels the notice and records a new one.
func (s *DossierService) RecordNotice(ctx context.Context, tenantID sharedDomain.ID, req RecordNoticeRequest, userID sharedDomain.ID) (*RecordNoticeResponse, error) {
	d, err := s.repo.GetDossier(ctx, tenantID, req.DossierID)
	if err != nil {
		return nil, err
	}
	if d == nil {
		return nil, domain.NewFiscalError(domain.ErrCodeDossierNotFound, "tax file not found")
	}
	if d.Dossier.Status == domain.DossierClosed || d.FiscalYearStatus == string(domain.FiscalYearClosed) {
		return nil, domain.NewFiscalError(domain.ErrCodeDossierClosed, "the tax file is closed")
	}
	if d.Dossier.TaxpayerProfileID == nil {
		return nil, domain.NewFiscalError(domain.ErrCodeDossierTaxpayerRequired, "the tax file has no taxpayer profile")
	}
	active, err := s.repo.CountActiveAssessments(ctx, tenantID, d.Dossier.ID)
	if err != nil {
		return nil, err
	}
	if active > 0 {
		return nil, domain.NewFiscalError(domain.ErrCodeAssessmentExists, "the tax file already has a notice")
	}
	currency := req.Currency
	if currency == "" {
		currency = d.Dossier.Currency
	}
	rs, _ := s.ruleSets.Get(d.CountryCode, d.RuleSetID)
	lines, err := noticeLines(rs, req.Lines)
	if err != nil {
		return nil, err
	}
	if !req.TotalOnly && len(lines) == 0 {
		return nil, domain.NewFiscalError(domain.ErrCodeInvalidAmount, "a notice needs its lines or its total")
	}
	post := req.AccountingPost
	if strings.TrimSpace(post) == "" {
		post = d.ProfileAccountingPost
	}
	a, err := domain.NewNotice(domain.NoticeInput{
		TenantID: tenantID, DossierID: d.Dossier.ID, ProfileID: *d.Dossier.TaxpayerProfileID, NoticeNumber: req.NoticeNumber,
		ArticleNumber: req.ArticleNumber, AccountingPost: post, IssueDate: req.IssueDate, DueDate: req.DueDate, Lines: lines, TotalOnly: req.TotalOnly,
		Total: req.Total, Currency: currency, DocumentURL: req.DocumentURL, Notes: req.Notes, Source: domain.AssessmentSourceManual,
		CreatedBy: userID,
	})
	if err != nil {
		return nil, err
	}
	warnings := []string{}
	var schedule []domain.ObligationLine
	// The instalment terms printed on the notice (P0.2e), else the taxpayer's category's (country pack).
	terms := strings.TrimSpace(req.InstalmentTerms)
	if terms == "" {
		terms = defaultInstalmentTerms(rs, d.TaxpayerType)
	}
	var split domain.InstalmentSplit
	ok := false
	if rs != nil && terms != "" {
		if split, ok = rs.Calendar.InstalmentSplitFor(terms); !ok {
			return nil, domain.NewFiscalError(domain.ErrCodeInvalidInstalmentTerms, "the year's rules have no such instalment terms")
		}
		a.InstalmentTerms = terms
	}
	if ok {
		if schedule, err = domain.ScheduleObligations(a.Total(), split); err != nil {
			return nil, err
		}
	} else {
		warnings = append(warnings, domain.ErrCodeObligationsNeedTaxpayer)
	}
	if err := s.repo.RecordAssessment(ctx, a, d.FiscalYear, schedule); err != nil {
		return nil, err
	}
	// Property tax already paid through owner expenses linked to the file pays the new instalments (P0.4e).
	if len(schedule) > 0 && s.expenseLinks != nil {
		if err := s.expenseLinks.ApplyPending(ctx, tenantID, d.Dossier.ID, userID); err != nil {
			warnings = append(warnings, domain.ErrCodeExpenseLinksNotApplied)
		}
	}
	res := &RecordNoticeResponse{Notice: noticeResponse(a), Obligations: []ObligationResponse{}, Warnings: warnings}
	if len(schedule) > 0 {
		obligations, _, err := s.repo.ListObligations(ctx, tenantID, interfaces.ObligationFilter{DossierID: &d.Dossier.ID, Limit: 100})
		if err != nil {
			return nil, err
		}
		for _, o := range obligations {
			if o.AssessmentID != nil && *o.AssessmentID == a.ID {
				res.Obligations = append(res.Obligations, obligationResponse(o))
			}
		}
	}
	return res, nil
}

// CancelNotice cancels a DGI notice and its unpaid instalments; paid instalments stay. It returns how many
// instalments were cancelled.
func (s *DossierService) CancelNotice(ctx context.Context, tenantID, id, userID sharedDomain.ID) (int, error) {
	a, err := s.repo.GetAssessment(ctx, tenantID, id)
	if err != nil {
		return 0, err
	}
	if a == nil {
		return 0, domain.NewFiscalError(domain.ErrCodeAssessmentNotFound, "notice not found")
	}
	return s.repo.CancelAssessment(ctx, tenantID, id, userID)
}

// CompleteNoticeLines enters the lines of a notice recorded by its total alone. The lines must add up to
// the recorded total (tax.assessment.total_mismatch otherwise): the instalments were created from that total,
// so a different total is a correction made by cancelling the notice and recording it again. The
// instalments are unchanged.
func (s *DossierService) CompleteNoticeLines(ctx context.Context, tenantID, id sharedDomain.ID, req CompleteNoticeLinesRequest, userID sharedDomain.ID) (*NoticeResponse, error) {
	a, err := s.repo.GetAssessment(ctx, tenantID, id)
	if err != nil {
		return nil, err
	}
	if a == nil {
		return nil, domain.NewFiscalError(domain.ErrCodeAssessmentNotFound, "notice not found")
	}
	d, err := s.repo.GetDossier(ctx, tenantID, a.DossierID)
	if err != nil {
		return nil, err
	}
	if d == nil {
		return nil, domain.NewFiscalError(domain.ErrCodeDossierNotFound, "tax file not found")
	}
	if d.Dossier.Status == domain.DossierClosed || d.FiscalYearStatus == string(domain.FiscalYearClosed) {
		return nil, domain.NewFiscalError(domain.ErrCodeDossierClosed, "the tax file is closed")
	}
	rs, _ := s.ruleSets.Get(d.CountryCode, d.RuleSetID)
	lines, err := noticeLines(rs, req.Lines)
	if err != nil {
		return nil, err
	}
	if err := a.CompleteLines(lines, req.ArticleNumber); err != nil {
		return nil, err
	}
	if err := s.repo.CompleteAssessmentLines(ctx, a, userID); err != nil {
		return nil, err
	}
	r := noticeResponse(a)
	return &r, nil
}

// SetNoticeAccountingPost sets the accounting post of a notice (the post belongs to the notice). An empty post
// clears it: the tax file then reads the taxpayer profile's. Returns the notice.
func (s *DossierService) SetNoticeAccountingPost(ctx context.Context, tenantID, id sharedDomain.ID, post string, userID sharedDomain.ID) (*NoticeResponse, error) {
	post = domain.NormalizeAccountingPost(post)
	if len(post) > 64 {
		return nil, domain.NewFiscalError(domain.ErrCodeInvalidAccountingPost, "the accounting post is too long")
	}
	ok, err := s.repo.SetNoticeAccountingPost(ctx, tenantID, id, post, userID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, domain.NewFiscalError(domain.ErrCodeAssessmentNotFound, "notice not found or cancelled")
	}
	return s.GetNotice(ctx, tenantID, id)
}

// GetNotice returns a DGI notice.
func (s *DossierService) GetNotice(ctx context.Context, tenantID, id sharedDomain.ID) (*NoticeResponse, error) {
	a, err := s.repo.GetAssessment(ctx, tenantID, id)
	if err != nil {
		return nil, err
	}
	if a == nil {
		return nil, domain.NewFiscalError(domain.ErrCodeAssessmentNotFound, "notice not found")
	}
	r := noticeResponse(a)
	return &r, nil
}

// --- payments outside the Payment Center (P0.4f) ----------------------------------------------------

// WithPaymentRecords wires the payments outside the Payment Center. Without it the tax file lists none and the
// record and cancel actions answer with tax.payment.unavailable.
func (s *DossierService) WithPaymentRecords(p *TaxPaymentRecordService) *DossierService {
	s.payments = p
	return s
}

func (s *DossierService) paymentRecords() (*TaxPaymentRecordService, error) {
	if s.payments == nil {
		return nil, domain.NewFiscalError(domain.ErrCodePaymentUnavailable, "payments outside the Payment Center are not available")
	}
	return s.payments, nil
}

// RecordOwnerPayment records a payment the owner made directly on a tax file.
func (s *DossierService) RecordOwnerPayment(ctx context.Context, tenantID, dossierID sharedDomain.ID, req RecordOwnerPaymentRequest, userID sharedDomain.ID) (*RecordedPaymentResponse, error) {
	p, err := s.paymentRecords()
	if err != nil {
		return nil, err
	}
	return p.RecordOwnerPayment(ctx, tenantID, dossierID, req, userID)
}

// RecordPaidToDate records the paid to date of the migration on a tax file.
func (s *DossierService) RecordPaidToDate(ctx context.Context, tenantID, dossierID sharedDomain.ID, req RecordPaidToDateRequest, userID sharedDomain.ID) (*RecordedPaymentResponse, error) {
	p, err := s.paymentRecords()
	if err != nil {
		return nil, err
	}
	return p.RecordPaidToDate(ctx, tenantID, dossierID, req, userID)
}

// CancelPayment cancels a payment by the owner.
func (s *DossierService) CancelPayment(ctx context.Context, tenantID, dossierID, paymentID, userID sharedDomain.ID) error {
	p, err := s.paymentRecords()
	if err != nil {
		return err
	}
	return p.CancelPayment(ctx, tenantID, dossierID, paymentID, userID)
}

// --- instalments -----------------------------------------------------------------------------------

// ObligationListQuery filters instalments: a fiscal year of the tenant's country or one tax file.
type ObligationListQuery struct {
	FiscalYear int
	DossierID  *sharedDomain.ID
	Status     string
	DueBefore  *time.Time
	OwnerID    *sharedDomain.ID
	// AccountingPost keeps the instalments paid at that post; Payable those still to pay, of every fiscal year,
	// past years first (P0.4b).
	AccountingPost string
	Payable        bool
	Offset         int
	Limit          int
}

// ListObligations returns a page of instalments, earliest due first.
func (s *DossierService) ListObligations(ctx context.Context, tenantID sharedDomain.ID, countryCode string, q ObligationListQuery) ([]ObligationResponse, int64, error) {
	filter := interfaces.ObligationFilter{DossierID: q.DossierID, Status: q.Status, DueBefore: q.DueBefore, OwnerID: q.OwnerID,
		AccountingPost: q.AccountingPost, Payable: q.Payable, Offset: q.Offset, Limit: q.Limit}
	if q.DossierID == nil && !q.Payable {
		if countryCode == "" {
			return nil, 0, domain.NewFiscalError(domain.ErrCodeCountryUnknown, "tenant country is not set")
		}
		fy, err := s.repo.GetFiscalYear(ctx, tenantID, strings.ToUpper(countryCode), q.FiscalYear)
		if err != nil {
			return nil, 0, err
		}
		if fy == nil {
			return []ObligationResponse{}, 0, nil
		}
		filter.FiscalYearID = &fy.ID
	}
	rows, total, err := s.repo.ListObligations(ctx, tenantID, filter)
	if err != nil {
		return nil, 0, err
	}
	out := make([]ObligationResponse, 0, len(rows))
	for _, r := range rows {
		out = append(out, obligationResponse(r))
	}
	if err := s.addPaymentFunding(ctx, tenantID, countryCode, out); err != nil {
		return nil, 0, err
	}
	if q.Payable && s.catchUp != nil {
		payable := make([]PayableInstalment, 0, len(rows))
		for i, r := range rows {
			payable = append(payable, PayableInstalment{InstalmentID: r.ID, DossierID: r.DossierID, OwnerID: r.Taxpayer.OwnerID, AssetID: r.TaxableAssetID,
				DueDate: r.DueDate, Payable: out[i].Payable.Amount})
		}
		prefill, err := s.catchUp.Prefill(ctx, tenantID, payable)
		if err != nil {
			return nil, 0, err
		}
		for i := range out {
			if amount, ok := prefill[out[i].ID]; ok {
				out[i].CatchUp = &sharedDomain.Money{Amount: amount, Currency: out[i].Amount.Currency}
			}
		}
	}
	return out, total, nil
}
