package http

import (
	"net/http"

	"maagi/internal/modules/documents/application/commands"
	"maagi/internal/modules/documents/application/queries"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"

	"github.com/gin-gonic/gin"
)

// BrandSettingsHandler handles HTTP requests for brand settings
type BrandSettingsHandler struct {
	updateBrandSettingsHandler *commands.UpdateBrandSettingsHandler
	resetBrandSettingsHandler  *commands.ResetBrandSettingsHandler
	getBrandSettingsHandler    *queries.GetBrandSettingsQueryHandler
	logger                     sharedDomain.Logger
}

// NewBrandSettingsHandler creates a new brand settings handler
func NewBrandSettingsHandler(
	updateBrandSettingsHandler *commands.UpdateBrandSettingsHandler,
	resetBrandSettingsHandler *commands.ResetBrandSettingsHandler,
	getBrandSettingsHandler *queries.GetBrandSettingsQueryHandler,
	logger sharedDomain.Logger,
) *BrandSettingsHandler {
	return &BrandSettingsHandler{
		updateBrandSettingsHandler: updateBrandSettingsHandler,
		resetBrandSettingsHandler:  resetBrandSettingsHandler,
		getBrandSettingsHandler:    getBrandSettingsHandler,
		logger:                     logger,
	}
}

// UpdateBrandSettingsRequest represents the HTTP request for updating brand settings
type UpdateBrandSettingsRequest struct {
	CompanyName      *string  `json:"company_name,omitempty"`
	CompanyTagline   *string  `json:"company_tagline,omitempty"`
	CompanyEmail     *string  `json:"company_email,omitempty"`
	CompanyPhone     *string  `json:"company_phone,omitempty"`
	CompanyWebsite   *string  `json:"company_website,omitempty"`
	CompanyAddress   *string  `json:"company_address,omitempty"`
	TaxID            *string  `json:"tax_id,omitempty"`
	PrimaryColor     *string  `json:"primary_color,omitempty"`
	SecondaryColor   *string  `json:"secondary_color,omitempty"`
	AccentColor      *string  `json:"accent_color,omitempty"`
	TextColor        *string  `json:"text_color,omitempty"`
	BackgroundColor  *string  `json:"background_color,omitempty"`
	LogoURL          *string  `json:"logo_url,omitempty"`
	LogoBase64       *string  `json:"logo_base64,omitempty"`
	LogoWidth        *int     `json:"logo_width,omitempty"`
	LogoHeight       *int     `json:"logo_height,omitempty"`
	StampURL         *string  `json:"stamp_url,omitempty"`
	StampBase64      *string  `json:"stamp_base64,omitempty"`
	StampWidth       *int     `json:"stamp_width,omitempty"`
	StampHeight      *int     `json:"stamp_height,omitempty"`
	FontFamily       *string  `json:"font_family,omitempty"`
	HeadingFont      *string  `json:"heading_font,omitempty"`
	BodyFont         *string  `json:"body_font,omitempty"`
	PageMargin       *string  `json:"page_margin,omitempty"`
	HeaderHeight     *string  `json:"header_height,omitempty"`
	FooterHeight     *string  `json:"footer_height,omitempty"`
	ContentPadding   *string  `json:"content_padding,omitempty"`
	WatermarkText    *string  `json:"watermark_text,omitempty"`
	WatermarkOpacity *float64 `json:"watermark_opacity,omitempty"`
	FooterText       *string  `json:"footer_text,omitempty"`
	ShowPageNumbers  *bool    `json:"show_page_numbers,omitempty"`
}

// GetBrandSettings handles GET /api/v1/brand-settings
func (h *BrandSettingsHandler) GetBrandSettings(c *gin.Context) {
	// Extract tenant ID
	tenantID, err := extractTenantID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	// Create query
	query := queries.GetBrandSettingsQuery{
		TenantID: tenantID,
	}

	// Execute query
	settings, err := h.getBrandSettingsHandler.Handle(c.Request.Context(), query)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get brand settings", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Brand settings retrieved successfully", settings)
}

// UpdateBrandSettings handles PUT /api/v1/brand-settings
func (h *BrandSettingsHandler) UpdateBrandSettings(c *gin.Context) {
	// Extract tenant ID
	tenantID, err := extractTenantID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	// Extract user ID
	userID, err := extractUserID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	// Parse request
	var req UpdateBrandSettingsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	// Create command
	cmd := commands.UpdateBrandSettingsCommand{
		TenantID:         tenantID,
		CompanyName:      req.CompanyName,
		CompanyTagline:   req.CompanyTagline,
		CompanyEmail:     req.CompanyEmail,
		CompanyPhone:     req.CompanyPhone,
		CompanyWebsite:   req.CompanyWebsite,
		CompanyAddress:   req.CompanyAddress,
		TaxID:            req.TaxID,
		PrimaryColor:     req.PrimaryColor,
		SecondaryColor:   req.SecondaryColor,
		AccentColor:      req.AccentColor,
		TextColor:        req.TextColor,
		BackgroundColor:  req.BackgroundColor,
		LogoURL:          req.LogoURL,
		LogoBase64:       req.LogoBase64,
		LogoWidth:        req.LogoWidth,
		LogoHeight:       req.LogoHeight,
		StampURL:         req.StampURL,
		StampBase64:      req.StampBase64,
		StampWidth:       req.StampWidth,
		StampHeight:      req.StampHeight,
		FontFamily:       req.FontFamily,
		HeadingFont:      req.HeadingFont,
		BodyFont:         req.BodyFont,
		PageMargin:       req.PageMargin,
		HeaderHeight:     req.HeaderHeight,
		FooterHeight:     req.FooterHeight,
		ContentPadding:   req.ContentPadding,
		WatermarkText:    req.WatermarkText,
		WatermarkOpacity: req.WatermarkOpacity,
		FooterText:       req.FooterText,
		ShowPageNumbers:  req.ShowPageNumbers,
		UpdatedBy:        userID,
	}

	// Execute command
	_, err = h.updateBrandSettingsHandler.Handle(c.Request.Context(), cmd)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to update brand settings", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Brand settings updated successfully", nil)
}

// ResetBrandSettings handles POST /api/v1/brand-settings/reset
func (h *BrandSettingsHandler) ResetBrandSettings(c *gin.Context) {
	// Extract tenant ID
	tenantID, err := extractTenantID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	// Create command
	cmd := commands.ResetBrandSettingsCommand{
		TenantID: tenantID,
	}

	// Execute command
	_, err = h.resetBrandSettingsHandler.Handle(c.Request.Context(), cmd)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to reset brand settings", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Brand settings reset to defaults successfully", nil)
}
