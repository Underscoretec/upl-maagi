package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"maagi/internal/modules/tax/application/interfaces"
	"maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"
)

type fakeDeclRepo struct {
	decls    map[sharedDomain.ID]*domain.PropertyDeclaration
	dossiers []interfaces.DeclarationDossier
	leases   []domain.DeclarationFormLease
}

func (f *fakeDeclRepo) Create(_ context.Context, d *domain.PropertyDeclaration) error {
	for _, x := range f.decls {
		if x.DossierID == d.DossierID && x.Kind == d.Kind && d.Kind != domain.DeclarationKindSupplementary && x.Status != domain.DeclStatusCancelled {
			return domain.NewFiscalError(domain.ErrCodeDeclarationExists, "exists")
		}
	}
	c := *d
	f.decls[d.ID] = &c
	return nil
}
func (f *fakeDeclRepo) Save(_ context.Context, d *domain.PropertyDeclaration) error {
	c := *d
	f.decls[d.ID] = &c
	return nil
}
func (f *fakeDeclRepo) Get(_ context.Context, _, id sharedDomain.ID) (*domain.PropertyDeclaration, error) {
	if d, ok := f.decls[id]; ok {
		c := *d
		return &c, nil
	}
	return nil, nil
}
func (f *fakeDeclRepo) List(_ context.Context, _ sharedDomain.ID, flt interfaces.DeclarationListFilter) ([]interfaces.DeclarationListItem, error) {
	var out []interfaces.DeclarationListItem
	for _, d := range f.decls {
		if flt.DossierID != nil && d.DossierID != *flt.DossierID {
			continue
		}
		c := *d
		out = append(out, interfaces.DeclarationListItem{Declaration: &c, OwnerName: "Owner"})
	}
	return out, nil
}
func (f *fakeDeclRepo) Dossier(_ context.Context, _, id sharedDomain.ID) (*interfaces.DeclarationDossier, error) {
	for _, d := range f.dossiers {
		if d.ID == id {
			c := d
			return &c, nil
		}
	}
	return nil, nil
}
func (f *fakeDeclRepo) CampaignDossiers(_ context.Context, _ sharedDomain.ID, _ int) ([]interfaces.DeclarationDossier, error) {
	out := []interfaces.DeclarationDossier{}
	for _, d := range f.dossiers {
		c := d
		for _, x := range f.decls {
			if x.DossierID == d.ID && x.Kind == domain.DeclarationKindAnnual && x.Status != domain.DeclStatusCancelled {
				c.HasAnnual = true
			}
		}
		out = append(out, c)
	}
	return out, nil
}
func (f *fakeDeclRepo) FiscalYearRuleSet(context.Context, sharedDomain.ID, int) (string, string, error) {
	return "CI", "ci-2027", nil
}
func (f *fakeDeclRepo) FormTaxpayer(context.Context, sharedDomain.ID, sharedDomain.ID) (domain.DeclarationFormTaxpayer, error) {
	return domain.DeclarationFormTaxpayer{Name: "SCI Test"}, nil
}
func (f *fakeDeclRepo) FormProperties(context.Context, sharedDomain.ID, sharedDomain.ID) ([]domain.DeclarationFormProperty, error) {
	return []domain.DeclarationFormProperty{{PropertyID: sharedDomain.NewID().String(), Title: "Villa"}}, nil
}
func (f *fakeDeclRepo) FormLeases(context.Context, sharedDomain.ID, sharedDomain.ID, int, string) ([]domain.DeclarationFormLease, error) {
	return append([]domain.DeclarationFormLease(nil), f.leases...), nil
}

type fakeDeclRules struct{ rs *domain.RuleSet }

