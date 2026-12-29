package domain

import (
	"sort"
	"strings"
	"time"

	"maagi/internal/shared/domain"
)

// dgi_account_statement.go — property tax redesign P0.4f. The DGI account statement (fiche de compte) of one
// taxpayer, typed by hand: a draft, then recorded once. Recording brings what the DGI shows into MAAGI row by
// row (tax files of past years, penalties, relief, the paid amount as an opening payment) and lists the
// differences it cannot settle. Amounts are minor units of the statement's currency.

// Statement statuses.
const (
	StatementDraft    = "draft"
	StatementRecorded = "recorded"
)

// How a statement row met a tax file.
const (
	// MatchArticle: the row's article number is the one of a notice of a tax file.
	MatchArticle = "article"
	// MatchYearAndAsset: no notice carries the article number; the fiscal year and the cadastral reference found
	// the tax file of an asset.
	MatchYearAndAsset = "year_and_asset"
	// MatchCreated: no tax file existed; a past-year tax file was created for the row.
	MatchCreated = "created"
	// MatchUnmatched: no tax file and no asset of the taxpayer; nothing was written for the row.
	MatchUnmatched = "unmatched"
)

// Origins and sources written by a statement.
const (
	// DossierOriginDgiStatement: a past-year tax file created from a DGI account statement row.
	DossierOriginDgiStatement = DossierOrigin("dgi_statement")
	// PaymentSourceDgiStatement, PaymentSourceOwnerDirect and PaymentSourceMigration are the sources of the
	// payments written outside the Payment Center (tax.tax_payments.source).
	PaymentSourceDgiStatement = "dgi_statement"
	PaymentSourceOwnerDirect  = "owner_direct"
	PaymentSourceMigration    = "migration"
	// ObligationSourceDgiStatement is the source of the penalty a statement adds to a tax file.
	ObligationSourceDgiStatement = "dgi_statement"
	// TaxCreditSourceDgiRelief is a credit from the relief and allowances a statement shows.
	TaxCreditSourceDgiRelief = "dgi_relief"
)

// Instalment kinds (tax.tax_installments.kind).
const (
	InstalmentKindInstalment = "instalment"
	InstalmentKindPenalty    = "penalty"
)

// PaymentStatusInProgress is a mobile payment the operator has not confirmed (written by a statement): it is
// listed with the payments and never counts as paid.
const PaymentStatusInProgress PaymentStatus = "in_progress"

// Receipt states of a payment outside the Payment Center. A statement payment is backed by the statement
// itself; a payment of the migration has none.
const (
	ReceiptMissing   = "missing"
	ReceiptReceived  = "received"
	ReceiptVerified  = "verified"
	ReceiptStatement = "statement"
)

// Differences a row can carry after recording (the frontend words them).
const (
	// DiffPaidInMaagiNotBooked: MAAGI holds more paid than the DGI shows (DGIAmount paid at the DGI, MAAGIAmount here).
	DiffPaidInMaagiNotBooked = "paid_in_maagi_not_booked"
	// DiffRemainingGap: after recording, MAAGI's remaining differs from the DGI's reste à payer.
	DiffRemainingGap = "remaining_gap"
	// DiffIssuedMismatch: the notice on file asks another total than the amount issued on the statement.
	DiffIssuedMismatch = "issued_mismatch"
	// DiffPenaltiesLower and DiffReliefLower: MAAGI already holds more penalties or relief than the statement.
	DiffPenaltiesLower = "penalties_lower"
	DiffReliefLower    = "relief_lower"
	// DiffUnmatched: no tax file and no asset of the taxpayer for the row.
	DiffUnmatched = "unmatched"
	// DiffUnappliedPayment: part of the paid amount fits no instalment (it is more than the file owes).
	DiffUnappliedPayment = "unapplied_payment"
	// DiffTaxpayerTypeRequired: a past-year tax file was created without instalments because the taxpayer's
	// type, which selects the calendar, is unknown.
	DiffTaxpayerTypeRequired = "taxpayer_type_required"
	// DiffReliefNotRecorded: the asset has no property, so the relief credit could not be attached.
	DiffReliefNotRecorded = "relief_not_recorded"
	// DiffNoCalendar: the pack has no instalment calendar for the year, so the file has no instalments.
	DiffNoCalendar = "no_calendar"
)

