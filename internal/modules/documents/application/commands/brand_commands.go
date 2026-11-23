package commands

import (
	"context"
	"fmt"

	"maagi/internal/modules/documents/application/services"
	"maagi/internal/modules/documents/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// UpdateBrandSettingsCommand represents a command to update brand settings
type UpdateBrandSettingsCommand struct {
	TenantID         sharedDomain.ID
	CompanyName      *string
	CompanyTagline   *string
	CompanyEmail     *string
	CompanyPhone     *string
	CompanyWebsite   *string
	CompanyAddress   *string
	TaxID            *string
	PrimaryColor     *string
	SecondaryColor   *string
	AccentColor      *string
	TextColor        *string
	BackgroundColor  *string
	LogoURL          *string
	LogoBase64       *string
	LogoWidth        *int
	LogoHeight       *int
	StampURL         *string
	StampBase64      *string
	StampWidth       *int
	StampHeight      *int
	FontFamily       *string
	HeadingFont      *string
	BodyFont         *string
	PageMargin       *string
	HeaderHeight     *string
	FooterHeight     *string
	ContentPadding   *string
	WatermarkText    *string
	WatermarkOpacity *float64
	FooterText       *string
	ShowPageNumbers  *bool
	UpdatedBy        sharedDomain.ID
}

// UpdateBrandSettingsHandler handles brand settings update commands
type UpdateBrandSettingsHandler struct {
	brandService *services.BrandManagementService
	logger       sharedDomain.Logger
}

// NewUpdateBrandSettingsHandler creates a new handler
func NewUpdateBrandSettingsHandler(
	brandService *services.BrandManagementService,
	logger sharedDomain.Logger,
) *UpdateBrandSettingsHandler {
	return &UpdateBrandSettingsHandler{
		brandService: brandService,
		logger:       logger,
	}
}

// Handle executes the update brand settings command
func (h *UpdateBrandSettingsHandler) Handle(ctx context.Context, cmd UpdateBrandSettingsCommand) (*domain.BrandSettings, error) {
	h.logger.Info("Handling UpdateBrandSettingsCommand",
		sharedDomain.Field{Key: "tenant_id", Value: cmd.TenantID.String()},
	)

	if cmd.TenantID.IsEmpty() || cmd.UpdatedBy.IsEmpty() {
		return nil, fmt.Errorf("tenant_id and updated_by are required")
	}

	// Convert to service request
	req := services.CreateOrUpdateBrandSettingsRequest{
		TenantID:         cmd.TenantID,
		CompanyName:      cmd.CompanyName,
		CompanyTagline:   cmd.CompanyTagline,
		CompanyEmail:     cmd.CompanyEmail,
		CompanyPhone:     cmd.CompanyPhone,
		CompanyWebsite:   cmd.CompanyWebsite,
		CompanyAddress:   cmd.CompanyAddress,
		TaxID:            cmd.TaxID,
		PrimaryColor:     cmd.PrimaryColor,
		SecondaryColor:   cmd.SecondaryColor,
		AccentColor:      cmd.AccentColor,
		TextColor:        cmd.TextColor,
		BackgroundColor:  cmd.BackgroundColor,
		LogoURL:          cmd.LogoURL,
		LogoBase64:       cmd.LogoBase64,
		LogoWidth:        cmd.LogoWidth,
		LogoHeight:       cmd.LogoHeight,
		StampURL:         cmd.StampURL,
		StampBase64:      cmd.StampBase64,
		StampWidth:       cmd.StampWidth,
		StampHeight:      cmd.StampHeight,
		FontFamily:       cmd.FontFamily,
		HeadingFont:      cmd.HeadingFont,
		BodyFont:         cmd.BodyFont,
		PageMargin:       cmd.PageMargin,
		HeaderHeight:     cmd.HeaderHeight,
		FooterHeight:     cmd.FooterHeight,
		ContentPadding:   cmd.ContentPadding,
		WatermarkText:    cmd.WatermarkText,
		WatermarkOpacity: cmd.WatermarkOpacity,
		FooterText:       cmd.FooterText,
		ShowPageNumbers:  cmd.ShowPageNumbers,
		UpdatedBy:        cmd.UpdatedBy,
	}

	return h.brandService.CreateOrUpdateBrandSettings(ctx, req)
}

// ResetBrandSettingsCommand represents a command to reset brand settings to defaults
type ResetBrandSettingsCommand struct {
	TenantID sharedDomain.ID
}

// ResetBrandSettingsHandler handles brand settings reset commands
type ResetBrandSettingsHandler struct {
	brandService *services.BrandManagementService
	logger       sharedDomain.Logger
}

// NewResetBrandSettingsHandler creates a new handler
func NewResetBrandSettingsHandler(
	brandService *services.BrandManagementService,
	logger sharedDomain.Logger,
) *ResetBrandSettingsHandler {
	return &ResetBrandSettingsHandler{
		brandService: brandService,
		logger:       logger,
	}
}

// Handle executes the reset brand settings command
func (h *ResetBrandSettingsHandler) Handle(ctx context.Context, cmd ResetBrandSettingsCommand) (*domain.BrandSettings, error) {
	h.logger.Info("Handling ResetBrandSettingsCommand",
		sharedDomain.Field{Key: "tenant_id", Value: cmd.TenantID.String()},
	)

	if cmd.TenantID.IsEmpty() {
		return nil, fmt.Errorf("tenant_id is required")
	}

	return h.brandService.ResetToDefaults(ctx, cmd.TenantID)
}
