package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/tax/application/interfaces"
	taxsqlc "maagi/internal/modules/tax/infrastructure/sqlc"
	taxdb "maagi/internal/modules/tax/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// tax_payment_record_repository.go — payments to the tax authority written outside the Payment Center (property tax
// P0.4f): tax.tax_payments rows with a source (FORCE RLS). Every method joins the caller's transaction.

// SqlcTaxPaymentRecordRepository implements interfaces.TaxPaymentRecordRepository.
type SqlcTaxPaymentRecordRepository struct {
	pool *pgxpool.Pool
}

// NewSqlcTaxPaymentRecordRepository creates the repository.
func NewSqlcTaxPaymentRecordRepository(pool *pgxpool.Pool) *SqlcTaxPaymentRecordRepository {
	return &SqlcTaxPaymentRecordRepository{pool: pool}
}

var _ interfaces.TaxPaymentRecordRepository = (*SqlcTaxPaymentRecordRepository)(nil)

func (r *SqlcTaxPaymentRecordRepository) inTx(ctx context.Context, tenantID sharedDomain.ID, fn func(ctx context.Context, q *taxdb.Queries) error) error {
	return database.InTenantTx(ctx, r.pool, tenantID.String(), role(ctx), func(ctx context.Context, tx pgx.Tx) error {
		return fn(ctx, taxsqlc.NewQuerier(tx))
	})
}

// paymentMetadata is what a payment keeps in its metadata column besides the source columns.
type paymentMetadata struct {
	AccountingPost string           `json:"accounting_post,omitempty"`
	ReplacedBy     map[string]int64 `json:"replaced_by,omitempty"`
}

func decodeMetadata(raw []byte) paymentMetadata {
	var m paymentMetadata
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &m)
	}
	return m
}

// Insert stores the payments; a replay of the same id inserts nothing.
func (r *SqlcTaxPaymentRecordRepository) Insert(ctx context.Context, records []*interfaces.TaxPaymentRecord) (int, error) {
	if len(records) == 0 {
		return 0, nil
	}
	inserted := 0
	err := r.inTx(ctx, records[0].TenantID, func(ctx context.Context, q *taxdb.Queries) error {
		for _, p := range records {
			meta, err := json.Marshal(paymentMetadata{AccountingPost: p.AccountingPost, ReplacedBy: p.ReplacedBy})
			if err != nil {
				return err
			}
			n, err := q.InsertTaxPaymentRecord(ctx, taxdb.InsertTaxPaymentRecordParams{
				ID: idToPgUUID(p.ID), TenantID: idToPgUUID(p.TenantID), TaxAccountID: idToPgUUID(p.ProfileID),
				InstallmentID: idPtrToPgUUID(p.InstallmentID), DossierID: idToPgUUID(p.DossierID), StatementID: idPtrToPgUUID(p.StatementID),
				PaymentGroupID: idPtrToPgUUID(p.GroupID), Source: pgText(p.Source), ReceiptStatus: optText(p.ReceiptStatus),
				PaymentNumber: p.Number, PaymentReference: optText(p.Number), ReceiptNumber: optText(p.ReceiptNumber), Amount: p.Amount,
				Currency: pgCurrency(p.Currency), PaymentDate: pgDate(p.PaidOn), PaidBy: p.PaidBy, Status: pgText(p.Status),
				TaxYear: int32(p.TaxYear), Quarter: pgInt4FromIntPtr(p.Quarter), Notes: optText(p.Notes), Metadata: meta,
				CreatedBy: idToPgUUID(p.CreatedBy),
			})
			if err != nil {
				return fmt.Errorf("insert tax payment: %w", err)
			}
			inserted += int(n)
		}
		return nil
	})
	return inserted, err
}

