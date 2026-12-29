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

// catch_up_repository.go — the catch-up's facts and arrears payment plans (property tax redesign P0.4g), under the
// agency's row-level security.

// SqlcCatchUpRepository implements interfaces.CatchUpRepository.
type SqlcCatchUpRepository struct{ pool *pgxpool.Pool }

// NewSqlcCatchUpRepository builds the repository.
func NewSqlcCatchUpRepository(pool *pgxpool.Pool) *SqlcCatchUpRepository {
	return &SqlcCatchUpRepository{pool: pool}
}

var _ interfaces.CatchUpRepository = (*SqlcCatchUpRepository)(nil)

func (r *SqlcCatchUpRepository) inTx(ctx context.Context, tenantID sharedDomain.ID, fn func(ctx context.Context, q *taxdb.Queries) error) error {
	return database.InTenantTx(ctx, r.pool, tenantID.String(), role(ctx), func(ctx context.Context, tx pgx.Tx) error {
		return fn(ctx, taxsqlc.NewQuerier(tx))
	})
}

func pgIDs(ids []sharedDomain.ID) []pgtype.UUID {
	out := make([]pgtype.UUID, 0, len(ids))
	for _, id := range ids {
		out = append(out, idToPgUUID(id))
	}
	return out
}

// DueDates returns each tax file's instalments with what they still owe.
func (r *SqlcCatchUpRepository) DueDates(ctx context.Context, tenantID sharedDomain.ID, dossierIDs []sharedDomain.ID) (map[sharedDomain.ID][]domain.CatchUpDue, error) {
	out := map[sharedDomain.ID][]domain.CatchUpDue{}
	if len(dossierIDs) == 0 {
		return out, nil
	}
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		rows, err := q.ListCatchUpDueDates(ctx, taxdb.ListCatchUpDueDatesParams{TenantID: idToPgUUID(tenantID), DossierIds: pgIDs(dossierIDs)})
		if err != nil {
			return err
		}
		for _, row := range rows {
			if d := dateToTimePtr(row.DueDate); d != nil {
				id := pgUUIDToID(row.DossierID)
				out[id] = append(out[id], domain.CatchUpDue{Date: *d, Outstanding: row.Outstanding})
			}
		}
		return nil
	})
	return out, err
}

// Arrears returns each tax file's past years' arrears, read live.
func (r *SqlcCatchUpRepository) Arrears(ctx context.Context, tenantID sharedDomain.ID, dossierIDs []sharedDomain.ID) (map[sharedDomain.ID]interfaces.DossierArrears, error) {
	out := map[sharedDomain.ID]interfaces.DossierArrears{}
	if len(dossierIDs) == 0 {
		return out, nil
	}
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		rows, err := q.ListDossierArrears(ctx, taxdb.ListDossierArrearsParams{TenantID: idToPgUUID(tenantID), DossierIds: pgIDs(dossierIDs)})
		if err != nil {
			return err
		}
		for _, row := range rows {
			id := pgUUIDToID(row.ID)
			out[id] = interfaces.DossierArrears{DossierID: id, ProfileID: pgUUIDToIDPtr(row.TaxpayerProfileID), OwnerID: pgUUIDToID(row.TaxpayerOwnerID),
				Arrears: row.Arrears}
		}
		return nil
	})
	return out, err
}

// ProfileDossiers returns the tax files of a fiscal year of the taxpayer profiles.
func (r *SqlcCatchUpRepository) ProfileDossiers(ctx context.Context, tenantID sharedDomain.ID, year int, profileIDs []sharedDomain.ID) (map[sharedDomain.ID][]sharedDomain.ID, error) {
	out := map[sharedDomain.ID][]sharedDomain.ID{}
	if len(profileIDs) == 0 {
		return out, nil
	}
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		rows, err := q.SumProfileArrears(ctx, taxdb.SumProfileArrearsParams{TenantID: idToPgUUID(tenantID), FiscalYear: int32(year), ProfileIds: pgIDs(profileIDs)})
		if err != nil {
			return err
		}
		for _, row := range rows {
			p := pgUUIDToID(row.TaxpayerProfileID)
			out[p] = append(out[p], pgUUIDToID(row.DossierID))
		}
		return nil
	})
	return out, err
}

