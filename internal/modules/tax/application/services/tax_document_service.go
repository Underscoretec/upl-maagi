package services

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"maagi/internal/modules/tax/application/interfaces"
	"maagi/internal/modules/tax/domain"
	"maagi/internal/shared/application/persistence"
	sharedDomain "maagi/internal/shared/domain"
)

// tax_document_service.go — a taxpayer's documents (property tax redesign P0.5b): one list answering "what do we
// have, and what is missing". Each expected document (the notice of each tax file, the account statement of each year
// since the first tax file, the receipt of each payment, the certificates asked for or recorded) is held, missing,
// requested (from the owner or the tax office), received (the owner sent it, to check) or not available (with the
// reason). Held always comes from the records; the agency's requests and "not available" are document items.

// CertificateKinds returns a country's certificate kinds (the country pack).
type CertificateKinds func(countryCode string) []domain.CertificateKind

// TaxDocumentService reads and updates a taxpayer's documents and certificates.
type TaxDocumentService struct {
	repo  interfaces.TaxDocumentRepository
	kinds CertificateKinds
	tx    persistence.TxManager
	now   func() time.Time
	// P0.5b2: the owners' authorizations (nil: asking the tax office needs none), the owner messages, the NCC.
	auths          interfaces.TaxAuthorizationRepository
	notifier       DocumentRequestNotifier
	accountNumbers TaxpayerAccountNumbers
	fileLinks      OwnerTaxFileLinks
	fileReader     OwnerTaxReceiptFiles
	work           TaxWorkRecorder // P0.5e: certificates and visits are work of the expanded service
	logger         sharedDomain.Logger
}

// NewTaxDocumentService builds the service.
func NewTaxDocumentService(repo interfaces.TaxDocumentRepository, kinds CertificateKinds, tx persistence.TxManager) *TaxDocumentService {
	if kinds == nil {
		kinds = func(string) []domain.CertificateKind { return nil }
	}
	return &TaxDocumentService{repo: repo, kinds: kinds, tx: tx, now: time.Now}
}

// TaxDocumentResponse is one expected document.
type TaxDocumentResponse struct {
	Key        string `json:"key"`
	Kind       string `json:"kind"`
	FiscalYear int    `json:"fiscal_year"`
	// Status: held, missing, requested, received, not_available.
	Status string `json:"status"`
	// What the document is about, for the screens: the tax file (notice), the payment (receipt), the certificate kind.
	DossierID       *sharedDomain.ID `json:"dossier_id,omitempty"`
	AssetLabel      string           `json:"asset_label,omitempty"`
	Properties      string           `json:"properties,omitempty"`
	ArticleNumber   string           `json:"article_number,omitempty"`
	AccountingPost  string           `json:"accounting_post,omitempty"`
	PaymentKind     string           `json:"payment_kind,omitempty"`
	PaidOn          *time.Time       `json:"paid_on,omitempty"`
	Amount          int64            `json:"amount,omitempty"`
	Currency        string           `json:"currency,omitempty"`
	CertificateKind string           `json:"certificate_kind,omitempty"`
	// The record that holds it: notice, statement, receipt or certificate id.
	HeldBy *sharedDomain.ID `json:"held_by,omitempty"`
	// FileMissing: held, but the record has no file (a notice entered without its scan).
	FileMissing   bool             `json:"file_missing,omitempty"`
	RequestedFrom string           `json:"requested_from,omitempty"`
	RequestedAt   *time.Time       `json:"requested_at,omitempty"`
	RequestID     *sharedDomain.ID `json:"request_id,omitempty"`
	Reason        string           `json:"reason,omitempty"`
	// The owner's answer to a request (P0.5b2): the file they sent (received) or their note (not held).
	OwnerFileID *sharedDomain.ID `json:"owner_file_id,omitempty"`
	OwnerNote   string           `json:"owner_note,omitempty"`
	ReceivedAt  *time.Time       `json:"received_at,omitempty"`
}

