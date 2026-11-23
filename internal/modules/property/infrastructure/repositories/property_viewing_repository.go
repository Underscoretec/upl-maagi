package repositories

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	propertyDomain "maagi/internal/modules/property/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// PropertyViewingRepository is the pgx implementation over the RLS-fenced pilot
// pool. property.property_viewings is FORCE RLS; every method runs inside
// database.InTenantTx (enlist-or-open). Explicit column projections keep it
// working against both the AutoMigrate test schema and the real Goose schema.
// viewer_phone/viewer_email are single string columns (the Phone/Email value
// objects are Valuer-backed); the legacy viewer_phone_country_code/_validated
// columns are not modelled by the domain and keep their DB defaults.
type PropertyViewingRepository struct {
	pool *pgxpool.Pool
}

func NewPropertyViewingRepository(pool *pgxpool.Pool) *PropertyViewingRepository {
	return &PropertyViewingRepository{pool: pool}
}

const propertyViewingCols = `id::text, tenant_id::text, listing_id::text, viewer_id::text,
	scheduled_at, duration, COALESCE(status,'scheduled'), COALESCE(viewing_type,'in_person'),
	viewer_name, COALESCE(viewer_phone,''), COALESCE(viewer_email,''), group_size,
	requested_at, confirmed_at, completed_at, cancelled_at, COALESCE(cancellation_reason,''),
	COALESCE(special_requests,''), COALESCE(viewing_notes,''), rating, COALESCE(feedback,''),
	created_at, updated_at, created_by::text, updated_by::text`

func scanPropertyViewing(row pgx.Row) (*propertyDomain.PropertyViewing, error) {
	var (
		idStr, tenantIDStr, listingIDStr, viewerIDStr, createdByStr string
		updatedByStr                                                *string
		status, viewingType, viewerName, viewerPhone, viewerEmail   string
		cancellationReason, specialRequests, viewingNotes, feedback string
		duration, groupSize                                         int
		rating                                                      *int
		scheduledAt, requestedAt, createdAt, updatedAt              time.Time
		confirmedAt, completedAt, cancelledAt                       *time.Time
	)
	if err := row.Scan(&idStr, &tenantIDStr, &listingIDStr, &viewerIDStr,
		&scheduledAt, &duration, &status, &viewingType,
		&viewerName, &viewerPhone, &viewerEmail, &groupSize,
		&requestedAt, &confirmedAt, &completedAt, &cancelledAt, &cancellationReason,
		&specialRequests, &viewingNotes, &rating, &feedback,
		&createdAt, &updatedAt, &createdByStr, &updatedByStr); err != nil {
		return nil, err
	}
	v := &propertyDomain.PropertyViewing{
		ScheduledAt:        scheduledAt,
		Duration:           duration,
		Status:             propertyDomain.ViewingStatus(status),
		ViewingType:        propertyDomain.ViewingType(viewingType),
		ViewerName:         viewerName,
		GroupSize:          groupSize,
		RequestedAt:        requestedAt,
		ConfirmedAt:        confirmedAt,
		CompletedAt:        completedAt,
		CancelledAt:        cancelledAt,
		CancellationReason: cancellationReason,
		SpecialRequests:    specialRequests,
		ViewingNotes:       viewingNotes,
		Rating:             rating,
		Feedback:           feedback,
	}
	var err error
	if v.ID, err = domain.ParseID(idStr); err != nil {
		return nil, err
	}
	if v.TenantID, err = domain.ParseID(tenantIDStr); err != nil {
		return nil, err
	}
	if v.ListingID, err = domain.ParseID(listingIDStr); err != nil {
		return nil, err
	}
	if v.ViewerID, err = domain.ParseID(viewerIDStr); err != nil {
		return nil, err
	}
	if v.CreatedBy, err = domain.ParseID(createdByStr); err != nil {
		return nil, err
	}
	if updatedByStr != nil && *updatedByStr != "" {
		if v.UpdatedBy, err = domain.ParseID(*updatedByStr); err != nil {
			return nil, err
		}
	}
	v.CreatedAt = createdAt
	v.UpdatedAt = updatedAt
	if viewerPhone != "" {
		v.ViewerPhone, _ = domain.NewPhone(viewerPhone)
	}
	if viewerEmail != "" {
		v.ViewerEmail, _ = domain.NewEmail(viewerEmail)
	}
	return v, nil
}

