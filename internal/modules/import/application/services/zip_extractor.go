package services

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"path/filepath"
	"strings"
)

// ZipArchive wraps a validated zip.Reader with convenience methods
type ZipArchive struct {
	reader   *zip.Reader
	rawData  []byte
	manifest *zip.File
	files    map[string]*zip.File // normalized path -> file
}

// ZipExtractor validates and opens ZIP archives for document import
type ZipExtractor struct {
	maxDecompressedSize int64
	maxCompressionRatio float64
	allowedExtensions   map[string]bool
}

// NewZipExtractor creates a ZipExtractor with default safety limits
func NewZipExtractor() *ZipExtractor {
	return &ZipExtractor{
		maxDecompressedSize: 500 * 1024 * 1024, // 500MB
		maxCompressionRatio: 20.0,
		allowedExtensions: map[string]bool{
			".pdf": true, ".jpg": true, ".jpeg": true, ".png": true,
			".doc": true, ".docx": true, ".xls": true, ".xlsx": true,
			".txt": true, ".csv": true, ".gif": true, ".bmp": true,
			".tiff": true, ".tif": true, ".webp": true,
		},
	}
}

// ValidateAndOpen validates the ZIP data and returns a ZipArchive for reading files
func (z *ZipExtractor) ValidateAndOpen(data []byte) (*ZipArchive, error) {
	if len(data) == 0 {
		return nil, fmt.Errorf("empty ZIP data")
	}

	// Open the ZIP archive from bytes
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, fmt.Errorf("invalid ZIP archive: %w", err)
	}

	if len(reader.File) == 0 {
		return nil, fmt.Errorf("ZIP archive is empty")
	}

	var manifest *zip.File
	files := make(map[string]*zip.File)
	var totalUncompressed uint64

	// Process all files in the archive
	for _, f := range reader.File {
		// Skip directories
		if f.FileInfo().IsDir() {
			continue
		}

		// Accumulate uncompressed size for ZIP bomb detection
		totalUncompressed += f.UncompressedSize64

		// Validate file path for traversal attacks
		cleanPath := filepath.Clean(f.Name)
		if strings.Contains(cleanPath, "..") {
			return nil, fmt.Errorf("path traversal detected in file: %s", f.Name)
		}

		// Normalize path (use forward slashes, remove leading ./)
		normalizedPath := filepath.ToSlash(cleanPath)
		normalizedPath = strings.TrimPrefix(normalizedPath, "./")

		// Check for manifest.csv at root level only
		fileName := filepath.Base(f.Name)
		pathDir := filepath.Dir(normalizedPath)
		if strings.EqualFold(fileName, "manifest.csv") && (pathDir == "." || pathDir == "") {
			manifest = f
		} else {
			// Only add non-manifest files to the files map
			files[normalizedPath] = f
		}
	}

	// Check for mandatory manifest.csv at root
	if manifest == nil {
		return nil, fmt.Errorf("manifest.csv not found at root of ZIP archive")
	}

	// ZIP bomb detection: check total decompressed size
	if totalUncompressed > uint64(z.maxDecompressedSize) {
		return nil, fmt.Errorf("ZIP archive too large when decompressed: %d bytes (max %d bytes)",
			totalUncompressed, z.maxDecompressedSize)
	}

	// Compression ratio check
	if len(data) > 0 {
		compressionRatio := float64(totalUncompressed) / float64(len(data))
		if compressionRatio > z.maxCompressionRatio {
			return nil, fmt.Errorf("suspicious compression ratio: %.2f (max %.2f)",
				compressionRatio, z.maxCompressionRatio)
		}
	}

	return &ZipArchive{
		reader:   reader,
		rawData:  data,
		manifest: manifest,
		files:    files,
	}, nil
}

// GetManifestReader opens and returns the manifest.csv file
func (a *ZipArchive) GetManifestReader() (io.ReadCloser, error) {
	if a.manifest == nil {
		return nil, fmt.Errorf("manifest not found in archive")
	}

	rc, err := a.manifest.Open()
	if err != nil {
		return nil, fmt.Errorf("failed to open manifest: %w", err)
	}

	return rc, nil
}

// GetFile opens a file by path from the files map
func (a *ZipArchive) GetFile(path string) (io.ReadCloser, *zip.File, error) {
	// Normalize the requested path
	normalizedPath := filepath.ToSlash(filepath.Clean(path))
	normalizedPath = strings.TrimPrefix(normalizedPath, "./")

	file, exists := a.files[normalizedPath]
	if !exists {
		return nil, nil, fmt.Errorf("file not found in archive: %s", path)
	}

	rc, err := file.Open()
	if err != nil {
		return nil, nil, fmt.Errorf("failed to open file %s: %w", path, err)
	}

	return rc, file, nil
}

// HasFile checks if a file exists in the archive
func (a *ZipArchive) HasFile(path string) bool {
	// Normalize the requested path
	normalizedPath := filepath.ToSlash(filepath.Clean(path))
	normalizedPath = strings.TrimPrefix(normalizedPath, "./")

	_, exists := a.files[normalizedPath]
	return exists
}

// FileCount returns number of files (excluding directories and manifest)
func (a *ZipArchive) FileCount() int {
	return len(a.files)
}

// IsAllowedExtension checks extension against whitelist
func (z *ZipExtractor) IsAllowedExtension(filename string) bool {
	ext := strings.ToLower(filepath.Ext(filename))
	return z.allowedExtensions[ext]
}
