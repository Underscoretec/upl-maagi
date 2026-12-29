package services

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"time"

	"maagi/internal/modules/tax/application/interfaces"
	"maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// owner_tax_report_service.go — the owner's tax report (property tax redesign P0.5c): one document per owner and
// fiscal year, read from the records each time. Per tax file: the year's tax (the notice, or last year's amount marked
// as an estimate before the notice), what was paid and from where with the receipt numbers, credits, what remains with
// the reasons for any delay and the agent's note, arrears. For the year: totals, what the funding plans set aside each
// month, the reserve, the next due dates, the documents held and those still being collected, the certificates.
// It is shown live (agency and owner portal), printed from the agency's tax statement template, and sent to every
// owner with a tax file on a schedule (RG7: quarterly; twice a year for legal entities) or on demand.

// OwnerTaxReportSendWindow is how long after a period's end the schedule still sends its report: from the day after
// the period's last day (so the report covers the whole period), for a week (a missed run catches up; a report is
// never sent twice for a period).
const OwnerTaxReportSendWindow = 7 * 24 * time.Hour

// Report schedules.
const (
	OwnerTaxReportQuarterly  = "quarterly"
	OwnerTaxReportHalfYearly = "half_yearly"
)

type reportRegister interface {
	Register(ctx context.Context, tenantID sharedDomain.ID, countryCode string, q RegisterQuery) (*RegisterResponse, error)
}

type reportFiles interface {
	ListFiles(ctx context.Context, tenantID, ownerID sharedDomain.ID, fiscalYear *int) ([]OwnerTaxFileResponse, error)
}

type reportDocuments interface {
	Documents(ctx context.Context, tenantID, profileID sharedDomain.ID, fromYear int) (*TaxpayerDocumentsResponse, error)
}

// OwnerTaxReportRender is what the renderer prints: the report's data for the agency's tax statement template.
type OwnerTaxReportRender struct {
	TenantID    sharedDomain.ID
	OwnerID     sharedDomain.ID
	FiscalYear  int
	Language    string
	GeneratedBy sharedDomain.ID
	Data        map[string]interface{}
}

// OwnerTaxReportRenderer prints a report (the documents module, document type tax_statement) and links its PDF.
type OwnerTaxReportRenderer interface {
	RenderTaxReport(ctx context.Context, r OwnerTaxReportRender) (*GenerateOwnerStatementResponse, error)
	TaxReportPDFURL(ctx context.Context, tenantID, documentID sharedDomain.ID) (string, error)
}

// OwnerTaxReportNotifier emails (and texts) the owner their report; it returns where it went.
type OwnerTaxReportNotifier interface {
	NotifyTaxReport(ctx context.Context, n OwnerTaxReportNotice) (sentTo string, err error)
}

// OwnerTaxReportNotice is the report a message is about.
type OwnerTaxReportNotice struct {
	TenantID   sharedDomain.ID
	OwnerID    sharedDomain.ID
	ReportID   sharedDomain.ID
	DocumentID *sharedDomain.ID
	FiscalYear int
	Currency   string
	Remaining  int64
	NextDue    *time.Time
}

// OwnerTaxReportService builds, prints and sends the owner's tax report.
type OwnerTaxReportService struct {
	repo     interfaces.OwnerTaxReportRepository
	register reportRegister
	files    reportFiles
	docs     reportDocuments
	country  TenantCountryResolver
	agency   OwnerTaxNoticeAgency
	renderer OwnerTaxReportRenderer
	notifier OwnerTaxReportNotifier
	work     reportWork // P0.5e: the services of the year and their fees
	logger   sharedDomain.Logger
	now      func() time.Time
}

// NewOwnerTaxReportService builds the service. renderer and notifier may be nil (no PDF, no message).
func NewOwnerTaxReportService(repo interfaces.OwnerTaxReportRepository, register reportRegister, files reportFiles, docs reportDocuments,
	country TenantCountryResolver, agency OwnerTaxNoticeAgency) *OwnerTaxReportService {
	return &OwnerTaxReportService{repo: repo, register: register, files: files, docs: docs, country: country, agency: agency, now: time.Now}
}

type reportWork interface {
	Work(ctx context.Context, tenantID sharedDomain.ID, ownerID *sharedDomain.ID, year *int) ([]TaxServiceItemResponse, error)
}

// WithWork adds the work of the expanded tax service done in the year, with its fees (P0.5e).
func (s *OwnerTaxReportService) WithWork(w reportWork) *OwnerTaxReportService {
	s.work = w
	return s
}

