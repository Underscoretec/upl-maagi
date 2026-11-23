package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/messaging/domain"
	messagingsqlc "maagi/internal/modules/messaging/infrastructure/sqlc"
	messagingdb "maagi/internal/modules/messaging/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/database/pgconv"
)

// AnnouncementRepository implements domain.AnnouncementRepository via sqlc on the pgx pilot pool.
// messaging.announcements is FORCE RLS: tenant-scoped methods run through database.InTenantTx scoped
// to the announcement's / caller's tenant; the two cross-tenant scheduler reads go through SECURITY
// DEFINER functions under database.RunInSystemTx (a NOBYPASSRLS read with no tenant GUC would see
// zero rows). announcement_acknowledgments has no tenant_id (FK to the announcement).
type AnnouncementRepository struct {
	pool *pgxpool.Pool
}

// NewAnnouncementRepository creates a new sqlc/pgx-backed AnnouncementRepository.
func NewAnnouncementRepository(pool *pgxpool.Pool) domain.AnnouncementRepository {
	return &AnnouncementRepository{pool: pool}
}

// Create inserts a new announcement.
func (r *AnnouncementRepository) Create(ctx context.Context, ann *domain.Announcement) error {
	return database.InTenantTx(ctx, r.pool, ann.TenantID.String(), roleOrAppUser(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			ta, dc, meta, err := announcementJSONB(ann)
			if err != nil {
				return err
			}
			if err := messagingsqlc.NewQuerier(tx).CreateAnnouncement(ctx, messagingdb.CreateAnnouncementParams{
				ID:                     pgconv.IDToPgUUID(ann.ID),
				TenantID:               pgconv.IDToPgUUID(ann.TenantID),
				Title:                  ann.Title,
				Content:                ann.Content,
				Priority:               string(ann.Priority),
				Status:                 string(ann.Status),
				TargetAudience:         jsonArg(ta),
				DeliveryChannels:       jsonArg(dc),
				ScheduledAt:            pgconv.PgTimestamptzPtr(ann.ScheduledAt),
				PublishedAt:            pgconv.PgTimestamptzPtr(ann.PublishedAt),
				ExpiresAt:              pgconv.PgTimestamptzPtr(ann.ExpiresAt),
				ViewCount:              int32(ann.ViewCount),
				AcknowledgmentCount:    int32(ann.AcknowledgmentCount),
				RequiresAcknowledgment: ann.RequiresAcknowledgment,
				Metadata:               jsonArg(meta),
				CreatedAt:              pgconv.PgTimestamptz(orNow(ann.CreatedAt)),
				UpdatedAt:              pgconv.PgTimestamptz(orNow(ann.UpdatedAt)),
				DeletedAt:              pgconv.PgTimestamptzPtr(ann.DeletedAt),
				CreatedBy:              pgconv.IDToPgUUID(ann.CreatedBy),
				UpdatedBy:              pgconv.IDOrNull(ann.UpdatedBy),
				Version:                int32(orOne(ann.Version)),
			}); err != nil {
				return fmt.Errorf("failed to create announcement: %w", err)
			}
			return nil
		})
}

// GetByID retrieves an announcement by ID with tenant isolation.
func (r *AnnouncementRepository) GetByID(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.Announcement, error) {
	var out *domain.Announcement
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), roleOrAppUser(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := messagingsqlc.NewQuerier(tx).GetAnnouncementByID(ctx, messagingdb.GetAnnouncementByIDParams{
				ID: pgconv.IDToPgUUID(id), TenantID: pgconv.IDToPgUUID(tenantID),
			})
			if err != nil {
				if errors.Is(err, pgx.ErrNoRows) {
					return sharedDomain.NewDomainError("announcement_not_found", "Announcement not found")
				}
				return fmt.Errorf("failed to get announcement: %w", err)
			}
			a, err := annToDomain(row)
			if err != nil {
				return err
			}
			out = a
			return nil
		})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// List retrieves announcements with filters and tenant isolation. The published/expired status
