package services

import (
	"context"
	"sort"
	"strings"
	"time"

	"maagi/internal/modules/tax/application/interfaces"
	"maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// tax_register_service.go — the tax status register (property tax redesign P0.5a). One row per tax file of a fiscal
// year: who, what was assessed (with last year's amount as the reference, since no estimate is stored), what was
// paid and from where, what is owed, the owner's reserve and shortfall, the documents, flags and the reasons a
// payment is late. Totals per accounting post count an owner's reserve once. Everything is read from the records
// on each call.

// Register flags (the frontend words them).
const (
	RegisterFlagOverdue                = "overdue"
	RegisterFlagShortfall              = "shortfall"
	RegisterFlagNoNotice               = "no_notice"
	RegisterFlagLinesToComplete        = "lines_to_complete"
	RegisterFlagReceiptsMissing        = "receipts_missing"
	RegisterFlagStatementFileMissing   = "statement_file_missing"
	RegisterFlagDifferences            = "differences"
	RegisterFlagStatementToRequest     = "statement_to_request"
	RegisterFlagTaxpayerAccountMissing = "taxpayer_account_missing"
	RegisterFlagCreditsHeld            = "credits_held"
	// RegisterFilterMissingDocuments is a filter, not a flag: a notice, its lines, a receipt or a statement missing.
	RegisterFilterMissingDocuments = "missing_documents"
)

// Reasons a payment is late, in the order they are shown (the frontend words them).
const (
	DelayNoNotice              = "no_notice"
	DelayReserveShort          = "reserve_short"
	DelayOwnerPaidAwaitReceipt = "owner_paid_receipt_awaited"
	DelayPlanNotApproved       = "plan_not_approved"
	DelayNoPlan                = "no_plan"
	DelayArrears               = "arrears"
	DelayPaidNotBooked         = "paid_not_booked"
)

// Document states on the register.
const (
	DocHeld        = "held"
	DocMissing     = "missing"
	DocToComplete  = "to_complete"
	DocFileMissing = "file_missing"
	DocToRequest   = "to_request"
)

// RegisterPlannedReader is what payments not yet sent hold on owners' reserves.
type RegisterPlannedReader interface {
	PlannedFromReserve(ctx context.Context, tenantID sharedDomain.ID, exclude *sharedDomain.ID, ownerIDs []sharedDomain.ID) (map[sharedDomain.ID]int64, error)
}

// RegisterFiscalYears finds the fiscal year of a country.
type RegisterFiscalYears interface {
	GetFiscalYear(ctx context.Context, tenantID sharedDomain.ID, countryCode string, year int) (*domain.FiscalYear, error)
}

// TaxRegisterService builds the register.
type TaxRegisterService struct {
	rows     interfaces.TaxRegisterRepository
	years    RegisterFiscalYears
	reserves OwnerReserveReader    // nil: reserves read as zero
	planned  RegisterPlannedReader // nil: nothing held by open payments
	catchUp  *CatchUpService       // nil: no catch-up, arrears as carried in (P0.4g)
	now      func() time.Time
}

// WithCatchUp reads the arrears live and adds each row's next catch-up payment (P0.4g).
func (s *TaxRegisterService) WithCatchUp(c *CatchUpService) *TaxRegisterService {
	s.catchUp = c
	return s
}

// RegisterCatchUp is a row's next catch-up payment: what to pay by the next due date to catch up.
type RegisterCatchUp struct {
	Behind         bool       `json:"behind"`
	NextDate       *time.Time `json:"next_date,omitempty"`
	NextAmount     int64      `json:"next_amount"`
	DueNow         int64      `json:"due_now"`
	ArrearsCovered int64      `json:"arrears_covered"`
}

// NewTaxRegisterService builds the service; reserves and planned may be nil.
func NewTaxRegisterService(rows interfaces.TaxRegisterRepository, years RegisterFiscalYears, reserves OwnerReserveReader, planned RegisterPlannedReader) *TaxRegisterService {
	return &TaxRegisterService{rows: rows, years: years, reserves: reserves, planned: planned, now: time.Now}
}

// RegisterQuery selects the register. Flag keeps the rows carrying a flag (or missing_documents).
type RegisterQuery struct {
	FiscalYear     int
	AccountingPost string
	OwnerID        *sharedDomain.ID
	Flag           string
	Search         string
}

// RegisterOwner is the taxpayer of a row.
type RegisterOwner struct {
	ID   sharedDomain.ID `json:"id"`
	Name string          `json:"name"`
	// Salutation is the person's title code (none for a company); the screens put it before the name.
	Salutation string `json:"salutation"`
	Code       string `json:"code"`
}

// RegisterPaid is what a tax file has received, by source. Total is what the instalments show paid (the reserve,
// advances, the owner and opening payments); credits come on top.
type RegisterPaid struct {
	Total              int64 `json:"total"`
	FromReserve        int64 `json:"from_reserve"`
	Advance            int64 `json:"advance"`
	ByOwner            int64 `json:"by_owner"`
	Opening            int64 `json:"opening"`
	CreditsWithholding int64 `json:"credits_withholding"`
	CreditsRelief      int64 `json:"credits_relief"`
}

// RegisterDocuments is what is held for a tax file.
type RegisterDocuments struct {
	// Notice: held, to_complete (recorded by its total) or missing.
	Notice string `json:"notice"`
	// NoticeImported is true when a notice was imported and not yet checked against the paper notice.
	NoticeImported bool `json:"notice_imported"`
	// Statement: held (a statement dated in the year or later), file_missing or to_request.
	Statement       string     `json:"statement"`
	LastStatementAt *time.Time `json:"last_statement_at,omitempty"`
	ReceiptsMissing int64      `json:"receipts_missing"`
}

// RegisterRowResponse is one tax file of the register. Amounts are in minor units of currency.
type RegisterRowResponse struct {
	DossierID               sharedDomain.ID           `json:"dossier_id"`
	Owner                   RegisterOwner             `json:"owner"`
	TaxpayerProfileID       *sharedDomain.ID          `json:"taxpayer_profile_id,omitempty"`
	TaxpayerType            string                    `json:"taxpayer_type"`
	AssetLabel              string                    `json:"asset_label"`
	AssetAuthorityReference string                    `json:"asset_authority_reference"`
	Properties              []DossierPropertyResponse `json:"properties"`
	AccountingPost          string                    `json:"accounting_post"`
	ArticleNumber           string                    `json:"article_number"`
	Currency                string                    `json:"currency"`
	Assessed                int64                     `json:"assessed"`
	NoticeCount             int64                     `json:"notice_count"`
	// PreviousAssessed is last year's notice total for the same asset, else last year's tax the opening position gave
	// (null without either); Gap is assessed less it.
	PreviousAssessed *int64 `json:"previous_assessed"`
	Gap              *int64 `json:"gap"`
	// Estimated is the amount communicated to the owner before the notice (P0.4e); EstimateGap is assessed less it.
	Estimated        *int64            `json:"estimated,omitempty"`
	EstimateGap      *int64            `json:"estimate_gap,omitempty"`
	Paid             RegisterPaid      `json:"paid"`
	Obligations      int64             `json:"obligations"`
	Remaining        int64             `json:"remaining"`
	Arrears          int64             `json:"arrears"`
	NextDueDate      *time.Time        `json:"next_due_date,omitempty"`
	NextDueAmount    int64             `json:"next_due_amount"`
	OverdueAmount    int64             `json:"overdue_amount"`
	Planned          int64             `json:"planned"`
	ReserveAvailable int64             `json:"reserve_available"`
	Shortfall        int64             `json:"shortfall"`
	Documents        RegisterDocuments `json:"documents"`
	OpenDifferences  int64             `json:"open_differences"`
	Flags            []string          `json:"flags"`
	Reasons          []string          `json:"reasons"`
	OwnerNote        string            `json:"owner_note"`
	// CatchUp is the next catch-up payment (P0.4g); absent when not computed.
	CatchUp *RegisterCatchUp `json:"catch_up,omitempty"`
}

// RegisterTotals add up rows. ReserveAvailable and Shortfall count each owner once.
type RegisterTotals struct {
	AccountingPost   string `json:"accounting_post"`
	Rows             int    `json:"rows"`
	Assessed         int64  `json:"assessed"`
	Paid             int64  `json:"paid"`
	Credits          int64  `json:"credits"`
	Remaining        int64  `json:"remaining"`
	Arrears          int64  `json:"arrears"`
	OverdueAmount    int64  `json:"overdue_amount"`
	ReserveAvailable int64  `json:"reserve_available"`
	Shortfall        int64  `json:"shortfall"`
}

// RegisterResponse is the register of a fiscal year.
type RegisterResponse struct {
	FiscalYear int                   `json:"fiscal_year"`
	Currency   string                `json:"currency"`
	Rows       []RegisterRowResponse `json:"rows"`
	ByPost     []RegisterTotals      `json:"totals_by_accounting_post"`
	Totals     RegisterTotals        `json:"totals"`
}

// Register returns the register of a fiscal year (empty when the year is not open).
func (s *TaxRegisterService) Register(ctx context.Context, tenantID sharedDomain.ID, countryCode string, q RegisterQuery) (*RegisterResponse, error) {
	if countryCode == "" {
		return nil, domain.NewFiscalError(domain.ErrCodeCountryUnknown, "tenant country is not set")
	}
	if q.FiscalYear == 0 {
		q.FiscalYear = s.now().UTC().Year()
	}
	out := &RegisterResponse{FiscalYear: q.FiscalYear, Rows: []RegisterRowResponse{}, ByPost: []RegisterTotals{}}
	fy, err := s.years.GetFiscalYear(ctx, tenantID, strings.ToUpper(countryCode), q.FiscalYear)
	if err != nil {
		return nil, err
	}
	if fy == nil {
		return out, nil
	}
	rows, err := s.rows.ListRegisterRows(ctx, tenantID, interfaces.RegisterFilter{FiscalYearID: fy.ID, OwnerID: q.OwnerID, Search: q.Search})
	if err != nil {
		return nil, err
	}
	free, err := s.freeReserves(ctx, tenantID, rows)
	if err != nil {
		return nil, err
	}
	var catchUps map[sharedDomain.ID]CatchUpResult
	if s.catchUp != nil && len(rows) > 0 {
		in := make([]CatchUpRow, 0, len(rows))
		for _, r := range rows {
			remaining := r.ObligationsTotal - r.PaidTotal - r.CreditsApplied
			if remaining < 0 {
				remaining = 0
			}
			in = append(in, CatchUpRow{DossierID: r.DossierID, Remaining: remaining, Drafts: r.PlannedAmount})
		}
		if catchUps, err = s.catchUp.Schedules(ctx, tenantID, q.FiscalYear, in); err != nil {
			return nil, err
		}
		// The arrears are read live (a payment towards past years lowers them), not as carried in at opening.
		for i := range rows {
			if c, ok := catchUps[rows[i].DossierID]; ok {
				rows[i].CarriedForward = c.Arrears
			}
		}
	}
	built := BuildRegister(rows, free, q.FiscalYear)
	for i := range built {
		if c, ok := catchUps[built[i].DossierID]; ok {
			built[i].CatchUp = &RegisterCatchUp{Behind: c.Schedule.Behind, NextDate: c.Schedule.NextDate, NextAmount: c.Schedule.NextAmount,
				DueNow: c.Schedule.DueNow, ArrearsCovered: c.ArrearsCovered}
		}
	}
	post := domain.NormalizeAccountingPost(q.AccountingPost)
	for _, r := range built {
		if post != "" && r.AccountingPost != post {
			continue
		}
		if q.Flag != "" && !registerRowMatches(r, q.Flag) {
			continue
		}
		out.Rows = append(out.Rows, r)
	}
	out.ByPost, out.Totals = RegisterTotalsOf(out.Rows)
	if len(out.Rows) > 0 {
		out.Currency = out.Rows[0].Currency
	}
	return out, nil
}

func (s *TaxRegisterService) freeReserves(ctx context.Context, tenantID sharedDomain.ID, rows []interfaces.RegisterRow) (map[sharedDomain.ID]int64, error) {
	free := map[sharedDomain.ID]int64{}
	if s.reserves == nil || len(rows) == 0 {
		return free, nil
	}
	seen := map[sharedDomain.ID]bool{}
	var owners []sharedDomain.ID
	for _, r := range rows {
		if !seen[r.OwnerID] {
			seen[r.OwnerID] = true
			owners = append(owners, r.OwnerID)
		}
	}
	reserved, err := s.reserves.ReservedForOwners(ctx, tenantID, owners)
	if err != nil {
		return nil, err
	}
	held := map[sharedDomain.ID]int64{}
	if s.planned != nil {
		if held, err = s.planned.PlannedFromReserve(ctx, tenantID, nil, owners); err != nil {
			return nil, err
		}
	}
	for _, o := range owners {
		if f := reserved[o] - held[o]; f > 0 {
			free[o] = f
		}
	}
	return free, nil
}

// BuildRegister turns the rows read into register rows: the owner's free reserve, the shortfall (what is overdue
// on the owner's tax files of the year beyond that reserve, the same for each of the owner's rows), the documents,
// the flags and the reasons for a delay.
func BuildRegister(rows []interfaces.RegisterRow, freeReserve map[sharedDomain.ID]int64, fiscalYear int) []RegisterRowResponse {
	overdueByOwner := map[sharedDomain.ID]int64{}
	for _, r := range rows {
		overdueByOwner[r.OwnerID] += r.OverdueAmount
	}
	out := make([]RegisterRowResponse, 0, len(rows))
	for _, r := range rows {
		remaining := r.ObligationsTotal - r.PaidTotal - r.CreditsApplied
		if remaining < 0 {
			remaining = 0
		}
		shortfall := overdueByOwner[r.OwnerID] - freeReserve[r.OwnerID]
		if shortfall < 0 {
			shortfall = 0
		}
		row := RegisterRowResponse{
			DossierID: r.DossierID, Owner: RegisterOwner{ID: r.OwnerID, Name: r.OwnerName, Salutation: r.OwnerSalutation, Code: r.OwnerCode},
			TaxpayerProfileID: r.TaxpayerProfileID, TaxpayerType: r.TaxpayerType, AssetLabel: r.AssetLabel,
			AssetAuthorityReference: r.AssetAuthorityReference, Properties: []DossierPropertyResponse{},
			AccountingPost: domain.NormalizeAccountingPost(r.AccountingPost), ArticleNumber: r.ArticleNumber, Currency: r.Currency,
			Assessed: r.Assessed, NoticeCount: r.NoticeCount,
			Paid: RegisterPaid{Total: r.PaidTotal, FromReserve: r.PaidFromReserve, Advance: r.PaidByAdvance, ByOwner: r.PaidByOwner,
				Opening: r.PaidOpening, CreditsWithholding: r.CreditsWithholding, CreditsRelief: r.CreditsRelief},
			Obligations: r.ObligationsTotal, Remaining: remaining, Arrears: r.CarriedForward, NextDueDate: r.NextDueDate,
			NextDueAmount: r.NextDueAmount, OverdueAmount: r.OverdueAmount, Planned: r.PlannedAmount,
			ReserveAvailable: freeReserve[r.OwnerID], Shortfall: shortfall, OpenDifferences: r.OpenDifferenceRows,
			Flags: []string{}, Reasons: []string{}, OwnerNote: r.OwnerNote,
		}
		for _, p := range r.Properties {
			row.Properties = append(row.Properties, DossierPropertyResponse{ID: p.ID, Title: p.Title, Code: p.Code})
		}
		prev, hasPrev := r.PreviousAssessed, r.PreviousHasNotice
		if !hasPrev && r.PreviousYearTotal != nil {
			prev, hasPrev = *r.PreviousYearTotal, true
		}
		if hasPrev {
			gap := r.Assessed - prev
			row.PreviousAssessed = &prev
			if r.NoticeCount > 0 {
				row.Gap = &gap
			}
		}
		if r.EstimatedTotal != nil {
			est := *r.EstimatedTotal
			row.Estimated = &est
			if r.NoticeCount > 0 {
				eg := r.Assessed - est
				row.EstimateGap = &eg
			}
		}
		row.Documents = registerDocuments(r, fiscalYear)
		row.Flags = registerFlags(r, row)
		row.Reasons = DelayReasons(r, shortfall)
		out = append(out, row)
	}
	return out
}

func registerDocuments(r interfaces.RegisterRow, fiscalYear int) RegisterDocuments {
	d := RegisterDocuments{Notice: DocHeld, NoticeImported: r.NoticesImported > 0, Statement: DocToRequest, LastStatementAt: r.LastStatementAt, ReceiptsMissing: r.ReceiptsMissing}
	switch {
	case r.NoticeCount == 0:
		d.Notice = DocMissing
	case r.LinesToComplete > 0:
		d.Notice = DocToComplete
	}
	switch {
	case r.StatementFilesMissing > 0:
		d.Statement = DocFileMissing
	case r.LastStatementAt != nil && r.LastStatementAt.UTC().Year() >= fiscalYear:
		d.Statement = DocHeld
	}
	return d
}

func registerFlags(r interfaces.RegisterRow, row RegisterRowResponse) []string {
	flags := []string{}
	add := func(on bool, f string) {
		if on {
			flags = append(flags, f)
		}
	}
	add(r.OverdueAmount > 0, RegisterFlagOverdue)
	add(row.Shortfall > 0, RegisterFlagShortfall)
	add(r.NoticeCount == 0, RegisterFlagNoNotice)
	add(r.LinesToComplete > 0, RegisterFlagLinesToComplete)
	add(r.ReceiptsMissing > 0, RegisterFlagReceiptsMissing)
	add(r.StatementFilesMissing > 0, RegisterFlagStatementFileMissing)
	add(r.OpenDifferenceRows > 0, RegisterFlagDifferences)
	add(row.Documents.Statement == DocToRequest, RegisterFlagStatementToRequest)
	add(r.AccountNumberMissing, RegisterFlagTaxpayerAccountMissing)
	add(r.CreditsHeld > 0, RegisterFlagCreditsHeld)
	return flags
}

// DelayReasons explains why a tax file has nothing assessed yet or is late, from its records, in display order.
func DelayReasons(r interfaces.RegisterRow, shortfall int64) []string {
	reasons := []string{}
	if r.NoticeCount == 0 {
		reasons = append(reasons, DelayNoNotice)
	}
	if r.OverdueAmount <= 0 {
		return reasons
	}
	if shortfall > 0 {
		reasons = append(reasons, DelayReserveShort)
	}
	if r.OwnerReceiptsMissing > 0 {
		reasons = append(reasons, DelayOwnerPaidAwaitReceipt)
	}
	switch {
	case r.HasActivePlan:
	case r.HasProposedPlan:
		reasons = append(reasons, DelayPlanNotApproved)
	default:
		reasons = append(reasons, DelayNoPlan)
	}
	if r.CarriedForward > 0 {
		reasons = append(reasons, DelayArrears)
	}
	if r.PaidNotBooked {
		reasons = append(reasons, DelayPaidNotBooked)
	}
	return reasons
}

func registerRowMatches(r RegisterRowResponse, flag string) bool {
	if flag == RegisterFilterMissingDocuments {
		for _, f := range r.Flags {
			switch f {
			case RegisterFlagNoNotice, RegisterFlagLinesToComplete, RegisterFlagReceiptsMissing,
				RegisterFlagStatementFileMissing, RegisterFlagStatementToRequest:
				return true
			}
		}
		return false
	}
	for _, f := range r.Flags {
		if f == flag {
			return true
		}
	}
	return false
}

// RegisterTotalsOf adds up rows per accounting post (sorted by post, the rows without a post last) and for all. An
// owner's reserve and shortfall count once in each total they appear in.
func RegisterTotalsOf(rows []RegisterRowResponse) ([]RegisterTotals, RegisterTotals) {
	byPost := map[string]*RegisterTotals{}
	ownersByPost := map[string]map[sharedDomain.ID]bool{}
	all := RegisterTotals{}
	allOwners := map[sharedDomain.ID]bool{}
	add := func(t *RegisterTotals, owners map[sharedDomain.ID]bool, r RegisterRowResponse) {
		t.Rows++
		t.Assessed += r.Assessed
		t.Paid += r.Paid.Total
		t.Credits += r.Paid.CreditsWithholding + r.Paid.CreditsRelief
		t.Remaining += r.Remaining
		t.Arrears += r.Arrears
		t.OverdueAmount += r.OverdueAmount
		if !owners[r.Owner.ID] {
			owners[r.Owner.ID] = true
			t.ReserveAvailable += r.ReserveAvailable
			t.Shortfall += r.Shortfall
		}
	}
	for _, r := range rows {
		t, ok := byPost[r.AccountingPost]
		if !ok {
			t = &RegisterTotals{AccountingPost: r.AccountingPost}
			byPost[r.AccountingPost] = t
			ownersByPost[r.AccountingPost] = map[sharedDomain.ID]bool{}
		}
		add(t, ownersByPost[r.AccountingPost], r)
		add(&all, allOwners, r)
	}
	out := make([]RegisterTotals, 0, len(byPost))
	for _, t := range byPost {
		out = append(out, *t)
	}
	sort.Slice(out, func(i, j int) bool {
		if (out[i].AccountingPost == "") != (out[j].AccountingPost == "") {
			return out[j].AccountingPost == ""
		}
		return out[i].AccountingPost < out[j].AccountingPost
	})
	return out, all
}
