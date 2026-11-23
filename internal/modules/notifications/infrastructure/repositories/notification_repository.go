package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/notifications/domain"
	notificationsdb "maagi/internal/modules/notifications/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// NotificationRepository implements domain.NotificationRepository over the shared
// pilot pgx pool via sqlc. notifications.notifications has FORCE row-level
// security (tenant_isolation on tenant_id = app.current_tenant()), so every query
// runs inside database.InTenantTx — which enlists in the caller's per-request
// unit-of-work if one is present, else opens a fresh tenant-scoped tx (setting the
// tenant GUC + SET LOCAL ROLE) so RLS scopes every row exactly like the retired
// GORM path. Writes carry the tenant on the aggregate (notification.TenantID); the
// id-only ops (GetByID/Update/Delete) derive it from the request context.
type NotificationRepository struct {
	pool *pgxpool.Pool
}

// NewNotificationRepository creates a sqlc/pgx-backed NotificationRepository.
func NewNotificationRepository(pool *pgxpool.Pool) domain.NotificationRepository {
	return &NotificationRepository{pool: pool}
}

func (r *NotificationRepository) tenant(ctx context.Context) string {
	return database.TenantFromContext(ctx)
}

// Create inserts a new notification.
func (r *NotificationRepository) Create(ctx context.Context, notification *domain.Notification) error {
	params, err := createParamsFromDomain(notification)
	if err != nil {
		return err
	}
	if err := database.InTenantTx(ctx, r.pool, notification.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return notificationsdb.New(tx).CreateNotification(ctx, params)
		}); err != nil {
		return fmt.Errorf("failed to create notification: %w", err)
	}
	return nil
}

// GetByID retrieves a notification by its ID (tenant from context, RLS-scoped).
func (r *NotificationRepository) GetByID(ctx context.Context, id sharedDomain.ID) (*domain.Notification, error) {
	var row notificationsdb.NotificationsNotification
	found := false
	err := database.InTenantTx(ctx, r.pool, r.tenant(ctx), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			rec, err := notificationsdb.New(tx).GetNotificationByID(ctx, idToPgUUID(id))
			if errors.Is(err, pgx.ErrNoRows) {
				return nil
			}
			if err != nil {
				return err
			}
			row = rec
			found = true
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("failed to get notification: %w", err)
	}
	if !found {
		return nil, sharedDomain.NewDomainError("notification_not_found", "Notification not found")
	}
	return rowToNotification(row)
}

// Update persists all mutable fields of a notification.
func (r *NotificationRepository) Update(ctx context.Context, notification *domain.Notification) error {
	params, err := updateParamsFromDomain(notification)
	if err != nil {
		return err
	}
	tenant := notification.TenantID.String()
	if tenant == "" || notification.TenantID.IsEmpty() {
		tenant = r.tenant(ctx)
	}
	if err := database.InTenantTx(ctx, r.pool, tenant, database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return notificationsdb.New(tx).UpdateNotification(ctx, params)
		}); err != nil {
		return fmt.Errorf("failed to update notification: %w", err)
	}
	return nil
}

// Delete removes a notification by ID (tenant from context, RLS-scoped).
func (r *NotificationRepository) Delete(ctx context.Context, id sharedDomain.ID) error {
	if err := database.InTenantTx(ctx, r.pool, r.tenant(ctx), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return notificationsdb.New(tx).DeleteNotification(ctx, idToPgUUID(id))
		}); err != nil {
		return fmt.Errorf("failed to delete notification: %w", err)
	}
	return nil
}

