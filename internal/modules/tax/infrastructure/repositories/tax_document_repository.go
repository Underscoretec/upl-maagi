package repositories

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/tax/application/interfaces"
	"maagi/internal/modules/tax/domain"
	taxsqlc "maagi/internal/modules/tax/infrastructure/sqlc"
	taxdb "maagi/internal/modules/tax/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// tax_document_repository.go — a taxpayer's documents, document requests and certificates (property tax redesign
// P0.5b), under the agency's row-level security.

// SqlcTaxDocumentRepository implements interfaces.TaxDocumentRepository.
type SqlcTaxDocumentRepository struct{ pool *pgxpool.Pool }

// NewSqlcTaxDocumentRepository builds the repository.
func NewSqlcTaxDocumentRepository(pool *pgxpool.Pool) *SqlcTaxDocumentRepository {
	return &SqlcTaxDocumentRepository{pool: pool}
}

var _ interfaces.TaxDocumentRepository = (*SqlcTaxDocumentRepository)(nil)

func (r *SqlcTaxDocumentRepository) inTx(ctx context.Context, tenantID sharedDomain.ID, fn func(ctx context.Context, q *taxdb.Queries) error) error {
	return database.InTenantTx(ctx, r.pool, tenantID.String(), role(ctx), func(ctx context.Context, tx pgx.Tx) error {
		return fn(ctx, taxsqlc.NewQuerier(tx))
	})
}

func itemFrom(row taxdb.TaxTaxDocumentItem) domain.DocumentItem {
	return domain.DocumentItem{ID: pgUUIDToID(row.ID), TenantID: pgUUIDToID(row.TenantID), TaxpayerProfileID: pgUUIDToID(row.TaxpayerProfileID),
		OwnerID: pgUUIDToID(row.OwnerID), Key: row.DocumentKey, Kind: row.Kind, FiscalYear: int(row.FiscalYear), DossierID: pgUUIDToIDPtr(row.DossierID),
		AccountingPost: row.AccountingPost, Status: row.Status, RequestedFrom: textVal(row.RequestedFrom), RequestID: pgUUIDToIDPtr(row.RequestID),
		Reason: row.Reason, FileID: pgUUIDToIDPtr(row.FileID), OwnerNote: row.OwnerNote, ReceivedAt: tstzToTimePtr(row.ReceivedAt),
		By: pgUUIDToID(row.UpdatedBy), At: row.UpdatedAt.Time.UTC()}
}

func certificateFrom(row taxdb.TaxTaxCertificate) domain.TaxCertificate {
	return domain.TaxCertificate{ID: pgUUIDToID(row.ID), TenantID: pgUUIDToID(row.TenantID), TaxpayerProfileID: pgUUIDToID(row.TaxpayerProfileID),
		OwnerID: pgUUIDToID(row.OwnerID), Kind: row.Kind, FiscalYear: int(row.FiscalYear), IssuedOn: dateToTimePtr(row.IssuedOn),
		IssuingOffice: row.IssuingOffice, ValidUntil: dateToTimePtr(row.ValidUntil), FileID: pgUUIDToIDPtr(row.FileID), Notes: row.Notes,
		CreatedBy: pgUUIDToID(row.CreatedBy), CreatedAt: row.CreatedAt.Time.UTC(), UpdatedAt: row.UpdatedAt.Time.UTC()}
}