func (f fakeDeclRules) RuleSetForAgency(context.Context, sharedDomain.ID, string, string) (*domain.RuleSet, error) {
	return f.rs, nil
}
func (f fakeDeclRules) PreviewDeclarationFee(_ context.Context, _ sharedDomain.ID, _, _ string, value int64, cur string, _ *sharedDomain.ID) (*FeePreviewResponse, error) {
	excl := value / 200 // 0.5%
	m := func(a int64) sharedDomain.Money { return sharedDomain.Money{Amount: a, Currency: cur} }
	charged := domain.FeeAmounts{ExclVAT: m(excl), VAT: m(excl * 18 / 100), InclVAT: m(excl + excl*18/100)}
	return &FeePreviewResponse{FeeAssessment: domain.FeeAssessment{Policy: domain.AppliedFeePolicy{FeePolicy: domain.FeePolicy{Kind: domain.FeePolicyScale}}, Scale: charged, Charged: charged}}, nil
}

type fakeFeePoster struct{ charges []interfaces.DeclarationFeeCharge }

func (f *fakeFeePoster) PostDeclarationFee(_ context.Context, _ sharedDomain.ID, c interfaces.DeclarationFeeCharge) error {
	f.charges = append(f.charges, c)
	return nil
}

func declTestRuleSet() *domain.RuleSet {
	return &domain.RuleSet{
		TaxpayerCategories: domain.TaxpayerCategories{
			{Code: "individual", DeclarationCategory: "individual"},
			{Code: "legal_entity", DeclarationCategory: "legal_entity"},
		},
		Calendar: domain.RuleCalendar{DeclarationWindows: []domain.DeclarationWindow{
			{TaxpayerCategory: "individual", Start: "2026-10-01", End: "2026-11-15"},
			{TaxpayerCategory: "legal_entity", Start: "2027-01-15", End: "2027-01-15", AnnualRequired: true},
		}},
		InternalCalendar: domain.InternalCalendar{SupplementaryInternalDay: 30, Targets: []domain.InternalTarget{
			{TaxpayerCategory: "legal_entity", Step: domain.StepFiling, Date: "2027-01-10"},
		}},
		SupplementaryTriggers: []domain.SupplementaryTrigger{{Code: "rental_value_change"}},
	}
}