// GetByRecipient retrieves notifications by recipient with pagination.
func (r *NotificationRepository) GetByRecipient(ctx context.Context, recipientID, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Notification, int64, error) {
	var (
		rows  []notificationsdb.NotificationsNotification
		total int64
	)
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			q := notificationsdb.New(tx)
			c, e := q.CountNotificationsByRecipient(ctx, notificationsdb.CountNotificationsByRecipientParams{
				RecipientID: idToPgUUID(recipientID),
				TenantID:    idToPgUUID(tenantID),
			})
			if e != nil {
				return e
			}
			total = c
			rows, e = q.ListNotificationsByRecipient(ctx, notificationsdb.ListNotificationsByRecipientParams{
				RecipientID: idToPgUUID(recipientID),
				TenantID:    idToPgUUID(tenantID),
				Limit:       int32(limit),
				Offset:      int32(offset),
			})
			return e
		})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get notifications: %w", err)
	}
	out, err := rowsToNotifications(rows)
	return out, total, err
}

// GetUnreadByRecipient retrieves unread notifications by recipient with pagination.
func (r *NotificationRepository) GetUnreadByRecipient(ctx context.Context, recipientID, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Notification, int64, error) {
	var (
		rows  []notificationsdb.NotificationsNotification
		total int64
	)
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			q := notificationsdb.New(tx)
			c, e := q.CountUnreadByRecipient(ctx, notificationsdb.CountUnreadByRecipientParams{
				RecipientID: idToPgUUID(recipientID),
				TenantID:    idToPgUUID(tenantID),
			})
			if e != nil {
				return e
			}
			total = c
			rows, e = q.ListUnreadByRecipient(ctx, notificationsdb.ListUnreadByRecipientParams{
				RecipientID: idToPgUUID(recipientID),
				TenantID:    idToPgUUID(tenantID),
				Limit:       int32(limit),
				Offset:      int32(offset),
			})
			return e
		})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get unread notifications: %w", err)
	}
	out, err := rowsToNotifications(rows)
	return out, total, err
}

// GetByTenant retrieves notifications by tenant with pagination.
func (r *NotificationRepository) GetByTenant(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Notification, int64, error) {
	var (
		rows  []notificationsdb.NotificationsNotification
		total int64
	)
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			q := notificationsdb.New(tx)
			c, e := q.CountNotificationsByTenant(ctx, idToPgUUID(tenantID))
			if e != nil {
				return e
			}
			total = c
			rows, e = q.ListNotificationsByTenant(ctx, notificationsdb.ListNotificationsByTenantParams{
				TenantID: idToPgUUID(tenantID),
				Limit:    int32(limit),
				Offset:   int32(offset),
			})
			return e
		})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get notifications: %w", err)
	}
	out, err := rowsToNotifications(rows)
	return out, total, err
}

// GetByStatus retrieves notifications by status with pagination.
func (r *NotificationRepository) GetByStatus(ctx context.Context, status domain.NotificationStatus, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Notification, int64, error) {
	var (
		rows  []notificationsdb.NotificationsNotification
		total int64
	)
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			q := notificationsdb.New(tx)
			c, e := q.CountNotificationsByStatus(ctx, notificationsdb.CountNotificationsByStatusParams{
				Status:   pgText(string(status)),
				TenantID: idToPgUUID(tenantID),
			})
			if e != nil {
				return e
			}
			total = c
			rows, e = q.ListNotificationsByStatus(ctx, notificationsdb.ListNotificationsByStatusParams{
				Status:   pgText(string(status)),
				TenantID: idToPgUUID(tenantID),
				Limit:    int32(limit),
				Offset:   int32(offset),
			})
			return e
		})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get notifications by status: %w", err)
	}
	out, err := rowsToNotifications(rows)
	return out, total, err
}

// GetByChannel retrieves notifications by channel with pagination.
func (r *NotificationRepository) GetByChannel(ctx context.Context, channel domain.NotificationChannel, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Notification, int64, error) {
	var (
		rows  []notificationsdb.NotificationsNotification
		total int64
	)
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			q := notificationsdb.New(tx)
			c, e := q.CountNotificationsByChannel(ctx, notificationsdb.CountNotificationsByChannelParams{
				Channel:  string(channel),
				TenantID: idToPgUUID(tenantID),
			})
			if e != nil {
				return e
			}
			total = c
			rows, e = q.ListNotificationsByChannel(ctx, notificationsdb.ListNotificationsByChannelParams{
				Channel:  string(channel),
				TenantID: idToPgUUID(tenantID),
				Limit:    int32(limit),
				Offset:   int32(offset),
			})
			return e
		})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get notifications by channel: %w", err)
	}
	out, err := rowsToNotifications(rows)
	return out, total, err
}

