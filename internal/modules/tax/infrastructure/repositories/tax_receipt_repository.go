package repositories

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/tax/application/interfaces"
	"maagi/internal/modules/tax/domain"
	taxsqlc "maagi/internal/modules/tax/infrastructure/sqlc"
	taxdb "maagi/internal/modules/tax/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// tax_receipt_repository.go — DGI receipts and the payments they prove (property tax redesign P0.4d) over the
// RLS-fenced pgx pool (tax.tax_receipts and tax.tax_receipt_lines, FORCE RLS). Every method joins the caller's
// transaction when there is one.

// SqlcTaxReceiptRepository implements interfaces.TaxReceiptRepository.
type SqlcTaxReceiptRepository struct {
	pool *pgxpool.Pool
}

// NewSqlcTaxReceiptRepository creates the repository.
func NewSqlcTaxReceiptRepository(pool *pgxpool.Pool) *SqlcTaxReceiptRepository {
	return &SqlcTaxReceiptRepository{pool: pool}
}

var _ interfaces.TaxReceiptRepository = (*SqlcTaxReceiptRepository)(nil)

func (r *SqlcTaxReceiptRepository) inTx(ctx context.Context, tenantID sharedDomain.ID, fn func(ctx context.Context, q *taxdb.Queries) error) error {
	return database.InTenantTx(ctx, r.pool, tenantID.String(), role(ctx), func(ctx context.Context, tx pgx.Tx) error {
		return fn(ctx, taxsqlc.NewQuerier(tx))
	})
}

func duplicateReceipt(err error) error {
	if database.IsUniqueViolation(err, "tax_receipts_number_unique") {
		return domain.NewFiscalError(domain.ErrCodeReceiptDuplicate, "this receipt number is already recorded at the accounting post")
	}
	if database.IsUniqueViolation(err, "tax_receipt_lines_allocation_unique") || database.IsUniqueViolation(err, "tax_receipt_lines_payment_unique") {
		return domain.NewFiscalError(domain.ErrCodeReceiptPaymentAlreadyProven, "a payment is already proven by another receipt")
	}
	return err
}

func (r *SqlcTaxReceiptRepository) insertLines(ctx context.Context, q *taxdb.Queries, rc *domain.Receipt) error {
	for _, l := range rc.Lines {
		if err := q.InsertTaxReceiptLine(ctx, taxdb.InsertTaxReceiptLineParams{
			ID: idToPgUUID(l.ID), TenantID: idToPgUUID(rc.TenantID), ReceiptID: idToPgUUID(rc.ID), AllocationID: idPtrToPgUUID(l.AllocationID),
			PaymentID: idPtrToPgUUID(l.PaymentID), ArticleNumber: l.ArticleNumber, Amount: l.Amount, Position: int32(l.Position),
		}); err != nil {
			return duplicateReceipt(fmt.Errorf("insert receipt line: %w", err))
		}
	}
	return nil
}

// Insert stores a receipt with its lines.
func (r *SqlcTaxReceiptRepository) Insert(ctx context.Context, rc *domain.Receipt) error {
	return r.inTx(ctx, rc.TenantID, func(ctx context.Context, q *taxdb.Queries) error {
		if err := q.InsertTaxReceipt(ctx, taxdb.InsertTaxReceiptParams{
			ID: idToPgUUID(rc.ID), TenantID: idToPgUUID(rc.TenantID), Number: rc.Number, ReceiptDate: pgDateFromPtr(rc.Date),
			AccountingPost: rc.AccountingPost, TaxpayerProfileID: idPtrToPgUUID(rc.TaxpayerProfileID), PayerName: rc.PayerName,
			PaymentMode: rc.PaymentMode, PaymentReference: rc.PaymentReference, Amount: rc.Amount, Currency: rc.Currency,
			FileID: idPtrToPgUUID(rc.FileID), PhotoFileID: idPtrToPgUUID(rc.PhotoFileID), Status: rc.Status,
			VerifiedBy: idPtrToPgUUID(rc.VerifiedBy), VerifiedAt: pgTimestamptzFromPtr(rc.VerifiedAt), VerifiedSource: optText(rc.VerifiedSource),
			DgiLink: optText(rc.DgiLink), Notes: rc.Notes, CreatedBy: idToPgUUID(rc.CreatedBy), CreatedAt: pgTimestamptz(rc.CreatedAt),
		}); err != nil {
			return duplicateReceipt(fmt.Errorf("insert receipt: %w", err))
		}
		return r.insertLines(ctx, q, rc)
	})
}

