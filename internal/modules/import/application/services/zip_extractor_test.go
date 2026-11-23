package services

import (
	"archive/zip"
	"bytes"
	"io"
	"strings"
	"testing"
)

// createTestZip creates an in-memory ZIP archive with the given files
func createTestZip(files map[string][]byte) []byte {
	buf := new(bytes.Buffer)
	w := zip.NewWriter(buf)
	for name, content := range files {
		f, err := w.Create(name)
		if err != nil {
			panic(err)
		}
		if _, err := f.Write(content); err != nil {
			panic(err)
		}
	}
	if err := w.Close(); err != nil {
		panic(err)
	}
	return buf.Bytes()
}

func TestZipExtractor_ValidZip(t *testing.T) {
	extractor := NewZipExtractor()

	// Create a valid ZIP with manifest and a document
	zipData := createTestZip(map[string][]byte{
		"manifest.csv":       []byte("property_id,document_type,file_path\n123,deed,documents/test.pdf"),
		"documents/test.pdf": []byte("%PDF-1.4 fake pdf content"),
	})

	archive, err := extractor.ValidateAndOpen(zipData)
	if err != nil {
		t.Fatalf("ValidateAndOpen failed: %v", err)
	}

	// Verify manifest can be read
	manifestReader, err := archive.GetManifestReader()
	if err != nil {
		t.Fatalf("GetManifestReader failed: %v", err)
	}
	defer manifestReader.Close()

	manifestContent, err := io.ReadAll(manifestReader)
	if err != nil {
		t.Fatalf("Failed to read manifest: %v", err)
	}
	if !strings.Contains(string(manifestContent), "property_id") {
		t.Errorf("Manifest content incorrect: %s", manifestContent)
	}

	// Verify file can be retrieved
	fileReader, zipFile, err := archive.GetFile("documents/test.pdf")
	if err != nil {
		t.Fatalf("GetFile failed: %v", err)
	}
	defer fileReader.Close()

	if zipFile.Name != "documents/test.pdf" {
		t.Errorf("Expected file name 'documents/test.pdf', got '%s'", zipFile.Name)
	}

	fileContent, err := io.ReadAll(fileReader)
	if err != nil {
		t.Fatalf("Failed to read file: %v", err)
	}
	if !strings.Contains(string(fileContent), "PDF") {
		t.Errorf("File content incorrect: %s", fileContent)
	}

	// Verify file count (should exclude manifest)
	if count := archive.FileCount(); count != 1 {
		t.Errorf("Expected 1 file (excluding manifest), got %d", count)
	}
}

func TestZipExtractor_MissingManifest(t *testing.T) {
	extractor := NewZipExtractor()

	// Create ZIP without manifest.csv
	zipData := createTestZip(map[string][]byte{
		"documents/test.pdf": []byte("fake pdf content"),
	})

	_, err := extractor.ValidateAndOpen(zipData)
	if err == nil {
		t.Fatal("Expected error for missing manifest, got nil")
	}
	if !strings.Contains(err.Error(), "manifest.csv not found") {
		t.Errorf("Expected 'manifest.csv not found' error, got: %v", err)
	}
}

func TestZipExtractor_PathTraversal(t *testing.T) {
	extractor := NewZipExtractor()

	// Create ZIP with path traversal attempt
	zipData := createTestZip(map[string][]byte{
		"manifest.csv":  []byte("property_id,document_type,file_path\n123,deed,../evil.pdf"),
		"../evil.pdf":   []byte("malicious content"),
	})

	_, err := extractor.ValidateAndOpen(zipData)
	if err == nil {
		t.Fatal("Expected error for path traversal, got nil")
	}
	if !strings.Contains(err.Error(), "path traversal detected") {
		t.Errorf("Expected 'path traversal detected' error, got: %v", err)
	}
}

func TestZipExtractor_EmptyZip(t *testing.T) {
	extractor := NewZipExtractor()

	// Create an empty ZIP
	buf := new(bytes.Buffer)
	w := zip.NewWriter(buf)
	if err := w.Close(); err != nil {
		t.Fatalf("Failed to create empty ZIP: %v", err)
	}

	_, err := extractor.ValidateAndOpen(buf.Bytes())
	if err == nil {
		t.Fatal("Expected error for empty ZIP, got nil")
	}
	if !strings.Contains(err.Error(), "empty") {
		t.Errorf("Expected 'empty' error, got: %v", err)
	}
}

func TestZipExtractor_IsAllowedExtension(t *testing.T) {
	extractor := NewZipExtractor()

	tests := []struct {
		filename string
		allowed  bool
	}{
		{"document.pdf", true},
		{"image.jpg", true},
		{"image.JPEG", true},
		{"spreadsheet.xlsx", true},
		{"text.txt", true},
		{"script.sh", false},
		{"executable.exe", false},
		{"archive.zip", false},
		{"noextension", false},
	}

	for _, tt := range tests {
		result := extractor.IsAllowedExtension(tt.filename)
		if result != tt.allowed {
			t.Errorf("IsAllowedExtension(%s) = %v, want %v", tt.filename, result, tt.allowed)
		}
	}
}