// CertificateKindResponse is a certificate the country's authority issues, and whether the taxpayer's unpaid tax
// blocks asking for it now.
type CertificateKindResponse struct {
	Code         string              `json:"code"`
	Name         map[string]string   `json:"name"`
	Issuer       map[string]string   `json:"issuer"`
	Requirements map[string][]string `json:"requirements"`
	DaysToIssue  int                 `json:"days_to_issue"`
	// DefaultYear is the year a certificate asked for now attests.
	DefaultYear int  `json:"default_year"`
	Blocked     bool `json:"blocked"`
}

// TaxCertificateResponse is a recorded certificate.
type TaxCertificateResponse struct {
	ID            sharedDomain.ID  `json:"id"`
	Kind          string           `json:"kind"`
	FiscalYear    int              `json:"fiscal_year"`
	IssuedOn      *time.Time       `json:"issued_on,omitempty"`
	IssuingOffice string           `json:"issuing_office"`
	ValidUntil    *time.Time       `json:"valid_until,omitempty"`
	Valid         bool             `json:"valid"`
	FileID        *sharedDomain.ID `json:"file_id,omitempty"`
	Notes         string           `json:"notes"`
	CreatedAt     time.Time        `json:"created_at"`
}

// TaxpayerDocumentsResponse is a taxpayer's documents.
type TaxpayerDocumentsResponse struct {
	TaxpayerProfileID sharedDomain.ID `json:"taxpayer_profile_id"`
	OwnerID           sharedDomain.ID `json:"owner_id"`
	OwnerName         string          `json:"owner_name"`
	OwnerSalutation   string          `json:"owner_salutation"`
	OwnerCode         string          `json:"owner_code"`
	FromYear          int             `json:"from_year"`
	ToYear            int             `json:"to_year"`
	// UnpaidDue is what is overdue on the taxpayer's tax files: it generally blocks a tax compliance certificate.
	UnpaidDue        int64                     `json:"unpaid_due"`
	Documents        []TaxDocumentResponse     `json:"documents"`
	Counts           map[string]int            `json:"counts"`
	CertificateKinds []CertificateKindResponse `json:"certificate_kinds"`
	Certificates     []TaxCertificateResponse  `json:"certificates"`
	// Authorization is the owner's live tax authorization (proposed or approved), nil when none (P0.5b2).
	Authorization *TaxAuthorizationResponse `json:"authorization"`
}

func certificateResponse(c domain.TaxCertificate, today time.Time) TaxCertificateResponse {
	valid := c.FileID != nil && (c.ValidUntil == nil || !c.ValidUntil.Before(today))
	return TaxCertificateResponse{ID: c.ID, Kind: c.Kind, FiscalYear: c.FiscalYear, IssuedOn: c.IssuedOn, IssuingOffice: c.IssuingOffice,
		ValidUntil: c.ValidUntil, Valid: valid, FileID: c.FileID, Notes: c.Notes, CreatedAt: c.CreatedAt}
}