func receiptFrom(row taxdb.TaxTaxReceipt) *domain.Receipt {
	return &domain.Receipt{
		ID: pgUUIDToID(row.ID), TenantID: pgUUIDToID(row.TenantID), Number: row.Number, Date: utcPtr(dateToTimePtr(row.ReceiptDate)),
		AccountingPost: row.AccountingPost, TaxpayerProfileID: pgUUIDToIDPtr(row.TaxpayerProfileID), PayerName: row.PayerName,
		PaymentMode: row.PaymentMode, PaymentReference: row.PaymentReference, Amount: row.Amount, Currency: row.Currency,
		FileID: pgUUIDToIDPtr(row.FileID), PhotoFileID: pgUUIDToIDPtr(row.PhotoFileID), Status: row.Status,
		VerifiedBy: pgUUIDToIDPtr(row.VerifiedBy), VerifiedAt: utcPtr(tstzToTimePtr(row.VerifiedAt)), VerifiedSource: textVal(row.VerifiedSource),
		DgiLink: textVal(row.DgiLink), LookupAttempts: int(row.LookupAttempts), LookupError: textVal(row.LookupError),
		LookupAt: utcPtr(tstzToTimePtr(row.LookupAt)), Notes: row.Notes, Lines: []*domain.ReceiptLine{},
		CreatedBy: pgUUIDToID(row.CreatedBy), CreatedAt: row.CreatedAt.Time, UpdatedAt: row.UpdatedAt.Time,
	}
}

func (r *SqlcTaxReceiptRepository) loadLines(ctx context.Context, q *taxdb.Queries, rc *domain.Receipt) error {
	rows, err := q.ListTaxReceiptLines(ctx, taxdb.ListTaxReceiptLinesParams{TenantID: idToPgUUID(rc.TenantID), ReceiptID: idToPgUUID(rc.ID)})
	if err != nil {
		return err
	}
	for _, l := range rows {
		rc.Lines = append(rc.Lines, &domain.ReceiptLine{ID: pgUUIDToID(l.ID), TenantID: rc.TenantID, ReceiptID: rc.ID,
			AllocationID: pgUUIDToIDPtr(l.AllocationID), PaymentID: pgUUIDToIDPtr(l.PaymentID), ArticleNumber: l.ArticleNumber,
			Amount: l.Amount, Position: int(l.Position)})
	}
	return nil
}

func (r *SqlcTaxReceiptRepository) get(ctx context.Context, tenantID, id sharedDomain.ID, lock bool) (*domain.Receipt, error) {
	var out *domain.Receipt
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		var row taxdb.TaxTaxReceipt
		var err error
		if lock {
			row, err = q.LockTaxReceipt(ctx, taxdb.LockTaxReceiptParams{TenantID: idToPgUUID(tenantID), ID: idToPgUUID(id)})
		} else {
			row, err = q.GetTaxReceipt(ctx, taxdb.GetTaxReceiptParams{TenantID: idToPgUUID(tenantID), ID: idToPgUUID(id)})
		}
		if err != nil {
			return err
		}
		rc := receiptFrom(row)
		if err := r.loadLines(ctx, q, rc); err != nil {
			return err
		}
		out = rc
		return nil
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return out, err
}

// Get returns the receipt with its lines, or nil when not found.
func (r *SqlcTaxReceiptRepository) Get(ctx context.Context, tenantID, id sharedDomain.ID) (*domain.Receipt, error) {
	return r.get(ctx, tenantID, id, false)
}

// GetForUpdate is Get with the receipt row locked until the transaction ends.
func (r *SqlcTaxReceiptRepository) GetForUpdate(ctx context.Context, tenantID, id sharedDomain.ID) (*domain.Receipt, error) {
	return r.get(ctx, tenantID, id, true)
}