// ProfileOwner returns a taxpayer profile's owner, nil when the profile does not exist.
func (r *SqlcCatchUpRepository) ProfileOwner(ctx context.Context, tenantID, profileID sharedDomain.ID) (*sharedDomain.ID, error) {
	var out *sharedDomain.ID
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		id, err := q.GetProfileOwner(ctx, taxdb.GetProfileOwnerParams{TenantID: idToPgUUID(tenantID), ID: idToPgUUID(profileID)})
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		o := pgUUIDToID(id)
		out = &o
		return nil
	})
	return out, err
}

func arrearsPlanFrom(row taxdb.TaxTaxArrearsPlan) domain.ArrearsPlan {
	p := domain.ArrearsPlan{ID: pgUUIDToID(row.ID), TenantID: pgUUIDToID(row.TenantID), TaxpayerProfileID: pgUUIDToID(row.TaxpayerProfileID),
		OwnerID: pgUUIDToID(row.OwnerID), Reference: row.Reference, Total: row.Total, Currency: row.Currency, FileID: pgUUIDToIDPtr(row.FileID),
		Notes: row.Notes, Status: row.Status, CreatedBy: pgUUIDToIDPtr(row.CreatedBy), CreatedAt: row.CreatedAt.Time.UTC(), UpdatedAt: row.UpdatedAt.Time.UTC(),
		Dates: []domain.ArrearsPlanDate{}}
	if d := dateToTimePtr(row.AgreedOn); d != nil {
		p.AgreedOn = *d
	}
	return p
}

// InsertPlan stores a plan with its dates in one transaction.
func (r *SqlcCatchUpRepository) InsertPlan(ctx context.Context, p *domain.ArrearsPlan) error {
	return r.inTx(ctx, p.TenantID, func(ctx context.Context, q *taxdb.Queries) error {
		if err := q.InsertArrearsPlan(ctx, taxdb.InsertArrearsPlanParams{ID: idToPgUUID(p.ID), TenantID: idToPgUUID(p.TenantID),
			TaxpayerProfileID: idToPgUUID(p.TaxpayerProfileID), OwnerID: idToPgUUID(p.OwnerID), Reference: p.Reference, AgreedOn: pgDateFromPtr(&p.AgreedOn),
			Total: p.Total, Currency: p.Currency, FileID: idPtrToPgUUID(p.FileID), Notes: p.Notes, CreatedBy: idPtrToPgUUID(p.CreatedBy),
			CreatedAt: pgTimestamptz(p.CreatedAt)}); err != nil {
			return err
		}
		for _, d := range p.Dates {
			due := d.DueDate
			if err := q.InsertArrearsPlanDate(ctx, taxdb.InsertArrearsPlanDateParams{ID: idToPgUUID(d.ID), TenantID: idToPgUUID(p.TenantID),
				PlanID: idToPgUUID(p.ID), DueDate: pgDateFromPtr(&due), Amount: d.Amount}); err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *SqlcCatchUpRepository) withDates(ctx context.Context, q *taxdb.Queries, tenantID sharedDomain.ID, plans []domain.ArrearsPlan) error {
	if len(plans) == 0 {
		return nil
	}
	ids := make([]sharedDomain.ID, 0, len(plans))
	idx := map[sharedDomain.ID]int{}
	for i, p := range plans {
		ids = append(ids, p.ID)
		idx[p.ID] = i
	}
	rows, err := q.ListArrearsPlanDates(ctx, taxdb.ListArrearsPlanDatesParams{TenantID: idToPgUUID(tenantID), PlanIds: pgIDs(ids)})
	if err != nil {
		return err
	}
	for _, row := range rows {
		i := idx[pgUUIDToID(row.PlanID)]
		d := domain.ArrearsPlanDate{ID: pgUUIDToID(row.ID), Amount: row.Amount}
		if due := dateToTimePtr(row.DueDate); due != nil {
			d.DueDate = *due
		}
		plans[i].Dates = append(plans[i].Dates, d)
	}
	return nil
}

// GetPlan returns a plan with its dates, nil when not found.
func (r *SqlcCatchUpRepository) GetPlan(ctx context.Context, tenantID, id sharedDomain.ID) (*domain.ArrearsPlan, error) {
	var out *domain.ArrearsPlan
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		row, err := q.GetArrearsPlan(ctx, taxdb.GetArrearsPlanParams{TenantID: idToPgUUID(tenantID), ID: idToPgUUID(id)})
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		plans := []domain.ArrearsPlan{arrearsPlanFrom(row)}
		if err := r.withDates(ctx, q, tenantID, plans); err != nil {
			return err
		}
		out = &plans[0]
		return nil
	})
	return out, err
}

// ListPlans returns plans with their dates, of a taxpayer or an owner when given.
func (r *SqlcCatchUpRepository) ListPlans(ctx context.Context, tenantID sharedDomain.ID, profileID, ownerID *sharedDomain.ID) ([]domain.ArrearsPlan, error) {
	out := []domain.ArrearsPlan{}
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		rows, err := q.ListArrearsPlans(ctx, taxdb.ListArrearsPlansParams{TenantID: idToPgUUID(tenantID), ProfileID: idPtrToPgUUID(profileID),
			OwnerID: idPtrToPgUUID(ownerID)})
		if err != nil {
			return err
		}
		for _, row := range rows {
			out = append(out, arrearsPlanFrom(row))
		}
		return r.withDates(ctx, q, tenantID, out)
	})
	return out, err
}

