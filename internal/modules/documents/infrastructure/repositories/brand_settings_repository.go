package repositories

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/documents/domain"
	documentssqlc "maagi/internal/modules/documents/infrastructure/sqlc"
	documentsdb "maagi/internal/modules/documents/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// brand_settings_repository.go — sqlc/pgx implementation of
// domain.BrandSettingsRepository. FORCE RLS + tenant_isolation scope every row.
// The domain keys on tenant_id; id/created_at/logo_position/show_page_numbers
// were never written by the GORM model and are left to their DB defaults here.

type brandSettingsRepository struct {
	pool   *pgxpool.Pool
	logger sharedDomain.Logger
}

// NewBrandSettingsRepository creates a new brand settings repository.
func NewBrandSettingsRepository(pool *pgxpool.Pool, logger sharedDomain.Logger) domain.BrandSettingsRepository {
	return &brandSettingsRepository{pool: pool, logger: logger}
}

// Create creates brand settings for a tenant.
func (r *brandSettingsRepository) Create(ctx context.Context, settings *domain.BrandSettings) error {
	role := database.UserRoleFromContext(ctx)
	err := database.InTenantTx(ctx, r.pool, settings.TenantID.String(), role,
		func(ctx context.Context, tx pgx.Tx) error {
			return documentssqlc.NewQuerier(tx).CreateBrandSettings(ctx, brandSettingsToCreateParams(settings))
		})
	if err != nil {
		return fmt.Errorf("failed to create brand settings: %w", err)
	}
	return nil
}

// Update updates brand settings.
func (r *brandSettingsRepository) Update(ctx context.Context, settings *domain.BrandSettings) error {
	role := database.UserRoleFromContext(ctx)
	var rows int64
	err := database.InTenantTx(ctx, r.pool, settings.TenantID.String(), role,
		func(ctx context.Context, tx pgx.Tx) error {
			n, err := documentssqlc.NewQuerier(tx).UpdateBrandSettings(ctx, brandSettingsToUpdateParams(settings))
			rows = n
			return err
		})
	if err != nil {
		return fmt.Errorf("failed to update brand settings: %w", err)
	}
	if rows == 0 {
		return sharedDomain.NewNotFoundError("brand settings", settings.TenantID.String())
	}
	return nil
}

// FindByTenantID retrieves brand settings by tenant ID.
func (r *brandSettingsRepository) FindByTenantID(ctx context.Context, tenantID sharedDomain.ID) (*domain.BrandSettings, error) {
	role := database.UserRoleFromContext(ctx)
	var bs *domain.BrandSettings
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), role,
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := documentssqlc.NewQuerier(tx).FindBrandSettingsByTenantID(ctx, idToPgUUID(tenantID))
			if err != nil {
				return err
			}
			bs = brandSettingsRowToDomain(row)
			return nil
		})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("brand settings not found for tenant %s", tenantID.String())
	}
	if err != nil {
		return nil, fmt.Errorf("failed to find brand settings: %w", err)
	}
	return bs, nil
}

// Delete deletes brand settings.
func (r *brandSettingsRepository) Delete(ctx context.Context, tenantID sharedDomain.ID) error {
	role := database.UserRoleFromContext(ctx)
	var rows int64
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), role,
		func(ctx context.Context, tx pgx.Tx) error {
			n, err := documentssqlc.NewQuerier(tx).DeleteBrandSettings(ctx, idToPgUUID(tenantID))
			rows = n
			return err
		})
	if err != nil {
		return fmt.Errorf("failed to delete brand settings: %w", err)
	}
	if rows == 0 {
		return sharedDomain.NewNotFoundError("brand settings", tenantID.String())
	}
	return nil
}

func brandSettingsToCreateParams(bs *domain.BrandSettings) documentsdb.CreateBrandSettingsParams {
	return documentsdb.CreateBrandSettingsParams{
		TenantID:         idToPgUUID(bs.TenantID),
		CompanyName:      pgText(bs.CompanyName),
		CompanyTagline:   pgText(bs.CompanyTagline),
		CompanyEmail:     pgText(bs.CompanyEmail),
		CompanyPhone:     pgText(bs.CompanyPhone),
		CompanyWebsite:   pgText(bs.CompanyWebsite),
		CompanyAddress:   pgText(bs.CompanyAddress),
		TaxID:            pgText(bs.TaxID),
		LogoUrl:          pgText(bs.LogoURL),
		LogoWidth:        pgInt4(bs.LogoWidth),
		LogoHeight:       pgInt4(bs.LogoHeight),
		StampUrl:         pgText(bs.StampURL),
		StampWidth:       pgInt4(bs.StampWidth),
		StampHeight:      pgInt4(bs.StampHeight),
		PrimaryColor:     pgText(bs.PrimaryColor),
		SecondaryColor:   pgText(bs.SecondaryColor),
		AccentColor:      pgText(bs.AccentColor),
		TextColor:        pgText(bs.TextColor),
		BackgroundColor:  pgText(bs.BackgroundColor),
		PrimaryFont:      pgText(bs.PrimaryFont),
		SecondaryFont:    pgText(bs.SecondaryFont),
		FontSize:         pgInt4(bs.FontSize),
		PageSize:         pgText(bs.PageSize),
		PageOrientation:  pgText(bs.PageOrientation),
		MarginTop:        pgInt4(bs.MarginTop),
		MarginBottom:     pgInt4(bs.MarginBottom),
		MarginLeft:       pgInt4(bs.MarginLeft),
		MarginRight:      pgInt4(bs.MarginRight),
		WatermarkEnabled: pgBool(bs.WatermarkEnabled),
		WatermarkText:    pgText(bs.WatermarkText),
		WatermarkOpacity: pgNumericFromFloat(bs.WatermarkOpacity),
		FooterText:       pgText(bs.FooterText),
		FooterFontSize:   pgInt4(bs.FooterFontSize),
		UpdatedAt:        pgTimestamp(bs.UpdatedAt),
		UpdatedBy:        idToPgUUID(bs.UpdatedBy),
	}
}