// GetByNumberForUpdate returns the receipt of a number at an accounting post, locked, or nil.
func (r *SqlcTaxReceiptRepository) GetByNumberForUpdate(ctx context.Context, tenantID sharedDomain.ID, post, number string) (*domain.Receipt, error) {
	var out *domain.Receipt
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		row, err := q.LockTaxReceiptByNumber(ctx, taxdb.LockTaxReceiptByNumberParams{TenantID: idToPgUUID(tenantID), AccountingPost: post, Number: number})
		if err != nil {
			return err
		}
		rc := receiptFrom(row)
		if err := r.loadLines(ctx, q, rc); err != nil {
			return err
		}
		out = rc
		return nil
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return out, err
}

// Save replaces the receipt's fields and lines.
func (r *SqlcTaxReceiptRepository) Save(ctx context.Context, rc *domain.Receipt) error {
	return r.inTx(ctx, rc.TenantID, func(ctx context.Context, q *taxdb.Queries) error {
		n, err := q.UpdateTaxReceipt(ctx, taxdb.UpdateTaxReceiptParams{
			Number: rc.Number, ReceiptDate: pgDateFromPtr(rc.Date), AccountingPost: rc.AccountingPost, TaxpayerProfileID: idPtrToPgUUID(rc.TaxpayerProfileID),
			PayerName: rc.PayerName, PaymentMode: rc.PaymentMode, PaymentReference: rc.PaymentReference, Amount: rc.Amount, Currency: rc.Currency,
			FileID: idPtrToPgUUID(rc.FileID), PhotoFileID: idPtrToPgUUID(rc.PhotoFileID), Status: rc.Status, VerifiedBy: idPtrToPgUUID(rc.VerifiedBy),
			VerifiedAt: pgTimestamptzFromPtr(rc.VerifiedAt), VerifiedSource: optText(rc.VerifiedSource), DgiLink: optText(rc.DgiLink), Notes: rc.Notes,
			LookupAttempts: int32(rc.LookupAttempts), LookupError: optText(rc.LookupError), LookupAt: pgTimestamptzFromPtr(rc.LookupAt),
			UpdatedAt: pgTimestamptz(rc.UpdatedAt), TenantID: idToPgUUID(rc.TenantID), ID: idToPgUUID(rc.ID),
		})
		if err != nil {
			return duplicateReceipt(fmt.Errorf("update receipt: %w", err))
		}
		if n == 0 {
			return domain.NewFiscalError(domain.ErrCodeReceiptNotFound, "receipt not found")
		}
		if err := q.DeleteTaxReceiptLines(ctx, taxdb.DeleteTaxReceiptLinesParams{TenantID: idToPgUUID(rc.TenantID), ReceiptID: idToPgUUID(rc.ID)}); err != nil {
			return fmt.Errorf("delete receipt lines: %w", err)
		}
		return r.insertLines(ctx, q, rc)
	})
}

// Delete removes the receipt and its lines.
func (r *SqlcTaxReceiptRepository) Delete(ctx context.Context, tenantID, id sharedDomain.ID) error {
	return r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		n, err := q.DeleteTaxReceipt(ctx, taxdb.DeleteTaxReceiptParams{TenantID: idToPgUUID(tenantID), ID: idToPgUUID(id)})
		if err != nil {
			return fmt.Errorf("delete receipt: %w", err)
		}
		if n == 0 {
			return domain.NewFiscalError(domain.ErrCodeReceiptNotFound, "receipt not found")
		}
		return nil
	})
}