func TestZipExtractor_HasFile(t *testing.T) {
	extractor := NewZipExtractor()

	zipData := createTestZip(map[string][]byte{
		"manifest.csv":       []byte("property_id,document_type,file_path\n"),
		"documents/test.pdf": []byte("content"),
		"images/photo.jpg":   []byte("image"),
	})

	archive, err := extractor.ValidateAndOpen(zipData)
	if err != nil {
		t.Fatalf("ValidateAndOpen failed: %v", err)
	}

	tests := []struct {
		path   string
		exists bool
	}{
		{"documents/test.pdf", true},
		{"images/photo.jpg", true},
		{"manifest.csv", false}, // manifest is excluded from files map
		{"nonexistent.pdf", false},
		{"documents/missing.pdf", false},
	}

	for _, tt := range tests {
		result := archive.HasFile(tt.path)
		if result != tt.exists {
			t.Errorf("HasFile(%s) = %v, want %v", tt.path, result, tt.exists)
		}
	}
}

func TestZipExtractor_SubfolderManifest(t *testing.T) {
	extractor := NewZipExtractor()

	// Create ZIP with manifest.csv in a subfolder (should not be recognized)
	zipData := createTestZip(map[string][]byte{
		"subfolder/manifest.csv": []byte("property_id,document_type,file_path\n"),
		"documents/test.pdf":     []byte("content"),
	})

	_, err := extractor.ValidateAndOpen(zipData)
	if err == nil {
		t.Fatal("Expected error for manifest in subfolder, got nil")
	}
	if !strings.Contains(err.Error(), "manifest.csv not found") {
		t.Errorf("Expected 'manifest.csv not found' error, got: %v", err)
	}
}

func TestZipExtractor_ZipBombDetection(t *testing.T) {
	extractor := NewZipExtractor()
	// Set a small limit for testing
	extractor.maxDecompressedSize = 1024 // 1KB

	// Create a ZIP that would decompress to more than the limit
	// Note: We can't easily create a real compressed bomb in a test,
	// but we can verify the check exists by testing with normal files
	largeContent := bytes.Repeat([]byte("A"), 2048) // 2KB
	zipData := createTestZip(map[string][]byte{
		"manifest.csv": []byte("property_id,document_type,file_path\n"),
		"large.txt":    largeContent,
	})

	_, err := extractor.ValidateAndOpen(zipData)
	if err == nil {
		t.Fatal("Expected error for oversized decompressed content, got nil")
	}
	if !strings.Contains(err.Error(), "too large when decompressed") {
		t.Errorf("Expected 'too large when decompressed' error, got: %v", err)
	}
}

func TestZipExtractor_CompressionRatioCheck(t *testing.T) {
	extractor := NewZipExtractor()
	// Set a very low compression ratio for testing
	extractor.maxCompressionRatio = 1.5

	// Create a ZIP with highly compressible content
	// Repeated content compresses well, creating a high ratio
	compressibleContent := bytes.Repeat([]byte("AAAAAAAAAA"), 10000) // 100KB of repeated data
	zipData := createTestZip(map[string][]byte{
		"manifest.csv":     []byte("property_id,document_type,file_path\n"),
		"compressible.txt": compressibleContent,
	})

	_, err := extractor.ValidateAndOpen(zipData)
	if err == nil {
		t.Fatal("Expected error for suspicious compression ratio, got nil")
	}
	if !strings.Contains(err.Error(), "suspicious compression ratio") {
		t.Errorf("Expected 'suspicious compression ratio' error, got: %v", err)
	}
}

func TestZipExtractor_CaseInsensitiveManifest(t *testing.T) {
	extractor := NewZipExtractor()

	// Create ZIP with different case variations of manifest.csv
	testCases := []string{
		"Manifest.csv",
		"MANIFEST.CSV",
		"manifest.CSV",
		"Manifest.CSV",
	}

	for _, manifestName := range testCases {
		zipData := createTestZip(map[string][]byte{
			manifestName:          []byte("property_id,document_type,file_path\n"),
			"documents/test.pdf": []byte("content"),
		})

		_, err := extractor.ValidateAndOpen(zipData)
		if err != nil {
			t.Errorf("ValidateAndOpen failed for manifest name '%s': %v", manifestName, err)
		}
	}
}

func TestZipExtractor_NormalizedPathAccess(t *testing.T) {
	extractor := NewZipExtractor()

	zipData := createTestZip(map[string][]byte{
		"manifest.csv":       []byte("property_id,document_type,file_path\n"),
		"documents/test.pdf": []byte("content"),
	})

	archive, err := extractor.ValidateAndOpen(zipData)
	if err != nil {
		t.Fatalf("ValidateAndOpen failed: %v", err)
	}

	// Test various path formats that should all resolve to the same file
	pathVariations := []string{
		"documents/test.pdf",
		"./documents/test.pdf",
		"documents/./test.pdf",
	}

	for _, path := range pathVariations {
		if !archive.HasFile(path) {
			t.Errorf("HasFile(%s) returned false, expected true", path)
		}

		reader, _, err := archive.GetFile(path)
		if err != nil {
			t.Errorf("GetFile(%s) failed: %v", path, err)
		}
		reader.Close()
	}
}