// ListForDossier returns the tax file's payments outside the Payment Center, newest first.
func (r *SqlcTaxPaymentRecordRepository) ListForDossier(ctx context.Context, tenantID, dossierID sharedDomain.ID) ([]interfaces.TaxPaymentRecordView, error) {
	out := []interfaces.TaxPaymentRecordView{}
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		rows, err := q.ListTaxPaymentRecordsForDossier(ctx, taxdb.ListTaxPaymentRecordsForDossierParams{TenantID: idToPgUUID(tenantID), DossierID: idToPgUUID(dossierID)})
		if err != nil {
			return err
		}
		for _, row := range rows {
			meta := decodeMetadata(row.Metadata)
			source := textVal(row.Source)
			if source == "" && row.MetadataSource == "expense" {
				source = "expense"
			}
			rec := interfaces.TaxPaymentRecord{
				ID: pgUUIDToID(row.ID), TenantID: tenantID, ProfileID: pgUUIDToID(row.TaxAccountID), DossierID: pgUUIDToID(row.DossierID),
				InstallmentID: pgUUIDToIDPtr(row.InstallmentID), GroupID: pgUUIDToIDPtr(row.PaymentGroupID), StatementID: pgUUIDToIDPtr(row.StatementID),
				Source: source, Status: textVal(row.Status), Number: row.PaymentNumber, Amount: row.Amount, Currency: textVal(row.Currency),
				PaidOn: row.PaymentDate.Time.UTC(), PaidBy: row.PaidBy, AccountingPost: meta.AccountingPost, ReceiptNumber: textVal(row.ReceiptNumber),
				ReceiptStatus: textVal(row.ReceiptStatus), TaxYear: int(row.TaxYear), Notes: textVal(row.Notes), ReplacedBy: meta.ReplacedBy,
				CreatedBy: pgUUIDToID(row.CreatedBy), CreatedAt: row.CreatedAt.Time,
				ReceiptID: pgUUIDToIDPtr(row.ReceiptID), ReceiptRecordNumber: textVal(row.ReceiptRecordNumber),
			}
			out = append(out, interfaces.TaxPaymentRecordView{TaxPaymentRecord: rec, InstallmentNumber: int(row.InstallmentNumber.Int32),
				InstallmentDue: utcPtr(tstzToTimePtr(row.InstallmentDueDate)), FiscalYear: int(row.TaxYear)})
		}
		return nil
	})
	return out, err
}

// ListGroup returns the rows of one payment, locked.
func (r *SqlcTaxPaymentRecordRepository) ListGroup(ctx context.Context, tenantID, groupID sharedDomain.ID) ([]*interfaces.TaxPaymentRecord, error) {
	out := []*interfaces.TaxPaymentRecord{}
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		rows, err := q.ListTaxPaymentRecordsByGroup(ctx, taxdb.ListTaxPaymentRecordsByGroupParams{TenantID: idToPgUUID(tenantID), PaymentGroupID: idToPgUUID(groupID)})
		if err != nil {
			return err
		}
		for _, row := range rows {
			meta := decodeMetadata(row.Metadata)
			out = append(out, &interfaces.TaxPaymentRecord{
				ID: pgUUIDToID(row.ID), TenantID: tenantID, ProfileID: pgUUIDToID(row.TaxAccountID), DossierID: pgUUIDToID(row.DossierID),
				InstallmentID: pgUUIDToIDPtr(row.InstallmentID), GroupID: pgUUIDToIDPtr(row.PaymentGroupID), StatementID: pgUUIDToIDPtr(row.StatementID),
				Source: textVal(row.Source), Status: textVal(row.Status), Number: row.PaymentNumber, Amount: row.Amount, Currency: textVal(row.Currency),
				PaidOn: row.PaymentDate.Time.UTC(), PaidBy: row.PaidBy, AccountingPost: meta.AccountingPost, ReceiptNumber: textVal(row.ReceiptNumber),
				ReceiptStatus: textVal(row.ReceiptStatus), TaxYear: int(row.TaxYear), Notes: textVal(row.Notes), ReplacedBy: meta.ReplacedBy,
				CreatedBy: pgUUIDToID(row.CreatedBy), CreatedAt: row.CreatedAt.Time,
			})
		}
		return nil
	})
	return out, err
}

// Cancel cancels the payments and returns the instalments to recompute.
func (r *SqlcTaxPaymentRecordRepository) Cancel(ctx context.Context, tenantID sharedDomain.ID, ids []sharedDomain.ID, by sharedDomain.ID) ([]sharedDomain.ID, error) {
	var out []sharedDomain.ID
	if len(ids) == 0 {
		return out, nil
	}
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		rows, err := q.CancelTaxPaymentRecords(ctx, taxdb.CancelTaxPaymentRecordsParams{UpdatedBy: idToPgUUID(by), TenantID: idToPgUUID(tenantID), Ids: pgUUIDs(ids)})
		if err != nil {
			return err
		}
		for _, id := range rows {
			if id.Valid {
				out = append(out, pgUUIDToID(id))
			}
		}
		return nil
	})
	return out, err
}

// ListInProgress returns the payments in progress a statement wrote for the tax file, locked.
func (r *SqlcTaxPaymentRecordRepository) ListInProgress(ctx context.Context, tenantID, dossierID sharedDomain.ID) ([]*interfaces.TaxPaymentRecord, error) {
	out := []*interfaces.TaxPaymentRecord{}
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		rows, err := q.ListInProgressTaxPayments(ctx, taxdb.ListInProgressTaxPaymentsParams{TenantID: idToPgUUID(tenantID), DossierID: idToPgUUID(dossierID)})
		if err != nil {
			return err
		}
		for _, row := range rows {
			out = append(out, &interfaces.TaxPaymentRecord{ID: pgUUIDToID(row.ID), TenantID: tenantID, DossierID: dossierID, Amount: row.Amount, Currency: textVal(row.Currency)})
		}
		return nil
	})
	return out, err
}

