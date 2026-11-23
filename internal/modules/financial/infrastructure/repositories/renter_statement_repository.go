package repositories

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/financial/domain"
	financialsqlc "maagi/internal/modules/financial/infrastructure/sqlc"
	financialdb "maagi/internal/modules/financial/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// RenterStatementRepository implements domain.RenterStatementRepository on
// pgx/sqlc. Reads run through the generated sqlc querier over the dedicated
// RLS-fenced pgx pilot pool; the write path (Create/CreateOnTx and the
// FindByLeasePeriodOnTx/Ctx idempotency probe) enlists in the caller's
// unit-of-work via database.InTenantTx. GORM has been removed: the pilot pool is
// mandatory (cmd/api/main.go fatals without it), so the old nil-pool GORM
// fallback was dead code.
type RenterStatementRepository struct {
	pilotPool *pgxpool.Pool
}

// NewRenterStatementRepository creates a new pgx-backed RenterStatementRepository.
func NewRenterStatementRepository(pilotPool *pgxpool.Pool) domain.RenterStatementRepository {
	return &RenterStatementRepository{pilotPool: pilotPool}
}

// FindByID returns a single issued statement scoped to the tenant, or a nil
// statement with no error when not found.
//
// This is the sqlc financial pilot's first migrated read (Track C). When a pilot
// pool is wired it routes through the generated sqlc querier over the dedicated
// RLS-fenced pgx pool; otherwise it uses GORM. The read is standalone — it is
// called from GET handlers (loadStatementFromPath), never nested inside a GORM
// write transaction — so running it on a separate short pgx tx cannot break
// read-your-writes.
func (r *RenterStatementRepository) FindByID(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.RenterStatement, error) {
	return r.findByIDSQLC(ctx, id, tenantID)
}

// findByIDSQLC runs the read through the generated sqlc querier bound to a
// tenant-scoped pgx transaction (database.RunInTenantTx applies SET LOCAL ROLE +
// app.current_tenant_id, so RLS enforces the same isolation the GORM path gets
// from TenantContextMiddleware). The generated query has no tenant_id predicate
// by design — RLS filters to the caller's tenant — so a row belonging to another
// tenant is invisible and returns (nil, nil), matching the GORM behaviour.
func (r *RenterStatementRepository) findByIDSQLC(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.RenterStatement, error) {
	userRole := database.UserRoleFromContext(ctx)

	var result *domain.RenterStatement
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := financialsqlc.NewQuerier(tx).GetRenterStatementByID(ctx, idToPgUUID(id))
			if errors.Is(err, pgx.ErrNoRows) {
				return nil // not found → leave result nil, commit cleanly
			}
			if err != nil {
				return err
			}
			result = renterStatementRowToDomain(row)
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("failed to load renter statement %s: %w", id, err)
	}
	return result, nil
}

// FindByLease returns a lease's issued statements, newest first.
//
// Second migrated read of the sqlc financial pilot (Track C). Fixed-shape (one
// bound parameter, no optional filters), so it routes through the generated sqlc
// querier when a pilot pool is wired, else GORM — same dispatch + fallback as
// FindByID. The read is standalone (it has no production write-path caller; the
// handler/list surfaces are read-only), so a separate short pgx tx is safe.
func (r *RenterStatementRepository) FindByLease(ctx context.Context, leaseID, tenantID sharedDomain.ID) ([]*domain.RenterStatement, error) {
	return r.findByLeaseSQLC(ctx, leaseID, tenantID)
}

// findByLeaseSQLC runs the read through the generated sqlc querier bound to a
// tenant-scoped pgx transaction (database.RunInTenantTx applies SET LOCAL ROLE +
// app.current_tenant_id, so RLS scopes the rows to the caller's tenant exactly
// as the GORM path's tenant_id predicate does). The generated query filters only
// on lease_id — RLS supplies the tenant fence — so a lease belonging to another
// tenant yields no rows, matching the GORM behaviour.
func (r *RenterStatementRepository) findByLeaseSQLC(ctx context.Context, leaseID, tenantID sharedDomain.ID) ([]*domain.RenterStatement, error) {
	userRole := database.UserRoleFromContext(ctx)

	var result []*domain.RenterStatement
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := financialsqlc.NewQuerier(tx).ListRenterStatementsByLease(ctx, idToPgUUID(leaseID))
			if err != nil {
				return err
			}
			result = make([]*domain.RenterStatement, 0, len(rows))
			for _, row := range rows {
				result = append(result, renterStatementRowToDomain(row))
			}
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("failed to load statements for lease %s: %w", leaseID, err)
	}
	return result, nil
}