// filters apply on-the-fly expiration logic (published excludes past-expiry; expired includes
// published-but-past-expiry), and the returned rows have their display status flipped to expired
// when past expiry — matching the prior GORM behaviour.
func (r *AnnouncementRepository) List(ctx context.Context, tenantID sharedDomain.ID, filters domain.AnnouncementFilters) ([]domain.Announcement, int64, error) {
	now := time.Now()
	var announcements []domain.Announcement
	var total int64
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), roleOrAppUser(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			q := messagingsqlc.NewQuerier(tx)
			var err error
			total, err = q.CountAnnouncements(ctx, messagingdb.CountAnnouncementsParams{
				TenantID: pgconv.IDToPgUUID(tenantID),
				Status:   nargAnnouncementStatus(filters.Status),
				Now:      pgconv.PgTimestamptz(now),
				Priority: nargAnnouncementPriority(filters.Priority),
				Search:   nargSearch(filters.Search),
			})
			if err != nil {
				return fmt.Errorf("failed to count announcements: %w", err)
			}
			lim, off := pageToLimitOffset(filters.Limit, filters.Page)
			rows, err := q.ListAnnouncements(ctx, messagingdb.ListAnnouncementsParams{
				TenantID: pgconv.IDToPgUUID(tenantID),
				Status:   nargAnnouncementStatus(filters.Status),
				Now:      pgconv.PgTimestamptz(now),
				Priority: nargAnnouncementPriority(filters.Priority),
				Search:   nargSearch(filters.Search),
				Lim:      lim,
				Off:      off,
			})
			if err != nil {
				return fmt.Errorf("failed to list announcements: %w", err)
			}
			announcements, err = annsToDomain(rows)
			return err
		})
	if err != nil {
		return nil, 0, err
	}
	flipExpiredForDisplay(announcements, now)
	return announcements, total, nil
}

// Update saves an announcement's mutable fields. Scoped to the announcement's OWN tenant so it works
// both for the normal request path and for the background scheduler (which updates announcements
// across tenants, each under its own tenant tx).
func (r *AnnouncementRepository) Update(ctx context.Context, ann *domain.Announcement) error {
	ann.UpdatedAt = time.Now()
	return database.InTenantTx(ctx, r.pool, ann.TenantID.String(), roleOrAppUser(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			ta, dc, meta, err := announcementJSONB(ann)
			if err != nil {
				return err
			}
			if err := messagingsqlc.NewQuerier(tx).UpdateAnnouncement(ctx, messagingdb.UpdateAnnouncementParams{
				ID:                     pgconv.IDToPgUUID(ann.ID),
				Title:                  ann.Title,
				Content:                ann.Content,
				Priority:               string(ann.Priority),
				Status:                 string(ann.Status),
				TargetAudience:         ta,
				DeliveryChannels:       dc,
				ScheduledAt:            pgconv.PgTimestamptzPtr(ann.ScheduledAt),
				PublishedAt:            pgconv.PgTimestamptzPtr(ann.PublishedAt),
				ExpiresAt:              pgconv.PgTimestamptzPtr(ann.ExpiresAt),
				ViewCount:              int32(ann.ViewCount),
				AcknowledgmentCount:    int32(ann.AcknowledgmentCount),
				RequiresAcknowledgment: ann.RequiresAcknowledgment,
				Metadata:               meta,
				UpdatedAt:              pgconv.PgTimestamptz(ann.UpdatedAt),
				UpdatedBy:              pgconv.IDOrNull(ann.UpdatedBy),
				Version:                int32(ann.Version),
			}); err != nil {
				return fmt.Errorf("failed to update announcement: %w", err)
			}
			return nil
		})
}

// Delete soft-deletes an announcement with tenant isolation.
func (r *AnnouncementRepository) Delete(ctx context.Context, id, tenantID sharedDomain.ID) error {
	return database.InTenantTx(ctx, r.pool, tenantID.String(), roleOrAppUser(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			n, err := messagingsqlc.NewQuerier(tx).SoftDeleteAnnouncement(ctx, messagingdb.SoftDeleteAnnouncementParams{
				DeletedAt: pgconv.PgTimestamptz(time.Now()),
				ID:        pgconv.IDToPgUUID(id),
				TenantID:  pgconv.IDToPgUUID(tenantID),
			})
			if err != nil {
				return fmt.Errorf("failed to delete announcement: %w", err)
			}
			if n == 0 {
				return sharedDomain.NewDomainError("announcement_not_found", "Announcement not found or already deleted")
			}
			return nil
		})
}

// GetScheduledForPublishing returns scheduled announcements due to publish, ACROSS ALL TENANTS, for
// the background scheduler (no tenant in scope). Reads via the messaging.list_scheduled_announcements_due
// SECURITY DEFINER function under RunInSystemTx — announcements is FORCE RLS.
func (r *AnnouncementRepository) GetScheduledForPublishing(ctx context.Context) ([]domain.Announcement, error) {
	return r.systemList(ctx, func(q *messagingdb.Queries) ([]messagingdb.MessagingAnnouncement, error) {
		return q.ListScheduledAnnouncementsDue(ctx, pgconv.PgTimestamptz(time.Now()))
	})
}

