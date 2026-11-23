package repositories

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	userDomain "maagi/internal/modules/user/domain"
	usersqlc "maagi/internal/modules/user/infrastructure/sqlc"
	userdb "maagi/internal/modules/user/infrastructure/sqlc/gen"
	"maagi/internal/shared/domain"
)

// UserActivityRepository is the sqlc-on-pgx implementation over the pilot pool.
// identity.user_activities is FORCE row-level security → every query runs
// inside runInTenantTx via usersqlc.NewQuerier(tx). jsonb fields (changes,
// old_values, new_values, location, device_info, security_flags, metadata,
// audit_trail) round-trip via encoding/json; text[] fields (tags,
// compliance_flags) map to []string; Duration (*time.Duration) ↔ the BIGINT
// duration column (nanoseconds).
type UserActivityRepository struct {
	pool *pgxpool.Pool
}

// NewUserActivityRepository creates a sqlc-on-pgx user activity repository.
func NewUserActivityRepository(pool *pgxpool.Pool) *UserActivityRepository {
	return &UserActivityRepository{pool: pool}
}

func durationToPgInt8(d *time.Duration) pgtype.Int8 {
	if d == nil {
		return pgtype.Int8{}
	}
	return pgtype.Int8{Int64: int64(*d), Valid: true}
}

func durationPtrFromPgInt8(i pgtype.Int8) *time.Duration {
	if !i.Valid {
		return nil
	}
	d := time.Duration(i.Int64)
	return &d
}

func activityRowToDomain(r userdb.IdentityUserActivity) (*userDomain.UserActivity, error) {
	a := &userDomain.UserActivity{
		UserID:          pgUUIDToID(r.UserID),
		Action:          r.Action,
		Resource:        r.Resource,
		ResourceID:      pgUUIDToIDPtr(r.ResourceID),
		Category:        userDomain.ActivityCategory(r.Category),
		Severity:        userDomain.ActivitySeverity(r.Severity),
		Description:     pgTextVal(r.Description),
		IPAddress:       pgTextVal(r.IpAddress),
		UserAgent:       pgTextVal(r.UserAgent),
		SessionID:       pgTextVal(r.SessionID),
		RequestID:       pgTextVal(r.RequestID),
		Duration:        durationPtrFromPgInt8(r.Duration),
		StartedAt:       timeFromPg(r.StartedAt),
		CompletedAt:     timePtrFromTz(r.CompletedAt),
		Status:          userDomain.ActivityStatus(r.Status),
		ErrorMessage:    pgTextVal(r.ErrorMessage),
		ErrorCode:       pgTextVal(r.ErrorCode),
		PropertyID:      pgUUIDToIDPtr(r.PropertyID),
		LeaseID:         pgUUIDToIDPtr(r.LeaseID),
		InvoiceID:       pgUUIDToIDPtr(r.InvoiceID),
		WorkOrderID:     pgUUIDToIDPtr(r.WorkOrderID),
		RiskScore:       pgFloat8Val(r.RiskScore),
		Tags:            userDomain.StringArrayDB(r.Tags),
		ComplianceFlags: userDomain.StringArrayDB(r.ComplianceFlags),
	}
	a.ID = pgUUIDToID(r.ID)
	a.TenantID = pgUUIDToID(r.TenantID)
	a.CreatedAt = timeFromPg(r.CreatedAt)
	a.UpdatedAt = timeFromPg(r.UpdatedAt)
	a.CreatedBy = pgUUIDToID(r.CreatedBy)
	a.UpdatedBy = pgUUIDToID(r.UpdatedBy)
	if err := unmarshalJSON(r.Changes, &a.Changes); err != nil {
		return nil, fmt.Errorf("changes: %w", err)
	}
	if err := unmarshalJSON(r.OldValues, &a.OldValues); err != nil {
		return nil, fmt.Errorf("old_values: %w", err)
	}
	if err := unmarshalJSON(r.NewValues, &a.NewValues); err != nil {
		return nil, fmt.Errorf("new_values: %w", err)
	}
	if err := unmarshalJSON(r.Location, &a.Location); err != nil {
		return nil, fmt.Errorf("location: %w", err)
	}
	if err := unmarshalJSON(r.DeviceInfo, &a.DeviceInfo); err != nil {
		return nil, fmt.Errorf("device_info: %w", err)
	}
	if err := unmarshalJSON(r.SecurityFlags, &a.SecurityFlags); err != nil {
		return nil, fmt.Errorf("security_flags: %w", err)
	}
	if err := unmarshalJSON(r.Metadata, &a.Metadata); err != nil {
		return nil, fmt.Errorf("metadata: %w", err)
	}
	if err := unmarshalJSON(r.AuditTrail, &a.AuditTrail); err != nil {
		return nil, fmt.Errorf("audit_trail: %w", err)
	}
	return a, nil
}

