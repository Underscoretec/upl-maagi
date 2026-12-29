package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/tax/application/interfaces"
	"maagi/internal/modules/tax/domain"
	taxsqlc "maagi/internal/modules/tax/infrastructure/sqlc"
	taxdb "maagi/internal/modules/tax/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/encryption"
)

// dgi_statement_repository.go — DGI account statements (property tax P0.4f) over the RLS-fenced pgx pool
// (tax.dgi_account_statements and tax.dgi_account_statement_rows, FORCE RLS). Every method joins the caller's
// transaction when there is one.

// SqlcDgiStatementRepository implements interfaces.DgiStatementRepository.
type SqlcDgiStatementRepository struct {
	pool *pgxpool.Pool
	// encryptor seals the taxpayer account number, like the taxpayer profile's. Nil: a statement with a number
	// cannot be saved.
	encryptor *encryption.FieldEncryptor
}

// NewSqlcDgiStatementRepository creates the repository.
func NewSqlcDgiStatementRepository(pool *pgxpool.Pool, encryptor *encryption.FieldEncryptor) *SqlcDgiStatementRepository {
	return &SqlcDgiStatementRepository{pool: pool, encryptor: encryptor}
}

// sealAccountNumber encrypts a taxpayer account number; empty stays empty.
func (r *SqlcDgiStatementRepository) sealAccountNumber(number string) ([]byte, error) {
	if number == "" {
		return nil, nil
	}
	if r.encryptor == nil {
		return nil, errors.New("encryptor not configured")
	}
	return r.encryptor.EncryptToBytes(number)
}

// openAccountNumber decrypts a stored taxpayer account number; empty stays empty.
func (r *SqlcDgiStatementRepository) openAccountNumber(sealed []byte) (string, error) {
	if len(sealed) == 0 {
		return "", nil
	}
	if r.encryptor == nil {
		return "", errors.New("encryptor not configured")
	}
	return r.encryptor.DecryptFromBytes(sealed)
}

var _ interfaces.DgiStatementRepository = (*SqlcDgiStatementRepository)(nil)

func (r *SqlcDgiStatementRepository) inTx(ctx context.Context, tenantID sharedDomain.ID, fn func(ctx context.Context, q *taxdb.Queries) error) error {
	return database.InTenantTx(ctx, r.pool, tenantID.String(), role(ctx), func(ctx context.Context, tx pgx.Tx) error {
		return fn(ctx, taxsqlc.NewQuerier(tx))
	})
}

func (r *SqlcDgiStatementRepository) insertRows(ctx context.Context, q *taxdb.Queries, s *domain.DgiAccountStatement) error {
	for _, row := range s.Rows {
		a := row.Amounts
		if err := q.InsertDgiAccountStatementRow(ctx, taxdb.InsertDgiAccountStatementRowParams{
			ID: idToPgUUID(row.ID), TenantID: idToPgUUID(s.TenantID), StatementID: idToPgUUID(s.ID), Position: int32(row.Position),
			ArticleNumber: row.ArticleNumber, CadastralReference: row.CadastralReference, AccountingPost: row.AccountingPost,
			AccountingPostName: row.AccountingPostName, FiscalYear: int32(row.FiscalYear), AmountIssued: a.Issued,
			AmountEnforced: a.Enforced, Penalties: a.Penalties, Relief: a.Relief, Allowances: a.Allowances, Transfers: a.Transfers,
			Paid: a.Paid, PaymentInProgress: a.InProgress, Remaining: a.Remaining,
		}); err != nil {
			return fmt.Errorf("insert statement row: %w", err)
		}
	}
	for _, p := range s.Payments {
		if err := q.InsertDgiAccountStatementPayment(ctx, taxdb.InsertDgiAccountStatementPaymentParams{
			ID: idToPgUUID(p.ID), TenantID: idToPgUUID(s.TenantID), StatementID: idToPgUUID(s.ID), Position: int32(p.Position),
			ArticleNumber: p.ArticleNumber, PaymentReference: p.PaymentReference, PaymentMode: p.PaymentMode,
			OrderedOn: pgDateFromPtr(p.OrderedOn), SettledOn: pgDateFromPtr(p.SettledOn), ReceiptNumber: p.ReceiptNumber,
			Amount: p.Amount, InProgress: p.InProgress,
		}); err != nil {
			return fmt.Errorf("insert statement payment: %w", err)
		}
	}
	for _, w := range s.Withholdings {
		if err := q.InsertDgiAccountStatementWithholding(ctx, taxdb.InsertDgiAccountStatementWithholdingParams{
			ID: idToPgUUID(w.ID), TenantID: idToPgUUID(s.TenantID), StatementID: idToPgUUID(s.ID), Part: int16(w.Part), Position: int32(w.Position),
			ArticleNumber: w.ArticleNumber, WithholdingCode: w.Code, AccountingPost: w.AccountingPost, PayerAccountNumber: w.PayerAccountNumber,
			PayerName: w.PayerName, WithholdingKind: w.Kind, PaymentReference: w.PaymentReference, ReceiptNumber: w.ReceiptNumber,
			DatedOn: pgDateFromPtr(w.DatedOn), InitialAmount: w.InitialAmount, AppliedAmount: w.AppliedAmount, RemainingAmount: w.RemainingAmount,
		}); err != nil {
			return fmt.Errorf("insert statement withholding: %w", err)
		}
	}
	return nil
}