// WithRenderer adds printing the report.
func (s *OwnerTaxReportService) WithRenderer(r OwnerTaxReportRenderer) *OwnerTaxReportService {
	s.renderer = r
	return s
}

// WithNotifier adds sending the report to the owner.
func (s *OwnerTaxReportService) WithNotifier(n OwnerTaxReportNotifier, logger sharedDomain.Logger) *OwnerTaxReportService {
	s.notifier, s.logger = n, logger
	return s
}

// --- The report ---------------------------------------------------------------------------------------------------

// OwnerTaxReportPayment is a payment on a tax file.
type OwnerTaxReportPayment struct {
	Date          time.Time `json:"date"`
	Amount        int64     `json:"amount"`
	Source        string    `json:"source"`
	ReceiptNumber string    `json:"receipt_number,omitempty"`
}

// OwnerTaxReportFile is one tax file of the report.
type OwnerTaxReportFile struct {
	DossierID     sharedDomain.ID `json:"dossier_id"`
	AssetLabel    string          `json:"asset_label"`
	Properties    string          `json:"properties"`
	ArticleNumber string          `json:"article_number"`
	// Assessed is the notice total; before the notice, last year's amount with Estimated set.
	Assessed      int64        `json:"assessed"`
	Estimated     bool         `json:"estimated"`
	Paid          RegisterPaid `json:"paid"`
	Remaining     int64        `json:"remaining"`
	Arrears       int64        `json:"arrears"`
	OverdueAmount int64        `json:"overdue_amount"`
	NextDueDate   *time.Time   `json:"next_due_date,omitempty"`
	NextDueAmount int64        `json:"next_due_amount"`
	// CatchUpDate and CatchUpAmount are the next catch-up payment when something was missed or arrears are owed (P0.4g).
	CatchUpDate   *time.Time              `json:"catch_up_date,omitempty"`
	CatchUpAmount int64                   `json:"catch_up_amount"`
	Reasons       []string                `json:"reasons"`
	OwnerNote     string                  `json:"owner_note"`
	Payments      []OwnerTaxReportPayment `json:"payments"`
}

// OwnerTaxReportTotals add up the files.
type OwnerTaxReportTotals struct {
	Assessed  int64 `json:"assessed"`
	Paid      int64 `json:"paid"`
	Credits   int64 `json:"credits"`
	Remaining int64 `json:"remaining"`
	Arrears   int64 `json:"arrears"`
	Overdue   int64 `json:"overdue"`
}

// OwnerTaxReportSetAside is what the funding plans set aside in a month.
type OwnerTaxReportSetAside struct {
	Month     time.Time `json:"month"`
	Amount    int64     `json:"amount"`
	Shortfall int64     `json:"shortfall"`
}

// OwnerTaxReportDue is an instalment still to pay.
type OwnerTaxReportDue struct {
	DossierID  sharedDomain.ID `json:"dossier_id"`
	AssetLabel string          `json:"asset_label"`
	DueDate    time.Time       `json:"due_date"`
	Amount     int64           `json:"amount"`
}

// OwnerTaxReportDocuments counts the documents of the owner's taxpayer profiles for the year.
type OwnerTaxReportDocuments struct {
	Held           int `json:"held"`
	BeingCollected int `json:"being_collected"`
	Missing        int `json:"missing"`
	NotAvailable   int `json:"not_available"`
}

// OwnerTaxReportCertificate is a certificate obtained.
type OwnerTaxReportCertificate struct {
	Kind       string            `json:"kind"`
	Name       map[string]string `json:"name"`
	FiscalYear int               `json:"fiscal_year"`
	ValidUntil *time.Time        `json:"valid_until,omitempty"`
	Valid      bool              `json:"valid"`
}

// OwnerTaxReport is the owner's tax report of a fiscal year.
type OwnerTaxReport struct {
	OwnerID         sharedDomain.ID `json:"owner_id"`
	OwnerName       string          `json:"owner_name"`
	OwnerSalutation string          `json:"owner_salutation"`
	// ownerTitle is the title printed before the name: the salutation when the agency shows titles.
	ownerTitle       string
	OwnerCode        string                      `json:"owner_code"`
	FiscalYear       int                         `json:"fiscal_year"`
	Currency         string                      `json:"currency"`
	Schedule         string                      `json:"schedule"`
	GeneratedAt      time.Time                   `json:"generated_at"`
	Files            []OwnerTaxReportFile        `json:"files"`
	Totals           OwnerTaxReportTotals        `json:"totals"`
	ReserveAvailable int64                       `json:"reserve_available"`
	SetAsides        []OwnerTaxReportSetAside    `json:"set_asides"`
	SetAsideTotal    int64                       `json:"set_aside_total"`
	NextDue          []OwnerTaxReportDue         `json:"next_due"`
	Documents        OwnerTaxReportDocuments     `json:"documents"`
	Certificates     []OwnerTaxReportCertificate `json:"certificates"`
	// Services is the work of the expanded tax service done in the year; ServicesTotal what it cost the owner.
	Services      []OwnerTaxReportWork `json:"services"`
	ServicesTotal int64                `json:"services_total"`
}

