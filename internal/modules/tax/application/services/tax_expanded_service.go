package services

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"maagi/internal/modules/tax/application/interfaces"
	"maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// tax_expanded_service.go — the expanded tax service (property tax redesign P0.5e). The agency sells, on top of paying
// the tax, the reconstruction of a taxpayer's history, visits to the tax office to collect documents, certificates and
// representation. Its prices start at zero (RG9); an owner is charged only for the services they signed for (with
// the tax engagement or an amendment), at the price they signed. Each piece of work done is recorded once — a
// certificate when it is recorded with its file, a visit when the visit sheet is marked done, the others by the agent —
// and becomes an owner charge, deducted on the next owner statement like the yearly fee, when it has a price. Work at
// zero is still recorded: the agency report shows the work done, the fees and the time spent on tax tasks per owner.

// TaxServiceCharge is a piece of work charged to the owner.
type TaxServiceCharge struct {
	ItemID  sharedDomain.ID
	OwnerID sharedDomain.ID
	// PropertyID is a property of the owner's tax files: the owner statement lists the charge with it.
	PropertyID  sharedDomain.ID
	Service     string
	Amount      int64
	Currency    string
	Description string
	PerformedOn time.Time
}

// TaxServiceChargePoster posts the charge (the financial module: an agency fee on the owner's account, once per
// piece of work) and returns its transaction.
type TaxServiceChargePoster interface {
	PostTaxServiceCharge(ctx context.Context, tenantID sharedDomain.ID, c TaxServiceCharge) (sharedDomain.ID, error)
}

// TaxExpandedService manages prices, the services owners signed for and the work done.
type TaxExpandedService struct {
	repo    interfaces.TaxServiceRepository
	country TenantCountryResolver
	poster  TaxServiceChargePoster
	now     func() time.Time
}

// NewTaxExpandedService builds the service; poster may be nil (work is recorded, nothing is charged).
func NewTaxExpandedService(repo interfaces.TaxServiceRepository, country TenantCountryResolver, poster TaxServiceChargePoster) *TaxExpandedService {
	return &TaxExpandedService{repo: repo, country: country, poster: poster, now: time.Now}
}

func (s *TaxExpandedService) currency(ctx context.Context, tenantID sharedDomain.ID) string {
	return tenantCurrency(ctx, s.country, tenantID)
}

// TaxServiceResponse is a service of the catalog with a price.
type TaxServiceResponse struct {
	Service  string     `json:"service"`
	Unit     string     `json:"unit"`
	Amount   int64      `json:"amount"`
	Currency string     `json:"currency"`
	Signed   bool       `json:"signed,omitempty"`
	SignedOn *time.Time `json:"signed_on,omitempty"`
}

