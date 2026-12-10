package repositories

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	rentalDomain "maagi/internal/modules/rental/domain"
	rentalsqlc "maagi/internal/modules/rental/infrastructure/sqlc"
	rentaldb "maagi/internal/modules/rental/infrastructure/sqlc/gen"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/messaging/outbox"
	"maagi/internal/shared/searchsql"
)

// ProspectRepositoryImpl is the sqlc/pgx implementation of ProspectRepository over
// the RLS-fenced pilot pool. rental.prospects is FORCE RLS; every method runs
// inside runInTenantTx. Save persists prospect + domain events atomically via the
// pgx outbox path (outbox.SaveEventCtx off the ctx tx). Legacy budget_min/max/
// currency columns are not written by the domain (kept at DB default); version is
// gorm:"-".
type ProspectRepositoryImpl struct {
	pool        *pgxpool.Pool
	outboxStore *outbox.OutboxStore
}

func NewProspectRepository(pool *pgxpool.Pool, outboxStore *outbox.OutboxStore) rentalDomain.ProspectRepository {
	return &ProspectRepositoryImpl{pool: pool, outboxStore: outboxStore}
}

func pgProspectStatus(s rentalDomain.ProspectStatus) rentaldb.NullRentalProspectStatus {
	v := string(s)
	if v == "" {
		v = "prospect"
	}
	return rentaldb.NullRentalProspectStatus{RentalProspectStatus: rentaldb.RentalProspectStatus(v), Valid: true}
}

// jm always renders valid JSON for a NOT-NULL jsonb column ([]/{}/… never nil).
func jm(v interface{}) []byte {
	b, err := json.Marshal(v)
	if err != nil || len(b) == 0 {
		return []byte("null")
	}
	return b
}

func (r *ProspectRepositoryImpl) params(p *rentalDomain.Prospect) rentaldb.CreateProspectParams {
	return rentaldb.CreateProspectParams{
		ID:                     idToPgUUID(p.ID),
		TenantID:               idToPgUUID(p.TenantID),
		Email:                  p.Email,
		FirstName:              pgText(p.FirstName),
		LastName:               pgText(p.LastName),
		PhoneNumber:            pgText(p.PhoneNumber),
		Status:                 pgProspectStatus(p.Status),
		StatusHistory:          jm(p.StatusHistory),
		InterestedProperties:   jm(p.InterestedProperties),
		DesiredMoveDate:        pgDatePtr(p.DesiredMoveDate),
		BudgetRange:            jm(p.BudgetRange),
		Source:                 pgText(leaseOrDefault(p.Source, "unknown")),
		SourceDetails:          jm(p.SourceDetails),
		ReferrerID:             idPtrToPgUUID(p.ReferrerID),
		PersonalInfo:           jm(p.PersonalInfo),
		EmploymentInfo:         jm(p.EmploymentInfo),
		References:             jm(p.References),
		Documents:              jm(p.Documents),
		ConsentCreditCheck:     pgtype.Bool{Bool: p.ConsentCreditCheck, Valid: true},
		ConsentGivenAt:         pgTimestamptzPtr(p.ConsentGivenAt),
		ApplicationSubmittedAt: pgTimestamptzPtr(p.ApplicationSubmittedAt),
		VettingStartedAt:       pgTimestamptzPtr(p.VettingStartedAt),
		ApprovedAt:             pgTimestamptzPtr(p.ApprovedAt),
		ConvertedToRenterAt:    pgTimestamptzPtr(p.ConvertedToRenterAt),
		RejectedAt:             pgTimestamptzPtr(p.RejectedAt),
		LeaseCreatedAt:         pgTimestamptzPtr(p.LeaseCreatedAt),
		PaymentReceivedAt:      pgTimestamptzPtr(p.PaymentReceivedAt),
		KeysHandedOverAt:       pgTimestamptzPtr(p.KeysHandedOverAt),
		LeaseID:                idPtrToPgUUID(p.LeaseID),
		RenterProfileID:        idPtrToPgUUID(p.RenterProfileID),
		Notes:                  pgText(p.Notes),
		Tags:                   jm(p.Tags),
		Metadata:               jm(p.Metadata),
		CreatedBy:              idToPgUUID(p.CreatedBy),
		UpdatedBy:              idToPgUUID(orZeroID(p.UpdatedBy, p.CreatedBy)),
		CreatedAt:              pgTimestamptzOrNow(p.CreatedAt),
		UpdatedAt:              pgTimestamptzOrNow(p.UpdatedAt),
		EngagementType:         leaseOrDefault(string(p.EngagementType), string(rentalDomain.ProspectEngagementRental)),
		Salutation:             pgTextPtr(p.Salutation),
	}
}