// BuildTaxpayerDocuments lists a taxpayer's expected documents from its facts, from fromYear (0: the first tax file's
// year) to the current year. The agency's items apply only to documents not held.
func BuildTaxpayerDocuments(f *interfaces.TaxpayerDocumentFacts, kinds []domain.CertificateKind, fromYear int, now time.Time) TaxpayerDocumentsResponse {
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	toYear := now.UTC().Year()
	if fromYear == 0 {
		fromYear = f.FirstYear
	}
	if fromYear == 0 || fromYear > toYear {
		fromYear = toYear
	}
	out := TaxpayerDocumentsResponse{TaxpayerProfileID: f.ProfileID, OwnerID: f.OwnerID, OwnerName: f.OwnerName, OwnerSalutation: f.OwnerSalutation, OwnerCode: f.OwnerCode,
		FromYear: fromYear, ToYear: toYear, UnpaidDue: f.UnpaidDue, Documents: []TaxDocumentResponse{}, Counts: map[string]int{},
		CertificateKinds: []CertificateKindResponse{}, Certificates: []TaxCertificateResponse{}}
	items := map[string]domain.DocumentItem{}
	for _, it := range f.Items {
		items[it.Key] = it
	}
	add := func(d TaxDocumentResponse, held bool) {
		if held {
			d.Status = domain.DocumentHeld
		} else if it, ok := items[d.Key]; ok {
			d.Status, d.RequestedFrom, d.RequestID, d.Reason = it.Status, it.RequestedFrom, it.RequestID, it.Reason
			at := it.At
			d.RequestedAt = &at
			if it.RequestedFrom == domain.RequestedFromOwner {
				d.OwnerNote, d.ReceivedAt = it.OwnerNote, it.ReceivedAt
				if it.Status == domain.DocumentReceived {
					d.OwnerFileID = it.FileID
				}
			}
		} else {
			d.Status = domain.DocumentMissing
		}
		out.Counts[d.Status]++
		out.Documents = append(out.Documents, d)
	}
	inRange := func(y int) bool { return y >= fromYear && y <= toYear }

	for _, d := range f.Dossiers {
		if !inRange(d.FiscalYear) {
			continue
		}
		id := d.DossierID
		doc := TaxDocumentResponse{Key: domain.NoticeDocumentKey(id), Kind: domain.DocumentNotice, FiscalYear: d.FiscalYear, DossierID: &id,
			AssetLabel: d.AssetLabel, Properties: d.Properties, ArticleNumber: d.ArticleNumber, AccountingPost: d.AccountingPost, HeldBy: d.NoticeID}
		doc.FileMissing = d.NoticeID != nil && !d.NoticeFile
		add(doc, d.NoticeID != nil)
	}
	for y := toYear; y >= fromYear; y-- {
		doc := TaxDocumentResponse{Key: domain.StatementDocumentKey(y), Kind: domain.DocumentStatement, FiscalYear: y, AccountingPost: f.AccountingPost}
		held := false
		for _, s := range f.Statements {
			if s.StatementAt.Year() == y {
				id := s.ID
				doc.HeldBy, doc.FileMissing, held = &id, !s.HasFile, true
				break
			}
		}
		add(doc, held)
	}
	for _, r := range f.Receipts {
		if !inRange(r.FiscalYear) {
			continue
		}
		doc := TaxDocumentResponse{Key: domain.ReceiptDocumentKey(r.PaymentKind, r.PaymentKey), Kind: domain.DocumentReceipt, FiscalYear: r.FiscalYear,
			PaymentKind: r.PaymentKind, PaidOn: r.PaidOn, Amount: r.Amount, Currency: r.Currency, AccountingPost: r.AccountingPost, HeldBy: r.ReceiptID}
		add(doc, r.Held)
	}
	// Certificates: those recorded, and those the agency asked for.
	seen := map[string]bool{}
	for _, c := range f.Certificates {
		out.Certificates = append(out.Certificates, certificateResponse(c, today))
		key := domain.CertificateDocumentKey(c.Kind, c.FiscalYear)
		if seen[key] {
			continue
		}
		seen[key] = true
		id := c.ID
		add(TaxDocumentResponse{Key: key, Kind: domain.DocumentCertificate, FiscalYear: c.FiscalYear, CertificateKind: c.Kind, HeldBy: &id,
			FileMissing: c.FileID == nil}, true)
	}
	for _, it := range f.Items {
		if it.Kind != domain.DocumentCertificate || seen[it.Key] {
			continue
		}
		seen[it.Key] = true
		parts := strings.Split(it.Key, ":")
		kind := ""
		if len(parts) == 3 {
			kind = parts[1]
		}
		add(TaxDocumentResponse{Key: it.Key, Kind: domain.DocumentCertificate, FiscalYear: it.FiscalYear, CertificateKind: kind, AccountingPost: it.AccountingPost}, false)
	}
	for _, k := range kinds {
		year := toYear
		if k.AttestsPreviousYear {
			year = toYear - 1
		}
		out.CertificateKinds = append(out.CertificateKinds, CertificateKindResponse{Code: k.Code, Name: k.Name, Issuer: k.Issuer,
			Requirements: k.Requirements, DaysToIssue: k.DaysToIssue, DefaultYear: year, Blocked: k.BlockedByUnpaidTax && f.UnpaidDue > 0})
	}
	sort.SliceStable(out.Documents, func(i, j int) bool {
		if out.Documents[i].FiscalYear != out.Documents[j].FiscalYear {
			return out.Documents[i].FiscalYear > out.Documents[j].FiscalYear
		}
		return kindOrder(out.Documents[i].Kind) < kindOrder(out.Documents[j].Kind)
	})
	return out
}

