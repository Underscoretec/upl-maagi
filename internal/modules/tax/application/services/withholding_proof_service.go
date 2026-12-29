package services

import (
	"context"
	"strconv"
	"strings"
	"time"

	"maagi/internal/modules/tax/application/interfaces"
	"maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// withholding_proof_service.go — proof of renter withholding (property tax redesign §6.2 part 5, P1.1
// WH-c). Proof requests are derived from the rent invoices that carry a rent_withholding line: one per
// lease, owner and owner instalment date. Deriving is idempotent, so every list refreshes them; the
// agency then attaches the renter's documents and verifies them.

// WithholdingProofService manages renter withholding proof requests.
type WithholdingProofService struct {
	repo    interfaces.WithholdingProofRepository
	reader  interfaces.WithheldRentReader
	country TenantCountryResolver
	credits interfaces.TaxCreditRepository
	// replacer lets a credit take over the opening payment of a DGI account statement (P0.4f, F2); nil leaves it.
	replacer interfaces.OpeningPaymentReplacer
	requests *withholdingRequests
	applied  AppliedWithholdingReader // nil: no dgi_statement flag (P0.5d2)
	now      func() time.Time
}

// WithCredits wires the credit store: a verified proof then becomes credits on the owner's tax (one per
// fiscal year of the rent it covers) and the request is credited. Unset, verification stops at verified.
func (s *WithholdingProofService) WithCredits(c interfaces.TaxCreditRepository) *WithholdingProofService {
	s.credits = c
	return s
}

// WithOpeningPaymentReplacer wires what a credit does to the opening payment a DGI account statement wrote for the
// same tax: the credit stands for it, so the opening payment gives way instead of counting twice (F2).
func (s *WithholdingProofService) WithOpeningPaymentReplacer(r interfaces.OpeningPaymentReplacer) *WithholdingProofService {
	s.replacer = r
	return s
}

// WithholdingProofCredit is a credit a verified proof gave the owner.
type WithholdingProofCredit struct {
	FiscalYear int    `json:"fiscal_year"`
	Amount     int64  `json:"amount"`
	Currency   string `json:"currency"`
}

// NewWithholdingProofService wires the service.
func NewWithholdingProofService(repo interfaces.WithholdingProofRepository, reader interfaces.WithheldRentReader, country TenantCountryResolver) *WithholdingProofService {
	return &WithholdingProofService{repo: repo, reader: reader, country: country, now: time.Now}
}

// WithholdingProofInvoice is one withheld rent invoice of a proof request.
type WithholdingProofInvoice struct {
	InvoiceID     sharedDomain.ID `json:"invoice_id"`
	InvoiceNumber string          `json:"invoice_number"`
	PeriodStart   string          `json:"period_start"`
	PeriodEnd     string          `json:"period_end"`
	Amount        int64           `json:"amount"`
}

// WithholdingProofDocumentResponse is one document of a proof request.
type WithholdingProofDocumentResponse struct {
	ID           sharedDomain.ID `json:"id"`
	ProofCode    string          `json:"proof_code"`
	FileID       sharedDomain.ID `json:"file_id"`
	Reference    string          `json:"reference"`
	Amount       *int64          `json:"amount,omitempty"`
	DocumentDate *string         `json:"document_date,omitempty"`
	UploadedBy   sharedDomain.ID `json:"uploaded_by"`
	CreatedAt    time.Time       `json:"created_at"`
}

// WithholdingProofResponse is a proof request as the API returns it.
type WithholdingProofResponse struct {
	ID          sharedDomain.ID  `json:"id"`
	LeaseID     sharedDomain.ID  `json:"lease_id"`
	LeaseNumber string           `json:"lease_number,omitempty"`
	OwnerID     sharedDomain.ID  `json:"owner_id"`
	OwnerName   string           `json:"owner_name,omitempty"`
	RenterID    *sharedDomain.ID `json:"renter_id,omitempty"`
	RenterName  string           `json:"renter_name,omitempty"`
	// RenterTaxNumber is the renter's tax number, empty when not recorded (the withholding screens ask
	// for it).
	RenterTaxNumber string                             `json:"renter_tax_number,omitempty"`
	PropertyID      *sharedDomain.ID                   `json:"property_id,omitempty"`
	PropertyName    string                             `json:"property_name,omitempty"`
	DueDate         string                             `json:"due_date"`
	PeriodFrom      string                             `json:"period_from"`
	PeriodTo        string                             `json:"period_to"`
	Amount          int64                              `json:"amount"`
	Currency        string                             `json:"currency"`
	InvoiceCount    int                                `json:"invoice_count"`
	Status          domain.WithholdingProofStatus      `json:"status"`
	Overdue         bool                               `json:"overdue"`
	VerifiedAt      *time.Time                         `json:"verified_at,omitempty"`
	VerifiedBy      *sharedDomain.ID                   `json:"verified_by,omitempty"`
	RequestedAt     *time.Time                         `json:"requested_at,omitempty"`
	Required        []string                           `json:"required_proofs"`
	Documents       []WithholdingProofDocumentResponse `json:"documents"`
	Invoices        []WithholdingProofInvoice          `json:"invoices,omitempty"`
	Credits         []WithholdingProofCredit           `json:"credits,omitempty"`
	Requests        []WithholdingProofRequestResponse  `json:"requests,omitempty"`
	// DgiStatement is set when a recorded DGI account statement of the owner lists, in Part 3, withholding by this
	// renter (same taxpayer number) for the proof's fiscal year. It is information for the agency; verifying the
	// proof still needs the renter's documents (P0.5d2).
	DgiStatement *WithholdingDgiStatement `json:"dgi_statement,omitempty"`
}

// WithholdingProofRequestResponse is one message of an official request.
type WithholdingProofRequestResponse struct {
	Channel   string    `json:"channel"`
	SentTo    string    `json:"sent_to"`
	Status    string    `json:"status"` // sent | failed
	Manual    bool      `json:"manual"`
	CreatedAt time.Time `json:"created_at"`
}

// WithholdingProofPage is a page of proof requests.
type WithholdingProofPage struct {
	Items      []WithholdingProofResponse `json:"items"`
	Total      int64                      `json:"total"`
	Unresolved int                        `json:"unresolved"` // withheld invoices whose due date could not be worked out
}

// AddWithholdingProofDocumentInput is a document to attach.
type AddWithholdingProofDocumentInput struct {
	ProofCode    string     `json:"proof_code"`
	FileID       string     `json:"file_id"`
	Reference    string     `json:"reference"`
	Amount       *int64     `json:"amount"`
	DocumentDate *time.Time `json:"document_date"`
}

func day(t time.Time) string { return t.Format("2006-01-02") }

// ruleSetFor returns a tenant country's rule set for a fiscal year (nil when none).
func (s *WithholdingProofService) ruleSetFor(ctx context.Context, tenantID sharedDomain.ID) func(int) *domain.RuleSet {
	country := ""
	if s.country != nil {
		country = s.country(ctx, tenantID)
	}
	sets := domain.GetCountryRuleSets(country)
	return func(year int) *domain.RuleSet {
		for i := range sets {
			if sets[i].FiscalYear == year {
				return &sets[i]
			}
		}
		return nil
	}
}

// requiredFor returns the proof codes the rule of the proof request's year asks for.
func requiredFor(rules func(int) *domain.RuleSet, p *domain.WithholdingProof) []string {
	for _, y := range []int{p.PeriodFrom.Year(), p.DueDate.Year()} {
		if rs := rules(y); rs != nil && rs.RentWithholding != nil {
			return rs.RentWithholding.RequiredProofCodes()
		}
	}
	return nil
}

func (s *WithholdingProofService) dueFor(rules func(int) *domain.RuleSet) func(domain.WithheldRent) (time.Time, error) {
	return func(r domain.WithheldRent) (time.Time, error) {
		return domain.WithholdingProofDueDate(rules, r.TaxpayerType, r.OwnerType, r.PeriodEnd)
	}
}

// sync derives the proof requests from the withheld invoices and stores them. It returns the invoices
// read (for names and detail) and how many could not be placed.
func (s *WithholdingProofService) sync(ctx context.Context, tenantID sharedDomain.ID, rules func(int) *domain.RuleSet) ([]domain.WithheldRent, int, error) {
	rows, err := s.reader.ListWithheldRent(ctx, tenantID)
	if err != nil {
		return nil, 0, err
	}
	groups, failed := domain.GroupWithheldRent(rows, s.dueFor(rules))
	keep := make([]sharedDomain.ID, 0, len(groups))
	for _, p := range groups {
		p.TenantID = tenantID
		stored, err := s.repo.Upsert(ctx, p)
		if err != nil {
			return nil, 0, err
		}
		keep = append(keep, stored.ID)
		before := stored.Status
		stored.RefreshStatus(requiredFor(rules, stored))
		if stored.Status != before {
			if err := s.repo.UpdateStatus(ctx, stored); err != nil {
				return nil, 0, err
			}
		}
	}
	// Requests no invoice backs any more (cancelled invoices, withholding removed) go, unless something was
	// already given or done on them. Skipped when some invoices could not be placed, so their requests stay.
	if len(failed) == 0 {
		if _, err := s.repo.DeleteStale(ctx, tenantID, keep); err != nil {
			return nil, 0, err
		}
	}
	return rows, len(failed), nil
}

func (s *WithholdingProofService) toResponse(p *domain.WithholdingProof, rules func(int) *domain.RuleSet, rows []domain.WithheldRent, withInvoices bool) WithholdingProofResponse {
	resp := WithholdingProofResponse{
		ID: p.ID, LeaseID: p.LeaseID, OwnerID: p.OwnerID, RenterID: p.RenterID, PropertyID: p.PropertyID,
		DueDate: day(p.DueDate), PeriodFrom: day(p.PeriodFrom), PeriodTo: day(p.PeriodTo), Amount: p.Amount,
		Currency: p.Currency, InvoiceCount: p.InvoiceCount, Status: p.Status, VerifiedAt: p.VerifiedAt,
		VerifiedBy: p.VerifiedBy, RequestedAt: p.RequestedAt, Required: requiredFor(rules, p),
		Documents: []WithholdingProofDocumentResponse{},
	}
	if resp.Required == nil {
		resp.Required = []string{}
	}
	today := s.now().UTC()
	resp.Overdue = (p.Status == domain.WithholdingProofExpected || p.Status == domain.WithholdingProofPartial || p.Status == domain.WithholdingProofRequested) &&
		p.DueDate.Before(time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, time.UTC))
	for _, d := range p.Documents {
		dr := WithholdingProofDocumentResponse{ID: d.ID, ProofCode: d.ProofCode, FileID: d.FileID, Reference: d.Reference,
			Amount: d.Amount, UploadedBy: d.UploadedBy, CreatedAt: d.CreatedAt}
		if d.DocumentDate != nil {
			s := day(*d.DocumentDate)
			dr.DocumentDate = &s
		}
		resp.Documents = append(resp.Documents, dr)
	}
	due := s.dueFor(rules)
	for _, r := range rows {
		if r.LeaseID != p.LeaseID || r.OwnerID != p.OwnerID {
			continue
		}
		if resp.LeaseNumber == "" {
			resp.LeaseNumber, resp.RenterName, resp.OwnerName, resp.PropertyName = r.LeaseNumber, r.RenterName, r.OwnerName, r.PropertyName
			resp.RenterTaxNumber = r.RenterTaxNumber
		}
		if !withInvoices {
			continue
		}
		if d, err := due(r); err == nil && d.Equal(p.DueDate) {
			resp.Invoices = append(resp.Invoices, WithholdingProofInvoice{InvoiceID: r.InvoiceID, InvoiceNumber: r.InvoiceNumber,
				PeriodStart: day(r.PeriodStart), PeriodEnd: day(r.PeriodEnd), Amount: r.Amount})
		}
	}
	return resp
}