func prospectToDomain(m rentaldb.RentalProspect) (*rentalDomain.Prospect, error) {
	p := &rentalDomain.Prospect{
		Email:                  m.Email,
		FirstName:              pgTextVal(m.FirstName),
		LastName:               pgTextVal(m.LastName),
		PhoneNumber:            pgTextVal(m.PhoneNumber),
		Status:                 rentalDomain.ProspectStatus(m.Status.RentalProspectStatus),
		DesiredMoveDate:        datePtrFromPg(m.DesiredMoveDate),
		Source:                 pgTextVal(m.Source),
		ReferrerID:             pgUUIDToIDPtr(m.ReferrerID),
		ConsentCreditCheck:     m.ConsentCreditCheck.Bool,
		ConsentGivenAt:         timePtrFromTz(m.ConsentGivenAt),
		ApplicationSubmittedAt: timePtrFromTz(m.ApplicationSubmittedAt),
		VettingStartedAt:       timePtrFromTz(m.VettingStartedAt),
		ApprovedAt:             timePtrFromTz(m.ApprovedAt),
		ConvertedToRenterAt:    timePtrFromTz(m.ConvertedToRenterAt),
		RejectedAt:             timePtrFromTz(m.RejectedAt),
		LeaseCreatedAt:         timePtrFromTz(m.LeaseCreatedAt),
		PaymentReceivedAt:      timePtrFromTz(m.PaymentReceivedAt),
		KeysHandedOverAt:       timePtrFromTz(m.KeysHandedOverAt),
		LeaseID:                pgUUIDToIDPtr(m.LeaseID),
		RenterProfileID:        pgUUIDToIDPtr(m.RenterProfileID),
		Notes:                  pgTextVal(m.Notes),
		EngagementType:         rentalDomain.NormalizeProspectEngagementType(rentalDomain.ProspectEngagementType(m.EngagementType)),
		Salutation:             pgTextToPtr(m.Salutation),
	}
	p.ID = pgUUIDToID(m.ID)
	p.TenantID = pgUUIDToID(m.TenantID)
	p.CreatedBy = pgUUIDToID(m.CreatedBy)
	p.UpdatedBy = pgUUIDToID(m.UpdatedBy)
	p.CreatedAt = timeFromTz(m.CreatedAt)
	p.UpdatedAt = timeFromTz(m.UpdatedAt)
	uj := func(b []byte, target interface{}) error {
		if len(b) == 0 {
			return nil
		}
		return json.Unmarshal(b, target)
	}
	if err := uj(m.StatusHistory, &p.StatusHistory); err != nil {
		return nil, fmt.Errorf("status_history: %w", err)
	}
	if err := uj(m.InterestedProperties, &p.InterestedProperties); err != nil {
		return nil, fmt.Errorf("interested_properties: %w", err)
	}
	if err := uj(m.BudgetRange, &p.BudgetRange); err != nil {
		return nil, fmt.Errorf("budget_range: %w", err)
	}
	if err := uj(m.SourceDetails, &p.SourceDetails); err != nil {
		return nil, fmt.Errorf("source_details: %w", err)
	}
	if err := uj(m.PersonalInfo, &p.PersonalInfo); err != nil {
		return nil, fmt.Errorf("personal_info: %w", err)
	}
	if err := uj(m.EmploymentInfo, &p.EmploymentInfo); err != nil {
		return nil, fmt.Errorf("employment_info: %w", err)
	}
	if err := uj(m.References, &p.References); err != nil {
		return nil, fmt.Errorf("references: %w", err)
	}
	if err := uj(m.Documents, &p.Documents); err != nil {
		return nil, fmt.Errorf("documents: %w", err)
	}
	if err := uj(m.Tags, &p.Tags); err != nil {
		return nil, fmt.Errorf("tags: %w", err)
	}
	if err := uj(m.Metadata, &p.Metadata); err != nil {
		return nil, fmt.Errorf("metadata: %w", err)
	}
	return p, nil
}