func paymentFrom(row taxdb.TaxDgiAccountStatementPayment) (*domain.StatementPayment, error) {
	out := &domain.StatementPayment{
		ID: pgUUIDToID(row.ID), Position: int(row.Position), ArticleNumber: row.ArticleNumber, PaymentReference: row.PaymentReference,
		PaymentMode: row.PaymentMode, OrderedOn: dateToTimePtr(row.OrderedOn), SettledOn: dateToTimePtr(row.SettledOn),
		ReceiptNumber: row.ReceiptNumber, Amount: row.Amount, InProgress: row.InProgress, DossierID: pgUUIDToIDPtr(row.DossierID),
		Match: textVal(row.Match), PaymentID: pgUUIDToIDPtr(row.PaymentID), Differences: []domain.StatementDifference{},
	}
	if len(row.Differences) > 0 {
		if err := json.Unmarshal(row.Differences, &out.Differences); err != nil {
			return nil, fmt.Errorf("decode statement payment differences: %w", err)
		}
	}
	return out, nil
}

func withholdingFrom(row taxdb.TaxDgiAccountStatementWithholding) *domain.StatementWithholding {
	return &domain.StatementWithholding{
		ID: pgUUIDToID(row.ID), Part: int(row.Part), Position: int(row.Position), ArticleNumber: row.ArticleNumber, Code: row.WithholdingCode,
		AccountingPost: row.AccountingPost, PayerAccountNumber: row.PayerAccountNumber, PayerName: row.PayerName, Kind: row.WithholdingKind,
		PaymentReference: row.PaymentReference, ReceiptNumber: row.ReceiptNumber, DatedOn: dateToTimePtr(row.DatedOn),
		InitialAmount: row.InitialAmount, AppliedAmount: row.AppliedAmount, RemainingAmount: row.RemainingAmount,
	}
}

// Insert stores a draft with its rows.
func (r *SqlcDgiStatementRepository) Insert(ctx context.Context, s *domain.DgiAccountStatement) error {
	sealed, err := r.sealAccountNumber(s.AccountNumber)
	if err != nil {
		return fmt.Errorf("encrypt the taxpayer account number: %w", err)
	}
	return r.inTx(ctx, s.TenantID, func(ctx context.Context, q *taxdb.Queries) error {
		t := s.Totals
		if err := q.InsertDgiAccountStatement(ctx, taxdb.InsertDgiAccountStatementParams{
			ID: idToPgUUID(s.ID), TenantID: idToPgUUID(s.TenantID), TaxpayerProfileID: idToPgUUID(s.TaxpayerProfileID),
			OwnerID: idToPgUUID(s.OwnerID), TaxpayerAccountNumberEncrypted: sealed, StatementAt: pgTimestamptz(s.StatementAt),
			TaxLabel: s.TaxLabel, FileID: idPtrToPgUUID(s.FileID), Status: s.Status, Currency: s.Currency,
			TotalIssued: t.Issued, TotalEnforced: t.Enforced, TotalPenalties: t.Penalties, TotalRelief: t.Relief,
			TotalAllowances: t.Allowances, TotalTransfers: t.Transfers, TotalPaid: t.Paid, TotalInProgress: t.InProgress,
			TotalRemaining: t.Remaining, CreatedBy: idToPgUUID(s.CreatedBy), CreatedAt: pgTimestamptz(s.CreatedAt),
			ReadFromFile: s.ReadFromFile, TaxpayerNamePrinted: s.TaxpayerName,
		}); err != nil {
			return fmt.Errorf("insert statement: %w", err)
		}
		return r.insertRows(ctx, q, s)
	})
}