// GetByType retrieves notifications by type with pagination.
func (r *NotificationRepository) GetByType(ctx context.Context, notificationType domain.NotificationType, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Notification, int64, error) {
	var (
		rows  []notificationsdb.NotificationsNotification
		total int64
	)
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			q := notificationsdb.New(tx)
			c, e := q.CountNotificationsByType(ctx, notificationsdb.CountNotificationsByTypeParams{
				Type:     string(notificationType),
				TenantID: idToPgUUID(tenantID),
			})
			if e != nil {
				return e
			}
			total = c
			rows, e = q.ListNotificationsByType(ctx, notificationsdb.ListNotificationsByTypeParams{
				Type:     string(notificationType),
				TenantID: idToPgUUID(tenantID),
				Limit:    int32(limit),
				Offset:   int32(offset),
			})
			return e
		})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get notifications by type: %w", err)
	}
	out, err := rowsToNotifications(rows)
	return out, total, err
}

// GetByContext retrieves notifications by context.
func (r *NotificationRepository) GetByContext(ctx context.Context, contextType string, contextID, tenantID sharedDomain.ID) ([]*domain.Notification, error) {
	var rows []notificationsdb.NotificationsNotification
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			var e error
			rows, e = notificationsdb.New(tx).ListNotificationsByContext(ctx, notificationsdb.ListNotificationsByContextParams{
				ContextType: pgText(contextType),
				ContextID:   idToPgUUID(contextID),
				TenantID:    idToPgUUID(tenantID),
			})
			return e
		})
	if err != nil {
		return nil, fmt.Errorf("failed to get notifications by context: %w", err)
	}
	return rowsToNotifications(rows)
}

// GetByBatch retrieves notifications by batch ID.
func (r *NotificationRepository) GetByBatch(ctx context.Context, batchID string, tenantID sharedDomain.ID) ([]*domain.Notification, error) {
	var rows []notificationsdb.NotificationsNotification
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			var e error
			rows, e = notificationsdb.New(tx).ListNotificationsByBatch(ctx, notificationsdb.ListNotificationsByBatchParams{
				BatchID:  pgText(batchID),
				TenantID: idToPgUUID(tenantID),
			})
			return e
		})
	if err != nil {
		return nil, fmt.Errorf("failed to get notifications by batch: %w", err)
	}
	return rowsToNotifications(rows)
}

// GetPendingNotifications retrieves pending notifications for a channel (tenant
// from context — RLS-scoped; these background sweeps carry no tenant param).
func (r *NotificationRepository) GetPendingNotifications(ctx context.Context, channel domain.NotificationChannel, limit int) ([]*domain.Notification, error) {
	var rows []notificationsdb.NotificationsNotification
	err := database.InTenantTx(ctx, r.pool, r.tenant(ctx), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			var e error
			rows, e = notificationsdb.New(tx).ListPendingNotifications(ctx, notificationsdb.ListPendingNotificationsParams{
				Channel:     string(channel),
				NextRetryAt: pgTimestamptzFromTime(time.Now()),
				Limit:       int32(limit),
			})
			return e
		})
	if err != nil {
		return nil, fmt.Errorf("failed to get pending notifications: %w", err)
	}
	return rowsToNotifications(rows)
}