func (r *ProspectRepositoryImpl) Create(ctx context.Context, prospect *rentalDomain.Prospect) error {
	if prospect.TenantID.IsEmpty() {
		return fmt.Errorf("tenant_id is required")
	}
	return runInTenantTx(ctx, r.pool, prospect.TenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		q := rentalsqlc.NewQuerier(tx)
		n, e := q.CountDuplicateProspectEmail(ctx, rentaldb.CountDuplicateProspectEmailParams{Email: prospect.Email, TenantID: idToPgUUID(prospect.TenantID), ID: idToPgUUID(prospect.ID)})
		if e != nil {
			return fmt.Errorf("failed to check duplicate email: %w", e)
		}
		if n > 0 {
			return fmt.Errorf("duplicate email: a prospect with email '%s' already exists", prospect.Email)
		}
		if prospect.PhoneNumber != "" {
			n, e = q.CountDuplicateProspectPhone(ctx, rentaldb.CountDuplicateProspectPhoneParams{PhoneNumber: pgText(prospect.PhoneNumber), TenantID: idToPgUUID(prospect.TenantID), ID: idToPgUUID(prospect.ID)})
			if e != nil {
				return fmt.Errorf("failed to check duplicate phone: %w", e)
			}
			if n > 0 {
				return fmt.Errorf("duplicate phone: a prospect with phone '%s' already exists", prospect.PhoneNumber)
			}
		}
		return q.CreateProspect(ctx, r.params(prospect))
	})
}

func (r *ProspectRepositoryImpl) Save(ctx context.Context, prospect *rentalDomain.Prospect) error {
	if prospect.TenantID.IsEmpty() {
		return fmt.Errorf("tenant_id is required")
	}
	return runInTenantTx(ctx, r.pool, prospect.TenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		if err := rentalsqlc.NewQuerier(tx).UpsertProspect(ctx, rentaldb.UpsertProspectParams(r.params(prospect))); err != nil {
			return fmt.Errorf("failed to save prospect: %w", err)
		}
		for _, event := range prospect.GetEvents() {
			if err := r.outboxStore.SaveEventCtx(ctx, event); err != nil {
				return fmt.Errorf("failed to save event to outbox: %w", err)
			}
		}
		prospect.ClearEvents()
		return nil
	})
}

func (r *ProspectRepositoryImpl) Update(ctx context.Context, prospect *rentalDomain.Prospect) error {
	if prospect.TenantID.IsEmpty() {
		return fmt.Errorf("tenant_id is required")
	}
	pr := r.params(prospect)
	return runInTenantTx(ctx, r.pool, prospect.TenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		return rentalsqlc.NewQuerier(tx).UpdateProspect(ctx, rentaldb.UpdateProspectParams{
			ID: pr.ID, Email: pr.Email, FirstName: pr.FirstName, LastName: pr.LastName,
			PhoneNumber: pr.PhoneNumber, Status: pr.Status, StatusHistory: pr.StatusHistory,
			InterestedProperties: pr.InterestedProperties, DesiredMoveDate: pr.DesiredMoveDate,
			BudgetRange: pr.BudgetRange, Source: pr.Source, SourceDetails: pr.SourceDetails,
			ReferrerID: pr.ReferrerID, PersonalInfo: pr.PersonalInfo, EmploymentInfo: pr.EmploymentInfo,
			References: pr.References, Documents: pr.Documents, ConsentCreditCheck: pr.ConsentCreditCheck,
			ConsentGivenAt: pr.ConsentGivenAt, ApplicationSubmittedAt: pr.ApplicationSubmittedAt,
			VettingStartedAt: pr.VettingStartedAt, ApprovedAt: pr.ApprovedAt,
			ConvertedToRenterAt: pr.ConvertedToRenterAt, RejectedAt: pr.RejectedAt,
			LeaseCreatedAt: pr.LeaseCreatedAt, PaymentReceivedAt: pr.PaymentReceivedAt,
			KeysHandedOverAt: pr.KeysHandedOverAt, LeaseID: pr.LeaseID, RenterProfileID: pr.RenterProfileID,
			Notes: pr.Notes, Tags: pr.Tags, Metadata: pr.Metadata, UpdatedBy: pr.UpdatedBy, UpdatedAt: pr.UpdatedAt,
			EngagementType: pr.EngagementType, Salutation: pr.Salutation,
		})
	})
}

