//go:build integration

// repositories_integration_test.go — minimal round-trip integration coverage for
// the documents-module sqlc/pgx repositories, using the shared integration_tests
// harness (SetupTestDatabase + embedded Goose migrations + the dedicated pilot
// pgx pool), mirroring the financial sqlc_pilot tests. It proves each rewritten
// repo persists and reads back its aggregate through the generated querier under
// a tenant-scoped tx. RLS enforcement itself is exercised by the financial pilot
// suite's dedicated-role tests; here the container superuser is used, so this
// gate targets SQL + pgtype<->domain mapping correctness.
package repositories_test

import (
	"context"
	"testing"
	"time"

	_ "github.com/lib/pq"
	"github.com/stretchr/testify/require"

	appdb "maagi/internal/infrastructure/database"
	ddomain "maagi/internal/modules/documents/domain"
	docrepos "maagi/internal/modules/documents/infrastructure/repositories"
	fdomain "maagi/internal/modules/files/domain"
	filerepos "maagi/internal/modules/files/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/logger"
	sit "maagi/internal/shared/integration_tests"
)

func TestDocumentsRepositoriesRoundTrip(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx := context.Background()
	testDB, err := sit.SetupTestDatabase(ctx)
	require.NoError(t, err, "failed to start test postgres container")
	defer func() { _ = testDB.Container.Terminate(ctx) }()

	adminDB := testDB.SQL
	require.NoError(t, appdb.NewGooseMigrator(adminDB, nil).Up(), "run embedded migrations")

	prevRole := database.GetExecutionRole()
	database.SetExecutionRole("")
	defer database.SetExecutionRole(prevRole)

	pool, err := database.NewPilotPgxPool(ctx, testDB.DSN)
	require.NoError(t, err, "open pilot pgx pool")
	defer pool.Close()

	log := logger.NewTestDomainLogger()
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	now := time.Now().UTC().Truncate(time.Microsecond)

	templateRepo := docrepos.NewTemplateRepository(pool, log)
	documentRepo := docrepos.NewDocumentRepository(pool, log)
	brandRepo := docrepos.NewBrandSettingsRepository(pool, log)
	automationRepo := docrepos.NewAutomationSettingsRepository(pool, log)
	versionRepo := docrepos.NewTemplateVersionRepository(pool, log)
	fileRepo := filerepos.NewFileRepository(pool, log)

	var templateID sharedDomain.ID

	t.Run("template create/find/list", func(t *testing.T) {
		tmpl := &ddomain.Template{
			ID:                 sharedDomain.NewID(),
			TenantID:           tenantID,
			DocumentType:       ddomain.DocumentType("receipt"),
			Name:               "Round-trip template",
			Description:        "desc",
			Category:           "default",
			Variant:            "default",
			IsDefault:          true,
			IsActive:           true,
			HTMLTemplate:       "<html>{{x}}</html>",
			CSSContent:         "body{}",
			VersionNumber:      1,
			SupportedLanguages: []string{"en", "fr"},
			CreatedAt:          now,
			UpdatedAt:          now,
			CreatedBy:          userID,
		}
		require.NoError(t, templateRepo.Create(ctx, tmpl))
		templateID = tmpl.ID

		got, err := templateRepo.FindByID(ctx, tmpl.ID, tenantID)
		require.NoError(t, err)
		require.Equal(t, tmpl.Name, got.Name)
		require.Equal(t, "<html>{{x}}</html>", got.HTMLTemplate)
		require.Equal(t, []string{"en", "fr"}, got.SupportedLanguages)
		require.True(t, got.IsDefault)

		def, err := templateRepo.GetDefault(ctx, tenantID, ddomain.DocumentType("receipt"))
		require.NoError(t, err)
		require.Equal(t, tmpl.ID.String(), def.ID.String())

		list, total, err := templateRepo.List(ctx, ddomain.TemplateFilter{TenantID: tenantID, Limit: 10})
		require.NoError(t, err)
		require.GreaterOrEqual(t, total, int64(1))
		require.NotEmpty(t, list)
	})

	t.Run("document create/find/list + sequence", func(t *testing.T) {
		doc := &ddomain.Document{
			ID:              sharedDomain.NewID(),
			TenantID:        tenantID,
			DocumentNumber:  "TEST-RT-001",
			DocumentType:    ddomain.DocumentType("receipt"),
			TemplateID:      templateID,
			TemplateVersion: 1,
			Title:           "Round-trip doc",
			Language:        "en",
			HTMLContent:     "<html></html>",
			PDFPath:         "docs/test.pdf",
			FileSize:        123,
			Status:          ddomain.StatusGenerated,
			GeneratedAt:     now,
			RelatedEntity:   "lease:abc",
			GeneratedBy:     userID,
			CreatedAt:       now,
			UpdatedAt:       now,
			EntityContext:   &ddomain.DocumentEntityContext{EntityType: "lease", EntityID: "abc", EntityCode: "R-ABC"},
		}
		require.NoError(t, documentRepo.Create(ctx, doc))

		got, err := documentRepo.FindByID(ctx, doc.ID, tenantID)
		require.NoError(t, err)
		require.Equal(t, "TEST-RT-001", got.DocumentNumber)
		require.Equal(t, int64(123), got.FileSize)
		require.NotNil(t, got.EntityContext)
		require.Equal(t, "R-ABC", got.EntityContext.EntityCode)

		byNum, err := documentRepo.FindByNumber(ctx, "TEST-RT-001", tenantID)
		require.NoError(t, err)
		require.Equal(t, doc.ID.String(), byNum.ID.String())

		latest, err := documentRepo.FindLatestByRelatedEntity(ctx, tenantID, "lease:abc", ddomain.DocumentType("receipt"))
		require.NoError(t, err)
		require.NotNil(t, latest)
		require.Equal(t, doc.ID.String(), latest.ID.String())

		docType := ddomain.DocumentType("receipt")
		list, total, err := documentRepo.List(ctx, ddomain.DocumentFilter{TenantID: tenantID, DocumentType: &docType, Limit: 10})
		require.NoError(t, err)
		require.Equal(t, int64(1), total)
		require.Len(t, list, 1)

		seq1, err := documentRepo.GetNextSequence(ctx, tenantID, ddomain.DocumentType("receipt"), 2026, "R-ABC", "04-2026")
		require.NoError(t, err)
		require.Equal(t, 1, seq1)
		seq2, err := documentRepo.GetNextSequence(ctx, tenantID, ddomain.DocumentType("receipt"), 2026, "R-ABC", "04-2026")
		require.NoError(t, err)
		require.Equal(t, 2, seq2)
	})

	t.Run("template version create/find (non-tenant table)", func(t *testing.T) {
		ver := &ddomain.TemplateVersion{
			ID:            sharedDomain.NewID(),
			TemplateID:    templateID,
			VersionNumber: 1,
			HTMLTemplate:  "<html>v1</html>",
			CSSContent:    "body{}",
			ChangeLog:     "initial",
			Status:        ddomain.VersionStatus("published"),
			CreatedAt:     now,
			CreatedBy:     userID,
		}
		require.NoError(t, versionRepo.Create(ctx, ver))

		got, err := versionRepo.FindByID(ctx, ver.ID)
		require.NoError(t, err)
		require.Equal(t, "<html>v1</html>", got.HTMLTemplate)

		pub, err := versionRepo.GetLatestPublished(ctx, templateID)
		require.NoError(t, err)
		require.Equal(t, ver.ID.String(), pub.ID.String())
	})

	t.Run("brand settings create/find", func(t *testing.T) {
		bs := &ddomain.BrandSettings{
			TenantID:         tenantID,
			CompanyName:      "Acme",
			PrimaryColor:     "#1A73E8",
			FontSize:         11,
			WatermarkEnabled: true,
			WatermarkOpacity: 0.15,
			UpdatedAt:        now,
			UpdatedBy:        userID,
		}
		require.NoError(t, brandRepo.Create(ctx, bs))

		got, err := brandRepo.FindByTenantID(ctx, tenantID)
		require.NoError(t, err)
		require.Equal(t, "Acme", got.CompanyName)
		require.True(t, got.WatermarkEnabled)
		require.InDelta(t, 0.15, got.WatermarkOpacity, 0.001)
	})

	t.Run("automation settings upsert/get (insert then update)", func(t *testing.T) {
		s := ddomain.DefaultAutomationSettings(tenantID)
		s.AutoOverdueNotice = true
		s.TemplatePreferences = map[string]string{"receipt": "auto"}
		require.NoError(t, automationRepo.Upsert(ctx, s))

		got, err := automationRepo.GetByTenantID(ctx, tenantID)
		require.NoError(t, err)
		require.True(t, got.AutoOverdueNotice)
		require.Equal(t, "auto", got.TemplatePreferences["receipt"])

		// Update path: flip a toggle OFF (proves the full-column UPDATE persists false).
		got.AutoReceiptOnPayment = false
		require.NoError(t, automationRepo.Upsert(ctx, got))
		reGot, err := automationRepo.GetByTenantID(ctx, tenantID)
		require.NoError(t, err)
		require.False(t, reGot.AutoReceiptOnPayment)
	})

	t.Run("file create/get/update/list", func(t *testing.T) {
		f, err := fdomain.NewFile("orig.pdf", "stored-"+sharedDomain.NewID().String()+".pdf", 456, "application/pdf", userID, tenantID, fdomain.StorageProviderMinIO)
		require.NoError(t, err)
		require.NoError(t, f.UpdateStorageInfo("files/stored.pdf", "http://x/stored.pdf"))
		f.FileCategory = fdomain.FileCategoryFinancialDocument
		require.NoError(t, fileRepo.Create(ctx, f))

		got, err := fileRepo.GetByID(database.ContextWithTenant(ctx, tenantID.String()), f.ID)
		require.NoError(t, err)
		require.Equal(t, "orig.pdf", got.OriginalName)
		require.Equal(t, fdomain.FileStatusActive, got.FileStatus)

		got.FileCategory = fdomain.FileCategoryLegalDocument
		require.NoError(t, fileRepo.Update(ctx, got))

		reGot, err := fileRepo.GetByID(database.ContextWithTenant(ctx, tenantID.String()), f.ID)
		require.NoError(t, err)
		require.Equal(t, fdomain.FileCategoryLegalDocument, reGot.FileCategory)

		list, err := fileRepo.ListByTenant(ctx, tenantID, 10, 0)
		require.NoError(t, err)
		require.Len(t, list, 1)
	})
}
