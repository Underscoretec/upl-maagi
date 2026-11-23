package services

import (
	"context"

	"maagi/internal/modules/owner/application"
	sharedDomain "maagi/internal/shared/domain"
)

// OwnerBulkImportService implements the bulk import interface for owners
type OwnerBulkImportService struct {
	importService *application.OwnerImportService
}

// NewOwnerBulkImportService creates a new owner bulk import service
func NewOwnerBulkImportService(importService *application.OwnerImportService) *OwnerBulkImportService {
	return &OwnerBulkImportService{
		importService: importService,
	}
}

// ImportOwner imports a single owner record using the existing import service
func (s *OwnerBulkImportService) ImportOwner(
	ctx context.Context,
	record *sharedDomain.OwnerImportRecord,
	tenantID, userID sharedDomain.ID,
) (*sharedDomain.ImportRecordResult, error) {
	// Delegate directly to the existing import service
	// which already returns the correct type and handles all the business logic
	return s.importService.ImportOwner(ctx, record, tenantID, userID)
}

// FindOwnerByEmail finds an owner by email address
func (s *OwnerBulkImportService) FindOwnerByEmail(
	ctx context.Context,
	email string,
	tenantID sharedDomain.ID,
) (sharedDomain.ID, error) {
	// Delegate to the existing import service
	return s.importService.FindOwnerByEmail(ctx, email, tenantID)
}
