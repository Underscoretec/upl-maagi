package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/documents/domain"
	documentssqlc "maagi/internal/modules/documents/infrastructure/sqlc"
	documentsdb "maagi/internal/modules/documents/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// automation_settings_repository.go — sqlc/pgx implementation of
// domain.AutomationSettingsRepository. FORCE RLS + tenant_isolation scope every
// row. Upsert mirrors the GORM try-update-then-insert flow.

type automationSettingsRepository struct {
	pool   *pgxpool.Pool
	logger sharedDomain.Logger
}

// NewAutomationSettingsRepository creates a new automation settings repository.
func NewAutomationSettingsRepository(pool *pgxpool.Pool, logger sharedDomain.Logger) domain.AutomationSettingsRepository {
	return &automationSettingsRepository{pool: pool, logger: logger}
}

// GetByTenantID retrieves automation settings for a tenant, returning defaults
// (all disabled per DefaultAutomationSettings) when no row exists.
func (r *automationSettingsRepository) GetByTenantID(ctx context.Context, tenantID sharedDomain.ID) (*domain.DocumentAutomationSettings, error) {
	role := database.UserRoleFromContext(ctx)
	var settings *domain.DocumentAutomationSettings
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), role,
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := documentssqlc.NewQuerier(tx).FindAutomationSettingsByTenantID(ctx, idToPgUUID(tenantID))
			if err != nil {
				return err
			}
			settings = automationSettingsRowToDomain(row)
			return nil
		})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.DefaultAutomationSettings(tenantID), nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get automation settings: %w", err)
	}
	return settings, nil
}

// Upsert creates or updates automation settings for a tenant.
func (r *automationSettingsRepository) Upsert(ctx context.Context, settings *domain.DocumentAutomationSettings) error {
	role := database.UserRoleFromContext(ctx)
	now := time.Now()
	settings.UpdatedAt = now
	prefs := automationPrefsToBytes(settings.TemplatePreferences)

	err := database.InTenantTx(ctx, r.pool, settings.TenantID.String(), role,
		func(ctx context.Context, tx pgx.Tx) error {
			q := documentssqlc.NewQuerier(tx)
			rows, err := q.UpdateAutomationSettings(ctx, documentsdb.UpdateAutomationSettingsParams{
				TenantID:                     idToPgUUID(settings.TenantID),
				AutoReceiptOnPayment:         settings.AutoReceiptOnPayment,
				AutoSendReceiptToRenter:      settings.AutoSendReceiptToRenter,
				AutoInvoiceOnLeaseActivation: settings.AutoInvoiceOnLeaseActivation,
				AutoOverdueNotice:            settings.AutoOverdueNotice,
				OverdueNoticeDelayDays:       int32(settings.OverdueNoticeDelayDays),
				DefaultDocumentLanguage:      settings.DefaultDocumentLanguage,
				TemplatePreferences:          prefs,
				UpdatedAt:                    pgTimestamptz(now),
			})
			if err != nil {
				return err
			}
			if rows > 0 {
				return nil
			}
			// No existing row — insert.
			createdAt := settings.CreatedAt
			if createdAt.IsZero() {
				createdAt = now
			}
			return q.InsertAutomationSettings(ctx, documentsdb.InsertAutomationSettingsParams{
				ID:                           idToPgUUID(settings.ID),
				TenantID:                     idToPgUUID(settings.TenantID),
				AutoReceiptOnPayment:         settings.AutoReceiptOnPayment,
				AutoSendReceiptToRenter:      settings.AutoSendReceiptToRenter,
				AutoInvoiceOnLeaseActivation: settings.AutoInvoiceOnLeaseActivation,
				AutoOverdueNotice:            settings.AutoOverdueNotice,
				OverdueNoticeDelayDays:       int32(settings.OverdueNoticeDelayDays),
				DefaultDocumentLanguage:      settings.DefaultDocumentLanguage,
				TemplatePreferences:          prefs,
				CreatedAt:                    pgTimestamptz(createdAt),
				UpdatedAt:                    pgTimestamptz(now),
			})
		})
	if err != nil {
		return fmt.Errorf("failed to upsert automation settings: %w", err)
	}
	return nil
}

// automationPrefsToBytes marshals TemplatePreferences to jsonb bytes; a nil map
// becomes an empty object (the column is NOT NULL, mirroring the GORM toModel).
func automationPrefsToBytes(prefs map[string]string) []byte {
	if prefs == nil {
		prefs = make(map[string]string)
	}
	b, err := json.Marshal(prefs)
	if err != nil {
		return []byte("{}")
	}
	return b
}

func automationSettingsRowToDomain(row documentsdb.DocumentsDocumentAutomationSetting) *domain.DocumentAutomationSettings {
	prefs := make(map[string]string)
	if len(row.TemplatePreferences) > 0 {
		if err := json.Unmarshal(row.TemplatePreferences, &prefs); err != nil {
			prefs = make(map[string]string)
		}
	}
	return &domain.DocumentAutomationSettings{
		ID:                           pgUUIDToID(row.ID),
		TenantID:                     pgUUIDToID(row.TenantID),
		AutoReceiptOnPayment:         row.AutoReceiptOnPayment,
		AutoSendReceiptToRenter:      row.AutoSendReceiptToRenter,
		AutoInvoiceOnLeaseActivation: row.AutoInvoiceOnLeaseActivation,
		AutoOverdueNotice:            row.AutoOverdueNotice,
		OverdueNoticeDelayDays:       int(row.OverdueNoticeDelayDays),
		DefaultDocumentLanguage:      row.DefaultDocumentLanguage,
		TemplatePreferences:          prefs,
		CreatedAt:                    tstzToTime(row.CreatedAt),
		UpdatedAt:                    tstzToTime(row.UpdatedAt),
	}
}