// OwnerTaxReportWork is a piece of work of the expanded tax service in the report.
type OwnerTaxReportWork struct {
	Service     string    `json:"service"`
	Description string    `json:"description"`
	PerformedOn time.Time `json:"performed_on"`
	Quantity    int       `json:"quantity"`
	Amount      int64     `json:"amount"`
}

// Build reads the owner's report of a fiscal year from the records.
func (s *OwnerTaxReportService) Build(ctx context.Context, tenantID, ownerID sharedDomain.ID, year int) (*OwnerTaxReport, error) {
	country := ""
	if s.country != nil {
		country = s.country(ctx, tenantID)
	}
	reg, err := s.register.Register(ctx, tenantID, country, RegisterQuery{FiscalYear: year, OwnerID: &ownerID})
	if err != nil {
		return nil, err
	}
	out := &OwnerTaxReport{OwnerID: ownerID, FiscalYear: year, Schedule: OwnerTaxReportQuarterly, GeneratedAt: s.now().UTC(),
		Files: []OwnerTaxReportFile{}, SetAsides: []OwnerTaxReportSetAside{}, NextDue: []OwnerTaxReportDue{}, Certificates: []OwnerTaxReportCertificate{},
		Services: []OwnerTaxReportWork{}}
	payments, err := s.payments(ctx, tenantID, ownerID, year)
	if err != nil {
		return nil, err
	}
	profiles := map[sharedDomain.ID]bool{}
	reserves := map[sharedDomain.ID]bool{}
	for _, row := range reg.Rows {
		if row.Owner.ID != ownerID {
			continue
		}
		if out.OwnerName == "" {
			out.OwnerName, out.OwnerSalutation, out.OwnerCode = row.Owner.Name, row.Owner.Salutation, row.Owner.Code
			out.ownerTitle = sharedDomain.TitleIfShown(ctx, tenantID, row.Owner.Salutation)
		}
		out.Currency = row.Currency
		if row.TaxpayerType != "" && row.TaxpayerType != "individual" {
			out.Schedule = OwnerTaxReportHalfYearly
		}
		if row.TaxpayerProfileID != nil {
			profiles[*row.TaxpayerProfileID] = true
		}
		if !reserves[row.Owner.ID] {
			reserves[row.Owner.ID] = true
			out.ReserveAvailable += row.ReserveAvailable
		}
		f := OwnerTaxReportFile{DossierID: row.DossierID, AssetLabel: row.AssetLabel, Properties: propertyNames(row.Properties),
			ArticleNumber: row.ArticleNumber, Assessed: row.Assessed, Paid: row.Paid, Remaining: row.Remaining, Arrears: row.Arrears,
			OverdueAmount: row.OverdueAmount, NextDueDate: row.NextDueDate, NextDueAmount: row.NextDueAmount, Reasons: row.Reasons,
			OwnerNote: row.OwnerNote, Payments: payments[row.DossierID]}
		if row.CatchUp != nil && row.CatchUp.Behind {
			f.CatchUpDate, f.CatchUpAmount = row.CatchUp.NextDate, row.CatchUp.NextAmount
		}
		if row.NoticeCount == 0 && row.PreviousAssessed != nil {
			f.Assessed, f.Estimated = *row.PreviousAssessed, true
		}
		if f.Reasons == nil {
			f.Reasons = []string{}
		}
		if f.Payments == nil {
			f.Payments = []OwnerTaxReportPayment{}
		}
		out.Files = append(out.Files, f)
		out.Totals.Assessed += f.Assessed
		out.Totals.Paid += row.Paid.Total
		out.Totals.Credits += row.Paid.CreditsWithholding + row.Paid.CreditsRelief
		out.Totals.Remaining += row.Remaining
		out.Totals.Arrears += row.Arrears
		out.Totals.Overdue += row.OverdueAmount
		if row.NextDueDate != nil && row.NextDueAmount > 0 {
			out.NextDue = append(out.NextDue, OwnerTaxReportDue{DossierID: row.DossierID, AssetLabel: row.AssetLabel, DueDate: *row.NextDueDate, Amount: row.NextDueAmount})
		}
	}
	sort.SliceStable(out.NextDue, func(i, j int) bool { return out.NextDue[i].DueDate.Before(out.NextDue[j].DueDate) })
	setAsides, err := s.repo.SetAsidesByMonth(ctx, tenantID, ownerID, year)
	if err != nil {
		return nil, err
	}
	for _, sa := range setAsides {
		out.SetAsides = append(out.SetAsides, OwnerTaxReportSetAside{Month: sa.Month, Amount: sa.Amount, Shortfall: sa.Shortfall})
		out.SetAsideTotal += sa.Amount
		if out.Currency == "" {
			out.Currency = sa.Currency
		}
	}
	if s.work != nil {
		items, err := s.work.Work(ctx, tenantID, &ownerID, &year)
		if err != nil {
			return nil, err
		}
		for _, it := range items {
			out.Services = append(out.Services, OwnerTaxReportWork{Service: it.Service, Description: it.Description, PerformedOn: it.PerformedOn,
				Quantity: it.Quantity, Amount: it.Amount})
			out.ServicesTotal += it.Amount
		}
	}
	if s.docs != nil {
		ids := make([]sharedDomain.ID, 0, len(profiles))
		for id := range profiles {
			ids = append(ids, id)
		}
		sort.Slice(ids, func(i, j int) bool { return ids[i].String() < ids[j].String() })
		for _, pid := range ids {
			docs, err := s.docs.Documents(ctx, tenantID, pid, year)
			if err != nil {
				return nil, err
			}
			for _, d := range docs.Documents {
				if d.FiscalYear != year {
					continue
				}
				switch d.Status {
				case domain.DocumentHeld:
					out.Documents.Held++
				case domain.DocumentRequested, domain.DocumentReceived:
					out.Documents.BeingCollected++
				case domain.DocumentMissing:
					out.Documents.Missing++
				case domain.DocumentNotAvailable, domain.DocumentNotHeld:
					out.Documents.NotAvailable++
				}
			}
			names := map[string]map[string]string{}
			for _, k := range docs.CertificateKinds {
				names[k.Code] = k.Name
			}
			for _, c := range docs.Certificates {
				if c.FileID == nil {
					continue
				}
				out.Certificates = append(out.Certificates, OwnerTaxReportCertificate{Kind: c.Kind, Name: names[c.Kind], FiscalYear: c.FiscalYear,
					ValidUntil: c.ValidUntil, Valid: c.Valid})
			}
		}
	}
	return out, nil
}

