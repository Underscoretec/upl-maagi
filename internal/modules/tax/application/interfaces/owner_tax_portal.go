package interfaces

import (
	"context"

	"maagi/internal/shared/domain"
)

// owner_tax_portal.go — what the owner portal reads about the owner's own tax files and receipts (property tax
// redesign P0.4d, R6). Every method takes the owner the caller resolved from the portal user and answers only for
// that owner.

// OwnerReceiptFile is the file of a verified receipt that proves a payment of the owner.
type OwnerReceiptFile struct {
	ReceiptID domain.ID
	FileID    domain.ID
	Number    string
}

// OwnerTaxPortalRepository reads the owner's tax files and receipt files.
type OwnerTaxPortalRepository interface {
	// ListOwnerDossierIDs returns the ids of the tax files the owner is the taxpayer of, newest fiscal year first, for
	// one fiscal year when given.
	ListOwnerDossierIDs(ctx context.Context, tenantID, ownerID domain.ID, fiscalYear *int) ([]domain.ID, error)
	// VerifiedReceiptFile returns the file of a VERIFIED receipt that proves at least one payment of the owner, or nil:
	// a receipt that is not verified, has no file, or proves only other owners' payments is not returned.
	VerifiedReceiptFile(ctx context.Context, tenantID, ownerID, receiptID domain.ID) (*OwnerReceiptFile, error)
}