// TaxpayerDocumentFacts returns everything a taxpayer's documents are read from, nil when the profile does not exist.
func (r *SqlcTaxDocumentRepository) TaxpayerDocumentFacts(ctx context.Context, tenantID, profileID sharedDomain.ID) (*interfaces.TaxpayerDocumentFacts, error) {
	var out *interfaces.TaxpayerDocumentFacts
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		tid, pid := idToPgUUID(tenantID), idToPgUUID(profileID)
		h, err := q.GetTaxpayerDocumentHeader(ctx, taxdb.GetTaxpayerDocumentHeaderParams{TenantID: tid, ID: pid})
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		f := &interfaces.TaxpayerDocumentFacts{ProfileID: profileID, OwnerID: pgUUIDToID(h.OwnerID), CountryCode: h.CountryCode,
			AccountingPost: h.AccountingPost, OwnerName: h.OwnerName, OwnerSalutation: h.OwnerSalutation, OwnerCode: h.OwnerCode, UnpaidDue: h.UnpaidDue, FirstYear: int(h.FirstYear)}
		dossiers, err := q.ListTaxpayerDossierDocuments(ctx, taxdb.ListTaxpayerDossierDocumentsParams{TenantID: tid, ProfileID: pid})
		if err != nil {
			return err
		}
		for _, d := range dossiers {
			f.Dossiers = append(f.Dossiers, interfaces.DossierDocumentFact{DossierID: pgUUIDToID(d.ID), FiscalYear: int(d.FiscalYear),
				AssetLabel: d.AssetLabel, AssetReference: d.AssetAuthorityReference, Properties: d.Properties, NoticeID: pgUUIDToIDPtr(d.NoticeID), ArticleNumber: d.ArticleNumber,
				NoticeFile: d.NoticeFile, AccountingPost: d.AccountingPost})
		}
		receipts, err := q.ListTaxpayerPaymentReceipts(ctx, taxdb.ListTaxpayerPaymentReceiptsParams{TenantID: tid, ProfileID: pid})
		if err != nil {
			return err
		}
		for _, rc := range receipts {
			fact := interfaces.ReceiptDocumentFact{PaymentKind: rc.PaymentKind, PaymentKey: pgUUIDToID(rc.PaymentKey), PaidOn: dateToTimePtr(rc.PaidOn),
				Amount: rc.Amount, Currency: rc.Currency, FiscalYear: int(rc.FiscalYear), AccountingPost: rc.AccountingPost, Held: rc.Held}
			if id, err := sharedDomain.ParseID(rc.ReceiptID); err == nil {
				fact.ReceiptID = &id
			}
			f.Receipts = append(f.Receipts, fact)
		}
		statements, err := q.ListTaxpayerRecordedStatements(ctx, taxdb.ListTaxpayerRecordedStatementsParams{TenantID: tid, ProfileID: pid})
		if err != nil {
			return err
		}
		for _, s := range statements {
			f.Statements = append(f.Statements, interfaces.StatementDocumentFact{ID: pgUUIDToID(s.ID), StatementAt: s.StatementAt.Time.UTC(), HasFile: s.FileID.Valid})
		}
		certs, err := q.ListTaxCertificates(ctx, taxdb.ListTaxCertificatesParams{TenantID: tid, ProfileID: pid})
		if err != nil {
			return err
		}
		for _, c := range certs {
			f.Certificates = append(f.Certificates, certificateFrom(c))
		}
		items, err := q.ListTaxpayerDocumentItems(ctx, taxdb.ListTaxpayerDocumentItemsParams{TenantID: tid, ProfileID: pid})
		if err != nil {
			return err
		}
		for _, it := range items {
			f.Items = append(f.Items, itemFrom(it))
		}
		out = f
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("read taxpayer documents: %w", err)
	}
	return out, nil
}

// UpsertItems stores what the agency did about each document (one row per taxpayer and document).
func (r *SqlcTaxDocumentRepository) UpsertItems(ctx context.Context, items []domain.DocumentItem) error {
	if len(items) == 0 {
		return nil
	}
	return r.inTx(ctx, items[0].TenantID, func(ctx context.Context, q *taxdb.Queries) error {
		for _, it := range items {
			if err := q.UpsertTaxDocumentItem(ctx, taxdb.UpsertTaxDocumentItemParams{
				ID: idToPgUUID(it.ID), TenantID: idToPgUUID(it.TenantID), TaxpayerProfileID: idToPgUUID(it.TaxpayerProfileID),
				OwnerID: idToPgUUID(it.OwnerID), DocumentKey: it.Key, Kind: it.Kind, FiscalYear: int32(it.FiscalYear),
				DossierID: idPtrToPgUUID(it.DossierID), AccountingPost: it.AccountingPost, Status: it.Status,
				RequestedFrom: optText(it.RequestedFrom), RequestID: idPtrToPgUUID(it.RequestID), Reason: it.Reason,
				FileID: idPtrToPgUUID(it.FileID), By: idToPgUUID(it.By), At: pgTimestamptz(it.At),
			}); err != nil {
				return fmt.Errorf("save document item: %w", err)
			}
		}
		return nil
	})
}

// DeleteItem forgets what the agency recorded about a document.
func (r *SqlcTaxDocumentRepository) DeleteItem(ctx context.Context, tenantID, profileID sharedDomain.ID, key string) error {
	return r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		_, err := q.DeleteTaxDocumentItem(ctx, taxdb.DeleteTaxDocumentItemParams{TenantID: idToPgUUID(tenantID), ProfileID: idToPgUUID(profileID), DocumentKey: key})
		return err
	})
}

