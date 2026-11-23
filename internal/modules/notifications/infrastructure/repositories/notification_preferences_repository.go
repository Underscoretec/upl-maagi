package repositories

import (
	"context"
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

// NotificationPreferencesRepository implements
// domain.NotificationPreferencesRepository over the shared pilot pgx pool via
// sqlc. notifications.notification_preferences has FORCE row-level security, so
// every query runs inside database.InTenantTx (enlist-or-open a tenant-scoped tx),
// scoping every row by tenant exactly like the retired GORM path.
type NotificationPreferencesRepository struct {
	pool *pgxpool.Pool
}

// NewNotificationPreferencesRepository creates a sqlc/pgx-backed repository.
func NewNotificationPreferencesRepository(pool *pgxpool.Pool) domain.NotificationPreferencesRepository {
	return &NotificationPreferencesRepository{pool: pool}
}

// Create inserts new notification preferences.
func (r *NotificationPreferencesRepository) Create(ctx context.Context, prefs *domain.NotificationPreferences) error {
	params := createPrefsParams(prefs)
	if err := database.InTenantTx(ctx, r.pool, prefs.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return notificationsdb.New(tx).CreateNotificationPreferences(ctx, params)
		}); err != nil {
		return fmt.Errorf("failed to create notification preferences: %w", err)
	}
	return nil
}

// GetByUser retrieves preferences by user and tenant.
func (r *NotificationPreferencesRepository) GetByUser(ctx context.Context, userID, tenantID sharedDomain.ID) (*domain.NotificationPreferences, error) {
	var row notificationsdb.NotificationsNotificationPreference
	found := false
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			rec, e := notificationsdb.New(tx).GetNotificationPreferencesByUser(ctx, notificationsdb.GetNotificationPreferencesByUserParams{
				UserID:   idToPgUUID(userID),
				TenantID: idToPgUUID(tenantID),
			})
			if errors.Is(e, pgx.ErrNoRows) {
				return nil
			}
			if e != nil {
				return e
			}
			row = rec
			found = true
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("failed to get notification preferences: %w", err)
	}
	if !found {
		return nil, sharedDomain.NewDomainError("preferences_not_found", "Notification preferences not found")
	}
	return prefsRowToDomain(row), nil
}

// Update persists all preference fields.
func (r *NotificationPreferencesRepository) Update(ctx context.Context, prefs *domain.NotificationPreferences) error {
	tenant := prefs.TenantID.String()
	if prefs.TenantID.IsEmpty() {
		tenant = database.TenantFromContext(ctx)
	}
	if err := database.InTenantTx(ctx, r.pool, tenant, database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return notificationsdb.New(tx).UpdateNotificationPreferences(ctx, updatePrefsParams(prefs))
		}); err != nil {
		return fmt.Errorf("failed to update notification preferences: %w", err)
	}
	return nil
}

// Delete removes preferences for a user + tenant.
func (r *NotificationPreferencesRepository) Delete(ctx context.Context, userID, tenantID sharedDomain.ID) error {
	if err := database.InTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return notificationsdb.New(tx).DeleteNotificationPreferences(ctx, notificationsdb.DeleteNotificationPreferencesParams{
				UserID:   idToPgUUID(userID),
				TenantID: idToPgUUID(tenantID),
			})
		}); err != nil {
		return fmt.Errorf("failed to delete notification preferences: %w", err)
	}
	return nil
}

// GetDefault returns default notification preferences (in-memory, no DB).
func (r *NotificationPreferencesRepository) GetDefault() *domain.NotificationPreferences {
	return &domain.NotificationPreferences{
		EmailEnabled:        true,
		SMSEnabled:          false,
		InAppEnabled:        true,
		PushEnabled:         true,
		PropertyAlerts:      true,
		ListingUpdates:      true,
		ViewingReminders:    true,
		PaymentReminders:    true,
		MaintenanceRequests: true,
		SystemAlerts:        true,
		ImmediateDelivery:   true,
		DailyDigest:         false,
		WeeklyDigest:        false,
		QuietHoursEnabled:   false,
		Timezone:            "UTC",
	}
}