// ListForTenant lists a tenant's issued statements, newest period first, with
// optional renter/lease filters. When filter.LatestPerLease is true (the
// agency Statements list's default view) it collapses to one row per lease —
// the most recent period — via DISTINCT ON (lease_id) ordered by
// period_start DESC, mirroring InvoiceRepository.LatestRecurringInvoicesForTenant.
//
// Third migrated read of the sqlc financial pilot (Track C). Unlike FindByID /
// FindByLease this is a DYNAMIC query — two optional equality filters crossed
// with the LatestPerLease mode plus pagination — which is squirrel's tier, not
// static sqlc (migration proposal §5.3). When a pilot pool is wired it builds the
// SQL with squirrel and runs it over the RLS-fenced pgx tx; else GORM. Its
// callers are read-only GET handlers, so the standalone short pgx tx is safe.
func (r *RenterStatementRepository) ListForTenant(ctx context.Context, tenantID sharedDomain.ID, filter domain.RenterStatementFilter, limit, offset int) ([]*domain.RenterStatement, int64, error) {
	return r.listForTenantSQLC(ctx, tenantID, filter, limit, offset)
}

// optionalPgUUID maps a nil filter pointer to an invalid (SQL NULL) pgtype.UUID
// and a set one to its bound value — the shape the sqlc.narg("NULL OR =") idiom
// expects (a NULL narg short-circuits its filter branch to TRUE).
func optionalPgUUID(id *sharedDomain.ID) pgtype.UUID {
	if id == nil {
		return pgtype.UUID{}
	}
	return idToPgUUID(*id)
}

// listForTenantSQLC is the sqlc equivalent of listForTenantGORM, run over the
// RLS-fenced pilot pool. There is deliberately NO tenant_id predicate —
// database.RunInTenantTx sets app.current_tenant_id and SET LOCAL ROLE, so RLS
// scopes every query below to the caller's tenant, exactly as the GORM path's
// explicit tenant_id = ? did. The two optional renter/lease filters ride on
// sqlc.narg (nil ⇒ no filter); LatestPerLease selects the DISTINCT ON variant.
func (r *RenterStatementRepository) listForTenantSQLC(ctx context.Context, tenantID sharedDomain.ID, filter domain.RenterStatementFilter, limit, offset int) ([]*domain.RenterStatement, int64, error) {
	userRole := database.UserRoleFromContext(ctx)

	renterID := optionalPgUUID(filter.RenterID)
	leaseID := optionalPgUUID(filter.LeaseID)
	lim := int32(limit)
	off := int32(offset)

	var (
		statements []*domain.RenterStatement
		total      int64
	)
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			q := financialsqlc.NewQuerier(tx)
			var rows []financialdb.FinancialRenterStatement
			var err error

			if !filter.LatestPerLease {
				total, err = q.CountRenterStatementsForTenant(ctx, financialdb.CountRenterStatementsForTenantParams{
					RenterID: renterID, LeaseID: leaseID,
				})
				if err != nil {
					return fmt.Errorf("count: %w", err)
				}
				rows, err = q.ListRenterStatementsForTenant(ctx, financialdb.ListRenterStatementsForTenantParams{
					RenterID: renterID, LeaseID: leaseID, Lim: lim, Off: off,
				})
				if err != nil {
					return fmt.Errorf("list: %w", err)
				}
			} else {
				total, err = q.CountLatestRenterStatementsPerLease(ctx, financialdb.CountLatestRenterStatementsPerLeaseParams{
					RenterID: renterID, LeaseID: leaseID,
				})
				if err != nil {
					return fmt.Errorf("count latest-per-lease: %w", err)
				}
				rows, err = q.ListLatestRenterStatementsPerLease(ctx, financialdb.ListLatestRenterStatementsPerLeaseParams{
					RenterID: renterID, LeaseID: leaseID, Lim: lim, Off: off,
				})
				if err != nil {
					return fmt.Errorf("list latest-per-lease: %w", err)
				}
			}

			statements = make([]*domain.RenterStatement, 0, len(rows))
			for _, row := range rows {
				statements = append(statements, renterStatementRowToDomain(row))
			}
			return nil
		})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list renter statements for tenant %s: %w", tenantID, err)
	}
	return statements, total, nil
}

// CountForPeriod counts statements with as_of_date in [from, to) — the
// Financial Control Center's "statements status" renter_total (Increment 2).
// No tenant_id predicate — RLS on the RunInTenantTx connection scopes the
// count to the caller's tenant.
func (r *RenterStatementRepository) CountForPeriod(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time) (int64, error) {
	var total int64
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			var err error
			total, err = financialsqlc.NewQuerier(tx).CountRenterStatementsForAsOfPeriod(ctx, financialdb.CountRenterStatementsForAsOfPeriodParams{
				FromDate: pgTimestamptzFromTime(from),
				ToDate:   pgTimestamptzFromTime(to),
			})
			return err
		})
	if err != nil {
		return 0, fmt.Errorf("failed to count renter statements for period: %w", err)
	}
	return total, nil
}

