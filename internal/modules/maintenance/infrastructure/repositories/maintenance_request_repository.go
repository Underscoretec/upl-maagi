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

// maintenanceRequestRepository is the sqlc/pgx implementation of
// domain.MaintenanceRequestRepository.
//
// maintenance.maintenance_requests is FORCE row-level security, so every query
// runs inside database.InTenantTx bound to maintenancesqlc.NewQuerier(tx). The
// domain aggregate maps to the UNPREFIXED columns (the parallel contact_info_*/
// initial_assessment_*/recurrence_pattern_*/warranty_details_*/preferred_time_slot_*
// columns are never read/written). estimated_cost/actual_cost are Money-as-jsonb;
// embedded VOs are stored as flat columns, presence-detected on read.
type maintenanceRequestRepository struct {
	pool *pgxpool.Pool
}

// NewMaintenanceRequestRepository creates a sqlc-backed maintenance request repository.
func NewMaintenanceRequestRepository(pool *pgxpool.Pool) domain.MaintenanceRequestRepository {
	return &maintenanceRequestRepository{pool: pool}
}

func (r *maintenanceRequestRepository) tenant(ctx context.Context) string {
	return database.TenantFromContext(ctx)
}

func (r *maintenanceRequestRepository) collect(ctx context.Context, tenantID string, fn func(*maintenancedb.Queries) ([]maintenancedb.MaintenanceMaintenanceRequest, error)) ([]*domain.MaintenanceRequest, error) {
	var out []*domain.MaintenanceRequest
	err := runInTenantTx(ctx, r.pool, tenantID, func(ctx context.Context, tx pgx.Tx) error {
		rows, e := fn(maintenancesqlc.NewQuerier(tx))
		if e != nil {
			return e
		}
		out = make([]*domain.MaintenanceRequest, 0, len(rows))
		for i := range rows {
			m, me := mrRowToDomain(rows[i])
			if me != nil {
				return me
			}
			out = append(out, m)
		}
		return nil
	})
	return out, err
}