func kindOrder(kind string) int {
	switch kind {
	case domain.DocumentNotice:
		return 0
	case domain.DocumentStatement:
		return 1
	case domain.DocumentReceipt:
		return 2
	}
	return 3
}

func (s *TaxDocumentService) facts(ctx context.Context, tenantID, profileID sharedDomain.ID) (*interfaces.TaxpayerDocumentFacts, error) {
	f, err := s.repo.TaxpayerDocumentFacts(ctx, tenantID, profileID)
	if err != nil {
		return nil, err
	}
	if f == nil {
		return nil, domain.NewFiscalError(domain.ErrCodeDocumentsTaxpayerUnknown, "taxpayer not found")
	}
	return f, nil
}

// Documents returns a taxpayer's expected documents from fromYear (0: the first tax file's year).
func (s *TaxDocumentService) Documents(ctx context.Context, tenantID, profileID sharedDomain.ID, fromYear int) (*TaxpayerDocumentsResponse, error) {
	f, err := s.facts(ctx, tenantID, profileID)
	if err != nil {
		return nil, err
	}
	res := BuildTaxpayerDocuments(f, s.kinds(f.CountryCode), fromYear, s.now())
	if s.auths != nil {
		a, err := s.auths.Live(ctx, tenantID, profileID)
		if err != nil {
			return nil, err
		}
		if a != nil {
			r := authorizationResponse(*a)
			res.Authorization = &r
		}
	}
	return &res, nil
}

// UpdateDocumentsRequest acts on some of a taxpayer's documents. Action request_at_office asks the tax office for them
// (one request; the tax office task of their accounting post lists them), mark_not_available records that they cannot
// be had (reason required), reset forgets what was recorded. Keys may name certificates not listed yet
// (certificate:<kind>:<year>) to ask for one.
type UpdateDocumentsRequest struct {
	Action   string   `json:"action" validate:"required,oneof=request_at_office request_from_owner send_back mark_not_available reset"`
	Keys     []string `json:"keys" validate:"required,min=1,max=200,dive,max=200"`
	Reason   string   `json:"reason" validate:"omitempty,max=1000"`
	Note     string   `json:"note" validate:"omitempty,max=1000"`
	FromYear int      `json:"from_year"`
}

