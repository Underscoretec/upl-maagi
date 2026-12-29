package services

import (
	"context"
	"sort"
	"strings"
	"time"

	"maagi/internal/modules/tax/application/interfaces"
	"maagi/internal/modules/tax/domain"
	"maagi/internal/shared/application/persistence"
	sharedDomain "maagi/internal/shared/domain"
)

// fiscal_service.go — property tax redesign P0.1. Application service for property fiscal profiles
// (effective-dated), taxable assets and their property links, and the country rule sets with the
// declaration fee preview. Nothing here consumes automation: rule sets are read and previewed only, and
// every response carries the verification status so the UI can label "Unverified rates".

// RuleSetSource gives access to the country rule sets loaded from the country pack: the yearly rule sets
// (resolved snapshots) and the fiscal rules catalog they were resolved from.
type RuleSetSource interface {
	List(countryCode string) []domain.RuleSet
	Get(countryCode, id string) (*domain.RuleSet, bool)
	Catalog(countryCode string) []domain.CatalogEntry
}

// RegistryRuleSets reads the rule sets the bootstrap loaded into the domain registry.
type RegistryRuleSets struct{}

// List returns the country's rule sets, newest fiscal year first.
func (RegistryRuleSets) List(c string) []domain.RuleSet { return domain.GetCountryRuleSets(c) }

// Catalog returns the country's rules catalog entries.
func (RegistryRuleSets) Catalog(c string) []domain.CatalogEntry {
	return domain.GetCountryRulesCatalog(c)
}

// Get returns one rule set by id.
func (RegistryRuleSets) Get(c, id string) (*domain.RuleSet, bool) {
	return domain.GetCountryRuleSet(c, id)
}

// AgencyFeePolicyReader resolves the agency's declaration fee policy (the agency setting
// tax.declaration_fee.policy and tax.declaration_fee.discount_percent). It returns nil when the agency
// has not set one, which means the scale.
type AgencyFeePolicyReader interface {
	AgencyFeePolicy(ctx context.Context, tenantID sharedDomain.ID) (*domain.FeePolicy, error)
}

// AgencyDeclarationSettings resolves the agency's overrides of the internal declaration calendar (the
// settings tax.declaration.reminder_days, tax.supplementary_declaration.internal_days and
// tax.declaration.internal_target_overrides). Zero values keep the country pack's defaults.
type AgencyDeclarationSettings interface {
	InternalOverrides(ctx context.Context, tenantID sharedDomain.ID) (domain.InternalOverrides, error)
}

// FiscalService implements the P0.1 use cases.
type FiscalService struct {
	declarationSettings AgencyDeclarationSettings
	profiles            interfaces.PropertyFiscalProfileRepository
	assets              interfaces.TaxableAssetRepository
	tx                  persistence.TxManager
	ruleSets            RuleSetSource

	agencyPolicy AgencyFeePolicyReader
	reader       interfaces.DeclarationFeeReader
	accounts     interfaces.PropertyTaxAccountRepository
}

// WithDeclarationSettings supplies the agency's overrides of the internal declaration calendar.
func (s *FiscalService) WithDeclarationSettings(r AgencyDeclarationSettings) *FiscalService {
	s.declarationSettings = r
	return s
}

// WithFeePolicy supplies what the fee preview and the forgone fees report need: the agency's fee
// policy, the rental value reader and the taxpayer profile repository (owner overrides).
func (s *FiscalService) WithFeePolicy(agency AgencyFeePolicyReader, reader interfaces.DeclarationFeeReader, accounts interfaces.PropertyTaxAccountRepository) *FiscalService {
	s.agencyPolicy, s.reader, s.accounts = agency, reader, accounts
	return s
}

// NewFiscalService builds the service. ruleSets defaults to the domain registry when nil.
func NewFiscalService(
	profiles interfaces.PropertyFiscalProfileRepository,
	assets interfaces.TaxableAssetRepository,
	tx persistence.TxManager,
	ruleSets RuleSetSource,
) *FiscalService {
	if ruleSets == nil {
		ruleSets = RegistryRuleSets{}
	}
	return &FiscalService{profiles: profiles, assets: assets, tx: tx, ruleSets: ruleSets}
}

// --- fiscal profiles -------------------------------------------------------------------------------

// CreateFiscalProfileRequest creates a new version of a property's fiscal profile.
type CreateFiscalProfileRequest struct {
	PropertyID               sharedDomain.ID          `json:"property_id" validate:"required"`
	UnitID                   *sharedDomain.ID         `json:"unit_id,omitempty"`
	EffectiveFrom            time.Time                `json:"effective_from" validate:"required"`
	AuthorityFiscalReference string                   `json:"authority_fiscal_reference" validate:"max=100"`
	LandTitleNumber          string                   `json:"land_title_number" validate:"max=100"`
	CadastralReference       string                   `json:"cadastral_reference" validate:"max=100"`
	LandAreaSqm              *float64                 `json:"land_area_sqm,omitempty"`
	BuiltAreaSqm             *float64                 `json:"built_area_sqm,omitempty"`
	CompletionDate           *time.Time               `json:"completion_date,omitempty"`
	DevelopmentStatus        domain.DevelopmentStatus `json:"development_status" validate:"required"`
	Use                      domain.PropertyUse       `json:"use" validate:"required"`
	ExemptionNotes           string                   `json:"exemption_notes" validate:"max=2000"`
	// ChangeReason says why the version replaces the current one; required for every version after
	// the first of a property or unit.
	ChangeReason string `json:"change_reason" validate:"max=2000"`
	// AssetHolding is the property's fiscal classification: personal or enterprise. When omitted it takes
	// the default of the owner's taxpayer classification (enterprise for legal entities and DGE/DME,
	// personal for individuals). An individual enterprise must say which.
	AssetHolding domain.AssetHolding `json:"asset_holding,omitempty" validate:"omitempty,oneof=personal enterprise"`
}