// List refreshes the tenant's proof requests from the invoices and returns a page of them.
func (s *WithholdingProofService) List(ctx context.Context, tenantID sharedDomain.ID, f interfaces.WithholdingProofFilter) (*WithholdingProofPage, error) {
	rules := s.ruleSetFor(ctx, tenantID)
	rows, unresolved, err := s.sync(ctx, tenantID, rules)
	if err != nil {
		return nil, err
	}
	proofs, total, err := s.repo.List(ctx, tenantID, f)
	if err != nil {
		return nil, err
	}
	page := &WithholdingProofPage{Items: make([]WithholdingProofResponse, 0, len(proofs)), Total: total, Unresolved: unresolved}
	for _, p := range proofs {
		page.Items = append(page.Items, s.toResponse(p, rules, rows, false))
	}
	if err := s.flagDgi(ctx, tenantID, page.Items); err != nil {
		return nil, err
	}
	return page, nil
}

// Get returns one proof request with its invoices and documents.
func (s *WithholdingProofService) Get(ctx context.Context, tenantID, id sharedDomain.ID) (*WithholdingProofResponse, error) {
	rules := s.ruleSetFor(ctx, tenantID)
	p, err := s.repo.Get(ctx, tenantID, id)
	if err != nil {
		return nil, err
	}
	rows, err := s.reader.ListWithheldRent(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	resp := s.toResponse(p, rules, rows, true)
	flagged := []WithholdingProofResponse{resp}
	if err := s.flagDgi(ctx, tenantID, flagged); err != nil {
		return nil, err
	}
	resp = flagged[0]
	reqs, err := s.repo.ListRequests(ctx, tenantID, p.ID)
	if err != nil {
		return nil, err
	}
	for _, r := range reqs {
		status := "sent"
		if r.Failed {
			status = "failed"
		}
		resp.Requests = append(resp.Requests, WithholdingProofRequestResponse{Channel: r.Channel, SentTo: r.SentTo, Status: status, Manual: r.Manual, CreatedAt: r.CreatedAt})
	}
	if s.credits != nil && p.Status == domain.WithholdingProofCredited {
		cs, err := s.credits.ListBySource(ctx, tenantID, domain.TaxCreditSourceRenterWithholding, p.ID)
		if err != nil {
			return nil, err
		}
		for _, c := range cs {
			resp.Credits = append(resp.Credits, WithholdingProofCredit{FiscalYear: c.FiscalYear, Amount: c.Amount, Currency: c.Currency})
		}
	}
	return &resp, nil
}

// AddDocument attaches a renter's document to a proof request and refreshes its status.
func (s *WithholdingProofService) AddDocument(ctx context.Context, tenantID, proofID, userID sharedDomain.ID, in AddWithholdingProofDocumentInput) (*WithholdingProofResponse, error) {
	rules := s.ruleSetFor(ctx, tenantID)
	p, err := s.repo.Get(ctx, tenantID, proofID)
	if err != nil {
		return nil, err
	}
	if p.Locked() {
		return nil, domain.NewFiscalError(domain.ErrCodeWithholdingProofLocked, "the proof is already verified")
	}
	code := strings.TrimSpace(in.ProofCode)
	known := false
	for _, c := range requiredFor(rules, p) {
		known = known || c == code
	}
	if !known {
		return nil, domain.NewFiscalError(domain.ErrCodeWithholdingProofUnknownCode, "unknown proof code "+code)
	}
	fileID, err := sharedDomain.ParseID(strings.TrimSpace(in.FileID))
	if err != nil {
		return nil, domain.NewFiscalError(domain.ErrCodeWithholdingProofUnknownCode, "file_id is required")
	}
	if in.Amount != nil && *in.Amount < 0 {
		return nil, domain.NewFiscalError(domain.ErrCodeInvalidAmount, "the amount cannot be negative")
	}
	doc := &domain.WithholdingProofDocument{TenantID: tenantID, ProofID: proofID, ProofCode: code, FileID: fileID,
		Reference: strings.TrimSpace(in.Reference), Amount: in.Amount, DocumentDate: in.DocumentDate, UploadedBy: userID, CreatedAt: s.now().UTC()}
	if err := s.repo.AddDocument(ctx, doc); err != nil {
		return nil, err
	}
	return s.refresh(ctx, tenantID, proofID, rules)
}

// RemoveDocument detaches a document from a proof request that is not verified yet.
func (s *WithholdingProofService) RemoveDocument(ctx context.Context, tenantID, proofID, documentID sharedDomain.ID) (*WithholdingProofResponse, error) {
	rules := s.ruleSetFor(ctx, tenantID)
	p, err := s.repo.Get(ctx, tenantID, proofID)
	if err != nil {
		return nil, err
	}
	if p.Locked() {
		return nil, domain.NewFiscalError(domain.ErrCodeWithholdingProofLocked, "the proof is already verified")
	}
	removed, err := s.repo.RemoveDocument(ctx, tenantID, proofID, documentID)
	if err != nil {
		return nil, err
	}
	if !removed {
		return nil, domain.NewFiscalError(domain.ErrCodeWithholdingProofNotFound, "document not found on this proof")
	}
	return s.refresh(ctx, tenantID, proofID, rules)
}

// Verify records that the agency checked every document of a proof request.
func (s *WithholdingProofService) Verify(ctx context.Context, tenantID, proofID, userID sharedDomain.ID) (*WithholdingProofResponse, error) {
	rules := s.ruleSetFor(ctx, tenantID)
	p, err := s.repo.Get(ctx, tenantID, proofID)
	if err != nil {
		return nil, err
	}
	if err := p.Verify(requiredFor(rules, p), userID, s.now()); err != nil {
		return nil, err
	}
	if err := s.repo.UpdateStatus(ctx, p); err != nil {
		return nil, err
	}
	if err := s.credit(ctx, tenantID, p, userID, rules); err != nil {
		return nil, err
	}
	return s.Get(ctx, tenantID, proofID)
}

// credit turns a verified proof into credits on the owner's tax, one per fiscal year of the rent it covers,
// against the notice lines the country's rule lists, and marks the request credited. Idempotent.
func (s *WithholdingProofService) credit(ctx context.Context, tenantID sharedDomain.ID, p *domain.WithholdingProof, userID sharedDomain.ID, rules func(int) *domain.RuleSet) error {
	if s.credits == nil || p.PropertyID == nil || p.Status != domain.WithholdingProofVerified {
		return nil
	}
	rows, err := s.reader.ListWithheldRent(ctx, tenantID)
	if err != nil {
		return err
	}
	due := s.dueFor(rules)
	var mine []domain.WithheldRent
	for _, r := range rows {
		if r.LeaseID != p.LeaseID || r.OwnerID != p.OwnerID {
			continue
		}
		if d, err := due(r); err == nil && d.Equal(p.DueDate) {
			mine = append(mine, r)
		}
	}
	var components []string
	for _, y := range []int{p.PeriodFrom.Year(), p.DueDate.Year()} {
		if rs := rules(y); rs != nil && rs.RentWithholding != nil {
			components = rs.RentWithholding.CreditsComponents
			break
		}
	}
	for year, amount := range domain.WithheldByFiscalYear(mine) {
		if amount <= 0 {
			continue
		}
		by := userID
		if err := s.credits.Create(ctx, &domain.TaxCredit{
			TenantID: tenantID, OwnerID: p.OwnerID, PropertyID: *p.PropertyID, FiscalYear: year,
			Source: domain.TaxCreditSourceRenterWithholding, SourceID: p.ID, Amount: amount, Currency: p.Currency,
			Components: components, Description: "renter withholding " + day(p.PeriodFrom) + " " + day(p.PeriodTo), CreatedBy: &by,
		}); err != nil {
			return err
		}
		if s.replacer != nil {
			key := "withholding:" + p.ID.String() + ":" + strconv.Itoa(year)
			if err := s.replacer.ReplaceForCredit(ctx, tenantID, p.OwnerID, *p.PropertyID, year, key, amount); err != nil {
				return err
			}
		}
	}
	p.Status = domain.WithholdingProofCredited
	return s.repo.UpdateStatus(ctx, p)
}

// refresh recomputes a proof request's status from its documents and returns it.
func (s *WithholdingProofService) refresh(ctx context.Context, tenantID, proofID sharedDomain.ID, rules func(int) *domain.RuleSet) (*WithholdingProofResponse, error) {
	p, err := s.repo.Get(ctx, tenantID, proofID)
	if err != nil {
		return nil, err
	}
	before := p.Status
	p.RefreshStatus(requiredFor(rules, p))
	if p.Status != before {
		if err := s.repo.UpdateStatus(ctx, p); err != nil {
			return nil, err
		}
	}
	return s.Get(ctx, tenantID, proofID)
}