func statementFrom(row taxdb.TaxDgiAccountStatement, accountNumber string) *domain.DgiAccountStatement {
	return &domain.DgiAccountStatement{
		ID: pgUUIDToID(row.ID), TenantID: pgUUIDToID(row.TenantID), TaxpayerProfileID: pgUUIDToID(row.TaxpayerProfileID),
		OwnerID: pgUUIDToID(row.OwnerID), AccountNumber: accountNumber, StatementAt: row.StatementAt.Time.UTC(),
		TaxLabel: row.TaxLabel, FileID: pgUUIDToIDPtr(row.FileID), Status: row.Status, Currency: row.Currency,
		Totals: domain.StatementAmounts{Issued: row.TotalIssued, Enforced: row.TotalEnforced, Penalties: row.TotalPenalties,
			Relief: row.TotalRelief, Allowances: row.TotalAllowances, Transfers: row.TotalTransfers, Paid: row.TotalPaid,
			InProgress: row.TotalInProgress, Remaining: row.TotalRemaining},
		Rows: []*domain.DgiStatementRow{}, CreatedBy: pgUUIDToID(row.CreatedBy), CreatedAt: row.CreatedAt.Time,
		UpdatedAt: row.UpdatedAt.Time, RecordedBy: pgUUIDToIDPtr(row.RecordedBy), RecordedAt: tstzToTimePtr(row.RecordedAt),
		ReadFromFile: row.ReadFromFile, TaxpayerName: row.TaxpayerNamePrinted,
	}
}

func rowFrom(row taxdb.TaxDgiAccountStatementRow) (*domain.DgiStatementRow, error) {
	out := &domain.DgiStatementRow{
		ID: pgUUIDToID(row.ID), TenantID: pgUUIDToID(row.TenantID), StatementID: pgUUIDToID(row.StatementID), Position: int(row.Position),
		ArticleNumber: row.ArticleNumber, CadastralReference: row.CadastralReference, AccountingPost: row.AccountingPost,
		AccountingPostName: row.AccountingPostName, FiscalYear: int(row.FiscalYear),
		Amounts: domain.StatementAmounts{Issued: row.AmountIssued, Enforced: row.AmountEnforced, Penalties: row.Penalties,
			Relief: row.Relief, Allowances: row.Allowances, Transfers: row.Transfers, Paid: row.Paid,
			InProgress: row.PaymentInProgress, Remaining: row.Remaining},
		DossierID: pgUUIDToIDPtr(row.DossierID), Match: textVal(row.Match), OpeningPayment: row.OpeningPayment,
		WithholdingPending: row.WithholdingPending, PenaltyRecorded: row.PenaltyRecorded, ReliefRecorded: row.ReliefRecorded,
		Differences:       []domain.StatementDifference{},
		ResolutionOutcome: textVal(row.ResolutionOutcome), ResolutionNote: row.ResolutionNote,
		ResolvedBy: pgUUIDToIDPtr(row.ResolvedBy), ResolvedAt: tstzToTimePtr(row.ResolvedAt),
	}
	if len(row.Differences) > 0 {
		if err := json.Unmarshal(row.Differences, &out.Differences); err != nil {
			return nil, fmt.Errorf("decode statement row differences: %w", err)
		}
	}
	return out, nil
}