// GetExpiredPublished returns published announcements past their expiry, ACROSS ALL TENANTS, for the
// background scheduler. Reads via messaging.list_expired_published_announcements under RunInSystemTx.
func (r *AnnouncementRepository) GetExpiredPublished(ctx context.Context) ([]domain.Announcement, error) {
	return r.systemList(ctx, func(q *messagingdb.Queries) ([]messagingdb.MessagingAnnouncement, error) {
		return q.ListExpiredPublishedAnnouncements(ctx, pgconv.PgTimestamptz(time.Now()))
	})
}

func (r *AnnouncementRepository) systemList(ctx context.Context, list func(*messagingdb.Queries) ([]messagingdb.MessagingAnnouncement, error)) ([]domain.Announcement, error) {
	var out []domain.Announcement
	err := database.RunInSystemTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		rows, err := list(messagingsqlc.NewQuerier(tx))
		if err != nil {
			return fmt.Errorf("failed to list announcements: %w", err)
		}
		out, err = annsToDomain(rows)
		return err
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// AddAcknowledgment inserts an acknowledgment and increments the announcement's count atomically.
func (r *AnnouncementRepository) AddAcknowledgment(ctx context.Context, ack *domain.Acknowledgment) error {
	return database.InTenantTx(ctx, r.pool, database.TenantFromContext(ctx), roleOrAppUser(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			meta, err := jsonbMarshal(len(ack.Metadata) == 0, ack.Metadata)
			if err != nil {
				return err
			}
			q := messagingsqlc.NewQuerier(tx)
			if err := q.InsertAcknowledgment(ctx, messagingdb.InsertAcknowledgmentParams{
				ID:             pgconv.IDToPgUUID(ack.ID),
				AnnouncementID: pgconv.IDToPgUUID(ack.AnnouncementID),
				UserID:         pgconv.IDToPgUUID(ack.UserID),
				AcknowledgedAt: pgconv.PgTimestamptz(orNow(ack.AcknowledgedAt)),
				Channel:        string(ack.Channel),
				Metadata:       jsonArg(meta),
			}); err != nil {
				return fmt.Errorf("failed to add acknowledgment: %w", err)
			}
			if err := q.IncrementAcknowledgmentCount(ctx, pgconv.IDToPgUUID(ack.AnnouncementID)); err != nil {
				return fmt.Errorf("failed to update acknowledgment count: %w", err)
			}
			return nil
		})
}

// GetAcknowledgment retrieves a specific acknowledgment (nil, nil when the user hasn't acknowledged).
func (r *AnnouncementRepository) GetAcknowledgment(ctx context.Context, announcementID, userID sharedDomain.ID) (*domain.Acknowledgment, error) {
	var out *domain.Acknowledgment
	err := database.InTenantTx(ctx, r.pool, database.TenantFromContext(ctx), roleOrAppUser(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := messagingsqlc.NewQuerier(tx).GetAcknowledgment(ctx, messagingdb.GetAcknowledgmentParams{
				AnnouncementID: pgconv.IDToPgUUID(announcementID), UserID: pgconv.IDToPgUUID(userID),
			})
			if err != nil {
				if errors.Is(err, pgx.ErrNoRows) {
					return nil // not acknowledged is not an error
				}
				return fmt.Errorf("failed to get acknowledgment: %w", err)
			}
			out = ackToDomain(row)
			return nil
		})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// GetAcknowledgments retrieves all acknowledgments for an announcement.
func (r *AnnouncementRepository) GetAcknowledgments(ctx context.Context, announcementID sharedDomain.ID) ([]domain.Acknowledgment, error) {
	var acks []domain.Acknowledgment
	err := database.InTenantTx(ctx, r.pool, database.TenantFromContext(ctx), roleOrAppUser(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := messagingsqlc.NewQuerier(tx).ListAcknowledgments(ctx, pgconv.IDToPgUUID(announcementID))
			if err != nil {
				return fmt.Errorf("failed to get acknowledgments: %w", err)
			}
			acks = make([]domain.Acknowledgment, 0, len(rows))
			for _, row := range rows {
				acks = append(acks, *ackToDomain(row))
			}
			return nil
		})
	if err != nil {
		return nil, err
	}
	return acks, nil
}

// HasUserAcknowledged reports whether a user has acknowledged an announcement.
func (r *AnnouncementRepository) HasUserAcknowledged(ctx context.Context, announcementID, userID sharedDomain.ID) (bool, error) {
	var count int64
	err := database.InTenantTx(ctx, r.pool, database.TenantFromContext(ctx), roleOrAppUser(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			var err error
			count, err = messagingsqlc.NewQuerier(tx).CountUserAcknowledgment(ctx, messagingdb.CountUserAcknowledgmentParams{
				AnnouncementID: pgconv.IDToPgUUID(announcementID), UserID: pgconv.IDToPgUUID(userID),
			})
			return err
		})
	if err != nil {
		return false, fmt.Errorf("failed to check acknowledgment: %w", err)
	}
	return count > 0, nil
}

// GetForUser retrieves published, unexpired announcements visible to a user by target-audience.
func (r *AnnouncementRepository) GetForUser(ctx context.Context, userID, tenantID sharedDomain.ID, filters domain.AnnouncementFilters) ([]domain.Announcement, int64, error) {
	now := time.Now()
	applyTargeting := filters.UserRole != nil && filters.UserID != nil
	audienceTypes := []string{}
	var userIDsJSON json.RawMessage
	if applyTargeting {
		role := strings.ToLower(strings.ReplaceAll(*filters.UserRole, " ", "_"))
		audienceTypes = append(audienceTypes, string(domain.TargetAudienceAll))
		if role == "renter" || role == "tenant" {
			audienceTypes = append(audienceTypes, string(domain.TargetAudienceAllRenters))
		}
		if role == "owner" || role == "property_owner" {
			audienceTypes = append(audienceTypes, string(domain.TargetAudienceAllOwners))
		}
		userIDsJSON = json.RawMessage(fmt.Sprintf(`["%s"]`, filters.UserID.String()))
	}

	var announcements []domain.Announcement
	var total int64
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), roleOrAppUser(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			q := messagingsqlc.NewQuerier(tx)
			var err error
			total, err = q.CountAnnouncementsForUser(ctx, messagingdb.CountAnnouncementsForUserParams{
				TenantID:       pgconv.IDToPgUUID(tenantID),
				Now:            pgconv.PgTimestamptz(now),
				ApplyTargeting: applyTargeting,
				AudienceTypes:  audienceTypes,
				UserIdsJson:    userIDsJSON,
				Priority:       nargAnnouncementPriority(filters.Priority),
			})
			if err != nil {
				return fmt.Errorf("failed to count user announcements: %w", err)
			}
			lim, off := pageToLimitOffset(filters.Limit, filters.Page)
			rows, err := q.ListAnnouncementsForUser(ctx, messagingdb.ListAnnouncementsForUserParams{
				TenantID:       pgconv.IDToPgUUID(tenantID),
				Now:            pgconv.PgTimestamptz(now),
				ApplyTargeting: applyTargeting,
				AudienceTypes:  audienceTypes,
				UserIdsJson:    userIDsJSON,
				Priority:       nargAnnouncementPriority(filters.Priority),
				Lim:            lim,
				Off:            off,
			})
			if err != nil {
				return fmt.Errorf("failed to get user announcements: %w", err)
			}
			announcements, err = annsToDomain(rows)
			return err
		})
	if err != nil {
		return nil, 0, err
	}
	return announcements, total, nil
}

