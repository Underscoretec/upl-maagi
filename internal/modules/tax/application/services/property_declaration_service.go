package services

import (
	"context"
	"errors"
	"sort"
	"strings"
	"time"

	"maagi/internal/modules/tax/application/interfaces"
	"maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// property_declaration_service.go — the property declarations the agency prepares and files on its owners' behalf
// (property tax redesign P1.3): campaigns per declaration category, the workflow from the yearly review to the tax
// office's acknowledgement, the form snapshot, the fee charged on submission.

// DeclarationRules gives the declarations the agency's rule set and the declaration fee.
type DeclarationRules interface {
	RuleSetForAgency(ctx context.Context, tenantID sharedDomain.ID, countryCode, ruleSetID string) (*domain.RuleSet, error)
	PreviewDeclarationFee(ctx context.Context, tenantID sharedDomain.ID, countryCode, ruleSetID string, annualRentalValue int64, currency string, ownerID *sharedDomain.ID) (*FeePreviewResponse, error)
}

// DeclarationAccountNumbers reads whether a taxpayer has an account number and its last four characters.
type DeclarationAccountNumbers interface {
	GetAccount(ctx context.Context, accountID, tenantID sharedDomain.ID) (*PropertyTaxAccountResponse, error)
}

// PropertyDeclarationService runs the declarations.
type PropertyDeclarationService struct {
	repo     interfaces.PropertyDeclarationRepository
	rules    DeclarationRules
	accounts DeclarationAccountNumbers
	fees     interfaces.DeclarationFeePoster
	now      func() time.Time
}

// NewPropertyDeclarationService builds the service. accounts and fees may be nil (no account digits on the form; no
// fee charged on submission).
func NewPropertyDeclarationService(repo interfaces.PropertyDeclarationRepository, rules DeclarationRules, accounts DeclarationAccountNumbers, fees interfaces.DeclarationFeePoster) *PropertyDeclarationService {
	return &PropertyDeclarationService{repo: repo, rules: rules, accounts: accounts, fees: fees, now: time.Now}
}

// --- requests and responses -----------------------------------------------------------------------

// CreateDeclarationRequest creates one declaration on a tax file. trigger (a rule set code) and discovery_date are
// for a supplementary declaration; statutory_due_date is a date the agent knows (none is computed for one).
type CreateDeclarationRequest struct {
	DossierID             sharedDomain.ID `json:"dossier_id" validate:"required"`
	Kind                  string          `json:"kind" validate:"required"`
	RequiresOwnerApproval bool            `json:"requires_owner_approval"`
	Trigger               string          `json:"trigger,omitempty"`
	TriggerNote           string          `json:"trigger_note,omitempty" validate:"max=2000"`
	EffectiveDate         *string         `json:"effective_date,omitempty"`
	DiscoveryDate         *string         `json:"discovery_date,omitempty"`
	StatutoryDueDate      *string         `json:"statutory_due_date,omitempty"`
	Notes                 string          `json:"notes,omitempty" validate:"max=4000"`
}

// StartCampaignRequest starts the annual declarations of a fiscal year for one declaration category.
type StartCampaignRequest struct {
	FiscalYear            int    `json:"fiscal_year" validate:"required"`
	DeclarationCategory   string `json:"declaration_category" validate:"required"`
	RequiresOwnerApproval bool   `json:"requires_owner_approval"`
}

// UpdateDeclarationRequest moves a declaration through its workflow. action is one of record_review (outcome,
// note), prepare (fills or refreshes the form and fee), set_lease (lease_id, included, reason), mark_ready,
// record_approval (approved, date, note, file_id), set_owner_approval (requires_owner_approval), submit (date,
// reference, method), acknowledge (date, reference, file_id), set_statutory_due_date (date, empty clears), notes
// (note), cancel (reason).
type UpdateDeclarationRequest struct {
	Action                string           `json:"action" validate:"required"`
	Outcome               string           `json:"outcome,omitempty"`
	Note                  string           `json:"note,omitempty" validate:"max=4000"`
	Date                  string           `json:"date,omitempty"`
	Reference             string           `json:"reference,omitempty" validate:"max=200"`
	Method                string           `json:"method,omitempty"`
	FileID                *sharedDomain.ID `json:"file_id,omitempty"`
	Approved              *bool            `json:"approved,omitempty"`
	RequiresOwnerApproval *bool            `json:"requires_owner_approval,omitempty"`
	LeaseID               string           `json:"lease_id,omitempty"`
	Included              *bool            `json:"included,omitempty"`
	Reason                string           `json:"reason,omitempty" validate:"max=2000"`
}

// DeclarationPartyResponse is the declaration's taxpayer.
type DeclarationPartyResponse struct {
	ID         sharedDomain.ID `json:"id"`
	Name       string          `json:"name"`
	Salutation string          `json:"salutation,omitempty"`
	Code       string          `json:"code,omitempty"`
}

// DeclarationResponse is a declaration with what the screens show; form only on a single read.
type DeclarationResponse struct {
	ID                    sharedDomain.ID             `json:"id"`
	DossierID             sharedDomain.ID             `json:"dossier_id"`
	TaxableAssetID        sharedDomain.ID             `json:"taxable_asset_id"`
	TaxpayerProfileID     *sharedDomain.ID            `json:"taxpayer_profile_id,omitempty"`
	FiscalYear            int                         `json:"fiscal_year"`
	Kind                  string                      `json:"kind"`
	Status                string                      `json:"status"`
	DeclarationCategory   string                      `json:"declaration_category"`
	Owner                 DeclarationPartyResponse    `json:"owner"`
	AssetLabel            string                      `json:"asset_label"`
	AssetReference        string                      `json:"asset_authority_reference,omitempty"`
	ReviewOutcome         string                      `json:"review_outcome,omitempty"`
	ReviewNote            string                      `json:"review_note,omitempty"`
	ReviewedAt            *time.Time                  `json:"reviewed_at,omitempty"`
	Trigger               string                      `json:"trigger,omitempty"`
	TriggerNote           string                      `json:"trigger_note,omitempty"`
	EffectiveDate         *time.Time                  `json:"effective_date,omitempty"`
	DiscoveryDate         *time.Time                  `json:"discovery_date,omitempty"`
	StatutoryDueDate      *time.Time                  `json:"statutory_due_date,omitempty"`
	InternalTargets       domain.DeclarationTargets   `json:"internal_targets"`
	NextTarget            *time.Time                  `json:"next_target,omitempty"`
	DeadlineState         string                      `json:"deadline_state"`
	RequiresOwnerApproval bool                        `json:"requires_owner_approval"`
	ApprovalRequestedAt   *time.Time                  `json:"approval_requested_at,omitempty"`
	ApprovedOn            *time.Time                  `json:"approved_on,omitempty"`
	ApprovalNote          string                      `json:"approval_note,omitempty"`
	ApprovalFileID        *sharedDomain.ID            `json:"approval_file_id,omitempty"`
	Form                  *domain.DeclarationForm     `json:"form,omitempty"`
	FormPreparedAt        *time.Time                  `json:"form_prepared_at,omitempty"`
	AnnualRentalValue     int64                       `json:"annual_rental_value"`
	Currency              string                      `json:"currency"`
	Fee                   domain.DeclarationFeeCharge `json:"fee"`
	FeeChargedAt          *time.Time                  `json:"fee_charged_at,omitempty"`
	SubmittedOn           *time.Time                  `json:"submitted_on,omitempty"`
	SubmissionMethod      string                      `json:"submission_method"`
	SubmissionReference   string                      `json:"submission_reference,omitempty"`
	AcknowledgedOn        *time.Time                  `json:"acknowledged_on,omitempty"`
	AckReference          string                      `json:"acknowledgement_reference,omitempty"`
	AckFileID             *sharedDomain.ID            `json:"acknowledgement_file_id,omitempty"`
	Notes                 string                      `json:"notes,omitempty"`
	CancelledReason       string                      `json:"cancelled_reason,omitempty"`
	Actions               []string                    `json:"actions"`
	CreatedAt             time.Time                   `json:"created_at"`
	UpdatedAt             time.Time                   `json:"updated_at"`
}

// DeclarationListResponse is the declarations list with the count per status and, in attention, how many open
// declarations are legally_overdue or past_internal_target (both over the same filters, every status).
type DeclarationListResponse struct {
	Declarations []DeclarationResponse `json:"declarations"`
	Counts       map[string]int        `json:"counts"`
	Attention    map[string]int        `json:"attention"`
}

// CampaignCategory is one declaration category of a fiscal year with its deadline and where its campaign stands.
type CampaignCategory struct {
	Code             string     `json:"code"`
	StatutoryDueDate *time.Time `json:"statutory_due_date,omitempty"`
	WindowStart      *time.Time `json:"window_start,omitempty"`
	AnnualRequired   bool       `json:"annual_required"`
	TaxFiles         int        `json:"tax_files"`
	WithDeclaration  int        `json:"with_declaration"`
}

// CampaignsResponse lists the declaration categories of a fiscal year; unclassified counts the tax files whose
// taxpayer has no type yet (they join no campaign until classified).
type CampaignsResponse struct {
	FiscalYear   int                `json:"fiscal_year"`
	Categories   []CampaignCategory `json:"categories"`
	Unclassified int                `json:"unclassified"`
}

// StartCampaignResponse says what a campaign created.
type StartCampaignResponse struct {
	Created        int `json:"created"`
	AlreadyStarted int `json:"already_started"`
}

// --- reads --------------------------------------------------------------------------------------------

func (s *PropertyDeclarationService) today() time.Time {
	n := s.now().UTC()
	return time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, time.UTC)
}