// Error codes of statements.
const (
	ErrCodeStatementNotFound      = "tax.statement.not_found"
	ErrCodeStatementTotalMismatch = "tax.statement.total_mismatch"
	ErrCodeStatementOtherTaxpayer = "tax.statement.other_taxpayer"
	// ErrCodeStatementAccountNumberMismatch: the account number typed from the statement is not the taxpayer
	// profile's.
	ErrCodeStatementAccountNumberMismatch = "tax.statement.account_number_mismatch"
	ErrCodeStatementAlreadyRecorded       = "tax.statement.already_recorded"
	ErrCodeStatementInvalidRow            = "tax.statement.invalid_row"
	ErrCodeStatementNoRows                = "tax.statement.no_rows"
	ErrCodeStatementTaxpayerRequired      = "tax.statement.taxpayer_required"
	ErrCodeStatementDateRequired          = "tax.statement.date_required"
	ErrCodeStatementDuplicatePos          = "tax.statement.duplicate_position"
	// ErrCodeStatementFileRequired: attaching the statement file needs the file.
	ErrCodeStatementFileRequired = "tax.statement.file_required"
	// Resolving a row's difference (P0.5a): it needs a recorded statement with its file attached, a row with a
	// difference not yet resolved and an outcome from the list.
	ErrCodeStatementFileMissing        = "tax.statement.file_missing"
	ErrCodeStatementNotRecorded        = "tax.statement.not_recorded"
	ErrCodeStatementRowNotFound        = "tax.statement.row_not_found"
	ErrCodeStatementNoDifference       = "tax.statement.no_difference"
	ErrCodeStatementDifferenceResolved = "tax.statement.difference_resolved"
	ErrCodeStatementInvalidOutcome     = "tax.statement.invalid_outcome"

	// Payments outside the Payment Center. The allocation codes of the Payment Center (tax.payment.*) apply too.
	ErrCodePaymentPaidToDateBelowHeld = "tax.payment.paid_to_date_below_held"
	ErrCodePaymentNotFound            = "tax.payment.not_found"
	ErrCodePaymentNotCancellable      = "tax.payment.not_cancellable"
	ErrCodePaymentUnavailable         = "tax.payment.unavailable"
	ErrCodeInvalidAccountingPost      = "tax.invalid_accounting_post"
)

// StatementAmounts are the amount columns of a statement row, and of its total row.
type StatementAmounts struct {
	Issued     int64 // Montant de l'émission
	Enforced   int64 // Montant poursuivi
	Penalties  int64 // Pénalités
	Relief     int64 // Dégrèvement
	Allowances int64 // Abattements
	Transfers  int64 // Transferts
	Paid       int64 // Montant réglé
	InProgress int64 // Paiement en cours
	Remaining  int64 // Reste à payer
}

// Add returns the column-wise sum.
func (a StatementAmounts) Add(b StatementAmounts) StatementAmounts {
	return StatementAmounts{
		Issued: a.Issued + b.Issued, Enforced: a.Enforced + b.Enforced, Penalties: a.Penalties + b.Penalties,
		Relief: a.Relief + b.Relief, Allowances: a.Allowances + b.Allowances, Transfers: a.Transfers + b.Transfers,
		Paid: a.Paid + b.Paid, InProgress: a.InProgress + b.InProgress, Remaining: a.Remaining + b.Remaining,
	}
}

func (a StatementAmounts) negative() bool {
	return a.Issued < 0 || a.Enforced < 0 || a.Penalties < 0 || a.Relief < 0 || a.Allowances < 0 || a.Transfers < 0 ||
		a.Paid < 0 || a.InProgress < 0 || a.Remaining < 0
}

// MismatchedColumns names the columns of a total row that do not equal the sum of the rows (empty when the
// statement adds up). The names are the API's snake_case column names.
func (a StatementAmounts) MismatchedColumns(total StatementAmounts) []string {
	var out []string
	check := func(name string, sum, printed int64) {
		if sum != printed {
			out = append(out, name)
		}
	}
	check("amount_issued", a.Issued, total.Issued)
	check("amount_enforced", a.Enforced, total.Enforced)
	check("penalties", a.Penalties, total.Penalties)
	check("relief", a.Relief, total.Relief)
	check("allowances", a.Allowances, total.Allowances)
	check("transfers", a.Transfers, total.Transfers)
	check("paid", a.Paid, total.Paid)
	check("payment_in_progress", a.InProgress, total.InProgress)
	check("remaining", a.Remaining, total.Remaining)
	return out
}

