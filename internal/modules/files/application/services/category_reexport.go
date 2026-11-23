package services

import "maagi/internal/modules/files/domain"

// FileCategory is re-exported so consumer modules can name the category type
// without importing files/domain directly.
type FileCategory = domain.FileCategory

// Re-exported file-category constants (WS F). Consumer modules that only need to tag
// an upload with a category can reference these via the files SERVICE package they
// already depend on, instead of importing files/domain directly (which the
// cross-module coupling ratchet flags). Add entries here as consumers need them.
const (
	FileCategoryMaintenancePhoto   = domain.FileCategoryMaintenancePhoto
	FileCategoryFinancialDocument  = domain.FileCategoryFinancialDocument
	FileCategoryContractDocument   = domain.FileCategoryContractDocument
	FileCategoryLeaseDocument      = domain.FileCategoryLeaseDocument
	FileCategoryLegalDocument      = domain.FileCategoryLegalDocument
	FileCategoryPropertyInspection = domain.FileCategoryPropertyInspection
	FileCategoryPropertyDocument   = domain.FileCategoryPropertyDocument
	FileCategoryOther              = domain.FileCategoryOther
)