// declarationActions lists what can be done next on a declaration, for the screens.
func declarationActions(d *domain.PropertyDeclaration) []string {
	out := []string{}
	switch d.Status {
	case domain.DeclStatusReviewScheduled:
		out = append(out, "record_review", "set_owner_approval")
	case domain.DeclStatusRequired:
		out = append(out, "prepare", "set_owner_approval")
	case domain.DeclStatusInPreparation:
		out = append(out, "prepare", "set_lease", "mark_ready", "set_owner_approval")
	case domain.DeclStatusAwaitingApproval:
		out = append(out, "record_approval")
	case domain.DeclStatusReady:
		out = append(out, "submit")
	case domain.DeclStatusSubmitted:
		out = append(out, "acknowledge")
	}
	if !d.IsClosed() {
		out = append(out, "set_statutory_due_date", "notes")
		if d.Status != domain.DeclStatusSubmitted {
			out = append(out, "cancel")
		}
	}
	return out
}

func (s *PropertyDeclarationService) response(d *domain.PropertyDeclaration, item *interfaces.DeclarationListItem, withForm bool) DeclarationResponse {
	r := DeclarationResponse{
		ID: d.ID, DossierID: d.DossierID, TaxableAssetID: d.TaxableAssetID, TaxpayerProfileID: d.TaxpayerProfileID,
		FiscalYear: d.FiscalYear, Kind: d.Kind, Status: d.Status, DeclarationCategory: d.DeclarationCategory,
		Owner:         DeclarationPartyResponse{ID: d.OwnerID},
		ReviewOutcome: d.ReviewOutcome, ReviewNote: d.ReviewNote, ReviewedAt: d.ReviewedAt, Trigger: d.Trigger,
		TriggerNote: d.TriggerNote, EffectiveDate: d.EffectiveDate, DiscoveryDate: d.DiscoveryDate,
		StatutoryDueDate: d.StatutoryDueDate, InternalTargets: d.Targets, NextTarget: d.NextTarget(),
		DeadlineState: d.DeadlineState(s.today()), RequiresOwnerApproval: d.RequiresApproval,
		ApprovalRequestedAt: d.ApprovalRequestedAt, ApprovedOn: d.ApprovedOn, ApprovalNote: d.ApprovalNote,
		ApprovalFileID: d.ApprovalFileID, FormPreparedAt: d.FormPreparedAt, AnnualRentalValue: d.AnnualRentalValue,
		Currency: d.Currency, Fee: d.Fee, FeeChargedAt: d.FeeChargedAt, SubmittedOn: d.SubmittedOn,
		SubmissionMethod: d.SubmissionMethod, SubmissionReference: d.SubmissionReference, AcknowledgedOn: d.AcknowledgedOn,
		AckReference: d.AckReference, AckFileID: d.AckFileID, Notes: d.Notes, CancelledReason: d.CancelledReason,
		Actions: declarationActions(d), CreatedAt: d.CreatedAt, UpdatedAt: d.UpdatedAt,
	}
	if item != nil {
		r.Owner = DeclarationPartyResponse{ID: d.OwnerID, Name: item.OwnerName, Salutation: item.OwnerSalutation, Code: item.OwnerCode}
		r.AssetLabel, r.AssetReference = item.AssetLabel, item.AssetAuthorityReference
	}
	if withForm && d.FormPreparedAt != nil {
		f := d.Form
		r.Form = &f
	}
	return r
}

