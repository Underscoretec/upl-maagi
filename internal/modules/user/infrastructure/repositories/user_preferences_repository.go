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

// UserPreferencesRepository is the sqlc-on-pgx implementation over the pilot pool.
// identity.user_preferences is FORCE row-level security → every query runs
// inside runInTenantTx via usersqlc.NewQuerier(tx). jsonb fields (dashboard_layout,
// default_property_filters, saved_searches, working_hours, custom_fields, metadata)
// round-trip via encoding/json; text[] fields (favorite_reports, recent_searches,
// preferred_areas) map to []string (pgx native).
type UserPreferencesRepository struct {
	pool *pgxpool.Pool
}

// NewUserPreferencesRepository creates a sqlc-on-pgx user preferences repository.
func NewUserPreferencesRepository(pool *pgxpool.Pool) *UserPreferencesRepository {
	return &UserPreferencesRepository{pool: pool}
}

func preferencesRowToDomain(r userdb.IdentityUserPreference) (*userDomain.UserPreferences, error) {
	p := &userDomain.UserPreferences{
		UserID:              pgUUIDToID(r.UserID),
		Theme:               userDomain.Theme(pgTextVal(r.Theme)),
		Language:            userDomain.Language(pgTextVal(r.Language)),
		Timezone:            pgTextVal(r.Timezone),
		DateFormat:          pgTextVal(r.DateFormat),
		TimeFormat:          pgTextVal(r.TimeFormat),
		Currency:            pgTextVal(r.Currency),
		EmailEnabled:        pgBoolVal(r.EmailEnabled),
		SMSEnabled:          pgBoolVal(r.SmsEnabled),
		PushEnabled:         pgBoolVal(r.PushEnabled),
		PropertyAlerts:      pgBoolVal(r.PropertyAlerts),
		MaintenanceAlerts:   pgBoolVal(r.MaintenanceAlerts),
		FinancialAlerts:     pgBoolVal(r.FinancialAlerts),
		RentalAlerts:        pgBoolVal(r.RentalAlerts),
		MarketingEmails:     pgBoolVal(r.MarketingEmails),
		SystemNotifications: pgBoolVal(r.SystemNotifications),
		ProfileVisibility:   userDomain.ProfileVisibility(pgTextVal(r.ProfileVisibility)),
		ShareAnalytics:      pgBoolVal(r.ShareAnalytics),
		ShareUsageData:      pgBoolVal(r.ShareUsageData),
		DefaultDashboard:    pgTextVal(r.DefaultDashboard),
		FavoriteReports:     r.FavoriteReports,
		RecentSearches:      r.RecentSearches,
		AutoAssignLeads:     pgBoolVal(r.AutoAssignLeads),
		MaxConcurrentLeads:  pgInt4Val(r.MaxConcurrentLeads),
		PreferredAreas:      r.PreferredAreas,
	}
	p.ID = pgUUIDToID(r.ID)
	p.TenantID = pgUUIDToID(r.TenantID)
	p.CreatedAt = timeFromPg(r.CreatedAt)
	p.UpdatedAt = timeFromPg(r.UpdatedAt)
	p.CreatedBy = pgUUIDToID(r.CreatedBy)
	p.UpdatedBy = pgUUIDToID(r.UpdatedBy)
	if err := unmarshalJSON(r.DashboardLayout, &p.DashboardLayout); err != nil {
		return nil, fmt.Errorf("dashboard_layout: %w", err)
	}
	if err := unmarshalJSON(r.DefaultPropertyFilters, &p.DefaultPropertyFilters); err != nil {
		return nil, fmt.Errorf("default_property_filters: %w", err)
	}
	if err := unmarshalJSON(r.SavedSearches, &p.SavedSearches); err != nil {
		return nil, fmt.Errorf("saved_searches: %w", err)
	}
	if err := unmarshalJSON(r.WorkingHours, &p.WorkingHours); err != nil {
		return nil, fmt.Errorf("working_hours: %w", err)
	}
	if err := unmarshalJSON(r.CustomFields, &p.CustomFields); err != nil {
		return nil, fmt.Errorf("custom_fields: %w", err)
	}
	if err := unmarshalJSON(r.Metadata, &p.Metadata); err != nil {
		return nil, fmt.Errorf("metadata: %w", err)
	}
	return p, nil
}

