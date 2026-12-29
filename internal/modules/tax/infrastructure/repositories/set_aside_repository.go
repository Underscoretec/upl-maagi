package repositories

import (
	"context"
	"errors"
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

// set_aside_repository.go — sqlc/pgx implementation of interfaces.SetAsideRepository (P0.3 part B): the
// records of the deduction run and the reads it needs. Ctx-only through database.InTenantTx: inside the
// allocation's transaction the calls join it.

// SqlcSetAsideRepository implements the set-aside persistence.
type SqlcSetAsideRepository struct {
	pool *pgxpool.Pool
}

// NewSqlcSetAsideRepository creates the repository over the RLS-fenced pgx pool.
func NewSqlcSetAsideRepository(pool *pgxpool.Pool) *SqlcSetAsideRepository {
	return &SqlcSetAsideRepository{pool: pool}
}

var _ interfaces.SetAsideRepository = (*SqlcSetAsideRepository)(nil)

func (r *SqlcSetAsideRepository) run(ctx context.Context, tenantID sharedDomain.ID, fn func(q *taxdb.Queries) error) error {
	return database.InTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		return fn(taxsqlc.NewQuerier(tx))
	})
}

// ListRunningVersions returns the owner's active versions running on the day.
func (r *SqlcSetAsideRepository) ListRunningVersions(ctx context.Context, tenantID, ownerID sharedDomain.ID, day time.Time) ([]*domain.FundingPlanVersion, error) {
	var out []*domain.FundingPlanVersion
	err := r.run(ctx, tenantID, func(q *taxdb.Queries) error {
		rows, err := q.ListRunningFundingPlanVersionsForOwner(ctx, taxdb.ListRunningFundingPlanVersionsForOwnerParams{
			TenantID: idToPgUUID(tenantID), OwnerID: idToPgUUID(ownerID), Day: pgDate(dateOnly(day)),
		})
		if err != nil {
			return err
		}
		for _, row := range rows {
			out = append(out, rowToVersion(row))
		}
		return nil
	})
	return out, err
}

// PlanMandates returns the currency and mandate property of the owner's plans.
func (r *SqlcSetAsideRepository) PlanMandates(ctx context.Context, tenantID, ownerID sharedDomain.ID) (map[sharedDomain.ID]interfaces.PlanMandateInfo, error) {
	out := map[sharedDomain.ID]interfaces.PlanMandateInfo{}
	err := r.run(ctx, tenantID, func(q *taxdb.Queries) error {
		rows, err := q.ListFundingPlanMandateProperties(ctx, taxdb.ListFundingPlanMandatePropertiesParams{
			TenantID: idToPgUUID(tenantID), OwnerID: idToPgUUID(ownerID),
		})
		if err != nil {
			return err
		}
		for _, row := range rows {
			out[pgUUIDToID(row.PlanID)] = interfaces.PlanMandateInfo{Currency: row.Currency, PropertyID: pgUUIDToIDPtr(row.MandatePropertyID)}
		}
		return nil
	})
	return out, err
}

func rowToSetAside(r taxdb.TaxFundingPlanSetAside) *domain.SetAsideRecord {
	return &domain.SetAsideRecord{
		ID: pgUUIDToID(r.ID), TenantID: pgUUIDToID(r.TenantID), PlanID: pgUUIDToID(r.PlanID), VersionID: pgUUIDToID(r.VersionID),
		OwnerID: pgUUIDToID(r.OwnerID), Kind: r.Kind, AllocationID: pgUUIDToIDPtr(r.AllocationID), PropertyID: pgUUIDToIDPtr(r.PropertyID),
		PeriodStart: r.PeriodStart.Time.UTC(), FiscalYear: int(r.FiscalYear),
		TargetIncrement: r.TargetIncrement, CarriedIn: r.CarriedIn, Wanted: r.Wanted, Amount: r.Amount, Shortfall: r.Shortfall,
		ShortfallRule: domain.PlanShortfallRule(r.ShortfallRule), Currency: r.Currency,
		LedgerTransactionID: pgUUIDToIDPtr(r.LedgerTransactionID), Reason: r.Reason, CreatedAt: tstzToTime(r.CreatedAt),
	}
}