func (r *maintenanceRequestRepository) getOne(ctx context.Context, tenantID string, fn func(*maintenancedb.Queries) (maintenancedb.MaintenanceMaintenanceRequest, error)) (*domain.MaintenanceRequest, error) {
	var out *domain.MaintenanceRequest
	err := runInTenantTx(ctx, r.pool, tenantID, func(ctx context.Context, tx pgx.Tx) error {
		row, e := fn(maintenancesqlc.NewQuerier(tx))
		if e != nil {
			return e
		}
		m, me := mrRowToDomain(row)
		if me != nil {
			return me
		}
		out = m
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

func (r *maintenanceRequestRepository) count(ctx context.Context, tenantID string, fn func(*maintenancedb.Queries) (int64, error)) (int64, error) {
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

func (r *maintenanceRequestRepository) Create(ctx context.Context, m *domain.MaintenanceRequest) error {
	params, err := mrCreateParams(m)
	if err != nil {
		return err
	}
	return runInTenantTx(ctx, r.pool, m.TenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		return maintenancesqlc.NewQuerier(tx).CreateMaintenanceRequest(ctx, params)
	})
}

func (r *maintenanceRequestRepository) GetByID(ctx context.Context, id sharedDomain.ID) (*domain.MaintenanceRequest, error) {
	return r.getOne(ctx, r.tenant(ctx), func(q *maintenancedb.Queries) (maintenancedb.MaintenanceMaintenanceRequest, error) {
		return q.GetMaintenanceRequestByID(ctx, idToPgUUID(id))
	})
}

func (r *maintenanceRequestRepository) GetByIDWithTenant(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.MaintenanceRequest, error) {
	return r.getOne(ctx, tenantID.String(), func(q *maintenancedb.Queries) (maintenancedb.MaintenanceMaintenanceRequest, error) {
		return q.GetMaintenanceRequestByIDWithTenant(ctx, maintenancedb.GetMaintenanceRequestByIDWithTenantParams{
			ID: idToPgUUID(id), TenantID: idToPgUUID(tenantID),
		})
	})
}

func (r *maintenanceRequestRepository) Update(ctx context.Context, m *domain.MaintenanceRequest) error {
	params, err := mrUpdateParams(m)
	if err != nil {
		return err
	}
	tenant := m.TenantID.String()
	if m.TenantID.IsEmpty() {
		tenant = r.tenant(ctx)
	}
	return runInTenantTx(ctx, r.pool, tenant, func(ctx context.Context, tx pgx.Tx) error {
		_, e := maintenancesqlc.NewQuerier(tx).UpdateMaintenanceRequest(ctx, params)
		return e
	})
}

func (r *maintenanceRequestRepository) Delete(ctx context.Context, id sharedDomain.ID) error {
	return runInTenantTx(ctx, r.pool, r.tenant(ctx), func(ctx context.Context, tx pgx.Tx) error {
		_, e := maintenancesqlc.NewQuerier(tx).DeleteMaintenanceRequest(ctx, idToPgUUID(id))
		return e
	})
}

// --- finders ----------------------------------------------------------------

func (r *maintenanceRequestRepository) FindByProperty(ctx context.Context, propertyID, tenantID sharedDomain.ID) ([]*domain.MaintenanceRequest, error) {
	return r.collect(ctx, tenantID.String(), func(q *maintenancedb.Queries) ([]maintenancedb.MaintenanceMaintenanceRequest, error) {
		return q.FindMaintenanceRequestsByProperty(ctx, maintenancedb.FindMaintenanceRequestsByPropertyParams{PropertyID: idToPgUUID(propertyID), TenantID: idToPgUUID(tenantID)})
	})
}

func (r *maintenanceRequestRepository) FindByRequestor(ctx context.Context, requestorID, tenantID sharedDomain.ID) ([]*domain.MaintenanceRequest, error) {
	return r.collect(ctx, tenantID.String(), func(q *maintenancedb.Queries) ([]maintenancedb.MaintenanceMaintenanceRequest, error) {
		return q.FindMaintenanceRequestsByRequestor(ctx, maintenancedb.FindMaintenanceRequestsByRequestorParams{RequestorID: idToPgUUID(requestorID), TenantID: idToPgUUID(tenantID)})
	})
}

func (r *maintenanceRequestRepository) FindByStatus(ctx context.Context, status domain.MaintenanceRequestStatus, tenantID sharedDomain.ID) ([]*domain.MaintenanceRequest, error) {
	return r.collect(ctx, tenantID.String(), func(q *maintenancedb.Queries) ([]maintenancedb.MaintenanceMaintenanceRequest, error) {
		return q.FindMaintenanceRequestsByStatus(ctx, maintenancedb.FindMaintenanceRequestsByStatusParams{Status: pgText(string(status)), TenantID: idToPgUUID(tenantID)})
	})
}

func (r *maintenanceRequestRepository) FindByCategory(ctx context.Context, category domain.MaintenanceCategory, tenantID sharedDomain.ID) ([]*domain.MaintenanceRequest, error) {
	return r.collect(ctx, tenantID.String(), func(q *maintenancedb.Queries) ([]maintenancedb.MaintenanceMaintenanceRequest, error) {
		return q.FindMaintenanceRequestsByCategory(ctx, maintenancedb.FindMaintenanceRequestsByCategoryParams{Category: string(category), TenantID: idToPgUUID(tenantID)})
	})
}

func (r *maintenanceRequestRepository) FindByPriority(ctx context.Context, priority domain.MaintenancePriority, tenantID sharedDomain.ID) ([]*domain.MaintenanceRequest, error) {
	return r.collect(ctx, tenantID.String(), func(q *maintenancedb.Queries) ([]maintenancedb.MaintenanceMaintenanceRequest, error) {
		return q.FindMaintenanceRequestsByPriority(ctx, maintenancedb.FindMaintenanceRequestsByPriorityParams{Priority: string(priority), TenantID: idToPgUUID(tenantID)})
	})
}

func (r *maintenanceRequestRepository) FindByAssignee(ctx context.Context, assignedTo, tenantID sharedDomain.ID) ([]*domain.MaintenanceRequest, error) {
	return r.collect(ctx, tenantID.String(), func(q *maintenancedb.Queries) ([]maintenancedb.MaintenanceMaintenanceRequest, error) {
		return q.FindMaintenanceRequestsByAssignee(ctx, maintenancedb.FindMaintenanceRequestsByAssigneeParams{AssignedTo: idToPgUUID(assignedTo), TenantID: idToPgUUID(tenantID)})
	})
}

func (r *maintenanceRequestRepository) FindPendingRequests(ctx context.Context, tenantID sharedDomain.ID) ([]*domain.MaintenanceRequest, error) {
	return r.collect(ctx, tenantID.String(), func(q *maintenancedb.Queries) ([]maintenancedb.MaintenanceMaintenanceRequest, error) {
		return q.FindPendingMaintenanceRequests(ctx, idToPgUUID(tenantID))
	})
}

func (r *maintenanceRequestRepository) FindEmergencyRequests(ctx context.Context, tenantID sharedDomain.ID) ([]*domain.MaintenanceRequest, error) {
	return r.collect(ctx, tenantID.String(), func(q *maintenancedb.Queries) ([]maintenancedb.MaintenanceMaintenanceRequest, error) {
		return q.FindEmergencyMaintenanceRequests(ctx, idToPgUUID(tenantID))
	})
}

func (r *maintenanceRequestRepository) FindOverdueRequests(ctx context.Context, tenantID sharedDomain.ID) ([]*domain.MaintenanceRequest, error) {
	return r.collect(ctx, tenantID.String(), func(q *maintenancedb.Queries) ([]maintenancedb.MaintenanceMaintenanceRequest, error) {
		return q.FindOverdueMaintenanceRequests(ctx, idToPgUUID(tenantID))
	})
}

func (r *maintenanceRequestRepository) FindRequiringApproval(ctx context.Context, tenantID sharedDomain.ID) ([]*domain.MaintenanceRequest, error) {
	return r.collect(ctx, tenantID.String(), func(q *maintenancedb.Queries) ([]maintenancedb.MaintenanceMaintenanceRequest, error) {
		return q.FindMaintenanceRequestsRequiringApproval(ctx, idToPgUUID(tenantID))
	})
}

func (r *maintenanceRequestRepository) FindByDateRange(ctx context.Context, startDate, endDate time.Time, tenantID sharedDomain.ID) ([]*domain.MaintenanceRequest, error) {
	return r.collect(ctx, tenantID.String(), func(q *maintenancedb.Queries) ([]maintenancedb.MaintenanceMaintenanceRequest, error) {
		return q.FindMaintenanceRequestsByDateRange(ctx, maintenancedb.FindMaintenanceRequestsByDateRangeParams{
			StartDate: pgTimestamptz(startDate), EndDate: pgTimestamptz(endDate), TenantID: idToPgUUID(tenantID),
		})
	})
}

func (r *maintenanceRequestRepository) FindRequestedInRange(ctx context.Context, startDate, endDate time.Time, tenantID sharedDomain.ID) ([]*domain.MaintenanceRequest, error) {
	return r.FindByDateRange(ctx, startDate, endDate, tenantID)
}

func (r *maintenanceRequestRepository) FindCompletedInRange(ctx context.Context, startDate, endDate time.Time, tenantID sharedDomain.ID) ([]*domain.MaintenanceRequest, error) {
	return r.collect(ctx, tenantID.String(), func(q *maintenancedb.Queries) ([]maintenancedb.MaintenanceMaintenanceRequest, error) {
		return q.FindMaintenanceRequestsCompletedInRange(ctx, maintenancedb.FindMaintenanceRequestsCompletedInRangeParams{
			StartDate: pgTimestamptz(startDate), EndDate: pgTimestamptz(endDate), TenantID: idToPgUUID(tenantID),
		})
	})
}

func (r *maintenanceRequestRepository) FindWarrantyClaims(ctx context.Context, tenantID sharedDomain.ID) ([]*domain.MaintenanceRequest, error) {
	return r.collect(ctx, tenantID.String(), func(q *maintenancedb.Queries) ([]maintenancedb.MaintenanceMaintenanceRequest, error) {
		return q.FindWarrantyClaimMaintenanceRequests(ctx, idToPgUUID(tenantID))
	})
}

func (r *maintenanceRequestRepository) FindByOriginalWorkOrder(ctx context.Context, workOrderID, tenantID sharedDomain.ID) ([]*domain.MaintenanceRequest, error) {
	return r.collect(ctx, tenantID.String(), func(q *maintenancedb.Queries) ([]maintenancedb.MaintenanceMaintenanceRequest, error) {
		return q.FindMaintenanceRequestsByOriginalWorkOrder(ctx, maintenancedb.FindMaintenanceRequestsByOriginalWorkOrderParams{OriginalWorkOrderID: idToPgUUID(workOrderID), TenantID: idToPgUUID(tenantID)})
	})
}

func (r *maintenanceRequestRepository) FindRecurringRequests(ctx context.Context, tenantID sharedDomain.ID) ([]*domain.MaintenanceRequest, error) {
	return r.collect(ctx, tenantID.String(), func(q *maintenancedb.Queries) ([]maintenancedb.MaintenanceMaintenanceRequest, error) {
		return q.FindRecurringMaintenanceRequests(ctx, idToPgUUID(tenantID))
	})
}

func (r *maintenanceRequestRepository) FindByParentRequest(ctx context.Context, parentRequestID, tenantID sharedDomain.ID) ([]*domain.MaintenanceRequest, error) {
	return r.collect(ctx, tenantID.String(), func(q *maintenancedb.Queries) ([]maintenancedb.MaintenanceMaintenanceRequest, error) {
		return q.FindMaintenanceRequestsByParent(ctx, maintenancedb.FindMaintenanceRequestsByParentParams{ParentRequestID: idToPgUUID(parentRequestID), TenantID: idToPgUUID(tenantID)})
	})
}

func (r *maintenanceRequestRepository) FindRequestsNeedingFeedback(ctx context.Context, tenantID sharedDomain.ID) ([]*domain.MaintenanceRequest, error) {
	return r.collect(ctx, tenantID.String(), func(q *maintenancedb.Queries) ([]maintenancedb.MaintenanceMaintenanceRequest, error) {
		return q.FindMaintenanceRequestsNeedingFeedback(ctx, idToPgUUID(tenantID))
	})
}

func (r *maintenanceRequestRepository) FindByRatingRange(ctx context.Context, minRating, maxRating int, tenantID sharedDomain.ID) ([]*domain.MaintenanceRequest, error) {
	return r.collect(ctx, tenantID.String(), func(q *maintenancedb.Queries) ([]maintenancedb.MaintenanceMaintenanceRequest, error) {
		return q.FindMaintenanceRequestsByRatingRange(ctx, maintenancedb.FindMaintenanceRequestsByRatingRangeParams{
			MinRating: pgInt4(minRating), MaxRating: pgInt4(maxRating), TenantID: idToPgUUID(tenantID),
		})
	})
}

func (r *maintenanceRequestRepository) List(ctx context.Context, tenantID sharedDomain.ID, offset, limit int) ([]*domain.MaintenanceRequest, error) {
	return r.collect(ctx, tenantID.String(), func(q *maintenancedb.Queries) ([]maintenancedb.MaintenanceMaintenanceRequest, error) {
		return q.ListMaintenanceRequests(ctx, maintenancedb.ListMaintenanceRequestsParams{
			TenantID: idToPgUUID(tenantID), Lim: limitOrNull(limit), Off: offsetOrNull(offset),
		})
	})
}

func (r *maintenanceRequestRepository) Count(ctx context.Context, tenantID sharedDomain.ID) (int64, error) {
	return r.count(ctx, tenantID.String(), func(q *maintenancedb.Queries) (int64, error) {
		return q.CountMaintenanceRequests(ctx, idToPgUUID(tenantID))
	})
}

func (r *maintenanceRequestRepository) CountByStatus(ctx context.Context, status domain.MaintenanceRequestStatus, tenantID sharedDomain.ID) (int64, error) {
	return r.count(ctx, tenantID.String(), func(q *maintenancedb.Queries) (int64, error) {
		return q.CountMaintenanceRequestsByStatus(ctx, maintenancedb.CountMaintenanceRequestsByStatusParams{Status: pgText(string(status)), TenantID: idToPgUUID(tenantID)})
	})
}

func (r *maintenanceRequestRepository) CountByCategory(ctx context.Context, category domain.MaintenanceCategory, tenantID sharedDomain.ID) (int64, error) {
	return r.count(ctx, tenantID.String(), func(q *maintenancedb.Queries) (int64, error) {
		return q.CountMaintenanceRequestsByCategory(ctx, maintenancedb.CountMaintenanceRequestsByCategoryParams{Category: string(category), TenantID: idToPgUUID(tenantID)})
	})
}

// GetPropertyNames / GetUnitNumbers are cross-module lookups (property schema),
// used by the service's enrichment path. RLS scopes them to the ctx tenant.
func (r *maintenanceRequestRepository) GetPropertyNames(ctx context.Context, propertyIDs []sharedDomain.ID) (map[sharedDomain.ID]string, error) {
	out := make(map[sharedDomain.ID]string, len(propertyIDs))
	if len(propertyIDs) == 0 {
		return out, nil
	}
	err := runInTenantTx(ctx, r.pool, r.tenant(ctx), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := maintenancesqlc.NewQuerier(tx).GetPropertyNames(ctx, idsToPgUUIDs(propertyIDs))
		if e != nil {
			return e
		}
		for _, row := range rows {
			out[pgUUIDToID(row.ID)] = row.Title
		}
		return nil
	})
	return out, err
}

func (r *maintenanceRequestRepository) GetUnitNumbers(ctx context.Context, unitIDs []sharedDomain.ID) (map[sharedDomain.ID]string, error) {
	out := make(map[sharedDomain.ID]string, len(unitIDs))
	if len(unitIDs) == 0 {
		return out, nil
	}
	err := runInTenantTx(ctx, r.pool, r.tenant(ctx), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := maintenancesqlc.NewQuerier(tx).GetUnitNumbers(ctx, idsToPgUUIDs(unitIDs))
		if e != nil {
			return e
		}
		for _, row := range rows {
			out[pgUUIDToID(row.ID)] = row.UnitNumber
		}
		return nil
	})
	return out, err
}

// --- Search -----------------------------------------------------------------

func mrSearchParams(criteria domain.MaintenanceRequestSearchCriteria) maintenancedb.SearchMaintenanceRequestsParams {
	params := maintenancedb.SearchMaintenanceRequestsParams{
		TenantID: idToPgUUID(criteria.TenantID),
		Lim:      limitOrNull(criteria.Limit),
		Off:      offsetOrNull(criteria.Offset),
	}
	if criteria.PropertyID != nil {
		params.PropertyID = idToPgUUID(*criteria.PropertyID)
	}
	if criteria.UnitID != nil {
		params.UnitID = idToPgUUID(*criteria.UnitID)
	}
	if criteria.RequestorID != nil {
		params.RequestorID = idToPgUUID(*criteria.RequestorID)
	}
	if criteria.RequestorType != nil {
		params.RequestorType = pgText(string(*criteria.RequestorType))
	}
	if criteria.Status != nil {
		params.Status = pgText(string(*criteria.Status))
	}
	if len(criteria.Statuses) > 0 {
		ss := make([]string, len(criteria.Statuses))
		for i, s := range criteria.Statuses {
			ss[i] = string(s)
		}
		params.Statuses = ss
	}
	if criteria.Category != nil {
		params.Category = pgText(string(*criteria.Category))
	}
	if criteria.Priority != nil {
		params.Priority = pgText(string(*criteria.Priority))
	}
	if criteria.AssignedTo != nil {
		params.AssignedTo = idToPgUUID(*criteria.AssignedTo)
	}
	if criteria.RequestedAfter != nil {
		params.RequestedAfter = pgTimestamptz(*criteria.RequestedAfter)
	}
	if criteria.RequestedBefore != nil {
		params.RequestedBefore = pgTimestamptz(*criteria.RequestedBefore)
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
	if criteria.EmergencyOnly {
		params.EmergencyOnly = pgBool(true)
	}
	if criteria.OverdueOnly {
		params.OverdueOnly = pgBool(true)
	}
	if criteria.RequiringApproval {
		params.RequiringApproval = pgBool(true)
	}
	if criteria.IsRecurring != nil {
		params.IsRecurring = pgBool(*criteria.IsRecurring)
	}
	if criteria.IsWarrantyClaim != nil {
		params.IsWarrantyClaim = pgBool(*criteria.IsWarrantyClaim)
	}
	if criteria.NeedingFeedback {
		params.NeedingFeedback = pgBool(true)
	}
	params.MinSatisfaction = pgInt4Ptr(criteria.MinSatisfactionRating)
	params.MaxSatisfaction = pgInt4Ptr(criteria.MaxSatisfactionRating)
	if criteria.SearchText != nil {
		params.Search = pgText("%" + *criteria.SearchText + "%")
	}
	if criteria.ScopeRequestorIDs != nil || criteria.ScopeUnitIDs != nil {
		// Non-nil (even empty) arrays activate the scope filter: an empty scope
		// matches nothing rather than everything.
		params.ScopeRequestorIds = idsToPgUUIDs(criteria.ScopeRequestorIDs)
		params.ScopeUnitIds = idsToPgUUIDs(criteria.ScopeUnitIDs)
	}
	if criteria.SortBy != "" {
		params.SortBy = pgText(criteria.SortBy)
		params.SortDir = pgText(sortDir(criteria.SortOrder))
	}
	return params
}

func (r *maintenanceRequestRepository) Search(ctx context.Context, criteria domain.MaintenanceRequestSearchCriteria) ([]*domain.MaintenanceRequest, error) {
	params := mrSearchParams(criteria)
	return r.collect(ctx, criteria.TenantID.String(), func(q *maintenancedb.Queries) ([]maintenancedb.MaintenanceMaintenanceRequest, error) {
		return q.SearchMaintenanceRequests(ctx, params)
	})
}

func (r *maintenanceRequestRepository) SearchCount(ctx context.Context, criteria domain.MaintenanceRequestSearchCriteria) (int64, error) {
	sp := mrSearchParams(criteria)
	countParams := maintenancedb.CountSearchMaintenanceRequestsParams{
		TenantID:          sp.TenantID,
		PropertyID:        sp.PropertyID,
		UnitID:            sp.UnitID,
		RequestorID:       sp.RequestorID,
		RequestorType:     sp.RequestorType,
		Status:            sp.Status,
		Statuses:          sp.Statuses,
		Category:          sp.Category,
		Priority:          sp.Priority,
		AssignedTo:        sp.AssignedTo,
		RequestedAfter:    sp.RequestedAfter,
		RequestedBefore:   sp.RequestedBefore,
		CompletedAfter:    sp.CompletedAfter,
		CompletedBefore:   sp.CompletedBefore,
		MinEst:            sp.MinEst,
		MaxEst:            sp.MaxEst,
		MinAct:            sp.MinAct,
		MaxAct:            sp.MaxAct,
		Currency:          sp.Currency,
		EmergencyOnly:     sp.EmergencyOnly,
		OverdueOnly:       sp.OverdueOnly,
		RequiringApproval: sp.RequiringApproval,
		IsRecurring:       sp.IsRecurring,
		IsWarrantyClaim:   sp.IsWarrantyClaim,
		NeedingFeedback:   sp.NeedingFeedback,
		MinSatisfaction:   sp.MinSatisfaction,
		MaxSatisfaction:   sp.MaxSatisfaction,
		Search:            sp.Search,
		ScopeRequestorIds: sp.ScopeRequestorIds,
		ScopeUnitIds:      sp.ScopeUnitIds,
	}
	return r.count(ctx, criteria.TenantID.String(), func(q *maintenancedb.Queries) (int64, error) {
		return q.CountSearchMaintenanceRequests(ctx, countParams)
	})
}

// --- params (domain -> sqlc) ------------------------------------------------

func mrCreateParams(m *domain.MaintenanceRequest) (maintenancedb.CreateMaintenanceRequestParams, error) {
	createdAt := m.CreatedAt
	if createdAt.IsZero() {
		createdAt = time.Now().UTC()
	}
	updatedAt := m.UpdatedAt
	if updatedAt.IsZero() {
		updatedAt = createdAt
	}
	requestedAt := m.RequestedAt
	if requestedAt.IsZero() {
		requestedAt = createdAt
	}

	estCost, err := marshalMoneyPtr(m.EstimatedCost)
	if err != nil {
		return maintenancedb.CreateMaintenanceRequestParams{}, wrap("estimated_cost", err)
	}
	actCost, err := marshalMoneyPtr(m.ActualCost)
	if err != nil {
		return maintenancedb.CreateMaintenanceRequestParams{}, wrap("actual_cost", err)
	}
	before, err := marshalSliceNullable(m.BeforeImages)
	if err != nil {
		return maintenancedb.CreateMaintenanceRequestParams{}, wrap("before_images", err)
	}
	after, err := marshalSliceNullable(m.AfterImages)
	if err != nil {
		return maintenancedb.CreateMaintenanceRequestParams{}, wrap("after_images", err)
	}
	docs, err := marshalSliceNullable(m.DocumentURLs)
	if err != nil {
		return maintenancedb.CreateMaintenanceRequestParams{}, wrap("document_urls", err)
	}
	var commLog []byte
	if m.CommunicationLog != nil {
		if commLog, err = json.Marshal(m.CommunicationLog); err != nil {
			return maintenancedb.CreateMaintenanceRequestParams{}, wrap("communication_log", err)
		}
	}

	p := maintenancedb.CreateMaintenanceRequestParams{
		ID:                  idToPgUUID(m.ID),
		TenantID:            idToPgUUID(m.TenantID),
		CreatedAt:           pgTimestamptz(createdAt),
		UpdatedAt:           pgTimestamptz(updatedAt),
		CreatedBy:           idToPgUUID(m.CreatedBy),
		UpdatedBy:           idToPgUUID(m.UpdatedBy),
		PropertyID:          idToPgUUID(m.PropertyID),
		UnitID:              idPtrToPgUUID(m.UnitID),
		RequestorID:         idToPgUUID(m.RequestorID),
		RequestorType:       string(m.RequestorType),
		LocationType:        pgText(string(m.LocationType)),
		CostAllocation:      pgText(string(m.CostAllocation)),
		Title:               m.Title,
		Description:         m.Description,
		Category:            string(m.Category),
		Priority:            string(m.Priority),
		Status:              pgText(string(m.Status)),
		PreviousStatus:      pgTextPtrEmpty(string(m.PreviousStatus)),
		LocationDetails:     pgTextPtrEmpty(m.Location),
		AccessInstructions:  pgTextPtrEmpty(m.AccessInstructions),
		Name:                pgTextPtrEmpty(m.ContactInfo.Name),
		Email:               pgTextPtrEmpty(m.ContactInfo.Email),
		Phone:               pgTextPtrEmpty(m.ContactInfo.Phone),
		AlternatePhone:      pgTextPtrEmpty(m.ContactInfo.AlternatePhone),
		PreferredContact:    pgTextPtrEmpty(string(m.ContactInfo.PreferredContact)),
		AvailableFrom:       pgTextPtrEmpty(m.ContactInfo.AvailableFrom),
		AvailableTo:         pgTextPtrEmpty(m.ContactInfo.AvailableTo),
		RequestedAt:         pgTimestamptz(requestedAt),
		PreferredDate:       pgTimestamptzPtr(m.PreferredDate),
		UrgentBy:            pgTimestamptzPtr(m.UrgentBy),
		EstimatedCost:       estCost,
		ApprovalRequired:    pgBool(m.ApprovalRequired),
		ApprovedBy:          idPtrToPgUUID(m.ApprovedBy),
		ApprovedAt:          pgTimestamptzPtr(m.ApprovedAt),
		RejectionReason:     pgTextPtrEmpty(m.RejectionReason),
		AssignedTo:          idPtrToPgUUID(m.AssignedTo),
		AssignedAt:          pgTimestamptzPtr(m.AssignedAt),
		AssignedBy:          idPtrToPgUUID(m.AssignedBy),
		WorkOrderID:         idPtrToPgUUID(m.WorkOrderID),
		WorkOrderCreatedAt:  pgTimestamptzPtr(m.WorkOrderCreatedAt),
		CompletedAt:         pgTimestamptzPtr(m.CompletedAt),
		CompletionNotes:     pgTextPtrEmpty(m.CompletionNotes),
		ActualCost:          actCost,
		SatisfactionRating:  pgInt4Ptr(m.SatisfactionRating),
		CustomerFeedback:    pgTextPtrEmpty(m.CustomerFeedback),
		FeedbackDate:        pgTimestamptzPtr(m.FeedbackDate),
		BeforeImages:        before,
		AfterImages:         after,
		DocumentUrls:        docs,
		CommunicationLog:    commLog,
		IsRecurring:         pgBool(m.IsRecurring),
		ParentRequestID:     idPtrToPgUUID(m.ParentRequestID),
		IsWarrantyClaim:     pgBool(m.IsWarrantyClaim),
		OriginalWorkOrderID: idPtrToPgUUID(m.OriginalWorkOrderID),
	}

	// PreferredTimeSlot (embedded pointer)
	if m.PreferredTimeSlot != nil {
		p.StartTime = pgTextPtrEmpty(m.PreferredTimeSlot.StartTime)
		p.EndTime = pgTextPtrEmpty(m.PreferredTimeSlot.EndTime)
	}

	// InitialAssessment (embedded pointer)
	if m.InitialAssessment != nil {
		ia := m.InitialAssessment
		skills, e := marshalSliceNullable(ia.RequiredSkills)
		if e != nil {
			return maintenancedb.CreateMaintenanceRequestParams{}, wrap("required_skills", e)
		}
		p.AssessedBy = idToPgUUID(ia.AssessedBy)
		p.AssessedAt = pgTimestamptz(ia.AssessedAt)
		p.Severity = pgText(string(ia.Severity))
		p.UrgencyLevel = pgText(string(ia.UrgencyLevel))
		p.EstimatedDuration = pgtype.Float8{Float64: ia.EstimatedDuration, Valid: true}
		p.RequiredSkills = skills
		p.SafetyConsiderations = pgTextPtrEmpty(ia.SafetyConsiderations)
		p.Notes = pgTextPtrEmpty(ia.Notes)
	}

	// RecurrencePattern (embedded pointer)
	if m.RecurrencePattern != nil {
		rp := m.RecurrencePattern
		p.Frequency = pgText(string(rp.Frequency))
		p.Interval = pgInt4(rp.Interval)
		p.DayOfWeek = pgInt4Ptr(rp.DayOfWeek)
		p.DayOfMonth = pgInt4Ptr(rp.DayOfMonth)
		p.MonthOfYear = pgInt4Ptr(rp.MonthOfYear)
		p.EndDate = pgTimestamptzPtr(rp.EndDate)
		p.MaxOccurrences = pgInt4Ptr(rp.MaxOccurrences)
	}

	// WarrantyDetails (embedded pointer)
	if m.WarrantyDetails != nil {
		wd := m.WarrantyDetails
		p.OriginalWorkDate = pgTimestamptz(wd.OriginalWorkDate)
		p.WarrantyPeriod = pgInt4(wd.WarrantyPeriod)
		p.WarrantyExpiry = pgTimestamptz(wd.WarrantyExpiry)
		p.ContractorID = idToPgUUID(wd.ContractorID)
		p.WarrantyType = pgText(wd.WarrantyType)
		p.ClaimReason = pgTextPtrEmpty(wd.ClaimReason)
		if wd.IsValidClaim != nil {
			p.IsValidClaim = pgBool(*wd.IsValidClaim)
		}
		p.ClaimReviewedBy = idPtrToPgUUID(wd.ClaimReviewedBy)
		p.ClaimReviewedAt = pgTimestamptzPtr(wd.ClaimReviewedAt)
		p.ClaimNotes = pgTextPtrEmpty(wd.ClaimNotes)
	}

	return p, nil
}

func mrUpdateParams(m *domain.MaintenanceRequest) (maintenancedb.UpdateMaintenanceRequestParams, error) {
	cp, err := mrCreateParams(m)
	if err != nil {
		return maintenancedb.UpdateMaintenanceRequestParams{}, err
	}
	return maintenancedb.UpdateMaintenanceRequestParams{
		ID:                   cp.ID,
		UpdatedAt:            pgTimestamptz(time.Now().UTC()),
		UpdatedBy:            cp.UpdatedBy,
		PropertyID:           cp.PropertyID,
		UnitID:               cp.UnitID,
		RequestorID:          cp.RequestorID,
		RequestorType:        cp.RequestorType,
		LocationType:         cp.LocationType,
		CostAllocation:       cp.CostAllocation,
		Title:                cp.Title,
		Description:          cp.Description,
		Category:             cp.Category,
		Priority:             cp.Priority,
		Status:               cp.Status,
		PreviousStatus:       cp.PreviousStatus,
		LocationDetails:      cp.LocationDetails,
		AccessInstructions:   cp.AccessInstructions,
		Name:                 cp.Name,
		Email:                cp.Email,
		Phone:                cp.Phone,
		AlternatePhone:       cp.AlternatePhone,
		PreferredContact:     cp.PreferredContact,
		AvailableFrom:        cp.AvailableFrom,
		AvailableTo:          cp.AvailableTo,
		RequestedAt:          cp.RequestedAt,
		PreferredDate:        cp.PreferredDate,
		StartTime:            cp.StartTime,
		EndTime:              cp.EndTime,
		UrgentBy:             cp.UrgentBy,
		AssessedBy:           cp.AssessedBy,
		AssessedAt:           cp.AssessedAt,
		Severity:             cp.Severity,
		UrgencyLevel:         cp.UrgencyLevel,
		EstimatedDuration:    cp.EstimatedDuration,
		RequiredSkills:       cp.RequiredSkills,
		SafetyConsiderations: cp.SafetyConsiderations,
		Notes:                cp.Notes,
		EstimatedCost:        cp.EstimatedCost,
		ApprovalRequired:     cp.ApprovalRequired,
		ApprovedBy:           cp.ApprovedBy,
		ApprovedAt:           cp.ApprovedAt,
		RejectionReason:      cp.RejectionReason,
		AssignedTo:           cp.AssignedTo,
		AssignedAt:           cp.AssignedAt,
		AssignedBy:           cp.AssignedBy,
		WorkOrderID:          cp.WorkOrderID,
		WorkOrderCreatedAt:   cp.WorkOrderCreatedAt,
		CompletedAt:          cp.CompletedAt,
		CompletionNotes:      cp.CompletionNotes,
		ActualCost:           cp.ActualCost,
		SatisfactionRating:   cp.SatisfactionRating,
		CustomerFeedback:     cp.CustomerFeedback,
		FeedbackDate:         cp.FeedbackDate,
		BeforeImages:         cp.BeforeImages,
		AfterImages:          cp.AfterImages,
		DocumentUrls:         cp.DocumentUrls,
		CommunicationLog:     cp.CommunicationLog,
		IsRecurring:          cp.IsRecurring,
		Frequency:            cp.Frequency,
		Interval:             cp.Interval,
		DayOfWeek:            cp.DayOfWeek,
		DayOfMonth:           cp.DayOfMonth,
		MonthOfYear:          cp.MonthOfYear,
		EndDate:              cp.EndDate,
		MaxOccurrences:       cp.MaxOccurrences,
		ParentRequestID:      cp.ParentRequestID,
		IsWarrantyClaim:      cp.IsWarrantyClaim,
		OriginalWorkOrderID:  cp.OriginalWorkOrderID,
		OriginalWorkDate:     cp.OriginalWorkDate,
		WarrantyPeriod:       cp.WarrantyPeriod,
		WarrantyExpiry:       cp.WarrantyExpiry,
		ContractorID:         cp.ContractorID,
		WarrantyType:         cp.WarrantyType,
		ClaimReason:          cp.ClaimReason,
		IsValidClaim:         cp.IsValidClaim,
		ClaimReviewedBy:      cp.ClaimReviewedBy,
		ClaimReviewedAt:      cp.ClaimReviewedAt,
		ClaimNotes:           cp.ClaimNotes,
	}, nil
}

func marshalMoneyPtr(m *sharedDomain.Money) ([]byte, error) {
	if m == nil {
		return nil, nil
	}
	return json.Marshal(m)
}

// --- row -> domain ----------------------------------------------------------

func mrRowToDomain(r maintenancedb.MaintenanceMaintenanceRequest) (*domain.MaintenanceRequest, error) {
	m := &domain.MaintenanceRequest{
		PropertyID:         pgUUIDToID(r.PropertyID),
		UnitID:             pgUUIDToIDPtr(r.UnitID),
		RequestorID:        pgUUIDToID(r.RequestorID),
		RequestorType:      domain.RequestorType(r.RequestorType),
		LocationType:       domain.LocationType(pgTextVal(r.LocationType)),
		CostAllocation:     domain.CostAllocation(pgTextVal(r.CostAllocation)),
		Title:              r.Title,
		Description:        r.Description,
		Category:           domain.MaintenanceCategory(r.Category),
		Priority:           domain.MaintenancePriority(r.Priority),
		Status:             domain.MaintenanceRequestStatus(pgTextVal(r.Status)),
		PreviousStatus:     domain.MaintenanceRequestStatus(pgTextVal(r.PreviousStatus)),
		Location:           pgTextVal(r.LocationDetails),
		AccessInstructions: pgTextVal(r.AccessInstructions),
		ContactInfo: domain.RequestorContactInfo{
			Name: pgTextVal(r.Name), Email: pgTextVal(r.Email), Phone: pgTextVal(r.Phone),
			AlternatePhone: pgTextVal(r.AlternatePhone), PreferredContact: domain.ContactMethod(pgTextVal(r.PreferredContact)),
			AvailableFrom: pgTextVal(r.AvailableFrom), AvailableTo: pgTextVal(r.AvailableTo),
		},
		RequestedAt:         timeFromTz(r.RequestedAt),
		PreferredDate:       timePtrFromTz(r.PreferredDate),
		UrgentBy:            timePtrFromTz(r.UrgentBy),
		ApprovalRequired:    pgBoolVal(r.ApprovalRequired),
		ApprovedBy:          pgUUIDToIDPtr(r.ApprovedBy),
		ApprovedAt:          timePtrFromTz(r.ApprovedAt),
		RejectionReason:     pgTextVal(r.RejectionReason),
		AssignedTo:          pgUUIDToIDPtr(r.AssignedTo),
		AssignedAt:          timePtrFromTz(r.AssignedAt),
		AssignedBy:          pgUUIDToIDPtr(r.AssignedBy),
		WorkOrderID:         pgUUIDToIDPtr(r.WorkOrderID),
		WorkOrderCreatedAt:  timePtrFromTz(r.WorkOrderCreatedAt),
		CompletedAt:         timePtrFromTz(r.CompletedAt),
		CompletionNotes:     pgTextVal(r.CompletionNotes),
		SatisfactionRating:  intPtrFromPg(r.SatisfactionRating),
		CustomerFeedback:    pgTextVal(r.CustomerFeedback),
		FeedbackDate:        timePtrFromTz(r.FeedbackDate),
		IsRecurring:         pgBoolVal(r.IsRecurring),
		ParentRequestID:     pgUUIDToIDPtr(r.ParentRequestID),
		IsWarrantyClaim:     pgBoolVal(r.IsWarrantyClaim),
		OriginalWorkOrderID: pgUUIDToIDPtr(r.OriginalWorkOrderID),
		CommunicationLog:    domain.CommunicationLog{},
	}
	m.ID = pgUUIDToID(r.ID)
	m.TenantID = pgUUIDToID(r.TenantID)
	m.CreatedAt = timeFromTz(r.CreatedAt)
	m.UpdatedAt = timeFromTz(r.UpdatedAt)
	m.CreatedBy = pgUUIDToID(r.CreatedBy)
	m.UpdatedBy = pgUUIDToID(r.UpdatedBy)

	est, err := unmarshalMoney(r.EstimatedCost)
	if err != nil {
		return nil, wrap("estimated_cost", err)
	}
	m.EstimatedCost = est
	act, err := unmarshalMoney(r.ActualCost)
	if err != nil {
		return nil, wrap("actual_cost", err)
	}
	m.ActualCost = act

	if err := unmarshalSlice(r.BeforeImages, &m.BeforeImages); err != nil {
		return nil, wrap("before_images", err)
	}
	if err := unmarshalSlice(r.AfterImages, &m.AfterImages); err != nil {
		return nil, wrap("after_images", err)
	}
	if err := unmarshalSlice(r.DocumentUrls, &m.DocumentURLs); err != nil {
		return nil, wrap("document_urls", err)
	}
	if len(r.CommunicationLog) > 0 && string(r.CommunicationLog) != "null" {
		if err := json.Unmarshal(r.CommunicationLog, &m.CommunicationLog); err != nil {
			return nil, wrap("communication_log", err)
		}
	}

	// PreferredTimeSlot present when a start_time is set.
	if r.StartTime.Valid && r.StartTime.String != "" {
		m.PreferredTimeSlot = &domain.TimeSlot{StartTime: r.StartTime.String, EndTime: pgTextVal(r.EndTime)}
	}

	// InitialAssessment present when assessed/severity is set.
	if r.AssessedBy.Valid || (r.Severity.Valid && r.Severity.String != "") || r.AssessedAt.Valid {
		ia := &domain.InitialAssessment{
			AssessedBy:           pgUUIDToID(r.AssessedBy),
			Severity:             domain.Severity(pgTextVal(r.Severity)),
			UrgencyLevel:         domain.UrgencyLevel(pgTextVal(r.UrgencyLevel)),
			EstimatedDuration:    r.EstimatedDuration.Float64,
			SafetyConsiderations: pgTextVal(r.SafetyConsiderations),
			Notes:                pgTextVal(r.Notes),
		}
		if r.AssessedAt.Valid {
			ia.AssessedAt = r.AssessedAt.Time
		}
		if err := unmarshalSlice(r.RequiredSkills, &ia.RequiredSkills); err != nil {
			return nil, wrap("required_skills", err)
		}
		m.InitialAssessment = ia
	}

	// RecurrencePattern present when a frequency is set.
	if r.Frequency.Valid && r.Frequency.String != "" {
		m.RecurrencePattern = &domain.RecurrencePattern{
			Frequency:      domain.RecurrenceFrequency(r.Frequency.String),
			Interval:       pgInt4Val(r.Interval),
			DayOfWeek:      intPtrFromPg(r.DayOfWeek),
			DayOfMonth:     intPtrFromPg(r.DayOfMonth),
			MonthOfYear:    intPtrFromPg(r.MonthOfYear),
			EndDate:        timePtrFromTz(r.EndDate),
			MaxOccurrences: intPtrFromPg(r.MaxOccurrences),
		}
	}

	// WarrantyDetails present when a warranty_type or contractor is set.
	if (r.WarrantyType.Valid && r.WarrantyType.String != "") || r.ContractorID.Valid || r.OriginalWorkDate.Valid {
		wd := &domain.WarrantyDetails{
			WarrantyPeriod: pgInt4Val(r.WarrantyPeriod),
			ContractorID:   pgUUIDToID(r.ContractorID),
			WarrantyType:   pgTextVal(r.WarrantyType),
			ClaimReason:    pgTextVal(r.ClaimReason),
			ClaimNotes:     pgTextVal(r.ClaimNotes),
		}
		if r.OriginalWorkDate.Valid {
			wd.OriginalWorkDate = r.OriginalWorkDate.Time
		}
		if r.WarrantyExpiry.Valid {
			wd.WarrantyExpiry = r.WarrantyExpiry.Time
		}
		if r.IsValidClaim.Valid {
			b := r.IsValidClaim.Bool
			wd.IsValidClaim = &b
		}
		wd.ClaimReviewedBy = pgUUIDToIDPtr(r.ClaimReviewedBy)
		wd.ClaimReviewedAt = timePtrFromTz(r.ClaimReviewedAt)
		m.WarrantyDetails = wd
	}
	return m, nil
}

func unmarshalMoney(b []byte) (*sharedDomain.Money, error) {
	if len(b) == 0 || string(b) == "null" {
		return nil, nil
	}
	var mo sharedDomain.Money
	if err := json.Unmarshal(b, &mo); err != nil {
		return nil, err
	}
	return &mo, nil
}