// FindByLeasePeriod returns the statement issued for a lease's billing period,
// matched on the period_start MONTH (so a period anchored anywhere within the
// month resolves the same statement), or (nil, nil) when none exists.
//
// The interface method (used by the avis renderer/adapters) is a STANDALONE read
// — the issuer's write-path idempotency probe uses FindByLeasePeriodCtx, which
// enlists in the issuing transaction. So this opens its own tenant-scoped tx via
// InTenantTx and delegates to FindByLeasePeriodOnTx, preserving the (nil, nil)
// not-found semantics of the former GORM body.
func (r *RenterStatementRepository) FindByLeasePeriod(ctx context.Context, leaseID, tenantID sharedDomain.ID, periodStart time.Time) (*domain.RenterStatement, error) {
	var out *domain.RenterStatement
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			var e error
			out, e = r.FindByLeasePeriodOnTx(ctx, tx, leaseID, periodStart)
			return e
		})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// --- sqlc pilot WRITE path (Track C — C-writes) ----------------------------

// FindByLeasePeriodOnTx is the idempotency probe of the sqlc pilot WRITE path.
// It runs the month-truncation match through the generated querier bound to the
// caller's pgx.Tx (produced by database.RunInTenantTx), so the probe observes the
// SAME transaction snapshot in which the number is reserved and the row inserted
// — probe + reserve + insert commit or roll back together. Returns (nil, nil)
// when no statement exists for the period, matching the GORM FindByLeasePeriod.
//
// It is deliberately NOT on the domain.RenterStatementRepository interface: the
// interface's FindByLeasePeriod stays GORM-only (the fallback path), and only the
// issuer's pgx write path — which owns the enclosing RunInTenantTx — calls this.
func (r *RenterStatementRepository) FindByLeasePeriodOnTx(ctx context.Context, tx pgx.Tx, leaseID sharedDomain.ID, periodStart time.Time) (*domain.RenterStatement, error) {
	row, err := financialsqlc.NewQuerier(tx).FindRenterStatementByLeasePeriod(ctx, financialdb.FindRenterStatementByLeasePeriodParams{
		LeaseID: idToPgUUID(leaseID),
		Period:  pgTimestamptzFromTime(periodStart),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to find statement for lease %s period %s: %w",
			leaseID, periodStart.Format("2006-01"), err)
	}
	return renterStatementRowToDomain(row), nil
}

// FindByLeasePeriodCtx is the ctx-only idempotency probe of the sqlc pilot WRITE
// path (satisfies the issuer's services.StatementPgxWriter). It enlists in the
// caller's unit-of-work when ctx already carries a transaction (inside a
// TxManager.WithinTenantTx), otherwise opens its own tenant-scoped tx — so the
// issuer's probe + number reservation + persist all commit (or roll back) on ONE
// transaction. The tenant is derived from ctx (the signature carries none); inside
// an enclosing tx that value is moot because InTenantTx enlists in the ambient tx.
//
// It is named distinctly from the domain interface's FindByLeasePeriod (a 4-arg
// GORM read still used by the avis renderer/adapters) because Go cannot overload a
// method name by arity; it delegates to FindByLeasePeriodOnTx.
func (r *RenterStatementRepository) FindByLeasePeriodCtx(ctx context.Context, leaseID sharedDomain.ID, periodStart time.Time) (*domain.RenterStatement, error) {
	var out *domain.RenterStatement
	err := database.InTenantTx(ctx, r.pilotPool, database.TenantFromContext(ctx), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			var e error
			out, e = r.FindByLeasePeriodOnTx(ctx, tx, leaseID, periodStart)
			return e
		})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// Create is the ctx-only statement insert of the sqlc pilot WRITE path (satisfies
// the issuer's services.StatementPgxWriter). Like FindByLeasePeriodCtx it enlists
// in the caller's WithinTenantTx transaction when present, else opens its own — so
// the number reservation + persist stay atomic on one tx. It delegates to
// CreateOnTx and is deliberately off the domain interface (which has no Create).
func (r *RenterStatementRepository) Create(ctx context.Context, statement *domain.RenterStatement) error {
	return database.InTenantTx(ctx, r.pilotPool, statement.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return r.CreateOnTx(ctx, tx, statement)
		})
}

// CreateOnTx persists an issued statement through the generated querier bound to
// the caller's pgx.Tx. It MUST share the tx that reserved the statement number
// (numbering.NewPgxRepository on the same tx), so a rollback releases the
// reserved sequence value — the official document number stays gap-free on
// failure. Mirrors the GORM Create field set exactly.
//
// Like FindByLeasePeriodOnTx this is intentionally off the domain interface; the
// interface Create stays GORM-only as the fallback path.
func (r *RenterStatementRepository) CreateOnTx(ctx context.Context, tx pgx.Tx, statement *domain.RenterStatement) error {
	if err := financialsqlc.NewQuerier(tx).CreateRenterStatement(ctx, renterStatementToCreateParams(statement)); err != nil {
		return fmt.Errorf("failed to create renter statement: %w", err)
	}
	return nil
}