func (r *ProspectRepositoryImpl) Delete(ctx context.Context, id domain.ID) error {
	return runInTenantTx(ctx, r.pool, database.TenantFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		return rentalsqlc.NewQuerier(tx).DeleteProspect(ctx, idToPgUUID(id))
	})
}

func (r *ProspectRepositoryImpl) one(ctx context.Context, tenant string, fn func(*rentaldb.Queries) ([]rentaldb.RentalProspect, error)) (*rentalDomain.Prospect, error) {
	var out *rentalDomain.Prospect
	err := runInTenantTx(ctx, r.pool, tenant, func(ctx context.Context, tx pgx.Tx) error {
		rows, e := fn(rentalsqlc.NewQuerier(tx))
		if e != nil {
			return e
		}
		if len(rows) == 0 {
			return nil
		}
		p, e := prospectToDomain(rows[0])
		if e != nil {
			return e
		}
		out = p
		return nil
	})
	if err != nil {
		return nil, err
	}
	if out == nil {
		return nil, domain.NewNotFoundError("Prospect", "")
	}
	return out, nil
}

func (r *ProspectRepositoryImpl) many(ctx context.Context, tenant string, fn func(*rentaldb.Queries) ([]rentaldb.RentalProspect, error)) ([]*rentalDomain.Prospect, error) {
	var out []*rentalDomain.Prospect
	err := runInTenantTx(ctx, r.pool, tenant, func(ctx context.Context, tx pgx.Tx) error {
		rows, e := fn(rentalsqlc.NewQuerier(tx))
		if e != nil {
			return e
		}
		for i := range rows {
			p, e := prospectToDomain(rows[i])
			if e != nil {
				return e
			}
			out = append(out, p)
		}
		return nil
	})
	return out, err
}

func (r *ProspectRepositoryImpl) GetByID(ctx context.Context, id domain.ID) (*rentalDomain.Prospect, error) {
	return r.one(ctx, database.TenantFromContext(ctx), func(q *rentaldb.Queries) ([]rentaldb.RentalProspect, error) {
		return q.GetProspectByID(ctx, idToPgUUID(id))
	})
}

func (r *ProspectRepositoryImpl) GetByIDWithTenant(ctx context.Context, id, tenantID domain.ID) (*rentalDomain.Prospect, error) {
	return r.one(ctx, tenantID.String(), func(q *rentaldb.Queries) ([]rentaldb.RentalProspect, error) {
		return q.GetProspectByIDTenant(ctx, rentaldb.GetProspectByIDTenantParams{ID: idToPgUUID(id), TenantID: idToPgUUID(tenantID)})
	})
}

func (r *ProspectRepositoryImpl) GetByEmail(ctx context.Context, email string, tenantID domain.ID) (*rentalDomain.Prospect, error) {
	return r.one(ctx, tenantID.String(), func(q *rentaldb.Queries) ([]rentaldb.RentalProspect, error) {
		return q.GetProspectByEmail(ctx, rentaldb.GetProspectByEmailParams{Email: email, TenantID: idToPgUUID(tenantID)})
	})
}

func (r *ProspectRepositoryImpl) GetByPhone(ctx context.Context, phone string, tenantID domain.ID) (*rentalDomain.Prospect, error) {
	return r.one(ctx, tenantID.String(), func(q *rentaldb.Queries) ([]rentaldb.RentalProspect, error) {
		return q.GetProspectByPhone(ctx, rentaldb.GetProspectByPhoneParams{PhoneNumber: pgText(phone), TenantID: idToPgUUID(tenantID)})
	})
}