// --- mappers / helpers ------------------------------------------------------------

func annToDomain(r messagingdb.MessagingAnnouncement) (*domain.Announcement, error) {
	a := &domain.Announcement{
		Title:                  r.Title,
		Content:                r.Content,
		Priority:               domain.AnnouncementPriority(r.Priority),
		Status:                 domain.AnnouncementStatus(r.Status),
		ScheduledAt:            pgconv.TimePtrFromTz(r.ScheduledAt),
		PublishedAt:            pgconv.TimePtrFromTz(r.PublishedAt),
		ExpiresAt:              pgconv.TimePtrFromTz(r.ExpiresAt),
		ViewCount:              int(r.ViewCount),
		AcknowledgmentCount:    int(r.AcknowledgmentCount),
		RequiresAcknowledgment: r.RequiresAcknowledgment,
		Version:                int(r.Version),
	}
	a.ID = pgconv.PgUUIDToID(r.ID)
	a.TenantID = pgconv.PgUUIDToID(r.TenantID)
	a.CreatedAt = pgconv.TimeFromTz(r.CreatedAt)
	a.UpdatedAt = pgconv.TimeFromTz(r.UpdatedAt)
	a.DeletedAt = pgconv.TimePtrFromTz(r.DeletedAt)
	a.CreatedBy = pgconv.PgUUIDToID(r.CreatedBy)
	a.UpdatedBy = pgconv.PgUUIDToID(r.UpdatedBy)
	if err := jsonbUnmarshal(r.TargetAudience, &a.TargetAudience); err != nil {
		return nil, fmt.Errorf("unmarshal target_audience: %w", err)
	}
	if err := jsonbUnmarshal(r.DeliveryChannels, &a.DeliveryChannels); err != nil {
		return nil, fmt.Errorf("unmarshal delivery_channels: %w", err)
	}
	if err := jsonbUnmarshal(r.Metadata, &a.Metadata); err != nil {
		return nil, fmt.Errorf("unmarshal announcement metadata: %w", err)
	}
	return a, nil
}