// StatementDifference is something recording could not settle on a row, for the agency to follow up.
type StatementDifference struct {
	Code string `json:"code"`
	// DGIAmount and MAAGIAmount are the two figures that differ (0 when the code does not compare amounts).
	DGIAmount   int64 `json:"dgi_amount"`
	MAAGIAmount int64 `json:"maagi_amount"`
}

// DgiStatementRow is one notice of the statement with what recording did to it.
type DgiStatementRow struct {
	ID                 domain.ID
	TenantID           domain.ID
	StatementID        domain.ID
	Position           int // the "Ordre" column
	ArticleNumber      string
	CadastralReference string
	AccountingPost     string
	AccountingPostName string
	FiscalYear         int
	Amounts            StatementAmounts

	// Outcome, set when the statement is recorded.
	DossierID          *domain.ID
	Match              string
	OpeningPayment     int64
	WithholdingPending int64
	PenaltyRecorded    int64
	ReliefRecorded     int64
	Differences        []StatementDifference

	// Resolution of the row's differences (P0.5a): set once, with the statement's file attached.
	ResolutionOutcome string
	ResolutionNote    string
	ResolvedBy        *domain.ID
	ResolvedAt        *time.Time
}

// Outcomes of a resolved difference (the frontend words them).
const (
	// ResolutionDgiCorrected: the DGI corrected its account; the next statement shows it.
	ResolutionDgiCorrected = "dgi_corrected"
	// ResolutionReceiptGiven: the receipt was given to the tax office.
	ResolutionReceiptGiven = "receipt_given_to_office"
	// ResolutionMaagiCorrected: MAAGI was corrected (for example a payment cancelled).
	ResolutionMaagiCorrected = "maagi_corrected"
	ResolutionOther          = "other"
)

// IsValidResolutionOutcome reports whether outcome is one of the resolution outcomes.
func IsValidResolutionOutcome(outcome string) bool {
	switch outcome {
	case ResolutionDgiCorrected, ResolutionReceiptGiven, ResolutionMaagiCorrected, ResolutionOther:
		return true
	}
	return false
}

// HasOpenDifference reports whether the row has a difference not yet resolved.
func (r *DgiStatementRow) HasOpenDifference() bool {
	return len(r.Differences) > 0 && r.ResolvedAt == nil
}

// ResolveDifference resolves the differences of one row of a recorded statement. The statement's file must be
// attached (P0.4f: a difference is closed only against the document). Nothing on the tax file changes.
func (s *DgiAccountStatement) ResolveDifference(rowID domain.ID, outcome, note string, by domain.ID, at time.Time) (*DgiStatementRow, error) {
	if s.Status != StatementRecorded {
		return nil, NewFiscalError(ErrCodeStatementNotRecorded, "the statement is not recorded")
	}
	if s.FileMissing() {
		return nil, NewFiscalError(ErrCodeStatementFileMissing, "attach the statement's file before resolving a difference")
	}
	if !IsValidResolutionOutcome(outcome) {
		return nil, NewFiscalError(ErrCodeStatementInvalidOutcome, "unknown resolution outcome")
	}
	for _, r := range s.Rows {
		if r.ID != rowID {
			continue
		}
		if len(r.Differences) == 0 {
			return nil, NewFiscalError(ErrCodeStatementNoDifference, "the row has no difference")
		}
		if r.ResolvedAt != nil {
			return nil, NewFiscalError(ErrCodeStatementDifferenceResolved, "the difference is already resolved")
		}
		at = at.UTC()
		r.ResolutionOutcome, r.ResolutionNote, r.ResolvedBy, r.ResolvedAt = outcome, strings.TrimSpace(note), &by, &at
		s.UpdatedAt = at
		return r, nil
	}
	return nil, NewFiscalError(ErrCodeStatementRowNotFound, "row not found")
}