// GetRetryableNotifications retrieves notifications that need to be retried.
func (r *NotificationRepository) GetRetryableNotifications(ctx context.Context, channel domain.NotificationChannel, limit int) ([]*domain.Notification, error) {
	var rows []notificationsdb.NotificationsNotification
	err := database.InTenantTx(ctx, r.pool, r.tenant(ctx), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			var e error
			rows, e = notificationsdb.New(tx).ListRetryableNotifications(ctx, notificationsdb.ListRetryableNotificationsParams{
				Channel:     string(channel),
				NextRetryAt: pgTimestamptzFromTime(time.Now()),
				Limit:       int32(limit),
			})
			return e
		})
	if err != nil {
		return nil, fmt.Errorf("failed to get retryable notifications: %w", err)
	}
	return rowsToNotifications(rows)
}

// GetExpiredNotifications retrieves expired notifications (tenant from context).
func (r *NotificationRepository) GetExpiredNotifications(ctx context.Context) ([]*domain.Notification, error) {
	var rows []notificationsdb.NotificationsNotification
	err := database.InTenantTx(ctx, r.pool, r.tenant(ctx), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			var e error
			rows, e = notificationsdb.New(tx).ListExpiredNotifications(ctx, pgTimestamptzFromTime(time.Now()))
			return e
		})
	if err != nil {
		return nil, fmt.Errorf("failed to get expired notifications: %w", err)
	}
	return rowsToNotifications(rows)
}

// GetNotificationStats retrieves notification statistics for a tenant + window.
func (r *NotificationRepository) GetNotificationStats(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time) (*domain.NotificationStats, error) {
	stats := &domain.NotificationStats{
		TenantID:           tenantID,
		Period:             fmt.Sprintf("%s to %s", from.Format("2006-01-02"), to.Format("2006-01-02")),
		ByType:             make(map[domain.NotificationType]int64),
		ByChannel:          make(map[domain.NotificationChannel]int64),
		ByStatus:           make(map[domain.NotificationStatus]int64),
		ByPriority:         make(map[domain.NotificationPriority]int64),
		TopRecipients:      make([]domain.RecipientStats, 0),
		HourlyDistribution: make([]domain.HourlyStats, 0),
	}

	pgTenant := idToPgUUID(tenantID)
	pgFrom := pgTimestamptzFromTime(from)
	pgTo := pgTimestamptzFromTime(to)

	err := database.InTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			q := notificationsdb.New(tx)
			var e error

			if stats.TotalSent, e = q.CountNotificationsSentBetween(ctx, notificationsdb.CountNotificationsSentBetweenParams{
				TenantID: pgTenant, CreatedAt: pgFrom, CreatedAt_2: pgTo,
			}); e != nil {
				return fmt.Errorf("total sent: %w", e)
			}
			if stats.TotalDelivered, e = q.CountNotificationsDeliveredBetween(ctx, notificationsdb.CountNotificationsDeliveredBetweenParams{
				TenantID: pgTenant, CreatedAt: pgFrom, CreatedAt_2: pgTo,
			}); e != nil {
				return fmt.Errorf("delivered: %w", e)
			}
			if stats.TotalRead, e = q.CountNotificationsReadBetween(ctx, notificationsdb.CountNotificationsReadBetweenParams{
				TenantID: pgTenant, CreatedAt: pgFrom, CreatedAt_2: pgTo,
			}); e != nil {
				return fmt.Errorf("read: %w", e)
			}
			if stats.TotalFailed, e = q.CountNotificationsFailedBetween(ctx, notificationsdb.CountNotificationsFailedBetweenParams{
				TenantID: pgTenant, CreatedAt: pgFrom, CreatedAt_2: pgTo,
			}); e != nil {
				return fmt.Errorf("failed: %w", e)
			}

			typeRows, e := q.CountNotificationsByTypeBetween(ctx, notificationsdb.CountNotificationsByTypeBetweenParams{
				TenantID: pgTenant, CreatedAt: pgFrom, CreatedAt_2: pgTo,
			})
			if e != nil {
				return fmt.Errorf("by type: %w", e)
			}
			for _, tr := range typeRows {
				stats.ByType[domain.NotificationType(tr.Type)] = tr.Count
			}

			channelRows, e := q.CountNotificationsByChannelBetween(ctx, notificationsdb.CountNotificationsByChannelBetweenParams{
				TenantID: pgTenant, CreatedAt: pgFrom, CreatedAt_2: pgTo,
			})
			if e != nil {
				return fmt.Errorf("by channel: %w", e)
			}
			for _, cr := range channelRows {
				stats.ByChannel[domain.NotificationChannel(cr.Channel)] = cr.Count
			}

			statusRows, e := q.CountNotificationsByStatusBetween(ctx, notificationsdb.CountNotificationsByStatusBetweenParams{
				TenantID: pgTenant, CreatedAt: pgFrom, CreatedAt_2: pgTo,
			})
			if e != nil {
				return fmt.Errorf("by status: %w", e)
			}
			for _, sr := range statusRows {
				stats.ByStatus[domain.NotificationStatus(pgTextValue(sr.Status))] = sr.Count
			}

			topRows, e := q.TopRecipientsBetween(ctx, notificationsdb.TopRecipientsBetweenParams{
				TenantID: pgTenant, CreatedAt: pgFrom, CreatedAt_2: pgTo,
			})
			if e != nil {
				return fmt.Errorf("top recipients: %w", e)
			}
			for _, tr := range topRows {
				rs := domain.RecipientStats{
					RecipientID:   pgUUIDToID(tr.RecipientID),
					TotalReceived: tr.TotalReceived,
					TotalRead:     tr.TotalRead,
				}
				if la, ok := tr.LastActivity.(time.Time); ok {
					rs.LastActivity = la
				}
				stats.TopRecipients = append(stats.TopRecipients, rs)
			}
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("failed to get notification stats: %w", err)
	}

	if stats.TotalSent > 0 {
		stats.DeliveryRate = (float64(stats.TotalDelivered) / float64(stats.TotalSent)) * 100
		stats.ReadRate = (float64(stats.TotalRead) / float64(stats.TotalSent)) * 100
		stats.FailureRate = (float64(stats.TotalFailed) / float64(stats.TotalSent)) * 100
	}
	for i := range stats.TopRecipients {
		if stats.TopRecipients[i].TotalReceived > 0 {
			stats.TopRecipients[i].ReadRate = (float64(stats.TopRecipients[i].TotalRead) / float64(stats.TopRecipients[i].TotalReceived)) * 100
		}
	}
	return stats, nil
}

