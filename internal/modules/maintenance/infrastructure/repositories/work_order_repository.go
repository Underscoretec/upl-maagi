package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/maintenance/domain"
	maintenancesqlc "maagi/internal/modules/maintenance/infrastructure/sqlc"
	maintenancedb "maagi/internal/modules/maintenance/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// workOrderRepository is the sqlc/pgx implementation of domain.WorkOrderRepository.
//
// maintenance.work_orders is FORCE row-level security, so every query runs inside
// database.InTenantTx bound to maintenancesqlc.NewQuerier(tx). The domain aggregate
// maps to a subset of the wide table; estimated_cost/actual_cost are Money-as-jsonb
// and the embedded RecurrencePattern is stored as flat columns. work_order_number
// carries a GLOBAL unique index.
type workOrderRepository struct {
	pool *pgxpool.Pool
}

// NewWorkOrderRepository creates a sqlc-backed work order repository over the pool.
func NewWorkOrderRepository(pool *pgxpool.Pool) domain.WorkOrderRepository {
	return &workOrderRepository{pool: pool}
}

func (r *workOrderRepository) tenant(ctx context.Context) string {
	return database.TenantFromContext(ctx)
}

func (r *workOrderRepository) collect(ctx context.Context, tenantID string, fn func(*maintenancedb.Queries) ([]maintenancedb.MaintenanceWorkOrder, error)) ([]*domain.WorkOrder, error) {
	var out []*domain.WorkOrder
	err := runInTenantTx(ctx, r.pool, tenantID, func(ctx context.Context, tx pgx.Tx) error {
		rows, e := fn(maintenancesqlc.NewQuerier(tx))
		if e != nil {
			return e
		}
		out = make([]*domain.WorkOrder, 0, len(rows))
		for i := range rows {
			w, me := workOrderRowToDomain(rows[i])
			if me != nil {
				return me
			}
			out = append(out, w)
		}
		return nil
	})
	return out, err
}