func rowsToActivities(rows []userdb.IdentityUserActivity) ([]*userDomain.UserActivity, error) {
	out := make([]*userDomain.UserActivity, 0, len(rows))
	for i := range rows {
		m, err := activityRowToDomain(rows[i])
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, nil
}

// activityCreateParams builds the INSERT param struct from a domain UserActivity.
func activityCreateParams(a *userDomain.UserActivity) (userdb.CreateUserActivityParams, error) {
	createdAt := a.CreatedAt
	if createdAt.IsZero() {
		createdAt = time.Now().UTC()
	}
	updatedAt := a.UpdatedAt
	if updatedAt.IsZero() {
		updatedAt = createdAt
	}
	startedAt := a.StartedAt
	if startedAt.IsZero() {
		startedAt = createdAt
	}
	changes, err := marshalJSON(a.Changes)
	if err != nil {
		return userdb.CreateUserActivityParams{}, fmt.Errorf("changes: %w", err)
	}
	oldValues, err := marshalJSON(a.OldValues)
	if err != nil {
		return userdb.CreateUserActivityParams{}, fmt.Errorf("old_values: %w", err)
	}
	newValues, err := marshalJSON(a.NewValues)
	if err != nil {
		return userdb.CreateUserActivityParams{}, fmt.Errorf("new_values: %w", err)
	}
	location, err := marshalJSON(a.Location)
	if err != nil {
		return userdb.CreateUserActivityParams{}, fmt.Errorf("location: %w", err)
	}
	deviceInfo, err := marshalJSON(a.DeviceInfo)
	if err != nil {
		return userdb.CreateUserActivityParams{}, fmt.Errorf("device_info: %w", err)
	}
	securityFlags, err := marshalJSON(a.SecurityFlags)
	if err != nil {
		return userdb.CreateUserActivityParams{}, fmt.Errorf("security_flags: %w", err)
	}
	metadata, err := marshalJSON(a.Metadata)
	if err != nil {
		return userdb.CreateUserActivityParams{}, fmt.Errorf("metadata: %w", err)
	}
	auditTrail, err := marshalJSON(a.AuditTrail)
	if err != nil {
		return userdb.CreateUserActivityParams{}, fmt.Errorf("audit_trail: %w", err)
	}
	return userdb.CreateUserActivityParams{
		ID:              idToPgUUID(a.ID),
		TenantID:        idToPgUUID(a.TenantID),
		CreatedAt:       pgTimestamptz(createdAt),
		UpdatedAt:       pgTimestamptz(updatedAt),
		CreatedBy:       idToPgUUID(a.CreatedBy),
		UpdatedBy:       idToPgUUID(a.UpdatedBy),
		UserID:          idToPgUUID(a.UserID),
		Action:          a.Action,
		Resource:        a.Resource,
		ResourceID:      idPtrToPgUUID(a.ResourceID),
		Category:        string(a.Category),
		Severity:        string(a.Severity),
		Description:     pgTextPtrEmpty(a.Description),
		Changes:         changes,
		OldValues:       oldValues,
		NewValues:       newValues,
		IpAddress:       pgTextPtrEmpty(a.IPAddress),
		UserAgent:       pgTextPtrEmpty(a.UserAgent),
		SessionID:       pgTextPtrEmpty(a.SessionID),
		RequestID:       pgTextPtrEmpty(a.RequestID),
		Location:        location,
		DeviceInfo:      deviceInfo,
		Duration:        durationToPgInt8(a.Duration),
		StartedAt:       pgTimestamptz(startedAt),
		CompletedAt:     pgTimestamptzPtr(a.CompletedAt),
		Status:          string(a.Status),
		ErrorMessage:    pgTextPtrEmpty(a.ErrorMessage),
		ErrorCode:       pgTextPtrEmpty(a.ErrorCode),
		PropertyID:      idPtrToPgUUID(a.PropertyID),
		LeaseID:         idPtrToPgUUID(a.LeaseID),
		InvoiceID:       idPtrToPgUUID(a.InvoiceID),
		WorkOrderID:     idPtrToPgUUID(a.WorkOrderID),
		RiskScore:       pgFloat8(a.RiskScore),
		SecurityFlags:   securityFlags,
		Tags:            []string(a.Tags),
		Metadata:        metadata,
		ComplianceFlags: []string(a.ComplianceFlags),
		AuditTrail:      auditTrail,
	}, nil
}

// --- CRUD ---

func (r *UserActivityRepository) Create(ctx context.Context, a *userDomain.UserActivity) error {
	params, err := activityCreateParams(a)
	if err != nil {
		return err
	}
	err = runInTenantTx(ctx, r.pool, a.TenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		return usersqlc.NewQuerier(tx).CreateUserActivity(ctx, params)
	})
	if err != nil {
		return fmt.Errorf("failed to create user activity: %w", err)
	}
	return nil
}

