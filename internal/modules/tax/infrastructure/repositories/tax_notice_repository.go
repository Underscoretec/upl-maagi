package repositories

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/tax/application/interfaces"
	"maagi/internal/modules/tax/domain"
	taxsqlc "maagi/internal/modules/tax/infrastructure/sqlc"
	taxdb "maagi/internal/modules/tax/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// SqlcTaxNoticeRepository is the sqlc/pgx implementation of interfaces.TaxNoticeRepository.
// tax.tax_notices is FORCE ROW LEVEL SECURITY, so every method runs through
// database.InTenantTx. Amount is a nullable jsonb Money; this repo (un)marshals it inline.
// The id/notice-number reads carry no tenant filter — RLS scopes them, matching the GORM path.
type SqlcTaxNoticeRepository struct {
	pool *pgxpool.Pool
}

// NewSqlcTaxNoticeRepository creates a new sqlc/pgx tax notice repository.
func NewSqlcTaxNoticeRepository(pool *pgxpool.Pool) *SqlcTaxNoticeRepository {
	return &SqlcTaxNoticeRepository{pool: pool}
}

var _ interfaces.TaxNoticeRepository = (*SqlcTaxNoticeRepository)(nil)

// Save inserts a new tax notice.
func (r *SqlcTaxNoticeRepository) Save(ctx context.Context, n *domain.TaxNotice) error {
	return database.InTenantTx(ctx, r.pool, n.TenantID.String(), role(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			amount, err := moneyJSONPtr(n.Amount)
			if err != nil {
				return err
			}
			return taxsqlc.NewQuerier(tx).CreateTaxNotice(ctx, taxdb.CreateTaxNoticeParams{
				ID:               idToPgUUID(n.ID),
				TenantID:         idToPgUUID(n.TenantID),
				TaxAccountID:     idToPgUUID(n.TaxAccountID),
				NoticeNumber:     n.NoticeNumber,
				NoticeType:       pgText(string(n.NoticeType)),
				Status:           string(n.Status),
				IssueDate:        pgTimestamptz(n.IssueDate),
				DueDate:          pgTimestamptzFromPtr(n.DueDate),
				Title:            n.Title,
				Description:      pgText(n.Description),
				Amount:           amount,
				DocumentUrl:      pgText(n.DocumentURL),
				ResponseRequired: n.ResponseRequired,
				ResponseDate:     pgTimestamptzFromPtr(n.ResponseDate),
				IssuedBy:         pgText(n.IssuedBy),
				ProcessedBy:      idPtrToPgUUID(n.ProcessedBy),
				Notes:            pgText(n.Notes),
				CreatedAt:        pgTimestamptz(n.CreatedAt),
				UpdatedAt:        pgTimestamptz(n.UpdatedAt),
				CreatedBy:        idToPgUUID(n.CreatedBy),
				UpdatedBy:        idToPgUUID(n.UpdatedBy),
			})
		})
}

// Update updates an existing tax notice (updated_at bumped to NOW()).
func (r *SqlcTaxNoticeRepository) Update(ctx context.Context, n *domain.TaxNotice) error {
	return database.InTenantTx(ctx, r.pool, n.TenantID.String(), role(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			amount, err := moneyJSONPtr(n.Amount)
			if err != nil {
				return err
			}
			rows, err := taxsqlc.NewQuerier(tx).UpdateTaxNotice(ctx, taxdb.UpdateTaxNoticeParams{
				ID:               idToPgUUID(n.ID),
				TaxAccountID:     idToPgUUID(n.TaxAccountID),
				NoticeNumber:     n.NoticeNumber,
				NoticeType:       pgText(string(n.NoticeType)),
				Status:           string(n.Status),
				IssueDate:        pgTimestamptz(n.IssueDate),
				DueDate:          pgTimestamptzFromPtr(n.DueDate),
				Title:            n.Title,
				Description:      pgText(n.Description),
				Amount:           amount,
				DocumentUrl:      pgText(n.DocumentURL),
				ResponseRequired: n.ResponseRequired,
				ResponseDate:     pgTimestamptzFromPtr(n.ResponseDate),
				IssuedBy:         pgText(n.IssuedBy),
				ProcessedBy:      idPtrToPgUUID(n.ProcessedBy),
				Notes:            pgText(n.Notes),
				UpdatedBy:        idToPgUUID(n.UpdatedBy),
			})
			if err != nil {
				return err
			}
			if rows == 0 {
				return sharedDomain.NewNotFoundError("TaxNotice", n.ID.String())
			}
			return nil
		})
}

// FindByID retrieves a tax notice by ID (RLS-scoped to the ctx tenant).
func (r *SqlcTaxNoticeRepository) FindByID(ctx context.Context, id sharedDomain.ID) (*domain.TaxNotice, error) {
	return r.one(ctx, func(q *taxdb.Queries) (taxdb.TaxTaxNotice, error) {
		return q.GetTaxNoticeByID(ctx, idToPgUUID(id))
	}, id.String())
}

// FindByNoticeNumber finds a notice by its notice number.
func (r *SqlcTaxNoticeRepository) FindByNoticeNumber(ctx context.Context, noticeNumber string) (*domain.TaxNotice, error) {
	return r.one(ctx, func(q *taxdb.Queries) (taxdb.TaxTaxNotice, error) {
		return q.GetTaxNoticeByNoticeNumber(ctx, noticeNumber)
	}, noticeNumber)
}