// GetByAllocation returns the decision recorded for an allocation, nil when none.
func (r *SqlcSetAsideRepository) GetByAllocation(ctx context.Context, tenantID, allocationID sharedDomain.ID) (*domain.SetAsideRecord, error) {
	var out *domain.SetAsideRecord
	err := r.run(ctx, tenantID, func(q *taxdb.Queries) error {
		row, err := q.GetFundingPlanSetAsideByAllocation(ctx, taxdb.GetFundingPlanSetAsideByAllocationParams{
			TenantID: idToPgUUID(tenantID), AllocationID: idToPgUUID(allocationID),
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		out = rowToSetAside(row)
		return nil
	})
	return out, err
}

// Insert writes a record; a replay changes nothing and reports false.
func (r *SqlcSetAsideRepository) Insert(ctx context.Context, rec *domain.SetAsideRecord) (bool, error) {
	if rec.ID.IsEmpty() {
		rec.ID = sharedDomain.NewID()
	}
	if rec.CreatedAt.IsZero() {
		rec.CreatedAt = time.Now().UTC()
	}
	var inserted bool
	err := r.run(ctx, rec.TenantID, func(q *taxdb.Queries) error {
		n, err := q.InsertFundingPlanSetAside(ctx, taxdb.InsertFundingPlanSetAsideParams{
			ID: idToPgUUID(rec.ID), TenantID: idToPgUUID(rec.TenantID), PlanID: idToPgUUID(rec.PlanID), VersionID: idToPgUUID(rec.VersionID),
			OwnerID: idToPgUUID(rec.OwnerID), Kind: rec.Kind, PeriodStart: pgDate(dateOnly(rec.PeriodStart)), FiscalYear: int32(rec.FiscalYear),
			TargetIncrement: rec.TargetIncrement, CarriedIn: rec.CarriedIn, Wanted: rec.Wanted, Amount: rec.Amount, Shortfall: rec.Shortfall,
			ShortfallRule: string(rec.ShortfallRule), Currency: rec.Currency, Reason: rec.Reason, CreatedAt: pgTimestamptz(rec.CreatedAt),
			AllocationID: idPtrToPgUUID(rec.AllocationID), PropertyID: idPtrToPgUUID(rec.PropertyID),
			LedgerTransactionID: idPtrToPgUUID(rec.LedgerTransactionID),
		})
		inserted = n > 0
		return err
	})
	return inserted, err
}

// PeriodTotals returns what the plan and the version have set aside in the month and the fiscal year.
func (r *SqlcSetAsideRepository) PeriodTotals(ctx context.Context, tenantID, planID, versionID sharedDomain.ID, periodStart time.Time, fiscalYear int) (domain.PeriodTotals, error) {
	var out domain.PeriodTotals
	err := r.run(ctx, tenantID, func(q *taxdb.Queries) error {
		row, err := q.GetFundingPlanPeriodTotals(ctx, taxdb.GetFundingPlanPeriodTotalsParams{
			PeriodStart: pgDate(dateOnly(periodStart)), FiscalYear: int32(fiscalYear), VersionID: idToPgUUID(versionID),
			TenantID: idToPgUUID(tenantID), PlanID: idToPgUUID(planID),
		})
		if err != nil {
			return err
		}
		out = domain.PeriodTotals{
			PlanPeriodSetAside: row.PlanPeriodSetAside, PlanYearSetAside: row.PlanYearSetAside,
			VersionPeriodSetAside: row.VersionPeriodSetAside, VersionPeriodTarget: row.VersionPeriodTarget,
			VersionHasPeriod: row.VersionHasPeriod,
		}
		return nil
	})
	return out, err
}

// PreviousPeriod returns the latest month of the plan before the given one, nil when none.
func (r *SqlcSetAsideRepository) PreviousPeriod(ctx context.Context, tenantID, planID sharedDomain.ID, before time.Time) (*domain.PreviousPeriod, error) {
	var out *domain.PreviousPeriod
	err := r.run(ctx, tenantID, func(q *taxdb.Queries) error {
		row, err := q.GetLatestFundingPlanPeriodBefore(ctx, taxdb.GetLatestFundingPlanPeriodBeforeParams{
			TenantID: idToPgUUID(tenantID), PlanID: idToPgUUID(planID), Before: pgDate(dateOnly(before)),
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		out = &domain.PreviousPeriod{PeriodStart: row.PeriodStart.Time.UTC(), Shortfall: row.Shortfall}
		return nil
	})
	return out, err
}

// ReserveHeld is what the plan put in the owner's tax reserve and has not released.
func (r *SqlcSetAsideRepository) ReserveHeld(ctx context.Context, tenantID, planID sharedDomain.ID) (int64, error) {
	var held int64
	err := r.run(ctx, tenantID, func(q *taxdb.Queries) error {
		var err error
		held, err = q.GetFundingPlanReserveHeld(ctx, taxdb.GetFundingPlanReserveHeldParams{TenantID: idToPgUUID(tenantID), PlanID: idToPgUUID(planID)})
		return err
	})
	return held, err
}

// ListPeriods returns the plan's months with what each planned, set aside and left as a gap.
func (r *SqlcSetAsideRepository) ListPeriods(ctx context.Context, tenantID, planID sharedDomain.ID) ([]domain.PlanPeriod, error) {
	out := []domain.PlanPeriod{}
	err := r.run(ctx, tenantID, func(q *taxdb.Queries) error {
		rows, err := q.ListFundingPlanPeriods(ctx, taxdb.ListFundingPlanPeriodsParams{TenantID: idToPgUUID(tenantID), PlanID: idToPgUUID(planID)})
		if err != nil {
			return err
		}
		for _, row := range rows {
			out = append(out, domain.PlanPeriod{
				VersionID: pgUUIDToID(row.VersionID), PeriodStart: row.PeriodStart.Time.UTC(),
				Planned: row.Planned, SetAside: row.SetAside, Shortfall: row.Shortfall,
			})
		}
		return nil
	})
	return out, err
}

// UnpaidObligations sums what the owner's tax files still owe.
func (r *SqlcSetAsideRepository) UnpaidObligations(ctx context.Context, tenantID, ownerID sharedDomain.ID, fiscalYear int, dueOn *time.Time) (int64, error) {
	var total int64
	err := r.run(ctx, tenantID, func(q *taxdb.Queries) error {
		p := taxdb.SumUnpaidObligationsForOwnerYearParams{TenantID: idToPgUUID(tenantID), OwnerID: idToPgUUID(ownerID)}
		if fiscalYear > 0 {
			p.FiscalYear = pgInt4(fiscalYear)
		}
		if dueOn != nil {
			p.DueOn = pgDate(dateOnly(*dueOn))
		}
		var err error
		total, err = q.SumUnpaidObligationsForOwnerYear(ctx, p)
		return err
	})
	return total, err
}

// Assessed sums the DGI notices of the owner's tax files of a year for the files covering the properties.
func (r *SqlcSetAsideRepository) Assessed(ctx context.Context, tenantID, ownerID sharedDomain.ID, fiscalYear int, propertyIDs []sharedDomain.ID) (int64, int64, error) {
	var amount, notices int64
	err := r.run(ctx, tenantID, func(q *taxdb.Queries) error {
		row, err := q.SumAssessedForOwnerYear(ctx, taxdb.SumAssessedForOwnerYearParams{
			TenantID: idToPgUUID(tenantID), OwnerID: idToPgUUID(ownerID), FiscalYear: int32(fiscalYear), PropertyIds: idsToPg(propertyIDs),
		})
		if err != nil {
			return err
		}
		amount, notices = row.Assessed, row.Notices
		return nil
	})
	return amount, notices, err
}