func (r *UserActivityRepository) BulkCreate(ctx context.Context, activities []*userDomain.UserActivity) error {
	if len(activities) == 0 {
		return nil
	}
	err := runInTenantTx(ctx, r.pool, activities[0].TenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		q := usersqlc.NewQuerier(tx)
		for _, a := range activities {
			params, e := activityCreateParams(a)
			if e != nil {
				return e
			}
			if e := q.CreateUserActivity(ctx, params); e != nil {
				return e
			}
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("failed to bulk create activities: %w", err)
	}
	return nil
}

func (r *UserActivityRepository) GetByID(ctx context.Context, id, tenantID domain.ID) (*userDomain.UserActivity, error) {
	var out *userDomain.UserActivity
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := usersqlc.NewQuerier(tx).GetActivityByID(ctx, userdb.GetActivityByIDParams{
			ID:       idToPgUUID(id),
			TenantID: idToPgUUID(tenantID),
		})
		if e != nil {
			return e
		}
		if len(rows) > 0 {
			out, e = activityRowToDomain(rows[0])
		}
		return e
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get activity: %w", err)
	}
	if out == nil {
		return nil, fmt.Errorf("activity not found")
	}
	return out, nil
}

func (r *UserActivityRepository) Update(ctx context.Context, a *userDomain.UserActivity) error {
	cp, err := activityCreateParams(a)
	if err != nil {
		return err
	}
	params := userdb.UpdateUserActivityParams{
		UpdatedAt:       pgTimestamptz(time.Now().UTC()),
		UpdatedBy:       cp.UpdatedBy,
		UserID:          cp.UserID,
		Action:          cp.Action,
		Resource:        cp.Resource,
		ResourceID:      cp.ResourceID,
		Category:        cp.Category,
		Severity:        cp.Severity,
		Description:     cp.Description,
		Changes:         cp.Changes,
		OldValues:       cp.OldValues,
		NewValues:       cp.NewValues,
		IpAddress:       cp.IpAddress,
		UserAgent:       cp.UserAgent,
		SessionID:       cp.SessionID,
		RequestID:       cp.RequestID,
		Location:        cp.Location,
		DeviceInfo:      cp.DeviceInfo,
		Duration:        cp.Duration,
		StartedAt:       cp.StartedAt,
		CompletedAt:     cp.CompletedAt,
		Status:          cp.Status,
		ErrorMessage:    cp.ErrorMessage,
		ErrorCode:       cp.ErrorCode,
		PropertyID:      cp.PropertyID,
		LeaseID:         cp.LeaseID,
		InvoiceID:       cp.InvoiceID,
		WorkOrderID:     cp.WorkOrderID,
		RiskScore:       cp.RiskScore,
		SecurityFlags:   cp.SecurityFlags,
		Tags:            cp.Tags,
		Metadata:        cp.Metadata,
		ComplianceFlags: cp.ComplianceFlags,
		AuditTrail:      cp.AuditTrail,
		ID:              idToPgUUID(a.ID),
		TenantID:        idToPgUUID(a.TenantID),
	}
	var affected int64
	err = runInTenantTx(ctx, r.pool, a.TenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		n, e := usersqlc.NewQuerier(tx).UpdateUserActivity(ctx, params)
		affected = n
		return e
	})
	if err != nil {
		return fmt.Errorf("failed to update activity: %w", err)
	}
	if affected == 0 {
		return fmt.Errorf("activity not found")
	}
	return nil
}

func (r *UserActivityRepository) Delete(ctx context.Context, id, tenantID domain.ID) error {
	var affected int64
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		n, e := usersqlc.NewQuerier(tx).DeleteUserActivity(ctx, userdb.DeleteUserActivityParams{
			ID:       idToPgUUID(id),
			TenantID: idToPgUUID(tenantID),
		})
		affected = n
		return e
	})
	if err != nil {
		return fmt.Errorf("failed to delete activity: %w", err)
	}
	if affected == 0 {
		return fmt.Errorf("activity not found")
	}
	return nil
}

// --- simple finders (ORDER BY started_at DESC, paginated) ---

func (r *UserActivityRepository) GetByUserID(ctx context.Context, userID, tenantID domain.ID, limit, offset int) ([]*userDomain.UserActivity, error) {
	var out []*userDomain.UserActivity
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := usersqlc.NewQuerier(tx).GetActivitiesByUserID(ctx, userdb.GetActivitiesByUserIDParams{
			UserID: idToPgUUID(userID), TenantID: idToPgUUID(tenantID), Limit: int32(limit), Offset: int32(offset),
		})
		if e != nil {
			return e
		}
		out, e = rowsToActivities(rows)
		return e
	})
	return out, err
}

func (r *UserActivityRepository) GetByAction(ctx context.Context, action string, tenantID domain.ID, limit, offset int) ([]*userDomain.UserActivity, error) {
	var out []*userDomain.UserActivity
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := usersqlc.NewQuerier(tx).GetActivitiesByAction(ctx, userdb.GetActivitiesByActionParams{
			Action: action, TenantID: idToPgUUID(tenantID), Limit: int32(limit), Offset: int32(offset),
		})
		if e != nil {
			return e
		}
		out, e = rowsToActivities(rows)
		return e
	})
	return out, err
}

