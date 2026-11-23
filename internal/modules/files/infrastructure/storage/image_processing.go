package storage

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"strings"

	"github.com/disintegration/imaging"

	"maagi/internal/modules/files/application/interfaces"
	"maagi/internal/shared/domain"
)

// ImageProcessor implements ImageProcessingService
type ImageProcessor struct {
	logger domain.Logger
}

// NewImageProcessor creates a new image processor
func NewImageProcessor(logger domain.Logger) *ImageProcessor {
	return &ImageProcessor{
		logger: logger,
	}
}

// ProcessImage processes an uploaded image
func (p *ImageProcessor) ProcessImage(ctx context.Context, req interfaces.ImageProcessingRequest) (*interfaces.ImageProcessingResult, error) {
	// Decode the original image
	img, format, err := image.Decode(req.OriginalData)
	if err != nil {
		return nil, fmt.Errorf("failed to decode image: %w", err)
	}

	result := &interfaces.ImageProcessingResult{
		Width:  img.Bounds().Dx(),
		Height: img.Bounds().Dy(),
	}

	// Process the main image if optimization is requested
	var processedImg image.Image = img
	if req.OptimizeQuality > 0 && req.OptimizeQuality <= 100 {
		// For optimization, we'll just use the original image
		// In a real implementation, you might want to apply compression or other optimizations
		processedImg = img
	}

	// Encode the processed image
	var processedBuf bytes.Buffer
	if err := p.encodeImage(&processedBuf, processedImg, req.OutputFormat, req.OptimizeQuality); err != nil {
		return nil, fmt.Errorf("failed to encode processed image: %w", err)
	}
	result.ProcessedData = &processedBuf

	// Create thumbnail if requested
	if req.CreateThumbnail && req.ThumbnailWidth > 0 && req.ThumbnailHeight > 0 {
		thumbnailData, err := p.CreateThumbnail(ctx, bytes.NewReader(processedBuf.Bytes()),
			req.ThumbnailWidth, req.ThumbnailHeight, req.OutputFormat)
		if err != nil {
			if p.logger != nil {
				p.logger.Error("Failed to create thumbnail",
					domain.Field{Key: "error", Value: err.Error()})
			}
			// Don't fail the entire process if thumbnail creation fails
		} else {
			result.ThumbnailData = thumbnailData
		}
	}

	if p.logger != nil {
		p.logger.Info("Image processed successfully",
			domain.Field{Key: "width", Value: result.Width},
			domain.Field{Key: "height", Value: result.Height},
			domain.Field{Key: "format", Value: format})
	}

	return result, nil
}

// CreateThumbnail creates a thumbnail for an image
func (p *ImageProcessor) CreateThumbnail(ctx context.Context, imageData io.Reader, width, height int, format string) (io.Reader, error) {
	// Decode the image
	img, _, err := image.Decode(imageData)
	if err != nil {
		return nil, fmt.Errorf("failed to decode image for thumbnail: %w", err)
	}

	// Resize the image while maintaining aspect ratio
	thumbnail := imaging.Thumbnail(img, width, height, imaging.Lanczos)

	// Encode the thumbnail
	var buf bytes.Buffer
	if err := p.encodeImage(&buf, thumbnail, format, 85); err != nil {
		return nil, fmt.Errorf("failed to encode thumbnail: %w", err)
	}

	return &buf, nil
}

// GetImageDimensions gets the dimensions of an image
func (p *ImageProcessor) GetImageDimensions(ctx context.Context, imageData io.Reader) (int, int, error) {
	config, _, err := image.DecodeConfig(imageData)
	if err != nil {
		return 0, 0, fmt.Errorf("failed to decode image config: %w", err)
	}

	return config.Width, config.Height, nil
}

// OptimizeImage optimizes an image for web usage
func (p *ImageProcessor) OptimizeImage(ctx context.Context, imageData io.Reader, quality int) (io.Reader, error) {
	// Decode the image
	img, format, err := image.Decode(imageData)
	if err != nil {
		return nil, fmt.Errorf("failed to decode image for optimization: %w", err)
	}

	// For now, we'll just re-encode with the specified quality
	// In a real implementation, you might want to apply additional optimizations
	var buf bytes.Buffer
	if err := p.encodeImage(&buf, img, format, quality); err != nil {
		return nil, fmt.Errorf("failed to encode optimized image: %w", err)
	}

	return &buf, nil
}

// encodeImage encodes an image in the specified format and quality
func (p *ImageProcessor) encodeImage(w io.Writer, img image.Image, format string, quality int) error {
	if quality <= 0 {
		quality = 85 // Default quality
	}
	if quality > 100 {
		quality = 100
	}

	switch strings.ToLower(format) {
	case "jpeg", "jpg":
		return jpeg.Encode(w, img, &jpeg.Options{Quality: quality})
	case "png":
		return png.Encode(w, img)
	default:
		// Default to JPEG
		return jpeg.Encode(w, img, &jpeg.Options{Quality: quality})
	}
}