// List returns one page of receipts and the total.
func (r *SqlcTaxReceiptRepository) List(ctx context.Context, tenantID sharedDomain.ID, f interfaces.ReceiptFilter) ([]interfaces.ReceiptListItem, int64, error) {
	out := []interfaces.ReceiptListItem{}
	var total int64
	offset, limit := dossierPageArgs(f.Offset, f.Limit)
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		rows, err := q.ListTaxReceipts(ctx, taxdb.ListTaxReceiptsParams{
			TenantID: idToPgUUID(tenantID), AccountingPost: optText(domain.NormalizeAccountingPost(f.AccountingPost)), Status: optText(f.Status),
			FileMissing: optBool(f.FileMissing), TaxpayerProfileID: optPgUUID(f.TaxpayerProfileID), DateFrom: pgDateFromPtr(f.DateFrom),
			DateTo: pgDateFromPtr(f.DateTo), Search: optText(f.Search), PageOffset: offset, PageLimit: limit,
		})
		if err != nil {
			return err
		}
		for _, row := range rows {
			total = row.TotalCount
			rc := receiptFrom(taxdb.TaxTaxReceipt{
				ID: row.ID, TenantID: idToPgUUID(tenantID), Number: row.Number, ReceiptDate: row.ReceiptDate, AccountingPost: row.AccountingPost,
				TaxpayerProfileID: row.TaxpayerProfileID, PayerName: row.PayerName, PaymentMode: row.PaymentMode, PaymentReference: row.PaymentReference,
				Amount: row.Amount, Currency: row.Currency, FileID: row.FileID, PhotoFileID: row.PhotoFileID, Status: row.Status, VerifiedBy: row.VerifiedBy,
				VerifiedAt: row.VerifiedAt, VerifiedSource: row.VerifiedSource, DgiLink: row.DgiLink, LookupAttempts: row.LookupAttempts,
				LookupError: row.LookupError, LookupAt: row.LookupAt, Notes: row.Notes, CreatedBy: row.CreatedBy, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
			})
			out = append(out, interfaces.ReceiptListItem{Receipt: *rc, LineCount: row.LineCount, LinesTotal: row.LinesTotal})
		}
		return nil
	})
	return out, total, err
}

// Candidates returns the payments no receipt proves yet that match the filter, newest first.
func (r *SqlcTaxReceiptRepository) Candidates(ctx context.Context, tenantID sharedDomain.ID, f interfaces.ReceiptCandidateFilter) ([]interfaces.ReceiptCandidate, error) {
	out := []interfaces.ReceiptCandidate{}
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		rows, err := q.ListReceiptCandidates(ctx, taxdb.ListReceiptCandidatesParams{
			TenantID: idToPgUUID(tenantID), AccountingPost: optText(domain.NormalizeAccountingPost(f.AccountingPost)),
			DateFrom: pgDateFromPtr(f.DateFrom), DateTo: pgDateFromPtr(f.DateTo), DossierID: optPgUUID(f.DossierID),
		})
		if err != nil {
			return err
		}
		for _, row := range rows {
			out = append(out, interfaces.ReceiptCandidate{
				Kind: row.Kind, ID: pgUUIDToID(row.ID), DossierID: pgUUIDToID(row.DossierID), OwnerID: pgUUIDToID(row.OwnerID),
				OwnerName: row.OwnerName, OwnerSalutation: row.OwnerSalutation, AssetLabel: row.AssetLabel, FiscalYear: int(row.FiscalYear),
				InstalmentNumber: int(row.InstallmentNumber), AccountingPost: domain.NormalizeAccountingPost(row.AccountingPost), Amount: row.Amount,
				Currency: row.Currency, PaidOn: row.PaidOn.Time, ArticleNumber: row.ArticleNumber,
			})
		}
		return nil
	})
	return out, err
}