func propertyNames(props []DossierPropertyResponse) string {
	out := ""
	for i, p := range props {
		if i > 0 {
			out += ", "
		}
		out += p.Title
	}
	return out
}

// payments reads the owner's payments per tax file with the numbers of their verified receipts.
func (s *OwnerTaxReportService) payments(ctx context.Context, tenantID, ownerID sharedDomain.ID, year int) (map[sharedDomain.ID][]OwnerTaxReportPayment, error) {
	out := map[sharedDomain.ID][]OwnerTaxReportPayment{}
	if s.files == nil {
		return out, nil
	}
	files, err := s.files.ListFiles(ctx, tenantID, ownerID, &year)
	if err != nil {
		return nil, err
	}
	var receiptIDs []sharedDomain.ID
	for _, f := range files {
		for _, p := range f.Payments {
			if p.ReceiptID != nil {
				receiptIDs = append(receiptIDs, *p.ReceiptID)
			}
		}
	}
	numbers, err := s.repo.ReceiptNumbers(ctx, tenantID, receiptIDs)
	if err != nil {
		return nil, err
	}
	for _, f := range files {
		for _, p := range f.Payments {
			pay := OwnerTaxReportPayment{Date: p.Date, Amount: p.Amount, Source: p.Source}
			if p.ReceiptID != nil {
				pay.ReceiptNumber = numbers[*p.ReceiptID]
			}
			out[f.ID] = append(out[f.ID], pay)
		}
	}
	for id := range out {
		sort.SliceStable(out[id], func(i, j int) bool { return out[id][i].Date.Before(out[id][j].Date) })
	}
	return out, nil
}

// --- Schedule -------------------------------------------------------------------------------------------------------