func (r *SqlcDgiStatementRepository) get(ctx context.Context, tenantID, id sharedDomain.ID, lock bool) (*domain.DgiAccountStatement, error) {
	var out *domain.DgiAccountStatement
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		var row taxdb.TaxDgiAccountStatement
		var err error
		if lock {
			row, err = q.LockDgiAccountStatement(ctx, taxdb.LockDgiAccountStatementParams{TenantID: idToPgUUID(tenantID), ID: idToPgUUID(id)})
		} else {
			row, err = q.GetDgiAccountStatement(ctx, taxdb.GetDgiAccountStatementParams{TenantID: idToPgUUID(tenantID), ID: idToPgUUID(id)})
		}
		if err != nil {
			return err
		}
		number, err := r.openAccountNumber(row.TaxpayerAccountNumberEncrypted)
		if err != nil {
			return fmt.Errorf("decrypt the taxpayer account number: %w", err)
		}
		s := statementFrom(row, number)
		rows, err := q.ListDgiAccountStatementRows(ctx, taxdb.ListDgiAccountStatementRowsParams{TenantID: idToPgUUID(tenantID), StatementID: idToPgUUID(id)})
		if err != nil {
			return err
		}
		for _, rr := range rows {
			sr, err := rowFrom(rr)
			if err != nil {
				return err
			}
			s.Rows = append(s.Rows, sr)
		}
		payments, err := q.ListDgiAccountStatementPayments(ctx, taxdb.ListDgiAccountStatementPaymentsParams{TenantID: idToPgUUID(tenantID), StatementID: idToPgUUID(id)})
		if err != nil {
			return err
		}
		for _, pr := range payments {
			p, err := paymentFrom(pr)
			if err != nil {
				return err
			}
			s.Payments = append(s.Payments, p)
		}
		withholdings, err := q.ListDgiAccountStatementWithholdings(ctx, taxdb.ListDgiAccountStatementWithholdingsParams{TenantID: idToPgUUID(tenantID), StatementID: idToPgUUID(id)})
		if err != nil {
			return err
		}
		for _, wr := range withholdings {
			s.Withholdings = append(s.Withholdings, withholdingFrom(wr))
		}
		out = s
		return nil
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return out, err
}

// Get returns the statement with its rows, or nil when not found.
func (r *SqlcDgiStatementRepository) Get(ctx context.Context, tenantID, id sharedDomain.ID) (*domain.DgiAccountStatement, error) {
	return r.get(ctx, tenantID, id, false)
}

// GetForUpdate is Get with the statement row locked until the transaction ends.
func (r *SqlcDgiStatementRepository) GetForUpdate(ctx context.Context, tenantID, id sharedDomain.ID) (*domain.DgiAccountStatement, error) {
	return r.get(ctx, tenantID, id, true)
}

// ReplaceDraft replaces a draft's header, total row and rows.
func (r *SqlcDgiStatementRepository) ReplaceDraft(ctx context.Context, s *domain.DgiAccountStatement) error {
	sealed, err := r.sealAccountNumber(s.AccountNumber)
	if err != nil {
		return fmt.Errorf("encrypt the taxpayer account number: %w", err)
	}
	return r.inTx(ctx, s.TenantID, func(ctx context.Context, q *taxdb.Queries) error {
		t := s.Totals
		n, err := q.UpdateDgiAccountStatementDraft(ctx, taxdb.UpdateDgiAccountStatementDraftParams{
			TaxpayerProfileID: idToPgUUID(s.TaxpayerProfileID), OwnerID: idToPgUUID(s.OwnerID), TaxpayerAccountNumberEncrypted: sealed,
			StatementAt: pgTimestamptz(s.StatementAt), TaxLabel: s.TaxLabel, FileID: idPtrToPgUUID(s.FileID), Currency: s.Currency,
			TotalIssued: t.Issued, TotalEnforced: t.Enforced, TotalPenalties: t.Penalties, TotalRelief: t.Relief,
			TotalAllowances: t.Allowances, TotalTransfers: t.Transfers, TotalPaid: t.Paid, TotalInProgress: t.InProgress,
			TotalRemaining: t.Remaining, ReadFromFile: s.ReadFromFile, TaxpayerNamePrinted: s.TaxpayerName,
			UpdatedAt: pgTimestamptz(s.UpdatedAt), TenantID: idToPgUUID(s.TenantID), ID: idToPgUUID(s.ID),
		})
		if err != nil {
			return fmt.Errorf("update statement: %w", err)
		}
		if n == 0 {
			return domain.NewFiscalError(domain.ErrCodeStatementAlreadyRecorded, "the statement is recorded or gone")
		}
		if err := q.DeleteDgiAccountStatementRows(ctx, taxdb.DeleteDgiAccountStatementRowsParams{TenantID: idToPgUUID(s.TenantID), StatementID: idToPgUUID(s.ID)}); err != nil {
			return fmt.Errorf("delete statement rows: %w", err)
		}
		if err := q.DeleteDgiAccountStatementPayments(ctx, taxdb.DeleteDgiAccountStatementPaymentsParams{TenantID: idToPgUUID(s.TenantID), StatementID: idToPgUUID(s.ID)}); err != nil {
			return fmt.Errorf("delete statement payments: %w", err)
		}
		if err := q.DeleteDgiAccountStatementWithholdings(ctx, taxdb.DeleteDgiAccountStatementWithholdingsParams{TenantID: idToPgUUID(s.TenantID), StatementID: idToPgUUID(s.ID)}); err != nil {
			return fmt.Errorf("delete statement withholdings: %w", err)
		}
		return r.insertRows(ctx, q, s)
	})
}

