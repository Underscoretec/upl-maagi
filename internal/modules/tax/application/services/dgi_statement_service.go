package services

import (
	"context"
	"fmt"
	"strings"
	"time"

	"maagi/internal/modules/tax/application/interfaces"
	"maagi/internal/modules/tax/domain"
	"maagi/internal/shared/application/persistence"
	sharedDomain "maagi/internal/shared/domain"
)

// dgi_statement_service.go — property tax redesign P0.4f, the DGI account statement (fiche de compte) typed by
// hand. A draft is saved and finished later; recording it brings the DGI's position into MAAGI, row by row, in one
// transaction: the tax file of the row (matched, or created for a past year), its penalties and relief, the paid
// amount as an opening payment (only what MAAGI does not hold yet), the payment in progress, and the differences
// it cannot settle. Recording is done once; a later statement of the same taxpayer is recorded on top and writes
// only what it adds.

// StatementProfiles finds the taxpayer profile a statement belongs to.
type StatementProfiles interface {
	GetByID(ctx context.Context, tenantID, id sharedDomain.ID) (*domain.PropertyTaxAccount, error)
	// DecryptAccountNumber fills the profile's AccountNumber from its encrypted value.
	DecryptAccountNumber(account *domain.PropertyTaxAccount) error
}

// statementDossiers is what recording needs of the tax files (interfaces.DossierRepository).
type statementDossiers interface {
	GetFiscalYear(ctx context.Context, tenantID sharedDomain.ID, countryCode string, year int) (*domain.FiscalYear, error)
	SaveYearDossiers(ctx context.Context, fy *domain.FiscalYear, isNew bool, dossiers []*domain.AnnualDossier) (int, error)
	GetDossier(ctx context.Context, tenantID, id sharedDomain.ID) (*interfaces.DossierDetail, error)
	RecordAssessment(ctx context.Context, a *domain.Assessment, taxYear int, lines []domain.ObligationLine) error
	AddObligation(ctx context.Context, o interfaces.NewObligation) error
	SetNoticeAccountingPost(ctx context.Context, tenantID, id sharedDomain.ID, post string, by sharedDomain.ID) (bool, error)
}

// StatementCredits stores the credits relief gives (interfaces.TaxCreditRepository).
type StatementCredits interface {
	Create(ctx context.Context, c *domain.TaxCredit) error
}

// DgiStatementService enters and records DGI account statements.
type DgiStatementService struct {
	statements interfaces.DgiStatementRepository
	dossiers   statementDossiers
	records    interfaces.TaxPaymentRecordRepository
	credits    StatementCredits
	profiles   StatementProfiles
	owners     TaxpayerProfiles
	ruleSets   RuleSetSource
	currencyOf func(countryCode string) (string, bool)
	tx         persistence.TxManager
	events     EventSaver // nil: no tax.account_statement.recorded
	reading    *StatementReading
	now        func() time.Time
}

// NewDgiStatementService builds the service. ruleSets defaults to the domain registry when nil; events may be
// nil.
func NewDgiStatementService(statements interfaces.DgiStatementRepository, dossiers statementDossiers, records interfaces.TaxPaymentRecordRepository,
	credits StatementCredits, profiles StatementProfiles, owners TaxpayerProfiles, ruleSets RuleSetSource,
	tx persistence.TxManager, events EventSaver) *DgiStatementService {
	if ruleSets == nil {
		ruleSets = RegistryRuleSets{}
	}
	return &DgiStatementService{statements: statements, dossiers: dossiers, records: records, credits: credits, profiles: profiles, owners: owners,
		ruleSets: ruleSets, currencyOf: domain.CountryCurrency, tx: tx, events: events, now: time.Now}
}

// WithCurrencies replaces where country currencies come from (tests).
func (s *DgiStatementService) WithCurrencies(fn func(countryCode string) (string, bool)) *DgiStatementService {
	s.currencyOf = fn
	return s
}

// StatementAmountsRequest are the amount columns of a row, or of the total row, in minor units.
type StatementAmountsRequest struct {
	AmountIssued      int64 `json:"amount_issued" validate:"gte=0"`
	AmountEnforced    int64 `json:"amount_enforced" validate:"gte=0"`
	Penalties         int64 `json:"penalties" validate:"gte=0"`
	Relief            int64 `json:"relief" validate:"gte=0"`
	Allowances        int64 `json:"allowances" validate:"gte=0"`
	Transfers         int64 `json:"transfers" validate:"gte=0"`
	Paid              int64 `json:"paid" validate:"gte=0"`
	PaymentInProgress int64 `json:"payment_in_progress" validate:"gte=0"`
	Remaining         int64 `json:"remaining" validate:"gte=0"`
}

func (a StatementAmountsRequest) amounts() domain.StatementAmounts {
	return domain.StatementAmounts{Issued: a.AmountIssued, Enforced: a.AmountEnforced, Penalties: a.Penalties, Relief: a.Relief,
		Allowances: a.Allowances, Transfers: a.Transfers, Paid: a.Paid, InProgress: a.PaymentInProgress, Remaining: a.Remaining}
}

func amountsResponse(a domain.StatementAmounts) StatementAmountsRequest {
	return StatementAmountsRequest{AmountIssued: a.Issued, AmountEnforced: a.Enforced, Penalties: a.Penalties, Relief: a.Relief,
		Allowances: a.Allowances, Transfers: a.Transfers, Paid: a.Paid, PaymentInProgress: a.InProgress, Remaining: a.Remaining}
}

// StatementRowRequest is a row as printed: the columns of the statement.
type StatementRowRequest struct {
	// Position is the "Ordre" column; the row's rank when 0.
	Position int `json:"position" validate:"gte=0"`
	// ArticleNumber is the notice's number (the 13 digits, spaces allowed): the key to the tax file.
	ArticleNumber      string `json:"article_number" validate:"omitempty,max=40"`
	CadastralReference string `json:"cadastral_reference" validate:"omitempty,max=100"`
	AccountingPost     string `json:"accounting_post" validate:"omitempty,max=64"`
	AccountingPostName string `json:"accounting_post_name" validate:"omitempty,max=200"`
	FiscalYear         int    `json:"fiscal_year" validate:"required,min=2000,max=2200"`
	StatementAmountsRequest
}