// ReportPeriodDue returns the schedule period whose report is due on a day, for an owner on that schedule: the period
// whose last day is before that day by at most OwnerTaxReportSendWindow (quarter ends; for half-yearly, June and
// December). Never on the period's last day itself, which is not over. key is empty when none is due.
func ReportPeriodDue(day time.Time, schedule string) (key string, fiscalYear int) {
	day = time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, time.UTC)
	for _, end := range []time.Time{
		time.Date(day.Year(), 12, 31, 0, 0, 0, 0, time.UTC), time.Date(day.Year(), 9, 30, 0, 0, 0, 0, time.UTC),
		time.Date(day.Year(), 6, 30, 0, 0, 0, 0, time.UTC), time.Date(day.Year(), 3, 31, 0, 0, 0, 0, time.UTC),
		time.Date(day.Year()-1, 12, 31, 0, 0, 0, 0, time.UTC),
	} {
		if !day.After(end) || day.Sub(end) > OwnerTaxReportSendWindow {
			continue
		}
		quarter := (int(end.Month()) + 2) / 3
		if schedule == OwnerTaxReportHalfYearly {
			if quarter != 2 && quarter != 4 {
				continue
			}
			return fmt.Sprintf("%d-H%d", end.Year(), quarter/2), end.Year()
		}
		return fmt.Sprintf("%d-Q%d", end.Year(), quarter), end.Year()
	}
	return "", 0
}

// RunSchedule sends the reports due today to every owner with a tax file of the period's year who has not had it. A
// failing owner is logged and the others go on.
func (s *OwnerTaxReportService) RunSchedule(ctx context.Context, tenantID sharedDomain.ID) error {
	now := s.now()
	quarterKey, quarterYear := ReportPeriodDue(now, OwnerTaxReportQuarterly)
	halfKey, _ := ReportPeriodDue(now, OwnerTaxReportHalfYearly)
	if quarterKey == "" {
		return nil
	}
	keys := []string{quarterKey}
	if halfKey != "" {
		keys = append(keys, halfKey)
	}
	owners, err := s.repo.OwnersWithTaxFiles(ctx, tenantID, quarterYear, keys)
	if err != nil {
		return err
	}
	for _, o := range owners {
		key := quarterKey
		if o.LegalEntity {
			key = halfKey
		}
		if key == "" || o.Reported {
			continue
		}
		if _, err := s.send(ctx, tenantID, sharedDomain.NewID(), o.OwnerID, quarterYear, interfaces.OwnerTaxReportSchedule, key, nil, true); err != nil {
			s.warn("owner tax report not sent", tenantID, o.OwnerID, err)
		}
	}
	return nil
}

func (s *OwnerTaxReportService) warn(msg string, tenantID, ownerID sharedDomain.ID, err error) {
	if s.logger != nil {
		s.logger.Warn(msg, sharedDomain.Field{Key: "tenant_id", Value: tenantID.String()},
			sharedDomain.Field{Key: "owner_id", Value: ownerID.String()}, sharedDomain.Field{Key: "error", Value: err.Error()})
	}
}

// --- Printing and sending -------------------------------------------------------------------------------------------

// OwnerTaxReportRecordResponse is a report generated for an owner.
type OwnerTaxReportRecordResponse struct {
	ID          sharedDomain.ID  `json:"id"`
	FiscalYear  int              `json:"fiscal_year"`
	PeriodKey   string           `json:"period_key"`
	Trigger     string           `json:"trigger"`
	DocumentID  *sharedDomain.ID `json:"document_id,omitempty"`
	SentAt      *time.Time       `json:"sent_at,omitempty"`
	SentTo      string           `json:"sent_to,omitempty"`
	CreatedAt   time.Time        `json:"created_at"`
	PDFURL      string           `json:"pdf_url,omitempty"`
	PDFRenderer string           `json:"pdf_status,omitempty"`
}

func reportRecordResponse(r interfaces.OwnerTaxReportRecord) OwnerTaxReportRecordResponse {
	return OwnerTaxReportRecordResponse{ID: r.ID, FiscalYear: r.FiscalYear, PeriodKey: r.PeriodKey, Trigger: r.Trigger, DocumentID: r.DocumentID,
		SentAt: r.SentAt, SentTo: r.SentTo, CreatedAt: r.CreatedAt}
}

// GenerateReportRequest prints the owner's report of a year, and sends it to the owner when Send is set.
type GenerateReportRequest struct {
	OwnerID    sharedDomain.ID `json:"owner_id" validate:"required"`
	FiscalYear int             `json:"fiscal_year" validate:"required,min=2000,max=2200"`
	Send       bool            `json:"send"`
}

// Generate prints the owner's report on demand, and sends it when asked.
func (s *OwnerTaxReportService) Generate(ctx context.Context, tenantID sharedDomain.ID, req GenerateReportRequest, by sharedDomain.ID) (*OwnerTaxReportRecordResponse, error) {
	id := sharedDomain.NewID()
	return s.send(ctx, tenantID, id, req.OwnerID, req.FiscalYear, interfaces.OwnerTaxReportOnDemand, "on_demand:"+id.String(), &by, req.Send)
}