// Delete deletes a tax notice by ID.
func (r *SqlcTaxNoticeRepository) Delete(ctx context.Context, id sharedDomain.ID) error {
	return database.InTenantTx(ctx, r.pool, database.TenantFromContext(ctx), role(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := taxsqlc.NewQuerier(tx).DeleteTaxNotice(ctx, idToPgUUID(id))
			if err != nil {
				return err
			}
			if rows == 0 {
				return sharedDomain.NewNotFoundError("TaxNotice", id.String())
			}
			return nil
		})
}

// FindByTaxAccountID finds notices by tax account ID.
func (r *SqlcTaxNoticeRepository) FindByTaxAccountID(ctx context.Context, taxAccountID sharedDomain.ID) ([]*domain.TaxNotice, error) {
	return r.many(ctx, database.TenantFromContext(ctx), func(q *taxdb.Queries) ([]taxdb.TaxTaxNotice, error) {
		return q.FindTaxNoticesByTaxAccountID(ctx, idToPgUUID(taxAccountID))
	})
}

// FindByType finds notices by notice type.
func (r *SqlcTaxNoticeRepository) FindByType(ctx context.Context, tenantID sharedDomain.ID, noticeType domain.TaxNoticeType) ([]*domain.TaxNotice, error) {
	return r.many(ctx, tenantID.String(), func(q *taxdb.Queries) ([]taxdb.TaxTaxNotice, error) {
		return q.FindTaxNoticesByType(ctx, taxdb.FindTaxNoticesByTypeParams{
			TenantID: idToPgUUID(tenantID), NoticeType: pgText(string(noticeType)),
		})
	})
}

// FindByStatus finds notices by status.
func (r *SqlcTaxNoticeRepository) FindByStatus(ctx context.Context, tenantID sharedDomain.ID, status domain.NoticeStatus) ([]*domain.TaxNotice, error) {
	return r.many(ctx, tenantID.String(), func(q *taxdb.Queries) ([]taxdb.TaxTaxNotice, error) {
		return q.FindTaxNoticesByStatus(ctx, taxdb.FindTaxNoticesByStatusParams{
			TenantID: idToPgUUID(tenantID), Status: string(status),
		})
	})
}

// FindPendingResponse finds pending notices that require a response.
func (r *SqlcTaxNoticeRepository) FindPendingResponse(ctx context.Context, tenantID sharedDomain.ID) ([]*domain.TaxNotice, error) {
	return r.many(ctx, tenantID.String(), func(q *taxdb.Queries) ([]taxdb.TaxTaxNotice, error) {
		return q.FindPendingResponseTaxNotices(ctx, idToPgUUID(tenantID))
	})
}

// --- shared read helpers ---------------------------------------------------------

func (r *SqlcTaxNoticeRepository) one(ctx context.Context, get func(*taxdb.Queries) (taxdb.TaxTaxNotice, error), notFoundKey string) (*domain.TaxNotice, error) {
	var out *domain.TaxNotice
	err := database.InTenantTx(ctx, r.pool, database.TenantFromContext(ctx), role(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := get(taxsqlc.NewQuerier(tx))
			if err != nil {
				if errors.Is(err, pgx.ErrNoRows) {
					return sharedDomain.NewNotFoundError("TaxNotice", notFoundKey)
				}
				return err
			}
			n, err := taxNoticeToDomain(row)
			if err != nil {
				return err
			}
			out = n
			return nil
		})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (r *SqlcTaxNoticeRepository) many(ctx context.Context, tenantID string, list func(*taxdb.Queries) ([]taxdb.TaxTaxNotice, error)) ([]*domain.TaxNotice, error) {
	var out []*domain.TaxNotice
	err := database.InTenantTx(ctx, r.pool, tenantID, role(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := list(taxsqlc.NewQuerier(tx))
			if err != nil {
				return err
			}
			out = make([]*domain.TaxNotice, 0, len(rows))
			for _, row := range rows {
				n, err := taxNoticeToDomain(row)
				if err != nil {
					return err
				}
				out = append(out, n)
			}
			return nil
		})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// taxNoticeToDomain maps a row to the domain aggregate, reconstructing the nullable jsonb
// Money inline (the equivalent of the GORM Scan hook).
func taxNoticeToDomain(row taxdb.TaxTaxNotice) (*domain.TaxNotice, error) {
	amount, err := moneyFromJSONPtr(row.Amount)
	if err != nil {
		return nil, err
	}
	n := &domain.TaxNotice{
		TaxAccountID:     pgUUIDToID(row.TaxAccountID),
		NoticeNumber:     row.NoticeNumber,
		NoticeType:       domain.TaxNoticeType(textVal(row.NoticeType)),
		Status:           domain.NoticeStatus(row.Status),
		IssueDate:        tstzToTime(row.IssueDate),
		DueDate:          tstzToTimePtr(row.DueDate),
		Title:            row.Title,
		Description:      textVal(row.Description),
		Amount:           amount,
		DocumentURL:      textVal(row.DocumentUrl),
		ResponseRequired: row.ResponseRequired,
		ResponseDate:     tstzToTimePtr(row.ResponseDate),
		IssuedBy:         textVal(row.IssuedBy),
		Notes:            textVal(row.Notes),
	}
	n.ID = pgUUIDToID(row.ID)
	n.TenantID = pgUUIDToID(row.TenantID)
	n.CreatedAt = tstzToTime(row.CreatedAt)
	n.UpdatedAt = tstzToTime(row.UpdatedAt)
	n.CreatedBy = pgUUIDToID(row.CreatedBy)
	n.UpdatedBy = pgUUIDToID(row.UpdatedBy)
	if row.ProcessedBy.Valid {
		pb := pgUUIDToID(row.ProcessedBy)
		n.ProcessedBy = &pb
	}
	return n, nil
}