// FiscalProfileResponse is the API shape of one fiscal profile version.
type FiscalProfileResponse struct {
	ID                       sharedDomain.ID          `json:"id"`
	PropertyID               sharedDomain.ID          `json:"property_id"`
	UnitID                   *sharedDomain.ID         `json:"unit_id,omitempty"`
	EffectiveFrom            string                   `json:"effective_from"`
	EffectiveTo              *string                  `json:"effective_to,omitempty"`
	IsCurrent                bool                     `json:"is_current"`
	AuthorityFiscalReference string                   `json:"authority_fiscal_reference"`
	LandTitleNumber          string                   `json:"land_title_number"`
	CadastralReference       string                   `json:"cadastral_reference"`
	LandAreaSqm              *float64                 `json:"land_area_sqm,omitempty"`
	BuiltAreaSqm             *float64                 `json:"built_area_sqm,omitempty"`
	CompletionDate           *string                  `json:"completion_date,omitempty"`
	DevelopmentStatus        domain.DevelopmentStatus `json:"development_status"`
	Use                      domain.PropertyUse       `json:"use"`
	ExemptionNotes           string                   `json:"exemption_notes"`
	ChangeReason             string                   `json:"change_reason"`
	AssetHolding             *domain.AssetHolding     `json:"asset_holding"`
	CreatedBy                sharedDomain.ID          `json:"created_by"`
	CreatedAt                time.Time                `json:"created_at"`
}

const dateLayout = "2006-01-02"

func datePtrString(t *time.Time) *string {
	if t == nil {
		return nil
	}
	s := t.Format(dateLayout)
	return &s
}

// MapFiscalProfile converts a domain version to its response.
func MapFiscalProfile(p *domain.PropertyFiscalProfile) *FiscalProfileResponse {
	return &FiscalProfileResponse{
		ID:                       p.ID,
		PropertyID:               p.PropertyID,
		UnitID:                   p.UnitID,
		EffectiveFrom:            p.EffectiveFrom.Format(dateLayout),
		EffectiveTo:              datePtrString(p.EffectiveTo),
		IsCurrent:                p.IsOpen(),
		AuthorityFiscalReference: p.AuthorityFiscalReference,
		LandTitleNumber:          p.LandTitleNumber,
		CadastralReference:       p.CadastralReference,
		LandAreaSqm:              p.LandAreaSqm,
		BuiltAreaSqm:             p.BuiltAreaSqm,
		CompletionDate:           datePtrString(p.CompletionDate),
		DevelopmentStatus:        p.DevelopmentStatus,
		Use:                      p.Use,
		ExemptionNotes:           p.ExemptionNotes,
		ChangeReason:             p.ChangeReason,
		AssetHolding:             holdingPtr(p.AssetHolding),
		CreatedBy:                p.CreatedBy,
		CreatedAt:                p.CreatedAt,
	}
}

// CreateFiscalProfileVersion adds a version and closes the property's open one the day before, in one
// transaction. Facts of an existing version are never edited.
func holdingPtr(h domain.AssetHolding) *domain.AssetHolding {
	if h == "" {
		return nil
	}
	return &h
}

// ownerClassification returns the taxpayer classification of the property's owner in the country (unknown
// when it cannot be determined).
func (s *FiscalService) ownerClassification(ctx context.Context, tenantID, propertyID sharedDomain.ID, countryCode string) domain.TaxpayerType {
	if s.reader == nil || s.accounts == nil {
		return domain.TaxpayerTypeUnknown
	}
	owner, err := s.reader.PropertyOwnerID(ctx, tenantID, propertyID)
	if err != nil || owner.IsEmpty() {
		return domain.TaxpayerTypeUnknown
	}
	acct, err := s.accounts.GetByOwnerAndJurisdiction(ctx, tenantID, owner, countryCode)
	if err != nil || acct == nil {
		return domain.TaxpayerTypeUnknown
	}
	return acct.TaxpayerType
}

func (s *FiscalService) CreateFiscalProfileVersion(ctx context.Context, tenantID, userID sharedDomain.ID, countryCode string, req CreateFiscalProfileRequest) (*FiscalProfileResponse, error) {
	// The property's fiscal classification defaults from the owner's taxpayer classification and is
	// checked against it when it is known.
	classification := s.ownerClassification(ctx, tenantID, req.PropertyID, countryCode)
	if req.AssetHolding == "" {
		req.AssetHolding = domain.CategoriesInForce(s.ruleSets.List(countryCode), time.Now()).DefaultAssetHolding(classification)
	}
	// Only an unknown holding value is refused: classification and holding feed estimates, so an
	// inconsistent pair never blocks saving (the estimate says what is wrong).
	if err := domain.ValidateAssetHolding(req.AssetHolding); err != nil {
		return nil, err
	}
	facts := domain.FiscalFacts{
		AuthorityFiscalReference: req.AuthorityFiscalReference,
		LandTitleNumber:          req.LandTitleNumber,
		CadastralReference:       req.CadastralReference,
		LandAreaSqm:              req.LandAreaSqm,
		BuiltAreaSqm:             req.BuiltAreaSqm,
		CompletionDate:           req.CompletionDate,
		DevelopmentStatus:        req.DevelopmentStatus,
		Use:                      req.Use,
		ExemptionNotes:           req.ExemptionNotes,
		AssetHolding:             req.AssetHolding,
	}
	next, err := domain.NewPropertyFiscalProfile(tenantID, req.PropertyID, req.UnitID, req.EffectiveFrom, facts, req.ChangeReason, userID)
	if err != nil {
		return nil, err
	}
	err = s.tx.WithinTenantTx(ctx, tenantID.String(), func(ctx context.Context) error {
		open, err := s.profiles.GetOpen(ctx, tenantID, next.PropertyID, next.UnitID)
		if err != nil {
			return err
		}
		if open != nil {
			if err := next.RequireChangeReason(); err != nil {
				return err
			}
			if err := open.SupersedeWith(next, userID); err != nil {
				return err
			}
			if err := s.profiles.Close(ctx, open); err != nil {
				return err
			}
		}
		return s.profiles.Create(ctx, next)
	})
	if err != nil {
		return nil, err
	}
	return MapFiscalProfile(next), nil
}