// GetOrCreateDefault returns a user's preferences, creating defaults if absent.
func (r *NotificationPreferencesRepository) GetOrCreateDefault(ctx context.Context, userID, tenantID sharedDomain.ID) (*domain.NotificationPreferences, error) {
	prefs, err := r.GetByUser(ctx, userID, tenantID)
	if err != nil {
		var domainErr *sharedDomain.DomainError
		if errors.As(err, &domainErr) && domainErr.Type == "preferences_not_found" {
			defaultPrefs := r.GetDefault()
			defaultPrefs.AggregateRoot = sharedDomain.NewAggregateRoot(sharedDomain.NewID(), tenantID, userID)
			defaultPrefs.UserID = userID
			defaultPrefs.TenantID = tenantID

			if createErr := r.Create(ctx, defaultPrefs); createErr != nil {
				return nil, fmt.Errorf("failed to create default preferences: %w", createErr)
			}
			return defaultPrefs, nil
		}
		return nil, err
	}
	return prefs, nil
}

// UpdateChannelPreferences updates only the channel flags provided.
func (r *NotificationPreferencesRepository) UpdateChannelPreferences(ctx context.Context, userID, tenantID sharedDomain.ID, channelPrefs map[string]bool) error {
	if len(channelPrefs) == 0 {
		return nil
	}
	params := notificationsdb.UpdateNotificationChannelPreferencesParams{
		UserID:   idToPgUUID(userID),
		TenantID: idToPgUUID(tenantID),
	}
	for channel, enabled := range channelPrefs {
		v := pgBool(enabled)
		switch channel {
		case "email":
			params.EmailEnabled = v
		case "sms":
			params.SmsEnabled = v
		case "in_app":
			params.InAppEnabled = v
		case "push":
			params.PushEnabled = v
		}
	}
	if err := database.InTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return notificationsdb.New(tx).UpdateNotificationChannelPreferences(ctx, params)
		}); err != nil {
		return fmt.Errorf("failed to update channel preferences: %w", err)
	}
	return nil
}

// UpdateTypePreferences updates only the notification-type flags provided.
func (r *NotificationPreferencesRepository) UpdateTypePreferences(ctx context.Context, userID, tenantID sharedDomain.ID, typePrefs map[string]bool) error {
	if len(typePrefs) == 0 {
		return nil
	}
	params := notificationsdb.UpdateNotificationTypePreferencesParams{
		UserID:   idToPgUUID(userID),
		TenantID: idToPgUUID(tenantID),
	}
	for notifType, enabled := range typePrefs {
		v := pgBool(enabled)
		switch notifType {
		case "property_alerts":
			params.PropertyAlerts = v
		case "listing_updates":
			params.ListingUpdates = v
		case "viewing_reminders":
			params.ViewingReminders = v
		case "payment_reminders":
			params.PaymentReminders = v
		case "maintenance_requests":
			params.MaintenanceRequests = v
		case "system_alerts":
			params.SystemAlerts = v
		}
	}
	if err := database.InTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return notificationsdb.New(tx).UpdateNotificationTypePreferences(ctx, params)
		}); err != nil {
		return fmt.Errorf("failed to update type preferences: %w", err)
	}
	return nil
}

// --- mappers -----------------------------------------------------------------

func createPrefsParams(p *domain.NotificationPreferences) notificationsdb.CreateNotificationPreferencesParams {
	createdAt := p.CreatedAt
	if createdAt.IsZero() {
		createdAt = time.Now().UTC()
	}
	updatedAt := p.UpdatedAt
	if updatedAt.IsZero() {
		updatedAt = createdAt
	}
	return notificationsdb.CreateNotificationPreferencesParams{
		ID:                  idToPgUUID(p.ID),
		TenantID:            idToPgUUID(p.TenantID),
		CreatedAt:           pgTimestamptzFromTime(createdAt),
		UpdatedAt:           pgTimestamptzFromTime(updatedAt),
		CreatedBy:           idToPgUUID(p.CreatedBy),
		UpdatedBy:           idToPgUUID(p.UpdatedBy),
		UserID:              idToPgUUID(p.UserID),
		EmailEnabled:        pgBool(p.EmailEnabled),
		SmsEnabled:          pgBool(p.SMSEnabled),
		InAppEnabled:        pgBool(p.InAppEnabled),
		PushEnabled:         pgBool(p.PushEnabled),
		PropertyAlerts:      pgBool(p.PropertyAlerts),
		ListingUpdates:      pgBool(p.ListingUpdates),
		ViewingReminders:    pgBool(p.ViewingReminders),
		PaymentReminders:    pgBool(p.PaymentReminders),
		MaintenanceRequests: pgBool(p.MaintenanceRequests),
		SystemAlerts:        pgBool(p.SystemAlerts),
		ImmediateDelivery:   pgBool(p.ImmediateDelivery),
		DailyDigest:         pgBool(p.DailyDigest),
		WeeklyDigest:        pgBool(p.WeeklyDigest),
		QuietHoursEnabled:   pgBool(p.QuietHoursEnabled),
		QuietHoursStart:     pgTextPtr(p.QuietHoursStart),
		QuietHoursEnd:       pgTextPtr(p.QuietHoursEnd),
		Timezone:            pgText(p.Timezone),
	}
}