// List returns the declarations matching the filter, with the count per status and the open declarations needing
// attention (over the same filter, every status). The status filter takes several statuses separated by commas;
// DeadlineState keeps the declarations in that deadline state.
func (s *PropertyDeclarationService) List(ctx context.Context, tenantID sharedDomain.ID, f interfaces.DeclarationListFilter) (*DeclarationListResponse, error) {
	all := f
	all.Status, all.DeadlineState, all.IncludeCancelled = "", "", true
	items, err := s.repo.List(ctx, tenantID, all)
	if err != nil {
		return nil, err
	}
	statuses := map[string]bool{}
	for _, st := range strings.Split(f.Status, ",") {
		if st = strings.TrimSpace(st); st != "" {
			statuses[st] = true
		}
	}
	today := s.today()
	out := &DeclarationListResponse{Declarations: []DeclarationResponse{}, Counts: map[string]int{}, Attention: map[string]int{}}
	for i := range items {
		d := items[i].Declaration
		out.Counts[d.Status]++
		state := d.DeadlineState(today)
		if state != domain.DeadlineOnTrack {
			out.Attention[state]++
		}
		if len(statuses) > 0 && !statuses[d.Status] {
			continue
		}
		if len(statuses) == 0 && !f.IncludeCancelled && d.Status == domain.DeclStatusCancelled {
			continue
		}
		if f.DeadlineState != "" && state != f.DeadlineState {
			continue
		}
		out.Declarations = append(out.Declarations, s.response(d, &items[i], false))
	}
	return out, nil
}

