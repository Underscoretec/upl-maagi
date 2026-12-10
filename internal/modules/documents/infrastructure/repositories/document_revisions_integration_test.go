//go:build integration

// document_revisions_integration_test.go — documents.document_revisions against
// a real database, run as app_user so FORCE row-level security applies: the
// revision round-trip, newest-first order, one row per revision number, the
// document's current_revision, tenant isolation, and revisions removed with
// their document.
package repositories_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	appdb "maagi/internal/infrastructure/database"
	ddomain "maagi/internal/modules/documents/domain"
	docrepos "maagi/internal/modules/documents/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/logger"
	sit "maagi/internal/shared/integration_tests"
)

func TestDocumentRevisionsIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}
	ctx := context.Background()
	testDB, err := sit.SetupTestDatabase(ctx)
	require.NoError(t, err)
	defer func() { _ = testDB.Container.Terminate(ctx) }()
	require.NoError(t, appdb.NewGooseMigrator(testDB.SQL, nil).Up())

	prevRole := database.GetExecutionRole()
	database.SetExecutionRole("app_user")
	defer database.SetExecutionRole(prevRole)

	pool, err := database.NewPilotPgxPool(ctx, testDB.DSN)
	require.NoError(t, err)
	defer pool.Close()

	log := logger.NewTestDomainLogger()
	templates := docrepos.NewTemplateRepository(pool, log)
	documents := docrepos.NewDocumentRepository(pool, log)
	revisions := docrepos.NewDocumentRevisionRepository(pool)

	tenantID, otherTenant, userID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	now := time.Now().UTC().Truncate(time.Microsecond)

	tmpl := &ddomain.Template{
		ID: sharedDomain.NewID(), TenantID: tenantID, DocumentType: ddomain.TypeInvoice,
		Name: "Rent notice", Category: "default", Variant: "default", IsActive: true,
		HTMLTemplate: "<p>{{x}}</p>", VersionNumber: 1, SupportedLanguages: []string{"fr"},
		CreatedAt: now, UpdatedAt: now, CreatedBy: userID,
	}
	require.NoError(t, templates.Create(ctx, tmpl))

	newDoc := func(number string) *ddomain.Document {
		doc := &ddomain.Document{
			ID: sharedDomain.NewID(), TenantID: tenantID, DocumentNumber: number,
			DocumentType: ddomain.TypeInvoice, TemplateID: tmpl.ID, TemplateVersion: 1,
			Title: "Rent notice", Language: "fr", HTMLContent: "<p>1</p>", PDFPath: "s3://docs/" + number + ".pdf",
			FileSize: 2048, Status: ddomain.StatusGenerated, GeneratedAt: now, GeneratedBy: userID,
			CreatedAt: now, UpdatedAt: now,
		}
		require.NoError(t, documents.Create(ctx, doc))
		return doc
	}
	newRevision := func(doc *ddomain.Document, n int, reason ddomain.RevisionReason) *ddomain.DocumentRevision {
		versionID := sharedDomain.NewID()
		return &ddomain.DocumentRevision{
			ID: sharedDomain.NewID(), TenantID: tenantID, DocumentID: doc.ID, Revision: n,
			Status: ddomain.RevisionReady, Reason: reason, TemplateID: &tmpl.ID, TemplateVersionID: &versionID,
			TemplateVersion: 1, Engine: ddomain.TemplateEngineHTML, Renderer: "chromedp", BrandingHash: "b1",
			RenderInput: json.RawMessage(`{"data":{"amount":"100"},"language":"fr"}`),
			PDFPath:     doc.PDFPath, PDFSHA256: "ab", PDFSize: 2048, CreatedBy: &userID, CreatedAt: now, UpdatedAt: now,
		}
	}

	t.Run("a document without revisions", func(t *testing.T) {
		doc := newDoc("AVIS-0001")
		got, err := documents.FindByID(ctx, doc.ID, tenantID)
		require.NoError(t, err)
		require.Zero(t, got.CurrentRevision)
		latest, err := revisions.Latest(ctx, tenantID, doc.ID)
		require.NoError(t, err)
		require.Nil(t, latest)
	})

	doc := newDoc("AVIS-0002")

	t.Run("revisions round-trip, newest first", func(t *testing.T) {
		require.NoError(t, revisions.Create(ctx, newRevision(doc, 1, ddomain.RevisionFirstIssue)))
		second := newRevision(doc, 2, ddomain.RevisionRegenerate)
		second.RenderInput = nil
		require.NoError(t, revisions.Create(ctx, second))

		list, err := revisions.ListByDocument(ctx, tenantID, doc.ID)
		require.NoError(t, err)
		require.Len(t, list, 2)
		require.Equal(t, 2, list[0].Revision)
		require.Equal(t, ddomain.RevisionRegenerate, list[0].Reason)
		require.Empty(t, list[0].RenderInput)
		first := list[1]
		require.Equal(t, ddomain.RevisionFirstIssue, first.Reason)
		require.Equal(t, ddomain.RevisionReady, first.Status)
		require.Equal(t, tmpl.ID, *first.TemplateID)
		require.Equal(t, ddomain.TemplateEngineHTML, first.Engine)
		require.Equal(t, "chromedp", first.Renderer)
		require.Equal(t, int64(2048), first.PDFSize)
		require.Equal(t, userID, *first.CreatedBy)
		require.JSONEq(t, `{"data":{"amount":"100"},"language":"fr"}`, string(first.RenderInput))

		latest, err := revisions.Latest(ctx, tenantID, doc.ID)
		require.NoError(t, err)
		require.Equal(t, 2, latest.Revision)
	})

	t.Run("one row per revision number", func(t *testing.T) {
		require.Error(t, revisions.Create(ctx, newRevision(doc, 2, ddomain.RevisionRegenerate)))
	})

	t.Run("the document records its current revision", func(t *testing.T) {
		doc.CurrentRevision = 2
		require.NoError(t, documents.Update(ctx, doc))
		got, err := documents.FindByID(ctx, doc.ID, tenantID)
		require.NoError(t, err)
		require.Equal(t, 2, got.CurrentRevision)

		list, _, err := documents.List(ctx, ddomain.DocumentFilter{TenantID: tenantID, Limit: 10})
		require.NoError(t, err)
		for _, d := range list {
			if d.ID == doc.ID {
				require.Equal(t, 2, d.CurrentRevision)
			}
		}
	})

	t.Run("another agency sees none of them", func(t *testing.T) {
		list, err := revisions.ListByDocument(ctx, otherTenant, doc.ID)
		require.NoError(t, err)
		require.Empty(t, list)
		latest, err := revisions.Latest(ctx, otherTenant, doc.ID)
		require.NoError(t, err)
		require.Nil(t, latest)
	})

	t.Run("revisions go with their document", func(t *testing.T) {
		require.NoError(t, documents.Delete(ctx, doc.ID, tenantID))
		list, err := revisions.ListByDocument(ctx, tenantID, doc.ID)
		require.NoError(t, err)
		require.Empty(t, list)
	})
}