func rowsToPreferences(rows []userdb.IdentityUserPreference) ([]*userDomain.UserPreferences, error) {
	out := make([]*userDomain.UserPreferences, 0, len(rows))
	for i := range rows {
		m, err := preferencesRowToDomain(rows[i])
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, nil
}

// preferencesJSONB marshals the six jsonb-backed domain fields.
func preferencesJSONB(p *userDomain.UserPreferences) (dashboardLayout, defaultPropertyFilters, savedSearches, workingHours, customFields, metadata []byte, err error) {
	if dashboardLayout, err = marshalJSON(p.DashboardLayout); err != nil {
		return nil, nil, nil, nil, nil, nil, fmt.Errorf("dashboard_layout: %w", err)
	}
	if defaultPropertyFilters, err = marshalJSON(p.DefaultPropertyFilters); err != nil {
		return nil, nil, nil, nil, nil, nil, fmt.Errorf("default_property_filters: %w", err)
	}
	if savedSearches, err = marshalJSON(p.SavedSearches); err != nil {
		return nil, nil, nil, nil, nil, nil, fmt.Errorf("saved_searches: %w", err)
	}
	if workingHours, err = marshalJSON(p.WorkingHours); err != nil {
		return nil, nil, nil, nil, nil, nil, fmt.Errorf("working_hours: %w", err)
	}
	if customFields, err = marshalJSON(p.CustomFields); err != nil {
		return nil, nil, nil, nil, nil, nil, fmt.Errorf("custom_fields: %w", err)
	}
	if metadata, err = marshalJSON(p.Metadata); err != nil {
		return nil, nil, nil, nil, nil, nil, fmt.Errorf("metadata: %w", err)
	}
	return dashboardLayout, defaultPropertyFilters, savedSearches, workingHours, customFields, metadata, nil
}

func (r *UserPreferencesRepository) Create(ctx context.Context, p *userDomain.UserPreferences) error {
	dashboardLayout, defaultPropertyFilters, savedSearches, workingHours, customFields, metadata, err := preferencesJSONB(p)
	if err != nil {
		return err
	}
	createdAt := p.CreatedAt
	if createdAt.IsZero() {
		createdAt = time.Now().UTC()
	}
	updatedAt := p.UpdatedAt
	if updatedAt.IsZero() {
		updatedAt = createdAt
	}
	params := userdb.CreateUserPreferencesParams{
		ID:                     idToPgUUID(p.ID),
		TenantID:               idToPgUUID(p.TenantID),
		CreatedAt:              pgTimestamptz(createdAt),
		UpdatedAt:              pgTimestamptz(updatedAt),
		CreatedBy:              idToPgUUID(p.CreatedBy),
		UpdatedBy:              idToPgUUID(p.UpdatedBy),
		UserID:                 idToPgUUID(p.UserID),
		Theme:                  pgText(string(p.Theme)),
		Language:               pgText(string(p.Language)),
		Timezone:               pgText(p.Timezone),
		DateFormat:             pgText(p.DateFormat),
		TimeFormat:             pgText(p.TimeFormat),
		Currency:               pgText(p.Currency),
		EmailEnabled:           pgBool(p.EmailEnabled),
		SmsEnabled:             pgBool(p.SMSEnabled),
		PushEnabled:            pgBool(p.PushEnabled),
		PropertyAlerts:         pgBool(p.PropertyAlerts),
		MaintenanceAlerts:      pgBool(p.MaintenanceAlerts),
		FinancialAlerts:        pgBool(p.FinancialAlerts),
		RentalAlerts:           pgBool(p.RentalAlerts),
		MarketingEmails:        pgBool(p.MarketingEmails),
		SystemNotifications:    pgBool(p.SystemNotifications),
		ProfileVisibility:      pgText(string(p.ProfileVisibility)),
		ShareAnalytics:         pgBool(p.ShareAnalytics),
		ShareUsageData:         pgBool(p.ShareUsageData),
		DefaultDashboard:       pgText(p.DefaultDashboard),
		DashboardLayout:        dashboardLayout,
		FavoriteReports:        []string(p.FavoriteReports),
		DefaultPropertyFilters: defaultPropertyFilters,
		SavedSearches:          savedSearches,
		RecentSearches:         []string(p.RecentSearches),
		WorkingHours:           workingHours,
		AutoAssignLeads:        pgBool(p.AutoAssignLeads),
		MaxConcurrentLeads:     pgInt4(p.MaxConcurrentLeads),
		PreferredAreas:         []string(p.PreferredAreas),
		CustomFields:           customFields,
		Metadata:               metadata,
	}
	err = runInTenantTx(ctx, r.pool, p.TenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		return usersqlc.NewQuerier(tx).CreateUserPreferences(ctx, params)
	})
	if err != nil {
		return fmt.Errorf("failed to create user preferences: %w", err)
	}
	return nil
}