// LockPayments locks the allocations and the payments named and returns them.
func (r *SqlcTaxReceiptRepository) LockPayments(ctx context.Context, tenantID sharedDomain.ID, allocationIDs, paymentIDs []sharedDomain.ID) ([]interfaces.ProvablePayment, error) {
	out := []interfaces.ProvablePayment{}
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		if len(allocationIDs) > 0 {
			rows, err := q.LockProvableAllocations(ctx, taxdb.LockProvableAllocationsParams{TenantID: idToPgUUID(tenantID), Ids: pgUUIDs(allocationIDs)})
			if err != nil {
				return fmt.Errorf("lock allocations: %w", err)
			}
			for _, row := range rows {
				id := pgUUIDToID(row.ID)
				out = append(out, interfaces.ProvablePayment{
					AllocationID: &id, Source: "payment_center", Counted: row.Status == string(domain.AllocationSent), AccountingPost: domain.NormalizeAccountingPost(row.AccountingPost),
					Amount: row.Amount, Currency: row.Currency, DossierID: pgUUIDToID(row.DossierID), OwnerID: pgUUIDToID(row.OwnerID),
					ReceiptID: pgUUIDToIDPtr(row.ReceiptID), ReceiptStatus: row.ReceiptStatus, ArticleNumber: row.ArticleNumber,
				})
			}
		}
		if len(paymentIDs) > 0 {
			rows, err := q.LockProvablePayments(ctx, taxdb.LockProvablePaymentsParams{TenantID: idToPgUUID(tenantID), Ids: pgUUIDs(paymentIDs)})
			if err != nil {
				return fmt.Errorf("lock payments: %w", err)
			}
			for _, row := range rows {
				id := pgUUIDToID(row.ID)
				out = append(out, interfaces.ProvablePayment{
					PaymentID: &id, GroupID: pgUUIDToIDPtr(row.PaymentGroupID), Source: textVal(row.Source),
					Counted: row.Status.String == string(domain.PaymentStatusCompleted), AccountingPost: row.AccountingPost, Amount: row.Amount,
					Currency: row.Currency, DossierID: pgUUIDToID(row.DossierID), OwnerID: pgUUIDToID(row.OwnerID), ReceiptID: pgUUIDToIDPtr(row.ReceiptID),
					ReceiptStatus: textVal(row.ReceiptStatus), ArticleNumber: row.ArticleNumber,
				})
			}
		}
		return nil
	})
	return out, err
}

// LockUnprovenByArticle locks the payments no receipt proves yet whose tax file's notice carries one of the article
// numbers: the sent Payment Center payments and the completed payments by the owner.
func (r *SqlcTaxReceiptRepository) LockUnprovenByArticle(ctx context.Context, tenantID sharedDomain.ID, articles []string) ([]interfaces.ProvablePayment, error) {
	out := []interfaces.ProvablePayment{}
	if len(articles) == 0 {
		return out, nil
	}
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		allocations, err := q.LockUnprovenAllocationsByArticle(ctx, taxdb.LockUnprovenAllocationsByArticleParams{TenantID: idToPgUUID(tenantID), Articles: articles})
		if err != nil {
			return fmt.Errorf("lock unproven allocations: %w", err)
		}
		for _, row := range allocations {
			id := pgUUIDToID(row.ID)
			out = append(out, interfaces.ProvablePayment{
				AllocationID: &id, Source: "payment_center", Counted: row.Status == string(domain.AllocationSent), AccountingPost: domain.NormalizeAccountingPost(row.AccountingPost),
				Amount: row.Amount, Currency: row.Currency, DossierID: pgUUIDToID(row.DossierID), OwnerID: pgUUIDToID(row.OwnerID),
				TaxpayerProfileID: pgUUIDToIDPtr(row.TaxpayerProfileID), ReceiptID: pgUUIDToIDPtr(row.ReceiptID), ReceiptStatus: row.ReceiptStatus,
				ArticleNumber: row.ArticleNumber,
			})
		}
		payments, err := q.LockUnprovenPaymentsByArticle(ctx, taxdb.LockUnprovenPaymentsByArticleParams{TenantID: idToPgUUID(tenantID), Articles: articles})
		if err != nil {
			return fmt.Errorf("lock unproven payments: %w", err)
		}
		for _, row := range payments {
			id := pgUUIDToID(row.ID)
			out = append(out, interfaces.ProvablePayment{
				PaymentID: &id, GroupID: pgUUIDToIDPtr(row.PaymentGroupID), Source: textVal(row.Source),
				Counted: row.Status.String == string(domain.PaymentStatusCompleted), AccountingPost: row.AccountingPost, Amount: row.Amount,
				Currency: row.Currency, DossierID: pgUUIDToID(row.DossierID), OwnerID: pgUUIDToID(row.OwnerID),
				TaxpayerProfileID: pgUUIDToIDPtr(row.TaxpayerProfileID), ReceiptID: pgUUIDToIDPtr(row.ReceiptID),
				ReceiptStatus: textVal(row.ReceiptStatus), ArticleNumber: row.ArticleNumber,
			})
		}
		return nil
	})
	return out, err
}