// Get returns one declaration with its form.
func (s *PropertyDeclarationService) Get(ctx context.Context, tenantID, id sharedDomain.ID) (*DeclarationResponse, error) {
	d, err := s.repo.Get(ctx, tenantID, id)
	if err != nil {
		return nil, err
	}
	if d == nil {
		return nil, domain.NewFiscalError(domain.ErrCodeDeclarationNotFound, "declaration not found")
	}
	return s.detail(ctx, tenantID, d)
}

func (s *PropertyDeclarationService) detail(ctx context.Context, tenantID sharedDomain.ID, d *domain.PropertyDeclaration) (*DeclarationResponse, error) {
	items, err := s.repo.List(ctx, tenantID, interfaces.DeclarationListFilter{DossierID: &d.DossierID, IncludeCancelled: true})
	if err != nil {
		return nil, err
	}
	for i := range items {
		if items[i].Declaration.ID == d.ID {
			r := s.response(d, &items[i], true)
			return &r, nil
		}
	}
	r := s.response(d, nil, true)
	return &r, nil
}

// --- campaigns ----------------------------------------------------------------------------------------

func (s *PropertyDeclarationService) yearRuleSet(ctx context.Context, tenantID sharedDomain.ID, year int) (*domain.RuleSet, error) {
	country, ruleSetID, err := s.repo.FiscalYearRuleSet(ctx, tenantID, year)
	if err != nil {
		return nil, err
	}
	if ruleSetID == "" {
		return nil, domain.NewFiscalError(domain.ErrCodeFiscalYearNotFound, "the fiscal year is not open")
	}
	return s.rules.RuleSetForAgency(ctx, tenantID, country, ruleSetID)
}

// declarationCategory is the declaration window category of a taxpayer, empty while the taxpayer has no type.
func declarationCategory(rs *domain.RuleSet, taxpayerType, subcategory string) string {
	if rs == nil || taxpayerType == "" {
		return ""
	}
	c, ok := rs.TaxpayerCategories.DeclarationCategoryFor(domain.TaxpayerType(taxpayerType), subcategory)
	if !ok {
		return ""
	}
	return c
}