func brandSettingsToUpdateParams(bs *domain.BrandSettings) documentsdb.UpdateBrandSettingsParams {
	return documentsdb.UpdateBrandSettingsParams{
		TenantID:         idToPgUUID(bs.TenantID),
		CompanyName:      pgText(bs.CompanyName),
		CompanyTagline:   pgText(bs.CompanyTagline),
		CompanyEmail:     pgText(bs.CompanyEmail),
		CompanyPhone:     pgText(bs.CompanyPhone),
		CompanyWebsite:   pgText(bs.CompanyWebsite),
		CompanyAddress:   pgText(bs.CompanyAddress),
		TaxID:            pgText(bs.TaxID),
		LogoUrl:          pgText(bs.LogoURL),
		LogoWidth:        pgInt4(bs.LogoWidth),
		LogoHeight:       pgInt4(bs.LogoHeight),
		StampUrl:         pgText(bs.StampURL),
		StampWidth:       pgInt4(bs.StampWidth),
		StampHeight:      pgInt4(bs.StampHeight),
		PrimaryColor:     pgText(bs.PrimaryColor),
		SecondaryColor:   pgText(bs.SecondaryColor),
		AccentColor:      pgText(bs.AccentColor),
		TextColor:        pgText(bs.TextColor),
		BackgroundColor:  pgText(bs.BackgroundColor),
		PrimaryFont:      pgText(bs.PrimaryFont),
		SecondaryFont:    pgText(bs.SecondaryFont),
		FontSize:         pgInt4(bs.FontSize),
		PageSize:         pgText(bs.PageSize),
		PageOrientation:  pgText(bs.PageOrientation),
		MarginTop:        pgInt4(bs.MarginTop),
		MarginBottom:     pgInt4(bs.MarginBottom),
		MarginLeft:       pgInt4(bs.MarginLeft),
		MarginRight:      pgInt4(bs.MarginRight),
		WatermarkEnabled: pgBool(bs.WatermarkEnabled),
		WatermarkText:    pgText(bs.WatermarkText),
		WatermarkOpacity: pgNumericFromFloat(bs.WatermarkOpacity),
		FooterText:       pgText(bs.FooterText),
		FooterFontSize:   pgInt4(bs.FooterFontSize),
		UpdatedAt:        pgTimestamp(bs.UpdatedAt),
		UpdatedBy:        idToPgUUID(bs.UpdatedBy),
	}
}

func brandSettingsRowToDomain(row documentsdb.DocumentsBrandSetting) *domain.BrandSettings {
	return &domain.BrandSettings{
		TenantID:         pgUUIDToID(row.TenantID),
		CompanyName:      textVal(row.CompanyName),
		CompanyTagline:   textVal(row.CompanyTagline),
		CompanyEmail:     textVal(row.CompanyEmail),
		CompanyPhone:     textVal(row.CompanyPhone),
		CompanyWebsite:   textVal(row.CompanyWebsite),
		CompanyAddress:   textVal(row.CompanyAddress),
		TaxID:            textVal(row.TaxID),
		LogoURL:          textVal(row.LogoUrl),
		LogoWidth:        int4ToInt(row.LogoWidth),
		LogoHeight:       int4ToInt(row.LogoHeight),
		StampURL:         textVal(row.StampUrl),
		StampWidth:       int4ToInt(row.StampWidth),
		StampHeight:      int4ToInt(row.StampHeight),
		PrimaryColor:     textVal(row.PrimaryColor),
		SecondaryColor:   textVal(row.SecondaryColor),
		AccentColor:      textVal(row.AccentColor),
		TextColor:        textVal(row.TextColor),
		BackgroundColor:  textVal(row.BackgroundColor),
		PrimaryFont:      textVal(row.PrimaryFont),
		SecondaryFont:    textVal(row.SecondaryFont),
		FontSize:         int4ToInt(row.FontSize),
		PageSize:         textVal(row.PageSize),
		PageOrientation:  textVal(row.PageOrientation),
		MarginTop:        int4ToInt(row.MarginTop),
		MarginBottom:     int4ToInt(row.MarginBottom),
		MarginLeft:       int4ToInt(row.MarginLeft),
		MarginRight:      int4ToInt(row.MarginRight),
		WatermarkEnabled: boolVal(row.WatermarkEnabled),
		WatermarkText:    textVal(row.WatermarkText),
		WatermarkOpacity: numericToFloat(row.WatermarkOpacity),
		FooterText:       textVal(row.FooterText),
		FooterFontSize:   int4ToInt(row.FooterFontSize),
		UpdatedAt:        tsToTime(row.UpdatedAt),
		UpdatedBy:        pgUUIDToID(row.UpdatedBy),
	}
}
