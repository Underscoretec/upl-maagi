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

// tax_authorization_repository.go — the owners' tax authorizations (property tax redesign P0.5b2), under the agency's
// row-level security.

// SqlcTaxAuthorizationRepository implements interfaces.TaxAuthorizationRepository.
type SqlcTaxAuthorizationRepository struct{ pool *pgxpool.Pool }

// NewSqlcTaxAuthorizationRepository builds the repository.
func NewSqlcTaxAuthorizationRepository(pool *pgxpool.Pool) *SqlcTaxAuthorizationRepository {
	return &SqlcTaxAuthorizationRepository{pool: pool}
}

var _ interfaces.TaxAuthorizationRepository = (*SqlcTaxAuthorizationRepository)(nil)

func (r *SqlcTaxAuthorizationRepository) inTx(ctx context.Context, tenantID sharedDomain.ID, fn func(ctx context.Context, q *taxdb.Queries) error) error {
	return database.InTenantTx(ctx, r.pool, tenantID.String(), role(ctx), func(ctx context.Context, tx pgx.Tx) error {
		return fn(ctx, taxsqlc.NewQuerier(tx))
	})
}

func authorizationFrom(row taxdb.TaxTaxAuthorization) domain.TaxAuthorization {
	a := domain.TaxAuthorization{ID: pgUUIDToID(row.ID), TenantID: pgUUIDToID(row.TenantID), TaxpayerProfileID: pgUUIDToID(row.TaxpayerProfileID),
		OwnerID: pgUUIDToID(row.OwnerID), Kinds: row.Kinds, Source: row.Source, Status: row.Status, EngagementID: pgUUIDToIDPtr(row.EngagementID),
		ContractSignedOn: dateToTimePtr(row.ContractSignedOn), ValidTo: dateToTimePtr(row.ValidTo), FileID: pgUUIDToIDPtr(row.FileID),
		ApprovedAt: tstzToTimePtr(row.ApprovedAt), ApprovedBy: pgUUIDToIDPtr(row.ApprovedBy), ApprovedFrom: row.ApprovedFrom,
		RevokedAt: tstzToTimePtr(row.RevokedAt), RevokedBy: pgUUIDToIDPtr(row.RevokedBy), CreatedBy: pgUUIDToID(row.CreatedBy),
		CreatedAt: row.CreatedAt.Time.UTC(), UpdatedAt: row.UpdatedAt.Time.UTC()}
	if from := dateToTimePtr(row.ValidFrom); from != nil {
		a.ValidFrom = *from
	}
	if a.Kinds == nil {
		a.Kinds = []string{}
	}
	return a
}

// Insert stores an authorization (tax.authorization.exists when the taxpayer already has a live one).
func (r *SqlcTaxAuthorizationRepository) Insert(ctx context.Context, a *domain.TaxAuthorization) error {
	err := r.inTx(ctx, a.TenantID, func(ctx context.Context, q *taxdb.Queries) error {
		return q.InsertTaxAuthorization(ctx, taxdb.InsertTaxAuthorizationParams{ID: idToPgUUID(a.ID), TenantID: idToPgUUID(a.TenantID),
			TaxpayerProfileID: idToPgUUID(a.TaxpayerProfileID), OwnerID: idToPgUUID(a.OwnerID), Kinds: a.Kinds, Source: a.Source, Status: a.Status,
			EngagementID: idPtrToPgUUID(a.EngagementID), ContractSignedOn: pgDateFromPtr(a.ContractSignedOn), ValidFrom: pgDateFromPtr(&a.ValidFrom),
			ValidTo: pgDateFromPtr(a.ValidTo), FileID: idPtrToPgUUID(a.FileID), ApprovedAt: pgTimestamptzFromPtr(a.ApprovedAt),
			ApprovedBy: idPtrToPgUUID(a.ApprovedBy), ApprovedFrom: a.ApprovedFrom, CreatedBy: idToPgUUID(a.CreatedBy), CreatedAt: pgTimestamptz(a.CreatedAt)})
	})
	if database.IsUniqueViolation(err, "tax_authorizations_one_live") {
		return domain.NewFiscalError(domain.ErrCodeAuthorizationExists, "the taxpayer already has an authorization")
	}
	if err != nil {
		return fmt.Errorf("save tax authorization: %w", err)
	}
	return nil
}

// Get returns an authorization, nil when not found.
func (r *SqlcTaxAuthorizationRepository) Get(ctx context.Context, tenantID, id sharedDomain.ID) (*domain.TaxAuthorization, error) {
	var out *domain.TaxAuthorization
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		row, err := q.GetTaxAuthorization(ctx, taxdb.GetTaxAuthorizationParams{TenantID: idToPgUUID(tenantID), ID: idToPgUUID(id)})
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		a := authorizationFrom(row)
		out = &a
		return nil
	})
	return out, err
}

// Live returns the taxpayer's proposed or approved authorization, nil when none.
func (r *SqlcTaxAuthorizationRepository) Live(ctx context.Context, tenantID, profileID sharedDomain.ID) (*domain.TaxAuthorization, error) {
	var out *domain.TaxAuthorization
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		row, err := q.GetLiveTaxAuthorization(ctx, taxdb.GetLiveTaxAuthorizationParams{TenantID: idToPgUUID(tenantID), ProfileID: idToPgUUID(profileID)})
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		a := authorizationFrom(row)
		out = &a
		return nil
	})
	return out, err
}

// List returns the agency's authorizations, optionally of one taxpayer or one owner, newest first.
func (r *SqlcTaxAuthorizationRepository) List(ctx context.Context, tenantID sharedDomain.ID, profileID, ownerID *sharedDomain.ID) ([]domain.TaxAuthorization, error) {
	out := []domain.TaxAuthorization{}
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		rows, err := q.ListTaxAuthorizations(ctx, taxdb.ListTaxAuthorizationsParams{TenantID: idToPgUUID(tenantID), ProfileID: idPtrToPgUUID(profileID),
			OwnerID: idPtrToPgUUID(ownerID)})
		if err != nil {
			return err
		}
		for _, row := range rows {
			out = append(out, authorizationFrom(row))
		}
		return nil
	})
	return out, err
}

// UpdateStatus stores an approval or a revocation.
func (r *SqlcTaxAuthorizationRepository) UpdateStatus(ctx context.Context, a *domain.TaxAuthorization) error {
	return r.inTx(ctx, a.TenantID, func(ctx context.Context, q *taxdb.Queries) error {
		n, err := q.UpdateTaxAuthorizationStatus(ctx, taxdb.UpdateTaxAuthorizationStatusParams{Status: a.Status, ApprovedAt: pgTimestamptzFromPtr(a.ApprovedAt),
			ApprovedBy: idPtrToPgUUID(a.ApprovedBy), ApprovedFrom: a.ApprovedFrom, RevokedAt: pgTimestamptzFromPtr(a.RevokedAt),
			RevokedBy: idPtrToPgUUID(a.RevokedBy), UpdatedAt: pgTimestamptz(a.UpdatedAt), TenantID: idToPgUUID(a.TenantID), ID: idToPgUUID(a.ID)})
		if err != nil {
			return err
		}
		if n == 0 {
			return domain.NewFiscalError(domain.ErrCodeAuthorizationNotFound, "authorization not found")
		}
		return nil
	})
}