// SaveRecorded marks the statement recorded and stores each row's outcome.
func (r *SqlcDgiStatementRepository) SaveRecorded(ctx context.Context, s *domain.DgiAccountStatement) error {
	return r.inTx(ctx, s.TenantID, func(ctx context.Context, q *taxdb.Queries) error {
		n, err := q.SaveDgiAccountStatementRecorded(ctx, taxdb.SaveDgiAccountStatementRecordedParams{
			RecordedBy: idPtrToPgUUID(s.RecordedBy), RecordedAt: pgTimestamptzFromPtr(s.RecordedAt),
			TenantID: idToPgUUID(s.TenantID), ID: idToPgUUID(s.ID),
		})
		if err != nil {
			return fmt.Errorf("record statement: %w", err)
		}
		if n == 0 {
			return domain.NewFiscalError(domain.ErrCodeStatementAlreadyRecorded, "the statement is already recorded")
		}
		for _, row := range s.Rows {
			diffs, err := json.Marshal(row.Differences)
			if err != nil {
				return err
			}
			if err := q.SaveDgiAccountStatementRowOutcome(ctx, taxdb.SaveDgiAccountStatementRowOutcomeParams{
				DossierID: idPtrToPgUUID(row.DossierID), Match: optText(row.Match), OpeningPayment: row.OpeningPayment,
				WithholdingPending: row.WithholdingPending, PenaltyRecorded: row.PenaltyRecorded, ReliefRecorded: row.ReliefRecorded,
				Differences: diffs, TenantID: idToPgUUID(s.TenantID), ID: idToPgUUID(row.ID),
			}); err != nil {
				return fmt.Errorf("save statement row outcome: %w", err)
			}
		}
		for _, p := range s.Payments {
			diffs, err := json.Marshal(p.Differences)
			if err != nil {
				return err
			}
			if err := q.SaveDgiAccountStatementPaymentOutcome(ctx, taxdb.SaveDgiAccountStatementPaymentOutcomeParams{
				DossierID: idPtrToPgUUID(p.DossierID), Match: optText(p.Match), PaymentID: idPtrToPgUUID(p.PaymentID),
				Differences: diffs, TenantID: idToPgUUID(s.TenantID), ID: idToPgUUID(p.ID),
			}); err != nil {
				return fmt.Errorf("save statement payment outcome: %w", err)
			}
		}
		return nil
	})
}

// SetFile stores the statement's file, whatever its status.
func (r *SqlcDgiStatementRepository) SetFile(ctx context.Context, s *domain.DgiAccountStatement) error {
	return r.inTx(ctx, s.TenantID, func(ctx context.Context, q *taxdb.Queries) error {
		n, err := q.SetDgiAccountStatementFile(ctx, taxdb.SetDgiAccountStatementFileParams{
			FileID: idPtrToPgUUID(s.FileID), UpdatedAt: pgTimestamptz(s.UpdatedAt), TenantID: idToPgUUID(s.TenantID), ID: idToPgUUID(s.ID),
		})
		if err != nil {
			return fmt.Errorf("attach statement file: %w", err)
		}
		if n == 0 {
			return domain.NewFiscalError(domain.ErrCodeStatementNotFound, "statement not found")
		}
		return nil
	})
}

// SetRowResolution stores the resolution of a row's differences; a row resolved meanwhile is refused
// (tax.statement.difference_resolved).
func (r *SqlcDgiStatementRepository) SetRowResolution(ctx context.Context, row *domain.DgiStatementRow) error {
	if row.ResolvedAt == nil || row.ResolvedBy == nil {
		return fmt.Errorf("resolve statement row: the row is not resolved")
	}
	return r.inTx(ctx, row.TenantID, func(ctx context.Context, q *taxdb.Queries) error {
		n, err := q.SetDgiAccountStatementRowResolution(ctx, taxdb.SetDgiAccountStatementRowResolutionParams{
			ResolutionOutcome: pgText(row.ResolutionOutcome), ResolutionNote: row.ResolutionNote,
			ResolvedBy: idToPgUUID(*row.ResolvedBy), ResolvedAt: pgTimestamptz(*row.ResolvedAt),
			TenantID: idToPgUUID(row.TenantID), ID: idToPgUUID(row.ID),
		})
		if err != nil {
			return fmt.Errorf("resolve statement row: %w", err)
		}
		if n == 0 {
			return domain.NewFiscalError(domain.ErrCodeStatementDifferenceResolved, "the difference is already resolved")
		}
		return nil
	})
}