// UpdateDocuments applies an action to some of a taxpayer's documents and returns the documents.
func (s *TaxDocumentService) UpdateDocuments(ctx context.Context, tenantID, profileID sharedDomain.ID, req UpdateDocumentsRequest, userID sharedDomain.ID) (*TaxpayerDocumentsResponse, error) {
	f, err := s.facts(ctx, tenantID, profileID)
	if err != nil {
		return nil, err
	}
	now := s.now().UTC()
	kinds := s.kinds(f.CountryCode)
	current := BuildTaxpayerDocuments(f, kinds, 2000, now)
	byKey := map[string]TaxDocumentResponse{}
	for _, d := range current.Documents {
		byKey[d.Key] = d
	}
	knownKind := map[string]bool{}
	for _, k := range kinds {
		knownKind[k.Code] = true
	}
	var targets []TaxDocumentResponse
	for _, key := range req.Keys {
		key = strings.TrimSpace(key)
		d, ok := byKey[key]
		if !ok {
			// A certificate not asked for yet: certificate:<kind>:<year> of a kind the pack lists.
			parts := strings.Split(key, ":")
			if len(parts) != 3 || parts[0] != domain.DocumentCertificate || !knownKind[parts[1]] {
				return nil, domain.NewFiscalError(domain.ErrCodeDocumentUnknown, "unknown document").WithData("key", key)
			}
			year := 0
			for _, c := range parts[2] {
				if c < '0' || c > '9' {
					return nil, domain.NewFiscalError(domain.ErrCodeCertificateInvalidYear, "invalid certificate year")
				}
				year = year*10 + int(c-'0')
			}
			if year < 2000 || year > now.Year() {
				return nil, domain.NewFiscalError(domain.ErrCodeCertificateInvalidYear, "invalid certificate year")
			}
			d = TaxDocumentResponse{Key: key, Kind: domain.DocumentCertificate, FiscalYear: year, CertificateKind: parts[1],
				AccountingPost: f.AccountingPost, Status: domain.DocumentMissing}
		}
		if d.Status == domain.DocumentHeld && req.Action != "reset" {
			return nil, domain.NewFiscalError(domain.ErrCodeDocumentHeld, "the document is already held").WithData("key", key)
		}
		if req.Action == "send_back" && (d.RequestedFrom != domain.RequestedFromOwner || (d.Status != domain.DocumentReceived && d.Status != domain.DocumentNotHeld)) {
			return nil, domain.NewFiscalError(domain.ErrCodeDocumentNotAnswered, "the owner has not answered for this document").WithData("key", key)
		}
		targets = append(targets, d)
	}
	if req.Action == "request_at_office" {
		if err := s.checkAuthorized(ctx, tenantID, profileID, targets, now); err != nil {
			return nil, err
		}
	}
	var ownerRequest *sharedDomain.ID
	err = s.tx.WithinTenantTx(ctx, tenantID.String(), func(ctx context.Context) error {
		switch req.Action {
		case "reset":
			for _, d := range targets {
				if err := s.repo.DeleteItem(ctx, tenantID, profileID, d.Key); err != nil {
					return err
				}
			}
			return nil
		case "mark_not_available":
			if strings.TrimSpace(req.Reason) == "" {
				return domain.NewFiscalError(domain.ErrCodeDocumentReasonRequired, "say why the document cannot be had")
			}
			return s.repo.UpsertItems(ctx, documentItems(tenantID, f, targets, domain.DocumentNotAvailable, "", nil, strings.TrimSpace(req.Reason), userID, now))
		case "request_at_office":
			reqID := sharedDomain.NewID()
			if err := s.repo.InsertRequest(ctx, interfaces.DocumentRequest{ID: reqID, TenantID: tenantID, TaxpayerProfileID: profileID, OwnerID: f.OwnerID,
				RequestedFrom: domain.RequestedFromTaxOffice, Note: strings.TrimSpace(req.Note), SentAt: &now, CreatedBy: userID, CreatedAt: now}); err != nil {
				return err
			}
			return s.repo.UpsertItems(ctx, documentItems(tenantID, f, targets, domain.DocumentRequested, domain.RequestedFromTaxOffice, &reqID, "", userID, now))
		case "request_from_owner":
			reqID := sharedDomain.NewID()
			if err := s.repo.InsertRequest(ctx, interfaces.DocumentRequest{ID: reqID, TenantID: tenantID, TaxpayerProfileID: profileID, OwnerID: f.OwnerID,
				RequestedFrom: domain.RequestedFromOwner, Note: strings.TrimSpace(req.Note), SentAt: &now, CreatedBy: userID, CreatedAt: now}); err != nil {
				return err
			}
			ownerRequest = &reqID
			return s.repo.UpsertItems(ctx, documentItems(tenantID, f, targets, domain.DocumentRequested, domain.RequestedFromOwner, &reqID, "", userID, now))
		case "send_back":
			if strings.TrimSpace(req.Reason) == "" {
				return domain.NewFiscalError(domain.ErrCodeDocumentReasonRequired, "tell the owner what is wrong")
			}
			for _, d := range targets {
				if err := s.repo.UpsertItems(ctx, documentItems(tenantID, f, []TaxDocumentResponse{d}, domain.DocumentRequested, domain.RequestedFromOwner,
					d.RequestID, strings.TrimSpace(req.Reason), userID, now)); err != nil {
					return err
				}
			}
			return nil
		}
		return domain.NewFiscalError(domain.ErrCodeDocumentInvalidAction, "unknown action")
	})
	if err != nil {
		return nil, err
	}
	if ownerRequest != nil {
		s.notifyOwner(ctx, tenantID, *ownerRequest, false)
	}
	return s.Documents(ctx, tenantID, profileID, req.FromYear)
}