func updatePrefsParams(p *domain.NotificationPreferences) notificationsdb.UpdateNotificationPreferencesParams {
	return notificationsdb.UpdateNotificationPreferencesParams{
		UserID:              idToPgUUID(p.UserID),
		TenantID:            idToPgUUID(p.TenantID),
		UpdatedAt:           pgTimestamptzFromTime(time.Now().UTC()),
		UpdatedBy:           idToPgUUID(p.UpdatedBy),
		EmailEnabled:        pgBool(p.EmailEnabled),
		SmsEnabled:          pgBool(p.SMSEnabled),
		InAppEnabled:        pgBool(p.InAppEnabled),
		PushEnabled:         pgBool(p.PushEnabled),
		PropertyAlerts:      pgBool(p.PropertyAlerts),
		ListingUpdates:      pgBool(p.ListingUpdates),
		ViewingReminders:    pgBool(p.ViewingReminders),
		PaymentReminders:    pgBool(p.PaymentReminders),
		MaintenanceRequests: pgBool(p.MaintenanceRequests),
		SystemAlerts:        pgBool(p.SystemAlerts),
		ImmediateDelivery:   pgBool(p.ImmediateDelivery),
		DailyDigest:         pgBool(p.DailyDigest),
		WeeklyDigest:        pgBool(p.WeeklyDigest),
		QuietHoursEnabled:   pgBool(p.QuietHoursEnabled),
		QuietHoursStart:     pgTextPtr(p.QuietHoursStart),
		QuietHoursEnd:       pgTextPtr(p.QuietHoursEnd),
		Timezone:            pgText(p.Timezone),
	}
}

func prefsRowToDomain(row notificationsdb.NotificationsNotificationPreference) *domain.NotificationPreferences {
	p := &domain.NotificationPreferences{
		UserID:              pgUUIDToID(row.UserID),
		TenantID:            pgUUIDToID(row.TenantID),
		EmailEnabled:        pgBoolValue(row.EmailEnabled),
		SMSEnabled:          pgBoolValue(row.SmsEnabled),
		InAppEnabled:        pgBoolValue(row.InAppEnabled),
		PushEnabled:         pgBoolValue(row.PushEnabled),
		PropertyAlerts:      pgBoolValue(row.PropertyAlerts),
		ListingUpdates:      pgBoolValue(row.ListingUpdates),
		ViewingReminders:    pgBoolValue(row.ViewingReminders),
		PaymentReminders:    pgBoolValue(row.PaymentReminders),
		MaintenanceRequests: pgBoolValue(row.MaintenanceRequests),
		SystemAlerts:        pgBoolValue(row.SystemAlerts),
		ImmediateDelivery:   pgBoolValue(row.ImmediateDelivery),
		DailyDigest:         pgBoolValue(row.DailyDigest),
		WeeklyDigest:        pgBoolValue(row.WeeklyDigest),
		QuietHoursEnabled:   pgBoolValue(row.QuietHoursEnabled),
		QuietHoursStart:     pgTextToPtr(row.QuietHoursStart),
		QuietHoursEnd:       pgTextToPtr(row.QuietHoursEnd),
		Timezone:            pgTextValue(row.Timezone),
	}
	p.ID = pgUUIDToID(row.ID)
	p.CreatedAt = timeFromPg(row.CreatedAt)
	p.UpdatedAt = timeFromPg(row.UpdatedAt)
	p.CreatedBy = pgUUIDToID(row.CreatedBy)
	p.UpdatedBy = pgUUIDToID(row.UpdatedBy)
	p.Entity.TenantID = pgUUIDToID(row.TenantID)
	return p
}
