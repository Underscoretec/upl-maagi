package services

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"net/http"
	"strings"
	"time"

	"maagi/internal/modules/documents/domain"
	fileInterfaces "maagi/internal/modules/files/application/interfaces"
	sharedDomain "maagi/internal/shared/domain"
)

// BrandManagementService handles brand settings management
type BrandManagementService struct {
	brandSettingsRepo domain.BrandSettingsRepository
	storageService    fileInterfaces.StorageService
	storageBucket     string
	logger            sharedDomain.Logger
}

// NewBrandManagementService creates a new brand management service
func NewBrandManagementService(
	brandSettingsRepo domain.BrandSettingsRepository,
	storageService fileInterfaces.StorageService,
	storageBucket string,
	logger sharedDomain.Logger,
) *BrandManagementService {
	return &BrandManagementService{
		brandSettingsRepo: brandSettingsRepo,
		storageService:    storageService,
		storageBucket:     storageBucket,
		logger:            logger,
	}
}

// CreateOrUpdateBrandSettingsRequest contains brand settings data
type CreateOrUpdateBrandSettingsRequest struct {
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

// CreateOrUpdateBrandSettings creates or updates brand settings for a tenant
func (s *BrandManagementService) CreateOrUpdateBrandSettings(
	ctx context.Context,
	req CreateOrUpdateBrandSettingsRequest,
) (*domain.BrandSettings, error) {
	s.logger.Info("Creating/updating brand settings",
		sharedDomain.Field{Key: "tenant_id", Value: req.TenantID.String()},
	)

	// Try to get existing settings
	existing, err := s.brandSettingsRepo.FindByTenantID(ctx, req.TenantID)

	if err != nil {
		// Create new settings
		return s.createBrandSettings(ctx, req)
	}

	// Update existing settings
	return s.updateBrandSettings(ctx, existing, req)
}

// GetBrandSettings retrieves brand settings for a tenant
func (s *BrandManagementService) GetBrandSettings(
	ctx context.Context,
	tenantID sharedDomain.ID,
) (*domain.BrandSettings, error) {
	settings, err := s.brandSettingsRepo.FindByTenantID(ctx, tenantID)
	if err != nil {
		// Return new default settings if none found
		return domain.NewBrandSettings(tenantID), nil
	}

	// Resolve storage paths to accessible URLs for the frontend
	s.resolveImageURLs(ctx, settings)

	return settings, nil
}

// ResetToDefaults resets brand settings to defaults
func (s *BrandManagementService) ResetToDefaults(
	ctx context.Context,
	tenantID sharedDomain.ID,
) (*domain.BrandSettings, error) {
	// Delete existing settings
	if err := s.brandSettingsRepo.Delete(ctx, tenantID); err != nil {
		s.logger.Warn("Failed to delete existing brand settings",
			sharedDomain.Field{Key: "tenant_id", Value: tenantID.String()},
			sharedDomain.Field{Key: "error", Value: err.Error()},
		)
	}

	// Return default settings
	defaults := domain.NewBrandSettings(tenantID)

	// Save defaults
	if err := s.brandSettingsRepo.Create(ctx, defaults); err != nil {
		return nil, fmt.Errorf("failed to save default settings: %w", err)
	}

	s.logger.Info("Brand settings reset to defaults",
		sharedDomain.Field{Key: "tenant_id", Value: tenantID.String()},
	)

	return defaults, nil
}

// Helper methods

func (s *BrandManagementService) createBrandSettings(
	ctx context.Context,
	req CreateOrUpdateBrandSettingsRequest,
) (*domain.BrandSettings, error) {
	// Start with defaults
	settings := domain.NewBrandSettings(req.TenantID)

	// Apply updates
	if err := s.applyBrandSettingsUpdates(ctx, settings, req); err != nil {
		return nil, err
	}

	// Save
	if err := s.brandSettingsRepo.Create(ctx, settings); err != nil {
		return nil, fmt.Errorf("failed to create brand settings: %w", err)
	}

	s.logger.Info("Brand settings created",
		sharedDomain.Field{Key: "tenant_id", Value: req.TenantID.String()},
	)

	return settings, nil
}

func (s *BrandManagementService) updateBrandSettings(
	ctx context.Context,
	settings *domain.BrandSettings,
	req CreateOrUpdateBrandSettingsRequest,
) (*domain.BrandSettings, error) {
	// Apply updates
	if err := s.applyBrandSettingsUpdates(ctx, settings, req); err != nil {
		return nil, err
	}

	// Save
	if err := s.brandSettingsRepo.Update(ctx, settings); err != nil {
		return nil, fmt.Errorf("failed to update brand settings: %w", err)
	}

	s.logger.Info("Brand settings updated",
		sharedDomain.Field{Key: "tenant_id", Value: req.TenantID.String()},
	)

	return settings, nil
}

func (s *BrandManagementService) applyBrandSettingsUpdates(
	ctx context.Context,
	settings *domain.BrandSettings,
	req CreateOrUpdateBrandSettingsRequest,
) error {
	// Update company information
	if req.CompanyName != nil {
		settings.CompanyName = *req.CompanyName
	}
	if req.CompanyTagline != nil {
		settings.CompanyTagline = *req.CompanyTagline
	}
	if req.CompanyEmail != nil {
		settings.CompanyEmail = *req.CompanyEmail
	}
	if req.CompanyPhone != nil {
		settings.CompanyPhone = *req.CompanyPhone
	}
	if req.CompanyWebsite != nil {
		settings.CompanyWebsite = *req.CompanyWebsite
	}
	if req.CompanyAddress != nil {
		settings.CompanyAddress = *req.CompanyAddress
	}
	if req.TaxID != nil {
		settings.TaxID = *req.TaxID
	}

	// Update colors
	if req.PrimaryColor != nil || req.SecondaryColor != nil || req.AccentColor != nil ||
		req.TextColor != nil || req.BackgroundColor != nil {

		primaryColor := settings.PrimaryColor
		if req.PrimaryColor != nil {
			primaryColor = *req.PrimaryColor
		}

		secondaryColor := settings.SecondaryColor
		if req.SecondaryColor != nil {
			secondaryColor = *req.SecondaryColor
		}

		accentColor := settings.AccentColor
		if req.AccentColor != nil {
			accentColor = *req.AccentColor
		}

		textColor := settings.TextColor
		if req.TextColor != nil {
			textColor = *req.TextColor
		}

		backgroundColor := settings.BackgroundColor
		if req.BackgroundColor != nil {
			backgroundColor = *req.BackgroundColor
		}

		settings.UpdateColors(primaryColor, secondaryColor, accentColor, textColor, backgroundColor, req.UpdatedBy)
	}

	// Update logo
	if req.LogoBase64 != nil || req.LogoURL != nil || req.LogoWidth != nil || req.LogoHeight != nil {
		logoURL := settings.LogoURL

		// LogoBase64 takes precedence over LogoURL
		if req.LogoBase64 != nil && *req.LogoBase64 != "" {
			uploadedURL, err := s.uploadLogoFromBase64(ctx, *req.LogoBase64, req.TenantID)
			if err != nil {
				return fmt.Errorf("failed to process logo_base64: %w", err)
			}
			logoURL = uploadedURL
		} else if req.LogoURL != nil {
			logoURL = *req.LogoURL
		}

		logoWidth := settings.LogoWidth
		if req.LogoWidth != nil {
			logoWidth = *req.LogoWidth
		}

		logoHeight := settings.LogoHeight
		if req.LogoHeight != nil {
			logoHeight = *req.LogoHeight
		}

		settings.UpdateLogo(logoURL, logoWidth, logoHeight, req.UpdatedBy)
	}

	// Update stamp
	if req.StampBase64 != nil || req.StampURL != nil || req.StampWidth != nil || req.StampHeight != nil {
		stampURL := settings.StampURL

		// StampBase64 takes precedence over StampURL
		if req.StampBase64 != nil && *req.StampBase64 != "" {
			uploadedURL, err := s.uploadImageFromBase64(ctx, *req.StampBase64, req.TenantID, "stamp")
			if err != nil {
				return fmt.Errorf("failed to process stamp_base64: %w", err)
			}
			stampURL = uploadedURL
		} else if req.StampURL != nil {
			stampURL = *req.StampURL
		}

		stampWidth := settings.StampWidth
		if req.StampWidth != nil {
			stampWidth = *req.StampWidth
		}

		stampHeight := settings.StampHeight
		if req.StampHeight != nil {
			stampHeight = *req.StampHeight
		}

		settings.UpdateStamp(stampURL, stampWidth, stampHeight, req.UpdatedBy)
	}

	// Update typography
	if req.FontFamily != nil || req.HeadingFont != nil {
		primaryFont := settings.PrimaryFont
		if req.FontFamily != nil {
			primaryFont = *req.FontFamily
		}

		secondaryFont := settings.SecondaryFont
		if req.HeadingFont != nil {
			secondaryFont = *req.HeadingFont
		}

		settings.UpdateTypography(primaryFont, secondaryFont, settings.FontSize, req.UpdatedBy)
	}

	// Update layout - keeping existing values for now
	// (conversion from string to int margins would be needed for full implementation)

	// Update watermark
	if req.WatermarkText != nil || req.WatermarkOpacity != nil {
		watermarkText := settings.WatermarkText
		if req.WatermarkText != nil {
			watermarkText = *req.WatermarkText
		}

		watermarkOpacity := settings.WatermarkOpacity
		if req.WatermarkOpacity != nil {
			watermarkOpacity = *req.WatermarkOpacity
		}

		settings.UpdateWatermark(settings.WatermarkEnabled, watermarkText, watermarkOpacity, req.UpdatedBy)
	}

	// Update footer
	if req.FooterText != nil {
		footerText := settings.FooterText
		if req.FooterText != nil {
			footerText = *req.FooterText
		}

		settings.UpdateFooter(footerText, settings.FooterFontSize, req.UpdatedBy)
	}

	return nil
}

// maxImageSize is the maximum decoded image size (2 MB) for branding assets.
const maxImageSize = 2 * 1024 * 1024

// allowedImageTypes maps allowed MIME types to file extensions for branding images.
var allowedImageTypes = map[string]string{
	"image/png":     "png",
	"image/jpeg":    "jpg",
	"image/webp":    "webp",
	"image/svg+xml": "svg",
}

// uploadLogoFromBase64 is a convenience wrapper for backward compatibility.
func (s *BrandManagementService) uploadLogoFromBase64(
	ctx context.Context,
	raw string,
	tenantID sharedDomain.ID,
) (string, error) {
	return s.uploadImageFromBase64(ctx, raw, tenantID, "logo")
}

// uploadImageFromBase64 decodes a base64-encoded image, validates it, uploads it
// to storage under branding/<tenantID>/<label>.<ext>, and returns the storage path.
// The label is used in the filename (e.g. "logo", "stamp").
func (s *BrandManagementService) uploadImageFromBase64(
	ctx context.Context,
	raw string,
	tenantID sharedDomain.ID,
	label string,
) (string, error) {
	// Strip optional data-URI prefix (e.g. "data:image/png;base64,")
	b64Data := raw
	if idx := strings.Index(raw, ";base64,"); idx != -1 {
		b64Data = raw[idx+len(";base64,"):]
	}

	decoded, err := base64.StdEncoding.DecodeString(b64Data)
	if err != nil {
		return "", fmt.Errorf("invalid base64 encoding: %w", err)
	}

	if len(decoded) > maxImageSize {
		return "", fmt.Errorf("%s exceeds maximum size of 2 MB (got %d bytes)", label, len(decoded))
	}

	// Detect content type from the actual bytes
	contentType := http.DetectContentType(decoded)

	// SVG detection: http.DetectContentType returns "text/xml" or "text/plain"
	// for SVG files, so check the data-URI prefix as a fallback.
	if strings.HasPrefix(raw, "data:image/svg+xml") {
		contentType = "image/svg+xml"
	}

	ext, ok := allowedImageTypes[contentType]
	if !ok {
		return "", fmt.Errorf("unsupported image type %q; allowed: png, jpeg, webp, svg", contentType)
	}

	filename := fmt.Sprintf("branding/%s/%s.%s", tenantID.String(), label, ext)

	uploadReq := fileInterfaces.UploadRequest{
		BucketName:  s.storageBucket,
		FileName:    filename,
		Content:     bytes.NewReader(decoded),
		ContentType: contentType,
		FileSize:    int64(len(decoded)),
		Metadata: map[string]string{
			"tenant_id":   tenantID.String(),
			"uploaded_by": "system",
			"category":    "branding",
		},
		ACL: "public-read",
	}

	result, err := s.storageService.UploadFile(ctx, uploadReq)
	if err != nil {
		return "", fmt.Errorf("failed to upload %s to storage: %w", label, err)
	}

	s.logger.Info("Brand image uploaded from base64",
		sharedDomain.Field{Key: "tenant_id", Value: tenantID.String()},
		sharedDomain.Field{Key: "label", Value: label},
		sharedDomain.Field{Key: "storage_path", Value: result.StoragePath},
		sharedDomain.Field{Key: "content_type", Value: contentType},
		sharedDomain.Field{Key: "size", Value: len(decoded)},
	)

	// Always store the storage path (not the URL) so that the rendering
	// pipeline can download the image via the authenticated storage service
	// and embed it as a data URI.
	return result.StoragePath, nil
}

// imageURLExpiry is the duration for which resolved image URLs remain valid.
const imageURLExpiry = 1 * time.Hour

// resolveImageURLs replaces raw S3 storage paths in LogoURL and StampURL with
// time-limited accessible URLs so that the frontend can render them in <img> tags.
func (s *BrandManagementService) resolveImageURLs(ctx context.Context, settings *domain.BrandSettings) {
	if settings.LogoURL != "" && !strings.HasPrefix(settings.LogoURL, "http") {
		url, err := s.storageService.GetFileURL(ctx, settings.LogoURL, imageURLExpiry)
		if err != nil {
			s.logger.Warn("Failed to resolve logo URL",
				sharedDomain.Field{Key: "storage_path", Value: settings.LogoURL},
				sharedDomain.Field{Key: "error", Value: err.Error()},
			)
		} else {
			settings.LogoURL = url
		}
	}

	if settings.StampURL != "" && !strings.HasPrefix(settings.StampURL, "http") {
		url, err := s.storageService.GetFileURL(ctx, settings.StampURL, imageURLExpiry)
		if err != nil {
			s.logger.Warn("Failed to resolve stamp URL",
				sharedDomain.Field{Key: "storage_path", Value: settings.StampURL},
				sharedDomain.Field{Key: "error", Value: err.Error()},
			)
		} else {
			settings.StampURL = url
		}
	}
}