// ReceiptNumbersOnDossier returns the receipt numbers MAAGI holds for a tax file's payments, normalised, with the
// amount each covers on the file.
func (r *SqlcDgiStatementRepository) ReceiptNumbersOnDossier(ctx context.Context, tenantID, dossierID sharedDomain.ID) (map[string]int64, error) {
	out := map[string]int64{}
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		rows, err := q.ListReceiptNumbersOnDossier(ctx, taxdb.ListReceiptNumbersOnDossierParams{TenantID: idToPgUUID(tenantID), DossierID: idToPgUUID(dossierID)})
		if err != nil {
			return err
		}
		for _, row := range rows {
			out[row.ReceiptNumber] += row.Amount
		}
		return nil
	})
	return out, err
}

// List returns one page of statements and the total.
func (r *SqlcDgiStatementRepository) List(ctx context.Context, tenantID sharedDomain.ID, f interfaces.StatementFilter) ([]interfaces.StatementListItem, int64, error) {
	out := []interfaces.StatementListItem{}
	var total int64
	offset, limit := dossierPageArgs(f.Offset, f.Limit)
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		rows, err := q.ListDgiAccountStatements(ctx, taxdb.ListDgiAccountStatementsParams{
			TenantID: idToPgUUID(tenantID), OwnerID: optPgUUID(f.OwnerID), TaxpayerProfileID: optPgUUID(f.TaxpayerProfileID),
			Status: optText(f.Status), FileMissing: optBool(f.FileMissing), PageOffset: offset, PageLimit: limit,
		})
		if err != nil {
			return err
		}
		for _, row := range rows {
			total = row.TotalCount
			number, err := r.openAccountNumber(row.TaxpayerAccountNumberEncrypted)
			if err != nil {
				return fmt.Errorf("decrypt the taxpayer account number: %w", err)
			}
			s := statementFrom(taxdb.TaxDgiAccountStatement{
				ID: row.ID, TenantID: idToPgUUID(tenantID), TaxpayerProfileID: row.TaxpayerProfileID, OwnerID: row.OwnerID,
				StatementAt: row.StatementAt, TaxLabel: row.TaxLabel, FileID: row.FileID,
				Status: row.Status, Currency: row.Currency, TotalIssued: row.TotalIssued, TotalEnforced: row.TotalEnforced,
				TotalPenalties: row.TotalPenalties, TotalRelief: row.TotalRelief, TotalAllowances: row.TotalAllowances,
				TotalTransfers: row.TotalTransfers, TotalPaid: row.TotalPaid, TotalInProgress: row.TotalInProgress,
				TotalRemaining: row.TotalRemaining, CreatedBy: row.CreatedBy, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
				RecordedBy: row.RecordedBy, RecordedAt: row.RecordedAt,
			}, number)
			out = append(out, interfaces.StatementListItem{DgiAccountStatement: *s, OwnerName: row.OwnerName, RowCount: row.RowCount,
				DifferenceCount: row.DifferenceCount, OpenDifferenceRows: row.OpenDifferenceRows})
		}
		return nil
	})
	return out, total, err
}

// FindDossiersByArticle returns the tax files whose notice (not cancelled) carries the article number.
func (r *SqlcDgiStatementRepository) FindDossiersByArticle(ctx context.Context, tenantID sharedDomain.ID, article string) ([]interfaces.DossierHit, error) {
	out := []interfaces.DossierHit{}
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		rows, err := q.FindDossiersByArticleNumber(ctx, taxdb.FindDossiersByArticleNumberParams{TenantID: idToPgUUID(tenantID), ArticleNumber: pgText(article)})
		if err != nil {
			return err
		}
		for _, row := range rows {
			out = append(out, interfaces.DossierHit{DossierID: pgUUIDToID(row.DossierID), TaxpayerProfileID: pgUUIDToIDPtr(row.TaxpayerProfileID),
				TaxpayerOwnerID: pgUUIDToID(row.TaxpayerOwnerID), AssetID: pgUUIDToID(row.TaxableAssetID), FiscalYear: int(row.FiscalYear)})
		}
		return nil
	})
	return out, err
}

