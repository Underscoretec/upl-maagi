package repositories

import (
	"context"
	"errors"
	"time"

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

// funding_plan_repository.go — sqlc/pgx implementation of interfaces.FundingPlanRepository and
// interfaces.TaxMandateReader (P0.3). Calls run ctx-only via database.InTenantTx: inside a service
// transaction they join it, outside they open their own tenant transaction.

// SqlcFundingPlanRepository implements the funding plan persistence.
type SqlcFundingPlanRepository struct {
	pool *pgxpool.Pool
}

// NewSqlcFundingPlanRepository creates the repository over the RLS-fenced pgx pool.
func NewSqlcFundingPlanRepository(pool *pgxpool.Pool) *SqlcFundingPlanRepository {
	return &SqlcFundingPlanRepository{pool: pool}
}

var (
	_ interfaces.FundingPlanRepository = (*SqlcFundingPlanRepository)(nil)
	_ interfaces.TaxMandateReader      = (*SqlcFundingPlanRepository)(nil)
)

func (r *SqlcFundingPlanRepository) run(ctx context.Context, tenantID sharedDomain.ID, fn func(q *taxdb.Queries) error) error {
	return database.InTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		return fn(taxsqlc.NewQuerier(tx))
	})
}

func planNotFound(err error, code, what string) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.NewFiscalError(code, what)
	}
	return err
}

// CreatePlan inserts a plan.
func (r *SqlcFundingPlanRepository) CreatePlan(ctx context.Context, p *domain.FundingPlan) error {
	return r.run(ctx, p.TenantID, func(q *taxdb.Queries) error {
		return q.CreateFundingPlan(ctx, taxdb.CreateFundingPlanParams{
			ID: idToPgUUID(p.ID), TenantID: idToPgUUID(p.TenantID), OwnerID: idToPgUUID(p.OwnerID),
			MandateID: idToPgUUID(p.MandateID), Currency: p.Currency, CreatedBy: idToPgUUID(p.CreatedBy),
			CreatedAt: pgTimestamptz(p.CreatedAt),
		})
	})
}

func rowToPlan(r taxdb.TaxFundingPlan) *domain.FundingPlan {
	return &domain.FundingPlan{
		ID: pgUUIDToID(r.ID), TenantID: pgUUIDToID(r.TenantID), OwnerID: pgUUIDToID(r.OwnerID),
		MandateID: pgUUIDToID(r.MandateID), Currency: r.Currency, CreatedBy: pgUUIDToID(r.CreatedBy),
		CreatedAt: tstzToTime(r.CreatedAt),
	}
}

// GetPlan returns one plan.
func (r *SqlcFundingPlanRepository) GetPlan(ctx context.Context, tenantID, id sharedDomain.ID) (*domain.FundingPlan, error) {
	var out *domain.FundingPlan
	err := r.run(ctx, tenantID, func(q *taxdb.Queries) error {
		row, err := q.GetFundingPlanByID(ctx, taxdb.GetFundingPlanByIDParams{ID: idToPgUUID(id), TenantID: idToPgUUID(tenantID)})
		if err != nil {
			return err
		}
		out = rowToPlan(row)
		return nil
	})
	if err != nil {
		return nil, planNotFound(err, domain.ErrCodePlanNotFound, "funding plan "+id.String())
	}
	return out, nil
}