// GetUnreadCount retrieves the count of unread notifications for a recipient.
func (r *NotificationRepository) GetUnreadCount(ctx context.Context, recipientID, tenantID sharedDomain.ID) (int64, error) {
	var count int64
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			var e error
			count, e = notificationsdb.New(tx).GetUnreadCount(ctx, notificationsdb.GetUnreadCountParams{
				RecipientID: idToPgUUID(recipientID),
				TenantID:    idToPgUUID(tenantID),
			})
			return e
		})
	if err != nil {
		return 0, fmt.Errorf("failed to get unread count: %w", err)
	}
	return count, nil
}

// GetDeliveryStats retrieves delivery statistics for a channel.
func (r *NotificationRepository) GetDeliveryStats(ctx context.Context, channel domain.NotificationChannel, tenantID sharedDomain.ID, from, to time.Time) (*domain.ChannelStats, error) {
	stats := &domain.ChannelStats{
		Channel:      channel,
		CommonErrors: make([]domain.ErrorStats, 0),
	}
	pgTenant := idToPgUUID(tenantID)
	pgFrom := pgTimestamptzFromTime(from)
	pgTo := pgTimestamptzFromTime(to)

	err := database.InTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			q := notificationsdb.New(tx)
			var e error
			if stats.TotalSent, e = q.CountDeliveryStatsSent(ctx, notificationsdb.CountDeliveryStatsSentParams{
				Channel: string(channel), TenantID: pgTenant, CreatedAt: pgFrom, CreatedAt_2: pgTo,
			}); e != nil {
				return fmt.Errorf("total sent: %w", e)
			}
			if stats.TotalDelivered, e = q.CountDeliveryStatsDelivered(ctx, notificationsdb.CountDeliveryStatsDeliveredParams{
				Channel: string(channel), TenantID: pgTenant, CreatedAt: pgFrom, CreatedAt_2: pgTo,
			}); e != nil {
				return fmt.Errorf("delivered: %w", e)
			}
			if stats.TotalFailed, e = q.CountDeliveryStatsFailed(ctx, notificationsdb.CountDeliveryStatsFailedParams{
				Channel: string(channel), TenantID: pgTenant, CreatedAt: pgFrom, CreatedAt_2: pgTo,
			}); e != nil {
				return fmt.Errorf("failed: %w", e)
			}
			return nil
		})
	if err != nil {
		return nil, err
	}
	if stats.TotalSent > 0 {
		stats.DeliveryRate = (float64(stats.TotalDelivered) / float64(stats.TotalSent)) * 100
		stats.FailureRate = (float64(stats.TotalFailed) / float64(stats.TotalSent)) * 100
	}
	return stats, nil
}

