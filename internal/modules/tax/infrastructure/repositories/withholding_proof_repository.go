package repositories

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/tax/application/interfaces"
	"maagi/internal/modules/tax/domain"
	taxsqlc "maagi/internal/modules/tax/infrastructure/sqlc"
	taxdb "maagi/internal/modules/tax/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// withholding_proof_repository.go — sqlc/pgx implementation of interfaces.WithholdingProofRepository
// (P1.1 WH-c). Calls run ctx-only via database.InTenantTx.

// SqlcWithholdingProofRepository implements the proof request persistence.
type SqlcWithholdingProofRepository struct {
	pool *pgxpool.Pool
}

// NewSqlcWithholdingProofRepository creates the repository over the RLS-fenced pgx pool.
func NewSqlcWithholdingProofRepository(pool *pgxpool.Pool) *SqlcWithholdingProofRepository {
	return &SqlcWithholdingProofRepository{pool: pool}
}

var _ interfaces.WithholdingProofRepository = (*SqlcWithholdingProofRepository)(nil)

func (r *SqlcWithholdingProofRepository) run(ctx context.Context, tenantID sharedDomain.ID, fn func(q *taxdb.Queries) error) error {
	return database.InTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		return fn(taxsqlc.NewQuerier(tx))
	})
}

func rowToWithholdingProof(row taxdb.TaxWithholdingProof) *domain.WithholdingProof {
	return &domain.WithholdingProof{
		ID: pgUUIDToID(row.ID), TenantID: pgUUIDToID(row.TenantID), LeaseID: pgUUIDToID(row.LeaseID),
		OwnerID: pgUUIDToID(row.OwnerID), RenterID: pgUUIDToIDPtr(row.RenterID), PropertyID: pgUUIDToIDPtr(row.PropertyID),
		DueDate: row.DueDate.Time, PeriodFrom: row.PeriodFrom.Time, PeriodTo: row.PeriodTo.Time,
		Amount: row.Amount, Currency: row.Currency, InvoiceCount: int(row.InvoiceCount),
		Status: domain.WithholdingProofStatus(row.Status), VerifiedAt: tstzToTimePtr(row.VerifiedAt),
		VerifiedBy: pgUUIDToIDPtr(row.VerifiedBy), RequestedAt: tstzToTimePtr(row.RequestedAt), Notes: row.Notes,
		CreatedAt: tstzToTime(row.CreatedAt), UpdatedAt: tstzToTime(row.UpdatedAt),
		Documents: []domain.WithholdingProofDocument{},
	}
}

func rowToWithholdingProofDocument(row taxdb.TaxWithholdingProofDocument) domain.WithholdingProofDocument {
	d := domain.WithholdingProofDocument{
		ID: pgUUIDToID(row.ID), TenantID: pgUUIDToID(row.TenantID), ProofID: pgUUIDToID(row.ProofID),
		ProofCode: row.ProofCode, FileID: pgUUIDToID(row.FileID), Reference: row.Reference,
		DocumentDate: dateToTimePtr(row.DocumentDate), UploadedBy: pgUUIDToID(row.UploadedBy), CreatedAt: tstzToTime(row.CreatedAt),
	}
	if row.Amount.Valid {
		a := row.Amount.Int64
		d.Amount = &a
	}
	return d
}

// attachDocuments loads the documents of the given proof requests.
func attachDocuments(ctx context.Context, q *taxdb.Queries, tenantID sharedDomain.ID, proofs []*domain.WithholdingProof) error {
	if len(proofs) == 0 {
		return nil
	}
	ids := make([]pgtype.UUID, 0, len(proofs))
	byID := map[sharedDomain.ID]*domain.WithholdingProof{}
	for _, p := range proofs {
		ids = append(ids, idToPgUUID(p.ID))
		byID[p.ID] = p
	}
	rows, err := q.ListWithholdingProofDocuments(ctx, taxdb.ListWithholdingProofDocumentsParams{TenantID: idToPgUUID(tenantID), ProofIds: ids})
	if err != nil {
		return err
	}
	for _, row := range rows {
		d := rowToWithholdingProofDocument(row)
		if p := byID[d.ProofID]; p != nil {
			p.Documents = append(p.Documents, d)
		}
	}
	return nil
}