func (r *UserPreferencesRepository) GetByUserID(ctx context.Context, userID, tenantID domain.ID) (*userDomain.UserPreferences, error) {
	var out *userDomain.UserPreferences
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := usersqlc.NewQuerier(tx).GetPreferencesByUserID(ctx, userdb.GetPreferencesByUserIDParams{
			UserID:   idToPgUUID(userID),
			TenantID: idToPgUUID(tenantID),
		})
		if e != nil {
			return e
		}
		if len(rows) > 0 {
			out, e = preferencesRowToDomain(rows[0])
		}
		return e
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get user preferences: %w", err)
	}
	if out == nil {
		return nil, fmt.Errorf("user preferences not found")
	}
	return out, nil
}

func (r *UserPreferencesRepository) Update(ctx context.Context, p *userDomain.UserPreferences) error {
	dashboardLayout, defaultPropertyFilters, savedSearches, workingHours, customFields, metadata, err := preferencesJSONB(p)
	if err != nil {
		return err
	}
	params := userdb.UpdateUserPreferencesParams{
		UpdatedAt:              pgTimestamptz(time.Now().UTC()),
		UpdatedBy:              idToPgUUID(p.UpdatedBy),
		Theme:                  pgText(string(p.Theme)),
		Language:               pgText(string(p.Language)),
		Timezone:               pgText(p.Timezone),
		DateFormat:             pgText(p.DateFormat),
		TimeFormat:             pgText(p.TimeFormat),
		Currency:               pgText(p.Currency),
		EmailEnabled:           pgBool(p.EmailEnabled),
		SmsEnabled:             pgBool(p.SMSEnabled),
		PushEnabled:            pgBool(p.PushEnabled),
		PropertyAlerts:         pgBool(p.PropertyAlerts),
		MaintenanceAlerts:      pgBool(p.MaintenanceAlerts),
		FinancialAlerts:        pgBool(p.FinancialAlerts),
		RentalAlerts:           pgBool(p.RentalAlerts),
		MarketingEmails:        pgBool(p.MarketingEmails),
		SystemNotifications:    pgBool(p.SystemNotifications),
		ProfileVisibility:      pgText(string(p.ProfileVisibility)),
		ShareAnalytics:         pgBool(p.ShareAnalytics),
		ShareUsageData:         pgBool(p.ShareUsageData),
		DefaultDashboard:       pgText(p.DefaultDashboard),
		DashboardLayout:        dashboardLayout,
		FavoriteReports:        []string(p.FavoriteReports),
		DefaultPropertyFilters: defaultPropertyFilters,
		SavedSearches:          savedSearches,
		RecentSearches:         []string(p.RecentSearches),
		WorkingHours:           workingHours,
		AutoAssignLeads:        pgBool(p.AutoAssignLeads),
		MaxConcurrentLeads:     pgInt4(p.MaxConcurrentLeads),
		PreferredAreas:         []string(p.PreferredAreas),
		CustomFields:           customFields,
		Metadata:               metadata,
		UserID:                 idToPgUUID(p.UserID),
		TenantID:               idToPgUUID(p.TenantID),
	}
	var affected int64
	err = runInTenantTx(ctx, r.pool, p.TenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		n, e := usersqlc.NewQuerier(tx).UpdateUserPreferences(ctx, params)
		affected = n
		return e
	})
	if err != nil {
		return fmt.Errorf("failed to update user preferences: %w", err)
	}
	if affected == 0 {
		return fmt.Errorf("user preferences not found")
	}
	return nil
}

func (r *UserPreferencesRepository) Delete(ctx context.Context, userID, tenantID domain.ID) error {
	var affected int64
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		n, e := usersqlc.NewQuerier(tx).DeleteUserPreferences(ctx, userdb.DeleteUserPreferencesParams{
			UserID:   idToPgUUID(userID),
			TenantID: idToPgUUID(tenantID),
		})
		affected = n
		return e
	})
	if err != nil {
		return fmt.Errorf("failed to delete user preferences: %w", err)
	}
	if affected == 0 {
		return fmt.Errorf("user preferences not found")
	}
	return nil
}