// InsertRequest stores a request to the owner or the tax office.
func (r *SqlcTaxDocumentRepository) InsertRequest(ctx context.Context, req interfaces.DocumentRequest) error {
	return r.inTx(ctx, req.TenantID, func(ctx context.Context, q *taxdb.Queries) error {
		return q.InsertTaxDocumentRequest(ctx, taxdb.InsertTaxDocumentRequestParams{ID: idToPgUUID(req.ID), TenantID: idToPgUUID(req.TenantID),
			TaxpayerProfileID: idToPgUUID(req.TaxpayerProfileID), OwnerID: idToPgUUID(req.OwnerID), RequestedFrom: req.RequestedFrom,
			Note: req.Note, SentAt: pgTimestamptzFromPtr(req.SentAt), CreatedBy: idToPgUUID(req.CreatedBy), CreatedAt: pgTimestamptz(req.CreatedAt)})
	})
}

// OfficeItems returns the documents requested at the tax office, across taxpayers.
func (r *SqlcTaxDocumentRepository) OfficeItems(ctx context.Context, tenantID sharedDomain.ID) ([]interfaces.OfficeDocumentItem, error) {
	out := []interfaces.OfficeDocumentItem{}
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		rows, err := q.ListOfficeDocumentItems(ctx, idToPgUUID(tenantID))
		if err != nil {
			return err
		}
		for _, row := range rows {
			out = append(out, interfaces.OfficeDocumentItem{DocumentItem: domain.DocumentItem{ID: pgUUIDToID(row.ID), TenantID: tenantID,
				TaxpayerProfileID: pgUUIDToID(row.TaxpayerProfileID), OwnerID: pgUUIDToID(row.OwnerID), Key: row.DocumentKey, Kind: row.Kind,
				FiscalYear: int(row.FiscalYear), DossierID: pgUUIDToIDPtr(row.DossierID), AccountingPost: row.AccountingPost,
				Status: domain.DocumentRequested, RequestedFrom: domain.RequestedFromTaxOffice}, OwnerName: row.OwnerName, OwnerSalutation: row.OwnerSalutation, CreatedAt: row.CreatedAt.Time.UTC()})
		}
		return nil
	})
	return out, err
}

// TaxpayersMissingYearStatement returns the taxpayers with a tax file in the year and no statement recorded in it, nor
// one asked for or marked not available.
func (r *SqlcTaxDocumentRepository) TaxpayersMissingYearStatement(ctx context.Context, tenantID sharedDomain.ID, year int) ([]interfaces.TaxpayerWithoutAccountNumber, error) {
	out := []interfaces.TaxpayerWithoutAccountNumber{}
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		rows, err := q.ListTaxpayersMissingYearStatement(ctx, taxdb.ListTaxpayersMissingYearStatementParams{TenantID: idToPgUUID(tenantID), FiscalYear: int32(year)})
		if err != nil {
			return err
		}
		for _, row := range rows {
			out = append(out, interfaces.TaxpayerWithoutAccountNumber{TaxpayerProfileID: pgUUIDToID(row.ID), OwnerID: pgUUIDToID(row.OwnerID),
				OwnerName: row.OwnerName, OwnerSalutation: row.OwnerSalutation, OwnerCode: row.OwnerCode})
		}
		return nil
	})
	return out, err
}

// GetCertificate returns a certificate, nil when not found.
func (r *SqlcTaxDocumentRepository) GetCertificate(ctx context.Context, tenantID, id sharedDomain.ID) (*domain.TaxCertificate, error) {
	var out *domain.TaxCertificate
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		row, err := q.GetTaxCertificate(ctx, taxdb.GetTaxCertificateParams{TenantID: idToPgUUID(tenantID), ID: idToPgUUID(id)})
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		c := certificateFrom(row)
		out = &c
		return nil
	})
	return out, err
}

// InsertCertificate stores a certificate.
func (r *SqlcTaxDocumentRepository) InsertCertificate(ctx context.Context, c *domain.TaxCertificate) error {
	return r.inTx(ctx, c.TenantID, func(ctx context.Context, q *taxdb.Queries) error {
		return q.InsertTaxCertificate(ctx, taxdb.InsertTaxCertificateParams{ID: idToPgUUID(c.ID), TenantID: idToPgUUID(c.TenantID),
			TaxpayerProfileID: idToPgUUID(c.TaxpayerProfileID), OwnerID: idToPgUUID(c.OwnerID), Kind: c.Kind, FiscalYear: int32(c.FiscalYear),
			IssuedOn: pgDateFromPtr(c.IssuedOn), IssuingOffice: c.IssuingOffice, ValidUntil: pgDateFromPtr(c.ValidUntil), FileID: idPtrToPgUUID(c.FileID),
			Notes: c.Notes, CreatedBy: idToPgUUID(c.CreatedBy), CreatedAt: pgTimestamptz(c.CreatedAt)})
	})
}