// Campaigns lists a fiscal year's declaration categories, each with its statutory deadline and how many tax files
// already have their annual declaration.
func (s *PropertyDeclarationService) Campaigns(ctx context.Context, tenantID sharedDomain.ID, year int) (*CampaignsResponse, error) {
	rs, err := s.yearRuleSet(ctx, tenantID, year)
	if err != nil {
		return nil, err
	}
	dossiers, err := s.repo.CampaignDossiers(ctx, tenantID, year)
	if err != nil {
		return nil, err
	}
	out := &CampaignsResponse{FiscalYear: year, Categories: []CampaignCategory{}}
	byCode := map[string]*CampaignCategory{}
	for _, w := range rs.Calendar.DeclarationWindows {
		c := CampaignCategory{Code: w.TaxpayerCategory, AnnualRequired: w.AnnualRequired}
		if t, err := time.Parse("2006-01-02", w.End); err == nil {
			c.StatutoryDueDate = &t
		}
		if t, err := time.Parse("2006-01-02", w.Start); err == nil {
			c.WindowStart = &t
		}
		out.Categories = append(out.Categories, c)
	}
	for i := range out.Categories {
		byCode[out.Categories[i].Code] = &out.Categories[i]
	}
	for _, d := range dossiers {
		c, ok := byCode[declarationCategory(rs, d.TaxpayerType, d.TaxpayerSubcategory)]
		if !ok {
			out.Unclassified++
			continue
		}
		c.TaxFiles++
		if d.HasAnnual {
			c.WithDeclaration++
		}
	}
	sort.SliceStable(out.Categories, func(i, j int) bool {
		a, b := out.Categories[i].StatutoryDueDate, out.Categories[j].StatutoryDueDate
		return a != nil && (b == nil || a.Before(*b))
	})
	return out, nil
}

// StartCampaign creates the annual declaration of every open tax file of the fiscal year whose taxpayer is in the
// category and has none yet.
func (s *PropertyDeclarationService) StartCampaign(ctx context.Context, tenantID sharedDomain.ID, req StartCampaignRequest, userID sharedDomain.ID) (*StartCampaignResponse, error) {
	rs, err := s.yearRuleSet(ctx, tenantID, req.FiscalYear)
	if err != nil {
		return nil, err
	}
	if _, ok := rs.Calendar.DeclarationWindowFor(req.DeclarationCategory); !ok {
		return nil, domain.NewFiscalError(domain.ErrCodeDeclarationInvalid, "unknown declaration category")
	}
	dossiers, err := s.repo.CampaignDossiers(ctx, tenantID, req.FiscalYear)
	if err != nil {
		return nil, err
	}
	out := &StartCampaignResponse{}
	statutory, targets := domain.DeclarationDeadlines(rs, req.DeclarationCategory, domain.DeclarationKindAnnual, nil)
	for _, dd := range dossiers {
		if declarationCategory(rs, dd.TaxpayerType, dd.TaxpayerSubcategory) != req.DeclarationCategory {
			continue
		}
		if dd.HasAnnual {
			out.AlreadyStarted++
			continue
		}
		d := s.newDeclaration(tenantID, dd, domain.DeclarationKindAnnual, req.DeclarationCategory, req.RequiresOwnerApproval, userID)
		d.StatutoryDueDate, d.Targets = statutory, targets
		if err := s.repo.Create(ctx, d); err != nil {
			var fe *domain.FiscalError
			if errors.As(err, &fe) && fe.Code == domain.ErrCodeDeclarationExists {
				out.AlreadyStarted++
				continue
			}
			return out, err
		}
		out.Created++
	}
	return out, nil
}

func (s *PropertyDeclarationService) newDeclaration(tenantID sharedDomain.ID, dd interfaces.DeclarationDossier, kind, category string, approval bool, userID sharedDomain.ID) *domain.PropertyDeclaration {
	by := userID
	return &domain.PropertyDeclaration{
		ID: sharedDomain.NewID(), TenantID: tenantID, DossierID: dd.ID, TaxableAssetID: dd.AssetID,
		TaxpayerProfileID: dd.ProfileID, OwnerID: dd.OwnerID, FiscalYear: dd.FiscalYear, Kind: kind,
		Status: domain.InitialStatus(kind), DeclarationCategory: category, RequiresApproval: approval,
		Currency: dd.Currency, SubmissionMethod: domain.SubmissionPaper, CreatedBy: &by,
	}
}

