package domain

import (
	"time"

	"maagi/internal/shared/domain"
)

// BrandSettings represents agency-specific branding
type BrandSettings struct {
	TenantID domain.ID `json:"tenant_id"`

	// Company information
	CompanyName    string `json:"company_name,omitempty"`
	CompanyTagline string `json:"company_tagline,omitempty"`
	CompanyEmail   string `json:"company_email,omitempty"`
	CompanyPhone   string `json:"company_phone,omitempty"`
	CompanyWebsite string `json:"company_website,omitempty"`
	CompanyAddress string `json:"company_address,omitempty"`
	TaxID          string `json:"tax_id,omitempty"`

	// Logo
	LogoURL    string `json:"logo_url,omitempty"` // S3 path to logo
	LogoWidth  int    `json:"logo_width"`         // px
	LogoHeight int    `json:"logo_height"`        // px

	// Stamp (official company seal image — used by stamped receipt templates)
	StampURL    string `json:"stamp_url,omitempty"` // S3 path to stamp image
	StampWidth  int    `json:"stamp_width"`         // px
	StampHeight int    `json:"stamp_height"`        // px

	// Colors
	PrimaryColor    string `json:"primary_color"` // Hex color #1A73E8
	SecondaryColor  string `json:"secondary_color"`
	AccentColor     string `json:"accent_color"`
	TextColor       string `json:"text_color"`
	BackgroundColor string `json:"background_color"`

	// Typography
	PrimaryFont   string `json:"primary_font"` // "Roboto", "Arial"
	SecondaryFont string `json:"secondary_font"`
	FontSize      int    `json:"font_size"` // Base font size in pt

	// Layout
	PageSize        string `json:"page_size"`        // "A4", "Letter"
	PageOrientation string `json:"page_orientation"` // "portrait", "landscape"
	MarginTop       int    `json:"margin_top"`       // mm
	MarginBottom    int    `json:"margin_bottom"`
	MarginLeft      int    `json:"margin_left"`
	MarginRight     int    `json:"margin_right"`

	// Watermark
	WatermarkEnabled bool    `json:"watermark_enabled"`
	WatermarkText    string  `json:"watermark_text,omitempty"` // "DRAFT", "CONFIDENTIAL"
	WatermarkOpacity float64 `json:"watermark_opacity"`        // 0.0 - 1.0

	// Footer
	FooterText     string `json:"footer_text,omitempty"` // Company address, contact info
	FooterFontSize int    `json:"footer_font_size"`

	// Audit
	UpdatedAt time.Time `json:"updated_at"`
	UpdatedBy domain.ID `json:"updated_by,omitempty"`
}

// NewBrandSettings creates new brand settings with defaults
func NewBrandSettings(tenantID domain.ID) *BrandSettings {
	return &BrandSettings{
		TenantID:         tenantID,
		LogoWidth:        200,
		LogoHeight:       100,
		StampWidth:       120,
		StampHeight:      120,
		PrimaryColor:     "#1A73E8",
		SecondaryColor:   "#F5F5F5",
		AccentColor:      "#FF6B35",
		TextColor:        "#212121",
		BackgroundColor:  "#FFFFFF",
		PrimaryFont:      "Roboto",
		SecondaryFont:    "Open Sans",
		FontSize:         11,
		PageSize:         "A4",
		PageOrientation:  "portrait",
		MarginTop:        20,
		MarginBottom:     20,
		MarginLeft:       15,
		MarginRight:      15,
		WatermarkEnabled: false,
		WatermarkOpacity: 0.1,
		FooterFontSize:   9,
		UpdatedAt:        time.Now().UTC(),
	}
}

// UpdateColors updates brand colors
func (bs *BrandSettings) UpdateColors(primary, secondary, accent, text, background string, updatedBy domain.ID) {
	if primary != "" {
		bs.PrimaryColor = primary
	}
	if secondary != "" {
		bs.SecondaryColor = secondary
	}
	if accent != "" {
		bs.AccentColor = accent
	}
	if text != "" {
		bs.TextColor = text
	}
	if background != "" {
		bs.BackgroundColor = background
	}
	bs.UpdatedAt = time.Now().UTC()
	bs.UpdatedBy = updatedBy
}

// UpdateLogo updates the logo settings
func (bs *BrandSettings) UpdateLogo(logoURL string, width, height int, updatedBy domain.ID) {
	bs.LogoURL = logoURL
	if width > 0 {
		bs.LogoWidth = width
	}
	if height > 0 {
		bs.LogoHeight = height
	}
	bs.UpdatedAt = time.Now().UTC()
	bs.UpdatedBy = updatedBy
}

// UpdateStamp updates the stamp settings
func (bs *BrandSettings) UpdateStamp(stampURL string, width, height int, updatedBy domain.ID) {
	bs.StampURL = stampURL
	if width > 0 {
		bs.StampWidth = width
	}
	if height > 0 {
		bs.StampHeight = height
	}
	bs.UpdatedAt = time.Now().UTC()
	bs.UpdatedBy = updatedBy
}

// UpdateTypography updates typography settings
func (bs *BrandSettings) UpdateTypography(primaryFont, secondaryFont string, fontSize int, updatedBy domain.ID) {
	if primaryFont != "" {
		bs.PrimaryFont = primaryFont
	}
	if secondaryFont != "" {
		bs.SecondaryFont = secondaryFont
	}
	if fontSize > 0 {
		bs.FontSize = fontSize
	}
	bs.UpdatedAt = time.Now().UTC()
	bs.UpdatedBy = updatedBy
}

// UpdateLayout updates layout settings
func (bs *BrandSettings) UpdateLayout(pageSize, orientation string, marginTop, marginBottom, marginLeft, marginRight int, updatedBy domain.ID) {
	if pageSize != "" {
		bs.PageSize = pageSize
	}
	if orientation != "" {
		bs.PageOrientation = orientation
	}
	if marginTop > 0 {
		bs.MarginTop = marginTop
	}
	if marginBottom > 0 {
		bs.MarginBottom = marginBottom
	}
	if marginLeft > 0 {
		bs.MarginLeft = marginLeft
	}
	if marginRight > 0 {
		bs.MarginRight = marginRight
	}
	bs.UpdatedAt = time.Now().UTC()
	bs.UpdatedBy = updatedBy
}

// UpdateWatermark updates watermark settings
func (bs *BrandSettings) UpdateWatermark(enabled bool, text string, opacity float64, updatedBy domain.ID) {
	bs.WatermarkEnabled = enabled
	bs.WatermarkText = text
	if opacity >= 0 && opacity <= 1 {
		bs.WatermarkOpacity = opacity
	}
	bs.UpdatedAt = time.Now().UTC()
	bs.UpdatedBy = updatedBy
}

// UpdateFooter updates footer settings
func (bs *BrandSettings) UpdateFooter(text string, fontSize int, updatedBy domain.ID) {
	bs.FooterText = text
	if fontSize > 0 {
		bs.FooterFontSize = fontSize
	}
	bs.UpdatedAt = time.Now().UTC()
	bs.UpdatedBy = updatedBy
}