// GetFiscalProfile returns one version.
func (s *FiscalService) GetFiscalProfile(ctx context.Context, tenantID, id sharedDomain.ID) (*FiscalProfileResponse, error) {
	p, err := s.profiles.GetByID(ctx, tenantID, id)
	if err != nil {
		return nil, err
	}
	return MapFiscalProfile(p), nil
}

// ListFiscalProfiles returns every version for a property (units included), newest first.
func (s *FiscalService) ListFiscalProfiles(ctx context.Context, tenantID, propertyID sharedDomain.ID) ([]*FiscalProfileResponse, error) {
	rows, err := s.profiles.ListByProperty(ctx, tenantID, propertyID)
	if err != nil {
		return nil, err
	}
	out := make([]*FiscalProfileResponse, len(rows))
	for i, p := range rows {
		out[i] = MapFiscalProfile(p)
	}
	return out, nil
}

// --- taxable assets --------------------------------------------------------------------------------

// TaxablePropertyLinkInput names a property (or one of its units) an asset covers.
type TaxablePropertyLinkInput struct {
	PropertyID sharedDomain.ID  `json:"property_id" validate:"required"`
	UnitID     *sharedDomain.ID `json:"unit_id,omitempty"`
}

// CreateTaxableAssetRequest creates an asset, optionally with its first property links.
type CreateTaxableAssetRequest struct {
	Kind               domain.TaxableAssetKind    `json:"kind" validate:"required"`
	Label              string                     `json:"label" validate:"required,max=200"`
	AuthorityReference string                     `json:"authority_reference" validate:"max=100"`
	Properties         []TaxablePropertyLinkInput `json:"properties,omitempty" validate:"dive"`
}

// UpdateTaxableAssetRequest changes an asset's descriptive fields.
type UpdateTaxableAssetRequest struct {
	Kind               *domain.TaxableAssetKind   `json:"kind,omitempty"`
	Label              *string                    `json:"label,omitempty" validate:"omitempty,max=200"`
	AuthorityReference *string                    `json:"authority_reference,omitempty" validate:"omitempty,max=100"`
	Status             *domain.TaxableAssetStatus `json:"status,omitempty"`
}

// TaxableAssetPropertyResponse is one property link.
type TaxableAssetPropertyResponse struct {
	ID         sharedDomain.ID  `json:"id"`
	PropertyID sharedDomain.ID  `json:"property_id"`
	UnitID     *sharedDomain.ID `json:"unit_id,omitempty"`
	CreatedAt  time.Time        `json:"created_at"`
}

// TaxableAssetResponse is the API shape of an asset with its links.
type TaxableAssetResponse struct {
	ID                 sharedDomain.ID                `json:"id"`
	Kind               domain.TaxableAssetKind        `json:"kind"`
	Label              string                         `json:"label"`
	AuthorityReference string                         `json:"authority_reference"`
	Status             domain.TaxableAssetStatus      `json:"status"`
	Properties         []TaxableAssetPropertyResponse `json:"properties"`
	CreatedAt          time.Time                      `json:"created_at"`
	UpdatedAt          time.Time                      `json:"updated_at"`
}

// TaxableAssetListResponse is a page of assets.
type TaxableAssetListResponse struct {
	Assets []*TaxableAssetResponse
	Total  int64
}

// MapTaxableAsset converts a domain asset to its response.
func MapTaxableAsset(a *domain.TaxableAsset) *TaxableAssetResponse {
	links := make([]TaxableAssetPropertyResponse, len(a.Properties))
	for i, l := range a.Properties {
		links[i] = TaxableAssetPropertyResponse{ID: l.ID, PropertyID: l.PropertyID, UnitID: l.UnitID, CreatedAt: l.CreatedAt}
	}
	return &TaxableAssetResponse{
		ID: a.ID, Kind: a.Kind, Label: a.Label, AuthorityReference: a.AuthorityReference, Status: a.Status,
		Properties: links, CreatedAt: a.CreatedAt, UpdatedAt: a.UpdatedAt,
	}
}