// UpdateCertificate stores a certificate's changes (tax.certificate.not_found when it is gone).
func (r *SqlcTaxDocumentRepository) UpdateCertificate(ctx context.Context, c *domain.TaxCertificate) error {
	return r.inTx(ctx, c.TenantID, func(ctx context.Context, q *taxdb.Queries) error {
		n, err := q.UpdateTaxCertificate(ctx, taxdb.UpdateTaxCertificateParams{Kind: c.Kind, FiscalYear: int32(c.FiscalYear), IssuedOn: pgDateFromPtr(c.IssuedOn),
			IssuingOffice: c.IssuingOffice, ValidUntil: pgDateFromPtr(c.ValidUntil), FileID: idPtrToPgUUID(c.FileID), Notes: c.Notes,
			UpdatedAt: pgTimestamptz(c.UpdatedAt), TenantID: idToPgUUID(c.TenantID), ID: idToPgUUID(c.ID)})
		if err != nil {
			return err
		}
		if n == 0 {
			return domain.NewFiscalError(domain.ErrCodeCertificateNotFound, "certificate not found")
		}
		return nil
	})
}

// DeleteCertificate removes a certificate (tax.certificate.not_found when it is gone).
func (r *SqlcTaxDocumentRepository) DeleteCertificate(ctx context.Context, tenantID, id sharedDomain.ID) error {
	return r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		n, err := q.DeleteTaxCertificate(ctx, taxdb.DeleteTaxCertificateParams{TenantID: idToPgUUID(tenantID), ID: idToPgUUID(id)})
		if err != nil {
			return err
		}
		if n == 0 {
			return domain.NewFiscalError(domain.ErrCodeCertificateNotFound, "certificate not found")
		}
		return nil
	})
}

// OwnerItems returns the documents asked of owners, not answered (requested) or answered with a file (received).
func (r *SqlcTaxDocumentRepository) OwnerItems(ctx context.Context, tenantID sharedDomain.ID) ([]interfaces.OfficeDocumentItem, error) {
	out := []interfaces.OfficeDocumentItem{}
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		rows, err := q.ListOwnerDocumentItems(ctx, idToPgUUID(tenantID))
		if err != nil {
			return err
		}
		for _, row := range rows {
			it := itemFrom(taxdb.TaxTaxDocumentItem{ID: row.ID, TenantID: row.TenantID, TaxpayerProfileID: row.TaxpayerProfileID, OwnerID: row.OwnerID,
				DocumentKey: row.DocumentKey, Kind: row.Kind, FiscalYear: row.FiscalYear, DossierID: row.DossierID, AccountingPost: row.AccountingPost,
				Status: row.Status, RequestedFrom: row.RequestedFrom, RequestID: row.RequestID, Reason: row.Reason, FileID: row.FileID,
				UpdatedBy: row.UpdatedBy, UpdatedAt: row.UpdatedAt, OwnerNote: row.OwnerNote, ReceivedAt: row.ReceivedAt})
			out = append(out, interfaces.OfficeDocumentItem{DocumentItem: it, OwnerName: row.OwnerName, OwnerSalutation: row.OwnerSalutation, CreatedAt: row.CreatedAt.Time.UTC()})
		}
		return nil
	})
	return out, err
}

// SetOwnerAnswer stores the owner's answer to a document asked of them.
func (r *SqlcTaxDocumentRepository) SetOwnerAnswer(ctx context.Context, tenantID, profileID, ownerID sharedDomain.ID, key, status string, fileID *sharedDomain.ID,
	note string, at time.Time) (bool, error) {
	var n int64
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		var err error
		n, err = q.SetTaxDocumentOwnerAnswer(ctx, taxdb.SetTaxDocumentOwnerAnswerParams{Status: status, FileID: idPtrToPgUUID(fileID), OwnerNote: note,
			ReceivedAt: pgTimestamptz(at), TenantID: idToPgUUID(tenantID), ProfileID: idToPgUUID(profileID), DocumentKey: key, OwnerID: idToPgUUID(ownerID)})
		return err
	})
	return n > 0, err
}

