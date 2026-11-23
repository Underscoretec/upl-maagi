package domain

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"time"

	"maagi/internal/shared/domain"
)

// LegalDocument represents legal and contractual documents accessible to property owners
type LegalDocument struct {
	domain.Entity

	// Owner and Property References
	OwnerID    domain.ID  `json:"owner_id"`
	PropertyID *domain.ID `json:"property_id"`

	// Document Information
	DocumentType        LegalDocumentType `json:"document_type"`
	DocumentTitle       string            `json:"document_title"`
	DocumentDescription string            `json:"document_description"`

	// File Information
	FileURL  string `json:"file_url"`
	FileSize int64  `json:"file_size"`
	MimeType string `json:"mime_type"`
	FileHash string `json:"file_hash"` // SHA-256 hash for integrity verification

	// Upload Information
	UploadedAt time.Time  `json:"uploaded_at"`
	UploadedBy *domain.ID `json:"uploaded_by"`

	// Metadata and Tags
	Metadata domain.JSONRaw `json:"metadata"`
	Tags     domain.JSONRaw `json:"tags"`
}

// LegalDocumentType represents the type of legal document
type LegalDocumentType string

const (
	LegalDocTypeAgreement  LegalDocumentType = "agreement"  // Management agreements/mandates
	LegalDocTypeLease      LegalDocumentType = "lease"      // Lease contracts
	LegalDocTypeCourtDeed  LegalDocumentType = "court_deed" // Court commissioner deeds
	LegalDocTypeRuling     LegalDocumentType = "ruling"     // Court rulings
	LegalDocTypeTax        LegalDocumentType = "tax"        // Tax documents
	LegalDocTypeInspection LegalDocumentType = "inspection" // Inspection reports
	LegalDocTypeOther      LegalDocumentType = "other"      // Other legal documents
)

// NewLegalDocument creates a new legal document entity
func NewLegalDocument(
	ownerID, tenantID, createdBy domain.ID,
	propertyID *domain.ID,
	documentType LegalDocumentType,
	title, description string,
	fileURL string,
	fileSize int64,
	mimeType string,
) *LegalDocument {
	now := time.Now().UTC()

	return &LegalDocument{
		Entity:              domain.NewEntity(domain.NewID(), tenantID, createdBy),
		OwnerID:             ownerID,
		PropertyID:          propertyID,
		DocumentType:        documentType,
		DocumentTitle:       title,
		DocumentDescription: description,
		FileURL:             fileURL,
		FileSize:            fileSize,
		MimeType:            mimeType,
		UploadedAt:          now,
		UploadedBy:          &createdBy,
		Metadata:            domain.JSONRaw("{}"),
		Tags:                domain.JSONRaw("[]"),
	}
}

// Validate validates the legal document entity
func (d *LegalDocument) Validate() error {
	if d.OwnerID.IsEmpty() {
		return errors.New("owner ID is required")
	}
	if !d.DocumentType.IsValid() {
		return fmt.Errorf("invalid document type: %s", d.DocumentType)
	}
	if d.DocumentTitle == "" {
		return errors.New("document title is required")
	}
	if d.FileURL == "" {
		return errors.New("file URL is required")
	}
	if d.FileSize <= 0 {
		return errors.New("file size must be positive")
	}
	return nil
}

// SetFileHash calculates and sets the SHA-256 hash of a file
func (d *LegalDocument) SetFileHash(fileContent io.Reader) error {
	hash := sha256.New()
	if _, err := io.Copy(hash, fileContent); err != nil {
		return fmt.Errorf("failed to calculate file hash: %w", err)
	}
	d.FileHash = hex.EncodeToString(hash.Sum(nil))
	return nil
}

// VerifyFileHash verifies the integrity of a file against the stored hash
func (d *LegalDocument) VerifyFileHash(fileContent io.Reader) (bool, error) {
	hash := sha256.New()
	if _, err := io.Copy(hash, fileContent); err != nil {
		return false, fmt.Errorf("failed to calculate file hash: %w", err)
	}
	calculatedHash := hex.EncodeToString(hash.Sum(nil))
	return calculatedHash == d.FileHash, nil
}

// AddTag adds a tag to the document (tags stored as JSON array)
func (d *LegalDocument) AddTag(tag string) {
	// This would require JSON manipulation in actual implementation
	// Placeholder for domain logic
	d.UpdatedAt = time.Now().UTC()
}

// SetMetadata sets metadata for the document
func (d *LegalDocument) SetMetadata(key string, value interface{}) {
	// This would require JSON manipulation in actual implementation
	// Placeholder for domain logic
	d.UpdatedAt = time.Now().UTC()
}

// IsPropertySpecific returns true if the document is associated with a specific property
func (d *LegalDocument) IsPropertySpecific() bool {
	return d.PropertyID != nil && !d.PropertyID.IsEmpty()
}

// GetFileSizeMB returns the file size in megabytes
func (d *LegalDocument) GetFileSizeMB() float64 {
	return float64(d.FileSize) / (1024 * 1024)
}

// IsValid validates the legal document type enum
func (t LegalDocumentType) IsValid() bool {
	switch t {
	case LegalDocTypeAgreement, LegalDocTypeLease, LegalDocTypeCourtDeed,
		LegalDocTypeRuling, LegalDocTypeTax, LegalDocTypeInspection, LegalDocTypeOther:
		return true
	}
	return false
}

// TableName returns the database table name
func (LegalDocument) TableName() string {
	return "owner.legal_documents"
}
