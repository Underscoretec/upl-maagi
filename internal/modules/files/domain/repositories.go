package domain

import (
	"context"

	"maagi/internal/shared/domain"
)

// FileRepository defines the interface for file data access
type FileRepository interface {
	// Create creates a new file record
	Create(ctx context.Context, file *File) error

	// GetByID retrieves a file by its ID
	GetByID(ctx context.Context, id domain.ID) (*File, error)

	// GetByFileName retrieves a file by its file name
	GetByFileName(ctx context.Context, fileName string) (*File, error)

	// GetByEntity retrieves files associated with a specific entity
	GetByEntity(ctx context.Context, entityType string, entityID domain.ID, tenantID domain.ID) ([]*File, error)

	// GetByCategory retrieves files by category for a tenant
	GetByCategory(ctx context.Context, category FileCategory, tenantID domain.ID, limit, offset int) ([]*File, error)

	// GetByUploader retrieves files uploaded by a specific user
	GetByUploader(ctx context.Context, uploaderID, tenantID domain.ID, limit, offset int) ([]*File, error)

	// Update updates a file record
	Update(ctx context.Context, file *File) error

	// Delete soft deletes a file record
	Delete(ctx context.Context, id domain.ID) error

	// HardDelete permanently deletes a file record
	HardDelete(ctx context.Context, id domain.ID) error

	// SearchByTenant returns one page of a tenant's active files and the
	// total matching the search.
	SearchByTenant(ctx context.Context, tenantID domain.ID, search FileSearch) ([]*File, int64, error)

	// GetExpiredFiles retrieves files that have expired
	GetExpiredFiles(ctx context.Context) ([]*File, error)

	// GetQuarantinedFiles retrieves files in quarantine
	GetQuarantinedFiles(ctx context.Context, tenantID domain.ID) ([]*File, error)

	// GetUsageStatsByTenant gets file usage statistics for a tenant
	GetUsageStatsByTenant(ctx context.Context, tenantID domain.ID) (*FileUsageStats, error)
}

// FileUsageStats represents file usage statistics
type FileUsageStats struct {
	TenantID      domain.ID `json:"tenant_id"`
	TotalFiles    int64     `json:"total_files"`
	TotalSize     int64     `json:"total_size"`
	ImageCount    int64     `json:"image_count"`
	ImageSize     int64     `json:"image_size"`
	DocumentCount int64     `json:"document_count"`
	DocumentSize  int64     `json:"document_size"`
	VideoCount    int64     `json:"video_count"`
	VideoSize     int64     `json:"video_size"`
	OtherCount    int64     `json:"other_count"`
	OtherSize     int64     `json:"other_size"`
}

// File sort keys for FileSearch.SortBy.
const (
	FileSortDate = "date"
	FileSortName = "name"
	FileSortSize = "size"
)

// FileSearch selects one page of a tenant's active files (the documents hub).
type FileSearch struct {
	Limit  int
	Offset int
	// Query is matched accent-insensitively against the file name and the
	// person, property and lease the file concerns.
	Query string
	// EntityType and EntityID keep one entity's files ("" keeps all).
	EntityType string
	EntityID   domain.ID
	// DocumentGroups keeps the PDFs of documents of these kinds (FileGroup…);
	// ExcludeDocumentGroups keeps every file that is not one. FileGroupOther
	// in DocumentGroups stands for "not any kind": the hub's Other.
	DocumentGroups        []string
	ExcludeDocumentGroups []string
	// SortBy is FileSortDate (default), FileSortName or FileSortSize;
	// descending unless SortAsc (newest first by default).
	SortBy  string
	SortAsc bool
}

// Kinds of document the documents hub filters on (FileSearch.DocumentGroup).
const (
	FileGroupRentNotices = "rent_notices"
	FileGroupInvoices    = "invoices"
	FileGroupReceipts    = "receipts"
	FileGroupStatements  = "statements"
	// FileGroupOther: files that are not the PDF of a document of any group
	// above (imports, uploads, other document types).
	FileGroupOther = "other"
)

// fileGroupDocumentTypes lists the document types (documents.documents.
// document_type) of each group.
var fileGroupDocumentTypes = map[string][]string{
	FileGroupRentNotices: {"rent_notice"},
	FileGroupInvoices:    {"invoice", "proposal_invoice"},
	FileGroupReceipts:    {"receipt"},
	FileGroupStatements:  {"statement", "tax_statement", "renter_account_statement"},
}

// allFileGroups are the kinds FileGroupOther is "none of".
var allFileGroups = []string{FileGroupRentNotices, FileGroupInvoices, FileGroupReceipts, FileGroupStatements}

// ValidFileGroups reports whether every group is a known FileGroup….
func ValidFileGroups(groups []string) bool {
	for _, g := range groups {
		if _, known := fileGroupDocumentTypes[g]; !known && g != FileGroupOther {
			return false
		}
	}
	return true
}

// DocumentTypeFilter resolves the groups for the query: mode "" (all files),
// "in" (PDFs of documents of types) or "other" (files that are not the PDF of
// a document of types).
func (s FileSearch) DocumentTypeFilter() (mode string, types []string) {
	typesOf := func(groups []string) []string {
		out := []string{}
		for _, g := range groups {
			out = append(out, fileGroupDocumentTypes[g]...)
		}
		return out
	}
	switch {
	case len(s.DocumentGroups) == 1 && s.DocumentGroups[0] == FileGroupOther:
		return "other", typesOf(allFileGroups)
	case len(s.DocumentGroups) > 0:
		return "in", typesOf(s.DocumentGroups)
	case len(s.ExcludeDocumentGroups) > 0:
		return "other", typesOf(s.ExcludeDocumentGroups)
	}
	return "", []string{}
}
