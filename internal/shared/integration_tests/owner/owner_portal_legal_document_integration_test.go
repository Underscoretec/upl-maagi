//go:build integration

package owner

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ownerDomain "maagi/internal/modules/owner/domain"
	repos "maagi/internal/modules/owner/infrastructure/repositories"
	shared "maagi/internal/shared/domain"
)

// Exercises the portal legal-document CRUD + full-text search now on sqlc.

func newLegalDoc(t *testing.T, f *fixture, ownerID shared.ID, title, docType string) *ownerDomain.LegalDocument {
	t.Helper()
	d := &ownerDomain.LegalDocument{
		Entity:        shared.NewEntity(shared.NewID(), f.tenA, ownerID),
		OwnerID:       ownerID,
		DocumentType:  ownerDomain.LegalDocumentType(docType),
		DocumentTitle: title,
		FileURL:       "https://docs.local/" + title,
		FileSize:      2048,
		MimeType:      "application/pdf",
	}
	return d
}

func TestPortalLegalDocument_CRUDSearch(t *testing.T) {
	f := newFixture(t)
	seedTenant(t, f, f.tenA)
	ownerID := seedOwner(t, f, f.tenA, "Doc", "Owner", "", "docs@test.local", "")
	ctx := ctxFor(f.tenA)
	repo := repos.NewOwnerPortalRepository(f.pool)

	lease := newLegalDoc(t, f, ownerID, "Lease Agreement 2026", "lease")
	tax := newLegalDoc(t, f, ownerID, "Tax Filing", "tax")
	require.NoError(t, repo.CreateLegalDocument(ctx, lease))
	require.NoError(t, repo.CreateLegalDocument(ctx, tax))

	// GetByID round-trip.
	got, err := repo.GetLegalDocumentByID(ctx, f.tenA, lease.ID)
	require.NoError(t, err)
	assert.Equal(t, "Lease Agreement 2026", got.DocumentTitle)
	assert.EqualValues(t, 2048, got.FileSize)
	assert.Equal(t, ownerDomain.LegalDocumentType("lease"), got.DocumentType)

	_, err = repo.GetLegalDocumentByID(ctx, f.tenA, shared.NewID())
	require.Error(t, err)

	// List: no filter → 2; filter by type → 1.
	all, err := repo.GetLegalDocumentsByOwner(ctx, f.tenA, ownerID, ownerDomain.LegalDocumentFilters{})
	require.NoError(t, err)
	assert.EqualValues(t, 2, all.Total)

	taxOnly, err := repo.GetLegalDocumentsByOwner(ctx, f.tenA, ownerID, ownerDomain.LegalDocumentFilters{DocumentType: "tax"})
	require.NoError(t, err)
	assert.EqualValues(t, 1, taxOnly.Total)
	require.Len(t, taxOnly.Documents, 1)
	assert.Equal(t, tax.ID, taxOnly.Documents[0].ID)

	// Full-text search matches the lease title.
	found, err := repo.SearchLegalDocuments(ctx, f.tenA, ownerID, "lease agreement")
	require.NoError(t, err)
	require.NotEmpty(t, found)
	assert.Equal(t, lease.ID, found[0].ID)

	// Update → change title.
	lease.DocumentTitle = "Lease Agreement 2026 (amended)"
	require.NoError(t, repo.UpdateLegalDocument(ctx, lease))
	after, err := repo.GetLegalDocumentByID(ctx, f.tenA, lease.ID)
	require.NoError(t, err)
	assert.Equal(t, "Lease Agreement 2026 (amended)", after.DocumentTitle)

	// Delete → gone; second delete → not found.
	require.NoError(t, repo.DeleteLegalDocument(ctx, f.tenA, tax.ID))
	require.Error(t, repo.DeleteLegalDocument(ctx, f.tenA, tax.ID))
}