// --- one declaration ----------------------------------------------------------------------------------

func parseDeclDate(v *string) (*time.Time, error) {
	if v == nil || strings.TrimSpace(*v) == "" {
		return nil, nil
	}
	t, err := time.Parse("2006-01-02", strings.TrimSpace(*v))
	if err != nil {
		return nil, domain.NewFiscalError(domain.ErrCodeDeclarationInvalid, "dates are YYYY-MM-DD")
	}
	return &t, nil
}

// Create creates one declaration on a tax file: an annual one (when the campaign was not run for it), an initial
// one (a new acquisition) or a supplementary one (a change under article 177, with its trigger).
func (s *PropertyDeclarationService) Create(ctx context.Context, tenantID sharedDomain.ID, req CreateDeclarationRequest, userID sharedDomain.ID) (*DeclarationResponse, error) {
	if !domain.IsDeclarationKind(req.Kind) {
		return nil, domain.NewFiscalError(domain.ErrCodeDeclarationInvalid, "unknown kind")
	}
	dd, err := s.repo.Dossier(ctx, tenantID, req.DossierID)
	if err != nil {
		return nil, err
	}
	if dd == nil {
		return nil, domain.NewFiscalError(domain.ErrCodeDossierNotFound, "tax file not found")
	}
	if dd.Status != "open" {
		return nil, domain.NewFiscalError(domain.ErrCodeDossierClosed, "the tax file is closed")
	}
	rs, err := s.rules.RuleSetForAgency(ctx, tenantID, dd.CountryCode, dd.RuleSetID)
	if err != nil {
		return nil, err
	}
	effective, err := parseDeclDate(req.EffectiveDate)
	if err != nil {
		return nil, err
	}
	discovery, err := parseDeclDate(req.DiscoveryDate)
	if err != nil {
		return nil, err
	}
	statutoryEntered, err := parseDeclDate(req.StatutoryDueDate)
	if err != nil {
		return nil, err
	}
	category := declarationCategory(rs, dd.TaxpayerType, dd.TaxpayerSubcategory)
	d := s.newDeclaration(tenantID, *dd, req.Kind, category, req.RequiresOwnerApproval, userID)
	d.EffectiveDate, d.Notes = effective, strings.TrimSpace(req.Notes)
	if req.Kind == domain.DeclarationKindSupplementary {
		if !knownTrigger(rs, req.Trigger) {
			return nil, domain.NewFiscalError(domain.ErrCodeDeclarationInvalid, "a supplementary declaration needs a known trigger")
		}
		if discovery == nil {
			t := s.today()
			discovery = &t
		}
		d.Trigger, d.TriggerNote, d.DiscoveryDate = req.Trigger, strings.TrimSpace(req.TriggerNote), discovery
	}
	d.StatutoryDueDate, d.Targets = domain.DeclarationDeadlines(rs, category, req.Kind, discovery)
	if statutoryEntered != nil {
		d.StatutoryDueDate = statutoryEntered
	}
	if err := s.repo.Create(ctx, d); err != nil {
		return nil, err
	}
	return s.detail(ctx, tenantID, d)
}

func knownTrigger(rs *domain.RuleSet, code string) bool {
	for _, t := range rs.SupplementaryTriggers {
		if t.Code == code {
			return true
		}
	}
	return false
}