func documentItems(tenantID sharedDomain.ID, f *interfaces.TaxpayerDocumentFacts, docs []TaxDocumentResponse, status, from string, requestID *sharedDomain.ID,
	reason string, by sharedDomain.ID, at time.Time) []domain.DocumentItem {
	out := make([]domain.DocumentItem, 0, len(docs))
	for _, d := range docs {
		post := d.AccountingPost
		if post == "" {
			post = f.AccountingPost
		}
		out = append(out, domain.DocumentItem{ID: sharedDomain.NewID(), TenantID: tenantID, TaxpayerProfileID: f.ProfileID, OwnerID: f.OwnerID,
			Key: d.Key, Kind: d.Kind, FiscalYear: d.FiscalYear, DossierID: d.DossierID, AccountingPost: domain.NormalizeAccountingPost(post),
			Status: status, RequestedFrom: from, RequestID: requestID, Reason: reason, By: by, At: at})
	}
	return out
}

// --- Certificates ---------------------------------------------------------------------------------------------------

// CertificateRequest records or edits a certificate. ValidUntil defaults from the kind (end of the issue year).
type CertificateRequest struct {
	TaxpayerProfileID sharedDomain.ID  `json:"taxpayer_profile_id"`
	Kind              string           `json:"kind" validate:"required,max=60"`
	FiscalYear        int              `json:"fiscal_year" validate:"required,min=2000,max=2200"`
	IssuedOn          *time.Time       `json:"issued_on"`
	IssuingOffice     string           `json:"issuing_office" validate:"omitempty,max=200"`
	ValidUntil        *time.Time       `json:"valid_until"`
	FileID            *sharedDomain.ID `json:"file_id"`
	Notes             string           `json:"notes" validate:"omitempty,max=2000"`
}

func (s *TaxDocumentService) kindOf(country, code string) (domain.CertificateKind, bool) {
	for _, k := range s.kinds(country) {
		if k.Code == code {
			return k, true
		}
	}
	return domain.CertificateKind{}, false
}

func dayPtr(t *time.Time) *time.Time {
	if t == nil || t.IsZero() {
		return nil
	}
	d := time.Date(t.UTC().Year(), t.UTC().Month(), t.UTC().Day(), 0, 0, 0, 0, time.UTC)
	return &d
}

// CreateCertificate records a certificate the authority issued to a taxpayer.
func (s *TaxDocumentService) CreateCertificate(ctx context.Context, tenantID sharedDomain.ID, req CertificateRequest, userID sharedDomain.ID) (*TaxCertificateResponse, error) {
	f, err := s.facts(ctx, tenantID, req.TaxpayerProfileID)
	if err != nil {
		return nil, err
	}
	kind, ok := s.kindOf(f.CountryCode, req.Kind)
	if !ok {
		return nil, domain.NewFiscalError(domain.ErrCodeCertificateUnknownKind, "the country issues no such certificate")
	}
	now := s.now().UTC()
	issued := dayPtr(req.IssuedOn)
	valid := dayPtr(req.ValidUntil)
	if valid == nil {
		valid = kind.ValidUntilFor(issued)
	}
	c := &domain.TaxCertificate{ID: sharedDomain.NewID(), TenantID: tenantID, TaxpayerProfileID: f.ProfileID, OwnerID: f.OwnerID, Kind: kind.Code,
		FiscalYear: req.FiscalYear, IssuedOn: issued, IssuingOffice: strings.TrimSpace(req.IssuingOffice), ValidUntil: valid, FileID: req.FileID,
		Notes: strings.TrimSpace(req.Notes), CreatedBy: userID, CreatedAt: now, UpdatedAt: now}
	if err := s.repo.InsertCertificate(ctx, c); err != nil {
		return nil, err
	}
	s.recordCertificate(ctx, c, kind, &userID)
	res := certificateResponse(*c, now)
	return &res, nil
}