// DgiAccountStatement is a DGI account statement of one taxpayer account and tax.
type DgiAccountStatement struct {
	ID                domain.ID
	TenantID          domain.ID
	TaxpayerProfileID domain.ID
	OwnerID           domain.ID
	// AccountNumber is the taxpayer account number (NCC) as printed on the statement.
	AccountNumber string
	StatementAt   time.Time
	// TaxLabel is the tax the statement is about, as printed ("Impôt Foncier").
	TaxLabel string
	FileID   *domain.ID
	Status   string
	Currency string
	Totals   StatementAmounts // the total row as printed
	Rows     []*DgiStatementRow
	// Payments are Part 2 and Withholdings Parts 3 and 4 of a statement downloaded from the DGI (P0.5d).
	Payments     []*StatementPayment
	Withholdings []*StatementWithholding
	// ReadFromFile: the content was read from the statement's PDF. TaxpayerName is the name as printed.
	ReadFromFile bool
	TaxpayerName string
	CreatedBy    domain.ID
	CreatedAt    time.Time
	UpdatedAt    time.Time

	RecordedBy *domain.ID
	RecordedAt *time.Time
}

// StatementRowInput is a row as typed.
type StatementRowInput struct {
	Position           int
	ArticleNumber      string
	CadastralReference string
	AccountingPost     string
	AccountingPostName string
	FiscalYear         int
	Amounts            StatementAmounts
}

// StatementInput is a statement as typed.
type StatementInput struct {
	TenantID, TaxpayerProfileID, OwnerID domain.ID
	AccountNumber                        string
	StatementAt                          time.Time
	TaxLabel                             string
	FileID                               *domain.ID
	Currency                             string
	Totals                               StatementAmounts
	Rows                                 []StatementRowInput
	Payments                             []StatementPaymentInput
	Withholdings                         []StatementWithholdingInput
	ReadFromFile                         bool
	TaxpayerName                         string
	CreatedBy                            domain.ID
}

// NewDgiAccountStatement creates a draft. A draft may hold rows that do not add up to the total yet; the
// total is checked when the statement is recorded.
func NewDgiAccountStatement(in StatementInput) (*DgiAccountStatement, error) {
	now := time.Now().UTC()
	s := &DgiAccountStatement{
		ID: domain.NewID(), TenantID: in.TenantID, TaxpayerProfileID: in.TaxpayerProfileID, OwnerID: in.OwnerID,
		Status: StatementDraft, CreatedBy: in.CreatedBy, CreatedAt: now, UpdatedAt: now,
	}
	if err := s.SetContent(in); err != nil {
		return nil, err
	}
	return s, nil
}

// SetContent replaces a draft's header, total row and rows.
func (s *DgiAccountStatement) SetContent(in StatementInput) error {
	if s.Status != StatementDraft {
		return NewFiscalError(ErrCodeStatementAlreadyRecorded, "a recorded statement cannot be changed")
	}
	if in.TaxpayerProfileID.IsZero() || in.OwnerID.IsZero() {
		return NewFiscalError(ErrCodeStatementTaxpayerRequired, "the statement belongs to a taxpayer")
	}
	if in.StatementAt.IsZero() {
		return NewFiscalError(ErrCodeStatementDateRequired, "the statement's date is required")
	}
	currency := strings.ToUpper(strings.TrimSpace(in.Currency))
	if currency == "" {
		return NewFiscalError(ErrCodeFeeCurrencyMismatch, "currency is required")
	}
	if in.Totals.negative() {
		return NewFiscalError(ErrCodeInvalidAmount, "amounts cannot be negative")
	}
	rows := make([]*DgiStatementRow, 0, len(in.Rows))
	seen := map[int]bool{}
	for i, r := range in.Rows {
		pos := r.Position
		if pos == 0 {
			pos = i + 1
		}
		if pos < 0 {
			return NewFiscalError(ErrCodeStatementInvalidRow, "a row's order is a positive number")
		}
		if seen[pos] {
			return NewFiscalError(ErrCodeStatementDuplicatePos, "two rows share the same order")
		}
		seen[pos] = true
		if r.FiscalYear < 2000 || r.FiscalYear > 2200 {
			return NewFiscalError(ErrCodeStatementInvalidRow, "a row needs its fiscal year")
		}
		if r.Amounts.negative() {
			return NewFiscalError(ErrCodeInvalidAmount, "amounts cannot be negative")
		}
		article, err := NormalizeArticleNumber(r.ArticleNumber)
		if err != nil {
			return err
		}
		rows = append(rows, &DgiStatementRow{
			ID: domain.NewID(), TenantID: s.TenantID, StatementID: s.ID, Position: pos, ArticleNumber: article,
			CadastralReference: strings.TrimSpace(r.CadastralReference), AccountingPost: NormalizeAccountingPost(r.AccountingPost),
			AccountingPostName: strings.TrimSpace(r.AccountingPostName), FiscalYear: r.FiscalYear, Amounts: r.Amounts,
			Differences: []StatementDifference{},
		})
	}
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].Position < rows[j].Position })
	payments, err := statementPayments(in.Payments)
	if err != nil {
		return err
	}
	withholdings, err := statementWithholdings(in.Withholdings)
	if err != nil {
		return err
	}
	s.TaxpayerProfileID, s.OwnerID = in.TaxpayerProfileID, in.OwnerID
	s.AccountNumber = NormalizeTaxpayerAccount(in.AccountNumber)
	s.StatementAt = in.StatementAt.UTC()
	s.TaxLabel = strings.TrimSpace(in.TaxLabel)
	s.FileID = in.FileID
	s.Currency = currency
	s.Totals = in.Totals
	s.Rows = rows
	s.Payments, s.Withholdings = payments, withholdings
	s.ReadFromFile = in.ReadFromFile
	s.TaxpayerName = strings.TrimSpace(in.TaxpayerName)
	s.UpdatedAt = time.Now().UTC()
	return nil
}

