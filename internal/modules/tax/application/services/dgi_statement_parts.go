package services

import (
	"context"
	"strings"
	"time"

	"maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// dgi_statement_parts.go — the expanded DGI account statement (property tax redesign P0.5d): Part 2 (payments per
// notice) and Parts 3 and 4 (tax withheld at source) on the API, and reading a statement downloaded from the DGI from
// its file.

// StatementPaymentRequest is a Part 2 line as printed. Amounts in minor units; dates as YYYY-MM-DD or RFC 3339.
type StatementPaymentRequest struct {
	Position         int        `json:"position" validate:"gte=0"`
	ArticleNumber    string     `json:"article_number" validate:"omitempty,max=40"`
	PaymentReference string     `json:"payment_reference" validate:"omitempty,max=100"`
	PaymentMode      string     `json:"payment_mode" validate:"omitempty,max=60"`
	OrderedOn        *time.Time `json:"ordered_on"`
	SettledOn        *time.Time `json:"settled_on"`
	ReceiptNumber    string     `json:"receipt_number" validate:"omitempty,max=100"`
	Amount           int64      `json:"amount" validate:"gte=0"`
	InProgress       int64      `json:"in_progress" validate:"gte=0"`
}

// StatementWithholdingRequest is a Part 3 (applied) or Part 4 (not yet applied) line as printed.
type StatementWithholdingRequest struct {
	Part               int        `json:"part" validate:"oneof=3 4"`
	Position           int        `json:"position" validate:"gte=0"`
	ArticleNumber      string     `json:"article_number" validate:"omitempty,max=40"`
	Code               string     `json:"code" validate:"omitempty,max=40"`
	AccountingPost     string     `json:"accounting_post" validate:"omitempty,max=64"`
	PayerAccountNumber string     `json:"payer_account_number" validate:"omitempty,max=40"`
	PayerName          string     `json:"payer_name" validate:"omitempty,max=200"`
	Kind               string     `json:"kind" validate:"omitempty,max=40"`
	PaymentReference   string     `json:"payment_reference" validate:"omitempty,max=100"`
	ReceiptNumber      string     `json:"receipt_number" validate:"omitempty,max=100"`
	DatedOn            *time.Time `json:"dated_on"`
	InitialAmount      int64      `json:"initial_amount" validate:"gte=0"`
	AppliedAmount      int64      `json:"applied_amount" validate:"gte=0"`
	RemainingAmount    int64      `json:"remaining_amount" validate:"gte=0"`
}

// StatementPaymentResponse is a Part 2 line with what recording did (empty on a draft).
type StatementPaymentResponse struct {
	ID               sharedDomain.ID `json:"id"`
	Position         int             `json:"position"`
	ArticleNumber    string          `json:"article_number"`
	PaymentReference string          `json:"payment_reference"`
	PaymentMode      string          `json:"payment_mode"`
	OrderedOn        *time.Time      `json:"ordered_on,omitempty"`
	SettledOn        *time.Time      `json:"settled_on,omitempty"`
	ReceiptNumber    string          `json:"receipt_number"`
	Amount           int64           `json:"amount"`
	InProgress       int64           `json:"in_progress"`
	// Match is existing (MAAGI holds the receipt number), recorded (written as a dated payment), opening (MAAGI already
	// counts the amount) or unmatched (no tax file for the notice).
	DossierID   *sharedDomain.ID              `json:"dossier_id,omitempty"`
	Match       string                        `json:"match,omitempty"`
	PaymentID   *sharedDomain.ID              `json:"payment_id,omitempty"`
	Differences []StatementDifferenceResponse `json:"differences"`
}

// StatementWithholdingResponse is a Part 3 or Part 4 line.
type StatementWithholdingResponse struct {
	ID                 sharedDomain.ID `json:"id"`
	Part               int             `json:"part"`
	Position           int             `json:"position"`
	ArticleNumber      string          `json:"article_number"`
	Code               string          `json:"code"`
	AccountingPost     string          `json:"accounting_post"`
	PayerAccountNumber string          `json:"payer_account_number"`
	PayerName          string          `json:"payer_name"`
	Kind               string          `json:"kind"`
	PaymentReference   string          `json:"payment_reference"`
	ReceiptNumber      string          `json:"receipt_number"`
	DatedOn            *time.Time      `json:"dated_on,omitempty"`
	InitialAmount      int64           `json:"initial_amount"`
	AppliedAmount      int64           `json:"applied_amount"`
	RemainingAmount    int64           `json:"remaining_amount"`
}

func statementPaymentInputs(in []StatementPaymentRequest) []domain.StatementPaymentInput {
	out := make([]domain.StatementPaymentInput, 0, len(in))
	for _, p := range in {
		out = append(out, domain.StatementPaymentInput{Position: p.Position, ArticleNumber: p.ArticleNumber, PaymentReference: p.PaymentReference,
			PaymentMode: p.PaymentMode, OrderedOn: p.OrderedOn, SettledOn: p.SettledOn, ReceiptNumber: p.ReceiptNumber, Amount: p.Amount, InProgress: p.InProgress})
	}
	return out
}

func statementWithholdingInputs(in []StatementWithholdingRequest) []domain.StatementWithholdingInput {
	out := make([]domain.StatementWithholdingInput, 0, len(in))
	for _, w := range in {
		out = append(out, domain.StatementWithholdingInput{Part: w.Part, Position: w.Position, ArticleNumber: w.ArticleNumber, Code: w.Code,
			AccountingPost: w.AccountingPost, PayerAccountNumber: w.PayerAccountNumber, PayerName: w.PayerName, Kind: w.Kind,
			PaymentReference: w.PaymentReference, ReceiptNumber: w.ReceiptNumber, DatedOn: w.DatedOn, InitialAmount: w.InitialAmount,
			AppliedAmount: w.AppliedAmount, RemainingAmount: w.RemainingAmount})
	}
	return out
}

func statementPaymentsResponse(in []*domain.StatementPayment) []StatementPaymentResponse {
	out := make([]StatementPaymentResponse, 0, len(in))
	for _, p := range in {
		diffs := make([]StatementDifferenceResponse, 0, len(p.Differences))
		for _, d := range p.Differences {
			diffs = append(diffs, StatementDifferenceResponse{Code: d.Code, DGIAmount: d.DGIAmount, MAAGIAmount: d.MAAGIAmount})
		}
		out = append(out, StatementPaymentResponse{ID: p.ID, Position: p.Position, ArticleNumber: p.ArticleNumber, PaymentReference: p.PaymentReference,
			PaymentMode: p.PaymentMode, OrderedOn: p.OrderedOn, SettledOn: p.SettledOn, ReceiptNumber: p.ReceiptNumber, Amount: p.Amount,
			InProgress: p.InProgress, DossierID: p.DossierID, Match: p.Match, PaymentID: p.PaymentID, Differences: diffs})
	}
	return out
}

func statementWithholdingsResponse(in []*domain.StatementWithholding) []StatementWithholdingResponse {
	out := make([]StatementWithholdingResponse, 0, len(in))
	for _, w := range in {
		out = append(out, StatementWithholdingResponse{ID: w.ID, Part: w.Part, Position: w.Position, ArticleNumber: w.ArticleNumber, Code: w.Code,
			AccountingPost: w.AccountingPost, PayerAccountNumber: w.PayerAccountNumber, PayerName: w.PayerName, Kind: w.Kind,
			PaymentReference: w.PaymentReference, ReceiptNumber: w.ReceiptNumber, DatedOn: w.DatedOn, InitialAmount: w.InitialAmount,
			AppliedAmount: w.AppliedAmount, RemainingAmount: w.RemainingAmount})
	}
	return out
}

// statementInput is a draft's current content as input, the base an edit changes.
func statementInput(st *domain.DgiAccountStatement) domain.StatementInput {
	in := domain.StatementInput{
		TenantID: st.TenantID, TaxpayerProfileID: st.TaxpayerProfileID, OwnerID: st.OwnerID, AccountNumber: st.AccountNumber, StatementAt: st.StatementAt,
		TaxLabel: st.TaxLabel, FileID: st.FileID, Currency: st.Currency, Totals: st.Totals, CreatedBy: st.CreatedBy,
		ReadFromFile: st.ReadFromFile, TaxpayerName: st.TaxpayerName,
	}
	for _, r := range st.Rows {
		in.Rows = append(in.Rows, domain.StatementRowInput{Position: r.Position, ArticleNumber: r.ArticleNumber, CadastralReference: r.CadastralReference,
			AccountingPost: r.AccountingPost, AccountingPostName: r.AccountingPostName, FiscalYear: r.FiscalYear, Amounts: r.Amounts})
	}
	for _, p := range st.Payments {
		in.Payments = append(in.Payments, domain.StatementPaymentInput{Position: p.Position, ArticleNumber: p.ArticleNumber,
			PaymentReference: p.PaymentReference, PaymentMode: p.PaymentMode, OrderedOn: p.OrderedOn, SettledOn: p.SettledOn,
			ReceiptNumber: p.ReceiptNumber, Amount: p.Amount, InProgress: p.InProgress})
	}
	for _, w := range st.Withholdings {
		in.Withholdings = append(in.Withholdings, domain.StatementWithholdingInput{Part: w.Part, Position: w.Position, ArticleNumber: w.ArticleNumber,
			Code: w.Code, AccountingPost: w.AccountingPost, PayerAccountNumber: w.PayerAccountNumber, PayerName: w.PayerName, Kind: w.Kind,
			PaymentReference: w.PaymentReference, ReceiptNumber: w.ReceiptNumber, DatedOn: w.DatedOn, InitialAmount: w.InitialAmount,
			AppliedAmount: w.AppliedAmount, RemainingAmount: w.RemainingAmount})
	}
	return in
}

// --- Reading a downloaded statement ---------------------------------------------------------------------------------

// StatementFiles reads a statement's file from the files module (a bootstrap adapter).
type StatementFiles interface {
	Read(ctx context.Context, tenantID, fileID sharedDomain.ID) ([]byte, error)
}

// StatementReading reads statements from their files: the file reader, the PDF text extractor and the country pack's
// statement reader.
type StatementReading struct {
	Files     StatementFiles
	Text      func(data []byte) (string, error)
	ReaderFor func(countryCode string) (domain.StatementReader, bool)
}

// WithReading wires reading statements from their files. Without it action read_file answers
// tax.statement.reading_unavailable.
func (s *DgiStatementService) WithReading(r StatementReading) *DgiStatementService {
	s.reading = &r
	return s
}

// ReadFile reads the draft's attached file and replaces its content with what the file holds: the header (date,
// account number, tax label, the taxpayer's name as printed), the rows and total row, Part 2 and Parts 3 and 4. The
// taxpayer stays the one the agent chose; an account number on the file that is not the taxpayer's is refused, so the
// statement is not filed under the wrong taxpayer. What the reader noticed comes back in read_issues.
func (s *DgiStatementService) ReadFile(ctx context.Context, tenantID, id, userID sharedDomain.ID) (*StatementResponse, error) {
	if s.reading == nil || s.reading.Files == nil || s.reading.Text == nil || s.reading.ReaderFor == nil {
		return nil, domain.NewFiscalError(domain.ErrCodeStatementReadingUnavailable, "statements cannot be read from their file here")
	}
	var out *StatementResponse
	err := s.tx.WithinTenantTx(ctx, tenantID.String(), func(ctx context.Context) error {
		st, err := s.statements.GetForUpdate(ctx, tenantID, id)
		if err != nil {
			return err
		}
		if st == nil {
			return domain.NewFiscalError(domain.ErrCodeStatementNotFound, "statement not found")
		}
		if st.Status != domain.StatementDraft {
			return domain.NewFiscalError(domain.ErrCodeStatementAlreadyRecorded, "a recorded statement cannot be read again")
		}
		if st.FileMissing() {
			return domain.NewFiscalError(domain.ErrCodeStatementFileRequired, "attach the statement's file first")
		}
		profile, err := s.profileOf(ctx, tenantID, st.TaxpayerProfileID)
		if err != nil {
			return err
		}
		reader, ok := s.reading.ReaderFor(strings.ToUpper(strings.TrimSpace(profile.JurisdictionCode)))
		if !ok {
			return domain.NewFiscalError(domain.ErrCodeStatementReadingUnavailable, "the country has no statement reader")
		}
		data, err := s.reading.Files.Read(ctx, tenantID, *st.FileID)
		if err != nil {
			return err
		}
		text, err := s.reading.Text(data)
		if err != nil || strings.TrimSpace(text) == "" {
			return domain.NewFiscalError(domain.ErrCodeStatementUnreadable, "the file has no text to read (a scan is typed by hand)")
		}
		parsed, err := reader.ParseStatement(text)
		if err != nil {
			return err
		}
		if parsed.AccountNumber != "" {
			if err := s.checkAccountNumber(profile, parsed.AccountNumber); err != nil {
				return err
			}
		}
		in := statementInput(st)
		if parsed.AccountNumber != "" {
			in.AccountNumber = parsed.AccountNumber
		}
		if !parsed.StatementAt.IsZero() {
			in.StatementAt = parsed.StatementAt
		}
		if parsed.TaxLabel != "" {
			in.TaxLabel = parsed.TaxLabel
		}
		in.Totals, in.Rows, in.Payments, in.Withholdings = parsed.Totals, parsed.Rows, parsed.Payments, parsed.Withholdings
		in.ReadFromFile, in.TaxpayerName = true, parsed.TaxpayerName
		if err := st.SetContent(in); err != nil {
			return err
		}
		if err := s.statements.ReplaceDraft(ctx, st); err != nil {
			return err
		}
		res := statementResponse(st, "", 0, 0, true)
		res.ReadIssues = append([]string{}, parsed.Issues...)
		out = &res
		return nil
	})
	return out, err
}