func (r *UserActivityRepository) GetByResource(ctx context.Context, resource string, tenantID domain.ID, limit, offset int) ([]*userDomain.UserActivity, error) {
	var out []*userDomain.UserActivity
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := usersqlc.NewQuerier(tx).GetActivitiesByResource(ctx, userdb.GetActivitiesByResourceParams{
			Resource: resource, TenantID: idToPgUUID(tenantID), Limit: int32(limit), Offset: int32(offset),
		})
		if e != nil {
			return e
		}
		out, e = rowsToActivities(rows)
		return e
	})
	return out, err
}

func (r *UserActivityRepository) GetByCategory(ctx context.Context, category userDomain.ActivityCategory, tenantID domain.ID, limit, offset int) ([]*userDomain.UserActivity, error) {
	var out []*userDomain.UserActivity
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := usersqlc.NewQuerier(tx).GetActivitiesByCategory(ctx, userdb.GetActivitiesByCategoryParams{
			Category: string(category), TenantID: idToPgUUID(tenantID), Limit: int32(limit), Offset: int32(offset),
		})
		if e != nil {
			return e
		}
		out, e = rowsToActivities(rows)
		return e
	})
	return out, err
}

func (r *UserActivityRepository) GetBySeverity(ctx context.Context, severity userDomain.ActivitySeverity, tenantID domain.ID, limit, offset int) ([]*userDomain.UserActivity, error) {
	var out []*userDomain.UserActivity
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := usersqlc.NewQuerier(tx).GetActivitiesBySeverity(ctx, userdb.GetActivitiesBySeverityParams{
			Severity: string(severity), TenantID: idToPgUUID(tenantID), Limit: int32(limit), Offset: int32(offset),
		})
		if e != nil {
			return e
		}
		out, e = rowsToActivities(rows)
		return e
	})
	return out, err
}

func (r *UserActivityRepository) GetByStatus(ctx context.Context, status userDomain.ActivityStatus, tenantID domain.ID, limit, offset int) ([]*userDomain.UserActivity, error) {
	var out []*userDomain.UserActivity
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := usersqlc.NewQuerier(tx).GetActivitiesByStatus(ctx, userdb.GetActivitiesByStatusParams{
			Status: string(status), TenantID: idToPgUUID(tenantID), Limit: int32(limit), Offset: int32(offset),
		})
		if e != nil {
			return e
		}
		out, e = rowsToActivities(rows)
		return e
	})
	return out, err
}

func (r *UserActivityRepository) GetByDateRange(ctx context.Context, startDate, endDate time.Time, tenantID domain.ID, limit, offset int) ([]*userDomain.UserActivity, error) {
	var out []*userDomain.UserActivity
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := usersqlc.NewQuerier(tx).GetActivitiesByDateRange(ctx, userdb.GetActivitiesByDateRangeParams{
			StartedAt: pgTimestamptz(startDate), StartedAt_2: pgTimestamptz(endDate), TenantID: idToPgUUID(tenantID), Limit: int32(limit), Offset: int32(offset),
		})
		if e != nil {
			return e
		}
		out, e = rowsToActivities(rows)
		return e
	})
	return out, err
}

// GetByPropertyIDs is the portfolio-scoped read for Home/My Work's "portfolio
// activity" block (Phase 3): activities whose property_id is in propertyIDs,
// newest first. Returns an empty slice (no query) when propertyIDs is empty.
func (r *UserActivityRepository) GetByPropertyIDs(ctx context.Context, propertyIDs []domain.ID, tenantID domain.ID, limit, offset int) ([]*userDomain.UserActivity, error) {
	if len(propertyIDs) == 0 {
		return []*userDomain.UserActivity{}, nil
	}
	var out []*userDomain.UserActivity
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := usersqlc.NewQuerier(tx).GetActivitiesByPropertyIDs(ctx, userdb.GetActivitiesByPropertyIDsParams{
			Column1: idsToPgUUIDs(propertyIDs), TenantID: idToPgUUID(tenantID), Limit: int32(limit), Offset: int32(offset),
		})
		if e != nil {
			return e
		}
		out, e = rowsToActivities(rows)
		return e
	})
	return out, err
}

func (r *UserActivityRepository) GetByResourceID(ctx context.Context, resourceID, tenantID domain.ID, limit, offset int) ([]*userDomain.UserActivity, error) {
	var out []*userDomain.UserActivity
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := usersqlc.NewQuerier(tx).GetActivitiesByResourceID(ctx, userdb.GetActivitiesByResourceIDParams{
			ResourceID: idToPgUUID(resourceID), TenantID: idToPgUUID(tenantID), Limit: int32(limit), Offset: int32(offset),
		})
		if e != nil {
			return e
		}
		out, e = rowsToActivities(rows)
		return e
	})
	return out, err
}