func (r *UserPreferencesRepository) GetByTenant(ctx context.Context, tenantID domain.ID) ([]*userDomain.UserPreferences, error) {
	var out []*userDomain.UserPreferences
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := usersqlc.NewQuerier(tx).GetPreferencesByTenant(ctx, idToPgUUID(tenantID))
		if e != nil {
			return e
		}
		out, e = rowsToPreferences(rows)
		return e
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get user preferences by tenant: %w", err)
	}
	return out, nil
}

func (r *UserPreferencesRepository) GetUsersByTheme(ctx context.Context, theme userDomain.Theme, tenantID domain.ID) ([]*userDomain.UserPreferences, error) {
	var out []*userDomain.UserPreferences
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := usersqlc.NewQuerier(tx).GetPreferencesByTheme(ctx, userdb.GetPreferencesByThemeParams{
			Theme:    pgText(string(theme)),
			TenantID: idToPgUUID(tenantID),
		})
		if e != nil {
			return e
		}
		out, e = rowsToPreferences(rows)
		return e
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get users by theme: %w", err)
	}
	return out, nil
}

func (r *UserPreferencesRepository) GetUsersByLanguage(ctx context.Context, language userDomain.Language, tenantID domain.ID) ([]*userDomain.UserPreferences, error) {
	var out []*userDomain.UserPreferences
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := usersqlc.NewQuerier(tx).GetPreferencesByLanguage(ctx, userdb.GetPreferencesByLanguageParams{
			Language: pgText(string(language)),
			TenantID: idToPgUUID(tenantID),
		})
		if e != nil {
			return e
		}
		out, e = rowsToPreferences(rows)
		return e
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get users by language: %w", err)
	}
	return out, nil
}

func (r *UserPreferencesRepository) GetUsersWithNotificationsEnabled(ctx context.Context, tenantID domain.ID) ([]*userDomain.UserPreferences, error) {
	var out []*userDomain.UserPreferences
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := usersqlc.NewQuerier(tx).GetPreferencesWithNotificationsEnabled(ctx, idToPgUUID(tenantID))
		if e != nil {
			return e
		}
		out, e = rowsToPreferences(rows)
		return e
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get users with notifications enabled: %w", err)
	}
	return out, nil
}

// notificationPrefColumns whitelists the boolean columns UpdateNotificationPreferences may set.
var notificationPrefColumns = map[string]bool{
	"email_enabled": true, "sms_enabled": true, "push_enabled": true,
	"property_alerts": true, "maintenance_alerts": true, "financial_alerts": true,
	"rental_alerts": true, "marketing_emails": true, "system_notifications": true,
}

func (r *UserPreferencesRepository) UpdateNotificationPreferences(ctx context.Context, userIDs []domain.ID, tenantID domain.ID, preferences map[string]bool) error {
	if len(preferences) == 0 || len(userIDs) == 0 {
		return nil
	}
	params := userdb.UpdateNotificationPreferencesParams{
		UserIds:  idsToPgUUIDs(userIDs),
		TenantID: idToPgUUID(tenantID),
	}
	set := false
	setCol := func(dst *pgtype.Bool, key string) {
		if v, ok := preferences[key]; ok && notificationPrefColumns[key] {
			*dst = pgBool(v)
			set = true
		}
	}
	setCol(&params.EmailEnabled, "email_enabled")
	setCol(&params.SmsEnabled, "sms_enabled")
	setCol(&params.PushEnabled, "push_enabled")
	setCol(&params.PropertyAlerts, "property_alerts")
	setCol(&params.MaintenanceAlerts, "maintenance_alerts")
	setCol(&params.FinancialAlerts, "financial_alerts")
	setCol(&params.RentalAlerts, "rental_alerts")
	setCol(&params.MarketingEmails, "marketing_emails")
	setCol(&params.SystemNotifications, "system_notifications")
	if !set {
		return nil
	}
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		_, e := usersqlc.NewQuerier(tx).UpdateNotificationPreferences(ctx, params)
		return e
	})
	if err != nil {
		return fmt.Errorf("failed to update notification preferences: %w", err)
	}
	return nil
}

func (r *UserPreferencesRepository) ResetToDefaults(ctx context.Context, userID, tenantID domain.ID) error {
	existing, err := r.GetByUserID(ctx, userID, tenantID)
	if err != nil {
		return err
	}
	defaults := userDomain.NewUserPreferences(userID, tenantID)
	defaults.ID = existing.ID
	defaults.CreatedAt = existing.CreatedAt
	defaults.CreatedBy = existing.CreatedBy
	defaults.UpdatedBy = existing.UpdatedBy
	return r.Update(ctx, defaults)
}