func (r *workOrderRepository) getOne(ctx context.Context, tenantID string, fn func(*maintenancedb.Queries) (maintenancedb.MaintenanceWorkOrder, error)) (*domain.WorkOrder, error) {
	var out *domain.WorkOrder
	err := runInTenantTx(ctx, r.pool, tenantID, func(ctx context.Context, tx pgx.Tx) error {
		row, e := fn(maintenancesqlc.NewQuerier(tx))
		if e != nil {
			return e
		}
		w, me := workOrderRowToDomain(row)
		if me != nil {
			return me
		}
		out = w
		return nil
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, sharedDomain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (r *workOrderRepository) count(ctx context.Context, tenantID string, fn func(*maintenancedb.Queries) (int64, error)) (int64, error) {
	var total int64
	err := runInTenantTx(ctx, r.pool, tenantID, func(ctx context.Context, tx pgx.Tx) error {
		n, e := fn(maintenancesqlc.NewQuerier(tx))
		if e != nil {
			return e
		}
		total = n
		return nil
	})
	return total, err
}

// --- CRUD -------------------------------------------------------------------

func (r *workOrderRepository) Create(ctx context.Context, w *domain.WorkOrder) error {
	params, err := workOrderCreateParams(w)
	if err != nil {
		return err
	}
	return runInTenantTx(ctx, r.pool, w.TenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		return maintenancesqlc.NewQuerier(tx).CreateWorkOrder(ctx, params)
	})
}

func (r *workOrderRepository) GetByID(ctx context.Context, id sharedDomain.ID) (*domain.WorkOrder, error) {
	return r.getOne(ctx, r.tenant(ctx), func(q *maintenancedb.Queries) (maintenancedb.MaintenanceWorkOrder, error) {
		return q.GetWorkOrderByID(ctx, idToPgUUID(id))
	})
}

func (r *workOrderRepository) GetByIDWithTenant(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.WorkOrder, error) {
	return r.getOne(ctx, tenantID.String(), func(q *maintenancedb.Queries) (maintenancedb.MaintenanceWorkOrder, error) {
		return q.GetWorkOrderByIDWithTenant(ctx, maintenancedb.GetWorkOrderByIDWithTenantParams{
			ID: idToPgUUID(id), TenantID: idToPgUUID(tenantID),
		})
	})
}

func (r *workOrderRepository) GetByMaintenanceRequest(ctx context.Context, requestID, tenantID sharedDomain.ID) (*domain.WorkOrder, error) {
	return r.getOne(ctx, tenantID.String(), func(q *maintenancedb.Queries) (maintenancedb.MaintenanceWorkOrder, error) {
		return q.GetWorkOrderByMaintenanceRequest(ctx, maintenancedb.GetWorkOrderByMaintenanceRequestParams{
			MaintenanceRequestID: idToPgUUID(requestID), TenantID: idToPgUUID(tenantID),
		})
	})
}

func (r *workOrderRepository) Update(ctx context.Context, w *domain.WorkOrder) error {
	params, err := workOrderUpdateParams(w)
	if err != nil {
		return err
	}
	tenant := w.TenantID.String()
	if w.TenantID.IsEmpty() {
		tenant = r.tenant(ctx)
	}
	return runInTenantTx(ctx, r.pool, tenant, func(ctx context.Context, tx pgx.Tx) error {
		_, e := maintenancesqlc.NewQuerier(tx).UpdateWorkOrder(ctx, params)
		return e
	})
}

func (r *workOrderRepository) Delete(ctx context.Context, id sharedDomain.ID) error {
	return runInTenantTx(ctx, r.pool, r.tenant(ctx), func(ctx context.Context, tx pgx.Tx) error {
		_, e := maintenancesqlc.NewQuerier(tx).DeleteWorkOrder(ctx, idToPgUUID(id))
		return e
	})
}

// --- finders ----------------------------------------------------------------

func (r *workOrderRepository) FindByProperty(ctx context.Context, propertyID, tenantID sharedDomain.ID) ([]*domain.WorkOrder, error) {
	return r.collect(ctx, tenantID.String(), func(q *maintenancedb.Queries) ([]maintenancedb.MaintenanceWorkOrder, error) {
		return q.FindWorkOrdersByProperty(ctx, maintenancedb.FindWorkOrdersByPropertyParams{PropertyID: idToPgUUID(propertyID), TenantID: idToPgUUID(tenantID)})
	})
}

func (r *workOrderRepository) FindByContractor(ctx context.Context, contractorID, tenantID sharedDomain.ID) ([]*domain.WorkOrder, error) {
	return r.collect(ctx, tenantID.String(), func(q *maintenancedb.Queries) ([]maintenancedb.MaintenanceWorkOrder, error) {
		return q.FindWorkOrdersByContractor(ctx, maintenancedb.FindWorkOrdersByContractorParams{ContractorID: idToPgUUID(contractorID), TenantID: idToPgUUID(tenantID)})
	})
}

func (r *workOrderRepository) FindByStatus(ctx context.Context, status domain.WorkOrderStatus, tenantID sharedDomain.ID) ([]*domain.WorkOrder, error) {
	return r.collect(ctx, tenantID.String(), func(q *maintenancedb.Queries) ([]maintenancedb.MaintenanceWorkOrder, error) {
		return q.FindWorkOrdersByStatus(ctx, maintenancedb.FindWorkOrdersByStatusParams{Status: pgText(string(status)), TenantID: idToPgUUID(tenantID)})
	})
}

func (r *workOrderRepository) FindByType(ctx context.Context, t domain.WorkOrderType, tenantID sharedDomain.ID) ([]*domain.WorkOrder, error) {
	return r.collect(ctx, tenantID.String(), func(q *maintenancedb.Queries) ([]maintenancedb.MaintenanceWorkOrder, error) {
		return q.FindWorkOrdersByType(ctx, maintenancedb.FindWorkOrdersByTypeParams{Type: string(t), TenantID: idToPgUUID(tenantID)})
	})
}

func (r *workOrderRepository) FindByCategory(ctx context.Context, category domain.MaintenanceCategory, tenantID sharedDomain.ID) ([]*domain.WorkOrder, error) {
	return r.collect(ctx, tenantID.String(), func(q *maintenancedb.Queries) ([]maintenancedb.MaintenanceWorkOrder, error) {
		return q.FindWorkOrdersByCategory(ctx, maintenancedb.FindWorkOrdersByCategoryParams{Category: string(category), TenantID: idToPgUUID(tenantID)})
	})
}

func (r *workOrderRepository) FindByPriority(ctx context.Context, priority domain.MaintenancePriority, tenantID sharedDomain.ID) ([]*domain.WorkOrder, error) {
	return r.collect(ctx, tenantID.String(), func(q *maintenancedb.Queries) ([]maintenancedb.MaintenanceWorkOrder, error) {
		return q.FindWorkOrdersByPriority(ctx, maintenancedb.FindWorkOrdersByPriorityParams{Priority: pgText(string(priority)), TenantID: idToPgUUID(tenantID)})
	})
}

func (r *workOrderRepository) FindPendingWorkOrders(ctx context.Context, tenantID sharedDomain.ID) ([]*domain.WorkOrder, error) {
	return r.FindByStatus(ctx, domain.WorkOrderStatusPending, tenantID)
}

func (r *workOrderRepository) FindAssignedWorkOrders(ctx context.Context, tenantID sharedDomain.ID) ([]*domain.WorkOrder, error) {
	return r.FindByStatus(ctx, domain.WorkOrderStatusAssigned, tenantID)
}

func (r *workOrderRepository) FindInProgressWorkOrders(ctx context.Context, tenantID sharedDomain.ID) ([]*domain.WorkOrder, error) {
	return r.FindByStatus(ctx, domain.WorkOrderStatusInProgress, tenantID)
}

func (r *workOrderRepository) FindOnHoldWorkOrders(ctx context.Context, tenantID sharedDomain.ID) ([]*domain.WorkOrder, error) {
	return r.FindByStatus(ctx, domain.WorkOrderStatusOnHold, tenantID)
}

func (r *workOrderRepository) FindOverdueWorkOrders(ctx context.Context, tenantID sharedDomain.ID) ([]*domain.WorkOrder, error) {
	return r.collect(ctx, tenantID.String(), func(q *maintenancedb.Queries) ([]maintenancedb.MaintenanceWorkOrder, error) {
		return q.FindOverdueWorkOrders(ctx, idToPgUUID(tenantID))
	})
}

func (r *workOrderRepository) FindScheduledForDateRange(ctx context.Context, startDate, endDate time.Time, tenantID sharedDomain.ID) ([]*domain.WorkOrder, error) {
	return r.collect(ctx, tenantID.String(), func(q *maintenancedb.Queries) ([]maintenancedb.MaintenanceWorkOrder, error) {
		return q.FindWorkOrdersScheduledForRange(ctx, maintenancedb.FindWorkOrdersScheduledForRangeParams{
			StartDate: pgTimestamptz(startDate), EndDate: pgTimestamptz(endDate), TenantID: idToPgUUID(tenantID),
		})
	})
}

func (r *workOrderRepository) FindByScheduledDate(ctx context.Context, date time.Time, tenantID sharedDomain.ID) ([]*domain.WorkOrder, error) {
	start := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, date.Location())
	end := start.Add(24*time.Hour - time.Nanosecond)
	return r.FindScheduledForDateRange(ctx, start, end, tenantID)
}

func (r *workOrderRepository) FindUnscheduledWorkOrders(ctx context.Context, tenantID sharedDomain.ID) ([]*domain.WorkOrder, error) {
	return r.collect(ctx, tenantID.String(), func(q *maintenancedb.Queries) ([]maintenancedb.MaintenanceWorkOrder, error) {
		return q.FindUnscheduledWorkOrders(ctx, idToPgUUID(tenantID))
	})
}

func (r *workOrderRepository) FindByDateRange(ctx context.Context, startDate, endDate time.Time, tenantID sharedDomain.ID) ([]*domain.WorkOrder, error) {
	return r.collect(ctx, tenantID.String(), func(q *maintenancedb.Queries) ([]maintenancedb.MaintenanceWorkOrder, error) {
		return q.FindWorkOrdersByDateRange(ctx, maintenancedb.FindWorkOrdersByDateRangeParams{
			StartDate: pgTimestamptz(startDate), EndDate: pgTimestamptz(endDate), TenantID: idToPgUUID(tenantID),
		})
	})
}

func (r *workOrderRepository) FindRecurringWorkOrders(ctx context.Context, tenantID sharedDomain.ID) ([]*domain.WorkOrder, error) {
	return r.collect(ctx, tenantID.String(), func(q *maintenancedb.Queries) ([]maintenancedb.MaintenanceWorkOrder, error) {
		return q.FindRecurringWorkOrders(ctx, idToPgUUID(tenantID))
	})
}

func (r *workOrderRepository) FindByParentWorkOrder(ctx context.Context, parentWorkOrderID, tenantID sharedDomain.ID) ([]*domain.WorkOrder, error) {
	return r.collect(ctx, tenantID.String(), func(q *maintenancedb.Queries) ([]maintenancedb.MaintenanceWorkOrder, error) {
		return q.FindWorkOrdersByParent(ctx, maintenancedb.FindWorkOrdersByParentParams{ParentWorkOrderID: idToPgUUID(parentWorkOrderID), TenantID: idToPgUUID(tenantID)})
	})
}

func (r *workOrderRepository) FindDueForRecurrence(ctx context.Context, tenantID sharedDomain.ID) ([]*domain.WorkOrder, error) {
	return r.collect(ctx, tenantID.String(), func(q *maintenancedb.Queries) ([]maintenancedb.MaintenanceWorkOrder, error) {
		return q.FindWorkOrdersDueForRecurrence(ctx, idToPgUUID(tenantID))
	})
}

func (r *workOrderRepository) FindCompletedInRange(ctx context.Context, startDate, endDate time.Time, tenantID sharedDomain.ID) ([]*domain.WorkOrder, error) {
	return r.collect(ctx, tenantID.String(), func(q *maintenancedb.Queries) ([]maintenancedb.MaintenanceWorkOrder, error) {
		return q.FindWorkOrdersCompletedInRange(ctx, maintenancedb.FindWorkOrdersCompletedInRangeParams{
			StartDate: pgTimestamptz(startDate), EndDate: pgTimestamptz(endDate), TenantID: idToPgUUID(tenantID),
		})
	})
}

func (r *workOrderRepository) FindRequiringQualityReview(ctx context.Context, tenantID sharedDomain.ID) ([]*domain.WorkOrder, error) {
	return r.collect(ctx, tenantID.String(), func(q *maintenancedb.Queries) ([]maintenancedb.MaintenanceWorkOrder, error) {
		return q.FindWorkOrdersRequiringQualityReview(ctx, idToPgUUID(tenantID))
	})
}

func (r *workOrderRepository) FindByQualityRating(ctx context.Context, minRating, maxRating int, tenantID sharedDomain.ID) ([]*domain.WorkOrder, error) {
	return r.collect(ctx, tenantID.String(), func(q *maintenancedb.Queries) ([]maintenancedb.MaintenanceWorkOrder, error) {
		return q.FindWorkOrdersByQualityRating(ctx, maintenancedb.FindWorkOrdersByQualityRatingParams{
			MinRating: pgInt4(minRating), MaxRating: pgInt4(maxRating), TenantID: idToPgUUID(tenantID),
		})
	})
}

func (r *workOrderRepository) FindRequiringFollowUp(ctx context.Context, tenantID sharedDomain.ID) ([]*domain.WorkOrder, error) {
	return r.collect(ctx, tenantID.String(), func(q *maintenancedb.Queries) ([]maintenancedb.MaintenanceWorkOrder, error) {
		return q.FindWorkOrdersRequiringFollowUp(ctx, idToPgUUID(tenantID))
	})
}

func (r *workOrderRepository) FindRequiringBudgetApproval(ctx context.Context, tenantID sharedDomain.ID) ([]*domain.WorkOrder, error) {
	return r.collect(ctx, tenantID.String(), func(q *maintenancedb.Queries) ([]maintenancedb.MaintenanceWorkOrder, error) {
		return q.FindWorkOrdersRequiringBudgetApproval(ctx, idToPgUUID(tenantID))
	})
}

func (r *workOrderRepository) FindBudgetApproved(ctx context.Context, tenantID sharedDomain.ID) ([]*domain.WorkOrder, error) {
	return r.collect(ctx, tenantID.String(), func(q *maintenancedb.Queries) ([]maintenancedb.MaintenanceWorkOrder, error) {
		return q.FindWorkOrdersBudgetApproved(ctx, idToPgUUID(tenantID))
	})
}

// FindByCostRange queries the estimated_cost jsonb (amount/currency).
func (r *workOrderRepository) FindByCostRange(ctx context.Context, minCost, maxCost int64, currency string, tenantID sharedDomain.ID) ([]*domain.WorkOrder, error) {
	return r.collect(ctx, tenantID.String(), func(q *maintenancedb.Queries) ([]maintenancedb.MaintenanceWorkOrder, error) {
		return q.FindWorkOrdersByCostRange(ctx, maintenancedb.FindWorkOrdersByCostRangeParams{
			MinCost: minCost, MaxCost: maxCost, Currency: currency, TenantID: idToPgUUID(tenantID),
		})
	})
}

func (r *workOrderRepository) FindWarrantyWork(ctx context.Context, tenantID sharedDomain.ID) ([]*domain.WorkOrder, error) {
	return r.collect(ctx, tenantID.String(), func(q *maintenancedb.Queries) ([]maintenancedb.MaintenanceWorkOrder, error) {
		return q.FindWarrantyWorkOrders(ctx, idToPgUUID(tenantID))
	})
}

func (r *workOrderRepository) FindExpiringWarranties(ctx context.Context, withinDays int, tenantID sharedDomain.ID) ([]*domain.WorkOrder, error) {
	cutoff := time.Now().AddDate(0, 0, withinDays)
	return r.collect(ctx, tenantID.String(), func(q *maintenancedb.Queries) ([]maintenancedb.MaintenanceWorkOrder, error) {
		return q.FindWorkOrdersExpiringWarranties(ctx, maintenancedb.FindWorkOrdersExpiringWarrantiesParams{
			Cutoff: pgTimestamptz(cutoff), TenantID: idToPgUUID(tenantID),
		})
	})
}

func (r *workOrderRepository) GetNextSequenceNumber(ctx context.Context, category domain.MaintenanceCategory, tenantID sharedDomain.ID) (int, error) {
	n, err := r.count(ctx, tenantID.String(), func(q *maintenancedb.Queries) (int64, error) {
		return q.CountWorkOrdersByCategory(ctx, maintenancedb.CountWorkOrdersByCategoryParams{Category: string(category), TenantID: idToPgUUID(tenantID)})
	})
	if err != nil {
		return 0, err
	}
	return int(n + 1), nil
}

func (r *workOrderRepository) List(ctx context.Context, tenantID sharedDomain.ID, offset, limit int) ([]*domain.WorkOrder, error) {
	return r.collect(ctx, tenantID.String(), func(q *maintenancedb.Queries) ([]maintenancedb.MaintenanceWorkOrder, error) {
		return q.ListWorkOrders(ctx, maintenancedb.ListWorkOrdersParams{
			TenantID: idToPgUUID(tenantID), Lim: limitOrNull(limit), Off: offsetOrNull(offset),
		})
	})
}

func (r *workOrderRepository) Count(ctx context.Context, tenantID sharedDomain.ID) (int64, error) {
	return r.count(ctx, tenantID.String(), func(q *maintenancedb.Queries) (int64, error) {
		return q.CountWorkOrders(ctx, idToPgUUID(tenantID))
	})
}

func (r *workOrderRepository) CountByStatus(ctx context.Context, status domain.WorkOrderStatus, tenantID sharedDomain.ID) (int64, error) {
	return r.count(ctx, tenantID.String(), func(q *maintenancedb.Queries) (int64, error) {
		return q.CountWorkOrdersByStatus(ctx, maintenancedb.CountWorkOrdersByStatusParams{Status: pgText(string(status)), TenantID: idToPgUUID(tenantID)})
	})
}

func (r *workOrderRepository) CountByContractor(ctx context.Context, contractorID, tenantID sharedDomain.ID) (int64, error) {
	return r.count(ctx, tenantID.String(), func(q *maintenancedb.Queries) (int64, error) {
		return q.CountWorkOrdersByContractor(ctx, maintenancedb.CountWorkOrdersByContractorParams{ContractorID: idToPgUUID(contractorID), TenantID: idToPgUUID(tenantID)})
	})
}

// Search binds the dynamic filters via narg/COALESCE; cost filters use the
// estimated_cost/actual_cost jsonb.
func (r *workOrderRepository) Search(ctx context.Context, criteria domain.WorkOrderSearchCriteria) ([]*domain.WorkOrder, error) {
	params := maintenancedb.SearchWorkOrdersParams{
		TenantID: idToPgUUID(criteria.TenantID),
		Lim:      limitOrNull(criteria.Limit),
		Off:      offsetOrNull(criteria.Offset),
	}
	if criteria.MaintenanceRequestID != nil {
		params.MaintenanceRequestID = idToPgUUID(*criteria.MaintenanceRequestID)
	}
	if criteria.PropertyID != nil {
		params.PropertyID = idToPgUUID(*criteria.PropertyID)
	}
	if criteria.ContractorID != nil {
		params.ContractorID = idToPgUUID(*criteria.ContractorID)
	}
	if criteria.Status != nil {
		params.Status = pgText(string(*criteria.Status))
	}
	if criteria.Type != nil {
		params.Type = pgText(string(*criteria.Type))
	}
	if criteria.Category != nil {
		params.Category = pgText(string(*criteria.Category))
	}
	if criteria.Priority != nil {
		params.Priority = pgText(string(*criteria.Priority))
	}
	if criteria.ScheduledStartAfter != nil {
		params.ScheduledStartAfter = pgTimestamptz(*criteria.ScheduledStartAfter)
	}
	if criteria.ScheduledStartBefore != nil {
		params.ScheduledStartBefore = pgTimestamptz(*criteria.ScheduledStartBefore)
	}
	if criteria.ScheduledEndAfter != nil {
		params.ScheduledEndAfter = pgTimestamptz(*criteria.ScheduledEndAfter)
	}
	if criteria.ScheduledEndBefore != nil {
		params.ScheduledEndBefore = pgTimestamptz(*criteria.ScheduledEndBefore)
	}
	if criteria.CompletedAfter != nil {
		params.CompletedAfter = pgTimestamptz(*criteria.CompletedAfter)
	}
	if criteria.CompletedBefore != nil {
		params.CompletedBefore = pgTimestamptz(*criteria.CompletedBefore)
	}
	params.MinEst = pgInt8Ptr(criteria.MinEstimatedCost)
	params.MaxEst = pgInt8Ptr(criteria.MaxEstimatedCost)
	params.MinAct = pgInt8Ptr(criteria.MinActualCost)
	params.MaxAct = pgInt8Ptr(criteria.MaxActualCost)
	if criteria.Currency != "" {
		params.Currency = pgText(criteria.Currency)
	}
	if criteria.OverdueOnly {
		params.Overdue = pgBool(true)
	}
	if criteria.UnscheduledOnly {
		params.Unscheduled = pgBool(true)
	}
	if criteria.RequiringApproval {
		params.ReqApproval = pgBool(true)
	}
	if criteria.BudgetApproved != nil {
		params.BudgetApproved = pgBool(*criteria.BudgetApproved)
	}
	if criteria.IsRecurring != nil {
		params.IsRecurring = pgBool(*criteria.IsRecurring)
	}
	if criteria.RequiringFollowUp {
		params.ReqFollowUp = pgBool(true)
	}
	if criteria.RequiringQualityReview {
		params.ReqQualityReview = pgBool(true)
	}
	params.MinQuality = pgInt4Ptr(criteria.MinQualityRating)
	params.MaxQuality = pgInt4Ptr(criteria.MaxQualityRating)
	if criteria.WithWarranty != nil {
		params.WithWarranty = pgBool(*criteria.WithWarranty)
	}
	if criteria.WarrantyExpiring != nil {
		params.WarrantyCutoff = pgTimestamptz(time.Now().AddDate(0, 0, *criteria.WarrantyExpiring))
	}
	if criteria.SearchText != nil {
		params.Search = pgText("%" + *criteria.SearchText + "%")
	}
	if criteria.SortBy != "" {
		params.SortBy = pgText(criteria.SortBy)
		params.SortDir = pgText(sortDir(criteria.SortOrder))
	}

	return r.collect(ctx, criteria.TenantID.String(), func(q *maintenancedb.Queries) ([]maintenancedb.MaintenanceWorkOrder, error) {
		return q.SearchWorkOrders(ctx, params)
	})
}

// --- params (domain -> sqlc) ------------------------------------------------

func idPtrToPgUUID(id *sharedDomain.ID) pgtype.UUID {
	if id == nil {
		return pgtype.UUID{}
	}
	return idToPgUUID(*id)
}

// pgInt8Ptr encodes an optional int64 into a nullable bigint param (nil ⇒ NULL).
func pgInt8Ptr(i *int64) pgtype.Int8 {
	if i == nil {
		return pgtype.Int8{}
	}
	return pgtype.Int8{Int64: *i, Valid: true}
}

// workOrderMutableParams assembles the shared insert/update column values from a
// work order, including the flattened recurrence pattern.
type workOrderMutable struct {
	estCost, actCost, materials, before, after, docs []byte
	freq                                             pgtype.Text
	interval, dow, dom, moy, maxOcc                  pgtype.Int4
	endDate                                          pgtype.Timestamptz
}

func workOrderMutableValues(w *domain.WorkOrder) (workOrderMutable, error) {
	var m workOrderMutable
	var err error
	if m.estCost, err = json.Marshal(w.EstimatedCost); err != nil {
		return m, wrap("estimated_cost", err)
	}
	if w.ActualCost != nil {
		if m.actCost, err = json.Marshal(w.ActualCost); err != nil {
			return m, wrap("actual_cost", err)
		}
	}
	if m.materials, err = marshalSliceNullable(w.MaterialsUsed); err != nil {
		return m, wrap("materials_used", err)
	}
	if m.before, err = marshalSliceNullable(w.BeforeImages); err != nil {
		return m, wrap("before_images", err)
	}
	if m.after, err = marshalSliceNullable(w.AfterImages); err != nil {
		return m, wrap("after_images", err)
	}
	if m.docs, err = marshalSliceNullable(w.DocumentURLs); err != nil {
		return m, wrap("documents", err)
	}
	if w.RecurrencePattern != nil {
		rp := w.RecurrencePattern
		m.freq = pgText(string(rp.Frequency))
		m.interval = pgInt4(rp.Interval)
		m.dow = pgInt4Ptr(rp.DayOfWeek)
		m.dom = pgInt4Ptr(rp.DayOfMonth)
		m.moy = pgInt4Ptr(rp.MonthOfYear)
		m.maxOcc = pgInt4Ptr(rp.MaxOccurrences)
		m.endDate = pgTimestamptzPtr(rp.EndDate)
	}
	return m, nil
}

func workOrderCreateParams(w *domain.WorkOrder) (maintenancedb.CreateWorkOrderParams, error) {
	m, err := workOrderMutableValues(w)
	if err != nil {
		return maintenancedb.CreateWorkOrderParams{}, err
	}
	createdAt := w.CreatedAt
	if createdAt.IsZero() {
		createdAt = time.Now().UTC()
	}
	updatedAt := w.UpdatedAt
	if updatedAt.IsZero() {
		updatedAt = createdAt
	}
	return maintenancedb.CreateWorkOrderParams{
		ID:                   idToPgUUID(w.ID),
		TenantID:             idToPgUUID(w.TenantID),
		CreatedAt:            pgTimestamptz(createdAt),
		UpdatedAt:            pgTimestamptz(updatedAt),
		CreatedBy:            idToPgUUID(w.CreatedBy),
		UpdatedBy:            idToPgUUID(w.UpdatedBy),
		WorkOrderNumber:      w.WorkOrderNumber,
		MaintenanceRequestID: idToPgUUID(w.MaintenanceRequestID),
		PropertyID:           idToPgUUID(w.PropertyID),
		Title:                w.Title,
		Description:          w.Description,
		Category:             string(w.Category),
		Priority:             pgText(string(w.Priority)),
		Status:               pgText(string(w.Status)),
		Type:                 string(w.Type),
		ContractorID:         idPtrToPgUUID(w.ContractorID),
		AssignedAt:           pgTimestamptzPtr(w.AssignedAt),
		AssignedBy:           idPtrToPgUUID(w.AssignedBy),
		ScheduledStartDate:   pgTimestamptzPtr(w.ScheduledStartDate),
		ScheduledEndDate:     pgTimestamptzPtr(w.ScheduledEndDate),
		ActualStartDate:      pgTimestamptzPtr(w.ActualStartDate),
		ActualEndDate:        pgTimestamptzPtr(w.ActualEndDate),
		EstimatedCost:        m.estCost,
		ActualCost:           m.actCost,
		BudgetApproved:       pgBool(w.BudgetApproved),
		ApprovedBy:           idPtrToPgUUID(w.ApprovedBy),
		ApprovedAt:           pgTimestamptzPtr(w.ApprovedAt),
		Location:             pgTextPtrEmpty(w.Location),
		AccessInstructions:   pgTextPtrEmpty(w.AccessInstructions),
		ContactPerson:        pgTextPtrEmpty(w.ContactPerson),
		ContactPhone:         pgTextPtrEmpty(w.ContactPhone),
		WorkPerformed:        pgTextPtrEmpty(w.WorkPerformed),
		MaterialsUsed:        m.materials,
		CompletionNotes:      pgTextPtrEmpty(w.CompletionNotes),
		QualityRating:        pgInt4Ptr(w.QualityRating),
		QualityNotes:         pgTextPtrEmpty(w.QualityNotes),
		FollowUpRequired:     pgBool(w.FollowUpRequired),
		FollowUpDate:         pgTimestamptzPtr(w.FollowUpDate),
		FollowUpNotes:        pgTextPtrEmpty(w.FollowUpNotes),
		WarrantyPeriod:       pgInt4Ptr(w.WarrantyPeriod),
		WarrantyExpiry:       pgTimestamptzPtr(w.WarrantyExpiry),
		WarrantyNotes:        pgTextPtrEmpty(w.WarrantyNotes),
		BeforeImages:         m.before,
		AfterImages:          m.after,
		Documents:            m.docs,
		IsRecurring:          pgBool(w.IsRecurring),
		NextScheduledDate:    pgTimestamptzPtr(w.NextScheduledDate),
		ParentWorkOrderID:    idPtrToPgUUID(w.ParentWorkOrderID),
		Frequency:            m.freq,
		Interval:             m.interval,
		DayOfWeek:            m.dow,
		DayOfMonth:           m.dom,
		MonthOfYear:          m.moy,
		EndDate:              m.endDate,
		MaxOccurrences:       m.maxOcc,
	}, nil
}

func workOrderUpdateParams(w *domain.WorkOrder) (maintenancedb.UpdateWorkOrderParams, error) {
	m, err := workOrderMutableValues(w)
	if err != nil {
		return maintenancedb.UpdateWorkOrderParams{}, err
	}
	return maintenancedb.UpdateWorkOrderParams{
		ID:                   idToPgUUID(w.ID),
		UpdatedAt:            pgTimestamptz(time.Now().UTC()),
		UpdatedBy:            idToPgUUID(w.UpdatedBy),
		WorkOrderNumber:      w.WorkOrderNumber,
		MaintenanceRequestID: idToPgUUID(w.MaintenanceRequestID),
		PropertyID:           idToPgUUID(w.PropertyID),
		Title:                w.Title,
		Description:          w.Description,
		Category:             string(w.Category),
		Priority:             pgText(string(w.Priority)),
		Status:               pgText(string(w.Status)),
		Type:                 string(w.Type),
		ContractorID:         idPtrToPgUUID(w.ContractorID),
		AssignedAt:           pgTimestamptzPtr(w.AssignedAt),
		AssignedBy:           idPtrToPgUUID(w.AssignedBy),
		ScheduledStartDate:   pgTimestamptzPtr(w.ScheduledStartDate),
		ScheduledEndDate:     pgTimestamptzPtr(w.ScheduledEndDate),
		ActualStartDate:      pgTimestamptzPtr(w.ActualStartDate),
		ActualEndDate:        pgTimestamptzPtr(w.ActualEndDate),
		EstimatedCost:        m.estCost,
		ActualCost:           m.actCost,
		BudgetApproved:       pgBool(w.BudgetApproved),
		ApprovedBy:           idPtrToPgUUID(w.ApprovedBy),
		ApprovedAt:           pgTimestamptzPtr(w.ApprovedAt),
		Location:             pgTextPtrEmpty(w.Location),
		AccessInstructions:   pgTextPtrEmpty(w.AccessInstructions),
		ContactPerson:        pgTextPtrEmpty(w.ContactPerson),
		ContactPhone:         pgTextPtrEmpty(w.ContactPhone),
		WorkPerformed:        pgTextPtrEmpty(w.WorkPerformed),
		MaterialsUsed:        m.materials,
		CompletionNotes:      pgTextPtrEmpty(w.CompletionNotes),
		QualityRating:        pgInt4Ptr(w.QualityRating),
		QualityNotes:         pgTextPtrEmpty(w.QualityNotes),
		FollowUpRequired:     pgBool(w.FollowUpRequired),
		FollowUpDate:         pgTimestamptzPtr(w.FollowUpDate),
		FollowUpNotes:        pgTextPtrEmpty(w.FollowUpNotes),
		WarrantyPeriod:       pgInt4Ptr(w.WarrantyPeriod),
		WarrantyExpiry:       pgTimestamptzPtr(w.WarrantyExpiry),
		WarrantyNotes:        pgTextPtrEmpty(w.WarrantyNotes),
		BeforeImages:         m.before,
		AfterImages:          m.after,
		Documents:            m.docs,
		IsRecurring:          pgBool(w.IsRecurring),
		NextScheduledDate:    pgTimestamptzPtr(w.NextScheduledDate),
		ParentWorkOrderID:    idPtrToPgUUID(w.ParentWorkOrderID),
		Frequency:            m.freq,
		Interval:             m.interval,
		DayOfWeek:            m.dow,
		DayOfMonth:           m.dom,
		MonthOfYear:          m.moy,
		EndDate:              m.endDate,
		MaxOccurrences:       m.maxOcc,
	}, nil
}

// --- row -> domain ----------------------------------------------------------

func workOrderRowToDomain(r maintenancedb.MaintenanceWorkOrder) (*domain.WorkOrder, error) {
	w := &domain.WorkOrder{
		WorkOrderNumber:      r.WorkOrderNumber,
		MaintenanceRequestID: pgUUIDToID(r.MaintenanceRequestID),
		PropertyID:           pgUUIDToID(r.PropertyID),
		Title:                r.Title,
		Description:          r.Description,
		Category:             domain.MaintenanceCategory(r.Category),
		Priority:             domain.MaintenancePriority(pgTextVal(r.Priority)),
		Status:               domain.WorkOrderStatus(pgTextVal(r.Status)),
		Type:                 domain.WorkOrderType(r.Type),
		ContractorID:         pgUUIDToIDPtr(r.ContractorID),
		AssignedAt:           timePtrFromTz(r.AssignedAt),
		AssignedBy:           pgUUIDToIDPtr(r.AssignedBy),
		ScheduledStartDate:   timePtrFromTz(r.ScheduledStartDate),
		ScheduledEndDate:     timePtrFromTz(r.ScheduledEndDate),
		ActualStartDate:      timePtrFromTz(r.ActualStartDate),
		ActualEndDate:        timePtrFromTz(r.ActualEndDate),
		BudgetApproved:       pgBoolVal(r.BudgetApproved),
		ApprovedBy:           pgUUIDToIDPtr(r.ApprovedBy),
		ApprovedAt:           timePtrFromTz(r.ApprovedAt),
		Location:             pgTextVal(r.Location),
		AccessInstructions:   pgTextVal(r.AccessInstructions),
		ContactPerson:        pgTextVal(r.ContactPerson),
		ContactPhone:         pgTextVal(r.ContactPhone),
		WorkPerformed:        pgTextVal(r.WorkPerformed),
		CompletionNotes:      pgTextVal(r.CompletionNotes),
		QualityRating:        intPtrFromPg(r.QualityRating),
		QualityNotes:         pgTextVal(r.QualityNotes),
		FollowUpRequired:     pgBoolVal(r.FollowUpRequired),
		FollowUpDate:         timePtrFromTz(r.FollowUpDate),
		FollowUpNotes:        pgTextVal(r.FollowUpNotes),
		WarrantyPeriod:       intPtrFromPg(r.WarrantyPeriod),
		WarrantyExpiry:       timePtrFromTz(r.WarrantyExpiry),
		WarrantyNotes:        pgTextVal(r.WarrantyNotes),
		IsRecurring:          pgBoolVal(r.IsRecurring),
		NextScheduledDate:    timePtrFromTz(r.NextScheduledDate),
		ParentWorkOrderID:    pgUUIDToIDPtr(r.ParentWorkOrderID),
	}
	w.ID = pgUUIDToID(r.ID)
	w.TenantID = pgUUIDToID(r.TenantID)
	w.CreatedAt = timeFromTz(r.CreatedAt)
	w.UpdatedAt = timeFromTz(r.UpdatedAt)
	w.CreatedBy = pgUUIDToID(r.CreatedBy)
	w.UpdatedBy = pgUUIDToID(r.UpdatedBy)

	if len(r.EstimatedCost) > 0 && string(r.EstimatedCost) != "null" {
		if err := json.Unmarshal(r.EstimatedCost, &w.EstimatedCost); err != nil {
			return nil, wrap("estimated_cost", err)
		}
	}
	if len(r.ActualCost) > 0 && string(r.ActualCost) != "null" {
		var m sharedDomain.Money
		if err := json.Unmarshal(r.ActualCost, &m); err != nil {
			return nil, wrap("actual_cost", err)
		}
		w.ActualCost = &m
	}
	if err := unmarshalSlice(r.MaterialsUsed, &w.MaterialsUsed); err != nil {
		return nil, wrap("materials_used", err)
	}
	if err := unmarshalSlice(r.BeforeImages, &w.BeforeImages); err != nil {
		return nil, wrap("before_images", err)
	}
	if err := unmarshalSlice(r.AfterImages, &w.AfterImages); err != nil {
		return nil, wrap("after_images", err)
	}
	if err := unmarshalSlice(r.Documents, &w.DocumentURLs); err != nil {
		return nil, wrap("documents", err)
	}

	// Reconstruct embedded recurrence pattern when a frequency is present.
	if r.Frequency.Valid && r.Frequency.String != "" {
		w.RecurrencePattern = &domain.RecurrencePattern{
			Frequency:      domain.RecurrenceFrequency(r.Frequency.String),
			Interval:       pgInt4Val(r.Interval),
			DayOfWeek:      intPtrFromPg(r.DayOfWeek),
			DayOfMonth:     intPtrFromPg(r.DayOfMonth),
			MonthOfYear:    intPtrFromPg(r.MonthOfYear),
			EndDate:        timePtrFromTz(r.EndDate),
			MaxOccurrences: intPtrFromPg(r.MaxOccurrences),
		}
	}
	return w, nil
}
