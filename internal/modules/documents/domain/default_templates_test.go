package domain_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	docDomain "maagi/internal/modules/documents/domain"
	"maagi/internal/shared/domain"
)

// DefaultTemplate describes one of the 11 seeded default templates
// (migration 20260319000004_seed_default_document_templates.sql).
type DefaultTemplate struct {
	ID           string
	Name         string
	DocumentType docDomain.DocumentType
}

// defaultTemplates is the authoritative list of seeded default templates.
// If the migration changes, this list must be updated.
var defaultTemplates = []DefaultTemplate{
	{"ce2eef7a-0196-4608-a242-769b43eaf5bf", "Default Invoice Template", docDomain.TypeInvoice},
	{"b2c3d4e5-f6a7-4b5c-9d0e-1f2a3b4c5d6e", "Default Owner Statement Template", docDomain.TypeStatement},
	{"a1b2c3d4-e5f6-4a5b-8c9d-0e1f2a3b4c5d", "Default Lease Agreement Template", docDomain.TypeLease},
	{"7a0a5a31-7c0b-4a6c-86a0-3b3f9a5c2d1e", "Default Receipt Template", docDomain.TypeReceipt},
	{"0f1e2d3c-4b5a-6978-8091-a2b3c4d5e6f7", "Default Letter Template", docDomain.TypeLetter},
	{"12345678-90ab-cdef-1234-567890abcdef", "Default Notice Template", docDomain.TypeNotice},
	{"abcdef12-3456-7890-abcd-ef1234567890", "Default Work Order Template", docDomain.TypeWorkOrder},
	{"fedcba98-7654-3210-fedc-ba9876543210", "Default Inspection Template", docDomain.TypeInspection},
	{"9c8b7a6d-5e4f-3a2b-1c0d-efab12345678", "Default Report Template", docDomain.TypeReport},
	{"89abcdef-0123-4567-89ab-cdef01234567", "Default Contract Template", docDomain.TypeContract},
	{"01234567-89ab-cdef-0123-456789abcdef", "Default Proposal & Invoice Template", docDomain.TypeProposalInvoice},
}

func TestDefaultTemplates_CoverAllDocumentTypes(t *testing.T) {
	allTypes := []docDomain.DocumentType{
		docDomain.TypeInvoice,
		docDomain.TypeStatement,
		docDomain.TypeLease,
		docDomain.TypeContract,
		docDomain.TypeReceipt,
		docDomain.TypeLetter,
		docDomain.TypeNotice,
		docDomain.TypeReport,
		docDomain.TypeWorkOrder,
		docDomain.TypeInspection,
		docDomain.TypeProposalInvoice,
	}

	seededTypes := make(map[docDomain.DocumentType]bool)
	for _, dt := range defaultTemplates {
		seededTypes[dt.DocumentType] = true
	}

	for _, dt := range allTypes {
		assert.True(t, seededTypes[dt], "document type %q has no default template seeded", dt)
	}
}

func TestDefaultTemplates_ExactlyElevenTemplates(t *testing.T) {
	assert.Len(t, defaultTemplates, 11, "expected exactly 11 default templates")
}

func TestDefaultTemplates_AllIDsAreValidUUIDs(t *testing.T) {
	for _, dt := range defaultTemplates {
		_, err := domain.ParseID(dt.ID)
		require.NoErrorf(t, err, "template %q has invalid UUID %q", dt.Name, dt.ID)
	}
}

func TestDefaultTemplates_NoDuplicateIDs(t *testing.T) {
	seen := make(map[string]string) // id → name
	for _, dt := range defaultTemplates {
		if existing, ok := seen[dt.ID]; ok {
			t.Errorf("duplicate template ID %q: used by %q and %q", dt.ID, existing, dt.Name)
		}
		seen[dt.ID] = dt.Name
	}
}

func TestDefaultTemplates_NoDuplicateDocumentTypes(t *testing.T) {
	seen := make(map[docDomain.DocumentType]string) // type → name
	for _, dt := range defaultTemplates {
		if existing, ok := seen[dt.DocumentType]; ok {
			t.Errorf("duplicate document type %q: used by %q and %q", dt.DocumentType, existing, dt.Name)
		}
		seen[dt.DocumentType] = dt.Name
	}
}

func TestDefaultTemplates_AllDocumentTypesAreValid(t *testing.T) {
	for _, dt := range defaultTemplates {
		assert.True(t, dt.DocumentType.IsValid(), "template %q has invalid document type %q", dt.Name, dt.DocumentType)
	}
}

func TestDefaultTemplates_AllNamesNonEmpty(t *testing.T) {
	for _, dt := range defaultTemplates {
		assert.NotEmpty(t, dt.Name, "template with ID %q has empty name", dt.ID)
	}
}

func TestDefaultTemplates_CanCreateDomainTemplates(t *testing.T) {
	systemTenantID, err := domain.ParseID(domain.SystemTenantID)
	require.NoError(t, err)
	userID := domain.NewID()

	for _, dt := range defaultTemplates {
		t.Run(dt.Name, func(t *testing.T) {
			tmpl, err := docDomain.NewTemplate(
				systemTenantID,
				dt.DocumentType,
				dt.Name,
				"System default template",
				true, // isSystemTemplate
				userID,
			)
			require.NoError(t, err)
			assert.Equal(t, dt.DocumentType, tmpl.DocumentType)
			assert.Equal(t, dt.Name, tmpl.Name)
			assert.True(t, tmpl.IsSystemTemplate)
			assert.True(t, tmpl.IsActive)
			assert.Equal(t, systemTenantID.String(), tmpl.TenantID.String())
		})
	}
}

func TestDefaultTemplates_SystemTemplatesCannotBeUpdated(t *testing.T) {
	systemTenantID, err := domain.ParseID(domain.SystemTenantID)
	require.NoError(t, err)
	userID := domain.NewID()

	tmpl, err := docDomain.NewTemplate(
		systemTenantID,
		docDomain.TypeInvoice,
		"Default Invoice Template",
		"System default",
		true,
		userID,
	)
	require.NoError(t, err)

	err = tmpl.Update("New Name", "New Desc", "luxury", userID)
	require.Error(t, err, "system templates must not be updatable")
}

func TestDefaultTemplates_UseSystemTenantID(t *testing.T) {
	// Verify that the system tenant ID constant is the one used in the migration.
	assert.Equal(t, "00000000-0000-0000-0000-000000000001", domain.SystemTenantID,
		"system tenant ID must match the value used in the seed migration")
}