func viewingUpsertArgs(v *propertyDomain.PropertyViewing) []interface{} {
	updatedBy := v.UpdatedBy
	if updatedBy.IsEmpty() {
		updatedBy = v.CreatedBy
	}
	return []interface{}{
		v.ID.String(), v.TenantID.String(), v.ListingID.String(), v.ViewerID.String(),
		v.ScheduledAt, v.Duration, propertyOrDefault(string(v.Status), "scheduled"),
		propertyOrDefault(string(v.ViewingType), "in_person"), v.ViewerName,
		v.ViewerPhone.String(), v.ViewerEmail.String(), viewingIntOrDefault(v.GroupSize, 1),
		timeOrNow(v.RequestedAt), v.ConfirmedAt, v.CompletedAt, v.CancelledAt, v.CancellationReason,
		v.SpecialRequests, v.ViewingNotes, v.Rating, v.Feedback,
		timeOrNow(v.CreatedAt), timeOrNow(v.UpdatedAt), v.CreatedBy.String(), updatedBy.String(),
	}
}

func viewingIntOrDefault(v, def int) int {
	if v == 0 {
		return def
	}
	return v
}

func timeOrNow(t time.Time) time.Time {
	if t.IsZero() {
		return time.Now().UTC()
	}
	return t
}

const viewingInsertCols = `id, tenant_id, listing_id, viewer_id, scheduled_at, duration, status,
	viewing_type, viewer_name, viewer_phone, viewer_email, group_size, requested_at, confirmed_at,
	completed_at, cancelled_at, cancellation_reason, special_requests, viewing_notes, rating,
	feedback, created_at, updated_at, created_by, updated_by`

func (r *PropertyViewingRepository) upsert(ctx context.Context, v *propertyDomain.PropertyViewing) error {
	return database.InTenantTx(ctx, r.pool, v.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `
				INSERT INTO property.property_viewings (`+viewingInsertCols+`)
				VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21,$22,$23,$24,$25)
				ON CONFLICT (id) DO UPDATE SET
					listing_id = EXCLUDED.listing_id, viewer_id = EXCLUDED.viewer_id,
					scheduled_at = EXCLUDED.scheduled_at, duration = EXCLUDED.duration,
					status = EXCLUDED.status, viewing_type = EXCLUDED.viewing_type,
					viewer_name = EXCLUDED.viewer_name, viewer_phone = EXCLUDED.viewer_phone,
					viewer_email = EXCLUDED.viewer_email, group_size = EXCLUDED.group_size,
					confirmed_at = EXCLUDED.confirmed_at, completed_at = EXCLUDED.completed_at,
					cancelled_at = EXCLUDED.cancelled_at, cancellation_reason = EXCLUDED.cancellation_reason,
					special_requests = EXCLUDED.special_requests, viewing_notes = EXCLUDED.viewing_notes,
					rating = EXCLUDED.rating, feedback = EXCLUDED.feedback,
					updated_at = EXCLUDED.updated_at, updated_by = EXCLUDED.updated_by`,
				viewingUpsertArgs(v)...)
			return err
		})
}

func (r *PropertyViewingRepository) Create(ctx context.Context, viewing *propertyDomain.PropertyViewing) error {
	return r.upsert(ctx, viewing)
}

func (r *PropertyViewingRepository) Update(ctx context.Context, viewing *propertyDomain.PropertyViewing) error {
	return r.upsert(ctx, viewing)
}

func (r *PropertyViewingRepository) Save(ctx context.Context, viewing *propertyDomain.PropertyViewing) error {
	return r.upsert(ctx, viewing)
}