// CreateTaxableAsset creates an asset and its initial links in one transaction.
func (s *FiscalService) CreateTaxableAsset(ctx context.Context, tenantID, userID sharedDomain.ID, req CreateTaxableAssetRequest) (*TaxableAssetResponse, error) {
	asset, err := domain.NewTaxableAsset(tenantID, req.Kind, req.Label, req.AuthorityReference, userID)
	if err != nil {
		return nil, err
	}
	links := make([]*domain.TaxableAssetProperty, 0, len(req.Properties))
	for _, in := range req.Properties {
		l, err := domain.NewTaxableAssetProperty(tenantID, asset.ID, in.PropertyID, in.UnitID, userID)
		if err != nil {
			return nil, err
		}
		links = append(links, l)
	}
	err = s.tx.WithinTenantTx(ctx, tenantID.String(), func(ctx context.Context) error {
		if err := s.assets.Create(ctx, asset); err != nil {
			return err
		}
		for _, l := range links {
			if err := s.assets.AddProperty(ctx, l); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.GetTaxableAsset(ctx, tenantID, asset.ID)
}

// GetTaxableAsset returns an asset with its links.
func (s *FiscalService) GetTaxableAsset(ctx context.Context, tenantID, id sharedDomain.ID) (*TaxableAssetResponse, error) {
	a, err := s.assets.GetByID(ctx, tenantID, id)
	if err != nil {
		return nil, err
	}
	return MapTaxableAsset(a), nil
}

// ListTaxableAssets returns a page of assets, optionally for one property or status.
func (s *FiscalService) ListTaxableAssets(ctx context.Context, tenantID sharedDomain.ID, f interfaces.TaxableAssetFilter, offset, limit int) (*TaxableAssetListResponse, error) {
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	rows, total, err := s.assets.List(ctx, tenantID, f, offset, limit)
	if err != nil {
		return nil, err
	}
	out := make([]*TaxableAssetResponse, len(rows))
	for i, a := range rows {
		out[i] = MapTaxableAsset(a)
	}
	return &TaxableAssetListResponse{Assets: out, Total: total}, nil
}

// UpdateTaxableAsset changes an asset's descriptive fields.
func (s *FiscalService) UpdateTaxableAsset(ctx context.Context, tenantID, userID, id sharedDomain.ID, req UpdateTaxableAssetRequest) (*TaxableAssetResponse, error) {
	a, err := s.assets.GetByID(ctx, tenantID, id)
	if err != nil {
		return nil, err
	}
	if err := a.Update(req.Kind, req.Label, req.AuthorityReference, req.Status, userID); err != nil {
		return nil, err
	}
	if err := s.assets.Update(ctx, a); err != nil {
		return nil, err
	}
	return s.GetTaxableAsset(ctx, tenantID, id)
}

// DeleteTaxableAsset removes an asset and its links.
func (s *FiscalService) DeleteTaxableAsset(ctx context.Context, tenantID, id sharedDomain.ID) error {
	return s.assets.Delete(ctx, tenantID, id)
}

// LinkProperty links a property (or unit) to an asset.
func (s *FiscalService) LinkProperty(ctx context.Context, tenantID, userID, assetID sharedDomain.ID, in TaxablePropertyLinkInput) (*TaxableAssetResponse, error) {
	if _, err := s.assets.GetByID(ctx, tenantID, assetID); err != nil {
		return nil, err
	}
	l, err := domain.NewTaxableAssetProperty(tenantID, assetID, in.PropertyID, in.UnitID, userID)
	if err != nil {
		return nil, err
	}
	if err := s.assets.AddProperty(ctx, l); err != nil {
		return nil, err
	}
	return s.GetTaxableAsset(ctx, tenantID, assetID)
}

// UnlinkProperty removes one property link from an asset.
func (s *FiscalService) UnlinkProperty(ctx context.Context, tenantID, assetID, linkID sharedDomain.ID) error {
	return s.assets.RemoveProperty(ctx, tenantID, assetID, linkID)
}

// --- rule sets -------------------------------------------------------------------------------------

// RuleSetResponse is a country rule set with the guards the UI needs: the verification status is part of
// the rule set; can_drive_automation is false for anything unverified.
type RuleSetResponse struct {
	domain.RuleSet
	CountryCode         string `json:"country_code"`
	CanDriveAutomation  bool   `json:"can_drive_automation"`
	ShowsUnverifiedFlag bool   `json:"unverified_rates"`
	// CombinedRentalValueBps adds, per rate category, the rates on the annual rental value that apply to
	// every estimate (derived from the rates, never stored).
	CombinedRentalValueBps map[string]int `json:"combined_rental_value_bps"`
}

func mapRuleSet(country string, rs domain.RuleSet, overrides domain.InternalOverrides) *RuleSetResponse {
	// The internal calendar carries the agency's own targets, kept apart from the statutory calendar.
	rs.InternalCalendar = rs.InternalCalendar.WithOverrides(rs.FiscalYear, rs.Calendar, overrides)
	if rs.LegalReferences == nil {
		rs.LegalReferences = []domain.LegalReference{}
	}
	if rs.OfficialExtensions == nil {
		rs.OfficialExtensions = []domain.OfficialExtension{}
	}
	if rs.InternalCalendar.Targets == nil {
		rs.InternalCalendar.Targets = []domain.InternalTarget{}
	}
	if rs.InternalCalendar.ReminderDays == nil {
		rs.InternalCalendar.ReminderDays = []int{}
	}
	// Slices stay non-nil so they serialize as [] rather than null.
	if rs.Categories == nil {
		rs.Categories = []domain.RuleCategory{}
	}
	if rs.Rates == nil {
		rs.Rates = []domain.RuleRate{}
	}
	if rs.Calendar.DeclarationWindows == nil {
		rs.Calendar.DeclarationWindows = []domain.DeclarationWindow{}
	}
	if rs.Calendar.InstalmentSplits == nil {
		rs.Calendar.InstalmentSplits = []domain.InstalmentSplit{}
	}
	if rs.SupplementaryTriggers == nil {
		rs.SupplementaryTriggers = []domain.SupplementaryTrigger{}
	}
	if rs.TaxpayerCategories == nil {
		rs.TaxpayerCategories = domain.TaxpayerCategories{}
	}
	combined := map[string]int{}
	for _, r := range rs.Rates {
		if _, done := combined[r.TaxpayerType]; done {
			continue
		}
		if bps, ok := rs.CombinedRentalValueBps(r.TaxpayerType); ok {
			combined[r.TaxpayerType] = bps
		}
	}
	return &RuleSetResponse{
		RuleSet:                rs,
		CountryCode:            country,
		CanDriveAutomation:     rs.CanDriveAutomation(),
		ShowsUnverifiedFlag:    rs.ShowsUnverifiedLabel(),
		CombinedRentalValueBps: combined,
	}
}

// TaxAuthorityResponse is the tax authority of the tenant's country, from its pack.
type TaxAuthorityResponse struct {
	domain.TaxAuthority
	CountryCode string `json:"country_code"`
	// AccountingPosts shadows the pack's list: each post carries the payee id a Payment Center payment to it
	// uses (property tax redesign P0.4a), so payments to one post share one payee.
	AccountingPosts []TaxAuthorityPostResponse `json:"accounting_posts"`
	// PayeeID is the payee of a payment to the authority that names no accounting post.
	PayeeID sharedDomain.ID `json:"payee_id"`
}

// TaxAuthorityPostResponse is an accounting post of the authority with its Payment Center payee id.
type TaxAuthorityPostResponse struct {
	domain.TaxAuthorityOffice
	PayeeID sharedDomain.ID `json:"payee_id"`
}

// TaxAuthority returns the tax authority of the tenant's country, with the agency's payee id per accounting post.
func (s *FiscalService) TaxAuthority(tenantID sharedDomain.ID, countryCode string) (*TaxAuthorityResponse, error) {
	if countryCode == "" {
		return nil, domain.NewFiscalError(domain.ErrCodeCountryUnknown, "tenant country is not set")
	}
	a, ok := domain.GetCountryTaxAuthority(countryCode)
	if !ok {
		return nil, domain.NewFiscalError(domain.ErrCodeAuthorityNotFound, "the country pack has no tax authority")
	}
	a = a.WithEmptyLists()
	posts := make([]TaxAuthorityPostResponse, len(a.AccountingPosts))
	for i, p := range a.AccountingPosts {
		posts[i] = TaxAuthorityPostResponse{TaxAuthorityOffice: p, PayeeID: sharedDomain.TaxAuthorityPayeeID(tenantID, p.Code)}
	}
	return &TaxAuthorityResponse{TaxAuthority: a, CountryCode: strings.ToUpper(countryCode),
		AccountingPosts: posts, PayeeID: sharedDomain.TaxAuthorityPayeeID(tenantID, "")}, nil
}

// ListRuleSets returns the rule sets of the tenant's country, newest fiscal year first.
func (s *FiscalService) ListRuleSets(ctx context.Context, tenantID sharedDomain.ID, countryCode string) ([]*RuleSetResponse, error) {
	if countryCode == "" {
		return nil, domain.NewFiscalError(domain.ErrCodeCountryUnknown, "tenant country is not set")
	}
	sets := s.ruleSets.List(countryCode)
	overrides := s.internalOverrides(ctx, tenantID)
	out := make([]*RuleSetResponse, len(sets))
	for i, rs := range sets {
		out[i] = mapRuleSet(countryCode, rs, overrides)
	}
	return out, nil
}

// GetRuleSet returns one rule set of the tenant's country.
func (s *FiscalService) GetRuleSet(ctx context.Context, tenantID sharedDomain.ID, countryCode, id string) (*RuleSetResponse, error) {
	rs, err := s.findRuleSet(countryCode, id)
	if err != nil {
		return nil, err
	}
	return mapRuleSet(countryCode, *rs, s.internalOverrides(ctx, tenantID)), nil
}

func (s *FiscalService) internalOverrides(ctx context.Context, tenantID sharedDomain.ID) domain.InternalOverrides {
	if s.declarationSettings == nil {
		return domain.InternalOverrides{}
	}
	o, err := s.declarationSettings.InternalOverrides(ctx, tenantID)
	if err != nil {
		return domain.InternalOverrides{}
	}
	return o
}

// RuleSetForAgency returns a country rule set with the agency's internal calendar applied (its own targets,
// reminder days and supplementary days), for the declarations (P1.3).
func (s *FiscalService) RuleSetForAgency(ctx context.Context, tenantID sharedDomain.ID, countryCode, ruleSetID string) (*domain.RuleSet, error) {
	rs, err := s.findRuleSet(countryCode, ruleSetID)
	if err != nil {
		return nil, err
	}
	out := *rs
	out.InternalCalendar = rs.InternalCalendar.WithOverrides(rs.FiscalYear, rs.Calendar, s.internalOverrides(ctx, tenantID))
	return &out, nil
}

// FeePreviewResponse is a projection of the agency's declaration fee under a rule set: the scale fee
// (what the decree allows), the fee charged after the agency or owner policy, and the fee forgone.
type FeePreviewResponse struct {
	RuleSetID          string                    `json:"rule_set_id"`
	FiscalYear         int                       `json:"fiscal_year"`
	VerificationStatus domain.VerificationStatus `json:"verification_status"`
	UnverifiedRates    bool                      `json:"unverified_rates"`
	// Projection is always true: a fee preview is never an invoice. Basis names the catalog entry of the
	// fee scale; Note says the DGI assessment (and the decree) is authoritative.
	Projection bool                `json:"projection"`
	Basis      []domain.CatalogRef `json:"basis"`
	Note       string              `json:"note"`
	*domain.DeclarationFee
	domain.FeeAssessment
}

func feeScaleCurrency(fs *domain.FeeScale, requested string) string {
	if requested != "" {
		return requested
	}
	for _, b := range fs.Brackets {
		if b.UpTo != nil {
			return b.UpTo.Currency
		}
	}
	return ""
}

// agencyPolicyFor reads the agency's policy; a failed read means the scale.
// basisFor returns the catalog entries of the rule set with a rule key (never nil).
func basisFor(rs *domain.RuleSet, ruleKey string) []domain.CatalogRef {
	out := []domain.CatalogRef{}
	for _, b := range rs.Basis {
		if b.RuleKey == ruleKey {
			out = append(out, b)
		}
	}
	return out
}

func (s *FiscalService) agencyPolicyFor(ctx context.Context, tenantID sharedDomain.ID) *domain.FeePolicy {
	if s.agencyPolicy == nil {
		return nil
	}
	p, err := s.agencyPolicy.AgencyFeePolicy(ctx, tenantID)
	if err != nil {
		return nil
	}
	return p
}

// PreviewDeclarationFee computes the fee on an annual rental value in minor units. An empty currency
// means the fee scale's currency. With an owner id, that owner's override applies when set.
func (s *FiscalService) PreviewDeclarationFee(ctx context.Context, tenantID sharedDomain.ID, countryCode, ruleSetID string, annualRentalValue int64, currency string, ownerID *sharedDomain.ID) (*FeePreviewResponse, error) {
	rs, err := s.findRuleSet(countryCode, ruleSetID)
	if err != nil {
		return nil, err
	}
	if rs.FeeScale == nil {
		return nil, domain.NewFiscalError(domain.ErrCodeNoFeeScale, "the rule set has no fee scale")
	}
	currency = feeScaleCurrency(rs.FeeScale, currency)
	fee, err := rs.CalculateDeclarationFee(sharedDomain.Money{Amount: annualRentalValue, Currency: currency})
	if err != nil {
		return nil, err
	}
	var override *domain.FeePolicy
	if ownerID != nil && s.accounts != nil {
		acct, aerr := s.accounts.GetByOwnerAndJurisdiction(ctx, tenantID, *ownerID, countryCode)
		if aerr != nil {
			return nil, aerr
		}
		if acct != nil {
			override = acct.DeclarationFeeOverride()
		}
	}
	policy := domain.ResolveFeePolicy(rs.FeeScale, s.agencyPolicyFor(ctx, tenantID), override)
	return &FeePreviewResponse{
		RuleSetID: rs.ID, FiscalYear: rs.FiscalYear, VerificationStatus: rs.VerificationStatus,
		UnverifiedRates: rs.ShowsUnverifiedLabel(), Projection: true, DeclarationFee: fee,
		Basis: basisFor(rs, domain.RuleKeyFeeScale), Note: domain.EstimateNoteAuthorityFinal,
		FeeAssessment: rs.FeeScale.Assess(fee, policy),
	}, nil
}

// RentalValueSource names how the annual rental value of a property is derived.
const RentalValueSource = "lease_monthly_rent_x_months_in_force"

// FeeTotals sums the rental value and fees of a group of properties.
type FeeTotals struct {
	AnnualRentalValue sharedDomain.Money `json:"annual_rental_value"`
	ScaleFee          domain.FeeAmounts  `json:"scale_fee"`
	ChargedFee        domain.FeeAmounts  `json:"charged_fee"`
	Forgone           domain.FeeAmounts  `json:"forgone"`
}

func newFeeTotals(currency string) FeeTotals {
	return FeeTotals{
		AnnualRentalValue: sharedDomain.Money{Currency: currency},
		ScaleFee:          domain.ZeroFeeAmounts(currency),
		ChargedFee:        domain.ZeroFeeAmounts(currency),
		Forgone:           domain.ZeroFeeAmounts(currency),
	}
}

func (t *FeeTotals) add(value int64, a domain.FeeAssessment) {
	t.AnnualRentalValue.Amount += value
	t.ScaleFee = t.ScaleFee.Add(a.Scale)
	t.ChargedFee = t.ChargedFee.Add(a.Charged)
	t.Forgone = t.Forgone.Add(a.Forgone)
}

// ForgoneFeePropertyLine is one property of the report.
type ForgoneFeePropertyLine struct {
	PropertyID        sharedDomain.ID         `json:"property_id"`
	PropertyTitle     string                  `json:"property_title"`
	PropertyCode      string                  `json:"property_code,omitempty"`
	AnnualRentalValue sharedDomain.Money      `json:"annual_rental_value"`
	ScaleFee          domain.FeeAmounts       `json:"scale_fee"`
	ChargedFee        domain.FeeAmounts       `json:"charged_fee"`
	Forgone           domain.FeeAmounts       `json:"forgone"`
	Policy            domain.AppliedFeePolicy `json:"policy"`
}

// ForgoneFeeOwnerLine is one owner of the report with their properties.
type ForgoneFeeOwnerLine struct {
	OwnerID         sharedDomain.ID          `json:"owner_id"`
	OwnerName       string                   `json:"owner_name"`
	OwnerSalutation string                   `json:"owner_salutation"` // title code of an individual owner; empty for a company
	OwnerCode       string                   `json:"owner_code,omitempty"`
	OwnerStatus     string                   `json:"owner_status"` // active, inactive or suspended
	Policy          domain.AppliedFeePolicy  `json:"policy"`
	Properties      []ForgoneFeePropertyLine `json:"properties"`
	Totals          FeeTotals                `json:"totals"`

	matchesSearch bool
}

// Active reports whether the agency currently works with the owner.
func (o ForgoneFeeOwnerLine) Active() bool { return o.OwnerStatus == "" || o.OwnerStatus == "active" }

// ForgoneFeesReport is what the agency forgoes in declaration fees for a fiscal year, per owner and per
// property, with totals. A projection built from the rule set's scale and the leases' rent.
type ForgoneFeesReport struct {
	FiscalYear         int                       `json:"fiscal_year"`
	RuleSetID          string                    `json:"rule_set_id"`
	VerificationStatus domain.VerificationStatus `json:"verification_status"`
	UnverifiedRates    bool                      `json:"unverified_rates"`
	Projection         bool                      `json:"projection"`
	Basis              []domain.CatalogRef       `json:"basis"`
	Note               string                    `json:"note"`
	Currency           string                    `json:"currency"`
	// RentalValueSource says how each property's annual rental value was derived: the monthly rent of
	// its leases in force that year (active, renewed, expired or terminated) times the calendar months
	// of the year each lease touches.
	RentalValueSource string            `json:"rental_value_source"`
	AgencyPolicy      *domain.FeePolicy `json:"agency_policy,omitempty"`
	// Owners is one page of owners, most forgone first. Totals and the counts cover every owner of the
	// status filter (search and only_forgone narrow the list, not the totals).
	Owners            []ForgoneFeeOwnerLine `json:"owners"`
	Totals            FeeTotals             `json:"totals"`
	OwnerCount        int                   `json:"owner_count"`
	PropertyCount     int                   `json:"property_count"`
	OwnersWithForgone int                   `json:"owners_with_forgone"`
	// InactiveOwnerCount is the number of inactive or suspended owners with rent in the year, whether or
	// not the status filter shows them.
	InactiveOwnerCount int `json:"inactive_owner_count"`
	// Total is the number of owners the filter keeps; Page, PageSize and HasNext page through them.
	Total    int  `json:"total"`
	Page     int  `json:"page"`
	PageSize int  `json:"page_size"`
	HasNext  bool `json:"has_next"`
}

// Owner status filters of the report.
const (
	OwnerStatusFilterActive   = "active"   // the default: owners the agency works with
	OwnerStatusFilterInactive = "inactive" // inactive or suspended owners
	OwnerStatusFilterAll      = "all"
)

// ForgoneFeesOptions filters and pages the report's owners. OwnerStatus (active by default, inactive or
// all) sets which owners the report covers, totals included. Search (owner name or code, property title
// or code) and OnlyForgone narrow the list only.
type ForgoneFeesOptions struct {
	OwnerStatus string
	Search      string
	OnlyForgone bool
	Page        int
	PageSize    int
}

// ForgoneFees builds the report for a fiscal year of the tenant's country. Properties are priced one by
// one (the fee is on each property's rental value); owners aggregate their properties. Owners come most
// forgone first, then by name, one page at a time; the totals and counts cover every owner.
func (s *FiscalService) ForgoneFees(ctx context.Context, tenantID sharedDomain.ID, countryCode string, fiscalYear int, opts ForgoneFeesOptions) (*ForgoneFeesReport, error) {
	if countryCode == "" {
		return nil, domain.NewFiscalError(domain.ErrCodeCountryUnknown, "tenant country is not set")
	}
	if fiscalYear <= 0 {
		return nil, domain.NewFiscalError(domain.ErrCodeRuleSetNotFound, "fiscal year is required")
	}
	var rs *domain.RuleSet
	for _, c := range s.ruleSets.List(countryCode) {
		if c.FiscalYear == fiscalYear {
			c := c
			rs = &c
			break
		}
	}
	if rs == nil {
		return nil, domain.NewFiscalError(domain.ErrCodeRuleSetNotFound, "no rule set for the fiscal year")
	}
	if rs.FeeScale == nil {
		return nil, domain.NewFiscalError(domain.ErrCodeNoFeeScale, "the rule set has no fee scale")
	}
	if s.reader == nil {
		return nil, domain.NewFiscalError(domain.ErrCodeNoFeeScale, "rental values are not available")
	}
	currency := feeScaleCurrency(rs.FeeScale, "")
	rows, err := s.reader.ListRentalValues(ctx, tenantID, fiscalYear, currency, countryCode, opts.Search)
	if err != nil {
		return nil, err
	}
	agency := s.agencyPolicyFor(ctx, tenantID)
	report := &ForgoneFeesReport{
		FiscalYear: fiscalYear, RuleSetID: rs.ID, VerificationStatus: rs.VerificationStatus,
		UnverifiedRates: rs.ShowsUnverifiedLabel(), Projection: true, Currency: currency,
		Basis: basisFor(rs, domain.RuleKeyFeeScale), Note: domain.EstimateNoteAuthorityFinal,
		RentalValueSource: RentalValueSource, AgencyPolicy: agency,
		Owners: []ForgoneFeeOwnerLine{}, Totals: newFeeTotals(currency),
	}
	byOwner := map[sharedDomain.ID]int{}
	for _, row := range rows {
		fee, ferr := rs.CalculateDeclarationFee(sharedDomain.Money{Amount: row.AnnualRentalValue, Currency: currency})
		if ferr != nil {
			return nil, ferr
		}
		policy := domain.ResolveFeePolicy(rs.FeeScale, agency, row.OwnerOverride)
		a := rs.FeeScale.Assess(fee, policy)
		idx, seen := byOwner[row.OwnerID]
		if !seen {
			report.Owners = append(report.Owners, ForgoneFeeOwnerLine{
				OwnerID: row.OwnerID, OwnerName: row.OwnerName, OwnerSalutation: row.OwnerSalutation, OwnerCode: row.OwnerCode,
				OwnerStatus: row.OwnerStatus, Policy: policy,
				Properties: []ForgoneFeePropertyLine{}, Totals: newFeeTotals(currency),
			})
			idx = len(report.Owners) - 1
			byOwner[row.OwnerID] = idx
		}
		owner := &report.Owners[idx]
		owner.Properties = append(owner.Properties, ForgoneFeePropertyLine{
			PropertyID: row.PropertyID, PropertyTitle: row.PropertyTitle, PropertyCode: row.PropertyCode,
			AnnualRentalValue: sharedDomain.Money{Amount: row.AnnualRentalValue, Currency: currency},
			ScaleFee:          a.Scale, ChargedFee: a.Charged, Forgone: a.Forgone, Policy: policy,
		})
		owner.Totals.add(row.AnnualRentalValue, a)
		owner.matchesSearch = owner.matchesSearch || row.MatchesSearch
	}
	report.pageOwners(opts)
	return report, nil
}

// pageOwners keeps the owners of the status filter, adds up their totals, sorts and counts them, then
// keeps the requested page of those matching the search and the forgone filter.
func (r *ForgoneFeesReport) pageOwners(opts ForgoneFeesOptions) {
	covered := r.Owners[:0:0]
	for _, o := range r.Owners {
		if !o.Active() {
			r.InactiveOwnerCount++
		}
		switch {
		case opts.OwnerStatus == OwnerStatusFilterAll,
			opts.OwnerStatus == OwnerStatusFilterInactive && !o.Active(),
			opts.OwnerStatus != OwnerStatusFilterInactive && o.Active():
			covered = append(covered, o)
			for _, p := range o.Properties {
				r.Totals.add(p.AnnualRentalValue.Amount, domain.FeeAssessment{Scale: p.ScaleFee, Charged: p.ChargedFee, Forgone: p.Forgone})
			}
		}
	}
	r.Owners = covered
	sort.SliceStable(r.Owners, func(i, j int) bool {
		a, b := r.Owners[i].Totals.Forgone.InclVAT.Amount, r.Owners[j].Totals.Forgone.InclVAT.Amount
		if a != b {
			return a > b
		}
		return r.Owners[i].OwnerName < r.Owners[j].OwnerName
	})
	r.OwnerCount = len(r.Owners)
	kept := r.Owners[:0:0]
	for _, o := range r.Owners {
		r.PropertyCount += len(o.Properties)
		if o.Totals.Forgone.InclVAT.Amount > 0 {
			r.OwnersWithForgone++
		}
		if o.matchesSearch && (!opts.OnlyForgone || o.Totals.Forgone.InclVAT.Amount > 0) {
			kept = append(kept, o)
		}
	}
	if opts.Page < 1 {
		opts.Page = 1
	}
	if opts.PageSize < 1 {
		opts.PageSize = 25
	}
	r.Total, r.Page, r.PageSize = len(kept), opts.Page, opts.PageSize
	start := min((opts.Page-1)*opts.PageSize, len(kept))
	end := min(start+opts.PageSize, len(kept))
	r.Owners = kept[start:end]
	r.HasNext = end < len(kept)
}

func (s *FiscalService) findRuleSet(countryCode, id string) (*domain.RuleSet, error) {
	if countryCode == "" {
		return nil, domain.NewFiscalError(domain.ErrCodeCountryUnknown, "tenant country is not set")
	}
	rs, ok := s.ruleSets.Get(countryCode, id)
	if !ok {
		return nil, domain.NewFiscalError(domain.ErrCodeRuleSetNotFound, "rule set "+id)
	}
	return rs, nil
}

// RulesCatalogEntryResponse is a catalog entry with where it sits in its version history.
type RulesCatalogEntryResponse struct {
	domain.CatalogEntry
	// SupersededBy is the entry that replaced this one, when there is one.
	SupersededBy string `json:"superseded_by,omitempty"`
	// InForce is set when a fiscal year filter is given: whether the entry applies to that year.
	InForce *bool `json:"in_force,omitempty"`
}

// ListRulesCatalog returns the country's catalog entries (platform-managed, read only), newest version of
// each rule key first, optionally for one rule key and one fiscal year (the entries in force that year).
func (s *FiscalService) ListRulesCatalog(countryCode, ruleKey string, fiscalYear int) ([]*RulesCatalogEntryResponse, error) {
	if countryCode == "" {
		return nil, domain.NewFiscalError(domain.ErrCodeCountryUnknown, "tenant country is not set")
	}
	entries := s.ruleSets.Catalog(countryCode)
	supersededBy := map[string]string{}
	for _, e := range entries {
		if e.Supersedes != "" {
			supersededBy[e.Supersedes] = e.ID
		}
	}
	out := []*RulesCatalogEntryResponse{}
	for _, e := range entries {
		if ruleKey != "" && e.RuleKey != ruleKey {
			continue
		}
		r := &RulesCatalogEntryResponse{CatalogEntry: e, SupersededBy: supersededBy[e.ID]}
		if fiscalYear > 0 {
			inForce := e.InForce(fiscalYear)
			if !inForce {
				continue
			}
			r.InForce = &inForce
		}
		out = append(out, r)
	}
	return out, nil
}