func (s *OwnerTaxReportService) send(ctx context.Context, tenantID, recordID, ownerID sharedDomain.ID, year int, trigger, periodKey string, by *sharedDomain.ID,
	notify bool) (*OwnerTaxReportRecordResponse, error) {
	if s.renderer == nil {
		return nil, domain.NewFiscalError(domain.ErrCodeReportUnavailable, "the report cannot be printed")
	}
	report, err := s.Build(ctx, tenantID, ownerID, year)
	if err != nil {
		return nil, err
	}
	if len(report.Files) == 0 {
		return nil, domain.NewFiscalError(domain.ErrCodeReportNoTaxFile, "the owner has no tax file for this year")
	}
	now := s.now().UTC()
	rec := interfaces.OwnerTaxReportRecord{ID: recordID, TenantID: tenantID, OwnerID: ownerID, FiscalYear: year, PeriodKey: periodKey,
		Trigger: trigger, CreatedBy: by, CreatedAt: now}
	claimed, err := s.repo.Claim(ctx, rec)
	if err != nil {
		return nil, err
	}
	if !claimed {
		return nil, domain.NewFiscalError(domain.ErrCodeReportAlreadySent, "the report of this period was already sent")
	}
	lang := "fr"
	agencyName := ""
	if s.agency != nil {
		if name, l, err := s.agency.AgencyNameAndLanguage(ctx, tenantID); err == nil {
			agencyName, lang = name, l
		}
	}
	generatedBy := sharedDomain.ID{}
	if by != nil {
		generatedBy = *by
	}
	printed, err := s.renderer.RenderTaxReport(ctx, OwnerTaxReportRender{TenantID: tenantID, OwnerID: ownerID, FiscalYear: year, Language: lang,
		GeneratedBy: generatedBy, Data: ReportTemplateData(report, agencyName, lang)})
	if err != nil {
		_ = s.repo.Release(ctx, tenantID, rec.ID)
		return nil, fmt.Errorf("print the owner tax report: %w", err)
	}
	docID := printed.DocumentID
	rec.DocumentID = &docID
	if err := s.repo.SetDocument(ctx, tenantID, rec.ID, rec.DocumentID, nil, ""); err != nil {
		return nil, err
	}
	if notify && s.notifier != nil {
		var next *time.Time
		if len(report.NextDue) > 0 {
			next = &report.NextDue[0].DueDate
		}
		sentTo, err := s.notifier.NotifyTaxReport(context.WithoutCancel(ctx), OwnerTaxReportNotice{TenantID: tenantID, OwnerID: ownerID, ReportID: rec.ID,
			DocumentID: rec.DocumentID, FiscalYear: year, Currency: report.Currency, Remaining: report.Totals.Remaining, NextDue: next})
		if err != nil {
			s.warn("owner tax report: message not sent", tenantID, ownerID, err)
		} else if sentTo != "" {
			sentAt := s.now().UTC()
			rec.SentAt, rec.SentTo = &sentAt, sentTo
			if err := s.repo.SetDocument(ctx, tenantID, rec.ID, rec.DocumentID, rec.SentAt, sentTo); err != nil {
				return nil, err
			}
		}
	}
	res := reportRecordResponse(rec)
	res.PDFURL, res.PDFRenderer = printed.PDFDownloadURL, printed.Status
	return &res, nil
}

// DefaultYear is the year the report screens open on: the latest fiscal year up to this one with a tax file (of the
// owner when given), else this year. In January it is still the closing year until the new year's tax files exist.
func (s *OwnerTaxReportService) DefaultYear(ctx context.Context, tenantID sharedDomain.ID, ownerID *sharedDomain.ID) (int, error) {
	now := s.now().UTC().Year()
	y, err := s.repo.LatestTaxFileYear(ctx, tenantID, ownerID, now)
	if err != nil {
		return 0, err
	}
	if y == 0 {
		return now, nil
	}
	return y, nil
}

// History returns the reports generated for an owner, newest first.
func (s *OwnerTaxReportService) History(ctx context.Context, tenantID, ownerID sharedDomain.ID) ([]OwnerTaxReportRecordResponse, error) {
	rows, err := s.repo.List(ctx, tenantID, ownerID)
	if err != nil {
		return nil, err
	}
	out := make([]OwnerTaxReportRecordResponse, 0, len(rows))
	for _, r := range rows {
		out = append(out, reportRecordResponse(r))
	}
	return out, nil
}