func (r *UserActivityRepository) GetHighRiskActivities(ctx context.Context, tenantID domain.ID, minRiskScore float64, limit, offset int) ([]*userDomain.UserActivity, error) {
	var out []*userDomain.UserActivity
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := usersqlc.NewQuerier(tx).GetHighRiskActivities(ctx, userdb.GetHighRiskActivitiesParams{
			RiskScore: pgFloat8(minRiskScore), TenantID: idToPgUUID(tenantID), Limit: int32(limit), Offset: int32(offset),
		})
		if e != nil {
			return e
		}
		out, e = rowsToActivities(rows)
		return e
	})
	return out, err
}

func (r *UserActivityRepository) GetActivitiesWithSecurityFlags(ctx context.Context, tenantID domain.ID, limit, offset int) ([]*userDomain.UserActivity, error) {
	var out []*userDomain.UserActivity
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := usersqlc.NewQuerier(tx).GetActivitiesWithSecurityFlags(ctx, userdb.GetActivitiesWithSecurityFlagsParams{
			TenantID: idToPgUUID(tenantID), Limit: int32(limit), Offset: int32(offset),
		})
		if e != nil {
			return e
		}
		out, e = rowsToActivities(rows)
		return e
	})
	return out, err
}

func (r *UserActivityRepository) GetSuspiciousActivities(ctx context.Context, tenantID domain.ID, since time.Time) ([]*userDomain.UserActivity, error) {
	var out []*userDomain.UserActivity
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := usersqlc.NewQuerier(tx).GetSuspiciousActivities(ctx, userdb.GetSuspiciousActivitiesParams{
			StartedAt: pgTimestamptz(since), TenantID: idToPgUUID(tenantID),
		})
		if e != nil {
			return e
		}
		out, e = rowsToActivities(rows)
		return e
	})
	return out, err
}

func (r *UserActivityRepository) GetFailedActivities(ctx context.Context, tenantID domain.ID, since time.Time) ([]*userDomain.UserActivity, error) {
	var out []*userDomain.UserActivity
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := usersqlc.NewQuerier(tx).GetFailedActivities(ctx, userdb.GetFailedActivitiesParams{
			Status: string(userDomain.ActivityStatusFailed), StartedAt: pgTimestamptz(since), TenantID: idToPgUUID(tenantID),
		})
		if e != nil {
			return e
		}
		out, e = rowsToActivities(rows)
		return e
	})
	return out, err
}

func (r *UserActivityRepository) GetBySessionID(ctx context.Context, sessionID string, tenantID domain.ID) ([]*userDomain.UserActivity, error) {
	var out []*userDomain.UserActivity
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := usersqlc.NewQuerier(tx).GetActivitiesBySessionID(ctx, userdb.GetActivitiesBySessionIDParams{
			SessionID: pgText(sessionID), TenantID: idToPgUUID(tenantID),
		})
		if e != nil {
			return e
		}
		out, e = rowsToActivities(rows)
		return e
	})
	return out, err
}

func (r *UserActivityRepository) GetByIPAddress(ctx context.Context, ipAddress string, tenantID domain.ID, limit, offset int) ([]*userDomain.UserActivity, error) {
	var out []*userDomain.UserActivity
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := usersqlc.NewQuerier(tx).GetActivitiesByIPAddress(ctx, userdb.GetActivitiesByIPAddressParams{
			IpAddress: pgText(ipAddress), TenantID: idToPgUUID(tenantID), Limit: int32(limit), Offset: int32(offset),
		})
		if e != nil {
			return e
		}
		out, e = rowsToActivities(rows)
		return e
	})
	return out, err
}

func (r *UserActivityRepository) GetAuditTrail(ctx context.Context, resourceType, resourceID string, tenantID domain.ID) ([]*userDomain.UserActivity, error) {
	var out []*userDomain.UserActivity
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := usersqlc.NewQuerier(tx).GetActivityAuditTrail(ctx, userdb.GetActivityAuditTrailParams{
			Resource: resourceType, ResourceIDText: resourceID, TenantID: idToPgUUID(tenantID),
		})
		if e != nil {
			return e
		}
		out, e = rowsToActivities(rows)
		return e
	})
	return out, err
}

func (r *UserActivityRepository) GetComplianceReport(ctx context.Context, tenantID domain.ID, startDate, endDate time.Time) ([]*userDomain.UserActivity, error) {
	var out []*userDomain.UserActivity
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := usersqlc.NewQuerier(tx).GetComplianceReport(ctx, userdb.GetComplianceReportParams{
			StartedAt: pgTimestamptz(startDate), StartedAt_2: pgTimestamptz(endDate), TenantID: idToPgUUID(tenantID),
		})
		if e != nil {
			return e
		}
		out, e = rowsToActivities(rows)
		return e
	})
	return out, err
}