// Upsert creates or refreshes a proof request.
func (r *SqlcWithholdingProofRepository) Upsert(ctx context.Context, p *domain.WithholdingProof) (*domain.WithholdingProof, error) {
	if p.ID.IsZero() {
		p.ID = sharedDomain.NewID()
	}
	var out *domain.WithholdingProof
	err := r.run(ctx, p.TenantID, func(q *taxdb.Queries) error {
		row, err := q.UpsertWithholdingProof(ctx, taxdb.UpsertWithholdingProofParams{
			ID: idToPgUUID(p.ID), TenantID: idToPgUUID(p.TenantID), LeaseID: idToPgUUID(p.LeaseID), OwnerID: idToPgUUID(p.OwnerID),
			RenterID: idPtrToPgUUID(p.RenterID), PropertyID: idPtrToPgUUID(p.PropertyID), DueDate: pgDate(p.DueDate),
			PeriodFrom: pgDate(p.PeriodFrom), PeriodTo: pgDate(p.PeriodTo), Amount: p.Amount, Currency: p.Currency,
			InvoiceCount: int32(p.InvoiceCount),
		})
		if err != nil {
			return err
		}
		out = rowToWithholdingProof(row)
		return attachDocuments(ctx, q, p.TenantID, []*domain.WithholdingProof{out})
	})
	return out, err
}

// Get returns one proof request with its documents.
func (r *SqlcWithholdingProofRepository) Get(ctx context.Context, tenantID, id sharedDomain.ID) (*domain.WithholdingProof, error) {
	var out *domain.WithholdingProof
	err := r.run(ctx, tenantID, func(q *taxdb.Queries) error {
		row, err := q.GetWithholdingProof(ctx, taxdb.GetWithholdingProofParams{ID: idToPgUUID(id), TenantID: idToPgUUID(tenantID)})
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.NewFiscalError(domain.ErrCodeWithholdingProofNotFound, "withholding proof not found")
		}
		if err != nil {
			return err
		}
		out = rowToWithholdingProof(row)
		return attachDocuments(ctx, q, tenantID, []*domain.WithholdingProof{out})
	})
	return out, err
}

// List returns a page of proof requests, by due date, with their documents, and the total.
func (r *SqlcWithholdingProofRepository) List(ctx context.Context, tenantID sharedDomain.ID, f interfaces.WithholdingProofFilter) ([]*domain.WithholdingProof, int64, error) {
	limit := f.Limit
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	status := pgtype.Text{String: f.Status, Valid: f.Status != ""}
	due := pgDateFromPtr(f.DueBefore)
	var out []*domain.WithholdingProof
	var total int64
	err := r.run(ctx, tenantID, func(q *taxdb.Queries) error {
		rows, err := q.ListWithholdingProofs(ctx, taxdb.ListWithholdingProofsParams{
			TenantID: idToPgUUID(tenantID), Limit: int32(limit), Offset: int32(f.Offset),
			Status: status, LeaseID: idPtrToPgUUID(f.LeaseID), OwnerID: idPtrToPgUUID(f.OwnerID), DueBefore: due,
		})
		if err != nil {
			return err
		}
		out = make([]*domain.WithholdingProof, 0, len(rows))
		for _, row := range rows {
			out = append(out, rowToWithholdingProof(row))
		}
		total, err = q.CountWithholdingProofs(ctx, taxdb.CountWithholdingProofsParams{
			TenantID: idToPgUUID(tenantID), Status: status, LeaseID: idPtrToPgUUID(f.LeaseID), OwnerID: idPtrToPgUUID(f.OwnerID), DueBefore: due,
		})
		if err != nil {
			return err
		}
		return attachDocuments(ctx, q, tenantID, out)
	})
	return out, total, err
}

// UpdateStatus stores the status, verification and request of a proof request.
func (r *SqlcWithholdingProofRepository) UpdateStatus(ctx context.Context, p *domain.WithholdingProof) error {
	return r.run(ctx, p.TenantID, func(q *taxdb.Queries) error {
		return q.UpdateWithholdingProofStatus(ctx, taxdb.UpdateWithholdingProofStatusParams{
			ID: idToPgUUID(p.ID), TenantID: idToPgUUID(p.TenantID), Status: string(p.Status),
			VerifiedAt: pgTimestamptzFromPtr(p.VerifiedAt), VerifiedBy: idPtrToPgUUID(p.VerifiedBy),
			RequestedAt: pgTimestamptzFromPtr(p.RequestedAt),
		})
	})
}