// LatestPDF returns a link to the PDF of the owner's latest printed report of a year ("" when none).
func (s *OwnerTaxReportService) LatestPDF(ctx context.Context, tenantID, ownerID sharedDomain.ID, year int) (string, error) {
	if s.renderer == nil {
		return "", nil
	}
	rows, err := s.repo.List(ctx, tenantID, ownerID)
	if err != nil {
		return "", err
	}
	for _, r := range rows {
		if r.FiscalYear == year && r.DocumentID != nil {
			url, err := s.renderer.TaxReportPDFURL(ctx, tenantID, *r.DocumentID)
			if err != nil {
				return "", nil // still rendering, or gone
			}
			return url, nil
		}
	}
	return "", nil
}

// PDFURL returns a link to the PDF of one of the owner's reports.
func (s *OwnerTaxReportService) PDFURL(ctx context.Context, tenantID, ownerID, reportID sharedDomain.ID) (string, error) {
	rec, err := s.repo.Get(ctx, tenantID, reportID)
	if err != nil {
		return "", err
	}
	if rec == nil || rec.OwnerID != ownerID || rec.DocumentID == nil || s.renderer == nil {
		return "", domain.NewFiscalError(domain.ErrCodeReportNotFound, "report not found")
	}
	url, err := s.renderer.TaxReportPDFURL(ctx, tenantID, *rec.DocumentID)
	if err != nil {
		return "", domain.NewFiscalError(domain.ErrCodeReportNotReady, "the report is still being printed")
	}
	return url, nil
}

// --- Template data --------------------------------------------------------------------------------------------------

// ReportTemplateData is the report as the tax statement template prints it, worded in lang ("en" or "fr").
func ReportTemplateData(r *OwnerTaxReport, agencyName, lang string) map[string]interface{} {
	money := func(v int64) string { return noticeMoney(v, r.Currency) }
	date := func(t *time.Time) string {
		if t == nil {
			return ""
		}
		return noticeDate(*t, lang)
	}
	files := make([]map[string]interface{}, 0, len(r.Files))
	for _, f := range r.Files {
		pays := make([]map[string]interface{}, 0, len(f.Payments))
		for _, p := range f.Payments {
			d := p.Date
			pays = append(pays, map[string]interface{}{"date": date(&d), "amount": money(p.Amount), "source": reportSourceLabel(p.Source, lang),
				"receipt": p.ReceiptNumber})
		}
		reasons := make([]string, 0, len(f.Reasons))
		for _, code := range f.Reasons {
			reasons = append(reasons, reportReasonLabel(code, lang))
		}
		credits := f.Paid.CreditsWithholding + f.Paid.CreditsRelief
		files = append(files, map[string]interface{}{
			"asset": f.AssetLabel, "properties": f.Properties, "article": f.ArticleNumber, "assessed": money(f.Assessed), "estimated": f.Estimated,
			"paid": money(f.Paid.Total), "from_reserve": money(f.Paid.FromReserve), "by_owner": money(f.Paid.ByOwner), "credits": money(credits),
			"has_credits": credits > 0, "remaining": money(f.Remaining), "has_remaining": f.Remaining > 0, "arrears": money(f.Arrears),
			"has_arrears": f.Arrears > 0, "next_due": date(f.NextDueDate), "next_due_amount": money(f.NextDueAmount), "reasons": reasons,
			"catch_up_date": date(f.CatchUpDate), "catch_up_amount": money(f.CatchUpAmount), "has_catch_up": f.CatchUpAmount > 0,
			"note": f.OwnerNote, "payments": pays, "has_payments": len(pays) > 0, "has_reasons": len(reasons) > 0,
		})
	}
	setAsides := make([]map[string]interface{}, 0, len(r.SetAsides))
	for _, sa := range r.SetAsides {
		m := sa.Month
		setAsides = append(setAsides, map[string]interface{}{"month": reportMonth(m, lang), "amount": money(sa.Amount),
			"shortfall": money(sa.Shortfall), "has_shortfall": sa.Shortfall > 0})
	}
	dues := make([]map[string]interface{}, 0, len(r.NextDue))
	for _, d := range r.NextDue {
		dd := d.DueDate
		dues = append(dues, map[string]interface{}{"asset": d.AssetLabel, "date": date(&dd), "amount": money(d.Amount)})
	}
	certs := make([]map[string]interface{}, 0, len(r.Certificates))
	for _, c := range r.Certificates {
		name := c.Name[lang]
		if name == "" {
			name = c.Name["en"]
		}
		certs = append(certs, map[string]interface{}{"name": name, "year": strconv.Itoa(c.FiscalYear), "valid_until": date(c.ValidUntil), "valid": c.Valid})
	}
	services := make([]map[string]interface{}, 0, len(r.Services))
	for _, sv := range r.Services {
		d := sv.PerformedOn
		label := sv.Description
		if label == "" {
			label = reportServiceLabel(sv.Service, lang)
		}
		fee := money(sv.Amount)
		if sv.Amount == 0 {
			fee = map[string]string{"en": "included", "fr": "inclus"}[lang]
			if fee == "" {
				fee = "inclus"
			}
		}
		services = append(services, map[string]interface{}{"date": date(&d), "label": label, "fee": fee})
	}
	gen := r.GeneratedAt
	return map[string]interface{}{
		"services": services, "has_services": len(services) > 0, "services_total": money(r.ServicesTotal),
		"report": true, "agency_name": agencyName, "owner_name": sharedDomain.PartyDisplayName(r.OwnerName, r.ownerTitle, "", lang, false), "owner_code": r.OwnerCode, "tax_year": r.FiscalYear,
		"generated_on": date(&gen), "files": files,
		"totals": map[string]interface{}{"assessed": money(r.Totals.Assessed), "paid": money(r.Totals.Paid), "credits": money(r.Totals.Credits),
			"remaining": money(r.Totals.Remaining), "arrears": money(r.Totals.Arrears), "has_arrears": r.Totals.Arrears > 0,
			"overdue": money(r.Totals.Overdue), "has_overdue": r.Totals.Overdue > 0},
		"reserve": money(r.ReserveAvailable), "set_asides": setAsides, "has_set_asides": len(setAsides) > 0, "set_aside_total": money(r.SetAsideTotal),
		"next_due": dues, "has_next_due": len(dues) > 0,
		"documents": map[string]interface{}{"held": r.Documents.Held, "being_collected": r.Documents.BeingCollected, "missing": r.Documents.Missing,
			"not_available": r.Documents.NotAvailable},
		"certificates": certs, "has_certificates": len(certs) > 0,
	}
}