// Update applies one workflow action.
func (s *PropertyDeclarationService) Update(ctx context.Context, tenantID, id sharedDomain.ID, req UpdateDeclarationRequest, userID sharedDomain.ID) (*DeclarationResponse, error) {
	d, err := s.repo.Get(ctx, tenantID, id)
	if err != nil {
		return nil, err
	}
	if d == nil {
		return nil, domain.NewFiscalError(domain.ErrCodeDeclarationNotFound, "declaration not found")
	}
	now := s.now().UTC()
	date, err := parseDeclDate(&req.Date)
	if err != nil {
		return nil, err
	}
	on := s.today()
	if date != nil {
		on = *date
	}
	switch req.Action {
	case "record_review":
		_, rs, err := s.dossierRules(ctx, tenantID, d)
		if err != nil {
			return nil, err
		}
		err = d.RecordReview(req.Outcome, req.Note, domain.AnnualRequired(rs, d.DeclarationCategory), now)
		if err != nil {
			return nil, err
		}
	case "prepare":
		if err := s.prepare(ctx, tenantID, d, userID); err != nil {
			return nil, err
		}
	case "set_lease":
		if d.Status != domain.DeclStatusInPreparation {
			return nil, domain.NewFiscalError(domain.ErrCodeDeclarationInvalidState, "rows change while the declaration is in preparation")
		}
		if req.Included == nil || req.LeaseID == "" {
			return nil, domain.NewFiscalError(domain.ErrCodeDeclarationInvalid, "lease_id and included are required")
		}
		if !*req.Included && strings.TrimSpace(req.Reason) == "" {
			return nil, domain.NewFiscalError(domain.ErrCodeDeclarationReasonRequired, "say why the lease is left out")
		}
		form := d.Form
		if !form.SetLeaseIncluded(req.LeaseID, *req.Included, strings.TrimSpace(req.Reason)) {
			return nil, domain.NewFiscalError(domain.ErrCodeDeclarationInvalid, "the lease is not on the form")
		}
		if err := s.applyForm(ctx, tenantID, d, form); err != nil {
			return nil, err
		}
	case "mark_ready":
		if err := d.MarkReady(now); err != nil {
			return nil, err
		}
	case "record_approval":
		if req.Approved == nil {
			return nil, domain.NewFiscalError(domain.ErrCodeDeclarationInvalid, "approved is required")
		}
		if err := d.RecordApproval(*req.Approved, on, req.Note, req.FileID); err != nil {
			return nil, err
		}
	case "set_owner_approval":
		if req.RequiresOwnerApproval == nil {
			return nil, domain.NewFiscalError(domain.ErrCodeDeclarationInvalid, "requires_owner_approval is required")
		}
		if err := d.SetRequiresApproval(*req.RequiresOwnerApproval); err != nil {
			return nil, err
		}
	case "submit":
		if err := d.Submit(on, req.Method, req.Reference, userID); err != nil {
			return nil, err
		}
		if err := s.chargeFee(ctx, tenantID, d, on, now); err != nil {
			return nil, err
		}
	case "acknowledge":
		if err := d.Acknowledge(on, req.Reference, req.FileID); err != nil {
			return nil, err
		}
	case "set_statutory_due_date":
		if err := d.SetStatutoryDueDate(date); err != nil {
			return nil, err
		}
	case "notes":
		d.Notes = strings.TrimSpace(req.Note)
	case "cancel":
		if err := d.Cancel(req.Reason); err != nil {
			return nil, err
		}
	default:
		return nil, domain.NewFiscalError(domain.ErrCodeDeclarationInvalid, "unknown action")
	}
	if err := s.repo.Save(ctx, d); err != nil {
		return nil, err
	}
	return s.detail(ctx, tenantID, d)
}

func (s *PropertyDeclarationService) dossierRules(ctx context.Context, tenantID sharedDomain.ID, d *domain.PropertyDeclaration) (*interfaces.DeclarationDossier, *domain.RuleSet, error) {
	dd, err := s.repo.Dossier(ctx, tenantID, d.DossierID)
	if err != nil {
		return nil, nil, err
	}
	if dd == nil {
		return nil, nil, domain.NewFiscalError(domain.ErrCodeDossierNotFound, "tax file not found")
	}
	rs, err := s.rules.RuleSetForAgency(ctx, tenantID, dd.CountryCode, dd.RuleSetID)
	if err != nil {
		return nil, nil, err
	}
	return dd, rs, nil
}