// CreateStatementRequest creates a draft statement for a taxpayer profile, or for an owner (the owner's profile in
// the tenant's country is used, and created when missing).
type CreateStatementRequest struct {
	TaxpayerProfileID *sharedDomain.ID `json:"taxpayer_profile_id"`
	OwnerID           *sharedDomain.ID `json:"owner_id"`
	// AccountNumber is the taxpayer account number (NCC) as printed.
	AccountNumber string `json:"account_number" validate:"omitempty,max=100"`
	// StatementAt is the date and time printed on the statement.
	StatementAt time.Time `json:"statement_at" validate:"required"`
	// TaxLabel is the tax as printed ("Impôt Foncier").
	TaxLabel string `json:"tax_label" validate:"omitempty,max=100"`
	// FileID is the uploaded statement (files module).
	FileID *sharedDomain.ID `json:"file_id"`
	// Currency defaults to the country's.
	Currency string `json:"currency" validate:"omitempty,len=3"`
	// Total is the total row as printed; recording is refused while the rows do not add up to it.
	Total StatementAmountsRequest `json:"total"`
	Rows  []StatementRowRequest   `json:"rows" validate:"max=500,dive"`
	// Payments is Part 2 and Withholdings Parts 3 and 4 (P0.5d), usually read from the file.
	Payments     []StatementPaymentRequest     `json:"payments" validate:"max=1000,dive"`
	Withholdings []StatementWithholdingRequest `json:"withholdings" validate:"max=1000,dive"`
}

// UpdateStatementRequest edits a draft (the fields given replace what is stored; rows replace all the rows) or,
// with action record, records it. Action attach_file attaches or replaces the file (file_id) of a draft or a
// recorded statement and changes nothing else. Action resolve_difference resolves the differences of one row
// (row_id, outcome, note) of a recorded statement whose file is attached (P0.5a).
type UpdateStatementRequest struct {
	Action        string                         `json:"action" validate:"omitempty,oneof=record attach_file resolve_difference read_file"`
	RowID         *sharedDomain.ID               `json:"row_id"`
	Outcome       string                         `json:"outcome" validate:"omitempty,max=40"`
	Note          string                         `json:"note" validate:"omitempty,max=2000"`
	AccountNumber *string                        `json:"account_number" validate:"omitempty,max=100"`
	StatementAt   *time.Time                     `json:"statement_at"`
	TaxLabel      *string                        `json:"tax_label" validate:"omitempty,max=100"`
	FileID        *sharedDomain.ID               `json:"file_id"`
	Total         *StatementAmountsRequest       `json:"total"`
	Rows          *[]StatementRowRequest         `json:"rows" validate:"omitempty,max=500,dive"`
	Payments      *[]StatementPaymentRequest     `json:"payments" validate:"omitempty,max=1000,dive"`
	Withholdings  *[]StatementWithholdingRequest `json:"withholdings" validate:"omitempty,max=1000,dive"`
}

// StatementDifferenceResponse is something recording could not settle on a row.
type StatementDifferenceResponse struct {
	Code        string `json:"code"`
	DGIAmount   int64  `json:"dgi_amount"`
	MAAGIAmount int64  `json:"maagi_amount"`
}

// StatementRowResponse is a row with what recording did to it (the outcome fields are empty on a draft).
type StatementRowResponse struct {
	ID                 sharedDomain.ID `json:"id"`
	Position           int             `json:"position"`
	ArticleNumber      string          `json:"article_number"`
	CadastralReference string          `json:"cadastral_reference"`
	AccountingPost     string          `json:"accounting_post"`
	AccountingPostName string          `json:"accounting_post_name"`
	FiscalYear         int             `json:"fiscal_year"`
	StatementAmountsRequest
	// DossierID is the tax file of the row; Match is article, year_and_asset, created or unmatched.
	DossierID *sharedDomain.ID `json:"dossier_id,omitempty"`
	Match     string           `json:"match,omitempty"`
	// OpeningPayment is what recording wrote as the opening payment; WithholdingPending the part of the DGI's paid
	// amount explained by renter withholding whose proof is pending; PenaltyRecorded and ReliefRecorded what it
	// added as penalty and as relief credit.
	OpeningPayment     int64                         `json:"opening_payment"`
	WithholdingPending int64                         `json:"withholding_pending"`
	PenaltyRecorded    int64                         `json:"penalty_recorded"`
	ReliefRecorded     int64                         `json:"relief_recorded"`
	Differences        []StatementDifferenceResponse `json:"differences"`
	// Resolution is set once the row's differences are resolved (P0.5a).
	Resolution *StatementRowResolutionResponse `json:"resolution,omitempty"`
}

// StatementRowResolutionResponse is how a row's differences were resolved.
type StatementRowResolutionResponse struct {
	Outcome    string          `json:"outcome"`
	Note       string          `json:"note"`
	ResolvedBy sharedDomain.ID `json:"resolved_by"`
	ResolvedAt time.Time       `json:"resolved_at"`
}