func (r *ProspectRepositoryImpl) FindByStatus(ctx context.Context, status rentalDomain.ProspectStatus, tenantID domain.ID) ([]*rentalDomain.Prospect, error) {
	return r.many(ctx, tenantID.String(), func(q *rentaldb.Queries) ([]rentaldb.RentalProspect, error) {
		return q.FindProspectsByStatus(ctx, rentaldb.FindProspectsByStatusParams{Status: pgProspectStatus(status), TenantID: idToPgUUID(tenantID)})
	})
}

func (r *ProspectRepositoryImpl) CountByStatus(ctx context.Context, status rentalDomain.ProspectStatus, tenantID domain.ID) (int64, error) {
	var n int64
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		v, e := rentalsqlc.NewQuerier(tx).CountProspectsByStatus(ctx, rentaldb.CountProspectsByStatusParams{Status: pgProspectStatus(status), TenantID: idToPgUUID(tenantID)})
		n = v
		return e
	})
	return n, err
}

func (r *ProspectRepositoryImpl) FindByApplicationDateRange(ctx context.Context, startDate, endDate time.Time, tenantID domain.ID) ([]*rentalDomain.Prospect, error) {
	return r.many(ctx, tenantID.String(), func(q *rentaldb.Queries) ([]rentaldb.RentalProspect, error) {
		return q.FindProspectsByApplicationDateRange(ctx, rentaldb.FindProspectsByApplicationDateRangeParams{
			TenantID:                 idToPgUUID(tenantID),
			ApplicationSubmittedAt:   pgTimestamptz(startDate),
			ApplicationSubmittedAt_2: pgTimestamptz(endDate),
		})
	})
}

func (r *ProspectRepositoryImpl) FindProspectsNeedingFollowUp(ctx context.Context, tenantID domain.ID) ([]*rentalDomain.Prospect, error) {
	return r.many(ctx, tenantID.String(), func(q *rentaldb.Queries) ([]rentaldb.RentalProspect, error) {
		return q.FindProspectsNeedingFollowUp(ctx, rentaldb.FindProspectsNeedingFollowUpParams{
			TenantID:  idToPgUUID(tenantID),
			Status:    pgProspectStatus(rentalDomain.ProspectStatusProspect),
			CreatedAt: pgTimestamptz(time.Now().AddDate(0, 0, -7)),
		})
	})
}

// FindByInterestedProperty — JSONB @> containment, raw pgx.
func (r *ProspectRepositoryImpl) FindByInterestedProperty(ctx context.Context, propertyID, tenantID domain.ID) ([]*rentalDomain.Prospect, error) {
	return r.manyRaw(ctx, tenantID.String(),
		"SELECT * FROM rental.prospects WHERE tenant_id = $1 AND interested_properties @> $2 ORDER BY created_at DESC",
		tenantID.String(), fmt.Sprintf(`["%s"]`, propertyID.String()))
}

func (r *ProspectRepositoryImpl) List(ctx context.Context, tenantID domain.ID, offset, limit int) ([]*rentalDomain.Prospect, error) {
	lim := int32(limit)
	if limit <= 0 {
		lim = 2147483647
	}
	return r.many(ctx, tenantID.String(), func(q *rentaldb.Queries) ([]rentaldb.RentalProspect, error) {
		return q.ListProspects(ctx, rentaldb.ListProspectsParams{TenantID: idToPgUUID(tenantID), Limit: lim, Offset: int32(offset)})
	})
}

func (r *ProspectRepositoryImpl) Count(ctx context.Context, tenantID domain.ID) (int64, error) {
	var n int64
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		v, e := rentalsqlc.NewQuerier(tx).CountProspects(ctx, idToPgUUID(tenantID))
		n = v
		return e
	})
	return n, err
}

// manyRaw runs a raw SELECT * and maps each row (for JSONB/dynamic queries).
func (r *ProspectRepositoryImpl) manyRaw(ctx context.Context, tenant, sqlText string, args ...interface{}) ([]*rentalDomain.Prospect, error) {
	var out []*rentalDomain.Prospect
	err := runInTenantTx(ctx, r.pool, tenant, func(ctx context.Context, tx pgx.Tx) error {
		rows, e := tx.Query(ctx, sqlText, args...)
		if e != nil {
			return e
		}
		defer rows.Close()
		items, e := pgx.CollectRows(rows, pgx.RowToStructByName[rentaldb.RentalProspect])
		if e != nil {
			return e
		}
		for i := range items {
			p, e := prospectToDomain(items[i])
			if e != nil {
				return e
			}
			out = append(out, p)
		}
		return nil
	})
	return out, err
}