// FileMissing says the statement's file (the scan or PDF of the paper statement) is not attached. Recording does
// not need it: the statement is recorded and stays flagged until the file is attached.
func (s *DgiAccountStatement) FileMissing() bool { return s.FileID == nil || s.FileID.IsZero() }

// AttachFile attaches or replaces the statement's file, on a draft or a recorded statement. The typed content of a
// recorded statement does not change.
func (s *DgiAccountStatement) AttachFile(fileID domain.ID, at time.Time) error {
	if fileID.IsZero() {
		return NewFiscalError(ErrCodeStatementFileRequired, "the statement file is required")
	}
	s.FileID = &fileID
	s.UpdatedAt = at.UTC()
	return nil
}

// RowsTotal is the sum of the rows' amount columns.
func (s *DgiAccountStatement) RowsTotal() StatementAmounts {
	var t StatementAmounts
	for _, r := range s.Rows {
		t = t.Add(r.Amounts)
	}
	return t
}

// CheckRecordable refuses a statement that is not a draft, has no rows or whose rows do not add up to the
// total row as printed (a typing slip).
func (s *DgiAccountStatement) CheckRecordable() error {
	if s.Status == StatementRecorded {
		return NewFiscalError(ErrCodeStatementAlreadyRecorded, "the statement is already recorded")
	}
	if len(s.Rows) == 0 {
		return NewFiscalError(ErrCodeStatementNoRows, "the statement has no rows")
	}
	if cols := s.RowsTotal().MismatchedColumns(s.Totals); len(cols) > 0 {
		return NewFiscalError(ErrCodeStatementTotalMismatch, "the rows do not add up to the total row").WithData("columns", cols)
	}
	return nil
}

// MarkRecorded sets the statement recorded.
func (s *DgiAccountStatement) MarkRecorded(by domain.ID, at time.Time) {
	at = at.UTC()
	s.Status, s.RecordedBy, s.RecordedAt, s.UpdatedAt = StatementRecorded, &by, &at, at
}

// AddDifference adds a difference to the row.
func (r *DgiStatementRow) AddDifference(code string, dgi, maagi int64) {
	r.Differences = append(r.Differences, StatementDifference{Code: code, DGIAmount: dgi, MAAGIAmount: maagi})
}

// PaidComparison is step 4 of recording: the DGI's paid amount against what MAAGI holds for the file.
type PaidComparison struct {
	DGI  int64
	Held int64
	// WithholdingPending is the part of what the DGI shows beyond MAAGI that renter withholding still awaiting
	// its proof explains: booked by the DGI, proof pending. Nothing is written for it.
	WithholdingPending int64
	// Opening is the rest, written as an opening payment.
	Opening int64
	// MaagiMore is what MAAGI holds beyond the DGI: nothing is written, the row carries a difference.
	MaagiMore int64
}

// ComparePaid compares the paid amount of a row with what MAAGI holds (payments, sent Payment Center
// allocations, renter withholding credits and earlier opening payments) and what renter withholding is still
// awaiting its proof for the file's owner and year.
func ComparePaid(dgiPaid, held, awaitingWithholding int64) PaidComparison {
	c := PaidComparison{DGI: dgiPaid, Held: held}
	if dgiPaid > held {
		extra := dgiPaid - held
		pending := awaitingWithholding
		if pending < 0 {
			pending = 0
		}
		if pending > extra {
			pending = extra
		}
		c.WithholdingPending, c.Opening = pending, extra-pending
	} else {
		c.MaagiMore = held - dgiPaid
	}
	return c
}