func TestDeclarationCampaignAndFiling(t *testing.T) {
	ctx, tenant, user := context.Background(), sharedDomain.NewID(), sharedDomain.NewID()
	company := interfaces.DeclarationDossier{ID: sharedDomain.NewID(), AssetID: sharedDomain.NewID(), OwnerID: sharedDomain.NewID(),
		Status: "open", Currency: "XOF", FiscalYear: 2027, CountryCode: "CI", RuleSetID: "ci-2027", TaxpayerType: "legal_entity"}
	person := company
	person.ID, person.TaxpayerType = sharedDomain.NewID(), "individual"
	unknown := company
	unknown.ID, unknown.TaxpayerType = sharedDomain.NewID(), ""
	repo := &fakeDeclRepo{decls: map[sharedDomain.ID]*domain.PropertyDeclaration{}, dossiers: []interfaces.DeclarationDossier{company, person, unknown},
		leases: []domain.DeclarationFormLease{
			{LeaseID: "l1", MonthlyRent: 250_000, AnnualRent: 3_000_000, Included: true},
			{LeaseID: "l2", MonthlyRent: 100_000, AnnualRent: 1_200_000, Included: true},
		}}
	poster := &fakeFeePoster{}
	svc := NewPropertyDeclarationService(repo, fakeDeclRules{rs: declTestRuleSet()}, nil, poster)
	svc.now = func() time.Time { return time.Date(2026, 12, 28, 9, 0, 0, 0, time.UTC) }

	camp, err := svc.Campaigns(ctx, tenant, 2027)
	if err != nil || camp.Unclassified != 1 || camp.Categories[0].Code != "individual" {
		t.Fatalf("campaigns: %v %+v", err, camp)
	}
	res, err := svc.StartCampaign(ctx, tenant, StartCampaignRequest{FiscalYear: 2027, DeclarationCategory: "legal_entity"}, user)
	if err != nil || res.Created != 1 {
		t.Fatalf("start: %v %+v", err, res)
	}
	again, _ := svc.StartCampaign(ctx, tenant, StartCampaignRequest{FiscalYear: 2027, DeclarationCategory: "legal_entity"}, user)
	if again.Created != 0 || again.AlreadyStarted != 1 {
		t.Fatalf("start again: %+v", again)
	}
	list, _ := svc.List(ctx, tenant, interfaces.DeclarationListFilter{})
	d := list.Declarations[0]
	if d.StatutoryDueDate == nil || d.StatutoryDueDate.Format("2006-01-02") != "2027-01-15" || d.InternalTargets.Filing == nil {
		t.Fatalf("deadlines: %+v", d)
	}

	if _, err := svc.Update(ctx, tenant, d.ID, UpdateDeclarationRequest{Action: "record_review", Outcome: domain.ReviewOutcomeReviewOnly}, user); declErrCode(err) != domain.ErrCodeDeclarationFilingRequired {
		t.Fatalf("company review only: %v", err)
	}
	step := func(req UpdateDeclarationRequest) *DeclarationResponse {
		t.Helper()
		r, err := svc.Update(ctx, tenant, d.ID, req, user)
		if err != nil {
			t.Fatalf("%s: %v", req.Action, err)
		}
		return r
	}
	step(UpdateDeclarationRequest{Action: "record_review", Outcome: domain.ReviewOutcomeRequired})
	r := step(UpdateDeclarationRequest{Action: "prepare"})
	if r.AnnualRentalValue != 4_200_000 || r.Form == nil || r.Form.ReferenceYear != 2026 || r.Fee.ExclVAT != 21_000 {
		t.Fatalf("prepared: %d %+v", r.AnnualRentalValue, r.Fee)
	}
	if _, err := svc.Update(ctx, tenant, d.ID, UpdateDeclarationRequest{Action: "set_lease", LeaseID: "l2", Included: boolPtr(false)}, user); declErrCode(err) != domain.ErrCodeDeclarationReasonRequired {
		t.Fatalf("exclude without reason: %v", err)
	}
	r = step(UpdateDeclarationRequest{Action: "set_lease", LeaseID: "l2", Included: boolPtr(false), Reason: "owner-occupied"})
	if r.AnnualRentalValue != 3_000_000 || r.Fee.ExclVAT != 15_000 {
		t.Fatalf("excluded: %d %+v", r.AnnualRentalValue, r.Fee)
	}
	r = step(UpdateDeclarationRequest{Action: "prepare"})
	if r.AnnualRentalValue != 3_000_000 {
		t.Fatalf("refresh kept the exclusion: %d", r.AnnualRentalValue)
	}
	r = step(UpdateDeclarationRequest{Action: "mark_ready"})
	if r.Status != domain.DeclStatusReady {
		t.Fatalf("ready: %s", r.Status)
	}
	r = step(UpdateDeclarationRequest{Action: "submit", Date: "2027-01-08", Reference: "DGI-001"})
	if r.Status != domain.DeclStatusSubmitted || r.FeeChargedAt == nil || len(poster.charges) != 1 || poster.charges[0].Total != r.Fee.Total {
		t.Fatalf("submitted: %s %v %+v", r.Status, r.FeeChargedAt, poster.charges)
	}
	r = step(UpdateDeclarationRequest{Action: "acknowledge", Date: "2027-01-09", Reference: "AR-1"})
	if r.Status != domain.DeclStatusAcknowledged || len(r.Actions) != 0 {
		t.Fatalf("acknowledged: %s %v", r.Status, r.Actions)
	}
}