func (r *UserActivityRepository) GetUserAccessLog(ctx context.Context, userID, tenantID domain.ID, startDate, endDate time.Time) ([]*userDomain.UserActivity, error) {
	var out []*userDomain.UserActivity
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := usersqlc.NewQuerier(tx).GetUserAccessLog(ctx, userdb.GetUserAccessLogParams{
			UserID: idToPgUUID(userID), Category: string(userDomain.ActivityCategoryAuth),
			StartedAt: pgTimestamptz(startDate), StartedAt_2: pgTimestamptz(endDate), TenantID: idToPgUUID(tenantID),
		})
		if e != nil {
			return e
		}
		out, e = rowsToActivities(rows)
		return e
	})
	return out, err
}

// GetUniqueIPsForUser returns distinct non-null IPs for a user.
func (r *UserActivityRepository) GetUniqueIPsForUser(ctx context.Context, userID, tenantID domain.ID, since time.Time) ([]string, error) {
	var ips []string
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := usersqlc.NewQuerier(tx).DistinctIPsForUserSince(ctx, userdb.DistinctIPsForUserSinceParams{
			UserID: idToPgUUID(userID), StartedAt: pgTimestamptz(since), TenantID: idToPgUUID(tenantID),
		})
		if e != nil {
			return e
		}
		for _, ip := range rows {
			if ip.Valid {
				ips = append(ips, ip.String)
			}
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get unique IPs for user: %w", err)
	}
	return ips, nil
}

// --- dynamic filters ---

func (r *UserActivityRepository) SearchActivities(ctx context.Context, query string, tenantID domain.ID, filters map[string]interface{}, limit, offset int) ([]*userDomain.UserActivity, error) {
	params := userdb.SearchActivitiesParams{
		TenantID: idToPgUUID(tenantID),
		Off:      int32(offset),
		Lim:      int32(limit),
	}
	if query != "" {
		params.Search = pgText("%" + query + "%")
	}
	if v, ok := filters["user_id"]; ok {
		if id, ok2 := v.(domain.ID); ok2 {
			params.UserID = idToPgUUID(id)
		}
	}
	if v, ok := filters["category"]; ok {
		if c, ok2 := v.(userDomain.ActivityCategory); ok2 {
			params.Category = pgText(string(c))
		}
	}
	if v, ok := filters["severity"]; ok {
		if s, ok2 := v.(userDomain.ActivitySeverity); ok2 {
			params.Severity = pgText(string(s))
		}
	}
	var out []*userDomain.UserActivity
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := usersqlc.NewQuerier(tx).SearchActivities(ctx, params)
		if e != nil {
			return e
		}
		out, e = rowsToActivities(rows)
		return e
	})
	if err != nil {
		return nil, fmt.Errorf("failed to search activities: %w", err)
	}
	return out, nil
}

func (r *UserActivityRepository) GetActivitiesByFilters(ctx context.Context, filters userDomain.ActivityFilters, tenantID domain.ID, limit, offset int) ([]*userDomain.UserActivity, error) {
	params := userdb.GetActivitiesByFiltersParams{
		TenantID:           idToPgUUID(tenantID),
		HasSecurityFlags:   filters.HasSecurityFlags,
		HasComplianceFlags: filters.HasComplianceFlags,
		Off:                int32(offset),
		Lim:                int32(limit),
	}
	if len(filters.UserIDs) > 0 {
		params.UserIds = idsToPgUUIDs(filters.UserIDs)
	}
	if len(filters.Actions) > 0 {
		params.Actions = filters.Actions
	}
	if len(filters.Resources) > 0 {
		params.Resources = filters.Resources
	}
	if len(filters.Categories) > 0 {
		params.Categories = stringifyCategories(filters.Categories)
	}
	if len(filters.Severities) > 0 {
		params.Severities = stringifySeverities(filters.Severities)
	}
	if len(filters.Statuses) > 0 {
		params.Statuses = stringifyStatuses(filters.Statuses)
	}
	if filters.MinRiskScore != nil {
		params.MinRiskScore = pgFloat8(*filters.MinRiskScore)
	}
	if filters.MaxRiskScore != nil {
		params.MaxRiskScore = pgFloat8(*filters.MaxRiskScore)
	}
	if filters.StartDate != nil {
		params.StartDate = pgTimestamptz(*filters.StartDate)
	}
	if filters.EndDate != nil {
		params.EndDate = pgTimestamptz(*filters.EndDate)
	}
	if len(filters.Tags) > 0 {
		params.Tags = filters.Tags
	}
	var out []*userDomain.UserActivity
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := usersqlc.NewQuerier(tx).GetActivitiesByFilters(ctx, params)
		if e != nil {
			return e
		}
		out, e = rowsToActivities(rows)
		return e
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get activities by filters: %w", err)
	}
	return out, nil
}

func stringifyCategories(in []userDomain.ActivityCategory) []string {
	out := make([]string, len(in))
	for i, v := range in {
		out[i] = string(v)
	}
	return out
}
func stringifySeverities(in []userDomain.ActivitySeverity) []string {
	out := make([]string, len(in))
	for i, v := range in {
		out[i] = string(v)
	}
	return out
}
func stringifyStatuses(in []userDomain.ActivityStatus) []string {
	out := make([]string, len(in))
	for i, v := range in {
		out[i] = string(v)
	}
	return out
}