// FindPlan returns the owner's plan for a mandate, or nil.
func (r *SqlcFundingPlanRepository) FindPlan(ctx context.Context, tenantID, ownerID, mandateID sharedDomain.ID) (*domain.FundingPlan, error) {
	var out *domain.FundingPlan
	err := r.run(ctx, tenantID, func(q *taxdb.Queries) error {
		row, err := q.GetFundingPlanByOwnerMandate(ctx, taxdb.GetFundingPlanByOwnerMandateParams{
			TenantID: idToPgUUID(tenantID), OwnerID: idToPgUUID(ownerID), MandateID: idToPgUUID(mandateID),
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		out = rowToPlan(row)
		return nil
	})
	return out, err
}

// ListPlans returns a page of plans and the total.
func (r *SqlcFundingPlanRepository) ListPlans(ctx context.Context, tenantID sharedDomain.ID, f interfaces.FundingPlanFilter, offset, limit int) ([]*domain.FundingPlan, int64, error) {
	owner := pgtype.UUID{}
	if f.OwnerID != nil {
		owner = idToPgUUID(*f.OwnerID)
	}
	var out []*domain.FundingPlan
	var total int64
	err := r.run(ctx, tenantID, func(q *taxdb.Queries) error {
		n, err := q.CountFundingPlans(ctx, taxdb.CountFundingPlansParams{TenantID: idToPgUUID(tenantID), OwnerID: owner})
		if err != nil {
			return err
		}
		total = n
		rows, err := q.ListFundingPlans(ctx, taxdb.ListFundingPlansParams{
			TenantID: idToPgUUID(tenantID), OwnerID: owner, Limit: int32(limit), Offset: int32(offset),
		})
		if err != nil {
			return err
		}
		out = make([]*domain.FundingPlan, len(rows))
		for i, row := range rows {
			out[i] = rowToPlan(row)
		}
		return nil
	})
	return out, total, err
}

// LockPlan takes the plan's row lock for the rest of the transaction.
func (r *SqlcFundingPlanRepository) LockPlan(ctx context.Context, tenantID, planID sharedDomain.ID) error {
	err := r.run(ctx, tenantID, func(q *taxdb.Queries) error {
		_, err := q.LockFundingPlan(ctx, taxdb.LockFundingPlanParams{ID: idToPgUUID(planID), TenantID: idToPgUUID(tenantID)})
		return err
	})
	return planNotFound(err, domain.ErrCodePlanNotFound, "funding plan "+planID.String())
}

// NextVersionNumber returns max+1.
func (r *SqlcFundingPlanRepository) NextVersionNumber(ctx context.Context, tenantID, planID sharedDomain.ID) (int, error) {
	var n int32
	err := r.run(ctx, tenantID, func(q *taxdb.Queries) error {
		var err error
		n, err = q.MaxFundingPlanVersionNumber(ctx, taxdb.MaxFundingPlanVersionNumberParams{TenantID: idToPgUUID(tenantID), PlanID: idToPgUUID(planID)})
		return err
	})
	return int(n) + 1, err
}

func int64Ptr(v pgtype.Int8) *int64 {
	if !v.Valid {
		return nil
	}
	x := v.Int64
	return &x
}

func pgInt8FromPtr(v *int64) pgtype.Int8 {
	if v == nil {
		return pgtype.Int8{}
	}
	return pgInt8(*v)
}

func idsToPg(ids []sharedDomain.ID) []pgtype.UUID {
	out := make([]pgtype.UUID, len(ids))
	for i, id := range ids {
		out[i] = idToPgUUID(id)
	}
	return out
}

func pgToIDs(us []pgtype.UUID) []sharedDomain.ID {
	out := make([]sharedDomain.ID, len(us))
	for i, u := range us {
		out[i] = pgUUIDToID(u)
	}
	return out
}

func dateOnly(t time.Time) time.Time {
	t = t.UTC()
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

// CreateVersion inserts a draft version.
func (r *SqlcFundingPlanRepository) CreateVersion(ctx context.Context, v *domain.FundingPlanVersion) error {
	err := r.run(ctx, v.TenantID, func(q *taxdb.Queries) error {
		var to pgtype.Date
		if v.EffectiveTo != nil {
			to = pgDate(dateOnly(*v.EffectiveTo))
		}
		return q.CreateFundingPlanVersion(ctx, taxdb.CreateFundingPlanVersionParams{
			ID: idToPgUUID(v.ID), TenantID: idToPgUUID(v.TenantID), PlanID: idToPgUUID(v.PlanID),
			VersionNumber: int32(v.VersionNumber), Status: string(v.Status),
			Frequency: string(v.Frequency), AmountMethod: string(v.AmountMethod),
			FixedAmount: pgInt8FromPtr(v.FixedAmount), PercentBps: pgInt4FromIntPtr(v.PercentBps),
			CoversAllProperties: v.CoversAllProperties, PropertyIds: idsToPg(v.PropertyIDs),
			EffectiveFrom: pgDate(dateOnly(v.EffectiveFrom)), EffectiveTo: to,
			CapPerPeriod: pgInt8FromPtr(v.CapPerPeriod), CapPerFiscalYear: pgInt8FromPtr(v.CapPerFiscalYear),
			ReserveCeiling: pgInt8FromPtr(v.ReserveCeiling),
			ShortfallRule:  string(v.ShortfallRule), TerminationHandling: string(v.TerminationHandling), Notes: v.Notes,
			CreatedBy: idToPgUUID(v.CreatedBy), CreatedAt: pgTimestamptz(v.CreatedAt), UpdatedAt: pgTimestamptz(v.UpdatedAt),
		})
	})
	if database.IsUniqueViolation(err, "") {
		// Another draft or proposed version, or a concurrent version number.
		return domain.NewFiscalError(domain.ErrCodePlanInNegotiation, "a version is already in negotiation")
	}
	return err
}

// UpdateVersion writes the version while it is still in expectedStatus.
func (r *SqlcFundingPlanRepository) UpdateVersion(ctx context.Context, v *domain.FundingPlanVersion, expected domain.PlanVersionStatus) error {
	return r.run(ctx, v.TenantID, func(q *taxdb.Queries) error {
		var to pgtype.Date
		if v.EffectiveTo != nil {
			to = pgDate(dateOnly(*v.EffectiveTo))
		}
		n, err := q.UpdateFundingPlanVersion(ctx, taxdb.UpdateFundingPlanVersionParams{
			ID: idToPgUUID(v.ID), TenantID: idToPgUUID(v.TenantID), Status: string(v.Status),
			Frequency: string(v.Frequency), AmountMethod: string(v.AmountMethod),
			FixedAmount: pgInt8FromPtr(v.FixedAmount), PercentBps: pgInt4FromIntPtr(v.PercentBps),
			CoversAllProperties: v.CoversAllProperties, PropertyIds: idsToPg(v.PropertyIDs),
			EffectiveFrom: pgDate(dateOnly(v.EffectiveFrom)), EffectiveTo: to,
			CapPerPeriod: pgInt8FromPtr(v.CapPerPeriod), CapPerFiscalYear: pgInt8FromPtr(v.CapPerFiscalYear),
			ReserveCeiling: pgInt8FromPtr(v.ReserveCeiling),
			ShortfallRule:  string(v.ShortfallRule), TerminationHandling: string(v.TerminationHandling), Notes: v.Notes,
			UpdatedAt:  pgTimestamptz(v.UpdatedAt),
			ProposedBy: idPtrToPgUUID(v.ProposedBy), ProposedAt: pgTimestamptzFromPtr(v.ProposedAt),
			WithdrawnBy: idPtrToPgUUID(v.WithdrawnBy), WithdrawnAt: pgTimestamptzFromPtr(v.WithdrawnAt),
			DecidedBy: idPtrToPgUUID(v.DecidedBy), DecidedAt: pgTimestamptzFromPtr(v.DecidedAt),
			DecidedIp:      pgTextFromPtr(ipPtr(v.DecidedIP)),
			DecisionReason: v.DecisionReason,
			ActivatedAt:    pgTimestamptzFromPtr(v.ActivatedAt), SupersededAt: pgTimestamptzFromPtr(v.SupersededAt),
			TerminatedBy: idPtrToPgUUID(v.TerminatedBy), TerminatedAt: pgTimestamptzFromPtr(v.TerminatedAt),
			TerminationReason: v.TerminationReason,
			ExpectedStatus:    string(expected),
		})
		if err != nil {
			return err
		}
		if n == 0 {
			return domain.NewFiscalError(domain.ErrCodePlanConflict, "version "+v.ID.String()+" changed")
		}
		return nil
	})
}

func ipPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func rowToVersion(r taxdb.TaxFundingPlanVersion) *domain.FundingPlanVersion {
	v := &domain.FundingPlanVersion{
		ID: pgUUIDToID(r.ID), TenantID: pgUUIDToID(r.TenantID), PlanID: pgUUIDToID(r.PlanID),
		VersionNumber: int(r.VersionNumber), Status: domain.PlanVersionStatus(r.Status),
		CreatedBy: pgUUIDToID(r.CreatedBy), CreatedAt: tstzToTime(r.CreatedAt), UpdatedAt: tstzToTime(r.UpdatedAt),
		ProposedBy: pgUUIDToIDPtr(r.ProposedBy), ProposedAt: tstzToTimePtr(r.ProposedAt),
		WithdrawnBy: pgUUIDToIDPtr(r.WithdrawnBy), WithdrawnAt: tstzToTimePtr(r.WithdrawnAt),
		DecidedBy: pgUUIDToIDPtr(r.DecidedBy), DecidedAt: tstzToTimePtr(r.DecidedAt), DecidedIP: textVal(r.DecidedIp),
		DecisionReason: r.DecisionReason,
		ActivatedAt:    tstzToTimePtr(r.ActivatedAt), SupersededAt: tstzToTimePtr(r.SupersededAt),
		TerminatedBy: pgUUIDToIDPtr(r.TerminatedBy), TerminatedAt: tstzToTimePtr(r.TerminatedAt),
		TerminationReason: r.TerminationReason,
	}
	v.PlanTerms = domain.PlanTerms{
		Frequency: domain.PlanFrequency(r.Frequency), AmountMethod: domain.PlanAmountMethod(r.AmountMethod),
		FixedAmount: int64Ptr(r.FixedAmount), CoversAllProperties: r.CoversAllProperties,
		PropertyIDs:   pgToIDs(r.PropertyIds),
		EffectiveFrom: r.EffectiveFrom.Time.UTC(), EffectiveTo: dateToTimePtr(r.EffectiveTo),
		CapPerPeriod: int64Ptr(r.CapPerPeriod), CapPerFiscalYear: int64Ptr(r.CapPerFiscalYear),
		ReserveCeiling: int64Ptr(r.ReserveCeiling),
		ShortfallRule:  domain.PlanShortfallRule(r.ShortfallRule), TerminationHandling: domain.PlanTerminationHandling(r.TerminationHandling),
		Notes: r.Notes,
	}
	if r.PercentBps.Valid {
		p := int(r.PercentBps.Int32)
		v.PercentBps = &p
	}
	return v
}

// GetVersion returns one version.
func (r *SqlcFundingPlanRepository) GetVersion(ctx context.Context, tenantID, id sharedDomain.ID) (*domain.FundingPlanVersion, error) {
	var out *domain.FundingPlanVersion
	err := r.run(ctx, tenantID, func(q *taxdb.Queries) error {
		row, err := q.GetFundingPlanVersion(ctx, taxdb.GetFundingPlanVersionParams{ID: idToPgUUID(id), TenantID: idToPgUUID(tenantID)})
		if err != nil {
			return err
		}
		out = rowToVersion(row)
		return nil
	})
	if err != nil {
		return nil, planNotFound(err, domain.ErrCodePlanVersionNotFound, "funding plan version "+id.String())
	}
	return out, nil
}

// ListVersions returns a plan's versions, newest first.
func (r *SqlcFundingPlanRepository) ListVersions(ctx context.Context, tenantID, planID sharedDomain.ID) ([]*domain.FundingPlanVersion, error) {
	var out []*domain.FundingPlanVersion
	err := r.run(ctx, tenantID, func(q *taxdb.Queries) error {
		rows, err := q.ListFundingPlanVersions(ctx, taxdb.ListFundingPlanVersionsParams{TenantID: idToPgUUID(tenantID), PlanID: idToPgUUID(planID)})
		if err != nil {
			return err
		}
		out = make([]*domain.FundingPlanVersion, len(rows))
		for i, row := range rows {
			out[i] = rowToVersion(row)
		}
		return nil
	})
	return out, err
}

// ListVersionsByPlans returns the versions of several plans, newest first within each plan.
func (r *SqlcFundingPlanRepository) ListVersionsByPlans(ctx context.Context, tenantID sharedDomain.ID, planIDs []sharedDomain.ID) (map[sharedDomain.ID][]*domain.FundingPlanVersion, error) {
	out := make(map[sharedDomain.ID][]*domain.FundingPlanVersion, len(planIDs))
	if len(planIDs) == 0 {
		return out, nil
	}
	err := r.run(ctx, tenantID, func(q *taxdb.Queries) error {
		rows, err := q.ListFundingPlanVersionsByPlans(ctx, taxdb.ListFundingPlanVersionsByPlansParams{TenantID: idToPgUUID(tenantID), PlanIds: idsToPg(planIDs)})
		if err != nil {
			return err
		}
		for _, row := range rows {
			v := rowToVersion(row)
			out[v.PlanID] = append(out[v.PlanID], v)
		}
		return nil
	})
	return out, err
}

// GetActiveVersion returns the plan's active version, or nil.
func (r *SqlcFundingPlanRepository) GetActiveVersion(ctx context.Context, tenantID, planID sharedDomain.ID) (*domain.FundingPlanVersion, error) {
	var out *domain.FundingPlanVersion
	err := r.run(ctx, tenantID, func(q *taxdb.Queries) error {
		row, err := q.GetActiveFundingPlanVersion(ctx, taxdb.GetActiveFundingPlanVersionParams{TenantID: idToPgUUID(tenantID), PlanID: idToPgUUID(planID)})
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		out = rowToVersion(row)
		return nil
	})
	return out, err
}

// ListApprovedDue returns approved versions whose start date has been reached.
func (r *SqlcFundingPlanRepository) ListApprovedDue(ctx context.Context, tenantID sharedDomain.ID, asOf time.Time) ([]*domain.FundingPlanVersion, error) {
	var out []*domain.FundingPlanVersion
	err := r.run(ctx, tenantID, func(q *taxdb.Queries) error {
		rows, err := q.ListApprovedFundingPlanVersionsDue(ctx, taxdb.ListApprovedFundingPlanVersionsDueParams{TenantID: idToPgUUID(tenantID), AsOf: pgDate(dateOnly(asOf))})
		if err != nil {
			return err
		}
		out = make([]*domain.FundingPlanVersion, len(rows))
		for i, row := range rows {
			out[i] = rowToVersion(row)
		}
		return nil
	})
	return out, err
}

// GetTaxMandate returns the tax engagement, or nil when there is none with that id.
func (r *SqlcFundingPlanRepository) GetTaxMandate(ctx context.Context, tenantID, mandateID sharedDomain.ID) (*interfaces.FundingPlanMandate, error) {
	var out *interfaces.FundingPlanMandate
	err := r.run(ctx, tenantID, func(q *taxdb.Queries) error {
		row, err := q.GetTaxMandate(ctx, taxdb.GetTaxMandateParams{ID: idToPgUUID(mandateID), TenantID: idToPgUUID(tenantID)})
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		out = &interfaces.FundingPlanMandate{ID: pgUUIDToID(row.ID), OwnerID: pgUUIDToID(row.OwnerID), Status: row.Status, OwnerCurrency: row.OwnerCurrency}
		return nil
	})
	return out, err
}