// UpdateCertificate edits a certificate (the fields given replace what is stored; a file attaches or replaces it).
func (s *TaxDocumentService) UpdateCertificate(ctx context.Context, tenantID, id sharedDomain.ID, req CertificateRequest) (*TaxCertificateResponse, error) {
	c, err := s.repo.GetCertificate(ctx, tenantID, id)
	if err != nil {
		return nil, err
	}
	if c == nil {
		return nil, domain.NewFiscalError(domain.ErrCodeCertificateNotFound, "certificate not found")
	}
	f, err := s.facts(ctx, tenantID, c.TaxpayerProfileID)
	if err != nil {
		return nil, err
	}
	if req.Kind != "" && req.Kind != c.Kind {
		if _, ok := s.kindOf(f.CountryCode, req.Kind); !ok {
			return nil, domain.NewFiscalError(domain.ErrCodeCertificateUnknownKind, "the country issues no such certificate")
		}
		c.Kind = req.Kind
	}
	if req.FiscalYear != 0 {
		c.FiscalYear = req.FiscalYear
	}
	if req.IssuedOn != nil {
		c.IssuedOn = dayPtr(req.IssuedOn)
	}
	if req.ValidUntil != nil {
		c.ValidUntil = dayPtr(req.ValidUntil)
	} else if kind, ok := s.kindOf(f.CountryCode, c.Kind); ok && req.IssuedOn != nil {
		c.ValidUntil = kind.ValidUntilFor(c.IssuedOn)
	}
	if req.IssuingOffice != "" {
		c.IssuingOffice = strings.TrimSpace(req.IssuingOffice)
	}
	if req.FileID != nil {
		c.FileID = req.FileID
	}
	if req.Notes != "" {
		c.Notes = strings.TrimSpace(req.Notes)
	}
	c.UpdatedAt = s.now().UTC()
	if err := s.repo.UpdateCertificate(ctx, c); err != nil {
		return nil, err
	}
	if kind, ok := s.kindOf(f.CountryCode, c.Kind); ok {
		s.recordCertificate(ctx, c, kind, nil)
	}
	res := certificateResponse(*c, c.UpdatedAt)
	return &res, nil
}

// DeleteCertificate removes a certificate recorded by mistake.
func (s *TaxDocumentService) DeleteCertificate(ctx context.Context, tenantID, id sharedDomain.ID) error {
	return s.repo.DeleteCertificate(ctx, tenantID, id)
}

// TaxWorkRecorder records work of the expanded tax service (TaxExpandedService).
type TaxWorkRecorder interface {
	RecordCertificate(ctx context.Context, tenantID, ownerID, profileID, certificateID sharedDomain.ID, description string, issuedOn *time.Time, by *sharedDomain.ID) error
	RecordVisit(ctx context.Context, tenantID, ownerID, profileID sharedDomain.ID, post string, visitedOn time.Time, documents int, by *sharedDomain.ID) (bool, error)
}

// WithWork records certificates obtained and tax office visits as work of the expanded tax service (P0.5e).
func (s *TaxDocumentService) WithWork(w TaxWorkRecorder) *TaxDocumentService {
	s.work = w
	return s
}

// recordCertificate records a certificate with its file as work done (once per certificate). A failure is logged:
// the certificate is recorded either way.
func (s *TaxDocumentService) recordCertificate(ctx context.Context, c *domain.TaxCertificate, kind domain.CertificateKind, by *sharedDomain.ID) {
	if s.work == nil || c.FileID == nil {
		return
	}
	name := kind.Name["fr"]
	if name == "" {
		name = kind.Name["en"]
	}
	if err := s.work.RecordCertificate(ctx, c.TenantID, c.OwnerID, c.TaxpayerProfileID, c.ID, fmt.Sprintf("%s %d", name, c.FiscalYear), c.IssuedOn, by); err != nil {
		s.warnNotSent("tax certificate: work not recorded", c.TenantID, c.ID, err)
	}
}