// Prices returns every service with the agency's default price (zero when not set).
func (s *TaxExpandedService) Prices(ctx context.Context, tenantID sharedDomain.ID) ([]TaxServiceResponse, error) {
	rows, err := s.repo.Prices(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	set := map[string]interfaces.TaxServicePrice{}
	for _, r := range rows {
		set[r.Service] = r
	}
	cur := s.currency(ctx, tenantID)
	out := make([]TaxServiceResponse, 0, len(domain.TaxServices))
	for _, d := range domain.TaxServices {
		p := TaxServiceResponse{Service: d.Code, Unit: d.Unit, Currency: cur}
		if r, ok := set[d.Code]; ok {
			p.Amount = r.Amount
		}
		out = append(out, p)
	}
	return out, nil
}

// ServicePrice is a service and its price, in minor units.
type ServicePrice struct {
	Service string `json:"service" validate:"required,max=60"`
	Amount  int64  `json:"amount" validate:"min=0"`
}

// SetPricesRequest sets the agency's default prices.
type SetPricesRequest struct {
	Prices []ServicePrice `json:"prices" validate:"required,max=20,dive"`
}

func checkServices(prices []ServicePrice) error {
	seen := map[string]bool{}
	for _, p := range prices {
		if _, ok := domain.TaxServiceUnit(p.Service); !ok {
			return domain.NewFiscalError(domain.ErrCodeServiceUnknown, "unknown service").WithData("service", p.Service)
		}
		if p.Amount < 0 || seen[p.Service] {
			return domain.NewFiscalError(domain.ErrCodeServiceInvalid, "a price per service, zero or more").WithData("service", p.Service)
		}
		seen[p.Service] = true
	}
	return nil
}

// SetPrices stores the agency's default prices.
func (s *TaxExpandedService) SetPrices(ctx context.Context, tenantID sharedDomain.ID, req SetPricesRequest, by sharedDomain.ID) ([]TaxServiceResponse, error) {
	if err := checkServices(req.Prices); err != nil {
		return nil, err
	}
	cur := s.currency(ctx, tenantID)
	rows := make([]interfaces.TaxServicePrice, 0, len(req.Prices))
	for _, p := range req.Prices {
		rows = append(rows, interfaces.TaxServicePrice{Service: p.Service, Amount: p.Amount, Currency: cur})
	}
	if err := s.repo.SetPrices(ctx, tenantID, rows, by, s.now().UTC()); err != nil {
		return nil, err
	}
	return s.Prices(ctx, tenantID)
}

// OwnerServicesResponse is what an owner signed for, every service listed with the agency's price when not signed.
type OwnerServicesResponse struct {
	OwnerID  sharedDomain.ID      `json:"owner_id"`
	SignedOn *time.Time           `json:"signed_on,omitempty"`
	Services []TaxServiceResponse `json:"services"`
}

// OwnerServices returns what the owner signed for.
func (s *TaxExpandedService) OwnerServices(ctx context.Context, tenantID, ownerID sharedDomain.ID) (*OwnerServicesResponse, error) {
	defaults, err := s.Prices(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	signed, err := s.repo.OwnerServices(ctx, tenantID, ownerID)
	if err != nil {
		return nil, err
	}
	bySvc := map[string]interfaces.TaxServicePrice{}
	out := &OwnerServicesResponse{OwnerID: ownerID, Services: []TaxServiceResponse{}}
	for _, sv := range signed {
		bySvc[sv.Service] = sv
		if sv.SignedOn != nil && (out.SignedOn == nil || sv.SignedOn.After(*out.SignedOn)) {
			out.SignedOn = sv.SignedOn
		}
	}
	for _, d := range defaults {
		if sv, ok := bySvc[d.Service]; ok {
			d.Amount, d.Signed, d.SignedOn = sv.Amount, true, sv.SignedOn
		}
		out.Services = append(out.Services, d)
	}
	return out, nil
}

// SetOwnerServicesRequest records what the owner signed for (with the engagement or an amendment), replacing what was
// recorded. An empty list: the owner signed for none.
type SetOwnerServicesRequest struct {
	OwnerID  sharedDomain.ID `json:"owner_id" validate:"required"`
	SignedOn *time.Time      `json:"signed_on"`
	Services []ServicePrice  `json:"services" validate:"max=20,dive"`
}

// SetOwnerServices records what the owner signed for.
func (s *TaxExpandedService) SetOwnerServices(ctx context.Context, tenantID sharedDomain.ID, req SetOwnerServicesRequest, by sharedDomain.ID) (*OwnerServicesResponse, error) {
	if err := checkServices(req.Services); err != nil {
		return nil, err
	}
	signed := dayPtr(req.SignedOn)
	if len(req.Services) > 0 && signed == nil {
		return nil, domain.NewFiscalError(domain.ErrCodeServiceInvalid, "give the date the owner signed")
	}
	cur := s.currency(ctx, tenantID)
	rows := make([]interfaces.TaxServicePrice, 0, len(req.Services))
	for _, p := range req.Services {
		rows = append(rows, interfaces.TaxServicePrice{Service: p.Service, Amount: p.Amount, Currency: cur, SignedOn: signed})
	}
	if err := s.repo.ReplaceOwnerServices(ctx, tenantID, req.OwnerID, rows, by, s.now().UTC()); err != nil {
		return nil, err
	}
	return s.OwnerServices(ctx, tenantID, req.OwnerID)
}

// --- Work done ------------------------------------------------------------------------------------------------------

// TaxServiceItemResponse is a piece of work done for an owner.
type TaxServiceItemResponse struct {
	ID                sharedDomain.ID  `json:"id"`
	OwnerID           sharedDomain.ID  `json:"owner_id"`
	TaxpayerProfileID *sharedDomain.ID `json:"taxpayer_profile_id,omitempty"`
	Service           string           `json:"service"`
	FiscalYear        int              `json:"fiscal_year"`
	Quantity          int              `json:"quantity"`
	UnitAmount        int64            `json:"unit_amount"`
	Amount            int64            `json:"amount"`
	Currency          string           `json:"currency"`
	Description       string           `json:"description"`
	PerformedOn       time.Time        `json:"performed_on"`
	Charged           bool             `json:"charged"`
	CreatedAt         time.Time        `json:"created_at"`
}

func serviceItemResponse(it domain.TaxServiceItem) TaxServiceItemResponse {
	return TaxServiceItemResponse{ID: it.ID, OwnerID: it.OwnerID, TaxpayerProfileID: it.TaxpayerProfileID, Service: it.Service, FiscalYear: it.FiscalYear,
		Quantity: it.Quantity, UnitAmount: it.UnitAmount, Amount: it.Amount, Currency: it.Currency, Description: it.Description,
		PerformedOn: it.PerformedOn, Charged: it.TransactionID != nil, CreatedAt: it.CreatedAt}
}

// RecordWorkRequest records work done. SourceKey makes it once (empty: each request is new work).
type RecordWorkRequest struct {
	OwnerID           sharedDomain.ID  `json:"owner_id" validate:"required"`
	TaxpayerProfileID *sharedDomain.ID `json:"taxpayer_profile_id"`
	Service           string           `json:"service" validate:"required,max=60"`
	Quantity          int              `json:"quantity" validate:"omitempty,min=1,max=100"`
	Description       string           `json:"description" validate:"omitempty,max=500"`
	PerformedOn       *time.Time       `json:"performed_on"`
	SourceKey         string           `json:"-"`
}

// RecordWork records a piece of work and charges it to the owner when they signed for the service (at the price they
// signed, from the day they signed). The same work (owner, service, source) is recorded once; created is false then.
func (s *TaxExpandedService) RecordWork(ctx context.Context, tenantID sharedDomain.ID, req RecordWorkRequest, by *sharedDomain.ID) (*TaxServiceItemResponse, bool, error) {
	if _, ok := domain.TaxServiceUnit(req.Service); !ok {
		return nil, false, domain.NewFiscalError(domain.ErrCodeServiceUnknown, "unknown service").WithData("service", req.Service)
	}
	if req.Quantity <= 0 {
		req.Quantity = 1
	}
	now := s.now().UTC()
	performed := dayPtr(req.PerformedOn)
	if performed == nil {
		today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
		performed = &today
	}
	if performed.After(now) {
		return nil, false, domain.NewFiscalError(domain.ErrCodeServiceInvalid, "the work cannot be in the future")
	}
	price := int64(0)
	signed, err := s.repo.OwnerServices(ctx, tenantID, req.OwnerID)
	if err != nil {
		return nil, false, err
	}
	for _, sv := range signed {
		if sv.Service == req.Service && (sv.SignedOn == nil || !performed.Before(*sv.SignedOn)) {
			price = sv.Amount
		}
	}
	id := sharedDomain.NewID()
	source := strings.TrimSpace(req.SourceKey)
	if source == "" {
		source = "manual:" + id.String()
	}
	it := &domain.TaxServiceItem{ID: id, TenantID: tenantID, OwnerID: req.OwnerID, TaxpayerProfileID: req.TaxpayerProfileID, Service: req.Service,
		FiscalYear: performed.Year(), Quantity: req.Quantity, UnitAmount: price, Amount: price * int64(req.Quantity), Currency: s.currency(ctx, tenantID),
		Description: strings.TrimSpace(req.Description), SourceKey: source, PerformedOn: *performed, CreatedBy: by, CreatedAt: now}
	created, err := s.repo.InsertItem(ctx, it)
	if err != nil {
		return nil, false, err
	}
	if !created {
		return nil, false, nil
	}
	if it.Amount > 0 && s.poster != nil {
		property, err := s.repo.OwnerTaxProperty(ctx, tenantID, it.OwnerID, it.TaxpayerProfileID)
		if err == nil && property == nil {
			err = domain.NewFiscalError(domain.ErrCodeServiceNoProperty, "the owner has no tax file with a property to charge the work to")
		}
		if err != nil {
			_, _ = s.repo.DeleteItem(ctx, tenantID, it.ID)
			return nil, false, err
		}
		txID, err := s.poster.PostTaxServiceCharge(ctx, tenantID, TaxServiceCharge{ItemID: it.ID, OwnerID: it.OwnerID, PropertyID: *property, Service: it.Service,
			Amount: it.Amount, Currency: it.Currency, Description: it.Description, PerformedOn: it.PerformedOn})
		if err != nil {
			_, _ = s.repo.DeleteItem(ctx, tenantID, it.ID)
			return nil, false, fmt.Errorf("charge the owner: %w", err)
		}
		if err := s.repo.SetItemTransaction(ctx, tenantID, it.ID, txID); err != nil {
			return nil, false, err
		}
		it.TransactionID = &txID
	}
	res := serviceItemResponse(*it)
	return &res, true, nil
}

// DeleteWork removes work recorded by mistake, while it is not charged (a charge is reversed in the finances).
func (s *TaxExpandedService) DeleteWork(ctx context.Context, tenantID, id sharedDomain.ID) error {
	it, err := s.repo.GetItem(ctx, tenantID, id)
	if err != nil {
		return err
	}
	if it == nil {
		return domain.NewFiscalError(domain.ErrCodeServiceItemNotFound, "work not found")
	}
	if it.TransactionID != nil {
		return domain.NewFiscalError(domain.ErrCodeServiceItemCharged, "the work is charged; reverse the charge in the finances")
	}
	ok, err := s.repo.DeleteItem(ctx, tenantID, id)
	if err != nil {
		return err
	}
	if !ok {
		return domain.NewFiscalError(domain.ErrCodeServiceItemCharged, "the work is charged")
	}
	return nil
}

// Work returns the work done, of an owner and year when given.
func (s *TaxExpandedService) Work(ctx context.Context, tenantID sharedDomain.ID, ownerID *sharedDomain.ID, year *int) ([]TaxServiceItemResponse, error) {
	rows, err := s.repo.Items(ctx, tenantID, ownerID, year)
	if err != nil {
		return nil, err
	}
	out := make([]TaxServiceItemResponse, 0, len(rows))
	for _, r := range rows {
		out = append(out, serviceItemResponse(r))
	}
	return out, nil
}

// RecordCertificate records a certificate obtained for an owner (once per certificate).
func (s *TaxExpandedService) RecordCertificate(ctx context.Context, tenantID, ownerID, profileID, certificateID sharedDomain.ID, description string,
	issuedOn *time.Time, by *sharedDomain.ID) error {
	_, _, err := s.RecordWork(ctx, tenantID, RecordWorkRequest{OwnerID: ownerID, TaxpayerProfileID: &profileID, Service: domain.ServiceCertificate,
		Description: description, PerformedOn: issuedOn, SourceKey: "certificate:" + certificateID.String()}, by)
	return err
}

// RecordVisit records a visit to the tax office for an owner (once per owner, post and day).
func (s *TaxExpandedService) RecordVisit(ctx context.Context, tenantID, ownerID, profileID sharedDomain.ID, post string, visitedOn time.Time, documents int,
	by *sharedDomain.ID) (bool, error) {
	label := post
	if label == "" {
		label = "—"
	}
	_, created, err := s.RecordWork(ctx, tenantID, RecordWorkRequest{OwnerID: ownerID, TaxpayerProfileID: &profileID, Service: domain.ServiceCollection,
		Description: fmt.Sprintf("Visite à la recette %s (%d documents)", label, documents), PerformedOn: &visitedOn,
		SourceKey: fmt.Sprintf("visit:%s:%s", post, visitedOn.Format("2006-01-02"))}, by)
	return created, err
}

// --- Agency report --------------------------------------------------------------------------------------------------

// TaxServiceReportRow is one owner's year: the work done per service, the fees charged, the time on tax tasks.
type TaxServiceReportRow struct {
	OwnerID   *sharedDomain.ID `json:"owner_id,omitempty"`
	OwnerName string           `json:"owner_name"`
	// OwnerSalutation is the person's title code (none for a company).
	OwnerSalutation string         `json:"owner_salutation"`
	OwnerCode       string         `json:"owner_code"`
	Work            map[string]int `json:"work"`
	Fees            int64          `json:"fees"`
	Minutes         int64          `json:"minutes"`
	TasksDone       int64          `json:"tasks_done"`
	FeePerHour      int64          `json:"fee_per_hour"`
	Unassigned      bool           `json:"unassigned,omitempty"`
}

// TaxServiceReport is the agency's report of the expanded service for a year.
type TaxServiceReport struct {
	FiscalYear int                   `json:"fiscal_year"`
	Currency   string                `json:"currency"`
	Rows       []TaxServiceReportRow `json:"rows"`
	Fees       int64                 `json:"fees"`
	Minutes    int64                 `json:"minutes"`
}

// Report returns, per owner, the work done in the year, the fees charged and the time spent on tax tasks (tasks
// naming no owner, as a tax office visit for many, in one row of their own).
func (s *TaxExpandedService) Report(ctx context.Context, tenantID sharedDomain.ID, year int) (*TaxServiceReport, error) {
	items, err := s.repo.Items(ctx, tenantID, nil, &year)
	if err != nil {
		return nil, err
	}
	minutes, err := s.repo.TaskMinutes(ctx, tenantID, year)
	if err != nil {
		return nil, err
	}
	rows := map[string]*TaxServiceReportRow{}
	row := func(key string) *TaxServiceReportRow {
		if r, ok := rows[key]; ok {
			return r
		}
		r := &TaxServiceReportRow{Work: map[string]int{}}
		if id, err := sharedDomain.ParseID(key); err == nil {
			r.OwnerID = &id
		} else {
			r.Unassigned = true
		}
		rows[key] = r
		return r
	}
	out := &TaxServiceReport{FiscalYear: year, Currency: s.currency(ctx, tenantID), Rows: []TaxServiceReportRow{}}
	for _, it := range items {
		r := row(it.OwnerID.String())
		r.Work[it.Service] += it.Quantity
		if it.TransactionID != nil {
			r.Fees += it.Amount
			out.Fees += it.Amount
		}
	}
	for _, m := range minutes {
		r := row(m.OwnerID)
		r.Minutes += m.Minutes
		r.TasksDone += m.Done
		out.Minutes += m.Minutes
	}
	var ids []sharedDomain.ID
	for _, r := range rows {
		if r.OwnerID != nil {
			ids = append(ids, *r.OwnerID)
		}
	}
	names, err := s.repo.OwnerNames(ctx, tenantID, ids)
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		if r.OwnerID != nil {
			r.OwnerName, r.OwnerSalutation, r.OwnerCode = names[*r.OwnerID].Name, names[*r.OwnerID].Salutation, names[*r.OwnerID].Code
		}
		if r.Minutes > 0 {
			r.FeePerHour = r.Fees * 60 / r.Minutes
		}
		out.Rows = append(out.Rows, *r)
	}
	sort.SliceStable(out.Rows, func(i, j int) bool {
		if out.Rows[i].Unassigned != out.Rows[j].Unassigned {
			return !out.Rows[i].Unassigned
		}
		return out.Rows[i].OwnerName < out.Rows[j].OwnerName
	})
	return out, nil
}