func (r *PropertyViewingRepository) FindByID(ctx context.Context, id domain.ID) (*propertyDomain.PropertyViewing, error) {
	var out *propertyDomain.PropertyViewing
	err := database.InTenantTx(ctx, r.pool, database.TenantFromContext(ctx), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			v, e := scanPropertyViewing(tx.QueryRow(ctx, "SELECT "+propertyViewingCols+" FROM property.property_viewings WHERE id = $1", id.String()))
			if e != nil {
				if errors.Is(e, pgx.ErrNoRows) {
					return domain.NewNotFoundError("PropertyViewing", id.String())
				}
				return e
			}
			out = v
			return nil
		})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (r *PropertyViewingRepository) Delete(ctx context.Context, id domain.ID) error {
	return database.InTenantTx(ctx, r.pool, database.TenantFromContext(ctx), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			_, err := tx.Exec(ctx, "DELETE FROM property.property_viewings WHERE id = $1", id.String())
			return err
		})
}

func (r *PropertyViewingRepository) many(ctx context.Context, tenant, sqlText string, args ...interface{}) ([]*propertyDomain.PropertyViewing, error) {
	var out []*propertyDomain.PropertyViewing
	err := database.InTenantTx(ctx, r.pool, tenant, database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			rows, e := tx.Query(ctx, sqlText, args...)
			if e != nil {
				return e
			}
			defer rows.Close()
			for rows.Next() {
				v, e := scanPropertyViewing(rows)
				if e != nil {
					return e
				}
				out = append(out, v)
			}
			return rows.Err()
		})
	return out, err
}

func (r *PropertyViewingRepository) FindByListing(ctx context.Context, listingID domain.ID) ([]*propertyDomain.PropertyViewing, error) {
	return r.many(ctx, database.TenantFromContext(ctx),
		"SELECT "+propertyViewingCols+" FROM property.property_viewings WHERE listing_id = $1 ORDER BY scheduled_at DESC",
		listingID.String())
}

func (r *PropertyViewingRepository) FindByViewer(ctx context.Context, viewerID domain.ID, tenantID domain.ID) ([]*propertyDomain.PropertyViewing, error) {
	return r.many(ctx, tenantID.String(),
		"SELECT "+propertyViewingCols+" FROM property.property_viewings WHERE viewer_id = $1 AND tenant_id = $2 ORDER BY scheduled_at DESC",
		viewerID.String(), tenantID.String())
}

func (r *PropertyViewingRepository) FindConflicts(ctx context.Context, listingID domain.ID, startTime, endTime string) ([]*propertyDomain.PropertyViewing, error) {
	startParsed, err := time.Parse(time.RFC3339, startTime)
	if err != nil {
		return nil, err
	}
	endParsed, err := time.Parse(time.RFC3339, endTime)
	if err != nil {
		return nil, err
	}
	return r.many(ctx, database.TenantFromContext(ctx), `
		SELECT `+propertyViewingCols+` FROM property.property_viewings
		WHERE listing_id = $1 AND status IN ($2, $3)
		  AND ((scheduled_at <= $4 AND scheduled_at + INTERVAL '1 minute' * duration >= $5)
		       OR (scheduled_at <= $4 AND scheduled_at >= $5))`,
		listingID.String(), string(propertyDomain.ViewingStatusScheduled), string(propertyDomain.ViewingStatusConfirmed),
		endParsed, startParsed)
}

func (r *PropertyViewingRepository) FindByDate(ctx context.Context, date string, tenantID domain.ID) ([]*propertyDomain.PropertyViewing, error) {
	dateTime, err := time.Parse("2006-01-02", date)
	if err != nil {
		return nil, err
	}
	return r.many(ctx, tenantID.String(),
		"SELECT "+propertyViewingCols+" FROM property.property_viewings WHERE tenant_id = $1 AND scheduled_at >= $2 AND scheduled_at < $3 ORDER BY scheduled_at ASC",
		tenantID.String(), dateTime, dateTime.Add(24*time.Hour))
}