// BulkCreate creates multiple notifications in one tx.
func (r *NotificationRepository) BulkCreate(ctx context.Context, notifications []*domain.Notification) error {
	if len(notifications) == 0 {
		return nil
	}
	tenant := notifications[0].TenantID.String()
	if err := database.InTenantTx(ctx, r.pool, tenant, database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			q := notificationsdb.New(tx)
			for _, n := range notifications {
				params, e := createParamsFromDomain(n)
				if e != nil {
					return e
				}
				if e := q.CreateNotification(ctx, params); e != nil {
					return e
				}
			}
			return nil
		}); err != nil {
		return fmt.Errorf("failed to bulk create notifications: %w", err)
	}
	return nil
}

// BulkUpdateStatus updates status for multiple notifications (tenant from context).
func (r *NotificationRepository) BulkUpdateStatus(ctx context.Context, ids []sharedDomain.ID, status domain.NotificationStatus) error {
	if len(ids) == 0 {
		return nil
	}
	if err := database.InTenantTx(ctx, r.pool, r.tenant(ctx), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return notificationsdb.New(tx).BulkUpdateNotificationStatus(ctx, notificationsdb.BulkUpdateNotificationStatusParams{
				Column1: idsToPgUUIDs(ids),
				Status:  pgText(string(status)),
			})
		}); err != nil {
		return fmt.Errorf("failed to bulk update status: %w", err)
	}
	return nil
}

// BulkMarkAsRead marks multiple notifications as read for a recipient.
func (r *NotificationRepository) BulkMarkAsRead(ctx context.Context, recipientID, tenantID sharedDomain.ID, ids []sharedDomain.ID) error {
	if len(ids) == 0 {
		return nil
	}
	if err := database.InTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return notificationsdb.New(tx).BulkMarkNotificationsAsRead(ctx, notificationsdb.BulkMarkNotificationsAsReadParams{
				Column1:     idsToPgUUIDs(ids),
				RecipientID: idToPgUUID(recipientID),
				TenantID:    idToPgUUID(tenantID),
				ReadAt:      pgTimestamptzFromTime(time.Now()),
			})
		}); err != nil {
		return fmt.Errorf("failed to bulk mark as read: %w", err)
	}
	return nil
}

// DeleteOldNotifications deletes old, non-pending notifications (tenant from ctx).
func (r *NotificationRepository) DeleteOldNotifications(ctx context.Context, olderThan time.Time, limit int) (int64, error) {
	var affected int64
	if err := database.InTenantTx(ctx, r.pool, r.tenant(ctx), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			var e error
			affected, e = notificationsdb.New(tx).DeleteOldNotifications(ctx, notificationsdb.DeleteOldNotificationsParams{
				CreatedAt: pgTimestamptzFromTime(olderThan),
				Limit:     int32(limit),
			})
			return e
		}); err != nil {
		return 0, fmt.Errorf("failed to delete old notifications: %w", err)
	}
	return affected, nil
}