var sortableProspectColumns = map[string]bool{
	"created_at": true, "updated_at": true, "email": true, "first_name": true,
	"last_name": true, "status": true, "application_submitted_at": true,
}

// Search runs the dynamic prospect search (raw pgx). Predicates mirror the GORM
// builder (equality, ILIKE, JSONB containment, budget/date ranges, free-text).
func (r *ProspectRepositoryImpl) Search(ctx context.Context, criteria rentalDomain.ProspectSearchCriteria) ([]*rentalDomain.Prospect, error) {
	clauses := []string{"tenant_id = $1"}
	args := []interface{}{criteria.TenantID.String()}
	add := func(cond string, val interface{}) {
		args = append(args, val)
		clauses = append(clauses, fmt.Sprintf(cond, len(args)))
	}
	addContains := func(col, val string) {
		args = append(args, val)
		clauses = append(clauses, searchsql.Contains(col, fmt.Sprintf("$%d", len(args))))
	}
	if criteria.Status != nil {
		add("status = $%d", string(*criteria.Status))
	}
	if criteria.Email != nil {
		addContains("email", *criteria.Email)
	}
	if criteria.Phone != nil {
		addContains("phone_number", *criteria.Phone)
	}
	if criteria.FirstName != nil {
		addContains("first_name", *criteria.FirstName)
	}
	if criteria.LastName != nil {
		addContains("last_name", *criteria.LastName)
	}
	if criteria.Source != nil {
		add("source = $%d", *criteria.Source)
	}
	if criteria.InterestedPropertyID != nil {
		add("interested_properties @> $%d", fmt.Sprintf(`["%s"]`, criteria.InterestedPropertyID.String()))
	}
	if criteria.MinBudget != nil {
		add("(budget_range->>'min')::bigint >= $%d", *criteria.MinBudget)
	}
	if criteria.MaxBudget != nil {
		add("(budget_range->>'max')::bigint <= $%d", *criteria.MaxBudget)
	}
	if criteria.CreatedAfter != nil {
		add("created_at >= $%d", *criteria.CreatedAfter)
	}
	if criteria.CreatedBefore != nil {
		add("created_at <= $%d", *criteria.CreatedBefore)
	}
	if criteria.ApplicationSubmittedAfter != nil {
		add("application_submitted_at >= $%d", *criteria.ApplicationSubmittedAfter)
	}
	if criteria.ApplicationSubmittedBefore != nil {
		add("application_submitted_at <= $%d", *criteria.ApplicationSubmittedBefore)
	}
	if criteria.DesiredMoveDateFrom != nil {
		add("desired_move_date >= $%d", *criteria.DesiredMoveDateFrom)
	}
	if criteria.DesiredMoveDateTo != nil {
		add("desired_move_date <= $%d", *criteria.DesiredMoveDateTo)
	}
	if criteria.SearchText != nil {
		args = append(args, *criteria.SearchText)
		clauses = append(clauses, searchsql.AnyContains([]string{"first_name", "last_name", "COALESCE(first_name, '') || ' ' || COALESCE(last_name, '')", "email"}, fmt.Sprintf("$%d", len(args))))
	}

	orderBy := "ORDER BY created_at DESC"
	if criteria.SortBy != "" && sortableProspectColumns[criteria.SortBy] {
		dir := "DESC"
		if criteria.SortOrder == "asc" {
			dir = "ASC"
		}
		orderBy = "ORDER BY " + criteria.SortBy + " " + dir
	}
	sqlText := "SELECT * FROM rental.prospects WHERE " + strings.Join(clauses, " AND ") + " " + orderBy
	if criteria.Limit > 0 {
		args = append(args, criteria.Limit)
		sqlText += fmt.Sprintf(" LIMIT $%d", len(args))
	}
	if criteria.Offset > 0 {
		args = append(args, criteria.Offset)
		sqlText += fmt.Sprintf(" OFFSET $%d", len(args))
	}
	return r.manyRaw(ctx, criteria.TenantID.String(), sqlText, args...)
}