// SetPaymentsReceipt sets the receipt and the receipt status of the payments.
func (r *SqlcTaxReceiptRepository) SetPaymentsReceipt(ctx context.Context, tenantID sharedDomain.ID, receiptID *sharedDomain.ID, status string, allocationIDs, paymentIDs []sharedDomain.ID) error {
	if len(allocationIDs) == 0 && len(paymentIDs) == 0 {
		return nil
	}
	return r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		if len(allocationIDs) > 0 {
			if _, err := q.SetAllocationsReceipt(ctx, taxdb.SetAllocationsReceiptParams{ReceiptID: idPtrToPgUUID(receiptID), ReceiptStatus: status,
				TenantID: idToPgUUID(tenantID), Ids: pgUUIDs(allocationIDs)}); err != nil {
				return duplicateReceipt(fmt.Errorf("set allocations receipt: %w", err))
			}
		}
		if len(paymentIDs) > 0 {
			if _, err := q.SetPaymentsReceipt(ctx, taxdb.SetPaymentsReceiptParams{ReceiptID: idPtrToPgUUID(receiptID), ReceiptStatus: optText(status),
				TenantID: idToPgUUID(tenantID), Ids: pgUUIDs(paymentIDs)}); err != nil {
				return duplicateReceipt(fmt.Errorf("set payments receipt: %w", err))
			}
		}
		return nil
	})
}

// SetReceiptPaymentsStatus sets the receipt status of every payment the receipt proves.
func (r *SqlcTaxReceiptRepository) SetReceiptPaymentsStatus(ctx context.Context, tenantID, receiptID sharedDomain.ID, status string) error {
	return r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		if _, err := q.SetReceiptAllocationsStatus(ctx, taxdb.SetReceiptAllocationsStatusParams{ReceiptStatus: status, TenantID: idToPgUUID(tenantID), ReceiptID: idToPgUUID(receiptID)}); err != nil {
			return fmt.Errorf("set allocations receipt status: %w", err)
		}
		if _, err := q.SetReceiptPaymentsStatus(ctx, taxdb.SetReceiptPaymentsStatusParams{ReceiptStatus: optText(status), TenantID: idToPgUUID(tenantID), ReceiptID: idToPgUUID(receiptID)}); err != nil {
			return fmt.Errorf("set payments receipt status: %w", err)
		}
		return nil
	})
}

// LineScopes returns the receipt's lines with the tax file and owner of each payment.
func (r *SqlcTaxReceiptRepository) LineScopes(ctx context.Context, tenantID, receiptID sharedDomain.ID) ([]domain.ReceiptLineScope, error) {
	out := []domain.ReceiptLineScope{}
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		rows, err := q.ListTaxReceiptLineScopes(ctx, taxdb.ListTaxReceiptLineScopesParams{TenantID: idToPgUUID(tenantID), ReceiptID: idToPgUUID(receiptID)})
		if err != nil {
			return err
		}
		for _, row := range rows {
			out = append(out, domain.ReceiptLineScope{AllocationID: pgUUIDToIDPtr(row.AllocationID), PaymentID: pgUUIDToIDPtr(row.PaymentID),
				ArticleNumber: row.ArticleNumber, Amount: row.Amount, DossierID: pgUUIDToID(row.DossierID), OwnerID: pgUUIDToID(row.OwnerID)})
		}
		return nil
	})
	return out, err
}

// RemovePaymentLines removes the lines of payments and returns the receipts they were on.
func (r *SqlcTaxReceiptRepository) RemovePaymentLines(ctx context.Context, tenantID sharedDomain.ID, paymentIDs []sharedDomain.ID) ([]sharedDomain.ID, error) {
	out := []sharedDomain.ID{}
	if len(paymentIDs) == 0 {
		return out, nil
	}
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		rows, err := q.DeleteTaxReceiptLinesForPayments(ctx, taxdb.DeleteTaxReceiptLinesForPaymentsParams{TenantID: idToPgUUID(tenantID), PaymentIds: pgUUIDs(paymentIDs)})
		if err != nil {
			return err
		}
		seen := map[sharedDomain.ID]bool{}
		for _, id := range rows {
			rid := pgUUIDToID(id)
			if !seen[rid] {
				seen[rid] = true
				out = append(out, rid)
			}
		}
		return nil
	})
	return out, err
}