// OwnerRequestsToRemind returns the requests to owners sent before cutoff, not reminded, with documents unanswered.
func (r *SqlcTaxDocumentRepository) OwnerRequestsToRemind(ctx context.Context, tenantID sharedDomain.ID, cutoff time.Time) ([]interfaces.DocumentRequest, error) {
	out := []interfaces.DocumentRequest{}
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		rows, err := q.ListOwnerRequestsToRemind(ctx, taxdb.ListOwnerRequestsToRemindParams{TenantID: idToPgUUID(tenantID), Cutoff: pgTimestamptz(cutoff)})
		if err != nil {
			return err
		}
		for _, row := range rows {
			out = append(out, interfaces.DocumentRequest{ID: pgUUIDToID(row.ID), TenantID: tenantID, TaxpayerProfileID: pgUUIDToID(row.TaxpayerProfileID),
				OwnerID: pgUUIDToID(row.OwnerID), RequestedFrom: domain.RequestedFromOwner, SentAt: tstzToTimePtr(row.SentAt)})
		}
		return nil
	})
	return out, err
}

// RequestItems returns the documents of one request.
func (r *SqlcTaxDocumentRepository) RequestItems(ctx context.Context, tenantID, requestID sharedDomain.ID) ([]domain.DocumentItem, error) {
	out := []domain.DocumentItem{}
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		rows, err := q.ListRequestItems(ctx, taxdb.ListRequestItemsParams{TenantID: idToPgUUID(tenantID), RequestID: idToPgUUID(requestID)})
		if err != nil {
			return err
		}
		for _, row := range rows {
			out = append(out, itemFrom(row))
		}
		return nil
	})
	return out, err
}

// SetRequestReminded records that the owner was reminded.
func (r *SqlcTaxDocumentRepository) SetRequestReminded(ctx context.Context, tenantID, requestID sharedDomain.ID, at time.Time) error {
	return r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		return q.SetTaxDocumentRequestReminded(ctx, taxdb.SetTaxDocumentRequestRemindedParams{RemindedAt: pgTimestamptz(at), TenantID: idToPgUUID(tenantID),
			ID: idToPgUUID(requestID)})
	})
}

// OwnerProfiles returns an owner's taxpayer profiles.
func (r *SqlcTaxDocumentRepository) OwnerProfiles(ctx context.Context, tenantID, ownerID sharedDomain.ID) ([]sharedDomain.ID, error) {
	out := []sharedDomain.ID{}
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		rows, err := q.ListOwnerTaxpayerProfiles(ctx, taxdb.ListOwnerTaxpayerProfilesParams{TenantID: idToPgUUID(tenantID), OwnerID: idToPgUUID(ownerID)})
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

// GetRequest returns a request, nil when not found.
func (r *SqlcTaxDocumentRepository) GetRequest(ctx context.Context, tenantID, requestID sharedDomain.ID) (*interfaces.DocumentRequest, error) {
	var out *interfaces.DocumentRequest
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		row, err := q.GetTaxDocumentRequest(ctx, taxdb.GetTaxDocumentRequestParams{TenantID: idToPgUUID(tenantID), ID: idToPgUUID(requestID)})
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		out = &interfaces.DocumentRequest{ID: pgUUIDToID(row.ID), TenantID: tenantID, TaxpayerProfileID: pgUUIDToID(row.TaxpayerProfileID),
			OwnerID: pgUUIDToID(row.OwnerID), RequestedFrom: row.RequestedFrom, Note: row.Note, SentAt: tstzToTimePtr(row.SentAt),
			CreatedAt: row.CreatedAt.Time.UTC()}
		return nil
	})
	return out, err
}

// HeldFile returns the stored file of a held document, nil when it has none.
func (r *SqlcTaxDocumentRepository) HeldFile(ctx context.Context, tenantID, profileID sharedDomain.ID, kind string, recordID sharedDomain.ID) (*sharedDomain.ID, error) {
	var out *sharedDomain.ID
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		raw, err := q.GetHeldDocumentFile(ctx, taxdb.GetHeldDocumentFileParams{Kind: kind, TenantID: idToPgUUID(tenantID), ID: idToPgUUID(recordID),
			ProfileID: idToPgUUID(profileID)})
		if err != nil {
			return err
		}
		if id, perr := sharedDomain.ParseID(raw); perr == nil && !id.IsEmpty() {
			out = &id
		}
		return nil
	})
	return out, err
}