// UpdatePlan stores a plan's status, file, notes and reference.
func (r *SqlcCatchUpRepository) UpdatePlan(ctx context.Context, p *domain.ArrearsPlan) error {
	return r.inTx(ctx, p.TenantID, func(ctx context.Context, q *taxdb.Queries) error {
		n, err := q.UpdateArrearsPlan(ctx, taxdb.UpdateArrearsPlanParams{Status: p.Status, FileID: idPtrToPgUUID(p.FileID), Notes: p.Notes,
			Reference: p.Reference, UpdatedAt: pgTimestamptz(p.UpdatedAt), TenantID: idToPgUUID(p.TenantID), ID: idToPgUUID(p.ID)})
		if err != nil {
			return err
		}
		if n == 0 {
			return domain.NewFiscalError(domain.ErrCodeArrearsPlanNotFound, "arrears plan not found")
		}
		return nil
	})
}

// Totals returns each tax file's own figures for the catch-up.
func (r *SqlcCatchUpRepository) Totals(ctx context.Context, tenantID sharedDomain.ID, dossierIDs []sharedDomain.ID) (map[sharedDomain.ID]interfaces.DossierCatchUpTotals, error) {
	out := map[sharedDomain.ID]interfaces.DossierCatchUpTotals{}
	if len(dossierIDs) == 0 {
		return out, nil
	}
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		rows, err := q.ListDossierCatchUpTotals(ctx, taxdb.ListDossierCatchUpTotalsParams{TenantID: idToPgUUID(tenantID), DossierIds: pgIDs(dossierIDs)})
		if err != nil {
			return err
		}
		for _, row := range rows {
			remaining := row.Outstanding - row.CreditsApplied
			if remaining < 0 {
				remaining = 0
			}
			out[pgUUIDToID(row.ID)] = interfaces.DossierCatchUpTotals{FiscalYear: int(row.FiscalYear), Remaining: remaining, Drafts: row.Drafts}
		}
		return nil
	})
	return out, err
}

// LatestForAssets returns, for each taxpayer's asset of the given tax files, its latest tax file up to maxYear.
func (r *SqlcCatchUpRepository) LatestForAssets(ctx context.Context, tenantID sharedDomain.ID, dossierIDs []sharedDomain.ID, maxYear int) (map[interfaces.AssetKey]sharedDomain.ID, error) {
	out := map[interfaces.AssetKey]sharedDomain.ID{}
	if len(dossierIDs) == 0 {
		return out, nil
	}
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		rows, err := q.ListLatestDossiersForAssets(ctx, taxdb.ListLatestDossiersForAssetsParams{TenantID: idToPgUUID(tenantID), MaxYear: int32(maxYear),
			DossierIds: pgIDs(dossierIDs)})
		if err != nil {
			return err
		}
		for _, row := range rows {
			out[interfaces.AssetKey{OwnerID: pgUUIDToID(row.TaxpayerOwnerID), AssetID: pgUUIDToID(row.TaxableAssetID)}] = pgUUIDToID(row.ID)
		}
		return nil
	})
	return out, err
}

// OwnerYearDossiers returns the owner's tax files of a fiscal year whose asset covers one of the properties.
func (r *SqlcCatchUpRepository) OwnerYearDossiers(ctx context.Context, tenantID, ownerID sharedDomain.ID, year int, propertyIDs []sharedDomain.ID) ([]sharedDomain.ID, error) {
	out := []sharedDomain.ID{}
	if len(propertyIDs) == 0 {
		return out, nil
	}
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		rows, err := q.ListOwnerYearDossiersForProperties(ctx, taxdb.ListOwnerYearDossiersForPropertiesParams{TenantID: idToPgUUID(tenantID),
			OwnerID: idToPgUUID(ownerID), FiscalYear: int32(year), PropertyIds: pgIDs(propertyIDs)})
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