// FindDossiersByYearAndCadastre returns the tax files of a fiscal year whose asset carries the cadastral reference.
func (r *SqlcDgiStatementRepository) FindDossiersByYearAndCadastre(ctx context.Context, tenantID sharedDomain.ID, countryCode string, year int, cadastral string) ([]interfaces.DossierHit, error) {
	out := []interfaces.DossierHit{}
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		rows, err := q.FindDossiersByYearAndCadastre(ctx, taxdb.FindDossiersByYearAndCadastreParams{
			TenantID: idToPgUUID(tenantID), CountryCode: countryCode, FiscalYear: int32(year), CadastralReference: cadastral})
		if err != nil {
			return err
		}
		for _, row := range rows {
			out = append(out, interfaces.DossierHit{DossierID: pgUUIDToID(row.DossierID), TaxpayerProfileID: pgUUIDToIDPtr(row.TaxpayerProfileID),
				TaxpayerOwnerID: pgUUIDToID(row.TaxpayerOwnerID), AssetID: pgUUIDToID(row.TaxableAssetID), FiscalYear: year})
		}
		return nil
	})
	return out, err
}

// FindAssetsByCadastre returns the assets carrying the cadastral reference and how each relates to the taxpayer.
func (r *SqlcDgiStatementRepository) FindAssetsByCadastre(ctx context.Context, tenantID, ownerID, profileID sharedDomain.ID, cadastral string) ([]interfaces.AssetHit, error) {
	out := []interfaces.AssetHit{}
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		rows, err := q.FindAssetsByCadastre(ctx, taxdb.FindAssetsByCadastreParams{
			OwnerID: idToPgUUID(ownerID), TaxpayerProfileID: idToPgUUID(profileID), TenantID: idToPgUUID(tenantID), CadastralReference: cadastral})
		if err != nil {
			return err
		}
		for _, row := range rows {
			out = append(out, interfaces.AssetHit{AssetID: pgUUIDToID(row.AssetID), OwnerMatch: row.OwnerMatch, ProfileMatch: row.ProfileMatch, OtherOwner: row.OtherOwner})
		}
		return nil
	})
	return out, err
}

// SumWithholdingAwaiting is the renter withholding of an owner and a fiscal year, on properties of the asset, whose
// proof is still awaited.
func (r *SqlcDgiStatementRepository) SumWithholdingAwaiting(ctx context.Context, tenantID, ownerID sharedDomain.ID, fiscalYear int, assetID sharedDomain.ID) (int64, error) {
	var sum int64
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		var err error
		sum, err = q.SumWithholdingAwaitingProof(ctx, taxdb.SumWithholdingAwaitingProofParams{
			TenantID: idToPgUUID(tenantID), OwnerID: idToPgUUID(ownerID), FiscalYear: int32(fiscalYear), AssetID: idToPgUUID(assetID)})
		return err
	})
	return sum, err
}

// AppliedWithholdingsForOwners returns the Part 3 lines of the owners' recorded statements, newest statement first
// (P0.5d2).
func (r *SqlcDgiStatementRepository) AppliedWithholdingsForOwners(ctx context.Context, tenantID sharedDomain.ID, ownerIDs []sharedDomain.ID) ([]interfaces.AppliedWithholding, error) {
	out := []interfaces.AppliedWithholding{}
	if len(ownerIDs) == 0 {
		return out, nil
	}
	ids := make([]pgtype.UUID, 0, len(ownerIDs))
	for _, id := range ownerIDs {
		ids = append(ids, idToPgUUID(id))
	}
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		rows, err := q.ListAppliedWithholdingsForOwners(ctx, taxdb.ListAppliedWithholdingsForOwnersParams{TenantID: idToPgUUID(tenantID), OwnerIds: ids})
		if err != nil {
			return err
		}
		for _, row := range rows {
			out = append(out, interfaces.AppliedWithholding{OwnerID: pgUUIDToID(row.OwnerID), StatementID: pgUUIDToID(row.StatementID),
				StatementAt: row.StatementAt.Time.UTC(), PayerAccountNumber: row.PayerAccountNumber, ReceiptNumber: row.ReceiptNumber,
				AppliedAmount: row.AppliedAmount, DatedOn: dateToTimePtr(row.DatedOn), FiscalYear: int(row.FiscalYear)})
		}
		return nil
	})
	return out, err
}