// DeleteByRecipient deletes all notifications for a recipient.
func (r *NotificationRepository) DeleteByRecipient(ctx context.Context, recipientID, tenantID sharedDomain.ID) error {
	if err := database.InTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return notificationsdb.New(tx).DeleteNotificationsByRecipient(ctx, notificationsdb.DeleteNotificationsByRecipientParams{
				RecipientID: idToPgUUID(recipientID),
				TenantID:    idToPgUUID(tenantID),
			})
		}); err != nil {
		return fmt.Errorf("failed to delete notifications by recipient: %w", err)
	}
	return nil
}

// --- mappers -----------------------------------------------------------------

func marshalNotificationData(d domain.NotificationData) ([]byte, error) {
	b, err := json.Marshal(d)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal notification data: %w", err)
	}
	if len(b) == 0 {
		return []byte("{}"), nil
	}
	return b, nil
}

func createParamsFromDomain(n *domain.Notification) (notificationsdb.CreateNotificationParams, error) {
	data, err := marshalNotificationData(n.Data)
	if err != nil {
		return notificationsdb.CreateNotificationParams{}, err
	}
	createdAt := n.CreatedAt
	if createdAt.IsZero() {
		createdAt = time.Now().UTC()
	}
	updatedAt := n.UpdatedAt
	if updatedAt.IsZero() {
		updatedAt = createdAt
	}
	return notificationsdb.CreateNotificationParams{
		ID:               idToPgUUID(n.ID),
		TenantID:         idToPgUUID(n.TenantID),
		CreatedAt:        pgTimestamptzFromTime(createdAt),
		UpdatedAt:        pgTimestamptzFromTime(updatedAt),
		CreatedBy:        idToPgUUID(n.CreatedBy),
		UpdatedBy:        idToPgUUID(n.UpdatedBy),
		Type:             string(n.Type),
		Priority:         pgText(string(n.Priority)),
		Channel:          string(n.Channel),
		Status:           pgText(string(n.Status)),
		Title:            n.Title,
		Message:          n.Message,
		Data:             data,
		RecipientID:      idToPgUUID(n.RecipientID),
		RecipientEmail:   pgTextPtr(n.RecipientEmail),
		RecipientPhone:   pgTextPtr(n.RecipientPhone),
		ContextType:      pgTextPtr(n.ContextType),
		ContextID:        idPtrToPgUUID(n.ContextID),
		DeliveredAt:      pgTimestamptzFromTimePtr(n.DeliveredAt),
		ReadAt:           pgTimestamptzFromTimePtr(n.ReadAt),
		ExpiresAt:        pgTimestamptzFromTimePtr(n.ExpiresAt),
		Attempts:         pgInt4(n.Attempts),
		MaxAttempts:      pgInt4(n.MaxAttempts),
		NextRetryAt:      pgTimestamptzFromTimePtr(n.NextRetryAt),
		LastError:        pgTextPtr(n.LastError),
		ExternalID:       pgTextPtr(n.ExternalID),
		ProviderResponse: pgTextPtr(n.ProviderResponse),
		BatchID:          pgTextPtr(n.BatchID),
	}, nil
}

