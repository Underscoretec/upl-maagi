package storage

import (
	"fmt"
	"path/filepath"
	"time"

	"maagi/internal/modules/files/application/interfaces"
	"maagi/internal/shared/domain"
)

// generateStoragePath generates a tenant-aware unique storage path for a file
func generateStoragePath(req interfaces.UploadRequest) string {
	now := time.Now()
	year := now.Format("2006")
	month := now.Format("01")
	day := now.Format("02")

	// Generate a unique filename
	id := domain.NewID()
	ext := filepath.Ext(req.FileName)
	fileName := fmt.Sprintf("%s%s", id.String(), ext)

	category := req.Metadata["category"]
	if category == "" {
		category = "general"
	}

	tenant := req.Metadata["tenant_id"]
	if tenant != "" {
		// Structure: tenants/{tenant}/{category}/{year}/{month}/{day}/{file}
		return fmt.Sprintf("tenants/%s/%s/%s/%s/%s/%s", tenant, category, year, month, day, fileName)
	}

	// Fallback to date-based path when tenant not provided
	return fmt.Sprintf("%s/%s/%s/%s", year, month, day, fileName)
}