// --- bulk / maintenance ---

func (r *UserActivityRepository) BulkUpdateStatus(ctx context.Context, activityIDs []domain.ID, status userDomain.ActivityStatus, tenantID domain.ID) error {
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		return usersqlc.NewQuerier(tx).BulkUpdateActivityStatus(ctx, userdb.BulkUpdateActivityStatusParams{
			Status: string(status), UpdatedAt: pgTimestamptz(time.Now().UTC()), Ids: idsToPgUUIDs(activityIDs), TenantID: idToPgUUID(tenantID),
		})
	})
	if err != nil {
		return fmt.Errorf("failed to bulk update status: %w", err)
	}
	return nil
}

func (r *UserActivityRepository) DeleteOldActivities(ctx context.Context, tenantID domain.ID, olderThan time.Time) (int64, error) {
	var affected int64
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		n, e := usersqlc.NewQuerier(tx).DeleteOldActivities(ctx, userdb.DeleteOldActivitiesParams{
			StartedAt: pgTimestamptz(olderThan), TenantID: idToPgUUID(tenantID),
		})
		affected = n
		return e
	})
	if err != nil {
		return 0, fmt.Errorf("failed to delete old activities: %w", err)
	}
	return affected, nil
}

func (r *UserActivityRepository) ArchiveActivities(ctx context.Context, activityIDs []domain.ID, tenantID domain.ID) error {
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		return usersqlc.NewQuerier(tx).ArchiveActivities(ctx, userdb.ArchiveActivitiesParams{
			Ids: idsToPgUUIDs(activityIDs), TenantID: idToPgUUID(tenantID),
		})
	})
	if err != nil {
		return fmt.Errorf("failed to archive activities: %w", err)
	}
	return nil
}

// --- analytics (GROUP BY aggregations) ---

func (r *UserActivityRepository) GetActivitySummary(ctx context.Context, userID, tenantID domain.ID, period time.Time) (map[string]interface{}, error) {
	counts := make(map[string]int64)
	var total int64
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := usersqlc.NewQuerier(tx).CountActivitiesByCategoryForUserSince(ctx, userdb.CountActivitiesByCategoryForUserSinceParams{
			UserID: idToPgUUID(userID), StartedAt: pgTimestamptz(period), TenantID: idToPgUUID(tenantID),
		})
		if e != nil {
			return e
		}
		for _, row := range rows {
			counts[row.Category] = row.Count
			total += row.Count
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get activity summary: %w", err)
	}
	return map[string]interface{}{"total_activities": total, "category_breakdown": counts, "period_start": period}, nil
}

func (r *UserActivityRepository) GetUserBehaviorAnalytics(ctx context.Context, userID, tenantID domain.ID, period time.Time) (map[string]interface{}, error) {
	var top []userDomain.ActionCount
	var avgRisk float64
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		q := usersqlc.NewQuerier(tx)
		rows, e := q.TopActionsForUserSince(ctx, userdb.TopActionsForUserSinceParams{
			UserID: idToPgUUID(userID), StartedAt: pgTimestamptz(period), TenantID: idToPgUUID(tenantID),
		})
		if e != nil {
			return e
		}
		for _, row := range rows {
			top = append(top, userDomain.ActionCount{Action: row.Action, Count: row.Count})
		}
		avg, e := q.AvgRiskScoreForUserSince(ctx, userdb.AvgRiskScoreForUserSinceParams{
			UserID: idToPgUUID(userID), StartedAt: pgTimestamptz(period), TenantID: idToPgUUID(tenantID),
		})
		if e != nil {
			return e
		}
		avgRisk = avg
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get user behavior analytics: %w", err)
	}
	return map[string]interface{}{"top_actions": top, "average_risk_score": avgRisk}, nil
}

func (r *UserActivityRepository) GetSecurityAnalytics(ctx context.Context, tenantID domain.ID, period time.Time) (map[string]interface{}, error) {
	sev := make(map[string]int64)
	var highRisk int64
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		q := usersqlc.NewQuerier(tx)
		rows, e := q.CountActivitiesBySeveritySince(ctx, userdb.CountActivitiesBySeveritySinceParams{
			StartedAt: pgTimestamptz(period), TenantID: idToPgUUID(tenantID),
		})
		if e != nil {
			return e
		}
		for _, row := range rows {
			sev[row.Severity] = row.Count
		}
		hr, e := q.CountHighRiskActivitiesSince(ctx, userdb.CountHighRiskActivitiesSinceParams{
			StartedAt: pgTimestamptz(period), TenantID: idToPgUUID(tenantID),
		})
		if e != nil {
			return e
		}
		highRisk = hr
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get security analytics: %w", err)
	}
	return map[string]interface{}{"severity_breakdown": sev, "high_risk_activities": highRisk}, nil
}