// StatementResponse is a statement. The list leaves rows empty and carries row_count.
type StatementResponse struct {
	ID                sharedDomain.ID  `json:"id"`
	TaxpayerProfileID sharedDomain.ID  `json:"taxpayer_profile_id"`
	OwnerID           sharedDomain.ID  `json:"owner_id"`
	OwnerName         string           `json:"owner_name,omitempty"`
	AccountNumber     string           `json:"account_number"`
	StatementAt       time.Time        `json:"statement_at"`
	TaxLabel          string           `json:"tax_label"`
	FileID            *sharedDomain.ID `json:"file_id,omitempty"`
	// FileMissing: the statement's file is not attached. Recording does not need it; the statement stays flagged
	// until it is attached.
	FileMissing bool   `json:"file_missing"`
	Status      string `json:"status"`
	Currency    string `json:"currency"`
	// Total is the total row as printed.
	Total           StatementAmountsRequest `json:"total"`
	RowCount        int64                   `json:"row_count"`
	DifferenceCount int64                   `json:"difference_count"`
	// OpenDifferenceRows counts the rows whose differences are not resolved yet.
	OpenDifferenceRows int64                  `json:"open_difference_rows"`
	Rows               []StatementRowResponse `json:"rows"`
	// Payments is Part 2 and Withholdings Parts 3 and 4 (P0.5d).
	Payments     []StatementPaymentResponse     `json:"payments"`
	Withholdings []StatementWithholdingResponse `json:"withholdings"`
	// ReadFromFile: the content was read from the statement's PDF; TaxpayerName is the name it prints. ReadIssues are
	// what the reader noticed (only on the read_file answer).
	ReadFromFile bool       `json:"read_from_file"`
	TaxpayerName string     `json:"taxpayer_name,omitempty"`
	ReadIssues   []string   `json:"read_issues,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	RecordedAt   *time.Time `json:"recorded_at,omitempty"`
}

func statementResponse(s *domain.DgiAccountStatement, ownerName string, rowCount, diffCount int64, withRows bool) StatementResponse {
	out := StatementResponse{
		ID: s.ID, TaxpayerProfileID: s.TaxpayerProfileID, OwnerID: s.OwnerID, OwnerName: ownerName, AccountNumber: s.AccountNumber,
		StatementAt: s.StatementAt, TaxLabel: s.TaxLabel, FileID: s.FileID, FileMissing: s.FileMissing(), Status: s.Status, Currency: s.Currency,
		Total: amountsResponse(s.Totals), RowCount: rowCount, DifferenceCount: diffCount, Rows: []StatementRowResponse{},
		Payments: statementPaymentsResponse(s.Payments), Withholdings: statementWithholdingsResponse(s.Withholdings),
		ReadFromFile: s.ReadFromFile, TaxpayerName: s.TaxpayerName,
		CreatedAt: s.CreatedAt, RecordedAt: s.RecordedAt,
	}
	if !withRows {
		return out
	}
	out.RowCount = int64(len(s.Rows))
	out.DifferenceCount = 0
	out.OpenDifferenceRows = 0
	for _, r := range s.Rows {
		diffs := make([]StatementDifferenceResponse, 0, len(r.Differences))
		for _, d := range r.Differences {
			diffs = append(diffs, StatementDifferenceResponse{Code: d.Code, DGIAmount: d.DGIAmount, MAAGIAmount: d.MAAGIAmount})
		}
		out.DifferenceCount += int64(len(diffs))
		if r.HasOpenDifference() {
			out.OpenDifferenceRows++
		}
		var resolution *StatementRowResolutionResponse
		if r.ResolvedAt != nil && r.ResolvedBy != nil {
			resolution = &StatementRowResolutionResponse{Outcome: r.ResolutionOutcome, Note: r.ResolutionNote, ResolvedBy: *r.ResolvedBy, ResolvedAt: *r.ResolvedAt}
		}
		out.Rows = append(out.Rows, StatementRowResponse{
			Resolution: resolution,
			ID:         r.ID, Position: r.Position, ArticleNumber: r.ArticleNumber, CadastralReference: r.CadastralReference,
			AccountingPost: r.AccountingPost, AccountingPostName: r.AccountingPostName, FiscalYear: r.FiscalYear,
			StatementAmountsRequest: amountsResponse(r.Amounts), DossierID: r.DossierID, Match: r.Match, OpeningPayment: r.OpeningPayment,
			WithholdingPending: r.WithholdingPending, PenaltyRecorded: r.PenaltyRecorded, ReliefRecorded: r.ReliefRecorded, Differences: diffs,
		})
	}
	return out
}

func statementRowInputs(rows []StatementRowRequest) []domain.StatementRowInput {
	out := make([]domain.StatementRowInput, 0, len(rows))
	for _, r := range rows {
		out = append(out, domain.StatementRowInput{Position: r.Position, ArticleNumber: r.ArticleNumber, CadastralReference: r.CadastralReference,
			AccountingPost: r.AccountingPost, AccountingPostName: r.AccountingPostName, FiscalYear: r.FiscalYear, Amounts: r.amounts()})
	}
	return out
}

// profileOf loads the taxpayer profile; a missing one is the statement's taxpayer error.
func (s *DgiStatementService) profileOf(ctx context.Context, tenantID, id sharedDomain.ID) (*domain.PropertyTaxAccount, error) {
	p, err := s.profiles.GetByID(ctx, tenantID, id)
	if err != nil || p == nil {
		return nil, domain.NewFiscalError(domain.ErrCodeStatementTaxpayerRequired, "the taxpayer profile was not found")
	}
	return p, nil
}

// checkAccountNumber refuses an account number typed from the statement that is not the taxpayer profile's.
// Spaces, dots and dashes and the letters' case are ignored. Nothing to compare (no number typed, or none on
// the profile) passes.
func (s *DgiStatementService) checkAccountNumber(profile *domain.PropertyTaxAccount, number string) error {
	typed := normalizeAccountNumber(number)
	if typed == "" || profile == nil || len(profile.AccountNumberEncrypted) == 0 {
		return nil
	}
	p := *profile
	if err := s.profiles.DecryptAccountNumber(&p); err != nil {
		return fmt.Errorf("decrypt the taxpayer profile's account number: %w", err)
	}
	if held := normalizeAccountNumber(p.AccountNumber); held != "" && held != typed {
		return domain.NewFiscalError(domain.ErrCodeStatementAccountNumberMismatch, "the account number is not the taxpayer's")
	}
	return nil
}

func normalizeAccountNumber(n string) string { return domain.NormalizeTaxpayerAccount(n) }

// Create saves a draft statement. country is the tenant's ISO country, used to find the profile of an owner.
func (s *DgiStatementService) Create(ctx context.Context, tenantID sharedDomain.ID, country string, req CreateStatementRequest, userID sharedDomain.ID) (*StatementResponse, error) {
	country = strings.ToUpper(strings.TrimSpace(country))
	var profileID sharedDomain.ID
	switch {
	case req.TaxpayerProfileID != nil && !req.TaxpayerProfileID.IsZero():
		profileID = *req.TaxpayerProfileID
	case req.OwnerID != nil && !req.OwnerID.IsZero():
		if country == "" {
			return nil, domain.NewFiscalError(domain.ErrCodeCountryUnknown, "tenant country is not set")
		}
		id, err := s.owners.EnsureTaxpayerProfile(ctx, tenantID, *req.OwnerID, country, userID)
		if err != nil {
			return nil, domain.NewFiscalError(domain.ErrCodeStatementTaxpayerRequired, "the owner has no taxpayer profile")
		}
		profileID = id
	default:
		return nil, domain.NewFiscalError(domain.ErrCodeStatementTaxpayerRequired, "the statement belongs to a taxpayer")
	}
	profile, err := s.profileOf(ctx, tenantID, profileID)
	if err != nil {
		return nil, err
	}
	if err := s.checkAccountNumber(profile, req.AccountNumber); err != nil {
		return nil, err
	}
	currency := req.Currency
	if currency == "" {
		c, ok := s.currencyOf(profile.JurisdictionCode)
		if !ok {
			return nil, domain.NewFiscalError(domain.ErrCodeCountryCurrencyUnknown, "the country pack has no currency")
		}
		currency = c
	}
	st, err := domain.NewDgiAccountStatement(domain.StatementInput{
		TenantID: tenantID, TaxpayerProfileID: profile.ID, OwnerID: profile.OwnerID, AccountNumber: req.AccountNumber, StatementAt: req.StatementAt,
		TaxLabel: req.TaxLabel, FileID: req.FileID, Currency: currency, Totals: req.Total.amounts(), Rows: statementRowInputs(req.Rows), CreatedBy: userID,
		Payments: statementPaymentInputs(req.Payments), Withholdings: statementWithholdingInputs(req.Withholdings),
	})
	if err != nil {
		return nil, err
	}
	if err := s.statements.Insert(ctx, st); err != nil {
		return nil, err
	}
	res := statementResponse(st, "", 0, 0, true)
	return &res, nil
}

// Get returns a statement with its rows and their outcomes.
func (s *DgiStatementService) Get(ctx context.Context, tenantID, id sharedDomain.ID) (*StatementResponse, error) {
	st, err := s.statements.Get(ctx, tenantID, id)
	if err != nil {
		return nil, err
	}
	if st == nil {
		return nil, domain.NewFiscalError(domain.ErrCodeStatementNotFound, "statement not found")
	}
	res := statementResponse(st, "", 0, 0, true)
	return &res, nil
}

// StatementListQuery filters the statements.
type StatementListQuery struct {
	OwnerID           *sharedDomain.ID
	TaxpayerProfileID *sharedDomain.ID
	Status            string
	FileMissing       *bool
	Offset            int
	Limit             int
}

// List returns one page of statements, newest first, without their rows.
func (s *DgiStatementService) List(ctx context.Context, tenantID sharedDomain.ID, q StatementListQuery) ([]StatementResponse, int64, error) {
	items, total, err := s.statements.List(ctx, tenantID, interfaces.StatementFilter{OwnerID: q.OwnerID, TaxpayerProfileID: q.TaxpayerProfileID,
		Status: q.Status, FileMissing: q.FileMissing, Offset: q.Offset, Limit: q.Limit})
	if err != nil {
		return nil, 0, err
	}
	out := make([]StatementResponse, 0, len(items))
	for i := range items {
		it := items[i]
		res := statementResponse(&it.DgiAccountStatement, it.OwnerName, it.RowCount, it.DifferenceCount, false)
		res.OpenDifferenceRows = it.OpenDifferenceRows
		out = append(out, res)
	}
	return out, total, nil
}

// Update edits a draft: what the request gives replaces what is stored (the rows replace all the rows).
func (s *DgiStatementService) Update(ctx context.Context, tenantID, id sharedDomain.ID, req UpdateStatementRequest, userID sharedDomain.ID) (*StatementResponse, error) {
	switch req.Action {
	case "record":
		return s.Record(ctx, tenantID, id, userID)
	case "attach_file":
		return s.AttachFile(ctx, tenantID, id, req.FileID, userID)
	case "read_file":
		return s.ReadFile(ctx, tenantID, id, userID)
	case "resolve_difference":
		if req.RowID == nil {
			return nil, domain.NewFiscalError(domain.ErrCodeStatementRowNotFound, "row_id is required")
		}
		return s.ResolveDifference(ctx, tenantID, id, *req.RowID, req.Outcome, req.Note, userID)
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
		in := statementInput(st)
		if req.AccountNumber != nil {
			in.AccountNumber = *req.AccountNumber
			profile, err := s.profileOf(ctx, tenantID, st.TaxpayerProfileID)
			if err != nil {
				return err
			}
			if err := s.checkAccountNumber(profile, in.AccountNumber); err != nil {
				return err
			}
		}
		if req.StatementAt != nil {
			in.StatementAt = *req.StatementAt
		}
		if req.TaxLabel != nil {
			in.TaxLabel = *req.TaxLabel
		}
		if req.FileID != nil {
			in.FileID = req.FileID
		}
		if req.Total != nil {
			in.Totals = req.Total.amounts()
		}
		if req.Rows != nil {
			in.Rows = statementRowInputs(*req.Rows)
		}
		if req.Payments != nil {
			in.Payments = statementPaymentInputs(*req.Payments)
		}
		if req.Withholdings != nil {
			in.Withholdings = statementWithholdingInputs(*req.Withholdings)
		}
		if err := st.SetContent(in); err != nil {
			return err
		}
		if err := s.statements.ReplaceDraft(ctx, st); err != nil {
			return err
		}
		res := statementResponse(st, "", 0, 0, true)
		out = &res
		return nil
	})
	return out, err
}

// AttachFile attaches or replaces the file of a draft or a recorded statement. On a recorded statement it raises
// tax.account_statement.file_attached, which closes the "file missing" follow-up.
func (s *DgiStatementService) AttachFile(ctx context.Context, tenantID, id sharedDomain.ID, fileID *sharedDomain.ID, userID sharedDomain.ID) (*StatementResponse, error) {
	if fileID == nil || fileID.IsZero() {
		return nil, domain.NewFiscalError(domain.ErrCodeStatementFileRequired, "the statement file is required")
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
		if err := st.AttachFile(*fileID, s.now()); err != nil {
			return err
		}
		if err := s.statements.SetFile(ctx, st); err != nil {
			return err
		}
		if st.Status == domain.StatementRecorded && s.events != nil {
			if err := s.events.SaveEventCtx(ctx, domain.NewAccountStatementFileAttachedEvent(st, userID)); err != nil {
				return err
			}
		}
		res := statementResponse(st, "", 0, 0, true)
		out = &res
		return nil
	})
	return out, err
}

// ResolveDifference resolves the differences of one row of a recorded statement whose file is attached, and raises
// tax.account_statement.difference_resolved. Nothing on the tax file changes.
func (s *DgiStatementService) ResolveDifference(ctx context.Context, tenantID, id, rowID sharedDomain.ID, outcome, note string, userID sharedDomain.ID) (*StatementResponse, error) {
	var out *StatementResponse
	err := s.tx.WithinTenantTx(ctx, tenantID.String(), func(ctx context.Context) error {
		st, err := s.statements.GetForUpdate(ctx, tenantID, id)
		if err != nil {
			return err
		}
		if st == nil {
			return domain.NewFiscalError(domain.ErrCodeStatementNotFound, "statement not found")
		}
		row, err := st.ResolveDifference(rowID, strings.TrimSpace(outcome), note, userID, s.now())
		if err != nil {
			return err
		}
		if err := s.statements.SetRowResolution(ctx, row); err != nil {
			return err
		}
		if s.events != nil {
			if err := s.events.SaveEventCtx(ctx, domain.NewAccountStatementDifferenceResolvedEvent(st, row, userID)); err != nil {
				return err
			}
		}
		res := statementResponse(st, "", 0, 0, true)
		out = &res
		return nil
	})
	return out, err
}

// Record records the statement in one transaction: every row is matched and written, or nothing is.
func (s *DgiStatementService) Record(ctx context.Context, tenantID, id, userID sharedDomain.ID) (*StatementResponse, error) {
	var out *StatementResponse
	err := s.tx.WithinTenantTx(ctx, tenantID.String(), func(ctx context.Context) error {
		st, err := s.statements.GetForUpdate(ctx, tenantID, id)
		if err != nil {
			return err
		}
		if st == nil {
			return domain.NewFiscalError(domain.ErrCodeStatementNotFound, "statement not found")
		}
		if err := st.CheckRecordable(); err != nil {
			return err
		}
		profile, err := s.profileOf(ctx, tenantID, st.TaxpayerProfileID)
		if err != nil {
			return err
		}
		if err := s.checkAccountNumber(profile, st.AccountNumber); err != nil {
			return err
		}
		rec := &recording{svc: s, stmt: st, profile: profile, user: userID, country: strings.ToUpper(strings.TrimSpace(profile.JurisdictionCode))}
		for _, row := range st.Rows {
			if err := rec.row(ctx, row); err != nil {
				return err
			}
		}
		for _, p := range st.Payments {
			if p.Match == "" {
				p.Match = domain.PaymentLineUnmatched
			}
		}
		st.MarkRecorded(userID, s.now())
		if err := s.statements.SaveRecorded(ctx, st); err != nil {
			return err
		}
		if s.events != nil {
			if err := s.events.SaveEventCtx(ctx, domain.NewAccountStatementRecordedEvent(st, userID)); err != nil {
				return err
			}
		}
		res := statementResponse(st, "", 0, 0, true)
		out = &res
		return nil
	})
	return out, err
}

// recording is the state of one statement being recorded.
type recording struct {
	svc     *DgiStatementService
	stmt    *domain.DgiAccountStatement
	profile *domain.PropertyTaxAccount
	user    sharedDomain.ID
	country string
}

func (r *recording) tenant() sharedDomain.ID { return r.stmt.TenantID }

func (r *recording) mine(hit interfaces.DossierHit) bool {
	return (hit.TaxpayerProfileID != nil && *hit.TaxpayerProfileID == r.stmt.TaxpayerProfileID) || hit.TaxpayerOwnerID == r.stmt.OwnerID
}

func (r *recording) otherTaxpayer(row *domain.DgiStatementRow) error {
	return domain.NewFiscalError(domain.ErrCodeStatementOtherTaxpayer, "the row belongs to another taxpayer").WithData("position", row.Position)
}

// findDossier is step 1: the tax file of the row by article number, else by fiscal year and cadastral reference.
// It returns the asset to create a tax file for when there is none. A match on another taxpayer is refused.
func (r *recording) findDossier(ctx context.Context, row *domain.DgiStatementRow) (hit *interfaces.DossierHit, match string, asset *sharedDomain.ID, err error) {
	if row.ArticleNumber != "" {
		hits, err := r.svc.statements.FindDossiersByArticle(ctx, r.tenant(), row.ArticleNumber)
		if err != nil {
			return nil, "", nil, err
		}
		for i := range hits {
			if r.mine(hits[i]) {
				return &hits[i], domain.MatchArticle, nil, nil
			}
		}
		if len(hits) > 0 {
			return nil, "", nil, r.otherTaxpayer(row)
		}
	}
	cadastral := domain.NormalizeCadastralReference(row.CadastralReference)
	if cadastral == "" {
		return nil, domain.MatchUnmatched, nil, nil
	}
	hits, err := r.svc.statements.FindDossiersByYearAndCadastre(ctx, r.tenant(), r.country, row.FiscalYear, cadastral)
	if err != nil {
		return nil, "", nil, err
	}
	for i := range hits {
		if r.mine(hits[i]) {
			return &hits[i], domain.MatchYearAndAsset, nil, nil
		}
	}
	if len(hits) > 0 {
		return nil, "", nil, r.otherTaxpayer(row)
	}
	assets, err := r.svc.statements.FindAssetsByCadastre(ctx, r.tenant(), r.stmt.OwnerID, r.stmt.TaxpayerProfileID, cadastral)
	if err != nil {
		return nil, "", nil, err
	}
	other := false
	for _, a := range assets {
		if a.OwnerMatch || a.ProfileMatch {
			id := a.AssetID
			return nil, domain.MatchCreated, &id, nil
		}
		other = other || a.OtherOwner
	}
	if other {
		return nil, "", nil, r.otherTaxpayer(row)
	}
	return nil, domain.MatchUnmatched, nil, nil
}

// ruleSetFor returns the rule set of the fiscal year, or the nearest year the pack has (the earlier one when two
// are as near), and the year it is for.
func (r *recording) ruleSetFor(year int) (*domain.RuleSet, bool) {
	var best *domain.RuleSet
	bestGap := 0
	sets := r.svc.ruleSets.List(r.country)
	for i := range sets {
		gap := sets[i].FiscalYear - year
		abs := gap
		if abs < 0 {
			abs = -abs
		}
		if best == nil || abs < bestGap || (abs == bestGap && sets[i].FiscalYear < best.FiscalYear) {
			best, bestGap = &sets[i], abs
		}
	}
	if best == nil {
		return nil, false
	}
	return best, best.FiscalYear == year
}

// ensureFiscalYear returns the fiscal year of the row, opening a past one when the tenant has none.
func (r *recording) ensureFiscalYear(ctx context.Context, year int) (*domain.FiscalYear, bool, error) {
	fy, err := r.svc.dossiers.GetFiscalYear(ctx, r.tenant(), r.country, year)
	if err != nil {
		return nil, false, err
	}
	if fy != nil {
		return fy, false, nil
	}
	rs, _ := r.ruleSetFor(year)
	if rs == nil {
		return nil, false, domain.NewFiscalError(domain.ErrCodeRuleSetNotFound, "the country pack has no rule set")
	}
	fy, err = domain.NewFiscalYear(r.tenant(), r.country, year, rs.ID, r.user)
	if err != nil {
		return nil, false, err
	}
	return fy, true, nil
}

// schedule splits an amount into the instalments of the year from the pack calendar (the nearest year's dates
// when the pack has no rule set for the year). It returns no lines, with the difference code, when the taxpayer's
// type is unknown or the pack has no calendar for it.
func (r *recording) schedule(total int64, year int) ([]domain.ObligationLine, string, error) {
	if total <= 0 {
		return nil, "", nil
	}
	rs, exact := r.ruleSetFor(year)
	if rs == nil {
		return nil, domain.DiffNoCalendar, nil
	}
	category, ok := rs.TaxpayerCategories.InstalmentCategoryFor(r.profile.TaxpayerType)
	if !ok {
		return nil, domain.DiffTaxpayerTypeRequired, nil
	}
	split, ok := rs.Calendar.InstalmentSplitFor(category)
	if !ok {
		return nil, domain.DiffNoCalendar, nil
	}
	if !exact {
		var err error
		if split, err = split.InYear(year); err != nil {
			return nil, "", err
		}
	}
	lines, err := domain.ScheduleObligations(total, split)
	return lines, "", err
}

// createDossier is step 2: a past-year tax file for the row's asset (origin dgi_statement) with the notice
// recorded by its total, and its instalments from the calendar of the year.
func (r *recording) createDossier(ctx context.Context, row *domain.DgiStatementRow, assetID sharedDomain.ID) (sharedDomain.ID, error) {
	fy, isNew, err := r.ensureFiscalYear(ctx, row.FiscalYear)
	if err != nil {
		return sharedDomain.ID{}, err
	}
	d, err := domain.NewAnnualDossier(r.tenant(), fy.ID, assetID, r.stmt.OwnerID, &r.stmt.TaxpayerProfileID, nil, r.stmt.Currency, 0,
		domain.DossierOriginDgiStatement, r.user)
	if err != nil {
		return sharedDomain.ID{}, err
	}
	if _, err := r.svc.dossiers.SaveYearDossiers(ctx, fy, isNew, []*domain.AnnualDossier{d}); err != nil {
		return sharedDomain.ID{}, err
	}
	return d.ID, nil
}

// recordNotice records the notice of a file that has none, by the row's amount issued (lines to complete), and
// the instalments it creates. It adds the difference code when no instalments could be scheduled.
func (r *recording) recordNotice(ctx context.Context, row *domain.DgiStatementRow, d *interfaces.DossierDetail) error {
	if row.Amounts.Issued <= 0 || d.Dossier.Status == domain.DossierClosed || d.FiscalYearStatus == string(domain.FiscalYearClosed) {
		return nil
	}
	number := row.ArticleNumber
	if number == "" {
		number = fmt.Sprintf("DGI-%d-%s", row.FiscalYear, strings.ToUpper(d.Dossier.ID.String()[:8]))
	}
	a, err := domain.NewNotice(domain.NoticeInput{
		TenantID: r.tenant(), DossierID: d.Dossier.ID, ProfileID: r.stmt.TaxpayerProfileID, NoticeNumber: number, ArticleNumber: row.ArticleNumber,
		AccountingPost: r.postFor(row, d), IssueDate: r.stmt.StatementAt, TotalOnly: true, Total: row.Amounts.Issued, Currency: r.stmt.Currency,
		Notes: "From the DGI account statement", Source: domain.AssessmentSourceManual, CreatedBy: r.user,
	})
	if err != nil {
		return err
	}
	lines, code, err := r.schedule(a.Total(), d.FiscalYear)
	if err != nil {
		return err
	}
	if code != "" {
		row.AddDifference(code, 0, 0)
	}
	return r.svc.dossiers.RecordAssessment(ctx, a, d.FiscalYear, lines)
}

// postFor is the accounting post a new notice takes: the row's, else the taxpayer profile's.
func (r *recording) postFor(row *domain.DgiStatementRow, d *interfaces.DossierDetail) string {
	if row.AccountingPost != "" {
		return row.AccountingPost
	}
	return d.ProfileAccountingPost
}

func activeNotice(d *interfaces.DossierDetail) *domain.Assessment {
	for _, a := range d.Assessments {
		if a.Status != domain.AssessmentStatusCancelled {
			return a
		}
	}
	return nil
}

// row records one statement row (steps 1 to 6).
func (r *recording) row(ctx context.Context, row *domain.DgiStatementRow) error {
	// The row is kept as printed; when its own figures do not agree, the agency checks it with the tax office (P0.5d).
	if !row.Amounts.Consistent() {
		row.AddDifference(domain.DiffRowInconsistent, row.Amounts.Remaining, row.Amounts.ComputedRemaining())
	}
	hit, match, assetID, err := r.findDossier(ctx, row)
	if err != nil {
		return err
	}
	if match == domain.MatchUnmatched {
		row.Match = domain.MatchUnmatched
		row.AddDifference(domain.DiffUnmatched, row.Amounts.Paid, 0)
		return nil
	}
	var dossierID sharedDomain.ID
	if hit != nil {
		dossierID = hit.DossierID
	} else {
		if dossierID, err = r.createDossier(ctx, row, *assetID); err != nil {
			return err
		}
	}
	d, err := r.svc.dossiers.GetDossier(ctx, r.tenant(), dossierID)
	if err != nil {
		return err
	}
	if d == nil {
		return domain.NewFiscalError(domain.ErrCodeDossierNotFound, "tax file not found")
	}
	row.DossierID, row.Match = &dossierID, match
	if notice := activeNotice(d); notice == nil {
		if err := r.recordNotice(ctx, row, d); err != nil {
			return err
		}
	} else {
		if notice.Total() != row.Amounts.Issued {
			row.AddDifference(domain.DiffIssuedMismatch, row.Amounts.Issued, notice.Total())
		}
		if notice.AccountingPost == "" && row.AccountingPost != "" {
			if _, err := r.svc.dossiers.SetNoticeAccountingPost(ctx, r.tenant(), notice.ID, row.AccountingPost, r.user); err != nil {
				return err
			}
		}
	}
	if err := r.penaltiesAndRelief(ctx, row, dossierID); err != nil {
		return err
	}
	if err := r.paid(ctx, row, dossierID); err != nil {
		return err
	}
	if err := r.inProgress(ctx, row, dossierID); err != nil {
		return err
	}
	// Step 5: what MAAGI now shows as remaining against the DGI's reste à payer.
	d, err = r.svc.dossiers.GetDossier(ctx, r.tenant(), dossierID)
	if err != nil {
		return err
	}
	if mine := fileRemaining(d); mine != row.Amounts.Remaining {
		row.AddDifference(domain.DiffRemainingGap, row.Amounts.Remaining, mine)
	}
	return nil
}

// penaltiesAndRelief is step 3: a penalty becomes its own obligation of the file, due at the statement's date;
// relief and allowances become a credit that lowers what remains. Only what the file does not hold yet is added,
// so a later statement writes the delta. Transfers stay on the row (F3).
func (r *recording) penaltiesAndRelief(ctx context.Context, row *domain.DgiStatementRow, dossierID sharedDomain.ID) error {
	d, err := r.svc.dossiers.GetDossier(ctx, r.tenant(), dossierID)
	if err != nil {
		return err
	}
	var heldPenalty, heldRelief int64
	maxNumber := 0
	for _, o := range d.Obligations {
		if o.Number > maxNumber {
			maxNumber = o.Number
		}
		if o.Kind == domain.InstalmentKindPenalty && o.Source == domain.ObligationSourceDgiStatement && notVoid(o.Status) {
			heldPenalty += o.Amount
		}
	}
	for _, c := range d.Credits {
		if c.Source == domain.TaxCreditSourceDgiRelief {
			heldRelief += c.Amount
		}
	}
	switch delta := row.Amounts.Penalties - heldPenalty; {
	case delta > 0:
		due := time.Date(r.stmt.StatementAt.Year(), r.stmt.StatementAt.Month(), r.stmt.StatementAt.Day(), 0, 0, 0, 0, time.UTC)
		if err := r.svc.dossiers.AddObligation(ctx, interfaces.NewObligation{
			ID: sharedDomain.IDFromName("dgi_statement_penalty:" + r.tenant().String() + ":" + row.ID.String()), TenantID: r.tenant(),
			ProfileID: r.stmt.TaxpayerProfileID, DossierID: dossierID, Kind: domain.InstalmentKindPenalty, Source: domain.ObligationSourceDgiStatement,
			Number: maxNumber + 1, TaxYear: d.FiscalYear, DueDate: due, Amount: delta, Currency: r.stmt.Currency, CreatedBy: r.user, CreatedAt: r.svc.now().UTC(),
		}); err != nil {
			return err
		}
		row.PenaltyRecorded = delta
	case delta < 0:
		row.AddDifference(domain.DiffPenaltiesLower, row.Amounts.Penalties, heldPenalty)
	}
	switch want := row.Amounts.Relief + row.Amounts.Allowances; {
	case want-heldRelief > 0:
		if len(d.Properties) == 0 {
			row.AddDifference(domain.DiffReliefNotRecorded, want, heldRelief)
			break
		}
		delta := want - heldRelief
		if err := r.svc.credits.Create(ctx, &domain.TaxCredit{
			ID: sharedDomain.IDFromName("dgi_statement_relief:" + r.tenant().String() + ":" + row.ID.String()), TenantID: r.tenant(),
			OwnerID: d.Dossier.TaxpayerOwnerID, PropertyID: d.Properties[0].ID, FiscalYear: d.FiscalYear, Source: domain.TaxCreditSourceDgiRelief,
			SourceID: row.ID, Amount: delta, Currency: r.stmt.Currency, Components: []string{}, Description: "Relief and allowances of the DGI account statement",
			CreatedBy: &r.user,
		}); err != nil {
			return err
		}
		row.ReliefRecorded = delta
	case want-heldRelief < 0:
		row.AddDifference(domain.DiffReliefLower, want, heldRelief)
	}
	return nil
}

// paid is step 4: the DGI's paid amount against what MAAGI holds for the file. What the DGI shows beyond it is
// first matched to renter withholding still awaiting its proof (booked by the DGI, proof pending, nothing
// written); the rest becomes an opening payment, dated at the statement, applied to the instalments by due date.
// When MAAGI holds more, nothing is written and the row carries the difference.
func (r *recording) paid(ctx context.Context, row *domain.DgiStatementRow, dossierID sharedDomain.ID) error {
	d, err := r.svc.dossiers.GetDossier(ctx, r.tenant(), dossierID)
	if err != nil {
		return err
	}
	held := heldPaid(d)
	awaiting, err := r.svc.statements.SumWithholdingAwaiting(ctx, r.tenant(), d.Dossier.TaxpayerOwnerID, d.FiscalYear, d.Dossier.TaxableAssetID)
	if err != nil {
		return err
	}
	cmp := domain.ComparePaid(row.Amounts.Paid, held, awaiting)
	row.WithholdingPending = cmp.WithholdingPending
	if cmp.MaagiMore > 0 {
		row.AddDifference(domain.DiffPaidInMaagiNotBooked, cmp.DGI, cmp.Held)
	}
	budget := cmp.Opening

	// Part 2 (P0.5d): each payment line of the notice MAAGI does not hold becomes a dated payment with its receipt
	// number, within what the DGI shows paid beyond what MAAGI holds. A line whose receipt number MAAGI holds is matched
	// (a different amount is a difference); a line beyond that amount is already counted (an earlier opening payment).
	lines := r.stmt.PaymentsFor(row.ArticleNumber)
	if len(lines) > 0 {
		numbers, err := r.svc.statements.ReceiptNumbersOnDossier(ctx, r.tenant(), dossierID)
		if err != nil {
			return err
		}
		for _, p := range lines {
			p.DossierID = &dossierID
			if amount, ok := numbers[p.ReceiptNumber]; ok && p.ReceiptNumber != "" {
				p.Match = domain.PaymentLineExisting
				if amount != p.Amount {
					p.AddDifference(domain.DiffPaymentAmountMismatch, p.Amount, amount)
					// On the row too, so the difference opens its task and is resolved with the row.
					row.AddDifference(domain.DiffPaymentAmountMismatch, p.Amount, amount)
				}
				continue
			}
			if budget <= 0 || p.Amount <= 0 {
				p.Match = domain.PaymentLineOpening
				continue
			}
			amount := p.Amount
			if amount > budget {
				amount = budget
			}
			paidOn := r.statementDay()
			switch {
			case p.SettledOn != nil:
				paidOn = *p.SettledOn
			case p.OrderedOn != nil:
				paidOn = *p.OrderedOn
			}
			written, first, err := r.writePayments(ctx, row, dossierID, amount, paidOn, p.ReceiptNumber,
				"dgi_statement_line:"+r.tenant().String()+":"+p.ID.String(), fmt.Sprintf("P%d", p.Position), "Payment listed on the DGI account statement")
			if err != nil {
				return err
			}
			budget -= written
			p.Match, p.PaymentID = domain.PaymentLineRecorded, first
		}
	}
	if budget <= 0 {
		return nil
	}
	written, _, err := r.writePayments(ctx, row, dossierID, budget, r.statementDay(), "",
		"dgi_statement_payment:"+r.tenant().String()+":"+row.ID.String(), "", "Opening payment from the DGI account statement")
	if err != nil {
		return err
	}
	row.OpeningPayment += written
	return nil
}

// statementDay is the statement's date, at midnight UTC.
func (r *recording) statementDay() time.Time {
	return time.Date(r.stmt.StatementAt.Year(), r.stmt.StatementAt.Month(), r.stmt.StatementAt.Day(), 0, 0, 0, 0, time.UTC)
}

// writePayments writes amount as payments (source dgi_statement, proven by the statement) on the tax file's
// instalments in due date order, dated paidOn, with the receipt number when the statement prints one. keyPrefix makes
// the ids stable, so a replay writes nothing twice. What fits no instalment is a difference on the row. It returns
// what was written and the first payment's id.
func (r *recording) writePayments(ctx context.Context, row *domain.DgiStatementRow, dossierID sharedDomain.ID, amount int64, paidOn time.Time,
	receipt, keyPrefix, numberTag, notes string) (int64, *sharedDomain.ID, error) {
	d, err := r.svc.dossiers.GetDossier(ctx, r.tenant(), dossierID)
	if err != nil {
		return 0, nil, err
	}
	apps, left := domain.ApplyByDueDate(instalmentRooms(d), amount)
	if left > 0 {
		row.AddDifference(domain.DiffUnappliedPayment, left, 0)
	}
	if len(apps) == 0 {
		return 0, nil, nil
	}
	byInst := map[sharedDomain.ID]interfaces.ObligationView{}
	for _, o := range d.Obligations {
		byInst[o.ID] = o
	}
	records := make([]*interfaces.TaxPaymentRecord, 0, len(apps))
	ids := make([]sharedDomain.ID, 0, len(apps))
	stmtID := r.stmt.ID
	var written int64
	tag := fmt.Sprintf("%d", row.Position)
	if numberTag != "" {
		tag = numberTag
	}
	for i, a := range apps {
		id := a.InstallmentID
		o := byInst[id]
		records = append(records, &interfaces.TaxPaymentRecord{
			ID: sharedDomain.IDFromName(keyPrefix + ":" + id.String()), TenantID: r.tenant(),
			ProfileID: r.stmt.TaxpayerProfileID, DossierID: dossierID, InstallmentID: &id, StatementID: &stmtID, Source: domain.PaymentSourceDgiStatement,
			Status: string(domain.PaymentStatusCompleted), Number: fmt.Sprintf("DGI-%s-%s-%d", shortID(r.stmt.ID), tag, i+1), Amount: a.Amount,
			Currency: r.stmt.Currency, PaidOn: paidOn, PaidBy: "other", ReceiptNumber: receipt, ReceiptStatus: domain.ReceiptStatement,
			TaxYear: d.FiscalYear, Quarter: quarterOf(o.DueDate), Notes: notes, CreatedBy: r.user,
		})
		ids = append(ids, id)
		written += a.Amount
	}
	if _, err := r.svc.records.Insert(ctx, records); err != nil {
		return 0, nil, err
	}
	if err := r.svc.records.RecomputeInstallments(ctx, r.tenant(), ids); err != nil {
		return 0, nil, err
	}
	first := records[0].ID
	return written, &first, nil
}

// inProgress is step 6: a mobile payment awaiting the operator's confirmation is a payment with status
// in_progress on the file, not counted as paid. A later statement replaces it: it either shows the payment paid
// (the opening payment above) or no longer shows it (dropped).
func (r *recording) inProgress(ctx context.Context, row *domain.DgiStatementRow, dossierID sharedDomain.ID) error {
	existing, err := r.svc.records.ListInProgress(ctx, r.tenant(), dossierID)
	if err != nil {
		return err
	}
	var held int64
	ids := make([]sharedDomain.ID, 0, len(existing))
	for _, p := range existing {
		held += p.Amount
		ids = append(ids, p.ID)
	}
	if held == row.Amounts.InProgress {
		return nil
	}
	if _, err := r.svc.records.Cancel(ctx, r.tenant(), ids, r.user); err != nil {
		return err
	}
	if row.Amounts.InProgress == 0 {
		return nil
	}
	stmtID := r.stmt.ID
	paidOn := time.Date(r.stmt.StatementAt.Year(), r.stmt.StatementAt.Month(), r.stmt.StatementAt.Day(), 0, 0, 0, 0, time.UTC)
	_, err = r.svc.records.Insert(ctx, []*interfaces.TaxPaymentRecord{{
		ID: sharedDomain.IDFromName("dgi_statement_in_progress:" + r.tenant().String() + ":" + row.ID.String()), TenantID: r.tenant(),
		ProfileID: r.stmt.TaxpayerProfileID, DossierID: dossierID, StatementID: &stmtID, Source: domain.PaymentSourceDgiStatement,
		Status: string(domain.PaymentStatusInProgress), Number: fmt.Sprintf("DGI-%s-%d-P", shortID(r.stmt.ID), row.Position), Amount: row.Amounts.InProgress,
		Currency: r.stmt.Currency, PaidOn: paidOn, PaidBy: "other", ReceiptStatus: domain.ReceiptStatement, TaxYear: row.FiscalYear,
		Notes: "Payment in progress on the DGI account statement", CreatedBy: r.user,
	}})
	return err
}