// renterStatementToCreateParams maps the domain entity onto the generated INSERT
// params — the write-direction twin of renterStatementRowToDomain. The Money and
// open_invoices columns ride their domain types straight through (they implement
// driver.Valuer), matching what the GORM Create writes.
func renterStatementToCreateParams(s *domain.RenterStatement) financialdb.CreateRenterStatementParams {
	return financialdb.CreateRenterStatementParams{
		ID:              idToPgUUID(s.ID),
		TenantID:        idToPgUUID(s.TenantID),
		StatementNumber: s.StatementNumber,
		LeaseID:         idToPgUUID(s.LeaseID),
		ClientID:        idToPgUUID(s.ClientID),
		AsOfDate:        pgTimestamptzFromTime(s.AsOfDate),
		PeriodStart:     pgTimestamptzFromPtr(s.PeriodStart),
		PeriodEnd:       pgTimestamptzFromPtr(s.PeriodEnd),
		CurrentCharge:   s.CurrentCharge,
		ArrearsTotal:    s.ArrearsTotal,
		TotalDue:        s.TotalDue,
		OpenInvoices:    s.OpenInvoices,
		CreatedAt:       pgTimestamptzFromTime(s.CreatedAt),
		UpdatedAt:       pgTimestamptzFromTime(s.UpdatedAt),
		CreatedBy:       idToPgUUID(s.CreatedBy),
		UpdatedBy:       idToPgUUID(s.UpdatedBy),
	}
}

// --- sqlc pilot mapping helpers (Track C) ----------------------------------

// idToPgUUID converts a domain ID to the pgtype.UUID a sqlc query arg expects.
func idToPgUUID(id sharedDomain.ID) pgtype.UUID {
	return pgtype.UUID{Bytes: id.UUID(), Valid: true}
}

// pgTimestamptzFromTime wraps a non-nullable time.Time as a valid pgtype.Timestamptz.
func pgTimestamptzFromTime(t time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: t, Valid: true}
}

// pgTimestamptzFromPtr maps a nullable *time.Time to a pgtype.Timestamptz (nil ⇒
// SQL NULL), the write-direction twin of pgTimestamptzPtr.
func pgTimestamptzFromPtr(t *time.Time) pgtype.Timestamptz {
	if t == nil {
		return pgtype.Timestamptz{}
	}
	return pgtype.Timestamptz{Time: *t, Valid: true}
}

// pgUUIDToID converts a pgtype.UUID from a sqlc row back to a domain ID.
func pgUUIDToID(u pgtype.UUID) sharedDomain.ID {
	if !u.Valid {
		return sharedDomain.ID{}
	}
	return sharedDomain.IDFromUUID(uuid.UUID(u.Bytes))
}

// pgTimestamptzPtr converts a nullable pgtype.Timestamptz to *time.Time.
func pgTimestamptzPtr(ts pgtype.Timestamptz) *time.Time {
	if !ts.Valid {
		return nil
	}
	t := ts.Time
	return &t
}

// renterStatementRowToDomain maps a generated sqlc row onto the domain entity,
// producing the same shape the GORM path returns from FindByID.
func renterStatementRowToDomain(row financialdb.FinancialRenterStatement) *domain.RenterStatement {
	statement := &domain.RenterStatement{
		StatementNumber: row.StatementNumber,
		LeaseID:         pgUUIDToID(row.LeaseID),
		ClientID:        pgUUIDToID(row.ClientID),
		PeriodStart:     pgTimestamptzPtr(row.PeriodStart),
		PeriodEnd:       pgTimestamptzPtr(row.PeriodEnd),
		CurrentCharge:   row.CurrentCharge,
		ArrearsTotal:    row.ArrearsTotal,
		TotalDue:        row.TotalDue,
		OpenInvoices:    row.OpenInvoices,
	}
	if row.AsOfDate.Valid {
		statement.AsOfDate = row.AsOfDate.Time
	}
	statement.ID = pgUUIDToID(row.ID)
	statement.TenantID = pgUUIDToID(row.TenantID)
	statement.CreatedBy = pgUUIDToID(row.CreatedBy)
	statement.UpdatedBy = pgUUIDToID(row.UpdatedBy)
	if row.CreatedAt.Valid {
		statement.CreatedAt = row.CreatedAt.Time
	}
	if row.UpdatedAt.Valid {
		statement.UpdatedAt = row.UpdatedAt.Time
	}
	return statement
}