func (r *UserActivityRepository) GetPerformanceMetrics(ctx context.Context, tenantID domain.ID, period time.Time) (map[string]interface{}, error) {
	var v float64
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		avg, e := usersqlc.NewQuerier(tx).AvgActivityDurationSince(ctx, userdb.AvgActivityDurationSinceParams{
			StartedAt: pgTimestamptz(period), TenantID: idToPgUUID(tenantID),
		})
		v = avg
		return e
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get performance metrics: %w", err)
	}
	return map[string]interface{}{"average_duration_seconds": v}, nil
}

var activityGroupable = map[string]bool{"action": true, "resource": true, "category": true, "severity": true, "status": true}

func (r *UserActivityRepository) GetActivityCounts(ctx context.Context, tenantID domain.ID, groupBy string, period time.Time) (map[string]int64, error) {
	if !activityGroupable[groupBy] {
		return nil, fmt.Errorf("invalid group_by: %s", groupBy)
	}
	counts := make(map[string]int64)
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		q := usersqlc.NewQuerier(tx)
		startedAt := pgTimestamptz(period)
		pgTenant := idToPgUUID(tenantID)
		switch groupBy {
		case "action":
			rows, e := q.CountActivitiesByActionSince(ctx, userdb.CountActivitiesByActionSinceParams{StartedAt: startedAt, TenantID: pgTenant})
			if e != nil {
				return e
			}
			for _, row := range rows {
				counts[row.Action] = row.Count
			}
		case "resource":
			rows, e := q.CountActivitiesByResourceSince(ctx, userdb.CountActivitiesByResourceSinceParams{StartedAt: startedAt, TenantID: pgTenant})
			if e != nil {
				return e
			}
			for _, row := range rows {
				counts[row.Resource] = row.Count
			}
		case "category":
			rows, e := q.CountActivitiesByCategorySince(ctx, userdb.CountActivitiesByCategorySinceParams{StartedAt: startedAt, TenantID: pgTenant})
			if e != nil {
				return e
			}
			for _, row := range rows {
				counts[row.Category] = row.Count
			}
		case "severity":
			rows, e := q.CountActivitiesBySeveritySince(ctx, userdb.CountActivitiesBySeveritySinceParams{StartedAt: startedAt, TenantID: pgTenant})
			if e != nil {
				return e
			}
			for _, row := range rows {
				counts[row.Severity] = row.Count
			}
		case "status":
			rows, e := q.CountActivitiesByStatusSince(ctx, userdb.CountActivitiesByStatusSinceParams{StartedAt: startedAt, TenantID: pgTenant})
			if e != nil {
				return e
			}
			for _, row := range rows {
				counts[row.Status] = row.Count
			}
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get activity counts: %w", err)
	}
	return counts, nil
}

func (r *UserActivityRepository) GetTopActions(ctx context.Context, tenantID domain.ID, period time.Time, limit int) ([]userDomain.ActionCount, error) {
	var out []userDomain.ActionCount
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := usersqlc.NewQuerier(tx).TopActionsSince(ctx, userdb.TopActionsSinceParams{
			StartedAt: pgTimestamptz(period), TenantID: idToPgUUID(tenantID), Limit: int32(limit),
		})
		if e != nil {
			return e
		}
		for _, row := range rows {
			out = append(out, userDomain.ActionCount{Action: row.Action, Count: row.Count})
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get top actions: %w", err)
	}
	return out, nil
}

func (r *UserActivityRepository) GetTopResources(ctx context.Context, tenantID domain.ID, period time.Time, limit int) ([]userDomain.ResourceCount, error) {
	var out []userDomain.ResourceCount
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := usersqlc.NewQuerier(tx).TopResourcesSince(ctx, userdb.TopResourcesSinceParams{
			StartedAt: pgTimestamptz(period), TenantID: idToPgUUID(tenantID), Limit: int32(limit),
		})
		if e != nil {
			return e
		}
		for _, row := range rows {
			out = append(out, userDomain.ResourceCount{Resource: row.Resource, Count: row.Count})
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get top resources: %w", err)
	}
	return out, nil
}

func (r *UserActivityRepository) GetUserActivityTrends(ctx context.Context, userID, tenantID domain.ID, period time.Time) (map[string]interface{}, error) {
	type dayStat struct {
		Date  string `json:"date"`
		Count int64  `json:"count"`
	}
	var daily []dayStat
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := usersqlc.NewQuerier(tx).ActivityDailyTrendsForUserSince(ctx, userdb.ActivityDailyTrendsForUserSinceParams{
			UserID: idToPgUUID(userID), StartedAt: pgTimestamptz(period), TenantID: idToPgUUID(tenantID),
		})
		if e != nil {
			return e
		}
		for _, row := range rows {
			daily = append(daily, dayStat{Date: row.Day, Count: row.Count})
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get user activity trends: %w", err)
	}
	return map[string]interface{}{"daily_activity": daily}, nil
}