func TestSupplementaryDeclarationNeedsATrigger(t *testing.T) {
	ctx, tenant, user := context.Background(), sharedDomain.NewID(), sharedDomain.NewID()
	dd := interfaces.DeclarationDossier{ID: sharedDomain.NewID(), AssetID: sharedDomain.NewID(), OwnerID: sharedDomain.NewID(),
		Status: "open", Currency: "XOF", FiscalYear: 2027, TaxpayerType: "individual"}
	repo := &fakeDeclRepo{decls: map[sharedDomain.ID]*domain.PropertyDeclaration{}, dossiers: []interfaces.DeclarationDossier{dd}}
	svc := NewPropertyDeclarationService(repo, fakeDeclRules{rs: declTestRuleSet()}, nil, nil)
	svc.now = func() time.Time { return time.Date(2027, 2, 1, 9, 0, 0, 0, time.UTC) }
	if _, err := svc.Create(ctx, tenant, CreateDeclarationRequest{DossierID: dd.ID, Kind: domain.DeclarationKindSupplementary, Trigger: "nope"}, user); declErrCode(err) != domain.ErrCodeDeclarationInvalid {
		t.Fatalf("unknown trigger: %v", err)
	}
	r, err := svc.Create(ctx, tenant, CreateDeclarationRequest{DossierID: dd.ID, Kind: domain.DeclarationKindSupplementary, Trigger: "rental_value_change", RequiresOwnerApproval: true}, user)
	if err != nil {
		t.Fatal(err)
	}
	if r.Status != domain.DeclStatusRequired || r.StatutoryDueDate != nil || r.InternalTargets.Filing == nil || r.InternalTargets.Filing.Format("2006-01-02") != "2027-03-03" || !r.RequiresOwnerApproval {
		t.Fatalf("supplementary: %+v", r)
	}
	if r.DeadlineState != domain.DeadlineOnTrack {
		t.Fatalf("deadline: %s", r.DeadlineState)
	}
}

func boolPtr(b bool) *bool { return &b }

func declErrCode(err error) string {
	var fe *domain.FiscalError
	if errors.As(err, &fe) {
		return fe.Code
	}
	return ""
}

func TestDeclarationListFiltersAndAttention(t *testing.T) {
	ctx, tenant := context.Background(), sharedDomain.NewID()
	day := func(s string) *time.Time { d, _ := time.Parse("2006-01-02", s); return &d }
	decl := func(status string, statutory, filing *time.Time) *domain.PropertyDeclaration {
		return &domain.PropertyDeclaration{ID: sharedDomain.NewID(), DossierID: sharedDomain.NewID(), Kind: domain.DeclarationKindAnnual,
			Status: status, StatutoryDueDate: statutory, Targets: domain.DeclarationTargets{Preparation: filing, Approval: filing, Filing: filing}}
	}
	overdue := decl(domain.DeclStatusInPreparation, day("2027-01-15"), nil)
	late := decl(domain.DeclStatusRequired, day("2027-03-01"), day("2027-01-20"))
	fine := decl(domain.DeclStatusAwaitingApproval, day("2027-03-01"), day("2027-02-20"))
	filed := decl(domain.DeclStatusSubmitted, day("2027-01-15"), nil)
	repo := &fakeDeclRepo{decls: map[sharedDomain.ID]*domain.PropertyDeclaration{overdue.ID: overdue, late.ID: late, fine.ID: fine, filed.ID: filed}}
	svc := NewPropertyDeclarationService(repo, fakeDeclRules{rs: declTestRuleSet()}, nil, nil)
	svc.now = func() time.Time { return time.Date(2027, 2, 1, 9, 0, 0, 0, time.UTC) }

	all, err := svc.List(ctx, tenant, interfaces.DeclarationListFilter{})
	if err != nil || len(all.Declarations) != 4 {
		t.Fatalf("all: %v %d", err, len(all.Declarations))
	}
	if all.Attention[domain.DeadlineLegallyOverdue] != 1 || all.Attention[domain.DeadlinePastInternal] != 1 {
		t.Fatalf("attention: %+v", all.Attention)
	}
	two, _ := svc.List(ctx, tenant, interfaces.DeclarationListFilter{Status: "declaration_required, in_preparation"})
	if len(two.Declarations) != 2 || two.Counts[domain.DeclStatusSubmitted] != 1 {
		t.Fatalf("several statuses: %d %+v", len(two.Declarations), two.Counts)
	}
	od, _ := svc.List(ctx, tenant, interfaces.DeclarationListFilter{DeadlineState: domain.DeadlineLegallyOverdue})
	if len(od.Declarations) != 1 || od.Declarations[0].ID != overdue.ID || od.Attention[domain.DeadlinePastInternal] != 1 {
		t.Fatalf("overdue: %+v", od)
	}
}