// prepare fills the form from MAAGI data (the rows of the year before the fiscal year, annualised) and calculates the
// fee; while preparing it refreshes them, keeping the rows the agent left out.
func (s *PropertyDeclarationService) prepare(ctx context.Context, tenantID sharedDomain.ID, d *domain.PropertyDeclaration, userID sharedDomain.ID) error {
	if d.Status != domain.DeclStatusRequired && d.Status != domain.DeclStatusInPreparation {
		return domain.NewFiscalError(domain.ErrCodeDeclarationInvalidState, "only a declaration to prepare can be prepared")
	}
	dd, err := s.repo.Dossier(ctx, tenantID, d.DossierID)
	if err != nil {
		return err
	}
	if dd == nil {
		return domain.NewFiscalError(domain.ErrCodeDossierNotFound, "tax file not found")
	}
	currency := dd.Currency
	taxpayer, err := s.repo.FormTaxpayer(ctx, tenantID, d.OwnerID)
	if err != nil {
		return err
	}
	if s.accounts != nil && d.TaxpayerProfileID != nil {
		if acct, err := s.accounts.GetAccount(ctx, *d.TaxpayerProfileID, tenantID); err == nil && acct != nil {
			taxpayer.HasAccountNumber, taxpayer.AccountNumberLast4 = acct.HasAccountNumber, acct.AccountNumberLast4
		}
	}
	props, err := s.repo.FormProperties(ctx, tenantID, d.TaxableAssetID)
	if err != nil {
		return err
	}
	leases, err := s.repo.FormLeases(ctx, tenantID, d.TaxableAssetID, d.FiscalYear-1, currency)
	if err != nil {
		return err
	}
	form := domain.DeclarationForm{
		ReferenceYear: d.FiscalYear - 1, Currency: currency, Taxpayer: taxpayer, AssetLabel: dd.AssetLabel,
		CadastralReference: dd.AssetReference, Properties: props, Leases: leases,
	}
	if d.FormPreparedAt != nil {
		form.KeepExclusions(d.Form)
	}
	d.Currency = currency
	return s.applyForm(ctx, tenantID, d, form)
}

// applyForm stores a form and recalculates the fee from its annual rental value with the agency's fee policy.
func (s *PropertyDeclarationService) applyForm(ctx context.Context, tenantID sharedDomain.ID, d *domain.PropertyDeclaration, form domain.DeclarationForm) error {
	value := form.AnnualRentalValue()
	fee := domain.DeclarationFeeCharge{}
	dd, err := s.repo.Dossier(ctx, tenantID, d.DossierID)
	if err != nil {
		return err
	}
	if dd != nil && value > 0 {
		owner := d.OwnerID
		preview, err := s.rules.PreviewDeclarationFee(ctx, tenantID, dd.CountryCode, dd.RuleSetID, value, form.Currency, &owner)
		var fe *domain.FiscalError
		switch {
		case err == nil:
			fee = domain.DeclarationFeeCharge{
				Scale: preview.Scale.InclVAT.Amount, ExclVAT: preview.Charged.ExclVAT.Amount, VAT: preview.Charged.VAT.Amount,
				Total: preview.Charged.InclVAT.Amount, Policy: string(preview.Policy.Kind),
			}
		case errors.As(err, &fe) && fe.Code == domain.ErrCodeNoFeeScale:
			// No fee scale for the country: nothing to charge.
		default:
			return err
		}
	}
	return d.Prepare(form, value, form.Currency, fee, s.now().UTC())
}

// chargeFee charges the declaration fee to the owner on submission, once (the poster is idempotent on the
// declaration).
func (s *PropertyDeclarationService) chargeFee(ctx context.Context, tenantID sharedDomain.ID, d *domain.PropertyDeclaration, on, now time.Time) error {
	if s.fees == nil || d.Fee.Total <= 0 || d.FeeChargedAt != nil {
		return nil
	}
	var propertyID *sharedDomain.ID
	if len(d.Form.Properties) > 0 {
		if id, err := sharedDomain.ParseID(d.Form.Properties[0].PropertyID); err == nil {
			propertyID = &id
		}
	}
	if err := s.fees.PostDeclarationFee(ctx, tenantID, interfaces.DeclarationFeeCharge{
		DeclarationID: d.ID, OwnerID: d.OwnerID, PropertyID: propertyID, FiscalYear: d.FiscalYear,
		AssetLabel: d.Form.AssetLabel, Total: d.Fee.Total, Currency: d.Currency, On: on,
	}); err != nil {
		return err
	}
	d.FeeChargedAt = &now
	return nil
}