// AddDocument attaches a document to a proof request.
func (r *SqlcWithholdingProofRepository) AddDocument(ctx context.Context, d *domain.WithholdingProofDocument) error {
	if d.ID.IsZero() {
		d.ID = sharedDomain.NewID()
	}
	amount := pgtype.Int8{}
	if d.Amount != nil {
		amount = pgtype.Int8{Int64: *d.Amount, Valid: true}
	}
	return r.run(ctx, d.TenantID, func(q *taxdb.Queries) error {
		return q.CreateWithholdingProofDocument(ctx, taxdb.CreateWithholdingProofDocumentParams{
			ID: idToPgUUID(d.ID), TenantID: idToPgUUID(d.TenantID), ProofID: idToPgUUID(d.ProofID), ProofCode: d.ProofCode,
			FileID: idToPgUUID(d.FileID), Reference: d.Reference, Amount: amount, DocumentDate: pgDateFromPtr(d.DocumentDate),
			UploadedBy: idToPgUUID(d.UploadedBy), CreatedAt: pgTimestamptz(d.CreatedAt),
		})
	})
}

// RemoveDocument detaches a document; false when it was not on the proof request.
func (r *SqlcWithholdingProofRepository) RemoveDocument(ctx context.Context, tenantID, proofID, documentID sharedDomain.ID) (bool, error) {
	var n int64
	err := r.run(ctx, tenantID, func(q *taxdb.Queries) error {
		var err error
		n, err = q.DeleteWithholdingProofDocument(ctx, taxdb.DeleteWithholdingProofDocumentParams{
			ID: idToPgUUID(documentID), ProofID: idToPgUUID(proofID), TenantID: idToPgUUID(tenantID),
		})
		return err
	})
	return n > 0, err
}

// DeleteStale removes the expected proof requests without documents that are not in keep.
func (r *SqlcWithholdingProofRepository) DeleteStale(ctx context.Context, tenantID sharedDomain.ID, keep []sharedDomain.ID) (int64, error) {
	ids := make([]pgtype.UUID, 0, len(keep))
	for _, id := range keep {
		ids = append(ids, idToPgUUID(id))
	}
	var n int64
	err := r.run(ctx, tenantID, func(q *taxdb.Queries) error {
		var err error
		n, err = q.DeleteStaleWithholdingProofs(ctx, taxdb.DeleteStaleWithholdingProofsParams{TenantID: idToPgUUID(tenantID), KeptIds: ids})
		return err
	})
	return n, err
}

// RecordRequest logs one message of an official request.
func (r *SqlcWithholdingProofRepository) RecordRequest(ctx context.Context, req *domain.WithholdingProofRequest) error {
	if req.ID.IsZero() {
		req.ID = sharedDomain.NewID()
	}
	status := "sent"
	if req.Failed {
		status = "failed"
	}
	return r.run(ctx, req.TenantID, func(q *taxdb.Queries) error {
		return q.RecordWithholdingProofRequest(ctx, taxdb.RecordWithholdingProofRequestParams{
			ID: idToPgUUID(req.ID), TenantID: idToPgUUID(req.TenantID), ProofID: idToPgUUID(req.ProofID), Channel: req.Channel,
			SentTo: req.SentTo, Text: req.Text, Status: status, Error: req.Error, Manual: req.Manual, SentBy: idPtrToPgUUID(req.SentBy),
		})
	})
}

// ListRequests returns the messages of a proof request's official requests, oldest first.
func (r *SqlcWithholdingProofRepository) ListRequests(ctx context.Context, tenantID, proofID sharedDomain.ID) ([]domain.WithholdingProofRequest, error) {
	var out []domain.WithholdingProofRequest
	err := r.run(ctx, tenantID, func(q *taxdb.Queries) error {
		rows, err := q.ListWithholdingProofRequests(ctx, taxdb.ListWithholdingProofRequestsParams{TenantID: idToPgUUID(tenantID), ProofID: idToPgUUID(proofID)})
		for _, row := range rows {
			out = append(out, domain.WithholdingProofRequest{
				ID: pgUUIDToID(row.ID), TenantID: pgUUIDToID(row.TenantID), ProofID: pgUUIDToID(row.ProofID), Channel: row.Channel,
				SentTo: row.SentTo, Text: row.Text, Failed: row.Status == "failed", Error: row.Error, Manual: row.Manual,
				SentBy: pgUUIDToIDPtr(row.SentBy), CreatedAt: tstzToTime(row.CreatedAt),
			})
		}
		return err
	})
	return out, err
}