// InstalmentRoom is what an instalment can still take.
type InstalmentRoom struct {
	ID      domain.ID
	DueDate time.Time
	Number  int
	Room    int64
}

// PaymentApplication is an amount applied to one instalment.
type PaymentApplication struct {
	InstallmentID domain.ID
	Amount        int64
}

// ApplyByDueDate spreads an amount over the instalments in due date order (then number), each up to its
// room. Whatever fits no instalment is left over.
func ApplyByDueDate(rooms []InstalmentRoom, amount int64) (applied []PaymentApplication, left int64) {
	sorted := append([]InstalmentRoom(nil), rooms...)
	sort.SliceStable(sorted, func(i, j int) bool {
		if !sorted[i].DueDate.Equal(sorted[j].DueDate) {
			return sorted[i].DueDate.Before(sorted[j].DueDate)
		}
		return sorted[i].Number < sorted[j].Number
	})
	left = amount
	for _, r := range sorted {
		if left <= 0 {
			break
		}
		if r.Room <= 0 {
			continue
		}
		take := r.Room
		if take > left {
			take = left
		}
		applied = append(applied, PaymentApplication{InstallmentID: r.ID, Amount: take})
		left -= take
	}
	return applied, left
}

// NormalizeCadastralReference is the form cadastral references are compared in: spaces and dashes out, upper
// case. The DGI prints them in several layouts.
func NormalizeCadastralReference(ref string) string {
	var b strings.Builder
	for _, r := range strings.ToUpper(ref) {
		switch r {
		case ' ', '\t', '\n', '-', '_', '/', '.':
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

// EventTypeAccountStatementRecorded is raised when a DGI account statement is recorded (bound to the tax-events
// stream).
const EventTypeAccountStatementRecorded = "tax.account_statement.recorded"

// AccountStatementRecordedEvent says a DGI account statement was recorded, with each row's outcome.
type AccountStatementRecordedEvent struct {
	domain.BaseDomainEvent
}

// NewAccountStatementRecordedEvent builds the event of a recorded statement.
func NewAccountStatementRecordedEvent(s *DgiAccountStatement, by domain.ID) AccountStatementRecordedEvent {
	e := AccountStatementRecordedEvent{BaseDomainEvent: domain.NewBaseDomainEvent(EventTypeAccountStatementRecorded, s.ID, "TaxAccountStatement", by, s.TenantID)}
	rows := make([]map[string]any, 0, len(s.Rows))
	for _, r := range s.Rows {
		codes := make([]string, 0, len(r.Differences))
		for _, d := range r.Differences {
			codes = append(codes, d.Code)
		}
		row := map[string]any{
			"position": r.Position, "fiscal_year": r.FiscalYear, "article_number": r.ArticleNumber, "match": r.Match,
			"opening_payment": r.OpeningPayment, "withholding_pending": r.WithholdingPending, "differences": codes,
		}
		if r.DossierID != nil {
			row["dossier_id"] = r.DossierID.String()
		}
		rows = append(rows, row)
	}
	e.Payload["tenant_id"] = s.TenantID.String()
	e.Payload["statement_id"] = s.ID.String()
	e.Payload["taxpayer_profile_id"] = s.TaxpayerProfileID.String()
	e.Payload["owner_id"] = s.OwnerID.String()
	e.Payload["statement_at"] = s.StatementAt.UTC().Format(time.RFC3339)
	e.Payload["currency"] = s.Currency
	e.Payload["file_missing"] = s.FileMissing()
	e.Payload["rows"] = rows
	return e
}

// EventTypeAccountStatementFileAttached is raised when the file of a recorded statement is attached or replaced
// (bound to the tax-events stream). It closes the statement's "file missing" follow-up.
const EventTypeAccountStatementFileAttached = "tax.account_statement.file_attached"

// AccountStatementFileAttachedEvent says the file of a recorded statement was attached.
type AccountStatementFileAttachedEvent struct {
	domain.BaseDomainEvent
}

// NewAccountStatementFileAttachedEvent builds the event of a file attached to a recorded statement.
func NewAccountStatementFileAttachedEvent(s *DgiAccountStatement, by domain.ID) AccountStatementFileAttachedEvent {
	e := AccountStatementFileAttachedEvent{BaseDomainEvent: domain.NewBaseDomainEvent(EventTypeAccountStatementFileAttached, s.ID, "TaxAccountStatement", by, s.TenantID)}
	e.Payload["tenant_id"] = s.TenantID.String()
	e.Payload["statement_id"] = s.ID.String()
	e.Payload["taxpayer_profile_id"] = s.TaxpayerProfileID.String()
	e.Payload["owner_id"] = s.OwnerID.String()
	if s.FileID != nil {
		e.Payload["file_id"] = s.FileID.String()
	}
	return e
}

// EventTypeAccountStatementDifferenceResolved is raised when a statement row's difference is resolved (bound to
// the tax-events stream). It closes the row's "difference to review" task.
const EventTypeAccountStatementDifferenceResolved = "tax.account_statement.difference_resolved"

// AccountStatementDifferenceResolvedEvent says a statement row's difference was resolved.
type AccountStatementDifferenceResolvedEvent struct {
	domain.BaseDomainEvent
}

// NewAccountStatementDifferenceResolvedEvent builds the event of a resolved row.
func NewAccountStatementDifferenceResolvedEvent(s *DgiAccountStatement, r *DgiStatementRow, by domain.ID) AccountStatementDifferenceResolvedEvent {
	e := AccountStatementDifferenceResolvedEvent{BaseDomainEvent: domain.NewBaseDomainEvent(EventTypeAccountStatementDifferenceResolved, s.ID, "TaxAccountStatement", by, s.TenantID)}
	codes := make([]string, 0, len(r.Differences))
	for _, d := range r.Differences {
		codes = append(codes, d.Code)
	}
	e.Payload["tenant_id"] = s.TenantID.String()
	e.Payload["statement_id"] = s.ID.String()
	e.Payload["row_id"] = r.ID.String()
	e.Payload["position"] = r.Position
	e.Payload["fiscal_year"] = r.FiscalYear
	e.Payload["owner_id"] = s.OwnerID.String()
	e.Payload["outcome"] = r.ResolutionOutcome
	e.Payload["differences"] = codes
	if r.DossierID != nil {
		e.Payload["dossier_id"] = r.DossierID.String()
	}
	return e
}

// NewTaxPaymentRecordedEventFor builds tax.payment.recorded for a payment outside the Payment Center (a payment
// by the owner): the same payload as a Payment Center payment, with its source and the payment's id in place of
// the disbursement.
func NewTaxPaymentRecordedEventFor(source string, tenantID, dossierID, paymentID, ownerID domain.ID, installments []domain.ID,
	amount int64, currency string, by domain.ID, at time.Time) TaxPaymentRecordedEvent {
	e := TaxPaymentRecordedEvent{BaseDomainEvent: domain.NewBaseDomainEvent(EventTypeTaxPaymentRecorded, dossierID, "TaxDossier", by, tenantID)}
	ids := make([]string, 0, len(installments))
	for _, id := range installments {
		ids = append(ids, id.String())
	}
	e.Payload["tenant_id"] = tenantID.String()
	e.Payload["dossier_id"] = dossierID.String()
	e.Payload["payment_id"] = paymentID.String()
	e.Payload["owner_id"] = ownerID.String()
	e.Payload["installment_ids"] = ids
	e.Payload["amount"] = amount
	e.Payload["currency"] = currency
	e.Payload["paid_at"] = at.UTC().Format(time.RFC3339)
	e.Payload["source"] = source
	return e
}

// InYear returns the split with its dates moved to another fiscal year (the same month and day; 29 February in a
// common year becomes 28 February). A past year the pack has no rule set for takes the calendar of the nearest
// year it has: the instalment dates repeat every year.
func (s InstalmentSplit) InYear(year int) (InstalmentSplit, error) {
	out := InstalmentSplit{TaxpayerCategory: s.TaxpayerCategory, Percentages: append([]int(nil), s.Percentages...)}
	for _, d := range s.Dates {
		t, err := time.Parse(isoDate, d)
		if err != nil {
			return InstalmentSplit{}, NewFiscalError(ErrCodeInvalidCalendar, "instalment date must be YYYY-MM-DD")
		}
		moved := time.Date(year, t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
		if moved.Month() != t.Month() {
			moved = time.Date(year, t.Month(), t.Day()-1, 0, 0, 0, 0, time.UTC)
		}
		out.Dates = append(out.Dates, moved.Format(isoDate))
	}
	return out, nil
}