func (r *PropertyViewingRepository) FindByStatus(ctx context.Context, status propertyDomain.ViewingStatus, tenantID domain.ID, limit, offset int) ([]*propertyDomain.PropertyViewing, int64, error) {
	var total int64
	if err := database.InTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return tx.QueryRow(ctx, "SELECT COUNT(*) FROM property.property_viewings WHERE status = $1 AND tenant_id = $2", string(status), tenantID.String()).Scan(&total)
		}); err != nil {
		return nil, 0, err
	}
	sqlText := "SELECT " + propertyViewingCols + " FROM property.property_viewings WHERE status = $1 AND tenant_id = $2 ORDER BY scheduled_at DESC"
	args := []interface{}{string(status), tenantID.String()}
	if limit > 0 {
		args = append(args, limit)
		sqlText += fmt.Sprintf(" LIMIT $%d", len(args))
	}
	if offset > 0 {
		args = append(args, offset)
		sqlText += fmt.Sprintf(" OFFSET $%d", len(args))
	}
	viewings, err := r.many(ctx, tenantID.String(), sqlText, args...)
	return viewings, total, err
}

func (r *PropertyViewingRepository) FindUpcoming(ctx context.Context, tenantID domain.ID, days int) ([]*propertyDomain.PropertyViewing, error) {
	now := time.Now()
	return r.many(ctx, tenantID.String(), `
		SELECT `+propertyViewingCols+` FROM property.property_viewings
		WHERE tenant_id = $1 AND scheduled_at >= $2 AND scheduled_at <= $3 AND status IN ($4, $5)
		ORDER BY scheduled_at ASC`,
		tenantID.String(), now, now.AddDate(0, 0, days),
		string(propertyDomain.ViewingStatusScheduled), string(propertyDomain.ViewingStatusConfirmed))
}

// CountByProperty counts viewings whose listing (sales or rental) is for the
// given property. Replaces a pre-existing invalid GORM join with a UNION of the
// two listing tables.
func (r *PropertyViewingRepository) CountByProperty(ctx context.Context, propertyID domain.ID) (int64, error) {
	var count int64
	err := database.InTenantTx(ctx, r.pool, database.TenantFromContext(ctx), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return tx.QueryRow(ctx, `
				SELECT COUNT(*) FROM property.property_viewings v
				WHERE v.listing_id IN (
					SELECT id FROM property.sales_listings WHERE property_id = $1
					UNION SELECT id FROM property.rental_listings WHERE property_id = $1
				)`, propertyID.String()).Scan(&count)
		})
	return count, err
}

func (r *PropertyViewingRepository) GetViewingStats(ctx context.Context, tenantID domain.ID) (propertyDomain.ViewingStats, error) {
	var stats propertyDomain.ViewingStats
	stats.ByStatus = make(map[propertyDomain.ViewingStatus]int64)
	stats.ByType = make(map[propertyDomain.ViewingType]int64)
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			var avg *float64
			if e := tx.QueryRow(ctx, `
				SELECT COUNT(*),
					COUNT(*) FILTER (WHERE status = 'completed'),
					COUNT(*) FILTER (WHERE status = 'cancelled'),
					COUNT(*) FILTER (WHERE status = 'no_show'),
					AVG(rating) FILTER (WHERE rating IS NOT NULL)
				FROM property.property_viewings WHERE tenant_id = $1`, tenantID.String()).Scan(
				&stats.TotalViewings, &stats.CompletedViewings, &stats.CancelledViewings, &stats.NoShowViewings, &avg); e != nil {
				return e
			}
			if avg != nil {
				stats.AverageRating = *avg
			}
			byStatus, e := tx.Query(ctx, "SELECT status, COUNT(*) FROM property.property_viewings WHERE tenant_id = $1 GROUP BY status", tenantID.String())
			if e != nil {
				return e
			}
			func() {
				defer byStatus.Close()
				for byStatus.Next() {
					var s string
					var c int64
					if e = byStatus.Scan(&s, &c); e != nil {
						return
					}
					stats.ByStatus[propertyDomain.ViewingStatus(s)] = c
				}
				e = byStatus.Err()
			}()
			if e != nil {
				return e
			}
			byType, e := tx.Query(ctx, "SELECT viewing_type, COUNT(*) FROM property.property_viewings WHERE tenant_id = $1 GROUP BY viewing_type", tenantID.String())
			if e != nil {
				return e
			}
			defer byType.Close()
			for byType.Next() {
				var t string
				var c int64
				if e = byType.Scan(&t, &c); e != nil {
					return e
				}
				stats.ByType[propertyDomain.ViewingType(t)] = c
			}
			return byType.Err()
		})
	return stats, err
}