func reportMonth(t time.Time, lang string) string {
	en := []string{"January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"}
	fr := []string{"janvier", "février", "mars", "avril", "mai", "juin", "juillet", "août", "septembre", "octobre", "novembre", "décembre"}
	if lang == "en" {
		return fmt.Sprintf("%s %d", en[t.Month()-1], t.Year())
	}
	return fmt.Sprintf("%s %d", fr[t.Month()-1], t.Year())
}

func reportServiceLabel(service, lang string) string {
	labels := map[string][2]string{
		domain.ServiceReconstruction:     {"History reconstruction", "Reconstitution de l'historique"},
		domain.ServiceReconstructionYear: {"Year of history", "Année d'historique"},
		domain.ServiceCollection:         {"Visit to the tax office", "Visite à la recette"},
		domain.ServiceCertificate:        {"Tax certificate", "Attestation fiscale"},
		domain.ServiceRepresentation:     {"Representation at the tax office", "Représentation auprès de l'administration fiscale"},
	}
	return pick(labels, service, lang)
}

func reportSourceLabel(source, lang string) string {
	labels := map[string][2]string{
		OwnerTaxSourceAgency:            {"Paid by the agency", "Payé par l'agence"},
		OwnerTaxSourceOwner:             {"Paid by the owner", "Payé par le propriétaire"},
		OwnerTaxSourceRenterWithholding: {"Withheld by a renter", "Retenu par un locataire"},
		OwnerTaxSourceStatement:         {"Per the account statement", "Selon la fiche de compte"},
	}
	return pick(labels, source, lang)
}

func reportReasonLabel(code, lang string) string {
	labels := map[string][2]string{
		DelayNoNotice:              {"The tax notice has not been received yet.", "L'avis d'imposition n'a pas encore été reçu."},
		DelayReserveShort:          {"The money set aside does not cover the instalment yet.", "L'argent mis de côté ne couvre pas encore l'échéance."},
		DelayOwnerPaidAwaitReceipt: {"You paid directly; we are waiting for the receipt.", "Vous avez payé directement ; nous attendons la quittance."},
		DelayPlanNotApproved:       {"The plan for setting money aside is waiting for your approval.", "Le plan de mise de côté attend votre accord."},
		DelayNoPlan:                {"No money is being set aside for this tax.", "Aucune somme n'est mise de côté pour cet impôt."},
		DelayArrears:               {"Tax from earlier years remains to be paid.", "Des impôts d'années antérieures restent à payer."},
		DelayPaidNotBooked:         {"A payment is made and being recorded.", "Un paiement est fait et en cours d'enregistrement."},
	}
	return pick(labels, code, lang)
}

func pick(labels map[string][2]string, key, lang string) string {
	l, ok := labels[key]
	if !ok {
		return key
	}
	if lang == "en" {
		return l[0]
	}
	return l[1]
}