func annsToDomain(rows []messagingdb.MessagingAnnouncement) ([]domain.Announcement, error) {
	out := make([]domain.Announcement, 0, len(rows))
	for _, row := range rows {
		a, err := annToDomain(row)
		if err != nil {
			return nil, err
		}
		out = append(out, *a)
	}
	return out, nil
}

func ackToDomain(r messagingdb.MessagingAnnouncementAcknowledgment) *domain.Acknowledgment {
	ack := &domain.Acknowledgment{
		Channel: domain.DeliveryChannel(r.Channel),
	}
	ack.ID = pgconv.PgUUIDToID(r.ID)
	ack.AnnouncementID = pgconv.PgUUIDToID(r.AnnouncementID)
	ack.UserID = pgconv.PgUUIDToID(r.UserID)
	ack.AcknowledgedAt = pgconv.TimeFromTz(r.AcknowledgedAt)
	_ = jsonbUnmarshal(r.Metadata, &ack.Metadata)
	return ack
}

// announcementJSONB marshals the three jsonb-backed announcement fields. target_audience is always
// present (non-null column, defaults to {"type":"all"}); delivery_channels/metadata fall back to the
// column default when empty.
func announcementJSONB(a *domain.Announcement) (ta, dc, meta []byte, err error) {
	if ta, err = json.Marshal(a.TargetAudience); err != nil {
		return nil, nil, nil, fmt.Errorf("marshal target_audience: %w", err)
	}
	if dc, err = jsonbMarshal(len(a.DeliveryChannels) == 0, a.DeliveryChannels); err != nil {
		return nil, nil, nil, fmt.Errorf("marshal delivery_channels: %w", err)
	}
	if meta, err = jsonbMarshal(len(a.Metadata) == 0, a.Metadata); err != nil {
		return nil, nil, nil, fmt.Errorf("marshal metadata: %w", err)
	}
	return ta, dc, meta, nil
}

// flipExpiredForDisplay marks published-but-past-expiry rows as expired for display (matches the
// prior GORM List post-processing; does not persist).
func flipExpiredForDisplay(anns []domain.Announcement, now time.Time) {
	for i := range anns {
		if anns[i].Status == domain.AnnouncementStatusPublished &&
			anns[i].ExpiresAt != nil && anns[i].ExpiresAt.Before(now) {
			anns[i].Status = domain.AnnouncementStatusExpired
		}
	}
}

// jsonArg adapts jsonb bytes to the interface{} param sqlc emits for COALESCE'd inserts.
func jsonArg(b []byte) interface{} {
	if b == nil {
		return nil
	}
	return b
}

// roleOrAppUser returns the ctx user role, or app_user when absent (background scheduler path).
func roleOrAppUser(ctx context.Context) string {
	if role := database.UserRoleFromContext(ctx); role != "" {
		return role
	}
	return database.RoleAppUser
}

func orNow(t time.Time) time.Time {
	if t.IsZero() {
		return time.Now()
	}
	return t
}

func orOne(v int) int {
	if v == 0 {
		return 1
	}
	return v
}

func nargAnnouncementStatus(s *domain.AnnouncementStatus) pgtype.Text {
	if s == nil {
		return pgtype.Text{}
	}
	return pgconv.PgText(string(*s))
}

func nargAnnouncementPriority(p *domain.AnnouncementPriority) pgtype.Text {
	if p == nil {
		return pgtype.Text{}
	}
	return pgconv.PgText(string(*p))
}