// RecomputeInstallments locks the instalments (id order) and recomputes their paid amount and status.
func (r *SqlcTaxPaymentRecordRepository) RecomputeInstallments(ctx context.Context, tenantID sharedDomain.ID, ids []sharedDomain.ID) error {
	seen := map[sharedDomain.ID]bool{}
	var unique []sharedDomain.ID
	for _, id := range ids {
		if !id.IsZero() && !seen[id] {
			seen[id] = true
			unique = append(unique, id)
		}
	}
	sort.Slice(unique, func(i, j int) bool { return unique[i].String() < unique[j].String() })
	return r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		for _, id := range unique {
			if _, err := q.LockTaxInstallmentForPayment(ctx, taxdb.LockTaxInstallmentForPaymentParams{TenantID: idToPgUUID(tenantID), InstallmentID: idToPgUUID(id)}); err != nil {
				if errors.Is(err, pgx.ErrNoRows) {
					return sharedDomain.NewNotFoundError("TaxInstallment", id.String())
				}
				return fmt.Errorf("lock installment: %w", err)
			}
			if _, err := recomputePaid(ctx, q, tenantID, id); err != nil {
				return err
			}
		}
		return nil
	})
}

// ReplaceOpeningPayments lowers the tax file's opening payments by up to amount (F2). A payment that already
// replaced part of them (same key) replaces nothing more.
func (r *SqlcTaxPaymentRecordRepository) ReplaceOpeningPayments(ctx context.Context, tenantID, dossierID sharedDomain.ID, key string, amount int64) (int64, []sharedDomain.ID, error) {
	var replaced int64
	var touched []sharedDomain.ID
	if amount <= 0 {
		return 0, nil, nil
	}
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		rows, err := q.ListOpeningPaymentsForReplacement(ctx, taxdb.ListOpeningPaymentsForReplacementParams{TenantID: idToPgUUID(tenantID), DossierID: idToPgUUID(dossierID)})
		if err != nil {
			return err
		}
		for _, row := range rows {
			if _, done := decodeMetadata(row.Metadata).ReplacedBy[key]; done {
				return nil // this payment already replaced its part
			}
		}
		left := amount
		for _, row := range rows {
			if left <= 0 {
				break
			}
			if textVal(row.Status) != "completed" || row.Amount <= 0 {
				continue
			}
			take := row.Amount
			if take > left {
				take = left
			}
			if err := q.ReduceOpeningPayment(ctx, taxdb.ReduceOpeningPaymentParams{
				NewAmount: row.Amount - take, Key: key, Replaced: take, TenantID: idToPgUUID(tenantID), ID: row.ID}); err != nil {
				return err
			}
			left -= take
			replaced += take
			if row.InstallmentID.Valid {
				touched = append(touched, pgUUIDToID(row.InstallmentID))
			}
		}
		return nil
	})
	return replaced, touched, err
}

// ListPayableInstalments returns the instalments of the owner's asset still to pay, oldest first.
func (r *SqlcTaxPaymentRecordRepository) ListPayableInstalments(ctx context.Context, tenantID, ownerID, assetID sharedDomain.ID, countryCode string, maxFiscalYear int) ([]interfaces.PayableInstalment, error) {
	out := []interfaces.PayableInstalment{}
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		rows, err := q.ListPayableInstalments(ctx, taxdb.ListPayableInstalmentsParams{
			TenantID: idToPgUUID(tenantID), OwnerID: idToPgUUID(ownerID), AssetID: idToPgUUID(assetID), CountryCode: countryCode, MaxFiscalYear: int32(maxFiscalYear)})
		if err != nil {
			return err
		}
		for _, row := range rows {
			out = append(out, interfaces.PayableInstalment{ID: pgUUIDToID(row.ID), DossierID: pgUUIDToID(row.DossierID), FiscalYear: int(row.FiscalYear),
				Number: int(row.InstallmentNumber), DueDate: row.DueDate.Time.UTC(), Room: row.Room})
		}
		return nil
	})
	return out, err
}

// ListDossiersForCredit returns the tax files a credit of an owner, for a property and a fiscal year, applies to.
func (r *SqlcTaxPaymentRecordRepository) ListDossiersForCredit(ctx context.Context, tenantID, ownerID, propertyID sharedDomain.ID, fiscalYear int) ([]sharedDomain.ID, error) {
	out := []sharedDomain.ID{}
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		rows, err := q.ListDossiersForCredit(ctx, taxdb.ListDossiersForCreditParams{TenantID: idToPgUUID(tenantID), OwnerID: idToPgUUID(ownerID), FiscalYear: int32(fiscalYear), PropertyID: idToPgUUID(propertyID)})
		if err != nil {
			return err
		}
		for _, id := range rows {
			out = append(out, pgUUIDToID(id))
		}
		return nil
	})
	return out, err
}
