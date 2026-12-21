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
	"fmt"
	"sync"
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
		f, err := fdomain.NewFile("orig.pdf", "stored-"+sharedDomain.NewID().String()+".pdf", 456, "application/pdf", userID, tenantID, fdomain.StorageProviderS3)
		require.NoError(t, err)
		require.NoError(t, f.UpdateStorageInfo("files/stored.pdf", "http://x/stored.pdf"))
		f.FileCategory = fdomain.FileCategoryFinancialDocument
		f.InDocumentsHub = true
		f.MarkSelfDescribingEncryption()
		require.NoError(t, fileRepo.Create(ctx, f))

		got, err := fileRepo.GetByID(database.ContextWithTenant(ctx, tenantID.String()), f.ID)
		require.NoError(t, err)
		require.Equal(t, "orig.pdf", got.OriginalName)
		require.True(t, got.InDocumentsHub)
		require.True(t, got.HasSelfDescribingEncryption())
		require.Equal(t, fdomain.FileStatusActive, got.FileStatus)

		got.FileCategory = fdomain.FileCategoryLegalDocument
		require.NoError(t, fileRepo.Update(ctx, got))

		reGot, err := fileRepo.GetByID(database.ContextWithTenant(ctx, tenantID.String()), f.ID)
		require.NoError(t, err)
		require.Equal(t, fdomain.FileCategoryLegalDocument, reGot.FileCategory)

		list, total, err := fileRepo.SearchByTenant(ctx, tenantID, fdomain.FileSearch{Limit: 10})
		require.NoError(t, err)
		require.Len(t, list, 1)
		require.Equal(t, int64(1), total)
	})

	t.Run("concurrent first uses of a sequence get distinct numbers", func(t *testing.T) {
		seqTenant := sharedDomain.NewID()
		const n = 20
		got := make(chan int, n)
		errs := make(chan error, n)
		var wg sync.WaitGroup
		for i := 0; i < n; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				seq, err := documentRepo.GetNextSequence(ctx, seqTenant, ddomain.DocumentType("letter"), 2026, "", "")
				if err != nil {
					errs <- err
					return
				}
				got <- seq
			}()
		}
		wg.Wait()
		close(got)
		close(errs)
		for err := range errs {
			require.NoError(t, err)
		}
		seen := map[int]bool{}
		for seq := range got {
			require.False(t, seen[seq], "number %d given twice", seq)
			seen[seq] = true
		}
		require.Len(t, seen, n)
		for i := 1; i <= n; i++ {
			require.True(t, seen[i], "number %d missing", i)
		}
	})

	t.Run("file search: pages, total, search, document types, order", func(t *testing.T) {
		searchTenant := sharedDomain.NewID()
		newFile := func(original string, size int64, created time.Time, metadata map[string]interface{}) {
			f, err := fdomain.NewFile(original, "stored-"+sharedDomain.NewID().String()+".pdf", size, "application/pdf", userID, searchTenant, fdomain.StorageProviderS3)
			require.NoError(t, err)
			require.NoError(t, f.UpdateStorageInfo("files/x.pdf", "http://x/x.pdf"))
			f.FileCategory = fdomain.FileCategoryFinancialDocument
			f.CreatedAt = created
			f.InDocumentsHub = true
			if metadata != nil {
				f.Metadata = metadata
			}
			require.NoError(t, fileRepo.Create(ctx, f))
		}
		base := time.Now().UTC().Add(-time.Hour).Truncate(time.Second)
		for i := 0; i < 25; i++ {
			newFile(fmt.Sprintf("AVIS-%04d-2026.pdf", i), int64(1000+i), base.Add(time.Duration(i)*time.Second), nil)
		}
		newFile("INV-0001.pdf", 50, base.Add(time.Minute), nil)
		newFile("import_50%.csv", 60, base.Add(2*time.Minute), nil)
		newFile("RECU-0001.pdf", 70, base.Add(3*time.Minute), map[string]interface{}{
			"entity_context": map[string]interface{}{"person_name": "Hélène Kouassi", "property_name": "Résidence Cocody"},
		})

		// Working files (an import source file, a photo) are not documents:
		// the hub doesn't list them, their entity's screen does.
		hidden, err := fdomain.NewFile("owners.csv", "stored-"+sharedDomain.NewID().String()+".csv", 5, "text/csv", userID, searchTenant, fdomain.StorageProviderS3)
		require.NoError(t, err)
		require.NoError(t, hidden.UpdateStorageInfo("files/o.csv", "http://x/o.csv"))
		require.NoError(t, fileRepo.Create(ctx, hidden))
		photoLease := sharedDomain.NewID()
		photo, err := fdomain.NewFile("photo.jpg", "stored-"+sharedDomain.NewID().String()+".jpg", 5, "image/jpeg", userID, searchTenant, fdomain.StorageProviderS3)
		require.NoError(t, err)
		require.NoError(t, photo.UpdateStorageInfo("files/p.jpg", "http://x/p.jpg"))
		require.NoError(t, photo.SetCategory(fdomain.FileCategoryMaintenancePhoto, "maintenance_request", photoLease))
		require.NoError(t, fileRepo.Create(ctx, photo))

		page, total, err := fileRepo.SearchByTenant(ctx, searchTenant, fdomain.FileSearch{Limit: 10, Offset: 10})
		require.NoError(t, err)
		require.Equal(t, int64(28), total, "the total counts every hub file, not the page (the import file and the photo aren't in the hub)")
		entityFiles, entityTotal, err := fileRepo.SearchByTenant(ctx, searchTenant, fdomain.FileSearch{Limit: 10, EntityType: "maintenance_request", EntityID: photoLease})
		require.NoError(t, err)
		require.Equal(t, int64(1), entityTotal, "an entity's screen lists its files, hub or not")
		require.Equal(t, "photo.jpg", entityFiles[0].OriginalName)
		require.Len(t, page, 10)

		newest, _, err := fileRepo.SearchByTenant(ctx, searchTenant, fdomain.FileSearch{Limit: 1})
		require.NoError(t, err)
		require.Equal(t, "RECU-0001.pdf", newest[0].OriginalName, "newest first by default")

		// The type of a file is the type of the document it is the PDF of
		// (named after its number): 3 rent notices, 1 invoice, 1 receipt.
		newDocument := func(number, docType string) {
			require.NoError(t, documentRepo.Create(ctx, &ddomain.Document{
				ID: sharedDomain.NewID(), TenantID: searchTenant, DocumentNumber: number,
				DocumentType: ddomain.DocumentType(docType), TemplateID: templateID, TemplateVersion: 1,
				Title: number, Language: "fr", HTMLContent: "<p></p>", PDFPath: "docs/" + number + ".pdf",
				Status: ddomain.StatusGenerated, GeneratedAt: now, GeneratedBy: userID, CreatedAt: now, UpdatedAt: now,
			}))
		}
		for i := 0; i < 3; i++ {
			newDocument(fmt.Sprintf("AVIS-%04d-2026", i), "rent_notice")
		}
		newDocument("INV-0001", "invoice")
		newDocument("RECU-0001", "receipt")

		countOf := func(search fdomain.FileSearch) int64 {
			search.Limit = 50
			_, n, err := fileRepo.SearchByTenant(ctx, searchTenant, search)
			require.NoError(t, err)
			return n
		}
		groupTotal := func(groups ...string) int64 { return countOf(fdomain.FileSearch{DocumentGroups: groups}) }
		require.Equal(t, int64(3), groupTotal(fdomain.FileGroupRentNotices))
		require.Equal(t, int64(1), groupTotal(fdomain.FileGroupInvoices))
		require.Equal(t, int64(1), groupTotal(fdomain.FileGroupReceipts))
		require.Equal(t, int64(0), groupTotal(fdomain.FileGroupStatements))
		require.Equal(t, int64(23), groupTotal(fdomain.FileGroupOther), "22 files with no document, plus the import")
		require.Equal(t, int64(4), groupTotal(fdomain.FileGroupRentNotices, fdomain.FileGroupInvoices), "any of several kinds")
		require.Equal(t, int64(24), countOf(fdomain.FileSearch{ExcludeDocumentGroups: []string{fdomain.FileGroupRentNotices, fdomain.FileGroupReceipts}}),
			"every file that is neither: 22 without a document, the import, the invoice")

		// Another agency's document with the same number doesn't type this
		// agency's file.
		otherTenant := sharedDomain.NewID()
		require.NoError(t, documentRepo.Create(ctx, &ddomain.Document{
			ID: sharedDomain.NewID(), TenantID: otherTenant, DocumentNumber: "AVIS-0010-2026",
			DocumentType: "rent_notice", TemplateID: templateID, TemplateVersion: 1, Title: "x", Language: "fr",
			HTMLContent: "<p></p>", PDFPath: "docs/x.pdf", Status: ddomain.StatusGenerated,
			GeneratedAt: now, GeneratedBy: userID, CreatedAt: now, UpdatedAt: now,
		}))
		require.Equal(t, int64(3), groupTotal(fdomain.FileGroupRentNotices))

		found, total, err := fileRepo.SearchByTenant(ctx, searchTenant, fdomain.FileSearch{Limit: 50, Query: "helene"})
		require.NoError(t, err)
		require.Equal(t, int64(1), total, "accent-insensitive, on the person the file concerns")
		require.Equal(t, "RECU-0001.pdf", found[0].OriginalName)
		_, total, err = fileRepo.SearchByTenant(ctx, searchTenant, fdomain.FileSearch{Limit: 50, Query: "cocody"})
		require.NoError(t, err)
		require.Equal(t, int64(1), total)
		_, total, err = fileRepo.SearchByTenant(ctx, searchTenant, fdomain.FileSearch{Limit: 50, Query: "avis-0007"})
		require.NoError(t, err)
		require.Equal(t, int64(1), total)

		bySize, _, err := fileRepo.SearchByTenant(ctx, searchTenant, fdomain.FileSearch{Limit: 3, SortBy: fdomain.FileSortSize})
		require.NoError(t, err)
		require.Equal(t, []int64{1024, 1023, 1022}, []int64{bySize[0].FileSize, bySize[1].FileSize, bySize[2].FileSize})
		// One entity's files.
		lease := sharedDomain.NewID()
		for _, name := range []string{"AVIS-0001-2026.pdf", "lease-scan.pdf"} {
			f, err := fdomain.NewFile(name, "stored-"+sharedDomain.NewID().String()+".pdf", 10, "application/pdf", userID, searchTenant, fdomain.StorageProviderS3)
			require.NoError(t, err)
			require.NoError(t, f.UpdateStorageInfo("files/x.pdf", "http://x/x.pdf"))
			f.FileCategory = fdomain.FileCategoryFinancialDocument
			entityType := "lease"
			f.EntityType, f.EntityID = &entityType, &lease
			require.NoError(t, fileRepo.Create(ctx, f))
		}
		require.Equal(t, int64(2), countOf(fdomain.FileSearch{EntityType: "lease", EntityID: lease}))
		require.Equal(t, int64(1), countOf(fdomain.FileSearch{EntityType: "lease", EntityID: lease, DocumentGroups: []string{fdomain.FileGroupRentNotices}}))
		require.Equal(t, int64(1), countOf(fdomain.FileSearch{EntityType: "lease", EntityID: lease, ExcludeDocumentGroups: []string{fdomain.FileGroupRentNotices}}))
		require.Zero(t, countOf(fdomain.FileSearch{EntityType: "lease", EntityID: sharedDomain.NewID()}))

		byNameAsc, _, err := fileRepo.SearchByTenant(ctx, searchTenant, fdomain.FileSearch{Limit: 1, SortBy: fdomain.FileSortName, SortAsc: true})
		require.NoError(t, err)
		require.NotEmpty(t, byNameAsc)

		others, total, err := fileRepo.SearchByTenant(ctx, sharedDomain.NewID(), fdomain.FileSearch{Limit: 50})
		require.NoError(t, err)
		require.Zero(t, total, "another agency sees none of them")
		require.Empty(t, others)
	})
}