func updateParamsFromDomain(n *domain.Notification) (notificationsdb.UpdateNotificationParams, error) {
	data, err := marshalNotificationData(n.Data)
	if err != nil {
		return notificationsdb.UpdateNotificationParams{}, err
	}
	return notificationsdb.UpdateNotificationParams{
		ID:               idToPgUUID(n.ID),
		UpdatedAt:        pgTimestamptzFromTime(time.Now().UTC()),
		UpdatedBy:        idToPgUUID(n.UpdatedBy),
		Type:             string(n.Type),
		Priority:         pgText(string(n.Priority)),
		Channel:          string(n.Channel),
		Status:           pgText(string(n.Status)),
		Title:            n.Title,
		Message:          n.Message,
		Data:             data,
		RecipientID:      idToPgUUID(n.RecipientID),
		RecipientEmail:   pgTextPtr(n.RecipientEmail),
		RecipientPhone:   pgTextPtr(n.RecipientPhone),
		ContextType:      pgTextPtr(n.ContextType),
		ContextID:        idPtrToPgUUID(n.ContextID),
		DeliveredAt:      pgTimestamptzFromTimePtr(n.DeliveredAt),
		ReadAt:           pgTimestamptzFromTimePtr(n.ReadAt),
		ExpiresAt:        pgTimestamptzFromTimePtr(n.ExpiresAt),
		Attempts:         pgInt4(n.Attempts),
		MaxAttempts:      pgInt4(n.MaxAttempts),
		NextRetryAt:      pgTimestamptzFromTimePtr(n.NextRetryAt),
		LastError:        pgTextPtr(n.LastError),
		ExternalID:       pgTextPtr(n.ExternalID),
		ProviderResponse: pgTextPtr(n.ProviderResponse),
		BatchID:          pgTextPtr(n.BatchID),
	}, nil
}

func rowToNotification(row notificationsdb.NotificationsNotification) (*domain.Notification, error) {
	n := &domain.Notification{
		Type:             domain.NotificationType(row.Type),
		Priority:         domain.NotificationPriority(pgTextValue(row.Priority)),
		Channel:          domain.NotificationChannel(row.Channel),
		Status:           domain.NotificationStatus(pgTextValue(row.Status)),
		Title:            row.Title,
		Message:          row.Message,
		RecipientID:      pgUUIDToID(row.RecipientID),
		RecipientEmail:   pgTextToPtr(row.RecipientEmail),
		RecipientPhone:   pgTextToPtr(row.RecipientPhone),
		TenantID:         pgUUIDToID(row.TenantID),
		ContextType:      pgTextToPtr(row.ContextType),
		ContextID:        pgUUIDToIDPtr(row.ContextID),
		DeliveredAt:      timePtrFromPg(row.DeliveredAt),
		ReadAt:           timePtrFromPg(row.ReadAt),
		ExpiresAt:        timePtrFromPg(row.ExpiresAt),
		Attempts:         pgInt4Value(row.Attempts),
		MaxAttempts:      pgInt4Value(row.MaxAttempts),
		NextRetryAt:      timePtrFromPg(row.NextRetryAt),
		LastError:        pgTextToPtr(row.LastError),
		ExternalID:       pgTextToPtr(row.ExternalID),
		ProviderResponse: pgTextToPtr(row.ProviderResponse),
		CreatedBy:        pgUUIDToID(row.CreatedBy),
		BatchID:          pgTextToPtr(row.BatchID),
	}
	// Embedded Entity fields (ID / timestamps / updated_by / tenant / created_by).
	n.ID = pgUUIDToID(row.ID)
	n.CreatedAt = timeFromPg(row.CreatedAt)
	n.UpdatedAt = timeFromPg(row.UpdatedAt)
	n.UpdatedBy = pgUUIDToID(row.UpdatedBy)
	n.Entity.TenantID = pgUUIDToID(row.TenantID)
	n.Entity.CreatedBy = pgUUIDToID(row.CreatedBy)

	if len(row.Data) > 0 {
		var d domain.NotificationData
		if err := json.Unmarshal(row.Data, &d); err == nil {
			n.Data = d
		}
	}
	return n, nil
}

func rowsToNotifications(rows []notificationsdb.NotificationsNotification) ([]*domain.Notification, error) {
	out := make([]*domain.Notification, 0, len(rows))
	for _, row := range rows {
		n, err := rowToNotification(row)
		if err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, nil
}
