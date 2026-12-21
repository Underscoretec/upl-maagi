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
	Outstanding    sharedDomain.Money `json:"outstanding"`
	NoticeCount    int64              `json:"notice_count"`
	OverdueCount   int64              `json:"overdue_count"`
	NextDueDate    *time.Time         `json:"next_due_date,omitempty"`
}

func totalsResponse(t interfaces.DossierTotals, currency string) DossierTotalsResponse {
	m := func(v int64) sharedDomain.Money { return sharedDomain.Money{Amount: v, Currency: currency} }
	return DossierTotalsResponse{
		Assessed: m(t.Assessed), Obligations: m(t.Obligations), Paid: m(t.Paid), CarriedForward: m(t.CarriedForward), Credits: m(t.Credits),
		Outstanding: m(t.Outstanding()), NoticeCount: t.NoticeCount, OverdueCount: t.OverdueCount, NextDueDate: t.NextDueDate,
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
	ID           sharedDomain.ID               `json:"id"`
	DossierID    sharedDomain.ID               `json:"dossier_id"`
	NoticeNumber string                        `json:"notice_number"`
	Status       string                        `json:"status"`
	IssueDate    time.Time                     `json:"issue_date"`
	DueDate      *time.Time                    `json:"due_date,omitempty"`
	Lines        []NoticeLineResponse          `json:"lines"`
	Total        sharedDomain.Money            `json:"total"`
	DocumentURL  string                        `json:"document_url,omitempty"`
	Notes        string                        `json:"notes,omitempty"`
	Source       domain.AssessmentSource       `json:"source"`
	Verification domain.AssessmentVerification `json:"verification"`
	CreatedAt    time.Time                     `json:"created_at"`
}

// NoticeLineResponse is one amount of a notice: a tax of the year (its rule set category) or penalties.
type NoticeLineResponse struct {
	Component string             `json:"component"`
	Amount    sharedDomain.Money `json:"amount"`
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
	for _, l := range a.Lines {
		lines = append(lines, NoticeLineResponse{Component: l.Component, Amount: sharedDomain.Money{Amount: l.Amount, Currency: a.Currency}})
	}
	return NoticeResponse{
		ID: a.ID, DossierID: a.DossierID, NoticeNumber: a.NoticeNumber, Status: a.Status, IssueDate: a.IssueDate,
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
		Taxpayer: DossierPartyResponse{OwnerID: o.Taxpayer.OwnerID, Name: o.Taxpayer.Name, Salutation: o.Taxpayer.Salutation},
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
	Components  []NoticeComponentResponse `json:"components"`
	Obligations []ObligationResponse      `json:"obligations"`
	// Credits reduce what remains to pay (a verified renter withholding proof gives one).
	Credits []DossierCreditResponse `json:"credits"`
}

// DossierCreditResponse is a credit on the tax file.
type DossierCreditResponse struct {
	ID          sharedDomain.ID    `json:"id"`
	Source      string             `json:"source"`
	SourceID    sharedDomain.ID    `json:"source_id"`
	Amount      sharedDomain.Money `json:"amount"`
	Components  []string           `json:"components"`
	Description string             `json:"description"`
	CreatedAt   time.Time          `json:"created_at"`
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
		out = append(out, s.fiscalYearResponse(y.FiscalYear, y.DossierCount))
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
	return out, nil
}

func detailResponse(d *interfaces.DossierDetail) *DossierDetailResponse {
	totals := interfaces.DossierTotals{CarriedForward: d.Dossier.CarriedForwardArrears}
	for _, c := range d.Credits {
		totals.Credits += c.Amount
	}
	for _, a := range d.Assessments {
		if a.Status != domain.AssessmentStatusCancelled {
			totals.Assessed += a.Total()
			totals.NoticeCount++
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
		Components: []NoticeComponentResponse{}, Credits: []DossierCreditResponse{},
	}
	for _, c := range d.Credits {
		comps := c.Components
		if comps == nil {
			comps = []string{}
		}
		out.Credits = append(out.Credits, DossierCreditResponse{ID: c.ID, Source: c.Source, SourceID: c.SourceID,
			Amount: sharedDomain.Money{Amount: c.Amount, Currency: c.Currency}, Components: comps, Description: c.Description, CreatedAt: c.CreatedAt})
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

// RecordNoticeRequest records a DGI notice on a tax file. Amounts are in minor units of the currency
// (the tax file's currency when empty).
type RecordNoticeRequest struct {
	DossierID    sharedDomain.ID   `json:"dossier_id" validate:"required"`
	NoticeNumber string            `json:"notice_number" validate:"required,max=100"`
	IssueDate    time.Time         `json:"issue_date" validate:"required"`
	DueDate      *time.Time        `json:"due_date,omitempty"`
	Lines        []NoticeLineInput `json:"lines" validate:"required,min=1,max=50,dive"`
	Currency     string            `json:"currency" validate:"omitempty,len=3"`
	DocumentURL  string            `json:"document_url" validate:"omitempty,max=2000"`
	Notes        string            `json:"notes" validate:"omitempty,max=2000"`
}

// NoticeLineInput is one amount of a notice being recorded: component is a tax of the year's rule set
// (see components on the tax file) or penalties; amount is in minor units.
type NoticeLineInput struct {
	Component string `json:"component" validate:"required,max=40"`
	Amount    int64  `json:"amount" validate:"gte=0"`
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
	allowed := map[string]bool{}
	for _, c := range domain.NoticeComponents(rs) {
		allowed[c] = true
	}
	noticeLines := make([]domain.AssessmentLine, 0, len(req.Lines))
	for _, l := range req.Lines {
		code := strings.ToLower(strings.TrimSpace(l.Component))
		if !allowed[code] {
			return nil, domain.NewFiscalError(domain.ErrCodeUnknownComponent, "the year's rules have no such tax")
		}
		noticeLines = append(noticeLines, domain.AssessmentLine{Component: code, Amount: l.Amount})
	}
	a, err := domain.NewAssessment(tenantID, d.Dossier.ID, *d.Dossier.TaxpayerProfileID, req.NoticeNumber, req.IssueDate, req.DueDate,
		noticeLines, currency, req.DocumentURL, req.Notes, domain.AssessmentSourceManual, userID)
	if err != nil {
		return nil, err
	}
	warnings := []string{}
	var lines []domain.ObligationLine
	// The taxpayer's category says which instalment split of the year applies (country pack).
	var split domain.InstalmentSplit
	ok := false
	if rs != nil {
		var category string
		if category, ok = rs.TaxpayerCategories.InstalmentCategoryFor(domain.TaxpayerType(d.TaxpayerType)); ok {
			split, ok = rs.Calendar.InstalmentSplitFor(category)
		}
	}
	if ok {
		if lines, err = domain.ScheduleObligations(a.Total(), split); err != nil {
			return nil, err
		}
	} else {
		warnings = append(warnings, domain.ErrCodeObligationsNeedTaxpayer)
	}
	if err := s.repo.RecordAssessment(ctx, a, d.FiscalYear, lines); err != nil {
		return nil, err
	}
	res := &RecordNoticeResponse{Notice: noticeResponse(a), Obligations: []ObligationResponse{}, Warnings: warnings}
	if len(lines) > 0 {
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

// --- instalments -----------------------------------------------------------------------------------

// ObligationListQuery filters instalments: a fiscal year of the tenant's country or one tax file.
type ObligationListQuery struct {
	FiscalYear int
	DossierID  *sharedDomain.ID
	Status     string
	DueBefore  *time.Time
	Offset     int
	Limit      int
}

// ListObligations returns a page of instalments, earliest due first.
func (s *DossierService) ListObligations(ctx context.Context, tenantID sharedDomain.ID, countryCode string, q ObligationListQuery) ([]ObligationResponse, int64, error) {
	filter := interfaces.ObligationFilter{DossierID: q.DossierID, Status: q.Status, DueBefore: q.DueBefore, Offset: q.Offset, Limit: q.Limit}
	if q.DossierID == nil {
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
	return out, total, nil
}
